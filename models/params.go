package models

const (
	OrderTime  = "time"
	OrderScore = "score"
)

// 定义请求的参数结构体

// ParamSignUp 注册请求参数
type ParamSignUp struct {
	Username   string `json:"username" binding:"required"`
	Password   string `json:"password" binding:"required"`
	RePassword string `json:"re_password" binding:"required,eqfield=Password"`
}

// ParamLogin 登录请求参数
type ParamLogin struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// ParamRefresh 刷新令牌请求参数
type ParamRefresh struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// ParamVoteData 投票数据
type ParamVoteData struct {
	// UserID 从请求中获取当前的用户
	PostID    string `json:"post_id" binding:"required"`              // 帖子 ID
	Direction int8   `json:"direction,string" binding:"oneof=1 0 -1"` // 赞成票(1) 反对票(-1) 取消投票(0)
}

// ParamPostList 获取帖子列表 query string 参数  [GET]
type ParamPostList struct {
	CommunityID int64  `json:"community_id" form:"community_id"`   // 社区 ID (可以为空)
	Page        int64  `json:"page" form:"page"`                   // 页码
	Size        int64  `json:"size" form:"size"`                   // 每页数据量
	Order       string `json:"order" form:"order" example:"score"` // 排序依据
}

// ParamSearchPostList 搜索获取帖子列表  [GET]
type ParamSearchPostList struct {
	KeyWord		string `json:"key_word" form:"key_word" binding:"required"`
	Page        int64  `json:"page" form:"page"`                   // 页码
	Size        int64  `json:"size" form:"size"`                   // 每页数据量
}

// ParamCommunityPostList 按社区获取帖子列表 query string 参数  [GET]
type ParamFeedList struct {
	Cursor string `form:"cursor"`
	Size   int    `form:"size"`
}

// Post IDs are strings because Snowflake IDs exceed JavaScript's safe integer range.
type FeedImpressionRequest struct {
	PostIDs []string `json:"post_ids" binding:"required,min=1,max=50"`
}

//type ParamCommunityPostList struct {
//	*ParamPostList
//}

// ParamUpdateUserProfile 更新个人资料
type ParamUpdateUserProfile struct {
	Avatar string `json:"avatar" binding:"max=255"`
	Bio    string `json:"bio" binding:"max=255"`
}