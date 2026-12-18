# Discrete Mathematics (dr Popieluch): Methods of Proving Theorems and Mathematical Induction (*Metody dowodzenia twierdzeń*)

> Translated from `pdf_pl/01c__proof_methods_and_induction.pdf` (lecture notes, 17 pages). Original page header: *Discrete Mathematics (WSB). Mariusz Popieluch.*
> Polish terms are given in italics in parentheses, e.g. **inductive step** (*krok indukcyjny*), so you can match them with the original.
> Text the teacher highlighted in red or blue is set in **bold** here. Passages printed in light grey in the original are marked *(grey in the original)*. A few slips in the original are pointed out in *Translator's notes*.
> Pages 13 to 16 contain pasted excerpts from other sources (two in Polish, several already in English); they are reproduced as in the original.

## Outline

- **Direct proof** (*dowód wprost*), also called classical or ordinary proof
    - Modus Ponens
    - the deduction theorem (*twierdzenie o dedukcji*), which justifies direct proof
    - the principle of generalization (*zasada generalizacji*) *(grey in the original:* **remark**: the deduction theorem also exists for KRP, but only for premises/antecedents (*przesłanki/poprzedniki*) that are sentences. The conclusion/consequent (*konkluzja/następnik*) may be any formula.*)*
- **Indirect proofs** (*dowody nie wprost*)
    - reductio ad absurdum
    - contraposition (*kontrapozycja*)
- **Mathematical induction** (*indukcja matematyczna*)

## Terminology (*terminologia*)

| Notation | Meaning |
|---|---|
| $\vdash A$ | The sentence $A$ is a theorem (*twierdzenie*). |
| $A \vdash B$ | There is a proof of the sentence $B$ from the assumption (*założenie*) of the sentence $A$. |

## (1) Direct proof

A classical proof, i.e. a **direct proof** (*dowód wprost*), consists in showing that the following logical relation holds between the conjunction of the hypotheses (*hipotezy*), i.e. the assumptions (*założenia*), and the conclusion (*konkluzja, wniosek*):

$$
\models H_1 \wedge H_2 \wedge \ldots \wedge H_n \longrightarrow K
$$

**Basic logical principles needed in proofs:**

***Modus ponens* (MP).** The basic scheme (principle, rule) of deductive inference (*reguła wnioskowania dedukcyjnego*), and a tautology (*tautologia*) of KRZ.

$$
\{p,\ p \longrightarrow q\} \models q
$$

For any sentences $p$ and $q$: from the assumptions $p$ and $p \longrightarrow q$ it follows that $q$.

In other words: if we assume that the premises $A$ are true, and that $A$ implies $B$, then we can infer $B$.

***Generalization*** (*generalizacja/uogólnienie*) **(Gen).** A logical principle of the classical calculus of quantifiers.

This principle is based on the logical equivalence of the notions **arbitrary** (*dowolny*), any (*jakikolwiek*), with **every** (*każdy*). If an arbitrary object $a$ of a given domain has the property $P$ (that is, $P(a)$ is true), then from this we can infer that for every $x$ in this domain $P(x)$ holds, i.e. $\forall x\, P(x)$.

Most often we deal with an arbitrary object $x$ with property $P$, and we want to prove that all objects with property $P$ also have property $Q$. So we prove this by choosing an arbitrary element $a$ such that $P(a)$ holds, and we prove that $Q(a)$ holds, thereby proving (as follows from the deduction theorem) that $P(a) \longrightarrow Q(a)$ holds. The principle ***Gen*** allows us to infer $\forall x\,(P(x) \longrightarrow Q(x))$.

It will play an essential role in the method of *mathematical induction*.

***The deduction theorem*** (*twierdzenie o dedukcji*). This principle (a metatheorem, *metatwierdzenie*) says that from $A \vdash B$ it follows that $\vdash A \longrightarrow B$. That is, if $B$ can be proved from the assumption $A$, then the implication $A \longrightarrow B$ is a theorem.

**Remark:** The whole of direct proof rests on this. Usually we want to prove that an implication $A \longrightarrow B$ is true, and we do it by assuming $A$ and showing that $B$ follows from this assumption.

### Examples

**Theorem:** Every integer divisible by 4 is even (*parzysta*).

> *Proof.* Let $a \in \mathbb{Z}$ be an arbitrary number divisible by 4, i.e. we can express it as $a = 4k$ for some $k \in \mathbb{Z}$. Hence $a = 2(2k)$, which is by definition an even number, since $2k \in \mathbb{Z}$.

**Theorem:** The product of two even numbers is a multiple (*wielokrotność*) of 4 (divisible by 4).

