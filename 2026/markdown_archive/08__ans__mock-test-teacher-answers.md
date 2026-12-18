# Discrete Mathematics (dr Popieluch): Mock Test with the Teacher's Answers (*Kolokwium próbne, odpowiedzi*)

> Translated from `pdf/Kolokwium próbne ODPOWIEDZI.pdf` (2 pages). Page header: *Vistula | Discrete Mathematics | Mariusz Popieluch*.
> The printed questions are the same as in the mock test; the teacher's answers are handwritten on the sheet in blue ink (the truth table in Question 1 of version 1 is in black). They are transcribed below each question, with his Polish remarks translated.
> Polish terms are given in italics in parentheses, e.g. **tautology** (*tautologia*), so you can match them with the original.

## Mock test (version 1)

**Question 1.** Is the formula

$$
\big(p \to (p \wedge q)\big) \equiv \big((\sim p \vee \sim q) \to \sim q\big)
$$

a **tautology** (*tautologia*)? Justify your answer with a **truth table** (*tabelka prawdziwościowa*). (3 points)

> **Teacher's handwritten answer:** "No, it is not a tautology." (*Nie, nie jest tautologią.*)
>
> His truth table. The columns he circled are the main connectives: the $\to$ on the left, the $\equiv$ (the whole formula) and the $\to$ on the right.
>
> | $p$ | $q$ | $p$ | $\to$ | $p \wedge q$ | $\equiv$ | $\sim p$ | $\vee$ | $\sim q$ | $\to$ | $\sim q$ |
> |---|---|---|---|---|---|---|---|---|---|---|
> | 1 | 1 | 1 | **1** | 1 | **1** | 0 | 0 | 0 | **1** | 0 |
> | 1 | 0 | 1 | **0** | 0 | **0** | 0 | 1 | 1 | **1** | 1 |
> | 0 | 1 | 0 | **1** | 0 | **0** | 1 | 1 | 0 | **0** | 0 |
> | 0 | 0 | 0 | **1** | 0 | **1** | 1 | 1 | 1 | **1** | 1 |
>
> Under the $\equiv$ column, with an arrow: "**satisfiable** (*spełnialna*), not a tautology."

**Question 2.** In part (a) the **domain** (*dziedzina*) is the natural numbers $\mathbb{N}$, and in part (b) the domain is the integers $\mathbb{Z}$. Give the **truth values** (*wartości logiczne*) of the sentences below (i.e. true or false). (4 points)

$$
\text{(a)}\quad \exists n \forall m\, (n = m \vee n < m) \qquad\qquad\qquad \text{(b)}\quad \exists n \forall m\, (n = m \vee n < m)
$$

> **Teacher's handwritten answer:**
>
> **(a)** **true** (*prawda*), with the witness $n = 0$.
>
> **(b)** **false** (*fałsz*).

**Question 3.** Determine the properties of the relation $\leq$ defined on the integers.

**(i)** Answer yes/no: (a) **reflexive** (*zwrotna*) (b) **irreflexive** (*przeciwzwrotna*) (c) **symmetric** (*symetryczna*) (d) **transitive** (*przechodnia*)

**(ii)** Give the **matrix representation** (*reprezentacja macierzowa*), i.e. the **binary matrix** (*macierz binarna*), of the relation $\leq$ on the set $\{0, 1, 2, 3, 4\}$.

> **Teacher's handwritten answer:**
>
> **(i)** (a) reflexive: **yes** (*tak*); (b) irreflexive: **no** (*nie*); (c) symmetric: **no**; (d) transitive: **yes**.
>
> He also added a property in the margin: "e) **antisymmetric** (*antysymetryczna*) (yes)", with an arrow to a circled note: "I forgot to add antisymmetry." (*Zapomniałem dodać antysymetrii.*)
>
> **(ii)** His matrix, with the rows and columns labelled $0, 1, 2, 3, 4$ (the entry in row $i$, column $j$ is $1$ exactly when $i \leq j$):
>
> | | 0 | 1 | 2 | 3 | 4 |
> |---|---|---|---|---|---|
> | **0** | 1 | 1 | 1 | 1 | 1 |
> | **1** | 0 | 1 | 1 | 1 | 1 |
> | **2** | 0 | 0 | 1 | 1 | 1 |
> | **3** | 0 | 0 | 0 | 1 | 1 |
> | **4** | 0 | 0 | 0 | 0 | 1 |

**Question 4.** How many 10-digit numbers are there whose decimal notation contains exactly four zeros? (2 points)

> **Teacher's handwritten answer:** a sketch of 10 blank places for the digits. An arrow marks the first place with "9" (the first digit cannot be $0$, so there are 9 choices), and a brace over the other 9 places is labelled "places for 0" (*miejsca dla 0*). The answer:
>
> $$
> \binom{9}{4} \cdot 9^6
> $$
>
> (choose the 4 places for the zeros among the last 9; each of the remaining 6 places gets one of the 9 non-zero digits).

**Question 5.** Find the **explicit formula** (*wzór jawny*) for the **recurrence** (*rekurencja*): $a_n = 7a_{n-1} - 12a_{n-2}$, $a_0 = 3$, $a_1 = 13$. (2 points)

