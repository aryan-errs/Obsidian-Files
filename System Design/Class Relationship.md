### Association
- Association is a relationship between two classes where one object uses, communicates with or references another
- If Class A must interact with Class B to fulfill its purpose, then Class A is **associated** with Class B.
- A student teaches from a teacher and a teacher teaches multiple students
![[Pasted image 20260209141352.png]]
-  Association reflects a **"has-a"** or **"uses-a"** relationship.
- Associated objects are **loosely coupled** and can exist **independently** of one another.
- UML Syntax :
	- **Solid line (—):** Represents an association between classes.
	- **Arrowhead (→):** Indicates **directionality** (who knows whom).
	- **No arrowhead:** Implies a **bidirectional** association.![[Pasted image 20260209141603.png]]
	- Multiplicity defines how many instances one class can be associated with another. ![[Pasted image 20260209141645.png]]
- Types of Association: 
	1. **Directionality**: who knows about whom?
		1. Unidirectional: Only one class is aware of or holds a reference to the other![[Pasted image 20260209142029.png]]
		2. Bidirectional: both classes are aware of each other. ![[Pasted image 20260209142935.png]] A developer belongs to one team and a team consists of many teams
	2. **Multiplicity**: How many objects are connected?
		1. One to one association: Each object of one class is linked to only one object of another class. ![[Pasted image 20260209143551.png]]
		2. One to many association: one object of a class linked to many objects of another class. ![[Pasted image 20260209143948.png]]
		3. Many to many association: many objects of one class belongs to or are aware of many other objects of another class. ![[Pasted image 20260209144310.png]]
### Aggregation
- Aggregation is a **weaker form of the whole–part relationship** where one class (the “whole”) contains references to other class objects (the “parts”), but the parts can **exist independently** of the whole.
- In UML class diagrams, **aggregation** is represented by a **hollow diamond (◊)** on the “whole” side of the relationship. ![[Pasted image 20260209145419.png]]
- ***Bad:** A `Team` class has a method `createNewDeveloper()`, creating and destroying `Developer` objects internally. This creates tight coupling, making it behave like composition.*
- ***Good:** A `Team` class holds a reference to `Developer` instances that are created elsewhere and passed to it. This is standard aggregation.*
- ***Great:** A `Team`'s dependencies (the list of `Developer`s) are provided via its constructor or a setter method (**Dependency Injection**). This is the most flexible approach, promoting high modularity and making the `Team` class easy to test with mock `Developer` objects.*
### Composition
- **Composition** is a special type of association that signifies **strong ownership** between objects. The “whole” class is **fully responsible** for creating, managing, and destroying the “part” objects. In fact, the parts **cannot exist without** the whole.
- In UML class diagrams, **composition** is represented by a **filled diamond (◆)** at the “whole” end of the relationship.![[Pasted image 20260209150023.png]]![[Pasted image 20260209150044.png]]
- Association vs Aggregation vs Composition![[Pasted image 20260209150220.png]]![[Pasted image 20260209150621.png]]
### Dependency
- when a class wants to user another class for a brief moment
- A **Dependency** exists when **one class relies on another** to fulfill a responsibility, but does so **without retaining a permanent reference** to it.
- there is a uses-a relationship. ![[Pasted image 20260209151025.png]]
- Dependency can appear in many common forms:
	1. As method parameter. ![[Pasted image 20260209151444.png]]
	2. As class fields/instance variables![[Pasted image 20260209151517.png]]
	3. As constructor parameters![[Pasted image 20260209151538.png]]
- **Dependency Injection** is a design technique where a class receives the objects it depends on, instead of creating them itself.
	This leads to:
	- **Better testability:** You can inject mock dependencies during unit tests.
	- **Greater modularity:** Swap implementations (e.g., `EmailSender` → `SMSSender`) without changing core logic.
	- **Loose coupling:** Classes only depend on abstract contracts (interfaces), not concrete implementations.
![[Pasted image 20260209151749.png]]
### Realization (Implementation)
- Realization is an "implementation" relationship where a class fulfills a contract defined by an interface
-  A class implementing an interface must implement all the methods defined in the interface![[Pasted image 20260216124059.png]]
- 