# Logic (dr Popieluch): Classical Propositional Calculus (*Klasyczny rachunek zdań*)

> Translated from `pdf/KLASYCZNY RACHUNEK ZDAŃ (MP) 2024-25.pdf` (27 pages).
> Polish terms are given in italics in parentheses, e.g. **tautology** (*tautologia*), so you can match them with the original.
> Every page carries the header *"WSB, Subject: **Logic**, dr Mariusz Popieluch"*. The Polish abbreviation **KRZ** (*klasyczny rachunek zdań*) is translated as **CPC** (classical propositional calculus).
> Phrases the teacher highlights in colour are rendered here in **bold**; boxed definitions are rendered as quotation blocks.

## 1. Foundations of the classical propositional calculus (CPC) (*podstawy klasycznego rachunku zdań*)

The assumption of classical logic (*logika klasyczna*) is that all the sentences it considers are **either true or false**. The principles established by this logic do not have to apply to other sentences. The subject of the **logical calculus** (*rachunek logiczny*) is to establish the structural criteria of the truth of sentences and of their consistency (*niesprzeczność*), and to study the formal criteria of entailment (*wynikanie*).

(The name "calculus" has a tradition in philosophy. G. W. Leibniz is the author of a programme of formalisation that would turn discourse into calculation, and of the slogan *"Calculemus"*. Leibniz believed that it would be possible to build a machine performing logical operations. This calculus is the activity of mechanically transforming symbols.)

The subject of **semantics** (*semantyka*) is the study of the relations between linguistic signs and what those signs refer to. The basic semantic relations are the relations of **meaning** (*znaczenie*) and **denotation** (*oznaczanie*). Meaning is the way a sign is understood, and the relation between a sign and its meaning is called the relation of meaning. The relation of denotation, in turn, connects a sign with the object or property that the sign is supposed to describe or point to in an act of use (utterance).

In many cases the meaning of a name is the set of features possessed by the objects it describes. For example, the meaning of the name "the current President of the Republic of Poland" is the set of features characterising the person who holds this responsible function in the structure of the Republic of Poland.

Since linguistic signs can have many different meanings, and can also denote many different classes of objects, establishing the relations of meaning and denotation may not be easy. This applies in particular to expressions of natural language. Almost all terms of that language are ambiguous. One can see this by trying to fix the meanings of the Polish words *zamek* (a castle, a lock, or a zip) and *tryb* (a mode, a grammatical mood, or a cogwheel).

**Syntax** (*syntaktyka*, the study of sentence structure, *nauka o składni*) is the general study of the kinds of signs and of the rules for combining them into compound expressions. **It is therefore a kind of logical grammar.** The basic syntactic categories distinguished in logic are the categories of names and sentences. The most important derived category is the category of functors (*funktory*), which are expressions that join other expressions into more complex ones.

The classical propositional calculus (CPC) is the basic system of classical logic. Its **syntax** analyses the complexity of sentences as a function of the sentence-forming functors (*funktory zdaniotwórcze*) with sentential arguments that are used, that is, of the sentential connectives (*spójniki zdaniowe*). Its **semantics** describes the properties of these connectives using truth and falsehood.

### 1.1. The notion of a sentence in the logical sense (*pojęcie zdania w sensie logicznym*)

Of all the syntactically correct sentences of a language (everyday or scientific), we will be interested in those that can be assessed from the point of view of truth and falsehood. In other words, **we take into account only correctly built declarative sentences** (*zdania oznajmujące*).

We will call such sentences **sentences in the logical sense** (*zdania w sensie logicznym*), and **truth and falsehood will be called logical values** (*wartości logiczne*), also called truth values. So we see that, because of the chosen two-valued semantics, the sentences in the logical sense will be exclusively the sentences to which we can assign one of these values.

Truth and falsehood are assigned to true sentences and false sentences respectively. **A sentence is true if the reality it describes is as the sentence says. A sentence is false if things are not as it says.**

These descriptions refer to the so-called classical definition of truth (*klasyczna definicja prawdy*), given by Aristotle:

> *To say of what is that it is, and of what is not that it is not, is to speak the truth; while to say of what is that it is not, or of what is not that it is, is to speak falsely.*

Descriptions of this kind suffice to establish the truth and falsehood of various sentences, in particular sentences of everyday language describing the reality around us. The classical definition of truth has been the subject of many discussions and polemics, especially in the context of its application to natural language.

An important redefinition of this notion was carried out in the 1930s by the eminent Polish logician Alfred Tarski. Tarski reduced the assessment of the truth of sentences to the agreement of what they say with the facts. (Object language versus metalanguage: a reference to the liar paradox.)

As in Tarski's now classic example:

> The sentence 'Snow is white' is true if and only if snow is white.

**Example.** The following sentences are sentences in the logical sense:

1. George W. Bush's presidency ended in 2009.
2. French is an official language of Peru.
3. Bolesław the Brave liked jogging.

If we know the truth value of a sentence (we know that it is true or that it is false), then it is thereby a sentence in the logical sense (that is, the truth value of a sentence is a sufficient condition for regarding that sentence as a sentence in the logical sense). This is the case for the first two sentences of the example: 1) is true, 2) is false. Note, however, that in the case of historical sentences such as 3), assigning a truth value may turn out to be difficult.

At this point most people will protest, claiming that in the times of Bolesław the Brave jogging was unknown and therefore could not have been practised, so the last sentence should be regarded as false. Perversely, however, we will call this assessment into question: everything we know about the king and about jogging is based on historical evidence. The quality of the available sources of information significantly affects the value we assign to the sentence. Knowledge obtained in this way, however, does not have to correspond to the actual state of affairs. After all, there is no evidence at all that jogging was *not* known in the times of Bolesław the Brave. Even Bolesław himself might not have existed: he might have been a literary character, and so on.

**Sentence 3), however, is a declarative sentence** (a sentence that predicates something) **to which, regardless of the actual state of affairs, one of the truth values can be assigned.**

> **Although we may not know which of the states holds, exactly one of the truth values is assigned to the sentence. Hence knowing the truth value of a sentence is a sufficient but not a necessary condition** (because sometimes this value is simply unknown) **for regarding it as a sentence in the logical sense.**

**The same holds for not yet proven mathematical hypotheses** (*hipotezy matematyczne*), i.e. mathematical conjectures: we do not know at present whether a given hypothesis is true or not, but in a certain timeless sense it is (it must be) *already* true or false. This follows from the fact that mathematical hypotheses are not contingent in character, but rather necessary.

The basic kinds of sentences that **are not subject to assessment from the point of view of truth and falsehood**, and hence are not sentences in the logical sense, are:

- ✗ questions (*pytania*),
- ✗ normative sentences (*zdania normatywne*),
- ✗ imperative sentences (*zdania rozkazujące*), i.e. commands,
- ✗ evaluative sentences (*zdania oceniające*).

**Example.** A question: 'Is Bartek at school today?', a norm: 'Love thy neighbour as thyself', a command: 'Attention!', an evaluation: 'Love is the highest good'.

Some sentences that are not subject to truth assessment contain elements characteristic of sentences in the logical sense. For example, part of the question quoted above is the sentence "Bartek is at school today", which is subject to truth assessment; or they are expressed in the form of declarative sentences, as for example the norm and the evaluation in the last example. In logic there are theories of questions, norms, commands and evaluations that use classical logic to some extent.

### Exercises

**1.** Is the following sentence true or false? Is it a sentence in the logical sense?

> **This sentence is false.**

**2.** Is the given utterance a sentence? If so, is it a sentence in the logical sense, or a sentence of another kind?

a) The man who went away. b) Please check today's stock market results.

c) Even-toed ungulates have an odd number of hooves. (In Polish, *parzystokopytne*, literally "even-hoofed", makes the wordplay explicit.) c') Squares have three sides.

d) The value of Penderecki's works is beyond doubt.

e) Neo lived in the Matrix. **f) Galantine is a way of preparing a duck dish.**

g) Next year there will be a solar eclipse.

h) Yesterday it snowed. h') A million years ago it rained.

