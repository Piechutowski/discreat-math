# Discrete Mathematics (dr Popieluch): Solutions 7, Graphs

> Worked solutions written by Claude, not by the teacher. Check them against your class notes.

> Solutions to `07__ex__graphs.md` (chapter "7. Grafy" of `pdf/Matematyka Dyskretna (ĆWICZENIA KOMPLET) 2026.pdf`). The numbering follows the exercise sheet, including its repeated numbers.
>
> **Conventions used below.** A *graph* may have loops and multiple edges unless it is called *simple*. A loop adds $2$ to the degree of its vertex. A *walk* may repeat vertices and edges; a *simple path* (Polish *droga prosta*) is a walk with no repeated edge; a *path with distinct vertices* repeats no vertex. Following the textbook these exercises come from (R. J. Wilson, *Introduction to Graph Theory*), a connected graph is **Eulerian** if it has a closed trail through every edge, **semi-Eulerian** if it is not Eulerian but has an (open) trail through every edge, **Hamiltonian** if it has a cycle through every vertex, and **semi-Hamiltonian** if it is not Hamiltonian but has a path through every vertex.

## Exercise 1

The matrix is symmetric, so $G$ is an **undirected multigraph**. Following the teacher's note (an entry is the number of edges between the two vertices), a diagonal entry is the number of loops at that vertex:

| pair | entry | edges |
|---|---|---|
| $v_1 v_1$ | $1$ | one loop at $v_1$ |
| $v_1 v_2$ | $1$ | one edge |
| $v_1 v_3$ | $1$ | one edge |
| $v_1 v_4$ | $3$ | three parallel edges |
| $v_2 v_3$ | $2$ | two parallel edges |
| $v_3 v_3$ | $2$ | two loops at $v_3$ |

![[v2sol07_p22_matrix-multigraph.svg|360]]

Check: $G$ has $1 + 1 + 1 + 3 + 2 + 2 = 10$ edges, and the degrees are $\deg v_1 = 2 + 1 + 1 + 3 = 7$, $\deg v_2 = 1 + 2 = 3$, $\deg v_3 = 1 + 2 + 4 = 7$, $\deg v_4 = 3$, with sum $20 = 2 \cdot 10$, as the handshake lemma requires.

(Some books write $2$ on the diagonal for a single loop. With that convention the diagonal would mean one loop at $v_3$ and "half a loop" at $v_1$, which is impossible, so here the entry must count loops.)

## Exercise 2

Each ordered pair $(v_i, v_j) \in R$ is an arrow from $v_i$ to $v_j$; the pairs $(v_1, v_1)$ and $(v_2, v_2)$ are loops.

![[v2sol07_p22_digraph-relation.svg|520]]

## Exercise 3

**Graph 1** (undirected):

$$
V(G) = \{v_1, v_2, v_3, v_4\}, \qquad E(G) = \{e_1, e_2, e_3\}.
$$

| edge | $e_1$ | $e_2$ | $e_3$ |
|---|---|---|---|
| $f(\text{edge})$ (endpoints) | $\{v_1, v_2\}$ | $\{v_1, v_3\}$ | $\{v_3\}$ (a loop) |

$$
M_1 = \begin{array}{c|cccc}
 & v_1 & v_2 & v_3 & v_4 \\ \hline
v_1 & 0 & 1 & 1 & 0 \\
v_2 & 1 & 0 & 0 & 0 \\
v_3 & 1 & 0 & 1 & 0 \\
v_4 & 0 & 0 & 0 & 0
\end{array}
$$

**Graph 2** (directed):

$$
V(G) = \{v_1, v_2, v_3, v_4\}, \qquad E(G) = \{e_1, e_2, e_3, e_4, e_5\}.
$$

| edge | $e_1$ | $e_2$ | $e_3$ | $e_4$ | $e_5$ |
|---|---|---|---|---|---|
| $f(\text{edge})$ (start, end) | $(v_2, v_1)$ | $(v_2, v_3)$ | $(v_3, v_2)$ | $(v_2, v_4)$ | $(v_4, v_4)$ |

Entry $(i, j)$ is the number of arrows from $v_i$ to $v_j$:

$$
M_2 = \begin{array}{c|cccc}
 & v_1 & v_2 & v_3 & v_4 \\ \hline
v_1 & 0 & 0 & 0 & 0 \\
v_2 & 1 & 0 & 1 & 1 \\
v_3 & 0 & 1 & 0 & 0 \\
v_4 & 0 & 0 & 0 & 1
\end{array}
$$

(Directions read from the arrowheads in the figure: $e_2$ points up into $v_3$, $e_3$ points down into $v_2$.)

## Exercise 4

**(a) Degrees $1, 1, 3, 3$.** The sum is $8$, so such a graph would have $4$ edges; the handshake lemma does not forbid it.

- **No simple graph** has these degrees. In a simple graph on $4$ vertices a vertex of degree $3$ is adjacent to all other vertices. Both vertices of degree $3$ would then be adjacent to each vertex of degree $1$, giving those vertices degree at least $2$. Contradiction.
- **A multigraph exists**: a double edge between the two vertices $a, b$ of degree $3$, plus pendant edges $a c$ and $b d$.

![[v2sol07_p23_degrees-1133-multigraph.svg|460]]

