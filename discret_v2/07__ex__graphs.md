# Discrete Mathematics (dr Popieluch): Exercises 7, Graphs

> Translated from `pdf/Matematyka Dyskretna (ĆWICZENIA KOMPLET) 2026.pdf`, chapter "7. Grafy" (pages 21 to 29 of the complete exercise set).

> **Notes on the translation:**
> - The sheet mixes several numbering sequences (some numbers repeat, e.g. exercise 9 appears twice, and a few short blocks are numbered 1, 2, 3 again). The teacher's numbering is kept exactly as printed.
> - Polish *droga* is translated as **walk** (a sequence of consecutive edges, vertices and edges may repeat). Polish *droga prosta* is translated as **simple path**; in this sheet it means a walk whose edges are all different (see Exercise 13(c)).
> - *Graf eulerowski* / *pół-eulerowski* are **Eulerian** / **semi-Eulerian**, *graf hamiltonowski* / *pół-hamiltonowski* are **Hamiltonian** / **semi-Hamiltonian**, *kostka* is the **cube** (hypercube graph) $Q_k$.
> - Some pages contain the teacher's hints or answers (often printed in light grey or in colour). They are marked below as **Teacher's hint** or **Teacher's answer**.

## 7. Graphs

### Exercise 1

Draw the graph $G$ whose vertex set is $V(G) = \{v_1, v_2, v_3, v_4\}$ and whose adjacency matrix is given below.

$$
M = \begin{array}{c|cccc}
 & v_1 & v_2 & v_3 & v_4 \\ \hline
v_1 & 1 & 1 & 1 & 3 \\
v_2 & 1 & 0 & 2 & 0 \\
v_3 & 1 & 2 & 2 & 0 \\
v_4 & 3 & 0 & 0 & 0
\end{array}
$$

(The matrix is handwritten in the sheet. The entry $2$ in row $v_2$, column $v_3$ is circled, with the note: *"number of edges from $v_2$ to $v_3$"*.)

### Exercise 2

Draw the graph $G$ which is a **directed** graph with vertex set $V(G) = \{v_1, v_2, v_3, v_4\}$ and edge set given by the adjacency relation

$$
E(G) = R = \{(v_1, v_1), (v_2, v_2), (v_1, v_2), (v_2, v_1), (v_2, v_3), (v_3, v_4)\}.
$$

### Exercise 3

Graphs 1 and 2 are given below. Give a formal representation of these graphs, specifying the vertex set $V(G)$, the edge set $E(G)$, and the table of the function $f$ that assigns to each edge its endpoints.

Also give the adjacency matrices of these graphs.

![[v2ex07_p23_graphs-1-and-2.svg|460]]

### The handshake theorem & the number of walks of a given length between vertices

### Exercise 4

Draw a graph with the given properties, or prove that no such graph exists.

(a) A graph with 4 vertices of degrees $1, 1, 3, 3$.

(b) A graph with 4 vertices of degrees $1, 1, 2, 3$.

### Exercise 5

(a) Draw all five regular graphs on four vertices, each vertex of degree $2$.

(b) Draw all regular graphs on four vertices, each vertex of degree $3$, with no loops and no multiple edges.

(c) Draw all regular graphs on five vertices, each vertex of degree $3$.

### Exercise 6

An undirected $6$-regular graph $G$ has $27$ edges. How many vertices does $G$ have?

### Exercise 7

A graph $G$ has vertices of degrees $0, 2, 2, 3$ and $9$. How many edges does $G$ have?

### Exercise 8

Is it possible that in a group of $15$ people every person has exactly $5$ friends within the group? (We assume that friendship is a symmetric relation: if $x$ is a friend of $y$, then $y$ is a friend of $x$.) Justify your answer.

### Exercise 9

(a) A graph with $21$ edges has $7$ vertices of degree $1$, $3$ vertices of degree $2$, $7$ vertices of degree $3$, and the remaining vertices have degree $4$. How many vertices does it have?

(b) What would the answer to (a) be if the graph also had $6$ vertices of degree $0$?

### Exercise 8.1

Suppose that all vertices of a graph $G$ have degree $p$, where $p$ is an odd number. Show that the number of edges of $G$ is a multiple of $p$.

### Exercise 8.2

Pola won a discount on British Airways flights from Warsaw to New York, on the condition that her journey consists of **5 direct flights** between any of the cities. In how many ways can Pola fly from Warsaw to New York using the British Airways discount? (Below is a diagram of all the connections between the cities covered by the discount; each line is one direct flight.)