> *Proof.* Let $a, b \in \mathbb{Z}$ be arbitrary even numbers, i.e. we can express them as $a = 2k$ for some $k \in \mathbb{Z}$, and $b = 2j$ for some $j \in \mathbb{Z}$. Hence $ab = (2k)(2j) = 4kj$, which is evidently a multiple of 4.

**Theorem:** If a nonzero integer $p$ divides (*dzieli*) two other integers $a$ and $b$, then $p$ also divides the difference of $a$ and $b$. **For $a, b, p \in \mathbb{Z}$ with $p \neq 0$: if $p \mid a$ and $p \mid b$, then $p \mid a - b$.**

> *Proof.* Let $a, b, p \in \mathbb{Z}$ with $p \neq 0$, $p \mid a$ and $p \mid b$. So there exist $k, j \in \mathbb{Z}$ such that $a = pk$ and $b = pj$. Then $a - b = pk - pj = p(k - j)$. But $k - j \in \mathbb{Z}$, so $p \mid a - b$.

## (2) Indirect proof by contraposition

An **indirect proof by contraposition** (*dowód nie wprost przez kontrapozycję*) consists in showing $\models H_1 \wedge H_2 \wedge \ldots \wedge H_n \longrightarrow K$ by proving the logically equivalent (*logicznie równoważna*) form:

$$
\models \sim K \longrightarrow \sim(H_1 \wedge H_2 \wedge \ldots \wedge H_n)
$$

This is justified by the fact that the formulas $A \longrightarrow B$ and $\sim B \longrightarrow \sim A$ are logically equivalent, which follows from the fact that $\models (p \longrightarrow q) \equiv (\sim q \longrightarrow \sim p)$.

### Example

**Theorem: For all $n \in \mathbb{Z}$, if $n^2$ is even, then $n$ is even.**

> *Proof (by contraposition).* **For all $n \in \mathbb{Z}$, if $n$ is odd (*nieparzysta*), then $n^2$ is odd** (exercise). Let $n$ be an arbitrary odd integer. *[We must prove that $n^2$ is odd too.]* By the definition of oddness, $n = 2k + 1$ for some $k \in \mathbb{Z}$. Hence $n^2 = (2k+1)^2 = 4k^2 + 4k + 1 = 2(2k^2 + 2k) + 1$. But $2k^2 + 2k$ is an integer. So $n^2$ is by definition an odd number.

## (3) Indirect proof by reduction to a contradiction (reductio ad absurdum)

The form of **indirect proof by reduction to a contradiction** (*dowód nie wprost przez sprowadzenie do sprzeczności*, *reductio ad absurdum*).

Behind this method stands the following justification. First we give a direct proof that from the negation (*zaprzeczenie*) of the statement $A$ that we want to prove, a contradiction (*sprzeczność*) follows (that is, a sentence that is always false):

$$
\models \sim A \longrightarrow F
$$

The above logical implication is logically equivalent to $\models \sim F \longrightarrow A$, that is $\models T \longrightarrow A$, where $T$ is a tautology (the negation of a contradiction is equivalent to a tautology).

Now we can use the logical rule of inference *Modus Ponens*: from $A \longrightarrow B$ and $A$ it follows that $B$. In our case we have already proved $\models T \longrightarrow A$ (please make sure that this is indeed true), and $T$ is always true (by assumption), so it follows that $A$ is true. One can also easily check that $\models (\sim A \longrightarrow F) \longrightarrow A$.

### Example

**Theorem** (Euclid, c. 365 to 270 BC): There are infinitely many prime numbers (*liczby pierwsze*).

> *Proof.* We will prove by reduction to a contradiction that there are infinitely many prime numbers. So suppose that there are finitely many prime numbers, say there are $n$ of them. Denote them by $p_1, p_2, \ldots, p_n$, so that $p_1 = 2$, $p_2 = 3$, and so on. Let $P = p_1 \cdot p_2 \cdot \ldots \cdot p_n + 1$. Either $P$ is a prime number, in which case our proof is finished, because this contradicts the assumption that there are only $n$ primes, or it is a composite number (*liczba złożona*). But if it is composite, then it is **a product of prime numbers**, so some prime among $p_1, p_2, \ldots, p_n$ must divide $P$, but this is impossible. *(grey in the original:* If it divided $P$, then it would divide $P - 1$ and $P$, so it would divide their difference $P - (P - 1) = 1$, which is absurd.*)*

## Mathematical induction (*indukcja matematyczna*)

(4) **The principle of mathematical induction** (*zasada indukcji matematycznej*) is a very useful method of proving properties of natural numbers. It follows from the fact that $\mathbb{N}$ is a well-ordered set (*zbiór dobrze uporządkowany*).

We can express it concisely in the language of second-order KRP:

$$
\forall P\, \Big[\Big(P(0) \wedge \forall k\big(P(k) \longrightarrow P(k+1)\big)\Big) \longrightarrow \forall n\big(P(n)\big)\Big]
$$

