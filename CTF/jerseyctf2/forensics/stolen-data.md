# 問題
解けてない問題

| category | DIfficulty | Point | AttachedFile | 
| -------- | ---------- | ----- | ------------ |
| Crypt      | Easy       | 150   |    yes        |

  Someone accessed the server and stole the flag. Use the network packet capture to find it.

# wiresharkでパケット解析

データ量が多い順に並べてみたときに、ひときわ大きいデータがあった。

パケットを見るとPDFヘッダがみえた。

該当パケットを右クリックして、Flow->TCPと選択して、
別ウインドが開かれる。

表示形式をRawにして別名ファイルに保存して、PDFとして開くとフラグゲットとなった。