i) Tomorrow it will rain in Warsaw. j) Tomorrow it will not rain in Warsaw.

k) Tomorrow it will either rain in Warsaw or it will not rain.

**l) Sentence (m) is true. m) Sentence (l) is false.**

n) Mariusz is taller than 190 cm and shorter than 180 cm.

o) How much does this sausage cost?

p) If today were Sunday, the present lecture would not be taking place.

r) There is intelligent extraterrestrial life.

s) Ania claims that the value of Penderecki's works is beyond doubt.

t) Let this cursed drought finally end!

u) I hope that this cursed drought will end soon.

v) Hippopotamuses are magnanimous. v') The number seven is green.

w) It is good to defend the weaker against being harmed by the stronger.

x) Mariusz said that it is good to defend the weaker against being harmed by the stronger.

**3. Discussion.** Compare sentences expressing mathematical hypotheses with declarative sentences about contingent events in the future. How do these kinds of sentences differ?

### 1.2. Sentential connectives and compound sentences (*spójniki zdaniowe i zdania złożone*)

Sentential connectives (*spójniki zdaniowe*) are sentence-forming functors with sentential arguments. Classical logic has extracted the following **connectives** from everyday reasoning:

| Connective | Symbol | Reading |
|---|---|---|
| **negation** (*negacja*) | $\sim$ | $\sim\alpha$ is read "it is not true that $\alpha$" |
| **implication** (*implikacja*) | $\to$ | $\alpha \to \beta$ is read "**if $\alpha$, then $\beta$**", also "**$\beta$, if $\alpha$**" |
| **disjunction** (*alternatywa*) | $\vee$ | $\alpha \vee \beta$ is read "$\alpha$ or $\beta$" |
| **conjunction** (*koniunkcja*) | $\wedge$ | $\alpha \wedge \beta$ is read "$\alpha$ and $\beta$" |
| **equivalence** (*równoważność*) | $\equiv$ | $\alpha \equiv \beta$ is read "$\alpha$ if and only if $\beta$" |

In an implication, the sentence $\alpha$ is called the **antecedent** (*poprzednik*) of the implication and the sentence $\beta$ the **consequent** (*następnik*) of the implication.

The connectives listed occur very often in everyday and scientific reasoning. The class of connectives of CPC is much richer; it will be described precisely a little later by means of a criterion referring to truth values.

**Example.**

- $\alpha$: *Ania likes sweets.*
- $\beta$: *Ania likes chocolate.*

$\alpha \to \beta$: ***If** Ania likes sweets, **then** Ania likes chocolate.*

$\sim\alpha \wedge \beta$: *Ania does not like sweets **but** she likes chocolate.*

> **A simple sentence** (*zdanie proste*), also called a categorical sentence (*zdanie kategoryczne*), is a sentence that does not contain a connective in the role of the main functor (*funktor główny*). This group includes:
>
> - subject-predicate sentences (*zdania podmiotowo-orzecznikowe*),[^1]
> - \* **classical categorical sentences** (*klasyczne zdania kategoryczne*),
> - general sentences (*zdania ogólne*),
> - existential sentences (*zdania egzystencjalne*),
> - relational sentences (*zdania relacyjne*).

\* Aristotle distinguished four types of sentences predicating relationships between categories, the so-called **categorical sentences**:

| Schema | Name | Example |
|---|---|---|
| Every S is P. | (universal affirmative) | *All birds lay eggs.* |
| Some S are P. | (particular affirmative) | *Some mammals lay eggs.* |
| No S is P. | (universal negative) | *No cat is winged.* |
| Some S are not P. | (particular negative) | *Some rolls are not fresh.* |

[^1]: The *predicative* (*orzecznik*) is the part of a nominal predicate that describes the subject. Example: *Ania is a glutton.* 'Ania' is the subject, 'is a glutton' is the (nominal) predicate, and 'a glutton' is the predicative.

Categorical sentences have a subject-predicate structure. Hence the use of the symbols S and P to denote the **subject** (*podmiot*) and the **predicate** (*orzecznik*), in Latin ***subiectum*** and ***praedicatum***, in the model schemas of sentences of this kind. Syllogistics (*sylogistyka*) additionally assumes that S and P are non-empty general names.

**General sentences** begin with a quantifier (*kwantyfikator*) indicating, in a given context, the totality of objects. The classical categorical sentences with the schemas *Every S is P* and *No S is P* are general sentences. **Existential sentences** state the existence of objects and begin with the quantifier "There exists"; special sentences of this kind are the classical categorical sentences with the schemas *Some S are P* and *Some S are not P*. The last group of simple sentences, **relational sentences**, are sentences describing relationships (relations) between objects.

**Example.**

General sentence: "Every human being is a scoundrel or a cynic". **(\*)**

Existential sentence: "There are decent people".

Relational sentences: "Antek is taller than Kama", "Kutno lies north of Łódź".

It is worth mentioning at this stage that in the language of CPC **general, existential and relational sentences are analysed as simple sentences**. In the classical predicate calculus things are different: there we have additional linguistic elements, such as quantifiers, predicates (*predykaty*) and relation symbols, operating on simple objects, which are names (*nazwy*). That is, whereas in CPC the linguistic atoms are **simple sentences**, in the predicate calculus such atoms are **names**. So in this richer language, the predicate calculus, the sentences above are compound expressions.

**A compound sentence** (*zdanie złożone*) is a sentence containing a connective in the role of the main functor:

1. **negational** (*negacyjne*): sentences with the structure $\sim\alpha$
2. **implicational** (*implikacyjne*): sentences with the structure $\alpha \to \beta$
3. **disjunctive** (*alternatywne*): sentences with the structure $\alpha \vee \beta$
4. **conjunctive** (*koniunkcyjne*): sentences with the structure $\alpha \wedge \beta$
5. **equivalential** (*równoważnościowe*): sentences with the structure $\alpha \equiv \beta$

**Example.** Compound sentences of each kind, in a linguistic **style** as free as possible:

1. I will not go to the cinema today.
2. I will give you the bike back, provided you give in.
3. Adam loves Ewa or Zosia.
4. Man shoots, but the Lord God carries the bullets. (A Polish proverb, roughly "man proposes, God disposes".)
5. A quadrilateral is a square if and only if it has equal sides and equal angles.

The degree of complexity of a sentence depends on the number and arrangement of its connectives. The sentences that are the arguments of the main connective may themselves be compound. In turn, the arguments of the main connective of these component sentences may again be compound sentences, and so on. As a result, reconstructing the structure of some sentence may lead to a fairly elaborate schema, in which it will be necessary to separate the component parts by means of parentheses.

To reconstruct the schemas of compound sentences we use:

- sentential variables (*zmienne zdaniowe*): $p, q, r, \ldots$
- parentheses (*nawiasy*): $(\ )$
- connective symbols (*symbole spójników*): $\sim, \to, \vee, \wedge, \equiv$

Sentential variables are symbols representing arbitrary sentences. Parentheses play the role of punctuation marks. The connectives represent negation, implication, disjunction, conjunction and equivalence respectively.

IMPORTANT: When reconstructing the schemas of sentences of a natural or artificial language, **sentential variables should be used exclusively to represent simple sentences.** The schema obtained in this way presents the structure of the sentence under consideration most accurately and is its **main schema** (*schemat główny*).

**Example.**

**1.** Consider the sentence: *If I win the lottery, then I will be rich, provided there is no inflation.* To reconstruct the schema of the sentence, we find the successive simple sentences in it and assign sentential variables to them: *I will be rich, provided there is no inflation* = *If there is no inflation, then I will be rich*

$(p \to q) \to \sim r$.

(This intermediate schema is shown as is in the original; the main schema, given below, is different.)

- $p$: I win the lottery,
- $q$: I will be rich,
- $r$: there is inflation.

The main schema of the sentence is the formula: $p \to (\sim r \to q)$.

**2.** Consider the sentence: *If psychopaths are dangerous only when their energy does not run out or they are not properly neutralised, then doctors should supply their carers with pharmacological agents and inform them about the procedures to follow.*