**(b) Degrees $1, 1, 2, 3$.** The sum is $7$, which is odd. By the handshake lemma the sum of degrees equals $2|E|$, which is even. **No such graph exists**, not even with loops or multiple edges.

## Exercise 5

**(a)** In a $2$-regular graph every component is a cycle, where a loop counts as a cycle of length $1$ and a double edge as a cycle of length $2$. So the $2$-regular graphs on $4$ vertices correspond to the ways of splitting $4$ into cycle lengths:

$$
4, \qquad 3 + 1, \qquad 2 + 2, \qquad 2 + 1 + 1, \qquad 1 + 1 + 1 + 1.
$$

These are exactly **five** graphs: $C_4$; a triangle plus a vertex with a loop; two double edges; a double edge plus two loops; four loops.

**(b)** A simple $3$-regular graph on $4$ vertices: every vertex is adjacent to all three others, so the only one is **$K_4$**.

![[v2sol07_p23_regular-four-vertices.svg|480]]

**(c)** Five vertices of degree $3$ give a degree sum of $15$, which is odd. **There are none** (not even with loops or multiple edges).

## Exercise 6

By the handshake lemma $6 \cdot |V| = 2 \cdot 27 = 54$, so $|V| = \mathbf{9}$.

## Exercise 7

$2|E| = 0 + 2 + 2 + 3 + 9 = 16$, so $|E| = \mathbf{8}$.

(Such a graph cannot be simple, since with only $5$ vertices a vertex of degree $9$ needs loops or multiple edges. It does exist as a multigraph: call the vertices $a, b, c, d, e$ with degrees $0, 2, 2, 3, 9$, and take $3$ loops at $e$, the edges $eb, ec, ed, bc$, and one loop at $d$. That is $8$ edges with the required degrees.)

## Exercise 8

Model people as vertices and friendships as edges. Every vertex would have degree $5$, so the degree sum would be $15 \cdot 5 = 75$, which is odd. But the degree sum equals twice the number of edges. **It is not possible.**

## Exercise 9 (both copies)

**(a)** Let $x$ be the number of vertices of degree $4$. Then

$$
7 \cdot 1 + 3 \cdot 2 + 7 \cdot 3 + 4x = 2 \cdot 21 = 42 \quad\Longrightarrow\quad 34 + 4x = 42 \quad\Longrightarrow\quad x = 2.
$$

The graph has $7 + 3 + 7 + 2 = \mathbf{19}$ vertices.

**(b)** Vertices of degree $0$ do not change the degree sum, so there are still $2$ vertices of degree $4$, and the graph has $19 + 6 = \mathbf{25}$ vertices.

## Exercise 8.1

Let $G$ have $n$ vertices, all of degree $p$. By the handshake lemma $pn = 2|E|$. Since $p$ is odd and $pn$ is even, $n$ must be even, $n = 2k$. Then $2|E| = 2pk$, so $|E| = pk$, a multiple of $p$. $\blacksquare$

## Exercise 8.2

A journey of $5$ direct flights from Warsaw to New York is a **walk of length $5$** from Warsaw to New York in the multigraph of connections (cities may be visited more than once; parallel lines are different flights). The number of such walks is the entry $(A^5)_{\text{Warsaw},\,\text{New York}}$ of the adjacency matrix $A$.

Reading the edge multiplicities from the diagram (New York $N$, London $L$, Paris $P$, Warsaw $W$, Rome $R$, Prague $Pr$):

$$
A = \begin{array}{c|cccccc}
 & N & L & P & W & R & Pr \\ \hline
N & 0 & 3 & 3 & 0 & 0 & 0 \\
L & 3 & 0 & 1 & 2 & 2 & 0 \\
P & 3 & 1 & 0 & 3 & 0 & 0 \\
W & 0 & 2 & 3 & 0 & 1 & 1 \\
R & 0 & 2 & 0 & 1 & 0 & 2 \\
Pr & 0 & 0 & 0 & 1 & 2 & 0
\end{array}
$$

(18 flights in total.) Instead of computing all of $A^5$ it is enough to multiply the Warsaw row repeatedly by $A$. Writing $w_k$ for the vector of numbers of walks of length $k$ starting in Warsaw (in the order $N, L, P, W, R, Pr$):

| $k$ | $N$ | $L$ | $P$ | $W$ | $R$ | $Pr$ |
|---|---|---|---|---|---|---|
| $1$ | $0$ | $2$ | $3$ | $0$ | $1$ | $1$ |
| $2$ | $15$ | $5$ | $2$ | $15$ | $6$ | $2$ |
| $3$ | $21$ | $89$ | $95$ | $24$ | $29$ | $27$ |
| $4$ | $552$ | $264$ | $224$ | $519$ | $256$ | $82$ |
| $5$ | $\mathbf{1464}$ | $3430$ | $3477$ | $1538$ | $1211$ | $1031$ |

For example, $w_2(N) = 2 \cdot 3 + 3 \cdot 3 = 15$ (via London or via Paris).

**Answer:** Pola can fly in $\mathbf{1464}$ ways.

