package royaltexas

import (
	"fmt"

	"github.com/ratel-online/core/model"
	"github.com/ratel-online/core/util/poker"
	"github.com/ratel-online/server/consts"
	"github.com/ratel-online/server/database"
)

// royalTexasBase 只保留 6~A（A 的 Key 为 1，6~13 对应 6~K），共 36 张。
// 不改动核心库的 GetTexasBase，避免影响普通德州模式。
func royalTexasBase() model.Pokers {
	base := poker.GetTexasBase()
	royal := make(model.Pokers, 0, 36)
	for _, card := range base {
		if card.Key == 1 || (card.Key >= 6 && card.Key <= 13) {
			royal = append(royal, card)
		}
	}
	return royal
}

func checkPlayers(room *database.Room) error {
	n := len(database.RoomPlayers(room.ID))
	if n < 2 {
		return fmt.Errorf("皇家德州至少需要 2 名玩家，当前 %d 人", n)
	}
	if n > consts.RoyalTexasMaxPlayers {
		return fmt.Errorf("皇家德州最多支持 %d 名玩家，当前 %d 人", consts.RoyalTexasMaxPlayers, n)
	}
	return nil
}

func Init(room *database.Room) (database.RoomGame, error) {
	if room.Game != nil {
		return resetGame(room)
	}
	return createGame(room)
}

func createGame(room *database.Room) (database.RoomGame, error) {
	if err := checkPlayers(room); err != nil {
		return nil, err
	}

	base := royalTexasBase()
	base.Shuffle(len(base), 1)

	index := 0
	roomPlayers := database.RoomPlayers(room.ID)
	players := make([]*database.TexasPlayer, 0, len(roomPlayers))
	for playerId := range roomPlayers {
		player := database.GetPlayer(playerId)
		// 比赛服：每局统一从 2000 积分开始
		player.Amount = consts.RoyalTexasStartAmount
		players = append(players, &database.TexasPlayer{
			ID:    playerId,
			Name:  player.Name,
			State: make(chan int, 1),
			Hand:  base[index*2 : (index+1)*2],
		})
		index++
	}
	game := &database.Texas{
		Room:         room,
		Players:      players,
		Pot:          0,
		BB:           0,
		SB:           1,
		Pool:         base[len(players)*2:],
		MaxBetAmount: consts.RoyalTexasBigBlind,
		Round:        "start",
	}
	return game, nextRound(game)
}

func resetGame(room *database.Room) (database.RoomGame, error) {
	if err := checkPlayers(room); err != nil {
		return nil, err
	}

	base := royalTexasBase()
	base.Shuffle(len(base), 1)
	game := room.Game.(*database.Texas)

	texasPlayers := make(map[int64]*database.TexasPlayer)
	for _, texasPlayer := range game.Players {
		texasPlayers[texasPlayer.ID] = texasPlayer
	}

	index := 0
	roomPlayers := database.RoomPlayers(room.ID)
	players := make([]*database.TexasPlayer, 0, len(roomPlayers))
	for playerId := range roomPlayers {
		// 比赛服：每局统一从 2000 积分开始
		player := database.GetPlayer(playerId)
		player.Amount = consts.RoyalTexasStartAmount
		if texasPlayer, ok := texasPlayers[playerId]; ok {
			texasPlayer.Reset()
			texasPlayer.Hand = base[index*2 : (index+1)*2]
			players = append(players, texasPlayer)
		} else {
			players = append(players, &database.TexasPlayer{
				ID:    playerId,
				Name:  player.Name,
				State: make(chan int, 1),
				Hand:  base[index*2 : (index+1)*2],
			})
		}
		index++
	}
	newGame := &database.Texas{
		Room:         room,
		Players:      players,
		Pot:          0,
		BB:           (game.BB + 1) % len(players),
		SB:           (game.BB + 2) % len(players),
		Pool:         base[len(players)*2:],
		MaxBetAmount: consts.RoyalTexasBigBlind,
		Round:        "start",
	}
	return newGame, nextRound(newGame)
}

func nextPlayer(current *database.Player, game *database.Texas, state int) error {
	next := game.NextPlayer(current.ID)
	if next != nil {
		next.State <- state
	}
	return nil
}