![[v2ex07_p24_flight-network.svg|620]]

### Exercise 9 (repeated in the sheet)

(a) A graph with $21$ edges has $7$ vertices of degree $1$, $3$ vertices of degree $2$, $7$ vertices of degree $3$, and the remaining vertices have degree $4$. How many vertices does it have?

(b) What would the answer to (a) be if the graph also had $6$ vertices of degree $0$?

### Exercise 9.1

In a group of $5$ people $\{$Ania, Bartek, Czarek, Dagmara, Emilia$\}$, Ania knows $3$ people, Bartek knows everybody, and Czarek and Dagmara know two people each.

(a) How many people can Emilia know? And how many must she know?

(b) Draw a graph representing one of the possibilities from (a).

(c) Based on the answer to (b), draw a graph representing the relation of *not knowing* each other.

### Complete graphs, cycles, walks, simple paths

### Exercise 10

(An example for the mock test.) Prove that for $n > 0$ the number of edges of $K_n$ equals $\dfrac{n(n-1)}{2}$.

> **Teacher's answer (in the sheet):** We have three proofs.
>
> 1. As the solution of the recurrence $\kappa_1 = 0$, $\kappa_n = \kappa_{n-1} + n - 1$.
> 2. $\binom{n}{2}$: realising that every edge is a $2$-element subset of an $n$-element set.
> 3. A proof by induction. We assume that the formula holds for $n - 1$, i.e. $\frac{(n-1)(n-2)}{2}$. We build $K_n$ from $K_{n-1}$ as follows: we add the $n$-th vertex to the $n - 1$ vertices. This extra vertex must be joined by an edge to each of the remaining $n - 1$ vertices, so in total there will be $\frac{(n-1)(n-2)}{2} + n - 1$ vertices, which gives $\frac{n(n-1)}{2}$. (This proof is similar to the argument justifying the recursive formula.)

### Exercise 11

How many subgraphs isomorphic to $K_5$ does the graph $K_9$ contain? And how many subgraphs isomorphic to $K_i$ does the graph $K_n$ contain, for $n \ge i$?

### Exercise 12

Consider the complete graph $K_n$, where $n > 2$.

(a) Find the number of cycles of length $n$ in $G$.

(b) How many cycles are there altogether in the complete graph on $5$ vertices?

### Exercise 13

Consider $K_n$, where $n > 3$.

(a) Find the number of walks of length $3$.

(b) Find the number of walks of length $3$ in which no vertex is repeated.

(c) Find the number of simple paths of length $3$, i.e. walks made of distinct edges.

### Exercise 13.1

The *girth* of a graph is the length of the shortest cycle in that graph.

Determine the girths of the graphs $K_9$, $K_{5,7}$, $Q_5$.

### Exercise 14

Consider the complete graph $K_8$ with vertices $v_1, v_2, \dots, v_8$.

(a) How many subgraphs of $K_8$ are isomorphic to $K_5$?

(b) How many simple paths are there leading from vertex $v_1$ to vertex $v_2$ that have three or fewer edges?

(c) How many simple paths with three or fewer edges are there altogether in $K_8$?

### Exercises on $K_{n,m}$ (numbered 1 to 3 in the sheet)

1. How many cycles of length $4$ are there in the complete bipartite graph $K_{n,m}$, where $n, m \ge 2$?

   > **Teacher's answer (very faint in the sheet):** $\binom{n}{2}\binom{m}{2}$.

2. What is the maximum length of a cycle in the complete bipartite graph $K_{n,m}$, where $n, m \ge 2$?

3\*. How many cycles of maximum length are there in $K_{n,m}$, where $n, m \ge 2$?

### Exercise 15

Is the following theorem true: *if a graph has at least as many edges as vertices, then it contains a cycle*?

### Exercise 16\*

(a) Show that there are exactly $2^{\binom{n}{2}}$ labelled simple graphs on $n$ vertices.

> **Teacher's hint (in light grey, written in English in the sheet):** Consider a set of $n$ vertices. Now consider each unordered pair of vertices $\{u, v\}$ denoting an edge between those vertices. There are $\binom{n}{2}$ such edges, as in the complete graph, and every set of those pairs denotes a graph with the edges corresponding to each pair in the set. There are $\wp\left(\binom{n}{2}\right)$ subsets of such edges, each corresponding to a simple (not necessarily connected) graph with $n$ vertices. The size of the set $\wp\left(\binom{n}{2}\right)$ is $2^{\binom{n}{2}}$.

(b) How many of these graphs have exactly $m$ edges?

