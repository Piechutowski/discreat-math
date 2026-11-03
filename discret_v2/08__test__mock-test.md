# Discrete Mathematics (dr Popieluch): Mock Test (2 versions)

> Translated from `pdf/Kolokwium próbne (2 wersje) Vistula 2026-27.pdf`. Page header: *Vistula | Discrete Mathematics | Mariusz Popieluch*.
>
> Worked solutions: [[08__sol__mock-test]].

## Mock test (version 1)

**Question 1.** Is the formula

$$
\big(p \to (p \wedge q)\big) \equiv \big((\sim p \vee \sim q) \to \sim q\big)
$$

a tautology? Justify your answer with a truth table. (3 points)

**Question 2.** In part (a) the domain is the natural numbers $\mathbb{N}$, and in part (b) the domain is the integers $\mathbb{Z}$. Give the truth values of the sentences below (i.e. true or false). (4 points)

$$
\text{(a)}\quad \exists n \forall m\, (n = m \vee n < m) \qquad\qquad\qquad \text{(b)}\quad \exists n \forall m\, (n = m \vee n < m)
$$

**Question 3.** Determine the properties of the relation $\leq$ defined on the integers.

**(i)** Answer yes/no: (a) reflexive (b) irreflexive (c) symmetric (d) transitive

**(ii)** Give the matrix representation (binary matrix) of the relation $\leq$ on the set $\{0, 1, 2, 3, 4\}$.

**Question 4.** How many 10-digit numbers are there whose decimal notation contains exactly four zeros? (2 points)

**Question 5.** Find the explicit formula for the recurrence: $a_n = 7a_{n-1} - 12a_{n-2}$, $a_0 = 3$, $a_1 = 13$. (2 points)

## Mock test (version 2)

**Question 1.** How many permutations of the letters of the word KOMPUTER are there? Give an algebraic expression, not a numerical result. (3 points)

**Question 2.** Give five consecutive terms of the sequence defined by the following recurrence relation. That is, give the values $a_3, a_4, a_5, a_6, a_7$.

$$
a_1 = 0,\quad a_2 = 1,\qquad a_n = 2a_{n-1} + a_{n-2}. \qquad\qquad \text{(4 points)}
$$

**Question 3.** Given the predicates $S(x)$: $x$ is a student, and $P(x)$: $x$ likes doughnuts, express the following sentences in the language of the Classical Predicate Calculus. Remember the parentheses! (4 points)

1) Every student likes doughnuts.

2) Some students do not like doughnuts.

**Question 4.** Let $R \subseteq A \times A$ be a binary relation defined on the set $A$. Moreover, $R$ is a Euclidean relation:

$$
\forall x, y, z \in A\ \big(((x, y) \in R \wedge (x, z) \in R) \to (y, z) \in R\big).
$$

Let $R[x] = \{y \in A : (x, y) \in R\}$ be the image of $x$ under $R$. Prove that the restriction of $R$ to the set $R[x]$ is a universal relation. (2 points)

**Question 5.** If $\{\alpha_1, \alpha_2, \dots, \alpha_n\}$ is a consistent set of formulas of the Classical Propositional Calculus and $\{\alpha_1, \alpha_2, \dots, \alpha_n, \sim\beta\}$ is an inconsistent set, then what can we say about the formula $(\alpha_1 \wedge \alpha_2 \wedge \dots \wedge \alpha_n) \longrightarrow \beta$? (2 points)
