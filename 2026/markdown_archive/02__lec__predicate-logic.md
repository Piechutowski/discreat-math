# Logic (dr Popieluch): Predicate Calculus (*Rachunek predykatów*)

> Translated from `pdf/KLASYCZNY RACHUNEK PREDYKATÓW (MP) 2024-25.pdf` (14 pages).
> Polish terms are given in italics in parentheses, e.g. **free variable** (*zmienna wolna*), so you can match them with the original.

> **Note on abbreviations:** the teacher uses the Polish abbreviations **KRZ** (*klasyczny rachunek zdań*, the classical propositional calculus) and **KRP** (*klasyczny rachunek predykatów*, the classical predicate calculus, also called the calculus of quantifiers). They are kept here as KRZ and KRP. Negation is written $\sim$, as in the original.

**PREDICATE CALCULUS**, dr Mariusz Popieluch

## Lecture outline

1. **Introduction and motivation: the limitations of KRZ**

2. **The language of KRP (syntax)**
   - List of additional symbols
   - Name constants and predicates, sentences without quantifiers, that is:
   - Atomic and compound formulas
   - Quantifiers and name variables
   - Scope of a quantifier, closed formulas (that is, sentences)
   - Typical schemas for universal and existential formulas
   - Reconstruction of the classical categorical sentences (Aristotle's)

3. **Semantics of KRP**
   - Sentences (that is, formulas which can have a truth value):
     - atomic formulas, closed formulas
   - **The notions of domain, interpretation and model**
   - Axioms (logical laws) of the quantifiers
   - Logical laws (with negation, conjunction, disjunction and quantifiers)
   - Formulas that can or cannot be distinguished by different models (examples).

## 1. Introduction and motivation

The observation that certain sentences which contain no sentential connectives nevertheless share the same formal structure is the basis for a "deeper" reconstruction of statements of natural language. Simple sentences with a common structure are, for example, **general (universal) sentences** (*zdania ogólne (uniwersalne)*):

- *All people are mortal.*
- *Magnus Carlsen always wins.*
- *Every star burns hydrogen.*

or **particular (existential) sentences** (*zdania szczególne (egzystencjalne)*):

- *Some people are engineers.*
- *It happens that Magnus Carlsen loses.*
- *There are stars which do not burn hydrogen.*

A logical reconstruction of linguistic statements which distinguishes, besides the connectives (*spójniki*), **predicates** (*predykaty*), i.e. sentence-forming functors with name arguments (*funktory zdaniotwórcze o argumentach nazwowych*), **quantifiers** (*kwantyfikatory*) and **individual names** (*nazwy indywidualne*) leads to the formulation of a logical theory called the ***calculus of quantifiers*** (*rachunek kwantyfikatorów*) or the ***predicate calculus*** (*rachunek predykatów*). This calculus makes it possible to analyse the correctness of reasoning in which an essential role is played by connections established by the presence of predicates and quantifiers. The following arguments (*argumentacje*), or inferences (*wnioskowanie*), although obviously correct intuitively, cannot be adequately represented in KRZ:

> *All Greeks are philosophers.*\
> *Socrates is a Greek.*\
> *Therefore, Socrates is a philosopher.*

> *Every number divisible by 12 is divisible by 4.*\
> *36 is a number divisible by 12.*\
> *Therefore, 36 is divisible by 4.*

### 1.1 The inadequacy of KRZ for analysing predicates and quantifiers

The sentence *If all Greeks are philosophers, then some of them are philosophers* expresses a very simple connection. Its truth raises no doubts: if all Greeks are philosophers, then *all the more* some Greeks have this property. However, this connection completely escapes the analysis available at the level of the propositional calculus (*rachunek zdań*), according to which the schema of the sentence under consideration is the formula $p \to q$.

Similarly, from the perspective of the formal analysis of KRZ the first inference is not correct. This is a consequence of the fact that both premises (*przesłanki*) and the conclusion (*wniosek*) are treated as different sentences, so the inference has the form:

$$
\begin{array}{l}
p \\
q \\
\text{Therefore, } r.
\end{array}
$$

But if this inference were correct, it would mean that $p \wedge q \to r$ would have to be a tautology (*tautologia*), and it is not. The core of this inadequacy of the KRZ analysis is that it does not recognise the deeper structure in these sentences: the structure concerning the subject (*podmiot*) and the predicate (*orzecznik*, the grammatical predicate), and the quantifiers.

### 1.2 Historical outline

The history of the modern classical predicate calculus (KRP) has its roots in the works of **Aristotle**, who created the system of syllogisms (*system sylogizmów*). It is still a useful system of logic (it is taught to this day in law programmes), focused on the relations between concepts, but it turns out to be limited in its power to express more complex dependencies.

A real revolution in logic was brought by **Gottlob Frege**, who at the end of the 19th century introduced the novel notions of quantifiers, variables and predicates, laying the foundations for the modern system of formal logic. Frege revolutionised the way in which compound sentences can be analysed and given a logical structure. His introduction of the universal ($\forall$) and existential ($\exists$) quantifiers (*kwantyfikatory uniwersalne i egzystencjalne*) made it possible to express complex relations between objects precisely, and variables and predicates allowed the relations between these objects to be formalised in a way that went far beyond the possibilities of Aristotle's syllogistic. Thanks to these innovations Frege laid the foundations of modern mathematical logic, which has become a central tool in mathematics, philosophy and computer science.

### 1.3 Misunderstandings resulting from the informal use of quantifiers

Before the appearance of the formal theory of quantifiers, the vagueness of expressions containing quantifiers in natural language led to numerous misunderstandings in the history of mathematics and philosophy. We give one such example from the history of mathematics.

In 1821 the Frenchman Augustin-Louis Cauchy, one of the pioneers of mathematical analysis, published a proof of the theorem that a convergent sum of continuous functions is always continuous. However, in 1826 Niels Henrik Abel found alleged counterexamples, arguing that Cauchy's proof must be incorrect.

At that time there were not yet fully standardised notions of convergence (*zbieżność*), and Cauchy treated convergence using the methods of infinitesimals (in English, *infinitesimal calculus*), the older version of mathematical analysis created by Gottfried Leibniz. **As it turned out, the two mathematicians had in mind *two different notions of convergence*, which led to the misunderstanding.**

When we translate this into the modern language of logic (the teacher writes "KRZ" here; KRP is meant), it turns out that Cauchy proved that a **uniformly convergent sequence** (*jednostajnie zbieżny ciąg*) of continuous functions (*funkcje ciągłe*) has a limit which is a continuous function. On the other hand, the fact that the limit of continuous functions converging only pointwise (which was evidently Abel's interpretation of convergence) need not be a continuous function illustrates how important it is to distinguish between different kinds of convergence for sequences of functions.

The vagueness: Cauchy claimed that if a sequence of continuous functions $f_n$ is convergent, then the limit function $f$ will also be continuous. **This is true only when the convergence is *uniform*.** Without this distinction his statement was too broad and led to wrong conclusions.

Mathematicians later realised that **pointwise** convergence (*zbieżność punktowa*), where each point converges individually but the speed of convergence may differ, **does not preserve continuity**. Uniform convergence (*zbieżność jednostajna*), on the other hand, ensures that the convergence is uniform over the whole domain and preserves continuity. This distinction became clearer thanks to the work of Karl Weierstrass.

The **classical calculus of quantifiers** (*klasyczny rachunek kwantyfikatorów*, KRP), which is a suitable extension of KRZ, develops precisely such a language and its analysis, reflecting this structure.

## 2. The language of the Classical Predicate Calculus (*język klasycznego rachunku predykatów*)

A predicate-and-quantifier reconstruction of linguistic statements is possible provided we introduce the category of **name variables** (*zmienne nazwowe*), which is foreign to everyday language. The closest things to name variables are pronouns (*zaimki*), e.g. "he", "someone" and "something". The logical analysis of the internal structure of simple sentences (*zdania proste*), i.e. sentences containing no connectives, leads to the *calculus of quantifiers*, which is an extension of the propositional calculus. In the simplest version of this calculus, besides the symbols of connectives and sentential variables (*zmienne zdaniowe*) used so far (that is, the language of KRZ), we introduce:

- *name (individual) variables* (*zmienne nazwowe (indywiduowe)*): $x, y, z, u, v, w, x_1, y_1, z_1, \ldots$
- *name (individual) constants* (*stałe nazwowe (indywiduowe)*): $a, b, c, \ldots, 1, 2, 3, \ldots$, Warsaw, Socrates, ...
- *predicates (relation symbols)* (*predykaty (symbole relacyjne)*): $P, Q, R, P_1, Q_1, R_1, \ldots$
- *function symbols* (*symbole funkcyjne*): $f, g, h, \ldots$
- *quantifiers* (*kwantyfikatory*): $\forall$, universal (*ogólny*), and $\exists$, existential (*egzystencjalny*)

**Nota bene:** it is important to distinguish *sentential variables* from *individual variables* (*zmienne indywiduowe*). Sentential variables, as we already know, refer to syntactic objects (sentences), while individual variables refer to objects of our domain (*dziedzina*); more on this in the section on semantics, but at this stage it is enough to say informally that the domain is the set of things we are talking about.

### Name constants and predicates: atomic formulas/sentences (*formuły/zdania atomowe*) and compound formulas (*formuły złożone*)

**Example** (atomic formulas). On the right, in grey in the original, the same formula written with a predicate symbol:

| Formula | With a predicate symbol |
|---|---|
| $2 < 5$ | $M(2, 5)$ |
| $5 + 2 = 10$ | $R(f(5, 2), 7)$ |
| $\mathbb{N} \subseteq \mathbb{Z}$ | $P(\mathbb{N}, \mathbb{Z})$ |
| $0 \in \mathbb{N}$ | $E(0, \mathbb{N})$ |
| $F(s)$ | (where $F(x)$: $x$ is a philosopher, $s$: Socrates) |
| $L(p, m)$ | (where $L(x, y)$: $x$ likes $y$, $p$: Winnie-the-Pooh, $m$: honey) |

Once we have atomic formulas, we can build compound formulas from them.

**Example** (compound formulas built from atomic formulas).

$$
\begin{array}{l}
\sim(5 + 2 = 10) \\
(2 < 5) \wedge (5 + 2 = 7) \\
(5 \in A) \to \sim(A \cap \mathbb{N} = \emptyset) \\
F(s) \vee \sim F(s) \\
\sim F(p) \wedge L(s, p)
\end{array}
$$

### Examples (on the board)

We are given predicates and names. Translate them into natural language (the original says "into Polish"). We may write $Fx$ or $F(x)$, and $xRy$ or $R(x, y)$, but it is important to stick to one convention.

| Proper names (constants) (*nazwy własne (stałe)*) | 1-argument predicates (*predykaty 1-argumentowe*) | 2-argument predicates (*predykaty 2-argumentowe*) |
|---|---|---|
| $p$: Winnie-the-Pooh | $Mx$: $x$ likes honey | $Kxy$: $x$ loves $y$ |
| $m$: Mieszko I | $Fx$: $x$ is a philosopher | $Lxy$: $x$ likes $y$ |
| $ch$: Bolesław Chrobry | $Px$: $x$ is a prime number | $x = y$: $x$ is $y$ |
| $k$: Clark Kent | $Ex$: $x$ is an even number | $x < y$: $y$ is greater than $x$ |
| $s$: Superman | | ***Function symbols*** |
| $l$: Lois Lane | | $s(x, y)$: the sum of $x$ and $y$ |
| $\{0, 1, 2, 3, \ldots\}$ | | $f(x)$: the father of $x$ |

(Mieszko I and Bolesław Chrobry were the first two rulers of Poland; Mieszko I was Bolesław's father.)

Translate the following sentences into compound formulas of the language of KRP:

| Sentence | Formula |
|---|---|
| Lois Lane loves Superman. | $K(l, s)$ |
| Clark Kent is Superman. | $k = s$ |
| If Lois loves Superman, then she also loves Clark. | $K(l, s) \to K(l, k)$ |
| Mieszko I is the father of Bolesław Chrobry. | $m = f(ch)$ |
| The sum of two and three is not seven. | $\sim(s(2, 3) = 7)$ |
| Winnie-the-Pooh likes honey. | $M(p)$ |
| Two is a prime number and an even number. | $P(2) \wedge E(2)$ |
| **Everybody likes honey.** | **?** |
| **Everybody likes Winnie-the-Pooh.** | **?** |
| **Some prime numbers are even.** | **?** |
| **All numbers greater than two are odd.** | **?** |

To express the last three sentences in the language of KRZ we need the notion of quantifiers and variables. (So in the original; it is the last four sentences, marked with "?", and the language meant is KRP.) We move on to this now.

### Quantifiers and name/individual variables (*kwantyfikatory i zmienne nazwowe/indywiduowe*)

- *name (individual) variables*: $x, y, z, u, v, w, x_1, y_1, z_1, \ldots$
- *name (individual) constants*: $a, b, c, \ldots, 1, 2, 3, \ldots$, Warsaw, Socrates, ...
- *predicates (relation symbols)*: $P, Q, R, P_1, Q_1, R_1, \ldots$
- *function symbols*: $f, g, h, \ldots$
- *quantifiers*: $\forall$ (universal), $\exists$ (existential)

***Quantifiers*** are the counterparts of the phrases "for every" (*dla każdego*), universal, and "for some" (*dla pewnego*), existential, and they occur together with single name variables, forming the expressions:

- "$\forall x$": *for every $x$, for all $x$*
- "$\exists x$": *for some $x$, there exists at least one $x$*

*The set of formulas $For^*$ of the predicate calculus* (*zbiór formuł rachunku predykatów*) is defined similarly to the set of formulas $For$ of the classical propositional calculus, **treating atomic formulas in the same way as sentential variables** and adding the condition:

> **(N)** if $\varphi \in For^*$ and $x$ is a name variable, then $\forall x\,(\varphi),\ \exists x\,(\varphi) \in For^*$.

As in the propositional calculus, **to simplify notation we will use abbreviations** consisting in omitting brackets. Extending the convention used so far, we assume that quantifiers bind more strongly (*wiążą silniej*) than connectives. So, for example, the formula $\forall x P(x) \wedge p$ is read as $(\forall x(P(x))) \wedge p$.

The brackets fixing the scope of a quantifier will also be omitted when that scope is an atomic formula, so we will write $\forall x P(x)$ instead of $\forall x(P(x))$.

**Nota bene:** the language of KRP is an extension of the language of KRZ, so formulas such as $(\forall x P(x)) \wedge p$ or $\sim p \vee q \to (\forall x \exists y L(x, y))$ are formulas of the language of KRP.

**Example**

| Sentence | Formula |
|---|---|
| Everybody likes honey. | $\forall x(Mx)$ |
| Some people are philosophers. | $\exists x(Fx)$ |
| Everybody likes Winnie-the-Pooh. | $\forall x L(x, p)$ |
| Everybody likes somebody. | $\forall x \exists y L(x, y)$ |
| There is no greatest number. | $\sim \exists x \forall y (y < x)$ |

### Scope of a quantifier, bound and free variables (*zasięg kwantyfikatora, zmienne związane i wolne*)

The formula occurring in the brackets after a quantifier is called the *scope of the quantifier* (*zasięg kwantyfikatora*). Every occurrence of the variable $x$ within the scope of the quantifier $\forall x$ or $\exists x$ is a **bound occurrence** (*występowanie związane*).

In general: $x$ is a **bound variable** (*zmienna związana*) in the formula $\varphi$ if every occurrence of $x$ in $\varphi$ is a bound occurrence, or if $x$ does not occur in $\varphi$ at all. A variable which is not bound in a given formula (it occurs at least once outside the scope of a quantifier binding it) will be called a **free variable** (*zmienna wolna*) of that formula.

**Example.** Determining the scope of quantifiers and the binding of variables.

$$
(1)\quad \forall x\, S(x, y) \to \forall y\, \bigl(A(y) \to \exists z\, (R(x, y, z) \wedge \sim S(x, z))\bigr)
$$

In formula (1) the variables $x$ and $y$ are free. The first quantifier binds only the first occurrence of the variable $x$ (in the atomic formula $S(x, y)$); the second and third occurrences of $x$ are already free. The variable $y$ is free in the formula which is the antecedent (*poprzednik*) of the implication. The variable $z$ is bound.

$$
(2)\quad \forall x\, \bigl(W(y, z) \to \exists y\, (T(y) \to \forall z\, N(x, y, z))\bigr)
$$

Formula (2) also has two free variables: $y$ and $z$. The variable $x$, which occurs in it once, is within the scope of the first quantifier.

### Logical reconstruction of statements (*logiczna rekonstrukcja wypowiedzi*)

Using the language of the calculus of quantifiers allows a much more precise reconstruction of statements. The expressive power (*moc ekspresyjna*) of this language is greatly increased by the modifications and extensions discussed later, which are important for formalising the languages of various scientific theories.

The key to recovering the schemas of statements in the language of quantifier logic is **the reconstruction of the classical categorical sentences** (*zdania kategoryczne*), **already identified by Aristotle**. Consider a concrete example of all four categorical sentences (a *pączek* is a Polish doughnut):

| Type | Sentence |
|---|---|
| Universal affirmative (*ogólno-twierdzące*) | *Every doughnut is fresh.* |
| Particular affirmative (*szczególno-twierdzące*) | *Some doughnuts are fresh.* |
| Universal negative (*ogólno-przeczące*) | *No doughnut is fresh.* |
| Particular negative (*szczególno-przeczące*) | *Some doughnuts are not fresh.* |

To recover the structure of these sentences two predicates suffice: $P$ for the property of "being a doughnut" (*pączek*) and $Ś$ for the property of "being fresh" (*świeży*). Their schemas are then, respectively:

$$
\begin{array}{ll}
(\mathrm{OT}_s) & \forall x\, (P(x) \to Ś(x)) \\
(\mathrm{ST}_s) & \exists x\, (P(x) \wedge Ś(x)) \\
(\mathrm{OP}_s) & \forall x\, (P(x) \to \sim Ś(x)) \\
(\mathrm{SP}_s) & \exists x\, (P(x) \wedge \sim Ś(x))
\end{array}
$$

(The labels are the Polish initials: OT universal affirmative, ST particular affirmative, OP universal negative, SP particular negative; the subscript $s$ stands for "schema".)

It is worth noticing a certain regularity in the group of formulas $(\mathrm{OT}_s)$ to $(\mathrm{SP}_s)$: the schemas of universal sentences contain implications, while the schemas of particular sentences contain conjunctions.

The logical justification of this formal interpretation of categorical sentences is quite natural if we notice that in the case of universal sentences we are comparing the relationships between whole classes/sets, while in the case of particular sentences we are listing the properties of individual objects.

![[v2lec02_p08_categorical-diagrams.svg|560]]

**Example.** Writing down the schemas of the sentences:

1. Everybody loves somebody.
2. Nobody loves anybody.

The pronouns occurring in the sentences suggest that both statements are about people. So let us assume that the domain over which the name variables range (*dziedzina przebiegu zmiennych nazwowych*) is exactly the set of people. In both cases the elements of the statement are a quantifier and the two-argument relation (*relacja dwuargumentowa*) "loves"; as before, we denote the corresponding predicate by the symbol $K$. The schemas of sentences (1) and (2) look, respectively, like this:

$$
\forall x\, \exists y\, K(x, y) \qquad \text{and} \qquad \forall x\, \forall y\, \sim K(x, y)
$$

Let us add that yet another reconstruction of sentence (2) is possible:

$$
\sim \exists x\, \exists y\, K(x, y)
$$

which, although it leads to a formula of the calculus of quantifiers equivalent to the previous one, can only be obtained by an earlier "intuitive" deduction of the sentence "It is not true that somebody loves somebody" from the original sentence.

### Harder examples (homework)

- a) Everyone who is liked returns the feeling.
- b) Everyone who is liked also likes somebody.

What is the difference between (a) and (b)?

- c) There exists at least one thing.
- d) There exists only one thing.

