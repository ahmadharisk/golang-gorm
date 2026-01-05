package golang_gorm

import (
	"context"
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
)

func OpenConnection() *gorm.DB {
	dialect := postgres.Open("host=localhost user=dbUser dbname=belajar_golang_gorm port=5432 sslmode=disable")
	db, err := gorm.Open(dialect, &gorm.Config{
		TranslateError: true,                                // mengubah error database menjadi error gorm untuk siap digunakan di error handling
		Logger:         logger.Default.LogMode(logger.Info), // belajar logger di gorm
	})
	if err != nil {
		panic(err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		panic(err)
	}

	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)
	sqlDB.SetConnMaxIdleTime(5 * time.Minute)

	return db
}

var db = OpenConnection()

func TestOpenConnection(t *testing.T) {
	assert.NotNil(t, db)
}

func TestExecuteSQL(t *testing.T) {
	err := db.Exec("insert into sample (id, name) values (?, ?)", "1", "Peppo").Error
	assert.Nil(t, err)

	err = db.Exec("insert into sample (id, name) values (?, ?)", "2", "Silpiana").Error
	assert.Nil(t, err)

	err = db.Exec("insert into sample (id, name) values (?, ?)", "3", "Suv").Error
	assert.Nil(t, err)

	err = db.Exec("insert into sample (id, name) values (?, ?)", "4", "Bec").Error
	assert.Nil(t, err)
}

type Sample struct {
	Id   string
	Name string
}

func TestRawQuery(t *testing.T) {
	var sample Sample
	err := db.Raw("select id, name from sample").Scan(&sample).Error
	assert.Nil(t, err)
	assert.Equal(t, "Peppo", sample.Name)

	var samples []Sample
	err = db.Raw("select id, name from sample").Scan(&samples).Error
	assert.Nil(t, err)
	assert.Equal(t, 4, len(samples))
}

func TestSqlRow(t *testing.T) {
	var samples []Sample
	rows, err := db.Raw("select id, name from sample").Rows()
	assert.Nil(t, err)
	defer rows.Close()

	for rows.Next() {
		var id, name string
		err = rows.Scan(&id, &name)
		assert.Nil(t, err)

		samples = append(samples, Sample{
			Id:   id,
			Name: name,
		})
	}

	assert.Equal(t, 4, len(samples))
}

func TestScanRows(t *testing.T) {
	var samples []Sample

	rows, err := db.Raw("select id, name from sample").Rows()
	assert.Nil(t, err)
	defer rows.Close()

	for rows.Next() {
		err := db.ScanRows(rows, &samples)
		assert.Nil(t, err)
	}

	assert.Equal(t, 4, len(samples))
}

func TestCreateUser(t *testing.T) {
	user := User{
		Id:       "1",
		Password: "rahasia",
		Name: Name{
			FirstName:  "peppo",
			MiddleName: "silpiana",
			LastName:   "pamber",
		},
		Information: "ini akan di ignore",
	}

	response := db.Create(&user)
	assert.Nil(t, response.Error)
	assert.Equal(t, int64(1), response.RowsAffected)
	if errors.Is(response.Error, gorm.ErrDuplicatedKey) { // belajar error handling dengan gorm
		t.Log("duplicated key")
	} else {
		t.Log("salah")
	}
}

func TestBatchInsert(t *testing.T) {
	var users []User
	for i := 2; i < 10; i++ {
		users = append(users, User{
			Id:       strconv.Itoa(i),
			Password: "rahasia",
			Name: Name{
				FirstName: "user" + strconv.Itoa(i),
			},
		})
	}
	result := db.Create(&users)
	assert.Nil(t, result.Error)
	assert.Equal(t, 8, int(result.RowsAffected))
}