- $p$: psychopaths are dangerous,
- $q$: the psychopaths' energy runs out,
- $r$: the psychopaths are neutralised,
- $s$: doctors should supply the carers with pharmacological agents,
- $t$: doctors should inform the carers about the procedures to follow.

The main schema of the sentence is the formula: $(p \to (\sim q \vee \sim r)) \to (s \wedge t)$.

The examples show some of the problems encountered while reconstructing the schemas of sentences, especially utterances of **everyday language**. Sophisticated linguistic styles and changes of word order contribute considerably to "complicating" the standard procedure. The presence of pronouns, and especially their clumsy use, can effectively distort the sense of an utterance and make it hard to read its structure. Syntactic defects may also be caused by special combinations of connectives.

**Example.** Considering the sentence: *I will fall in love and I will be happy or I will learn the taste of life*, we easily come to the conclusion that its schema could be either of the expressions:

$$
(p \wedge q) \vee r
$$

$$
p \wedge (q \vee r)
$$

Without knowing the speaker's intention, however, one cannot decide which of the notations is the correct and only schema of the sentence.

### Exercises

**1.** Identify which group of simple sentences the following sentences belong to, i.e. general, existential, relational.

a) Tomato soup is better than cabbage soup.

b) There is intelligent extraterrestrial life.

c) Not all football hooligans are aggressive.

d) Mammals feed their young with milk.

e) Ania earns more than Aneta.

f) Every diligent student does the logic homework.

g) There are no honest politicians.

h) Some mammals lay eggs.

i) There happen to be tall Pygmies.

**2.** Build the schemas of the following sentences (starting by identifying the simple sentences):

a) It is not true that if I do not go to the doctor, I will be ill.

b) If Piotr does not pass the exam, he will not become an engineer.

c) I will not be happy if my plans collapse.

d) It is not true that if I study and attend classes, I will not pass.

e) The river flooded despite the severe drought.

**3.** Paraphrase the given sentences so that the symbolism of CPC can be applied to them, and give their schemas:

a) The Minister of the Environment is currently not in the country.

b) Whenever I see a rottweiler without a muzzle, I reach for the pepper spray.

c) Perhaps this door-to-door salesman is a good soul to the bone, and perhaps he is incredibly naive.

d) Complaining about fate, we express frustration or else expect consolation.

e) Public opinion becomes, in short, the highest authority whenever society loses its higher ideals, sinking into hedonistic attitudes.

(T. Hołówka, 2005. *Kultura logiczna w przykładach* [Logical culture in examples]. PWN.)

**3.** (Numbered 3 again in the original.) Formulate, in a stylistically correct (and unambiguous) way, the sentences arising from the schemas given below by substitution:

- $p$: Freud's theory deserves to be called a science.
- $q$: Freud's theory can be confirmed by experiments.
- $r$: Freud's theory can be refuted by experiments.

$$
\begin{aligned}
& p \to (q \vee r) \\
& \mathbf{p \to (q \to r)} \\
& (q \wedge r) \to p \\
& p \to (\sim q \to r) \\
& \sim q \to (p \to r) \\
& (\sim q \wedge \sim r) \to \sim p \\
& \sim(\sim p \to (\sim q \wedge r))
\end{aligned}
$$

(The exercise comes from the textbook: B. Stanosz, *Ćwiczenia z logiki* [Exercises in logic].)

### 1.3. Syntax of CPC: formulas (*syntaktyka KRZ: formuły*)

To become better acquainted with the formal structure of the formulas of the CPC language, we will look at its formal (recursive) definition (*definicja rekurencyjna*). That is, we will now define the set of formulas of CPC.

The language of the classical propositional calculus is a formal language of sentential schemas. Its alphabet consists of *sentential variables*, *parentheses* and *connectives*. We assume that there are infinitely many sentential variables: if needed, to distinguish a larger number of variables, one may use indices, e.g. $p_1, p_2, p_3, \ldots, p_n$. Correctly built expressions of the propositional calculus will be called *formulas* (*formuły*).

We can also denote the set of all sentential variables by the letter $P$. That is, $P = \{p_n : n \in \mathbb{N}\}$.

> **The set of all formulas**, denoted ***For*** (*zbiór wszystkich formuł*), is defined as follows:
>
> **(i)** sentential variables are formulas, $P \subseteq For$,
>
> **(ii)** if $\alpha \in For$, then $(\sim\alpha) \in For$,
>
> **(iii)** if $\alpha, \beta \in For$, then $((\alpha) \to (\beta)) \in For$, $((\alpha) \vee (\beta)) \in For$, $((\alpha) \wedge (\beta)) \in For$, $((\alpha) \equiv (\beta)) \in For$,
>
> **(iv)** Nothing other than the elements specified in points (i) to (iii) is a formula of CPC.

To simplify the notation of formulas we will introduce an intuitive convention fixing the "binding strength" of the connectives. **We assume that the negation connective ($\sim$) binds most strongly.** This means that it applies to the formula that stands in the parenthesis opened immediately after it.

#### The binding strength of connectives in the classical propositional calculus (CPC) (*moc wiązania spójników*)

In the syntax of the language of the classical propositional calculus (CPC), a central aspect is recognising the structure of logical formulas. One of the key elements of this syntax is the hierarchy of binding strength (*hierarchia mocy wiązania*) of the logical connectives. The purpose of this hierarchy is to remove ambiguity in the interpretation of formulas, especially when parentheses are not used.

**Parentheses and unambiguity of formulas:** Parentheses in CPC serve to decide how the various connectives join the component sentences. When a formula contains parentheses, there is no doubt which parts of the sentence are bound together first. For example, the formula

$$
(\sim p \wedge q) \to r
$$

shows clearly that we first analyse the conjunction $\sim p \wedge q$, and only then consider the implication

$$
(\sim p \wedge q) \to r
$$

In practice, however, to simplify the notation we often omit parentheses, which makes it necessary to define rules for the hierarchy of connectives.

**The hierarchy of binding strength of connectives:** In the absence of parentheses, a formula must be interpreted according to the established hierarchy of binding strength of the logical connectives. The binding strength determines which connective "acts" first when there are no parentheses fixing the order. This is analogous to the rules for the order of operations in algebra; for example, in the algebraic expression

$$
5 + 2 \cdot 3
$$

we first perform the multiplication, and only second do we add 5 to the obtained product.

Below we present this hierarchy in order from the most strongly to the most weakly binding connectives. We will omit taking outer parentheses into account, since their presence is not significant.

**Negation ($\sim$)** The symbol $\sim$, corresponding to negation, has the highest binding strength. This means that negation always acts first. For example, in the formula

$$
\sim p \wedge q
$$

the negation $\sim p$ is considered before the conjunction, as if the formula had the form

$$
(\sim p) \wedge q
$$

**Conjunction ($\wedge$) and disjunction ($\vee$)** Both these connectives have the same binding strength, so it is necessary **to decide their order based on their position in the formula**. The rule here is: from left to right. For example, the formula

$$
p \wedge q \vee r
$$

is interpreted as $(p \wedge q) \vee r$, because conjunction and disjunction are considered in the order in which they appear. If we wanted the formula to be interpreted as $p \wedge (q \vee r)$, we should write it as $q \vee r \wedge p$.

**Implication ($\to$)** Implication has a weaker binding strength than conjunction and disjunction, which means that if it occurs in a formula without parentheses, the stronger connectives (e.g. $\sim$, $\wedge$ and $\vee$) must be considered first. For example, the formula

$$
p \wedge q \to r
$$

is interpreted as $(p \wedge q) \to r$, and not as $p \wedge (q \to r)$. If we wanted the formula to have that schema, the use of parentheses becomes necessary.

**Equivalence ($\leftrightarrow$, $\equiv$)** Equivalence has the weakest binding strength. This means that all other connectives (negation, conjunction, disjunction and implication) are considered before it. For example, the formulas

$$
p \equiv q \wedge r \qquad p \equiv q \to r
$$

are interpreted as $p \equiv (q \wedge r)$ and $p \equiv (q \to r)$ respectively.

So the hierarchy is as follows:

1. $\sim$
2. $\vee, \wedge$ (+ order of appearance)
3. $\to$
4. $\equiv$

The correct interpretation of the proper structure of formulas will be crucial when computing their truth values, just as when evaluating algebraic expressions in mathematics.

**Example.** The formula $(\sim(q))$ can be simplified to the formula $\sim q$. It is a negation. The formula $\sim((s) \wedge (t))$ can be simplified to $\sim s \wedge t$. We see that it is a conjunction.

In the example above, in the first formula the **main connective** (*spójnik główny*) is $\sim$, and in the second the main connective is $\wedge$.

> *Translator's note:* by the convention just stated ($\sim$ binds most strongly), the string $\sim s \wedge t$ is read as $(\sim s) \wedge t$, which is a different formula from $\sim(s \wedge t)$. To keep the main connective $\sim$ of $\sim((s) \wedge (t))$, one may only simplify it to $\sim(s \wedge t)$. The teacher's text is reproduced as written.

**Example.** According to this convention, the formula

$$
(r \wedge (\sim p)) \to ((q \vee (\sim r)) \wedge (\sim(q \equiv (p \vee r))))
$$

can be simplified as follows:

$$
r \wedge \sim p \to (q \vee \sim r) \wedge \sim(q \equiv p \vee r)
$$

Further removal of parentheses without changing the syntax of the formula is not possible. Note that this main schema has the form of an implication (implication is the main connective of this formula), because the conjunctions in the antecedent and the consequent bind more strongly than the implication.

Checking the syntactic correctness and reading off the structure of an expression of the propositional calculus consists in applying **Ajdukiewicz's procedure** (*procedura Ajdukiewicza*): searching for the main connectives successively in the whole expression, and then in its fragments, i.e. in the arguments of the successive connectives.

Because of the homogeneity of the expressions of CPC, it is not necessary to construct either a "proper sequence" or derivatives. Everything is done on the basis of the definition of formulas.

**Example.** Syntactic analysis (*syntaktyczny rozbiór*) of a formula according to Ajdukiewicz's procedure.

![[v2lec01_p11_ajdukiewicz-tree.svg|560]]

The analysis shows that the formula is correctly built from the variables $p, q, r$, the connectives $\sim, \vee, \wedge, \to$ and $\equiv$, and parentheses. It is also worth noticing that each of the variables $p, q, r$ occurred in the formula twice.

**A method analogous to the one given by Ajdukiewicz** is the following one, which works the other way round: it does not break the formula down into its prime components but, on the contrary, builds the formula from the ground up.

*Schematic construction of the sentences of the CPC language. Syntactic analysis/construction of a formula of the CPC language.* The recursive character of the definition of the formulas of the CPC language makes it possible to build them in an analogous way, starting from the sentential variables and building, step by step, the whole syntactic structure of compound sentences:

$$
(p \to (\sim q \vee \sim r)) \to (s \wedge t)
$$

| Step | Formula | Justification |
|---|---|---|
| 1. | $p$ | (**B**) |
| 2. | $q$ | (**B**) |
| 3. | $r$ | (**B**) |
| 4. | $s$ | (**B**) |
| 5. | $t$ | (**B**) |
| 6. | $\sim q$ | 2 (**R**$\sim$) |
| 7. | $\sim r$ | 3 (**R**$\sim$) |
| 8. | $(\sim q \vee \sim r)$ | 6, 7 (**R**$\vee$) |
| 9. | $(p \to (\sim q \vee \sim r))$ | 1, 8 (**R**$\to$) |
| 10. | $(s \wedge t)$ | 4, 5 (**R**$\wedge$) |
| 11. | $(p \to (\sim q \vee \sim r)) \to (s \wedge t)$ | 9, 10 (**R**$\to$) |

(**B** marks a basic formula, a sentential variable, by clause (i) of the definition; **R** with a connective marks the use of the rule for that connective, clauses (ii) and (iii). In the original, the justification of step 11 is misprinted as "4, 5".)

### Exercises

**1.** Build the schemas of the following sentences, and then carry out their syntactic analysis using Ajdukiewicz's procedure.

a) Ania and Antek work at the theatre.

b) I will study some logic or I will go to the pub.

c) Marek lasted until the end of the party, and Janusz dropped out before midnight.

d) If you have nothing, then you have nothing to lose.

e) I will learn to dance the waltz or I will start writing sonnets and I will learn to play the clarinet.

f) It is not true that if I get a promotion, then I will fire half the staff or cut salaries.

g) Jan will win Marzena's heart, provided he starts going to the gym regularly, and if he does not start going to the gym regularly, then either he will go to the tanning salon or he will not win Marzena's heart.

h) Othello loves Desdemona and Cassio loves Desdemona.

i) Othello is unhappy because $3 + 5 = 8$.

j) Othello is unhappy because he thinks that Desdemona loves Cassio.

k) If Jaś stands under Małgosia's windows every day or sends her letters on paper with little hearts, then Małgosia is not indifferent to him.

l) If the Self-Playing Hen or the Learned Salmon are somewhere nearby, then there will also be no trouble meeting Puss in Boots. (Characters from Polish fairy tales.)

### 1.4. Formal semantics of CPC: truth tables (*semantyka formalna KRZ: tabelki prawdziwościowe*)

The truth value of a sentence is not its only characteristic. The second element is its content (*treść*). The content of a sentence is what the sentence says, what it expresses or what it describes. **Semantics** introduces various ways of specifying content as what sentences contain. One possibility is to refer to the abstract notion of the proposition (*sąd*) expressed by the sentence.

If a sentential connective is insensitive to the contents of the sentences it joins, in the sense that the truth value of the compound sentence is a function of the truth values of the component sentences (*zdania składowe*) and does not depend on their contents, then we say that it is a **truth-functional** (*prawdziwościowy*) or *extensional* (*ekstensjonalny*) connective (with respect to truth and falsehood).

#### Semantic definition of the logical connectives (*semantyczna definicja spójników logicznych*)

All the sentential connectives considered so far are truth-functional connectives, and the way of expressing this fact is a description using zero-one tables (*tabelki zero-jedynkowe*), also called matrices (*matryce*). In the tables the values are the numbers 0 and 1, denoting falsehood and truth respectively. The negation function has one argument; the others are two-argument functions:

| $\alpha$ | $\sim\alpha$ |
|:-:|:-:|
| 1 | **0** |
| 0 | **1** |

| $\alpha$ | $\beta$ | $\alpha \to \beta$ |
|:-:|:-:|:-:|
| 1 | 1 | **1** |
| 0 | 1 | **1** |
| 1 | 0 | **0** |
| 0 | 0 | **1** |

| $\alpha$ | $\beta$ | $\alpha \vee \beta$ |
|:-:|:-:|:-:|
| 1 | 1 | **1** |
| 0 | 1 | **1** |
| 1 | 0 | **1** |
| 0 | 0 | **0** |

| $\alpha$ | $\beta$ | $\alpha \wedge \beta$ |
|:-:|:-:|:-:|
| 1 | 1 | **1** |
| 0 | 1 | **0** |
| 1 | 0 | **0** |
| 0 | 0 | **0** |

| $\alpha$ | $\beta$ | $\alpha \equiv \beta$ |
|:-:|:-:|:-:|
| 1 | 0 | **0** |
| 0 | 0 | **1** |
| 1 | 1 | **1** |
| 0 | 1 | **0** |

(The rows of the equivalence table are listed in a different order in the original; the table is reproduced as given.)

The tables given make precise the intuitions connected with the everyday understanding of the connectives in the following way:

- ($\sim$) **negation**: the negation of $\alpha$ ($\sim\alpha$) is a true sentence if and only if $\alpha$ is a false sentence,
- ($\to$) **implication**: the implication of $\alpha, \beta$ ($\alpha \to \beta$) is a false sentence if and only if $\alpha$ is a true sentence and $\beta$ is a false sentence,
- ($\vee$) **disjunction**: the disjunction of $\alpha, \beta$ ($\alpha \vee \beta$) is a false sentence if and only if $\alpha$ and $\beta$ are false sentences,
- ($\wedge$) **conjunction**: the conjunction of $\alpha, \beta$ ($\alpha \wedge \beta$) is a true sentence if and only if $\alpha$ and $\beta$ are true sentences,
- ($\equiv$) **equivalence**: the equivalence of $\alpha, \beta$ ($\alpha \equiv \beta$) is a true sentence if and only if $\alpha$ and $\beta$ have the same truth value.

