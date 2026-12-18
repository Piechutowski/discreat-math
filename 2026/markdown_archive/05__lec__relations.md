# Discrete Mathematics (dr Popieluch): Binary Relations (*Relacje binarne*)

> Translated from `pdf_pl/04__relations.pdf` (lecture notes, 7 pages).
> Polish terms are given in italics in parentheses, e.g. **reflexive** (*zwrotna*), so you can match them with the original and with the lectures.
> Original heading: *WSB Merito, Discrete Mathematics. Lecture: Binary relations in discrete mathematics. Lecturer: dr Mariusz Popieluch.*

> **Note:** in the original, the sections "Other examples" and "Common order relations in mathematics" (up to the end) are printed in grey, which suggests supplementary or draft material.

## Motivation for studying binary relations

Binary relations are a fundamental mathematical tool in discrete mathematics, graph theory, logic and many other fields.

### Examples of applications of binary relations

Binary relations appear in areas as diverse as social networks, databases, relational theory, cryptography and many others.

## Definition of a binary relation

Binary relations as subsets of a Cartesian product.

**Reminder:** ordered $n$-tuples (*n-tki uporządkowane*) $(a_1, a_2, \ldots, a_n)$. What determines a set is only its content, whereas in ordered $n$-tuples the order is crucial (*nomen omen*).

**Example:** For $a \neq b$, $\{a, b\} = \{b, a\}$, but $(a, b) \neq (b, a)$.

### Definition of the Cartesian product

The **Cartesian product** (*iloczyn kartezjański*) $A \times B$ is the set of all ordered pairs $(a, b)$ such that $a \in A$ and $b \in B$. If $B = A$, we write $A^2$.

The Cartesian product can be defined on more than two sets. The Cartesian product $A_1 \times A_2 \times \ldots \times A_n$ is the set of all ordered $n$-tuples $(a_1, a_2, \ldots, a_n)$ such that $a_1 \in A_1, a_2 \in A_2, \ldots, a_n \in A_n$. If $A_1 = A_2 = \ldots = A_n$, we write $A^n$.

### Definition of a binary relation

A **binary relation** (*relacja binarna*) $R$ between sets $A$ and $B$ is any subset of the Cartesian product $A \times B$, i.e. $R \subseteq A \times B$. If $(x, y) \in R$, we say that the element $x$ is **in relation** (*jest w relacji*) $R$ with the element $y$, or that the relation $R$ holds between the elements $x, y$.

An alternative notation for $(x, y) \in R$ is $xRy$.

**Example:** The relation "$x$ is a parent of $y$" on the set of people.

- Let $A$ be the set of people. A relation $R$ on $A^2$ can be defined as "$a$ is a parent of $b$", where $(a, b)$ belongs to $R$ if $a$ is a parent of $b$.

**Definition:** Let $R \subseteq A \times B$.

The *domain* (*dziedzina*), or left domain (*dziedzina lewostronna*), is:

$$
D_L(R) = \{a \in A : \exists_{b \in B}\ aRb\}.
$$

The *image* (*obraz*), or right domain (*dziedzina prawostronna*), is:

$$
D_R(R) = \{b \in B : \exists_{a \in A}\ aRb\}.
$$

**Definition:** A relation defined on a set. If $R \subseteq A \times B$ with $B = A$, that is $A \times B = A^2$, we say that the relation $R$ is **defined on the set** (*określona na zbiorze*) $A$.

**Definition:** Relations with many arguments (*relacje wieloargumentowe*). An **$n$-ary relation** (*relacja n-argumentowa*) is any subset of a Cartesian product of $n$ sets $A_1 \times A_2 \times \ldots \times A_n$.

## Representations of binary relations

### Directed graphs (*grafy skierowane*)

We can represent a binary relation on a set by a **directed graph** (*graf skierowany*). The idea is very simple: if two different elements of the domain, e.g. of $\{a, b, c, d\}$, are related, e.g. $(a, b) \in R$, we represent this by a directed edge (an arrow) from vertex $a$ to vertex $b$.

![[v2lec05_p02_edge-a-to-b.svg|110]]

If some element is related to itself, e.g. $(a, a) \in R$, we represent this by a **loop** (*pętla*) from $a$ to $a$.

![[v2lec05_p02_loop.svg|130]]

**Example:** Let

$$
R = \{(a,a), (a,b), (b,c), (c,d), (d,c), (d,b)\}
$$

be a binary relation on the set $A = \{a, b, c, d\}$. It therefore has the following representation in the form of the directed graph $G = (A, R)$:

