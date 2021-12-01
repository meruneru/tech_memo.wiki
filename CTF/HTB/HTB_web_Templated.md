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


http://178.128.46.32:30288/aaa というように、末尾に文字列を追加すると、
http://178.128.46.32:30288/{{10+10}}

http://178.128.46.32:30288/%3Csvg%20onload=alert(1)%3E
