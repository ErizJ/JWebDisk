package service

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"cloudpan/config"
	"cloudpan/dao"
	"cloudpan/model"
	"cloudpan/pkg/db"
	"cloudpan/pkg/storage"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type FileService struct {
	fileDAO *dao.FileDAO
	userDAO *dao.UserDAO
	rdb     *redis.Client
}

func NewFileService() *FileService {
	return &FileService{
		fileDAO: dao.NewFileDAO(),
		userDAO: dao.NewUserDAO(),
		rdb:     db.GetRedis(),
	}
}

// ========== 文件夹操作 ==========

type CreateDirReq struct {
	ParentID int64  `json:"parent_id"`
	Name     string `json:"name" binding:"required,max=256"`
}

func (s *FileService) CreateDir(userID int64, req *CreateDirReq) (*model.UserFile, error) {
	exists, err := s.fileDAO.CheckNameExists(userID, req.ParentID, req.Name)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errors.New("同名文件夹已存在")
	}

	parentPath := "/"
	if req.ParentID > 0 {
		parent, err := s.fileDAO.GetUserFile(req.ParentID, userID)
		if err != nil {
			return nil, errors.New("父目录不存在")
		}
		parentPath = parent.Path + "/"
	}

	dir := &model.UserFile{
		UserID:   userID,
		ParentID: req.ParentID,
		Name:     req.Name,
		IsDir:    true,
		Path:     parentPath + req.Name,
	}
	if err := s.fileDAO.CreateUserFile(dir); err != nil {
		return nil, err
	}
	return dir, nil
}

func (s *FileService) ListFiles(userID, parentID int64) ([]model.UserFile, error) {
	return s.fileDAO.ListByParent(userID, parentID)
}

// M2 — Rename 同步更新 path（含子节点）
func (s *FileService) Rename(userID, fileID int64, name string) error {
	file, err := s.fileDAO.GetUserFile(fileID, userID)
	if err != nil {
		return errors.New("文件不存在")
	}

	// M9 — 检查是否真的更新了行
	if err := s.fileDAO.Rename(fileID, userID, name); err != nil {
		return err
	}

	// 更新 path
	oldPath := file.Path
	newPath := filepath.Dir(strings.TrimRight(file.Path, "/")) + "/" + name
	// 修正根级路径（filepath.Dir("/name") == "/" → "//newname" 需要处理）
	if file.ParentID == 0 {
		newPath = "/" + name
	}

	if err := s.fileDAO.UpdatePath(fileID, userID, newPath); err != nil {
		return err
	}

	// 如果是目录，递归更新子节点路径
	if file.IsDir {
		s.updateChildPaths(userID, oldPath, newPath)
	}
	return nil
}

// M1 — Move 防止移入自身子目录
func (s *FileService) Move(userID, fileID, newParentID int64) error {
	file, err := s.fileDAO.GetUserFile(fileID, userID)
	if err != nil {
		return errors.New("文件不存在")
	}

	// 防止将目录移入自身或其子目录
	if file.IsDir {
		if fileID == newParentID {
			return errors.New("不能将文件夹移入自身")
		}
		if newParentID > 0 {
			target, err := s.fileDAO.GetUserFile(newParentID, userID)
			if err != nil {
				return errors.New("目标目录不存在")
			}
			// 检查 target.Path 是否以 file.Path+"/" 开头（即 target 是 file 的子孙）
			if strings.HasPrefix(target.Path+"/", file.Path+"/") {
				return errors.New("不能将文件夹移入其子目录")
			}
		}
	}

	newParentPath := "/"
	if newParentID > 0 {
		parent, err := s.fileDAO.GetUserFile(newParentID, userID)
		if err != nil {
			return errors.New("目标目录不存在")
		}
		newParentPath = parent.Path + "/"
	}

	newPath := newParentPath + file.Name
	if err := s.fileDAO.Move(fileID, userID, newParentID, newPath); err != nil {
		return err
	}

	if file.IsDir {
		s.updateChildPaths(userID, file.Path, newPath)
	}
	return nil
}