func TestTransaction(t *testing.T) {
	err := db.Transaction(func(tx *gorm.DB) error {
		err := tx.Create(&User{
			Id:       "10",
			Password: "rahasia",
			Name:     Name{FirstName: "user 10"},
		}).Error
		if err != nil {
			return err
		}

		err = tx.Create(&User{
			Id:       "11",
			Password: "rahasia",
			Name:     Name{FirstName: "user 11"},
		}).Error
		if err != nil {
			return err
		}

		err = tx.Create(&User{
			Id:       "12",
			Password: "rahasia",
			Name:     Name{FirstName: "user 12"},
		}).Error
		if err != nil {
			return err
		}

		return nil
	})

	assert.Nil(t, err)
}

func TestTransactionError(t *testing.T) {
	err := db.Transaction(func(tx *gorm.DB) error {
		err := tx.Create(&User{
			Id:       "13",
			Password: "rahasia",
			Name:     Name{FirstName: "user 13"},
		}).Error
		if err != nil {
			return err
		}

		err = tx.Create(&User{
			Id:       "11",
			Password: "rahasia",
			Name:     Name{FirstName: "user 11"},
		}).Error
		if err != nil {
			return err
		}

		return nil
	})

	if errors.Is(err, gorm.ErrDuplicatedKey) {
		t.Log("ini duplikat")
	}
	assert.NotNil(t, err)
}

func TestManualTransactionSuccess(t *testing.T) {
	tx := db.Begin()
	defer tx.Rollback()

	err := tx.Create(&User{
		Id:       "13",
		Password: "rahasia",
		Name:     Name{FirstName: "user 13"},
	}).Error
	assert.Nil(t, err)

	err = tx.Create(&User{
		Id:       "14",
		Password: "rahasia",
		Name:     Name{FirstName: "user 11"},
	}).Error
	assert.Nil(t, err)

	if err == nil {
		tx.Commit()
	}
}

func TestManualTransactionFailed(t *testing.T) {
	tx := db.Begin()
	defer tx.Rollback()

	err := tx.Create(&User{
		Id:       "15",
		Password: "rahasia",
		Name:     Name{FirstName: "user 15"},
	}).Error
	assert.Nil(t, err)

	err = tx.Create(&User{
		Id:       "14",
		Password: "rahasia",
		Name:     Name{FirstName: "user 14"},
	}).Error
	assert.NotNil(t, err)

	if errors.Is(err, gorm.ErrDuplicatedKey) {
		t.Log("ini duplikat")
	}

	if err == nil {
		tx.Commit()
	}
}

func TestQuerySingleObject(t *testing.T) {
	user := User{}
	result := db.First(&user)
	assert.Nil(t, result.Error)
	assert.Equal(t, "1", user.Id)

	user = User{}
	result = db.Last(&user)
	assert.Nil(t, result.Error)
	assert.Equal(t, "9", user.Id)
}

func TestQueryInlineCondition(t *testing.T) {
	user := User{}
	result := db.First(&user, "id = ?", "8")
	assert.Nil(t, result.Error)
	assert.Equal(t, "8", user.Id)
}

func TestQueryAllObject(t *testing.T) {
	var users []User
	result := db.Find(&users, "id in ?", []string{"1", "2", "3", "4"})
	assert.Nil(t, result.Error)
	assert.Equal(t, 4, len(users))
}

func TestQueryCondition(t *testing.T) {
	var users []User
	result := db.Where("first_name like ?", "%user%").
		Where("password = ?", "rahasia").
		Find(&users)
	assert.Nil(t, result.Error)
	assert.Equal(t, 13, len(users))
}

func TestOrOperator(t *testing.T) {
	var users []User
	result := db.Where("first_name like ?", "%user%").
		Or("password = ?", "rahasia").
		Find(&users)

	assert.Nil(t, result.Error)
	assert.Equal(t, 14, len(users))
}

func TestNotOperator(t *testing.T) {
	var users []User
	result := db.Not("first_name like ?", "%user%").
		Where("password = ?", "rahasia").
		Find(&users)
	assert.Nil(t, result.Error)
	assert.Equal(t, 1, len(users))
}

func TestSelectFields(t *testing.T) {
	var users []User
	result := db.Select("id", "first_name").Find(&users)
	assert.Nil(t, result.Error)

	for _, user := range users {
		assert.NotNil(t, user.Id)
	}

	assert.Equal(t, 14, len(users))
}

