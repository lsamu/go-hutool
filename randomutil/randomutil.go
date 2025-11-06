package randomutil

import (
	"crypto/rand"
	"math/big"
	mathRand "math/rand"
	"strings"
	"time"

	"github.com/google/uuid"
)

// 初始化随机数种子
func init() {
	mathRand.Seed(time.Now().UnixNano())
}

// 字符集常量
const (
	LettersLower   = "abcdefghijklmnopqrstuvwxyz"
	LettersUpper   = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	Letters        = LettersLower + LettersUpper
	Numbers        = "0123456789"
	Alphanumeric   = Letters + Numbers
	Symbols        = "!@#$%^&*()_+-=[]{}|;:,.<>?"
	AllChars       = Alphanumeric + Symbols
)

// UUID 生成UUID
func UUID() string {
	return uuid.New().String()
}

// UUIDShort 生成短UUID（去掉连字符）
func UUIDShort() string {
	return strings.ReplaceAll(UUID(), "-", "")
}

// RandomString 生成指定长度的随机字符串
func RandomString(length int, charset ...string) string {
	if length <= 0 {
		return ""
	}
	
	chars := Alphanumeric
	if len(charset) > 0 && charset[0] != "" {
		chars = charset[0]
	}
	
	result := make([]byte, length)
	for i := range result {
		result[i] = chars[mathRand.Intn(len(chars))]
	}
	return string(result)
}

// RandomStringSecure 生成加密安全的随机字符串
func RandomStringSecure(length int, charset ...string) (string, error) {
	if length <= 0 {
		return "", nil
	}
	
	chars := Alphanumeric
	if len(charset) > 0 && charset[0] != "" {
		chars = charset[0]
	}
	
	result := make([]byte, length)
	for i := range result {
		num, err := rand.Int(rand.Reader, big.NewInt(int64(len(chars))))
		if err != nil {
			return "", err
		}
		result[i] = chars[num.Int64()]
	}
	return string(result), nil
}

// RandomLetters 生成随机字母字符串
func RandomLetters(length int) string {
	return RandomString(length, Letters)
}

// RandomNumbers 生成随机数字字符串
func RandomNumbers(length int) string {
	return RandomString(length, Numbers)
}

// RandomInt 生成指定范围内的随机整数 [min, max)
func RandomInt(min, max int) int {
	if min >= max {
		return min
	}
	return mathRand.Intn(max-min) + min
}

// RandomIntInclusive 生成指定范围内的随机整数 [min, max]
func RandomIntInclusive(min, max int) int {
	if min >= max {
		return min
	}
	return mathRand.Intn(max-min+1) + min
}

// RandomInt64 生成指定范围内的随机64位整数 [min, max)
func RandomInt64(min, max int64) int64 {
	if min >= max {
		return min
	}
	return mathRand.Int63n(max-min) + min
}

// RandomFloat32 生成指定范围内的随机32位浮点数 [min, max)
func RandomFloat32(min, max float32) float32 {
	if min >= max {
		return min
	}
	return mathRand.Float32()*(max-min) + min
}

// RandomFloat64 生成指定范围内的随机64位浮点数 [min, max)
func RandomFloat64(min, max float64) float64 {
	if min >= max {
		return min
	}
	return mathRand.Float64()*(max-min) + min
}

// RandomBool 生成随机布尔值
func RandomBool() bool {
	return mathRand.Intn(2) == 1
}

// RandomBoolWithProbability 根据概率生成布尔值
func RandomBoolWithProbability(probability float64) bool {
	if probability <= 0 {
		return false
	}
	if probability >= 1 {
		return true
	}
	return mathRand.Float64() < probability
}
// RandomChoice 从切片中随机选择一个元素
func RandomChoice(items []interface{}) interface{} {
	if len(items) == 0 {
		return nil
	}
	return items[mathRand.Intn(len(items))]
}

// RandomChoiceString 从字符串切片中随机选择一个元素
func RandomChoiceString(items []string) string {
	if len(items) == 0 {
		return ""
	}
	return items[mathRand.Intn(len(items))]
}

// RandomChoiceInt 从整数切片中随机选择一个元素
func RandomChoiceInt(items []int) int {
	if len(items) == 0 {
		return 0
	}
	return items[mathRand.Intn(len(items))]
}

// RandomChoices 从切片中随机选择多个元素（可重复）
func RandomChoices(items []interface{}, count int) []interface{} {
	if len(items) == 0 || count <= 0 {
		return []interface{}{}
	}
	
	result := make([]interface{}, count)
	for i := 0; i < count; i++ {
		result[i] = items[mathRand.Intn(len(items))]
	}
	return result
}