What is the difference between sentences (c) and (d)?

- e) If there exists something which is the cause of everything, then everything has its cause.
- f) If everything has its cause, then there exists something which is the cause of everything.

What is the difference between sentences (e) and (f)? Which sentence is a logical truth (*prawda logiczna*), that is, a tautology?

### Example of a three-argument predicate (*predykat trójargumentowy*)

Writing down the schemas of the sentences:

1. Everybody has loved somebody at some time.
2. Nobody has ever loved anybody.

Let us first notice that now the name variables must range over a "heterogeneous" domain which is the union of the set of people and the set of moments of time (instants). This means that we must distinguish these two categories. This is the purpose of two one-argument predicates (*predykaty jednoargumentowe*): $C$ and $T$. $C$, as before, represents the property of being a human (*człowiek*). We fix $T$ for the property of being a moment of time (*chwila czasowa*). "$C(x)$" is read "$x$ is a human", "$T(x)$" is read "$x$ is a moment of time". Notice moreover that in both cases the relation of "loving" is not a two-argument relation but a three-argument one (!): "... loves ... at moment ...". So the new predicate $K^+$ must now have three arguments. The schemas of the given sentences are, respectively, the formulas:

$$
\begin{array}{ll}
1_s) & \forall x\, \bigl(C(x) \to \exists y\, \exists z\, (C(y) \wedge T(z) \wedge K^+(x, y, z))\bigr) \\
2_s) & \forall x\, \forall y\, \forall z\, \bigl(C(x) \wedge C(y) \wedge T(z) \to \sim K^+(x, y, z)\bigr)
\end{array}
$$

