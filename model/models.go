package model

import (
	"time"
)

// Word 单词表模型
type Word struct {
	WordID    uint   `gorm:"primaryKey" json:"word_id"`
	WordName  string `gorm:"size:100;not null" json:"word_name"`
	Explains  string `gorm:"size:500;not null" json:"explains"`
	PronounceUS string `gorm:"size:100" json:"pronounce_us"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName 指定Word模型对应的表名
func (Word) TableName() string {
	return "words"
}

// WordResiteRecord 单词复习记录模型
type WordResiteRecord struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	UserID        uint      `gorm:"not null;index" json:"user_id"`
	WordID        uint      `gorm:"not null;index" json:"word_id"`
	NextReviewTime time.Time `gorm:"not null" json:"next_review_time"`
	ReviewCount   int       `gorm:"default:0" json:"review_count"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// TableName 指定WordResiteRecord模型对应的表名
func (WordResiteRecord) TableName() string {
	return "words_resite_record"
}

// AnswerList 答案列表模型
type AnswerList struct {
	AnswerID    uint   `gorm:"primaryKey" json:"answer_id"`
	UserID      uint   `gorm:"not null;index" json:"user_id"`
	OrderID     uint   `gorm:"not null" json:"order_id"`
	WordName    string `gorm:"size:100;not null" json:"word_name"`
	Description string `gorm:"size:500;not null" json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TableName 指定AnswerList模型对应的表名
func (AnswerList) TableName() string {
	return "answer_list"
}

// Question 题目模型
type Question struct {
	QuestionType string   `json:"question_type"`
	Stem         string   `json:"stem"`
	Options      []Option `json:"options"`
	CorrectIndex int      `json:"correct_index"`
}

// Option 答案选项模型
type Option struct {
	OptionID   uint   `json:"option_id"`
	Content    string `json:"content"`
}

// QuestionType 题目类型常量
const (
	CHOOSE_CN         = "choose_cn"         // 选择正确的中文含义
	CHOOSE_EN         = "choose_en"         // 选择正确的英文含义
	PRONOUNCE_CHOOSE  = "pronounce_choose"  // 根据读音选择正确的中文含义
)