(If the journey were not allowed to visit any city twice, it would have to pass through all six cities, and there would be only $12$ such journeys. The sheet's heading "the number of walks of a given length" indicates that walks are meant, so $1464$ is the intended answer.)

## Exercise 9.1

Let $A, B, C, D, E$ be Ania, Bartek, Czarek, Dagmara, Emilia, and let $e = \deg E$.

**(a)** The degree sum $3 + 4 + 2 + 2 + e = 11 + e$ must be even, so $e$ is **odd**. Bartek knows everybody, so $e \ge 1$, and $e \le 4$. Hence $e \in \{1, 3\}$, and both values are possible:

- $e = 1$: Emilia knows only Bartek. Then Ania (degree $3$) knows Bartek, Czarek and Dagmara, and Czarek and Dagmara each know Bartek and Ania.
- $e = 3$: for example, edges $BA, BC, BD, BE, AC, AE, DE$. Degrees: $A = 3$, $B = 4$, $C = 2$, $D = 2$, $E = 3$.

**Emilia can know $1$ or $3$ people, and she must know at least one person (Bartek).**

**(b)** and **(c)** For the case $e = 1$, the "knows" graph has the edges $BA, BC, BD, BE, AC, AD$. The "does not know" graph is its complement in $K_5$: it has $10 - 6 = 4$ edges, $AE, CD, CE, DE$ (Bartek is isolated, since he knows everyone).

![[v2sol07_p24_acquaintance-graphs.svg|600]]

## Exercise 10

All three of the teacher's proofs are correct. Written out:

1. **Recurrence.** Let $\kappa_n = |E(K_n)|$. Adding a new vertex to $K_{n-1}$ and joining it to the $n - 1$ old vertices gives $K_n$, so $\kappa_n = \kappa_{n-1} + (n - 1)$ with $\kappa_1 = 0$. Unrolling, $\kappa_n = 0 + 1 + 2 + \dots + (n-1) = \frac{n(n-1)}{2}$.
2. **Counting.** In $K_n$ every pair of distinct vertices is joined by exactly one edge, so the edges correspond to $2$-element subsets of an $n$-element set: $\binom{n}{2} = \frac{n(n-1)}{2}$.
3. **Induction.** For $n = 1$: $K_1$ has $0 = \frac{1 \cdot 0}{2}$ edges. If $K_{n-1}$ has $\frac{(n-1)(n-2)}{2}$ edges, then $K_n$ has $\frac{(n-1)(n-2)}{2} + (n - 1) = \frac{(n-1)(n - 2 + 2)}{2} = \frac{n(n-1)}{2}$ edges. $\blacksquare$

(Small slip in the sheet: in proof 3 it says "$\dots + n - 1$ **vertices**"; it should be **edges**.)

## Exercise 11

A subgraph of $K_9$ isomorphic to $K_5$ is determined by choosing its $5$ vertices (all edges between them are then present). Hence there are $\binom{9}{5} = \mathbf{126}$ of them. In general $K_n$ contains $\boxed{\binom{n}{i}}$ subgraphs isomorphic to $K_i$.

(Here a subgraph isomorphic to $K_i$ means a complete subgraph on $i$ vertices, i.e. a set of $i$ vertices together with all edges between them.)

## Exercise 12

We count cycles as subgraphs (the same cycle traversed from another starting point or in the other direction is not new).

**(a)** A cycle of length $n$ in $K_n$ is an arrangement of all $n$ vertices around a circle. There are $n!$ sequences; each cycle is obtained from $n$ starting points and $2$ directions, so there are $\frac{n!}{2n} = \boxed{\frac{(n-1)!}{2}}$ cycles of length $n$.

**(b)** In $K_5$, a cycle of length $k$ is a choice of $k$ vertices and a cycle through them:

$$
\binom{5}{3}\cdot\frac{2!}{2} + \binom{5}{4}\cdot\frac{3!}{2} + \binom{5}{5}\cdot\frac{4!}{2} = 10 + 15 + 12 = \mathbf{37}.
$$

## Exercise 13

A walk of length $3$ is a sequence of vertices $u_0 u_1 u_2 u_3$ with each consecutive pair adjacent, i.e. different (in $K_n$). We count sequences (so a walk and its reverse count separately).

**(a)** $u_0$: $n$ choices; each next vertex: any vertex except the previous one, $n - 1$ choices. Total $\boxed{n(n-1)^3}$.

**(b)** All four vertices different: $\boxed{n(n-1)(n-2)(n-3)}$.

**(c)** The edges are $\{u_0, u_1\}, \{u_1, u_2\}, \{u_2, u_3\}$. The first two coincide exactly when $u_2 = u_0$, the last two exactly when $u_3 = u_1$; the first and third can coincide only if $\{u_0, u_1\} = \{u_2, u_3\}$, which would need $u_2 = u_0$ or $u_1 = u_2$, already excluded. So: $u_0$ has $n$ choices, $u_1 \ne u_0$ has $n - 1$, $u_2 \notin \{u_0, u_1\}$ has $n - 2$, $u_3 \notin \{u_1, u_2\}$ has $n - 2$:

$$
\boxed{n(n-1)(n-2)^2}.
$$

(The difference from (b), $n(n-1)(n-2)$, consists of the walks with $u_3 = u_0$, i.e. triangles.) If a walk and its reverse are regarded as the same, divide each answer by $2$. A brute-force check for $n = 5$ gives $320$, $120$ and $180$, matching the formulas.

## Exercise 13.1

- $K_9$: any three vertices form a triangle, so the girth is $\mathbf{3}$.
- $K_{5,7}$: a bipartite graph has no odd cycles (see Exercise 11 below), so no triangles; $a_1 b_1 a_2 b_2 a_1$ is a $4$-cycle. Girth $\mathbf{4}$.
- $Q_5$: also bipartite (split vertices by the parity of the number of ones), so no triangles; $00000, 00001, 00011, 00010$ is a $4$-cycle. Girth $\mathbf{4}$.

## Exercise 14

**(a)** As in Exercise 11: $\binom{8}{5} = \mathbf{56}$.

**(b)** Simple paths from $v_1$ to $v_2$:

- $1$ edge: $v_1 v_2$, $1$ path;
- $2$ edges: $v_1 x v_2$ with $x \notin \{v_1, v_2\}$, $6$ paths;
- $3$ edges: $v_1 x y v_2$. For distinct edges we need $y \ne v_1$ and $x \ne v_2$, and of course $x \ne v_1$, $y \ne x$, $y \ne v_2$. So $x$ has $6$ choices and $y$ has $5$: $30$ paths.

Total $1 + 6 + 30 = \mathbf{37}$. (Here no vertex can repeat either, so the answer is the same for paths with distinct vertices.)

**(c)** Counting paths with distinct vertices, a path and its reverse being the same:

- $1$ edge: $\binom{8}{2} = 28$;
- $2$ edges: $\frac{8 \cdot 7 \cdot 6}{2} = 168$;
- $3$ edges: $\frac{8 \cdot 7 \cdot 6 \cdot 5}{2} = 840$.

Total $\mathbf{1036}$ (or $2072$ if the two directions are counted separately). If, as in Exercise 13(c), only the edges must be distinct, the $3$-edge count also includes the closed triangles $v_1 v_2 v_3 v_1$, adding $\frac{8 \cdot 7 \cdot 6}{2} = 168$ and giving $1204$.

## Exercises on $K_{n,m}$

Let the two parts be $X$ with $|X| = n$ and $Y$ with $|Y| = m$.

**1.** A $4$-cycle alternates between the parts, so it uses $2$ vertices of $X$ and $2$ of $Y$, and on any such $4$ vertices $K_{2,2}$ is exactly one $4$-cycle. Hence there are $\boxed{\binom{n}{2}\binom{m}{2}}$ cycles of length $4$, agreeing with the teacher's answer.

**2.** A cycle alternates between $X$ and $Y$, so it uses equally many vertices from each part, at most $\min(n, m)$ from each. Its length is at most $2\min(n, m)$, and this is attained: take $x_1 y_1 x_2 y_2 \dots x_k y_k x_1$ with $k = \min(n, m) \ge 2$. **Maximum length $2\min(n,m)$.**

**3\*.** Assume $n \le m$. A longest cycle uses all of $X$ and $n$ vertices of $Y$: $\binom{m}{n}$ choices. On the chosen $2n$ vertices we count Hamilton cycles of $K_{n,n}$: start at a fixed vertex $x_1 \in X$, then order the other $n - 1$ vertices of $X$ ($(n-1)!$ ways) and the $n$ vertices of $Y$ ($n!$ ways), and divide by $2$ for the direction. So

$$
\boxed{\binom{m}{n}\cdot\frac{n!\,(n-1)!}{2}} \qquad (n = \min(n,m)).
$$

Check: $K_{2,2}$ gives $1$, $K_{2,3}$ gives $3$, $K_{3,3}$ gives $6$.

## Exercise 15

**True** (for finite graphs). Suppose $G$ has no cycle. Then each component is a tree, and a tree with $k$ vertices has $k - 1$ edges. If $G$ has $n$ vertices and $c \ge 1$ components, it has $n - c \le n - 1 < n$ edges. So a graph with $|E| \ge |V|$ must contain a cycle. (With loops or multiple edges allowed, a loop or a double edge is itself a cycle, and the statement still holds.)

## Exercise 16\*

**(a)** The teacher's argument is correct: on a fixed vertex set $\{1, \dots, n\}$ a simple graph is the same as a subset of the $\binom{n}{2}$ possible edges, and a set with $N$ elements has $2^N$ subsets. So there are $2^{\binom{n}{2}}$ labelled simple graphs.

**(b)** Choose which $m$ of the $\binom{n}{2}$ possible edges are present: $\dbinom{\binom{n}{2}}{m}$, as the teacher says.

## Exercise 17\*

If $G \cong \overline{G}$, then $G$ and $\overline{G}$ have the same number of edges. Together they form $K_n$, so

$$
|E(G)| = \frac{1}{2}\binom{n}{2} = \frac{n(n-1)}{4}.
$$

This must be an integer, so $4 \mid n(n-1)$. Since $n$ and $n - 1$ are consecutive, one of them is odd, so $4$ divides the other. Hence $n \equiv 0$ or $n \equiv 1 \pmod 4$, i.e. $n = 4k$ or $n = 4k + 1$. $\blacksquare$

## Exercise 18\*

The teacher's argument is right but skips a case. Let $G$ be simple with $n \ge 2$ vertices; the possible degrees are $0, 1, \dots, n - 1$ ($n$ values). The values $0$ and $n - 1$ cannot both occur: a vertex of degree $n - 1$ is adjacent to every other vertex, so no vertex has degree $0$. Hence the $n$ vertices take at most $n - 1$ different degree values (either $\{0, \dots, n-2\}$ or $\{1, \dots, n-1\}$), and by the pigeonhole principle two vertices have the same degree. $\blacksquare$

## Exercise 2 (degree sequences)

**(i)** $(3, 3, 5, 5, 5, 5)$: the sum is $26$, so $13$ edges.

- **No simple graph.** In a simple graph on $6$ vertices a vertex of degree $5$ is adjacent to all others. With four such vertices, every other vertex is adjacent to at least these four, so the two remaining vertices would have degree $\ge 4$, not $3$.
- **A multigraph exists**, e.g. vertices $a, b$ of degree $3$ and $c, d, e, f$ of degree $5$: take $K_4$ on $c, d, e, f$, double the edges $cd$ and $ef$, and add $ac, ad, be, bf, ab$.

**(ii)** $(2, 3, 3, 4, 5, 5)$: the sum is $22$, so $11$ edges, and now **a simple graph exists**. Let $A, B$ have degree $5$ (adjacent to everybody). That already gives $F$ degree $2$, and $C, D, E$ degree $2$ each so far; adding $CD$ and $CE$ gives $C$ degree $4$ and $D, E$ degree $3$. (Havel and Hakimi confirm it: $(5,5,4,3,3,2) \to (4,3,2,2,1) \to (2,1,1,0) \to (0,0,0)$.)

![[v2sol07_p26_degree-sequences.svg|700]]

## Exercise 9 (cube $Q_k$)

The vertices of $Q_k$ are the binary strings of length $k$, two being adjacent when they differ in exactly one position. Each string has exactly $k$ positions to change, so $Q_k$ is **regular of degree $k$**. It has $2^k$ vertices, so by the handshake lemma it has $\frac{k \cdot 2^k}{2} = k\,2^{k-1}$ **edges**, as the teacher states.

## Exercise 10 (examples)

**(i)** $K_{5,5}$ is bipartite and every vertex has degree $5$.

**(ii)** The cube graph $Q_3$ (the skeleton of the cube) is bipartite (split by the parity of the number of ones). It is the only bipartite Platonic graph: the tetrahedron, octahedron and icosahedron have triangular faces, and the dodecahedron has pentagonal faces, i.e. odd cycles.

**(iii)** **Impossible:** $11$ vertices of degree $3$ give an odd degree sum $33$.

**(iv)** For example the octahedron graph $K_{2,2,2}$ ($6$ vertices, each adjacent to all except the opposite one), or $K_5$, or the cycle $C_n$ ($n \ge 5$) with every vertex also joined to the vertices two steps away. (Note: $K_4$ is $3$-regular, not $4$-regular; the sheet probably meant $K_5$.)

## Exercise 11

Let $G$ be bipartite with parts $X, Y$ (every edge joins $X$ and $Y$). Walking along a cycle $u_0 u_1 \dots u_k = u_0$, each step changes the part. After $k$ steps we are back at $u_0$, i.e. in the same part, which requires an even number of changes. So $k$ is even. $\blacksquare$

## Exercise 12 (five-room house)

Make a graph with one vertex for each room $A, B, C, D, E$ and one vertex $O$ for the outside, and one edge for each door (joining the two regions it connects). Reading the doors from the plan:

| region | doors | degree |
|---|---|---|
| $A$ | outside $\times 2$, $B$, $C$, $D$ | $5$ |
| $B$ | outside $\times 2$, $A$, $D$, $E$ | $5$ |
| $C$ | outside $\times 2$, $A$, $D$ | $4$ |
| $D$ | outside, $A$, $B$, $C$, $E$ | $5$ |
| $E$ | outside $\times 2$, $B$, $D$ | $4$ |
| $O$ (outside) | $2 + 2 + 2 + 1 + 2$ | $9$ |

The degrees add up to $32 = 2 \cdot 16$, matching the $16$ doors.

![[v2sol07_p26_house-graph.svg|520]]

**(a)** Passing through every door exactly once means an Euler trail in this graph. A connected graph has an Euler trail only if it has $0$ or $2$ vertices of odd degree. Here $A, B, D, O$ have odd degree (four vertices). **It is impossible**, whether or not we start outside.

**(b)** **Yes.** Closing one door removes one edge and changes the parity at its two ends.

- Close the door between $A$ and $B$: now only $D$ (degree $5$) and $O$ (degree $9$) are odd, so there is an Euler trail; one can walk through all remaining doors exactly once, starting outside and finishing in room $D$ (or the other way round).
- Close also the front door of room $D$ (the door between $D$ and $O$): now all degrees are even, so there is even a closed walk through every remaining door exactly once, starting and ending outside.

## Exercise 13 (insect on a cube)

The edges of the cube form the graph $Q_3$, in which all $8$ vertices have degree $3$ (odd). An Euler trail requires $0$ or $2$ vertices of odd degree. **Impossible.** (The insect must walk along at least $3$ edges twice; the minimum walk has length $12 + 3 = 15$.)

## Exercise 14 (Eulerian / semi-Eulerian)

A connected graph is Eulerian iff all degrees are even, and semi-Eulerian iff exactly two degrees are odd.

**(i) $K_n$** (degree $n - 1$ everywhere). Eulerian iff $n$ is **odd** (for $n = 1$ trivially). Semi-Eulerian only for $n = 2$ ($K_2$: two vertices of degree $1$); for even $n \ge 4$ all $n$ vertices are odd.

**(ii) $K_{n,m}$** (degree $m$ on the $n$ side, $n$ on the $m$ side). Eulerian iff $n$ and $m$ are **both even**. Semi-Eulerian iff exactly two vertices are odd: this happens for $K_{2,m}$ with $m$ odd (the two vertices of degree $m$ are odd), and for the small cases $K_{1,1}$ and $K_{1,2}$.

**(iv) $Q_k$** ($k$-regular, connected). Eulerian iff $k$ is **even**. Semi-Eulerian only for $k = 1$ ($Q_1 = K_2$).

## Exercise 15 (Hamiltonian / semi-Hamiltonian)

**(i) $K_n$**: Hamiltonian for $n \ge 3$ (any ordering of the vertices is a cycle). $K_1$ and $K_2$ are semi-Hamiltonian (they have a Hamilton path but no cycle).

**(ii) $K_{n,m}$**: a cycle alternates between the parts, so a Hamilton cycle needs $n = m$; conversely $K_{n,n}$ with $n \ge 2$ is Hamiltonian ($x_1 y_1 x_2 y_2 \dots x_n y_n x_1$). A Hamilton path alternates too, so it needs $|n - m| \le 1$. Thus $K_{n,m}$ is **Hamiltonian iff $n = m \ge 2$**, and **semi-Hamiltonian iff $|n - m| = 1$** (plus $K_{1,1}$).

**(iv) $Q_k$**: **Hamiltonian for every $k \ge 2$** (see Exercise 31, or Gray codes in Exercise 21). $Q_1 = K_2$ is semi-Hamiltonian.

## Exercise 16

**(a)** In a bipartite graph with parts $X, Y$ a Hamilton cycle alternates between $X$ and $Y$, so it contains equally many vertices of each part, and it contains all vertices. Then $|V| = 2|X|$ is even. So a bipartite graph with an odd number of vertices is not Hamiltonian. $\blacksquare$

**(b)** The graph has $13$ vertices, an odd number. It is bipartite: colour the vertices as in the figure (circles and squares); every edge joins a circle to a square. The $7$ circles are three alternate corners of the outer hexagon, the three alternate corners of the inner hexagon that are *not* joined to the centre, and the centre itself; the $6$ squares are the remaining corners. By (a) the graph is **not Hamiltonian**.

![[v2sol07_p27_hexagon-bipartition.svg|340]]

## Exercise 17

Using the definitions from the top of this file (semi-Eulerian excludes Eulerian, semi-Hamiltonian excludes Hamiltonian), all simple and connected:

| item | example | why |
|---|---|---|
| 1. Eulerian and Hamiltonian | $C_4$ | all degrees $2$; the graph is itself a Hamilton cycle |
| 2. Eulerian, not Hamiltonian | two $4$-cycles sharing a vertex | all degrees even; the shared vertex is a cut vertex, so no Hamilton cycle |
| 3. Hamiltonian, not Eulerian | $K_4$ | Hamilton cycle around the square; all degrees $3$ |
| 4. Eulerian and semi-Hamiltonian | "bowtie" (two triangles sharing a vertex) | degrees $2,2,4,2,2$; cut vertex, so no Hamilton cycle, but there is a Hamilton path |
| 5. Eulerian, not semi-Hamiltonian | three triangles sharing a vertex | degrees even; deleting the centre leaves $3$ components, so not even a Hamilton path |
| 6. semi-Eulerian and Hamiltonian | $K_4$ minus an edge (diamond) | exactly two vertices of degree $3$; the outer $4$-cycle is a Hamilton cycle |
| 7. semi-Eulerian and semi-Hamiltonian | path $P_4$ | two odd ends; the graph is a Hamilton path, with no cycle |
| 8. semi-Eulerian, not Hamiltonian | triangle with a pendant edge | odd vertices: the degree $3$ and degree $1$ vertex; a degree $1$ vertex lies on no cycle |
| 9. semi-Eulerian, not semi-Hamiltonian | bowtie with a pendant edge at the centre | odd vertices: centre (degree $5$) and the pendant (degree $1$); deleting the centre leaves $3$ components, so no Hamilton path |
| 10. semi-Hamiltonian, not Hamiltonian | $K_{2,3}$ | unequal parts, so no Hamilton cycle; $y_1 x_1 y_2 x_2 y_3$ is a Hamilton path |
| 11. Eulerian and semi-Eulerian | **impossible** | by definition a semi-Eulerian graph is not Eulerian |

![[v2sol07_p27_euler-hamilton-examples.svg|720]]

(About item 11: if "semi-Eulerian" is read as "has an Euler trail, open or closed", then every Eulerian graph is also semi-Eulerian, and any example from items 1, 2, 4, 5 works. With the usual definition of "exactly two odd vertices" it is impossible, since an Eulerian graph has none. The fact that the sheet lists item 10 separately suggests the exclusive definitions.)

A useful tool in items 2, 4, 5, 9: if deleting one vertex leaves $k$ components, there is no Hamilton cycle when $k \ge 2$ and no Hamilton path when $k \ge 3$.

## Exercise 17.1

Taking "smallest" as fewest vertices, then fewest edges, among connected graphs:

**(i)** $K_2$ (one edge): it has the open Euler trail $u v$ and two odd vertices.

**(ii)** Trivially the one-vertex graph $K_1$ (it has a closed trail of length $0$). Requiring at least one edge: a single vertex with a loop if loops are allowed, otherwise the triangle $C_3$ (a simple graph with all degrees even and at least one edge must contain a cycle, hence $\ge 3$ vertices).

**(iii)** The bowtie (two triangles sharing a vertex), item 4 of the figure above, with $5$ vertices and $6$ edges. Indeed, a simple Eulerian graph on $3$ or $4$ vertices is $C_3$ or $C_4$ (with $4$ vertices and all degrees even, all degrees must be $2$), both Hamiltonian; on $5$ vertices, $C_5$ (with $5$ edges) is Hamiltonian, and the bowtie is not.

## Exercise 5 (Hamilton cycles in $K_{n,n}$)

Both of the teacher's handwritten answers are correct.

**(a)** Every vertex can be the starting point ($2n$ choices). From a start in one part, the cycle alternates: the other $n - 1$ vertices of the start's part can come in any order ($(n-1)!$) and the $n$ vertices of the other part in any order ($n!$). So there are $2n \cdot (n-1)! \cdot n! = \boxed{2\,(n!)^2}$ such cycles (with starting point and direction distinguished).

**(b)** In $K_{n,n-1}$ a Hamilton path alternates between the parts and has one more vertex from the larger part, so it starts and ends in the part of size $n$. Order that part ($n!$ ways) and the other part ($(n-1)!$ ways): $\boxed{n!\,(n-1)!}$ Hamilton paths (each path counted once in each direction, as in (a)).

## Exercise 18

**Yes, and $v$ can be any vertex (that is not isolated).** Let $P$ be an Euler trail from $a$ to $b$. The walk $P$, then $P$ backwards (from $b$ to $a$), then $P$, backwards, $P$, backwards, is a closed walk from $a$ to $a$ using every edge exactly $6$ times. A closed walk can be started at any vertex on it (cyclically shift it), and every non-isolated vertex lies on it.

Alternative argument: replace every edge by $6$ parallel copies. All degrees become multiples of $6$, hence even, and the graph is still connected, so it is Eulerian; an Euler circuit of it, started at any vertex $v$, is the required walk.

## Exercise 19

**Yes.** By the handshake lemma $\sum_v \deg v = 2|E|$ is even. The sum of the even degrees is even, so the sum of the odd degrees is even too, which is only possible if the number of odd degrees is even. $\blacksquare$

## Exercise 20 (Gray codes of length 3)

$$
000,\ 001,\ 011,\ 010,\ 110,\ 111,\ 101,\ 100
$$

$$
000,\ 100,\ 110,\ 010,\ 011,\ 111,\ 101,\ 001
$$

In both, consecutive strings (and the last and the first) differ in exactly one digit. (The first is the reflected code from Exercise 21; the second reverses the digits of the first.)

## Exercise 21

By induction on $n$ (the *reflected Gray code*). For $n = 1$: $0, 1$.

Suppose $c_1, c_2, \dots, c_N$ ($N = 2^n$) is a Gray code of length $n$. Then

$$
0c_1,\ 0c_2,\ \dots,\ 0c_N,\ 1c_N,\ 1c_{N-1},\ \dots,\ 1c_1
$$

is a Gray code of length $n + 1$:

- it contains each of the $2^{n+1}$ strings exactly once (those starting with $0$, then those starting with $1$);
- inside each half, neighbours differ only where $c_i$ and $c_{i+1}$ differ, i.e. in one digit;
- at the junction $0c_N$, $1c_N$ and at the wrap-around $1c_1$, $0c_1$ only the first digit changes. $\blacksquare$

(In graph language: a Gray code of length $n$ is exactly a Hamilton cycle in $Q_n$; compare Exercise 31.)

## Exercise 22

The graph has vertices $v, w, x, y, z$ and the $7$ edges $vw, vy, vx, xz, wz, yz, yw$. Of the $\binom{5}{2} = 10$ pairs, the missing ones are $vz$, $wx$, $xy$.

**(a)** The complement has exactly the edges $vz$, $wx$, $xy$.

![[v2sol07_p28_complement-answer.svg|300]]

**(b)** It has **2** components: $\{v, z\}$ and $\{w, x, y\}$.

**(c)** The teacher's proof is correct (with "bipartite graph $K_{|V(A)|,|V(B)|}$" in place of "bitartrate graph $N(\dots)$"). A shorter version: let $G$ be disconnected and $u, v$ two vertices.

- If $u, v$ are in different components of $G$, they are not adjacent in $G$, so they are adjacent in $\overline{G}$.
- If they are in the same component, choose $w$ in another component; then $u w$ and $w v$ are edges of $\overline{G}$, so $u w v$ is a path.

So any two vertices are joined in $\overline{G}$, i.e. $\overline{G}$ is connected. $\blacksquare$

**(d)** The path $P_4$: $a - b - c - d$. Its complement has the edges $bd, da, ac$, which is the path $b - d - a - c$, again a $P_4$. (Another example: the $5$-cycle $C_5$, whose complement is the "pentagram" $5$-cycle.)

![[v2sol07_p28_self-complementary-p4.svg|480]]

**(e)** **No.** $P_4$ from (d) is connected and its complement (also $P_4$) is connected too. So "the complement of $G$ is connected" does not imply "$G$ is disconnected".

## Exercise 23

$\overline{G}$ has the edges of $K_n$ that are not in $G$: $\boxed{\binom{n}{2} - |E(G)|}$ edges.

## Exercise 24

Let $G$ be a simple $k$-regular graph on $n$ vertices. In $\overline{G}$ each vertex $v$ is joined to exactly the vertices (other than itself) not adjacent to $v$ in $G$; there are $(n - 1) - k$ of them. So $\overline{G}$ is $(n - 1 - k)$-regular. $\blacksquare$

## Exercise 25

$G$ is the complement of the cube $Q_3$ (in $Q_3$ edges join strings differing in exactly one position). Each vertex differs from $3$ strings in two positions and from $1$ string in three positions, so $G$ is $4$-regular on $n = 8$ vertices. For any two non-adjacent vertices $\deg v + \deg w = 8 \ge n$, so by the theorem (Ore) **$G$ is Hamiltonian**. An explicit Hamilton cycle:

$$
000 \to 011 \to 100 \to 001 \to 110 \to 101 \to 010 \to 111 \to 000,
$$

where consecutive strings differ in $2$ or $3$ positions (check: $000/011$: 2, $011/100$: 3, $100/001$: 2, $001/110$: 3, $110/101$: 2, $101/010$: 3, $010/111$: 2, $111/000$: 3).

## Exercise 26

$Q_n$ is $n$-regular on $2^n$ vertices, so by Exercise 24 its complement $\overline{Q_n}$ is $(2^n - 1 - n)$-regular on $N = 2^n$ vertices. For non-adjacent $v, w$ in $\overline{Q_n}$:

$$
\deg v + \deg w = 2(2^n - 1 - n) \ge 2^n = N \iff 2^{n-1} \ge n + 1.
$$

This holds for $n = 3$ ($4 \ge 4$), and if $2^{n-1} \ge n + 1$ then $2^n \ge 2n + 2 \ge n + 2$. So for all $n \ge 3$ the condition of the theorem (Ore) holds, and $\overline{Q_n}$ is Hamiltonian. $\blacksquare$

(For $n = 2$ it fails: $\overline{Q_2}$ is two disjoint edges.)

## Exercise 27

**(i)** Label the vertices of $K_9$ as $1, \dots, 9$. Put $9$ in the centre and $1, \dots, 8$ around a circle, and take the "zigzag" cycle and its rotations (Walecki's construction):

$$
\begin{aligned}
&9,\ 1,\ 2,\ 8,\ 3,\ 7,\ 4,\ 6,\ 5,\ 9\\
&9,\ 2,\ 3,\ 1,\ 4,\ 8,\ 5,\ 7,\ 6,\ 9\\
&9,\ 3,\ 4,\ 2,\ 5,\ 1,\ 6,\ 8,\ 7,\ 9\\
&9,\ 4,\ 5,\ 3,\ 6,\ 2,\ 7,\ 1,\ 8,\ 9
\end{aligned}
$$

Each is a Hamilton cycle with $9$ edges, and no edge appears twice; together they use all $4 \cdot 9 = 36 = \binom{9}{2}$ edges of $K_9$ (checked by computer).

**(ii)** A Hamilton cycle in $K_n$ passes through all $n$ vertices and returns, so it has length $\mathbf{n}$.

**(iii)\*** **$k$**, as the teacher says. Upper bound: edge-disjoint Hamilton cycles each use $2k + 1$ edges, and $K_{2k+1}$ has $\binom{2k+1}{2} = (2k+1)k$ edges, so there are at most $\frac{\binom{2k+1}{2}}{2k+1} = k$ of them. The bound is attained by Walecki's construction from (i) (centre vertex plus $2k$ vertices on a circle, the zigzag cycle rotated $k$ times), which splits all edges of $K_{2k+1}$ into $k$ Hamilton cycles.

## Exercise 28

This is the same as Exercise 17\*; see the solution there.

## Exercise 29\*

This is the same as Exercise 16\*; see the solution there: (a) $2^{\binom{n}{2}}$, (b) $\binom{\binom{n}{2}}{m}$.

## Exercise 30

**No.** Isomorphism is an equivalence relation (reflexive, symmetric, transitive). If, say, $G_1 \cong H$, then from $G_3 \cong G_1$ and $G_1 \cong H$ transitivity gives $G_3 \cong H$, contradicting the assumption. The same holds for $G_2$.

## Exercise 31

By induction on $n$.

**Base $n = 2$:** $Q_2$ is the $4$-cycle $00, 01, 11, 10, 00$, which is a Hamilton cycle.

**Step:** $Q_{n+1}$ consists of two copies of $Q_n$, the vertices $0s$ and the vertices $1s$ ($s \in \{0,1\}^n$), plus the edges joining $0s$ to $1s$. Let $s_1, s_2, \dots, s_N$, $s_1$ ($N = 2^n$) be a Hamilton cycle of $Q_n$. Then

$$
0s_1,\ 0s_2,\ \dots,\ 0s_N,\ 1s_N,\ 1s_{N-1},\ \dots,\ 1s_1,\ 0s_1
$$

is a Hamilton cycle of $Q_{n+1}$: it visits every vertex once, consecutive vertices inside each half are adjacent because consecutive $s_i$ are, and the two steps $0s_N \to 1s_N$ and $1s_1 \to 0s_1$ change only the first digit. $\blacksquare$

(This is the same construction as the reflected Gray code in Exercise 21.)
