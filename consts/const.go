package consts

import (
	"time"

	"github.com/ratel-online/core/consts"
)

type StateID int

const (
	_ StateID = iota
	StateWelcome
	StateHome
	StateJoin
	StateCreate
	StateWaiting
	StateGame
	StateRunFastGame
	StateUnoGame
	StateMahjongGame
	StateTexasGame
	StateLiarGame
	StateUndercoverGame
	StateRoyalTexasGame
)

type SkillID int

const (
	_ SkillID = iota - 1
	SkillWYSS
	SkillHYJJ
	SkillGHJM
	SkillPFCZ
	SkillDHXJ
	SkillLJFZ
	SkillZWZB
	SkillSKLF
	Skill996
	SkillTZJW
)

const (
	IsStart = consts.IsStart
	IsStop  = consts.IsStop

	MinPlayers = 3
	// MaxPlayers https://github.com/ratel-online/server/issues/14 小鄧修改
	MaxPlayers = 3

	RoomStateWaiting = 1
	RoomStateRunning = 2

	GameTypeClassic    = 1
	GameTypeLaiZi      = 2
	GameTypeSkill      = 3
	GameTypeRunFast    = 4
	GameTypeTexas      = 5
	GameTypeMahjong    = 6
	GameTypeLiar       = 7
	GameTypeUno        = 8
	GameTypeUndercover = 9
	// 比赛服专用：皇家德州（只用 6~A：6/7/8/9/10/J/Q/K/A）
	GameTypeRoyalTexas = 10

	// 皇家德州比赛服规则
	RoyalTexasStartAmount = 2000 // 进入房间时重置的初始积分（局间不再重置）
	RoyalTexasBigBlind    = 200  // 大盲
	RoyalTexasSmallBlind  = 100  // 小盲
	RoyalTexasMinRaise    = 100  // 每次最小加注额（在跟注所需筹码之外再加）
	RoyalTexasMaxPlayers  = 6    // 人数上限 6 人（36 张牌，6 人共需 2×6+3+5=20 张）

	RobTimeout         = 20 * time.Second
	PlayTimeout        = 40 * time.Second
	PlayMahjongTimeout = 30 * time.Second
	BetTimeout         = 60 * time.Second

	// 防挂机/防刷房的时间参数
	WaitingIdleTimeout = 5 * time.Minute  // 等待房间内无输入多久自动离房
	ReadyTimeout       = 30 * time.Second // 满员后必须 ready 的时限，超时踢人
	ReconnectWindow    = 60 * time.Second // 局内断线保留座位的时长，之后转托管
	BotPace            = 2 * time.Second  // 托管出牌的节奏
)

// 同 IP 连接限制（挡小号刷房）
// 上限取 4：大众麻将/德州都是 4 人桌，同一网络（家宽、网吧）下的 4 个人要能坐满，
// 再多的同名/多开就靠顶号和禁言、封 IP 兜住。
const (
	MaxConnsPerIP  = 4
	ConnRateLimit  = 10
	ConnRateWindow = time.Minute
)

// Room properties.
const (
	RoomPropsDotShuffle    = "ds"
	RoomPropsLaiZi         = "lz"
	RoomPropsSkill         = "sk"
	RoomPropsPassword      = "pwd"
	RoomPropsPlayerNum     = "pn"
	RoomPropsChat          = "ct"
	RoomPropsShowIP        = "ip"
	RoomPropsJokerAsTarget = "jt"
	RoomPropsUndercoverNum = "ucn" // 卧底数量
	RoomPropsBlankWordMode = "bwm" // 空白词模式
)

var MnemonicSorted = []int{15, 14, 2, 1, 13, 12, 11, 10, 9, 8, 7, 6, 5, 4, 3}

var RunFastMnemonicSorted = []int{2, 1, 13, 12, 11, 10, 9, 8, 7, 6, 5, 4, 3}

type Error struct {
	Code int
	Msg  string
	Exit bool
}

func (e Error) Error() string {
	return e.Msg
}