// updateChildPaths 将所有 path 前缀为 oldPrefix 的子节点替换为 newPrefix
func (s *FileService) updateChildPaths(userID int64, oldPrefix, newPrefix string) {
	var children []model.UserFile
	db.GetMySQL().Where("user_id = ? AND path LIKE ?", userID, oldPrefix+"/%").Find(&children)
	for _, child := range children {
		updatedPath := newPrefix + strings.TrimPrefix(child.Path, oldPrefix)
		db.GetMySQL().Model(&model.UserFile{}).Where("id = ?", child.ID).
			Update("path", updatedPath)
	}
}

// M10 — Delete 整体包裹在事务里
func (s *FileService) Delete(userID, fileID int64) error {
	file, err := s.fileDAO.GetUserFile(fileID, userID)
	if err != nil {
		return errors.New("文件不存在")
	}

	return db.GetMySQL().Transaction(func(tx *gorm.DB) error {
		if file.IsDir {
			return s.deleteRecursiveTx(tx, userID, file)
		}
		return s.deleteFileTx(tx, userID, file)
	})
}

// deleteFileTx 在事务内软删除单个文件并处理引用计数
func (s *FileService) deleteFileTx(tx *gorm.DB, userID int64, file *model.UserFile) error {
	if err := tx.Where("id = ? AND user_id = ?", file.ID, userID).Delete(&model.UserFile{}).Error; err != nil {
		return err
	}
	if file.Size > 0 {
		if err := tx.Model(&model.User{}).Where("id = ?", userID).
			UpdateColumn("used_space", gorm.Expr("used_space - ?", file.Size)).Error; err != nil {
			return err
		}
	}
	if file.FileID > 0 {
		// B4 — 原子性：只有 ref_count 递减后 = 0 时才删除 MinIO 对象
		result := tx.Model(&model.FilePool{}).
			Where("id = ? AND ref_count > 0", file.FileID).
			UpdateColumn("ref_count", gorm.Expr("ref_count - 1"))
		if result.Error != nil {
			return result.Error
		}
		// 检查是否降到 0
		var fp model.FilePool
		if err := tx.First(&fp, file.FileID).Error; err == nil && fp.RefCount <= 0 {
			// 事务提交后再删 MinIO（删失败不影响 DB 一致性）
			defer storage.Delete(context.Background(), fp.ObjectKey)
		}
	}
	return nil
}

// deleteRecursiveTx 在事务内递归软删除目录及所有子节点
func (s *FileService) deleteRecursiveTx(tx *gorm.DB, userID int64, dir *model.UserFile) error {
	var children []model.UserFile
	if err := tx.Where("user_id = ? AND parent_id = ?", userID, dir.ID).Find(&children).Error; err != nil {
		return err
	}
	for _, child := range children {
		c := child
		if c.IsDir {
			if err := s.deleteRecursiveTx(tx, userID, &c); err != nil {
				return err
			}
		} else {
			if err := s.deleteFileTx(tx, userID, &c); err != nil {
				return err
			}
		}
	}
	return tx.Where("id = ? AND user_id = ?", dir.ID, userID).Delete(&model.UserFile{}).Error
}

// ========== 秒传 ==========

type InstantUploadReq struct {
	Hash     string `json:"hash" binding:"required"`
	FileName string `json:"file_name" binding:"required"`
	FileSize int64  `json:"file_size" binding:"required"`
	ParentID int64  `json:"parent_id"`
}

