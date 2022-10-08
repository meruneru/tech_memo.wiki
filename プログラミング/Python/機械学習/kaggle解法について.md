# Mayo clinic

https://www.kaggle.com/competitions/mayo-clinic-strip-ai/overview

## タスク
高解像度の病理画像が提供され、血栓の原因がCEかLAAのどちらかであるかを判定する問題。

## 提供データ
trainデータは、CEが73%, LAAが27%という不均衡なデータ
otherデータはCEやLAA以外の病理データ

## 自分の解法
掲示板を見ると、高解像度の画像はタイルに分割して、分割したタイルをNNに入力するマルチインスタンス学習(MIL)が医療画像でよく使われるという情報をもとに、
その方針でモデルを作ったが、性能は出なかった。

[3位の解法](https://www.kaggle.com/competitions/mayo-clinic-strip-ai/discussion/358187)otherデータを使って、ResNet152をPre-trainして、病理画像を事前に学習させておくことで、スコアが上がったとのこと。
また、タイル分割したデータをMILするのではなく、16枚それぞれを予測して、その平均値を予測結果として使うようにしたとのこと。



