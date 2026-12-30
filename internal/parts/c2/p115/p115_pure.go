//go:build !arm64 && !amd64

package p115

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p114"
	"unsafe"
)

func Fn1147(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, s, d, e, f, g, h, i, j, k, l, n, o, p, q int32
	var r int32
	b = m.Env.PyList_New(m, l1)
	a = m.M
	if b == 0 {
	} else {
		if l1 == 0 {
		} else {
			c = l1 << 2
			if c == 0 {
			} else {
				s = *(*int32)(unsafe.Add(a, uint32(b)+12))
				base.MemoryCopy(m, s, l0, c)
			}
			d = *(*int32)(unsafe.Add(a, uint32(l0)))
			e = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
			}
			if l1 == 1 {
			} else {
				f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				g = *(*int32)(unsafe.Add(a, uint32(f)))
				if 1073741823 < g {
				} else {
					*(*int32)(unsafe.Add(a, uint32(f))) = g + 1
				}
				if l1 == 2 {
				} else {
					h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
					i = *(*int32)(unsafe.Add(a, uint32(h)))
					if 1073741823 < i {
					} else {
						*(*int32)(unsafe.Add(a, uint32(h))) = i + 1
					}
					if l1 == 3 {
					} else {
						j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
						k = *(*int32)(unsafe.Add(a, uint32(j)))
						if 1073741823 < k {
						} else {
							*(*int32)(unsafe.Add(a, uint32(j))) = k + 1
						}
						if l1 == 4 {
						} else {
							l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
							n = *(*int32)(unsafe.Add(a, uint32(l)))
							if 1073741823 < n {
							} else {
								*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
							}
							if l1 == 5 {
							} else {
								o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
								p = *(*int32)(unsafe.Add(a, uint32(o)))
								if 1073741823 < p {
								} else {
									*(*int32)(unsafe.Add(a, uint32(o))) = p + 1
								}
								if l1 == 6 {
								} else {
									q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
									r = *(*int32)(unsafe.Add(a, uint32(q)))
									if 1073741823 < r {
									} else {
										*(*int32)(unsafe.Add(a, uint32(q))) = r + 1
									}
								}
							}
						}
					}
				}
			}
		}
	}
	return b
}
func Fn1444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, b, c, aE, g, k, q, L, aF, aG, r, N, s, t, u, O int32
	var P, v, w, Q, aH, R, S, aI, aJ, x, T, y, U, aK, V, aL int32
	var aM, aN, aO, W, aP, aQ, aR, aS, X, aT, aU, aV, aW, Y, aX, aY int32
	var aZ, a0, Z, a1, a2, a3, a4, aa, a5, a6, a7, a8, ab, a9, ba, bb int32
	var bc, ac, bd, be, bf, bg, ad, bh, bi, bj, bk, ae, bl, bm, af, ag int32
	var z, A, bn, ah, ai, B, d, e, bo, bp, bq, br, aj, C, ak, bs int32
	var f, bt, al, am, bu, an, bv, bw, ao, D, bx, by, ap, l, bz, bA int32
	var bB, bC, bD, E, bE, bF, aq, bG, bH, F, bI, bJ, ar, bK, bL, G int32
	var bM, bN, as, bO, bP, H, bQ, bR, at, bS, bT, I, bU, bV, bW, bX int32
	var au, bY, J, n, av, aw, bZ, ax, h, o, b0, b1, b2, i, K, p int32
	var ay, az, aA, aB, aC int32
	var j, b3, b4, b5, b6, b7 int64
	_, _ = bB, b2
	aD = m.G0
	b = aD - 160
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	c = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	b3 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b7
	if l3 == 0 {
		goto f
	}
	g = 0
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < g {
		i = g
		goto b
	}
	if k == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 10630
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 124857
	bz = m.G15
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, l+124398, b)
	a = m.M
	i = 0
b:
	K = i
m:
	p = *(*int32)(unsafe.Add(a, uint32(b+112+K)))
	if p == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	if az != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
d:
	aA = K + 4
	if aA != 40 {
		K = aA
		goto m
	}
	aB = m.G1
	Fn1382(m, aB+10503, 306, aB+4195)
	a = m.M
	aC = 0
n:
	m.G0 = b + 160
	return aC
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 10630
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 124857
	b0 = m.G15
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, o+124398, b+32)
	a = m.M
	i = g
	goto b
o:
	h = d + 2
	goto a
p:
	h = d + 3
	goto a
c:
	bX = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < au {
		goto q
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = au + 1
q:
	J = 0
r:
	n = *(*int32)(unsafe.Add(a, uint32(b+112+J)))
	if n == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		goto e
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	bZ = m.G5
	ax = J + 4
	if ax != 40 {
		J = ax
		goto r
	}
	aC = bZ
	goto n
h:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bE
	if 1073741823 < E {
		goto s
	}
	bF = m.G5
	aq = E + 1
	*(*int32)(unsafe.Add(a, uint32(bF))) = aq
	F = aq
t:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bI
	if 1073741823 < F {
		goto u
	}
	bJ = m.G5
	ar = F + 1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ar
	G = ar
v:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bM
	if 1073741823 < G {
		goto w
	}
	bN = m.G5
	as = G + 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = as
	H = as
x:
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bQ
	if 1073741823 < H {
		goto y
	}
	bR = m.G5
	at = H + 1
	*(*int32)(unsafe.Add(a, uint32(bR))) = at
	I = at
z:
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bU
	if 1073741823 < I {
		goto A
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = I + 1
A:
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bW
	goto c
i:
	bC = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	E = bD
	goto h
f:
	if l2 != 1 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ak {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ak + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	bs = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(bs)))
	if f < 1073741824 {
		goto C
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bt
D:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = am
	bu = *(*int32)(unsafe.Add(a, uint32(am)))
	D = bu
E:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bx
	if 1073741823 < D {
		goto i
	}
	by = m.G5
	ap = D + 1
	*(*int32)(unsafe.Add(a, uint32(by))) = ap
	E = ap
	goto h
g:
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+87)))
	if aG&4 == 0 {
		goto F
	}
	r = l2 << 2
	N = l1 + r
	s = b + 64 + r
	t = 0
G:
	u = t << 2
	O = *(*int32)(unsafe.Add(a, uint32(l3+16+u)))
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	if P == 0 {
		goto H
	}
	v = b + 112 + r
	w = s + 4
	Q = P
I:
	aH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aH == O {
		goto J
	}
	R = 4
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	if S != 0 {
		v = v + R
		w = w + R
		Q = S
		goto I
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	aI = m.G1
	aJ = Fn1429(m, O, b+64, s, b+156, aI+10630)
	a = m.M
	switch aJ + 1 {
	case 0:
		i = g
		goto b
	default:
	case 2:
		goto K
	}
j:
	V = t + 1
	if V != k {
		t = V
		goto G
	}
L:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aN != 0 {
		goto M
	}
	aO = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < W {
		goto N
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = W + 1
N:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aQ
M:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aR != 0 {
		goto O
	}
	aS = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < X {
		goto P
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = X + 1
P:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aU
O:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aV != 0 {
		goto Q
	}
	aW = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < Y {
		goto R
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = Y + 1
R:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aY
Q:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aZ != 0 {
		goto S
	}
	a0 = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < Z {
		goto T
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = Z + 1
T:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a2
S:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if a3 != 0 {
		goto U
	}
	a4 = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < aa {
		goto V
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = aa + 1
V:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a6
U:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a7 != 0 {
		goto W
	}
	a8 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ab {
		goto X
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = ab + 1
X:
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ba
W:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bb != 0 {
		goto Y
	}
	bc = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ac {
		goto Z
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = ac + 1
Z:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = be
Y:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bf != 0 {
		goto aa
	}
	bg = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ad {
		goto ab
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = ad + 1
ab:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bi
aa:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bj != 0 {
		goto ac
	}
	bk = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ae {
		goto ad
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = ae + 1
ad:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bm
ac:
	if 0 < l2 {
		goto c
	}
	af = (1 - l2) & 3
	if af == 0 {
		B = l2
		goto ae
	}
	ag = af
	z = l2
	A = b + 112 + l2<<2
af:
	bn = *(*int32)(unsafe.Add(a, uint32(A)))
	if bn == 0 {
		h = z
		goto a
	}
	ah = z + 1
	ai = ag + -1
	if ai != 0 {
		ag = ai
		z = ah
		A = A + 4
		goto af
	}
	B = ah
ae:
	if uint32(l2+2) < 3 {
		goto c
	}
	d = B
	e = b + 112 + B<<2
ag:
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if bo == 0 {
		h = d
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bp != 0 {
		goto ah
	}
	h = d + 1
	goto a
k:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < L {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = L + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	goto g
F:
	aL = m.G1
	aM = Fn1430(m, l3, b+64, b+112, l2, k, aL+10630, 1)
	a = m.M
	if aM < 0 {
		i = g
		goto b
	}
	goto L
K:
	y = *(*int32)(unsafe.Add(a, uint32(N+u)))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
aj:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b+112+aK<<2))) = y
	goto j
J:
	x = *(*int32)(unsafe.Add(a, uint32(N+u)))
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < T {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = T + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(v))) = x
	goto j
ah:
	bq = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if bq == 0 {
		goto o
	}
	br = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if br == 0 {
		goto p
	}
	aj = d + 4
	if aj != 1 {
		d = aj
		e = e + 16
		goto ag
	}
	goto c
al:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = f + 2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = an
	if f < 1073741822 {
		goto am
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bv
	goto i
C:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al
	if f != 1073741823 {
		goto al
	}
	goto D
am:
	bw = m.G5
	ao = f + 3
	*(*int32)(unsafe.Add(a, uint32(bw))) = ao
	D = ao
	goto E
s:
	bG = m.G5
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	F = bH
	goto t
u:
	bK = m.G5
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	G = bL
	goto v
w:
	bO = m.G5
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	H = bP
	goto x
y:
	bS = m.G5
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	I = bT
	goto z
}
func Fn1714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, a8, b, G, H, I, S, J, T, K, U, L, V, a9, ba, W int32
	var bb, l, X, n, Y, bc, o, Z, p, aa, bd, ab, be, ac, q, bf int32
	var N, bg, r, ad, ae, s, af, O, P, Q, ag, R, ah, bh, t, ai int32
	var aj, bi, u, ak, al, bj, am, bk, an, e, bl, ao, ap, bm, bn, bo int32
	var f, g, h, bp, aq, ar, c, bq, as, br, bs, at, au, bt, av, bu int32
	var aw, bv, bw, ax, bx, ay, by, az, bz, bA, aA, bB, aB, bC, aC, bD int32
	var bE, aD, bF, aE, bG, aF, bH, bI, bJ, bK, aG, aH, aI, aJ, i, aK int32
	var d, v, aL, aM, w, aN, aO, x, aP, aQ, y, aR, aS, z, aT, aU int32
	var aV, A, bL, bM, bN, B, aW, aX, C, aY, aZ, D, a0, a1, E, a2 int32
	var a3, F, a4, a5, a6, j int32
	var a7, bO, bP, bQ int64
	_, _, _ = bl, bo, bN
	k = 0
	a8 = m.G0
	b = a8 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a7
	G = m.G1
	bO = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bQ
	if l3 == k {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto e
	}
	if H == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 27538
	bl = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto y
	}
	ao = e + 6718
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao
	if l2 < 2 {
		goto A
	}
	ap = 4
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ap
	bm = m.G15
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, e+124398, b)
	a = m.M
a:
	C = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if C == 0 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aY {
		goto f
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aZ
	if aZ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if D == 0 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a0 {
		goto g
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a1
	if a1 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E == 0 {
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a2 {
		goto h
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a3
	if a3 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if F == 0 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a4 {
		goto i
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a5
	if a5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	a6 = m.G1
	Fn1610(m, a6+87731, 166, a6+1428)
	a = m.M
	j = 0
b:
	m.G0 = b + 128
	return j
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if B == 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aW {
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aX
	if aX != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 27538
	bL = m.G15
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, A+124398, b+32)
	a = m.M
	goto e
c:
	bp = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[10])))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bq)+76))
	if as == 0 {
		goto C
	}
	br = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, c, aq, ar)
	a = m.M
	at = br
D:
	au = 0
	if au <= at {
		goto E
	}
	i = 174
d:
	aK = m.G1
	Fn1610(m, aK+87731, i, aK+1428)
	a = m.M
	d = au
t:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto j
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto k
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		goto l
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ
	if aQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		goto m
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aS
	if aS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if z == 0 {
		j = d
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		j = d
		goto b
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		j = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	j = d
	goto b
n:
	switch l2 + -2 {
	case 0:
		O = k
		P = 0
		goto u
	case 1:
		ae = k
		goto v
	case 2:
		goto F
	default:
		goto x
	}
o:
	a9 = m.G1
	ba = Fn1695(m, l3, l1+l2<<2, b+64, b+96, l2, H, a9+93776)
	a = m.M
	if ba < 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if W != 0 {
		n = W
		goto G
	}
	bb = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[9])))
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = X + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	n = l
G:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Y != 0 {
		p = Y
		goto I
	}
	bc = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[9])))
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = Z + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	p = o
I:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aa != 0 {
		q = aa
		goto K
	}
	bd = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ab {
		goto L
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = ab + 1
L:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ac
	q = ac
K:
	if 1 < uint32(l2) {
		f = p
		g = n
		h = q
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bf == 0 {
		aV = l2
		goto s
	}
	N = l2 + 1
	if N == 2 {
		f = p
		g = n
		h = q
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b+96+N<<2)))
	if bg == 0 {
		aV = N
		goto s
	}
	f = p
	g = n
	h = q
	goto c
p:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	goto o
q:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	goto p
r:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	goto q
w:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	goto r
u:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ag + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ah {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ah + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	if P != 0 {
		aj = P
		goto S
	}
	bh = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[9])))
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ai + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	aj = t
S:
	if O != 0 {
		al = O
		goto U
	}
	bi = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[9])))
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ak {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ak + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	al = u
U:
	bj = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < am {
		goto W
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = am + 1
W:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = an
	f = al
	g = aj
	h = an
	goto c
v:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = af + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	O = ae
	P = s
	goto u
F:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ad {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ad + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	ae = r
	goto v
y:
	ao = e + 7192
	goto z
A:
	ap = 2
	goto B
C:
	bs = m.Env.PyObject_SetAttr(m, c, aq, ar)
	a = m.M
	at = bs
	goto D
E:
	bt = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[11])))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bu)+76))
	if aw == 0 {
		goto Z
	}
	bv = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, c, av, g)
	a = m.M
	ax = bv
aa:
	if 0 <= ax {
		goto ab
	}
	i = 175
	goto d
Z:
	bw = m.Env.PyObject_SetAttr(m, c, av, g)
	a = m.M
	ax = bw
	goto aa
ab:
	bx = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[12])))
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(by)+76))
	if az == 0 {
		goto ac
	}
	bz = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, c, ay, f)
	a = m.M
	aA = bz
ad:
	if 0 <= aA {
		goto ae
	}
	i = 176
	goto d
ac:
	bA = m.Env.PyObject_SetAttr(m, c, ay, f)
	a = m.M
	aA = bA
	goto ad
ae:
	bB = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[13])))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bC)+76))
	if aC == 0 {
		goto af
	}
	bD = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, c, aB, h)
	a = m.M
	aD = bD
ag:
	if 0 <= aD {
		goto ah
	}
	i = 177
	goto d
af:
	bE = m.Env.PyObject_SetAttr(m, c, aB, h)
	a = m.M
	aD = bE
	goto ag
ah:
	bF = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[14])))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bG)+76))
	if aF == 0 {
		goto ai
	}
	bH = m.G5
	bI = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, c, aE, bH)
	a = m.M
	aG = bI
aj:
	if 0 <= aG {
		goto ak
	}
	i = 178
	goto d
ai:
	bJ = m.G5
	bK = m.Env.PyObject_SetAttr(m, c, aE, bJ)
	a = m.M
	aG = bK
	goto aj
ak:
	aH = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aI {
		d = aH
		goto t
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI + 1
	d = aJ
	goto t
}
func Fn5103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, bh, b, bi, K, L, X, bj, bk, l, D, bl, bm, bn, E, Y int32
	var f, bo, g, Z, N, aa, t, d, ab, c, ac, ad, bp, bq, ae, br int32
	var bs, bt, bu, O, af, ag, bv, ah, bw, ai, bx, by, n, aj, ak, al int32
	var am, an, ao, bz, P, bA, x, ap, aq, bB, bC, bD, ar, e, bE, as int32
	var bF, at, bG, bH, o, au, av, bI, bJ, Q, R, aw, ax, ay, az, u int32
	var p, aA, aB, bK, q, aC, F, aD, aE, aF, aG, aH, aI, aJ, aK, S int32
	var aL, aM, aN, aO, aP, bL, G, aQ, aR, aS, aT, aU, aV, H, T, U int32
	var aW, h, v, i, j, w, y, k, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, V, z, A, B, a8, a9, r, s, ba, bb, I, bc, bd int32
	var be, bf, J, bM, bN, bO, bg, C int32
	var bP int64
	_, _, _ = bn, bu, bO
	W = 0
	bh = m.G0
	b = bh - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	bi = m.G1
	bP = *(*int64)(unsafe.Add(a, uint32(bi)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bP
	if l3 == W {
		goto o
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto a
	}
	if K == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J + 87451
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J + 124857
	bM = m.G15
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, J+124398, b+16)
	a = m.M
a:
	bg = m.G1
	Fn5002(m, bg+87396, 174, bg+1555)
	a = m.M
	C = 0
b:
	m.G0 = b + 96
	return C
E:
	if l == 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < be {
		goto a
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bf
	if bf != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
d:
	bo = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[16])))
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Z + 1
F:
	N = 0
	aa = N
	t = N
	d = N
	ab = 1
G:
	c = *(*int32)(unsafe.Add(a, uint32(g+16+aa<<2)))
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
H:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = m.G27
	if ad == bp {
		goto q
	}
	bq = m.G5
	if c == bq {
		goto q
	}
	ae = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + 27978
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = br
	bs = m.G15
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, ae+27439, b)
	a = m.M
	O = 0
	h = c
	v = t
	i = O
	j = O
	w = d
	y = 175
	k = O