![[v2lec05_p02_example-digraph.svg|260]]

### Binary matrices (*macierze binarne*)

The matrix representation (*reprezentacja macierzowa*) of a binary relation on a set is also very intuitive. The only requirement is that the set on which the relation is defined is ordered, which is of course possible for every set, by Zermelo's theorem. In most cases we will deal with finite matrices, i.e. with relations on finite sets. Each matrix entry $a_{i,j}$ is identified with the element $(i, j) \in A \times A$ of the Cartesian product. If $(i, j) \in R$, then $a_{i,j} = 1$; otherwise $a_{i,j} = 0$.

**Example:** Let $R = \{(a,a), (a,b), (b,c), (c,d), (d,c), (d,b)\}$ be a binary relation on the set $A = \{a, b, c, d\}$. The matrix representation of this relation is the matrix $M_R$ (rows and columns in the order $a, b, c, d$):

$$
M_R = \begin{pmatrix}
1 & 1 & 0 & 0 \\
0 & 0 & 1 & 0 \\
0 & 0 & 0 & 1 \\
0 & 1 & 1 & 0
\end{pmatrix}
$$

| | $a$ | $b$ | $c$ | $d$ |
|---|---|---|---|---|
| $a$ | 1 | 1 | 0 | 0 |
| $b$ | 0 | 0 | 1 | 0 |
| $c$ | 0 | 0 | 0 | 1 |
| $d$ | 0 | 1 | 1 | 0 |

## Properties of binary relations defined on a set (*własności relacji binarnych*)

### Reflexivity (*zwrotność*)

A relation $R$ on a set $A$ is ***reflexive*** (*zwrotna*) if for every element $x$ belonging to $A$, $(x, x)$ belongs to $R$:

$$
\forall x \in A\ \big((x, x) \in R\big).
$$

**Example:** The equality relation on the set of real numbers.

- The equality relation on the set of real numbers is reflexive, because every number is equal to itself.
- Similarly the relations "not less than" and "not greater than", i.e. $\geq$ and $\leq$, are reflexive.

**Exercise:** What properties do the graph and matrix representations of reflexive relations have?

**Exercise:** How can the matrix representation be used to count all reflexive relations on an $n$-element set?

### Irreflexivity (*przeciwzwrotność*)

A relation $R$ on a set $A$ is ***irreflexive*** (*przeciwzwrotna*) if for every element $a$ belonging to $A$, $(a, a)$ does not belong to $R$:

$$
\forall a \in A\ \big((a, a) \notin R\big).
$$

**Example:** The inequality relation on the set of natural numbers.

- The inequality relation ($\neq$) on the set of natural numbers is irreflexive, because no number is unequal to itself.
- The relations "less than" and "greater than" on numbers, i.e. $<$ and $>$, because no number is greater or less than itself.

**Exercise:** What properties do the graph and matrix representations of irreflexive relations have?

**Exercise:** How can the matrix representation be used to count all irreflexive relations on an $n$-element set?

**Remark:** Reflexivity and irreflexivity exclude each other when the relations are defined on non-empty sets. That is, a binary relation on a non-empty set cannot be both reflexive and irreflexive. The exception is relations on the empty set: they can be reflexive and irreflexive at the same time, for the following reason. If we rewrite the definition of reflexivity in the logically equivalent form $a \in A \rightarrow (a, a) \in R$, we see that the antecedent is never satisfied, so the implication is automatically true. A similar argument applies to irreflexivity on the empty set. Moreover, a relation may be neither reflexive nor irreflexive. This is much easier to justify, e.g. $A = \{a, b\}$, $R = \{(a, a)\}$.

> **Translator's note:** the original sentence literally reads "that is, every binary relation on a non-empty set is reflexive or (exclusively) irreflexive". As the end of the same remark shows, the intended meaning is that no relation on a non-empty set is both.

### Symmetry (*symetria*)

A relation $R$ on a set $A$ is ***symmetric*** (*symetryczna*) if for every pair $(a, b)$ belonging to $R$, the pair $(b, a)$ also belongs to $R$:

$$
\forall a, b \in A\ \big((a, b) \in R \rightarrow (b, a) \in R\big).
$$

**Example:** The relation "is parallel to" on the set of lines in the plane.

- The parallelism relation on the set of lines in the plane is symmetric, because if line A is parallel to line B, then line B is parallel to line A.

**Example:** The relations of friendship, of being a twin.

