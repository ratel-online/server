package royaltexas

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/ratel-online/core/log"
	"github.com/ratel-online/server/consts"
	"github.com/ratel-online/server/database"
	"github.com/spf13/cast"
)

func bet(player *database.Player, game *database.Texas) error {
	texasPlayer := game.Player(player.ID)

	if game.RoundEnd(player.ID) {
		return nextRound(game)
	}
	if texasPlayer.Folded || texasPlayer.AllIn {
		return nextPlayer(player, game, stateBet)
	}

	database.Broadcast(player.RoomID, fmt.Sprintf("%s's turn to bet\n", player.Name), player.ID)

	// 绝对截止时间 + 连续非法输入熔断，避免靠刷屏卡住下注环节
	timer := database.NewTurnTimer(consts.BetTimeout)
	loopCount := 0
	for {
		loopCount++
		if loopCount%100 == 0 {
			log.Infof("[royalTexas.bet] Player %d (Room %d) loop count: %d, remain: %v\n", player.ID, player.RoomID, loopCount, timer.Remaining())
		}

		buf := bytes.Buffer{}
		buf.WriteString(fmt.Sprintf("Your hand: %s\n", texasPlayer.Hand.TexasString()))
		for _, p := range game.Players {
			status := "betting"
			if p.Folded {
				status = "folded"
			}
			if p.AllIn {
				status = "all in"
			}
			name := p.Name
			if p.ID == player.ID {
				name = "* You"
			}
			buf.WriteString(fmt.Sprintf("%s amount %d, total bets %d, status: %s\n", name, p.Amount(), p.Bets, status))
		}
		buf.WriteString("What do you want to do? (call/raise/fold/check/allin)\n")
		buf.WriteString(fmt.Sprintf("Min raise: %d (on top of the amount needed to call)\n", consts.RoyalTexasMinRaise))
		_ = player.WriteString(buf.String())
		ans, ok := timer.Ask(player)
		if !ok {
			ans = "fold" // 超时/断线默认弃牌
		}
		minCall := game.MaxBetAmount - texasPlayer.Bets
		minRaise := minCall + consts.RoyalTexasMinRaise

		instructions := strings.Split(ans, " ")
		switch instructions[0] {
		case "call":
			if minCall == 0 {
				_ = player.WriteString("You don't need to call, wound you like to check?\n")
				continue
			}
			if texasPlayer.Amount() < minCall {
				_ = player.WriteString("You don't have enough money to call\n")
				continue
			}
			game.Bet(texasPlayer, minCall)
			database.Broadcast(player.RoomID, fmt.Sprintf("%s call, bet %d\n", player.Name, minCall))
		case "raise":
			if len(instructions) <= 1 || instructions[1] == "" {
				_ = player.WriteString("Please input the amount you want to raise\n")
				continue
			}
			betAmount, err := cast.ToUintE(instructions[1])
			if err != nil {
				_ = player.WriteString("Invalid amount\n")
				continue
			}
			if betAmount < minRaise {
				_ = player.WriteString(fmt.Sprintf("The amount you want to raise is less than the minimum raise %d (call %d + raise %d)\n",
					minRaise, minCall, consts.RoyalTexasMinRaise))
				continue
			}
			if texasPlayer.Amount() < betAmount {
				_ = player.WriteString("You don't have enough money to raise\n")
				continue
			}
			game.Bet(texasPlayer, betAmount)
			database.Broadcast(player.RoomID, fmt.Sprintf("%s raise, bet %d\n", player.Name, betAmount))
		case "fold":
			texasPlayer.Folded = true
			game.Folded++
			database.Broadcast(player.RoomID, fmt.Sprintf("%s fold\n", player.Name))
			if game.Folded == len(game.Players)-1 {
				return settlementRound(game)
			}
		case "check":
			if texasPlayer.Bets < game.MaxBetAmount {
				_ = player.WriteString("You can't check, because someone else bet higher than you\n")
				continue
			}
			game.Bet(texasPlayer, 0)
			database.Broadcast(player.RoomID, fmt.Sprintf("%s check\n", player.Name))
		case "allin":
			betAmount := texasPlayer.Amount()
			game.Bet(texasPlayer, betAmount)
			database.Broadcast(player.RoomID, fmt.Sprintf("%s all in, bet %d\n", player.Name, betAmount))
		default:
			if timer.Invalid() {
				log.Infof("[royalTexas.bet] player %d invalid input reached limit, force fold\n", player.ID)
				texasPlayer.Folded = true
				game.Folded++
				database.Broadcast(player.RoomID, fmt.Sprintf("%s fold (invalid input limit)\n", player.Name))
				if game.Folded == len(game.Players)-1 {
					return settlementRound(game)
				}
				break
			}
			database.BroadcastChat(player, fmt.Sprintf("%s [%s] say: ", player.Name, player.Role), ans)
			continue
		}
		break
	}
	return nextPlayer(player, game, stateBet)
}
