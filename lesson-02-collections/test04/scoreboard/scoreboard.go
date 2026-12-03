package scoreboard

import "sort"
// Totals 把每位学生的多次成绩累加到一张新 map。
// records 本身不能被修改；某个学生没有成绩时，总分为 0。
func Totals(records map[string][]int) map[string]int {
	// 先创建结果 map
	res := make(map[string]int)

	// 如果输入本身就是 nil，直接返回这个空 map
	if records == nil {
		return res
	}

	// range 遍历 map：k 是学生名字，scores 是 []int 成绩列表
	for name, scores := range records {
		sum := 0
		// range 遍历这个学生的每一门成绩，累加
		for _, s := range scores {
			sum += s
		}
		// 存入结果 map；就算 scores 是空/nil，sum=0，照样保存这个 key
		res[name] = sum
	}
	return res
}

// Entry 是排行榜上的一行。
type Entry struct {
	Name  string
	Score int
}

// Top 返回分数最高的前 n 名。
// 分数相同时按姓名升序；n <= 0 时返回空结果；n 大于人数时返回全部。


func Top(totals map[string]int, n int) []Entry {
	// 情况1：n <= 0，直接返回空
	if n <= 0 {
		return []Entry{}
	}
	// 情况2：输入总分 map 是 nil，返回空
	if totals == nil {
		return []Entry{}
	}

	// 第一步：把 map 转为 []Entry 切片
	var entries []Entry
	for name, score := range totals {
		entries = append(entries, Entry{
			Name:  name,
			Score: score,
		})
	}

	// 第二步：自定义排序
	sort.Slice(entries, func(i, j int) bool {
		a := entries[i]
		b := entries[j]
		if a.Score != b.Score {
			// 分数不一样：分数大的排在前面
			return a.Score > b.Score
		}
		// 分数相等：名字升序，a.Name 字典序更小就放前面
		return a.Name < b.Name
	})

	// 第三步：截取，不能超过切片长度
	take := n
	if take > len(entries) {
		take = len(entries)
	}
	result := entries[:take]

	return result
}
