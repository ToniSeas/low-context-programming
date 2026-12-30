# Sources

LCP doesn't invent practices. This page says where each rule of [LCP.md](LCP.md) comes from, in the words of its source, and what LCP makes of it. The sources were opened in December 2026. "Second-hand" means that the original wasn't opened.

## Name

"Low-context" comes from [Low-Context DevOps](https://www.usenix.org/publications/loginonline/low-context-devops), Thomas Limoncelli, 2021: "Little context is required to be productive; what context is needed is presented to you at the right place and time". LCP applies it to code.

The context is that of a person. Nelson Cowan, [The Magical Mystery Four](https://journals.sagepub.com/doi/abs/10.1177/0963721409359277), 2010 (abstract, second-hand): a central memory store is limited to "3 to 5 meaningful items" in young adults.

## Rules

| Rule | Known as | What the source says | How LCP uses it |
|---|---|---|---|
| 1 | [Single responsibility](https://blog.cleancoder.com/uncle-bob/2014/05/08/SingleReponsibilityPrinciple.html), Robert C. Martin | "one and only one reason to change" | One job per module |
| 1 | [DRY](https://media.pragprog.com/titles/tpp20/dry.pdf), Thomas and Hunt | "Every piece of knowledge must have a single, unambiguous, authoritative representation". Also: "Not All Code Duplication is Knowledge Duplication" | One module per job |
| 1 | Structured design, Stevens, Myers and Constantine, 1974 ([slides](https://speakerdeck.com/mploed/cohesion-in-modeling-and-design), second-hand) | Describe the purpose of a module in one sentence. A compound sentence, a comma or a second verb suggests more than one task | A job that needs an "and" is several modules |
| 1 | [Colocation](https://kentcdodds.com/blog/state-colocation-will-make-your-react-app-faster), Kent C. Dodds | "Place code as close to where it's relevant as possible". What two parts need goes to the lowest place above both | What several modules need is one module, inside the nearest one that contains them all |
| 2 | [Information hiding](https://www.win.tue.nl/~wstomv/edu/2ip30/references/criteria_for_modularization.pdf), David Parnas, 1972 | A module is "a responsibility assignment". Begin with the decisions "which are likely to change"; each module hides one. Modules "will not correspond to steps in the processing" | Meaning of "module", and how to choose them |
| 2 | [Deep classes](https://web.stanford.edu/~ouster/cgi-bin/cs190-winter18/lecture.php?topic=modularDesign), John Ousterhout, course notes | "Deep class: small interface, lots of functionality" | As written |
| 3 | [Acyclic dependencies](http://butunclebob.com/ArticleS.UncleBob.PrinciplesOfOod), Martin | "The dependency graph of packages must have no cycles" | As written. Its measured effect is small: of the problems compared in 19 projects, "Package Cycle has the smallest impact" ([Mo and others, 2019](https://www.cs.drexel.edu/~yc349/papers/2019/tse2019.pdf)) |
| 2, 3 | [Module structure](https://john.cs.olemiss.edu/~hcc/csci555/notes/localcopy/Parnas_Modular_Structure.pdf), Parnas, Clements and Weiss, 1985 | A tree of modules: each one that isn't a leaf "represents a module that is composed of the modules represented by its descendents". The branches should be few enough "that the designers can prepare convincing arguments that the submodules have no overlapping responsibilities and that they cover all of the responsibilities" of the module. "the existence of certain smaller modules is itself a secret of a larger module" | Modules inside modules, with levels short enough to see that nothing is there twice or missing. It has no number for that, and neither has LCP |
| 3 | [Folder structure and finding files](https://www.tau.ac.il/education/muse/publications/101.pdf), Bergman and others, 2010 | 296 people looked for 1,131 of their own files: a level cost 2.2 seconds, and an item in a folder 0.1. "breadth is better than depth in terms of both error rate and retrieval time" | **Against** more levels: no more than it takes. Modules inside modules are there to understand a program, not to find a file faster. No study was found that compares flat and nested modules with people |
| 3 | Web page design, Larson and Czerwinski, 1998 (second-hand) | "a medium condition of depth and breadth outperformed the broadest, shallow web structure overall" | Neither flat nor deep |
| 4 | Clean Code, Robert C. Martin, G17 ([notes](https://hackmd.io/@deFreitas/r1e6nJ3_0), second-hand) | "Code should be placed where a reader would naturally expect it to be" | What is new is arranged as the project already is, or as is usual for what it is built with |
| 4 | [Common closure](http://butunclebob.com/ArticleS.UncleBob.PrinciplesOfOod), Martin | "Classes that change together are packaged together" | Extended to tests, documents, settings and assets |
| 4 | [Package by feature](https://phauer.com/2020/package-by-feature/), Philipp Hauer | "When changing code, we only have to keep the current feature in mind" | Also for files that aren't code. This rests on practice: no study was found that compares it with folders by kind of file |
| 4 | [Screaming architecture](https://blog.cleancoder.com/uncle-bob/2011/09/30/Screaming-Architecture.html), Martin | "Your architectures should tell readers about the system, not about the frameworks you used" | Names of the folders |
| 5 | [Introducing BDD](https://dannorth.net/blog/introducing-bdd/), Dan North | "Behaviour" is "a more useful word than “test”", and "test method names should be sentences" | The word "behaviour" |
| 5 | [Design by Contract](https://se.inf.ethz.ch/~meyer/publications/computer/contract.pdf), Bertrand Meyer, 1992 | Modules are "implementations meant to satisfy well-understood specifications" | Contract: interface and behaviours |
| 5 | [Specification by example](https://martinfowler.com/bliki/SpecificationByExample.html), Martin Fowler | Examples state the behaviour. "Tests are always going to be incomplete, so they always have to be backed up with other mechanisms" | Tests are the behaviours, and the examples of the request are among them |
| 5 | [Narrow assertions](https://testing.googleblog.com/2024/04/prefer-narrow-assertions-in-unit-tests.html), Kai Kent, Google, 2024 | Broad assertions "are an easy way to accidentally create brittle tests". Use "narrow assertions that only check the relevant behavior" | A test checks only the behaviour in its name. |
| 5 | [Avoid test duplication](https://martinfowler.com/articles/practical-test-pyramid.html), Ham Vocke | "If you have tested all conditions confidently on a lower-level test, there's no need to keep a higher-level test in your test suite." With redundant tests, "you need to change more tests when you change the behaviour of your code" | A behaviour is tested once, in the module that has it |
| 5, 12 | [Methods of verification](https://www.nasa.gov/reference/5-3-product-verification/), NASA Systems Engineering Handbook, 5.3 | Besides tests: inspection, "the visual examination of a realized end product", and demonstration, "showing that the use of an end product achieves the individual specified requirement" | What a test can't check is listed for a person to try |
| 6 | [Test-driven development](https://newsletter.kentbeck.com/p/canon-tdd), Kent Beck | "Write a list of the test scenarios you want to cover". Then one test at a time: "Now that you have a failing test, change the system so the test passes" | As written |
| 6, 7, 10 | Acceptance test-driven development, [ISTQB](https://istqb.org/wp-content/uploads/2024/11/ISTQB_CTFL_Syllabus_v4.0.1.pdf), 4.5.3 | "Incompleteness, ambiguities, or defects in the user story are resolved during this process" | The list of behaviours with examples, confirmed before the code. Asking when something is unclear isn't enough, because models "lack the capability to identify or resolve such ambiguity autonomously" ([arXiv 2604.21505](https://arxiv.org/abs/2604.21505), abstract) |
| 7 | [Published interface](https://martinfowler.com/bliki/PublishedInterface.html), Fowler | An interface used from outside needs more care to change | Applied to every module, with approval |
| Words, 7 | [Hyrum's law](https://www.hyrumslaw.com/), Hyrum Wright | "all observable behaviors of your system will be depended on by somebody" | Saved data, messages, addresses and names in saved files belong to the interface |
| 7 | [Parallel change](https://martinfowler.com/bliki/ParallelChange.html), Danilo Sato | Changes that aren't compatible go in three phases, "expand, migrate, and contract". The page names databases and remote interfaces as cases | What an earlier version saved, sent or published keeps working while somebody uses it, until a confirmed list says otherwise |
| 7 | [Cool URIs don't change](https://www.w3.org/Provider/Style/URI), W3C | "URIs don't change: people change them" | The same for public addresses |
| 8 | [Deprecation](https://abseil.io/resources/swe-book/html/ch15.html), Software Engineering at Google | "Code is a liability, not an asset" | What a change made obsolete is removed with it |
| 8 | [Preparatory refactoring](https://martinfowler.com/articles/preparatory-refactoring-example.html), Kent Beck | "make the change easy (warning: this may be hard), then make the easy change" | As written, also for the tree of modules |
| 9 | Design by Contract, same paper | Extra checks "just in case" add complexity, "the single worst obstacle to software quality" | A module doesn't repeat checks of its caller |
| 9 | [Parse, don't validate](https://lexi-lambda.github.io/blog/2019/11/05/parse-don-t-validate/), Alexis King | Check "at the boundary of your system" | Where the one check goes |
| 9 | [CWE-602](https://cwe.mitre.org/data/definitions/602.html), MITRE | For checks on the side of the client, "ensure that these checks are duplicated on the server side" | Data from another computer enters the program, even if the same program sent it |
| 10 | [YAGNI](https://martinfowler.com/bliki/Yagni.html), Fowler | Don't build for a presumed need. "It does not apply to effort to make the software easier to modify" | Cases nobody can cause are left out |
| 10 | [Software classes](https://nodis3.gsfc.nasa.gov/npg_img/N_PR_7150_002D_/N_PR_7150_002D_.pdf), NASA NPR 7150.2D, appendix D | Requirements are "scaled back for lower software classes" | Effort follows damage |
| 10 | [Risk matrix](https://safety.army.mil/Portals/0/Documents/ON-DUTY/SYSTEMSAFETY/Standard/MIL-STD-882E-change-1.pdf), MIL-STD-882E, tables I to III, and [ISTQB](https://istqb.org/wp-content/uploads/2024/11/ISTQB_CTFL_Syllabus_v4.0.1.pdf), 5.2 | Severity and probability give the level of a risk. Risk decides how much is tested | The risk list is a shorter form of the matrix |
| 10 | [Abuse case](https://cheatsheetseries.owasp.org/cheatsheets/Abuse_Case_Cheat_Sheet.html), OWASP | "A way to use a feature that was not expected by the implementer, allowing an attacker to influence the feature or outcome" | The risk list counts an attack as a cause, and one user who stops the program for others as damage |
| 10 | [Software requirements](https://swehb.nasa.gov/display/SWEHBVD/SWE-050+-+Software+Requirements), NASA, SWE-050 | "Have requirements reviewed by stakeholders (to identify and address ambiguous, conflicting, incomplete requirements" | Ask when a request can be read in more than one way |
| 10 | [Requirements checklist](https://www.nasa.gov/reference/system-engineering-handbook-appendix/), NASA, appendix C | "Have all assumptions been explicitly stated?" | Say what you assumed when nobody can answer |
| 10 | [Normative references](https://www.iso.org/sites/directives/current/part2/index.xhtml), ISO/IEC Directives, Part 2 (second-hand) | For a standard that a document cites as a requirement, "some or all of their content constitutes requirements of this document" | The whole standard, unless the request says which part. |
| 10 | Effective Java, Joshua Bloch, item 59 (second-hand) | "Don't reinvent the wheel" | A library comes before own code |
| 11 | [Walking skeleton](https://wiki.c2.com/?WalkingSkeleton), Alistair Cockburn (quoted on the wiki) | "a tiny implementation of the system that performs a small end-to-end function" | The first version |
| 11 | Extreme Programming Explained, Kent Beck (second-hand) | Quality isn't a free variable. Scope is the one to adjust | What doesn't fit can wait, and the quality stays |
| 12 | [Bidirectional traceability](https://swehb.nasa.gov/display/SWEHBVD/SWE-052+-+Bidirectional+Traceability), NASA, SWE-052 | Tracing "can point out software requirements that are not tested (i.e., missing tests)" | Each thing the request says has its test. No matrix is kept |
| 12 | [Independence of testing](https://istqb.org/wp-content/uploads/2024/11/ISTQB_CTFL_Syllabus_v4.0.1.pdf), ISTQB, 1.5.3, and [NASA, SWE-141](https://swehb.nasa.gov/display/SWEHBVD/SWE-141+-+Software+Independent+Verification+and+Validation) | Independence makes a tester "more effective at finding defects". NASA requires it for selected projects | Only for the changes that can do the most damage: saved data, money, what is sent or published, and private data |
| 13 | [What to look for in a review](https://google.github.io/eng-practices/review/reviewer/looking-for.html), Google | Too complex means it "can't be understood quickly by code readers". "Solve the problem they know needs to be solved now" | As written |
| 13 | [KISS](https://en.wikipedia.org/wiki/KISS_principle), attributed to Kelly Johnson, and used by the U.S. Navy in 1960 | "Keep it simple, stupid" | The simplest code that does what is asked now |
| 13 | Clean Code, Robert C. Martin ([summary](https://gist.github.com/wojteklu/73c6914cc446146b8b533c0988cf8d29), second-hand) | "Follow standard conventions". "Simpler is always better. Reduce complexity as much as possible" | The style guide of each language has the details, so this page doesn't |
| 14 | [Function length](https://martinfowler.com/bliki/FunctionLength.html), Fowler | When it takes effort to see what code does, "extract it into a function and name the function after that “what”" | As written |
| 14 | Clean Code, Robert C. Martin (second-hand) | Functions do one thing and are small, about 20 lines | One thing, with a name that says it |
| 14 | [Martin and Ousterhout](https://github.com/johnousterhout/aposd-vs-clean-code), their debate | Entangled methods "can usually be improved by combining them so that all the code is in one place". Both want to avoid entanglement | When to join two functions. Splitting alone doesn't always help readers ([Tempero and others, 2024](https://juholeinonen.com/assets/pdf/tempero2024comprehensibility.pdf)) |
| 15 | [Maintainable method size](https://arxiv.org/abs/2205.01842), Chowdhury and others, 2022 | From 785,000 Java methods: keep them "under 24 lines". Its abstract also says that splitting large methods lowers the work of maintenance. But it compared existing methods and split none, and two of its authors later found that per line, "smaller methods are, surprisingly, more maintenance-prone" ([2024](https://www.cs.ubc.ca/~rtholmes/papers/jss_2024_ahmad.pdf)) | 24 lines, only as a place to look |
| 15 | [Style guide](https://google.github.io/styleguide/pyguide.html), Google | Split a long function if it can be done "without harming the structure of the program" | The numbers say where to look, not what to split |
| 15 | [Thresholds for size](https://sailresearch.github.io/sail-website/data/pdfs/QRS_2016_%20ThresholdsForSizeAndComplexityMetrics_ACaseStudyFromThePerpectiveOfDefectDensity.pdf), Yamashita and others, 2016 | Large files were "associated with fewer defects" than the same code in smaller ones | 500 lines is where to look again, and no limit. The number is the upper one that Clean Code calls typical (second-hand) |
| 15 | [Most parameters](https://eslint.org/docs/latest/rules/max-params), ESLint, and [most branches](https://docs.astral.sh/ruff/settings/), Ruff, after McCabe | 3 parameters and 10 branches are what these tools allow when nobody sets another limit | The same numbers, as a place to look |
| 16 | Same review guide, Google | Comments "explain why some code exists, and should not be explaining what some code is doing". Documentation of an interface expresses "how it should be used, and how it behaves when used" | As written |
| 17 | [ARCHITECTURE.md](https://matklad.github.io/2021/02/06/ARCHITECTURE.md.html), Alex Kladov, 2021 | A short map that answers "where’s the thing that does X?" | The list of usual changes is an addition of LCP. It is for people: for agents, overviews "are not helpful" ([arXiv 2602.11988](https://arxiv.org/abs/2602.11988)) |
| 18 | [DRY](https://media.pragprog.com/titles/tpp20/dry.pdf), Thomas and Hunt | With the same thing in two places, "it isn't a question of whether you'll remember: it's a question of when you'll forget". Where a copy is needed, they generate it from one source | As written. A test that compares is an addition of LCP, for texts that nothing can generate |
| 18 | Same text | Code that is the same while the knowledge differs is "a coincidence, not a duplication" | As written |
| 19 | [Continuous integration](https://martinfowler.com/articles/continuousIntegration.html), Fowler | "Issue a single command" that builds the program and "runs a comprehensive suite of tests against it" | As written |
| 19 | [Clear failure messages](https://abseil.io/resources/swe-book/html/ch12.html), Software Engineering at Google | A message expresses "the desired outcome, the actual outcome, and any relevant parameters" | The module or copy to look at is added |
| Finished | [Standard of a review](https://google.github.io/eng-practices/review/reviewer/standard.html), Google | Approve what "definitely improves the overall code health of the system", because "there is no such thing as “perfect” code" | When a review ends |
| Finished | [ISTQB](https://istqb.org/wp-content/uploads/2024/11/ISTQB_CTFL_Syllabus_v4.0.1.pdf), principle 7 | Software without defects can still "not fulfill the users' needs and expectations" | It is used in the real program first |
| Finished | [BOBA](https://arxiv.org/abs/2611.02207), 2026 | "Check before you build on it": agents completed 95 % of single requests and 51 % of chains of 20 | Real use comes before the next change that builds on it |

## The page as instructions

People and AI read the same page. These sources are about instructions for an AI, and most of them say what helps a person too.

| On the page | Source | What it says |
|---|---|---|
| It begins with what to do, when, and why | [Prompting best practices](https://platform.claude.com/docs/en/build-with-claude/prompt-engineering/claude-prompting-best-practices), Anthropic | "Show your prompt to a colleague with minimal context on the task and ask them to follow it. If they'd be confused, Claude will be too." Reasons behind an instruction help |
| Rules are instructions, in a calm tone | Same page | "Tell Claude what to do instead of what not to do". Words such as "CRITICAL" make a model do a thing too often |
| New readers looked for contradictions in it, and it has one place for each thing | [Prompting guide](https://developers.openai.com/cookbook/examples/gpt-5/gpt-5_prompting_guide), OpenAI, and [instructions for a project](https://code.claude.com/docs/en/memory), Anthropic | "Contradictory or vague instructions can be more damaging to GPT-5 than to other models". "if two instructions contradict each other, Claude may pick one arbitrarily" |
| Its words are defined, and one word means one thing | [Prompt design](https://aistudio.google.com/docs/prompting-strategies), Google, and [writing skills](https://platform.claude.com/docs/en/agents-and-tools/agent-skills/best-practices), Anthropic | "Explicitly explain any ambiguous terms or parameters." "Choose one term and use it throughout" |
| It is short, and has no links or history | Writing skills, same page | "Only add context Claude doesn't already have" |
| The rule about a second pair of eyes names actions, such as deleting saved data | Tried while writing the page | With "can lose money or data", an AI took nearly every change for a serious one |

Whether the form matters much is open. In 1,650 sessions, the size of such files, the place of a rule in them, their division and even conflicts between them had no effect that could be detected ([arXiv 2605.10039](https://arxiv.org/abs/2605.10039), abstract). So the page was shortened only as far as it still did the same.

## Judging a change of the page

[CONTRIBUTING.md](CONTRIBUTING.md) has the steps.

| Practice | Source | How LCP uses it |
|---|---|---|
| Measurable criteria first, and effort that fits the consequences | [NASA Systems Engineering Handbook](https://soma.larc.nasa.gov/simplex/pdf_files/NASA-SP-2016-6105-Rev2.pdf), Rev 2, section 6.8 | The measures and their order |
| Fix how results are judged before seeing them | [Center for Open Science](https://www.cos.io/initiatives/prereg) | The limits were in the repository before the first result. The one changed since is named in CONTRIBUTING.md |
| Mutation testing | [mutmut](https://mutmut.readthedocs.io/en/latest/), as one of many tools | Finished programs are broken on purpose, to see if their own tests notice |
| Cyclomatic complexity, Thomas McCabe, 1976 (second-hand) | Counted by [lizard](https://github.com/terryyin/lizard) | Share of the code in functions with over ten branches |

A strict order of measures instead of weighted points is a choice of LCP. NASA allows both.

## Existing projects

| Practice | Source | How LCP uses it |
|---|---|---|
| Strangler fig | [Martin Fowler](https://martinfowler.com/bliki/StranglerFigApplication.html): full replacements "go down in flames most of the time". A gradual one "begins with small additions, often new features". In a replacement "it's hard to figure out the details of existing behavior" | New work in modules first, then old code piece by piece. A rewrite from zero starts with a list of what the old program does |
| Characterization tests | Michael Feathers (second-hand, [Wikipedia](https://en.wikipedia.org/wiki/Characterization_test)): tests that describe what the code does today | Written before converting a piece |
| Rules for new code, with a list of old violations | [ESLint](https://eslint.org/docs/latest/use/suppressions): "While the rule will be enforced for new code, the existing violations will not be reported" | The list of old code. It names folders, not single violations |
| Large refactorings by AI often fail | [arXiv 2608.09802](https://arxiv.org/abs/2608.09802), abstract: the best model solved 41.2 %, at 11.5 files on average | One module at a time |
| Bad code is the riskiest to restructure | [arXiv 2610.33343](https://arxiv.org/abs/2610.33343), abstract: below a level of quality, restructuring by an AI agent increasingly risks breaking it. Single files only | Tests of today's behaviour come first |

## Evidence by others, for and against LCP

Only the abstracts were read.

- **For.** Long input makes models less reliable ([Context Rot](https://www.trychroma.com/research/context-rot)). Solving an issue took 19,000 tokens of context instead of 94,000 ([arXiv 2607.09691](https://arxiv.org/abs/2607.09691)). Agents working on clean code used 7 to 8 % fewer tokens and went back to files 34 % less often ([arXiv 2605.20049](https://arxiv.org/abs/2605.20049)).
- **For checks over instructions.** Code by agents decays as it grows, and instructions about quality don't slow that, although they make the first version up to a third less wordy and tangled ([arXiv 2603.24755](https://arxiv.org/abs/2603.24755)).
- **Against.** Clean code didn't change how often agents succeed (same study, 2605.20049). Outlines of the surrounding code helped no more than deleting it, so an interface without behaviour isn't enough (2607.09691).
- **Against a long page.** Files with instructions didn't "generally improve task success rates" and cost over 20 % more, but instructions in them "are well followed", so they fit "non-standard coding practices" ([arXiv 2602.11988](https://arxiv.org/abs/2602.11988)). With the strongest models, a tool that fixes less gave better results, and with weaker ones it was the opposite ([arXiv 2612.02442](https://arxiv.org/abs/2612.02442)). Success rates "rarely differ significantly" between tools around the same model ([arXiv 2612.05657](https://arxiv.org/abs/2612.05657)).
- **For keeping code clean during the work.** "A single final cleanup pass barely reduces slop", and cleaning when a measurement asks for it reduced it most. The strongest model "already writes compact code and changes little" ([arXiv 2612.01914](https://arxiv.org/abs/2612.01914)).
- **Not shown by anyone found so far:** that modules changed only through a contract stay cleaner over many changes. The [examples](examples/README.md) show four changes in small programs.
