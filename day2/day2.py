import argparse
from pathlib import Path

parser = argparse.ArgumentParser(description="Process")
parser.add_argument("input_file", type=Path)

args = parser.parse_args()

with args.input_file.open("r", encoding="utf-8") as f:
    ins = f.read()

ins = "".join(ins.split())

cur_in = ""
distance = 0
cur_col = "r"

lst = ["r", "o", "y", "g", "b", "v"]

while len(ins) > 0:
    cur_in = ins[0]

    # use the current instruction to move to the next square of that colour
    distance += lst.index(cur_in)

    cur_col = lst[(lst.index(cur_col) + lst.index(cur_in)) % 5]
    ins = ins[1::] # remove the first element

print(distance)

