package logic

import (
	"encoding/json"
	"fmt"
	"time"

	"mode-v2/common/jwt"
	"mode-v2/service/user/internal/model"
	"mode-v2/service/user/internal/svc"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserLogic struct {
	svc *svc.ServiceContext
}

func NewUserLogic(svc *svc.ServiceContext) *UserLogic {
	return &UserLogic{svc: svc}
}

// --- Request DTOs ---

type LoginReq struct {
	Username    string `json:"username"`
	Password    string `json:"password"`
	CaptchaID   string `json:"captcha_id"`
	CaptchaCode string `json:"captcha_code"`
}

type RegisterReq struct {
	Username    string `json:"username"`
	Password    string `json:"password"`
	RealName    string `json:"real_name"`
	Phone       string `json:"phone"`
	CaptchaID   string `json:"captcha_id"`
	CaptchaCode string `json:"captcha_code"`
}

type CreateUserReq struct {
	Username string `json:"username"`
	Password string `json:"password"`
	RealName string `json:"real_name"`
	Phone    string `json:"phone"`
	Role     string `json:"role"`
}

type UpdateUserReq struct {
	RealName *string `json:"real_name"`
	Phone    *string `json:"phone"`
	Role     *string `json:"role"`
	Status   *int8   `json:"status"`
}

type ChangePasswordReq struct {
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password"`
}

// --- Login ---

func (l *UserLogic) Login(req *LoginReq, jwtSecret string, jwtExpire int) (map[string]interface{}, error) {
	var user model.User
	err := l.svc.DB.Where("username = ? AND status = 1", req.Username).First(&user).Error
	if err != nil {
		return nil, fmt.Errorf("用户名或密码错误")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, fmt.Errorf("用户名或密码错误")
	}

	// 更新最后登录时间
	now := time.Now()
	l.svc.DB.Model(&user).Update("last_login_at", now)

	// 生成 token
	token, err := jwt.GenerateToken(jwtSecret, user.ID, user.ShopID, user.Role, jwtExpire)
	if err != nil {
		return nil, fmt.Errorf("生成token失败")
	}

	return map[string]interface{}{
		"token":     token,
		"user_id":   user.ID,
		"shop_id":   user.ShopID,
		"role":      user.Role,
		"real_name": user.RealName,
		"username":  user.Username,
	}, nil
}

// --- Register ---

func (l *UserLogic) Register(shopID int64, req *RegisterReq) (map[string]interface{}, error) {
	var count int64
	l.svc.DB.Model(&model.User{}).Where("username = ?", req.Username).Count(&count)
	if count > 0 {
		return nil, fmt.Errorf("用户名已存在")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("密码加密失败")
	}

	user := &model.User{
		ShopID:   shopID,
		Username: req.Username,
		Password: string(hash),
		RealName: req.RealName,
		Phone:    req.Phone,
		Role:     "waiter",
		Status:   1,
	}

	if err := l.svc.DB.Create(user).Error; err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"user_id":   user.ID,
		"username":  user.Username,
		"real_name": user.RealName,
		"role":      user.Role,
	}, nil
}

// --- Profile ---

func (l *UserLogic) GetProfile(userID int64) (*model.User, error) {
	var user model.User
	err := l.svc.DB.Where("id = ?", userID).First(&user).Error
	return &user, err
}

// --- User CRUD ---

