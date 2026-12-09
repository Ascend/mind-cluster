// Copyright 2024 Huawei Technologies Co., Ltd.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package util a series of util test function
package util

import (
	"context"
	"fmt"
	"math"
	"strings"
	"syscall"
	"testing"

	"github.com/smartystreets/goconvey/convey"
	"github.com/stretchr/testify/assert"

	"ascend-common/common-utils/hwlog"
)

const (
	testHashCodeStr   = "testHashCodeStr"
	testHashCode      = "9f9046a094b85b781aca276c46c36956ed07f6de1ec1f94268bfce764e0a9606"
	testNilHashCode   = "74234e98afe7498fb5daf1f36ac2d78acc339464f950703b8c019892f982b90b"
	testHashCodeError = "2343245345"
	testMapString     = `{"0":1}`
	msTime            = 1741309200000
	dateStr           = "2025-03-07 09:00:00"
)

func init() {
	logConfig := &hwlog.LogConfig{
		OnlyToStdout: true,
	}
	if err := hwlog.InitRunLogger(logConfig, context.Background()); err != nil {
		fmt.Printf("init hwlog failed, %v\n", err)
		return
	}
}

func TestFloatRound(t *testing.T) {
	testCases := []struct {
		name     string
		input    float64
		bit      int
		expected float64
	}{
		// Positive number test
		{name: "Positive numbers retain 0 decimal places", input: 123.456, bit: 0, expected: 123.0},
		{name: "Positive numbers retain 2 decimal places and round up", input: 123.4567, bit: 2, expected: 123.46},
		{name: "Positive numbers retain 3 decimal places and do not carry", input: 123.4564, bit: 3, expected: 123.456},
		{name: "The positive number is rounded to 0.5.", input: 2.5, bit: 0, expected: 3.0},

		// Negative number test
		{name: "Negative numbers retain 0 decimal places", input: -123.756, bit: 0, expected: -124.0},
		{name: "Negative numbers are rounded to 2 decimal places", input: -123.4567, bit: 2, expected: -123.46},
		{name: "Negative numbers are rounded to 0.5", input: -3.5, bit: 0, expected: -3.0},

		// Special value test
		{name: "Zero value is rounded to 3 decimal places", input: 0.0, bit: 3, expected: 0.0},
		{name: "Keep 5 decimal places for the smallest positive number", input: 0.000000123, bit: 5, expected: 0.00000},

		// Boundary Testing
		{name: "Keep 15 decimal places (maximum supported precision)", input: 0.1234567890123456789, bit: 15,
			expected: 0.123456789012346},
		{name: "Negative precision", input: 123.456, bit: -1, expected: math.NaN()},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			actual := FloatRound(tc.input, tc.bit)
			if math.IsNaN(tc.expected) {
				assert.True(t, math.IsNaN(actual))
			} else {
				assert.Equal(t, tc.expected, actual, "Precision: %d decimal places", tc.bit)
				// Verify that the accuracy error is within 1e-bit
				assert.InDelta(t, tc.expected, actual, math.Pow10(-tc.bit))
			}
		})
	}
}

func TestNewSignalWatcher(t *testing.T) {
	convey.Convey("TestNewSignalWatcher", t, func() {
		signalChan := NewSignalWatcher(syscall.SIGINT)
		convey.So(len(signalChan), convey.ShouldEqual, 0)
	})
}

func TestEqualDataHash(t *testing.T) {
	convey.Convey("TestEqualDataHash", t, func() {
		convey.Convey("checkCode is nil", func() {
			result := EqualDataHash("", nil)
			convey.So(result, convey.ShouldEqual, false)
		})
		convey.Convey("data not equals checkCode", func() {
			result := EqualDataHash(testHashCode, testHashCodeError)
			convey.So(result, convey.ShouldEqual, false)
		})
		convey.Convey("data equals checkCode", func() {
			result := EqualDataHash(testHashCode, testHashCodeStr)
			convey.So(result, convey.ShouldEqual, true)
		})
	})
}