As before, a second reconstruction of the second sentence is also possible:

$$
2_s')\quad \sim \exists x\, \exists y\, \exists z\, \bigl(C(x) \wedge C(y) \wedge T(z) \wedge K^+(x, y, z)\bigr)
$$

Before we go further, let us see how merely the order of the quantifiers in the definition of convergence of a sequence of functions gives two versions (brackets added for clarity). The quantifier that moves is $(\forall x \in X)$, highlighted in red in the original:

**Pointwise convergence** (*zbieżność punktowa*)

$$
\boldsymbol{(\forall x \in X)}(\forall \epsilon > 0)(\exists N \in \mathbb{N})(\forall n \geq N)\bigl(|f_n(x) - f(x)| < \epsilon\bigr)
$$

**Uniform convergence** (*zbieżność jednostajna*)

$$
(\forall \epsilon > 0)(\exists N \in \mathbb{N})\boldsymbol{(\forall x \in X)}(\forall n \geq N)\bigl(|f_n(x) - f(x)| < \epsilon\bigr)
$$

### Logical laws of the quantifiers (*prawa logiczne kwantyfikatorów*)

> **Definition.** A **law of logic** (*prawo logiki*) is a formula which is true in every admissible interpretation (*dopuszczalna interpretacja*) of that formula, for all possible values of the free variables.

