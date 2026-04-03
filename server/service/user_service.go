package service

import (
	"errors"

	"cloudpan/config"
	"cloudpan/dao"
	"cloudpan/model"
	"cloudpan/pkg/jwt"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserService struct {
	userDAO *dao.UserDAO
}

func NewUserService() *UserService {
	return &UserService{userDAO: dao.NewUserDAO()}
}

type RegisterReq struct {
	Username string `json:"username" binding:"required,min=3,max=32"`
	Password string `json:"password" binding:"required,min=6,max=64"`
	Email    string `json:"email" binding:"required,email"`
}

type LoginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// UserInfoDTO 只暴露前端需要的字段，不含敏感数据
type UserInfoDTO struct {
	ID         int64  `json:"id"`
	Username   string `json:"username"`
	Email      string `json:"email"`
	Avatar     string `json:"avatar"`
	TotalSpace int64  `json:"total_space"`
	UsedSpace  int64  `json:"used_space"`
}

type LoginResp struct {
	Token    string      `json:"token"`
	UserInfo UserInfoDTO `json:"user_info"`
}

func (s *UserService) Register(req *RegisterReq) error {
	// 检查用户名是否已存在
	_, err := s.userDAO.GetByUsername(req.Username)
	if err == nil {
		return errors.New("用户名已存在")
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user := &model.User{
		Username:   req.Username,
		Password:   string(hashed),
		Email:      req.Email,
		TotalSpace: config.Get().User.DefaultSpace,
	}
	return s.userDAO.Create(user)
}

func (s *UserService) Login(req *LoginReq) (*LoginResp, error) {
	user, err := s.userDAO.GetByUsername(req.Username)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("用户名或密码错误")
		}
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, errors.New("用户名或密码错误")
	}

	if user.Status != 1 {
		return nil, errors.New("账号已被禁用")
	}

	token, err := jwt.GenerateToken(user.ID, user.Username)
	if err != nil {
		return nil, err
	}

	dto := UserInfoDTO{
		ID:         user.ID,
		Username:   user.Username,
		Email:      user.Email,
		Avatar:     user.Avatar,
		TotalSpace: user.TotalSpace,
		UsedSpace:  user.UsedSpace,
	}
	return &LoginResp{Token: token, UserInfo: dto}, nil
}

func (s *UserService) GetUserInfo(userID int64) (*model.User, error) {
	return s.userDAO.GetByID(userID)
}
