package service

import (
	"errors"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"server/app/global"
	"server/app/models/dbm"
	"server/app/models/request"
	"server/app/utils"
	"strconv"
)

type KaClass struct {
	db *gorm.DB
	c  *gin.Context
}

// NewKaClass 创建 KaClass 实例
func NewKaClass(c *gin.Context, db *gorm.DB) *KaClass {
	return &KaClass{
		db: db,
		c:  c,
	}
}

// 增
func (s *KaClass) Create(请求 *dbm.DB_KaClass) (row int64, err error) {

	if 请求.Id > 0 {
		return 0, errors.New("添加用户不能有id值")
	}
	if 请求.AppId < 10000 {
		return 0, errors.New("AppId错误")
	}
	if 请求.Name == "" {
		return 0, errors.New("卡类名称不能为空")
	}

	if 请求.KaLength-len(请求.Prefix) < 10 {
		return 0, errors.New(`制卡可随机字符长度小于10,请增加卡长度或减少前缀长度`)
	}

	if 请求.VipNumber < 0 || 请求.VipTime < 0 || 请求.InviteCount < 0 || 请求.Num < 0 {
		return 0, errors.New(`时间点数积分次数值不能为为负数`)
	}

	if 请求.Money < -1 || 请求.AgentMoney < -1 {
		return 0, errors.New(`售价值不能为小于-1`)
	}
	tx := s.db.Model(dbm.DB_KaClass{}).Create(请求)
	return tx.RowsAffected, tx.Error
}
func (s *KaClass) Info(id int) (info dbm.DB_KaClass, err error) {
	tx := s.db.Model(dbm.DB_KaClass{}).Where("Id = ?", id).First(&info)
	if tx.Error != nil {
		err = tx.Error
	}
	return
}
func (s *KaClass) Infos(where map[string]interface{}) (info []dbm.DB_KaClass, err error) {
	tx := s.db.Model(dbm.DB_KaClass{}).Where(where).Find(&info)
	if tx.Error != nil {
		err = tx.Error
	}
	return
}
func (s *KaClass) Update(Id int, 数据 map[string]interface{}) (row int64, err error) {

	tx := s.db.Model(dbm.DB_KaClass{}).Where("Id = ?", Id).Updates(&数据)
	return tx.RowsAffected, tx.Error
}

// 改
func (s *KaClass) UpdateMap(Id []int, data map[string]interface{}) (row int64, err error) {
	var total int64
	for i := 0; i < len(Id); i += batchSize {
		end := i + batchSize
		if end > len(Id) {
			end = len(Id)
		}
		tx := s.db.Model(dbm.DB_KaClass{}).Where("id in ?", Id[i:end]).Updates(data)
		if tx.Error != nil {
			return total, tx.Error
		}
		total += tx.RowsAffected
	}
	return total, nil
}

// 获取列表
func (s *KaClass) GetList(请求 request.List, AppId int, ids []int) (int64, []dbm.DB_KaClass, error) {

	局_DB := s.db.Model(dbm.DB_KaClass{})
	//直接限制代理ids
	if len(ids) > 0 {
		局_DB.Where("Id in (?)", ids)
	}

	if AppId > 0 {
		局_DB.Where("AppId = ?", AppId)
	}

	if 请求.Keywords != "" {
		switch 请求.Type {
		case 1: //id
			局_DB.Where("Id = ?", 请求.Keywords)
		case 2: //用户名
			局_DB.Where("Name LIKE ? ", "%"+请求.Keywords+"%")
		}
	}
	var 总数 int64
	//Count(&总数) 必须放在where 后面 不然值会被清0
	if 请求.Count > 500000 { //如果数据大于50万 直接使用,不重新查询了 优化速度
		总数 = 请求.Count
	} else {
		局_DB.Count(&总数)
	}
	//处理排序
	switch 请求.Order {
	default:
		局_DB.Order("Id ASC")
	case 2:
		局_DB.Order("Id DESC")
	}
	var 局_数组 []dbm.DB_KaClass
	err := 局_DB.Limit(请求.Size).Offset((请求.Page - 1) * 请求.Size).Find(&局_数组).Error
	if err != nil {
		global.GVA_LOG.Println(utils.Q取包名结构体方法(s) + ":" + err.Error())
	}
	return 总数, 局_数组, err
}

// Delete 按Id数组删除卡类
func (s *KaClass) Delete(Ids []int) (int64, error) {
	tx := s.db.Model(dbm.DB_KaClass{}).Where("Id IN ?", Ids).Delete("")
	return tx.RowsAffected, tx.Error
}

// GetListAll 按AppId获取全部卡类（不分页）
func (s *KaClass) GetListAll(AppId int) ([]dbm.DB_KaClass, error) {
	var list []dbm.DB_KaClass
	err := s.db.Model(dbm.DB_KaClass{}).Where("AppId = ?", AppId).Find(&list).Error
	return list, err
}

