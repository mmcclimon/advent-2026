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

    # dot(g)
    print("part 1:", part1(g))


def part1(g: dict[set[int]]) -> int:
    # find corners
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
    for k, conns in g.items():
        for edge in conns:
            print(f"  {k} -- {edge}")


    print('}')


if __name__ == "__main__":
    main()
