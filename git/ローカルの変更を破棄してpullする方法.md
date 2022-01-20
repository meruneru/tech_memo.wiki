# 起きた問題

```git pull```するとconflictが発生して更新できなかった。

```text
$ git pull
error: Pulling is not possible because you have unmerged files.
hint: Fix them up in the work tree, and then use 'git add/rm <file>'
hint: as appropriate to mark resolution and make a commit.
fatal: Exiting because of an unresolved conflict.  
```

# 対応策

ローカルの変更は破棄して、リモートリポジトリの変更を取り込むようにした。

```
$ git fetch --all
$ git reset --hard origin/master
```

# 参考サイト
[# git pullでのエラーと対処法](https://qiita.com/tcb78/items/421e11d81dbb0ef25e56)



