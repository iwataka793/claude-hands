#!/bin/bash
# 使い方：ingest.sh v03 v04 …（作業場に運んだ sf2-vNN.tar を開いて、actor4 で正解を付ける）
cd /home/claude/work && source venv/bin/activate
for n in "$@"; do t=/mnt/user-data/uploads/downloads/sf2-rec/sf2-$n.tar; [ -f $t ] || { echo "なし $n"; continue; }
  mkdir -p sf2/rec$n && tar -xf $t -C sf2/rec$n && rm -f $t
  python selflabel.py ${MODEL:-actor4.onnx} rec$n 2>&1 | grep -v -i warn
done
