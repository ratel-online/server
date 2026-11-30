package state

import (
	"bytes"
	"errors"
	"fmt"

	"github.com/ratel-online/server/consts"
	"github.com/ratel-online/server/database"
)

type create struct{}

func (*create) Next(player *database.Player) (consts.StateID, error) {
	gameType, err := askForGameType(player)
	if err != nil {
		return 0, err
	}
	// 创建房间
	room := database.CreateRoom(player.ID, gameType)
	err = player.WriteString(fmt.Sprintf("Create room successful, id : %d\n", room.ID))
	if err != nil {
		return 0, player.WriteError(err)
	}
	err = database.JoinRoom(room.ID, player.ID)
	if err != nil {
		return 0, player.WriteError(err)
	}
	return consts.StateWaiting, nil
}

func (*create) Exit(_ *database.Player) consts.StateID {
	return consts.StateHome
}

// 询问游戏类型
func askForGameType(player *database.Player) (gameType int, err error) {
	buf := bytes.Buffer{}
	buf.WriteString("Please select game type\n")
	for _, id := range consts.GameTypesIds {
		buf.WriteString(fmt.Sprintf("%d.%s\n", id, consts.GameTypes[id]))
	}
	err = player.WriteString(buf.String())
	if err != nil {
		return 0, player.WriteError(err)
	}
	gameType, err = player.AskForInt()
	if err != nil {
		if errors.Is(err, consts.ErrorsExist) {
			return 0, err
		}
		_ = player.WriteError(consts.ErrorsGameTypeInvalid)
		return 0, consts.ErrorsGameTypeInvalid
	}
	// 只允许建房菜单中列出的模式（比赛服仅开放皇家德州）。
	allowed := false
	for _, id := range consts.GameTypesIds {
		if id == gameType {
			allowed = true
			break
		}
	}
	if !allowed {
		_ = player.WriteError(consts.ErrorsGameTypeInvalid)
		return 0, consts.ErrorsGameTypeInvalid
	}
	return
}