func (l *UserLogic) ListUsers(shopID int64, page, pageSize int) ([]model.User, int64, error) {
	var users []model.User
	var total int64

	query := l.svc.DB.Model(&model.User{}).Where("shop_id = ?", shopID)
	query.Count(&total)

	err := query.Order("id ASC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&users).Error

	return users, total, err
}

func (l *UserLogic) CreateUser(shopID int64, req *CreateUserReq) (*model.User, error) {
	// 检查用户名是否已存在
	var count int64
	l.svc.DB.Model(&model.User{}).Where("username = ?", req.Username).Count(&count)
	if count > 0 {
		return nil, fmt.Errorf("用户名已存在")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("密码加密失败")
	}

	user := &model.User{
		ShopID:   shopID,
		Username: req.Username,
		Password: string(hash),
		RealName: req.RealName,
		Phone:    req.Phone,
		Role:     req.Role,
		Status:   1,
	}
	if user.Role == "" {
		user.Role = "waiter"
	}

	if err := l.svc.DB.Create(user).Error; err != nil {
		return nil, err
	}
	return user, nil
}

func (l *UserLogic) UpdateUser(id int64, req *UpdateUserReq) error {
	updates := map[string]interface{}{}
	if req.RealName != nil {
		updates["real_name"] = *req.RealName
	}
	if req.Phone != nil {
		updates["phone"] = *req.Phone
	}
	if req.Role != nil {
		updates["role"] = *req.Role
	}
	if req.Status != nil {
		updates["status"] = *req.Status
	}
	return l.svc.DB.Model(&model.User{}).Where("id = ?", id).Updates(updates).Error
}

func (l *UserLogic) DeleteUser(id int64) error {
	return l.svc.DB.Where("id = ?", id).Delete(&model.User{}).Error
}

func (l *UserLogic) ChangePassword(id int64, req *ChangePasswordReq) error {
	var user model.User
	if err := l.svc.DB.Where("id = ?", id).First(&user).Error; err != nil {
		return fmt.Errorf("用户不存在")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.OldPassword)); err != nil {
		return fmt.Errorf("原密码错误")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("密码加密失败")
	}

	return l.svc.DB.Model(&user).Update("password", string(hash)).Error
}

// --- Permissions ---

func (l *UserLogic) GetPermissions(shopID int64, role string) ([]string, error) {
	var perms []model.RolePermission
	err := l.svc.DB.Where("shop_id = ? AND role = ?", shopID, role).Find(&perms).Error
	if err != nil {
		return nil, err
	}
	paths := make([]string, len(perms))
	for i, p := range perms {
		paths[i] = p.MenuPath
	}
	return paths, nil
}

