# Sequential Functions
The first thing that should be said about sequential functions, is that they only work at the game grain. That is because a sequential function works sequentially across games. What I need to figure out is if they work at the player game grain. What I am thinking is likely yes, but technically they are kinda working at the game grain still its just that there are player buckets.

```sql
show running kills
for team ic
by game, player
```

So here game is redundant but will be allowed with a warning. Sequential functions add by game implicitly. The expected outcome is that we would see the running total kills for each player on the team. If you did `runnning average kills` then it would show the running average kills for each player. So even though it is kinda at the game player grain, it works because there is something for it to aggregate with.

Something to think about then is if when you use one if it applies to the whole thing, or if you can put it on each measure.
I am thinking that putting it on one measure makes sense because sql can still show unaggregated values, the value of the measure at that game, and you may actually want to see these side by side.

Sequential functions force the game grain. They disable the sort by since it does not make sense to sort. Or I suppose I could just support asc and desc when using a sequential.