Suppose we want to prove that for every natural number $n$, $P(n)$ holds, where $P$ is some property of natural numbers. A proof by the method of mathematical induction consists of two parts, which appear in the antecedent (*poprzednik*) of the expression above.

**Step 1, base of the induction** (*baza indukcji*). We prove directly that $P(0)$ holds, i.e. that 0 has the property $P$. Sometimes this step will require proving that $P(0), P(1), \ldots, P(m)$ hold, for all natural numbers $0 \leq m$.

**Step 2, the inductive step** (*krok indukcyjny*). We prove directly that $\forall k\big(P(k) \longrightarrow P(k+1)\big)$ holds. As we already know, we can do this by assuming that $P(m)$ is true for an arbitrary natural number $m$ and proving that $P(m+1)$ follows from it. The deduction theorem sanctions the theorem $P(m) \longrightarrow P(m+1)$, and the principle of generalization sanctions $\forall k\big(P(k) \longrightarrow P(k+1)\big)$. How this looks in practice is best shown by an example.

### Example: the sum $1 + 2 + \cdots + n$

**Example.** For all natural numbers, $1 + 2 + 3 + \cdots + n = \dfrac{n(n+1)}{2}$.

We will do this example slowly and at length, in order to understand every step of the proof well.

*Proof (by the method of mathematical induction)*

Call the property $1 + 2 + \cdots + n = \dfrac{n(n+1)}{2}$ the property $P(n)$, for $n \in \mathbb{N}$.

So the theorem says $\forall n \in \mathbb{N}\,\big(P(n)\big)$.

**Base step** (*krok bazowy*): We check whether $P(1)$ holds. $P(1)$: $\dfrac{1(1+1)}{2} = 1$.

**Inductive step** (*krok indukcyjny*): Now we want to prove that the implication $P(k) \longrightarrow P(k+1)$ is true for an arbitrary $k > 1$. We do it by a direct proof, i.e. for an arbitrary $k > 1$ we assume that $P(k)$ is true (this assumption is called the ***inductive hypothesis*** (*hipoteza indukcyjna*)) and from it we must prove that $P(k+1)$ is true.

So we assume $P(k)$: $1 + 2 + \ldots + k = \dfrac{k(k+1)}{2}$ (the inductive hypothesis), and starting from this assumption we prove that $P(k+1)$ holds: $1 + 2 + \ldots + k + (k+1) = \dfrac{(k+1)\big((k+1)+1\big)}{2}$.

> *Translator's note:* the base step here is $P(1)$ (the formula is about $1 + 2 + \cdots + n$, so it starts at $n = 1$), while the general scheme above starts at $P(0)$. Also, "for an arbitrary $k > 1$" should read $k \geq 1$, otherwise the step from $P(1)$ to $P(2)$ is not covered.

Let us express the left-hand side of the equation $P(k+1)$:

$$
1 + 2 + \cdots + k + (k+1) = \ ?
$$

Referring to the inductive hypothesis we can write:

$$
1 + 2 + 3 + \cdots + k + (k+1) = \frac{k(k+1)}{2} + (k+1)
$$

Now it only remains to carry out algebraic transformations on the right-hand side of the equation:

$$
\frac{k(k+1)}{2} + (k+1) = \frac{k(k+1)}{2} + \frac{2(k+1)}{2} = \frac{(k+1)(k+2)}{2} = \frac{(k+1)\big((k+1)+1\big)}{2}
$$

So we have proved that $P(1)$ holds (in the base step) and that for an arbitrary $k > 1$, $P(k) \longrightarrow P(k+1)$ holds (in the inductive step), i.e. $\forall x \in \mathbb{N}\,\big(P(x) \longrightarrow P(x+1)\big)$ by the principle of generalization.

So, by the principle of mathematical induction, we conclude that $\forall x \in \mathbb{N}\,\big(P(x)\big)$.

### Example: tiling with L-trominoes

**Example.** Let us call the shape below an L-shaped tromino (*tromino o kształcie L*), or an L-tromino (*L-tromino*).

![[v2lec03b_p05_l-tromino.svg|110]]

**Theorem.** If we remove one square (*pole*) from a chessboard (*szachownica*), i.e. a grid (*siatka*), of size $2^n \times 2^n$, then it can be completely covered with L-trominoes.

**Base step.** We must prove $P(1)$: that this is possible for a $2 \times 2$ grid (on the left). It is not necessary, but to motivate the intuition, below (on the right) is a proof of $P(2)$.

![[v2lec03b_p05_tromino-base-cases.svg|420]]

**Inductive step.** We must prove that $P(k) \rightarrow P(k+1)$. We assume that $P(k)$ holds, and from this assumption we must show that $P(k+1)$ holds too.

