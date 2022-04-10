
| category | DIfficulty | Point |
| -------- | ---------- | ----- |
| bin      | Easy       | 250   | 

自力で解けた問題。

# GDBで見る
![[Pasted image 20220410133517.png]]

+76のところで0x24回ループしている。
+53時点でecxに１文字づつフラグが入っている。


```
RCX: 0x66 ('f')
> main+53
```
