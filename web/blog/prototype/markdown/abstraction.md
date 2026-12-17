---
title: The abstraction was the problem
subtitle: Layers that make simple things expensive
date: 2026-11-28
---

# The abstraction was the problem

Someone added a layer so the code would be easier to change. Then someone added another layer so the first layer would be easier to change. Now changing anything means opening seven files and reading interfaces that each promise to explain the next one.

## Every layer has a cost <!-- toc: layers -->

An abstraction is a bet that you understand the shape of future changes. When the bet is right, it helps. When it is wrong, it becomes the thing you have to work around every day.

> Write the direct version first. Then see what repeats.

## Keep the data in sight

Most programs are moving data from one shape to another. If you can see the data and the code that changes it, you can reason about the program. If you cannot, you are reasoning about diagrams.