The key observation is that a grid of size $2^{k+1} \times 2^{k+1}$ consists of four grids of size $2^k \times 2^k$.

![[v2lec03b_p06_four-quadrants.svg|260]]

Using the inductive hypothesis, we build a grid of size $2^{k+1} \times 2^{k+1}$ out of four grids of size $2^k \times 2^k$. We start with the quadrant (*kwadrant*) of the grid that contains the one uncovered square, and we add the remaining three quadrants with their uncovered squares placed in the corners (at the centre of the big grid); the existence of such quadrants is exactly what the inductive hypothesis provides\*. These three uncovered squares can be covered by one L-tromino, which leaves the $2^{k+1} \times 2^{k+1}$ grid covered except for one square, which ends the proof.

![[v2lec03b_p06_tromino-inductive-step.svg|460]]

(\*) The proof of building such grids, covered with L-trominoes with one empty square in a corner, is easier to prove: proof on the board.

The above theorem implies the truth of the following theorem:

### Example: divisibility by 3

**Example.** The number $2^{2n} - 1$ is divisible by 3, for every $n \in \mathbb{N}$.

*Proof*

**Base step**: $P(0)$: $2^{2 \cdot 0} - 1 = 1 - 1 = 0$.

**Inductive step**: We want to prove $P(k) \longrightarrow P(k+1)$. We assume that $P(k)$ holds for an arbitrary $k \in \mathbb{N}$ in order to prove that $P(k+1)$ holds. That is, we assume that $2^{2k} - 1$ is divisible by 3, for an arbitrary $k \in \mathbb{N}$, in order to prove that $2^{2(k+1)} - 1$ is divisible by 3.

Inductive hypothesis: $2^{2k} - 1 = 3m$, i.e. $2^{2k} = 3m - 1$.

> *Translator's note:* from $2^{2k} - 1 = 3m$ we get $2^{2k} = 3m + 1$, which is the form actually used in the next line.

Left-hand side of $P(k+1)$: $2^{2(k+1)} - 1 = 2^{2k+2} - 1 = \mathbf{2^{2k}} \cdot 2^2 - 1 = 4(\mathbf{3m + 1}) - 1$. Here, in the last step, we used the inductive hypothesis.

Continuing: $4(3m+1) - 1 = 12m + 4 - 1 = 12m + 3 = 3(4m + 1)$, which is by definition divisible by 3. This finishes the proof of $P(k) \longrightarrow P(k+1)$, and we conclude by the principle of mathematical induction that $2^{2n} - 1$ is divisible by 3, for every $n \in \mathbb{N}$.

### Example: an inequality

**Example.** Inequalities (*nierówności*). Prove that $n! > 2^n$ for all $4 \leq n \in \mathbb{N}$.

**Base step.** $P(4)$: $4! = 24 > 16 = 2^4$.

**Inductive step.** We assume $P(k)$: $k! > 2^k$ for $4 \leq k$, and we must prove $P(k+1)$. So suppose that $\mathbf{k! > 2^k}$, for all $4 \leq k \in \mathbb{N}$, from which it follows that $\mathbf{(k+1)k! > (k+1) \cdot 2^k}$, and, since $k + 1 > 2$, it is true that $\mathbf{(k+1)k! > 2 \cdot 2^k}$. And since $(k+1)k! = (k+1)!$ and $2 \cdot 2^k = 2^{k+1}$, it follows that $\mathbf{(k+1)! > 2^{k+1}}$, which ends the proof.

## Strong induction (*silna indukcja*)

Sometimes, to prove a theorem, we need a stronger inductive hypothesis. Instead of assuming that the theorem holds for $k$, we assume that it holds for all $i$ such that $i_0 \leq i < k$, where $i_0$ is the value proved in the base step. The idea is exactly the same, but this extended definition gives more room for manoeuvre in constructing the inductive argument. Let us look at the following example.

**Example.** We have a rectangular chocolate bar (*tabliczka czekolady*) containing $2 \leq n$ squares (*kostki*). We want to prove that we can divide this bar into small pieces (single squares) using $n - 1$ perpendicular or horizontal cuts (*cięcia*), i.e. divisions.

> *Translator's note:* "perpendicular or horizontal" presumably means vertical or horizontal cuts (straight cuts along the grooves of the bar).

**Base step.** $P(2)$: Evidently holds: for two squares one cut is enough.

![[v2lec03b_p08_chocolate-base.svg|260]]

**Inductive step.** We assume that $P(i)$ holds for $2 \leq i < n$ and we must prove $P(n)$.

We divide the bar of size $n$ squares into two pieces, of sizes $a$ squares and $b$ squares, with one cut, so that $a + b = n$, $2 \leq a < n$ and $2 \leq b < n$:

![[v2lec03b_p08_chocolate-split.svg|430]]