func TestStructCondition(t *testing.T) {
	userCondition := User{
		Name: Name{
			FirstName: "user 11",
		},
	}

	var users []User
	result := db.Where(&userCondition).Find(&users)
	assert.Nil(t, result.Error)
	assert.Equal(t, 2, len(users))
}

func TestMapCondition(t *testing.T) {
	mapCondition := map[string]interface{}{
		"middle_name": "",
	}

	var users []User
	reuslt := db.Where(mapCondition).Find(&users)
	assert.Nil(t, reuslt.Error)
	assert.Equal(t, 13, len(users))
}

func TestOrderLimitOffset(t *testing.T) {
	var users []User
	result := db.Order("id asc, first_name asc").Limit(5).Offset(5).Find(&users)
	assert.Nil(t, result.Error)
	assert.Equal(t, 5, len(users))
	assert.Equal(t, "14", users[0].Id)
}

type UserResponse struct {
	Id        string
	FirstName string
	LastName  string
}

func TestQueryNonModel(t *testing.T) {
	var users []UserResponse
	result := db.Model(User{}).Select("id", "first_name", "last_name").Find(&users)
	assert.Nil(t, result.Error)
	assert.Equal(t, 14, len(users))
}

func TestUpdate(t *testing.T) {
	user := User{}
	result := db.First(&user, "id = ?", "1")
	assert.Nil(t, result.Error)

	user.Name.FirstName = "new first name"
	user.Name.MiddleName = ""
	user.Name.LastName = "new last name"
	user.Password = "newpassword"
	result = db.Save(&user)
	assert.Nil(t, result.Error)
}

func TestSelectedColumns(t *testing.T) {
	result := db.Model(&User{}).Where("id = ?", "1").Updates(map[string]interface{}{
		"middle_name": "",
		"last_name":   "new last name selected columns",
	})
	assert.Nil(t, result.Error)

	result = db.Model(&User{}).Where("id = ?", "1").Update("password", "passwordSelectedColumns")
	assert.Nil(t, result.Error)

	result = db.Where("id = ?", "1").Updates(User{
		Name: Name{
			FirstName: "peppo",
			LastName:  "silpiana",
		},
	})
	assert.Nil(t, result.Error)
}

func TestAutoIncrement(t *testing.T) {
	for i := 0; i < 10; i++ {
		userLog := UserLog{
			UserId: "1",
			Action: "test action",
		}
		result := db.Create(&userLog)
		assert.Nil(t, result.Error)
		assert.NotEqual(t, 0, userLog.Id)
		t.Log(userLog.Id)
	}
}

func TestSaveOrUpdate(t *testing.T) {
	userLog := UserLog{
		UserId: "1",
		Action: "test action",
	}

	result := db.Save(&userLog) // create
	assert.Nil(t, result.Error)

	userLog.UserId = "2"
	result = db.Save(&userLog) // update
	assert.Nil(t, result.Error)
}

func TestSaveOrUpdateNonAutoIncrement(t *testing.T) {
	user := User{
		Id: "99",
		Name: Name{
			FirstName: "user 99",
		},
	}

	result := db.Save(&user) // create
	assert.Nil(t, result.Error)

	user.Name.FirstName = "user 99 updated"
	result = db.Save(&user) // update
	assert.Nil(t, result.Error)
}

func TestConflict(t *testing.T) {
	user := User{
		Id: "88",
		Name: Name{
			FirstName: "user 88",
		},
	}

	result := db.Clauses(clause.OnConflict{
		UpdateAll: true,
	}).Create(&user)
	assert.Nil(t, result.Error)
}

func TestDelete(t *testing.T) {
	var user User
	err := db.Take(&user, "id = ?", "88").Error
	assert.Nil(t, err)

	err = db.Delete(&user).Error // cara 1
	assert.Nil(t, err)

	err = db.Delete(&User{}, "id = ?", "99").Error // cara 2
	assert.Nil(t, err)

	err = db.Where("id = ?", "77").Delete(&user).Error // cara 3
	assert.Nil(t, err)
}