c:
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aX {
		goto r
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	if aY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if h == 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aZ {
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	if a0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
e:
	if j == 0 {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a1 {
		goto f
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a2
	if a2 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	if i == 0 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto g
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a4
	if a4 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	if k == 0 {
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a5 {
		goto h
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	if a6 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	a7 = m.G1
	Fn5002(m, a7+87396, y, a7+1555)
	a = m.M
	V = 0
	if v == V {
		r = V
		s = w
		goto i
	}
	z = V
	A = v
	B = w
s:
	a8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a8 {
		r = z
		s = B
		goto i
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a9
	if a9 != 0 {
		r = z
		s = B
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	r = z
	s = B
i:
	if s == 0 {
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bb
	if bb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		C = r
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bc {
		C = r
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bd
	if bd != 0 {
		C = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	C = r
	goto b
o:
	if l2 != 1 {
		goto D
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	f = E
	goto d
p:
	bj = m.G1
	bk = Fn5104(m, l3, l1+l2<<2, b+80, b+76, l2, K, bj+87451)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bk < 0 {
		goto E
	}
	if l2 != 0 {
		f = l
		goto d
	}
	if l != 0 {
		f = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D + 87451
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D + 124857
	bl = m.G15
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, D+124398, b+48)
	a = m.M
	goto a
C:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = X + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto p
k:
	aW = 0
	h = T
	v = c
	i = aW
	j = ak
	w = d
	y = U
	k = aW
	goto c
t:
	T = 0
	U = 177
	goto k
K:
	H = 0
	h = H
	v = c
	i = H
	j = H
	w = F
	y = 178
	k = H
	goto c
L:
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		goto u
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	if aS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	aT = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < aU {
		z = aT
		A = c
		B = G
		goto s
	}
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(aV))) = aU + 1
	z = aV
	A = c
	B = G
	goto s
q:
	if t == 0 {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < af {
		goto l
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ag
	if ag != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	bv = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[17])))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if ai == 0 {
		goto M
	}
	bx = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, f, ah)
	a = m.M
	n = bx
N:
	aj = 176
	ak = 0
	if n != 0 {
		goto O
	}
	T = 0
	U = aj
	goto k
M:
	by = m.Env.PyObject_GetAttr(m, f, ah)
	a = m.M
	n = by
	goto N
O:
	al = m.Env.PyObject_HasAttrWithError(m, n, c)
	a = m.M
	if al == -1 {
		T = n
		U = aj
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < am {
		goto v
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = an
	if an != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	if al == 0 {
		G = d
		goto w
	}
	ao = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[18])))
	P = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[19])))
	bA = *(*int32)(unsafe.Add(a, uint32(P)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bz, P, bA)
	a = m.M
	if x == 0 {
		goto P
	}
	ap = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ap {
		e = x
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ap + 1
	e = x
x:
	bE = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[20])))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if at == 0 {
		goto Q
	}
	bG = m.T0[at].(func(*base.Module, int32, int32) int32)(m, f, as)
	a = m.M
	o = bG
R:
	au = 177
	if o != 0 {
		goto S
	}
	av = 0
	h = av
	v = c
	i = e
	j = ak
	w = d
	y = au
	k = av
	goto c
w:
	aQ = 1
	if ab&aQ != 0 {
		aa = aQ
		t = c
		d = G
		ab = 0
		goto G
	}
	goto L
P:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto T
	}
	bB = m.G22
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_GivenExceptionMatches(m, aq, bC)
	a = m.M
	if bD == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
T:
	ar = Fn5005(m, P)
	a = m.M
	if ar == 0 {
		goto t
	}
	e = ar
	goto x
Q:
	bH = m.Env.PyObject_GetAttr(m, f, as)
	a = m.M
	o = bH
	goto R
S:
	bI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bJ = m.G12
	if bI == bJ {
		goto U
	}
	u = e
	p = 0
	aA = -2147483647
	aB = b + 84
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	bK = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[21])))
	if q == 0 {
		aL = u
		aM = p
		aN = o
		goto W
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aC {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aC + 1
X:
	F = m.Env.PyObject_Vectorcall(m, u, aB, aA, q)
	a = m.M
	if p == 0 {
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aD {
		goto m
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aE
	if aE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aF {
		goto y
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aG
	if aG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aH {
		goto z
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aI
	if aI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aJ {
		goto A
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aK
	if aK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	if F != 0 {
		goto Y
	}
	S = 0
	aL = S
	aM = S
	aN = S
W:
	h = 0
	v = c
	i = aL
	j = aM
	w = d
	y = au
	k = aN
	goto c
U:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aw {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aw + 1
Z:
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ax {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ax + 1
aa:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto B
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	u = Q
	p = R
	aA = 2
	aB = b + 80
	goto V
Y:
	if d == 0 {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto n
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	bL = m.Env.PyObject_SetAttr(m, f, c, F)
	a = m.M
	if bL == -1 {
		goto K
	}
	G = F
	goto w
}
func Fn5973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aV, b, P, q, Q, A, R, B, S, C, T, aW, aX, D, U int32
	var E, V, F, W, r, aY, aZ, a0, a1, a2, X, Y, G, H, a3, I int32
	var J, f, g, a4, a5, a6, a7, Z, aa, a8, a9, d, ba, K, bb, j int32
	var ab, ac, bc, bd, be, ad, e, bf, ae, bg, af, bh, bi, c, ag, ah int32
	var ai, bj, bk, h, aj, ak, al, bl, bm, k, am, an, bn, bo, L, N int32
	var ao, ap, aq, ar, l, as, i, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, s, aD, aE, aF, aG, aH, n, t, aI, aJ, u, aK, aL, v, aM int32
	var aN, o, w, bp, bq, br, x, aO, aP, y, aQ, aR, z, aS, aT, aU int32
	var p int32
	var bs, bt int64
	_, _ = a0, br
	O = 0
	aV = m.G0
	b = aV - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	P = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	if l3 == O {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto l
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 76464
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 27538
	aY = m.G15
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, r+124398, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aU = m.G1
	Fn5680(m, aU+76413, 551, aU+3791)
	a = m.M
	p = 0
e:
	m.G0 = b + 96
	return p
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 76464
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27538
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, w+124398, b+32)
	a = m.M
	goto c
D:
	o = g + 2
	goto b
E:
	o = g + 3
	goto b
F:
	o = l2 + H
	goto b
f:
	aa = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ba = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[24])))
	K = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[25])))
	bb = *(*int32)(unsafe.Add(a, uint32(K)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, ba, K, bb)
	a = m.M
	if j == 0 {
		goto G
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		e = j
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ab + 1
	e = j
o:
	bf = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[26])))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if af == 0 {
		goto H
	}
	bh = m.T0[af].(func(*base.Module, int32, int32) int32)(m, e, ae)
	a = m.M
	c = bh
I:
	if c == 0 {
		s = e
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ai + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a9
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	h = m.Env.PyObject_VectorcallMethod(m, bk, b+64, int32(-2147483646), int32(0))
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto r
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if h == 0 {
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = al + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	k = m.Env.PyObject_VectorcallMethod(m, bm, b+64, int32(-2147483646), int32(0))
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if k == 0 {
		s = h
		goto p
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = m.G12
	if bn == bo {
		goto L
	}
	l = c
	as = b + 68
	i = 0
	at = -2147483646
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	au = Fn5667(m, l, as, at)
	a = m.M
	if i == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto v
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	if au == 0 {
		goto a
	}
	n = au
N:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aI {
		goto j
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ
	if aJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aK {
		goto k
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aL
	if aL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		p = n
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aM {
		p = n
		goto e
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aN
	if aN != 0 {
		p = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = n
	goto e
x:
	X = 3
	Y = l2 & X
	if Y == X {
		J = l2
		goto O
	}
	G = b + 80 + l2<<2
	H = 0
P:
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a3 == 0 {
		goto F
	}
	I = H + 1
	if Y^I != 3 {
		G = G + 4
		H = I
		goto P
	}
	J = l2 + I
O:
	if uint32(l2) < 3 {
		goto f
	}
	f = b + 80 + J<<2
	g = J
Q:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a4 == 0 {
		o = g
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if a5 != 0 {
		goto R
	}
	o = g + 1
	goto b
A:
	a1 = m.G1
	a2 = Fn5882(m, l3, Q, b+64, b+80, l2, q, a1+76464)
	a = m.M
	if a2 < 0 {
		goto c
	}
	goto x
l:
	if l2 != 3 {
		goto C
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	goto f
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	aW = m.G1
	aX = Fn5882(m, l3, Q, b+64, b+80, l2, q, aW+76464)
	a = m.M
	if aX < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto x
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto m
B:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto n
R:
	a6 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if a6 == 0 {
		goto D
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if a7 == 0 {
		goto E
	}
	Z = g + 4
	if Z != 3 {
		f = f + 16
		g = Z
		goto Q
	}
	goto f
a:
	aH = m.G1
	Fn5680(m, aH+76413, 552, aH+3791)
	a = m.M
	n = 0
	goto N
G:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto Y
	}
	bc = m.G22
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, ac, bd)
	a = m.M
	if be == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	ad = Fn5683(m, K)
	a = m.M
	if ad == 0 {
		goto a
	}
	e = ad
	goto o
H:
	bi = m.Env.PyObject_GetAttr(m, e, ae)
	a = m.M
	c = bi
	goto I
s:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
p:
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto y
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	if c == 0 {
		goto a
	}
	goto s
L:
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ao {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ao + 1
Z:
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ap {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ap + 1
aa:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto z
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	l = L
	as = b + 64
	i = N
	at = 3
	goto M
}
func Fn5974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aV, b, P, q, Q, A, R, B, S, C, T, aW, aX, D, U int32
	var E, V, F, W, r, aY, aZ, a0, a1, a2, X, Y, G, H, a3, I int32
	var J, f, g, a4, a5, a6, a7, Z, aa, a8, a9, d, ba, K, bb, j int32
	var ab, ac, bc, bd, be, ad, e, bf, ae, bg, af, bh, bi, c, ag, ah int32
	var ai, bj, bk, h, aj, ak, al, bl, bm, k, am, an, bn, bo, L, N int32
	var ao, ap, aq, ar, l, as, i, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, s, aD, aE, aF, aG, aH, n, t, aI, aJ, u, aK, aL, v, aM int32
	var aN, o, w, bp, bq, br, x, aO, aP, y, aQ, aR, z, aS, aT, aU int32
	var p int32
	var bs, bt int64
	_, _ = a0, br
	O = 0
	aV = m.G0
	b = aV - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	P = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	if l3 == O {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto l
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 76016
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 27538
	aY = m.G15
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, r+124398, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aU = m.G1
	Fn5680(m, aU+75965, 554, aU+3791)
	a = m.M
	p = 0
e:
	m.G0 = b + 96
	return p
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 76016
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27538
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, w+124398, b+32)
	a = m.M
	goto c
D:
	o = g + 2
	goto b
E:
	o = g + 3
	goto b
F:
	o = l2 + H
	goto b
f:
	aa = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ba = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[24])))
	K = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[25])))
	bb = *(*int32)(unsafe.Add(a, uint32(K)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, ba, K, bb)
	a = m.M
	if j == 0 {
		goto G
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		e = j
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ab + 1
	e = j
o:
	bf = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[28])))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if af == 0 {
		goto H
	}
	bh = m.T0[af].(func(*base.Module, int32, int32) int32)(m, e, ae)
	a = m.M
	c = bh
I:
	if c == 0 {
		s = e
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ai + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a9
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	h = m.Env.PyObject_VectorcallMethod(m, bk, b+64, int32(-2147483646), int32(0))
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto r
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if h == 0 {
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = al + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	k = m.Env.PyObject_VectorcallMethod(m, bm, b+64, int32(-2147483646), int32(0))
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if k == 0 {
		s = h
		goto p
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = m.G12
	if bn == bo {
		goto L
	}
	l = c
	as = b + 68
	i = 0
	at = -2147483646
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	au = Fn5667(m, l, as, at)
	a = m.M
	if i == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto v
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	if au == 0 {
		goto a
	}
	n = au
N:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aI {
		goto j
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ
	if aJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aK {
		goto k
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aL
	if aL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		p = n
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aM {
		p = n
		goto e
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aN
	if aN != 0 {
		p = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = n
	goto e
x:
	X = 3
	Y = l2 & X
	if Y == X {
		J = l2
		goto O
	}
	G = b + 80 + l2<<2
	H = 0
P:
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a3 == 0 {
		goto F
	}
	I = H + 1
	if Y^I != 3 {
		G = G + 4
		H = I
		goto P
	}
	J = l2 + I
O:
	if uint32(l2) < 3 {
		goto f
	}
	f = b + 80 + J<<2
	g = J
Q:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a4 == 0 {
		o = g
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if a5 != 0 {
		goto R
	}
	o = g + 1
	goto b
A:
	a1 = m.G1
	a2 = Fn5882(m, l3, Q, b+64, b+80, l2, q, a1+76016)
	a = m.M
	if a2 < 0 {
		goto c
	}
	goto x
l:
	if l2 != 3 {
		goto C
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	goto f
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	aW = m.G1
	aX = Fn5882(m, l3, Q, b+64, b+80, l2, q, aW+76016)
	a = m.M
	if aX < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto x
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto m
B:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto n
R:
	a6 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if a6 == 0 {
		goto D
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if a7 == 0 {
		goto E
	}
	Z = g + 4
	if Z != 3 {
		f = f + 16
		g = Z
		goto Q
	}
	goto f
a:
	aH = m.G1
	Fn5680(m, aH+75965, 555, aH+3791)
	a = m.M
	n = 0
	goto N
G:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto Y
	}
	bc = m.G22
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, ac, bd)
	a = m.M
	if be == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	ad = Fn5683(m, K)
	a = m.M
	if ad == 0 {
		goto a
	}
	e = ad
	goto o
H:
	bi = m.Env.PyObject_GetAttr(m, e, ae)
	a = m.M
	c = bi
	goto I
s:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
p:
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto y
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	if c == 0 {
		goto a
	}
	goto s
L:
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ao {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ao + 1
Z:
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ap {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ap + 1
aa:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto z
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	l = L
	as = b + 64
	i = N
	at = 3
	goto M
}
func Fn5975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aV, b, P, q, Q, A, R, B, S, C, T, aW, aX, D, U int32
	var E, V, F, W, r, aY, aZ, a0, a1, a2, X, Y, G, H, a3, I int32
	var J, f, g, a4, a5, a6, a7, Z, aa, a8, a9, d, ba, K, bb, j int32
	var ab, ac, bc, bd, be, ad, e, bf, ae, bg, af, bh, bi, c, ag, ah int32
	var ai, bj, bk, h, aj, ak, al, bl, bm, k, am, an, bn, bo, L, N int32
	var ao, ap, aq, ar, l, as, i, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, s, aD, aE, aF, aG, aH, n, t, aI, aJ, u, aK, aL, v, aM int32
	var aN, o, w, bp, bq, br, x, aO, aP, y, aQ, aR, z, aS, aT, aU int32
	var p int32
	var bs, bt int64
	_, _ = a0, br
	O = 0
	aV = m.G0
	b = aV - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	P = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	if l3 == O {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto l
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 76204
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 27538
	aY = m.G15
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, r+124398, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aU = m.G1
	Fn5680(m, aU+76153, 557, aU+3791)
	a = m.M
	p = 0
e:
	m.G0 = b + 96
	return p
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 76204
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27538
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, w+124398, b+32)
	a = m.M
	goto c
D:
	o = g + 2
	goto b
E:
	o = g + 3
	goto b
F:
	o = l2 + H
	goto b
f:
	aa = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ba = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[24])))
	K = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[25])))
	bb = *(*int32)(unsafe.Add(a, uint32(K)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, ba, K, bb)
	a = m.M
	if j == 0 {
		goto G
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		e = j
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ab + 1
	e = j
o:
	bf = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[29])))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if af == 0 {
		goto H
	}
	bh = m.T0[af].(func(*base.Module, int32, int32) int32)(m, e, ae)
	a = m.M
	c = bh
I:
	if c == 0 {
		s = e
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ai + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a9
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	h = m.Env.PyObject_VectorcallMethod(m, bk, b+64, int32(-2147483646), int32(0))
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto r
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if h == 0 {
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = al + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	k = m.Env.PyObject_VectorcallMethod(m, bm, b+64, int32(-2147483646), int32(0))
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if k == 0 {
		s = h
		goto p
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = m.G12
	if bn == bo {
		goto L
	}
	l = c
	as = b + 68
	i = 0
	at = -2147483646
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	au = Fn5667(m, l, as, at)
	a = m.M
	if i == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto v
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	if au == 0 {
		goto a
	}
	n = au
N:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aI {
		goto j
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ
	if aJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aK {
		goto k
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aL
	if aL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		p = n
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aM {
		p = n
		goto e
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aN
	if aN != 0 {
		p = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = n
	goto e
x:
	X = 3
	Y = l2 & X
	if Y == X {
		J = l2
		goto O
	}
	G = b + 80 + l2<<2
	H = 0
P:
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a3 == 0 {
		goto F
	}
	I = H + 1
	if Y^I != 3 {
		G = G + 4
		H = I
		goto P
	}
	J = l2 + I
O:
	if uint32(l2) < 3 {
		goto f
	}
	f = b + 80 + J<<2
	g = J
Q:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a4 == 0 {
		o = g
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if a5 != 0 {
		goto R
	}
	o = g + 1
	goto b
A:
	a1 = m.G1
	a2 = Fn5882(m, l3, Q, b+64, b+80, l2, q, a1+76204)
	a = m.M
	if a2 < 0 {
		goto c
	}
	goto x
l:
	if l2 != 3 {
		goto C
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	goto f
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	aW = m.G1
	aX = Fn5882(m, l3, Q, b+64, b+80, l2, q, aW+76204)
	a = m.M
	if aX < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto x
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto m
B:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto n
R:
	a6 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if a6 == 0 {
		goto D
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if a7 == 0 {
		goto E
	}
	Z = g + 4
	if Z != 3 {
		f = f + 16
		g = Z
		goto Q
	}
	goto f
a:
	aH = m.G1
	Fn5680(m, aH+76153, 558, aH+3791)
	a = m.M
	n = 0
	goto N
G:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto Y
	}
	bc = m.G22
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, ac, bd)
	a = m.M
	if be == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	ad = Fn5683(m, K)
	a = m.M
	if ad == 0 {
		goto a
	}
	e = ad
	goto o
H:
	bi = m.Env.PyObject_GetAttr(m, e, ae)
	a = m.M
	c = bi
	goto I
s:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
p:
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto y
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	if c == 0 {
		goto a
	}
	goto s
L:
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ao {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ao + 1
Z:
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ap {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ap + 1
aa:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto z
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	l = L
	as = b + 64
	i = N
	at = 3
	goto M
}
func Fn6131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bh, b, ai, bi, C, aj, U, ak, V, al, bj, bk, W, am, X, an int32
	var D, bl, bm, bn, bo, bp, ao, Y, Z, ap, bq, aq, ar, aa, n, o int32
	var br, bs, bt, bu, as, ab, p, at, bv, bw, au, bx, by, bz, d, av int32
	var bA, bB, aw, ax, ay, az, aA, E, aB, bC, aC, bD, F, ac, G, H int32
	var aD, I, c, s, g, e, bE, bF, aE, bG, ad, aF, ae, aG, aH, af int32
	var ag, aI, aJ, bH, bI, bJ, aK, aL, aM, bK, bL, aN, bM, bN, bO, ah int32
	var J, f, aO, aP, bP, aQ, bQ, aR, bR, bS, h, aS, bT, bU, aT, bV int32
	var bW, bX, i, bY, aU, aV, aW, aX, aY, t, K, L, N, O, aZ, a0 int32
	var u, v, w, x, a1, a2, j, k, l, a3, a4, q, r, a5, y, z int32
	var a6, a7, P, a8, a9, Q, ba, bb, A, R, bZ, b0, b1, S, bc, bd int32
	var T, be, bf, bg, B int32
	var b2 int64
	_, _ = bn, b1
	bh = m.G0
	b = bh - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ai = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bi
	b2 = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b2
	if l3 == 0 {
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto c
	}
	if C == 0 {
		goto p
	}
	aj = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto q
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 19121
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 27538
	bl = m.G15
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, D+124398, b)
	a = m.M
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T == 0 {
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < be {
		goto h
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bf
	if bf != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
h:
	bg = m.G1
	Fn5680(m, bg+19072, 2914, bg+3791)
	a = m.M
	B = 0
e:
	m.G0 = b + 80
	return B
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bc {
		goto d
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bd
	if bd != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 19121
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 27538
	bZ = m.G15
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, R+124398, b+32)
	a = m.M
	goto c
C:
	A = n + 2
	goto a
D:
	A = n + 3
	goto a
f:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	at = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bv = m.G16
	bw = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[32])))
	if at == bv {
		goto E
	}
	bx = m.G35
	if at != bx {
		goto F
	}
E:
	by = Fn5666(m, p, au)
	a = m.M
	d = by
G:
	if d != 0 {
		goto H
	}
	q = 0
	r = 2916
b:
	a5 = m.G1
	Fn5680(m, a5+19072, r, a5+3791)
	a = m.M
	y = q
	z = 0
I:
	if y == 0 {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a6 {
		goto i
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a7
	if a7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a8 {
		goto j
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = a9
	if a9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
j:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q == 0 {
		B = z
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ba {
		B = z
		goto e
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bb
	if bb != 0 {
		B = z
		goto e
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	B = z
	goto e
r:
	ao = (2 - l2) & 3
	if ao == 0 {
		aa = l2
		goto J
	}
	Y = l2
	Z = b + 72 + l2<<2
	ap = ao
K:
	bq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bq == 0 {
		A = Y
		goto a
	}
	aq = Y + 1
	ar = ap + -1
	if ar != 0 {
		Y = aq
		Z = Z + 4
		ap = ar
		goto K
	}
	aa = aq
J:
	if uint32(l2+1) < 3 {
		goto f
	}
	n = aa
	o = b + 72 + aa<<2
L:
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	if br == 0 {
		A = n
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bs != 0 {
		goto M
	}
	A = n + 1
	goto a
z:
	bo = m.G1
	bp = Fn5882(m, l3, aj, b+56, b+72, l2, C, bo+19121)
	a = m.M
	if bp < 0 {
		goto c
	}
	goto r
p:
	if l2 != 2 {
		goto B
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < am {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = am + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < an {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = an + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	goto f
q:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < al {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = al + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	bj = m.G1
	bk = Fn5882(m, l3, aj, b+56, b+72, l2, C, bj+19121)
	a = m.M
	if bk < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
A:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ak {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ak + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	goto q
M:
	bt = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bt == 0 {
		goto C
	}
	bu = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bu == 0 {
		goto D
	}
	as = n + 4
	if as != 2 {
		n = as
		o = o + 16
		goto L
	}
	goto f
F:
	bz = m.Env.PyObject_GetItem(m, p, au)
	a = m.M
	d = bz
	goto G
H:
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = m.G14
	if av == bA {
		goto R
	}
	bB = m.G13
	if av != bB {
		goto S
	}
R:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if aw <= 1073741823 {
		goto T
	}
	I = 0
	c = d
	s = 0
k:
	g = I
	e = 0
l:
	if s != 0 {
		goto U
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bF = m.G14
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bE != bF {
		goto V
	}
	if aE <= g {
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(bG+g<<2)))
	aF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aF < 1073741824 {
		aH = aF
		af = ad
		goto s
	}
	ag = ad
t:
	J = g + 1
	f = ag
W:
	if e == 0 {
		goto m
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aO {
		goto m
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	bP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[33])))
	bQ = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if aR == 0 {
		goto X
	}
	bR = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, ab, aQ)
	a = m.M
	h = bR
Y:
	if h != 0 {
		goto Z
	}
	u = 0
	v = f
	w = c
	x = 2917
u:
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a1 {
		j = u
		k = v
		l = x
		goto n
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a2
	if a2 != 0 {
		j = u
		k = v
		l = x
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	j = u
	k = v
	l = x
n:
	if j == 0 {
		q = k
		r = l
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		q = k
		r = l
		goto b
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	if a4 != 0 {
		q = k
		r = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	q = k
	r = l
	goto b
o:
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aZ {
		goto v
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a0
	if a0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	if N == 0 {
		j = K
		k = L
		l = O
		goto n
	}
	u = K
	v = L
	w = N
	x = O
	goto u
w:
	if 1073741823 < ac {
		I = F
		c = G
		s = H
		goto k
	}
	aD = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		I = F
		c = G
		s = H
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	I = F
	c = G
	s = H
	goto k
S:
	az = 2916
	aA = 0
	E = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if E != 0 {
		goto aa
	}
	aB = 0
	t = d
	K = aA
	L = aB
	N = aB
	O = az
	goto o
T:
	ax = aw + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	ay = 0
	F = ay
	ac = ax
	G = d
	H = ay
	goto w
aa:
	bC = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bC)+112))
	if aC == 0 {
		t = d
		K = aA
		L = 0
		N = E
		O = az
		goto o
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	F = -1
	ac = bD
	G = E
	H = aC
	goto w
ab:
	t = h
	K = aY
	L = f
	N = c
	O = 2917
	goto o
g:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto x
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	aM = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bK = m.G16
	bL = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[34])))
	if aM == bK {
		goto ac
	}
	bM = m.G35
	if aM != bM {
		goto ad
	}
ac:
	bN = Fn5666(m, p, aN)
	a = m.M
	ah = bN
ae:
	if ah == 0 {
		goto af
	}
	y = e
	z = ah
	goto I
U:
	aI = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aI != 0 {
		J = g
		f = aI
		goto W
	}
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto g
	}
	bH = m.G25
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = Fn5704(m, aJ, bI)
	a = m.M
	if bJ != 0 {
		goto ag
	}
	u = 0
	v = e
	w = c
	x = 2916
	goto u
s:
	*(*int32)(unsafe.Add(a, uint32(af))) = aH + 1
	ag = af
	goto t
V:
	if aE <= g {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+16+g<<2)))
	aG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aG {
		ag = ae
		goto t
	}
	aH = aG
	af = ae
	goto s
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
ad:
	bO = m.Env.PyObject_GetItem(m, p, aN)
	a = m.M
	ah = bO
	goto ae
af:
	q = e
	r = 2918
	goto b
X:
	bS = m.Env.PyObject_GetAttr(m, ab, aQ)
	a = m.M
	h = bS
	goto Y
Z:
	aS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bT = m.G16
	bU = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[35])))
	if aS == bT {
		goto ah
	}
	bV = m.G35
	if aS != bV {
		goto ai
	}
ah:
	bW = Fn5666(m, f, aT)
	a = m.M
	i = bW
aj:
	if i != 0 {
		goto ak
	}
	aY = 0
al:
	goto ab
ai:
	bX = m.Env.PyObject_GetItem(m, f, aT)
	a = m.M
	i = bX
	goto aj
ak:
	bY = m.Env.PyObject_SetItem(m, h, i, f)
	a = m.M
	if bY < 0 {
		aY = i
		goto al
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto y
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		g = J
		e = f
		goto l
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		g = J
		e = f
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = J
	e = f
	goto l
}
func Fn6318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aN, b, aO, z, A, O, aP, aQ, n, u, aR, aS, aT, v, P int32
	var e, aU, B, Q, aV, aW, d, C, R, aX, c, aY, f, aZ, a0, a1 int32
	var a2, w, a3, a4, a5, S, T, a6, D, U, V, a7, g, a8, a9, ba int32
	var bb, bc, E, W, X, bd, h, be, bf, bg, bh, bi, F, Y, Z, bj int32
	var i, bk, bl, bm, bn, bo, G, aa, ab, bp, j, bq, br, bs, bt, bu int32
	var H, ac, ad, k, bv, bw, bx, by, bz, I, ae, af, ag, ah, ai, aj int32
	var ak, bA, J, bB, r, al, am, bC, bD, bE, an, ao, ap, aq, ar, as int32
	var at, au, x, av, aw, l, bF, bG, K, L, ax, ay, az, aA, q, s int32
	var aB, aC, aD, aE, aF, aG, aH, aI, o, aJ, p, y, aK, aL, aM, t int32
	var bH int64
	_, _ = aT, a5
	N = 0
	aN = m.G0
	b = aN - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	aO = m.G1
	bH = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bH
	if l3 == N {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto c
	}
	if z == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 58935
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 124857
	a3 = m.G15
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, w+124398, b)
	a = m.M
c:
	aM = m.G1
	Fn6224(m, aM+58890, 99, aM+3705)
	a = m.M
	t = 0
e:
	m.G0 = b + 64
	return t
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if y == 0 {
		t = p
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		t = p
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		t = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	t = p
	goto e
b:
	aJ = m.G1
	Fn6224(m, aJ+58890, o, aJ+3705)
	a = m.M
	p = 0
	goto f
h:
	bF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bG = m.G12
	if bF == bG {
		goto I
	}
	q = 0
	s = l
	aB = b + 60
	aC = -2147483647
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	aD = 0
	aE = Fn6217(m, s, aB, aC, aD)
	a = m.M
	if q == aD {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aF {
		goto i
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aG
	if aG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto n
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if aE != 0 {
		p = aE
		goto f
	}
	o = 101
	goto b
a:
	if d == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto j
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	x = 100
	if c == 0 {
		o = x
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		o = x
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		o = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = x
	goto b
o:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto p
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if D < 0 {
		goto a
	}
	if D == 0 {
		goto d
	}
	a7 = m.G27
	g = m.Env.PyObject_RichCompare(m, c, a7, int32(3))
	a = m.M
	if g == 0 {
		goto a
	}
	a8 = m.G18
	if g == a8 {
		goto q
	}
	a9 = m.G17
	if g == a9 {
		goto q
	}
	ba = m.G5
	if g != ba {
		goto K
	}
q:
	bb = m.G18
	E = base.B2i32(g == bb)
L:
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		goto r
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if E < 0 {
		goto a
	}
	if E == 0 {
		goto d
	}
	bd = m.G10
	h = m.Env.PyObject_RichCompare(m, c, bd, int32(3))
	a = m.M
	if h == 0 {
		goto a
	}
	be = m.G18
	if h == be {
		goto s
	}
	bf = m.G17
	if h == bf {
		goto s
	}
	bg = m.G5
	if h != bg {
		goto M
	}
s:
	bh = m.G18
	F = base.B2i32(h == bh)
N:
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto t
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	if F < 0 {
		goto a
	}
	if F == 0 {
		goto d
	}
	bj = m.G31
	i = m.Env.PyObject_RichCompare(m, c, bj, int32(3))
	a = m.M
	if i == 0 {
		goto a
	}
	bk = m.G18
	if i == bk {
		goto u
	}
	bl = m.G17
	if i == bl {
		goto u
	}
	bm = m.G5
	if i != bm {
		goto O
	}
u:
	bn = m.G18
	G = base.B2i32(i == bn)
P:
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto v
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	if G < 0 {
		goto a
	}
	if G == 0 {
		goto d
	}
	bp = m.G47
	j = m.Env.PyObject_RichCompare(m, c, bp, int32(3))
	a = m.M
	if j == 0 {
		goto a
	}
	bq = m.G18
	if j == bq {
		goto w
	}
	br = m.G17
	if j == br {
		goto w
	}
	bs = m.G5
	if j != bs {
		goto Q
	}
w:
	bt = m.G18
	H = base.B2i32(j == bt)
R:
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ac {
		goto x
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ad
	if ad != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	if H < 0 {
		goto a
	}
	if H == 0 {
		goto d
	}
	k = m.Env.PyObject_RichCompare(m, c, d, int32(3))
	a = m.M
	if k == 0 {
		goto a
	}
	bv = m.G18
	if k == bv {
		goto y
	}
	bw = m.G17
	if k == bw {
		goto y
	}
	bx = m.G5
	if k != bx {
		goto S
	}
y:
	by = m.G18
	I = base.B2i32(k == by)
T:
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ae {
		goto z
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = af
	if af != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	if I < 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto A
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto B
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if I == 0 {
		goto g
	}
	ak = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[37])))
	J = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[38])))
	bB = *(*int32)(unsafe.Add(a, uint32(J)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bA, J, bB)
	a = m.M
	if r == 0 {
		goto U
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		l = r
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
	l = r
	goto h
V:
	a6 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	D = a6
	goto o
W:
	if n == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
k:
	aU = m.G5
	B = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		d = B
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
	aV = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	d = aW
X:
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		c = C
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = aX
Y:
	aY = m.G26
	f = m.Env.PyObject_RichCompare(m, c, aY, int32(3))
	a = m.M
	if f == 0 {
		goto a
	}
	aZ = m.G18
	if f == aZ {
		goto C
	}
	a0 = m.G17
	if f == a0 {
		goto C
	}
	a1 = m.G5
	if f != a1 {
		goto V
	}
C:
	a2 = m.G18
	D = base.B2i32(f == a2)
	goto o
l:
	if l2 != 1 {
		goto H
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < P {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = P + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	e = v
	goto k
m:
	aP = m.G1
	aQ = Fn6319(m, l3, l1+l2<<2, b+56, b+52, l2, z, aP+58935)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aQ < 0 {
		goto W
	}
	if l2 != 0 {
		e = n
		goto k
	}
	if n != 0 {
		e = n
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 58935
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 124857
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, u+124398, b+32)
	a = m.M
	goto c
G:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	goto m
g:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		p = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = as + 1
	p = e
	goto f
d:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto D
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto g
K:
	bc = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	E = bc
	goto L
M:
	bi = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	F = bi
	goto N
O:
	bo = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	G = bo
	goto P
Q:
	bu = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	H = bu
	goto R
S:
	bz = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	I = bz
	goto T
U:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto E
	}
	bC = m.G22
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_GivenExceptionMatches(m, am, bD)
	a = m.M
	if bE != 0 {
		goto ab
	}
	o = 101
	goto b
E:
	an = Fn6227(m, J)
	a = m.M
	if an != 0 {
		l = an
		goto h
	}
	o = 101
	goto b
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
I:
	K = *(*int32)(unsafe.Add(a, uint32(l)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ax {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ax + 1
ac:
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ay {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ay + 1
ad:
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		goto F
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	if aA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	q = L
	s = K
	aB = b + 56
	aC = 2
	goto J
}
func Fn7131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, b, O, aP, t, P, D, Q, E, R, aQ, aR, F, S, G, T int32
	var u, aS, aT, aU, aV, aW, U, H, I, V, aX, W, X, J, j, k int32
	var aY, aZ, a0, a1, Y, a2, K, Z, g, a3, aa, ab, ac, a4, a5, ad int32
	var a6, a7, a8, c, a9, ae, ba, af, bb, bc, d, ag, ah, bd, be, ai int32
	var l, aj, L, ak, al, am, bf, N, bg, an, bh, bi, bj, bk, bl, bm int32
	var bn, bo, bp, bq, br, v, bs, e, ao, bt, bu, bv, ap, p, w, aq int32
	var bw, bx, q, ar, as, by, x, at, bz, au, bA, bB, h, i, av, aw int32
	var ax, ay, bC, n, o, az, aA, aB, aC, aD, aE, f, y, aF, aG, z int32
	var aH, aI, r, A, bD, bE, bF, B, aJ, aK, C, aL, aM, aN, s int32
	var bG int64
	_, _ = aU, bF
	aO = m.G0
	b = aO - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	O = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	bG = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bG
	if l3 == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
	}
	if t == 0 {
		goto k
	}
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto l
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 82053
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27538
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, u+124398, b)
	a = m.M
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if C == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	aN = m.G1
	Fn7079(m, aN+81762, 40, aN+3565)
	a = m.M
	s = 0
f:
	m.G0 = b + 96
	return s
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if B == 0 {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aJ {
		goto e
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aK
	if aK != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 82053
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 27538
	bD = m.G15
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, A+124398, b+32)
	a = m.M
	goto d
y:
	r = j + 2
	goto c
z:
	r = j + 3
	goto c
g:
	a2 = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Z = 0
	g = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[41])))
	aa = m.Env.PySequence_Contains(m, g, a3)
	a = m.M
	if Z <= aa {
		goto A
	}
	aD = 54
B:
	aE = m.G1
	Fn7079(m, aE+81762, aD, aE+3565)
	a = m.M
	f = Z
a:
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if y == 0 {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aF {
		goto i
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aG
	if aG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if z == 0 {
		s = f
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aH {
		s = f
		goto f
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aI
	if aI != 0 {
		s = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	s = f
	goto f
m:
	U = (2 - l2) & 3
	if U == 0 {
		J = l2
		goto C
	}
	H = l2
	I = b + 64 + l2<<2
	V = U
D:
	aX = *(*int32)(unsafe.Add(a, uint32(I)))
	if aX == 0 {
		r = H
		goto c
	}
	W = H + 1
	X = V + -1
	if X != 0 {
		H = W
		I = I + 4
		V = X
		goto D
	}
	J = W
C:
	if uint32(l2+1) < 3 {
		goto g
	}
	j = J
	k = b + 64 + J<<2
E:
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if aY == 0 {
		r = j
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if aZ != 0 {
		goto F
	}
	r = j + 1
	goto c
v:
	aV = m.G1
	aW = Fn7124(m, l3, P, b+80, b+64, l2, t, aV+82053)
	a = m.M
	if aW < 0 {
		goto d
	}
	goto m
k:
	if l2 != 2 {
		goto x
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	goto g
l:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	aQ = m.G1
	aR = Fn7124(m, l3, P, b+80, b+64, l2, t, aQ+82053)
	a = m.M
	if aR < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto m
w:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	goto l
F:
	a0 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if a0 == 0 {
		goto y
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if a1 == 0 {
		goto z
	}
	Y = j + 4
	if Y != 2 {
		j = Y
		k = k + 16
		goto E
	}
	goto g
A:
	if aa != 0 {
		goto K
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if ab <= 1073741823 {
		goto L
	}
	f = g
	goto a
K:
	ac = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a4 = m.G16
	a5 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[41])))
	if ac == a4 {
		goto M
	}
	a6 = m.G35
	if ac != a6 {
		goto N
	}
M:
	a7 = Fn7132(m, g, ad)
	a = m.M
	c = a7
O:
	if c != 0 {
		goto P
	}
	aD = 56
	goto B
L:
	*(*int32)(unsafe.Add(a, uint32(g))) = ab + 1
	f = g
	goto a
N:
	a8 = m.Env.PyObject_GetItem(m, g, ad)
	a = m.M
	c = a8
	goto O
P:
	a9 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[42])))
	ba = *(*int32)(unsafe.Add(a, uint32(K)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if af == 0 {
		goto Q
	}
	bb = m.T0[af].(func(*base.Module, int32, int32) int32)(m, K, ae)
	a = m.M
	d = bb
R:
	ag = 57
	if d != 0 {
		goto S
	}
	h = 0
	i = ag
b:
	av = m.G1
	Fn7079(m, av+81762, i, av+3565)
	a = m.M
	n = 0
	o = h
n:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto o
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if o == 0 {
		f = n
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aB {
		f = n
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aC
	if aC != 0 {
		f = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	f = n
	goto a
Q:
	bc = m.Env.PyObject_GetAttr(m, K, ae)
	a = m.M
	d = bc
	goto R
p:
	n = l
	o = l
	goto n
T:
	if 1073741823 < w {
		goto q
	}
	ax = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	ay = m.G1
	Fn7079(m, ay+81762, 60, ay+3565)
	a = m.M
	bC = m.G5
	n = 0
	o = bC
	goto n
U:
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aw + 1
	goto p
S:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ah + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	ai = 0
	l = m.Env.PyObject_VectorcallMethod(m, be, b+80, int32(-2147483646), ai)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto j
	}
	L = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		al = L
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto j
	}
	al = ak
W:
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if l == 0 {
		h = ai
		i = ag
		goto b
	}
	bf = m.G5
	if l != bf {
		goto U
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = m.G27
	if N != bg {
		goto X
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		e = c
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = an + 1
	e = c
r:
	ao = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	bv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+16))
	p = Fn7133(m, b+80, bv+100, ap<<25>>31+int32(uint32(ap)>>2)&7)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if p == 0 {
		goto T
	}
	if 1073741823 < w {
		goto s
	}
	aq = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	bw = m.G66
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	q = Fn7078(m, bx, b+76, -2147483647)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	by = m.G5
	x = 59
	if q == 0 {
		h = by
		i = x
		goto b
	}
	Fn7134(m, q)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	bz = m.G5
	if 1073741823 < at {
		h = bz
		i = x
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	bA = m.G5
	if au != 0 {
		h = bA
		i = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	bB = m.G5
	h = bB
	i = x
	goto b
X:
	bh = m.G26
	if N != bh {
		goto Y
	}
	bi = m.G26
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+44))
	bk = m.T0[bj].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	v = bk
u:
	bs = m.G5
	if v == 0 {
		h = bs
		i = 60
		goto b
	}
	e = v
	goto r
Y:
	bl = m.G10
	if N == bl {
		bm = m.G10
		bn = *(*int32)(unsafe.Add(a, uint32(bm)+44))
		bo = m.T0[bn].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		v = bo
		goto u
	}
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[46])))
	br = m.Env.PyObject_Format(m, c, bq)
	a = m.M
	v = br
	goto u
}
func Fn8170(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a7, b, H, a8, a9, ba, T, bb, p, U, bc, bd, c, u, V, W int32
	var X, be, bf, v, w, Y, Z, I, J, aa, ab, z, h, A, i, ac int32
	var f, ad, ae, af, ag, bg, bh, bi, bj, ah, ai, aj, ak, B, bk, bl int32
	var e, bm, al, bn, am, bo, bp, d, K, L, an, N, bq, ao, ap, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, C, bC, O, D, aq, g int32
	var ar, bD, bE, bF, as, q, at, au, bG, bH, P, Q, av, aw, ax, ay int32
	var az, E, r, aA, aB, bI, j, aC, x, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, R, aM, bJ, bK, bL, bM, aN, bN, aO, bO, bP, aP, aQ, k int32
	var l, n, s, F, aR, aS, aT, aU, aV, aW, aX, aY, aZ, o, a0, G int32
	var a1, a2, a3, a4, S, t, a5, a6, y int32
	_ = bL
	a7 = m.G0
	b = a7 - 32
	m.G0 = b
	H = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a9 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[48])))
	T = 1
	bb = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[49])))
	p = Fn8097(m, ba, b+20, T, bb, T)
	a = m.M
	if p != 0 {
		goto z
	}
	U = m.G1
	Fn8109(m, U+42037, 1282, U+3259)
	a = m.M
	y = 0
b:
	m.G0 = b + 32
	return y
z:
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[47])))
	c = Fn8098(m, p, bd)
	a = m.M
	if c != 0 {
		goto A
	}
	G = p
	a1 = 1282
B:
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a2 {
		goto l
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a3
	if a3 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	a4 = m.G1
	Fn8109(m, a4+42037, a1, a4+3259)
	a = m.M
	S = 0
	if c == S {
		y = S
		goto b
	}
	t = S
c:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		y = t
		goto b
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		y = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	y = t
	goto b
A:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
	if u == 1073741823 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
C:
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = m.G12
	if be == bf {
		goto D
	}
	z = b + 24
	h = 0
	A = -2147483647
	i = c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	ac = 0
	f = Fn8107(m, i, z, A, ac)
	a = m.M
	if h == ac {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto n
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if f != 0 {
		goto E
	}
	o = 1284
a:
	a0 = m.G1
	Fn8109(m, a0+42037, o, a0+3259)
	a = m.M
o:
	t = 0
	goto c
D:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Y {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Y + 1
F:
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Z {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Z + 1
G:
	I = 2
	J = b + 20
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		z = J
		h = w
		A = I
		i = v
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		z = J
		h = w
		A = I
		i = v
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = J
	h = w
	A = I
	i = v
	goto e
E:
	bg = m.G18
	if f == bg {
		goto p
	}
	bh = m.G17
	if f == bh {
		goto p
	}
	bi = m.G5
	if f != bi {
		goto H
	}
p:
	bj = m.G18
	ai = base.B2i32(f == bj)
I:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if ai == 0 {
		goto J
	}
	B = 1285
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[51])))
	e = Fn8099(m, bl)
	a = m.M
	if e == 0 {
		o = B
		goto a
	}
	bm = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[52])))
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if am == 0 {
		goto K
	}
	bo = m.T0[am].(func(*base.Module, int32, int32) int32)(m, l1, al)
	a = m.M
	d = bo
L:
	K = 0
	L = 1286
	if d != 0 {
		goto M
	}
	an = 0
	k = an
	l = an
	n = K
	s = e
	F = L
g:
	aR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aR {
		goto r
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aS
	if aS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	if n == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	if k == 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto i
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if l == 0 {
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto j
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	aZ = m.G1
	Fn8109(m, aZ+42037, F, aZ+3259)
	a = m.M
	goto o
H:
	ah = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= ah {
		ai = ah
		goto I
	}
	G = f
	a1 = 1284
	goto B
N:
	k = q
	l = 0
	n = E
	s = r
	F = 1285
	goto g
J:
	R = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	if R != 0 {
		goto O
	}
	aM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aM + 56231
	bJ = m.G11
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, aM+62460, b)
	a = m.M
	o = 1289
	goto a
K:
	bp = m.Env.PyObject_GetAttr(m, l1, al)
	a = m.M
	d = bp
	goto L
M:
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bq = m.G27
	if N != bq {
		goto P
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if ao <= 1073741823 {
		goto Q
	}
	g = d
k:
	ar = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	bF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	as = *(*int32)(unsafe.Add(a, uint32(g)+16))
	q = Fn8171(m, b+20, bF+54, as<<25>>31+int32(uint32(as)>>2)&7)
	a = m.M
	if q != 0 {
		goto R
	}
	k = 0
	l = g
	n = K
	s = e
	F = L
	goto g
s:
	if 1073741823 < O {
		g = D
		goto k
	}
	aq = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		g = D
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = D
	goto k
P:
	br = m.G26
	if N != br {
		goto S
	}
	bs = m.G26
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+44))
	bu = m.T0[bt].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	C = bu
t:
	if C != 0 {
		goto T
	}
	k = d
	l = 0
	n = K
	s = e
	F = L
	goto g
Q:
	ap = ao + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	O = ap
	D = d
	goto s
S:
	bv = m.G10
	if N == bv {
		bw = m.G10
		bx = *(*int32)(unsafe.Add(a, uint32(bw)+44))
		by = m.T0[bx].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		C = by
		goto t
	}
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[55])))
	bB = m.Env.PyObject_Format(m, d, bA)
	a = m.M
	C = bB
	goto t
T:
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	O = bC
	D = C
	goto s
R:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bH = m.G12
	if bG == bH {
		goto U
	}
	az = b + 12
	E = 0
	r = e
	aA = -2147483647
V:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	aB = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bI
	j = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[57])))
	if j == 0 {
		goto N
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aC + 1
W:
	x = m.Env.PyObject_Vectorcall(m, r, az, aA, j)
	a = m.M
	Fn8090(m, E)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		goto x
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aI
	if aI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	if x != 0 {
		goto X
	}
	aJ = m.G1
	Fn8109(m, aJ+42037, 1285, aJ+3259)
	a = m.M
	goto o
U:
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	av = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < av {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = av + 1
Y:
	aw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aw {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aw + 1
Z:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto y
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	az = b + 8
	E = Q
	r = P
	aA = 2
	goto V
X:
	Fn8169(m, x)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aK {
		o = B
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aL
	if aL != 0 {
		o = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	o = B
	goto a
O:
	bM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[50])))
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(bN)+76))
	if aO == 0 {
		goto aa
	}
	bO = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, l1, aN, R)
	a = m.M
	aP = bO
ab:
	if 0 <= aP {
		goto ac
	}
	o = 1289
	goto a
aa:
	bP = m.Env.PyObject_SetAttr(m, l1, aN, R)
	a = m.M
	aP = bP
	goto ab
ac:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aQ {
		t = l1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aQ + 1
	t = l1
	goto c
}
func Fn8339(m *base.Module, l0 int32) {
	a := m.M
	var ba, bb, bc, bd, be, bf, bg, b, O, P, c, Q, R, d, S, T int32
	var e, U, V, f, W, X, g, Y, Z, h, aa, ab, i, ac, ad, j int32
	var ae, af, k, ag, ah, l, ai, aj, n, ak, al, o, am, an, p, ao int32
	var ap, q, aq, ar, r, as, at, s, au, av, t, aw, ax, u, ay, az int32
	var v, aA, aB, w, aC, aD, x, aE, aF, y, aG, aH, z, aI, aJ, A int32
	var aK, aL, B, aM, aN, C, aO, aP, D, aQ, aR, E, aS, aT, F, aU int32
	var aV, G, aW, aX, H, aY, aZ, I, a0, a1, J, a2, a3, K, a4, a5 int32
	var L, a6, a7, N, a8, a9, bh, bi int32
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+196))
	if bb == 0 {
		goto a
	}
	bc = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if bc != 0 {
		goto a
	}
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+24))
	if bf != bd+4464 {
		goto a
	}
	bg = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if bg != 0 {
		goto M
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto i
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ae {
		goto j
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	if af != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		goto k
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ah
	if ah != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		goto l
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aj
	if aj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		goto m
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	if al != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		goto n
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if p == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ao {
		goto o
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ap
	if ap != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		goto p
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	if ar != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if r == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto q
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if t == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if u == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if v == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if w == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		goto v
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if x == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto w
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if y == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		goto x
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	if aH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if z == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aI {
		goto y
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ
	if aJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if A == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		goto z
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if B == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 0
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		goto A
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aN
	if aN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if C == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aO {
		goto B
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aP
	if aP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if D == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aQ {
		goto C
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aR
	if aR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if E == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aS {
		goto D
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aT
	if aT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if F == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aU {
		goto E
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aV
	if aV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if G == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 0
	aW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aW {
		goto F
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aX
	if aX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if H == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aY {
		goto G
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aZ
	if aZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if I == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a0 {
		goto H
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a1
	if a1 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
H:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if J == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a2 {
		goto I
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a3
	if a3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
I:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if K == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a4 {
		goto J
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a5
	if a5 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
J:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if L == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a6 {
		goto K
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a7
	if a7 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
K:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if N == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a8 {
		goto L
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = a9
	if a9 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
L:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+160))
	m.T0[bi].(func(*base.Module, int32))(m, l0)
	a = m.M
M:
	return
}
func Fn8968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a0, b, R, a1, w, S, E, T, F, U, a2, a3, G, V, H, W int32
	var x, a4, a5, a6, a7, a8, X, I, J, Y, a9, Z, aa, K, k, l int32
	var ba, bb, bc, bd, ab, ac, be, n, bf, L, bg, p, ad, ae, bh, bi int32
	var bj, af, f, bk, ag, bl, ah, bm, bn, c, ai, aj, ak, bo, N, bp int32
	var q, al, am, bq, br, bs, an, d, bt, bu, O, P, ao, ap, aq, ar int32
	var g, e, as, at, Q, bv, bw, i, au, y, av, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, aF, bx, by, aG, aH, aI, aJ, aK, o, j, aL, aM int32
	var aN, r, s, aO, aP, h, aQ, t, z, aR, aS, A, aT, aU, u, B int32
	var bz, bA, bB, C, aV, aW, D, aX, aY, aZ, v int32
	var bC int64
	_, _ = a6, bB
	a0 = m.G0
	b = a0 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	R = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	bC = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bC
	if l3 == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto c
	}
	if w == 0 {
		goto k
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto l
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 81067
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27538
	a4 = m.G15
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, x+124398, b)
	a = m.M
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	aZ = m.G1
	Fn8736(m, aZ+81027, 1070, aZ+3760)
	a = m.M
	v = 0
e:
	m.G0 = b + 80
	return v
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aV {
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aW
	if aW != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 81067
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 27538
	bz = m.G15
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, B+124398, b+32)
	a = m.M
	goto c
D:
	u = k + 2
	goto b
E:
	u = k + 3
	goto b
f:
	ac = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(b)+60))
	n = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bf = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[60])))
	L = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[61])))
	bg = *(*int32)(unsafe.Add(a, uint32(L)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bf, L, bg)
	a = m.M
	if p == 0 {
		goto F
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		f = p
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ad + 1
	f = p
m:
	bk = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[62])))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if ah == 0 {
		goto G
	}
	bm = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, f, ag)
	a = m.M
	c = bm
H:
	if c != 0 {
		goto I
	}
	o = 0
	j = f
g:
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aL {
		goto n
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aM
	if aM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	aN = 1074
	if o == 0 {
		h = aN
		goto a
	}
	r = o
	s = aN
o:
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aO {
		h = s
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aP
	if aP != 0 {
		h = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	h = s
a:
	aQ = m.G1
	Fn8736(m, aQ+81027, h, aQ+3760)
	a = m.M
	t = 0
J:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if z == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		v = t
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		v = t
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		v = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	v = t
	goto e
p:
	X = (2 - l2) & 3
	if X == 0 {
		K = l2
		goto K
	}
	I = l2
	J = b + 56 + l2<<2
	Y = X
L:
	a9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a9 == 0 {
		u = I
		goto b
	}
	Z = I + 1
	aa = Y + -1
	if aa != 0 {
		I = Z
		J = J + 4
		Y = aa
		goto L
	}
	K = Z
K:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = K
	l = b + 56 + K<<2
M:
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	if ba == 0 {
		u = k
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bb != 0 {
		goto N
	}
	u = k + 1
	goto b
A:
	a7 = m.G1
	a8 = Fn8873(m, l3, S, b+64, b+56, l2, w, a7+81067)
	a = m.M
	if a8 < 0 {
		goto c
	}
	goto p
k:
	if l2 != 2 {
		goto C
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto f
l:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	a2 = m.G1
	a3 = Fn8873(m, l3, S, b+64, b+56, l2, w, a2+81067)
	a = m.M
	if a3 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
B:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto l
N:
	bc = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bc == 0 {
		goto D
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bd == 0 {
		goto E
	}
	ab = k + 4
	if ab != 2 {
		k = ab
		l = l + 16
		goto M
	}
	goto f
F:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto q
	}
	bh = m.G22
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_GivenExceptionMatches(m, ae, bi)
	a = m.M
	if bj != 0 {
		goto S
	}
	h = 1074
	goto a
q:
	af = Fn8739(m, L)
	a = m.M
	if af != 0 {
		f = af
		goto m
	}
	h = 1074
	goto a
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
G:
	bn = m.Env.PyObject_GetAttr(m, f, ag)
	a = m.M
	c = bn
	goto H
I:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	ak = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[60])))
	N = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[63])))
	bp = *(*int32)(unsafe.Add(a, uint32(N)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bo, N, bp)
	a = m.M
	if q == 0 {
		goto T
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		d = q
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = al + 1
	d = q
s:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = m.G12
	if bt == bu {
		goto U
	}
	g = c
	e = 0
	as = b + 64 | 4
	at = -2147483646
V:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	Q = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bw
	i = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[66])))
	if i == 0 {
		goto W
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = au + 1
X:
	y = m.Env.PyObject_Vectorcall(m, g, as, at, i)
	a = m.M
	if e == 0 {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto j
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	if y != 0 {
		goto Y
	}
	h = 1074
	goto a
T:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto w
	}
	bq = m.G22
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, am, br)
	a = m.M
	if bs != 0 {
		goto Z
	}
	r = c
	s = 1076
	goto o
