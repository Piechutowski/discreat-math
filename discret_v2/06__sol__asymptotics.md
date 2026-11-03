# Discrete Mathematics (dr Popieluch): Solutions 6, Asymptotics

> Worked solutions written by Claude, not by the teacher. Check them against your class notes.
>
> Solutions to [[06__ex__asymptotics]] (chapter 6 of `pdf/Matematyka Dyskretna (ĆWICZENIA KOMPLET) 2026.pdf`).

## Definitions and the limit method

For functions $f, g : \mathbb{N} \to \mathbb{R}_{\geq 0}$:

| class | definition |
|---|---|
| $f \in O(g)$ | $\exists c > 0\ \exists n_0\ \forall n \geq n_0:\ f(n) \leq c\, g(n)$ |
| $f \in \Omega(g)$ | $\exists c > 0\ \exists n_0\ \forall n \geq n_0:\ f(n) \geq c\, g(n)$ |
| $f \in \Theta(g)$ | $f \in O(g)$ and $f \in \Omega(g)$ |
| $f \in o(g)$ | $\forall c > 0\ \exists n_0\ \forall n \geq n_0:\ f(n) \leq c\, g(n)$ |
| $f \in \omega(g)$ | $\forall c > 0\ \exists n_0\ \forall n \geq n_0:\ f(n) \geq c\, g(n)$ |

**The limit method.** If $g(n) > 0$ for large $n$ and $L = \lim_{n \to \infty} \dfrac{f(n)}{g(n)}$ exists (finite or $+\infty$), then

| value of $L$ | conclusion |
|---|---|
| $L = 0$ | $f \in o(g)$, hence $f \in O(g)$, and $f \notin \Omega(g)$ |
| $0 < L < \infty$ | $f \in \Theta(g)$ (so $f \in O(g)$ and $f \in \Omega(g)$), and $f \notin o(g)$, $f \notin \omega(g)$ |
| $L = \infty$ | $f \in \omega(g)$, hence $f \in \Omega(g)$, and $f \notin O(g)$ |

**Logarithms.** $\log_b n = \dfrac{\ln n}{\ln b}$, so the base only changes a constant factor and never affects membership in these classes. We use $\ln$ in the computations.

**A remark on the domain.** Some of the listed functions are negative for small $n$ (e.g. $5n^2 - 10n + 3$ at $n = 1, 2$, or $3^n + n^8 - 17$ at $n = 1$), so strictly they are not in $\mathbb{R}_{\geq 0}^{\mathbb{N}}$. This does not matter: all the definitions only look at $n \geq n_0$, and these functions are positive from some point on.

## Exercise 1

$$
S(n) = 1 + 2 + \dots + n = \frac{n(n+1)}{2}.
$$

**From the definition.** For $n \geq 1$ we have $n \leq n + 1 \leq 2n$, so

$$
\frac{1}{2} n^2 \;\leq\; \frac{n(n+1)}{2} \;\leq\; n^2 .
$$

So $S(n) \in \Omega(n^2)$ with $c = \tfrac12$ and $S(n) \in O(n^2)$ with $c = 1$ (both with $n_0 = 1$), hence $S(n) \in \Theta(n^2)$.

**By limits.**
$$
\lim_{n\to\infty} \frac{n(n+1)/2}{n^2} = \lim_{n\to\infty} \frac{1}{2}\Big(1 + \frac1n\Big) = \frac12 \in (0, \infty),
$$
so $S(n) \in \Theta(n^2)$. $\blacksquare$

## Classification task

We compute $\lim f(n)/n$ and $\lim f(n)/n^2$ for every function and read off the classes.