func NewErr(code int, exit bool, msg string) Error {
	return Error{Code: code, Exit: exit, Msg: msg}
}

var (
	ErrorsExist                   = NewErr(1, true, "Exist. ")
	ErrorsChanClosed              = NewErr(1, true, "Chan closed. ")
	ErrorsTimeout                 = NewErr(1, false, "Timeout. ")
	ErrorsInputInvalid            = NewErr(1, false, "Input invalid. ")
	ErrorsChatUnopened            = NewErr(1, false, "Chat disabled. ")
	ErrorsChatUnopenedDuringGame  = NewErr(1, false, "Chat disabled during game. ")
	ErrorsAuthFail                = NewErr(1, true, "Auth fail. ")
	ErrorsNameInUse               = NewErr(1, true, "This name is already online from your IP, please wait or choose another name. ")
	ErrorsRoomInvalid             = NewErr(1, true, "Room invalid. ")
	ErrorsGameTypeInvalid         = NewErr(1, false, "Game type invalid. ")
	ErrorsRoomPlayersIsFull       = NewErr(1, false, "Room players is fill. ")
	ErrorsRoomPassword            = NewErr(1, false, "Sorry! Password incorrect! ")
	ErrorsJoinFailForRoomRunning  = NewErr(1, false, "Join fail, room is running. ")
	ErrorsJoinFailForKicked       = NewErr(1, false, "Join fail, you have been kicked from this room. ")
	ErrorsGamePlayersInvalid      = NewErr(1, false, "Game players invalid. ")
	ErrorsPokersFacesInvalid      = NewErr(1, false, "Pokers faces invalid. ")
	ErrorsHaveToPlay              = NewErr(1, false, "Have to play. ")
	ErrorsMustHaveToPlay          = NewErr(1, false, "There is a hand that can be played and must be played. ")
	ErrorsEndToPlay               = NewErr(1, false, "Can only come out at the end. ")
	ErrorsUnknownTexasRound       = NewErr(1, false, "Unknown texas round. ")
	ErrorsGamePlayersInsufficient = NewErr(1, false, "Game players insufficient. ")
	ErrorsCannotKickYourself      = NewErr(1, false, "Cannot kick yourself. ")
	ErrorsPlayerNotInRoom         = NewErr(1, true, "Player not in room. ")
	ErrorsTooManyConns            = NewErr(1, true, "Too many connections from your IP, please close one and retry. ")
	ErrorsConnectTooFast          = NewErr(1, true, "Too many connection attempts from your IP, please wait a minute. ")
	GameTypes                     = map[int]string{
		GameTypeClassic:    "斗地主",
		GameTypeLaiZi:      "斗地主-癞子版",
		GameTypeSkill:      "斗地主-大招版",
		GameTypeRunFast:    "跑得快",
		GameTypeTexas:      "德州扑克",
		GameTypeMahjong:    "大众麻将",
		GameTypeLiar:       "liar's bar",
		GameTypeUndercover: "谁是卧底",
		GameTypeRoyalTexas: "皇家德州扑克(比赛)",
	}
	// 比赛服建房只开放皇家德州，其余模式不在菜单中展示。
	GameTypesIds = []int{
		GameTypeRoyalTexas,
	}
	RoomStates = map[int]string{
		RoomStateWaiting: "Waiting",
		RoomStateRunning: "Running",
	}
)

// GameState 返回房间类型对应的牌局状态，用于断线重连后回到牌桌。
func GameState(roomType int) StateID {
	switch roomType {
	case GameTypeRunFast:
		return StateRunFastGame
	case GameTypeUno:
		return StateUnoGame
	case GameTypeMahjong:
		return StateMahjongGame
	case GameTypeTexas:
		return StateTexasGame
	case GameTypeRoyalTexas:
		return StateRoyalTexasGame
	case GameTypeLiar:
		return StateLiarGame
	case GameTypeUndercover:
		return StateUndercoverGame
	}
	return StateGame
}