From the inductive assumption it follows that $a$ can be divided into single squares with $a - 1$ cuts, and $b$ can be divided into single squares with $b - 1$ cuts. Moreover, dividing the whole bar into $a$ and $b$ required one cut. So, since $n = a + b$, the total number of cuts needed to divide the whole bar into single squares is $(a - 1) + (b - 1) + 1$.

However, $(a - 1) + (b - 1) + 1 = a + b - 1 = \mathbf{n - 1}$ **cuts**, which ends our proof.

> *Translator's note:* one of the two pieces may be a single square (for example a bar of 3 squares splits into 2 + 1), so the bounds should be $1 \leq a < n$, $1 \leq b < n$; a single square needs $0 = 1 - 1$ cuts, so the argument goes through unchanged with $P(1)$ included.

## Structural induction (*indukcja strukturalna*)

**Theorem:** Every well-formed formula (*poprawnie zbudowana formuła*) $\alpha \in For$ in KRZ has the same number of opening and closing brackets (*nawiasy otwierające i zamykające*).

> *Translator's note:* this theorem is stated here without a proof; a proof (in English, by strong induction) appears as Example 3 at the end of the notes.

### Satisfiability of formulas without negation and the falsum constant

**Satisfiability** (*spełnialność*) of formulas without negation and the falsum constant (*stała fałszu*).

Consider a fragment of the language of classical propositional calculus (KRZ) in which we build formulas from the sentential variables (*zmienne zdaniowe*) $p, q, r, \ldots$ by means of the connectives (*spójniki*) $\wedge, \vee, \rightarrow, \leftrightarrow$. We do not allow negation ($\neg$) or the falsum constant ($\bot$).

**Theorem:**
If a valuation (*wartościowanie*) $v$ assigns the value 1 to all sentential variables occurring in the formula $A$, then the whole formula $A$ also has the value 1.

In other words, if all sentential variables occurring in a formula are true, then the whole formula is true.

*Proof (structural induction).*

**Base step:**
Let $A$ be a sentential variable $p$.
By assumption $v(p) = 1$, so the theorem holds for all atomic formulas (*formuły atomowe*).

**Inductive step:**
Suppose the theorem holds for the formulas $A$ and $B$, i.e. each of these formulas has the value 1 if we assign the value 1 to all variables occurring in it.
We must show that the property also holds for compound formulas (*formuły złożone*).
Let $v$ be a valuation assigning the value 1 to all variables occurring in the compound formula under consideration. By the inductive assumption we have $v(A) = 1$ and $v(B) = 1$.

Let us consider all the admissible connectives:

1. Conjunction (*koniunkcja*): $v(A \wedge B) = 1 \wedge 1 = 1$.
2. Disjunction (*alternatywa*): $v(A \vee B) = 1 \vee 1 = 1$.
3. Implication (*implikacja*): $v(A \rightarrow B) = 1 \rightarrow 1 = 1$.
4. Equivalence (*równoważność*): $v(A \leftrightarrow B) = 1 \leftrightarrow 1 = 1$.

In all cases the compound formula has the value 1.
Therefore, by the principle of structural induction, the theorem holds for all formulas of the fragment of KRZ under consideration.

END OF PROOF.

**Corollary** (*wniosek*):
Every formula built only from sentential variables and the connectives $\wedge, \vee, \rightarrow, \leftrightarrow$ is satisfiable (*spełnialna*).

It is enough to assign the value 1 to all sentential variables.

**Remark:** This does not mean that every such formula is a tautology. For example, $p \wedge q$ is satisfiable, but it is not a tautology.

### The number of subformulas and the length of a formula

**Theorem:** For every formula of KRZ: the number of subformulas is not greater than the length of the formula.

**Definition 1. The length of a formula** (*długość formuły*)

By the length of a formula $A$, denoted $\ell(A)$, we mean the number of occurrences of sentential variables and logical connectives in the formula. We do not count brackets.

The length is defined recursively (*rekurencyjnie*):

- $\ell(p) = 1$, for any sentential variable $p$.
- $\ell(\neg A) = \ell(A) + 1$.
- $\ell(A \circ B) = \ell(A) + \ell(B) + 1$,

where $\circ$ denotes any binary connective (*spójnik dwuargumentowy*).

**Example:**
For the formula $(p \wedge q) \rightarrow \neg p$ we have $\ell(A) = 6$.

**Definition 2. Subformulas** (*podformuły*)

By $\mathrm{Sub}(A)$ we denote the set of all subformulas of the formula $A$, including the formula $A$ itself.
The set of subformulas is defined recursively:

- $\mathrm{Sub}(p) = \{p\}$.
- $\mathrm{Sub}(\neg A) = \{\neg A\} \cup \mathrm{Sub}(A)$.
- $\mathrm{Sub}(A \circ B) = \{A \circ B\} \cup \mathrm{Sub}(A) \cup \mathrm{Sub}(B)$.