| $f(n)$ | $\lim \dfrac{f(n)}{n}$ | $\lim \dfrac{f(n)}{n^2}$ | $O(n)$ | $o(n)$ | $\Theta(n)$ | $\Omega(n^2)$ | $\omega(n^2)$ |
|---|---|---|---|---|---|---|---|
| $3^n + n^8 - 17$ | $\infty$ | $\infty$ | no | no | no | yes | yes |
| $2n^3 + n + 1$ | $\infty$ | $\infty$ | no | no | no | yes | yes |
| $5n^2 - 10n + 3$ | $\infty$ | $5$ | no | no | no | yes | no |
| $2\log^2(n)$ | $0$ | $0$ | yes | yes | no | no | no |
| $n^2 + n\log(n)$ | $\infty$ | $1$ | no | no | no | yes | no |
| $3n - 2$ | $3$ | $0$ | yes | no | yes | no | no |
| $2^n + 1$ | $\infty$ | $\infty$ | no | no | no | yes | yes |
| $n!$ | $\infty$ | $\infty$ | no | no | no | yes | yes |
| $n\sqrt{n}$ | $\infty$ | $0$ | no | no | no | no | no |
| $n^2\log^3(n)$ | $\infty$ | $\infty$ | no | no | no | yes | yes |
| $2024$ | $0$ | $0$ | yes | yes | no | no | no |

This agrees with the teacher's lists on the sheet. Note that $n\sqrt{n} = n^{3/2}$ belongs to **none** of the five classes: it grows faster than $n$ but slower than $n^2$, which is why it does not appear in any of the teacher's lists.

Justification of the less obvious limits:

- $\dfrac{2^n}{n^2} \to \infty$ and $\dfrac{3^n}{n^2} \to \infty$: apply L'Hôpital's rule twice, e.g. $\lim \dfrac{2^x}{x^2} = \lim \dfrac{2^x \ln 2}{2x} = \lim \dfrac{2^x (\ln 2)^2}{2} = \infty$.
- $\dfrac{(\ln n)^2}{n} \to 0$: see Exercise 4.
- $\dfrac{n \ln n}{n^2} = \dfrac{\ln n}{n} \to 0$ (L'Hôpital: $\dfrac{1/x}{1} \to 0$).
- $\dfrac{n!}{n^2} \to \infty$: for $n \geq 4$, $n! \geq n(n-1)(n-2) $, and $\dfrac{n(n-1)(n-2)}{n^2} \to \infty$.

## Exercise 2: $3n - 2 \in O(n)$

**(i) From the definition.** For all $n \geq 1$: $3n - 2 \leq 3n$. So $c = 3$, $n_0 = 1$ works.

**(ii) By limits.** $\displaystyle \lim_{n\to\infty} \frac{3n - 2}{n} = \lim_{n\to\infty}\Big(3 - \frac2n\Big) = 3 < \infty$, so $3n - 2 \in O(n)$. $\blacksquare$

## Exercise 3: $2024 \in o(n)$

$$
\lim_{n\to\infty} \frac{2024}{n} = 0,
$$

so $2024 \in o(n)$. Since $o(n) \subseteq O(n)$ (if $f(n) \leq c\,n$ eventually for **every** $c > 0$, then in particular for $c = 1$), also $2024 \in O(n)$. $\blacksquare$

## Exercise 4: $2\log^2(n) \in o(n)$

Write $\log n = \dfrac{\ln n}{\ln b}$ for the base $b$ used. Then, using L'Hôpital's rule twice (for the real variable $x$, both numerator and denominator tend to $\infty$),

$$
\lim_{x\to\infty} \frac{2(\ln x)^2}{(\ln b)^2\, x}
= \frac{2}{(\ln b)^2} \lim_{x\to\infty} \frac{2\ln x \cdot \frac1x}{1}
= \frac{4}{(\ln b)^2} \lim_{x\to\infty} \frac{\ln x}{x}
= \frac{4}{(\ln b)^2} \lim_{x\to\infty} \frac{1/x}{1} = 0 .
$$

So $2\log^2(n) \in o(n)$, and therefore (as in Exercise 3) $2\log^2(n) \in O(n)$. $\blacksquare$

## Exercise 5: $3n - 2 \in \Omega(n)$, hence $\Theta(n)$

**(i) From the definition.** For $n \geq 1$: $3n - 2 \geq n \iff 2n \geq 2 \iff n \geq 1$. So $c = 1$, $n_0 = 1$ works.

**(ii) By limits.** $\displaystyle \lim \frac{3n - 2}{n} = 3 > 0$, so $3n - 2 \in \Omega(n)$.

**Conclusion.** By Exercise 2, $3n - 2 \in O(n)$; together with $3n - 2 \in \Omega(n)$ this gives $3n - 2 \in \Theta(n)$. Explicitly, $1 \cdot n \leq 3n - 2 \leq 3 \cdot n$ for all $n \geq 1$. $\blacksquare$

## Exercise 6: $5n^2 - 10n + 3 \in \Omega(n^2)$

**(i) From the definition.** We look for $c > 0$ with $5n^2 - 10n + 3 \geq c\, n^2$ for large $n$. Take $c = 1$:

$$
5n^2 - 10n + 3 \geq n^2 \iff 4n^2 - 10n + 3 \geq 0 .
$$

For $n \geq 3$: $4n^2 - 10n + 3 = 2n(2n - 5) + 3 \geq 2n \cdot 1 + 3 > 0$. (At $n = 2$ it fails: $16 - 20 + 3 = -1$.) So $c = 1$, $n_0 = 3$ works.

**(ii) By limits.**
$$
\lim_{n\to\infty} \frac{5n^2 - 10n + 3}{n^2} = \lim_{n\to\infty}\Big(5 - \frac{10}{n} + \frac{3}{n^2}\Big) = 5 > 0,
$$
so $5n^2 - 10n + 3 \in \Omega(n^2)$ (in fact $\Theta(n^2)$). $\blacksquare$

## Exercise 7: $n^2 + n\log(n) \in \Omega(n^2)$

$$
\lim_{n\to\infty} \frac{n^2 + n\log n}{n^2} = \lim_{n\to\infty}\Big(1 + \frac{\log n}{n}\Big) = 1 + 0 = 1 > 0,
$$

using $\frac{\log n}{n} \to 0$ (L'Hôpital: $\frac{\ln x}{x} \to \frac{1/x}{1} \to 0$). Hence $n^2 + n\log n \in \Omega(n^2)$ (in fact $\Theta(n^2)$). $\blacksquare$

## Exercise 8: $2n^3 + n + 1 \in \omega(n^2)$

**(i) From the definition.** Let $c > 0$ be arbitrary. Since $n + 1 > 0$,

$$
2n^3 + n + 1 \geq 2n^3 = 2n \cdot n^2 \geq c\, n^2 \quad\text{whenever}\quad 2n \geq c,
$$

so $n_0 = \lceil c/2 \rceil$ (or $n_0 = 1$ if this is $0$) works. As $c$ was arbitrary, $2n^3 + n + 1 \in \omega(n^2)$.

**(ii) By limits.**
$$
\lim_{n\to\infty} \frac{2n^3 + n + 1}{n^2} = \lim_{n\to\infty}\Big(2n + \frac1n + \frac1{n^2}\Big) = \infty. \qquad \blacksquare
$$

## Exercise 9: $3^n + n^8 - 17 \in \omega(n^2)$

$$
\frac{3^n + n^8 - 17}{n^2} = \frac{3^n}{n^2} + n^6 - \frac{17}{n^2}.
$$

Here $\frac{3^n}{n^2} \geq 0$, $n^6 \to \infty$ and $\frac{17}{n^2} \to 0$, so the whole expression tends to $\infty$. (In fact $\frac{3^n}{n^2} \to \infty$ as well, by L'Hôpital twice.) Hence $3^n + n^8 - 17 \in \omega(n^2)$. $\blacksquare$

## Exercise 10: $n^2\log^3(n) \in \omega(n^2)$

$$
\lim_{n\to\infty} \frac{n^2 \log^3 n}{n^2} = \lim_{n\to\infty} \log^3 n = \infty,
$$

so $n^2\log^3(n) \in \omega(n^2)$. $\blacksquare$

## Exercise 11 (and the unnumbered repeat): $n! \in \omega(2^n)$

Write the quotient as a product of $n$ factors:

$$
\frac{n!}{2^n} = \frac{1}{2}\cdot\frac{2}{2}\cdot\frac{3}{2}\cdots\frac{n}{2} = \prod_{k=1}^{n} \frac{k}{2}.
$$

For $n \geq 2$, the factors with $2 \leq k \leq n - 1$ are all $\geq 1$, so

$$
\frac{n!}{2^n} \geq \frac12 \cdot \frac{n}{2} = \frac{n}{4} \xrightarrow[n\to\infty]{} \infty .
$$

Hence $\displaystyle \lim_{n\to\infty} \frac{n!}{2^n} = \infty$ and $n! \in \omega(2^n)$. $\blacksquare$

(L'Hôpital's rule is not available here because $n!$ is only defined for integers; the product estimate replaces it.)
