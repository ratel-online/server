package royaltexas

import (
	"testing"

	"github.com/ratel-online/core/model"
	"github.com/ratel-online/core/util/poker"
	"github.com/ratel-online/server/consts"
)

func TestRoyalTexasBase(t *testing.T) {
	base := royalTexasBase()
	if len(base) != 36 {
		t.Fatalf("皇家德州牌堆应为 36 张，实际 %d 张", len(base))
	}
	count := map[int]int{}
	for _, card := range base {
		switch card.Key {
		case 1: // A
		case 6, 7, 8, 9, 10, 11, 12, 13: // 6~K
		default:
			t.Fatalf("出现非法牌面 Key=%d (%s)", card.Key, card.Desc)
		}
		count[card.Key]++
	}
	for _, key := range []int{1, 6, 7, 8, 9, 10, 11, 12, 13} {
		if count[key] != 4 {
			t.Fatalf("Key=%d 应有 4 种花色，实际 %d 张", key, count[key])
		}
	}
}

func TestCompetitionRules(t *testing.T) {
	if consts.RoyalTexasStartAmount != 2000 {
		t.Fatalf("起始积分应为 2000，实际 %d", consts.RoyalTexasStartAmount)
	}
	if consts.RoyalTexasBigBlind != 200 || consts.RoyalTexasSmallBlind != 100 {
		t.Fatalf("盲注应为 200/100，实际 %d/%d", consts.RoyalTexasBigBlind, consts.RoyalTexasSmallBlind)
	}
	if consts.RoyalTexasMinRaise != 100 {
		t.Fatalf("最小加注应为 100，实际 %d", consts.RoyalTexasMinRaise)
	}
	if consts.RoyalTexasMaxPlayers != 6 {
		t.Fatalf("人数上限应为 6，实际 %d", consts.RoyalTexasMaxPlayers)
	}
	if len(consts.GameTypesIds) != 1 || consts.GameTypesIds[0] != consts.GameTypeRoyalTexas {
		t.Fatalf("建房菜单应只开放皇家德州，实际 %v", consts.GameTypesIds)
	}
}

// 确保只用 10/J/Q/K/A 的牌堆仍能正常做 7 张牌型评估（皇家同花顺）。
func TestRoyalFlushEvaluation(t *testing.T) {
	hand := model.Pokers{
		{Key: 1, Desc: "A", Suit: model.Spade},
		{Key: 10, Desc: "10", Suit: model.Spade},
	}
	board := model.Pokers{
		{Key: 11, Desc: "J", Suit: model.Spade},
		{Key: 12, Desc: "Q", Suit: model.Spade},
		{Key: 13, Desc: "K", Suit: model.Spade},
		{Key: 1, Desc: "A", Suit: model.Heart},
		{Key: 10, Desc: "10", Suit: model.Heart},
	}
	faces, err := poker.ParseTexasFaces(hand, board)
	if err != nil {
		t.Fatalf("牌型评估失败: %v", err)
	}
	if faces.Type != model.TexasFacesTypeRoyalFlush {
		t.Fatalf("应为皇家同花顺，实际 %s", faces.Type)
	}
}