Consider the following formula:

$$
\forall x\bigl(P(x) \to Q(x)\bigr) \wedge P(a) \to Q(a)
$$

Let us consider examples and convince ourselves that it is a law of logic. It is a *Syllogism* (*sylogizm*), also called the *Constructive Syllogism* (*sylogizm konstrukcyjny*), or the law of *Modus Ponens* (*prawo Modus Ponens*). If we assume that every $P$ is $Q$, then if $a$ is $P$, it follows that $a$ must be $Q$.

### List of basic logical laws of KRP (*lista podstawowych praw logicznych KRP*)

**De Morgan's laws** (*prawa De Morgana*) for quantifiers:

$$
\sim \forall x\, \varphi(x) \equiv \exists x \sim \varphi(x)
$$

$$
\sim \exists x\, \varphi(x) \equiv \forall x \sim \varphi(x)
$$

As consequences we obtain the laws defining one quantifier by means of the other (*prawa definiowania jednego kwantyfikatora przez drugi*):

$$
\forall x\, \varphi(x) \equiv \sim \exists x \sim \varphi(x)
$$

$$
\exists x\, \varphi(x) \equiv \sim \forall x \sim \varphi(x)
$$

**Laws of exchanging quantifiers** (*prawa przestawiania kwantyfikatorów*), for two-argument predicates. It is enough to analyse a few concrete examples to convince ourselves that the two sides say the same thing.