**Exercise:** What properties do the graph and matrix representations of symmetric relations have?

**Exercise:** How can the matrix representation be used to count all symmetric relations on an $n$-element set?

### Antisymmetry (*antysymetria*)

A relation $R$ on a set $A$ is ***antisymmetric*** (*antysymetryczna*) if, whenever a pair $(a, b)$ belongs to $R$ and $(b, a)$ belongs to $R$, we have $a = b$. For clarity, here are equivalent formulations:

$$
\forall a, b \in A\ \big((a, b) \in R \land a \neq b \rightarrow (b, a) \notin R\big)
$$

$$
\forall a, b \in A\ \big((a, b) \in R \land (b, a) \in R \rightarrow a = b\big)
$$

**Exercise:** What properties do the graph and matrix representations of antisymmetric relations have?

> **Translator's note:** the original says "irreflexive" in this exercise, apparently a copy-paste slip; in this section it is meant to ask about antisymmetric relations.

**Example:** The relation "is older than" on a set of people.

- The relation "is older than" on a set of people is antisymmetric, because if person A is older than person B and person B is older than person A, then person A and person B must be of the same age.

**Remark:** Symmetry and antisymmetry are not mutually exclusive properties, e.g. on the empty set or on a one-element set. Moreover, a relation may be neither symmetric nor antisymmetric, e.g. $A = \{a, b, c\}$, $R = \{(a, b), (b, a), (a, c)\}$.

### Transitivity (*przechodniość*)

- A relation $R$ on a set $A$ is ***transitive*** (*przechodnia*) if for every pair $(a, b)$ and $(b, c)$ belonging to $R$, the pair $(a, c)$ also belongs to $R$:

$$
\forall a, b, c \in A\ \big((a, b) \in R \land (b, c) \in R \rightarrow (a, c) \in R\big).
$$

**Exercise:** What properties do the graph representations of transitive relations have?

**Example:** The relation "is a part of" on the set of parts of the human body.

- If A is a part of B, and B is a part of C, then A is also a part of C. Hence the relation "is a part of" is transitive.

**Example:** The relation "greater than" on the set of integers (or of real numbers).

### Seriality (*seryjność*)

A relation $R$ on a set $A$ is ***serial*** (*seryjna*) if for every element $a \in A$ there exists $b \in A$ such that $(a, b)$ belongs to $R$. This is analogous to a total function (*funkcja pełna*).

$$
\forall a \in A\ \exists b \in A\ \big((a, b) \in R\big)
$$

> **Translator's note:** the verbal definition in the original adds "and $(b, a)$" after "$(a, b)$ belongs to $R$". This does not match the formula (nor the standard definition), so it has been left out.

**Example:** The next natural number. Every natural number has a next one (an *infinite set*).

$$
(m, n) \in R : n = m + 1
$$

**Example:** The next day of the week. Every day of the week is followed by another (a *cyclic set*).

**Exercise:** Let $A = \{a, b, c, d\}$ and $R = \{(a, b), (b, c), (d, a)\}$. Is $R$ a serial relation?

### Euclidean property (*euklidesowość*)

A relation $R$ on a set $A$ is ***Euclidean*** (*euklidesowa*) if, whenever some element $a \in A$ is related to elements $b, c \in A$, these elements are also related to each other:

$$
\forall a, b, c \in A\ \Big[\big((a, b) \in R \land (a, c) \in R\big) \rightarrow (b, c) \in R\Big].
$$

Note that it would also follow from this that $(c, b) \in R$.

**Example:** Belonging to the same group. $(x, y) \in R$ if student $x$ belongs to the same group as student $y$.

**Example:** The congruence relation (*relacja przystawania*) (mod $n$) is Euclidean.

**Exercise:** Prove that if $R$ is a Euclidean relation, then for every $x$ the relation $R$ restricted to the image $R[x]$ is universal (*uniwersalna*).

## Transitive closure (*domknięcie przechodnie*)

The **transitive closure** (*domknięcie przechodnie*) $R^+$ of a binary relation $R$ on a set $A$ is the smallest transitive relation containing $R$.

In other words, the transitive closure extends the relation $R$ by all pairs $(a, c)$ for which there exists a path going through elements $b_1, b_2, \ldots, b_n$ such that $(a, b_1), (b_1, b_2), \ldots, (b_n, c)$ belong to $R$.

**Example:** The relation "is an ancestor of" on the set of people.