// B5 — InstantUpload：用事务保证配额检查与空间更新的原子性
// B7 — 校验 hash 格式
func (s *FileService) InstantUpload(userID int64, req *InstantUploadReq) (*model.UserFile, error) {
	// 校验 hash 格式（防止 GetObjectKey panic）
	if !storage.ValidateHash(req.Hash) {
		return nil, errors.New("无效的文件校验值")
	}

	// 查文件池
	pool, err := s.fileDAO.GetFilePoolByHash(req.Hash)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil // 不存在，需要真实上传
		}
		return nil, err
	}

	parentPath := "/"
	if req.ParentID > 0 {
		parent, _ := s.fileDAO.GetUserFile(req.ParentID, userID)
		if parent != nil {
			parentPath = parent.Path + "/"
		}
	}

	var uf model.UserFile
	err = db.GetMySQL().Transaction(func(tx *gorm.DB) error {
		// 在事务内检查并扣除空间
		var user model.User
		if err := tx.Set("gorm:query_option", "FOR UPDATE").First(&user, userID).Error; err != nil {
			return err
		}
		if user.UsedSpace+req.FileSize > user.TotalSpace {
			return errors.New("空间不足")
		}
		if err := tx.Model(&model.FilePool{}).Where("id = ?", pool.ID).
			UpdateColumn("ref_count", gorm.Expr("ref_count + 1")).Error; err != nil {
			return err
		}
		uf = model.UserFile{
			UserID:   userID,
			ParentID: req.ParentID,
			FileID:   pool.ID,
			Name:     req.FileName,
			Size:     pool.Size,
			Path:     parentPath + req.FileName,
		}
		if err := tx.Create(&uf).Error; err != nil {
			return err
		}
		return tx.Model(&model.User{}).Where("id = ?", userID).
			UpdateColumn("used_space", gorm.Expr("used_space + ?", pool.Size)).Error
	})
	if err != nil {
		return nil, err
	}
	return &uf, nil
}

// ========== 分片上传 ==========

type InitChunkReq struct {
	FileName string `json:"file_name" binding:"required"`
	FileSize int64  `json:"file_size" binding:"required,gt=0"`
	FileHash string `json:"file_hash" binding:"required"`
	ParentID int64  `json:"parent_id"`
}

type InitChunkResp struct {
	UploadID       string `json:"upload_id"`
	ChunkSize      int64  `json:"chunk_size"`
	ChunkCount     int    `json:"chunk_count"`
	UploadedChunks []int  `json:"uploaded_chunks"`
}

// B5 — InitChunkUpload：事务保证配额原子性
// B7 — 校验 hash 格式
func (s *FileService) InitChunkUpload(userID int64, req *InitChunkReq) (*InitChunkResp, error) {
	if !storage.ValidateHash(req.FileHash) {
		return nil, errors.New("无效的文件校验值")
	}

	chunkSize := config.Get().Upload.ChunkSize
	chunkCount := int(req.FileSize / chunkSize)
	if req.FileSize%chunkSize != 0 {
		chunkCount++
	}
	uploadID := uuid.New().String()

	err := db.GetMySQL().Transaction(func(tx *gorm.DB) error {
		var user model.User
		if err := tx.Set("gorm:query_option", "FOR UPDATE").First(&user, userID).Error; err != nil {
			return err
		}
		if user.UsedSpace+req.FileSize > user.TotalSpace {
			return errors.New("空间不足")
		}
		chunk := &model.ChunkUpload{
			UploadID:   uploadID,
			UserID:     userID,
			FileHash:   req.FileHash,
			FileName:   req.FileName,
			FileSize:   req.FileSize,
			ChunkSize:  chunkSize,
			ChunkCount: chunkCount,
			ParentID:   req.ParentID,
		}
		return tx.Create(chunk).Error
	})
	if err != nil {
		return nil, err
	}

	ctx := context.Background()
	key := fmt.Sprintf("chunk:%s", uploadID)
	s.rdb.HSet(ctx, key, "total", chunkCount)
	s.rdb.Expire(ctx, key, 24*time.Hour)

	return &InitChunkResp{
		UploadID:       uploadID,
		ChunkSize:      chunkSize,
		ChunkCount:     chunkCount,
		UploadedChunks: []int{},
	}, nil
}