**Some of these stipulations may raise doubts.** The implication table has met with justified criticism as a precise rendering of the conditional clause of natural language.

According to the implication table (also: material implication, *implikacja materialna*), the following sentences are true:

> If the moon is made of yellow cheese, then it is raining in Warsaw.
>
> If today is Monday, then Warsaw is the capital of Poland.

The sense of the connective fixed by this table, in line with the intentions of Philo of Megara (4th century BC), was questioned by many logicians of the modern era, and even became the reason for constructing non-classical logics.

**The motivation for such a semantic characterisation of implication** is that it is intuitively close to logical implication, from which we would expect that it meets the following criteria. We would like the following schemas of inference (*schematy wnioskowania*), with implication in the main role, to be *infallible* forms of inference (*niezawodne formy wnioskowania*):

<!-- Inference schemas as raw MathML: pandoc drops \hline, so the line above the conclusion is a cell border. -->
<math display="block"><mtable><mtr><mtd columnalign="left"><mi>α</mi><mo>→</mo><mi>β</mi></mtd></mtr><mtr><mtd columnalign="left"><mi>α</mi></mtd></mtr><mtr><mtd columnalign="left" style="border-top: 1px solid currentColor; padding-top: 2px"><mi>β</mi></mtd></mtr></mtable><mspace width="4em"/><mtable><mtr><mtd columnalign="left"><mi>α</mi><mo>→</mo><mi>β</mi></mtd></mtr><mtr><mtd columnalign="left"><mo>∼</mo><mi>β</mi></mtd></mtr><mtr><mtd columnalign="left" style="border-top: 1px solid currentColor; padding-top: 2px"><mo>∼</mo><mi>α</mi></mtd></mtr></mtable></math>

An example of the first schema, called *Modus Ponens* or the *rule of detachment* (*reguła odrywania*), is:

> If I am a stork, then I am a bird.\
> I am a stork.\
> So, I am a bird. 😊

An example of the second schema (called *Modus Tollens*) is:

> If I am a stork, then I am a bird.\
> I am not a bird.\
> So, I am not a stork. 😊

And that the following schema should *not* be an infallible form of inference:

<math display="block"><mtable><mtr><mtd columnalign="left"><mi>α</mi><mo>→</mo><mi>β</mi></mtd></mtr><mtr><mtd columnalign="left"><mi>β</mi></mtd></mtr><mtr><mtd columnalign="left" style="border-top: 1px solid currentColor; padding-top: 2px"><mi>α</mi></mtd></mtr></mtable></math>

Example:

> If I am a stork, then I am a bird.\
> I am a bird.\
> So, I am a stork. ☹️

The only truth-functional connective satisfying the conditions above is precisely $\to$. Once we have defined logical entailment (*wynikanie logiczne*), we will be able to prove this.

---

***BREAK***

---

#### Exercise (during the break)

**Question:** Which cards must be turned over in order to **check the validity** of the following statement about these cards?

> *Every card that has P on one side has 3 on the other side.*

![[v2lec01_p14_four-cards.svg|440]]

### 1.4.1 Formal semantics of CPC: valuations and interpretations (*wartościowania i interpretacje*)

Several times in earlier lectures and exercise classes we have used a phrase referring to a given combination of truth values assigned to the sentential variables, that is, to one of the rows of a truth table (*tabelka prawdziwościowa*).

#### Valuations (*wartościowania*)

Consider the following function:

$$
\begin{aligned}
& v : \{p, q\} \longrightarrow \{0, 1\} \\
& \qquad v(p) = 0 \\
& \qquad v(q) = 1
\end{aligned}
$$

Such functions are called **valuations** (*wartościowania*), for the obvious reason that they give values to the sentential variables. We see that for two sentential variables there are four such functions. More generally, for $n$ sentential variables there will be $2^n$ different valuations.

**Definition** (Valuation). More generally, we define valuations on the whole set of sentential variables (the original says "random variables"). The function $v$ is called a valuation:

$$
v : P \longrightarrow \{0, 1\}
$$

We can also ask about the truth value of an arbitrary formula for a given valuation. For this we need the notion of an interpretation of the set of formulas of CPC.

#### Interpretations (*interpretacje*)

A valuation can be extended *inductively* to a function $v : For \longrightarrow \{0, 1\}$ assigning truth values to all formulas. The function $v$ is called an **interpretation** (*interpretacja*).

| | |
|---|---|
| $v(\sim\alpha) = 1$ | if and only if $v(\alpha) = 0$ |
| $v(\alpha \to \beta) = 0$ | if and only if $v(\alpha) = 1$ and $v(\beta) = 0$ |
| $v(\alpha \vee \beta) = 0$ | if and only if $v(\alpha) = 0$ and $v(\beta) = 0$ |
| $v(\alpha \wedge \beta) = 1$ | if and only if $v(\alpha) = 1$ and $v(\beta) = 1$ |
| $v(\alpha \equiv \beta) = 1$ | if and only if $v(\alpha) = v(\beta)$ |

**Worth remembering:** every valuation can be extended to exactly one interpretation. For two identical valuations, the interpretations of the same formula are identical.

**Example.** Consider the formula $\sim p \to (p \vee q)$ and the following valuation:

$$
v : \{p, q\} \longrightarrow \{0, 1\}, \quad v(p) = 0, \quad v(q) = 1
$$

We are interested in the question of what the truth value of this formula is for the interpretation consistent with the given valuation. In the table below we see this solution, based on the inductive definition of interpretation. Starting from the valuation $v$ in the first two columns, we compute the values of successively more complex subformulas, all the way up to the value of the whole formula. Note that the values of all subformulas are computed in the order corresponding to the construction of the formula.

| $p$ | $q$ | $\sim p$ | $p \vee q$ | $\sim p \to (p \vee q)$ |
|:-:|:-:|:-:|:-:|:-:|
| 0 | 1 | 1 | 1 | 1 |

As we already mentioned, for two sentential variables there are four interpretations in total: this is the number of all 2-bit binary strings. The table below shows all these valuations together with the interpretations of the formula $\sim p \to (p \vee q)$. We see that the valuation discussed earlier is in the second row, highlighted in yellow in the original (here: the valuation columns in bold), and the (partial) interpretation resulting from it is highlighted in green (here: the remaining entries in bold).

| $p$ | $q$ | $\sim p$ | $p \vee q$ | $\sim p \to (p \vee q)$ |
|:-:|:-:|:-:|:-:|:-:|
| 1 | 1 | 0 | 1 | 1 |
| **0** | **1** | **1** | **1** | **1** |
| 1 | 0 | 0 | 1 | 1 |
| 0 | 0 | 1 | 0 | 0 |

#### Computing the truth value of compound formulas: the "zero-one" method (*metoda zero-jedynkowa*)

We have now defined all the truth-functional connectives by means of truth tables. This definition applies to sentences of any complexity. In other words, the component sentences of the defined formulas do not have to be simple sentences. If we want to compute the value of an implication whose component sentences are simple sentences, we can substitute truth values directly for the sentential variables to obtain the truth value of the whole sentence, according to the definition.

| $p$ | $q$ | $p \to q$ |
|:-:|:-:|:-:|
| 1 | 1 | **?** |
| 0 | 1 | **?** |
| 1 | 0 | **?** |
| 0 | 0 | **?** |

| $p$ | $q$ | $p \to q$ |
|:-:|:-:|:-:|
| 1 | 1 | **1** |
| 0 | 1 | **1** |
| 1 | 0 | **0** |
| 0 | 0 | **1** |

**Example.** But how do we compute the truth value of a formula whose component sentences (proper subformulas) are not simple? Consider the following formula: $\sim p \to (p \vee q)$.