w:
	an = Fn8739(m, N)
	a = m.M
	if an != 0 {
		d = an
		goto s
	}
	r = c
	s = 1076
	goto o
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
U:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
aa:
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ap {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ap + 1
ab:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto x
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	g = O
	e = P
	as = b + 64
	at = 3
	goto V
W:
	if e == 0 {
		o = g
		j = d
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		o = g
		j = d
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		o = g
		j = d
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = g
	j = d
	goto g
Y:
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		goto y
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	if aE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aF {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aF + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = be
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	aG = m.Env.PyObject_VectorcallMethod(m, by, b+64, int32(-2147483646), int32(0))
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aH {
		goto z
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aI
	if aI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	if aG != 0 {
		t = aG
		goto J
	}
	h = 1079
	goto a
}
func Fn8969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a0, b, R, a1, w, S, E, T, F, U, a2, a3, G, V, H, W int32
	var x, a4, a5, a6, a7, a8, X, I, J, Y, a9, Z, aa, K, k, l int32
	var ba, bb, bc, bd, ab, ac, be, n, bf, L, bg, p, ad, ae, bh, bi int32
	var bj, af, f, bk, ag, bl, ah, bm, bn, c, ai, aj, ak, bo, N, bp int32
	var q, al, am, bq, br, bs, an, d, bt, bu, O, P, ao, ap, aq, ar int32
	var g, e, as, at, Q, bv, bw, i, au, y, av, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, aF, bx, by, aG, aH, aI, aJ, aK, o, j, aL, aM int32
	var aN, r, s, aO, aP, h, aQ, t, z, aR, aS, A, aT, aU, u, B int32
	var bz, bA, bB, C, aV, aW, D, aX, aY, aZ, v int32
	var bC int64
	_, _ = a6, bB
	a0 = m.G0
	b = a0 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	R = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	bC = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bC
	if l3 == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto c
	}
	if w == 0 {
		goto k
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto l
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 83760
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27538
	a4 = m.G15
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, x+124398, b)
	a = m.M
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	aZ = m.G1
	Fn8736(m, aZ+83720, 1081, aZ+3760)
	a = m.M
	v = 0
e:
	m.G0 = b + 80
	return v
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aV {
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aW
	if aW != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 83760
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 27538
	bz = m.G15
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, B+124398, b+32)
	a = m.M
	goto c
D:
	u = k + 2
	goto b
E:
	u = k + 3
	goto b
f:
	ac = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(b)+60))
	n = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bf = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[60])))
	L = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[61])))
	bg = *(*int32)(unsafe.Add(a, uint32(L)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bf, L, bg)
	a = m.M
	if p == 0 {
		goto F
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		f = p
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ad + 1
	f = p
m:
	bk = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[62])))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if ah == 0 {
		goto G
	}
	bm = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, f, ag)
	a = m.M
	c = bm
