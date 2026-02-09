### Problem:
#### Many a times goroutines require to reach to a common juncture before moving further e.g. imagine your team going for a lunch, first all would start from the same team-cubicals, then they would disperse and assemble at lift-area, then again disperse and meet where the vehicles have been arranged, then vehicles would disperse and meet again at the restaurant. In certain situations goroutines might require the similar sequence of events.

### Solution:
#### A synchronization mechanism which could hold the groutines (at a particular point) from further execution till all the goroutines reach that particular point

# Memory Barrier

#### It a synchronization mechanism that send every goroutine to a waiting state till all the goroutines reach the same place (in the code). The last goroutine that reaches the code-location broadcasts a signal to all the waiting goroutines and wakes them up

### Project Status:
#### A basic working code is in place. Will add additional features