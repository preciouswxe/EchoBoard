package controller

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/preciouswxe/EchoBoard_backend/dao/mysql"
	"github.com/preciouswxe/EchoBoard_backend/logic"
	"github.com/preciouswxe/EchoBoard_backend/models"
	"github.com/preciouswxe/EchoBoard_backend/pkg/jwt"
	"go.uber.org/zap"
)

// SignUpHandler
// @Summary 用户注册
// @Description 用户注册
// @Tags 用户相关接口
// @Accept application/json
// @Produce application/json
// @Param user body models.ParamSignUp true "注册参数：账号、密码（均必填）"
// @Success 200 {object} _ResponseCommon
// @Router /api/v1/signup [post]
func SignUpHandler(c *gin.Context) {
	// 1. 获取参数和参数校验
	p := new(models.ParamSignUp)
	if err := c.ShouldBindJSON(p); err != nil {
		// JSON 请求参数有误，直接返回响应
		zap.L().Error("SignUp with invalid param", zap.Error(err))

		// 判断 err 是不是 validator.ValidatorErrors 类型
		err, ok := err.(validator.ValidationErrors)
		if !ok {
			ResponseError(c, CodeInvalidParam)
			return
		}

		// 返回带信息的错误 全局翻译器翻译后去除无用结构体名
		ResponseErrorWithMsg(c, CodeInvalidParam, removeTopStruct(err.Translate(trans)))
		return
	}

	// 2. 业务处理
	if err := logic.SignUp(p); err != nil {
		zap.L().Error("logic.SignUp failed", zap.Error(err))
		// 错误分类比较
		if errors.Is(err, mysql.ErrorUserNotExist) {
			ResponseError(c, CodeUserExist)
			return
		}
		ResponseError(c, CodeServerBusy)
		return
	}

	// 3. 返回响应
	ResponseSuccess(c, nil)
}

// LoginHandler
// @Summary 用户登录
// @Description 用户登录
// @Tags 用户相关接口
// @Accept application/json
// @Produce application/json
// @Param user body models.ParamLogin true "登陆参数：账号、密码（均必填）"
// @Success 200 {object} _ResponseUserLogin
// @Router /api/v1/login [post]
func LoginHandler(c *gin.Context) {
	// 1. 获取参数和参数校验
	p := new(models.ParamLogin)
	if err := c.ShouldBindJSON(p); err != nil {
		// JSON 参数请求有误，直接返回响应
		zap.L().Error("Login with invalid param: ", zap.Error(err))

		// 判断 errs 是不是 validator.ValidatorErrors 类型
		errs, ok := err.(validator.ValidationErrors)
		if !ok {
			ResponseError(c, CodeInvalidParam)
			return
		}

		// 返回带信息的错误 全局翻译器翻译后去除无用结构体名
		ResponseErrorWithMsg(c, CodeInvalidParam, removeTopStruct(errs.Translate(trans)))
	}
	// 2. 业务处理
	user, err := logic.Login(p)
	if err != nil {
		zap.L().Error("logic.login failed", zap.String("username", p.Username), zap.Error(err))
		if errors.Is(err, mysql.ErrorUserNotExist) {
			ResponseError(c, CodeUserNotExist)
			return
		}
		ResponseError(c, CodeInvalidPassword)
		return
	}

	// 3. 返回响应
	ResponseSuccess(c, gin.H{
		"user_id":       fmt.Sprintf("%d", user.UserID),
		"user_name":     user.Username,
		"access_token":  user.Token,
		"refresh_token": user.RefreshToken,
	})
}

// RefreshHandler
// @Summary 刷新令牌
// @Description 用 refresh token 换发新的 access + refresh 双令牌（轮换机制）
// @Tags 用户相关接口
// @Accept application/json
// @Produce application/json
// @Param body body models.ParamRefresh true "刷新令牌参数"
// @Success 200 {object} _ResponseUserLogin
// @Router /api/v1/refresh [post]
func RefreshHandler(c *gin.Context) {
	// 1. 获取参数和参数校验
	p := new(models.ParamRefresh)
	if err := c.ShouldBindJSON(p); err != nil {
		ResponseError(c, CodeInvalidParam)
		return
	}

	// 2. 解析并校验 refresh token（必须是 refresh 类型）
	mc, err := jwt.ParseToken(p.RefreshToken)
	if err != nil || mc.TokenType != jwt.TokenTypeRefresh {
		ResponseError(c, CodeInvalidToken)
		return
	}

	// 3. 换发新双令牌（校验 Redis 一致性，防重放 + 单端登录）
	accessToken, refreshToken, err := logic.RefreshTokens(mc.UserID, mc.Username, p.RefreshToken)
	if err != nil {
		ResponseError(c, CodeInvalidToken)
		return
	}

	// 4. 返回响应
	ResponseSuccess(c, gin.H{
		"access_token":  accessToken,
		"refresh_token": refreshToken,
	})
}

// LogoutHandler
// @Summary 用户登出
// @Description 用户登出，撤销 Redis 中保存的登录令牌，使其立即失效
// @Tags 用户相关接口
// @Accept application/json
// @Produce application/json
// @Param Authorization header string true "Bearer 用户 token 令牌"
// @Security ApiKeyAuth
// @Success 200 {object} _ResponseCommon
// @Router /api/v1/logout [post]
func LogoutHandler(c *gin.Context) {
	// 1. 获取当前登录用户
	userID, err := GetCurrentUser(c)
	if err != nil {
		ResponseError(c, CodeNeedLogin)
		return
	}
	// 2. 删除 Redis 中保存的登录令牌（幂等，重复登出也返回成功）
	if err := logic.Logout(userID); err != nil {
		zap.L().Error("logic.Logout failed", zap.Int64("user_id", userID), zap.Error(err))
		ResponseError(c, CodeServerBusy)
		return
	}
	// 3. 返回成功
	ResponseSuccess(c, nil)
}