Of course, the main connective of this formula is $\to$, so it is an implication, that is, it has the form $\alpha \to \beta$, where $\alpha = \sim p$ and $\beta = (p \vee q)$. So to establish its truth value, we must establish the truth values of its component sentences. We do this in a similar way as in the definition table.

| $p$ | $q$ | $\sim p$ | $p \vee q$ | **$\sim p \to (p \vee q)$** |
|:-:|:-:|:-:|:-:|:-:|
| 1 | 1 | ? | ? | |
| 0 | 1 | ? | ? | |
| 1 | 0 | ? | ? | |
| 0 | 0 | ? | ? | |

First the negation, computed from the column of $p$:

| $p$ | $q$ | $\sim p$ | $p \vee q$ | $\sim p \to (p \vee q)$ |
|:-:|:-:|:-:|:-:|:-:|
| **1** | 1 | **0** | ? | |
| **0** | 1 | **1** | ? | |
| **1** | 0 | **0** | ? | |
| **0** | 0 | **1** | ? | |

Then the disjunction, computed from the columns of $p$ and $q$:

| $p$ | $q$ | $\sim p$ | $p \vee q$ | $\sim p \to (p \vee q)$ |
|:-:|:-:|:-:|:-:|:-:|
| **1** | **1** | 0 | **1** | ? |
| **0** | **1** | 1 | **1** | ? |
| **1** | **0** | 0 | **1** | ? |
| **0** | **0** | 1 | **0** | ? |

The obtained values of the component sentences serve to compute the truth value of the main formula.

| $p$ | $q$ | $\sim p$ | $p \vee q$ | $\sim p \to (p \vee q)$ |
|:-:|:-:|:-:|:-:|:-:|
| 1 | 1 | **0** | **1** | **1** |
| 0 | 1 | **1** | **1** | **1** |
| 1 | 0 | **0** | **1** | **1** |
| 0 | 0 | **1** | **0** | **0** |

And that's all 😊

If more than two sentential variables occur in a formula, we must take into account all their possible combinations. In the case of three variables there will be 8 combinations of truth values, in the case of four variables there will be 16 combinations. (The original says "random variables" here; sentential variables are meant.)

In general, for a formula containing $n$ variables there will be $2^n$ combinations of truth values. This number is easy to remember: imagine that we toss a coin (Heads = 0, Tails = 1), and in the case of $n$ variables ask in how many ways we can toss a coin $n$ times.

**Example.** Consider another simple example, for the formula $p \to (q \vee r)$.

| $p$ | $q$ | $r$ | $q \vee r$ | $p \to (q \vee r)$ |
|:-:|:-:|:-:|:-:|:-:|
| 1 | 1 | 1 | 1 | 1 |
| 0 | 1 | 1 | 1 | 1 |
| 1 | 0 | 1 | 1 | 1 |
| 0 | 0 | 1 | 1 | 1 |
| 1 | 1 | 0 | 1 | 1 |
| 0 | 1 | 0 | 1 | 1 |
| 1 | 0 | 0 | 0 | 0 |
| 0 | 0 | 0 | 0 | 1 |

**Example.** Maybe one more example. Consider the formula $\sim(p \vee q) \to (\sim p \to (p \wedge q))$.

| $p$ | $q$ | $\sim p$ | $p \vee q$ | $p \wedge q$ | $\sim(p \vee q)$ | $\sim p \to (p \wedge q)$ | **$\sim(p \vee q) \to (\sim p \to (p \wedge q))$** |
|:-:|:-:|:-:|:-:|:-:|:-:|:-:|:-:|
| 1 | 1 | 0 | 1 | 1 | 0 | 1 | **1** |
| 0 | 1 | 1 | 1 | 0 | 0 | 0 | **1** |
| 1 | 0 | 0 | 1 | 0 | 0 | 1 | **1** |
| 0 | 0 | 1 | 0 | 0 | 1 | 0 | **0** |

To remember the method described above better, we can use the following description of it 😊 (in the original it is written in a mock old-Polish, biblical style):

> *Thou shalt take a well-behaved formula, properly fashioned according to the definition.*
>
> *And thou shalt write down all the sentential variables that occur therein. And take heed that thou writest only the variables of differing shape, lest thou makest needless toil for thyself.*
>
> *And all the combinations of truth values for the variables thou shalt write down, and the number of them is $2^n$, where $n$ is the number of variables in the formula, but only of those of differing shape.*
>
> *And all the subformulas thou shalt write down, whose values must be reckoned, that the value of the whole formula may be calculated.*
>
> *And thou shalt reckon the values of those subformulas in no other way than according to the matrices that define the connectives.*
>
> *And thou shalt not look about thee, but swiftly write out the table, and the matrices thou shalt keep in thy mind.*

(Borrowed from the slides of Mariusz Urbański.)

### Exercises

**1.** Build the schemas of the following sentences:

a) It is not true that if I do not go to the doctor, I will be ill.

b) If Piotr does not pass the exam, he will not become an engineer.

c) I will not be happy if my plans collapse.

d) It is not true that if I study and attend classes, I will not pass.

**2.** Check the truth value of the following sentences for the given combinations of truth values of the sentential variables.

a) $p = 1,\ q = 0$

- (i) $(p \to q) \equiv (p \wedge q \equiv p)$
- (ii) $(p \wedge q) \vee (p \to q) \to (p \to q)$

b) $p = 1,\ q = 1,\ r = 0$

- (i) $(p \vee q) \vee r \to (\sim p \to (q \vee r) \wedge \sim q)$
- (ii) $(p \vee q \to r) \to (p \to r) \vee (q \to r)$

c) $p = 0,\ q = 1,\ r = 1$

- (i) $((p \vee q) \wedge \sim r) \vee ((r \wedge p) \wedge q) \to (p \vee q) \vee r$
- (ii) $(p \vee q) \vee r \to ((p \vee q) \wedge \sim r) \vee ((r \wedge p) \wedge q)$
- (iii) $(p \to (q \to r)) \to ((p \to q) \to (p \to r))$ (labelled (i) again in the original)

d) $p = 1,\ q = 0,\ r = 1,\ s = 1$

- (i) $(p \wedge q \equiv r \wedge s) \to ((p \equiv r) \wedge (q \equiv s))$
- (ii) $(p \to q) \wedge (r \to s) \to (p \wedge s \to q \vee r)$

### 1.4.2 Formal semantics of CPC: semantic properties of formulas (*semantyczne właściwości formuł*)

(Numbered 1.4.1 again in the original.)

We will now introduce useful terminology classifying formulas on the basis of their semantic properties. In particular, the notion of a *tautology* will be crucial.

**Alethic properties of formulas** (*własności aletyczne formuł*). A formula is:

- **satisfied** (*spełniona*) for a given combination of truth values of the sentential variables (it gets the value 1 in a given row of the truth table) if for these values the formula takes the value 1.
- **satisfiable** (*spełnialna*), i.e. its truth is possible, if there exists a combination of truth values of the sentential variables for which this formula is satisfied.
- **a tautology** (*tautologia*), i.e. always true, if it is satisfied for every combination of truth values of the sentential variables.
- **contradictory** (*sprzeczna*), i.e. always false, if there is no combination of truth values of the sentential variables for which this formula is satisfied.

**Example.** For which valuations of the interpretation is the formula $\sim p \wedge (p \to q)$ ***satisfied***?

| | |
|---|---|
| $v(\sim p \wedge (p \to q)) = 1$ | if and only if $v(\sim p) = 1$ and $v((p \to q)) = 1$ |

and further:

| | |
|---|---|
| $v(\sim p) = 1$ | if and only if $\mathbf{v(p) = 0}$ |
| $v((p \to q)) = 1$ | if and only if $v(p) = 0$ or $v(q) = 1$ (that is, if $v(p) = 0$, the value $v(q)$ can be arbitrary) |

The analysis above shows that the formula $\sim p \wedge (p \to q)$ is satisfied for two interpretations $v_1$ and $v_2$:

