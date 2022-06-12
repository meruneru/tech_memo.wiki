# axis0, axis1について

shapeが(3,4)のX, Yがある。

X,Yをaxis0で連結すると(6,4)の行列に、
X,Yをaxis1で連結すると(3,8)の行列となっている。

![[Pasted image 20220612094314.png]]

```val[axis0][axis1]```という形で見て、
指定したaxisが無くなるようになる。

axis0を指定すると、
Original (3,4) -> axis0指定 -> (?, 4) -> 連結 -> (6,4)

axis1を指定すると、
Original (3,4) -> axis0指定 -> (3, ?) -> 連結 -> (3,8tr)