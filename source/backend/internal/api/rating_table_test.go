package api

import (
	"fmt"
	"testing"
)

func TestPrintRatingTable(t *testing.T) {
	fmt.Println("== 0 分新人，6 人赛，各名次 × 各难度 ==")
	for _, rank := range []int{1, 3, 6} {
		row := fmt.Sprintf("第 %d 名", rank)
		for div := 1; div <= 4; div++ {
			d, _ := ratingDeltaOf(0, rank, 6, div)
			row += fmt.Sprintf("  Div.%d %+4d", div, d)
		}
		fmt.Println(row)
	}
	fmt.Println("== 0 分新人，Div.1，冠军，不同人数 ==")
	for _, n := range []int{2, 6, 20, 100} {
		d, _ := ratingDeltaOf(0, 1, n, 1)
		dm, _ := ratingDeltaOf(0, n, n, 1)
		fmt.Printf("%3d 人：冠军 %+4d，垫底 %+4d\n", n, d, dm)
	}
	fmt.Println("== 已有 800 / 1500 / 2500 分，Div.1 20 人赛 ==")
	for _, r := range []int{800, 1500, 2500} {
		d1, _ := ratingDeltaOf(r, 1, 20, 1)
		d20, _ := ratingDeltaOf(r, 20, 20, 1)
		fmt.Printf("rating %4d：冠军 %+4d，垫底 %+4d\n", r, d1, d20)
	}
}