// IsIdExists 卡类Id是否存在
func (s *KaClass) IsIdExists(id int) bool {
	var 局_id int64
	s.db.Model(dbm.DB_KaClass{}).Select("id").Where("Id = ?", id).Take(&局_id)
	return 局_id > 0
}

// KaClassId是否存在 卡类Id是否存在
func (s *KaClass) KaClassId是否存在(id int) bool {
	var Count int64
	result := s.db.Model(dbm.DB_KaClass{}).Select("1").Where("Id=?", id).First(&Count)
	return result.Error == nil
}

// KaName取map列表String 按Appid取卡类id->名称的map列表(string键)
func (s *KaClass) KaName取map列表String(Appid int) map[string]string {

	var DB_KaClass []dbm.DB_KaClass
	var 总数 int64
	_ = s.db.Model(dbm.DB_KaClass{}).Select("Id", "Name").Where("Appid=?", Appid).Count(&总数).Find(&DB_KaClass).Error
	var AppName = make(map[string]string, 总数)

	//吧 id 和 app名字 放入map
	for 索引 := range DB_KaClass {
		AppName[strconv.Itoa(int(DB_KaClass[索引].Id))] = DB_KaClass[索引].Name
	}
	return AppName
}

// KaName取map列表Int 按Appid取卡类id->名称的map列表(int键)
func (s *KaClass) KaName取map列表Int(Appid int) map[int]string {

	var DB_KaClass []dbm.DB_KaClass
	var 总数 int64
	_ = s.db.Model(dbm.DB_KaClass{}).Select("Id", "Name").Where("Appid=?", Appid).Count(&总数).Find(&DB_KaClass).Error
	var AppName = make(map[int]string, 总数)

	//吧 id 和 app名字 放入map
	for 索引 := range DB_KaClass {
		AppName[int(DB_KaClass[索引].Id)] = DB_KaClass[索引].Name
	}
	return AppName
}

// KaClass取可购买卡类列表 按Appid取可购买卡类列表(Money>0)
func (s *KaClass) KaClass取可购买卡类列表(Appid int) []dbm.DB_KaClass {

	var DB_KaClass []dbm.DB_KaClass
	_ = s.db.Model(dbm.DB_KaClass{}).Where("Appid=?", Appid).Where("Money>0").Find(&DB_KaClass).Error
	return DB_KaClass
}

// KaClass取详细信息 按id取卡类详细信息
func (s *KaClass) KaClass取详细信息(id int) (dbm.DB_KaClass, error) {

	var KaClass详细信息 dbm.DB_KaClass

	err := s.db.Model(dbm.DB_KaClass{}).Where("Id=?", id).First(&KaClass详细信息).Error

	return KaClass详细信息, err
}

// Id取详细信息_数组 按id数组取卡类详细信息数组
func (s *KaClass) Id取详细信息_数组(id []int) ([]dbm.DB_KaClass, error) {

	var KaClass详细信息 = make([]dbm.DB_KaClass, 0, len(id))

	err := s.db.Model(dbm.DB_KaClass{}).Where("Id IN ?", id).Find(&KaClass详细信息).Error

	return KaClass详细信息, err
}

// KaClass取map列表Int 按AppId取卡类id->名称的map列表(int键)
func (s *KaClass) KaClass取map列表Int(AppId int) map[int]string {

	var DB_KaClass []dbm.DB_KaClass
	var 总数 int64
	_ = s.db.Model(dbm.DB_KaClass{}).Select("Id", "Name").Where("AppId=?", AppId).Count(&总数).Find(&DB_KaClass).Error
	var AppName = make(map[int]string, 总数)

	//吧 id 和 app名字 放入map
	for 索引 := range DB_KaClass {
		AppName[DB_KaClass[索引].Id] = DB_KaClass[索引].Name
	}
	return AppName
}

// KaClass取map列表String 按AppId取卡类id->名称的map列表(string键)
func (s *KaClass) KaClass取map列表String(AppId int) map[string]string {

	var DB_KaClass []dbm.DB_KaClass
	var 总数 int64
	_ = s.db.Model(dbm.DB_KaClass{}).Select("Id", "Name").Where("AppId=?", AppId).Count(&总数).Find(&DB_KaClass).Error
	var AppName = make(map[string]string, 总数)

	//吧 id 和 app名字 放入map
	for 索引 := range DB_KaClass {
		AppName[strconv.Itoa(DB_KaClass[索引].Id)] = DB_KaClass[索引].Name
	}
	return AppName
}

// Id取Name 按卡类id取卡类名称
func (s *KaClass) Id取Name(卡类id int) (Name string) {
	_ = s.db.Model(dbm.DB_KaClass{}).Select("Name").Where("Id=?", 卡类id).First(&Name).Error
	return Name
}