> **Teacher's answer (in light grey):** $\dbinom{\binom{n}{2}}{m}$.

### Exercise 17\*

A simple graph that is isomorphic to its complement is called *self-complementary*. Prove that if $G$ is self-complementary, then $G$ has $4k$ or $4k + 1$ vertices, where $k$ is an integer.

### Exercise 18\*

If $G$ is a simple graph with at least two vertices, prove that $G$ must contain at least two vertices of the same degree.

> **Teacher's answer (in light grey):** We use the pigeonhole principle. We express the solution in the language of simple graphs. We have $n$ vertices. Note that the largest possible degree is $n - 1$. Moreover, if there is a vertex of this degree in the graph, then at the same time there cannot be a vertex of degree $0$. So we have $n$ vertices but only $n - 1$ possible degrees, i.e. $1, 2, \dots, n - 1$. Hence, by the pigeonhole principle, at least $2$ vertices will have the same degree.

### Euler graphs, Hamiltonian graphs, bipartite graphs, cubes

### Exercise 2 (printed in blue in the sheet)

(i) Draw a graph on $6$ vertices with the following vertex degree sequence: $(3, 3, 5, 5, 5, 5)$. Is there a simple graph with these degrees?

(ii) How do the answers to (i) change if the vertex degree sequence is $(2, 3, 3, 4, 5, 5)$?

### Exercise 9

Is the cube (hypercube graph) $Q_k$ a regular graph? If so, of what degree? How many edges does it have?

> **Teacher's answer (in light grey):** it has $2^k$ vertices and $k\,2^{k-1}$ edges, and it is regular of degree $k$.

### Exercise 10

Give an example (if one exists) of each of the following:

(i) a bipartite graph that is regular of degree $5$;

(ii) a bipartite Platonic graph;

(iii) a $3$-regular graph with $11$ vertices;

(iv) a graph (other than $K_4$, $K_{4,4}$ or $Q_4$) that is regular of degree $4$.

### Exercise 11

Prove that if $G$ is a bipartite graph, then every cycle of $G$ has even length.

### Exercise 12

An old puzzle shows a five-room house with sixteen doors, as in the picture. The problem is to imagine how one could walk around the whole house, passing through every door exactly once.

(a) Is it possible to walk like this? Justify your answer.

(b) Can one close one (or more) pair of doors so as to change the answer to (a)?

The sheet shows a 3D drawing of the house; below it is redrawn as a floor plan seen from above. Every gap in a wall is a door. The room letters $A$ to $E$ are added here for reference.

![[v2ex07_p26_five-room-house.svg|520]]

### Exercise 13

Is it possible for an insect moving along the edges of a cube to pass along every edge exactly once? Justify your answer.

### Exercise 14

Which of the following graphs are (a) Eulerian, (b) semi-Eulerian?

(i) The complete graphs $K_n$

(ii) The complete bipartite graphs $K_{n,m}$

(iv) The cube $Q_k$

(Item (iii) is missing in the sheet.)

### Exercise 15

Which of the following graphs are (a) Hamiltonian, (b) semi-Hamiltonian?

(i) The complete graphs $K_n$

(ii) The complete bipartite graphs $K_{n,m}$

(iv) The cube $Q_k$

### Exercise 16

(a) Prove that if a bipartite graph $G$ has an odd number of vertices, then it is not Hamiltonian.

(b) Deduce from this that the graph shown in the figure below is not Hamiltonian.

![[v2ex07_p27_hexagonal-graph.svg|340]]

### Exercise 17

Draw (if possible) a graph which is:

1. Eulerian and Hamiltonian
2. Eulerian and not Hamiltonian
3. Hamiltonian and not Eulerian
4. Eulerian and semi-Hamiltonian
5. Eulerian and not semi-Hamiltonian
6. Semi-Eulerian and Hamiltonian
7. Semi-Eulerian and semi-Hamiltonian
8. Semi-Eulerian and not Hamiltonian
9. Semi-Eulerian and not semi-Hamiltonian
10. Semi-Hamiltonian but not Hamiltonian
11. Eulerian and semi-Eulerian.

### Exercise 17.1

Draw (i) the smallest semi-Eulerian graph, (ii) the smallest Eulerian graph, (iii) the smallest Eulerian graph that is not Hamiltonian.

### Exercise 5 (pasted from a textbook, with the teacher's handwritten answers)

(a) How many Hamilton cycles does the graph $K_{n,n}$ have, for $n \ge 2$? (Treat cycles as different if they have different starting points or different vertex sequences.)

> **Teacher's answer (handwritten):** $(n!)^2 \cdot 2$.