$$
\forall x\, \forall y\, \varphi(x, y) \equiv \forall y\, \forall x\, \varphi(x, y)
$$

$$
\exists x\, \exists y\, \varphi(x, y) \equiv \exists y\, \exists x\, \varphi(x, y)
$$

$$
\exists x\, \forall y\, \varphi(x, y) \to \forall y\, \exists x\, \varphi(x, y)
$$

But the converse implication (*implikacja odwrotna*) is no longer a law. Let us think about it to convince ourselves. We will prove this formally in the next section.

$$
\forall y\, \exists x\, \varphi(x, y) \to \exists x\, \forall y\, \varphi(x, y)
$$

A sample counterexample (*kontrprzykład*); it is not true for the integers:

$$
\forall y\, \exists x\, (x > y) \to \exists x\, \forall y\, (x > y)
$$

The next axiom (*aksjomat*) follows from the laws about the scope of a quantifier and the notion of a bound variable:

$$
\forall x\, (\varphi \to P(x)) \to (\varphi \to \forall x\, P(x)) \qquad \text{if } x \text{ is already bound in } \varphi.
$$

*Translator's note:* the standard condition is that $x$ does **not occur free** in $\varphi$ (by the definition above, a variable that does not occur in $\varphi$ at all also counts as bound there).

