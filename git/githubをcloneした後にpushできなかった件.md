# 起きた問題

下記コマンドで、本wikiをcloneした後に、編集してgit pushしようとしたら、エラーになった。

remote.origin.urlにゴミが入っているようだった。

```
$ git clone https://github.com/meruneru/tech_memo.wiki.git


$ git push
fatal: '...' does not appear to be a git repository
fatal: Could not read from remote repository.

Please make sure you have the correct access rights
and the repository exists.
$ git config --list
...
remote.origin.url=...
```

# 実施した対応策

調べてみると、[このQiita記事](https://qiita.com/kure/items/fa0af64894509fb9ee7b)がヒットした。

下記コマンドで、無事にremote.origin.urlを設定でき、pushできた。

```
$ git remote set-url origin git@github.com:meruneru/tech_memo.wiki.git
$ git config --list
...
remote.origin.url=https://github.com/meruneru/tech_memo.wiki.git
```
$ git push
```