$$
\begin{aligned}
v_1(p) &= 0 & \qquad v_2(p) &= 0 \\
v_1(q) &= 1 & \qquad v_2(q) &= 0
\end{aligned}
$$

These interpretations correspond to rows of the truth table:

| | $p$ | $q$ | $\sim p$ | $p \to q$ | $\sim p \wedge (p \to q)$ |
|:-:|:-:|:-:|:-:|:-:|:-:|
| | 1 | 1 | 0 | 1 | 0 |
| $v_1$ | **0** | **1** | **1** | **1** | **1** |
| | 1 | 0 | 0 | 0 | 0 |
| $v_2$ | **0** | **0** | **1** | **1** | **1** |

**Examples.**

The formula $p \wedge q$ is **satisfied** for the truth values $p = 1$, $q = 1$. So it is **satisfiable**.

| $p$ | $q$ | $p \wedge q$ |
|:-:|:-:|:-:|
| **1** | **1** | **1** |
| 0 | 1 | 0 |
| 1 | 0 | 0 |
| 0 | 0 | 0 |

The formula $p \vee \sim p$ is a **tautology**.

| $p$ | $\sim p$ | $p \vee \sim p$ |
|:-:|:-:|:-:|
| 1 | 0 | **1** |
| 0 | 1 | **1** |
| 1 | 0 | **1** |
| 0 | 1 | **1** |

The formula $p \wedge \sim p$ is **contradictory**.

| $p$ | $\sim p$ | $p \wedge \sim p$ |
|:-:|:-:|:-:|
| 1 | 0 | **0** |
| 0 | 1 | **0** |
| 1 | 0 | **0** |
| 0 | 1 | **0** |

**Definition.** If a formula $\alpha$ is a tautology, we may use the notation $\vDash \alpha$.

There is an equivalent way of assigning truth values, especially when we are interested in establishing whether an implication is a tautology. We can reason by the method of proof by contradiction (*dowód niewprost*): we assume that the formula is not a tautology, and show that this leads to a contradiction.

**Example.** Check whether $\vDash p \to (p \vee q)$.

We assume that it is not a tautology, that is, that there exists an interpretation $v$ for which $v(p \to (p \vee q)) = 0$. So $v(p) = 1$ and $v(p \vee q) = 0$. But $v(p \vee q) = 0$ means that $v(p) = 0$ and $v(q) = 0$, which contradicts the earlier conclusion. Therefore, $\vDash p \to (p \vee q)$.

If, on the other hand, we found an interpretation making the given formula false, that would mean that this formula is not a tautology.

**Logical relations between formulas** (*relacje logiczne pomiędzy formułami*). A pair of formulas is:

- **equivalent** (*równoważna*) if for all valuations both formulas get the same value (in other words, $A \equiv B$ is a tautology).

**Example** (De Morgan's laws, *prawa De Morgana*). The formulas $\sim(p \vee q)$ and $\sim p \wedge \sim q$ are equivalent. Similarly, the formulas $\sim(p \wedge q)$ and $\sim p \vee \sim q$ are equivalent. This is easy to check.

- **contradictory** (*sprzeczna*) if for all valuations the two formulas get opposite values.

**Example.** On the basis of the previous example of equivalent formulas we can state that the following pairs of formulas are contradictory: the formulas $p \vee q$ and $\sim p \wedge \sim q$ are contradictory. Similarly, the formulas $p \wedge q$ and $\sim p \vee \sim q$ are contradictory (the original says "equivalent" here, a slip), which is also easy to check.

**The contrary of formula A is formula B** (*przeciwieństwem formuły A jest formuła B*) if and only if for every combination of truth values of the sentential variables, A and B are not satisfied together (in other words, A and B cannot be true together but can be false together).

**Formula A logically implies** (*logicznie implikuje*), or tautologically implies (*tautologicznie implikuje*), **formula B** if and only if for every valuation satisfying A, B is also satisfied (in other words, when **$A \to B$ is a tautology**).

**Example.** The formula $p \wedge q$ logically implies $p \vee q$.

**A set of formulas is consistent** (*zbiór formuł jest spójny*) if and only if there exists a valuation for which all the formulas belonging to this set are satisfied.

> **Definition of logical entailment** (*definicja wynikania logicznego*), i.e. of correct inference (*poprawne wnioskowanie*)
>
> The conclusion (*konkluzja*) $q$ logically follows (*logicznie wynika*) from the set of premises (*przesłanki*) $\{p_1, p_2, \ldots, p_n\}$, which we write $\{p_1, p_2, \ldots, p_n\} \vDash q$, if and only if $\vDash (p_1 \wedge p_2 \wedge \ldots \wedge p_n) \longrightarrow q$.
>
> Put differently, we say that the inference with premises $p_1, p_2, \ldots, p_n$ and conclusion $q$ is correct (valid).

#### Complex inferences and the usefulness of formal methods (*złożone wnioskowania i przydatność metod formalnych*)

**Example**

- I. If someone likes painting, then they like flowers.
- II. If someone likes running, then they like music.
- III. If someone does not like music, then they do not like flowers.

Assuming that the sentences above are true, which of the following must be true?

1. If someone likes running, then they like flowers.
2. If someone likes painting, then they like music.
3. If someone likes flowers, then they do not like running.
4. If someone likes running, then they do not like painting.
5. If someone likes painting, then they like running.

**Answer:** only 2. Use Venn diagrams to illustrate.

![[v2lec01_p22_venn-hobbies.svg|400]]

Reasoning can become quite complicated; for example, in mathematics certain formal mathematical proofs are an example here. So in mathematics, computer science, law or other exact sciences, knowledge of logic can help untangle certain difficulties.

#### Counterexamples (*kontrprzykłady*)

In general, a counterexample (*kontrprzykład*) is a situation that falsifies a general statement. For example, a counterexample to the sentence "All ravens are black" would be pointing to a raven that is not black. And similarly with correct inference, which is defined in the form of a general statement, i.e. that in all possible situations in which the premises are true, the conclusion is also true: a counterexample would be pointing to a possible situation in which the conclusion is false despite the truth of the premises.

#### Extensional versus intensional connectives (*spójniki ekstensjonalne a intensjonalne*)

In CPC only truth-functional connectives are studied. Sentential connectives that do not have this property are called *intensional* (*intensjonalne*). Logic distinguishes and formalises many intensional connectives because of their philosophical and practical significance.

The most representative connectives of this kind are the modal connectives (*spójniki modalne*): alethic (*aletyczne*), concerning truth, from the ancient Greek *aletheia*, truth, or revelation: "it is possible that", "it is necessary that"; deontic (*deontyczne*): "it is permitted", "it is obligatory"; and epistemic (*epistemiczne*): "I believe that", "I know that".

**Example.** Intensional connectives in the sentences:

1. It is possible that $2 + 2 = 5$. It is possible that there will be an earthquake tomorrow.
2. I believe that Warsaw is the capital of Poland. I believe that God exists.

Recall that if a sentential connective is insensitive to the contents of the sentences it joins, in the sense that the truth value of the compound sentence is a function of the truth values of the component sentences and does not depend on their contents, then we say that it is a truth-functional or *extensional* connective (with respect to truth and falsehood). In contrast, the truth value of a sentence compounded by means of an *intensional* connective depends not only on the truth values of the component sentences, but also on their content.

**Example.** Suppose that in fact it is raining all day in Warsaw today. So the sentence *It is raining in Warsaw today* is true, and the sentence *It is not raining in Warsaw today* is false. However, the following sentences have the same truth value (both of them are true) despite the difference in the truth values of their component sentences:

| Sentence | Value of the component sentence | Truth value of the whole sentence |
|---|:-:|:-:|
| *It is possible that it is raining in Warsaw today.* | (true) | (true) |
| *It is possible that it is not raining in Warsaw today.* | (false) | (true) |

Let us take another example. Clark Kent and Superman are one and the same person, so anything we say about Clark Kent we also say about Superman. That is, if it is true that Clark Kent likes strawberries, then it is also true that Superman likes strawberries. Suppose that this is in fact the case, and consider the following sentences:

| Sentence | Values of the component sentences | Truth value of the whole sentence |
|---|:-:|:-:|
| *Lois Lane knows that Clark Kent likes strawberries.* | (true) | (true) |
| *Lois Lane knows that Superman likes strawberries.* | (true) | (false) |
| *If Rome were the capital of Poland, then Rome would be the capital of Poland.* | (false), (false) | (true) |
| *If Rome were the capital of Poland, then Rome would be Warsaw.* | (false), (false) | (false) |

Moreover, suppose that the first sentence is true. Given that Lois Lane does not know that Clark Kent is Superman, it does not follow that, on the basis of her knowledge of Clark Kent's fruit preferences, Lois Lane will automatically know that Superman likes strawberries.

### Exercises

**1.** Find all interpretations for which the following formulas are satisfied.

a) $(p \vee q) \wedge \sim p \to q$