If the relation $R$ on the set of people means "is an ancestor of", then the transitive closure of this relation contains the pairs $(a, c)$ where $a$ is an ancestor of $c$ through some line of kinship. That is, for example, let the relation "is an ancestor of" be defined on the members of Mr Kowalski's family, $k$ for short, and take one of his great-great-great-grandmothers, Bogumiła, $b$; so $(b, k)$ holds. Take also one of Bogumiła's great-great-great-grandfathers, Dobromir, $d$; that is, $(d, b)$ holds. The transitive closure would require including $(d, k)$, because since Dobromir is an ancestor of Bogumiła, and she is an ancestor of Kowalski, it follows that Dobromir is also an ancestor of Kowalski.

Closures for other properties, i.e. reflexivity, symmetry, equivalence, can be defined similarly.

## Equivalence relations (*relacje równoważności*)

- A relation $R$ on a set $A$ is an **equivalence relation** (*relacja równoważności*) if it is reflexive, symmetric and transitive.

**Example:** The relation $R$ on the set $\{1, 2, 3\}$, $R = \{(1,1), (2,2), (3,3), (2,3), (3,2)\}$.

**Example:** On the set of lines in Euclidean space $\mathbb{R}^3$, $a \sim b$ if $a$ and $b$ are parallel.

**Example:** On the set of people, $a \sim b$ if $a$ and $b$ have their birthday on the same day.

**Exercise:** What properties do the graph representations of equivalence relations have?

**Example:** The relation "is congruent modulo" (*jest kongruentna modulo*) on the set of integers: $a \equiv b \pmod{n}$ if $n$ divides (*dzieli*) the difference of $a$ and $b$, i.e. $n \mid a - b$. The notation $a \equiv b \pmod{n}$ is read "$a$ is congruent to $b$ modulo $n$" (*a przystaje do b modulo n*). In other words, $a$ and $b$ differ by a multiple of $n$. For example $5 \equiv 20 \pmod{5}$, $7 \equiv 22 \pmod{5}$, $-1 \equiv 4 \pmod{5}$.

***Proof***

**Reflexivity.** For every $a \in \mathbb{Z}$ and $n \in \mathbb{Z} \setminus \{0\}$ we have $a \equiv a \pmod{n}$, because $n \mid a - a$, since there is a $k \in \mathbb{Z}$ such that $kn = a - a = 0$. Namely, $k = 0$.

**Symmetry.** We give an informal and a formal argument. If we understand $a \equiv b \pmod{n}$ as "$a$ and $b$ differ by a multiple of $n$", then symmetry is evident, because we are talking about the "distance" between $a$ and $b$ in units of $n$. Formally we can justify it as follows. If for arbitrary $a, b \in \mathbb{Z}$ and $n \in \mathbb{Z} \setminus \{0\}$ we have $a \equiv b \pmod{n}$, then $n \mid a - b$, that is, there exists $k \in \mathbb{Z}$ such that $kn = a - b$. Here the following observation is useful: note that if $n$ divides the difference between $a$ and $b$, then it also divides the difference between $b$ and $a$. This follows from the fact that if there exists $k \in \mathbb{Z}$ such that $kn = a - b$, then also $(-k)n = b - a$, multiplying both sides of the equation by $-1$; so there exists $i \in \mathbb{Z}$ such that $in = b - a$, namely $i = -k$. Thus $n \mid b - a$, i.e. $b \equiv a \pmod{n}$.

**Transitivity.** Perhaps the easiest way to see this is to give an informal argument. If we understand $a \equiv b \pmod{n}$ as "$a$ and $b$ differ by a multiple of $n$", and if we have $a \equiv b \pmod{n}$ and $b \equiv c \pmod{n}$, then it follows that "$b$ differs from $a$ and from $c$ by a multiple of $n$" (here we have implicitly already used the symmetry property). So it clearly follows that "$a$ and $c$ differ by a multiple of $n$". As a check, one can analyse all possible cases: $a \leq b \leq c$, $c \leq b \leq a$, $b \leq a \leq c$, $b \leq c \leq a$, $a \leq c \leq b$, $c \leq a \leq b$. It is easy to check that the conclusion holds in all cases.

### Other examples

**Example:** Equivalence relations in graph theory. In graph theory, equivalence relations make it possible to define isomorphic subgraphs.

**Example:** The relation "is equivalent to" on the set of linear equations. In linear algebra, the relation "is equivalent to" makes it possible to group equations that have the same solutions.

## Equivalence classes (*klasy abstrakcji*)