func TestSoftDelete(t *testing.T) {
	todo := Todo{
		UserId:      "1",
		Title:       "todo 1",
		Description: "isi todo 1",
	}
	result := db.Create(&todo)
	assert.Nil(t, result.Error)

	result = db.Delete(&todo)
	assert.Nil(t, result.Error)
	assert.NotNil(t, todo.DeletedAt)

	var todos []Todo
	result = db.Find(&todos)
	assert.Nil(t, result.Error)
	assert.Equal(t, 0, len(todos))
}

func TestUnscoped(t *testing.T) {
	var todo Todo
	result := db.Unscoped().First(&todo, "id = ?", "2")
	assert.Nil(t, result.Error)

	result = db.Unscoped().Delete(&todo)
	assert.Nil(t, result.Error)

	var todos []Todo
	result = db.Unscoped().Find(&todos)
	assert.Nil(t, result.Error)
	assert.Equal(t, 0, len(todos))
}

func TestLock(t *testing.T) {
	newUser := User{
		Id: "1",
		Name: Name{
			FirstName: "user 1",
		},
		Password: "password",
	}
	err2 := db.Save(&newUser).Error
	assert.Nil(t, err2)

	err := db.Transaction(func(tx *gorm.DB) error {
		var user User
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&user, "id = ?", "1").Error
		if err != nil {
			return err
		}

		user.Name.FirstName = "choco"
		user.Name.LastName = "atcare"
		return tx.Save(&user).Error
	})

	assert.Nil(t, err)
}

func TestCreateWallet(t *testing.T) {
	user := User{
		Id: "1",
		Name: Name{
			FirstName: "user 1",
		},
	}
	err := db.Create(&user).Error
	assert.Nil(t, err)

	wallet := Wallet{
		Id:      "1",
		UserId:  "1",
		Balance: 1000000,
	}
	err = db.Create(&wallet).Error
	assert.Nil(t, err)
}

func TestRetrieveRelation(t *testing.T) {
	var user User
	err := db.Model(&User{}).Preload("Wallet").First(&user).Error
	assert.Nil(t, err)

	assert.Equal(t, "1", user.Id)
	assert.Equal(t, "1", user.Wallet.Id)
}

func TestRetrieveRelationJoins(t *testing.T) {
	var users []User
	err := db.Model(&User{}).Joins("Wallet").Find(&users).Error
	assert.Nil(t, err)
	assert.Equal(t, 4, len(users))

	var user User
	err = db.Model(&User{}).Joins("Wallet").Take(&user, "users.id = ?", "1").Error
	assert.Nil(t, err)
	assert.Equal(t, "1", user.Id)
}

func TestAutoCreateUpdate(t *testing.T) {
	user := User{
		Id: "20",
		Name: Name{
			FirstName: "user 20",
		},
		Wallet: Wallet{
			Id:      "20",
			UserId:  "20",
			Balance: 2000000,
		},
	}
	err := db.Create(&user).Error
	assert.Nil(t, err)
	assert.NotNil(t, user.CreatedAt)
	assert.NotNil(t, user.Wallet.CreatedAt)
}

func TestSkipAutoCreateUpdate(t *testing.T) {
	user := User{
		Id: "21",
		Name: Name{
			FirstName: "user 21",
		},
		Password: "password",
		Wallet: Wallet{
			Id:      "21",
			UserId:  "21",
			Balance: 2000000,
		},
	}
	err := db.Omit(clause.Associations).Create(&user).Error
	assert.Nil(t, err)
	assert.NotNil(t, user.CreatedAt)
}

