package keen

type InputMode byte

const (
	InputModeKeyboardMouse InputMode = 0
	InputModeGamepad       InputMode = 1
)

type GameplayAction byte

const (
	GameplayActionShowActionbarWheel GameplayAction = 0x50
	GameplayActionRangedCombatArm    GameplayAction = 0x76
)
