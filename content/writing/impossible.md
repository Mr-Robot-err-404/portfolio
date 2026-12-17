---
title: The impossible part was the software
subtitle: A fictional rant, inspired by Jonathan Blow
date: 2026-12-17
---

# The impossible part was the software

I clicked the button. The button stopped being a button. It became a spinner.[^1] This is what we've done with decades of progress in computing: we've made the waiting indicator beautiful.

## A computer waiting on itself

Somewhere in the middle of opening a settings panel, the program asks a server whether I'm allowed to see the settings I already have. That server asks another server.[^2] My machine, which can draw a forest sixty times a second, sits there waiting to show me three checkboxes.

> If the checkbox needs a network connection, I want to know what the network is doing there.

## The impossible part <!-- toc: impossible -->

I wanted undo to work every time. Not just for the move where you push a block, but for the ugly move where you push a block and four other things happen because of it. I kept hearing that we'd need special cases for those.

So I took history away from the objects. A move changes the board. Undo restores the board. If a rule depends on something we can't restore, that thing belongs in the board.[^3]

```odin
Game :: struct {
    board:   Board,
    history: [dynamic]Board,
}

move :: proc(game: ^Game, input: Input) {
    append(&game.history, game.board)
    game.board = step(game.board, input)
}

undo :: proc(game: ^Game) {
    if len(game.history) == 0 do return
    game.board = pop(&game.history) // the whole world, not a diff
}
```

That's my great impossible achievement: I made the computer remember something.

## A thousand puzzles <!-- toc: game -->

In [*Order of the Sinking Star*](https://www.orderofthesinkingstar.com/), you learn rules by trying things. If undo feels unreliable, you stop trying things. It doesn't matter how clever the next room is.

I want you thinking about the block. The software has one job here, and it's to let you think about the block.

[^1]: A very smooth spinner. Sixty frames a second of doing nothing.
[^2]: Nobody on the team can tell you how many. Nobody on the team thinks that is a problem.
[^3]: This is the whole trick. Most "impossible" problems are a `struct` that was split across forty files.