func TestUserAndAddresses(t *testing.T) {
	user := User{
		Id:       "50",
		Password: "password",
		Name: Name{
			FirstName: "user 50",
		},
		Wallet: Wallet{
			Id:      "50",
			UserId:  "50",
			Balance: 5000000,
		},
		Addresses: []Address{
			{
				UserId:  "50",
				Address: "Jalan 50",
			},
			{
				UserId:  "50",
				Address: "Jalan 50 A",
			},
		},
	}

	err := db.Create(&user).Error
	assert.Nil(t, err)
	assert.NotNil(t, user.CreatedAt)
}

func TestPreloadAndJoinOneToMany(t *testing.T) {
	var usersPreload []User
	err := db.Model(&User{}).Preload("Addresses").Joins("Wallet").Find(&usersPreload).Error
	assert.Nil(t, err)
	t.Log(usersPreload)
}

func TestBelongsTo(t *testing.T) {
	t.Log("preload")
	var addresses []Address
	err := db.Preload("User").Find(&addresses).Error
	assert.Nil(t, err)

	t.Log("joins")
	addresses = []Address{}
	err = db.Joins("User").Find(&addresses).Error
	assert.Nil(t, err)
}

func TestBelongsToOneToOne(t *testing.T) {
	t.Log("preload")
	var wallets []Wallet
	err := db.Preload("User").Find(&wallets).Error
	assert.Nil(t, err)

	t.Log("joins")
	wallets = []Wallet{}
	err = db.Joins("User").Find(&wallets).Error
	assert.Nil(t, err)
}

func TestCreateManyToMany(t *testing.T) {
	product := Product{
		Id:    "P001",
		Name:  "Contoh Product",
		Price: 100000,
	}
	err := db.Create(&product).Error
	assert.Nil(t, err)

	err = db.Table("user_like_product").Create(map[string]interface{}{
		"user_id":    "1",
		"product_id": "P001",
	}).Error
	assert.Nil(t, err)

	err = db.Table("user_like_product").Create(map[string]interface{}{
		"user_id":    "20",
		"product_id": "P001",
	}).Error
	assert.Nil(t, err)
}

func TestPreloadManyToMany(t *testing.T) {
	var product Product
	err := db.Preload("LikedByUsers").Find(&product, "id = ?", "P001").Error
	assert.Nil(t, err)
	assert.Equal(t, 2, len(product.LikedByUsers))
}

func TestAssociationFind(t *testing.T) {
	var product Product
	err := db.First(&product, "id = ?", "P001").Error
	assert.Nil(t, err)

	var users []User
	err = db.Model(&product).Where("first_name like ?", "user%").Association("LikedByUsers").Find(&users)
	assert.Nil(t, err)
	assert.Equal(t, 1, len(users))
}

func TestAssociationAdd(t *testing.T) {
	var user User
	err := db.First(&user, "id = ?", "21").Error
	assert.Nil(t, err)

	var product Product
	err = db.First(&product, "id = ?", "P001").Error
	assert.Nil(t, err)

	err = db.Model(&product).Association("LikedByUsers").Append(user)
	assert.Nil(t, err)
}

func TestAssociationReplace(t *testing.T) {
	err := db.Transaction(func(tx *gorm.DB) error {
		var user User
		err := tx.First(&user, "id = ?", "1").Error
		assert.Nil(t, err)

		wallet := Wallet{
			Id:      "01",
			UserId:  "1",
			Balance: 2000000,
		}

		err = tx.Model(&user).Association("Wallet").Replace(&wallet)
		return err
	})

	assert.Nil(t, err)
}

func TestAssociationDelete(t *testing.T) {
	var user User
	err := db.Take(&user, "id = ?", "21").Error
	assert.Nil(t, err)

	var product Product
	err = db.Take(&product, "id = ?", "P001").Error
	assert.Nil(t, err)

	err = db.Model(&product).Association("LikedByUsers").Delete(user)
	assert.Nil(t, err)
}

func TestAssociationClear(t *testing.T) {
	var product Product
	err := db.First(&product, "id = ?", "P001").Error
	assert.Nil(t, err)

	err = db.Model(&product).Association("LikedByUsers").Clear()
	assert.Nil(t, err)
}