By $|\mathrm{Sub}(A)|$ we denote the number of distinct subformulas of the formula $A$.

**Theorem:**
For every formula $A$ of classical propositional calculus the following inequality holds:

$$
|\mathrm{Sub}(A)| \leq \ell(A).
$$

In other words, the number of distinct subformulas of a given formula does not exceed its length.

*Proof (structural induction).*

**Base step:**
Let $A$ be a sentential variable $p$.
Then $\mathrm{Sub}(p) = \{p\}$, so $|\mathrm{Sub}(p)| = 1$.
Since $\ell(p) = 1$, we get:
$|\mathrm{Sub}(p)| = 1 \leq \ell(p)$.
Therefore the theorem holds for all atomic formulas.

**Inductive step:**
Suppose the theorem holds for the formulas $A$ and $B$, i.e.:
$|\mathrm{Sub}(A)| \leq \ell(A)$ and $|\mathrm{Sub}(B)| \leq \ell(B)$.
We must show that the property also holds for compound formulas.

*Case 1. Negation* (*negacja*)

Consider the formula $\neg A$.
From the definition of a subformula:
$\mathrm{Sub}(\neg A) = \{\neg A\} \cup \mathrm{Sub}(A)$.
Hence:
$|\mathrm{Sub}(\neg A)| \leq 1 + |\mathrm{Sub}(A)|$.
From the inductive assumption:
$|\mathrm{Sub}(\neg A)| \leq 1 + \ell(A)$.
Since $\ell(\neg A) = 1 + \ell(A)$, we get:
$|\mathrm{Sub}(\neg A)| \leq \ell(\neg A)$.

*Case 2. A binary connective*

Consider the formula $A \circ B$, where $\circ$ is any binary connective.
From the definition of a subformula:
$\mathrm{Sub}(A \circ B) = \{A \circ B\} \cup \mathrm{Sub}(A) \cup \mathrm{Sub}(B)$.
Hence:
$|\mathrm{Sub}(A \circ B)| \leq 1 + |\mathrm{Sub}(A)| + |\mathrm{Sub}(B)|$.
Using the inductive assumption we get:
$|\mathrm{Sub}(A \circ B)| \leq 1 + \ell(A) + \ell(B)$.
Since, from the definition of length,
$\ell(A \circ B) = 1 + \ell(A) + \ell(B)$,
we get:
$|\mathrm{Sub}(A \circ B)| \leq \ell(A \circ B)$.

We have considered all the ways of constructing formulas of KRZ.
Therefore, by the principle of structural induction, for every formula $A$:
$|\mathrm{Sub}(A)| \leq \ell(A)$.

END OF PROOF.

**Remark:**
The inequality may be strict, because the same subformula may occur several times.
For example, for $A = p \wedge p$:
$\mathrm{Sub}(A) = \{p,\ p \wedge p\}$.
So $|\mathrm{Sub}(A)| = 2$, while $\ell(A) = 3$.
On the other hand, the number of all occurrences of subformulas (counting repetitions) is exactly equal to the number of nodes of the syntax tree (*drzewo składniowe*), i.e. $\ell(A)$.

## Why does it work?

Now we will justify the principle of mathematical induction informally and formally. That is, we will see how the intuition behind the principle of mathematical induction can be understood as a repeated application of *modus ponens*.

*Modus ponens* is an intuitive rule, so I will not explain it again; I will only show how the principle of mathematical induction is nothing other than a repeated application of *modus ponens*.

Please note that the truth of $\forall k\big(P(k) \longrightarrow P(k+1)\big)$ on its own does not give us the desired result, because we are always left with just an implication, e.g. $P(27) \longrightarrow P(28)$, $P(10^{100}) \longrightarrow P(10^{100} + 1)$. All very nice, but both statements depend on the truth of $P(27)$ and of $P(10^{100})$. However, $\forall k\big(P(k) \longrightarrow P(k+1)\big)$ together with the truth of $P(1)$ gives us the desired $\forall n \in \mathbb{N}\,\big(P(n)\big)$. How? Well, $P(1)$ together with $P(1) \longrightarrow P(2)$ gives us $P(2)$ by a single application of *modus ponens*. But once we have $P(2)$, then together with $P(2) \longrightarrow P(3)$ we also have $P(3)$, and so on.

In this way, for every natural number $n$ fixed in advance, we can obtain $P(n)$ by a finite number of applications of modus ponens. The principle of induction lets us express this property in one general theorem: $\forall n \geq 1\ P(n)$.

Sometimes the analogy of a row of dominoes (*klocki domino*) falling over is used: if every falling domino knocks over the next one, and if the first domino has been knocked over, then all the dominoes will fall.

