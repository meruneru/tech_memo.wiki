# picoCTF 2021

## Web

### Who are you?

質問に従って、
HTTPヘッダを自前で書いていく問題。

ヘッダの各項目は[MDN](https://developer.mozilla.org/ja/docs/Web/HTTP/Headers)に書いてあるため、
適宜Grepしながら該当しそうな項目を探す必要がある。

"X-Forwarded-For"のIPはスウェーデンの適当なIPアドレスで、
"Accept-Language"の"sv-sv"は、"Accept-Language Swedish"とかでググると出てきた。

```
curl \
-H "User-Agent: PicoBrowser" \
-H "Referer: http://mercury.picoctf.net:36622/" \
-H "Date: Wed, 21 Oct 2018 07:28:00 GMT" \
-H "DNT: 1" \
-H "X-Forwarded-For:31.13.191.159" \
-H "Accept-Language: sv-sv" \
http://mercury.picoctf.net:36622/
```