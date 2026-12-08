# Verify a user interaction in the running build

Use whenever a change affects something a person operates on screen. Launch the intended build in a configured project, start in a known state, perform the actual inputs, and check a consequence that could fail. Directly calling a handler exercises a different path. A screenshot documents a state; a successful shell command establishes only that input was sent.

| Target | Drive the screen | Observe the consequence |
| --- | --- | --- |
| Android | Select the authorized device using `adb devices -l`. Run `adb -s SERIAL shell input tap X Y`, `adb -s SERIAL shell input swipe X1 Y1 X2 Y2 350`, `adb -s SERIAL shell input text test42`, or `adb -s SERIAL shell input keyevent KEYCODE_TAB` followed by `KEYCODE_ENTER` as appropriate. Get coordinates for the current window and orientation. | Check which field received the text, which control gained focus, and the actual effect of activation. Check affected IME composition or software keyboard behavior separately from ASCII input injection. |
| Browser or WASM | Use browser automation to click, type, press Tab and Return, or drag across the displayed canvas. Use screen coordinates when investigating a hit region. | Assert the displayed message, focus, game result or persisted state after input. Resize before repeating when geometry changed. |
| Native desktop or iOS | Target the test window with OS input automation, or use XCUITest taps and typing for iOS. | Open the control, perform its action, dismiss the panel and verify focus returns as intended. Distinguish emulator and physical-device evidence. |

**Chat.** Tap the composer, type a distinctive message and submit through the advertised action. Verify it appears exactly once and the composer clears. Stop during streaming, immediately send a second prompt, and check the two reply bodies and history after reload if persistence is promised.

**Game.** Record a starting board, swipe toward a legal merge, verify the value and position of the resulting tile, activate Undo and check the restored board. A tap adjacent to a small target should exercise its boundary. Include an interruption if the fix concerns focus, pause or navigation.

Wait for observable asynchronous results with a bounded timeout. Record build, device, OS/browser, viewport, initial state, inputs, expected and observed results. Capture the last state on failure. Report precisely which target or interaction remains pending when its device is unavailable. Review screenshots for visual defects alongside these behavioral checks.
