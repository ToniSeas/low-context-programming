---
description: Low-context programming
applyTo: "**"
---

# Low-context programming

Low-context programming (LCP) builds software from small modules, so that a person can understand and change one of them without keeping the rest in mind. The AI that writes the code follows the same page. Its rules are known practices, and [their sources](https://github.com/ToniSeas/low-context-programming/blob/main/SOURCES.md) are listed for each one.

## Words

| Word | Meaning |
|---|---|
| Module | One responsibility, in one folder |
| Interface | What others can use of a module: its public functions, types and files, such as a prefab in Unity. Also what stays in use after a change: saved data, though only the module itself reads and writes it, messages to other programs, public addresses, and names that saved files refer to |
| Behaviour | One thing a module does, written as the name of a test |
| Contract | The interface and the behaviours |

## Modules

1. A module has one job, and no other module does that job. Before writing something, look for the module that already does it. What changes together is in the same module. (Single responsibility, DRY)
2. Other modules use only its interface, which is small compared with what the module does. (Information hiding)
3. Dependencies go one way, without cycles.
4. Everything about a module is in its folder: code, tests, documents, instructions, settings and assets. The names of the folders say what the project does, not which kinds of file it has. If a file has to be outside, it holds as little as possible, and the module says where it is. (Package by feature)

## Behaviours

5. Everything the request asks for, and each case that the table below covers, is a behaviour with a test, which uses only the interface. Each example in the request is one of them. What a test can't check, such as how something looks, is listed for a person to try. A test checks only the behaviour in its name, so that adding something beside it doesn't break it.
6. Before the code, list the behaviours that are added, changed or removed, each with an example and its result, and what changes in the interface. The person who maintains the software confirms the list. If nobody can, go on, and give the list with the result. Then each test is written before its code, and fails first. (Test-driven development)
7. A contract changes only through such a list. What an earlier version saved, sent or published keeps working while somebody uses it, until a confirmed list says otherwise, and a test uses an example that the earlier version made. The inside of a module can change freely.

## Changes

8. First tidy what makes the change easier, then make the change. Remove what it made obsolete.
9. Data that has to be checked is checked once, where it enters the program. Data from another computer enters too, even if the same program sent it.
10. Cover what the request asks for and the cases in the table below, nothing else. When the request names a standard, such as YAML, it asks for the whole standard. Use a library that already does it before writing your own. Ask what the request leaves open together with the list of rule 6. If nobody can answer, say what you assumed. (YAGNI)
11. Build one thing that somebody can use, finish it, then the next. If not everything fits, ask what can wait, and never lower the quality.
12. A change is finished when all tests pass and, after reading the request again line by line, each thing it says has its test or is on the list for a person. If a mistake in it could cause the damage of the first row of the table below, someone who didn't write it, a person or a new session, tries it with only the request in hand. Each mistake they find gets a test.

## Simple code

13. The simplest code that does what is asked now, in the usual style of its language. It is too complex when a reader can't understand it quickly. (KISS)
14. A function does one thing, and its name says what. When it takes effort to see what a piece of code does, it becomes a function with that name. Two functions that can only be understood together become one.
15. Look again at a function over 24 lines, 3 parameters or 10 branches, and at a file over 500 lines. Split it only if each part makes sense alone.
16. A comment says why, not what. Only the comment of an interface says what it does and how to use it.

## Finding the way

17. The first page of the project says what the project does, what each module is for in one line, and which places to change for each usual change.
18. A fact is written in one place, and others point to it. Code that is the same only by coincidence isn't a copy, and neither is the expected result in a test. Where a copy can't be avoided, it is generated, or a test reads both and compares them, without writing the fact again. (DRY)
19. One command runs every test. The message of a failing test says what was expected, what was found, and which module or copy to look at, so nobody reads the rest to find out.

## Which other cases are covered

Name who or what can cause the case today. If nobody can, leave it out. Otherwise its risk decides, which is damage and likelihood:

| Damage | Normal use | A mistake, an attack, or a service or network failing | Rare coincidence |
|---|---|---|---|
| Loses money, data or privacy, or can't be undone | Cover | Cover | Cover |
| Wrong result that nobody notices, or one user stops it for others | Cover | Cover | Leave out |
| Stops with an error, nothing lost | Cover | Leave out | Leave out |

A module lists what it leaves out when a reader could take it for a mistake.

## Existing projects

The first page of the project lists the folders with old code. The rules apply to everything else, and a new project has no list.

- New features go in modules, outside those folders. A correction of old code can stay there, with its test.
- Old code uses a module only through its interface. Modules reach a piece of old code through one module made for that, so a later conversion changes one place.
- To convert a piece, first write tests for what it does today. The person who maintains the software chooses which of those become behaviours of the module. Then move it to a module, delete the old code and shorten the list, all in one change.
- Adding to the list needs approval, like a contract change.

The developer decides how much to convert. Even a full conversion goes one module at a time. A rewrite from zero is riskier. If it has to be one, its first list also names what the old program does, one line for each thing, and the person who maintains the software chooses what stays.

## When a module is finished

Its tests pass, it was tried in the real program and not only in tests, before another change builds on it, and the person who maintains it finds it clear. A library is tried in a project that installs it. What only an absent person can try or judge goes on the list for them, and the work goes on, first with what doesn't build on it.

A review approves a change that leaves the program better, even if it isn't perfect. A problem reopens the work when it breaks something the request asks for or the table above covers. It becomes a failing test before it is fixed.
