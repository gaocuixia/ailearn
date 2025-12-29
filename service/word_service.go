package service

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"wordsapp/model"
)

// WordService 单词服务结构体
type WordService struct {
	DB *gorm.DB
}

// NewWordService 创建单词服务实例
func NewWordService(db *gorm.DB) *WordService {
	return &WordService{DB: db}
}

// GetPendingReviewWords 获取待复习单词
type GetPendingReviewWordsRequest struct {
	UserID uint `json:"user_id" form:"user_id" query:"user_id" binding:"required"`
}

type GetPendingReviewWordsResponse struct {
	Words     []model.Word        `json:"words"`
	Questions []model.Question    `json:"questions"`
}

// GetPendingReviewWords 获取用户待复习单词及生成的题目
func (s *WordService) GetPendingReviewWords(c *gin.Context, req GetPendingReviewWordsRequest) (*GetPendingReviewWordsResponse, error) {
	// 1. 获取当前时间
	now := time.Now()

	// 2. 从words_resite_record表中获取next_review_time早于当前时间的记录
	var records []model.WordResiteRecord
	result := s.DB.Where("user_id = ? AND next_review_time < ?", req.UserID, now).Find(&records)
	if result.Error != nil {
		return nil, fmt.Errorf("获取复习记录失败: %v", result.Error)
	}

	if len(records) == 0 {
		return &GetPendingReviewWordsResponse{Words: []model.Word{}, Questions: []model.Question{}}, nil
	}

	// 3. 提取word_id并去重
	wordIDs := make([]uint, 0, len(records))
	wordIDMap := make(map[uint]bool)
	for _, record := range records {
		if !wordIDMap[record.WordID] {
			wordIDs = append(wordIDs, record.WordID)
			wordIDMap[record.WordID] = true
		}
	}

	// 4. 从words表获取单词详细信息
	var words []model.Word
	result = s.DB.Where("word_id IN ?", wordIDs).Find(&words)
	if result.Error != nil {
		return nil, fmt.Errorf("获取单词信息失败: %v", result.Error)
	}

	// 5. 生成题目
	questions, err := s.generateQuestions(req.UserID, words)
	if err != nil {
		return nil, fmt.Errorf("生成题目失败: %v", err)
	}

	return &GetPendingReviewWordsResponse{
		Words:     words,
		Questions: questions,
	}, nil
}

// generateQuestions 为单词生成题目
func (s *WordService) generateQuestions(userID uint, words []model.Word) ([]model.Question, error) {
	questions := make([]model.Question, 0, len(words)*3)

	for _, word := range words {
		// 类型1：选择正确的中文含义
		question1, err := s.generateChooseQuestion(userID, word, model.CHOOSE_CN)
		if err != nil {
			return nil, err
		}
		questions = append(questions, question1)

		// 类型2：选择正确的英文含义
		question2, err := s.generateChooseQuestion(userID, word, model.CHOOSE_EN)
		if err != nil {
			return nil, err
		}
		questions = append(questions, question2)

		// 类型3：根据读音选择正确的中文含义
		question3, err := s.generateChooseQuestion(userID, word, model.PRONOUNCE_CHOOSE)
		if err != nil {
			return nil, err
		}
		questions = append(questions, question3)
	}

	return questions, nil
}

// generateChooseQuestion 生成选择题
func (s *WordService) generateChooseQuestion(userID uint, word model.Word, questionType string) (model.Question, error) {
	// 获取最大的order_id
	var maxOrderID uint
	result := s.DB.Model(&model.AnswerList{}).Where("user_id = ?", userID).Select("MAX(order_id)").Scan(&maxOrderID)
	if result.Error != nil {
		return model.Question{}, fmt.Errorf("获取最大order_id失败: %v", result.Error)
	}

	if maxOrderID == 0 {
		return model.Question{}, fmt.Errorf("用户暂无答案数据")
	}

	// 获取当前word_id在answer_list中的order_id
	var currentAnswer model.AnswerList
	result = s.DB.Where("user_id = ? AND word_name = ?", userID, word.WordName).First(&currentAnswer)
	if result.Error != nil {
		return model.Question{}, fmt.Errorf("获取当前单词答案信息失败: %v", result.Error)
	}

	// 生成随机选项
	options, correctIndex, err := s.getRandomOptions(userID, maxOrderID, currentAnswer.OrderID, questionType)
	if err != nil {
		return model.Question{}, err
	}

	// 根据题目类型设置题干
	var stem string
	switch questionType {
	case model.CHOOSE_CN:
		stem = word.WordName
	case model.CHOOSE_EN:
		stem = word.Explains
	case model.PRONOUNCE_CHOOSE:
		stem = word.PronounceUS
	default:
		stem = ""
	}

	return model.Question{
		QuestionType: questionType,
		Stem:         stem,
		Options:      options,
		CorrectIndex: correctIndex,
	}, nil
}

// getRandomOptions 获取随机选项
func (s *WordService) getRandomOptions(userID uint, maxOrderID, correctOrderID uint, questionType string) ([]model.Option, int, error) {
	// 生成3个随机order_id
	randOrderIDs := make([]uint, 0, 4)
	orOrderIDMap := make(map[uint]bool)

	// 添加正确的order_id到map中
	orOrderIDMap[correctOrderID] = true

	// 生成3个不重复的随机order_id
	for len(randOrderIDs) < 3 {
		randomOrderID := uint(rand.Intn(int(maxOrderID))) + 1
		if !orOrderIDMap[randomOrderID] {
			randOrderIDs = append(randOrderIDs, randomOrderID)
			orOrderIDMap[randomOrderID] = true
		}
	}

	// 随机选择一个位置插入正确的order_id
	correctIndex := rand.Intn(4)
	randOrderIDs = append(randOrderIDs[:correctIndex], append([]uint{correctOrderID}, randOrderIDs[correctIndex:]...)...)

	// 获取这4个order_id对应的answer_list记录
	var answerList []model.AnswerList
	result := s.DB.Where("user_id = ? AND order_id IN ?", userID, randOrderIDs).Find(&answerList)
	if result.Error != nil {
		return nil, 0, fmt.Errorf("获取选项数据失败: %v", result.Error)
	}

	// 构建选项
	options := make([]model.Option, 0, 4)
	for _, answer := range answerList {
		var content string
		switch questionType {
		case model.CHOOSE_CN, model.PRONOUNCE_CHOOSE:
			content = answer.Description
		case model.CHOOSE_EN:
			content = answer.WordName
		}

		options = append(options, model.Option{
			OptionID: answer.AnswerID,
			Content:  content,
		})
	}

	// 确保选项顺序与randOrderIDs一致
	optionMap := make(map[uint]model.Option)
	for _, option := range options {
		// 查找对应order_id的answer_list记录
		var answer model.AnswerList
		s.DB.Where("answer_id = ?", option.OptionID).First(&answer)
		optionMap[answer.OrderID] = option
	}

	orderedOptions := make([]model.Option, 0, 4)
	for _, orderID := range randOrderIDs {
		orderedOptions = append(orderedOptions, optionMap[orderID])
	}

	return orderedOptions, correctIndex, nil
}
