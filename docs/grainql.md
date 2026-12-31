# GrainQL

## Overview
GrainQL is a language for querying our PUBG database. It is built specifically around our schema and the players and teams we track stats for. It compiles down to SQL so it can be run against the DB and abstracts away things like joins, CTEs, window functions and much more. GrainQL has some quality of life features that SQL does not have such as named expressions that once defined in a SHOW clause, can be used anywhere in the GrainQL statement.

GrainQL gets its name due to the importance of grain in the language. Each statement operates at a grain and that grain effects the output of the query and what kinds of data can be retrieved.

## Statements
In GrainQL we write statements. A statement is built using clauses. The SHOW and FOR clauses are required in every GrainQL statement. The others are all optional.
```SQL
// example statement
SHOW kills
FOR team ic
```

## Grain
Before going more into how to build a statement in GrainQL, we need to learn about grain. Grain is one of the most important concepts in this language. Each statement operates at an implicit grain level. Although it is never explicitly set, you can control it via the `FOR` and `BY` clauses, and with sequential functions. Each of these affect the grain in different ways. See their individual sections for more detail.

The grain of a statement affects things such as if aggregates can be used and how specific the data you get back from a statement will be. At a high level there a three main grain levels.
1. Team
2. Player
3. Game

Each of these are coarse-grained, meaning that the data they return will be aggregated and not very specific. The grain can be further refined by combining the main grains making the statement more specific.

E.G.
- Team Player
- Player Game
- Team Player Game
etc...

Most combinations will still be coarse-grained, there is still aggregation. Any combination of Player and Game however, will be fine-grained. A fine-grained statement is about as specific as you can get. It works at the game stat level and no aggregation occurs. Let's look at some real examples of grain in action.

```SQL
-- This is coarse-grained. Kills will be an aggregated total for the team
SHOW kills
FOR team;

-- Even though we have refined the grain of this query with BY player it is still coarse-grained.
-- Kills will be an aggregate total for each player in the team
SHOW kills
FOR team
BY player;

-- This statement is fine-grained! Using player, game means we are working at the game stat level.
-- You will see kills for each player for each game for that team. No aggregation
SHOW kills
FOR team
BY player, game
```

## Clauses
A clause is essentially one operational block of a GrainQL statement. Each clause has a specific function and a set of rules around how it is used and what it can contain. The clauses currently supported are:
1. SHOW
2. FOR
3. BY
4. WHERE
5. SORT BY

The order clauses are placed in a GrainQL statement matters and that order is as above. If a clause is placed out of order the compiler will return an error.

### The SHOW Clause
The `SHOW` clause is always the first clause in a statement. It is where you specify what the result of your statement will show. You can specify measures, dimensions, and expressions. You can specify multiple by separating each with a comma: `,`.

Additionally, you can utilize a sequential function. The only supported sequential function is `RUNNING`. Sequential functions alter the behavior of the whole statement. See the file on sequential functions for more info.

Example `SHOW` clause:
```SQL
SHOW kills
FOR team ictb
```

#### Measures
You can use any measure in the `SHOW` clause. It is as simple as including the measure literal within the clause. The result of the statement will use capitalized measure literals for columns names.
```SQL
SHOW kills
-- or
SHOW damage
-- or
SHOW kills, damage
-- etc.
```
In a coarse-grained statement, you can utilize aggregate functions such as `AVERAGE`, `TOTAL`, `MAX`, and `MIN` on a measure. If no aggregate function is specified for a measure in a coarse-grained statement, then `TOTAL` is implicitly used. The result of the statement will prepend the name of the aggregate function to the measure to form the column name. e.g. `Average Kills`. Aggregate functions can only be used on measure literals. For more info, see the file on aggregates.

```SQL
SHOW AVERAGE DAMAGE, TOTAL KILLS
```

#### Expressions and Predicated
Any expression or predicate can be used within the `SHOW` clause. When using one, you must wrap it in parentheses and immediately follow with an identifier. The result of the statement will use the identifier as the column name.
```SQL
SHOW (damage / kills) damagePerKill
-- or
SHOW (7 * 5) multiplication
-- or
SHOW (7 = 5) notTrue
```
The identifier you give to an expression or predicate can be used again later in the statement within the `WHERE` and the `SORT BY` clause. The compiler will use the identifier to resolve the value for you.

### The FOR Clause
The `FOR` clause is always the second clause in the statement. It is where you specify the group you want to get data for. The only two groups that can be in the `FOR` are `team` and `player`. The `FOR` clause is where the granularity of a statement starts. You can start at either the `team` or the `player` grain.

