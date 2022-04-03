# watchモード
問題を次々に解いていくモードとのこと。

```bash
$ rustlings watch
```



# filter

```rust
fn vec_loop(mut v: Vec<i32>) -> Vec<i32> {
    for i in v.iter_mut() {
        *i *=2;
    }

    // At this point, `v` should be equal to [4, 8, 12, 16, 20].
    v
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_vec_loop() {
        let v: Vec<i32> = (1..).filter(|x| x % 2 == 0).take(5).collect();
        let ans = vec_loop(v.clone());

        assert_eq!(ans, v.iter().map(|x| x * 2).collect::<Vec<i32>>());
    }
}
```

# main関数の戻り値
mainの戻り値がゼロのとき成功、非ゼロのとき失敗を表す。

https://doc.rust-lang.org/book/ch09-02-recoverable-errors-with-result.html

Result型に```Box<dyn Error>```というトレイトオブジェクトを返すことで、失敗を表現できる。
Result型のErrをreturnできるようになるようだ。

```
fn main() -> Result<(), Box<dyn Error>> {

	let x: i64 = user_input.parse()?   // parse失敗でErrをreturn

    Ok(())
}
```

# map_errで戻り値の型変換

```.map_err()```はResult型のコンビネータで、
引数で渡したfunctionをErrのときに呼び出す。

```str::parse()```のエラー時はParseIntを返すが、どうにかしてPaserPosNonzeroErrorという独自定義のエラーに変換したい。

```s.parse().map_err(ParsePosNonzeroError::from_parse_int)?;```このように、parse失敗時にfrom_parse_int()を呼び出し、そのさきで独自定義のエラーを返すことができる。


```rust

fn parse_pos_nonzero(s: &str)
    -> Result<PositiveNonzeroInteger, ParsePosNonzeroError>
{
    let x: i64 = s.parse()
        .map_err(ParsePosNonzeroError::from_parse_int)?;
    PositiveNonzeroInteger::new(x)
        .map_err(ParsePosNonzeroError::from_creation)
}

impl ParsePosNonzeroError {
    fn from_creation(err: CreationError) -> ParsePosNonzeroError {
        ParsePosNonzeroError::Creation(err)
    }
    // TODO: add another error conversion function here.
    fn from_parse_int(err: ParseIntError) -> ParsePosNonzeroError {
        ParsePosNonzeroError::ParseInt(err)
    }
}


```

# Displayトレイトが定義された型だけ呼び出せる

型Tは任意の型が入るが、print()を呼び出せるのはDisplayトレイトが定義された型だけに制限している。

```rust
pub struct ReportCard<T> {
    pub grade: T,
    pub student_name: String,
    pub student_age: u8,
}

impl<T:Display> ReportCard<T>{
    pub fn print(&self) -> String {
        format!("{} ({}) - achieved a grade of {}",
            &self.student_name, &self.student_age, &self.grade)
    }
}

```

