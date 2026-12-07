#!/usr/bin/env python
from collections import defaultdict, deque
import fileinput


def main():
    g = defaultdict(set)

    for line in fileinput.input():
        node, rest = line.strip().split('-')
        others = rest.split(',')
        g[node].update(others)

        for n in others:
            g[n].add(node)

    print("part 1:", part1(g))

    # part 2 I solved manually!
    # dot(g) will print out an (ugly) graphviz graph;
    # I rendered it with `dot -Tpng -Kneato input.dot > out.png1
    # Then it was just a matter of finding 1, 2, 3, putting them in the right
    # places, and counting.

def part1(g: dict[set[int]]) -> int:
    corners = set()

    for v, edges in g.items():
        if len(edges) == 2:
            corners.add(v)
            if len(corners) == 4:
                break

    for v in g:
        if bfs(g, v, corners):
            return v

    return 0


def bfs(g: dict[set[int]], start: str, corners: set[str]):
    found = {}
    dists = {}

    todo = deque([start])
    seen = {start: ''}

    while todo:
        v = todo.popleft()
        if v in corners:
            found[v] = True

        for edge in g[v]:
            if edge not in seen:
                seen[edge] = v
                todo.append(edge)

    dists = []

    for c in corners:
        dist = 0
        cur = c
        while cur != start:
            cur = seen[cur]
            dist += 1
        dists.append([dist])

    return dists[0] == dists[1] == dists[2] == dists[3]


# for printing.
def dot(g):
    print('graph {')
    print('  1 [style="filled", fillcolor="gray"]')
    print('  2 [style="filled", fillcolor="gray"]')
    print('  3 [style="filled", fillcolor="gray"]')
    print('  2026 [style ="filled", fillcolor = "orange"]')

    for k, conns in g.items():
        for edge in conns:
            print(f"  {k} -- {edge}")

    print('}')


if __name__ == "__main__":
    main()
