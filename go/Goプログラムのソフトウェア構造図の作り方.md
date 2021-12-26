# やりたいこと

Go言語で作られたプログラムの各struct間の関係性を可視化するUML図を、
コードから生成したい。

# 使ったツール

https://github.com/kazukousen/gouml

```gouml```というツールを使うことで、goコードをplantumlに変換できる。

# 使用例

goプロジェクトの最上位のディレクトリで、
```gouml init```を実行すると、goコードをplantumlに変換され、```file.puml```が生成される。

```text
  $ go get -u github.com/kazukousen/gouml/cmd/gouml
  $ gouml init
```

あとは、planutmlを[ツール](http://www.plantuml.com/plantuml/uml/SyfFKj2rKt3CoKnELR1Io4ZDoSa70000)を使って画像に変換してあげる。


![[assets/uml.png]]
