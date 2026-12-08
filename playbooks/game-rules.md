# Change a gameplay rule or simulation

Start with the smallest complete player action and its consequence. Identify what owns the state, which inputs are legal, what time advances, and how the action can be interrupted. Prefer ordinary data and transition functions that run without a window. Rendering, previews and saves should use the same state.

For a board move, test an illegal input, a valid move, an exact undo where supported, and a terminal result. For a timed action, define pause, focus loss, speed changes and resume. For paths and resources, trace one object from source to destination, including contention, a blocked route, cancellation and transfer. Draw what is actually held or available.

Use a fixed seed and replay the same inputs before and after a change. Add a prior-version state when old games must continue. Trace one full loop through the playable UI using [interaction testing](interaction-testing.md); capture repeatable previews with the [preview playbook](game-previews.md).