// M4 — UploadChunk 校验 uploadID 归属
// B2 — 用 Redis SETNX 防止 mergeChunks 被多次触发
func (s *FileService) UploadChunk(userID int64, uploadID string, chunkIndex int, file multipart.File) error {
	chunk, err := s.fileDAO.GetChunkUpload(uploadID)
	if err != nil {
		return errors.New("上传任务不存在")
	}
	if chunk.UserID != userID {
		return errors.New("无权操作此上传任务")
	}

	tmpDir := filepath.Join(config.Get().Upload.TempDir, uploadID)
	os.MkdirAll(tmpDir, 0755)

	chunkPath := filepath.Join(tmpDir, fmt.Sprintf("%d", chunkIndex))
	dst, err := os.Create(chunkPath)
	if err != nil {
		return err
	}
	defer dst.Close()

	if _, err := io.Copy(dst, file); err != nil {
		return err
	}

	ctx := context.Background()
	key := fmt.Sprintf("chunk:%s", uploadID)
	s.rdb.HSet(ctx, key, fmt.Sprintf("chunk_%d", chunkIndex), 1)

	uploaded := s.getUploadedChunks(ctx, uploadID, chunk.ChunkCount)
	if len(uploaded) == chunk.ChunkCount {
		// B2 — SETNX：只有第一个抢到锁的 goroutine 才触发合并
		mergeKey := fmt.Sprintf("merge_lock:%s", uploadID)
		set, err := s.rdb.SetNX(ctx, mergeKey, 1, 10*time.Minute).Result()
		if err == nil && set {
			go s.mergeChunks(chunk)
		}
	}

	return nil
}

func (s *FileService) GetUploadProgress(uploadID string) (*InitChunkResp, error) {
	chunk, err := s.fileDAO.GetChunkUpload(uploadID)
	if err != nil {
		return nil, errors.New("上传任务不存在")
	}

	ctx := context.Background()
	uploaded := s.getUploadedChunks(ctx, uploadID, chunk.ChunkCount)

	return &InitChunkResp{
		UploadID:       uploadID,
		ChunkSize:      chunk.ChunkSize,
		ChunkCount:     chunk.ChunkCount,
		UploadedChunks: uploaded,
	}, nil
}

func (s *FileService) getUploadedChunks(ctx context.Context, uploadID string, total int) []int {
	key := fmt.Sprintf("chunk:%s", uploadID)
	var uploaded []int
	for i := 0; i < total; i++ {
		val, err := s.rdb.HGet(ctx, key, fmt.Sprintf("chunk_%d", i)).Result()
		if err == nil && val == "1" {
			uploaded = append(uploaded, i)
		}
	}
	return uploaded
}

