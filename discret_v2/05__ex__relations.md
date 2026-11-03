# Discrete Mathematics (dr Popieluch): Exercises 5, Relations

> Translated from `pdf/Matematyka Dyskretna (ĆWICZENIA KOMPLET) 2026.pdf`, chapter 5 (pages 17 to 20).

> **Notes on this translation.**
> - The exercise numbers are kept exactly as on the sheet, even where they are out of order or repeated (for example, Exercise 13* appears twice, and the section on equivalence relations starts at 4.1).
> - Exercise 2.1 refers to "Exercise 2", which does not appear in this chapter; most likely Exercise 1 is meant.
> - Exercises that the teacher printed entirely in red are marked **(red)**. Phrases printed in red inside an exercise (usually the definition of the relation) are set in bold.
> - Worked solutions: [[05__sol__relations]].

## 5. Relations

- Definition of a binary relation
- Reflexivity, irreflexivity, symmetry, antisymmetry, and transitivity
- Transitive closures, etc.
- Equivalence relations

### Exercise 1

For the following binary relations, defined on the set $A = \{0, 1, 2, 3\}$, write each relation as a set of ordered pairs and determine which of the properties (**reflexivity, irreflexivity, symmetry, antisymmetry, transitivity**) these relations satisfy:

a) $(m, n) \in R$ if $m + n = 3$

b) $(m, n) \in R$ if $m - n$ is an even number.

c) $(m, n) \in R : m + n \in A$

d) $(m, n) \in R : mn = m$

e) $(m, n) \in R : m = \max\{n, 1\}$

### Exercise 2.1

Give the transitive closures of all the relations in Exercise 2.

### Exercise 3

Let $A$ be a nonempty set. Describe all the properties (reflexivity, irreflexivity, ..., etc.) satisfied by the following relations:

a) The empty relation $R = \emptyset$ defined on the set $A$

b) The full relation, i.e. $R = A \times A$

### Exercise 4

(i) Is an antisymmetric relation irreflexive?

(ii) Can a symmetric relation be antisymmetric?

(iii) Is a symmetric and reflexive relation transitive?

(iv) Is a symmetric relation transitive?

### Exercise 13*

Let $A$ be a nonempty set of cardinality $n$. How many possible (i) reflexive (irreflexive), (ii) symmetric, (iii) antisymmetric relations can be defined on $A$? (Hint: for the counting it may help to consider the adjacency matrix representation.)

## 5.1. Equivalence Relations

### Exercise 4.1

A binary relation is defined on the set $\{0,1\}^3$ such that $(a, b) \in R$ if **$a$ and $b$ differ by a symbol in exactly one position**, e.g. $(001, 011) \in R$. What properties does $R$ have? That is, determine whether $R$ is (i) reflexive, (ii) irreflexive, (iii) symmetric, (iv) antisymmetric, (v) transitive, and (vi) whether $R$ is an equivalence relation. If it is an equivalence relation, describe its equivalence classes.

### Exercise 4.2

A binary relation is defined on the set $\{0,1\}^3$ such that $(a, b) \in R$ if **the number of ones in $a$ and in $b$ is equal**, e.g. $(101, 011) \in R$. What properties does $R$ have? That is, determine whether $R$ is (i) reflexive, (ii) irreflexive, (iii) symmetric, (iv) antisymmetric, (v) transitive, and (vi) whether $R$ is an equivalence relation. If it is an equivalence relation, describe its equivalence classes.

### Exercise 4.3

A binary relation is defined on the set $\{0,1\}^4$ such that $(a, b) \in R$ if **the difference between the numbers of ones in $a$ and in $b$ is divisible by 3**, e.g. $(0010, 1111) \in R$, $(0000, 1011) \in R$. What properties does $R$ have? That is, determine (and justify with a simple argument) whether $R$ is (i) reflexive, (ii) irreflexive, (iii) symmetric, (iv) antisymmetric, (v) transitive, and (vi) whether $R$ is an equivalence relation. If it is an equivalence relation, describe its equivalence classes.

### Exercise 4.4