#### Team
When you use `team` you must immediately follow the keyword with the short name of the team you want to use.
```SQL
FOR team ictb
```
This will put your statement into the `team` grain and everything specified in the `SHOW` clause will be implicitly aggregated at the `team` level. All values will be for the `team` you specified. You can further adjust the grain of the statement via the `BY` clause. You can not use the dimension in the `FOR` clause again in the `BY` clause. More info about the `BY` clause will be in the `BY` file.

Valid team short names are
- `ic`: Isaac, Cody
- `it`: Isaac, Trenton
- `ib`: Isaac, Ben
- `icb`: Isaac, Cody, Ben
- `itb`: Isaac, Trenton, Ben
- `ict`: Isaac, Cody, Trenton
- `ctb`: Cody, Trenton, Ben
- `ictb`: Isaac, Cody, Trenton, Ben

#### Player
When you use `player` you must immediately follow the keyword with the name of the player you want to use. All names are lowercase.
``` SQL
FOR player ben
```
This will put your statement into the `player` grain and everything specified in the `SHOW` clause will be implicitly aggregated at the `player` level. All values will be for the `player` you specified.

### The BY Clause
The `BY` clause is an optional clause that comes after the `FOR` clause. It allows you to adjust the grain of your statement by changing what the data is aggregated by. In other words, it makes the statement more specific. The possible values you can use here are `player`, `team`, and `game`. You can not use the value already used in your `FOR` clause. You can use multiple by separating them with a comma: `,`.

## Being more specific
The following statement has a low specificity, and thus it is coarse grained. All values will be aggregated.
```SQL
-- This statement operates at the "player" grain
SHOW assists
FOR player ben
```
You can make it more specific and refine the level of grain slightly with the `BY` clause.
```SQL
-- This statement operates at the "player, team" grain
SHOW assists
FOR player ben
BY team
```
This statement is less coarse than the previous, but it is still coarse and thus data will be aggregated. The difference being that now you will see the total assists for Ben per team that he is on rather than his total assists across all teams.

We can make the statement fine-grained, where we operate at a single stat level without aggregation, by using `BY game` on the above statement. Any grouping of `player` and `game` will cause a statement to be fine-grained. e.g. `FOR player ben by game` or `FOR team ic by player, game`. So to make the above statement fine-grained, we would do
```SQL
-- This statement operates at the game stat grain. This is as fine as it gets and the only level without aggregation
SHOW assists
FOR player ben
BY team, game
```
Now we will see the raw number of assists Ben got for each team for each game. That is going to be a lot of data. When working with a fine-grained statement you will likely want to use the `WHERE` clause to filter to only the data you want to see. More about the `WHERE` clause in its file.

## Result Columns
The `BY` clause will affect the columns present in the result of your statement. `BY player` will add a player column which contains the player name. `BY team` does the same but with the team name. Having `BY game` will add a game number column which will show you the number of the game in the order they were played in. An important distinction is that since games are associated with a team, a player must have played a game with a team, the game number when at the player game grain will do a small grouping by team; as in you will see games 1 through the latest for one team and then another etc. There will be no aggregation here, but games will not be in the result in order of date played since many of our games lack a date.

### The WHERE Clause
The `WHERE` clause is another optional clause. If the `BY` clause is included, it comes after that. It allows you to filter the result of your statement based on one or more predicates. Syntactically, the `WHERE` clause is one or more predicates separated by either `and` or `or`.
```SQL
SHOW kills
FOR team ib
BY player
WHERE kills > 10 and damage <= 1000
```

#### Predicates
A predicate is just an expression that evaluates to true or false. You write a predicate by using one of the comparison operators: `= != < <= > >=`. That is, equals, does not equal, less than, less than or equal to, greater than, and greater than or equal to.
```SQL
-- Predicates
kills > 10
player = "Ben"
damage != 0
10 = 9

-- Not predicates
kills + 10
damage / 30
```
##### Building Predicates
A predicate consists of a left-hand side, a comparison operator, and a right-hand side. The comparison operator is the most important part since it is what separates a predicate from normal expression. Each side of a predicate can be either a measure, a dimension, an expression, a named expression from your `SHOW` clause, or a literal number. You could even use a predicate as one or more of the sides since a predicate is just a type of expression, but I don't know why you would do that. Feel free to do so if you find a good use lol.