- **Equivalence classes** (*klasy abstrakcji*, literally "abstraction classes") are the division of the set $A$ into groups of elements that are equivalent with respect to a given equivalence relation, i.e. letting $R$ be a relation on the set $A$,

$$
[a] = \{b \in A : b \sim a\}.
$$

**Example:** What are the equivalence classes of the examples above?

**Example:** Congruence mod 5: $a \equiv b \pmod{5}$

$$
\begin{aligned}
[0]_\equiv = [5]_\equiv &= \{n \in \mathbb{Z} : n \equiv 0 \pmod{5}\} = \{\ldots, -10, -5, 0, 5, 10, \ldots\} \\
[1]_\equiv &= \{n \in \mathbb{Z} : n \equiv 1 \pmod{5}\} = \{\ldots, -9, -4, 1, 6, 11, \ldots\} \\
[2]_\equiv &= \{n \in \mathbb{Z} : n \equiv 2 \pmod{5}\} = \{\ldots, -8, -3, 2, 7, 12, \ldots\} \\
[3]_\equiv &= \{n \in \mathbb{Z} : n \equiv 3 \pmod{5}\} = \{\ldots, -7, -2, 3, 8, 13, \ldots\} \\
[4]_\equiv &= \{n \in \mathbb{Z} : n \equiv 4 \pmod{5}\} = \{\ldots, -6, -1, 4, 9, 14, \ldots\}
\end{aligned}
$$

**Definition:** The **quotient set**, or quotient space (*przestrzeń ilorazowa*), is the set of all equivalence classes of a given relation.

**Example:**

$$
\mathbb{Z}_{/\equiv} = \{[0]_\equiv, [1]_\equiv, [2]_\equiv, [3]_\equiv, [4]_\equiv\}
$$

The teacher's sketch of a set $A$ divided into parts $A_1, A_2, A_3, \ldots, A_i, A_j, \ldots$:

![[v2lec05_p06_partition.svg|240]]

> **Theorem.** Let $X$ be a non-empty set, and $\{A_j\}_{j \in J}$ a partition\* of the set $X$. Then there exists an equivalence relation $R_A$ whose equivalence classes are exactly the sets of the partition.

(\*) Other Polish names for a **partition of a set** (*podział zbioru*) are *rozbicie zbioru* and *partycja zbioru*. These are equivalent notions.

*Proof:* Define the relation $R_A$ as follows:

$$
\forall x, y \in X,\quad (x, y) \in R_A \longleftrightarrow \exists j \in J : x \in A_j \land y \in A_j.
$$

To finish the proof it suffices to show that $R_A$ is an equivalence relation (then the sets $A_j$ are its equivalence classes). Note that this should not be hard, because we are talking about an equivalence relation in which elements are related if they are elements of the same part of the partition of the set $A$.

**Example:** $\mathbb{Z} = [0]_\equiv \cup [1]_\equiv \cup [2]_\equiv \cup [3]_\equiv \cup [4]_\equiv$, where $\equiv$ is the congruence relation modulo 5.

**Example:** Similarly $\mathbb{Z} = [0]_\equiv \cup [1]_\equiv$, where $\equiv$ is the congruence relation modulo 2; that is, $[0]_\equiv$ is the set of even numbers and $[1]_\equiv$ is the set of odd numbers.

## Common order relations in mathematics (*relacje porządku*)

### Partial order (*porządek częściowy*)

**Example:** A partial order on the set of natural numbers.

The relation $\leq$ on the set of natural numbers is a **partial order** (*porządek częściowy*), because it satisfies the conditions of reflexivity, antisymmetry and transitivity.

**Example:** The subset relation (*relacja podzbioru*, inclusion).

### Linear order (*porządek liniowy*)

A **linear order** (*porządek liniowy*) is a partial order in which for any two elements $a$ and $b$ of $A$, either $(a, b)$ belongs to $R$ or $(b, a)$ belongs to $R$.

In other words, a linear order defines a relation in which the elements are comparable and can be put in order.

**Example:** A linear order on the set of real numbers.

The relation "less than" ($<$) on the set of real numbers is a linear order, because for any two real numbers $a$ and $b$, either $a < b$, or $b < a$, or $a = b$.

> **Translator's note:** strictly speaking, $<$ is not reflexive, so it is a *strict* linear order; the corresponding (non-strict) linear order in the sense of the definition above is $\leq$.

I hope that the discussion of the concepts and the examples above have helped in understanding transitive closure, partial order and linear order in the context of numbers and sets.