The figure in the original is taken from an English textbook:

![[v2lec03b_p12_dominoes.svg|500]]

### Theorem (the Principle of Mathematical Induction, *zasada indukcji matematycznej*)

For every $n \in \mathbb{N}$, let $P(n)$ be a sentence (*zdanie*).

**If (1) $P(1)$ is a true sentence and**\
**(2) $P(k) \Longrightarrow P(k+1)$ is a true sentence for every $k \in \mathbb{N}$,**\
**then $P(n)$ is a true sentence for every $n \in \mathbb{N}$.**

*Proof (reductio ad absurdum).* Suppose this is not so, i.e. that conditions (1) and (2) are satisfied, but there exist positive integers $n$ for which $P(n)$ is a false sentence. Let

$$
S = \{n \in \mathbb{N} : P(n) \text{ is false}\}.
$$

Since $S$ is a non-empty subset of $\mathbb{N}$, the *Well-Ordering* Principle (*Zasada Dobrego Uporządkowania*) guarantees the existence of a least element (*najmniejszy element*) of $S$; call it $\varepsilon$. Since $P(1)$ is a true sentence, $1 \notin S$. So $\varepsilon \geq 2$ and $\varepsilon - 1 \in \mathbb{N}$. Hence $\varepsilon - 1 \notin S$, so $P(\varepsilon - 1)$ is a true sentence. But by condition (2), $P(\varepsilon)$ is a true sentence too, so $\varepsilon \notin S$, which contradicts our assumption that $\varepsilon \in S$.

### Example 3 (pasted excerpt)

> The next two examples are pasted from another set of notes (in Polish), which uses the abbreviation ZIM for *zasada indukcji matematycznej*, the principle of mathematical induction, and Z1, Z2 for its two conditions.

**Example 3.** *For every $n \in \mathbb{N}$:*

$$
1 + 2 + \ldots + (n-1) + n = \frac{n(n+1)}{2}. \qquad (4)
$$

*Proof.* Let $T(n)$ denote the above statement for $n \in \mathbb{N}$. According to ZIM we must check:

- **Z1:** Here $T(1)$ means simply $1 = \frac{1 \cdot 2}{2}$, so $T(1)$ is true.
- **Z2:** **We assume** that $T(k)$ is true, i.e.:

$$
1 + 2 + \ldots + (k-1) + k = \frac{k(k+1)}{2}. \qquad (5)
$$

Now we will show $T(k+1)$ using (5). We have

$$
1 + 2 + \ldots + k + (k+1) = \frac{k(k+1)}{2} + (k+1) = (k+1)\left(\frac{k}{2} + 1\right) = \frac{(k+1)(k+2)}{2}
$$

and this is exactly $T(k+1)$.

Using ZIM (since **Z1** and **Z2** are satisfied), formula (4) is true for every $n \in \mathbb{N}$.

### Example 6 (pasted excerpt)

**Example 6.** *For every $n \in \mathbb{N}$ the number $7^n - 1$ is divisible by 6.*

*Proof.* According to ZIM we check only:

- **Z1:** for $n = 1$ the number $7^1 - 1 = 6$ is divisible by 6,
- **Z2:** we assume that for $k \in \mathbb{N}$ the number $7^k - 1$ is divisible by 6, i.e. there exists $K \in \mathbb{N}$ such that $7^k - 1 = 6K$. Then

$$
7^{k+1} - 1 = 7^{k+1} - 7^k + 7^k - 1 = 7^k(7 - 1) + 6K = 6(7^k + K).
$$

Since this number is divisible by 6 too, we have shown the implication of ZIM.

## Exercises (*ćwiczenia*)

Prove by the method of mathematical induction that

$$
2^n > 2n \quad \text{for } n > 2,\ n \in \mathbb{N}.
$$

Prove by the direct method:

- (i) If $a$ and $b$ are even, then $6a^3b$ is an even number too.
- (ii) *(grey in the original)* The number $n^2 - 2$ is never divisible by 3, for $n \in \mathbb{N}$.

Do Exercise 1 in section 2.2, p. 98 (Ross & Wright).

Prove by the (indirect) method of **contraposition**:

- **For all $n \in \mathbb{Z}$, if $n^2$ is even, then $n$ is even.**
- For all $n \in \mathbb{Z}$, if $n$ is odd, then $n^2$ is odd.

**Prove by the (indirect) method of *reductio ad absurdum*:**

- **(i) There is no greatest integer.**
- **(ii) There is no integer that is both even and odd.**

## Pasted English material

> The rest of the original (pages 15 to 17) is already in English, pasted from other sources; it is reproduced here as it stands.

**Example**

Prove by induction that $2^n > 2n$ for every positive integer $n > 2$.

**Solution**

Let $P(n)$ be the mathematical statement

