package main

import (
	"os"
	"time"

	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Subscription struct {
	Id        uuid.UUID `gorm:"primaryKey"`
	Service   string
	Price     int
	UserId    uuid.UUID `gorm:"type:uuid"`
	StartDate time.Time `gorm:"type:date"`
}

func CreateSub(db *gorm.DB, service string, price int, userId uuid.UUID, startDate time.Time) error {
	sub := Subscription{
		Service:   service,
		Price:     price,
		UserId:    userId,
		StartDate: startDate,
	}
	err := db.Create(&sub).Error
	return err
}

func ReadSub(db *gorm.DB, subId uuid.UUID) (Subscription, error) {
	var sub Subscription
	err := db.First(&sub, "id = ?", subId).Error
	if err != nil {
		return Subscription{}, err
	}

	return sub, nil
}

func UpdateSub(db *gorm.DB, subId uuid.UUID, service string, price int) error {
	var sub Subscription
	err := db.First(&sub, "id = ?", subId).Error
	if err != nil {
		return err
	}

	sub.Service = service
	sub.Price = price

	err = db.Save(&sub).Error
	return err
}

func DeleteSub(db *gorm.DB, subId uuid.UUID) error {
	err := db.Delete(Subscription{}, subId).Error
	if err != nil {
		return err
	}

	return nil
}

func ListSubs(db *gorm.DB, n int, offset int) ([]Subscription, error) {
	var subs []Subscription

	err := db.Limit(n).Offset(offset).Find(&subs).Error
	if err != nil {
		return nil, err
	}

	return subs, nil
}

func CalcSum(db *gorm.DB, startDate time.Time, endDate time.Time, userId string, service string) (int, error) {
	var subs []Subscription
	query := db.Model(&Subscription{}).Where("user_id = ? AND service = ?", userId, service)

	if userId != "" {
		query = query.Where("user_id = ?", userId)
	}
	if service != "" {
		query = query.Where("service = ?", service)
	}

	err := query.Find(&subs).Error
	if err != nil {
		return 0, err
	}

	var totalSum int
	for _, sub := range subs {
		effectiveStart := sub.StartDate
		if effectiveStart.Before(startDate) {
			effectiveStart = startDate
		}
		if effectiveStart.After(endDate) {
			continue
		}

		months := 12*(endDate.Year()-effectiveStart.Year()) + int(endDate.Month()-effectiveStart.Month()) + 1
		if months < 0 {
			months = 0
		}

		totalSum += sub.Price * months
	}

	return totalSum, nil
}

func Connect() (*gorm.DB, error) {
	dsn := "host=" + os.Getenv("PGHOST") +
		" user=" + os.Getenv("PGUSER") +
		" password=" + os.Getenv("PGPASS") +
		" port=" + os.Getenv("PGPORT") +
		" dbname=" + os.Getenv("DBNAME") +
		" sslmode=disable"

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	return db, nil
}

func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(&Subscription{})
}