##### Aggregate Functions
If you are working with a coarse-grained statement, you can use aggregate functions in your predicate. You will get an error if you try to use one in a fine-grained statement. For more info about grain, please see the GRAIN file.

Aggregate functions in the `WHERE` clause can only be used on measure literals. They can not be used on expressions, dimensions, or value literals.
```SQL
-- Valid (although this statement would return nothing if the average damage was less than 2,000)
SHOW average damage
FOR team ib
WHERE average damage > 2000

-- Valid
SHOW average kills
FOR team ib
BY game
WHERE average damage <= 600

-- Not valid! Aggregates can only be used on measure literals!
SHOW average damage
FOR team ib
WHERE damage = average 2000

-- Also not valid! Aggregates can not be used in fine-grained statements
SHOW resucues
FOR team ib
BY player and game
WHERE average damage > 700
```
When you use a measure literal in the `WHERE` clause in a coarse-grained statement, it will implicitly use the `total` aggregate unless you specify another.
```SQL
SHOW kills
FOR player trenton
BY team
-- this is implicitly WHERE total kills > 100
WHERE kills > 100
```

#### Specificity
The level of grain of a statement directly impacts how the `WHERE` clause operates. When working with the `WHERE` clause we will call this "Specificity". This is because it changes how specific the clause is.

The specificity of the `WHERE` clause can be set directly by the grain of the statement itself. Consider the following statement.
```SQL
SHOW kills
FOR team ib
WHERE kills > 200
```
This is a coarse-grained statement that operates at the team grain. All values returned will be aggregated by team. We can also say that this statement is not very specific. It is specific about the team it is operating on, but that is it. So in this case, the `WHERE` clause will be filtering based on aggregated team level stats. It basically says, "Return total kills for the team if total kills for the team is greater than 200". This is not always a desired behavior.

Typically, we want our filters to be a bit more specific. We want to filter out individual games rather than operate on aggregated values. We can make our `WHERE` more specific in one of two ways.

##### 1. Making the Statement Specific
We can simply make the statement itself more specific. This boils down to adjusting the grain of the statement. The example above was not very specific, it was coarse-grained, so what is a more specific statement? Each time we refine the grain in the statement, it becomes more specific.
```SQL
-- We are at the player grain now. Just a bit more specific than the team grain
SHOW kills
FOR team ib
BY player
WHERE kills > 200

-- Now we are at the player game grain. This is as specific as a statement can get!
-- But something still seems off with the WHERE clause...
SHOW kills
FOR team ib
BY player, game
WHERE kills > 7
```
In the first statement we are now at the player grain. This means the `WHERE` clause would be filtering based on player totals instead of team totals.

In the second statement we are at the player game grain, which is as fine-grained as you can get. This statement would show every game that team played and the kills each player got in those games. Looking at the `WHERE` clause, `kills > 7` does not read well anymore. What is that going to filter on? In this case, it still filters on totals at the game grain. So you would see every game for the team and the number of kills for each player in the team where the total kills of that game was greater than 7. What if we only want to see games where `Ben` got more than 7 kills? We would have to tell the `WHERE` clause to be more specific.

##### 2. Making the WHERE Clause Specific
We can make the `WHERE` clause more specific by telling it what to filter against. For example:
```SQL
SHOW kills
FOR team ib
WHERE ben:kills > 7
```
This statement is a coarse-grained statement that operates on the team grain, but since we have been specific in the `WHERE` and told it to filter on Ben's kills, the `WHERE` clause will operate at the game grain and target just Ben's stats. We will still see the total kills for the team, but only games where Ben had more than 7 kills will be included in that total.

Back to our statement earlier, we could filter to see only games where Isaac got more than 7 kills with the following.
```SQL
SHOW kills
FOR team ib
BY player, game
WHERE isaac:kills > 7
```
Now we would see every game the team played and every player's kills in each game filtered to only games where Isaac got more than 7 kills.

The syntax of `playername:measure` is called a scope. We will go over them further later on.

### The SORT BY Clause
The SORT BY clause is the final and probably most simple clause. It takes a series of expressions to sort on. Most likely you will use a measure literal or a named expression from your SHOW clause. In a coarse grained statement you can use an aggregate function with a measure. You can also specify asc and desc for each expression. You can have multiple expressions by using a comma to separate them. Everything will be sorted based off of the first expression and the following will be used to break any ties.

## Scopes
Scopes are probably one of the most powerful features of GrainQL. They allow you to specify a player entity to make a measure more specific. You can also have a game player entity.