The next two axioms are also fundamental and they can also be regarded as deduction rules (*reguły dedukcyjne*). In these examples the Greek letter $\varphi$ denotes any atomic formula which holds for the constant $a$.

**EI (Existential introduction)**

$$
\varphi(a) \to \exists x\, \varphi(x)
$$

Example: $7 \geq 2 \to \exists x\, (x \geq 2)$

Example: $\text{Philosopher}(\text{Aristotle}) \to \exists x\, \text{Philosopher}(x)$

**UI (Universal instantiation)**

$$
\forall x\, \varphi(x) \to \varphi(a)
$$

Example: $\forall x \in \mathbb{N}\, (x \geq 0) \to 0 \geq 0,\ 1 \geq 0,\ 2 \geq 0,\ 3 \geq 0, \ldots$

Example: $\forall x\, (x = x) \to 42 = 42$, Pooh is Pooh, ...

## 3. Semantics: satisfiability, truth, interpretations, models (*semantyka: spełnialność, prawda, interpretacje, modele*)

### Closed and open formulas in KRP (*formuły zamknięte i otwarte*)

**Definition.** *Open formula* (*formuła otwarta*): it contains free variables, that is, variables which are not bound by a quantifier. *Closed formula* (*formuła zamknięta*), or *sentence* (*zdanie*): all variables are bound by quantifiers, so the formula has a definite truth value (*wartość logiczna*), true or false, in every interpretation.

