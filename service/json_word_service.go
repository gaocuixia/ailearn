package service

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"math/rand"
	"time"

	"github.com/gin-gonic/gin"

	"wordsapp/model"
)

// JSONWordService 使用JSON文件存储的单词服务
type JSONWordService struct {
	Data *AppData
}

// AppData 应用数据结构
type AppData struct {
	Words              []model.Word           `json:"words"`
	WordResiteRecords  []model.WordResiteRecord `json:"word_resite_records"`
	AnswerList         []model.AnswerList     `json:"answer_list"`
}

// NewJSONWordService 创建JSON单词服务实例
func NewJSONWordService(dataPath string) (*JSONWordService, error) {
	// 读取JSON文件
	data, err := ioutil.ReadFile(dataPath)
	if err != nil {
		return nil, fmt.Errorf("读取数据文件失败: %v", err)
	}

	// 解析JSON数据
	var appData AppData
	err = json.Unmarshal(data, &appData)
	if err != nil {
		return nil, fmt.Errorf("解析数据失败: %v", err)
	}

	return &JSONWordService{Data: &appData}, nil
}

// GetPendingReviewWords 获取用户待复习单词及生成的题目
func (s *JSONWordService) GetPendingReviewWords(c *gin.Context, req GetPendingReviewWordsRequest) (*GetPendingReviewWordsResponse, error) {
	// 1. 获取当前时间
	now := time.Now()

	// 2. 从word_resite_records中获取next_review_time早于当前时间的记录
	var records []model.WordResiteRecord
	for _, record := range s.Data.WordResiteRecords {
		if record.UserID == req.UserID {
			// NextReviewTime已经是time.Time类型，直接比较
			if record.NextReviewTime.Before(now) {
				records = append(records, record)
			}
		}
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

	// 4. 从words中获取单词详细信息
	var words []model.Word
	for _, word := range s.Data.Words {
		if wordIDMap[word.WordID] {
			words = append(words, word)
		}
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
func (s *JSONWordService) generateQuestions(userID uint, words []model.Word) ([]model.Question, error) {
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
func (s *JSONWordService) generateChooseQuestion(userID uint, word model.Word, questionType string) (model.Question, error) {
	// 获取用户的所有答案记录
	var userAnswers []model.AnswerList
	for _, answer := range s.Data.AnswerList {
		if answer.UserID == userID {
			userAnswers = append(userAnswers, answer)
		}
	}

	if len(userAnswers) == 0 {
		return model.Question{}, fmt.Errorf("用户暂无答案数据")
	}

	// 获取最大的order_id
	var maxOrderID uint
	for _, answer := range userAnswers {
		if answer.OrderID > maxOrderID {
			maxOrderID = answer.OrderID
		}
	}

	// 获取当前word_id对应的order_id
	var correctOrderID uint
	for _, answer := range userAnswers {
		if answer.WordName == word.WordName {
			correctOrderID = answer.OrderID
			break
		}
	}

	// 生成随机选项
	options, correctIndex, err := s.getRandomOptions(userAnswers, maxOrderID, correctOrderID, questionType)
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
func (s *JSONWordService) getRandomOptions(userAnswers []model.AnswerList, maxOrderID, correctOrderID uint, questionType string) ([]model.Option, int, error) {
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

	// 构建选项
	options := make([]model.Option, 0, 4)
	for _, orderID := range randOrderIDs {
		// 查找对应order_id的答案
		var answer model.AnswerList
		for _, a := range userAnswers {
			if a.OrderID == orderID {
				answer = a
				break
			}
		}

		// 根据题目类型设置选项内容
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

	return options, correctIndex, nil
}