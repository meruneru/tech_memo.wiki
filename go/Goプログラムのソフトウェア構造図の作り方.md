# やりたいこと

Go言語で作られたプログラムの各struct間の関係性を可視化するUML図を、
コードから生成したい。

# 使ったツール

https://github.com/kazukousen/gouml

# 
```text
  $ go get -u github.com/kazukousen/gouml/cmd/gouml
  683  gouml init
  684  ls
  685  vi file.puml
  686  cat file.puml |pbcp
  687  sudo apt-get install xsel
  688  vi ~/.bash_aliases
  689  source ~/.bash_aliases
  690  ls
  691  cat file.puml |pbcopy
  692  sudo cat file.puml |pbcopy
  693  vi file.puml
  694  explorer.exe
  695  explorer.exe  .
  696  history
#