In the classical predicate calculus (KRP), **for a formula to be assigned a truth value (true or false), it must be a closed formula**, that is, a sentence.

**Example.** Can we determine the truth of the following formulas for the natural numbers?

| Formula | Answer | Formula | Answer |
|---|---|---|---|
| $0 \leq x$ | (no) | $x + y = 0$ | (no) |
| $\exists x\, (0 \leq x)$ | (yes, true) | $\forall x\, \exists y\, (x + y = 0)$ | (yes, false) |
| $\forall x\, (0 \leq x)$ | (yes, true) | $\forall x\, \forall y\, (x + y = 0)$ | (yes, false) |
| | | $\exists x\, \exists y\, (x + y = 0)$ | (yes, true) |

And which of the sentences above are true for the *integers*?

### Interpretations (*interpretacje*)

As we remember, in KRZ we deal with a valuation (*wartościowanie*), which assigns to logical sentences one of two values: true (1) or false (0). The interpretation of a sentence consists in assigning a truth value to the whole sentence, e.g. on the basis of the valuation of the variables. For example, for the sentence $p \wedge q$, if both $p$ and $q$ are true, then the whole sentence is true. Valuation in KRZ is simple, because we operate on sentences which are either true or false, but it should be no surprise that for a richer language, such as the language of KRP, interpretations will be more complex structures.

In KRP the language is more complex, because besides variables we have functions, relations (predicates), quantifiers and individual variables. This means that the very mechanism of assigning truth values must be more complex; this is where the notion of an interpretation comes in.

**An interpretation in KRP** (*interpretacja w KRP*) is an assignment of meanings to the symbols of the language, that is, a specification of:

**The domain** (*dziedzina*), or universe (*uniwersum*): the set of objects we are talking about (e.g. the natural numbers, the real numbers, the people in a database, etc.).

**The assignment of values to constant, function and relation symbols:**

- To constant symbols we assign specific objects of the domain.
- To function symbols we assign functions which operate on objects of the domain.
- To predicates we assign relations, i.e. sets of tuples (*krotki*) of objects of the domain.

