package moneyx

import (
	"math"
	"math/big"
	"strings"
	"testing"
)

func TestFormats(t *testing.T) {
	for _, tc := range []struct {
		cents                 int64
		plain, grouped, upper string
	}{
		{0, "0.00", "0.00", "零元整"},
		{1, "0.01", "0.01", "零元壹分"},
		{10, "0.10", "0.10", "零元壹角"},
		{11, "0.11", "0.11", "零元壹角壹分"},
		{100, "1.00", "1.00", "壹元整"},
		{101, "1.01", "1.01", "壹元零壹分"},
		{110, "1.10", "1.10", "壹元壹角"},
		{1000, "10.00", "10.00", "壹拾元整"},
		{10001, "100.01", "100.01", "壹佰元零壹分"},
		{123456, "1234.56", "1,234.56", "壹仟贰佰叁拾肆元伍角陆分"},
		{1000001, "10000.01", "10,000.01", "壹万元零壹分"},
		{1000100, "10001.00", "10,001.00", "壹万零壹元整"},
		{10010000, "100100.00", "100,100.00", "壹拾万零壹佰元整"},
		{10001000000, "100010000.00", "100,010,000.00", "壹亿零壹万元整"},
		{10000000100, "100000001.00", "100,000,001.00", "壹亿零壹元整"},
		{10000100100, "100001001.00", "100,001,001.00", "壹亿零壹仟零壹元整"},
		{100000000000000, "1000000000000.00", "1,000,000,000,000.00", "壹万亿元整"},
		{1000000000000000000, "10000000000000000.00", "10,000,000,000,000,000.00", "壹亿亿元整"},
		{math.MaxInt64, "92233720368547758.07", "92,233,720,368,547,758.07", "玖亿亿贰仟贰佰叁拾叁万亿柒仟贰佰零叁亿陆仟捌佰伍拾肆万柒仟柒佰伍拾捌元零柒分"},
		{math.MinInt64, "-92233720368547758.08", "-92,233,720,368,547,758.08", "负玖亿亿贰仟贰佰叁拾叁万亿柒仟贰佰零叁亿陆仟捌佰伍拾肆万柒仟柒佰伍拾捌元零捌分"},
	} {
		if got := FormatCents(tc.cents); got != tc.plain {
			t.Errorf("%d plain: %s", tc.cents, got)
		}
		if got := FormatThousandsCents(tc.cents); got != tc.grouped {
			t.Errorf("%d grouped: %s", tc.cents, got)
		}
		if got := ChineseUpperCents(tc.cents); got != tc.upper {
			t.Errorf("%d upper: %s, want %s", tc.cents, got, tc.upper)
		}
		if tc.cents > 0 {
			if FormatCents(-tc.cents) != "-"+tc.plain || FormatThousandsCents(-tc.cents) != "-"+tc.grouped || ChineseUpperCents(-tc.cents) != "负"+tc.upper {
				t.Errorf("negative mismatch: %d", tc.cents)
			}
		}
	}
}

func FuzzCentsRoundTrip(f *testing.F) {
	for _, n := range []int64{0, 1, -1, 99999, 100000, math.MaxInt64, math.MinInt64} {
		f.Add(n)
	}
	f.Fuzz(func(t *testing.T, n int64) {
		plain := FormatCents(n)
		value, ok := new(big.Rat).SetString(plain)
		if !ok {
			t.Fatal(plain)
		}
		value.Mul(value, big.NewRat(100, 1))
		if value.Cmp(new(big.Rat).SetInt64(n)) != 0 {
			t.Fatalf("precision lost: %d => %s", n, plain)
		}
		if strings.ReplaceAll(FormatThousandsCents(n), ",", "") != plain {
			t.Fatal("grouping changed value")
		}
		upper := ChineseUpperCents(n)
		if strings.Contains(upper, "零零") || strings.HasSuffix(upper, "零") {
			t.Fatal(upper)
		}
	})
}