func TestPreloadingWithCondition(t *testing.T) {
	var user User
	err := db.Preload("Wallet", "balance > ?", 10000).Take(&user, "id = ?", "1").Error
	assert.Nil(t, err)
}

func TestNestedPreloading(t *testing.T) {
	var wallet Wallet
	err := db.Preload("User.Addresses").Find(&wallet, "id = ?", "1").Error
	assert.Nil(t, err)
}

func TestPreloadAll(t *testing.T) {
	var user User
	err := db.Preload(clause.Associations).First(&user, "id = ?", "1").Error
	assert.Nil(t, err)
	t.Log(user)
}

func TestJoinQuery(t *testing.T) {
	var users []User
	err := db.Joins("join wallets on wallets.user_id = users.id").Find(&users).Error
	assert.Nil(t, err)
	assert.Equal(t, 3, len(users))

	users = []User{}
	err = db.Joins("Wallet").Find(&users).Error
	assert.Nil(t, err)
	assert.Equal(t, 8, len(users))
}

func TestJoinQueryCondition(t *testing.T) {
	var users []User
	err := db.Joins("join wallets on wallets.user_id = users.id where wallets.balance > ?", 2000000).Find(&users).Error
	assert.Nil(t, err)
	assert.Equal(t, 1, len(users))

	users = []User{}
	err = db.Joins("Wallet").Where("balance > ?", 50000).Find(&users).Error
	assert.Nil(t, err)
	assert.Equal(t, 3, len(users))
}

func TestCount(t *testing.T) {
	var count int64
	err := db.Model(&User{}).Where("Wallet.balance > ?", 50000).Joins("Wallet").Count(&count).Error
	assert.Nil(t, err)
	assert.Equal(t, int64(3), count)
}

type AggregationResult struct {
	TotalBalance int64
	MinBalance   int64
	MaxBalance   int64
	AvgBalance   float64
}

func TestAggregation(t *testing.T) {
	var results AggregationResult
	err := db.Model(&Wallet{}).Select("sum(balance) as total_balance", "min(balance) as min_balance", "max(balance) as max_balance", "avg(balance) as avg_balance").
		Take(&results).Error
	assert.Nil(t, err)
	assert.Equal(t, int64(8000000), results.TotalBalance)
	assert.Equal(t, int64(1000000), results.MinBalance)
	assert.Equal(t, int64(5000000), results.MaxBalance)
}

func TestGroupByHaving(t *testing.T) {
	var results []AggregationResult
	err := db.Model(&Wallet{}).Select("sum(balance) as total_balance", "min(balance) as min_balance", "max(balance) as max_balance", "avg(balance) as avg_balance").
		Joins("User").Group("User.id").Having("sum(balance) > ?", 1000000).
		Find(&results).Error
	assert.Nil(t, err)
	t.Log(results)
}

func TestContext(t *testing.T) {
	ctx := context.Background()
	var users []User
	err := db.WithContext(ctx).Find(&users).Error
	assert.Nil(t, err)
	assert.Equal(t, 8, len(users))
}

func BrokeWalletBalance(db *gorm.DB) *gorm.DB {
	return db.Where("balance = ?", 0)
}

func SultanWalletBalance(db *gorm.DB) *gorm.DB {
	return db.Where("balance > ?", 1000000)
}

func TestScopes(t *testing.T) {
	var wallets []Wallet
	err := db.Scopes(BrokeWalletBalance).Find(&wallets).Error
	assert.Nil(t, err)

	wallets = []Wallet{}
	err = db.Scopes(SultanWalletBalance).Find(&wallets).Error
	assert.Nil(t, err)
}

func TestMigrator(t *testing.T) {
	err := db.AutoMigrate(&GuestBook{}).Error()
	assert.Nil(t, err)
}

func TestUserHook(t *testing.T) {
	user := User{
		Password: "rahasia",
		Name: Name{
			FirstName: "user 100",
		},
	}

	err := db.Create(&user).Error
	assert.Nil(t, err)
	assert.NotNil(t, user.Id)
	assert.NotEqual(t, "", user.Id)
}