// UserProfileHandler 获取指定用户的个人资料
// @Summary 获取用户个人资料
// @Description 根据路径中的用户 ID 获取用户个人资料
// @Tags 用户相关接口
// @Accept application/json
// @Produce application/json
// @Param Authorization header string true "Bearer 用户 token 令牌"
// @Param id path int true "用户ID"
// @Security ApiKeyAuth
// @Success 200 {object} _ResponseCommon
// @Router /api/v1/user/{id} [get]
func UserProfileHandler(c *gin.Context) {
	userID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		ResponseError(c, CodeInvalidParam)
		return
	}
	p, err := logic.GetUserProfile(userID)
	if err != nil {
		zap.L().Error("logic.GetUserProfile failed", zap.Error(err))
		if errors.Is(err, mysql.ErrorUserNotExist) {
			ResponseError(c, CodeUserNotExist)
			return
		}
		ResponseError(c, CodeServerBusy)
		return
	}
	ResponseSuccess(c, p)
}

// UpdateProfileHandler
// @Summary 更新用户个人资料
// @Description 更新用户个人资料
// @Tags 用户相关接口
// @Accept application/json
// @Produce application/json
// @Param Authorization header string true "Bearer 用户 token 令牌"
// @Security ApiKeyAuth
// @Success 200 {object} _ResponseCommon
// @Router /api/v1/profile [put]
func UpdateProfileHandler(c *gin.Context) {
	userID, err := GetCurrentUser(c)
	if err != nil {
		ResponseError(c, CodeNeedLogin)
		return
	}
	p := new(models.ParamUpdateUserProfile)
	if err := c.ShouldBindJSON(p); err != nil {
		ResponseError(c, CodeInvalidParam)
		return
	}
	if err := logic.UpdateUserProfile(userID, p); err != nil {
		zap.L().Error("logic.UpdateUserProfile failed", zap.Error(err))
		ResponseError(c, CodeServerBusy)
		return
	}
	ResponseSuccess(c, nil)
}

// GetUserPostsHandler 获取指定用户发布的帖子
// @Summary 获取用户发布的帖子
// @Description 分页获取指定用户发布的帖子列表
// @Tags 用户相关接口
// @Accept application/json
// @Produce application/json
// @Param Authorization header string true "Bearer 用户 token 令牌"
// @Param id path int true "用户ID"
// @Param page query int false "页码，默认1"
// @Param size query int false "页容量，默认10"
// @Security ApiKeyAuth
// @Success 200 {object} controller.ResponseData{data=[]models.ApiPostDetail}
// @Router /api/v1/user/{id}/posts [get]
func GetUserPostsHandler(c *gin.Context) {
	userID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		ResponseError(c, CodeInvalidParam)
		return
	}
	page, size := GetPageInfo(c)
	data, err := logic.GetUserPosts(userID, page, size)
	if err != nil {
		zap.L().Error("logic.GetUserPosts failed", zap.Error(err))
		ResponseError(c, CodeServerBusy)
		return
	}
	ResponseSuccess(c, data)
}

// GetUserCollectedPostsHandler 获取用户收藏的帖子（仅本人可见）
// @Summary 获取用户收藏的帖子
// @Description 分页获取当前登录用户收藏的帖子列表
// @Tags 用户相关接口
// @Accept application/json
// @Produce application/json
// @Param Authorization header string true "Bearer 用户 token 令牌"
// @Param id path int true "用户ID"
// @Param page query int false "页码，默认1"
// @Param size query int false "页容量，默认10"
// @Security ApiKeyAuth
// @Success 200 {object} controller.ResponseData{data=[]models.ApiPostDetail}
// @Router /api/v1/user/{id}/collections [get]
func GetUserCollectedPostsHandler(c *gin.Context) {
	userID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		ResponseError(c, CodeInvalidParam)
		return
	}
	currentID, err := GetCurrentUser(c)
	if err != nil || currentID != userID {
		ResponseSuccess(c, make([]*models.ApiPostDetail, 0))
		return
	}
	page, size := GetPageInfo(c)
	data, err := logic.GetUserCollectedPosts(userID, page, size)
	if err != nil {
		zap.L().Error("logic.GetUserCollectedPosts failed", zap.Error(err))
		ResponseError(c, CodeServerBusy)
		return
	}
	ResponseSuccess(c, data)
}

// GetUserLikedPostsHandler 获取用户点赞的帖子（仅本人可见）
// @Summary 获取用户点赞的帖子
// @Description 分页获取当前登录用户点赞的帖子列表
// @Tags 用户相关接口
// @Accept application/json
// @Produce application/json
// @Param Authorization header string true "Bearer 用户 token 令牌"
// @Param id path int true "用户ID"
// @Param page query int false "页码，默认1"
// @Param size query int false "页容量，默认10"
// @Security ApiKeyAuth
// @Success 200 {object} controller.ResponseData{data=[]models.ApiPostDetail}
// @Router /api/v1/user/{id}/likes [get]
func GetUserLikedPostsHandler(c *gin.Context) {
	userID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		ResponseError(c, CodeInvalidParam)
		return
	}
	currentID, err := GetCurrentUser(c)
	if err != nil || currentID != userID {
		ResponseSuccess(c, make([]*models.ApiPostDetail, 0))
		return
	}
	page, size := GetPageInfo(c)
	data, err := logic.GetUserLikedPosts(userID, page, size)
	if err != nil {
		zap.L().Error("logic.GetUserLikedPosts failed", zap.Error(err))
		ResponseError(c, CodeServerBusy)
		return
	}
	ResponseSuccess(c, data)
}