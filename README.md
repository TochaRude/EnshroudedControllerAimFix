# EnshroudedControllerAimFix

Fixes the vanilla gamepad aiming bug in [Enshrouded](https://store.steampowered.com/app/1203220/Enshrouded/) where aiming a bow or staff (`LT` / `L2`) cancels after almost every shot (`RT` / `R2`).

## What causes the bug

In vanilla Enshrouded, `RangedCombatShoot` (`0x77`, threshold `0.95`) and `ShowActionbarWheel` (`0x50`, threshold `0.50`) share the same gamepad trigger (`RT`). Holding `RT` slightly too long (~150 ms) activates `ShowActionbarWheel`, which switches the input context and disables `RangedCombatArm` (`0x76` on `LT`), resetting its trigger state to `0.0` and cancelling aim.

`EnshroudedAimFix.dll` hooks `isGameplayActionActive` and suppresses `ShowActionbarWheel` in Gamepad mode while `RangedCombatArm` is active. When not aiming, `ShowActionbarWheel` works normally.

## Installation

1. Copy `powrprof.dll` and `EnshroudedAimFix.dll` into your Enshrouded install directory next to `enshrouded.exe`.
2. **Steam Deck / Linux (Proton) only:** add `powrprof=n,b` to `WINEDLLOVERRIDES` in the game's launch options, e.g.:

    ```text
    WINEDLLOVERRIDES="powrprof=n,b" %command%
    ```

To uninstall, delete `powrprof.dll` and `EnshroudedAimFix.dll` from the game directory.

## Compatibility

`powrprof.dll` forwards all exports to the system `powrprof.dll` and loads only `EnshroudedAimFix.dll`. It does not touch `dinput8.dll` or `xinput1_4.dll`, so it works alongside:
- **EnshroudedMixedInput** (`dinput8.dll` + `EnshroudedMixedInput.dll`)
- **EnshroudedSense** (DualSense haptics mod using `dinput8.dll` + `xinput1_4.dll`)

## Logs & Environment Variables

The log is written to `EnshroudedAimFix.log` next to the DLL.

- `EAF_LOG_LEVEL`: `trace`, `debug`, `info` (default), `warn` or `error`
- `EAF_LOG_CONSOLE=1`: opens a console window showing the log
- `EAF_SUPPRESS_LOADING=1`: disables loading `EnshroudedAimFix.dll`

## Credits

- Hook, pattern, and loader foundation based on [Alia5/EnshroudedMixedInput](https://github.com/Alia5/EnshroudedMixedInput).
- Developed with the help of Antigravity and a local AI.