func (l *UserLogic) SetPermissions(shopID int64, role string, menuPaths []string) error {
	return l.svc.DB.Transaction(func(tx *gorm.DB) error {
		// 删除旧权限
		if err := tx.Where("shop_id = ? AND role = ?", shopID, role).Delete(&model.RolePermission{}).Error; err != nil {
			return err
		}
		// 插入新权限
		for _, path := range menuPaths {
			perm := &model.RolePermission{
				ShopID:   shopID,
				Role:     role,
				MenuPath: path,
			}
			if err := tx.Create(perm).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (l *UserLogic) GetAllPermissions(shopID int64) (map[string][]string, error) {
	var perms []model.RolePermission
	err := l.svc.DB.Where("shop_id = ?", shopID).Find(&perms).Error
	if err != nil {
		return nil, err
	}
	result := make(map[string][]string)
	for _, p := range perms {
		result[p.Role] = append(result[p.Role], p.MenuPath)
	}
	return result, nil
}

// --- Settings ---

func (l *UserLogic) GetSetting(shopID int64, key string) (map[string]interface{}, error) {
	var setting model.ShopSetting
	err := l.svc.DB.Where("shop_id = ? AND `key` = ?", shopID, key).First(&setting).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var value map[string]interface{}
	if err := json.Unmarshal([]byte(setting.Value), &value); err != nil {
		return map[string]interface{}{"raw": setting.Value}, nil
	}
	return value, nil
}

func (l *UserLogic) SaveSetting(shopID int64, key string, value interface{}) error {
	jsonBytes, err := json.Marshal(value)
	if err != nil {
		return err
	}
	jsonStr := string(jsonBytes)

	var setting model.ShopSetting
	err = l.svc.DB.Where("shop_id = ? AND `key` = ?", shopID, key).First(&setting).Error
	if err == gorm.ErrRecordNotFound {
		setting = model.ShopSetting{
			ShopID: shopID,
			Key:    key,
			Value:  jsonStr,
		}
		return l.svc.DB.Create(&setting).Error
	}
	if err != nil {
		return err
	}
	return l.svc.DB.Model(&setting).Update("value", jsonStr).Error
}

// ========== 考勤管理 ==========

// ClockIn 签到
func (l *UserLogic) ClockIn(shopID, userID int64) error {
	today := time.Now().Format("2006-01-02")
	now := time.Now()

	var att model.Attendance
	err := l.svc.DB.Where("shop_id = ? AND user_id = ? AND date = ?", shopID, userID, today).First(&att).Error
	if err == nil && att.ClockIn != nil {
		return fmt.Errorf("今日已签到")
	}

	// 判断是否迟到（假设9:00为上班时间）
	status := int8(0)
	if now.Hour() > 9 || (now.Hour() == 9 && now.Minute() > 0) {
		status = 1 // 迟到
	}

	if err == gorm.ErrRecordNotFound {
		att = model.Attendance{
			ShopID:  shopID,
			UserID:  userID,
			Date:    today,
			ClockIn: &now,
			Status:  status,
		}
		return l.svc.DB.Create(&att).Error
	}
	return l.svc.DB.Model(&att).Updates(map[string]interface{}{"clock_in": now, "status": status}).Error
}

// ClockOut 签退
func (l *UserLogic) ClockOut(shopID, userID int64) error {
	today := time.Now().Format("2006-01-02")
	now := time.Now()

	var att model.Attendance
	if err := l.svc.DB.Where("shop_id = ? AND user_id = ? AND date = ?", shopID, userID, today).First(&att).Error; err != nil {
		return fmt.Errorf("今日未签到")
	}
	if att.ClockOut != nil {
		return fmt.Errorf("今日已签退")
	}

	// 判断是否早退（假设18:00为下班时间）
	status := att.Status
	if now.Hour() < 18 {
		if status == 0 {
			status = 2 // 早退
		}
	}

	return l.svc.DB.Model(&att).Updates(map[string]interface{}{"clock_out": now, "status": status}).Error
}

// ListAttendance 考勤记录
func (l *UserLogic) ListAttendance(shopID int64, userID int64, startDate, endDate string, page, pageSize int) ([]model.Attendance, int64, error) {
	var records []model.Attendance
	var total int64

	query := l.svc.DB.Model(&model.Attendance{}).Where("shop_id = ?", shopID)
	if userID > 0 {
		query = query.Where("user_id = ?", userID)
	}
	if startDate != "" {
		query = query.Where("date >= ?", startDate)
	}
	if endDate != "" {
		query = query.Where("date <= ?", endDate)
	}

	query.Count(&total)
	err := query.Preload("User").
		Order("date DESC, id DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).
		Find(&records).Error
	return records, total, err
}

// GetAttendanceSummary 考勤统计
func (l *UserLogic) GetAttendanceSummary(shopID int64, month string) ([]map[string]interface{}, error) {
	// month 格式: 2006-01
	startDate := month + "-01"
	endDate := month + "-31"

	type Summary struct {
		UserID    int64
		UserName  string
		Total     int64
		Normal    int64
		Late      int64
		Early     int64
		Absent    int64
		Leave     int64
	}

	var results []Summary
	err := l.svc.DB.Table("attendance a").
		Joins("LEFT JOIN user u ON u.id = a.user_id").
		Where("a.shop_id = ? AND a.date >= ? AND a.date <= ?", shopID, startDate, endDate).
		Select("a.user_id, u.real_name as user_name, COUNT(*) as total, "+
			"SUM(CASE WHEN a.status = 0 THEN 1 ELSE 0 END) as normal, "+
			"SUM(CASE WHEN a.status = 1 THEN 1 ELSE 0 END) as late, "+
			"SUM(CASE WHEN a.status = 2 THEN 1 ELSE 0 END) as early, "+
			"SUM(CASE WHEN a.status = 3 THEN 1 ELSE 0 END) as absent, "+
			"SUM(CASE WHEN a.status = 4 THEN 1 ELSE 0 END) as leave").
		Group("a.user_id, u.real_name").
		Scan(&results).Error
	if err != nil {
		return nil, err
	}

	list := make([]map[string]interface{}, len(results))
	for i, r := range results {
		list[i] = map[string]interface{}{
			"user_id":    r.UserID,
			"user_name":  r.UserName,
			"total":      r.Total,
			"normal":     r.Normal,
			"late":       r.Late,
			"early":      r.Early,
			"absent":     r.Absent,
			"leave":      r.Leave,
		}
	}
	return list, nil
}
