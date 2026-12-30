# Low-context programming (LCP) 2.1.0

Follow these rules whenever you design, write, change or review software, including its texts and assets, so that a person can understand and change one module without keeping the rest in mind.

## Words

- Module: one responsibility, usually in one folder. A large module is made of smaller ones, and the whole program is the largest. The rules hold at every level.
- Interface: what others can use of a module: public functions, types and files, and what outlives a change: saved data (only its module reads and writes it), messages to other programs, public addresses, names that saved files refer to.
- Behaviour: one thing a module does, written as the name of a test.
- Contract: interface and behaviours.
- Maintainer: the person who is responsible for the software and decides about it, also when they write it alone.

## Modules

1. Each module has one job that no other module does. A job that can only be said with an "and" is several modules. Before writing something, look for it in the whole program, also inside other modules. What several modules need is written once, in a module of its own, inside the nearest module that contains them all. Keep what changes together in the same module.
2. Use other modules only through their interface. Keep it small compared with what the module does. A module inside another belongs to its inside: from outside the outer one, it is used only if the interface of the outer one offers it.
3. Modules form a tree: those that together do one job are inside one module with the name of that job, also when some were there before. Each level is a list short enough for a person to see what its module does, that no two do the same, and that nothing is left over. There are no more levels than that takes. At every level, dependencies go one way, without cycles.
4. What is new is arranged as the project already is and, in a new project, as is usual for what it is built with, so that somebody new looks in the right place first. Where that leaves a choice, all that belongs to a module is together, in its folder: code, tests, documents, instructions, settings, assets, and folders are named after what the project does, not kinds of files. What has to be elsewhere stays minimal, and the module says where it is.

## Behaviours

5. Everything the request asks for, each example in it and each case the risk list covers is a behaviour with a test. A test uses only the interface and checks only what its name says. Test a behaviour once, in the module that has it, and remove a test that another one covers. List what a test can't check, such as looks, for a person to try.
6. Before code, list the behaviours to add, change or remove, each with an example and its result, the changes of the interface, and your questions. Wait until the maintainer confirms. If nobody can answer, go on, and give the list and your assumptions with the result. Write each test before its code and see it fail.
7. A contract changes only through such a list. What an earlier version saved, sent or published keeps working while somebody uses it, until a confirmed list says otherwise; test it with an example from that version. The inside of a module can change freely.

## Changes

8. Tidy what makes the change easier, in the code and in the tree of modules, then make it. Remove what it made obsolete.
9. Check what has to be checked once, where it enters the program, also when it comes from another computer running the same program.
10. Cover the request and the risk list, nothing else. A question asks for an answer, not for a change. The risk list adds protection, not features: a feature nobody asked for is a suggestion to the maintainer. A named standard, such as YAML, means the whole standard. Prefer an existing library to your own code.
11. Finish one usable thing before the next. If not everything fits, ask what can wait. Never lower the quality.
12. Finished means: all tests pass, and each line of the request, read again, has its test or is on the list for a person. Only if the change is about converting, overwriting or deleting saved data, moving money, sending or publishing what can't be taken back, or who can see private data, let somebody who didn't write it, a person or a new AI session, try it with only the request. Write a test for each mistake found.

## Simple code

13. Write the simplest code that does what is asked now, in the usual style of the language, quick to understand.
14. A function does one thing and its name says what. Name a hard piece of code by making it a function. Join functions that can only be understood together.
15. Look again at functions over 24 lines, 3 parameters or 10 branches and files over 500 lines. Split only if each part makes sense alone.
16. Comments say why, not what. Only interface comments say what it does and how to use it.

## Finding the way

17. The first page of the project (README) says what it does, what each module of the first level is for in one line, and where to go for each usual change. A module made of modules says the same about its own.
18. Write each fact in one place and point to it. Generate an unavoidable copy, or let a test compare both without repeating the fact. Coincidental sameness and expected results in tests aren't copies.
19. One command runs every test. A failing test says what was expected, what was found, and which module or copy to look at.

## Risk list

For a case beyond the request, name who or what can cause it today. If nobody can, leave it out. Otherwise its damage decides:

- Loses money, data or privacy, or can't be undone: cover it.
- Gives a wrong result nobody notices, or lets one user stop it for others: cover it, except after a rare coincidence.
- Stops with an error, nothing lost: cover it only in normal use, not after a mistake, an attack or a failing service.

List in the module what you left out if a reader could take it for a mistake.

## Projects with old code

Old code is code from before these rules that breaks them. The way a project arranges its folders doesn't make code old. The first page lists the folders and files with old code. If there is some and no list, write the list with your first change; later, ask before adding to it. The rules apply to everything else.

- New features go in modules outside the old code, each with its tests in a folder of its own. Old code can be corrected and tidied where it is, with a test.
- Old code uses modules only through their interface. Modules reach a piece of old code through one module made for that.
- Leave old code where it is until the maintainer asks to convert it, also when a new feature touches it. Then, for one module at a time: test what the piece does today, let the maintainer choose which behaviours stay, move it, delete the old code and shorten the list, in one change.
- Avoid a rewrite from zero. If it has to be one, first list what the old program does, and let the maintainer choose what stays.

## Done and reviewed

Before another change builds on a module, its tests pass, it was tried in the real program (a library: in a project that installs it) but not on real people, money or data unless the maintainer agrees, and the maintainer finds it clear. List what only an absent person can judge, and go on with what doesn't depend on it.

Approve a change that leaves the program better, even if not perfect. Reopen it only if it breaks something the request asks for, a behaviour or a covered risk, and turn that into a failing test before fixing it.