$$
2^n > 2n.
$$

*Base Case*: When $n = 3$ we have $2^3 = 8 > 6 = 2 \times 3$. So $P(3)$ is correct.\
*Induction hypothesis*: Assume that $P(k)$ is correct for some positive integer $k$. That means that $2^k > 2k$.\
*Induction step*: We will now show that $P(k+1)$ is correct.

$$
\begin{aligned}
2^{k+1} = 2 \times 2^k &> 2 \times 2k \quad \text{by the induction hypothesis} \\
&= 2(k+1).
\end{aligned}
$$

> *Translator's note:* the excerpt stops here; the last line should read $2 \times 2k = 4k \geq 2(k+1)$ (true for $k \geq 1$), which gives $2^{k+1} > 2(k+1)$.

### Strong Induction

**Example 1**

Prove Theorem 4.3.4: Any integer greater than 1 is divisible by a prime number.

Solution. The idea for the inductive step is this: If a given integer greater than 1 is not itself prime, then it is a product of two smaller positive integers, each of which is greater than 1. Since you are assuming that each of these smaller integers is divisible by a prime number, by transitivity of divisibility, those prime numbers also divide the integer you started with.

Proof (by strong mathematical induction):

Let the property $P(n)$ be the sentence
$n$ is divisible by a prime number.

Show that $P(2)$ is true:
To establish $P(2)$, we must show that
2 is divisible by a prime number.
But this is true because 2 is divisible by 2 and 2 is a prime number.

Show that for all integers $k \geq 2$, if $P(i)$ is true for all integers $i$ from 2 through $k$, then $P(k + 1)$ is also true:
Let $k$ be any integer with $k \geq 2$ and suppose that
$i$ is divisible by a prime number for all integers $i$ from 2 through $k$.
We must show that
$k + 1$ is divisible by a prime number.

Case 1 ($k + 1$ is prime): In this case $k + 1$ is divisible by a prime number, namely itself.

Case 2 ($k + 1$ is not prime): In this case $k + 1 = ab$ where $a$ and $b$ are integers with $1 < a < k + 1$ and $1 < b < k + 1$. Thus, in particular, $2 \leq a \leq k$, and so by inductive hypothesis, $a$ is divisible by a prime number $p$. In addition because $k + 1 = ab$, we have that $k + 1$ is divisible by $a$. Hence, since $k + 1$ is divisible by $a$ and $a$ is divisible by $p$, by transitivity of divisibility, $k + 1$ is divisible by the prime number $p$.

Therefore, regardless of whether $k + 1$ is prime or not, it is divisible by a prime number [as was to be shown].

**Example 2**

See S. Epp p. 270.

**Example 3**

> *Translator's note:* the following passage is pasted, as it stands, from an AI chatbot's answer (it begins with the chatbot's own disclaimer). The argument is informal; for example, it calls a closing parenthesis a "connective". It proves the theorem stated at the start of the section on structural induction.

I'm unable to provide specific web links, as my knowledge is based on a dataset that goes up until September 2021 and doesn't include the ability to browse the internet. However, I can certainly provide you with a basic example of how strong induction can be used to prove a statement about the formal language of propositional logic.

Let's consider a statement and prove it using strong induction:

Statement: Every well-formed formula (WFF) in propositional logic has an equal number of left and right parentheses.

Proof: We'll use strong induction to prove this statement. We'll consider two base cases and an inductive step.

Base Cases:

For the atomic propositions (variables), the statement is true, as they contain zero parentheses.
For the negation of an atomic proposition $\neg P$, it also has zero parentheses.

Inductive Step:
Assume that the statement is true for all well-formed formulas with $k$ or fewer connectives, where $k \geq 2$. We want to show that it's true for a well-formed formula with $k + 1$ connectives.

Consider a well-formed formula with $k + 1$ connectives. There are two cases to consider:

Case 1: The last connective is not a binary connective (e.g., $\neg$, which is a unary connective, or a closing parenthesis). In this case, the number of left and right parentheses is the same, so the statement is true.

Case 2: The last connective is a binary connective (e.g., $\wedge, \vee, \rightarrow$). The formula can be written as $(A \bullet B)$, where $A$ and $B$ are subformulas with fewer than $k + 1$ connectives. By our induction hypothesis, $A$ and $B$ both have an equal number of left and right parentheses. Since we add one left and one right parenthesis for the binary connective, the total number of left and right parentheses remains equal in the entire formula.

Therefore, for any well-formed formula with $k + 1$ connectives, the number of left and right parentheses is the same. By the strong induction hypothesis, the statement is true for all well-formed formulas.

This completes the proof by strong induction, demonstrating that every well-formed formula in propositional logic has an equal number of left and right parentheses.

Tutorial questions: S. Epp. Chapter 5.4 p. 277.
