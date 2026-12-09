// Package moneyx 将整数分格式化为金额文本，不进行舍入或金额运算。
package moneyx

import (
	"strconv"
	"strings"
)

// FormatCents 将整数分格式化为固定两位小数的金额，不添加货币符号。
func FormatCents(cents int64) string {
	value := magnitude(cents)
	text := strconv.FormatUint(value/100, 10) + "." + string([]byte{'0' + byte(value%100/10), '0' + byte(value%10)})
	if cents < 0 {
		return "-" + text
	}
	return text
}

// FormatThousandsCents 在整数金额部分添加逗号分组，保留两位小数。
func FormatThousandsCents(cents int64) string {
	text := FormatCents(cents)
	start := 0
	if cents < 0 {
		start = 1
	}
	end := len(text) - 3
	var out strings.Builder
	out.Grow(len(text) + (end-start)/3)
	out.WriteString(text[:start])
	for i := start; i < end; i++ {
		if i > start && (end-i)%3 == 0 {
			out.WriteByte(',')
		}
		out.WriteByte(text[i])
	}
	out.WriteString(text[end:])
	return out.String()
}

// ChineseUpperCents 将整数分转为人民币中文大写，不添加“人民币”前缀。
// 无角无分时加“整”；仅有角时以“角”结尾。负数以“负”开头。
func ChineseUpperCents(cents int64) string {
	value := magnitude(cents)
	var out strings.Builder
	if cents < 0 {
		out.WriteString("负")
	}
	out.WriteString(upperYuan(value / 100))
	out.WriteString("元")
	jiao, fen := value%100/10, value%10
	if jiao == 0 && fen == 0 {
		out.WriteString("整")
		return out.String()
	}
	if jiao > 0 {
		out.WriteString(upperDigit(jiao))
		out.WriteString("角")
	} else if value/100 > 0 {
		out.WriteString("零")
	}
	if fen > 0 {
		out.WriteString(upperDigit(fen))
		out.WriteString("分")
	}
	return out.String()
}

func magnitude(value int64) uint64 {
	if value < 0 {
		// MinInt64 无法直接取负，先偏移再转换为无符号数。
		return uint64(-(value + 1)) + 1
	}
	return uint64(value)
}

func upperDigit(value uint64) string {
	return [...]string{"零", "壹", "贰", "叁", "肆", "伍", "陆", "柒", "捌", "玖"}[value]
}

func upperYuan(value uint64) string {
	if value == 0 {
		return "零"
	}
	// 四位一组；使用万亿、亿亿，避免“兆”在不同语境中的歧义。
	units := [...]string{"", "万", "亿", "万亿", "亿亿"}
	var groups [5]uint64
	count := 0
	for value > 0 {
		groups[count] = value % 10000
		value /= 10000
		count++
	}
	var out strings.Builder
	zero := false
	for i := count - 1; i >= 0; i-- {
		group := groups[i]
		if group == 0 {
			zero = true
			continue
		}
		if out.Len() > 0 && (zero || group < 1000) {
			out.WriteString("零")
		}
		out.WriteString(upperGroup(group))
		out.WriteString(units[i])
		zero = false
	}
	return out.String()
}

func upperGroup(value uint64) string {
	units := [...]string{"仟", "佰", "拾", ""}
	var out strings.Builder
	zero := false
	for i, divisor := 0, uint64(1000); divisor > 0; i, divisor = i+1, divisor/10 {
		digit := value / divisor % 10
		if digit == 0 {
			if out.Len() > 0 {
				zero = true
			}
			continue
		}
		if zero {
			out.WriteString("零")
			zero = false
		}
		out.WriteString(upperDigit(digit))
		out.WriteString(units[i])
	}
	return out.String()
}
