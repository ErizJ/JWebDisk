package api

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"cloudpan/middleware"
	"cloudpan/model"
	"cloudpan/pkg/db"
	"cloudpan/pkg/resp"
	"cloudpan/pkg/storage"
	"cloudpan/service"

	"github.com/gin-gonic/gin"
)

type FileAPI struct {
	svc *service.FileService
}

func NewFileAPI() *FileAPI {
	return &FileAPI{svc: service.NewFileService()}
}

// POST /api/file/mkdir
func (a *FileAPI) Mkdir(c *gin.Context) {
	var req service.CreateDirReq
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.BadRequest(c, "参数错误")
		return
	}
	dir, err := a.svc.CreateDir(middleware.GetUserID(c), &req)
	if err != nil {
		resp.Fail(c, 2001, err.Error())
		return
	}
	resp.OK(c, dir)
}

// GET /api/file/list?parent_id=0
func (a *FileAPI) List(c *gin.Context) {
	parentID, _ := strconv.ParseInt(c.DefaultQuery("parent_id", "0"), 10, 64)
	files, err := a.svc.ListFiles(middleware.GetUserID(c), parentID)
	if err != nil {
		resp.Fail(c, 2002, err.Error())
		return
	}
	resp.OK(c, files)
}

// GET /api/file/tree
func (a *FileAPI) Tree(c *gin.Context) {
	tree, err := a.svc.GetFileTree(middleware.GetUserID(c))
	if err != nil {
		resp.Fail(c, 2003, err.Error())
		return
	}
	resp.OK(c, tree)
}

// PUT /api/file/rename
func (a *FileAPI) Rename(c *gin.Context) {
	var req struct {
		ID   int64  `json:"id" binding:"required"`
		Name string `json:"name" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.BadRequest(c, "参数错误")
		return
	}
	if err := a.svc.Rename(middleware.GetUserID(c), req.ID, req.Name); err != nil {
		resp.Fail(c, 2004, err.Error())
		return
	}
	resp.OKMsg(c, "重命名成功")
}

// PUT /api/file/move
func (a *FileAPI) Move(c *gin.Context) {
	var req struct {
		ID          int64 `json:"id" binding:"required"`
		NewParentID int64 `json:"new_parent_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.BadRequest(c, "参数错误")
		return
	}
	if err := a.svc.Move(middleware.GetUserID(c), req.ID, req.NewParentID); err != nil {
		resp.Fail(c, 2005, err.Error())
		return
	}
	resp.OKMsg(c, "移动成功")
}

// DELETE /api/file/:id
func (a *FileAPI) Delete(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := a.svc.Delete(middleware.GetUserID(c), id); err != nil {
		resp.Fail(c, 2006, err.Error())
		return
	}
	resp.OKMsg(c, "删除成功")
}

// POST /api/file/instant-upload (秒传)
func (a *FileAPI) InstantUpload(c *gin.Context) {
	var req service.InstantUploadReq
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.BadRequest(c, "参数错误")
		return
	}
	uf, err := a.svc.InstantUpload(middleware.GetUserID(c), &req)
	if err != nil {
		resp.Fail(c, 2010, err.Error())
		return
	}
	if uf == nil {
		resp.OK(c, gin.H{"instant": false}) // 需要真实上传
		return
	}
	resp.OK(c, gin.H{"instant": true, "file": uf})
}

// POST /api/file/upload/simple (小文件直传)
func (a *FileAPI) SimpleUpload(c *gin.Context) {
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		resp.BadRequest(c, "请选择文件")
		return
	}
	defer file.Close()

	parentID, _ := strconv.ParseInt(c.PostForm("parent_id"), 10, 64)
	uf, err := a.svc.SimpleUpload(middleware.GetUserID(c), parentID, header, file)
	if err != nil {
		resp.Fail(c, 2011, err.Error())
		return
	}
	resp.OK(c, uf)
}

// POST /api/file/upload/init (初始化分片上传)
func (a *FileAPI) InitChunkUpload(c *gin.Context) {
	var req service.InitChunkReq
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.BadRequest(c, "参数错误")
		return
	}
	result, err := a.svc.InitChunkUpload(middleware.GetUserID(c), &req)
	if err != nil {
		resp.Fail(c, 2012, err.Error())
		return
	}
	resp.OK(c, result)
}

