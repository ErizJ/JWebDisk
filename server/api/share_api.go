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

type ShareAPI struct {
	svc *service.ShareService
}

func NewShareAPI() *ShareAPI {
	return &ShareAPI{svc: service.NewShareService()}
}

// POST /api/share/create
func (a *ShareAPI) Create(c *gin.Context) {
	var req service.CreateShareReq
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.BadRequest(c, "参数错误")
		return
	}
	info, err := a.svc.CreateShare(middleware.GetUserID(c), &req)
	if err != nil {
		resp.Fail(c, 3001, err.Error())
		return
	}
	resp.OK(c, info)
}

// POST /api/share/access (公开接口)
func (a *ShareAPI) Access(c *gin.Context) {
	var req service.AccessShareReq
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.BadRequest(c, "参数错误")
		return
	}
	detail, fileID, err := a.svc.AccessShare(&req)
	if err != nil {
		resp.Fail(c, 3002, err.Error())
		return
	}
	resp.OK(c, gin.H{"detail": detail, "file_id": fileID})
}

// GET /api/share/download/:code?pwd=xxx (公开接口)
func (a *ShareAPI) Download(c *gin.Context) {
	code := c.Param("code")
	pwd := c.Query("pwd")

	detail, fileID, err := a.svc.AccessShare(&service.AccessShareReq{
		ShareCode:  code,
		ExtractPwd: pwd,
	})
	if err != nil {
		resp.Fail(c, 3003, err.Error())
		return
	}
	if detail.IsDir {
		resp.Fail(c, 3004, "暂不支持下载文件夹")
		return
	}

	var fp model.FilePool
	if err := db.GetMySQL().First(&fp, fileID).Error; err != nil {
		resp.Fail(c, 3005, "文件不存在")
		return
	}

	obj, err := storage.Download(c.Request.Context(), fp.ObjectKey)
	if err != nil {
		resp.Fail(c, 3006, "下载失败")
		return
	}
	defer obj.Close()

	stat, _ := obj.Stat()
	totalSize := stat.Size

	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, detail.FileName))
	c.Header("Accept-Ranges", "bytes")

	rangeHeader := c.GetHeader("Range")
	if rangeHeader == "" {
		c.Header("Content-Type", stat.ContentType)
		c.Header("Content-Length", strconv.FormatInt(totalSize, 10))
		c.Status(http.StatusOK)
		io.Copy(c.Writer, obj)
		return
	}

	rangeHeader = strings.TrimPrefix(rangeHeader, "bytes=")
	parts := strings.SplitN(rangeHeader, "-", 2)
	if len(parts) != 2 {
		c.Header("Content-Range", fmt.Sprintf("bytes */%d", totalSize))
		c.Status(http.StatusRequestedRangeNotSatisfiable)
		return
	}

	var start, end int64
	if parts[0] == "" {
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

	if _, err := obj.Seek(start, io.SeekStart); err != nil {
		resp.Fail(c, 3007, "范围读取失败")
		return
	}

	rangeLen := end - start + 1
	c.Header("Content-Type", stat.ContentType)
	c.Header("Content-Length", strconv.FormatInt(rangeLen, 10))
	c.Header("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, totalSize))
	c.Status(http.StatusPartialContent)
	io.CopyN(c.Writer, obj, rangeLen)
}

// GET /api/share/list (我的分享)
func (a *ShareAPI) List(c *gin.Context) {
	shares, err := a.svc.ListMyShares(middleware.GetUserID(c))
	if err != nil {
		resp.Fail(c, 3007, err.Error())
		return
	}
	resp.OK(c, shares)
}

// DELETE /api/share/:id
func (a *ShareAPI) Cancel(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := a.svc.CancelShare(middleware.GetUserID(c), id); err != nil {
		resp.Fail(c, 3008, err.Error())
		return
	}
	resp.OKMsg(c, "已取消分享")
}