H:
	if c != 0 {
		goto I
	}
	o = 0
	j = f
g:
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aL {
		goto n
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aM
	if aM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	aN = 1085
	if o == 0 {
		h = aN
		goto a
	}
	r = o
	s = aN
o:
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aO {
		h = s
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aP
	if aP != 0 {
		h = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	h = s
a:
	aQ = m.G1
	Fn8736(m, aQ+83720, h, aQ+3760)
	a = m.M
	t = 0
J:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if z == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		v = t
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		v = t
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		v = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	v = t
	goto e
p:
	X = (2 - l2) & 3
	if X == 0 {
		K = l2
		goto K
	}
	I = l2
	J = b + 56 + l2<<2
	Y = X
L:
	a9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a9 == 0 {
		u = I
		goto b
	}
	Z = I + 1
	aa = Y + -1
	if aa != 0 {
		I = Z
		J = J + 4
		Y = aa
		goto L
	}
	K = Z
K:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = K
	l = b + 56 + K<<2
M:
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	if ba == 0 {
		u = k
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bb != 0 {
		goto N
	}
	u = k + 1
	goto b
A:
	a7 = m.G1
	a8 = Fn8873(m, l3, S, b+64, b+56, l2, w, a7+83760)
	a = m.M
	if a8 < 0 {
		goto c
	}
	goto p
k:
	if l2 != 2 {
		goto C
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto f
l:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	a2 = m.G1
	a3 = Fn8873(m, l3, S, b+64, b+56, l2, w, a2+83760)
	a = m.M
	if a3 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
B:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto l
N:
	bc = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bc == 0 {
		goto D
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bd == 0 {
		goto E
	}
	ab = k + 4
	if ab != 2 {
		k = ab
		l = l + 16
		goto M
	}
	goto f
F:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto q
	}
	bh = m.G22
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_GivenExceptionMatches(m, ae, bi)
	a = m.M
	if bj != 0 {
		goto S
	}
	h = 1085
	goto a
q:
	af = Fn8739(m, L)
	a = m.M
	if af != 0 {
		f = af
		goto m
	}
	h = 1085
	goto a
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
G:
	bn = m.Env.PyObject_GetAttr(m, f, ag)
	a = m.M
	c = bn
	goto H
I:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	ak = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[60])))
	N = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[63])))
	bp = *(*int32)(unsafe.Add(a, uint32(N)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bo, N, bp)
	a = m.M
	if q == 0 {
		goto T
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		d = q
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = al + 1
	d = q
s:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = m.G12
	if bt == bu {
		goto U
	}
	g = c
	e = 0
	as = b + 64 | 4
	at = -2147483646
V:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	Q = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bw
	i = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[66])))
	if i == 0 {
		goto W
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = au + 1
X:
	y = m.Env.PyObject_Vectorcall(m, g, as, at, i)
	a = m.M
	if e == 0 {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto j
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	if y != 0 {
		goto Y
	}
	h = 1085
	goto a
T:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto w
	}
	bq = m.G22
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, am, br)
	a = m.M
	if bs != 0 {
		goto Z
	}
	r = c
	s = 1087
	goto o