b) $(p \to q) \to (p \to q \vee r)$

c) $p \to \sim p \vee q$

d) $(p \vee q) \wedge (p \to q) \to (q \to p)$

e) $p \vee \sim p$

f) $p \wedge \sim p$

### 1.4.3 Formal semantics of CPC: equivalence of sentences and formulas (*równoważność zdań i formuł*)

Two sentences are equivalent (*równoważne*) if they have the same truth value, i.e. when both are true or both are false. Equivalence of sentences is therefore a relation independent of their content.

**Example.** Consider the following sentences:

1. The WSB University (*Wyższa Szkoła Bankowa*) has its seat in China.
2. Elon Musk is the President of the USA.
3. The Earth is flat.
4. $2 + 2 = 4$
5. Kraków lies on the Vistula.

The equivalent sentences are, respectively: 4) and 5), and 1), 2) and 3).

Equivalence of sentences abstracts from their content: sentences completely unrelated in content can be equivalent. The notion of equivalence of formulas is stronger. We will say that two formulas $\alpha, \beta$ are equivalent if and only if $\alpha$ and $\beta$ are described by the same tables. Note that this property can belong only to compound formulas, and no two different sentential variables will be equivalent.

**Example.** The formulas $\alpha \to \beta$, $\sim\alpha \vee \beta$ and $\sim(\alpha \wedge \sim\beta)$ are equivalent.

To convince ourselves of this, we should build the tables for the second and third formulas: they will turn out to be a copy of the implication table.

Equivalent formulas have the same properties expressible using truth values. Equivalence is a kind of identity: equivalent formulas $\alpha, \beta$ are mutually interchangeable in any formula $\gamma$ without changing its logical properties. The formulas $\gamma[\alpha/p]$ and $\gamma[\beta/p]$, obtained from $\gamma$ by substituting $\alpha$ and $\beta$ for any sentential variable $p$ of the formula $\gamma$, are also equivalent. The use of equivalent formulas makes it possible to define other truth-functional connectives. The formulas $\sim\alpha \vee \beta$ and $\sim(\alpha \wedge \sim\beta)$ considered in the last example therefore determine two possible definitions of implication:

$$
\alpha \to \beta := \sim\alpha \vee \beta
$$

$$
\alpha \to \beta := \sim(\alpha \wedge \sim\beta)
$$

Any formula $\varphi(p_1, \ldots, p_n)$ defines a certain $n$-argument connective, $n \geq 2$,

$$
s(\alpha_1, \ldots, \alpha_n) := \varphi(p_1, \ldots, p_n)
$$

and the only problem may be finding its linguistic counterpart. Let us add that, as a rule, the base set of connectives is deliberately restricted to one- and two-argument connectives: the other connectives are then merely handy abbreviations of combinations of the basic connectives.

Note that if the formulas $\alpha$ and $\beta$ are logically equivalent, then the formula $\alpha \equiv \beta$ is a tautology (always satisfied). We will say more about tautologies in the next classes.

**Example.** Consider the sentence: **"I will go to the cinema or I will go to the theatre, or I will go to sleep"** (in Polish *albo ... albo*, an exclusive "either ... or"). The truth-functional reconstruction of the three-argument connective used in it, "exactly one of the three will happen", which we denote by the symbol $*$, leads to the following table:

| $\alpha$ | $\beta$ | $\gamma$ | $*(\alpha, \beta, \gamma)$ |
|:-:|:-:|:-:|:-:|
| 1 | 1 | 1 | 0 |
| 0 | 1 | 1 | 0 |
| 1 | 0 | 1 | 0 |
| 0 | 0 | 1 | 1 |
| 1 | 1 | 0 | 0 |
| 0 | 1 | 0 | 1 |
| 1 | 0 | 0 | 1 |
| 0 | 0 | 0 | 0 |

### Exercises

**1.** Determine which pairs of formulas are equivalent.

a) $p \vee q$, $\ \sim p \to q$

b) $p \to q$, $\ p \wedge r \to q$

c) $p \to q$, $\ p \to q \vee r$

d) $p$, $\ \sim p \vee q$

e) $(p \vee q) \wedge (p \to q)$, $\ q \to p$

f) $(p \to q) \wedge (q \to p)$, $\ p \equiv q$

g) $(p \vee q \to p \vee \sim q)$, $\ \sim p \vee q$

h) $p \to q$, $\ (q \to r) \to (p \to r)$

i) $(p \to q) \wedge (r \to s)$, $\ p \vee r \to q \vee s$

### 1.4.4 Formal semantics of CPC: functional completeness (*pełność funkcyjna*)

(Numbered 1.4.3 again in the original.)

Using negation, implication, disjunction, conjunction and equivalence, other truth-functional connectives can be defined. The question of the scope of the calculus and of a possible reduction of the set of connectives was taken up in 1920 by the American logician Emil Post, who gave an answer of extraordinary logical importance. (The original cites it as reference [17], which is not included in the notes.)

Four truth-functional one-argument connectives (*jednoargumentowe spójniki prawdziwościowe*) can be distinguished:

| $\alpha$ | $\sim\alpha$ |
|:-:|:-:|
| 1 | 0 |
| 0 | 1 |

| $\alpha$ | $A\alpha$ |
|:-:|:-:|
| 1 | 1 |
| 0 | 0 |

| $\alpha$ | $V\alpha$ |
|:-:|:-:|
| 1 | 1 |
| 0 | 1 |

| $\alpha$ | $F\alpha$ |
|:-:|:-:|
| 1 | 0 |
| 0 | 0 |

$A$ is the assertion connective (*spójnik asercji*), $V$ is the *verum* connective, and $F$ is *falsum*. Two-argument connectives (*spójniki dwuargumentowe*), in turn, are specified by means of the following table:

| $p$ | $q$ | $p * q$ |
|:-:|:-:|:-:|
| 1 | 1 | |
| 0 | 1 | |
| 1 | 0 | |
| 0 | 0 | |

#### Example: Understanding implication (*zrozumienie implikacji*)

**Question:** Which cards must be turned over in order to **check the validity** of the following statement about these cards?

> *Every card that has P on one side has 3 on the other side.*

![[v2lec01_p14_four-cards.svg|440]]

#### Complex inferences and the usefulness of formal methods

**Example** (a repeat of the example from section 1.4.2; in the original the automatic list numbering continues as IV to VI and 6 to 10, so "only 2" refers to the second conclusion)

- I. If someone likes painting, then they like flowers.
- II. If someone likes running, then they like music.
- III. If someone does not like music, then they do not like flowers.

Assuming that the sentences above are true, which of the following must be true?

1. If someone likes running, then they like flowers.
2. If someone likes painting, then they like music.
3. If someone likes flowers, then they do not like running.
4. If someone likes running, then they do not like painting.
5. If someone likes painting, then they like running.

**Answer:** only 2. Use Venn diagrams to illustrate.

![[v2lec01_p22_venn-hobbies.svg|400]]

Reasoning can become quite complicated; for example, in mathematics certain formal mathematical proofs are an example here. So in mathematics, computer science, law or other exact sciences, knowledge of logic can help untangle certain conceptual, or precisely logical, intricacies, exactly when things get complicated: when the complexity of the issues exceeds our intuitive reasoning abilities.
