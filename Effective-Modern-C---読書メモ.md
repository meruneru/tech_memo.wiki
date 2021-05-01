- [1章　型推論](#1章型推論)
  - [項目1：テンプレートの型推論を理解する](#項目1テンプレートの型推論を理解する)
    - [実引数が配列の場合](#実引数が配列の場合)
    - [実引数が関数の場合](#実引数が関数の場合)
  - [項目2：auto の型推論を理解する](#項目2auto-の型推論を理解する)
  - [項目3：decltype を理解する](#項目3decltype-を理解する)
  - [項目4：推論された型を確認する](#項目4推論された型を確認する)
    - [コンパイラによる診断情報](#コンパイラによる診断情報)
    - [実行時出力](#実行時出力)
- [2章　auto](#2章auto)
  - [項目5：明示的型宣言よりもauto を優先する](#項目5明示的型宣言よりもauto-を優先する)
  - [項目6：auto が期待とは異なる型を推論する場面ではETII を用いる](#項目6auto-が期待とは異なる型を推論する場面ではetii-を用いる)
- [3章　現代のC++ への移行](#3章現代のc-への移行)
  - [項目7：オブジェクト作成時の() と{} の違い](#項目7オブジェクト作成時の-と-の違い)
    - [```{}```の意外な動作](#の意外な動作)
    - [空のstd::initializer_listはどうなる？](#空のstdinitializer_listはどうなる)
  - [項目8：0 やNULL よりもnullptr を優先する](#項目80-やnull-よりもnullptr-を優先する)
    - [nullptrは可読性が上がる](#nullptrは可読性が上がる)
  - [項目9：typedef よりもエイリアス宣言を優先する](#項目9typedef-よりもエイリアス宣言を優先する)
  - [項目10：enum にはスコープを設ける](#項目10enum-にはスコープを設ける)
    - [enum classの利点](#enum-classの利点)
    - [C++98 styleが勝っているユースケース](#c98-styleが勝っているユースケース)
  - [項目11：private な未定義関数よりもdelete を優先する](#項目11private-な未定義関数よりもdelete-を優先する)
  - [項目12：オーバライドする関数はoverride と宣言する](#項目12オーバライドする関数はoverride-と宣言する)
  - [項目13：iterator よりもconst_iterator を優先する](#項目13iterator-よりもconst_iterator-を優先する)
  - [項目14：例外を発生させない関数はnoexcept と宣言する](#項目14例外を発生させない関数はnoexcept-と宣言する)
  - [項目15：可能な場面では常にconstexpr を用いる](#項目15可能な場面では常にconstexpr-を用いる)
    - [constexprオブジェクト](#constexprオブジェクト)
    - [constexpr関数](#constexpr関数)
  - [項目16：const メンバ関数はスレッドセーフにする](#項目16const-メンバ関数はスレッドセーフにする)
    - [std::lock_guard<std::mutex> で排他制御する場合](#stdlock_guardstdmutex-で排他制御する場合)
    - [std::atomicを使う場合](#stdatomicを使う場合)
  - [項目17：自動的に生成される特殊メンバ関数を理解する](#項目17自動的に生成される特殊メンバ関数を理解する)
    - [デフォルトコンストラクタが自動生成する条件](#デフォルトコンストラクタが自動生成する条件)
    - [ムーブコンストラクタが自動生成する条件](#ムーブコンストラクタが自動生成する条件)
    - [三関数同時ルール(Rule of Three)](#三関数同時ルールrule-of-three)
- [4章　スマートポインタ](#4章スマートポインタ)
  - [項目18：独占するリソースの管理にはstd::unique_ptr を用いる](#項目18独占するリソースの管理にはstdunique_ptr-を用いる)
  - [項目19：共有するリソースの管理にはstd::shared_ptr を用いる](#項目19共有するリソースの管理にはstdshared_ptr-を用いる)
  - [項目20：不正ポインタになり得るstd::shared_ptr ライクなポインタにはstd::weak_ptrを用いる](#項目20不正ポインタになり得るstdshared_ptr-ライクなポインタにはstdweak_ptrを用いる)
  - [項目21：new の直接使用よりもstd::make_unique やstd::make_shared を優先する](#項目21new-の直接使用よりもstdmake_unique-やstdmake_shared-を優先する)
  - [項目22：Pimpl イディオムを用いる際は特殊メンバ関数を定義する](#項目22pimpl-イディオムを用いる際は特殊メンバ関数を定義する)
- [5章　右辺値参照、ムーブセマンティクス、完全転送](#5章右辺値参照ムーブセマンティクス完全転送)
  - [項目23：std::move とstd::forward を理解する](#項目23stdmove-とstdforward-を理解する)
  - [項目24：ユニヴァーサル参照と右辺値参照の違い](#項目24ユニヴァーサル参照と右辺値参照の違い)
  - [項目25：右辺値参照にはstd::move を、ユニヴァーサル参照にはstd::forward を用いる](#項目25右辺値参照にはstdmove-をユニヴァーサル参照にはstdforward-を用いる)
  - [項目26：ユニヴァーサル参照をとるオーバロードは避ける](#項目26ユニヴァーサル参照をとるオーバロードは避ける)
  - [項目27：ユニヴァーサル参照をとるオーバロードの代替策を把握する](#項目27ユニヴァーサル参照をとるオーバロードの代替策を把握する)
  - [項目28：参照の圧縮を理解する](#項目28参照の圧縮を理解する)
  - [項目29：ムーブ演算は存在しない、コスト安でもない、使用もされないと想定する](#項目29ムーブ演算は存在しないコスト安でもない使用もされないと想定する)
  - [項目30：完全転送できない場面を把握する](#項目30完全転送できない場面を把握する)
- [6章　ラムダ式](#6章ラムダ式)
  - [項目31：ディフォルトのキャプチャモードは避ける](#項目31ディフォルトのキャプチャモードは避ける)
  - [項目32：クロージャ内にオブジェクトをムーブする場面では初期化キャプチャを用いる](#項目32クロージャ内にオブジェクトをムーブする場面では初期化キャプチャを用いる)
  - [項目33：auto&& 仮引数をstd::forward する場合はdecltype を用いる](#項目33auto-仮引数をstdforward-する場合はdecltype-を用いる)
  - [項目34：std::bind よりもラムダを優先する](#項目34stdbind-よりもラムダを優先する)
- [7章　並行API](#7章並行api)
  - [項目35：スレッドベースよりもタスクベースプログラミングを優先する](#項目35スレッドベースよりもタスクベースプログラミングを優先する)
  - [項目36：非同期性が不可欠の場面ではstd::launch::async を指定する](#項目36非同期性が不可欠の場面ではstdlaunchasync-を指定する)
  - [項目37：std::thread はすべての場面でjoin 不可にする](#項目37stdthread-はすべての場面でjoin-不可にする)
  - [項目38：スレッドハンドルのデストラクタ動作の差異には注意する](#項目38スレッドハンドルのデストラクタ動作の差異には注意する)
  - [項目39：イベントが1 度切りならばvoid なfuture を検討する](#項目39イベントが1-度切りならばvoid-なfuture-を検討する)
  - [項目40：並行処理にはstd::atomic を、特殊メモリにはvolatile を用いる](#項目40並行処理にはstdatomic-を特殊メモリにはvolatile-を用いる)
- [8章　もう一ひねり](#8章もう一ひねり)
  - [項目41：コピー可能仮引数のムーブコストが安く、かつ常にコピーする場面では値渡しを検討する](#項目41コピー可能仮引数のムーブコストが安くかつ常にコピーする場面では値渡しを検討する)
  - [項目42：要素の挿入の代わりに直接配置を検討する](#項目42要素の挿入の代わりに直接配置を検討する)

# 1章　型推論
この章では下記のこと(P.1)
- テンプレートの型がどのように推論されるか
- autoはこれをどのように利用しているか
- decltypeはどのように処理されるか
- コンパイラを利用した推論結果を可視化する方法

## 項目1：テンプレートの型推論を理解する

仮引数の型Tがどのように推論されるかを解説している項目。

仮引数の型Tは、実引数exprの型だけで決まるのではなく、仮引数paramからも影響を受けるとあり、

```
template<typename T>
void f(ParammType param)

f(expr);
```

仮引数paramは、下記３種類のケースを検証すべきとある。

1.  ParamTypeが参照orポインタ
2.  ParamTypeがユニヴァーサル参照
3.  ParamTypeが参照でもポインタでもない

1.について、仮引数が参照の場合、実引数に参照を渡しても、いい感じにTを推論してくれる。

2.のユニバーサル参照とは、右辺値参照の形```T&&```で宣言されるモノで、

実引数(呼び出し側)で左辺値を渡したら、仮引数は左辺値参照と解釈され、
右辺値を渡すとケース1で解釈されるとのこと。ユニバーサル参照の詳細は項目24。

```
const int& rcx =10;

f(rcx); //rcxは左辺値なので、仮引数の型Tはconst int&と解釈される
f(10); //10は右辺値なので、仮引数の型Tはint&&と解釈される
```

3.は仮引数への値渡しとなるので、値はコピーされ新規オブジェクトを保持するので、仮引数が参照となることはない。

**値渡しの場合は、実引数がconst inｔ型であっても、仮引数の型Tはint型と推論される。(コピーによりconst性は失われる)**

### 実引数が配列の場合
仮引数に配列を書いても、コンパイラは自動でポインタの宣言として扱う。
```
void myFunc(int param[]);  -> void myFunc(int* param);  
```
テンプレート関数へ値渡しされた配列の型は、ポインタ型に推論されることになる。

驚くことに、**配列への参照は宣言できる!!!**
```
const char name[] = "meruneru";

template<typename T>
void f(T& param)

f(name);  // Tはconst char (&)[9]と解釈される
```

これを使って、配列の要素数を推論するテンプレート（カッコイイ）が紹介されている。

```
template<typename T, std::size_t N>
constexpr std::size_t arraySize(T (&)[N]) noexcept
{
    return N;
}

int keyVals = {1, 2, 3, 4, 5};
int mappedVals[arraySize(keyVals)];
std::array<int, arraySize(keyVals)> mappedVals;  // arraySize(keyVals) = 5
```

### 実引数が関数の場合
関数を渡しても、仮引数では関数ポインタとして扱われる。

```
void someFunc(int, double);

template<typename T>
void f1(T param);

template<typename T>
void f2(T& param);

f1(someFunc);  // void(*)(int, double)
f2(someFunc);  // void(&)(int, double)

```

## 項目2：auto の型推論を理解する

* テンプレートの型推論 -> 項目1
* autoの型推論 -> 本項目

autoを用いた変数宣言では、autoがテンプレートTの役割をして、変数の型指定子(const, &, &&)がParamTypeの役割を果たす。

```const auto& rx = x;```としたとき、xの型を推論する際にコンパイラが自動的にテンプレートを与えて処理される。

基本的に、autoの型推論も、テンプレートの型推論と同じように処理される。

```
const auto& rx = x;

---
template<typename T>
void func_for_rx(const T& param);

func_for_ｒx(x);  //Tはint
```

**しかし、{}を用いた初期化を行う場合だけ特別に、
autoの型推論とテンプレートの型推論で、異なる動作を示す。**

```
int x1 = 27;
int x2(27);
int x3 = {27};
int x4{27};
```
どれも同じように見えるけど、{}を使う場合は違う。
```
auto x1 = 27;  //int
auto x2(27);     //int
auto x3 = {27}; //std::initializer_list<int>, valueは{27}
auto x4{27};    //std::initializer_list<int>  (C++17ではint)
```

```auto x5 = {1, 2, 3.0};```これはコンパイルできない！
std::initializer_list<T>のTを推論できず、失敗することになる。

x5の推論では、２段階の推論が行われている。
auto部分の推論をした後に、std::initializer_list<T>の推論をすることになる。

テンプレートの型推論では、f({})と実引数を指定しても、仮引数側で{}をstd::initializer_listと自動で推論してれない。

また、関数の戻り値auto、ラムダ式の仮引数宣言autoも、どちらもテンプレートの型推論なため、{}を自動で推論しない。


## 項目3：decltype を理解する

```
vector<int> v = {1,2,3};  //decltype(v)はvector<int>
                          //decltype(v[0])はint&

```

operator[]は参照を返すことが多い。(std::vector<bool>は参照ではなく、実体を返すらしい。項目6)

decltype(auto) が必要になるのは、初期化式で参照型にしたいときだ。
```
Widget w;
const Widget& cw = w;

auto myWidget1 = cw;  //myWidget1の型はWidgetとなる。　初期化式のautoなので、const参照は外れる。
decltype(auto) myWidget2 = cw; //myWidget２の型は、const Widget&となる
```

decltypeは、単なる名前以上に複雑な左辺値式を与えると、左辺値参照型を返す。
すなわち、名前以外の左辺値式が型Tを持つ場合、decltypeからはその型としてT&が得られる。

```
int x =10;
decltype(x) //int
decltype((x)) //左辺値式なので、int&
```

この例は非常に怖く、気をつける必要がある。ローカル変数の参照を返すことになる。

```
decltype(auto) f(){
  int x = 10;
  return (x); //int&となるため、ローカル変数xの参照を返してしまう！!!
}
```



## 項目4：推論された型を確認する

### コンパイラによる診断情報
class定義をしないでインスタンス化してエラーをあえて表示させることで、型推論の結果を表示できる。

```
template<typename T>
class TD;

int main(){
    const int theAnswer = 10;

    auto x = theAnswer;
    auto y = &theAnswer;

    TD<decltype(x)> xType;
    TD<decltype(y)> yType;
        
    return 0;
}
----------
<source>: In function 'int main()':
<source>:12:21: error: aggregate 'TD<int> xType' has incomplete type and cannot be defined
   12 |     TD<decltype(x)> xType;
      |                     ^~~~~
<source>:13:21: error: aggregate 'TD<const int*> yType' has incomplete type and cannot be defined
   13 |     TD<decltype(y)> yType;
      |                     ^~~~~
Compiler returned: 1
```

### 実行時出力
```typeid(x).name()```をprintfすると、マングルされた文字列なため見にくいし、推論ルールによりconstや参照が落とされてしまう。

boost.Typeindexを用いて、```type_id_with_cvr<T>().pretty_name()```といった具合に
表示すると良い。

# 2章　auto
## 項目5：明示的型宣言よりもauto を優先する
1. 初期化忘れがない

```
int x1; //初期化してない、よくない
auto x2; //初期化子が必要。コンパイルエラー
auto x3 =0; //OK
```

2. std::functionよりもautoの方が早くてメモリも無駄がない
ラムダ式の型もstd::functionで表現できるけど、メモリ使用量も多いし遅い。

3. 将来的なバイト単位の変更に強い

unsignedの値の範囲は32bit/64bitOSで異なるが、
autoだとコンパイラによって切り分けてくれる。

これは、timeの２０３７年問題にも通ずる。
```
unsigned sz = vec.size();  //32bit/64bitOSで異なるから移植性悪い
auto sz = vec.size();  //size_t型と推論
```

4. 思わぬ落とし穴にハマる

```
std::unorderd_map<std::string, int> m;

for (const std::pair<std::string, int>& p: m){ // std::pair<const std::string, int>なのに・・・間違っている！！！
    ....
};

//以下が良い
for (const auto& p: m){
    ....
};
```

autoにするとコードの可読性が落ちるというけど、
他のコンパイラ言語も似たような機能あるし、型推論で大規模ソフト書けてるし問題ないのでは？とのこと。

## 項目6：auto が期待とは異なる型を推論する場面ではETII を用いる
operator[]は基本的にはT&を返すが、
std::vector<bool>はstd::vector<bool>::refarenceを返す。(C++では、ビットの参照が許されてないため)

```
autp highPriority = features(w)[5]; //std::vector<bool>::refarenceの実装依存の場所にアクセス

autp highPriority = static_cast<bool>(features(w)[5]); //明示的キャストしてautoに伝えればOK

```

# 3章　現代のC++ への移行
## 項目7：オブジェクト作成時の() と{} の違い
初期化する形は３つある。

```
int x(0); //丸かっこの初期化子
int y = 0; //等号の初期化子
int z{0}; //波かっこの初期化子
int z = {0}; //波かっこの初期化子と同じ
```

ユーザー定義型の場合、初期化と代入は、呼び出される関数が違う。

```
Widget w1; //デフォルトコンストラクタ
Widget w2 = w1; //コピーコンストラクタ
w1 =w2; //コピー演算子operatpr=
```

C++11では、初期化の統一記法(uniform initialization)という概念があり、構文としては`{}`を使う。
利点はいろいろある。
* 適用範囲がもっとも広い初期化構文
* 精度を落とす暗黙の型変換の排除
* 関数宣言とコンストラクタを混同しない

### ```{}```の意外な動作

autoで```{}```を推論するとstd::initializer_listと推論することになる。
型推論されるとき、std::initializer_listと推論されるため、いままでと違うコンストラクタを呼び出すことになる。

```
class Widget{
public:
    Widget(int i, bool b); //A
    Widget(int i, double d); //B

    Widget(std::initializer_list<long double> il); //C
}

Widget w1(10, true); //A
Widget w2{10, true}; //C, std::initializer_listと一致とコンパイラが判断

Widget w1(10, 5.0); //B
Widget w1{10, 5.0}; //C, std::initializer_listと一致とコンパイラが判断

```

### 空のstd::initializer_listはどうなる？

```
Widget w1; //デフォルトコンストラクタ呼び出し
Widget w2{}; //デフォルトコンストラクタが呼び出されると規定されている！
Widget w3(); //関数宣言となる！！
Widget w4({}); //空のstd::initializer_listによるコンストラクタ呼び出し
Widget w5{{}}; //空のstd::initializer_listによるコンストラクタ呼び出し
```

## 項目8：0 やNULL よりもnullptr を優先する

0やNULLはint型と解釈される。
nullptrはすべてのポインタ型を表す型として扱われ、
std::nullptr_tと定義されている。std::nullptr_tはnullptrの型として再定義されている。

```
void f(int);
void f(bool);
void f(void*);

f(0); //f(int)が呼ばれる
f(NULL); //f(int)が呼ばれる
f(nullptr); //f(void*)が呼ばれる
```

### nullptrは可読性が上がる

findRecord()の戻り値がnullptrだと、ポインタ型を返すことがすぐに分かる。
```
auto result = findRecord();
if(result == 0 ){
    ....
}

auto result = findRecord();
if(result == nullptr ){  //
    ....
}
```

テンプレートの型推論により、0やNULLはintと判断され、ポインタ型と解釈させることができない。

型推論を伴うヌルポインタは、nullｐｔｒでなければいけない。

```
using MutexGuard = std::lock_guard<std::mutex>;

template<typename FuncType,
         typename MuxType,
         typename PtrType>
decltype(auto) lockAndCall(FuncType func, MuxType& mutex, PtrType ptr)
{
    MutexGuard g(mutex);
    return func(ptr);
}

auto result = lockAndCall(f1, f1m, 0); //コンパイルエラー
auto result = lockAndCall(f1, f1m, NULL); //コンパイルエラー
auto result = lockAndCall(f1, f1m, nullptr); //コンパイルOK!
```

## 項目9：typedef よりもエイリアス宣言を優先する

typedefもエイリアス宣言(using)も基本的には同じだけど、
ネストしたTを表現する場合は、エイリアス宣言に軍配が上がる。

以下のようにネストしたTがあっても、直感的に宣言できる。
エイリアステンプレートと呼ぶ。

usingを使わない場合、ネストしたstuctを作る必要があり煩雑だった。

```
template<typename T>
using MyAllocList = std::list<T, MyAlloc<T>>;
```


## 項目10：enum にはスコープを設ける

C++98のenumはスコープを持たないが、C++11のenum classはスコープを持つ。

### enum classの利点

1. スコープを持つ
2. 暗黙の型変換をしない(C++98のenumは整数型や浮動小数点型へ自動で変換されてしまう)

```
// C++98 style
// enum Color {black, white, red};

// C++11 style
enum class Color {black, white, red};
Color c = white; //compile error!
Color c = Color::white; //ok
auto c = Color::white; //ok
```

### C++98 styleが勝っているユースケース

std::tuple内のフィールドを表現する場合だけ、
C++98 styleのenumが有用とのこと。

```
using UserInfo = 
    std::tuple<std::string,  //name
               std::string,  //email
               std::size_t>; //reputation

enum UserInfoFields { uiName, uiEmail. uiReputation };

UserInfo uiInfo;
...

auto val = std::get<uiEmail>(uInfo); //この文だけで、emailなことが分かる！
```

## 項目11：private な未定義関数よりもdelete を優先する

コピーコンストラクタやコピー代入演算子は特殊メンバ関数であり、
ユーザ定義がない場合、コンパイラが自動で生成してしまうため、
C++98ではprivateなメソッドとして宣言するのが常識だった。

C++11では、deleteという予約語が追加された。

deleteされた関数はprivateではなくpublicと宣言することで、
コンパイル時のエラー文言が分かりやすくなる利点がある。

```
// C++98 style
class basic_ios: public ips_base {
public:
    ...
private:
    basic_ios(const basic_ios&); // not defined
    basic_ios& operator=(const basic_ios&); //not defined
}

// C++11 style
class basic_ios: public ips_base {
public:
    basic_ios(const basic_ios&) = delete;
    basic_ios& operator=(const basic_ios&) = delete;
}
```

また、deleteを使うと、呼び出されたくないオーバーロードを排除することができる。

```
bool isLucky(int number);

bool isLucky(char number) = delete;
bool isLucky(bool number) = delete;
bool isLucky(double number) = delete;

```

また、無効なテンプレートのインスタンス化も防ぐことができる。

```
template<typename T>
void processPointer(T* ptr);

template<>
void processPointer(void* ptr) = delete;
template<>
void processPointer(char* ptr) = delete;
template<>
void processPointer(const void* ptr) = delete;
template<>
void processPointer(const char* ptr) = delete;
```

## 項目12：オーバライドする関数はoverride と宣言する

派生元でvirtualと宣言し、派生先でoverrideと書く。

```
class Base{
public:
    virtual void dowork();
};

class Derived: Base{
public:
    virtual void dowork() override;
};
```

オーバーライドできる要件
1. 基底クラスの関数は仮想関数でなければいけない
2. 基底クラス、派生クラスの関数名は一致してなければいけない(デストラクタは例外)
3. 基底クラス、派生クラスそれぞれの関数の仮引数型は一致していなければいけない
4. 基底クラス、派生クラスそれぞれの関数のコンスト性は一致していなければいけない
5．基底クラス、派生クラスそれぞれの関数の戻り方および例外指定は互換でなければいけない
6. 基底クラス、派生クラスそれぞれの関数の参照修飾子も一致していなければいけない

メンバ関数の参照修飾子は、C++11で追加された機能のひとつ。

```
// 関数の参照修飾子
class Widget{
public:
    void dowork() &; //*thisが左辺値
    void dowork() &&;//*thisが右辺値
};

Widget w;
w.dowork(); //void dowork() &が呼ばれる
makeWidget().dowork(); //void dowork() &&が呼ばれる
 
```

## 項目13：iterator よりもconst_iterator を優先する

iteratorよりもconst_iteratorがいいのは当然だろう、と思ったけど
C++98時代のconst_iteratorは縛りがあり、使いにくかったとのこと。

一例は、std::vectorへのinsertで第一引数にiteratorを指定するのだが、
そのiteratorにconst_iteratorを渡すことはできなかった。（要素の挿入位置をconst_iteratorで指せなかった）

C++11では、cbegin()/cend()を使うことで、const_iteratorを使ってfind等を使うことができるようになった。

```
std::vector<int> values;

auto it =
    std::find(values.cbegin(), values.cend(), 1983);

values.insert(it, 1998);
```

## 項目14：例外を発生させない関数はnoexcept と宣言する

C++98で例外指定というものがあったが、色々な危険性を帯びたモノだった。
C++11では、例外を発出しない、ということを宣言するキーワードが追加された。

[本の虫:C++の例外指定](https://cpplover.blogspot.com/2014/10/c.html)

noexceptの利点
1. 例外発生時にコールスタックを呼び出し地点まで巻き戻さなくてよい。コンパイラの最適化ができる。

とはいえ、自分自身で例外を投げなくても、使っているAPIが暗黙的に例外を出すこともある。
絶対に例外を出さない、ということが設計上言えるときにしかつけることはできない。

デストラクタは基本的に勝手にnoexeptをつけてくれるから、明示しなくてもOK


## 項目15：可能な場面では常にconstexpr を用いる

### constexprオブジェクト

コンパイル時に定数として解釈さたいときは、onstexprをつける。
すべてのcostexprオブジェクトはconstだが、constだからといってconstexprであるわけでない。

```
constexpr auto arraySize = 10;
std::array<int, arraySize> data; // コンパイルできる
```

### constexpr関数

constexpr関数は、コンパイル時定数を与えられて呼び出された場合はコンパイル時定数を返し、
コンパイル時点では値が決まらない引数を渡された場合は、実行時に結果を返す。

squareの前のconstexprは、戻り値がconstという意味ではなく、
引数numがコンパイル時定数ならば関数の戻り値もコンパイル時定数となる可能性があるという意味。
```
constexpr
int square(int num) noexcept {
    return num * num;
}

----
constexpr int x = 10;
square(x); // 100がコンパイル時に返される
```

constexpxprはクラスにも使える。（とはいえ、メンバ変数がコンパイル時に確定するものだだが。）

## 項目16：const メンバ関数はスレッドセーフにする

複数スレッドが、同じオブジェクトのconstメンバ関数を安全に呼ぶためにどうすべきか書かれている。

### std::lock_guard<std::mutex> で排他制御する場合

複数スレッドから同じメンバ変数へアクセスされるのでmutexを使う。

```
class Polynomial {
public:
    using RootsType = std::vector<double>;
...

RootsType roots() const;

private:
    mutable std::mutex m; //これが大切
    mutable bool rootsAreValid{false}; //const関数内で更新するためmutable
    mutable RootsType rootVals{};      //const関数内で更新するためmutable
};

RootsType Polynomial::roots() const{
    std::lock_guard<std::mutex> g(m);
    if(!rootsAreValid){
        ... //未キャッシュのときの処理
        rootsAreValid = true;
     }
     return rootVals;
}
```

### std::atomicを使う場合

ロックする変数が一つの場合はstd::atomicを使うとよい。
上の例だと、rootsAreValidとrootValsを排他する必要があるため、
都合がよくない。

std::atomicの使い方は、
[スレッドセーフな関数について](https://teratail.com/questions/113653) の回答がわかりやすい。

[std::atomicのコード例](https://wandbox.org/permlink/BwTTPifBDcZWhgh0)

## 項目17：自動的に生成される特殊メンバ関数を理解する

特殊メンバ関数とは、C++が自動生成するメンバ関数のこと。
生成された特殊メンバ関数は、暗黙的にpublicかつinlineとなる。

C++98ではデフォルトコンストラクタ、デストラクタ、コピーコンストラクタ、コピー代入演算子の４個だった。
C++11でムーブコンストラクタ、ムーブ代入演算子の２個追加された。

```
class Widget{
public:
    Widget(Widget&& rhs); //ムーブコンストラクタ
    Widget& operator=(Widget&& rhs); //ムーブ代入演算子
};
```

### デフォルトコンストラクタが自動生成する条件

クラスにコンストラクタが１個も宣言されていない場合である。
実引数が必須なコンストラクタがあれば、デフォルトコンストラクタは自動生成されない。

### ムーブコンストラクタが自動生成する条件

ムーブコンストラクタ、ムーブ代入演算子が宣言されていないときに自動生成される。
ムーブ代入演算子が宣言されていると、ムーブコンストラクタは自動生成されない。

コピー演算（コピーコンストラクタまたはコピー代入演算子）を明示的に宣言したクラスの場合は、
ムーブ演算は自動生成されない。

理由：コピー演算の宣言をするということは、通常のメンバ単位のコピーでは不十分な状況ということを示唆しているため、
ムーブ演算もふさわしくない状況と判断して、ムーブ演算を自動でしない。

上記から、ムーブ演算を宣言すると、コピー演算を自動で無効(=delete)にする。

### 三関数同時ルール(Rule of Three)

コピーコンストラクタ、コピー代入演算子、デストラクタのいずれか１つでも宣言する場合は、
３つをすべて宣言するというルール。

リリース管理を行うクラスでは、ほとんどの場合はコピー演算の動作を引き継ぐ必要性があるという観測から下記が導かれた。

1. コピー演算の一方が何らかのリリース管理を伴うならば、もう一方のコピー演算でも同じリリース管理がおそらく必要になるだろう
2. おそらくクラスデストラクタでも同じリソースを管理することになるだろう。

この考え方、C++11では、
コピー演算を宣言すればムーブ演算の暗黙の生成を抑圧すべきということになる。
クラスのムーブ演算が生成されるのは、下記がすべて真の場合のみ。
(リリース管理しなくてよいということか？)

- クラスがコピー演算を宣言してない
- クラスがムーブ演算を宣言していない
- クラスがデストラクタを宣言していない



# 4章　スマートポインタ
## 項目18：独占するリソースの管理にはstd::unique_ptr を用いる
## 項目19：共有するリソースの管理にはstd::shared_ptr を用いる
## 項目20：不正ポインタになり得るstd::shared_ptr ライクなポインタにはstd::weak_ptrを用いる
## 項目21：new の直接使用よりもstd::make_unique やstd::make_shared を優先する
## 項目22：Pimpl イディオムを用いる際は特殊メンバ関数を定義する
# 5章　右辺値参照、ムーブセマンティクス、完全転送
## 項目23：std::move とstd::forward を理解する
## 項目24：ユニヴァーサル参照と右辺値参照の違い
## 項目25：右辺値参照にはstd::move を、ユニヴァーサル参照にはstd::forward を用いる
## 項目26：ユニヴァーサル参照をとるオーバロードは避ける
## 項目27：ユニヴァーサル参照をとるオーバロードの代替策を把握する
## 項目28：参照の圧縮を理解する
## 項目29：ムーブ演算は存在しない、コスト安でもない、使用もされないと想定する
## 項目30：完全転送できない場面を把握する
# 6章　ラムダ式
## 項目31：ディフォルトのキャプチャモードは避ける
## 項目32：クロージャ内にオブジェクトをムーブする場面では初期化キャプチャを用いる
## 項目33：auto&& 仮引数をstd::forward する場合はdecltype を用いる
## 項目34：std::bind よりもラムダを優先する
# 7章　並行API
## 項目35：スレッドベースよりもタスクベースプログラミングを優先する
## 項目36：非同期性が不可欠の場面ではstd::launch::async を指定する
## 項目37：std::thread はすべての場面でjoin 不可にする
## 項目38：スレッドハンドルのデストラクタ動作の差異には注意する
## 項目39：イベントが1 度切りならばvoid なfuture を検討する
## 項目40：並行処理にはstd::atomic を、特殊メモリにはvolatile を用いる
# 8章　もう一ひねり
## 項目41：コピー可能仮引数のムーブコストが安く、かつ常にコピーする場面では値渡しを検討する
## 項目42：要素の挿入の代わりに直接配置を検討する