**Example.** For the atomic sentence $P(x)$, the interpretation determines which objects of the domain satisfy the property/relation $P$. For instance, if the domain is the natural numbers and $P(x)$ means "$x$ is an even number", then the interpretation of the predicate $P$ is the set of even numbers.

**Example.** An example of an interpretation.

Take the following example in KRP:

- Domain: $\mathbb{N}$ (the natural numbers).
- The symbol $a$ is interpreted as $2$, and the symbol $b$ as $3$.
- The predicate $P(x)$ is interpreted as "$x$ is an even number".
- The predicate $R(x, y)$ is interpreted as "$x$ is less than $y$".

Now consider the sentence $P(a)$, which in our interpretation means **"2 is an even number"**. This sentence is true, because 2 really is an even number in the domain of the natural numbers. Similarly, the sentence $P(b)$ is false, and of the sentences $R(a, b), R(b, a), R(a, a), R(b, b)$ only the first is true.

### Models (*modele*)

**A model of a formula** (*model formuły*) **in KRP is an interpretation in which the formula is true.** If a logical sentence is true in a given interpretation (for a given domain and assigned functions/relations), we say that this interpretation is a model of that sentence.

**Example with number systems**

Our number systems (*systemy liczbowe*), such as the natural numbers, the integers, the rational numbers and the real numbers, are examples of different domains which we can use to interpret sentences of KRP. Not all sentences will be true in each of these domains. In other words, the sets of sentences satisfied in these domains will differ.

**Example.** Consider the sentence: $\forall x\, \exists y\, (x = y^2)$.

In the domain of the natural numbers and of the integers this sentence is false. It is also false in the domain of the rational numbers, because numbers such as 2 or 3 are not squares of any rational numbers, i.e. it is known that $\sqrt{2}, \sqrt{3} \notin \mathbb{Q}$. In the domain of the non-negative real numbers this sentence is true, because every non-negative real number has a square root.

Besides number systems, interpretations of the language of KRP in mathematics are all theories, e.g. all algebraic structures, the theory of vector spaces, etc.

**Example.** Number systems and basic algebraic structures

**The natural numbers** ($\mathbb{N}$) are a **semiring** (*półpierścień*) with addition and multiplication, but without inverse elements (*elementy odwrotne*) with respect to addition and multiplication.

**The integers** ($\mathbb{Z}$) are a **commutative ring with identity** (*pierścień przemienny z jedynką*), because they contain inverse elements with respect to addition, but they do not have multiplicative inverses for all elements.

**The rational numbers** ($\mathbb{Q}$) form a **field** (*ciało*), because both addition and multiplication have their inverse elements, except for 0 in the case of multiplication.

We can also consider arbitrary non-standard interpretations (*niestandardowe interpretacje*). For example:

**Interpretation 1**

$I = (D, R, P)$

- $D = \{a, b, c\}$
- $R = \{(a, a), (b, b), (a, c), (c, a)\}$
- $P = \{a\}$

Formula: $\forall x\, (R(x, x))$ is false, because e.g. $(c, c)$ does not belong to $R$.

**Interpretation 2**

$I = (D, R, P)$

- $D = \{a, b\}$
- $R = \{(a, a), (b, b), (a, b), (b, a)\}$
- $P = \{a\}$

Formula: $\forall x\, (R(x, x))$ is true, because $(a, a)$ and $(b, b)$ are in the relation.

**Interpretation 3**

$I = (D, R, P)$

- $D = \{a, b, c\}$
- $R = \{(a, b), (b, c), (c, a)\}$
- $P = \{a, b\}$

**Exercise.** In which of the interpretations above are the following formulas satisfied (*spełnione*)?

$$
\begin{array}{l}
\forall x\, R(x, x) \\
\forall x \sim R(x, x) \\
\forall x\, (R(x, x) \vee P(x)) \\
\exists x\, (R(x, x) \wedge P(x))
\end{array}
$$

$$
\begin{array}{l}
\forall x\, \forall y\, (R(x, y) \to R(y, x)) \\
\forall x\, \exists y\, (R(x, y) \to R(y, x)) \\
\forall x\, \forall y\, (R(x, y) \to \sim R(y, x)) \\
\exists x\, \exists y\, (R(x, y) \to \sim R(y, x)) \\
\forall x\, \exists y\, ((P(x) \wedge R(x, y)) \to R(y, x))
\end{array}
$$
