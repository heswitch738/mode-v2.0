package logic

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync"

	"mode-v2/common/jwt"
	"mode-v2/service/member/internal/model"
	"mode-v2/service/member/internal/svc"

	"gorm.io/gorm"
)

type MemberLogic struct {
	svc *svc.ServiceContext
}

func NewMemberLogic(svc *svc.ServiceContext) *MemberLogic {
	return &MemberLogic{svc: svc}
}

type CreateMemberReq struct {
	Name     string  `json:"name"`
	Phone    string  `json:"phone"`
	Gender   int8    `json:"gender"`
	Birthday string  `json:"birthday"`
	Level    int     `json:"level"`
	Remark   string  `json:"remark"`
}

type UpdateMemberReq struct {
	Name     *string  `json:"name"`
	Phone    *string  `json:"phone"`
	Gender   *int8    `json:"gender"`
	Birthday *string  `json:"birthday"`
	Level    *int     `json:"level"`
	Status   *int8    `json:"status"`
	Remark   *string  `json:"remark"`
}

type RechargeReq struct {
	Amount float64 `json:"amount"`
	Remark string  `json:"remark"`
}

func (l *MemberLogic) ListMembers(shopID int64, keyword string, level int, page, pageSize int) ([]model.Member, int64, error) {
	var members []model.Member
	var total int64

	query := l.svc.DB.Where("shop_id = ?", shopID)
	if keyword != "" {
		query = query.Where("name LIKE ? OR phone LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	if level > 0 {
		query = query.Where("level = ?", level)
	}

	query.Model(&model.Member{}).Count(&total)
	err := query.Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&members).Error
	return members, total, err
}

func (l *MemberLogic) GetMember(id int64) (*model.Member, error) {
	var member model.Member
	err := l.svc.DB.First(&member, id).Error
	return &member, err
}

func (l *MemberLogic) CreateMember(shopID int64, req *CreateMemberReq) (*model.Member, error) {
	member := &model.Member{
		ShopID:   shopID,
		Name:     req.Name,
		Phone:    req.Phone,
		Gender:   req.Gender,
		Birthday: req.Birthday,
		Level:    req.Level,
		Remark:   req.Remark,
	}
	if member.Level == 0 {
		member.Level = 1
	}
	err := l.svc.DB.Create(member).Error
	return member, err
}

func (l *MemberLogic) UpdateMember(id int64, req *UpdateMemberReq) error {
	updates := map[string]interface{}{}
	if req.Name != nil {
		updates["name"] = *req.Name
	}
	if req.Phone != nil {
		updates["phone"] = *req.Phone
	}
	if req.Gender != nil {
		updates["gender"] = *req.Gender
	}
	if req.Birthday != nil {
		updates["birthday"] = *req.Birthday
	}
	if req.Level != nil {
		updates["level"] = *req.Level
	}
	if req.Status != nil {
		updates["status"] = *req.Status
	}
	if req.Remark != nil {
		updates["remark"] = *req.Remark
	}
	return l.svc.DB.Model(&model.Member{}).Where("id = ?", id).Updates(updates).Error
}

func (l *MemberLogic) DeleteMember(id int64) error {
	return l.svc.DB.Delete(&model.Member{}, id).Error
}

func (l *MemberLogic) Recharge(id int64, req *RechargeReq) error {
	return l.svc.DB.Transaction(func(tx *gorm.DB) error {
		var member model.Member
		if err := tx.First(&member, id).Error; err != nil {
			return err
		}
		return tx.Model(&member).Updates(map[string]interface{}{
			"balance": gorm.Expr("balance + ?", req.Amount),
		}).Error
	})
}

func (l *MemberLogic) AddPoints(id int64, points int) error {
	return l.svc.DB.Model(&model.Member{}).Where("id = ?", id).
		Update("points", gorm.Expr("points + ?", points)).Error
}

// CustomerLoginReq 顾客登录请求
type CustomerLoginReq struct {
	Phone  string `json:"phone"`
	ShopID int64  `json:"shop_id"`
}

// CustomerLoginResp 顾客登录响应
type CustomerLoginResp struct {
	Token    string  `json:"token"`
	MemberID int64   `json:"member_id"`
	Name     string  `json:"name"`
	Phone    string  `json:"phone"`
	Level    int     `json:"level"`
	Points   int     `json:"points"`
	Balance  float64 `json:"balance"`
}

// CustomerLogin 顾客手机号登录（不存在则自动注册）
func (l *MemberLogic) CustomerLogin(req *CustomerLoginReq) (*CustomerLoginResp, error) {
	if req.Phone == "" {
		return nil, errors.New("手机号不能为空")
	}
	shopID := req.ShopID
	if shopID == 0 {
		shopID = 1
	}

	var member model.Member
	err := l.svc.DB.Where("shop_id = ? AND phone = ?", shopID, req.Phone).First(&member).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		// 自动注册
		member = model.Member{
			ShopID: shopID,
			Name:   "顾客",
			Phone:  req.Phone,
			Level:  1,
			Status: 1,
		}
		if err := l.svc.DB.Create(&member).Error; err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	}

	// 生成顾客 JWT token（role=customer, userID=memberID）
	token, err := jwt.GenerateToken(
		l.svc.Config.JwtAuth.Secret,
		member.ID,
		member.ShopID,
		"customer",
		l.svc.Config.JwtAuth.Expire,
	)
	if err != nil {
		return nil, err
	}

	return &CustomerLoginResp{
		Token:    token,
		MemberID: member.ID,
		Name:     member.Name,
		Phone:    member.Phone,
		Level:    member.Level,
		Points:   member.Points,
		Balance:  member.Balance,
	}, nil
}