(b) How many Hamilton paths are there in $K_{n,n-1}$, for $n \ge 2$?

> **Teacher's answer (handwritten):** $(n-1)!\,n!$.

(The pasted excerpt is cut off below (b); the beginning of a part (c) is not legible.)

### Exercise 18

If a graph $G$ has an Euler path (i.e. it is semi-Eulerian), is there a vertex $v$ in $G$ from which one can set off, pass along every edge exactly $6$ times, and return to $v$ (finish the walk at $v$)? Justify your answer.

### Exercise 19

In an arbitrary graph, must the number of vertices of odd degree be even? Justify your answer.

### Gray codes

A **Gray code** of length $n$ is a sequence of all $2^n$ different strings of $n$ binary digits, arranged so that **two consecutive strings differ in exactly one digit and the last string differs in exactly one digit from the first string**. For example, **00, 01, 11, 10** is a Gray code of length $2$.

### Exercise 20

Give two examples of Gray codes of length $3$.

### Exercise 21

Show that Gray codes of length $n$ always exist.

### Exercise 22

The **complement of a graph** $G$ is the graph with vertex set $V(G)$ that has an edge between distinct vertices $v$ and $w$ if $G$ has no edge joining $v$ and $w$. For example, the complement of every complete graph $K_n$ is the graph with no edges and $n$ vertices.

![[v2ex07_p28_complement-example.svg|300]]

(a) Draw the complement of the graph shown in the figure above.

(b) How many components does the complement from (a) have?

(c) Show that if $G$ is not connected, then its complement is connected.

> **Teacher's proof (in green, written in English in the sheet):** Let $G$ be a disjoint graph on $n > 1$ vertices made up of $k$ parts. Without loss of generality group two (nonempty) super parts of $G$, call them $A$ and $B$, each containing $j$ and $k - j$ parts. The complement of $G$ will connect each vertex in $A$ with each vertex in $B$, thus forming a bipartite graph $K_{|V(A)|,\,|V(B)|}$ spanning all $n$ vertices. Hence it will be connected. $\blacksquare$
>
> (The sheet writes "bitartrate graph $N(|V(A)|, |V(B)|)$"; this is a typo for the complete bipartite graph $K_{|V(A)|,|V(B)|}$.)

(d) Give an example of a graph that is isomorphic to its complement.

(e) Is the converse of the statement in (c) true? *If the complement of $G$ is connected, then $G$ is not connected.*

### Exercise 23

Let $G$ be a simple graph with $n$ vertices and $|E(G)|$ edges. How many edges does its complement have?

### Exercise 24

Show that the complement of a regular graph is also a regular graph.

### Theorem

> Suppose that a graph $G$ has no loops and no multiple edges, and $|V(G)| = n \ge 3$. If
>
> $$\deg(v) + \deg(w) \ge n$$
>
> for every pair of vertices $v$ and $w$ that are not joined by an edge, then the graph $G$ is Hamiltonian.

(This is Ore's theorem.)

### Exercise 25

Let $G$ be the graph with vertex set $\{0, 1\}^3$ and edges between the vertices that differ in two or three positions. Does $G$ contain a Hamilton cycle?

### Exercise 26

Show that every complement of the graph $Q_n$, for $n \ge 3$, is a Hamiltonian graph.

### Exercise 27

(i) Find four Hamilton cycles in $K_9$, no two of which share an edge. *(There are 4.)*

(ii) What is the length of the Hamilton cycles in $K_n$?

(iii)\* What is the maximum number of edge-disjoint Hamilton cycles in $K_{2k+1}$?

> **Teacher's answer (partly in light grey, partly in red):** Answer: $k$. Show that: $\dfrac{\binom{2k+1}{2}}{2k+1} = k$.

### Exercise 28

A simple graph that is isomorphic to its complement is called *self-complementary*. Prove that if $G$ is self-complementary, then $G$ has $4k$ or $4k + 1$ vertices, where $k$ is an integer.

### Exercise 29\*

(a) Show that there are exactly $2^{\binom{n}{2}}$ labelled simple graphs on $n$ vertices.

(b) How many of these graphs have exactly $m$ edges?

### Exercise 30

If the graphs $G_1$, $G_2$ and $G_3$ are isomorphic, and $G_3$ is not isomorphic to a graph $H$, can $G_1$ or $G_2$ be isomorphic to $H$?

### Exercise 31

Prove that every cube (hypercube graph) $Q_n$, for $n \ge 2$, contains a Hamilton cycle. (Induction.)