func TestMakeDataHash(t *testing.T) {
	convey.Convey("TestMakeDataHash", t, func() {
		convey.Convey("data is nil", func() {
			result := MakeDataHash(nil)
			convey.So(result, convey.ShouldEqual, testNilHashCode)
		})
		convey.Convey("data is function", func() {
			result := MakeDataHash(func() {})
			convey.So(result, convey.ShouldEqual, "")
		})
		convey.Convey("data equals checkCode", func() {
			result := MakeDataHash(testHashCodeStr)
			convey.So(result, convey.ShouldEqual, testHashCode)
		})
	})
}

func TestObjToString(t *testing.T) {
	convey.Convey("TestObjToString", t, func() {
		convey.Convey("data is nil", func() {
			result := ObjToString(nil)
			convey.So(result, convey.ShouldEqual, "null")
		})
		convey.Convey("data is emtpy", func() {
			result := ObjToString("")
			convey.So(result, convey.ShouldEqual, `""`)
		})
		convey.Convey("data is string", func() {
			result := ObjToString(testHashCodeStr)
			convey.So(result, convey.ShouldEqual, `"`+testHashCodeStr+`"`)
		})
		convey.Convey("data is map", func() {
			data := map[int]int{
				0: 1,
			}
			result := ObjToString(data)
			convey.So(result, convey.ShouldEqual, testMapString)
		})
		convey.Convey("data is function", func() {
			result := ObjToString(func() {})
			convey.So(result, convey.ShouldEqual, "")
		})
	})
}

func TestMaxInt(t *testing.T) {
	convey.Convey("test MaxInt", t, func() {
		convey.Convey("x < y", func() {
			convey.So(MaxInt(0, 1), convey.ShouldEqual, 1)
		})
	})
	convey.Convey("test MaxInt", t, func() {
		convey.Convey("x >= y", func() {
			convey.So(MaxInt(1, 0), convey.ShouldEqual, 1)
		})
	})
}

// TestStringSliceToIntSlice test the func of string slice to int slice
func TestStringSliceToIntSlice(t *testing.T) {
	convey.Convey("test StringSliceToIntSlice ", t, func() {
		convey.Convey("nil slice", func() {
			strSlice := []string{"0", "1", "2"}
			result := StringSliceToIntSlice(strSlice)
			compareIntSliceIsSame(result, []int{0, 1, 2})
		})
		convey.Convey("failed convert str slice to int slice", func() {
			strSlice := []string{"xx", "yy", "zz"}
			result := StringSliceToIntSlice(strSlice)
			convey.So(result, convey.ShouldBeNil)
		})
	})
}

func compareIntSliceIsSame(slice1, slice2 []int) {
	convey.So(len(slice1), convey.ShouldEqual, len(slice2))
	if len(slice1) != len(slice2) {
		return
	}
	for i, _ := range slice1 {
		convey.So(slice1[i], convey.ShouldEqual, slice2[i])
	}
}

func TestMarshalData(t *testing.T) {
	convey.Convey("Test marshalData", t, func() {
		convey.Convey("data is function", func() {
			result := marshalData(func() {})
			convey.So(result, convey.ShouldBeNil)
		})
		convey.Convey("data is string", func() {
			result := marshalData(testHashCodeStr)
			convey.So(result, convey.ShouldNotBeNil)
		})
	})
}

func TestRemoveSliceDuplicateElement(t *testing.T) {
	convey.Convey("Test RemoveSliceDuplicateElement", t, func() {
		mockSlice := []string{"1", "2", "2", "3", "4", "4", "5"}
		result := RemoveSliceDuplicateElement(mockSlice)
		compareStringSliceIsSame(result, []string{"1", "2", "3", "4", "5"})
	})
}

func compareStringSliceIsSame(slice1, slice2 []string) {
	convey.So(len(slice1), convey.ShouldEqual, len(slice2))
	if len(slice1) != len(slice2) {
		return
	}
	for i, _ := range slice1 {
		convey.So(slice1[i], convey.ShouldEqual, slice2[i])
	}
}