A binary relation is defined on the set $\{0,1\}^4$ such that $(a, b) \in R$ if **the difference between the numbers of ones in $a$ and in $b$ is divisible by 2**, e.g. $(1010, 1111) \in R$, $(0001, 1011) \in R$. What properties does $R$ have? That is, determine (and justify with a simple argument) whether $R$ is (i) reflexive, (ii) irreflexive, (iii) symmetric, (iv) antisymmetric, (v) transitive, and (vi) whether $R$ is an equivalence relation. If it is an equivalence relation, describe its equivalence classes.

### Exercise 5

A relation $R$ on the set of integers is defined as follows: $(n, m) \in R$ if $nm \geq 0$. What properties does $R$ have? That is, determine whether $R$ is (i) reflexive, (ii) irreflexive, (iii) symmetric, (iv) antisymmetric, (v) transitive, and (vi) whether $R$ is an equivalence relation.

### Exercise 6

Is the following relation an equivalence relation (that is, reflexive, symmetric, and transitive)? The relation $\boldsymbol{R(a, b)}$, defined on the set of all people, means that $\boldsymbol{a}$ and $\boldsymbol{b}$ have **a common parent**. Justify your answer.

### Exercise 6.1

Is the following relation an equivalence relation? The relation $\boldsymbol{R(a, b)}$, defined on the set of all people, means that $\boldsymbol{a}$ and $\boldsymbol{b}$ have **the same parents** (they are siblings). If $\boldsymbol{R}$ is an equivalence relation, describe its equivalence classes.

### Exercise 7

Given the relation

$$
E = \{(a,a), (b,b), (c,c), (d,d), (e,e), (a,b), (b,a), (c,d), (d,c), (d,e), (e,d), (c,e), (e,c)\}
$$

on the set $A = \{a, b, c, d, e\}$. Check whether it is an equivalence relation. If it is, give the equivalence classes of $E$.

### Exercise 8

Let $X$ be an arbitrary $n$-element set. A relation $R$ on $\wp(X)$ is defined as follows: for any $A \subseteq X$ and $B \subseteq X$, $(A, B) \in R$ if $|A| = |B|$ (if they have the same number of elements). Determine whether $R$ is an equivalence relation. If it is an equivalence relation, describe the equivalence classes of $R$.

### Exercise 8.1

Let $X$ be the set of all nonempty subsets of the set $\{1, 2, 3\}$:

$$
X = \big\{\{1\}, \{2\}, \{3\}, \{1,2\}, \{1,3\}, \{2,3\}, \{1,2,3\}\big\}
$$

Define a relation $R$ on the set $X$ as follows: $(A, B) \in R$ if, for all $A, B \in X$, $A$ and $B$ have the same smallest element. Check whether $R$ is an equivalence relation. If so, list the equivalence classes of $R$.

### Exercise 12.3

A binary relation $R$ is defined on the set of integers $\mathbb{Z}$ as follows: $(m, n) \in R$ if $5 \mid (m^2 - n^2)$, that is, if 5 divides (without remainder) the difference of $m^2$ and $n^2$. Check that $R$ is an equivalence relation and describe its equivalence classes.

### Exercise 10 (red)

How many equivalence relations are there on the set $\{0, 1, 2, 3\}$? Hint: count the unordered partitions. Why does this solve the problem?