// CustomerProfile 顾客个人信息
func (l *MemberLogic) CustomerProfile(memberID int64) (*model.Member, error) {
	var member model.Member
	err := l.svc.DB.First(&member, memberID).Error
	return &member, err
}

// --- 微信小程序登录 ---

// wxSessionStore 临时存储微信 session_key（MVP 阶段用内存，生产应换 Redis）
var wxSessionStore = struct {
	sync.RWMutex
	m map[string]string // openid -> session_key
}{m: make(map[string]string)}

type WxLoginReq struct {
	Code   string `json:"code"`
	ShopID int64  `json:"shop_id"`
}

type WxLoginResp struct {
	OpenID string `json:"openid"`
}

type WxPhoneReq struct {
	OpenID    string `json:"openid"`
	Code      string `json:"code"`
	Encrypted string `json:"encrypted_data"`
	IV        string `json:"iv"`
	ShopID    int64  `json:"shop_id"`
}

// WxLogin 微信 code 换 openid + session_key
func (l *MemberLogic) WxLogin(req *WxLoginReq) (*WxLoginResp, error) {
	if req.Code == "" {
		return nil, errors.New("code 不能为空")
	}
	appID := l.svc.Config.WxMini.AppID
	appSecret := l.svc.Config.WxMini.AppSecret
	if appID == "" || appSecret == "" {
		return nil, errors.New("微信小程序未配置")
	}

	url := fmt.Sprintf("https://api.weixin.qq.com/sns/jscode2session?appid=%s&secret=%s&js_code=%s&grant_type=authorization_code", appID, appSecret, req.Code)
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("请求微信接口失败: %v", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	var result struct {
		OpenID     string `json:"openid"`
		SessionKey string `json:"session_key"`
		ErrCode    int    `json:"errcode"`
		ErrMsg     string `json:"errmsg"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("解析微信响应失败: %v", err)
	}
	if result.ErrCode != 0 {
		return nil, fmt.Errorf("微信登录失败: %s", result.ErrMsg)
	}

	// 存储 session_key
	wxSessionStore.Lock()
	wxSessionStore.m[result.OpenID] = result.SessionKey
	wxSessionStore.Unlock()

	return &WxLoginResp{OpenID: result.OpenID}, nil
}

// WxPhone 微信手机号解密登录
func (l *MemberLogic) WxPhone(req *WxPhoneReq) (*CustomerLoginResp, error) {
	if req.OpenID == "" || req.Encrypted == "" || req.IV == "" {
		return nil, errors.New("参数不完整")
	}

	// 获取 session_key
	wxSessionStore.RLock()
	sessionKey, ok := wxSessionStore.m[req.OpenID]
	wxSessionStore.RUnlock()
	if !ok {
		return nil, errors.New("会话已过期，请重新登录")
	}

	// 解密手机号
	phone, err := wxDecryptPhone(sessionKey, req.Encrypted, req.IV)
	if err != nil {
		return nil, fmt.Errorf("解密手机号失败: %v", err)
	}

	// 清除 session_key（一次性使用）
	wxSessionStore.Lock()
	delete(wxSessionStore.m, req.OpenID)
	wxSessionStore.Unlock()

	// 用手机号登录/注册
	shopID := req.ShopID
	if shopID == 0 {
		shopID = 1
	}

	var member model.Member
	err = l.svc.DB.Where("shop_id = ? AND phone = ?", shopID, phone).First(&member).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		member = model.Member{
			ShopID: shopID,
			Name:   "顾客",
			Phone:  phone,
			Level:  1,
			Status: 1,
		}
		if err := l.svc.DB.Create(&member).Error; err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	}

	// 生成 JWT
	token, err := jwt.GenerateToken(
		l.svc.Config.JwtAuth.Secret,
		member.ID,
		member.ShopID,
		"customer",
		l.svc.Config.JwtAuth.Expire,
	)
	if err != nil {
		return nil, err
	}

	return &CustomerLoginResp{
		Token:    token,
		MemberID: member.ID,
		Name:     member.Name,
		Phone:    member.Phone,
		Level:    member.Level,
		Points:   member.Points,
		Balance:  member.Balance,
	}, nil
}

// wxDecryptPhone 解密微信手机号（AES-128-CBC + PKCS#7）
func wxDecryptPhone(sessionKey, encryptedData, iv string) (string, error) {
	key, err := base64.StdEncoding.DecodeString(sessionKey)
	if err != nil {
		return "", err
	}
	ciphertext, err := base64.StdEncoding.DecodeString(encryptedData)
	if err != nil {
		return "", err
	}
	ivBytes, err := base64.StdEncoding.DecodeString(iv)
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	if len(ciphertext)%aes.BlockSize != 0 {
		return "", errors.New("ciphertext is not a multiple of the block size")
	}

	mode := cipher.NewCBCDecrypter(block, ivBytes)
	plaintext := make([]byte, len(ciphertext))
	mode.CryptBlocks(plaintext, ciphertext)

	// PKCS#7 unpadding
	if len(plaintext) == 0 {
		return "", errors.New("empty plaintext")
	}
	pad := int(plaintext[len(plaintext)-1])
	if pad < 1 || pad > aes.BlockSize {
		return "", errors.New("invalid padding")
	}
	plaintext = plaintext[:len(plaintext)-pad]

	var result struct {
		PhoneNumber string `json:"phoneNumber"`
	}
	if err := json.Unmarshal(plaintext, &result); err != nil {
		return "", fmt.Errorf("解析手机号失败: %v", err)
	}
	if result.PhoneNumber == "" {
		return "", errors.New("未获取到手机号")
	}
	return result.PhoneNumber, nil
}
