package api

import (
	"cloudpan/middleware"
	"cloudpan/pkg/resp"
	"cloudpan/service"

	"github.com/gin-gonic/gin"
)

type UserAPI struct {
	svc *service.UserService
}

func NewUserAPI() *UserAPI {
	return &UserAPI{svc: service.NewUserService()}
}

// POST /api/user/register
func (a *UserAPI) Register(c *gin.Context) {
	var req service.RegisterReq
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.BadRequest(c, "参数错误: "+err.Error())
		return
	}
	if err := a.svc.Register(&req); err != nil {
		resp.Fail(c, 1001, err.Error())
		return
	}
	resp.OKMsg(c, "注册成功")
}

// POST /api/user/login
func (a *UserAPI) Login(c *gin.Context) {
	var req service.LoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.BadRequest(c, "参数错误")
		return
	}
	result, err := a.svc.Login(&req)
	if err != nil {
		resp.Fail(c, 1002, err.Error())
		return
	}
	resp.OK(c, result)
}

// GET /api/user/info
func (a *UserAPI) Info(c *gin.Context) {
	userID := middleware.GetUserID(c)
	user, err := a.svc.GetUserInfo(userID)
	if err != nil {
		resp.Fail(c, 1003, "获取用户信息失败")
		return
	}
	resp.OK(c, user)
}
