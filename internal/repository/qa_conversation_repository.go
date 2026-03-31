package repository

import (
	"zx-backend/internal/model"

	"gorm.io/gorm"
)

type QAConversationRepository interface {
	Create(conversation *model.QAConversation) error
	GetByID(conversationID string) (*model.QAConversation, error)
	GetByUserUUID(userUUID string, limit int, offset int) ([]model.QAConversation, error)
	Update(conversation *model.QAConversation) error
	UpdateLastMessageAt(conversationID string) error
}

type qaConversationRepository struct {
	db *gorm.DB
}

func NewQAConversationRepository(db *gorm.DB) QAConversationRepository {
	return &qaConversationRepository{db: db}
}

func (r *qaConversationRepository) Create(conversation *model.QAConversation) error {
	return r.db.Create(conversation).Error
}

func (r *qaConversationRepository) GetByID(conversationID string) (*model.QAConversation, error) {
	var conversation model.QAConversation
	err := r.db.Where("conversation_id = ?", conversationID).First(&conversation).Error
	return &conversation, err
}

func (r *qaConversationRepository) GetByUserUUID(userUUID string, limit int, offset int) ([]model.QAConversation, error) {
	var conversations []model.QAConversation
	err := r.db.Where("user_uuid = ?", userUUID).
		Order("last_message_at DESC, created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&conversations).Error
	return conversations, err
}

func (r *qaConversationRepository) Update(conversation *model.QAConversation) error {
	return r.db.Save(conversation).Error
}

func (r *qaConversationRepository) UpdateLastMessageAt(conversationID string) error {
	return r.db.Model(&model.QAConversation{}).
		Where("conversation_id = ?", conversationID).
		Update("last_message_at", gorm.Expr("NOW()")).Error
}
