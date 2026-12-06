#!/usr/bin/env python
import fileinput
from functools import reduce
import itertools


def main():
    button_str = "".join(fileinput.input()).strip()
    buttons = button_str.split(" ")

    print(f"part 1: {part1(buttons)}")
    print(f"part 2: {part2(buttons)}")


# stupid, but there's not many of them.
lookup = {
    "[5]": lambda n: int(f"{n}5"),
    "[9]": lambda n: int(f"{n}9"),
    "[*7]": lambda n: n * 7,
    "[*9]": lambda n: n * 9,
    "[/2]": lambda n: n // 2,
    "[/3]": lambda n: n // 3,
    "[1->9]": lambda n: int(str(n).replace("1", "9")),
    "[0->1]": lambda n: int(str(n).replace("0", "1")),
    "[oct]": lambda n: int(f"{n:o}"),
    "[bksp]": lambda n: int(str(n)[:-1]) if n >= 10 else 0,
}


def part1(buttons: list[str]):
    # it's very silly to do all these comprehensions, but whatever.
    combos = [
        c
        for size in range(4)
        for c in itertools.combinations_with_replacement(buttons, size)
    ]

    possibles = {
        reduce(lambda total, b: lookup[b](total), perm, 0)
        for c in combos
        for perm in itertools.permutations(c)
    }

    return sum(possibles)


def part2(buttons: list[str]):
    seen = set()
    todo = [0]

    while todo:
        n = todo.pop()
        seen.add(n)

        for b in buttons:
            nextVal = lookup[b](n)
            if nextVal not in seen and nextVal < 10000:
                seen.add(nextVal)
                todo.append(nextVal)

    return sum(seen)


if __name__ == "__main__":
    main()