> **Teacher's handwritten answer:**
>
> $$
> x^2 = 7x - 12 \implies x^2 - 7x + 12 = 0 \implies (x - 4)(x - 3) = 0
> $$
>
> $$
> r_1 = 3, \quad r_2 = 4, \qquad a_n = \alpha\, 3^n + \beta\, 4^n
> $$
>
> $$
> \begin{aligned}
> &(1)\quad a_0 = \alpha\, 3^0 + \beta\, 4^0 = 3 \implies \alpha + \beta = 3 \\
> &(2)\quad a_1 = \alpha\, 3^1 + \beta\, 4^1 = 13 \implies 3\alpha + 4\beta = 13
> \end{aligned}
> $$
>
> $$
> \alpha = 3 - \beta \implies 3(3 - \beta) + 4\beta = 13 \implies 9 - 3\beta + 4\beta = 13 \implies \beta = 4 \implies \alpha = -1
> $$
>
> Boxed:
>
> $$
> a_n = -(3^n) + 4^{n+1} = 4^{n+1} - 3^n
> $$
>
> *Translator's note:* in the handwriting, the "$= 0$" at the end of the factorisation looks like "$= 6$"; it is clearly meant to be $0$.

<div style="break-before: page"></div>

## Mock test (version 2)

**Question 1.** How many **permutations** (*permutacje*) of the letters of the word KOMPUTER are there? Give an algebraic expression, not a numerical result. (3 points)

> **Teacher's handwritten answer:** $8!$

**Question 2.** Give five consecutive terms of the sequence defined by the following **recurrence relation** (*zależność rekurencyjna*). That is, give the values $a_3, a_4, a_5, a_6, a_7$.

$$
a_1 = 0,\quad a_2 = 1,\qquad a_n = 2a_{n-1} + a_{n-2}. \qquad\qquad \text{(4 points)}
$$

> **Teacher's handwritten answer** (each value underlined):
>
> $$
> \begin{aligned}
> a_1 &= 0, \quad a_2 = 1, \\
> a_3 &= 2 \cdot 1 + 0 = 2, \\
> a_4 &= 2 \cdot 2 + 1 = 5, \\
> a_5 &= 2 \cdot 5 + 2 = 12, \\
> a_6 &= 2 \cdot 12 + 5 = 29, \\
> a_7 &= 2 \cdot 29 + 12 = 70.
> \end{aligned}
> $$

**Question 3.** Given the **predicates** (*predykaty*) $S(x)$: $x$ is a student, and $P(x)$: $x$ likes doughnuts, express the following sentences in the language of the **Classical Predicate Calculus** (*Klasyczny Rachunek Predykatów*, KRP). Remember the parentheses! (4 points)

1) Every student likes doughnuts.

2) Some students do not like doughnuts.

> **Teacher's handwritten answer:**
>
> 1) $\forall x\, \big(S(x) \to P(x)\big)$
>
> 2) $\exists x\, \big(S(x) \wedge \neg P(x)\big)$

**Question 4.** Let $R \subseteq A \times A$ be a binary relation defined on the set $A$. Moreover, $R$ is a **Euclidean relation** (*relacja euklidesowa*):

$$
\forall x, y, z \in A\ \big(((x, y) \in R \wedge (x, z) \in R) \to (y, z) \in R\big).
$$

Let $R[x] = \{y \in A : (x, y) \in R\}$ be the **image** (*obraz*) of $x$ under $R$. Prove that the **restriction** (*ograniczenie*) of $R$ to the set $R[x]$ is a **universal relation** (*relacja uniwersalna*). (2 points)

> **Teacher's handwritten answer:** "For an arbitrary $x \in A$, consider $R[x]$ and arbitrary elements $y, z \in R[x]$, and suppose that $(y, z) \notin R$. But this contradicts the Euclidean property (*euklidesowość*) of $R$, because if $y, z \in R[x]$, then $(y, z) \in R$. $\square$"

**Question 5.** If $\{\alpha_1, \alpha_2, \dots, \alpha_n\}$ is a **consistent set** (*spójny zbiór*) of formulas of the Classical Propositional Calculus (KRZ) and $\{\alpha_1, \alpha_2, \dots, \alpha_n, \sim\beta\}$ is an **inconsistent set** (*niespójny zbiór*), then what can we say about the formula $(\alpha_1 \wedge \alpha_2 \wedge \dots \wedge \alpha_n) \longrightarrow \beta$? (2 points)

> **Teacher's handwritten answer:** "If $\{\alpha_1, \alpha_2, \dots, \sim\beta\}$ is an inconsistent set, this means that there is no **valuation** (*wartościowanie*) $v$ for which
>
> $$
> v(\alpha_1) = 1,\ v(\alpha_2) = 1,\ \dots,\ v(\sim\beta) = 1.
> $$
>
> But there is a $v^*$ for which $v^*(\alpha_1) = 1,\ v^*(\alpha_2) = 1,\ \dots,\ v^*(\alpha_n) = 1$.
>
> So for every valuation $v$: if $v(\alpha_1) = 1,\ v(\alpha_2) = 1,\ \dots,\ v(\alpha_n) = 1$, then $v(\sim\beta) = 0$.
>
> So $(\alpha_1 \wedge \alpha_2 \wedge \dots \wedge \alpha_n) \to \beta$ is a **tautology** (*tautologia*)." (the word "tautology" double underlined)
