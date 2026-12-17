---
title: Ten seconds is a bug
subtitle: Why waiting for a build is a design problem
date: 2026-12-10
---

# Ten seconds is a bug

A build that takes ten seconds does not cost ten seconds. It costs the thought you were holding when you pressed the key. By the time the program runs, you are checking your phone and the idea has left the building.

## Nobody budgets for waiting <!-- toc: compile -->

Teams measure frame time and memory use. They do not measure how long a programmer waits between having an idea and seeing it. That number decides how many experiments you run in a day, so it decides how good the result can get.

```odin
build :: proc() {
    compile_changed_files() // 0.4s
    link()                  // 9.6s, and nobody knows why
    run()
}
```

If any step there takes long enough to notice, I want to know which step and why. So I timed it. The `-show-timings` flag tells you where the time goes:

```console
$ odin build . -show-timings
Total Time      -  10.012s
  parse files   -   0.180s
  type check    -   0.220s
  llvm codegen  -   0.040s
  link          -   9.572s
```

Nine and a half seconds in `link`. Nobody wrote that number down. Nobody asked for it. It just accumulated, like dust:

```
week 1    0.8s
week 12   2.1s
week 40   9.6s
```

## Fast is a feature

When the build is instant, you try the weird version. You try three weird versions. That is where the good ideas are hiding.
