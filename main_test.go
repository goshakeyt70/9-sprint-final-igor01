package main

import (
	"errors"
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	testCases := []struct {
		testName       string
		inputLength    int
		expectedLength int
		expectError    bool
	}{
		// Крайние случаи:
		{
			// Отрицательный размер.
			// Функция должна работать без паники, т.е. корректно.
			testName:       "отрицательный_размер",
			inputLength:    -1,
			expectedLength: 0,
			expectError:    true,
		},

		{
			// Отрицательный размер с большим значением.
			testName:       "большой_отрицательный размер",
			inputLength:    -1_000_000,
			expectedLength: 0,
			expectError:    true,
		},

		{			
			// Ожидается пустой слайс длиной 0, не nil
			testName:       "нулевой_размер",
			inputLength:    0,
			expectedLength: 0,
			expectError:    false,
		},

		// Граничные случаи:
		{
			// Ровно один элемент
			// Проверяется, что генератор корректноо работает при size == 1.
			testName:       "один_элемент",
			inputLength:    1,
			expectedLength: 1,
			expectError:    false,
		},

		{			
			testName:       "два_элемента",
			inputLength:    2,
			expectedLength: 2,
			expectError:    false,
		},

		{
			// Размер равен числу горутин (ChunksCount = 8).
			testName:       "размер_равен_ChunksCount",
			inputLength:    ChunksCount,
			expectedLength: ChunksCount,
			expectError:    false,
		},

		{
			// Размер меньше числа горутин (ChunksCount).
			testName:       "размер_меньше_ChunksCount",
			inputLength:    ChunksCount - 1,
			expectedLength: ChunksCount - 1,
			expectError:    false,
		},

		// Стандартные случаи:
		{
			// Небольшой размер массива для быстрого теста.
			testName:       "стандартный_небольшой_размер",
			inputLength:    100,
			expectedLength: 100,
			expectError:    false,
		},

		{
			// Большой размер массива.
			testName:       "стандартный большой размер",
			inputLength:    10_000,
			expectedLength: 10_000,
			expectError:    false,
		},

		{
			// Очень большой  размер массива.
			testName:       "стадартный очень большой размер",
			inputLength:    1_000_000,
			expectedLength: 1_000_000,
			expectError:    false,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.testName, func(tt *testing.T) {
			result, err := generateRandomElements(tc.inputLength)
			// Проверка наличия или отсутствия ошибки.
			if (err != nil) != tc.expectError {
				tt.Fatalf("generateRandomElements(%d): ожидалось наличие ошибки = %t, получена ошибка: %v", tc.expectedLength, tc.expectError, err)
			}
			
			if len(result) != tc.expectedLength {
				tt.Errorf("generateRandomElements(%d): ожидаемая длина %d, получена %d", tc.inputLength, tc.expectedLength, len(result))
			}

			for i, v := range result {
				if v < 0 || v >= 100_000_000 {
					tt.Errorf("generateRandomElements(%d): элемент [%d] = %d вне диапозона от 0 до 100_000_000", tc.inputLength, i, v)
					tt.FailNow()
				}
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	testCases := []struct {
		testName         string
		inputSlice       []int
		expectedMax      int
		expectError      bool
		expectedErrorMsg string
	}{
		// >>> Крайние случаи <<<
		{
			testName:         "nil_слайс",
			inputSlice:       nil,
			expectedMax:      0,
			expectError:      true,
			expectedErrorMsg: "cannot find maximum in an empty slice",
		},

		{
			testName:         "пустой_слайс",
			inputSlice:       []int{},
			expectedMax:      0,
			expectError:      true,
			expectedErrorMsg: "cannot find maximum in an empty slice",
		},

		{
			testName:         "один_нулевой_элемент",
			inputSlice:       []int{0},
			expectedMax:      0,
			expectError:      false,
			expectedErrorMsg: "",
		},

		{
			testName:         "один_отрицательный_элемент",
			inputSlice:       []int{-444},
			expectedMax:      -444,
			expectError:      false,
			expectedErrorMsg: "",
		},

		{
			testName:         "один_элемент",
			inputSlice:       []int{99},
			expectedMax:      99,
			expectError:      false,
			expectedErrorMsg: "",
		},

		// >>> Граничные случаи: два элемента <<<
		{
			testName:         "два_элемента_максимальный_первый",
			inputSlice:       []int{999, 9},
			expectedMax:      999,
			expectError:      false,
			expectedErrorMsg: "",
		},

		{
			testName:         "два_элемента_максимальный_второй",
			inputSlice:       []int{8, 888},
			expectedMax:      888,
			expectError:      false,
			expectedErrorMsg: "",
		},

		{
			testName:         "два_равных_элемента",
			inputSlice:       []int{55555, 55555},
			expectedMax:      55555,
			expectError:      false,
			expectedErrorMsg: "",
		},

		//  >>> Позиция максимума <<<
		{
			// Максимум распологается на первой позиции.
			testName:         "максимум_в_начале",
			inputSlice:       []int{111, 11, 22, 33, 44, 55, 66},
			expectedMax:      111,
			expectError:      false,
			expectedErrorMsg: "",
		},

		{
			// Максимум располагается в середине.
			testName:         "максимум_в_середине",
			inputSlice:       []int{11, 22, 33, 5555, 44, 55, 66},
			expectedMax:      5555,
			expectError:      false,
			expectedErrorMsg: "",
		},

		{
			// Максимум распологается на последней позиции.
			testName:         "максимум_в_конце",
			inputSlice:       []int{11, 33, 55, 77, 99, 111, 999},
			expectedMax:      999,
			expectError:      false,
			expectedErrorMsg: "",
		},

		// >>> Однородные элементы <<<
		{
			testName:         "все_элементы_одинаковые",
			inputSlice:       []int{17, 17, 17, 17, 17, 17},
			expectedMax:      17,
			expectError:      false,
			expectedErrorMsg: "",
		},

		{
			testName:         "все_элементы_имеют_значение_ноль",
			inputSlice:       []int{0, 0, 0, 0, 0, 0},
			expectedMax:      0,
			expectError:      false,
			expectedErrorMsg: "",
		},

		// >>> Отрицательные числа <<<
		{
			testName:         "все_числа_отрицательные",
			inputSlice:       []int{-999, -8888, -777, -5, -444, -33333},
			expectedMax:      -5,
			expectError:      false,
			expectedErrorMsg: "",
		},

		{
			testName:         "смесь_положительных_и_отрицательных",
			inputSlice:       []int{555, 9, -22, 8888, -777, -9},
			expectedMax:      8888,
			expectError:      false,
			expectedErrorMsg: "",
		},

		{
			testName:         "ноль_является_максимумом_среди_отрицательных",
			inputSlice:       []int{-9, -22, -123, 0, -7, -87},
			expectedMax:      0,
			expectError:      false,
			expectedErrorMsg: "",
		},

		{
			// Длинная последовательность элементов: 20 элементов.
			testName:         "двадцать_элементов_максимум_последний",
			inputSlice:       []int{2, 4, 6, 8, 10, 12, 14, 16, 18, 20, 22, 24, 26, 28, 30, 32, 34, 36, 38, 222},
			expectedMax:      222,
			expectError:      false,
			expectedErrorMsg: "",
		},

		{
			// Очень большие значения элементов.
			testName:         "значения_элементов_близкие_к_ста_миллионам",
			inputSlice:       []int{99_999_990, 99_999_991, 99_999_992, 99_999_993, 99_999_994, 99_999_995},
			expectedMax:      99_999_995,
			expectError:      false,
			expectedErrorMsg: "",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.testName, func(tt *testing.T) {
			got, err := maximum(tc.inputSlice)

			// 1. Проверка наличия ошибки.
			if tc.expectError {
				if err == nil {
					tt.Fatalf("maximum(%v): ожидалась ошибка, но функция выполнилась успешно", tc.inputSlice)
				}
				if err.Error() != tc.expectedErrorMsg {
					tt.Errorf("maximum(%v): ожидилась ошибка %q, получена %q", tc.inputSlice, tc.expectedErrorMsg, err.Error())
				}
				return
			}
			// 2. Проверка на неожиданную ошибку.
			if err != nil {
				tt.Fatalf("maximum(%v): неожиданная ошибка: %v", tc.inputSlice, err)
			}
			// 3. Проверка результата вычисления.
			if got != tc.expectedMax {
				tt.Errorf("maximum(%v) = %d, ожидалось %d", tc.inputSlice, got, tc.expectedMax)
			}

		})
	}

}

func TestMaxChunks(t *testing.T) {
	testCases := []struct {
		testName         string
		inputSlice       []int
		expectedMax      int
		expectError      bool
		expectedErrorVar error
	}{
		// >>> Крайние случаи <<<
		{
			testName:         "nil_слайс",
			inputSlice:       nil,
			expectedMax:      0,
			expectError:      true,
			expectedErrorVar: ErrEmptySlice,
		},

		{
			testName:         "пустой_слайс",
			inputSlice:       []int{},
			expectedMax:      0,
			expectError:      true,
			expectedErrorVar: ErrEmptySlice,
		},

		{
			testName:         "один_элемент",
			inputSlice:       []int{99},
			expectedMax:      99,
			expectError:      false,
			expectedErrorVar: nil,
		},

		{
			testName:         "один_отрицательный элемент",
			inputSlice:       []int{-999},
			expectedMax:      -999,
			expectError:      false,
			expectedErrorVar: nil,
		},

		// >>> Размер последовательности равен ChunksCount <<<
		{
			testName:         "размер_равен_ChunksCount_максимум_на_первой_позиции",
			inputSlice:       []int{778, 777, 776, 775, 774, 773, 772, 771},
			expectedMax:      778,
			expectError:      false,
			expectedErrorVar: nil,
		},

		{
			testName:         "размер_равен_ChunksCount_максимум_на_восьмой_позиции",
			inputSlice:       []int{1111, 2222, 3333, 4444, 5555, 6666, 7777, 8888},
			expectedMax:      8888,
			expectError:      false,
			expectedErrorVar: nil,
		},

		// >>> Размер последовательности меньше ChunksCount <<<
		{
			testName:         "размер_меньше_ChunksCount",
			inputSlice:       []int{23, 11, 32, 44, 77777, 888, 2},
			expectedMax:      77777,
			expectError:      false,
			expectedErrorVar: nil,
		},

		{
			testName:         "размер_меньше_ChunksCount_последовательность_отсортирована",
			inputSlice:       []int{1, 12, 113, 1114, 11115, 111116, 1111117},
			expectedMax:      1111117,
			expectError:      false,
			expectedErrorVar: nil,
		},

		// >>> Однородные значения <<<
		{
			testName:         "все_элементы_одинаковые",
			inputSlice:       []int{17, 17, 17, 17, 17, 17, 17, 17, 17, 17, 17, 17, 17, 17, 17, 17},
			expectedMax:      17,
			expectError:      false,
			expectedErrorVar: nil,
		},

		{
			testName:         "все_элементы_имеют_значение_ноль",
			inputSlice:       []int{0, 0, 0, 0, 0, 0, 0, 0},
			expectedMax:      0,
			expectError:      false,
			expectedErrorVar: nil,
		},

		// >>> Отрицательные числа <<<
		{
			testName:         "все_числа_отрицательные",
			inputSlice:       []int{-999, -8888, -777, -5, -444, -33333, -445, -1000, -22223, -7},
			expectedMax:      -5,
			expectError:      false,
			expectedErrorVar: nil,
		},

		{
			testName:         "смесь_положительных_и_отрицательных",
			inputSlice:       []int{555, 9, -22, 8888, -777, -9, 33, -33, -8888, 22},
			expectedMax:      8888,
			expectError:      false,
			expectedErrorVar: nil,
		},

		{
			testName:         "ноль_является_максимумом_среди_отрицательных",
			inputSlice:       []int{-9, -22, -123, 0, -7, -87, -33, -777, -33333, -1000},
			expectedMax:      0,
			expectError:      false,
			expectedErrorVar: nil,
		},

		// >>> Размер больше ChunksCount, кратный ChunksCount. <<<
		{
			testName:         "кратный_ChunksCount_без_хвоста",
			inputSlice:       []int{2, 4, 6, 8, 10, 12, 14, 16, 18, 20, 22, 24, 26, 28, 30, 32, 34, 36, 38, 222, 40, 42, 44, 46},
			expectedMax:      222,
			expectError:      false,
			expectedErrorVar: nil,
		},

		// >>> Размер больше ChunksCount, не кратный ChunksCount, так называемая проверка обработки хвоста. <<<
		{
			testName:         "не_кратный_ChunksCount_максимум_в_середине_последовательности",
			inputSlice:       []int{2, 4, 6, 8, 10, 12, 14, 16, 18, 20, 22, 222, 24, 26, 28, 30, 32, 34, 36, 38},
			expectedMax:      222,
			expectError:      false,
			expectedErrorVar: nil,
		},

		{
			testName:         "не_кратный_ChunksCount_максимум_в_хвосте_последовательности",
			inputSlice:       []int{2, 4, 6, 8, 10, 12, 14, 16, 18, 20, 22, 24, 26, 28, 30, 32, 34, 36, 38, 222},
			expectedMax:      222,
			expectError:      false,
			expectedErrorVar: nil,
		},

		// >>> Большой массив для проверки параллельности пути <<<
		{
			// 1000 элементов. Генерируется вручную: максимум 77777 в позиции 500.
			testName: "большой_массив_1000_элементов",
			inputSlice: func() []int {
				s := make([]int, 1000)
				for i := range s {
					s[i] = i + 11
				}
				s[500] = 77777
				return s
			}(),
			expectedMax:      77777,
			expectError:      false,
			expectedErrorVar: nil,
		},

		// >>> Большой массив не кратный ChunksCount <<<
		{
			// 250 элементов. Генерируется вручную: максимум 77777.
			testName: "двести_пятьдесят_элементов_максимум_в_конце",
			inputSlice: func() []int {
				s := make([]int, 250)
				for i := range s {
					s[i] = i
				}
				s[249] = 77777
				return s
			}(),
			expectedMax:      77777,
			expectError:      false,
			expectedErrorVar: nil,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.testName, func(tt *testing.T) {
			got, err := maxChunks(tc.inputSlice)

			// 1. Провека наличия ошибки.
			if tc.expectError {
				if err == nil {
					tt.Fatalf("maxChunks(%v): ожидалась ошибка, но функция выполнилась успешно", tc.inputSlice)
				}
				if !errors.Is(err, tc.expectedErrorVar) {
					tt.Errorf("macChunks(%v): ожидалась ошибка %q, получена %q", tc.inputSlice, tc.expectedErrorVar, err)
				}
				return
			}
			// 2. Проверка на неожиданную ошибку.
			if err != nil {
				tt.Fatalf("maxChunks(%v): неожиданная ошибка: %v", tc.inputSlice, err)
			}
			// 3. Проверка результата вычисления.
			if got != tc.expectedMax {
				tt.Errorf("maxChunks(%v) = %d, ожидалось %d", tc.inputSlice, got, tc.expectedMax)
			}

		})
	}
}