func TestDeepCopyForObejct(t *testing.T) {
	type args struct {
		Data map[string][]int
		Map  map[string]map[string]string
	}

	t.Run("TestDeepCopy for object", func(t *testing.T) {
		a := args{Data: make(map[string][]int)}
		a.Data["111"] = []int{1, 2, 3, 4}
		a.Data["222"] = []int{5, 6, 7, 8}
		b := new(args)
		if err := DeepCopy(b, a); err != nil {
			t.Errorf("DeepCopy() error = %v", err)
		}
		a.Data["111"] = append(a.Data["111"], 5, 6, 7, 8)
		b.Data["222"] = append(b.Data["222"], 1, 2, 3, 4)

		if len(a.Data["111"]) == len(b.Data["111"]) || len(a.Data["222"]) == len(b.Data["222"]) {
			t.Errorf("DeepCopy() failed")
		}

		a.Map = make(map[string]map[string]string)
		a.Map["111"] = make(map[string]string)
		a.Map["111"]["111"] = "111"
		DeepCopy(b, a)
		b.Map["222"] = make(map[string]string)
		if _, ok := a.Map["222"]; ok {
			t.Errorf("DeepCopy() failed")
		}
	})
}

func TestDeepCopyForMap(t *testing.T) {
	type args struct {
		Data map[string][]int
		Map  map[string]map[string]string
	}

	t.Run("TestDeepCopy for map", func(t *testing.T) {
		a := make(map[string]string)
		a["111"] = "111"
		b := new(map[string]string)
		if err := DeepCopy(b, a); err != nil {
			t.Errorf("DeepCopy() error = %v", err)
		}
		(*b)["222"] = "222"
		if _, ok := a["222"]; ok {
			t.Errorf("DeepCopy() failed")
		}
	})

	t.Run("TestDeepCopy for map with pointer value", func(t *testing.T) {
		a := make(map[string]*args)
		a["111"] = &args{
			Data: make(map[string][]int),
			Map:  make(map[string]map[string]string),
		}
		b := new(map[string]*args)
		if err := DeepCopy(b, a); err != nil {
			t.Errorf("DeepCopy() error = %v", err)
		}
		c := *b
		c["111"].Data["111"] = []int{1, 2, 3, 4}
		if len(a["111"].Data["111"]) > 0 {
			t.Errorf("DeepCopy() failed")
		}
	})
}

func TestRemoveDuplicates(t *testing.T) {
	convey.Convey("test func RemoveDuplicates", t, func() {
		const expLen = 3
		oriSli := []int{0, 2, 1, 2}
		res := RemoveDuplicates(oriSli)
		convey.So(len(res), convey.ShouldEqual, expLen)
	})
}

func TestAbs(t *testing.T) {
	convey.Convey("test Abs", t, func() {
		x := -1
		convey.So(Abs(x), convey.ShouldEqual, 1)
		x = 0
		convey.So(Abs(x), convey.ShouldEqual, 0)
	})
}

func TestDeleteStringSliceItem(t *testing.T) {
	convey.Convey("test DeleteStringSliceItem", t, func() {
		srcSlice := []string{testHashCode, testHashCodeStr, testHashCode}
		srcSlice = DeleteStringSliceItem(srcSlice, testNilHashCode)
		srcSlice = DeleteStringSliceItem(srcSlice, testHashCode)
		convey.So(len(srcSlice), convey.ShouldEqual, 1)
		convey.So(srcSlice[0], convey.ShouldEqual, testHashCodeStr)
	})
}

func TestReadableMsTime(t *testing.T) {
	convey.Convey("test ReadableMsTime", t, func() {
		convey.So(ReadableMsTime(msTime), convey.ShouldEqual, dateStr)
	})
}

