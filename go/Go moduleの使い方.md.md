# Go moduleの使い方

[参考にしたサイト](https://qiita.com/uchiko/items/64fb3020dd64cf211d4e)

## 作業フォルダを作る

````
$ cd /tmp
$ mkdir go-mod-test 
$ cd go-mod-test 
$ go mod init example.com/go-mod-test
````

## ソースコードを作成する

main.goを作る。

````
package main

import (
	"fmt"
	"rsc.io/quote"
)

func main() {
	fmt.Println(quote.Hello())
}
````
