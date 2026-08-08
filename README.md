## Game of Life

Implementation of conway's game of life in [bubbletea](https://github.com/charmbracelet/bubbletea)

---

Game of Life rules:

There are live and dead cells. Game starts with 12% of the grid filled with live cells, for every iteration (~70ms) every cell follows the following rules and updates it

1. If a live cell has less than 2 neighbours it dies.
2. If a live cell has 2 or 3 live neighbours it lives on.
3. If a live cell has more than 3 live neighbours it dies of overpopulation.
4. If a dead cell has 3 live neighbours it becomes alive.
5. For every **7 seconds** from the start of the program, 50% of the live cells dies.
6. For every **10 seconds** from the start of the program, 3% of the dead cells are resurrected.