func TestIsSliceContain(t *testing.T) {
	convey.Convey("test IsSliceContain", t, func() {
		convey.Convey("case targetSlice is nil", func() {
			convey.ShouldBeFalse(IsSliceContain(nil, nil), false)
		})
		convey.Convey("case targetSlice type is not slice or array", func() {
			convey.ShouldBeFalse(IsSliceContain(nil, ""), false)
		})
		convey.Convey("case targetSlice contain keyword", func() {
			convey.ShouldBeFalse(IsSliceContain("", []string{""}), true)
		})
		convey.Convey("case targetSlice not contain keyword", func() {
			convey.ShouldBeFalse(IsSliceContain("", []string{}), true)
		})
	})
}

func TestMergeStringMapList(t *testing.T) {
	convey.Convey("Test mergeStringMapList", t, func() {
		convey.Convey("When new is nil then return old map", func() {
			var oldMap map[string]string = nil
			newMap := map[string]string{"key1": "value1"}
			MergeStringMapList(oldMap, newMap)
			convey.So(oldMap, convey.ShouldBeNil)

			oldMap = map[string]string{"key1": "value1"}
			newMap = nil
			MergeStringMapList(oldMap, newMap)
			convey.So(oldMap, convey.ShouldResemble, map[string]string{"key1": "value1"})
		})

		convey.Convey("When new contains new key-value pairs then return expectedMap", func() {
			oldMap := map[string]string{"key1": "value1"}
			newMap := map[string]string{"key2": "value2", "key3": "value3"}
			expectedMap := map[string]string{"key1": "value1", "key2": "value2", "key3": "value3"}
			MergeStringMapList(oldMap, newMap)
			convey.So(oldMap, convey.ShouldResemble, expectedMap)
		})
	})
}

func TestMergeStringMapListOnlyNewKeys(t *testing.T) {
	convey.Convey("Test MergeStringMapListOnlyNewKeys", t, func() {
		convey.Convey("When new contains new key, then return expectedMap", func() {
			oldMap := map[string]string{"key1": "value1"}
			newMap := map[string]string{"key1": "value2", "key3": "value3"}
			expectedMap := map[string]string{"key1": "value1", "key3": "value3"}
			MergeStringMapListOnlyNewKeys(oldMap, newMap)
			convey.So(oldMap, convey.ShouldResemble, expectedMap)
		})
	})
}

func TestSplitMapToSafeChunks(t *testing.T) {
	const kB = 1024
	// Use a simple serialize function for generic tests
	serialize := func(m map[string]string) string {
		return ObjToString(m)
	}

	convey.Convey("TestSplitMapToSafeChunks", t, func() {
		convey.Convey("nil map returns empty", func() {
			result := SplitMapToSafeChunks[string](nil, 1*kB, serialize)
			convey.So(len(result), convey.ShouldEqual, 0)
		})
		convey.Convey("empty map returns empty", func() {
			result := SplitMapToSafeChunks(map[string]string{}, 1*kB, serialize)
			convey.So(len(result), convey.ShouldEqual, 0)
		})
		convey.Convey("data under limit fits in one chunk", func() {
			data := map[string]string{"k1": "v1", "k2": "v2"}
			result := SplitMapToSafeChunks(data, 1*kB, serialize)
			convey.So(len(result), convey.ShouldEqual, 1)
			convey.So(result[0], convey.ShouldNotBeEmpty)
		})
		convey.Convey("data exactly at limit fits in one chunk", func() {
			data := map[string]string{"k1": "v1"}
			serialized := serialize(data)
			result := SplitMapToSafeChunks(data, len(serialized), serialize)
			convey.So(len(result), convey.ShouldEqual, 1)
		})
		convey.Convey("data exceeding limit splits into chunks, each at or under limit", func() {
			maxSize := 100
			payload := strings.Repeat("x", 50)
			data := map[string]string{}
			for i := 0; i < 100; i++ {
				data[fmt.Sprintf("key%d", i)] = payload
			}
			result := SplitMapToSafeChunks(data, maxSize, serialize)
			convey.So(len(result), convey.ShouldBeGreaterThan, 1)
			for i := range result {
				convey.So(len(result[i]), convey.ShouldBeLessThanOrEqualTo, maxSize)
			}
		})
		convey.Convey("non-last chunks are filled close to limit", func() {
			maxSize := 100 * kB
			payload := strings.Repeat("a", 200)
			data := map[string]string{}
			for i := 0; i < 600; i++ {
				data[fmt.Sprintf("key%d", i)] = payload
			}
			result := SplitMapToSafeChunks(data, maxSize, serialize)
			convey.So(len(result), convey.ShouldBeGreaterThan, 1)
			for i := range result {
				convey.So(len(result[i]), convey.ShouldBeLessThanOrEqualTo, maxSize)
				if i < len(result)-1 {
					convey.So(len(result[i]),
						convey.ShouldBeGreaterThan, maxSize*4/5)
				}
			}
		})
		convey.Convey("single entry exceeding limit returns as-is", func() {
			payload := strings.Repeat("z", 2000)
			data := map[string]string{"huge": payload}
			result := SplitMapToSafeChunks(data, 100, serialize)
			convey.So(len(result), convey.ShouldEqual, 1)
		})
		convey.Convey("large number of entries splits without overflow", func() {
			maxSize := 100 * kB
			data := map[string]string{}
			for i := 0; i < 10000; i++ {
				data[fmt.Sprintf("k%d", i)] = "v"
			}
			result := SplitMapToSafeChunks(data, maxSize, serialize)
			convey.So(len(result), convey.ShouldBeGreaterThanOrEqualTo, 1)
			for i := range result {
				convey.So(len(result[i]), convey.ShouldBeLessThanOrEqualTo, maxSize)
			}
		})
	})
}

