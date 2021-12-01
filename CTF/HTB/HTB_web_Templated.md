# Web - Templted

解けなかった。

[writeup](https://souvikinator.netlify.app/blog/htb-web-l2/)

# 探索

Webサーバにブラウザでアクセスすると、
下記文言が表示されるだけで、入力欄等はなかった。

デバッガでみたり、gobusterで探してみても特に見当たらず。

```
Site still under construction

Proudly powered by Flask/Jinja2
```


```
http://178.128.46.32:30288/aaa
http://178.128.46.32:30288/{{10+10}}
```

上記のようにアクセスするとページが変化することがわかった。

閉じタグがあるとアクセス拒否されることがわかる。
```
http://178.128.46.32:30288/<h1>aaa</h1>    #NG
http://178.128.46.32:30288/<h1>aaa
http://178.128.46.32:30288/<h1>
http://178.128.46.32:30288/</h1>                   #NG
```

[XSS CheatSheet](https://portswigger.net/web-security/cross-site-scripting/cheat-sheet)をもとに、閉じタグが無いものを探してアクセスすると、たしかにXSS脆弱性があることがわかる。

```
http://178.128.46.32:30288/<svg onload=alert(1)>
```
