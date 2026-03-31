package repository

import (
	"zx-backend/internal/model"

	"gorm.io/gorm"
)

type QAMessageRepository interface {
	Create(message *model.QAMessage) error
	GetByConversationID(conversationID string) ([]model.QAMessage, error)
	GetLastMessage(conversationID string) (*model.QAMessage, error)
	CountByConversationID(conversationID string) (int64, error)
}

type qaMessageRepository struct {
	db *gorm.DB
}

func NewQAMessageRepository(db *gorm.DB) QAMessageRepository {
	return &qaMessageRepository{db: db}
}

func (r *qaMessageRepository) Create(message *model.QAMessage) error {
	return r.db.Create(message).Error
}

func (r *qaMessageRepository) GetByConversationID(conversationID string) ([]model.QAMessage, error) {
	var messages []model.QAMessage
	err := r.db.Where("conversation_id = ?", conversationID).
		Order("created_at ASC").
		Find(&messages).Error
	return messages, err
}

func (r *qaMessageRepository) GetLastMessage(conversationID string) (*model.QAMessage, error) {
	var message model.QAMessage
	err := r.db.Where("conversation_id = ?", conversationID).
		Order("created_at DESC").
		First(&message).Error
	if err != nil {
		return nil, err
	}
	return &message, nil
}

func (r *qaMessageRepository) CountByConversationID(conversationID string) (int64, error) {
	var count int64
	err := r.db.Model(&model.QAMessage{}).
		Where("conversation_id = ?", conversationID).
		Count(&count).Error
	return count, err
}
