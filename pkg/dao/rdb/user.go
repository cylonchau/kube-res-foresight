package rdb

import (
	"context"
	"github.com/cylonchau/kube-res-foresight/pkg/model"
	"gorm.io/gorm"
	"strings"
)

type UserDAO struct {
	db *gorm.DB
}

func NewUserDAO(db *gorm.DB) *UserDAO {
	return &UserDAO{db: db}
}

// GetByUsername queries user by username preloading roles and permissions
func (dao *UserDAO) GetByUsername(ctx context.Context, username string) (*model.User, error) {
	var user model.User
	err := model.FindLoginUser(dao.db.WithContext(ctx).Preload("Roles.Permissions"), username, &user)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// Create creates a new user
func (dao *UserDAO) Create(ctx context.Context, user *model.User) error {
	user.Username = strings.ToLower(strings.TrimSpace(user.Username))
	var existing model.User
	if err := model.FindLoginUser(dao.db.WithContext(ctx), user.Username, &existing); err != gorm.ErrRecordNotFound {
		if err != nil {
			return err
		}
		return gorm.ErrDuplicatedKey
	}
	return dao.db.WithContext(ctx).Create(user).Error
}

// GetFirstActiveWithPermissions returns the first active user (by primary
// key order), preloading roles and permissions.
// login path to pick a default account in local/dev environments.
func (dao *UserDAO) GetFirstActiveWithPermissions(ctx context.Context) (*model.User, error) {
	var user model.User
	err := dao.db.WithContext(ctx).Preload("Roles.Permissions").Where("status = ?", true).First(&user).Error
	return &user, err
}

// GetByID queries user by ID
func (dao *UserDAO) GetByID(ctx context.Context, id uint) (*model.User, error) {
	var user model.User
	err := dao.db.WithContext(ctx).Preload("Roles.Permissions").Preload("Contacts").First(&user, id).Error
	return &user, err
}

// List handles retrieval of user list with pagination and search
func (dao *UserDAO) List(ctx context.Context, username, nickName string, status *bool, source string, offset, limit int) ([]*model.User, int64, error) {
	var users []*model.User
	var total int64
	db := dao.db.WithContext(ctx).Model(&model.User{})

	if username != "" {
		db = db.Where("username LIKE ?", "%"+username+"%")
	}
	if nickName != "" {
		db = db.Where("nick_name LIKE ?", "%"+nickName+"%")
	}
	if status != nil {
		db = db.Where("status = ?", *status)
	}
	if source != "" {
		db = db.Where("source = ?", source)
	}

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := db.Preload("Roles").Preload("Contacts").Offset(offset).Limit(limit).Find(&users).Error
	return users, total, err
}

// ReplaceContacts makes the contacts of a user exactly the given ones and mirrors the first email and phone into the user's
// columns, in one transaction.
func (dao *UserDAO) ReplaceContacts(ctx context.Context, userID uint, contacts []model.UserContact) error {
	return dao.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_id = ?", userID).Delete(&model.UserContact{}).Error; err != nil {
			return err
		}
		var email, phone string
		for i := range contacts {
			contacts[i].ID, contacts[i].UserID = 0, userID
			switch contacts[i].Type {
			case "email":
				if email == "" {
					email = contacts[i].Value
				}
			case "phone":
				if phone == "" {
					phone = contacts[i].Value
				}
			}
		}
		if len(contacts) > 0 {
			if err := tx.Create(&contacts).Error; err != nil {
				return err
			}
		}
		return tx.Model(&model.User{}).Where("id = ?", userID).Updates(map[string]any{"email": email, "phone": phone}).Error
	})
}

// Update updates user information
func (dao *UserDAO) Update(ctx context.Context, user *model.User) error {
	return dao.db.WithContext(ctx).Save(user).Error
}

// Delete removes a user for good: the row, its role links, contacts, sessions and column settings. A soft delete would keep the
// row and its unique username in the database.
func (dao *UserDAO) Delete(ctx context.Context, id uint) error {
	return dao.BatchDelete(ctx, []uint{id})
}

// BatchDelete removes users for good, with what hangs on them, in one transaction.
func (dao *UserDAO) BatchDelete(ctx context.Context, ids []uint) error {
	if len(ids) == 0 {
		return nil
	}
	return dao.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return PurgeUsers(tx, func(q *gorm.DB) *gorm.DB { return q.Where("id IN ?", ids) })
	})
}

// PurgeUsers hard-deletes the users the scope selects (soft-deleted ones included) and everything that is theirs.
func PurgeUsers(tx *gorm.DB, scope func(*gorm.DB) *gorm.DB) error {
	var ids []uint
	if err := scope(tx.Unscoped().Model(&model.User{})).Pluck("id", &ids).Error; err != nil {
		return err
	}
	if len(ids) == 0 {
		return nil
	}
	if err := tx.Exec("DELETE FROM sys_user_roles WHERE user_id IN ?", ids).Error; err != nil {
		return err
	}
	for _, m := range []any{&model.UserContact{}, &model.RefreshTokenSession{}, &model.UserColumnConfig{}} {
		if err := tx.Unscoped().Where("user_id IN ?", ids).Delete(m).Error; err != nil {
			return err
		}
	}
	return tx.Unscoped().Where("id IN ?", ids).Delete(&model.User{}).Error
}

// LoadContacts fills the contacts of a user fetched without them. Sign-in does not need them, so a database that has not
// been migrated to the contacts table yet still lets people in.
func (dao *UserDAO) LoadContacts(ctx context.Context, user *model.User) error {
	return dao.db.WithContext(ctx).Where("user_id = ?", user.ID).Order("id").Find(&user.Contacts).Error
}