w:
	an = Fn8739(m, N)
	a = m.M
	if an != 0 {
		d = an
		goto s
	}
	r = c
	s = 1087
	goto o
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
U:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
aa:
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ap {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ap + 1
ab:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto x
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	g = O
	e = P
	as = b + 64
	at = 3
	goto V
W:
	if e == 0 {
		o = g
		j = d
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		o = g
		j = d
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		o = g
		j = d
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = g
	j = d
	goto g
Y:
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		goto y
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	if aE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aF {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aF + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = be
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	aG = m.Env.PyObject_VectorcallMethod(m, by, b+64, int32(-2147483646), int32(0))
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aH {
		goto z
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aI
	if aI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	if aG != 0 {
		t = aG
		goto J
	}
	h = 1090
	goto a
}
func Fn9247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aS, b, R, r, S, B, T, C, U, D, V, aT, aU, E, W int32
	var F, X, G, Y, s, aV, aW, aX, aY, aZ, Z, aa, H, I, a0, J int32
	var K, i, j, a1, a2, a3, a4, ab, e, d, ac, a5, a6, ad, a7, a8 int32
	var a9, c, ba, l, bb, bc, L, bd, be, bf, bg, f, bh, bi, bj, bk int32
	var bl, N, ae, af, n, ag, ah, ai, bm, bn, aj, bo, ak, al, am, an int32
	var ao, ap, aq, g, ar, bp, bq, O, P, as, at, au, av, k, o, aw int32
	var ax, t, ay, az, aA, aB, aC, aD, aE, h, u, aF, aG, v, aH, aI int32
	var w, aJ, aK, p, x, br, bs, bt, y, aL, aM, z, aN, aO, A, aP int32
	var aQ, aR, q int32
	var bu, bv int64
	_, _ = aX, bt
	Q = 0
	aS = m.G0
	b = aS - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	R = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	if l3 == Q {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto b
	}
	if r == 0 {
		goto o
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 107059
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 27538
	aV = m.G15
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, s+124398, b)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aP {
		goto j
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ
	if aQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	aR = m.G1
	Fn9125(m, aR+106611, 376, aR+2093)
	a = m.M
	q = 0
d:
	m.G0 = b + 96
	return q
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if y == 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aM != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 107059
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 27538
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, x+124398, b+32)
	a = m.M
	goto b
D:
	p = j + 2
	goto a
E:
	p = j + 3
	goto a
F:
	p = l2 + I
	goto a
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a5 = m.G16
	a6 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[71])))
	if ac == a5 {
		goto G
	}
	a7 = m.G35
	if ac != a7 {
		goto H
	}
G:
	a8 = Fn9192(m, d, ad)
	a = m.M
	c = a8
I:
	if c == 0 {
		goto r
	}
	ba = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[72])))
	bb = m.G5
	if l != bb {
		goto J
	}
	bc = m.G5
	if c != bc {
		goto f
	}
	n = 1
g:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto s
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if n == 0 {
		goto K
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bm = m.G16
	bn = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[73])))
	if ai == bm {
		goto L
	}
	bo = m.G35
	if ai != bo {
		goto M
	}
L:
	ak = Fn9192(m, d, aj)
	a = m.M
	if ak != 0 {
		g = ak
		goto h
	}
r:
	aq = m.G1
	Fn9125(m, aq+106611, 382, aq+2093)
	a = m.M
N:
	h = 0
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		goto l
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto m
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		q = h
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		q = h
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aK
	if aK != 0 {
		q = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = h
	goto d
t:
	Z = 3
	aa = l2 & Z
	if aa == Z {
		K = l2
		goto O
	}
	H = b + 80 + l2<<2
	I = 0
P:
	a0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a0 == 0 {
		goto F
	}
	J = I + 1
	if aa^J != 3 {
		H = H + 4
		I = J
		goto P
	}
	K = l2 + J
O:
	if uint32(l2) < 3 {
		goto e
	}
	i = b + 80 + K<<2
	j = K
Q:
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a1 == 0 {
		p = j
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if a2 != 0 {
		goto R
	}
	p = j + 1
	goto a
A:
	aY = m.G1
	aZ = Fn9182(m, l3, S, b+64, b+80, l2, r, aY+107059)
	a = m.M
	if aZ < 0 {
		goto b
	}
	goto t
o:
	if l2 != 3 {
		goto C
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	goto e
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	aT = m.G1
	aU = Fn9182(m, l3, S, b+64, b+80, l2, r, aT+107059)
	a = m.M
	if aU < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto t
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	goto p
B:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	goto q
R:
	a3 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if a3 == 0 {
		goto D
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if a4 == 0 {
		goto E
	}
	ab = j + 4
	if ab != 3 {
		i = i + 16
		j = ab
		goto Q
	}
	goto e
H:
	a9 = m.Env.PyObject_GetItem(m, d, ad)
	a = m.M
	c = a9
	goto I
h:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ar + 1
Y:
	bp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bq = m.G12
	if bp == bq {
		goto Z
	}
	k = 0
	o = e
	aw = b + 68
	ax = -2147483647
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	t = Fn9118(m, o, aw, ax)
	a = m.M
	if k == 0 {
		goto n
	}
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ay {
		goto n
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = az
	if az != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aA {
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	if t != 0 {
		goto ab
	}
	aC = m.G1
	Fn9125(m, aC+106611, 383, aC+2093)
	a = m.M
ab:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		h = t
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		h = t
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = t
	goto k
M:
	ap = m.Env.PyObject_GetItem(m, d, aj)
	a = m.M
	if ap != 0 {
		g = ap
		goto h
	}
	goto r
v:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto w
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	ao = m.G1
	Fn9125(m, ao+106611, 382, ao+2093)
	a = m.M
	goto N
f:
	f = m.Env.PyObject_RichCompare(m, c, l, int32(2))
	a = m.M
	if f == 0 {
		goto v
	}
	bh = m.G18
	if f == bh {
		goto x
	}
	bi = m.G17
	if f == bi {
		goto x
	}
	bj = m.G5
	if f != bj {
		goto ac
	}
x:
	bk = m.G18
	N = base.B2i32(f == bk)
ad:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto y
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	if N < 0 {
		goto v
	}
	n = N
	goto g
J:
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = m.G10
	if L == bd {
		goto f
	}
	be = m.G26
	if L != be {
		goto ae
	}
	if c != l {
		goto f
	}
	n = 1
	goto g
ae:
	bf = m.G27
	if L != bf {
		goto f
	}
	if c == l {
		n = 1
		goto g
	}
	bg = m.Env.PyUnicode_Equal(m, c, l)
	a = m.M
	n = base.B2i32(bg != 0)
	goto g
ac:
	bl = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	N = bl
	goto ad
K:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		g = d
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = al + 1
	g = d
	goto h
Z:
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	as = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < as {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = as + 1
af:
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < at {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = at + 1
ag:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto z
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	k = P
	o = O
	aw = b + 64
	ax = 2
	goto aa
}
func Fn9269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aS, b, R, r, S, B, T, C, U, D, V, aT, aU, E, W int32
	var F, X, G, Y, s, aV, aW, aX, aY, aZ, Z, aa, H, I, a0, J int32
	var K, i, j, a1, a2, a3, a4, ab, e, d, ac, a5, a6, ad, a7, a8 int32
	var a9, c, ba, l, bb, bc, L, bd, be, bf, bg, f, bh, bi, bj, bk int32
	var bl, N, ae, af, n, ag, ah, ai, bm, bn, aj, bo, ak, al, am, an int32
	var ao, ap, aq, g, ar, bp, bq, O, P, as, at, au, av, k, o, aw int32
	var ax, t, ay, az, aA, aB, aC, aD, aE, h, u, aF, aG, v, aH, aI int32
	var w, aJ, aK, p, x, br, bs, bt, y, aL, aM, z, aN, aO, A, aP int32
	var aQ, aR, q int32
	var bu, bv int64
	_, _ = aX, bt
	Q = 0
	aS = m.G0
	b = aS - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	R = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	if l3 == Q {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto b
	}
	if r == 0 {
		goto o
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 107059
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 27538
	aV = m.G15
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, s+124398, b)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aP {
		goto j
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ
	if aQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	aR = m.G1
	Fn9125(m, aR+106546, 594, aR+2093)
	a = m.M
	q = 0
d:
	m.G0 = b + 96
	return q
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if y == 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aM != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 107059
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 27538
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, x+124398, b+32)
	a = m.M
	goto b
D:
	p = j + 2
	goto a
E:
	p = j + 3
	goto a
F:
	p = l2 + I
	goto a
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a5 = m.G16
	a6 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[71])))
	if ac == a5 {
		goto G
	}
	a7 = m.G35
	if ac != a7 {
		goto H
	}
G:
	a8 = Fn9192(m, d, ad)
	a = m.M
	c = a8
I:
	if c == 0 {
		goto r
	}
	ba = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[72])))
	bb = m.G5
	if l != bb {
		goto J
	}
	bc = m.G5
	if c != bc {
		goto f
	}
	n = 1
g:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto s
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if n == 0 {
		goto K
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bm = m.G16
	bn = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[73])))
	if ai == bm {
		goto L
	}
	bo = m.G35
	if ai != bo {
		goto M
	}
L:
	ak = Fn9192(m, d, aj)
	a = m.M
	if ak != 0 {
		g = ak
		goto h
	}
r:
	aq = m.G1
	Fn9125(m, aq+106546, 600, aq+2093)
	a = m.M