func TestBinarySearchMaxFit(t *testing.T) {
	convey.Convey("TestBinarySearchMaxFit", t, func() {
		convey.Convey("all prefixes fit within maxSize", func() {
			const length = 5
			cost := func(k int) int { return k * 10 }
			convey.So(BinarySearchMaxFit(length, length*10, cost), convey.ShouldEqual, length)
		})
		convey.Convey("exact boundary is inclusive", func() {
			cost := func(k int) int { return k * 10 }
			convey.So(BinarySearchMaxFit(10, 40, cost), convey.ShouldEqual, 4)
		})
		convey.Convey("cost of first prefix exceeds maxSize returns 0", func() {
			cost := func(k int) int { return k * 10 }
			convey.So(BinarySearchMaxFit(10, 5, cost), convey.ShouldEqual, 0)
		})
		convey.Convey("middle split returns largest k that still fits", func() {
			cost := func(k int) int { return k * 10 }
			convey.So(BinarySearchMaxFit(10, 65, cost), convey.ShouldEqual, 6)
		})
		convey.Convey("length is zero returns 0", func() {
			cost := func(k int) int { return k * 10 }
			convey.So(BinarySearchMaxFit(0, 100, cost), convey.ShouldEqual, 0)
		})
	})
}

func TestBinarySearch(t *testing.T) {
	convey.Convey("TestBinarySearchFloat", t, func() {
		convey.Convey("float binary search should return how many item meet the capacity", func() {
			items := []float64{1.2, 1.3, 1.4, 1.5, 1.6, 1.7}
			capa := 3.9
			low, high := 1, len(items)
			for low <= high {
				mid := (low + high) / 2
				subset := 0.0
				for i := 0; i < mid; i++ {
					subset += items[i]
				}
				if subset <= capa {
					low = mid + 1
				} else {
					high = mid - 1
				}
			}
			convey.So(high, convey.ShouldEqual, 3)
		})
	})

	convey.Convey("TestBinarySearchInteger", t, func() {
		convey.Convey("integer binary search should return how many item meet the capacity", func() {
			items := []int{1, 1, 1}
			capa := 2
			low, high := 1, len(items)
			for low <= high {
				mid := (low + high) / 2
				subset := 0
				for i := 0; i < mid; i++ {
					subset += items[i]
				}
				if subset <= capa {
					low = mid + 1
				} else {
					high = mid - 1
				}
			}
			convey.So(high, convey.ShouldEqual, 2)
		})
	})
}
