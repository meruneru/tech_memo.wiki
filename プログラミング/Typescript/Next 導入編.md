
## プロジェクトの作成
```bash
$ npx create-next-app@latest --ts
$ yarn dev
```

## async await

```typescript
async function heavyTask(index: number) {
  function delay(ms: number) {
      return new Promise( resolve => setTimeout(resolve, ms) );
  }

  await delay(1000)
  return index
}

//複数
let x = [heavyTask(1), heavyTask(2), heavyTask(3)]
console.log("!!!!!!!")

Promise.all(x).then( //3個のタスクの完了を待つ
  (res)=>{
    console.log(res)
  }
)
console.log("!!!!!!!")

//単体
let y = heavyTask(5)
y.then(
  (res)=>console.log(res)
)
```

## Next.jsのサーバーサイドデバッグ

普通にデバッガーが使える。
https://nextjs-ja-translation-docs.vercel.app/docs/advanced-features/debugging