N:
	h = 0
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		goto l
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto m
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		q = h
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		q = h
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aK
	if aK != 0 {
		q = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = h
	goto d
t:
	Z = 3
	aa = l2 & Z
	if aa == Z {
		K = l2
		goto O
	}
	H = b + 80 + l2<<2
	I = 0
P:
	a0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a0 == 0 {
		goto F
	}
	J = I + 1
	if aa^J != 3 {
		H = H + 4
		I = J
		goto P
	}
	K = l2 + J
O:
	if uint32(l2) < 3 {
		goto e
	}
	i = b + 80 + K<<2
	j = K
Q:
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a1 == 0 {
		p = j
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if a2 != 0 {
		goto R
	}
	p = j + 1
	goto a
A:
	aY = m.G1
	aZ = Fn9182(m, l3, S, b+64, b+80, l2, r, aY+107059)
	a = m.M
	if aZ < 0 {
		goto b
	}
	goto t
o:
	if l2 != 3 {
		goto C
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	goto e
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	aT = m.G1
	aU = Fn9182(m, l3, S, b+64, b+80, l2, r, aT+107059)
	a = m.M
	if aU < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto t
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	goto p
B:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	goto q
R:
	a3 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if a3 == 0 {
		goto D
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if a4 == 0 {
		goto E
	}
	ab = j + 4
	if ab != 3 {
		i = i + 16
		j = ab
		goto Q
	}
	goto e
H:
	a9 = m.Env.PyObject_GetItem(m, d, ad)
	a = m.M
	c = a9
	goto I
h:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ar + 1
Y:
	bp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bq = m.G12
	if bp == bq {
		goto Z
	}
	k = 0
	o = e
	aw = b + 68
	ax = -2147483647
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	t = Fn9118(m, o, aw, ax)
	a = m.M
	if k == 0 {
		goto n
	}
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ay {
		goto n
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = az
	if az != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aA {
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	if t != 0 {
		goto ab
	}
	aC = m.G1
	Fn9125(m, aC+106546, 601, aC+2093)
	a = m.M
ab:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		h = t
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		h = t
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = t
	goto k
M:
	ap = m.Env.PyObject_GetItem(m, d, aj)
	a = m.M
	if ap != 0 {
		g = ap
		goto h
	}
	goto r
v:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto w
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	ao = m.G1
	Fn9125(m, ao+106546, 600, ao+2093)
	a = m.M
	goto N
f:
	f = m.Env.PyObject_RichCompare(m, c, l, int32(2))
	a = m.M
	if f == 0 {
		goto v
	}
	bh = m.G18
	if f == bh {
		goto x
	}
	bi = m.G17
	if f == bi {
		goto x
	}
	bj = m.G5
	if f != bj {
		goto ac
	}
x:
	bk = m.G18
	N = base.B2i32(f == bk)
ad:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto y
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	if N < 0 {
		goto v
	}
	n = N
	goto g
J:
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = m.G10
	if L == bd {
		goto f
	}
	be = m.G26
	if L != be {
		goto ae
	}
	if c != l {
		goto f
	}
	n = 1
	goto g
ae:
	bf = m.G27
	if L != bf {
		goto f
	}
	if c == l {
		n = 1
		goto g
	}
	bg = m.Env.PyUnicode_Equal(m, c, l)
	a = m.M
	n = base.B2i32(bg != 0)
	goto g
ac:
	bl = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	N = bl
	goto ad
K:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		g = d
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = al + 1
	g = d
	goto h
Z:
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	as = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < as {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = as + 1
af:
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < at {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = at + 1
ag:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto z
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	k = P
	o = O
	aw = b + 64
	ax = 2
	goto aa
}
func Fn9291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var be, b, R, d, S, f, F, T, G, bf, bg, U, bh, H, bi, r int32
	var V, y, bj, bk, bl, W, X, bm, bn, bo, Y, g, bp, bq, I, J int32
	var Z, aa, ab, ac, s, ad, q, ae, c, af, ag, ah, ai, aj, br, bs int32
	var ak, al, z, am, bt, an, K, ao, ap, t, bu, bv, bw, bx, aq, ar int32
	var by, bz, bA, A, as, L, at, au, N, av, u, v, aw, ax, e, ay int32
	var az, bB, O, h, n, bC, bD, aA, aB, aC, aD, aE, i, j, aF, bE int32
	var bF, w, x, aG, aH, P, Q, aI, aJ, B, k, o, C, D, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, bG, aZ, a0 int32
	var bH, bI, bJ, a1, p, a2, a3, a4, a5, a6, a7, a8, a9, l, ba, bb int32
	var bc, bd, E int32
	_, _, _, _ = bl, bx, bA, bJ
	be = m.G0
	b = be - 80
	m.G0 = b
	if l3 == 0 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto n
	}
	if R == 0 {
		goto m
	}
	Fn9286(m, l3)
	a = m.M
n:
	W = m.G1
	Fn9125(m, W+60416, 1170, W+2093)
	a = m.M
	E = 0
f:
	m.G0 = b + 80
	return E
a:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto o
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	if bb != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bc {
		E = l
		goto f
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bd
	if bd != 0 {
		E = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	E = l
	goto f
b:
	l = 0
	goto a
c:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto p
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	a9 = m.G1
	Fn9125(m, a9+60416, 1173, a9+2093)
	a = m.M
	goto b
d:
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a2 {
		goto q
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a3
	if a3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if p == 0 {
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a4 {
		goto g
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a5
	if a5 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	a6 = m.G1
	Fn9125(m, a6+60416, 1173, a6+2093)
	a = m.M
	goto b
r:
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aX {
		goto s
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	bG = Fn9195(m)
	a = m.M
	if bG != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aW
	aZ = m.G1
	if h != 0 {
		goto D
	}
	a0 = 27538
E:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aZ + a0
	bH = m.G9
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, aZ+52812, b+32)
	a = m.M
C:
	if h != 0 {
		p = 0
		goto d
	}
	a1 = m.G1
	Fn9125(m, a1+60416, 1173, a1+2093)
	a = m.M
	goto b
h:
	aV = m.G1
	Fn9125(m, aV+60416, 1173, aV+2093)
	a = m.M
	goto b
F:
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		p = e
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	if aU != 0 {
		p = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	p = e
	goto d
G:
	if 1073741823 < G {
		l = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = G + 1
	l = f
	goto a
i:
	bp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bq = m.G12
	if bp == bq {
		goto H
	}
	s = g
	ad = b + 72
	q = 0
	ae = -2147483647
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	c = Fn9118(m, s, ad, ae)
	a = m.M
	if q == 0 {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < af {
		goto j
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ag
	if ag != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ah {
		goto t
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ai
	if ai != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	if c == 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = m.G13
	if aj == br {
		goto J
	}
	bs = m.G14
	if aj != bs {
		goto K
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ak != 2 {
		t = ak
		goto u
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < am {
		an = al
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = am + 1
	bt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = bt
L:
	K = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(K)))
	if ao <= 1073741823 {
		au = z
		N = K
		av = ao
		goto v
	}
	u = z
	v = K
w:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		i = u
		j = v
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax == 0 {
		aC = u
		aD = c
		aE = v
		goto x
	}
	i = u
	j = v
e:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aF + 1
M:
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bF = m.G12
	if bE == bF {
		goto N
	}
	B = b + 72
	k = 0
	o = d
	C = -2147483646
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	D = Fn9118(m, o, B, C)
	a = m.M
	if k == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aK {
		goto l
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aM {
		goto y
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aN
	if aN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	if D != 0 {
		goto O
	}
	aO = m.G1
	Fn9125(m, aO+60416, 1174, aO+2093)
	a = m.M
O:
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto z
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	if aQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		l = D
		goto a
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		l = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = D
	goto a
P:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto Q
	}
	bm = m.G22
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_GivenExceptionMatches(m, X, bn)
	a = m.M
	if bo == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	Y = Fn9128(m, H)
	a = m.M
	if Y == 0 {
		goto h
	}
	g = Y
	goto i
m:
	if l2 != 2 {
		goto R
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = S + 1
S:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		G = F
		goto T
	}
	T = F + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	G = T
T:
	bf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+87)))
	if bg&16 == 0 {
		goto G
	}
	U = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[74])))
	H = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[75])))
	bi = *(*int32)(unsafe.Add(a, uint32(H)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bh, H, bi)
	a = m.M
	if r == 0 {
		goto P
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < V {
		g = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = V + 1
	g = r
	goto i
R:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y + 60564
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y + 27538
	bj = m.G15
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, y+124398, b+48)
	a = m.M
	goto n
H:
	I = *(*int32)(unsafe.Add(a, uint32(g)+8))
	J = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
U:
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
V:
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto A
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	s = I
	ad = b + 68
	q = J
	ae = 2
	goto I
x:
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	i = aC
	j = aE
	goto e
K:
	e = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e == 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto B
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	bB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	O = *(*int32)(unsafe.Add(a, uint32(bB)+112))
	h = m.T0[O].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if h != 0 {
		goto W
	}
	aW = 0
	goto r
v:
	*(*int32)(unsafe.Add(a, uint32(N))) = av + 1
	u = au
	v = N
	goto w
X:
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	as = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < as {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = as + 1
Y:
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	at = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741824 <= at {
		u = A
		v = L
		goto w
	}
	au = A
	N = L
	av = at
	goto v
u:
	if t < 3 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	bu = m.G1
	bv = m.G9
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, bu+124482, b)
	a = m.M
	goto c
J:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ap == 2 {
		goto X
	}
	t = ap
	goto u
Z:
	if t < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	aq = m.G1
	if t == 1 {
		goto aa
	}
	ar = 27538
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aq + ar
	by = m.G9
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, aq+52812, b+16)
	a = m.M
	goto c
aa:
	ar = 124857
	goto ab
W:
	n = m.T0[O].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if n == 0 {
		aW = 1
		goto r
	}
	bC = m.T0[O].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bD = Fn9196(m, bC, 2)
	a = m.M
	if bD < 0 {
		goto F
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		i = h
		j = n
		goto e
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		i = h
		j = n
		goto e
	}
	aC = h
	aD = e
	aE = n
	goto x
N:
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aG + 1
ac:
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aH + 1
ad:
	P = 3
	Q = b + 68
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		B = Q
		k = x
		o = w
		C = P
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		B = Q
		k = x
		o = w
		C = P
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	B = Q
	k = x
	o = w
	C = P
	goto k
D:
	a0 = 124857
	goto E
}
func Fn9749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a2, b, S, s, T, B, U, C, V, D, W, a3, a4, E, X int32
	var F, Y, G, Z, t, a5, a6, a7, a8, a9, aa, ab, H, I, ba, J int32
	var K, f, g, bb, bc, bd, be, ac, c, ad, ae, bf, L, bg, j, af int32
	var ag, bh, bi, bj, ah, d, bk, ai, bl, aj, bm, bn, e, ak, al, bo int32
	var bp, N, O, am, an, ao, ap, h, k, aq, ar, as, l, at, au, av int32
	var aw, bq, br, P, Q, ax, ay, az, aA, aB, n, i, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, o, aK, aL, aM, aN, aO, p, u, aP, aQ, v, aR int32
	var aS, w, aT, aU, q, x, bs, bt, bu, y, aV, aW, z, aX, aY, A int32
	var aZ, a0, a1, r int32
	var bv, bw int64
	_, _ = a7, bu
	R = 0
	a2 = m.G0
	b = a2 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	S = m.G1
	bv = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
	if l3 == R {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
		goto n
	}
	T = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 107059
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 27538
	a5 = m.G15
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, t+124398, b)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aX {
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aY
	if aY != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	a1 = m.G1
	Fn9626(m, a1+106785, 1025, a1+2429)
	a = m.M
	r = 0
d:
	m.G0 = b + 96
	return r
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if y == 0 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aV {
		goto c
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aW
	if aW != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 107059
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 27538
	bs = m.G15
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, x+124398, b+32)
	a = m.M
	goto b
D:
	q = g + 2
	goto a
E:
	q = g + 3
	goto a
F:
	q = l2 + I
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
G:
	ae = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[78])))
	L = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[79])))
	bg = *(*int32)(unsafe.Add(a, uint32(L)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, bf, L, bg)
	a = m.M
	if j == 0 {
		goto H
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		d = j
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = af + 1
	d = j
q:
	bk = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[80])))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if aj == 0 {
		goto I
	}
	bm = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, d, ai)
	a = m.M
	e = bm
J:
	if e == 0 {
		o = d
		goto r
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	bo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bp = m.G12
	if bo == bp {
		goto K
	}
	h = 0
	k = e
	aq = b + 68
	ar = -2147483648
L:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	l = Fn9612(m, k, aq, ar)
	a = m.M
	if h == as {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto i
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	if au != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	if aw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	if l == 0 {
		goto j
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = m.G12
	if bq == br {
		goto M
	}
	aB = b + 68
	n = c
	i = 0
	aC = -2147483647
N:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	aD = Fn9612(m, n, aB, aC)
	a = m.M
	if i == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aG {
		goto u
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aH
	if aH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aI {
		goto v
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aJ
	if aJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	if aD != 0 {
		p = aD
		goto O
	}
f:
	aO = m.G1
	Fn9626(m, aO+106785, 1027, aO+2429)
	a = m.M
	p = 0
O:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aP {
		goto l
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aQ
	if aQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		goto m
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	if aS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		r = p
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aT {
		r = p
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aU
	if aU != 0 {
		r = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	r = p
	goto d
w:
	aa = 3
	ab = l2 & aa
	if ab == aa {
		K = l2
		goto P
	}
	H = b + 80 + l2<<2
	I = 0
Q:
	ba = *(*int32)(unsafe.Add(a, uint32(H)))
	if ba == 0 {
		goto F
	}
	J = I + 1
	if ab^J != 3 {
		H = H + 4
		I = J
		goto Q
	}
	K = l2 + J
P:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + K<<2
	g = K
R:
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if bb == 0 {
		q = g
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if bc != 0 {
		goto S
	}
	q = g + 1
	goto a
A:
	a8 = m.G1
	a9 = Fn9730(m, l3, T, b+64, b+80, l2, s, a8+107059)
	a = m.M
	if a9 < 0 {
		goto b
	}
	goto w
n:
	if l2 != 3 {
		goto C
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	a3 = m.G1
	a4 = Fn9730(m, l3, T, b+64, b+80, l2, s, a3+107059)
	a = m.M
	if a4 < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto w
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	goto o
B:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	goto p
S:
	bd = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bd == 0 {
		goto D
	}
	be = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if be == 0 {
		goto E
	}
	ac = g + 4
	if ac != 3 {
		f = f + 16
		g = ac
		goto R
	}
	goto e
r:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto x
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if o == 0 {
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aM {
		goto f
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aN
	if aN != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto f
j:
	o = 0
	goto r
H:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto Z
	}
	bh = m.G22
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_GivenExceptionMatches(m, ag, bi)
	a = m.M
	if bj == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	ah = Fn9629(m, L)
	a = m.M
	if ah == 0 {
		goto j
	}
	d = ah
	goto q
I:
	bn = m.Env.PyObject_GetAttr(m, d, ai)
	a = m.M
	e = bn
	goto J
K:
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	am = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < am {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = am + 1
aa:
	an = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < an {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = an + 1
ab:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto y
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	h = O
	k = N
	aq = b + 64
	ar = 1
	goto L
M:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ax {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ax + 1
ac:
	ay = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ay {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ay + 1
ad:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto z
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	aB = b + 64
	n = P
	i = Q
	aC = 2
	goto N
}
func Fn10194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a0, b, A, l, S, B, T, C, U, D, V, E, W, F, X int32
	var a1, a2, G, Y, H, Z, I, aa, J, ab, K, ac, n, a3, a4, a5 int32
	var a6, a7, ad, L, ae, N, a8, af, ag, O, g, h, a9, ba, bb, bc int32
	var ah, ai, o, aj, bd, be, bf, ak, bg, d, bh, bi, bj, bk, bl, P int32
	var Q, al, am, an, ao, e, c, ap, aq, bm, f, ar, as, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, i, p, aE, aF, q, aG, aH, r int32
	var aI, aJ, s, aK, aL, t, aM, aN, j, u, bn, bo, bp, v, aO, aP int32
	var w, aQ, aR, x, aS, aT, y, aU, aV, z, aW, aX, aY, k int32
	var aZ, bq, br, bs int64
	_, _, _ = a5, bf, bp
	R = 0
	a0 = m.G0
	b = a0 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = R
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aZ
	A = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bs
	if l3 == R {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto q
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 112423
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 27538
	a3 = m.G15
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, n+124398, b+16)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if w == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if x == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if y == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if z == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	aY = m.G1
	Fn10027(m, aY+112176, 306, aY+1596)
	a = m.M
	k = 0
d:
	m.G0 = b + 144
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 112423
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 27538
	bn = m.G15
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, u+124398, b+48)
	a = m.M
	goto b
C:
	j = h + 2
	goto a
D:
	j = h + 3
	goto a
e:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	o = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if o != 0 {
		goto E
	}
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 38938
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, aj+62460, b)
	a = m.M
f:
	aD = m.G1
	Fn10027(m, aD+112176, 306, aD+1596)
	a = m.M
	i = 0
F:
	p = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if p == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if q == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if r == 0 {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aI {
		goto m
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ
	if aJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if s == 0 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if t == 0 {
		k = i
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		k = i
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = i
	goto d
v:
	ad = (1 - l2) & 3
	if ad == 0 {
		O = l2
		goto G
	}
	L = b + 112 + l2<<2
	ae = ad
	N = l2
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a8 == 0 {
		j = N
		goto a
	}
	af = N + 1
	ag = ae + -1
	if ag != 0 {
		L = L + 4
		ae = ag
		N = af
		goto H
	}
	O = af
G:
	if uint32(l2+-2) < 3 {
		goto e
	}
	g = b + 112 + O<<2
	h = O
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a9 == 0 {
		j = h
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ba != 0 {
		goto J
	}
	j = h + 1
	goto a
z:
	a6 = m.G1
	a7 = Fn10147(m, l3, S, b+80, b+112, l2, l, a6+112423)
	a = m.M
	if a7 < 0 {
		goto b
	}
	goto v
q:
	if l2 != 5 {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = K
	goto e
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	a1 = m.G1
	a2 = Fn10147(m, l3, S, b+80, b+112, l2, l, a1+112423)
	a = m.M
	if a2 < 0 {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto v
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	goto r
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	goto s
u:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	goto t
A:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B
	goto u
J:
	bb = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bb == 0 {
		goto C
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bc == 0 {
		goto D
	}
	ah = h + 4
	if ah != 5 {
		g = g + 16
		h = ah
		goto I
	}
	goto e
E:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		d = o
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ak + 1
	bg = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	d = bg
U:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bl = m.G12
	if bk == bl {
		goto V
	}
	e = d
	c = 0
	ap = b + 80 | 4
	aq = -2147483646
W:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bm = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[84])))
	if f == 0 {
		goto X
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ar + 1
Y:
	as = m.Env.PyObject_Vectorcall(m, e, ap, aq, f)
	a = m.M
	if c == 0 {
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if as == 0 {
		goto f
	}
	i = as
	goto F
V:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
Z:
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
aa:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto y
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	e = P
	c = Q
	ap = b + 80
	aq = 3
	goto W
X:
	if c == 0 {
		goto p
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto p
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto f
}
func Fn10195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a0, b, A, l, S, B, T, C, U, D, V, E, W, F, X int32
	var a1, a2, G, Y, H, Z, I, aa, J, ab, K, ac, n, a3, a4, a5 int32
	var a6, a7, ad, L, ae, N, a8, af, ag, O, g, h, a9, ba, bb, bc int32
	var ah, ai, o, aj, bd, be, bf, ak, bg, d, bh, bi, bj, bk, bl, P int32
	var Q, al, am, an, ao, e, c, ap, aq, bm, f, ar, as, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, i, p, aE, aF, q, aG, aH, r int32
	var aI, aJ, s, aK, aL, t, aM, aN, j, u, bn, bo, bp, v, aO, aP int32
	var w, aQ, aR, x, aS, aT, y, aU, aV, z, aW, aX, aY, k int32
	var aZ, bq, br, bs int64
	_, _, _ = a5, bf, bp
	R = 0
	a0 = m.G0
	b = a0 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = R
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aZ
	A = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bs
	if l3 == R {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto q
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 111760
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 27538
	a3 = m.G15
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, n+124398, b+16)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if w == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if x == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if y == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if z == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	aY = m.G1
	Fn10027(m, aY+111588, 308, aY+1596)
	a = m.M
	k = 0
d:
	m.G0 = b + 144
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 111760
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 27538
	bn = m.G15
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, u+124398, b+48)
	a = m.M
	goto b
C:
	j = h + 2
	goto a
D:
	j = h + 3
	goto a
e:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	o = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if o != 0 {
		goto E
	}
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 38938
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, aj+62460, b)
	a = m.M
f:
	aD = m.G1
	Fn10027(m, aD+111588, 308, aD+1596)
	a = m.M
	i = 0
F:
	p = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if p == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if q == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if r == 0 {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aI {
		goto m
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ
	if aJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if s == 0 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if t == 0 {
		k = i
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		k = i
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = i
	goto d
v:
	ad = (1 - l2) & 3
	if ad == 0 {
		O = l2
		goto G
	}
	L = b + 112 + l2<<2
	ae = ad
	N = l2
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a8 == 0 {
		j = N
		goto a
	}
	af = N + 1
	ag = ae + -1
	if ag != 0 {
		L = L + 4
		ae = ag
		N = af
		goto H
	}
	O = af
G:
	if uint32(l2+-2) < 3 {
		goto e
	}
	g = b + 112 + O<<2
	h = O
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a9 == 0 {
		j = h
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ba != 0 {
		goto J
	}
	j = h + 1
	goto a
z:
	a6 = m.G1
	a7 = Fn10147(m, l3, S, b+80, b+112, l2, l, a6+111760)
	a = m.M
	if a7 < 0 {
		goto b
	}
	goto v
q:
	if l2 != 5 {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = K
	goto e
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	a1 = m.G1
	a2 = Fn10147(m, l3, S, b+80, b+112, l2, l, a1+111760)
	a = m.M
	if a2 < 0 {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto v
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	goto r
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	goto s
u:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	goto t
A:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B
	goto u
J:
	bb = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bb == 0 {
		goto C
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bc == 0 {
		goto D
	}
	ah = h + 4
	if ah != 5 {
		g = g + 16
		h = ah
		goto I
	}
	goto e
E:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		d = o
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ak + 1
	bg = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	d = bg
U:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bl = m.G12
	if bk == bl {
		goto V
	}
	e = d
	c = 0
	ap = b + 80 | 4
	aq = -2147483646
W:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bm = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[85])))
	if f == 0 {
		goto X
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ar + 1
Y:
	as = m.Env.PyObject_Vectorcall(m, e, ap, aq, f)
	a = m.M
	if c == 0 {
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if as == 0 {
		goto f
	}
	i = as
	goto F
V:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
Z:
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
aa:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto y
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	e = P
	c = Q
	ap = b + 80
	aq = 3
	goto W
X:
	if c == 0 {
		goto p
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto p
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto f
}
func Fn10196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a0, b, A, l, S, B, T, C, U, D, V, E, W, F, X int32
	var a1, a2, G, Y, H, Z, I, aa, J, ab, K, ac, n, a3, a4, a5 int32
	var a6, a7, ad, L, ae, N, a8, af, ag, O, g, h, a9, ba, bb, bc int32
	var ah, ai, o, aj, bd, be, bf, ak, bg, d, bh, bi, bj, bk, bl, P int32
	var Q, al, am, an, ao, e, c, ap, aq, bm, f, ar, as, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, i, p, aE, aF, q, aG, aH, r int32
	var aI, aJ, s, aK, aL, t, aM, aN, j, u, bn, bo, bp, v, aO, aP int32
	var w, aQ, aR, x, aS, aT, y, aU, aV, z, aW, aX, aY, k int32
	var aZ, bq, br, bs int64
	_, _, _ = a5, bf, bp
	R = 0
	a0 = m.G0
	b = a0 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = R
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aZ
	A = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bs
	if l3 == R {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto q
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 111217
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 27538
	a3 = m.G15
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, n+124398, b+16)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if w == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if x == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if y == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if z == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	aY = m.G1
	Fn10027(m, aY+111045, 310, aY+1596)
	a = m.M
	k = 0
d:
	m.G0 = b + 144
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 111217
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 27538
	bn = m.G15
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, u+124398, b+48)
	a = m.M
	goto b
C:
	j = h + 2
	goto a
D:
	j = h + 3
	goto a
e:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	o = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if o != 0 {
		goto E
	}
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 38938
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, aj+62460, b)
	a = m.M
f:
	aD = m.G1
	Fn10027(m, aD+111045, 310, aD+1596)
	a = m.M
	i = 0
F:
	p = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if p == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if q == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if r == 0 {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aI {
		goto m
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ
	if aJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if s == 0 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if t == 0 {
		k = i
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		k = i
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = i
	goto d
v:
	ad = (1 - l2) & 3
	if ad == 0 {
		O = l2
		goto G
	}
	L = b + 112 + l2<<2
	ae = ad
	N = l2
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a8 == 0 {
		j = N
		goto a
	}
	af = N + 1
	ag = ae + -1
	if ag != 0 {
		L = L + 4
		ae = ag
		N = af
		goto H
	}
	O = af
G:
	if uint32(l2+-2) < 3 {
		goto e
	}
	g = b + 112 + O<<2
	h = O
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a9 == 0 {
		j = h
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ba != 0 {
		goto J
	}
	j = h + 1
	goto a
z:
	a6 = m.G1
	a7 = Fn10147(m, l3, S, b+80, b+112, l2, l, a6+111217)
	a = m.M
	if a7 < 0 {
		goto b
	}
	goto v
q:
	if l2 != 5 {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = K
	goto e
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	a1 = m.G1
	a2 = Fn10147(m, l3, S, b+80, b+112, l2, l, a1+111217)
	a = m.M
	if a2 < 0 {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto v
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	goto r
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	goto s
u:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	goto t
A:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B
	goto u
J:
	bb = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bb == 0 {
		goto C
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bc == 0 {
		goto D
	}
	ah = h + 4
	if ah != 5 {
		g = g + 16
		h = ah
		goto I
	}
	goto e
E:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		d = o
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ak + 1
	bg = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	d = bg
U:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bl = m.G12
	if bk == bl {
		goto V
	}
	e = d
	c = 0
	ap = b + 80 | 4
	aq = -2147483646
W:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bm = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[86])))
	if f == 0 {
		goto X
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ar + 1
Y:
	as = m.Env.PyObject_Vectorcall(m, e, ap, aq, f)
	a = m.M
	if c == 0 {
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if as == 0 {
		goto f
	}
	i = as
	goto F
V:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
Z:
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
aa:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto y
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	e = P
	c = Q
	ap = b + 80
	aq = 3
	goto W
X:
	if c == 0 {
		goto p
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto p
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto f
}
func Fn10197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a0, b, A, l, S, B, T, C, U, D, V, E, W, F, X int32
	var a1, a2, G, Y, H, Z, I, aa, J, ab, K, ac, n, a3, a4, a5 int32
	var a6, a7, ad, L, ae, N, a8, af, ag, O, g, h, a9, ba, bb, bc int32
	var ah, ai, o, aj, bd, be, bf, ak, bg, d, bh, bi, bj, bk, bl, bm int32
	var P, Q, al, am, an, ao, e, c, ap, aq, bn, f, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, i, p, aE, aF, q, aG, aH int32
	var r, aI, aJ, s, aK, aL, t, aM, aN, j, u, bo, bp, bq, v, aO int32
	var aP, w, aQ, aR, x, aS, aT, y, aU, aV, z, aW, aX, aY, k int32
	var aZ, br, bs, bt int64
	_, _, _ = a5, bf, bq
	R = 0
	a0 = m.G0
	b = a0 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = R
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aZ
	A = m.G1
	br = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bt
	if l3 == R {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto q
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 110629
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 27538
	a3 = m.G15
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, n+124398, b+16)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if w == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if x == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if y == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if z == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	aY = m.G1
	Fn10027(m, aY+110457, 312, aY+1596)
	a = m.M
	k = 0
d:
	m.G0 = b + 144
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 110629
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 27538
	bo = m.G15
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, u+124398, b+48)
	a = m.M
	goto b
C:
	j = h + 2
	goto a
D:
	j = h + 3
	goto a
e:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	o = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if o != 0 {
		goto E
	}
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 38938
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, aj+62460, b)
	a = m.M
f:
	aD = m.G1
	Fn10027(m, aD+110457, 312, aD+1596)
	a = m.M
	i = 0
F:
	p = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if p == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if q == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if r == 0 {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aI {
		goto m
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ
	if aJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if s == 0 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if t == 0 {
		k = i
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		k = i
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = i
	goto d
v:
	ad = (1 - l2) & 3
	if ad == 0 {
		O = l2
		goto G
	}
	L = b + 112 + l2<<2
	ae = ad
	N = l2
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a8 == 0 {
		j = N
		goto a
	}
	af = N + 1
	ag = ae + -1
	if ag != 0 {
		L = L + 4
		ae = ag
		N = af
		goto H
	}
	O = af
G:
	if uint32(l2+-2) < 3 {
		goto e
	}
	g = b + 112 + O<<2
	h = O
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a9 == 0 {
		j = h
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ba != 0 {
		goto J
	}
	j = h + 1
	goto a
z:
	a6 = m.G1
	a7 = Fn10147(m, l3, S, b+80, b+112, l2, l, a6+110629)
	a = m.M
	if a7 < 0 {
		goto b
	}
	goto v
q:
	if l2 != 5 {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = K
	goto e
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	a1 = m.G1
	a2 = Fn10147(m, l3, S, b+80, b+112, l2, l, a1+110629)
	a = m.M
	if a2 < 0 {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto v
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	goto r
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	goto s
u:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	goto t
A:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B
	goto u
J:
	bb = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bb == 0 {
		goto C
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bc == 0 {
		goto D
	}
	ah = h + 4
	if ah != 5 {
		g = g + 16
		h = ah
		goto I
	}
	goto e
E:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		d = o
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ak + 1
	bg = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	d = bg
U:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bm = m.G12
	if bl == bm {
		goto V
	}
	e = d
	c = 0
	ap = b + 80 | 4
	aq = -2147483646
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bn = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[87])))
	if f == 0 {
		goto X
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ar + 1
Y:
	as = m.Env.PyObject_Vectorcall(m, e, ap, aq, f)
	a = m.M
	if c == 0 {
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if as == 0 {
		goto f
	}
	i = as
	goto F
V:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
Z:
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
aa:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto y
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	e = P
	c = Q
	ap = b + 80
	aq = 3
	goto W
X:
	if c == 0 {
		goto p
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto p
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto f
}
func Fn10198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a0, b, A, l, S, B, T, C, U, D, V, E, W, F, X int32
	var a1, a2, G, Y, H, Z, I, aa, J, ab, K, ac, n, a3, a4, a5 int32
	var a6, a7, ad, L, ae, N, a8, af, ag, O, g, h, a9, ba, bb, bc int32
	var ah, ai, o, aj, bd, be, bf, ak, bg, d, bh, bi, bj, bk, bl, bm int32
	var P, Q, al, am, an, ao, e, c, ap, aq, bn, f, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, i, p, aE, aF, q, aG, aH int32
	var r, aI, aJ, s, aK, aL, t, aM, aN, j, u, bo, bp, bq, v, aO int32
	var aP, w, aQ, aR, x, aS, aT, y, aU, aV, z, aW, aX, aY, k int32
	var aZ, br, bs, bt int64
	_, _, _ = a5, bf, bq
	R = 0
	a0 = m.G0
	b = a0 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = R
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aZ
	A = m.G1
	br = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bt
	if l3 == R {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto q
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 109863
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 27538
	a3 = m.G15
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, n+124398, b+16)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if w == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if x == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if y == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if z == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	aY = m.G1
	Fn10027(m, aY+109752, 314, aY+1596)
	a = m.M
	k = 0
d:
	m.G0 = b + 144
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 109863
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 27538
	bo = m.G15
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, u+124398, b+48)
	a = m.M
	goto b
C:
	j = h + 2
	goto a
D:
	j = h + 3
	goto a
e:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	o = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if o != 0 {
		goto E
	}
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 38938
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, aj+62460, b)
	a = m.M
f:
	aD = m.G1
	Fn10027(m, aD+109752, 314, aD+1596)
	a = m.M
	i = 0
F:
	p = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if p == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if q == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if r == 0 {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aI {
		goto m
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ
	if aJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if s == 0 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if t == 0 {
		k = i
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		k = i
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = i
	goto d
v:
	ad = (1 - l2) & 3
	if ad == 0 {
		O = l2
		goto G
	}
	L = b + 112 + l2<<2
	ae = ad
	N = l2
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a8 == 0 {
		j = N
		goto a
	}
	af = N + 1
	ag = ae + -1
	if ag != 0 {
		L = L + 4
		ae = ag
		N = af
		goto H
	}
	O = af
G:
	if uint32(l2+-2) < 3 {
		goto e
	}
	g = b + 112 + O<<2
	h = O
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a9 == 0 {
		j = h
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ba != 0 {
		goto J
	}
	j = h + 1
	goto a
z:
	a6 = m.G1
	a7 = Fn10147(m, l3, S, b+80, b+112, l2, l, a6+109863)
	a = m.M
	if a7 < 0 {
		goto b
	}
	goto v
q:
	if l2 != 5 {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = K
	goto e
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	a1 = m.G1
	a2 = Fn10147(m, l3, S, b+80, b+112, l2, l, a1+109863)
	a = m.M
	if a2 < 0 {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto v
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	goto r
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	goto s
u:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	goto t
A:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B
	goto u
J:
	bb = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bb == 0 {
		goto C
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bc == 0 {
		goto D
	}
	ah = h + 4
	if ah != 5 {
		g = g + 16
		h = ah
		goto I
	}
	goto e
E:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		d = o
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ak + 1
	bg = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	d = bg
U:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bm = m.G12
	if bl == bm {
		goto V
	}
	e = d
	c = 0
	ap = b + 80 | 4
	aq = -2147483646
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bn = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[88])))
	if f == 0 {
		goto X
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ar + 1
Y:
	as = m.Env.PyObject_Vectorcall(m, e, ap, aq, f)
	a = m.M
	if c == 0 {
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if as == 0 {
		goto f
	}
	i = as
	goto F
V:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
Z:
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
aa:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto y
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	e = P
	c = Q
	ap = b + 80
	aq = 3
	goto W
X:
	if c == 0 {
		goto p
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto p
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto f
}
func Fn10199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a0, b, A, l, S, B, T, C, U, D, V, E, W, F, X int32
	var a1, a2, G, Y, H, Z, I, aa, J, ab, K, ac, n, a3, a4, a5 int32
	var a6, a7, ad, L, ae, N, a8, af, ag, O, g, h, a9, ba, bb, bc int32
	var ah, ai, o, aj, bd, be, bf, ak, bg, d, bh, bi, bj, bk, bl, bm int32
	var P, Q, al, am, an, ao, e, c, ap, aq, bn, f, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, i, p, aE, aF, q, aG, aH int32
	var r, aI, aJ, s, aK, aL, t, aM, aN, j, u, bo, bp, bq, v, aO int32
	var aP, w, aQ, aR, x, aS, aT, y, aU, aV, z, aW, aX, aY, k int32
	var aZ, br, bs, bt int64
	_, _, _ = a5, bf, bq
	R = 0
	a0 = m.G0
	b = a0 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = R
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aZ
	A = m.G1
	br = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bt
	if l3 == R {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto q
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 117049
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 27538
	a3 = m.G15
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, n+124398, b+16)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if w == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if x == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if y == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if z == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	aY = m.G1
	Fn10027(m, aY+116937, 316, aY+1596)
	a = m.M
	k = 0
d:
	m.G0 = b + 144
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 117049
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 27538
	bo = m.G15
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, u+124398, b+48)
	a = m.M
	goto b
C:
	j = h + 2
	goto a
D:
	j = h + 3
	goto a
e:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	o = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if o != 0 {
		goto E
	}
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 38938
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, aj+62460, b)
	a = m.M
f:
	aD = m.G1
	Fn10027(m, aD+116937, 316, aD+1596)
	a = m.M
	i = 0
F:
	p = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if p == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if q == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if r == 0 {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aI {
		goto m
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ
	if aJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if s == 0 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if t == 0 {
		k = i
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		k = i
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = i
	goto d
v:
	ad = (1 - l2) & 3
	if ad == 0 {
		O = l2
		goto G
	}
	L = b + 112 + l2<<2
	ae = ad
	N = l2
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a8 == 0 {
		j = N
		goto a
	}
	af = N + 1
	ag = ae + -1
	if ag != 0 {
		L = L + 4
		ae = ag
		N = af
		goto H
	}
	O = af
G:
	if uint32(l2+-2) < 3 {
		goto e
	}
	g = b + 112 + O<<2
	h = O
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a9 == 0 {
		j = h
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ba != 0 {
		goto J
	}
	j = h + 1
	goto a
z:
	a6 = m.G1
	a7 = Fn10147(m, l3, S, b+80, b+112, l2, l, a6+117049)
	a = m.M
	if a7 < 0 {
		goto b
	}
	goto v
q:
	if l2 != 5 {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = K
	goto e
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	a1 = m.G1
	a2 = Fn10147(m, l3, S, b+80, b+112, l2, l, a1+117049)
	a = m.M
	if a2 < 0 {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto v
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	goto r
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	goto s
u:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	goto t
A:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B
	goto u
J:
	bb = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bb == 0 {
		goto C
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bc == 0 {
		goto D
	}
	ah = h + 4
	if ah != 5 {
		g = g + 16
		h = ah
		goto I
	}
	goto e
E:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		d = o
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ak + 1
	bg = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	d = bg
U:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bm = m.G12
	if bl == bm {
		goto V
	}
	e = d
	c = 0
	ap = b + 80 | 4
	aq = -2147483646
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bn = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[89])))
	if f == 0 {
		goto X
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ar + 1
Y:
	as = m.Env.PyObject_Vectorcall(m, e, ap, aq, f)
	a = m.M
	if c == 0 {
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if as == 0 {
		goto f
	}
	i = as
	goto F
V:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
Z:
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
aa:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto y
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	e = P
	c = Q
	ap = b + 80
	aq = 3
	goto W
X:
	if c == 0 {
		goto p
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto p
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto f
}
func Fn10202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a0, b, A, l, S, B, T, C, U, D, V, E, W, F, X int32
	var a1, a2, G, Y, H, Z, I, aa, J, ab, K, ac, n, a3, a4, a5 int32
	var a6, a7, ad, L, ae, N, a8, af, ag, O, g, h, a9, ba, bb, bc int32
	var ah, ai, o, aj, bd, be, bf, ak, bg, d, bh, bi, bj, bk, bl, bm int32
	var P, Q, al, am, an, ao, e, c, ap, aq, bn, f, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, i, p, aE, aF, q, aG, aH int32
	var r, aI, aJ, s, aK, aL, t, aM, aN, j, u, bo, bp, bq, v, aO int32
	var aP, w, aQ, aR, x, aS, aT, y, aU, aV, z, aW, aX, aY, k int32
	var aZ, br, bs, bt int64
	_, _, _ = a5, bf, bq
	R = 0
	a0 = m.G0
	b = a0 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = R
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aZ
	A = m.G1
	br = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bt
	if l3 == R {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto q
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 115727
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 27538
	a3 = m.G15
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, n+124398, b+16)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if w == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if x == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if y == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if z == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	aY = m.G1
	Fn10027(m, aY+115613, 335, aY+1596)
	a = m.M
	k = 0
d:
	m.G0 = b + 144
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 115727
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 27538
	bo = m.G15
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, u+124398, b+48)
	a = m.M
	goto b
C:
	j = h + 2
	goto a
D:
	j = h + 3
	goto a
e:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	o = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if o != 0 {
		goto E
	}
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 38938
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, aj+62460, b)
	a = m.M
f:
	aD = m.G1
	Fn10027(m, aD+115613, 335, aD+1596)
	a = m.M
	i = 0
F:
	p = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if p == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if q == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if r == 0 {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aI {
		goto m
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ
	if aJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if s == 0 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if t == 0 {
		k = i
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		k = i
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = i
	goto d
v:
	ad = (1 - l2) & 3
	if ad == 0 {
		O = l2
		goto G
	}
	L = b + 112 + l2<<2
	ae = ad
	N = l2
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a8 == 0 {
		j = N
		goto a
	}
	af = N + 1
	ag = ae + -1
	if ag != 0 {
		L = L + 4
		ae = ag
		N = af
		goto H
	}
	O = af
G:
	if uint32(l2+-2) < 3 {
		goto e
	}
	g = b + 112 + O<<2
	h = O
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a9 == 0 {
		j = h
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ba != 0 {
		goto J
	}
	j = h + 1
	goto a
z:
	a6 = m.G1
	a7 = Fn10147(m, l3, S, b+80, b+112, l2, l, a6+115727)
	a = m.M
	if a7 < 0 {
		goto b
	}
	goto v
q:
	if l2 != 5 {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = K
	goto e
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	a1 = m.G1
	a2 = Fn10147(m, l3, S, b+80, b+112, l2, l, a1+115727)
	a = m.M
	if a2 < 0 {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto v
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	goto r
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	goto s
u:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	goto t
A:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B
	goto u
J:
	bb = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bb == 0 {
		goto C
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bc == 0 {
		goto D
	}
	ah = h + 4
	if ah != 5 {
		g = g + 16
		h = ah
		goto I
	}
	goto e
E:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		d = o
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ak + 1
	bg = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	d = bg
U:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bm = m.G12
	if bl == bm {
		goto V
	}
	e = d
	c = 0
	ap = b + 80 | 4
	aq = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bn = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[90])))
	if f == 0 {
		goto X
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ar + 1
Y:
	as = m.Env.PyObject_Vectorcall(m, e, ap, aq, f)
	a = m.M
	if c == 0 {
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if as == 0 {
		goto f
	}
	i = as
	goto F
V:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
Z:
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
aa:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto y
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	e = P
	c = Q
	ap = b + 80
	aq = 2
	goto W
X:
	if c == 0 {
		goto p
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto p
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto f
}
func Fn10207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a0, b, A, l, S, B, T, C, U, D, V, E, W, F, X int32
	var a1, a2, G, Y, H, Z, I, aa, J, ab, K, ac, n, a3, a4, a5 int32
	var a6, a7, ad, L, ae, N, a8, af, ag, O, g, h, a9, ba, bb, bc int32
	var ah, ai, o, aj, bd, be, bf, ak, bg, d, bh, bi, bj, bk, bl, P int32
	var Q, al, am, an, ao, e, c, ap, aq, bm, f, ar, as, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, i, p, aE, aF, q, aG, aH, r int32
	var aI, aJ, s, aK, aL, t, aM, aN, j, u, bn, bo, bp, v, aO, aP int32
	var w, aQ, aR, x, aS, aT, y, aU, aV, z, aW, aX, aY, k int32
	var aZ, bq, br, bs int64
	_, _, _ = a5, bf, bp
	R = 0
	a0 = m.G0
	b = a0 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = R
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aZ
	A = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bs
	if l3 == R {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto q
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 111579
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 27538
	a3 = m.G15
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, n+124398, b+16)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if w == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if x == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if y == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if z == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	aY = m.G1
	Fn10027(m, aY+111465, 345, aY+1596)
	a = m.M
	k = 0
d:
	m.G0 = b + 144
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 111579
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 27538
	bn = m.G15
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, u+124398, b+48)
	a = m.M
	goto b
C:
	j = h + 2
	goto a
D:
	j = h + 3
	goto a
e:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	o = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if o != 0 {
		goto E
	}
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 38938
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, aj+62460, b)
	a = m.M
f:
	aD = m.G1
	Fn10027(m, aD+111465, 345, aD+1596)
	a = m.M
	i = 0
F:
	p = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if p == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if q == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if r == 0 {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aI {
		goto m
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ
	if aJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if s == 0 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if t == 0 {
		k = i
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		k = i
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = i
	goto d
v:
	ad = (1 - l2) & 3
	if ad == 0 {
		O = l2
		goto G
	}
	L = b + 112 + l2<<2
	ae = ad
	N = l2
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a8 == 0 {
		j = N
		goto a
	}
	af = N + 1
	ag = ae + -1
	if ag != 0 {
		L = L + 4
		ae = ag
		N = af
		goto H
	}
	O = af
G:
	if uint32(l2+-2) < 3 {
		goto e
	}
	g = b + 112 + O<<2
	h = O
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a9 == 0 {
		j = h
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ba != 0 {
		goto J
	}
	j = h + 1
	goto a
z:
	a6 = m.G1
	a7 = Fn10147(m, l3, S, b+80, b+112, l2, l, a6+111579)
	a = m.M
	if a7 < 0 {
		goto b
	}
	goto v
q:
	if l2 != 5 {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = K
	goto e
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	a1 = m.G1
	a2 = Fn10147(m, l3, S, b+80, b+112, l2, l, a1+111579)
	a = m.M
	if a2 < 0 {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto v
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	goto r
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	goto s
u:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	goto t
A:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B
	goto u
J:
	bb = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bb == 0 {
		goto C
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bc == 0 {
		goto D
	}
	ah = h + 4
	if ah != 5 {
		g = g + 16
		h = ah
		goto I
	}
	goto e
E:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		d = o
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ak + 1
	bg = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	d = bg
U:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bl = m.G12
	if bk == bl {
		goto V
	}
	e = d
	c = 0
	ap = b + 80 | 4
	aq = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bm = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[87])))
	if f == 0 {
		goto X
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ar + 1
Y:
	as = m.Env.PyObject_Vectorcall(m, e, ap, aq, f)
	a = m.M
	if c == 0 {
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if as == 0 {
		goto f
	}
	i = as
	goto F
V:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
Z:
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
aa:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto y
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	e = P
	c = Q
	ap = b + 80
	aq = 2
	goto W
X:
	if c == 0 {
		goto p
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto p
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto f
}
func Fn10208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a0, b, A, l, S, B, T, C, U, D, V, E, W, F, X int32
	var a1, a2, G, Y, H, Z, I, aa, J, ab, K, ac, n, a3, a4, a5 int32
	var a6, a7, ad, L, ae, N, a8, af, ag, O, g, h, a9, ba, bb, bc int32
	var ah, ai, o, aj, bd, be, bf, ak, bg, d, bh, bi, bj, bk, bl, P int32
	var Q, al, am, an, ao, e, c, ap, aq, bm, f, ar, as, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, i, p, aE, aF, q, aG, aH, r int32
	var aI, aJ, s, aK, aL, t, aM, aN, j, u, bn, bo, bp, v, aO, aP int32
	var w, aQ, aR, x, aS, aT, y, aU, aV, z, aW, aX, aY, k int32
	var aZ, bq, br, bs int64
	_, _, _ = a5, bf, bp
	R = 0
	a0 = m.G0
	b = a0 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = R
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aZ
	A = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bs
	if l3 == R {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto q
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 111036
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 27538
	a3 = m.G15
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, n+124398, b+16)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if w == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if x == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if y == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if z == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	aY = m.G1
	Fn10027(m, aY+110922, 347, aY+1596)
	a = m.M
	k = 0
d:
	m.G0 = b + 144
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 111036
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 27538
	bn = m.G15
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, u+124398, b+48)
	a = m.M
	goto b
C:
	j = h + 2
	goto a
D:
	j = h + 3
	goto a
e:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	o = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if o != 0 {
		goto E
	}
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 38938
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, aj+62460, b)
	a = m.M
f:
	aD = m.G1
	Fn10027(m, aD+110922, 347, aD+1596)
	a = m.M
	i = 0
F:
	p = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if p == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if q == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if r == 0 {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aI {
		goto m
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ
	if aJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if s == 0 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if t == 0 {
		k = i
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		k = i
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = i
	goto d
v:
	ad = (1 - l2) & 3
	if ad == 0 {
		O = l2
		goto G
	}
	L = b + 112 + l2<<2
	ae = ad
	N = l2
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a8 == 0 {
		j = N
		goto a
	}
	af = N + 1
	ag = ae + -1
	if ag != 0 {
		L = L + 4
		ae = ag
		N = af
		goto H
	}
	O = af
G:
	if uint32(l2+-2) < 3 {
		goto e
	}
	g = b + 112 + O<<2
	h = O
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a9 == 0 {
		j = h
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ba != 0 {
		goto J
	}
	j = h + 1
	goto a
z:
	a6 = m.G1
	a7 = Fn10147(m, l3, S, b+80, b+112, l2, l, a6+111036)
	a = m.M
	if a7 < 0 {
		goto b
	}
	goto v
q:
	if l2 != 5 {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = K
	goto e
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	a1 = m.G1
	a2 = Fn10147(m, l3, S, b+80, b+112, l2, l, a1+111036)
	a = m.M
	if a2 < 0 {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto v
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	goto r
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	goto s
u:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	goto t
A:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B
	goto u
J:
	bb = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bb == 0 {
		goto C
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bc == 0 {
		goto D
	}
	ah = h + 4
	if ah != 5 {
		g = g + 16
		h = ah
		goto I
	}
	goto e
E:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		d = o
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ak + 1
	bg = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	d = bg
U:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bl = m.G12
	if bk == bl {
		goto V
	}
	e = d
	c = 0
	ap = b + 80 | 4
	aq = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bm = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[88])))
	if f == 0 {
		goto X
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ar + 1
Y:
	as = m.Env.PyObject_Vectorcall(m, e, ap, aq, f)
	a = m.M
	if c == 0 {
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if as == 0 {
		goto f
	}
	i = as
	goto F
V:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
Z:
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
aa:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto y
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	e = P
	c = Q
	ap = b + 80
	aq = 2
	goto W
X:
	if c == 0 {
		goto p
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto p
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto f
}
func Fn10209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a0, b, A, l, S, B, T, C, U, D, V, E, W, F, X int32
	var a1, a2, G, Y, H, Z, I, aa, J, ab, K, ac, n, a3, a4, a5 int32
	var a6, a7, ad, L, ae, N, a8, af, ag, O, g, h, a9, ba, bb, bc int32
	var ah, ai, o, aj, bd, be, bf, ak, bg, d, bh, bi, bj, bk, bl, P int32
	var Q, al, am, an, ao, e, c, ap, aq, bm, f, ar, as, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, i, p, aE, aF, q, aG, aH, r int32
	var aI, aJ, s, aK, aL, t, aM, aN, j, u, bn, bo, bp, v, aO, aP int32
	var w, aQ, aR, x, aS, aT, y, aU, aV, z, aW, aX, aY, k int32
	var aZ, bq, br, bs int64
	_, _, _ = a5, bf, bp
	R = 0
	a0 = m.G0
	b = a0 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = R
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aZ
	A = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bs
	if l3 == R {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto q
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 110346
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 27538
	a3 = m.G15
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, n+124398, b+16)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if w == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if x == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if y == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if z == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	aY = m.G1
	Fn10027(m, aY+110232, 349, aY+1596)
	a = m.M
	k = 0
d:
	m.G0 = b + 144
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 110346
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 27538
	bn = m.G15
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, u+124398, b+48)
	a = m.M
	goto b
C:
	j = h + 2
	goto a
D:
	j = h + 3
	goto a
e:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	o = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if o != 0 {
		goto E
	}
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 38938
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, aj+62460, b)
	a = m.M
f:
	aD = m.G1
	Fn10027(m, aD+110232, 349, aD+1596)
	a = m.M
	i = 0
F:
	p = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if p == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if q == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if r == 0 {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aI {
		goto m
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ
	if aJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if s == 0 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if t == 0 {
		k = i
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		k = i
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = i
	goto d
v:
	ad = (1 - l2) & 3
	if ad == 0 {
		O = l2
		goto G
	}
	L = b + 112 + l2<<2
	ae = ad
	N = l2
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a8 == 0 {
		j = N
		goto a
	}
	af = N + 1
	ag = ae + -1
	if ag != 0 {
		L = L + 4
		ae = ag
		N = af
		goto H
	}
	O = af
G:
	if uint32(l2+-2) < 3 {
		goto e
	}
	g = b + 112 + O<<2
	h = O
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a9 == 0 {
		j = h
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ba != 0 {
		goto J
	}
	j = h + 1
	goto a
z:
	a6 = m.G1
	a7 = Fn10147(m, l3, S, b+80, b+112, l2, l, a6+110346)
	a = m.M
	if a7 < 0 {
		goto b
	}
	goto v
q:
	if l2 != 5 {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = K
	goto e
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	a1 = m.G1
	a2 = Fn10147(m, l3, S, b+80, b+112, l2, l, a1+110346)
	a = m.M
	if a2 < 0 {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto v
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	goto r
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	goto s
u:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	goto t
A:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B
	goto u
J:
	bb = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bb == 0 {
		goto C
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bc == 0 {
		goto D
	}
	ah = h + 4
	if ah != 5 {
		g = g + 16
		h = ah
		goto I
	}
	goto e
E:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		d = o
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ak + 1
	bg = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	d = bg
U:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bl = m.G12
	if bk == bl {
		goto V
	}
	e = d
	c = 0
	ap = b + 80 | 4
	aq = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bm = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[89])))
	if f == 0 {
		goto X
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ar + 1
Y:
	as = m.Env.PyObject_Vectorcall(m, e, ap, aq, f)
	a = m.M
	if c == 0 {
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if as == 0 {
		goto f
	}
	i = as
	goto F
V:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
Z:
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
aa:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto y
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	e = P
	c = Q
	ap = b + 80
	aq = 2
	goto W
X:
	if c == 0 {
		goto p
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto p
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto f
}
func Fn10210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a0, b, A, l, S, B, T, C, U, D, V, E, W, F, X int32
	var a1, a2, G, Y, H, Z, I, aa, J, ab, K, ac, n, a3, a4, a5 int32
	var a6, a7, ad, L, ae, N, a8, af, ag, O, g, h, a9, ba, bb, bc int32
	var ah, ai, o, aj, bd, be, bf, ak, bg, d, bh, bi, bj, bk, bl, bm int32
	var P, Q, al, am, an, ao, e, c, ap, aq, bn, f, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, i, p, aE, aF, q, aG, aH int32
	var r, aI, aJ, s, aK, aL, t, aM, aN, j, u, bo, bp, bq, v, aO int32
	var aP, w, aQ, aR, x, aS, aT, y, aU, aV, z, aW, aX, aY, k int32
	var aZ, br, bs, bt int64
	_, _, _ = a5, bf, bq
	R = 0
	a0 = m.G0
	b = a0 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = R
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aZ
	A = m.G1
	br = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bt
	if l3 == R {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto q
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 116928
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 27538
	a3 = m.G15
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, n+124398, b+16)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if w == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if x == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if y == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if z == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	aY = m.G1
	Fn10027(m, aY+116814, 352, aY+1596)
	a = m.M
	k = 0
d:
	m.G0 = b + 144
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 116928
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 27538
	bo = m.G15
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, u+124398, b+48)
	a = m.M
	goto b
C:
	j = h + 2
	goto a
D:
	j = h + 3
	goto a
e:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	o = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if o != 0 {
		goto E
	}
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 38938
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, aj+62460, b)
	a = m.M
f:
	aD = m.G1
	Fn10027(m, aD+116814, 352, aD+1596)
	a = m.M
	i = 0
F:
	p = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if p == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if q == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if r == 0 {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aI {
		goto m
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ
	if aJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if s == 0 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if t == 0 {
		k = i
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		k = i
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = i
	goto d
v:
	ad = (1 - l2) & 3
	if ad == 0 {
		O = l2
		goto G
	}
	L = b + 112 + l2<<2
	ae = ad
	N = l2
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a8 == 0 {
		j = N
		goto a
	}
	af = N + 1
	ag = ae + -1
	if ag != 0 {
		L = L + 4
		ae = ag
		N = af
		goto H
	}
	O = af
G:
	if uint32(l2+-2) < 3 {
		goto e
	}
	g = b + 112 + O<<2
	h = O
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a9 == 0 {
		j = h
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ba != 0 {
		goto J
	}
	j = h + 1
	goto a
z:
	a6 = m.G1
	a7 = Fn10147(m, l3, S, b+80, b+112, l2, l, a6+116928)
	a = m.M
	if a7 < 0 {
		goto b
	}
	goto v
q:
	if l2 != 5 {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = K
	goto e
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	a1 = m.G1
	a2 = Fn10147(m, l3, S, b+80, b+112, l2, l, a1+116928)
	a = m.M
	if a2 < 0 {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto v
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	goto r
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	goto s
u:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	goto t
A:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B
	goto u
J:
	bb = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bb == 0 {
		goto C
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bc == 0 {
		goto D
	}
	ah = h + 4
	if ah != 5 {
		g = g + 16
		h = ah
		goto I
	}
	goto e
E:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		d = o
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ak + 1
	bg = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	d = bg
U:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bm = m.G12
	if bl == bm {
		goto V
	}
	e = d
	c = 0
	ap = b + 80 | 4
	aq = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bn = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[90])))
	if f == 0 {
		goto X
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ar + 1
Y:
	as = m.Env.PyObject_Vectorcall(m, e, ap, aq, f)
	a = m.M
	if c == 0 {
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if as == 0 {
		goto f
	}
	i = as
	goto F
V:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
Z:
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
aa:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto y
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	e = P
	c = Q
	ap = b + 80
	aq = 2
	goto W
X:
	if c == 0 {
		goto p
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto p
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto f
}
