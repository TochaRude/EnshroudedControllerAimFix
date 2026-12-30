package aimfix

import "github.com/TochaRude/EnshroudedControllerAimFix/pattern"

// bool isGameplayActionActive(actions, uint8 action)
//
//	0F B6 C2              movzx eax, dl
//	48 FF C0              inc   rax
//	48 69 C0 18 01 00 00  imul  rax, rax, 118h
//	0F B6 04 08           movzx eax, byte ptr [rax+rcx]
//	C3                    ret
var IsGameplayActionActivePattern = pattern.MustParse(
	"0F B6 C2 48 FF C0 48 69 C0 18 01 00 00 0F B6 04 08 C3")
