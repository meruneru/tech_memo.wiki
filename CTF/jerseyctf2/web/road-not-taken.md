# 問題
時間内に解けなかった問題。

| category | DIfficulty | Point | AttachedFile | 
| -------- | ---------- | ----- | ------------ |
| Web      | Easy       | 300   |    no        |

-   You've reached a fork in the road! Choose the right path to find your way to the flag.
Start here: https://jerseyctf-road-not-taken.chals.io/

#　WebSite

PNG画像が貼ってあるだけ。
ソースコードには、/root/flag.txtというパスがコメントされている。

Local File Inclusion(LFI) を狙う問題のようだが、足がかりが見つからない。

# CVE-2021-042013
#Apache 2.4.50 - #PathTraversal or Remote Code Execution　の脆弱性を突く問題だった。


```
% git clone https://github.com/TheLastVvV/CVE-2021-42013.git


```