// POST /api/file/upload/chunk (上传分片)
func (a *FileAPI) UploadChunk(c *gin.Context) {
	uploadID := c.PostForm("upload_id")
	chunkIndex, _ := strconv.Atoi(c.PostForm("chunk_index"))

	file, _, err := c.Request.FormFile("chunk")
	if err != nil {
		resp.BadRequest(c, "请选择分片文件")
		return
	}
	defer file.Close()

	if err := a.svc.UploadChunk(middleware.GetUserID(c), uploadID, chunkIndex, file); err != nil {
		resp.Fail(c, 2013, err.Error())
		return
	}
	resp.OKMsg(c, "分片上传成功")
}

// GET /api/file/upload/progress?upload_id=xxx
func (a *FileAPI) UploadProgress(c *gin.Context) {
	uploadID := c.Query("upload_id")
	result, err := a.svc.GetUploadProgress(uploadID)
	if err != nil {
		resp.Fail(c, 2014, err.Error())
		return
	}
	resp.OK(c, result)
}

// GET /api/file/upload/status?upload_id=xxx
func (a *FileAPI) UploadStatus(c *gin.Context) {
	uploadID := c.Query("upload_id")
	status, err := a.svc.GetUploadStatus(uploadID)
	if err != nil {
		resp.Fail(c, 2015, err.Error())
		return
	}
	resp.OK(c, gin.H{"status": status})
}

// GET /api/file/download/:id (支持Range)
func (a *FileAPI) Download(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	userID := middleware.GetUserID(c)

	var userFile model.UserFile
	if err := db.GetMySQL().Where("id = ? AND user_id = ?", id, userID).First(&userFile).Error; err != nil {
		resp.Fail(c, 2020, "文件不存在")
		return
	}
	if userFile.IsDir {
		resp.Fail(c, 2021, "不能下载文件夹")
		return
	}

	var fp model.FilePool
	if err := db.GetMySQL().First(&fp, userFile.FileID).Error; err != nil {
		resp.Fail(c, 2022, "文件数据不存在")
		return
	}

	obj, err := storage.Download(c.Request.Context(), fp.ObjectKey)
	if err != nil {
		resp.Fail(c, 2023, "下载失败")
		return
	}
	defer obj.Close()

	stat, _ := obj.Stat()
	totalSize := stat.Size

	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, userFile.Name))
	c.Header("Accept-Ranges", "bytes")

	rangeHeader := c.GetHeader("Range")
	if rangeHeader == "" {
		// 全量下载
		c.Header("Content-Type", stat.ContentType)
		c.Header("Content-Length", strconv.FormatInt(totalSize, 10))
		c.Status(http.StatusOK)
		io.Copy(c.Writer, obj)
		return
	}

	// 解析 Range: bytes=start-end
	rangeHeader = strings.TrimPrefix(rangeHeader, "bytes=")
	parts := strings.SplitN(rangeHeader, "-", 2)
	if len(parts) != 2 {
		c.Header("Content-Range", fmt.Sprintf("bytes */%d", totalSize))
		c.Status(http.StatusRequestedRangeNotSatisfiable)
		return
	}

	var start, end int64
	if parts[0] == "" {
		// suffix-range: bytes=-500 → 最后500字节
		suffix, err := strconv.ParseInt(parts[1], 10, 64)
		if err != nil || suffix <= 0 {
			c.Header("Content-Range", fmt.Sprintf("bytes */%d", totalSize))
			c.Status(http.StatusRequestedRangeNotSatisfiable)
			return
		}
		start = totalSize - suffix
		end = totalSize - 1
	} else {
		s, err := strconv.ParseInt(parts[0], 10, 64)
		if err != nil {
			c.Header("Content-Range", fmt.Sprintf("bytes */%d", totalSize))
			c.Status(http.StatusRequestedRangeNotSatisfiable)
			return
		}
		start = s
		if parts[1] == "" {
			end = totalSize - 1
		} else {
			e, err := strconv.ParseInt(parts[1], 10, 64)
			if err != nil {
				c.Header("Content-Range", fmt.Sprintf("bytes */%d", totalSize))
				c.Status(http.StatusRequestedRangeNotSatisfiable)
				return
			}
			end = e
		}
	}

	if start < 0 || end >= totalSize || start > end {
		c.Header("Content-Range", fmt.Sprintf("bytes */%d", totalSize))
		c.Status(http.StatusRequestedRangeNotSatisfiable)
		return
	}

	// Seek 到起始位置
	if _, err := obj.Seek(start, io.SeekStart); err != nil {
		resp.Fail(c, 2024, "范围读取失败")
		return
	}

	rangeLen := end - start + 1
	c.Header("Content-Type", stat.ContentType)
	c.Header("Content-Length", strconv.FormatInt(rangeLen, 10))
	c.Header("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, totalSize))
	c.Status(http.StatusPartialContent)
	io.CopyN(c.Writer, obj, rangeLen)
}