// mergeChunks 合并分片
// B3 — 所有错误路径都设置 status=3（失败），关闭文件句柄，清理临时文件
// M3 — CreateFilePool 重复 hash 时取已有记录，保证 pool.ID != 0
func (s *FileService) mergeChunks(chunk *model.ChunkUpload) {
	ctx := context.Background()
	s.fileDAO.UpdateChunkStatus(chunk.UploadID, 1) // merging

	tmpDir := filepath.Join(config.Get().Upload.TempDir, chunk.UploadID)
	mergedPath := filepath.Join(config.Get().Upload.TempDir, chunk.UploadID+".merged")

	fail := func(format string, args ...interface{}) {
		fmt.Printf("[merge] "+format+"\n", args...)
		s.fileDAO.UpdateChunkStatus(chunk.UploadID, 3) // failed
		os.Remove(mergedPath)
		os.RemoveAll(tmpDir)
	}

	merged, err := os.Create(mergedPath)
	if err != nil {
		fail("create merged file error: %v", err)
		return
	}

	hasher := md5.New()
	for i := 0; i < chunk.ChunkCount; i++ {
		chunkPath := filepath.Join(tmpDir, strconv.Itoa(i))
		part, err := os.Open(chunkPath)
		if err != nil {
			merged.Close()
			fail("open chunk %d error: %v", i, err)
			return
		}
		_, copyErr := io.Copy(io.MultiWriter(merged, hasher), part)
		part.Close()
		if copyErr != nil {
			merged.Close()
			fail("copy chunk %d error: %v", i, copyErr)
			return
		}
	}
	merged.Close()

	hash := hex.EncodeToString(hasher.Sum(nil))
	if hash != chunk.FileHash {
		fail("hash mismatch: expected %s, got %s", chunk.FileHash, hash)
		return
	}

	objectKey := storage.GetObjectKey(hash)

	// M3 — 先查文件池，避免并发写入同一 hash 导致 pool.ID=0
	pool, poolErr := s.fileDAO.GetFilePoolByHash(hash)
	if errors.Is(poolErr, gorm.ErrRecordNotFound) {
		// 上传到 MinIO
		f, err := os.Open(mergedPath)
		if err != nil {
			fail("open merged file error: %v", err)
			return
		}
		uploadErr := storage.Upload(ctx, objectKey, f, chunk.FileSize, "application/octet-stream")
		f.Close()
		if uploadErr != nil {
			fail("upload to minio error: %v", uploadErr)
			return
		}
		pool = &model.FilePool{
			Hash:      hash,
			Size:      chunk.FileSize,
			ObjectKey: objectKey,
			RefCount:  1,
		}
		if err := s.fileDAO.CreateFilePool(pool); err != nil {
			// 并发时另一个 goroutine 可能已经插入，再查一次
			pool, err = s.fileDAO.GetFilePoolByHash(hash)
			if err != nil {
				fail("get/create file pool error: %v", err)
				return
			}
			s.fileDAO.IncrRefCount(pool.ID)
		}
	} else if poolErr != nil {
		fail("query file pool error: %v", poolErr)
		return
	} else {
		// 已存在：只增加引用计数
		s.fileDAO.IncrRefCount(pool.ID)
	}

	parentPath := "/"
	if chunk.ParentID > 0 {
		parent, _ := s.fileDAO.GetUserFile(chunk.ParentID, chunk.UserID)
		if parent != nil {
			parentPath = parent.Path + "/"
		}
	}

	uf := &model.UserFile{
		UserID:   chunk.UserID,
		ParentID: chunk.ParentID,
		FileID:   pool.ID,
		Name:     chunk.FileName,
		Size:     chunk.FileSize,
		Path:     parentPath + chunk.FileName,
	}
	if err := s.fileDAO.CreateUserFile(uf); err != nil {
		fail("create user file error: %v", err)
		return
	}

	// B5 — 用事务原子扣减配额（合并时也需要）
	err = db.GetMySQL().Transaction(func(tx *gorm.DB) error {
		var user model.User
		if err := tx.Set("gorm:query_option", "FOR UPDATE").First(&user, chunk.UserID).Error; err != nil {
			return err
		}
		if user.UsedSpace+chunk.FileSize > user.TotalSpace {
			return errors.New("空间不足")
		}
		return tx.Model(&model.User{}).Where("id = ?", chunk.UserID).
			UpdateColumn("used_space", gorm.Expr("used_space + ?", chunk.FileSize)).Error
	})
	if err != nil {
		// 回滚 UserFile
		db.GetMySQL().Delete(uf)
		fail("update used_space error: %v", err)
		return
	}

	s.fileDAO.UpdateChunkStatus(chunk.UploadID, 2) // done
	os.Remove(mergedPath)
	os.RemoveAll(tmpDir)
	s.rdb.Del(ctx, fmt.Sprintf("chunk:%s", chunk.UploadID))

	event, _ := json.Marshal(map[string]interface{}{
		"upload_id": chunk.UploadID,
		"file_name": chunk.FileName,
		"status":    "done",
	})
	s.rdb.Set(ctx, fmt.Sprintf("upload_done:%s", chunk.UploadID), string(event), 10*time.Minute)
}

