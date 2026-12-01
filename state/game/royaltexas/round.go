package royaltexas

import (
	"bytes"
	"fmt"

	"github.com/ratel-online/core/model"
	"github.com/ratel-online/core/util/poker"
	"github.com/ratel-online/server/consts"
	"github.com/ratel-online/server/database"
)

// blindAmount 返回实际可收取的盲注（筹码不足时按剩余筹码）。
func blindAmount(balance, blind uint) uint {
	if balance < blind {
		return balance
	}
	return blind
}

// postBlind 收取盲注：直接扣筹码而不改动 MaxBetPlayer（保留大盲的最后行动权），
// 同时把实际收取的筹码计入底池，避免盲注从牌桌上消失。
func postBlind(game *database.Texas, player *database.TexasPlayer, blind uint) {
	amount := blindAmount(player.Amount(), blind)
	if amount == 0 {
		return
	}
	player.Bet(amount)
	game.Pot += amount
	if player.Amount() == 0 {
		player.AllIn = true
		game.AllIn++
	}
}

func nextRound(game *database.Texas) error {
	switch game.Round {
	case "start":
		return preFlopRound(game)
	case "per-flop":
		return flopRound(game)
	case "flop":
		return turnRound(game)
	case "turn":
		return riverRound(game)
	case "river":
		return settlementRound(game)
	default:
		return consts.ErrorsUnknownTexasRound
	}
}

func preFlopRound(game *database.Texas) error {
	game.Round = "per-flop"

	// 比赛服按盲注收筹码：筹码不足时按剩余筹码全下，实际收取的盲注计入底池
	postBlind(game, game.BBPlayer(), consts.RoyalTexasBigBlind)
	postBlind(game, game.SBPlayer(), consts.RoyalTexasSmallBlind)

	for id := range database.RoomPlayers(game.Room.ID) {
		player := database.GetPlayer(id)
		texasPlayer := game.Player(id)

		buf := bytes.Buffer{}
		buf.WriteString(fmt.Sprintf("Game starting!\n"))
		buf.WriteString(fmt.Sprintf("Royal Texas: only 6-A, BB %d / SB %d, min raise %d\n",
			consts.RoyalTexasBigBlind, consts.RoyalTexasSmallBlind, consts.RoyalTexasMinRaise))
		if game.SBPlayer().ID != player.ID {
			buf.WriteString(fmt.Sprintf("Your hand: %s\n", texasPlayer.Hand.TexasString()))
		}
		if game.BBPlayer().ID == player.ID {
			buf.WriteString(fmt.Sprintf("You are big blind, bet %d automatically.\n", consts.RoyalTexasBigBlind))
		} else {
			buf.WriteString(fmt.Sprintf("Big blind: %s, Bet %d\n", game.Players[game.BB].Name, consts.RoyalTexasBigBlind))
		}
		if game.SBPlayer().ID == player.ID {
			buf.WriteString(fmt.Sprintf("You are small blind, bet %d automatically.\n", consts.RoyalTexasSmallBlind))
		} else {
			buf.WriteString(fmt.Sprintf("Small blind: %s, Bet %d\n", game.Players[game.SB].Name, consts.RoyalTexasSmallBlind))
			buf.WriteString(fmt.Sprintf("Pre-flop round, please wait for small blind %s to bet\n", game.Players[game.SB].Name))
		}
		_ = player.WriteString(buf.String())
	}
	game.SBPlayer().State <- stateBet
	return nil
}

func flopRound(game *database.Texas) error {
	game.Round = "flop"
	game.MaxBetPlayer = nil
	game.Board = append(game.Board, game.Pool[1:4]...)
	game.Pool = game.Pool[4:]
	database.Broadcast(game.Room.ID, fmt.Sprintf("Flop round, board: %s\n", game.Board.TexasString()))
	game.SBPlayer().State <- stateBet
	return nil
}

func turnRound(game *database.Texas) error {
	game.Round = "turn"
	game.MaxBetPlayer = nil
	game.Board = append(game.Board, game.Pool[1:2]...)
	game.Pool = game.Pool[2:]
	database.Broadcast(game.Room.ID, fmt.Sprintf("Turn round, board: %s\n", game.Board.TexasString()))
	game.SBPlayer().State <- stateBet
	return nil
}

func riverRound(game *database.Texas) error {
	game.Round = "river"
	game.MaxBetPlayer = nil
	game.Board = append(game.Board, game.Pool[1:2]...)
	game.Pool = game.Pool[2:]
	database.Broadcast(game.Room.ID, fmt.Sprintf("River round, board: %s\n", game.Board.TexasString()))
	game.SBPlayer().State <- stateBet
	return nil
}

func settlementRound(game *database.Texas) error {
	buf := bytes.Buffer{}
	buf.WriteString("Settlement round\n")
	buf.WriteString(fmt.Sprintf("Board: %s\n", game.Board.TexasString()))

	if game.Folded == len(game.Players)-1 {
		var winner *database.TexasPlayer
		for _, player := range game.Players {
			if !player.Folded {
				winner = player
				break
			}
		}
		if winner != nil {
			winner.Add(game.Pot)
			buf.WriteString(fmt.Sprintf("Winner: %s, got all pot: %d\n", winner.Name, game.Pot))
		} else {
			buf.WriteString("All players folded\n")
		}
	} else {
		buf.WriteString("Players' hands:\n")
		var maxFaces *model.TexasFaces
		var maxPlayers []int64
		for _, player := range game.Players {
			if player.Folded {
				continue
			}
			faces, err := poker.ParseTexasFaces(player.Hand, game.Board)
			if err != nil {
				return err
			}
			buf.WriteString(fmt.Sprintf("%s: %s, type: %s, score: %d\n", player.Name, player.Hand.TexasString(), faces.Type, faces.Score))
			if maxFaces == nil ||
				maxFaces.Type < faces.Type ||
				(maxFaces.Type == faces.Type && maxFaces.Score < faces.Score) {
				maxFaces = faces
				maxPlayers = []int64{player.ID}
				continue
			}
			if maxFaces.Type == faces.Type && maxFaces.Score == faces.Score {
				maxPlayers = append(maxPlayers, player.ID)
			}
		}
		winners := make([]*database.TexasPlayer, 0)
		for _, id := range maxPlayers {
			winners = append(winners, game.Player(id))
		}
		if len(winners) == 1 {
			buf.WriteString(fmt.Sprintf("Winner: %s, got all pot: %d\n", winners[0].Name, game.Pot))
		} else {
			buf.WriteString("Winners: ")
			for i, winner := range winners {
				if i != 0 {
					buf.WriteString(", ")
				}
				buf.WriteString(winner.Name)
			}
			buf.WriteString(fmt.Sprintf(", split all pot: %d\n", game.Pot))
		}
		for _, winner := range winners {
			winner.Add(game.Pot / uint(len(winners)))
		}
	}
	buf.WriteString(fmt.Sprintf("Please room owner %s to start a new game\n", database.GetPlayer(game.Room.Creator).Name))
	database.Broadcast(game.Room.ID, buf.String())

	// 结算后积分低于最小加注额的玩家直接转为观众（房间人数随之减少）
	for _, player := range game.Players {
		if !mustSitOut(int(player.Amount())) {
			continue
		}
		database.MoveToSpectator(game.Room.ID, player.ID)
	}

	room := game.Room
	room.State = consts.RoomStateWaiting
	for _, player := range game.Players {
		player.State <- stateWaiting
	}
	return nil
}
