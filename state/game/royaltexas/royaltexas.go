package royaltexas

import (
	"time"

	"github.com/ratel-online/core/log"
	"github.com/ratel-online/server/consts"
	"github.com/ratel-online/server/database"
)

var (
	stateBet     = 1
	stateWaiting = 2
)

// RoyalTexas 是比赛服皇家德州的状态机。
type RoyalTexas struct{}

func (g *RoyalTexas) Next(player *database.Player) (consts.StateID, error) {
	room := database.GetRoom(player.RoomID)
	if room == nil {
		return 0, player.WriteError(consts.ErrorsExist)
	}
	game := room.Game.(*database.Texas)

	loopCount := 0
	for {
		loopCount++
		if loopCount%100 == 0 {
			log.Infof("[RoyalTexas.Next] Player %d (Room %d) loop count: %d, room.State: %d\n", player.ID, player.RoomID, loopCount, room.State)
		}
		if room.State == consts.RoomStateWaiting {
			log.Infof("[RoyalTexas.Next] Player %d exiting, room state changed to waiting, loop count: %d\n", player.ID, loopCount)
			return consts.StateWaiting, nil
		}
		texasPlayer := game.Player(player.ID)
		if texasPlayer == nil {
			return 0, player.WriteError(consts.ErrorsExist)
		}
		select {
		case state, ok := <-texasPlayer.State:
			if !ok {
				return 0, consts.ErrorsChanClosed
			}
			if player.HandBackIfRetired(texasPlayer.State, state) {
				return 0, consts.ErrorsChanClosed
			}
			switch state {
			case stateBet:
				err := bet(player, game)
				if err != nil {
					log.Error(err)
					return 0, err
				}
			case stateWaiting:
				return consts.StateWaiting, nil
			default:
				return 0, consts.ErrorsChanClosed
			}
		case <-time.After(5 * time.Second):
			// 防止通道阻塞导致的死锁
			return 0, consts.ErrorsTimeout
		}
	}
}

func (*RoyalTexas) Exit(player *database.Player) consts.StateID {
	return consts.StateHome
}
