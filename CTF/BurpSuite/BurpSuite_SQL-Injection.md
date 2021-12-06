# サイト

https://portswigger.net/web-security/sql-injection

## Retrieving hidden data

URLのパラメータを工夫して、
サーバ側で実行されるSQLに細工する。

通常のリクエストで実行されるSQL
```https://insecure-website.com/products?category=Gifts```
->
```SELECT * FROM products WHERE category = 'Gifts' AND released = 1```

```'````SQL Injection
```https://insecure-website.com/products?category=Gifts'+OR+1=1--```
->
```SELECT * FROM products WHERE category = 'Gifts' OR 1=1--' AND released = 1```


