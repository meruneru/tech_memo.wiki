# neovimの導入

もともとvimを使っていたが、
今後は #neovim の方が新機能が持ち込まれやすそうなので移行する。

[Neovim公式ページ](https://neovim.io/)

# インストール方法

[公式のインストール方法](https://github.com/neovim/neovim/wiki/Installing-Neovim) にOS毎に記載あり。

Macは下記だけ。
```
$ brew install neovim
```

# 起動方法

```
$ nvim
```

## エイリアスを変更


```
// .bashrc
alias vi='nvim'
alias vim='nvim'
```


# neovimの設定

```.vimrc```ではなく、init.vimを使う。
とはいえ中身は```.vimrc```を流用すればよい。

```
vi .config/nvim/init.vim
```