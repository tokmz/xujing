package user

import "github.com/tokmz/qi/pkg/errors"

// 错误码定义（10000-10999 为用户模块错误码）
const (
	ErrCodeUsernameDuplicate = 10001 // 用户名已存在
	ErrCodeEmailDuplicate    = 10002 // 邮箱已存在
	ErrCodePhoneDuplicate    = 10003 // 手机号已存在
	ErrCodeUserNotFound      = 10004 // 用户不存在
	ErrCodePasswordEncrypt   = 10005 // 密码加密失败
	ErrCodeInvalidPassword   = 10006 // 密码格式不正确
	ErrCodeUserDisabled      = 10007 // 用户已禁用
	ErrCodeRoleNotFound      = 10008 // 角色不存在
)

var (
	// ErrUsernameDuplicate 用户名已存在
	ErrUsernameDuplicate = errors.New(ErrCodeUsernameDuplicate, "用户名已存在", 400)

	// ErrEmailDuplicate 邮箱已存在
	ErrEmailDuplicate = errors.New(ErrCodeEmailDuplicate, "邮箱已存在", 400)

	// ErrPhoneDuplicate 手机号已存在
	ErrPhoneDuplicate = errors.New(ErrCodePhoneDuplicate, "手机号已存在", 400)

	// ErrUserNotFound 用户不存在
	ErrUserNotFound = errors.New(ErrCodeUserNotFound, "用户不存在", 404)

	// ErrPasswordEncrypt 密码加密失败
	ErrPasswordEncrypt = errors.New(ErrCodePasswordEncrypt, "密码加密失败", 500)

	// ErrInvalidPassword 密码格式不正确
	ErrInvalidPassword = errors.New(ErrCodeInvalidPassword, "密码格式不正确", 400)

	// ErrUserDisabled 用户已禁用
	ErrUserDisabled = errors.New(ErrCodeUserDisabled, "用户已禁用", 403)

	// ErrRoleNotFound 角色不存在
	ErrRoleNotFound = errors.New(ErrCodeRoleNotFound, "角色不存在", 404)
)