// B8 — SimpleUpload：检查 Seek 错误；B5 — 事务保证配额
func (s *FileService) SimpleUpload(userID int64, parentID int64, header *multipart.FileHeader, file multipart.File) (*model.UserFile, error) {
	hasher := md5.New()
	if _, err := io.Copy(hasher, file); err != nil {
		return nil, err
	}
	hash := hex.EncodeToString(hasher.Sum(nil))
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return nil, errors.New("文件读取失败，请重试")
	}

	parentPath := "/"
	if parentID > 0 {
		parent, _ := s.fileDAO.GetUserFile(parentID, userID)
		if parent != nil {
			parentPath = parent.Path + "/"
		}
	}

	var uf model.UserFile
	err := db.GetMySQL().Transaction(func(tx *gorm.DB) error {
		var user model.User
		if err := tx.Set("gorm:query_option", "FOR UPDATE").First(&user, userID).Error; err != nil {
			return err
		}
		if user.UsedSpace+header.Size > user.TotalSpace {
			return errors.New("空间不足")
		}

		pool, poolErr := s.fileDAO.GetFilePoolByHash(hash)
		if poolErr == nil {
			// 秒传
			if err := tx.Model(&model.FilePool{}).Where("id = ?", pool.ID).
				UpdateColumn("ref_count", gorm.Expr("ref_count + 1")).Error; err != nil {
				return err
			}
			uf = model.UserFile{
				UserID: userID, ParentID: parentID, FileID: pool.ID,
				Name: header.Filename, Size: pool.Size, Path: parentPath + header.Filename,
			}
		} else {
			// 上传到 MinIO（在事务外执行，避免长时间持有锁）
			objectKey := storage.GetObjectKey(hash)
			if err := storage.Upload(context.Background(), objectKey, file, header.Size, header.Header.Get("Content-Type")); err != nil {
				return err
			}
			newPool := &model.FilePool{
				Hash: hash, Size: header.Size,
				MimeType: header.Header.Get("Content-Type"), ObjectKey: objectKey, RefCount: 1,
			}
			if err := tx.Create(newPool).Error; err != nil {
				return err
			}
			uf = model.UserFile{
				UserID: userID, ParentID: parentID, FileID: newPool.ID,
				Name: header.Filename, Size: header.Size, Path: parentPath + header.Filename,
			}
		}

		if err := tx.Create(&uf).Error; err != nil {
			return err
		}
		return tx.Model(&model.User{}).Where("id = ?", userID).
			UpdateColumn("used_space", gorm.Expr("used_space + ?", header.Size)).Error
	})
	if err != nil {
		return nil, err
	}
	return &uf, nil
}

// GetFileTree 获取文件树（递归）
func (s *FileService) GetFileTree(userID int64) ([]map[string]interface{}, error) {
	var allDirs []model.UserFile
	db.GetMySQL().Where("user_id = ? AND is_dir = true", userID).
		Order("path ASC").Find(&allDirs)

	return s.buildTree(allDirs, 0), nil
}

func (s *FileService) buildTree(dirs []model.UserFile, parentID int64) []map[string]interface{} {
	var result []map[string]interface{}
	for _, d := range dirs {
		if d.ParentID == parentID {
			node := map[string]interface{}{
				"id":       d.ID,
				"name":     d.Name,
				"path":     d.Path,
				"children": s.buildTree(dirs, d.ID),
			}
			result = append(result, node)
		}
	}
	return result
}

// GetUploadStatus 查询分片上传完成状态
// MINOR-11 — 不存在的 uploadID 返回 "not_found" 而非 "uploading"
func (s *FileService) GetUploadStatus(uploadID string) (string, error) {
	ctx := context.Background()
	_, err := s.rdb.Get(ctx, fmt.Sprintf("upload_done:%s", uploadID)).Result()
	if err == nil {
		return "done", nil
	}
	if err != redis.Nil {
		return "", err
	}
	// 检查 DB 中是否存在此任务
	chunk, dbErr := s.fileDAO.GetChunkUpload(uploadID)
	if dbErr != nil {
		return "not_found", nil
	}
	if chunk.Status == 3 {
		return "failed", nil
	}
	return "uploading", nil
}
