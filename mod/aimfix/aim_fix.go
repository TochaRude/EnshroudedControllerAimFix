package aimfix

import (
	"fmt"
	"syscall"
	"unsafe"

	"github.com/TochaRude/EnshroudedControllerAimFix/game"
	"github.com/TochaRude/EnshroudedControllerAimFix/hook"
	"github.com/TochaRude/EnshroudedControllerAimFix/keen"
	"github.com/TochaRude/EnshroudedControllerAimFix/log"
)

const name = "aim_fix"

// AimFix suppresses ShowActionbarWheel in Gamepad mode while RangedCombatArm is active,
// preventing bow/staff aiming from cancelling when firing with the trigger.
type AimFix struct {
	log        *log.TraceLogger
	installErr error

	isGameplayActionActiveDetour hook.Detour
}

func New() *AimFix {
	return &AimFix{
		log: log.TraceLoggerWith("mod", name),
	}
}

func (*AimFix) Name() string {
	return name
}

func (m *AimFix) Install() error {
	m.installErr = m.install()
	return m.installErr
}

func (m *AimFix) Installed() (bool, error) {
	return m.isGameplayActionActiveDetour.Installed(), m.installErr
}

func (m *AimFix) install() error {
	module, image, err := game.Module()
	if err != nil {
		return err
	}

	isGameplayActionActiveAddr, err := hook.FindUniquePattern(module, image, IsGameplayActionActivePattern)
	if err != nil {
		return fmt.Errorf("isGameplayActionActive: %w", err)
	}

	err = m.isGameplayActionActiveDetour.Apply(
		isGameplayActionActiveAddr,
		syscall.NewCallback(m.isGameplayActionActive),
	)
	if err != nil {
		return fmt.Errorf("isGameplayActionActive detour: %w", err)
	}

	m.log.Debug("hooks installed", "isGameplayActionActive", fmt.Sprintf("%#x", isGameplayActionActiveAddr))

	return nil
}

func (m *AimFix) Remove() error {
	return m.isGameplayActionActiveDetour.Restore()
}

func (m *AimFix) isGameplayActionActive(actions, actionIndex uintptr) uintptr {
	if actions != 0 &&
		keen.GameplayAction(actionIndex) == keen.GameplayActionShowActionbarWheel &&
		*(*keen.InputMode)(unsafe.Pointer(actions)) == keen.InputModeGamepad &&
		m.isGameplayActionActiveDetour.CallOriginal(actions, uintptr(keen.GameplayActionRangedCombatArm)) != 0 {
		return 0
	}

	return m.isGameplayActionActiveDetour.CallOriginal(actions, actionIndex)
}
