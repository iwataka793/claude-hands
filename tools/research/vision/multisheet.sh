#!/bin/bash
# 使い方：multisheet.sh out.png recA recB …（各記録から 4 枚ずつの見本を縦に並べる）
cd /home/claude/work; out=$1; shift; i=0; files=""
for r in "$@"; do python3 -c "
import json,random,sys
L=json.load(open('sf2/$r/self.json'))['labels']; random.seed(hash('$r')%1000)
print(' '.join(random.sample(list(L),min(4,len(L)))) if L else '')" > /tmp/k_$r; [ -s /tmp/k_$r ] && [ "$(cat /tmp/k_$r)" != "" ] && python3 tools/labsheet.py $r /tmp/ms_$i.png $(cat /tmp/k_$r) && files="$files /tmp/ms_$i.png"; i=$((i+1)); done
python3 -c "
from PIL import Image; import sys
ims=[Image.open(f) for f in sys.argv[2:]]; c=Image.new('RGB',(1024,224*len(ims)))
for i,a in enumerate(ims): c.paste(a.crop((0,0,1024,224)),(0,224*i))
c.save(sys.argv[1])" $out $files