// RandomSample 从切片中随机选择多个元素（不重复）
func RandomSample(items []interface{}, count int) []interface{} {
	if len(items) == 0 || count <= 0 {
		return []interface{}{}
	}
	
	if count >= len(items) {
		// 如果要选择的数量大于等于总数，返回打乱后的所有元素
		shuffled := make([]interface{}, len(items))
		copy(shuffled, items)
		Shuffle(shuffled)
		return shuffled
	}
	
	// 创建索引数组并打乱
	indices := make([]int, len(items))
	for i := range indices {
		indices[i] = i
	}
	
	// Fisher-Yates 洗牌算法
	for i := len(indices) - 1; i > 0; i-- {
		j := mathRand.Intn(i + 1)
		indices[i], indices[j] = indices[j], indices[i]
	}
	
	// 选择前count个元素
	result := make([]interface{}, count)
	for i := 0; i < count; i++ {
		result[i] = items[indices[i]]
	}
	return result
}

// Shuffle 打乱切片顺序（就地修改）
func Shuffle(items []interface{}) {
	mathRand.Shuffle(len(items), func(i, j int) {
		items[i], items[j] = items[j], items[i]
	})
}

// ShuffleString 打乱字符串切片顺序（就地修改）
func ShuffleString(items []string) {
	mathRand.Shuffle(len(items), func(i, j int) {
		items[i], items[j] = items[j], items[i]
	})
}

// ShuffleInt 打乱整数切片顺序（就地修改）
func ShuffleInt(items []int) {
	mathRand.Shuffle(len(items), func(i, j int) {
		items[i], items[j] = items[j], items[i]
	})
}

// ShuffleCopy 打乱切片顺序（返回新切片）
func ShuffleCopy(items []interface{}) []interface{} {
	result := make([]interface{}, len(items))
	copy(result, items)
	Shuffle(result)
	return result
}

// RandomBytes 生成随机字节数组
func RandomBytes(length int) []byte {
	bytes := make([]byte, length)
	mathRand.Read(bytes)
	return bytes
}

// RandomBytesSecure 生成加密安全的随机字节数组
func RandomBytesSecure(length int) ([]byte, error) {
	bytes := make([]byte, length)
	_, err := rand.Read(bytes)
	return bytes, err
}

// RandomHex 生成随机十六进制字符串
func RandomHex(length int) string {
	return RandomString(length, "0123456789abcdef")
}

// RandomPassword 生成随机密码
func RandomPassword(length int, includeSymbols bool) string {
	charset := Alphanumeric
	if includeSymbols {
		charset = AllChars
	}
	return RandomString(length, charset)
}

// WeightedChoice 根据权重随机选择
func WeightedChoice(items []interface{}, weights []float64) interface{} {
	if len(items) == 0 || len(items) != len(weights) {
		return nil
	}
	
	// 计算总权重
	totalWeight := 0.0
	for _, weight := range weights {
		totalWeight += weight
	}
	
	if totalWeight <= 0 {
		return RandomChoice(items)
	}
	
	// 生成随机数
	r := mathRand.Float64() * totalWeight
	
	// 找到对应的项目
	currentWeight := 0.0
	for i, weight := range weights {
		currentWeight += weight
		if r <= currentWeight {
			return items[i]
		}
	}
	
	// 理论上不应该到达这里，但为了安全返回最后一个元素
	return items[len(items)-1]
}

// RandomRange 生成指定范围内的随机数序列
func RandomRange(min, max, count int) []int {
	if count <= 0 || min >= max {
		return []int{}
	}
	
	result := make([]int, count)
	for i := 0; i < count; i++ {
		result[i] = RandomInt(min, max)
	}
	return result
}

// RandomUniqueRange 生成指定范围内的不重复随机数序列
func RandomUniqueRange(min, max, count int) []int {
	if count <= 0 || min >= max {
		return []int{}
	}
	
	rangeSize := max - min
	if count > rangeSize {
		count = rangeSize
	}
	
	// 创建所有可能的数字
	numbers := make([]int, rangeSize)
	for i := 0; i < rangeSize; i++ {
		numbers[i] = min + i
	}
	
	// 打乱并取前count个
	mathRand.Shuffle(len(numbers), func(i, j int) {
		numbers[i], numbers[j] = numbers[j], numbers[i]
	})
	
	return numbers[:count]
}