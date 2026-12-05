#!/usr/bin/env python
import itertools

button_str = '[9] [*9] [/2] [1->9] [oct] [bksp]'
button_str = '[1->9] [5] [/3] [0->1] [oct] [9] [*7] [bksp] [*9]'


def main():
    buttons = button_str.split(' ')
    num_presses = 3

    combinations = []

    for size in range(num_presses+1):
        for c in itertools.combinations_with_replacement(buttons, size):
            combinations.append(list(c))

    possibles = set()

    for c in combinations:
        for p in itertools.permutations(c):
            possibles.add(calc(p))

    # calc(['[9]', '[*9]', '[oct]'])

    print(sum(possibles))

def bksp(n: int):
    x = str(n)[:-1]
    return int(x) if x else 0

lookup = {
        '[5]': lambda n: int(f"{n}5"),
        '[9]': lambda n: int(f"{n}9"),
        '[*7]': lambda n: n * 7,
        '[*9]': lambda n: n * 9,
        '[/2]': lambda n: n // 2,
        '[/3]': lambda n: n // 3,
        '[1->9]': lambda n: int(str(n).replace('1', '9')),
        '[0->1]': lambda n: int(str(n).replace('0', '1')),
        '[oct]': lambda n: int(f"{n:o}"),
        '[bksp]': bksp,
}


def calc(buttons: list[str]):
    total = 0

    # stupid
    for b in buttons:
        total = lookup[b](total)

    # if total:
    #     print(total, buttons)



    return total


if __name__ == "__main__":
    main()