*(The teacher's answer, printed in grey:)* $1111 = 1$, $112 = 6$, $22 = 3$, $31 = 4$, so 15 relations.

### Exercise 11

Given the relation $R \subseteq \mathbb{N}^2 \times \mathbb{N}^2$: $\big((k, l), (m, n)\big) \in R$ if $k + n = l + m$. Check that $R$ is an equivalence relation and describe its equivalence classes.

### Exercise 12

A binary relation $R$ is defined on the set $A = \{-4, -3, -2, -1, 0, 1, 2, 3, 4\}$ as follows: $(m, n) \in R$ if $3 \mid (m - n)$, that is, if 3 divides (without remainder) the difference of $m$ and $n$. Check that $R$ is an equivalence relation and describe its equivalence classes.

### Exercise 12.1 (red)

A binary relation $R$ is defined on the set $A = \{-7, -6, -5, -4, -3, -2, -1, 0, 1, 2, 3, 4, 5, 6, 7\}$ as follows: $(m, n) \in R$ if $5 \mid (m - n)$, that is, if 5 divides (without remainder) the difference of $m$ and $n$. Check that $R$ is an equivalence relation and describe its equivalence classes.

### Exercise 12.2

A binary relation $R$ is defined on the set of integers $\mathbb{Z}$ as follows: $(m, n) \in R$ if $5 \mid (m - n)$, that is, if 5 divides (without remainder) the difference of $m$ and $n$. Check that $R$ is an equivalence relation and describe its equivalence classes.

### Exercise 13*

Let $A$ be a nonempty set of cardinality $n$. How many possible (i) reflexive (irreflexive), (ii) symmetric, (iii) antisymmetric relations can be defined on $A$? (Hint: for the counting it may help to consider the adjacency matrix representation.)

### Exercise 14.1

Let $R$ be a Euclidean binary relation on a set $X$. Show that for any $x \in X$ the relation $R$, considered on the set $R^{+}[x]$, that is, on the image of $x$ under the transitive closure of $R$, is serial.

### Exercise 14.2

Let $R$ be a Euclidean binary relation on a set $X$. Show that for any $x \in X$ the relation $R$, considered on the set $R^{+}[x]$, that is, on the image of $x$ under the transitive closure of $R$, is universal.

### Exercise 14

The **relation induced by a language** $L \subseteq \Sigma^*$ is the relation $R_L \subseteq \Sigma^* \times \Sigma^*$ (where $\Sigma$ is a finite nonempty alphabet of symbols) such that

$$
(\forall u, v \in \Sigma^*)\ \big(u\, R_L\, v \iff ((\forall z \in \Sigma^*)\ (uz \in L \iff vz \in L))\big)
$$

The relation $R_L$ is an equivalence relation. Give the equivalence classes of the relation $R_L$ induced by the language $L$ and determine the index (the number of equivalence classes) of the relation $R_L$.

(a) $L = \{\, 0^m 1 0^k \mid k \geq 1,\ m \geq 1 \,\}$

(b) $L = \{\, 0 1^k 0^m \mid k \geq 1,\ m \geq 1 \,\}$

(c) $L = \{\, 0^k 1^m 0 \mid k \geq 1,\ m \geq 1 \,\}$

(d) $L = \{\, 0, 1, 10, 11, 100, 101, 110, 111, 1000, \dots \,\}$ ($L$ is the set of binary numbers without leading zeros)

(e) $L = \{\, w \in \{0,1\}^* \mid$ the number of symbols $1$ in the word $w$ is even and the number of symbols $0$ in the word $w$ is even $\,\}$

(f) $L = \{\, 0, 1, 01, 10, 010, 101, 0101, 1010, 01010, 10101, \dots \,\}$

(g) $L = \{\, 0^n 2 0 1^m 0 \mid n \geq 0,\ m \geq 0 \,\} \cup \{\, 0^n 2 1 0^m 1 \mid n \geq 0,\ m \geq 0 \,\}$

(h) $L = \{\, a^m b^n \mid 100 \geq m \geq n \geq 1 \,\}$

## Answers to selected exercises

*(This section is the teacher's. The heading "Exercise 9\*" refers to the counting exercise printed above as Exercise 13\*.)*

### Exercise 9*

$$
\text{(i)}\ 2^{n^2 - n} \qquad\qquad \text{(ii)}\ 2^n\, 2^{\frac{n^2 - n}{2}} = 2^{\frac{n^2 + n}{2}} \qquad\qquad \text{(iii)}\ 2^n\, 3^{\binom{n}{2}}
$$

**Justification of reflexivity, irreflexivity, and symmetry** can be illustrated on the adjacency matrix. Namely, we count all square binary matrices with $n$ rows and columns that satisfy the restrictions imposed by the type of relation.

**Justification of the count of antisymmetric relations** needs an explanation. On a set of cardinality $n$ there are $\binom{n}{2}$ possible pairs of antisymmetric elements, i.e. either $(x, y)$ is in the relation, or $(y, x)$ is, or neither pair is. To count this, imagine a ternary sequence (e.g. 012...) of length $\binom{n}{2}$. We interpret it in the natural way: under each unordered pair $\{y, x\}$ we have 0, 1, or 2, where 0 means that there is no relation between these elements, 1 means that the relation goes in one direction, and 2 that it goes in the other. So we must count all such sequences, which gives $3^{\binom{n}{2}}$. Reflexivity is independent of antisymmetry, so it is enough to multiply the result by $2^n$, since that is the number of possible combinations of reflexivity on the $n$ elements.
