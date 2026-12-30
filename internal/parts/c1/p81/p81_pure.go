//go:build !arm64 && !amd64

package p81

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p80"
	"unsafe"
)

func Fn1911(m *base.Module, l0 int32) {
	a := m.M
	var bB, bC, bD, bE, bF, bG, bH, b, X, Y, c, Z, aa, d, ab, ac int32
	var e, ad, ae, f, af, ag, g, ah, ai, h, aj, ak, i, al, am, j int32
	var an, ao, k, ap, aq, l, ar, as, n, at, au, o, av, aw, p, ax int32
	var ay, q, az, aA, r, aB, aC, s, aD, aE, t, aF, aG, u, aH, aI int32
	var v, aJ, aK, w, aL, aM, x, aN, aO, y, aP, aQ, z, aR, aS, A int32
	var aT, aU, B, aV, aW, C, aX, aY, D, aZ, a0, E, a1, a2, F, a3 int32
	var a4, G, a5, a6, H, a7, a8, I, a9, ba, J, bb, bc, K, bd, be int32
	var L, bf, bg, N, bh, bi, O, bj, bk, P, bl, bm, Q, bn, bo, R int32
	var bp, bq, S, br, bs, T, bt, bu, U, bv, bw, V, bx, by, bI, bz int32
	var W, bJ, bA, bK int32
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+196))
	if bC == 0 {
		goto a
	}
	bD = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if bD != 0 {
		goto a
	}
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+24))
	if bG != bE+873 {
		goto a
	}
	bH = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if bH != 0 {
		goto U
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < X {
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	if Y != 0 {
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
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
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
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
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
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto e
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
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
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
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
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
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
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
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
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	if am != 0 {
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
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	if ao != 0 {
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
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		goto k
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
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
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto l
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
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
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		goto m
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au != 0 {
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
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto n
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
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
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		goto o
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	if ay != 0 {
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
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		goto p
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aA
	if aA != 0 {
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
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto q
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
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
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto r
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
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
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		goto s
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aG != 0 {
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
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aH {
		goto t
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aI
	if aI != 0 {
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
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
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
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto v
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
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
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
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
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto x
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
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
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto y
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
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
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto z
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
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
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto A
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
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
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		goto B
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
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
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aZ {
		goto C
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a0
	if a0 != 0 {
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
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a1 {
		goto D
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a2
	if a2 != 0 {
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
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a3 {
		goto E
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a4
	if a4 != 0 {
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
	a5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a5 {
		goto F
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a6
	if a6 != 0 {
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
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a7 {
		goto G
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a8
	if a8 != 0 {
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
	a9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a9 {
		goto H
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ba
	if ba != 0 {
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
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bb {
		goto I
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bc
	if bc != 0 {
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
	bd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bd {
		goto J
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = be
	if be != 0 {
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
	bf = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bf {
		goto K
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bg
	if bg != 0 {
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
	bh = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bh {
		goto L
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bi
	if bi != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
L:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if O == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 0
	bj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bj {
		goto M
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bk
	if bk != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
M:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if P == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = 0
	bl = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bl {
		goto N
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bm
	if bm != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
N:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if Q == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 0
	bn = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bn {
		goto O
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bo
	if bo != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
O:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if R == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = 0
	bp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bp {
		goto P
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bq
	if bq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
P:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if S == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = 0
	br = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < br {
		goto Q
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bs
	if bs != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Q:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if T == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = 0
	bt = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bt {
		goto R
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bu
	if bu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
R:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if U == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = 0
	bv = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bv {
		goto S
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bw
	if bw != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
S:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if V == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bx {
		goto T
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = by
	if by != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
T:
	bI = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[0])))
	if 7 < W {
		goto V
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	if bJ != 196 {
		goto V
	}
	bA = m.G1
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[0]))) = W + 1
	*(*int32)(unsafe.Add(a, uint32(bA+826084+W<<2+3644))) = l0
	return
U:
	return
V:
	bK = *(*int32)(unsafe.Add(a, uint32(bz)+160))
	m.T0[bK].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto U
}
func Fn2419(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b4, b, b5, i, b6, au, b7, b8, b9, ca, cb, cc, cd, ce, av, cf int32
	var cg, aw, ax, ay, ch, aa, ci, v, az, aA, cj, ck, cl, aB, f, cm int32
	var aC, ab, cn, aD, co, cp, r, aE, cq, cr, ac, ad, aF, aG, aH, aI int32
	var w, aJ, aK, s, d, aL, aM, aN, aO, aP, aQ, O, cs, ct, cu, cv int32
	var aR, aS, aT, aU, cw, aV, cx, ae, cy, x, aW, aX, cz, cA, cB, aY int32
	var cC, af, cD, y, aZ, a0, cE, cF, cG, a1, a2, a3, e, h, cH, a4 int32
	var ag, cI, a5, cJ, cK, j, a6, a7, cL, cM, cN, a8, a9, cO, ba, ah int32
	var cP, bb, cQ, cR, k, cS, cT, ai, aj, bc, bd, be, bf, l, t, bg int32
	var bh, cU, cV, n, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int32
	var P, bu, bv, bw, bx, by, g, cW, bz, ak, cX, bA, cY, cZ, o, c0 int32
	var c1, al, am, bB, bC, bD, bE, p, bF, u, bG, c2, c3, q, bH, bI int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, an, bR, bS, bT, ao, ap, aq, ar int32
	var as, z, A, B, C, D, bU, bV, E, F, G, H, Q, R, S, T int32
	var bW, bX, I, J, K, U, V, W, bY, bZ, L, N, X, Y, b0, b1 int32
	var c, at, c4, b2, Z, b3 int32
	b4 = m.G0
	b = b4 - 16
	m.G0 = b
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if b5 != 0 {
		b3 = 0
		goto G
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b6 = m.G5
	if l2 == b6 {
		goto H
	}
	au = 11
	if l2 == 0 {
		c = au
		goto a
	}
	b7 = m.G1
	b8 = m.G10
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	m.Env.PyErr_SetString(m, b9, b7+56311)
	a = m.M
	c = au
a:
	at = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if c4 == at {
		Z = at
		goto c
	}
	b2 = m.G1
	Fn2425(m)
	a = m.M
	Fn2318(m, b2+36797, c, b2+1651)
	a = m.M
	Z = at
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2328(m, l0)
	a = m.M
	b3 = Z
G:
	m.G0 = b + 16
	return b3
H:
	ca = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[1])))
	cd = m.Env.PyObject_GetOptionalAttr(m, cb, cc, b)
	a = m.M
	if cd != 0 {
		goto I
	}
	ce = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < av {
		goto J
	}
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(cf))) = av + 1
J:
	cg = m.G5
	ax = cg
K:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ax
	ay = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[2])))
	aa = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[3])))
	ci = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, ch, aa, ci)
	a = m.M
	if v == 0 {
		goto L
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		f = v
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = az + 1
	f = v
k:
	cm = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[4])))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if aD == 0 {
		goto M
	}
	co = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, ab, aC)
	a = m.M
	r = co
N:
	if r != 0 {
		goto O
	}
	aE = 0
	Q = f
	R = 13
	S = aE
	T = aE
P:
	bW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bW {
		I = R
		J = S
		K = T
		goto d
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bX
	if bX != 0 {
		I = R
		J = S
		K = T
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	I = R
	J = S
	K = T
d:
	if J == 0 {
		L = I
		N = K
		goto e
	}
	U = I
	V = J
	W = K
Q:
	bY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bY {
		L = U
		N = W
		goto e
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bZ
	if bZ != 0 {
		L = U
		N = W
		goto e
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	L = U
	N = W
e:
	if N == 0 {
		c = L
		goto a
	}
	X = L
	Y = N
R:
	b0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b0 {
		c = X
		goto a
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b1
	if b1 != 0 {
		c = X
		goto a
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	c = X
	goto a
I:
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	if aw != 0 {
		ax = aw
		goto K
	}
	c = 12
	goto a
L:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto l
	}
	cj = m.G15
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, aA, ck)
	a = m.M
	if cl != 0 {
		goto S
	}
	c = 13
	goto a
l:
	aB = Fn2359(m, aa)
	a = m.M
	if aB != 0 {
		f = aB
		goto k
	}
	c = 13
	goto a
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
M:
	cp = m.Env.PyObject_GetAttr(m, ab, aC)
	a = m.M
	r = cp
	goto N
O:
	cq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cr = m.G21
	if cq == cr {
		goto T
	}
	w = f
	aJ = -2147483647
	aK = b + 4
	s = 0
U:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	d = Fn2344(m, w, aK, aJ)
	a = m.M
	if s == 0 {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aL {
		goto f
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aM
	if aM != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	aN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aN {
		goto m
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aO
	if aO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aP {
		goto n
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aQ
	if aQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	O = 13
	if d == 0 {
		c = O
		goto a
	}
	cs = m.G12
	if d == cs {
		goto o
	}
	ct = m.G11
	if d == ct {
		goto o
	}
	cu = m.G5
	if d != cu {
		goto V
	}
o:
	cv = m.G12
	aS = base.B2i32(d == cv)
W:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto p
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	cw = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[2])))
	if aS != 0 {
		goto X
	}
	cx = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[7])))
	cy = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, aV, ae, cy)
	a = m.M
	if x == 0 {
		goto Y
	}
	aW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aW {
		g = x
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aW + 1
	g = x
q:
	cW = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[4])))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if bA == 0 {
		goto Z
	}
	cY = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, ak, bz)
	a = m.M
	o = cY
aa:
	if o != 0 {
		goto ab
	}
	U = 14
	V = g
	W = 0
	goto Q
T:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aF {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aF + 1
ac:
	aG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aG {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aG + 1
ad:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto r
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	w = ac
	aJ = 2
	aK = b
	s = ad
	goto U
b:
	if E == 0 {
		I = F
		J = G
		K = H
		goto d
	}
	Q = E
	R = F
	S = G
	T = H
	goto P
g:
	bU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bU {
		E = z
		F = A
		G = B
		H = D
		goto b
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bV
	if bV != 0 {
		E = z
		F = A
		G = B
		H = D
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	E = z
	F = A
	G = B
	H = D
	goto b
s:
	if ar == 0 {
		E = ao
		F = ap
		G = aq
		H = as
		goto b
	}
	z = ao
	A = ap
	B = aq
	C = ar
	D = as
	goto g
h:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h != 0 {
		goto ae
	}
	X = 16
	Y = e
	goto R
af:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		c = O
		goto a
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		c = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = O
	goto a
V:
	aR = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aR < 0 {
		goto af
	}
	aS = aR
	goto W
X:
	cC = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[5])))
	cD = *(*int32)(unsafe.Add(a, uint32(af)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, aV, af, cD)
	a = m.M
	if y == 0 {
		goto ag
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aZ {
		e = y
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ + 1
	e = y
	goto h
Y:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto t
	}
	cz = m.G15
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_GivenExceptionMatches(m, aX, cA)
	a = m.M
	if cB != 0 {
		goto ah
	}
	c = 14
	goto a
t:
	aY = Fn2359(m, ae)
	a = m.M
	if aY != 0 {
		g = aY
		goto q
	}
	c = 14
	goto a
ah:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
ag:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto u
	}
	cE = m.G15
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_GivenExceptionMatches(m, a0, cF)
	a = m.M
	if cG != 0 {
		goto ai
	}
	c = 15
	goto a
u:
	a1 = Fn2359(m, af)
	a = m.M
	if a1 != 0 {
		e = a1
		goto h
	}
	c = 15
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
ae:
	cH = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[6])))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if a5 == 0 {
		goto aj
	}
	cJ = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, ag, a4)
	a = m.M
	j = cJ
ak:
	a6 = 16
	if j == 0 {
		goto v
	}
	a7 = 0
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[6])))
	cN = m.Env.PyDict_SetItem(m, h, cM, j)
	a = m.M
	if cN < a7 {
		z = j
		A = a6
		B = a7
		C = h
		D = e
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a8 {
		goto w
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a9
	if a9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	cO = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[4])))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cP)+72))
	if bb == 0 {
		goto al
	}
	cQ = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, ah, ba)
	a = m.M
	k = cQ
am:
	if k == 0 {
		goto v
	}
	cS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cT = m.G21
	if cS == cT {
		goto an
	}
	l = 0
	t = e
	bg = b | 4
	bh = -2147483647
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	cU = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cU
	cV = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[8])))
	if n == 0 {
		bu = k
		bv = l
		bw = h
		bx = t
		goto ap
	}
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bi + 1
aq:
	bj = m.Env.PyObject_Vectorcall(m, t, bg, bh, n)
	a = m.M
	if l == 0 {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bk {
		goto i
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bl
	if bl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bm {
		goto x
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bn
	if bn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	bo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bo {
		goto y
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bp
	if bp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	bq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bq {
		goto z
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = br
	if br != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	bs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bs {
		goto A
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bt
	if bt != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
A:
	if bj != 0 {
		Z = bj
		goto c
	}
	P = 0
	bu = P
	bv = P
	bw = P
	bx = P
ap:
	ao = bu
	ap = 15
	aq = bv
	ar = bw
	as = bx
	goto s
aj:
	cK = m.Env.PyObject_GetAttr(m, ag, a4)
	a = m.M
	j = cK
	goto ak
v:
	by = 0
	z = by
	A = a6
	B = by
	C = h
	D = e
	goto g
al:
	cR = m.Env.PyObject_GetAttr(m, ah, ba)
	a = m.M
	k = cR
	goto am
an:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bc {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bc + 1
ar:
	bd = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bd {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bd + 1
as:
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < be {
		goto B
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bf
	if bf != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	l = aj
	t = ai
	bg = b
	bh = 2
	goto ao
Z:
	cZ = m.Env.PyObject_GetAttr(m, ak, bz)
	a = m.M
	o = cZ
	goto aa
ab:
	c0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c1 = m.G21
	if c0 == c1 {
		goto at
	}
	p = 0
	bF = b + 4
	u = g
	bG = -2147483648
au:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	c2 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c2
	c3 = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[8])))
	if q == 0 {
		bR = p
		bS = u
		bT = o
		goto av
	}
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bH {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bH + 1
aw:
	bI = m.Env.PyObject_Vectorcall(m, u, bF, bG, q)
	a = m.M
	if p == 0 {
		goto j
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bJ {
		goto j
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bK
	if bK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	bL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bL {
		goto C
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bM
	if bM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	bN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bN {
		goto D
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bO
	if bO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	bP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bP {
		goto E
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bQ
	if bQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	if bI != 0 {
		Z = bI
		goto c
	}
	an = 0
	bR = an
	bS = an
	bT = an
av:
	ao = bR
	ap = 14
	aq = bS
	ar = bT
	as = 0
	goto s
at:
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	am = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bB {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bB + 1
ax:
	bC = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bC {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bC + 1
ay:
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bD {
		goto F
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bE
	if bE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	p = am
	bF = b
	u = al
	bG = 1
	goto au
}
func Fn3577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, bt, b, K, L, N, V, bu, bv, W, bw, X, bx, Y, f, Z int32
	var by, aa, bz, ab, O, ac, bA, ad, bB, ae, P, bC, Q, af, bD, bE int32
	var bF, bG, bH, R, bI, bJ, bK, bL, v, bM, bN, bO, w, bP, bQ, bR int32
	var x, ag, ah, y, ai, aj, z, ak, al, A, am, an, B, ao, ap, aq int32
	var ar, c, bS, S, bT, o, as, at, bU, bV, bW, au, g, bX, bY, C int32
	var j, av, aw, ax, ay, bZ, az, T, b0, aA, k, p, q, aB, aC, aD int32
	var l, aE, aF, aG, aH, aI, aJ, b1, aK, b2, aL, b3, b4, aM, aN, aO int32
	var b5, b6, b7, b8, aP, aQ, aR, aS, aT, b9, aU, ca, aV, cb, cc, i int32
	var cd, aW, ce, aX, cf, cg, h, aY, aZ, r, d, ch, a0, ci, a1, cj int32
	var ck, a2, a3, a4, cl, a5, cm, a6, cn, co, a7, a8, a9, ba, s, t int32
	var bb, bc, D, E, bd, be, bf, bg, e, bh, n, F, bi, bj, G, bk int32
	var bl, H, bm, bn, I, bo, bp, J, bq, br, u int32
	var bs, cp, cq, cr int64
	_, _, _, _ = bH, bL, bO, bR
	U = 0
	bt = m.G0
	b = bt - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = U
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bs
	K = m.G1
	cp = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cr
	if l3 == U {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto b
	}
	if L == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v + 95378
	bM = m.G10
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, v+94797, b+16)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if y == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if z == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if A == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if B == 0 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ao {
		goto i
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ap
	if ap != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	aq = m.G1
	Fn3473(m, aq+73430, 72, aq+2666)
	a = m.M
	u = 0
e:
	m.G0 = b + 160
	return u
H:
	ar = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bS = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[13])))
	S = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[14])))
	bT = *(*int32)(unsafe.Add(a, uint32(S)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bS, S, bT)
	a = m.M
	if o == 0 {
		goto I
	}
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < as {
		g = o
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = as + 1
	g = o
r:
	bX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bY = m.G21
	if bX != bY {
		goto J
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+8))
	j = *(*int32)(unsafe.Add(a, uint32(g)+12))
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = av + 1
K:
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aw {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aw + 1
L:
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto s
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	bZ = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[15])))
	if az == 0 {
		goto M
	}
	k = az
	p = C
	q = j
	aB = b + 96
	aC = 1
N:
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aD + 1
O:
	l = m.Env.PyObject_Vectorcall(m, p, aB, aC, k)
	a = m.M
	if q == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		goto j
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aF
	if aF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		goto t
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	if aH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aI {
		goto u
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ
	if aJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	if l != 0 {
		goto P
	}
	e = 80
a:
	bh = m.G1
	Fn3473(m, bh+73430, e, bh+2666)
	a = m.M
	n = 0
v:
	F = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if F == 0 {
		goto k
	}
	bi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bi {
		goto k
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bj
	if bj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if G == 0 {
		goto l
	}
	bk = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bk {
		goto l
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bl
	if bl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if H == 0 {
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bm {
		goto m
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bn
	if bn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	I = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if I == 0 {
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bo {
		goto n
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bp
	if bp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	J = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if J == 0 {
		u = n
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bq {
		u = n
		goto e
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = br
	if br != 0 {
		u = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	u = n
	goto e
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if x == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ag {
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ah
	if ah != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
Q:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w + 95378
	bP = m.G10
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, w+94797, b+48)
	a = m.M
	goto b
p:
	if l2 != 1 {
		goto G
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 74495
	bI = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bI
	bJ = m.G10
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, R+84514, b)
	a = m.M
	goto b
q:
	bu = m.G1
	bv = Fn3578(m, l3, l1+l2<<2, b+96, b+128, l2, L, bu+74495)
	a = m.M
	if bv < 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if W != 0 {
		f = W
		goto R
	}
	bw = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < X {
		goto S
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = X + 1
S:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Y
	f = Y
R:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if Z != 0 {
		O = Z
		goto T
	}
	by = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < aa {
		goto U
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = aa + 1
U:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ab
	O = ab
T:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ac != 0 {
		P = ac
		goto V
	}
	bA = m.G12
	ad = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ad {
		goto W
	}
	bB = m.G12
	*(*int32)(unsafe.Add(a, uint32(bB))) = ad + 1
W:
	ae = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ae
	P = ae
V:
	if l2 != 0 {
		goto X
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bC == 0 {
		goto Q
	}
X:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if Q != 0 {
		goto H
	}
	af = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bE
	bF = m.G10
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, af+84514, b+80)
	a = m.M
	goto b
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < V {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = V + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = N
	goto q
I:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto w
	}
	bU = m.G15
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_GivenExceptionMatches(m, at, bV)
	a = m.M
	if bW != 0 {
		goto Z
	}
	e = 80
	goto a
w:
	au = Fn3476(m, S)
	a = m.M
	if au != 0 {
		g = au
		goto r
	}
	e = 80
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
x:
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	e = bg
	goto a
y:
	bd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bd {
		e = E
		goto a
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = be
	if be != 0 {
		e = E
		goto a
	}
	bf = D
	bg = E
	goto x
o:
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bb {
		e = t
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bc
	if bc != 0 {
		e = t
		goto a
	}
	bf = s
	bg = t
	goto x
z:
	if aS == 0 {
		goto aa
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aT + 1
	d = f
c:
	ch = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[16])))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(ci)+76))
	if a1 == 0 {
		goto ab
	}
	cj = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, c, a0, d)
	a = m.M
	a2 = cj
ac:
	if 0 <= a2 {
		goto ad
	}
	D = d
	E = 81
	goto y
ae:
	s = g
	t = 80
	goto o
M:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		goto A
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	if aR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	s = C
	t = 80
	goto o
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	b0 = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[15])))
	if aA == T {
		goto ae
	}
	k = aA
	p = g
	q = T
	aB = b + 100
	aC = -2147483648
	goto N
P:
	b1 = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[17])))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(b2)+76))
	if aL == 0 {
		goto af
	}
	b3 = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, c, aK, l)
	a = m.M
	aM = b3
ag:
	if 0 <= aM {
		goto ah
	}
	D = l
	E = 80
	goto y
af:
	b4 = m.Env.PyObject_SetAttr(m, c, aK, l)
	a = m.M
	aM = b4
	goto ag
ah:
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	b5 = m.G12
	if f == b5 {
		goto C
	}
	b6 = m.G11
	if f == b6 {
		goto C
	}
	b7 = m.G5
	if f != b7 {
		goto ai
	}
C:
	b8 = m.G12
	aS = base.B2i32(f == b8)
	goto z
ai:
	aP = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aP {
		aS = aP
		goto z
	}
	e = 81
	goto a
aa:
	b9 = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[18])))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aV == 0 {
		goto aj
	}
	cb = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, c, aU)
	a = m.M
	i = cb
ak:
	if i != 0 {
		goto al
	}
	e = 81
	goto a
aj:
	cc = m.Env.PyObject_GetAttr(m, c, aU)
	a = m.M
	i = cc
	goto ak
al:
	cd = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[19])))
	ce = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aX == 0 {
		goto am
	}
	cf = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, i, aW)
	a = m.M
	h = cf
an:
	if h != 0 {
		goto ao
	}
	s = i
	t = 81
	goto o
am:
	cg = m.Env.PyObject_GetAttr(m, i, aW)
	a = m.M
	h = cg
	goto an
ao:
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		goto D
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	if aZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		d = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = r + 1
	if r == 1073741823 {
		d = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	if r != 0 {
		d = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = h
	goto c
ab:
	ck = m.Env.PyObject_SetAttr(m, c, a0, d)
	a = m.M
	a2 = ck
	goto ac
ad:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		goto E
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	if a4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	cl = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[20])))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cm)+76))
	if a6 == 0 {
		goto ap
	}
	cn = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, c, a5, P)
	a = m.M
	a7 = cn
aq:
	if 0 <= a7 {
		goto ar
	}
	e = 82
	goto a
ap:
	co = m.Env.PyObject_SetAttr(m, c, a5, P)
	a = m.M
	a7 = co
	goto aq
ar:
	a8 = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < a9 {
		n = a8
		goto v
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = a9 + 1
	n = ba
	goto v
}
func Fn3586(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bU, b, bV, e, bW, ak, bX, bY, bZ, b0, al, U, b1, am, b2, b3 int32
	var g, an, ao, ap, b4, b5, aq, ar, V, as, at, au, av, b6, W, b7 int32
	var u, aw, ax, b8, b9, ca, ay, i, cb, cc, X, Y, az, aA, aB, aC int32
	var v, aD, s, aE, cd, d, aF, aG, aH, aI, aJ, ce, cf, aK, aL, H int32
	var aM, cg, aN, Z, aO, aP, w, ch, ci, cj, ck, aQ, aR, aS, cl, cm int32
	var cn, I, aT, aa, aU, aV, aW, ab, x, y, aX, aY, f, aZ, a0, co int32
	var ac, j, z, cp, cq, a1, a2, a3, a4, a5, A, B, C, cr, cs, ct int32
	var cu, a6, a7, D, cv, cw, cx, cy, a8, a9, E, cz, cA, cB, cC, ba int32
	var bb, cD, cE, k, cF, bc, ad, cG, bd, cH, cI, h, cJ, cK, cL, cM int32
	var be, cN, cO, ae, af, bf, bg, bh, bi, t, bj, bk, J, cP, cQ, cR int32
	var l, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, K, bx, ag int32
	var cS, cT, F, L, ah, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, cU int32
	var bI, bJ, cV, cW, cX, N, O, P, ai, Q, R, S, T, bK, bL, n int32
	var o, p, bM, bN, bO, bP, q, r, bQ, bR, c, aj, cY, bS, G, bT int32
	_, _, _ = ck, cn, cX
	bU = m.G0
	b = bU - 64
	m.G0 = b
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bV != 0 {
		bT = 0
		goto F
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bW = m.G5
	if l2 == bW {
		goto G
	}
	ak = 94
	if l2 == 0 {
		c = ak
		goto a
	}
	bX = m.G1
	bY = m.G10
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	m.Env.PyErr_SetString(m, bZ, bX+56311)
	a = m.M
	c = ak
a:
	aj = 0
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cY == aj {
		G = aj
		goto c
	}
	bS = m.G1
	Fn3590(m)
	a = m.M
	Fn3473(m, bS+82336, c, bS+2666)
	a = m.M
	G = aj
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3485(m, l0)
	a = m.M
	bT = G
F:
	m.G0 = b + 64
	return bT
G:
	b0 = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[21])))
	U = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	am = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if am == 0 {
		goto H
	}
	b2 = m.T0[am].(func(*base.Module, int32, int32) int32)(m, U, al)
	a = m.M
	g = b2
I:
	an = 97
	if g == 0 {
		c = an
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ao + 1
J:
	ap = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	aq = m.Env.PyObject_VectorcallMethod(m, b5, b+52, int32(-2147483646), int32(0))
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto f
	}
	V = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		at = V
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto f
	}
	at = as
K:
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	if aq == 0 {
		c = an
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aq
	av = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[13])))
	W = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[24])))
	b7 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, b6, W, b7)
	a = m.M
	if u == 0 {
		goto L
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		i = u
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aw + 1
	i = u
k:
	cb = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cc = m.G21
	if cb == cc {
		goto M
	}
	v = i
	aD = b + 56
	s = 0
	aE = -2147483647
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	cd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cd
	d = Fn3477(m, v, aD, aE)
	a = m.M
	if s == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto l
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	if d != 0 {
		goto O
	}
	c = 98
	goto a
H:
	b3 = m.Env.PyObject_GetAttr(m, U, al)
	a = m.M
	g = b3
	goto I
L:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto m
	}
	b8 = m.G15
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_GivenExceptionMatches(m, ax, b9)
	a = m.M
	if ca != 0 {
		goto P
	}
	c = 98
	goto a
m:
	ay = Fn3476(m, W)
	a = m.M
	if ay != 0 {
		i = ay
		goto k
	}
	c = 98
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
M:
	X = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	az = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < az {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = az + 1
Q:
	aA = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aA {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aA + 1
R:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto n
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	v = X
	aD = b + 52
	s = Y
	aE = 2
	goto N
O:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ce = m.G31
	if aJ == ce {
		goto S
	}
	cf = m.G30
	if aJ != cf {
		goto T
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aK != 2 {
		w = aK
		goto o
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aM {
		aN = aL
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aM + 1
	cg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = cg
U:
	Z = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aO <= 1073741823 {
		aV = H
		aW = aO
		ab = Z
		goto p
	}
	x = H
	y = Z
q:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		A = x
		B = y
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY == 0 {
		a3 = x
		a4 = d
		a5 = y
		goto r
	}
	A = x
	B = y
d:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = A
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cr = m.G12
	if C == cr {
		goto s
	}
	cs = m.G11
	if C == cs {
		goto s
	}
	ct = m.G5
	if C != ct {
		goto V
	}
s:
	cu = m.G12
	a7 = base.B2i32(C == cu)
W:
	if a7 == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cv = m.G12
	if D == cv {
		goto t
	}
	cw = m.G11
	if D == cw {
		goto t
	}
	cx = m.G5
	if D != cx {
		goto X
	}
t:
	cy = m.G12
	a9 = base.B2i32(D == cy)
Y:
	if a9 == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cz = m.G12
	if E == cz {
		goto u
	}
	cA = m.G11
	if E == cA {
		goto u
	}
	cB = m.G5
	if E != cB {
		goto Z
	}
u:
	cC = m.G12
	bb = base.B2i32(E == cC)
aa:
	if bb == 0 {
		goto h
	}
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[25])))
	k = Fn3467(m, cE)
	a = m.M
	if k != 0 {
		goto ab
	}
	c = 104
	goto a
b:
	bQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bQ {
		c = r
		goto a
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bR
	if bR != 0 {
		c = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	c = r
	goto a
e:
	if o == 0 {
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bM {
		goto i
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bN
	if bN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	if p == 0 {
		c = n
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bO {
		c = n
		goto a
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bP
	if bP != 0 {
		c = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c = n
	goto a
v:
	bK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bK {
		n = R
		o = S
		p = T
		goto e
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bL
	if bL != 0 {
		n = R
		o = S
		p = T
		goto e
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	n = R
	o = S
	p = T
	goto e
j:
	ai = 0
	if N == ai {
		n = O
		o = P
		p = ai
		goto e
	}
	Q = N
	R = O
	S = P
	T = ai
	goto v
w:
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bE {
		goto x
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bF
	if bF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	bG = 98
	bH = 0
	cU = Fn3589(m)
	a = m.M
	if cU != 0 {
		N = j
		O = bG
		P = bH
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bD
	bI = m.G1
	if j != 0 {
		goto ac
	}
	bJ = 24961
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bI + bJ
	cV = m.G24
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, bI+48057, b+32)
	a = m.M
	N = j
	O = bG
	P = bH
	goto j
r:
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	A = a3
	B = a5
	goto d
T:
	f = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if f != 0 {
		goto ae
	}
	q = d
	r = 98
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(ab))) = aW + 1
	x = aV
	y = ab
	goto q
af:
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aT {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aT + 1
ag:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741824 <= aU {
		x = I
		y = aa
		goto q
	}
	aV = I
	aW = aU
	ab = aa
	goto p
o:
	if w < 3 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	ch = m.G1
	ci = m.G24
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, ch+94881, b)
	a = m.M
	q = d
	r = 98
	goto b
S:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aP == 2 {
		goto af
	}
	w = aP
	goto o
ah:
	aQ = 98
	if w < 0 {
		q = d
		r = aQ
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	aR = m.G1
	if w == 1 {
		goto ai
	}
	aS = 24961
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aR + aS
	cl = m.G24
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, aR+48057, b+16)
	a = m.M
	q = d
	r = aQ
	goto b
ai:
	aS = 95378
	goto aj
ae:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		goto y
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	if a0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	co = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(co)+112))
	j = m.T0[ac].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if j == 0 {
		bD = 0
		goto w
	}
	z = m.T0[ac].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if z == 0 {
		bD = 1
		goto w
	}
	cp = m.T0[ac].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	cq = Fn3588(m, cp, 2)
	a = m.M
	if !(0 <= cq) {
		Q = j
		R = 98
		S = z
		T = f
		goto v
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a1 {
		A = j
		B = z
		goto d
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	if a2 != 0 {
		A = j
		B = z
		goto d
	}
	a3 = j
	a4 = f
	a5 = z
	goto r
V:
	a6 = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if 0 <= a6 {
		a7 = a6
		goto W
	}
	c = 99
	goto a
z:
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto A
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bw
	if bw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if bu == 0 {
		goto ak
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bx {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bx + 1
al:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[26])))
	F = m.Env.PyObject_VectorcallMethod(m, cT, b+52, int32(-2147483647), ag)
	a = m.M
	Fn3455(m, K)
	a = m.M
	L = 101
	if F == ag {
		c = L
		goto a
	}
	ah = 0
	Fn3505(m, F, ah, ah, ah)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < by {
		c = L
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bz
	if bz != 0 {
		c = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	c = L
	goto a
ab:
	cN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cO = m.G21
	if cN == cO {
		goto am
	}
	t = k
	bj = b + 56
	bk = -2147483648
	J = 0
an:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	cP = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cQ
	cR = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[27])))
	if l == 0 {
		bs = t
		bt = J
		goto ao
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bl {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bl + 1
ap:
	bm = m.Env.PyObject_Vectorcall(m, t, bj, bk, l)
	a = m.M
	Fn3455(m, J)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bn {
		goto B
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bo
	if bo != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	bp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bp {
		goto C
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bq
	if bq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	if bm != 0 {
		G = bm
		goto c
	}
	br = 0
	bs = br
	bt = br
ao:
	N = bs
	O = 104
	P = bt
	goto j
h:
	cF = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[20])))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cG = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if bd == 0 {
		goto aq
	}
	cH = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, ad, bc)
	a = m.M
	h = cH
ar:
	if h != 0 {
		goto as
	}
	c = 100
	goto a
X:
	a8 = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if 0 <= a8 {
		a9 = a8
		goto Y
	}
	c = 99
	goto a
Z:
	ba = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if 0 <= ba {
		bb = ba
		goto aa
	}
	c = 99
	goto a
aq:
	cI = m.Env.PyObject_GetAttr(m, ad, bc)
	a = m.M
	h = cI
	goto ar
as:
	cJ = m.G12
	if h == cJ {
		goto D
	}
	cK = m.G11
	if h == cK {
		goto D
	}
	cL = m.G5
	if h != cL {
		goto at
	}
D:
	cM = m.G12
	bu = base.B2i32(h == cM)
	goto z
at:
	be = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= be {
		bu = be
		goto z
	}
	q = h
	r = 100
	goto b
am:
	ae = *(*int32)(unsafe.Add(a, uint32(k)+8))
	af = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bf {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bf + 1
au:
	bg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bg {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bg + 1
av:
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bh {
		goto E
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bi
	if bi != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	t = ae
	bj = b + 52
	bk = 1
	J = af
	goto an
ak:
	bA = m.G5
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < bB {
		G = bA
		goto c
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = bB + 1
	G = bC
	goto c
ac:
	bJ = 95378
	goto ad
}
func Fn3859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, bt, b, K, L, N, V, bu, bv, W, bw, X, bx, Y, f, Z int32
	var by, aa, bz, ab, O, ac, bA, ad, bB, ae, P, bC, Q, af, bD, bE int32
	var bF, bG, bH, R, bI, bJ, bK, bL, v, bM, bN, bO, w, bP, bQ, bR int32
	var x, ag, ah, y, ai, aj, z, ak, al, A, am, an, B, ao, ap, aq int32
	var ar, c, bS, S, bT, o, as, at, bU, bV, bW, au, g, bX, bY, C int32
	var j, av, aw, ax, ay, bZ, az, T, b0, aA, k, p, q, aB, aC, aD int32
	var l, aE, aF, aG, aH, aI, aJ, b1, aK, b2, aL, b3, b4, aM, aN, aO int32
	var b5, b6, b7, b8, aP, aQ, aR, aS, aT, b9, aU, ca, aV, cb, cc, i int32
	var cd, aW, ce, aX, cf, cg, h, aY, aZ, r, d, ch, a0, ci, a1, cj int32
	var ck, a2, a3, a4, cl, a5, cm, a6, cn, co, a7, a8, a9, ba, s, t int32
	var bb, bc, D, E, bd, be, bf, bg, e, bh, n, F, bi, bj, G, bk int32
	var bl, H, bm, bn, I, bo, bp, J, bq, br, u int32
	var bs, cp, cq, cr int64
	_, _, _, _ = bH, bL, bO, bR
	U = 0
	bt = m.G0
	b = bt - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = U
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bs
	K = m.G1
	cp = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cr
	if l3 == U {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto b
	}
	if L == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v + 95378
	bM = m.G10
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, v+94797, b+16)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if y == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if z == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if A == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if B == 0 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ao {
		goto i
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ap
	if ap != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	aq = m.G1
	Fn3773(m, aq+70348, 22, aq+2865)
	a = m.M
	u = 0
e:
	m.G0 = b + 160
	return u
H:
	ar = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bS = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[32])))
	S = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[33])))
	bT = *(*int32)(unsafe.Add(a, uint32(S)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bS, S, bT)
	a = m.M
	if o == 0 {
		goto I
	}
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < as {
		g = o
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = as + 1
	g = o
r:
	bX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bY = m.G21
	if bX != bY {
		goto J
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+8))
	j = *(*int32)(unsafe.Add(a, uint32(g)+12))
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = av + 1
K:
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aw {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aw + 1
L:
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto s
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	bZ = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[34])))
	if az == 0 {
		goto M
	}
	k = az
	p = C
	q = j
	aB = b + 96
	aC = 1
N:
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aD + 1
O:
	l = m.Env.PyObject_Vectorcall(m, p, aB, aC, k)
	a = m.M
	if q == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		goto j
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aF
	if aF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		goto t
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	if aH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aI {
		goto u
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ
	if aJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	if l != 0 {
		goto P
	}
	e = 74
a:
	bh = m.G1
	Fn3773(m, bh+70348, e, bh+2865)
	a = m.M
	n = 0
v:
	F = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if F == 0 {
		goto k
	}
	bi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bi {
		goto k
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bj
	if bj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if G == 0 {
		goto l
	}
	bk = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bk {
		goto l
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bl
	if bl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if H == 0 {
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bm {
		goto m
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bn
	if bn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	I = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if I == 0 {
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bo {
		goto n
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bp
	if bp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	J = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if J == 0 {
		u = n
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bq {
		u = n
		goto e
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = br
	if br != 0 {
		u = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	u = n
	goto e
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if x == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ag {
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ah
	if ah != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
Q:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w + 95378
	bP = m.G10
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, w+94797, b+48)
	a = m.M
	goto b
p:
	if l2 != 1 {
		goto G
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 74495
	bI = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bI
	bJ = m.G10
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, R+84514, b)
	a = m.M
	goto b
q:
	bu = m.G1
	bv = Fn3860(m, l3, l1+l2<<2, b+96, b+128, l2, L, bu+74495)
	a = m.M
	if bv < 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if W != 0 {
		f = W
		goto R
	}
	bw = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < X {
		goto S
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = X + 1
S:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Y
	f = Y
R:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if Z != 0 {
		O = Z
		goto T
	}
	by = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < aa {
		goto U
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = aa + 1
U:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ab
	O = ab
T:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ac != 0 {
		P = ac
		goto V
	}
	bA = m.G12
	ad = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ad {
		goto W
	}
	bB = m.G12
	*(*int32)(unsafe.Add(a, uint32(bB))) = ad + 1
W:
	ae = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ae
	P = ae
V:
	if l2 != 0 {
		goto X
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bC == 0 {
		goto Q
	}
X:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if Q != 0 {
		goto H
	}
	af = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bE
	bF = m.G10
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, af+84514, b+80)
	a = m.M
	goto b
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < V {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = V + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = N
	goto q
I:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto w
	}
	bU = m.G15
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_GivenExceptionMatches(m, at, bV)
	a = m.M
	if bW != 0 {
		goto Z
	}
	e = 74
	goto a
w:
	au = Fn3775(m, S)
	a = m.M
	if au != 0 {
		g = au
		goto r
	}
	e = 74
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
x:
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	e = bg
	goto a
y:
	bd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bd {
		e = E
		goto a
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = be
	if be != 0 {
		e = E
		goto a
	}
	bf = D
	bg = E
	goto x
o:
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bb {
		e = t
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bc
	if bc != 0 {
		e = t
		goto a
	}
	bf = s
	bg = t
	goto x
z:
	if aS == 0 {
		goto aa
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aT + 1
	d = f
c:
	ch = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[35])))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(ci)+76))
	if a1 == 0 {
		goto ab
	}
	cj = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, c, a0, d)
	a = m.M
	a2 = cj
ac:
	if 0 <= a2 {
		goto ad
	}
	D = d
	E = 77
	goto y
ae:
	s = g
	t = 74
	goto o
M:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		goto A
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	if aR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	s = C
	t = 74
	goto o
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	b0 = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[34])))
	if aA == T {
		goto ae
	}
	k = aA
	p = g
	q = T
	aB = b + 100
	aC = -2147483648
	goto N
P:
	b1 = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[36])))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(b2)+76))
	if aL == 0 {
		goto af
	}
	b3 = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, c, aK, l)
	a = m.M
	aM = b3
ag:
	if 0 <= aM {
		goto ah
	}
	D = l
	E = 74
	goto y
af:
	b4 = m.Env.PyObject_SetAttr(m, c, aK, l)
	a = m.M
	aM = b4
	goto ag
ah:
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	b5 = m.G12
	if f == b5 {
		goto C
	}
	b6 = m.G11
	if f == b6 {
		goto C
	}
	b7 = m.G5
	if f != b7 {
		goto ai
	}
C:
	b8 = m.G12
	aS = base.B2i32(f == b8)
	goto z
ai:
	aP = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aP {
		aS = aP
		goto z
	}
	e = 77
	goto a
aa:
	b9 = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[37])))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aV == 0 {
		goto aj
	}
	cb = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, c, aU)
	a = m.M
	i = cb
ak:
	if i != 0 {
		goto al
	}
	e = 77
	goto a
aj:
	cc = m.Env.PyObject_GetAttr(m, c, aU)
	a = m.M
	i = cc
	goto ak
al:
	cd = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[38])))
	ce = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aX == 0 {
		goto am
	}
	cf = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, i, aW)
	a = m.M
	h = cf
an:
	if h != 0 {
		goto ao
	}
	s = i
	t = 77
	goto o
am:
	cg = m.Env.PyObject_GetAttr(m, i, aW)
	a = m.M
	h = cg
	goto an
ao:
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		goto D
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	if aZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		d = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = r + 1
	if r == 1073741823 {
		d = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	if r != 0 {
		d = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = h
	goto c
ab:
	ck = m.Env.PyObject_SetAttr(m, c, a0, d)
	a = m.M
	a2 = ck
	goto ac
ad:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		goto E
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	if a4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	cl = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[39])))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cm)+76))
	if a6 == 0 {
		goto ap
	}
	cn = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, c, a5, P)
	a = m.M
	a7 = cn
aq:
	if 0 <= a7 {
		goto ar
	}
	e = 78
	goto a
ap:
	co = m.Env.PyObject_SetAttr(m, c, a5, P)
	a = m.M
	a7 = co
	goto aq
ar:
	a8 = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < a9 {
		n = a8
		goto v
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = a9 + 1
	n = ba
	goto v
}
func Fn4639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bK, b, am, bL, F, an, Q, ao, R, ap, bM, bN, S, aq, T, ar int32
	var G, bO, bP, bQ, bR, bS, as, U, V, at, bT, au, av, W, k, l int32
	var bU, bV, bW, bX, aw, d, w, ax, bY, bZ, ay, az, H, b0, aA, aB int32
	var aC, c, X, f, h, b1, b2, aD, b3, Y, aE, Z, aF, aa, aG, ab int32
	var aH, aI, b4, b5, b6, aJ, aK, aL, aM, aN, g, I, aO, aP, aQ, aR int32
	var b7, ac, b8, x, aS, aT, b9, ca, cb, aU, i, cc, aV, cd, aW, ce int32
	var cf, e, ad, aX, aY, cg, aZ, ch, a0, ci, cj, j, n, a1, ck, cl int32
	var ae, af, a2, a3, a4, a5, y, a6, o, a7, a8, z, a9, ba, bb, bc int32
	var bd, be, bf, bg, cm, cn, J, bh, bi, bj, bk, bl, bm, ag, ah, bn int32
	var bo, ai, aj, ak, al, bp, p, q, r, s, A, t, bq, br, bs, bt int32
	var bu, bv, bw, bx, B, C, by, u, v, bz, bA, K, bB, bC, L, bD int32
	var bE, D, N, co, cp, cq, O, bF, bG, P, bH, bI, bJ, E int32
	var cr int64
	_, _ = bQ, cq
	bK = m.G0
	b = bK - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	am = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bL
	cr = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cr
	if l3 == 0 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto b
	}
	if F == 0 {
		goto q
	}
	an = l1 + l2<<2
	switch l2 {
	case 0:
		goto K
	case 1:
		goto r
	case 2:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 14320
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 24961
	bO = m.G10
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, G+94797, b)
	a = m.M
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		goto h
	}
	bH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bH {
		goto h
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bI
	if bI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
h:
	bJ = m.G1
	Fn4470(m, bJ+14295, 70, bJ+1187)
	a = m.M
	E = 0
d:
	m.G0 = b + 80
	return E
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bF {
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bG
	if bG != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 14320
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 24961
	co = m.G10
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, N+94797, b+32)
	a = m.M
	goto b
N:
	D = k + 2
	goto a
O:
	D = k + 3
	goto a
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ax = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bY = m.G30
	if ax == bY {
		goto P
	}
	bZ = m.G31
	if ax != bZ {
		goto Q
	}
P:
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		az = 0
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ay + 1
	az = 0
R:
	aC = 0
	c = w
	X = az
S:
	f = 0
	h = aC
i:
	if X != 0 {
		goto T
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b2 = m.G30
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b1 != b2 {
		goto U
	}
	if aD <= h {
		goto f
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(b3+h<<2)))
	aE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aE < 1073741824 {
		aa = Y
		aG = aE
		goto s
	}
	ab = Y
t:
	g = ab
	I = h + 1
V:
	if f == 0 {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aO {
		goto j
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aP
	if aP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ + 1
W:
	aR = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[42])))
	ac = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[43])))
	b8 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, b7, ac, b8)
	a = m.M
	if x == 0 {
		goto X
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		i = x
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aS + 1
	i = x
u:
	cc = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[44])))
	cd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if aW == 0 {
		goto Y
	}
	ce = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, i, aV)
	a = m.M
	e = ce
Z:
	ad = 72
	if e != 0 {
		goto aa
	}
	ag = i
	ah = 0
v:
	p = d
	q = ag
	r = ah
	s = g
	A = c
	t = ad
w:
	bq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bq {
		goto x
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = br
	if br != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
x:
	if p == 0 {
		goto k
	}
	bs = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bs {
		goto k
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bt
	if bt != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	if q == 0 {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bu {
		goto l
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bv
	if bv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	if r == 0 {
		B = s
		C = t
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bw {
		B = s
		C = t
		goto g
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bx
	if bx != 0 {
		B = s
		C = t
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	B = s
	C = t
g:
	by = m.G1
	Fn4470(m, by+14295, C, by+1187)
	a = m.M
	u = 0
	v = B
y:
	if v == 0 {
		goto m
	}
	bz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bz {
		goto m
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bA
	if bA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if K == 0 {
		goto n
	}
	bB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bB {
		goto n
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bC
	if bC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
n:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		E = u
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bD {
		E = u
		goto d
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bE
	if bE != 0 {
		E = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	E = u
	goto d
z:
	as = (2 - l2) & 3
	if as == 0 {
		W = l2
		goto ab
	}
	U = l2
	V = b + 56 + l2<<2
	at = as
ac:
	bT = *(*int32)(unsafe.Add(a, uint32(V)))
	if bT == 0 {
		D = U
		goto a
	}
	au = U + 1
	av = at + -1
	if av != 0 {
		U = au
		V = V + 4
		at = av
		goto ac
	}
	W = au
ab:
	if uint32(l2+1) < 3 {
		goto e
	}
	k = W
	l = b + 56 + W<<2
ad:
	bU = *(*int32)(unsafe.Add(a, uint32(l)))
	if bU == 0 {
		D = k
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bV != 0 {
		goto ae
	}
	D = k + 1
	goto a
K:
	bR = m.G1
	bS = Fn4623(m, l3, an, b+64, b+56, l2, F, bR+14320)
	a = m.M
	if bS < 0 {
		goto b
	}
	goto z
q:
	if l2 != 2 {
		goto M
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aq {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aq + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ar {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ar + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	goto e
r:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ap {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ap + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	bM = m.G1
	bN = Fn4623(m, l3, an, b+64, b+56, l2, F, bM+14320)
	a = m.M
	if bN < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto z
L:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ao {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ao + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	goto r
ae:
	bW = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bW == 0 {
		goto N
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bX == 0 {
		goto O
	}
	aw = k + 4
	if aw != 2 {
		k = aw
		l = l + 16
		goto ad
	}
	goto e
o:
	bp = 0
	p = bp
	q = bp
	r = ai
	s = aj
	A = ak
	t = al
	goto w
Q:
	H = m.Env.PyObject_GetIter(m, w)
	a = m.M
	if H == 0 {
		B = 0
		C = 71
		goto g
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b0)+112))
	if aA != 0 {
		aC = -1
		c = H
		X = aA
		goto S
	}
	aB = 0
	ai = aB
	aj = aB
	ak = H
	al = 71
	goto o
A:
	p = d
	q = 0
	r = bn
	s = g
	A = c
	t = bo
	goto w
B:
	bn = 0
	bo = 72
	goto A
f:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto C
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	aL = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < aM {
		u = aL
		v = f
		goto y
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM + 1
	u = aN
	v = f
	goto y
T:
	aH = m.T0[X].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aH != 0 {
		g = aH
		I = h
		goto V
	}
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto f
	}
	b4 = m.G25
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = Fn4504(m, aI, b5)
	a = m.M
	if b6 != 0 {
		goto aj
	}
	ai = 0
	aj = f
	ak = c
	al = 71
	goto o
s:
	*(*int32)(unsafe.Add(a, uint32(aa))) = aG + 1
	ab = aa
	goto t
U:
	if aD <= h {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+16+h<<2)))
	aF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aF {
		ab = Z
		goto t
	}
	aa = Z
	aG = aF
	goto s
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
X:
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto ak
	}
	b9 = m.G15
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, aT, ca)
	a = m.M
	if cb == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	aU = Fn4473(m, ac)
	a = m.M
	if aU == 0 {
		goto B
	}
	i = aU
	goto u
Y:
	cf = m.Env.PyObject_GetAttr(m, i, aV)
	a = m.M
	e = cf
	goto Z
aa:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		goto D
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	if aY != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	cg = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[45])))
	ch = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(ch)+72))
	if a0 == 0 {
		goto al
	}
	ci = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, d, aZ)
	a = m.M
	j = ci
am:
	if j != 0 {
		goto an
	}
	ag = 0
	ah = e
	goto v
al:
	cj = m.Env.PyObject_GetAttr(m, d, aZ)
	a = m.M
	j = cj
	goto am
an:
	n = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if n == 0 {
		ag = j
		ah = e
		goto v
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a1 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = g
	ck = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cl = m.G21
	if ck == cl {
		goto ap
	}
	y = e
	a6 = -2147483645
	o = 0
	a7 = b + 64 | 4
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	a8 = 0
	z = Fn4463(m, y, a7, a6, a8)
	a = m.M
	if o == a8 {
		goto p
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a9 {
		goto p
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ba
	if ba != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		goto E
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bc
	if bc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bd {
		goto F
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = be
	if be != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	bf = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bf {
		goto G
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bg
	if bg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
G:
	if z != 0 {
		goto ar
	}
	bn = 0
	bo = ad
	goto A
ap:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a2 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a2 + 1
as:
	a3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a3 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a3 + 1
at:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a4 {
		goto H
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	if a5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	y = ae
	a6 = 4
	o = af
	a7 = b + 64
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	J = m.Env.PyObject_VectorcallMethod(m, cn, b+64, int32(-2147483646), int32(0))
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bh {
		goto I
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bi
	if bi != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	bj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bj {
		goto J
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bk
	if bk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
J:
	if J == 0 {
		ai = 0
		aj = g
		ak = c
		al = ad
		goto o
	}
	bl = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bl {
		f = g
		h = I
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bm
	if bm != 0 {
		f = g
		h = I
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	f = g
	h = I
	goto i
}
func Fn4801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, bz, b, bA, P, Q, ai, bB, bC, p, H, bD, bE, bF, I, aj int32
	var y, bG, bH, ak, bI, al, bJ, bK, R, J, bL, bM, bN, am, an, bO int32
	var bP, ao, bQ, ap, bR, bS, bT, bU, u, S, aq, bV, T, bW, z, ar int32
	var as, bX, bY, bZ, at, k, b0, b1, U, V, au, av, aw, ax, A, v int32
	var ay, az, K, aA, aB, aC, aD, aE, b2, aF, b3, b4, W, b5, b6, aG int32
	var b7, aH, b8, b9, ca, cb, X, aI, cc, Y, cd, B, aJ, aK, ce, cf int32
	var cg, aL, l, ch, ci, Z, aa, aM, aN, aO, aP, w, C, aQ, aR, aS int32
	var aT, aU, aV, aW, ab, d, c, e, aX, cj, ac, ck, D, aY, aZ, cl int32
	var cm, cn, a0, f, co, a1, cp, a2, cq, cr, n, L, a3, cs, ct, ad int32
	var ae, a4, a5, a6, a7, a8, E, x, a9, o, ba, bb, bc, bd, af, cu int32
	var be, cv, bf, cw, cx, F, N, bg, bh, bi, bj, bk, bl, ag, bm, bn int32
	var bo, g, h, i, j, bp, q, r, s, t, bq, br, bs, bt, bu, bv int32
	var O, bw, bx, by, G int32
	var cy int64
	_, _ = bF, bN
	ah = 0
	bz = m.G0
	b = bz - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	bA = m.G1
	cy = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cy
	if l3 == ah {
		goto n
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto b
	}
	if P == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 41118
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 95378
	bL = m.G10
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, J+94797, b)
	a = m.M
b:
	by = m.G1
	Fn4721(m, by+41088, 42, by+3023)
	a = m.M
	G = 0
c:
	m.G0 = b + 80
	return G
d:
	if q == 0 {
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bq {
		goto e
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = br
	if br != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	if s == 0 {
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bs {
		goto f
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bt
	if bt != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	if r == 0 {
		goto g
	}
	bu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bu {
		goto g
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bv
	if bv != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if O == 0 {
		G = t
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bw {
		G = t
		goto c
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bx
	if bx != 0 {
		G = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	G = t
	goto c
a:
	bp = m.G1
	Fn4721(m, bp+41088, j, bp+3023)
	a = m.M
	q = g
	r = h
	s = i
	t = 0
	goto d
p:
	bo = 0
	g = bo
	h = bm
	i = bo
	j = bn
	goto a
h:
	g = u
	h = ag
	i = 0
	j = 46
	goto a
q:
	bm = 0
	bn = 49
	goto p
J:
	bl = 0
	g = bl
	h = bl
	i = ab
	j = 49
	goto a
r:
	aX = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[48])))
	ac = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[50])))
	ck = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cj, ac, ck)
	a = m.M
	if D == 0 {
		goto K
	}
	aY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aY {
		f = D
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aY + 1
	f = D
s:
	co = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[51])))
	cp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if a2 == 0 {
		goto L
	}
	cq = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, f, a1)
	a = m.M
	n = cq
M:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == 0 {
		goto N
	}
	if 1073741823 < L {
		goto t
	}
	a3 = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a3
	if a3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	cs = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ct = m.G21
	if cs == ct {
		goto O
	}
	a8 = b + 68
	E = n
	x = 0
	a9 = -2147483647
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	o = Fn4720(m, E, a8, a9)
	a = m.M
	if x == 0 {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ba {
		goto i
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bb
	if bb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	bc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bc {
		goto u
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bd
	if bd != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
u:
	af = 50
	if o == 0 {
		g = d
		h = c
		i = e
		j = af
		goto a
	}
	cu = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[52])))
	cv = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if bf == 0 {
		goto Q
	}
	cw = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, o, be)
	a = m.M
	F = cw
R:
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	if F == 0 {
		goto S
	}
	if 1073741823 < N {
		q = d
		r = c
		s = e
		t = F
		goto d
	}
	bg = N + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bg
	if bg != 0 {
		q = d
		r = c
		s = e
		t = F
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	q = d
	r = c
	s = e
	t = F
	goto d
T:
	aI = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[48])))
	Y = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[49])))
	cd = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cc, Y, cd)
	a = m.M
	if B == 0 {
		goto U
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aJ {
		l = B
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aJ + 1
	l = B
v:
	ch = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ci = m.G21
	if ch == ci {
		goto V
	}
	w = 0
	C = l
	aQ = b + 68
	aR = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	aS = Fn4720(m, C, aQ, aR)
	a = m.M
	if w == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aT {
		goto j
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aU
	if aU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aV {
		goto w
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aW
	if aW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	ab = 0
	if aS == ab {
		goto J
	}
	d = 0
	c = aS
	e = ab
	goto r
x:
	S = 0
	if u != 0 {
		goto X
	}
	bm = S
	bn = 45
	goto p
y:
	bT = m.G20
	bU = m.Env.PyObject_VectorcallDict(m, bT, al, int32(-2147483646), int32(0))
	a = m.M
	u = bU
	goto x
z:
	bQ = m.G20
	ap = *(*int32)(unsafe.Add(a, uint32(bQ+ao)))
	if ap == 0 {
		goto y
	}
	bR = m.G20
	bS = m.T0[ap].(func(*base.Module, int32, int32, int32, int32) int32)(m, bR, al, -2147483646, 0)
	a = m.M
	u = bS
	goto x
Y:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(R)+85)))
	if bO&8 == 0 {
		goto y
	}
	bP = *(*int32)(unsafe.Add(a, uint32(R)+28))
	ao = bP
	goto z
Z:
	if p == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
k:
	bG = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+87)))
	if bH&8 == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ak = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bI
	al = b + 68
	bJ = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[54])))
	bK = m.G20
	R = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	if bJ != R {
		goto Y
	}
	ao = 24
	goto z
n:
	if l2 != 1 {
		goto I
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aj {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aj + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	y = I
	goto k
o:
	bB = m.G1
	bC = Fn4796(m, l3, l1+l2<<2, b+64, b+60, l2, P, bB+41118)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bC < 0 {
		goto Z
	}
	if l2 != 0 {
		y = p
		goto k
	}
	if p != 0 {
		y = p
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 41118
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 95378
	bD = m.G10
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, H+94797, b+32)
	a = m.M
	goto b
H:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ai {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ai + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	goto o
X:
	aq = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[48])))
	T = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[49])))
	bW = *(*int32)(unsafe.Add(a, uint32(T)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, bV, T, bW)
	a = m.M
	if z == 0 {
		goto ac
	}
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ar {
		k = z
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ar + 1
	k = z
A:
	b0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b1 = m.G21
	if b0 == b1 {
		goto ad
	}
	A = k
	v = 0
	ay = b + 68
	az = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	K = Fn4720(m, A, ay, az)
	a = m.M
	if v == 0 {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto l
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aC {
		goto B
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aD
	if aD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
B:
	if K != 0 {
		goto af
	}
	ag = 0
	goto h
ac:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto ag
	}
	bX = m.G15
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_GivenExceptionMatches(m, as, bY)
	a = m.M
	if bZ == 0 {
		ag = S
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	at = Fn4727(m, T)
	a = m.M
	if at == 0 {
		ag = S
		goto h
	}
	k = at
	goto A
ad:
	U = *(*int32)(unsafe.Add(a, uint32(k)+8))
	V = *(*int32)(unsafe.Add(a, uint32(k)+12))
	au = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < au {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = au + 1
ah:
	av = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < av {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = av + 1
ai:
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aw {
		goto C
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ax
	if ax != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	A = U
	v = V
	ay = b + 64
	az = 2
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aE = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b2
	aF = b + 68
	b3 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[54])))
	b4 = m.G35
	W = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	if b3 != W {
		goto aj
	}
	aG = 24
ak:
	b7 = m.G35
	aH = *(*int32)(unsafe.Add(a, uint32(b7+aG)))
	if aH == 0 {
		goto D
	}
	b8 = m.G35
	b9 = m.T0[aH].(func(*base.Module, int32, int32, int32, int32) int32)(m, b8, aF, -2147483646, 0)
	a = m.M
	X = b9
al:
	if X != 0 {
		d = u
		c = X
		e = K
		goto r
	}
	g = u
	h = 0
	i = K
	j = 47
	goto a
D:
	ca = m.G35
	cb = m.Env.PyObject_VectorcallDict(m, ca, aF, int32(-2147483646), int32(0))
	a = m.M
	X = cb
	goto al
aj:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+85)))
	if b5&8 == 0 {
		goto D
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(W)+28))
	aG = b6
	goto ak
U:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto am
	}
	ce = m.G15
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_GivenExceptionMatches(m, aK, cf)
	a = m.M
	if cg == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	aL = Fn4727(m, Y)
	a = m.M
	if aL == 0 {
		goto q
	}
	l = aL
	goto v
V:
	Z = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aM {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aM + 1
an:
	aN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aN {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aN + 1
ao:
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aO {
		goto E
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aP
	if aP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	w = aa
	C = Z
	aQ = b + 64
	aR = 2
	goto W
m:
	g = d
	h = c
	i = e
	j = 50
	goto a
K:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto ap
	}
	cl = m.G15
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_GivenExceptionMatches(m, aZ, cm)
	a = m.M
	if cn == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	a0 = Fn4727(m, ac)
	a = m.M
	if a0 == 0 {
		goto m
	}
	f = a0
	goto s
L:
	cr = m.Env.PyObject_GetAttr(m, f, a1)
	a = m.M
	n = cr
	goto M
F:
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	goto m
N:
	bi = 50
	if 1073741823 < L {
		g = d
		h = c
		i = e
		j = bi
		goto a
	}
	bj = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bj
	if bj != 0 {
		g = d
		h = c
		i = e
		j = bi
		goto a
	}
	bk = f
	goto F
O:
	ad = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a4 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a4 + 1
aq:
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a5 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a5 + 1
ar:
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a6 {
		goto G
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a7
	if a7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	a8 = b + 64
	E = ad
	x = ae
	a9 = 2
	goto P
Q:
	cx = m.Env.PyObject_GetAttr(m, o, be)
	a = m.M
	F = cx
	goto R
S:
	if 1073741823 < N {
		g = d
		h = c
		i = e
		j = af
		goto a
	}
	bh = N + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bh
	if bh == 0 {
		bk = o
		goto F
	}
	g = d
	h = c
	i = e
	j = af
	goto a
}
func Fn5060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bF, b, ac, bG, ad, S, T, ae, U, af, bH, bI, ag, C, ah, V int32
	var bJ, D, bK, bL, bM, E, ai, aj, F, ak, W, X, al, G, am, c int32
	var bN, an, d, bO, ao, bP, p, bQ, ap, aq, ar, bR, bS, bT, H, as int32
	var at, au, bU, h, av, bV, bW, aw, I, ax, J, bX, ay, bY, az, bZ int32
	var b0, i, aA, j, aB, aC, aD, b1, aE, b2, aF, b3, b4, k, q, aG int32
	var aH, aI, aJ, u, aK, aL, b5, b6, Y, Z, aM, aN, aO, aP, r, aQ int32
	var v, aR, aS, aT, aU, aV, aW, aX, aY, b7, aZ, b8, a0, b9, ca, e int32
	var cb, a1, cc, a2, cd, ce, f, w, a3, a4, a5, a6, cf, cg, aa, ab int32
	var a7, a8, a9, ba, bb, s, bc, x, bd, be, bf, bg, bh, bi, bj, bk int32
	var bl, bm, bn, K, bo, y, z, A, bp, bq, br, L, N, O, P, bs int32
	var bt, l, n, o, bu, bv, bw, bx, by, bz, g, bA, t, Q, bB, bC int32
	var R, bD, bE, B int32
	var ch int64
	_, _, _ = bM, bQ, bT
	bF = m.G0
	b = bF - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ac = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bG
	ch = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ch
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto f
	}
	if S == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 68809
	bQ = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto K
	}
	ap = p + 7248
L:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	if l2 < 1 {
		goto M
	}
	aq = 2
N:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq
	if l2 < 1 {
		goto O
	}
	ar = p + 24961
P:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar
	bR = m.G10
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, p+94797, b)
	a = m.M
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	au = m.G1
	Fn4859(m, au+68765, 947, au+1878)
	a = m.M
	B = 0
c:
	m.G0 = b + 80
	return B
q:
	av = 949
	if h == 0 {
		g = av
		goto a
	}
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[58])))
	aw = Fn4989(m, h, bW)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if aw < 0 {
		goto Q
	}
	if 1073741823 < I {
		goto r
	}
	ax = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if aw == 0 {
		goto R
	}
	if 1073741823 < J {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
S:
	bX = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[57])))
	bY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bY)+72))
	if az == 0 {
		goto T
	}
	bZ = m.T0[az].(func(*base.Module, int32, int32) int32)(m, d, ay)
	a = m.M
	i = bZ
U:
	aA = 0
	if i != 0 {
		goto V
	}
	bo = 0
W:
	y = bo
	z = 0
	A = aA
h:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto s
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	if bq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	br = 950
	if A == 0 {
		l = y
		n = z
		o = br
		goto i
	}
	L = y
	N = z
	O = br
	P = A
X:
	bs = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bs {
		l = L
		n = N
		o = O
		goto i
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bt
	if bt != 0 {
		l = L
		n = N
		o = O
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	l = L
	n = N
	o = O
i:
	if n == 0 {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bu {
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bv
	if bv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	if l == 0 {
		g = o
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bw {
		g = o
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bx
	if bx != 0 {
		g = o
		goto a
	}
	by = l
	bz = o
Y:
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	g = bz
a:
	bA = m.G1
	Fn4859(m, bA+68765, g, bA+1878)
	a = m.M
	t = 0
t:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Q == 0 {
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bB {
		goto k
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bC
	if bC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R == 0 {
		B = t
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bD {
		B = t
		goto c
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bE
	if bE != 0 {
		B = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	B = t
	goto c
Z:
	bU = m.Env.PyObject_GetAttr(m, d, an)
	a = m.M
	h = bU
	goto q
d:
	bN = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[57])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if ao == 0 {
		goto Z
	}
	bP = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, d, an)
	a = m.M
	h = bP
	goto q
n:
	switch l2 + -1 {
	case 0:
		W = 0
		goto u
	case 1:
		goto aa
	default:
		goto J
	}
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ai {
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aj
	if aj != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto b
o:
	bH = m.G1
	bI = Fn4959(m, l3, l1+l2<<2, b+56, b+72, l2, S, bH+68809)
	a = m.M
	if bI < 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag != 0 {
		V = ag
		goto ab
	}
	C = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ah {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ah + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	V = C
ab:
	if l2 != 0 {
		c = V
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bJ != 0 {
		c = V
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 68809
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 95378
	bK = m.G10
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, D+94797, b+32)
	a = m.M
	goto f
p:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < af {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = af + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	goto o
I:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ae {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ae + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	goto p
u:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < al {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = al + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	if W != 0 {
		c = W
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	am = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < am {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = am + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	c = G
	goto d
aa:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ak {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ak + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	W = F
	goto u
K:
	ap = p + 7675
	goto L
M:
	aq = 1
	goto N
O:
	ar = p + 95378
	goto P
e:
	L = K
	N = 0
	O = 952
	P = c
	goto X
v:
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		K = f
		goto e
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		K = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	K = f
	goto e
Q:
	if 1073741823 < I {
		g = av
		goto a
	}
	bk = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	bl = 949
	if bk == 0 {
		by = h
		bz = bl
		goto Y
	}
	g = bl
	goto a
R:
	if 1073741823 < J {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
ai:
	b7 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[57])))
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	if a0 == 0 {
		goto aj
	}
	b9 = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, d, aZ)
	a = m.M
	e = b9
ak:
	if e != 0 {
		goto al
	}
	K = 0
	goto e
T:
	b0 = m.Env.PyObject_GetAttr(m, d, ay)
	a = m.M
	i = b0
	goto U
V:
	j = m.Env.PyNumber_Negative(m, i)
	a = m.M
	if j == 0 {
		aB = 0
		y = aB
		z = aB
		A = i
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	b1 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[59])))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	if aF == 0 {
		goto am
	}
	b3 = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, d, aE)
	a = m.M
	k = b3
an:
	if k != 0 {
		goto ao
	}
	y = 0
	z = j
	A = aA
	goto h
am:
	b4 = m.Env.PyObject_GetAttr(m, d, aE)
	a = m.M
	k = b4
	goto an
ao:
	q = m.Env.PyNumber_FloorDivide(m, j, k)
	a = m.M
	if q == 0 {
		y = 0
		z = j
		A = k
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		goto x
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aH
	if aH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aI {
		goto y
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	if aJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	u = m.Env.PyNumber_Negative(m, q)
	a = m.M
	if u == 0 {
		bo = q
		goto W
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aK {
		goto z
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aL
	if aL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = m.G21
	if b5 == b6 {
		goto ap
	}
	r = 0
	aQ = b + 60
	v = c
	aR = -2147483647
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	aS = Fn4845(m, v, aQ, aR)
	a = m.M
	if r == 0 {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aT {
		goto l
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aU
	if aU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	aV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aV {
		goto A
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aW
	if aW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	aX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aX {
		goto B
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aY
	if aY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	if aS != 0 {
		t = aS
		goto t
	}
	g = 950
	goto a
ap:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aM {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aM + 1
ar:
	aN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aN {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aN + 1
as:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto C
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	r = Z
	aQ = b + 56
	v = Y
	aR = 2
	goto aq
aj:
	ca = m.Env.PyObject_GetAttr(m, d, aZ)
	a = m.M
	e = ca
	goto ak
al:
	cb = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[59])))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if a2 == 0 {
		goto at
	}
	cd = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, d, a1)
	a = m.M
	f = cd
au:
	if f == 0 {
		goto v
	}
	w = m.Env.PyNumber_FloorDivide(m, e, f)
	a = m.M
	if w == 0 {
		goto v
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto D
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a5 {
		goto E
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a6
	if a6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cg = m.G21
	if cf == cg {
		goto av
	}
	bb = -2147483647
	s = 0
	bc = b + 60
	x = c
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	bd = Fn4845(m, x, bc, bb)
	a = m.M
	if s == 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < be {
		goto m
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bf
	if bf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	bg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bg {
		goto F
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bh
	if bh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
F:
	bi = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bi {
		goto G
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bj
	if bj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
G:
	if bd != 0 {
		t = bd
		goto t
	}
	g = 952
	goto a
at:
	ce = m.Env.PyObject_GetAttr(m, d, a1)
	a = m.M
	f = ce
	goto au
av:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a7 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a7 + 1
ax:
	a8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a8 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a8 + 1
ay:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		goto H
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	bb = 2
	s = ab
	bc = b + 56
	x = aa
	goto aw
}
func Fn5927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, bB, b, ah, u, ai, J, aj, K, ak, L, al, bC, bD, N, am int32
	var O, an, P, ao, v, bE, bF, bG, bH, bI, ap, aq, Q, R, bJ, S int32
	var T, o, p, bK, bL, bM, bN, ar, f, g, as, at, au, av, aw, ax int32
	var bO, bP, bQ, bR, h, ay, az, aA, aB, aC, aD, d, j, k, aE, aF int32
	var bS, bT, aG, U, bU, aH, aI, bV, bW, bX, bY, bZ, b0, b1, b2, aJ int32
	var aK, b3, c, b4, b5, b6, aL, V, aM, aN, aO, aP, b7, b8, b9, ca int32
	var cb, aQ, W, cc, cd, q, X, w, Y, aR, e, aS, aT, aU, aV, aW int32
	var aX, ce, cf, cg, ch, i, aY, aZ, a0, ci, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, Z, aa, x, y, cj, ab, ac, ad, ae, a9, ba, bb, bc, l int32
	var z, n, A, bd, be, bf, bg, bh, bi, B, r, bj, bk, C, bl, bm int32
	var D, bn, bo, E, bp, bq, s, F, ck, cl, cm, G, br, bs, H, bt int32
	var bu, I, bv, bw, bx, t int32
	var cn, co, cp, cq, by, bz, cr, cs, bA, af int64
	var ct float64
	_, _ = bG, cm
	ag = 0
	bB = m.G0
	b = bB - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ah = m.G1
	cn = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = co
	if l3 == ag {
		goto u
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto u
	}
	ai = l1 + l2<<2
	switch l2 {
	case 0:
		goto J
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 41078
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 24961
	bE = m.G10
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, v+94797, b)
	a = m.M
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if H == 0 {
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bt {
		goto i
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bu
	if bu != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if I == 0 {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bv {
		goto j
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bw
	if bw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	bx = m.G1
	Fn5816(m, bx+41072, 221, bx+2650)
	a = m.M
	t = 0
e:
	m.G0 = b + 96
	return t
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if G == 0 {
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < br {
		goto d
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bs
	if bs != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 41078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 24961
	ck = m.G10
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, F+94797, b+32)
	a = m.M
	goto c
M:
	s = p + 2
	goto a
N:
	s = p + 3
	goto a
O:
	s = l2 + R
	goto a
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = as + 1
P:
	at = *(*int32)(unsafe.Add(a, uint32(b)+84))
	au = *(*int32)(unsafe.Add(a, uint32(f)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+52))
	aw = *(*int32)(unsafe.Add(a, uint32(au)+56))
	if aw == 0 {
		goto x
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if ax == 0 {
		goto x
	}
	bO = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, f, g)
	a = m.M
	h = bO
y:
	if h == 0 {
		goto Q
	}
	ay = 0
	az = 225
	aA = Fn5930(m, g, at)
	a = m.M
	if ay <= aA {
		goto R
	}
	aB = 0
	ab = aB
	ac = g
	ad = aB
	ae = az
z:
	a9 = m.G1
	Fn5816(m, a9+41072, ae, a9+2650)
	a = m.M
	l = ab
	z = ac
	n = ad
	A = ay
k:
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bd {
		goto A
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = be
	if be != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if l == 0 {
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bf {
		goto l
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bg
	if bg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	if n == 0 {
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bh {
		goto m
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bi
	if bi != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	B = z
	r = A
S:
	bj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bj {
		goto B
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bk
	if bk != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if C == 0 {
		goto n
	}
	bl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bl {
		goto n
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bm
	if bm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	D = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if D == 0 {
		goto o
	}
	bn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bn {
		goto o
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bo
	if bo != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	E = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if E == 0 {
		t = r
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bp {
		t = r
		goto e
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bq
	if bq != 0 {
		t = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	t = r
	goto e
C:
	ap = 3
	aq = l2 & ap
	if aq == ap {
		T = l2
		goto T
	}
	Q = b + 80 + l2<<2
	R = 0
U:
	bJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bJ == 0 {
		goto O
	}
	S = R + 1
	if aq^S != 3 {
		Q = Q + 4
		R = S
		goto U
	}
	T = l2 + S
T:
	if uint32(l2) < 3 {
		goto f
	}
	o = b + 80 + T<<2
	p = T
V:
	bK = *(*int32)(unsafe.Add(a, uint32(o)))
	if bK == 0 {
		s = p
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bL != 0 {
		goto W
	}
	s = p + 1
	goto a
J:
	bH = m.G1
	bI = Fn5894(m, l3, ai, b+64, b+80, l2, u, bH+41078)
	a = m.M
	if bI < 0 {
		goto c
	}
	goto C
u:
	if l2 != 3 {
		goto L
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < am {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = am + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < an {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = an + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	goto f
v:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = al + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	bC = m.G1
	bD = Fn5894(m, l3, ai, b+64, b+80, l2, u, bC+41078)
	a = m.M
	if bD < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto C
w:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ak {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ak + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	goto v
K:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aj {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aj + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	goto w
W:
	bM = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bM == 0 {
		goto M
	}
	bN = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bN == 0 {
		goto N
	}
	ar = p + 4
	if ar != 3 {
		o = o + 16
		p = ar
		goto V
	}
	goto f
x:
	if av == 0 {
		goto ad
	}
	bP = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if bP != 0 {
		bQ = Fn5928(m, f, g)
		a = m.M
		h = bQ
		goto y
	}
ad:
	bR = Fn5929(m, f, g)
	a = m.M
	h = bR
	goto y
ae:
	ba = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bb {
		l = x
		z = d
		n = y
		A = ba
		goto k
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = bb + 1
	l = x
	z = d
	n = y
	A = bc
	goto k
R:
	aD = 0
	d = g
	j = aD
	k = aD
	aE = aA
af:
	if aE != 0 {
		goto ag
	}
	x = k
	y = j
ah:
	cj = m.Env.PyObject_SetItem(m, f, d, h)
	a = m.M
	if 0 <= cj {
		goto ae
	}
	ab = x
	ac = d
	ad = y
	ae = 233
	goto z
Q:
	aC = m.G1
	Fn5816(m, aC+41072, 222, aC+2650)
	a = m.M
	B = g
	r = 0
	goto S
p:
	ab = e
	ac = Z
	ad = i
	ae = aa
	goto z
D:
	a8 = m.G1
	Fn5816(m, a8+41072, a7, a8+2650)
	a = m.M
	l = a6
	z = d
	n = j
	A = 0
	goto k
g:
	a6 = k
	a7 = 226
	goto D
ai:
	if 1073741823 < X {
		goto g
	}
	a5 = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto g
E:
	Z = e
	aa = az
	goto p
ag:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bS = m.G34
	bT = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[62])))
	if aF != bS {
		goto aj
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if U&1 == 0 {
		goto ak
	}
	bU = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	c = bU
b:
	if c == 0 {
		goto g
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b5 = m.G34
	b6 = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[62])))
	if b4 != b5 {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if V&1 == 0 {
		goto al
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if aM <= 1073741823 {
		goto am
	}
	e = c
r:
	if k == 0 {
		goto s
	}
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aS {
		goto s
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aT
	if aT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+52))
	aW = *(*int32)(unsafe.Add(a, uint32(aU)+56))
	if aW == 0 {
		goto F
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if aX == 0 {
		goto F
	}
	ce = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	i = ce
G:
	if i != 0 {
		goto an
	}
	a6 = e
	a7 = 227
	goto D
ao:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aH != 0 {
		goto ap
	}
	aK = aJ
aq:
	b3 = m.Env.PyLong_FromLong(m, aK+-1)
	a = m.M
	c = b3
	goto b
aj:
	b0 = m.G33
	if aF != b0 {
		goto ar
	}
	ct = *(*float64)(unsafe.Add(a, uint32(d)+8))
	b1 = m.Env.PyFloat_FromDouble(m, base.F64_add(ct, float64(-1)))
	a = m.M
	c = b1
	goto b
ak:
	aH = U & 2
	aI = int32(uint32(U) >> 3)
	if aI == 1 {
		goto ao
	}
	if aI != 2 {
		goto as
	}
	cp = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	cq = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	by = cp<<30 | cq
	if aH != 0 {
		goto at
	}
	bz = by
au:
	bV = m.Env.PyLong_FromLongLong(m, bz+-1)
	a = m.M
	c = bV
	goto b
as:
	bW = m.G34
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+48))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	bZ = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, d, aG)
	a = m.M
	c = bZ
	goto b
at:
	bz = 0 - by
	goto au
ar:
	b2 = m.Env.PyNumber_Subtract(m, d, aG)
	a = m.M
	c = b2
	goto b
ap:
	aK = 0 - aJ
	goto aq
H:
	if 1073741823 < Y {
		e = w
		goto r
	}
	aR = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		e = w
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = w
	goto r
h:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if q == 0 {
		goto ai
	}
	w = q
	Y = X
	goto H
av:
	cd = m.Env.PyLong_FromLong(m, int32(uint32(W)>>1))
	a = m.M
	q = cd
	goto h
q:
	cc = m.Env.PyNumber_Rshift(m, c, aL)
	a = m.M
	q = cc
	goto h
al:
	aO = V & 2
	aP = int32(uint32(V) >> 3)
	if aP == 1 {
		goto aw
	}
	if aP != 2 {
		goto ax
	}
	cr = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	cs = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	bA = cr<<30 | cs
	if aO != 0 {
		goto ay
	}
	af = bA
az:
	if af < 0 {
		goto q
	}
	b7 = m.Env.PyLong_FromLongLong(m, int64(uint64(af)>>1))
	a = m.M
	q = b7
	goto h
am:
	aN = aM + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	w = c
	Y = aN
	goto H
aw:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aO != 0 {
		goto aA
	}
	W = aQ
aB:
	if 0 <= W {
		goto av
	}
	goto q
ax:
	b8 = m.G34
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+48))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+48))
	cb = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, c, aL)
	a = m.M
	q = cb
	goto h
ay:
	af = 0 - bA
	goto az
aA:
	W = 0 - aQ
	goto aB
F:
	if aV == 0 {
		goto aC
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	if cf != 0 {
		cg = Fn5928(m, f, e)
		a = m.M
		i = cg
		goto G
	}
aC:
	ch = Fn5929(m, f, e)
	a = m.M
	i = ch
	goto G
an:
	if j == 0 {
		goto t
	}
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		goto t
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	if aZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	a0 = Fn5913(m, h, i)
	a = m.M
	if !(0 <= a0) {
		Z = d
		aa = 228
		goto p
	}
	if a0 == 0 {
		x = e
		y = i
		goto ah
	}
	ci = m.Env.PyObject_SetItem(m, f, d, i)
	a = m.M
	if !(0 <= ci) {
		Z = d
		aa = 229
		goto p
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a1 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a1 + 1
aD:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto I
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	a4 = Fn5930(m, e, at)
	a = m.M
	if 0 <= a4 {
		d = e
		j = i
		k = e
		aE = a4
		goto af
	}
	goto E
	goto E
}
func Fn5938(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, bB, b, ah, u, ai, J, aj, K, ak, L, al, bC, bD, N, am int32
	var O, an, P, ao, v, bE, bF, bG, bH, bI, ap, aq, Q, R, bJ, S int32
	var T, o, p, bK, bL, bM, bN, ar, f, g, as, at, au, av, aw, ax int32
	var bO, bP, bQ, bR, h, ay, az, aA, aB, aC, aD, d, j, k, aE, aF int32
	var bS, bT, aG, U, bU, aH, aI, bV, bW, bX, bY, bZ, b0, b1, b2, aJ int32
	var aK, b3, c, b4, b5, b6, aL, V, aM, aN, aO, aP, b7, b8, b9, ca int32
	var cb, aQ, W, cc, cd, q, X, w, Y, aR, e, aS, aT, aU, aV, aW int32
	var aX, ce, cf, cg, ch, i, aY, aZ, a0, ci, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, Z, aa, x, y, cj, ab, ac, ad, ae, a9, ba, bb, bc, l int32
	var z, n, A, bd, be, bf, bg, bh, bi, B, r, bj, bk, C, bl, bm int32
	var D, bn, bo, E, bp, bq, s, F, ck, cl, cm, G, br, bs, H, bt int32
	var bu, I, bv, bw, bx, t int32
	var cn, co, cp, cq, by, bz, cr, cs, bA, af int64
	var ct float64
	_, _ = bG, cm
	ag = 0
	bB = m.G0
	b = bB - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ah = m.G1
	cn = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = co
	if l3 == ag {
		goto u
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto u
	}
	ai = l1 + l2<<2
	switch l2 {
	case 0:
		goto J
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 5685
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 24961
	bE = m.G10
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, v+94797, b)
	a = m.M
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if H == 0 {
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bt {
		goto i
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bu
	if bu != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if I == 0 {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bv {
		goto j
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bw
	if bw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	bx = m.G1
	Fn5816(m, bx+5679, 294, bx+2650)
	a = m.M
	t = 0
e:
	m.G0 = b + 96
	return t
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if G == 0 {
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < br {
		goto d
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bs
	if bs != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 5685
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 24961
	ck = m.G10
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, F+94797, b+32)
	a = m.M
	goto c
M:
	s = p + 2
	goto a
N:
	s = p + 3
	goto a
O:
	s = l2 + R
	goto a
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = as + 1
P:
	at = *(*int32)(unsafe.Add(a, uint32(b)+84))
	au = *(*int32)(unsafe.Add(a, uint32(f)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+52))
	aw = *(*int32)(unsafe.Add(a, uint32(au)+56))
	if aw == 0 {
		goto x
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if ax == 0 {
		goto x
	}
	bO = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, f, g)
	a = m.M
	h = bO
y:
	if h == 0 {
		goto Q
	}
	ay = 0
	az = 299
	aA = Fn5930(m, g, at)
	a = m.M
	if ay <= aA {
		goto R
	}
	aB = 0
	ab = aB
	ac = g
	ad = aB
	ae = az
z:
	a9 = m.G1
	Fn5816(m, a9+5679, ae, a9+2650)
	a = m.M
	l = ab
	z = ac
	n = ad
	A = ay
k:
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bd {
		goto A
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = be
	if be != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if l == 0 {
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bf {
		goto l
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bg
	if bg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	if n == 0 {
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bh {
		goto m
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bi
	if bi != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	B = z
	r = A
S:
	bj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bj {
		goto B
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bk
	if bk != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if C == 0 {
		goto n
	}
	bl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bl {
		goto n
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bm
	if bm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	D = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if D == 0 {
		goto o
	}
	bn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bn {
		goto o
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bo
	if bo != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	E = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if E == 0 {
		t = r
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bp {
		t = r
		goto e
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bq
	if bq != 0 {
		t = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	t = r
	goto e
C:
	ap = 3
	aq = l2 & ap
	if aq == ap {
		T = l2
		goto T
	}
	Q = b + 80 + l2<<2
	R = 0
U:
	bJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bJ == 0 {
		goto O
	}
	S = R + 1
	if aq^S != 3 {
		Q = Q + 4
		R = S
		goto U
	}
	T = l2 + S
T:
	if uint32(l2) < 3 {
		goto f
	}
	o = b + 80 + T<<2
	p = T
V:
	bK = *(*int32)(unsafe.Add(a, uint32(o)))
	if bK == 0 {
		s = p
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bL != 0 {
		goto W
	}
	s = p + 1
	goto a
J:
	bH = m.G1
	bI = Fn5894(m, l3, ai, b+64, b+80, l2, u, bH+5685)
	a = m.M
	if bI < 0 {
		goto c
	}
	goto C
u:
	if l2 != 3 {
		goto L
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < am {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = am + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < an {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = an + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	goto f
v:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = al + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	bC = m.G1
	bD = Fn5894(m, l3, ai, b+64, b+80, l2, u, bC+5685)
	a = m.M
	if bD < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto C
w:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ak {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ak + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	goto v
K:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aj {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aj + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	goto w
W:
	bM = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bM == 0 {
		goto M
	}
	bN = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bN == 0 {
		goto N
	}
	ar = p + 4
	if ar != 3 {
		o = o + 16
		p = ar
		goto V
	}
	goto f
x:
	if av == 0 {
		goto ad
	}
	bP = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if bP != 0 {
		bQ = Fn5928(m, f, g)
		a = m.M
		h = bQ
		goto y
	}
ad:
	bR = Fn5929(m, f, g)
	a = m.M
	h = bR
	goto y
ae:
	ba = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bb {
		l = x
		z = d
		n = y
		A = ba
		goto k
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = bb + 1
	l = x
	z = d
	n = y
	A = bc
	goto k
R:
	aD = 0
	d = g
	j = aD
	k = aD
	aE = aA
af:
	if aE != 0 {
		goto ag
	}
	x = k
	y = j
ah:
	cj = m.Env.PyObject_SetItem(m, f, d, h)
	a = m.M
	if 0 <= cj {
		goto ae
	}
	ab = x
	ac = d
	ad = y
	ae = 307
	goto z
Q:
	aC = m.G1
	Fn5816(m, aC+5679, 296, aC+2650)
	a = m.M
	B = g
	r = 0
	goto S
p:
	ab = e
	ac = Z
	ad = i
	ae = aa
	goto z
D:
	a8 = m.G1
	Fn5816(m, a8+5679, a7, a8+2650)
	a = m.M
	l = a6
	z = d
	n = j
	A = 0
	goto k
g:
	a6 = k
	a7 = 300
	goto D
ai:
	if 1073741823 < X {
		goto g
	}
	a5 = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto g
E:
	Z = e
	aa = az
	goto p
ag:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bS = m.G34
	bT = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[62])))
	if aF != bS {
		goto aj
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if U&1 == 0 {
		goto ak
	}
	bU = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	c = bU
b:
	if c == 0 {
		goto g
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b5 = m.G34
	b6 = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[62])))
	if b4 != b5 {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if V&1 == 0 {
		goto al
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if aM <= 1073741823 {
		goto am
	}
	e = c
r:
	if k == 0 {
		goto s
	}
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aS {
		goto s
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aT
	if aT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+52))
	aW = *(*int32)(unsafe.Add(a, uint32(aU)+56))
	if aW == 0 {
		goto F
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if aX == 0 {
		goto F
	}
	ce = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	i = ce
G:
	if i != 0 {
		goto an
	}
	a6 = e
	a7 = 301
	goto D
ao:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aH != 0 {
		goto ap
	}
	aK = aJ
aq:
	b3 = m.Env.PyLong_FromLong(m, aK+-1)
	a = m.M
	c = b3
	goto b
aj:
	b0 = m.G33
	if aF != b0 {
		goto ar
	}
	ct = *(*float64)(unsafe.Add(a, uint32(d)+8))
	b1 = m.Env.PyFloat_FromDouble(m, base.F64_add(ct, float64(-1)))
	a = m.M
	c = b1
	goto b
ak:
	aH = U & 2
	aI = int32(uint32(U) >> 3)
	if aI == 1 {
		goto ao
	}
	if aI != 2 {
		goto as
	}
	cp = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	cq = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	by = cp<<30 | cq
	if aH != 0 {
		goto at
	}
	bz = by
au:
	bV = m.Env.PyLong_FromLongLong(m, bz+-1)
	a = m.M
	c = bV
	goto b
as:
	bW = m.G34
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+48))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	bZ = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, d, aG)
	a = m.M
	c = bZ
	goto b
at:
	bz = 0 - by
	goto au
ar:
	b2 = m.Env.PyNumber_Subtract(m, d, aG)
	a = m.M
	c = b2
	goto b
ap:
	aK = 0 - aJ
	goto aq
H:
	if 1073741823 < Y {
		e = w
		goto r
	}
	aR = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		e = w
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = w
	goto r
h:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if q == 0 {
		goto ai
	}
	w = q
	Y = X
	goto H
av:
	cd = m.Env.PyLong_FromLong(m, int32(uint32(W)>>1))
	a = m.M
	q = cd
	goto h
q:
	cc = m.Env.PyNumber_Rshift(m, c, aL)
	a = m.M
	q = cc
	goto h
al:
	aO = V & 2
	aP = int32(uint32(V) >> 3)
	if aP == 1 {
		goto aw
	}
	if aP != 2 {
		goto ax
	}
	cr = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	cs = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	bA = cr<<30 | cs
	if aO != 0 {
		goto ay
	}
	af = bA
az:
	if af < 0 {
		goto q
	}
	b7 = m.Env.PyLong_FromLongLong(m, int64(uint64(af)>>1))
	a = m.M
	q = b7
	goto h
am:
	aN = aM + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	w = c
	Y = aN
	goto H
aw:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aO != 0 {
		goto aA
	}
	W = aQ
aB:
	if 0 <= W {
		goto av
	}
	goto q
ax:
	b8 = m.G34
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+48))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+48))
	cb = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, c, aL)
	a = m.M
	q = cb
	goto h
ay:
	af = 0 - bA
	goto az
aA:
	W = 0 - aQ
	goto aB
F:
	if aV == 0 {
		goto aC
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	if cf != 0 {
		cg = Fn5928(m, f, e)
		a = m.M
		i = cg
		goto G
	}
aC:
	ch = Fn5929(m, f, e)
	a = m.M
	i = ch
	goto G
an:
	if j == 0 {
		goto t
	}
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		goto t
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	if aZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	a0 = Fn5913(m, i, h)
	a = m.M
	if !(0 <= a0) {
		Z = d
		aa = 302
		goto p
	}
	if a0 == 0 {
		x = e
		y = i
		goto ah
	}
	ci = m.Env.PyObject_SetItem(m, f, d, i)
	a = m.M
	if !(0 <= ci) {
		Z = d
		aa = 303
		goto p
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a1 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a1 + 1
aD:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto I
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	a4 = Fn5930(m, e, at)
	a = m.M
	if 0 <= a4 {
		d = e
		j = i
		k = e
		aE = a4
		goto af
	}
	goto E
	goto E
}
func Fn6960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bj, b, ab, bk, y, ac, L, ad, N, ae, bl, bm, O, af, P, ag int32
	var z, bn, bo, bp, bq, br, ah, Q, R, ai, bs, aj, ak, S, n, o int32
	var bt, bu, bv, bw, al, bx, by, f, p, bz, d, T, am, an, bA, bB int32
	var U, bC, bD, j, ao, bE, bF, A, ap, aq, ar, as, at, au, bG, av int32
	var bH, aw, bI, bJ, g, bK, ax, bL, ay, bM, bN, e, az, aA, aB, bO int32
	var V, bP, t, aC, aD, bQ, bR, bS, aE, aF, h, bT, aG, bU, aH, bV int32
	var bW, q, aI, aJ, aK, aL, aM, aN, bX, bY, aO, bZ, b0, i, aP, aQ int32
	var aR, b1, b2, u, b3, b4, b5, b6, v, b7, b8, aS, aT, b9, ca, cb int32
	var cc, cd, c, W, aU, ce, cf, aV, aW, aX, cg, B, X, aY, C, aZ int32
	var a0, a1, r, s, a2, a3, D, a4, E, Y, Z, a5, F, a6, aa, a7 int32
	var k, a8, a9, l, G, ba, bb, H, bc, bd, w, I, ch, ci, cj, J int32
	var be, bf, K, bg, bh, bi, x int32
	var ck int64
	_, _ = bp, cj
	bj = m.G0
	b = bj - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ab = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bk
	ck = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ck
	if l3 == 0 {
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto c
	}
	if y == 0 {
		goto p
	}
	ac = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto q
	case 2:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z + 56627
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z + 24961
	bn = m.G10
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, z+94797, b+16)
	a = m.M
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bg {
		goto j
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bh
	if bh != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	bi = m.G1
	Fn6886(m, bi+56600, 220, bi+3352)
	a = m.M
	x = 0
e:
	m.G0 = b + 96
	return x
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		goto d
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bf
	if bf != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I + 56627
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I + 24961
	ch = m.G10
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, I+94797, b+48)
	a = m.M
	goto c
L:
	w = n + 2
	goto a
M:
	w = n + 3
	goto a
f:
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	p = 0
	bz = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[65])))
	d = Fn6882(m, bz, p, p, p, p)
	a = m.M
	if d == p {
		goto N
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		an = T
		goto O
	}
	am = T + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	an = am
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	bA = m.G41
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bB
	U = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bD
	j = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[68])))
	if j == 0 {
		goto P
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ao + 1
Q:
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[69])))
	A = m.Env.PyObject_VectorcallMethod(m, bF, b+80, int32(-2147483645), j)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto s
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if A != 0 {
		goto R
	}
	F = 223
k:
	a6 = m.G1
	Fn6886(m, a6+56600, F, a6+3352)
	a = m.M
t:
	k = 0
g:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		l = k
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		l = k
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = k
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G == 0 {
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ba {
		goto m
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bb
	if bb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		x = l
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bc {
		x = l
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bd
	if bd != 0 {
		x = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	x = l
	goto e
u:
	ah = (2 - l2) & 3
	if ah == 0 {
		S = l2
		goto S
	}
	Q = l2
	R = b + 72 + l2<<2
	ai = ah
T:
	bs = *(*int32)(unsafe.Add(a, uint32(R)))
	if bs == 0 {
		w = Q
		goto a
	}
	aj = Q + 1
	ak = ai + -1
	if ak != 0 {
		Q = aj
		R = R + 4
		ai = ak
		goto T
	}
	S = aj
S:
	if uint32(l2+1) < 3 {
		goto f
	}
	n = S
	o = b + 72 + S<<2
U:
	bt = *(*int32)(unsafe.Add(a, uint32(o)))
	if bt == 0 {
		w = n
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bu != 0 {
		goto V
	}
	w = n + 1
	goto a
I:
	bq = m.G1
	br = Fn6942(m, l3, ac, b+80, b+72, l2, y, bq+56627)
	a = m.M
	if br < 0 {
		goto c
	}
	goto u
p:
	if l2 != 2 {
		goto K
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	goto f
q:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	bl = m.G1
	bm = Fn6942(m, l3, ac, b+80, b+72, l2, y, bl+56627)
	a = m.M
	if bm < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto u
J:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto q
V:
	bv = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bv == 0 {
		goto L
	}
	bw = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bw == 0 {
		goto M
	}
	al = n + 4
	if al != 2 {
		n = al
		o = o + 16
		goto U
	}
	goto f
n:
	a7 = m.G1
	Fn6886(m, a7+56600, aa, a7+3352)
	a = m.M
	goto t
v:
	if 1073741823 < Z {
		F = E
		goto k
	}
	a5 = Z + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = a5
	if a5 != 0 {
		F = E
		goto k
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	F = E
	goto k
h:
	a4 = m.G1
	Fn6886(m, a4+56600, D, a4+3352)
	a = m.M
	goto t
i:
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a2 {
		D = s
		goto h
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a3
	if a3 != 0 {
		D = s
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	D = s
	goto h
w:
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		goto x
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	a1 = 226
	if e == 0 {
		D = a1
		goto h
	}
	r = e
	s = a1
	goto i
o:
	bT = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[70])))
	bU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if aH == 0 {
		goto aa
	}
	bV = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, h, aG)
	a = m.M
	q = bV
ab:
	if q == 0 {
		C = h
		goto w
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aI {
		goto y
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ
	if aJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto z
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aM {
		goto A
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aN
	if aN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	if e != q {
		goto ac
	}
	bX = m.G67
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	Fn6953(m, bY)
	a = m.M
	aa = 227
	goto n
N:
	aF = m.G1
	Fn6886(m, aF+56600, 222, aF+3352)
	a = m.M
	l = p
	goto l
P:
	E = 223
	Y = d
	Z = an
	goto v
R:
	at = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < at {
		goto B
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = au
	if au != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
B:
	bG = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[70])))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if aw == 0 {
		goto ad
	}
	bI = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, f, av)
	a = m.M
	g = bI
ae:
	if g != 0 {
		goto af
	}
	aa = 226
	goto n
ad:
	bJ = m.Env.PyObject_GetAttr(m, f, av)
	a = m.M
	g = bJ
	goto ae
af:
	bK = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[71])))
	bL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if ay == 0 {
		goto ag
	}
	bM = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, g, ax)
	a = m.M
	e = bM
ah:
	if e == 0 {
		C = g
		goto w
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto C
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	aB = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[72])))
	V = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[73])))
	bP = *(*int32)(unsafe.Add(a, uint32(V)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bO, V, bP)
	a = m.M
	if t == 0 {
		goto ai
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		h = t
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aC + 1
	h = t
	goto o
ag:
	bN = m.Env.PyObject_GetAttr(m, g, ax)
	a = m.M
	e = bN
	goto ah
ai:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto D
	}
	bQ = m.G15
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, aD, bR)
	a = m.M
	if bS != 0 {
		goto aj
	}
	r = e
	s = 226
	goto i
D:
	aE = Fn6903(m, V)
	a = m.M
	if aE != 0 {
		h = aE
		goto o
	}
	r = e
	s = 226
	goto i
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
aa:
	bW = m.Env.PyObject_GetAttr(m, h, aG)
	a = m.M
	q = bW
	goto ab
ac:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aO {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aO + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = by
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	i = m.Env.PyObject_VectorcallMethod(m, b0, b+80, int32(-2147483646), int32(0))
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto E
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	if i == 0 {
		aa = 228
		goto n
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b1 = m.G9
	b2 = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[74])))
	if aR == b1 {
		goto al
	}
	b3 = m.G32
	if aR != b3 {
		goto am
	}
al:
	b4 = m.Env.PyDict_GetItemRef(m, i, u, b+80)
	a = m.M
	if b4 != 0 {
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+87)))
	if b6&4 == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = m.Env.PyTuple_Pack(m, int32(1), b)
	a = m.M
	if v == 0 {
		goto b
	}
	b7 = m.G46
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	m.Env.PyErr_SetObject(m, b8, v)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aS {
		goto b
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aT
	if aT != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c = b9
F:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if c != 0 {
		goto ao
	}
	E = 228
	Y = i
	Z = W
	goto v
am:
	cd = m.Env.PyObject_GetItem(m, i, u)
	a = m.M
	c = cd
	goto F
b:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c = cc
	goto F
an:
	ca = m.G46
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	m.Env.PyErr_SetObject(m, cb, u)
	a = m.M
	goto b
ao:
	if 1073741823 < W {
		goto G
	}
	aU = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cf = m.G34
	if ce != cf {
		goto ap
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV <= 1073741823 {
		goto aq
	}
	k = c
	goto g
H:
	if 1073741823 < X {
		k = B
		goto g
	}
	aY = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		k = B
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = B
	goto g
ap:
	aX = m.Env.PyNumber_Long(m, c)
	a = m.M
	if aX != 0 {
		goto ar
	}
	r = c
	s = 228
	goto i
aq:
	aW = aV + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	B = c
	X = aW
	goto H
ar:
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	B = aX
	X = cg
	goto H
}
func Fn7818(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bV, h, b, bW, bX, ao, bY, bZ, b0, v, b1, ap, b2, aq, b3, b4 int32
	var Q, b5, b6, ar, b7, R, b8, w, as, at, b9, ca, cb, au, av, aw int32
	var cc, cd, x, ax, ce, cf, ay, az, E, cg, aA, aB, aC, ch, ci, S int32
	var c, y, n, cj, ck, aD, cl, T, aE, U, aF, aG, V, W, aH, aI int32
	var cm, cn, co, aJ, aK, X, aL, F, aM, aN, Y, aO, cp, k, cq, cr int32
	var Z, aa, aP, aQ, aR, aS, z, o, aT, aU, cs, aV, aW, aX, aY, aZ int32
	var G, a0, a1, a2, a3, a4, a5, a6, ct, cu, cv, ab, a7, cw, a8, H int32
	var a9, ba, i, cx, bb, ac, cy, bc, cz, cA, p, cB, cC, ad, ae, bd int32
	var be, bf, bg, q, bh, A, bi, cD, d, bj, bk, bl, bm, bn, bo, bp int32
	var cE, cF, bq, br, bs, r, cG, bt, cH, I, af, J, K, bu, B, s int32
	var j, t, l, cI, cJ, bv, cK, ag, bw, ah, bx, by, ai, aj, bz, bA int32
	var cL, cM, cN, u, bB, bC, bD, bE, bF, bG, ak, bH, bI, bJ, bK, al int32
	var bL, L, bM, bN, cO, cP, cQ, am, bO, cR, bP, N, bQ, bR, e, f int32
	var C, D, bS, bT, g, an, cS, bU, O, P int32
	bV = m.G0
	h = bV - 16
	m.G0 = h
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bW {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	default:
		P = 0
	}
h:
	m.G0 = h + 16
	return P
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7732(m, l0)
	a = m.M
	P = O
	goto h
a:
	an = 0
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cS == an {
		O = an
		goto d
	}
	bU = m.G1
	Fn7825(m)
	a = m.M
	Fn7722(m, bU+43927, g, bU+1923)
	a = m.M
	O = an
	goto d
i:
	bS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bS {
		g = C
		goto a
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bT
	if bT != 0 {
		g = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	g = C
	goto a
b:
	if f == 0 {
		g = e
		goto a
	}
	C = e
	D = f
	goto i
s:
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bL
	if L == 0 {
		goto j
	}
	bM = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bM {
		goto j
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bN
	if bN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cQ = m.Env.PySet_Add(m, cO, cP)
	a = m.M
	if cQ != -1 {
		goto L
	}
	e = 13
	f = al
	goto b
t:
	ak = 12
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bH {
		e = ak
		f = r
		goto b
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bI
	if bI != 0 {
		e = ak
		f = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = ak
	f = r
	goto b
c:
	bE = m.G5
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < bF {
		O = bE
		goto d
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(bG))) = bF + 1
	O = bG
	goto d
u:
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	goto c
e:
	bB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bB {
		goto c
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bC
	if bC != 0 {
		goto c
	}
	bD = u
	goto u
M:
	bz = m.T0[s].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if bz != 0 {
		bJ = B
		bK = s
		al = j
		bL = bz
		goto s
	}
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		u = j
		goto e
	}
	cL = m.G25
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = Fn7746(m, bA, cM)
	a = m.M
	if cN != 0 {
		goto N
	}
	e = 12
	f = j
	goto b
v:
	cI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cJ = m.G30
	bv = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if cI != cJ {
		goto O
	}
	if bv <= t {
		u = l
		goto e
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(cK+t<<2)))
	bw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bw < 1073741824 {
		by = bw
		ai = ag
		goto w
	}
	aj = ag
x:
	bJ = t + 1
	bK = 0
	al = l
	bL = aj
	goto s
f:
	if s != 0 {
		goto M
	}
	t = B
	l = j
	goto v
k:
	cx = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[75])))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cy = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(cy)+72))
	if bc == 0 {
		goto P
	}
	cz = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, ac, bb)
	a = m.M
	p = cz
Q:
	if p != 0 {
		goto R
	}
	C = 12
	D = i
	goto i
l:
	n = S
S:
	if y != 0 {
		goto T
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ck = m.G30
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cj != ck {
		goto U
	}
	if aD <= n {
		goto g
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = *(*int32)(unsafe.Add(a, uint32(cl+n<<2)))
	aE = *(*int32)(unsafe.Add(a, uint32(T)))
	if aE < 1073741824 {
		aG = aE
		V = T
		goto y
	}
	W = T
z:
	X = n + 1
	aL = W
V:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aL
	if F == 0 {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aM {
		goto m
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aN
	if aN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aO {
		k = Y
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aO + 1
	cp = *(*int32)(unsafe.Add(a, uint32(b)+20))
	k = cp
W:
	cq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cr = m.G21
	if cq == cr {
		goto X
	}
	z = k
	o = 0
	aT = -2147483647
	aU = h + 8
Y:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	cs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cs
	aV = Fn7744(m, z, aU, aT)
	a = m.M
	if o == 0 {
		goto n
	}
	aW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aW {
		goto n
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aX
	if aX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto A
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	if aV != 0 {
		goto Z
	}
	e = 17
	f = c
	goto b
K:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC
	if l2 == aC {
		goto aa
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+36))
	S = ci
	c = aB
	y = ch
	goto l
ab:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ce = m.G30
	if ax == ce {
		goto ac
	}
	cf = m.G31
	if ax != cf {
		goto ad
	}
ac:
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		az = 0
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ay + 1
	az = 0
ae:
	S = 0
	c = x
	y = az
	goto l
J:
	av = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw
	if l2 == aw {
		goto af
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+36))
	B = cd
	s = cc
	j = av
	goto f
I:
	bX = m.G5
	if l2 == bX {
		goto ag
	}
	ao = 5
	if l2 == 0 {
		g = ao
		goto a
	}
	bY = m.G1
	bZ = m.G10
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	m.Env.PyErr_SetString(m, b0, bY+32934)
	a = m.M
	g = ao
	goto a
ag:
	v = m.Env.PySet_New(m, int32(0))
	a = m.M
	if v == 0 {
		g = 9
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	b1 = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[76])))
	b2 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	if aq == 0 {
		goto ah
	}
	b3 = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, v, ap)
	a = m.M
	Q = b3
ai:
	if Q != 0 {
		goto aj
	}
	g = 10
	goto a
ah:
	b4 = m.Env.PyObject_GetAttr(m, v, ap)
	a = m.M
	Q = b4
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b6 = m.G5
	if b5 != b6 {
		goto ab
	}
	ar = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[77])))
	R = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[78])))
	b8 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, b7, R, b8)
	a = m.M
	if w == 0 {
		goto ak
	}
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < as {
		i = w
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = as + 1
	i = w
	goto k
ak:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto B
	}
	b9 = m.G15
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, at, ca)
	a = m.M
	if cb != 0 {
		goto al
	}
	g = 12
	goto a
B:
	au = Fn7745(m, R)
	a = m.M
	if au != 0 {
		i = au
		goto k
	}
	g = 12
	goto a
al:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
af:
	e = 14
	f = av
	goto b
ad:
	E = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if E == 0 {
		g = 16
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(cg)+112))
	if aA != 0 {
		S = -1
		c = E
		y = aA
		goto l
	}
	C = 16
	D = E
	goto i
aa:
	e = 20
	f = aB
	goto b
am:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cv = m.Env.PySet_Add(m, ct, cu)
	a = m.M
	if cv != -1 {
		goto an
	}
	e = 19
	f = c
	goto b
g:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto c
	}
	bD = c
	goto u
T:
	aH = m.T0[y].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aH != 0 {
		X = n
		aL = aH
		goto V
	}
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto g
	}
	cm = m.G25
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = Fn7746(m, aI, cn)
	a = m.M
	if co != 0 {
		goto ao
	}
	e = 16
	f = c
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(V))) = aG + 1
	W = V
	goto z
U:
	if aD <= n {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+16+n<<2)))
	aF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aF {
		W = U
		goto z
	}
	aG = aF
	V = U
	goto y
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
X:
	Z = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aP {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aP + 1
ap:
	aQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aQ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aQ + 1
aq:
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aS
	if aS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	z = Z
	o = aa
	aT = 2
	aU = h + 4
	goto Y
Z:
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aV
	if G == 0 {
		goto o
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a0 {
		goto o
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a1
	if a1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a4 = m.Env.PySet_Contains(m, a2, a3)
	a = m.M
	if -1 < a4 {
		a6 = a4
		goto D
	}
	a5 = Fn7824(m, a2, a3)
	a = m.M
	if 0 <= a5 {
		a6 = a5
		goto D
	}
	e = 18
	f = c
	goto b
D:
	if a6 != 0 {
		n = X
		goto S
	}
	goto am
an:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a7 {
		a8 = ab
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a7 + 1
	cw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a8 = cw
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if H == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a9 {
		goto p
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ba
	if ba != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	P = a8
	goto h
P:
	cA = m.Env.PyObject_GetAttr(m, ac, bb)
	a = m.M
	p = cA
	goto Q
R:
	cB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cC = m.G21
	if cB == cC {
		goto as
	}
	q = 0
	bh = h + 8
	A = i
	bi = -2147483646
at:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = q
	cD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cD
	d = Fn7744(m, A, bh, bi)
	a = m.M
	if q == 0 {
		goto q
	}
	bj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bj {
		goto q
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bk
	if bk != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	bl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bl {
		goto E
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bm
	if bm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	bn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bn {
		goto F
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bo
	if bo != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	if d != 0 {
		goto au
	}
	g = 12
	goto a
as:
	ad = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bd {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bd + 1
av:
	be = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < be {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = be + 1
aw:
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bf {
		goto G
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bg
	if bg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	q = ae
	bh = h + 4
	A = ad
	bi = 3
	goto at
au:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cE = m.G30
	if bp == cE {
		goto ax
	}
	cF = m.G31
	if bp != cF {
		goto ay
	}
ax:
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if bq <= 1073741823 {
		goto az
	}
	t = 0
	l = d
	goto v
H:
	if 1073741823 < af {
		B = I
		s = J
		j = K
		goto f
	}
	bu = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bu
	if bu != 0 {
		B = I
		s = J
		j = K
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	B = I
	s = J
	j = K
	goto f
ay:
	r = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if r == 0 {
		goto t
	}
	cG = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(cG)+112))
	if bt == 0 {
		goto t
	}
	cH = *(*int32)(unsafe.Add(a, uint32(d)))
	I = -1
	af = cH
	J = bt
	K = r
	goto H
az:
	br = bq + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = br
	bs = 0
	I = bs
	af = br
	J = bs
	K = d
	goto H
w:
	*(*int32)(unsafe.Add(a, uint32(ai))) = by + 1
	aj = ai
	goto x
O:
	if bv <= t {
		u = l
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l+t<<2+16)))
	bx = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bx {
		aj = ah
		goto x
	}
	by = bx
	ai = ah
	goto w
N:
	m.Env.PyErr_Clear(m)
	a = m.M
	u = j
	goto e
L:
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bO {
		bP = am
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bO + 1
	cR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bP = cR
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bJ
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if N == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bQ {
		goto r
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bR
	if bR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	P = bP
	goto h
}
func Fn7833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bv, b, X, bw, y, Y, J, Z, K, aa, bx, by, L, ab, N, ac int32
	var z, bz, bA, bB, bC, bD, ad, O, P, ae, bE, af, ag, Q, q, r int32
	var bF, bG, bH, bI, ah, k, c, ai, bJ, bK, d, aj, ak, bL, bM, bN int32
	var bO, al, am, an, ao, ap, aq, ar, s, bP, R, l, bQ, as, S, at int32
	var T, au, bR, n, g, h, av, aw, ax, ay, bS, bT, bU, bV, j, az int32
	var aA, o, aB, aC, bW, aD, bX, aE, bY, bZ, i, U, aF, aG, aH, aI int32
	var b0, b1, b2, b3, e, aJ, aK, aL, b4, b5, aM, A, aN, V, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, b6, b7, b8, b9 int32
	var ca, cb, cc, cd, a2, B, a3, a4, a5, ce, a6, cf, cg, a7, a8, a9 int32
	var p, t, C, ba, D, bb, bc, bd, be, bf, bg, bh, bi, bj, W, u int32
	var v, bk, bl, f, E, bm, bn, F, bo, bp, w, G, ch, ci, cj, H int32
	var bq, br, I, bs, bt, bu, x int32
	var ck int64
	_, _, _ = bB, ca, cj
	bv = m.G0
	b = bv - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	X = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bw
	ck = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ck
	if l3 == 0 {
		goto u
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto c
	}
	if y == 0 {
		goto u
	}
	Y = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto v
	case 2:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z + 76461
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z + 24961
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, z+94797, b+16)
	a = m.M
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if I == 0 {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bs {
		goto i
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bt
	if bt != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	bu = m.G1
	Fn7722(m, bu+76236, 120, bu+1923)
	a = m.M
	x = 0
e:
	m.G0 = b + 96
	return x
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if H == 0 {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bq {
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = br
	if br != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G + 76461
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G + 24961
	ch = m.G10
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, G+94797, b+48)
	a = m.M
	goto c
L:
	w = q + 2
	goto b
M:
	w = q + 3
	goto b
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+92))
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ai + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	d = m.Env.PyObject_VectorcallMethod(m, bK, b+72, int32(-2147483646), int32(0))
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto w
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if d == 0 {
		goto g
	}
	bL = m.G12
	if d == bL {
		goto x
	}
	bM = m.G11
	if d == bM {
		goto x
	}
	bN = m.G5
	if d != bN {
		goto O
	}
x:
	bO = m.G12
	am = base.B2i32(d == bO)
P:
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
	if am != 0 {
		goto Q
	}
	ap = m.G11
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
		f = ap
		goto a
	}
	ar = m.G11
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq + 1
	f = ar
a:
	E = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if E == 0 {
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bm {
		goto j
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bn
	if bn != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if F == 0 {
		x = f
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bo {
		x = f
		goto e
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bp
	if bp != 0 {
		x = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	x = f
	goto e
z:
	ad = (2 - l2) & 3
	if ad == 0 {
		Q = l2
		goto R
	}
	O = l2
	P = b + 88 + l2<<2
	ae = ad
S:
	bE = *(*int32)(unsafe.Add(a, uint32(P)))
	if bE == 0 {
		w = O
		goto b
	}
	af = O + 1
	ag = ae + -1
	if ag != 0 {
		O = af
		P = P + 4
		ae = ag
		goto S
	}
	Q = af
R:
	if uint32(l2+1) < 3 {
		goto f
	}
	q = Q
	r = b + 88 + Q<<2
T:
	bF = *(*int32)(unsafe.Add(a, uint32(r)))
	if bF == 0 {
		w = q
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bG != 0 {
		goto U
	}
	w = q + 1
	goto b
I:
	bC = m.G1
	bD = Fn7817(m, l3, Y, b+72, b+88, l2, y, bC+76461)
	a = m.M
	if bD < 0 {
		goto c
	}
	goto z
u:
	if l2 != 2 {
		goto K
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ab {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ab + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	goto f
v:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aa {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aa + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	bx = m.G1
	by = Fn7817(m, l3, Y, b+72, b+88, l2, y, bx+76461)
	a = m.M
	if by < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto z
J:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	goto v
U:
	bH = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bH == 0 {
		goto L
	}
	bI = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bI == 0 {
		goto M
	}
	ah = q + 4
	if ah != 2 {
		q = ah
		r = r + 16
		goto T
	}
	goto f
k:
	bk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bk {
		f = u
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bl
	if bl != 0 {
		f = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	f = u
	goto a
h:
	ba = *(*int32)(unsafe.Add(a, uint32(s)+92))
	D = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = n
	if D == 0 {
		goto l
	}
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bb {
		goto l
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bc
	if bc != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	if g == 0 {
		goto m
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		goto m
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	if be != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if h == 0 {
		goto n
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto n
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	if bg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	if p == 0 {
		goto o
	}
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bh {
		goto o
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bi
	if bi != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	bj = m.G1
	Fn7722(m, bj+76236, C, bj+1923)
	a = m.M
	W = 0
	if t == W {
		f = W
		goto a
	}
	u = W
	v = t
	goto k
g:
	a9 = m.G1
	Fn7722(m, a9+76236, 121, a9+1923)
	a = m.M
	f = 0
	goto a
Z:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		goto g
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto g
O:
	al = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if al < 0 {
		goto Z
	}
	am = al
	goto P
Q:
	s = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(s)+92))
	R = bP
aa:
	l = *(*int32)(unsafe.Add(a, uint32(R)))
	if l == 0 {
		goto ab
	}
	bQ = m.G5
	if l != bQ {
		goto ac
	}
ab:
	as = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if as != 0 {
		R = as
		goto aa
	}
	S = 0
	n = S
	g = S
	h = S
ad:
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+52))
	ax = *(*int32)(unsafe.Add(a, uint32(av)+56))
	if ax == 0 {
		goto A
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if ay == 0 {
		goto A
	}
	bS = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, c, k)
	a = m.M
	j = bS
B:
	if j == 0 {
		goto C
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+112))
	if aA == 0 {
		goto ae
	}
	o = m.T0[aA].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if o != 0 {
		goto af
	}
	Fn7836(m)
	a = m.M
C:
	Fn7707(m, j)
	a = m.M
	cb = m.G25
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = Fn7828(m, s, cc)
	a = m.M
	if cd != 0 {
		goto ag
	}
	a2 = 0
	p = a2
	t = a2
	C = 125
	goto h
ac:
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = at + 1
ah:
	T = *(*int32)(unsafe.Add(a, uint32(l)+4))
	au = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < au {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = au + 1
ai:
	bR = m.Env.PyException_GetTraceback(m, l)
	a = m.M
	n = l
	g = T
	h = bR
	goto ad
A:
	if aw == 0 {
		goto aj
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if bT != 0 {
		bU = Fn7834(m, c, k)
		a = m.M
		j = bU
		goto B
	}
aj:
	bV = Fn7835(m, c, k)
	a = m.M
	j = bV
	goto B
ae:
	b6 = *(*int32)(unsafe.Add(a, uint32(az)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = b6
	b7 = m.G1
	b8 = m.G10
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, b7+32630, b)
	a = m.M
	goto C
af:
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto D
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	bW = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[82])))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if aE == 0 {
		goto ak
	}
	bY = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, c, aD)
	a = m.M
	i = bY
al:
	U = 129
	if i != 0 {
		goto am
	}
	p = 0
	t = o
	C = U
	goto h
ak:
	bZ = m.Env.PyObject_GetAttr(m, c, aD)
	a = m.M
	i = bZ
	goto al
am:
	aF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+52))
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+56))
	if aH == 0 {
		goto E
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if aI == 0 {
		goto E
	}
	b0 = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, i, k)
	a = m.M
	e = b0
F:
	if e == 0 {
		p = i
		t = o
		C = U
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto G
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	if aK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aL + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	aM = 0
	A = m.Env.PyObject_VectorcallMethod(m, b5, b+72, int32(-2147483646), aM)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		goto p
	}
	V = aN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		aP = V
		goto ao
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aO {
		goto p
	}
	aP = aO
ao:
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if A == 0 {
		p = aM
		t = o
		C = U
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aR {
		goto H
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aS
	if aS != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
H:
	if g == 0 {
		goto q
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aT {
		goto q
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aU
	if aU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	if n == 0 {
		goto r
	}
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aV {
		goto r
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aW
	if aW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if h == 0 {
		goto s
	}
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aX {
		goto s
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	if aY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	aZ = m.G12
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < a0 {
		u = aZ
		v = o
		goto k
	}
	a1 = m.G12
	*(*int32)(unsafe.Add(a, uint32(a1))) = a0 + 1
	u = a1
	v = o
	goto k
E:
	if aG == 0 {
		goto ap
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	if b1 != 0 {
		b2 = Fn7834(m, i, k)
		a = m.M
		e = b2
		goto F
	}
ap:
	b3 = Fn7835(m, i, k)
	a = m.M
	e = b3
	goto F
ag:
	B = *(*int32)(unsafe.Add(a, uint32(s)+88))
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = a3
	if B == a3 {
		goto t
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a4 {
		goto t
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a5
	if a5 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	ce = m.G11
	a6 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < a6 {
		goto aq
	}
	cf = m.G11
	*(*int32)(unsafe.Add(a, uint32(cf))) = a6 + 1
aq:
	Fn7829(m, s, g, n, h)
	a = m.M
	cg = m.G11
	f = cg
	goto a
}
func Fn8355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bW, b, at, bX, G, au, T, av, U, aw, bY, bZ, V, ax, W, ay int32
	var H, b0, b1, b2, b3, b4, az, X, Y, aA, b5, aB, aC, Z, t, u int32
	var b6, b7, b8, b9, aD, aE, d, c, ca, aa, cb, w, aF, aG, cc, cd int32
	var ce, aH, p, aI, aJ, aK, cf, I, aL, cg, aM, ch, aN, ci, cj, h int32
	var ab, ac, ck, aO, cl, aP, cm, cn, q, aQ, aR, aS, ad, aT, aU, aV int32
	var aW, aX, aY, aZ, co, a0, J, K, cp, cq, cr, a1, e, cs, L, ct int32
	var cu, cv, a2, i, a3, cw, cx, a4, x, cy, cz, a5, a6, a7, a8, a9 int32
	var y, ba, bb, bc, bd, be, cA, cB, z, bf, bg, v, bh, bi, cC, bj int32
	var cD, bk, cE, cF, j, ae, af, cG, bl, cH, bm, cI, cJ, r, bn, bo int32
	var bp, bq, br, bs, bt, cK, bu, cL, bv, cM, cN, k, ag, N, cO, bw int32
	var cP, bx, cQ, cR, s, O, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, l, n, bK, A, B, C, D, ah, ai, aj, ak, al, am, an int32
	var ao, ap, aq, ar, bL, as, bM, f, g, bN, bO, o, P, bP, bQ, E int32
	var Q, cS, cT, cU, R, bR, bS, S, bT, bU, bV, F int32
	var cV int64
	_, _ = b2, cU
	bW = m.G0
	b = bW - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	at = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bX
	cV = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cV
	if l3 == 0 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto e
	}
	if G == 0 {
		goto l
	}
	au = l1 + l2<<2
	switch l2 {
	case 0:
		goto D
	case 1:
		goto m
	case 2:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 69088
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 24961
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, H+94797, b)
	a = m.M
f:
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S == 0 {
		goto j
	}
	bT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bT {
		goto j
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bU
	if bU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	bV = m.G1
	Fn8063(m, bV+68854, 576, bV+1558)
	a = m.M
	F = 0
g:
	m.G0 = b + 96
	return F
e:
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R == 0 {
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bR {
		goto f
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bS
	if bS != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 69088
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 24961
	cS = m.G10
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, Q+94797, b+32)
	a = m.M
	goto e
G:
	E = t + 2
	goto c
H:
	E = t + 3
	goto c
h:
	aE = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ca = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[86])))
	aa = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[87])))
	cb = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, ca, aa, cb)
	a = m.M
	if w == 0 {
		goto I
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		p = w
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aF + 1
	p = w
n:
	aI = m.Env.PyObject_IsInstance(m, d, p)
	a = m.M
	if aI != -1 {
		goto J
	}
	aQ = p
	aR = 0
	aS = 577
K:
	ad = 0
	am = ad
	an = aQ
	ao = ad
	ap = ad
	aq = aR
	ar = aS
o:
	Fn8022(m, an)
	a = m.M
	Fn8022(m, am)
	a = m.M
	Fn8022(m, ao)
	a = m.M
	Fn8022(m, aq)
	a = m.M
	Fn8022(m, ap)
	a = m.M
	bL = m.G1
	Fn8063(m, bL+68854, ar, bL+1558)
	a = m.M
	as = 0
	bM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bM == as {
		o = as
		goto i
	}
	f = as
	g = bM
b:
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bN {
		o = f
		goto i
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bO
	if bO != 0 {
		o = f
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	o = f
i:
	P = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if P == 0 {
		F = o
		goto g
	}
	bP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bP {
		F = o
		goto g
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bQ
	if bQ != 0 {
		F = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	F = o
	goto g
p:
	az = (2 - l2) & 3
	if az == 0 {
		Z = l2
		goto L
	}
	X = l2
	Y = b + 64 + l2<<2
	aA = az
M:
	b5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if b5 == 0 {
		E = X
		goto c
	}
	aB = X + 1
	aC = aA + -1
	if aC != 0 {
		X = aB
		Y = Y + 4
		aA = aC
		goto M
	}
	Z = aB
L:
	if uint32(l2+1) < 3 {
		goto h
	}
	t = Z
	u = b + 64 + Z<<2
N:
	b6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if b6 == 0 {
		E = t
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if b7 != 0 {
		goto O
	}
	E = t + 1
	goto c
D:
	b3 = m.G1
	b4 = Fn8248(m, l3, au, b+80, b+64, l2, G, b3+69088)
	a = m.M
	if b4 < 0 {
		goto e
	}
	goto p
l:
	if l2 != 2 {
		goto F
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ax {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ax + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ay {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ay + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	goto h
m:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aw {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aw + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	bY = m.G1
	bZ = Fn8248(m, l3, au, b+80, b+64, l2, G, bY+69088)
	a = m.M
	if bZ < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto p
E:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < av {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = av + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	goto m
O:
	b8 = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if b8 == 0 {
		goto G
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if b9 == 0 {
		goto H
	}
	aD = t + 4
	if aD != 2 {
		t = aD
		u = u + 16
		goto N
	}
	goto h
k:
	am = ah
	an = 0
	ao = ai
	ap = aj
	aq = ak
	ar = al
	goto o
d:
	ah = 0
	ai = A
	aj = B
	ak = C
	al = D
	goto k
a:
	bK = 0
	A = bK
	B = bK
	C = l
	D = n
	goto d
q:
	l = 0
	n = 577
	goto a
I:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto T
	}
	cc = m.G15
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_GivenExceptionMatches(m, aG, cd)
	a = m.M
	if ce == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
T:
	aH = Fn8070(m, aa)
	a = m.M
	if aH == 0 {
		goto q
	}
	p = aH
	goto n
U:
	aT = 0
	aU = Fn8269(m, h, q)
	a = m.M
	if aT <= aU {
		goto V
	}
	aV = 0
	am = q
	an = h
	ao = aV
	ap = aV
	aq = aT
	ar = ab
	goto o
J:
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		goto r
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	if aI != 0 {
		goto W
	}
	cf = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[88])))
	aL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aL {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aL + 1
X:
	if c != 0 {
		f = I
		g = c
		goto b
	}
	o = I
	goto i
W:
	cg = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[89])))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(ch)+72))
	if aN == 0 {
		goto Y
	}
	ci = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, c, aM)
	a = m.M
	h = ci
Z:
	ab = 579
	ac = 0
	if h == ac {
		l = ac
		n = ab
		goto a
	}
	ck = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[89])))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cl)+72))
	if aP == 0 {
		goto aa
	}
	cm = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, d, aO)
	a = m.M
	q = cm
ab:
	if q != 0 {
		goto U
	}
	aQ = h
	aR = ac
	aS = ab
	goto K
Y:
	cj = m.Env.PyObject_GetAttr(m, c, aM)
	a = m.M
	h = cj
	goto Z
aa:
	cn = m.Env.PyObject_GetAttr(m, d, aO)
	a = m.M
	q = cn
	goto ab
V:
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aW {
		goto s
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	if aX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		goto t
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if aU == 0 {
		goto ac
	}
	co = m.G1
	a0 = 581
	J = 0
	K = m.Env.PyObject_Str(m, c)
	a = m.M
	if K == J {
		goto u
	}
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[90])))
	cq = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cr = m.G20
	if cq == cr {
		e = K
		goto ad
	}
	a1 = Fn8249(m, K, cp)
	a = m.M
	if a1 == 0 {
		goto u
	}
	e = a1
ad:
	cs = m.G1
	L = m.Env.PyObject_Str(m, d)
	a = m.M
	if L == 0 {
		goto v
	}
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[90])))
	cu = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cv = m.G20
	if cu == cv {
		i = L
		goto ae
	}
	a2 = Fn8249(m, L, ct)
	a = m.M
	if a2 == 0 {
		goto v
	}
	i = a2
ae:
	a3 = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	x = 580
	cy = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a6 = 25
	a7 = 31
	a8 = 2
	a9 = 7
	y = Fn8292(m, b+80, 4, cy+cz+33, a5<<(uint(a6)%32)>>(uint(a7)%32)+int32(uint32(a5)>>(uint(a8)%32))&a9|(a4<<(uint(a6)%32)>>(uint(a7)%32)+int32(uint32(a4)>>(uint(a8)%32))&a9))
	a = m.M
	if y == 0 {
		A = e
		B = J
		C = i
		D = x
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		goto w
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bb
	if bb != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto x
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	cA = m.G10
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	z = Fn8056(m, cB, b+76, -2147483647)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bf {
		goto y
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bg
	if bg != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	if z == 0 {
		l = be
		n = x
		goto a
	}
	v = 0
	Fn8097(m, z, v, v, v)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bh {
		l = v
		n = x
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bi
	if bi != 0 {
		l = v
		n = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	l = v
	n = x
	goto a
u:
	bJ = 0
	A = bJ
	B = J
	C = bJ
	D = a0
	goto d
v:
	A = e
	B = J
	C = 0
	D = a0
	goto d
ac:
	cC = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[93])))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if bk == 0 {
		goto af
	}
	cE = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, c, bj)
	a = m.M
	j = cE
ag:
	ae = 582
	af = 0
	if j == af {
		l = af
		n = ae
		goto a
	}
	cG = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[93])))
	cH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if bm == 0 {
		goto ah
	}
	cI = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, d, bl)
	a = m.M
	r = cI
ai:
	if r != 0 {
		goto aj
	}
	bn = 0
	ah = j
	ai = bn
	aj = bn
	ak = af
	al = ae
	goto k
af:
	cF = m.Env.PyObject_GetAttr(m, c, bj)
	a = m.M
	j = cF
	goto ag
ah:
	cJ = m.Env.PyObject_GetAttr(m, d, bl)
	a = m.M
	r = cJ
	goto ai
aj:
	bo = 0
	bp = Fn8269(m, j, r)
	a = m.M
	if bp < bo {
		bF = j
		bG = r
		bH = bo
		bI = ae
		goto z
	}
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bq {
		goto A
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = br
	if br != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	bs = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bs {
		goto B
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bt
	if bt != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	if bp == 0 {
		goto ak
	}
	cK = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[93])))
	cL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(cL)+72))
	if bv == 0 {
		goto al
	}
	cM = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, c, bu)
	a = m.M
	k = cM
am:
	ag = 583
	N = 0
	if k == N {
		l = N
		n = ag
		goto a
	}
	cO = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[93])))
	cP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(cP)+72))
	if bx == 0 {
		goto an
	}
	cQ = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, d, bw)
	a = m.M
	s = cQ
ao:
	if s != 0 {
		goto ap
	}
	A = 0
	B = k
	C = N
	D = ag
	goto d
z:
	ah = bF
	ai = 0
	aj = bG
	ak = bH
	al = bI
	goto k
ak:
	bC = m.G11
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < bD {
		f = bC
		g = c
		goto b
	}
	bE = m.G11
	*(*int32)(unsafe.Add(a, uint32(bE))) = bD + 1
	f = bE
	g = c
	goto b
al:
	cN = m.Env.PyObject_GetAttr(m, c, bu)
	a = m.M
	k = cN
	goto am
an:
	cR = m.Env.PyObject_GetAttr(m, d, bw)
	a = m.M
	s = cR
	goto ao
ap:
	O = Fn8356(m, k, s)
	a = m.M
	if O == 0 {
		bF = s
		bG = k
		bH = N
		bI = ag
		goto z
	}
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < by {
		goto C
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bz
	if bz != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	bA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bA {
		f = O
		g = c
		goto b
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bB
	if bB != 0 {
		f = O
		g = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	f = O
	g = c
	goto b
}
func Fn8496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, bJ, b, bK, Y, Z, ap, bL, bM, l, P, bN, bO, bP, Q, aq int32
	var e, bQ, ar, bR, as, bS, R, bT, bU, bV, at, au, bW, n, bX, bY int32
	var f, aa, av, aw, bZ, ax, ay, b0, b1, b2, az, b3, aA, b4, B, aB int32
	var aC, aD, aE, aF, aG, b5, ab, b6, C, aH, aI, b7, b8, b9, aJ, c int32
	var ca, aK, cb, aL, cc, cd, o, ac, ad, aM, ce, cf, v, aN, aO, cg int32
	var ch, D, aP, aQ, ci, cj, ae, af, aR, aS, aT, aU, w, aV, E, aW int32
	var j, aX, aY, aZ, a0, a1, a2, a3, ck, ag, cl, F, a4, a5, cm, cn int32
	var co, a6, d, cp, a7, cq, a8, cr, cs, p, ah, a9, x, ba, bb, ct int32
	var cu, G, bc, bd, cv, cw, ai, aj, be, bf, bg, bh, y, H, bi, bj int32
	var ak, bk, bl, bm, bn, bo, bp, bq, S, al, am, an, br, z, I, J int32
	var K, L, bs, bt, N, T, U, V, W, bu, bv, bw, q, A, r, s int32
	var t, bx, by, bz, bA, g, h, i, bB, bC, bD, bE, k, bF, u, X int32
	var bG, bH, bI, O int32
	var cx int64
	var cy float64
	_, _ = bP, bV
	ao = 0
	bJ = m.G0
	b = bJ - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	bK = m.G1
	cx = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cx
	if l3 == ao {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto b
	}
	if Y == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 40978
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 95378
	bT = m.G10
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, R+94797, b)
	a = m.M
b:
	bI = m.G1
	Fn8063(m, bI+40956, 2178, bI+1558)
	a = m.M
	O = 0
d:
	m.G0 = b + 64
	return O
p:
	if n != 0 {
		goto M
	}
	k = 2188
a:
	bF = m.G1
	Fn8063(m, bF+40956, k, bF+1558)
	a = m.M
	u = 0
f:
	X = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if X == 0 {
		O = u
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bG {
		O = u
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bH
	if bH != 0 {
		O = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	O = u
	goto d
N:
	bW = m.Env.PyObject_GetAttr(m, e, ar)
	a = m.M
	n = bW
	goto p
O:
	if l == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = au
	if au != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
g:
	bQ = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[93])))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if as == 0 {
		goto N
	}
	bS = m.T0[as].(func(*base.Module, int32, int32) int32)(m, e, ar)
	a = m.M
	n = bS
	goto p
n:
	if l2 != 1 {
		goto L
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aq {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aq + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	e = Q
	goto g
o:
	bL = m.G1
	bM = Fn8248(m, l3, l1+l2<<2, b+56, b+52, l2, Y, bL+40978)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bM < 0 {
		goto O
	}
	if l2 != 0 {
		e = l
		goto g
	}
	if l != 0 {
		e = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 40978
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 95378
	bN = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, P+94797, b+32)
	a = m.M
	goto b
K:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ap {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ap + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	goto o
M:
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[95])))
	f = m.Env.PyNumber_Rshift(m, n, bY)
	a = m.M
	if f != 0 {
		goto R
	}
	aa = 0
	z = n
	I = aa
	J = aa
	K = aa
	L = 2188
h:
	bs = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bs {
		goto q
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bt
	if bt != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	if I == 0 {
		g = J
		h = K
		i = L
		goto c
	}
	N = I
	T = 0
	U = J
	V = K
	W = L
r:
	bu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bu {
		goto s
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bv
	if bv != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
s:
	bw = 0
	if T == bw {
		g = U
		h = V
		i = W
		goto c
	}
	q = bw
	A = T
	r = U
	s = V
	t = W
i:
	bx = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bx {
		goto t
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = by
	if by != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
t:
	if q == 0 {
		g = r
		h = s
		i = t
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bz {
		g = r
		h = s
		i = t
		goto c
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bA
	if bA != 0 {
		g = r
		h = s
		i = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	g = r
	h = s
	i = t
c:
	if g == 0 {
		goto j
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bB {
		goto j
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bC
	if bC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if h == 0 {
		k = i
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bD {
		k = i
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bE
	if bE != 0 {
		k = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = i
	goto a
R:
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		goto u
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	bZ = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[96])))
	if f != ax {
		goto S
	}
	B = 0
e:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if B == 0 {
		goto T
	}
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		u = aD
		goto f
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	u = aF
	goto f
k:
	br = 0
	N = al
	T = br
	U = br
	V = am
	W = an
	goto r
S:
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b0 = m.G34
	if ay != b0 {
		goto U
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if b1&-6 != 8 {
		B = 1
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	B = base.B2i32(b4 != 536936448)
	goto e
U:
	b2 = m.G33
	if ay == b2 {
		cy = *(*float64)(unsafe.Add(a, uint32(f)+8))
		B = base.F64_ne(cy, float64(5.36936448e+08))
		goto e
	}
	az = 0
	b3 = m.Env.PyObject_RichCompare(m, f, ax, int32(3))
	a = m.M
	aA = Fn8277(m, b3)
	a = m.M
	if az <= aA {
		B = aA
		goto e
	}
	al = f
	am = az
	an = 2188
	goto k
T:
	aG = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[86])))
	ab = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[97])))
	b6 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, b5, ab, b6)
	a = m.M
	if C == 0 {
		goto V
	}
	aH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aH {
		c = C
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aH + 1
	c = C
w:
	ca = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[93])))
	cb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cb)+72))
	if aL == 0 {
		goto W
	}
	cc = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, e, aK)
	a = m.M
	o = cc
X:
	ac = 2190
	ad = 0
	if o != 0 {
		goto Y
	}
	aM = 0
	q = aM
	A = c
	r = aM
	s = ad
	t = ac
	goto i
V:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto x
	}
	b7 = m.G15
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_GivenExceptionMatches(m, aI, b8)
	a = m.M
	if b9 != 0 {
		goto Z
	}
	k = 2190
	goto a
x:
	aJ = Fn8070(m, ab)
	a = m.M
	if aJ != 0 {
		c = aJ
		goto w
	}
	k = 2190
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
W:
	cd = m.Env.PyObject_GetAttr(m, e, aK)
	a = m.M
	o = cd
	goto X
Y:
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[98])))
	v = m.Env.PyNumber_Rshift(m, o, cf)
	a = m.M
	if v == 0 {
		q = o
		A = c
		r = 0
		s = ad
		t = ac
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aN {
		goto y
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aO
	if aO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[99])))
	D = Fn8495(m, v, ch)
	a = m.M
	if D == 0 {
		q = 0
		A = c
		r = v
		s = ad
		t = ac
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aP {
		goto z
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aQ
	if aQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cj = m.G21
	if ci == cj {
		goto aa
	}
	w = 0
	aV = b + 60
	E = c
	aW = -2147483647
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	j = Fn8056(m, E, aV, aW)
	a = m.M
	if w == 0 {
		goto l
	}
	aX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aX {
		goto l
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aY
	if aY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aZ {
		goto A
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a0
	if a0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
A:
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a1 {
		goto B
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a2
	if a2 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
B:
	if j != 0 {
		goto ac
	}
	k = 2190
	goto a
aa:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aR {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aR + 1
ad:
	aS = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aS {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aS + 1
ae:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto C
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	w = af
	aV = b + 56
	E = ae
	aW = 2
	goto ab
ac:
	a3 = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[86])))
	ag = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[97])))
	cl = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, ck, ag, cl)
	a = m.M
	if F == 0 {
		goto af
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a4 {
		d = F
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a4 + 1
	d = F
D:
	cp = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[93])))
	cq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if a8 == 0 {
		goto ag
	}
	cr = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, e, a7)
	a = m.M
	p = cr
ah:
	ah = 2191
	a9 = 0
	if p != 0 {
		goto ai
	}
	z = d
	I = j
	J = a9
	K = 0
	L = ah
	goto h
E:
	al = j
	am = 0
	an = 2191
	goto k
af:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto aj
	}
	cm = m.G15
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, a5, cn)
	a = m.M
	if co == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	a6 = Fn8070(m, ag)
	a = m.M
	if a6 == 0 {
		goto E
	}
	d = a6
	goto D
ag:
	cs = m.Env.PyObject_GetAttr(m, e, a7)
	a = m.M
	p = cs
	goto ah
ai:
	x = m.Env.PyNumber_Invert(m, p)
	a = m.M
	if x == 0 {
		z = d
		I = j
		J = p
		K = 0
		L = ah
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ba {
		goto F
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bb
	if bb != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[99])))
	G = Fn8495(m, x, cu)
	a = m.M
	if G == 0 {
		z = d
		I = j
		J = a9
		K = x
		L = ah
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bc {
		goto G
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bd
	if bd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
G:
	cv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cw = m.G21
	if cv == cw {
		goto ak
	}
	y = 0
	H = d
	bi = b + 60
	bj = -2147483647
al:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	ak = Fn8056(m, H, bi, bj)
	a = m.M
	if y == 0 {
		goto m
	}
	bk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bk {
		goto m
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bl
	if bl != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	bm = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bm {
		goto H
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bn
	if bn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
H:
	bo = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bo {
		goto I
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bp
	if bp != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
I:
	bq = 0
	if ak != 0 {
		goto am
	}
	al = j
	am = bq
	an = 2191
	goto k
ak:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	be = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < be {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = be + 1
an:
	bf = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bf {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bf + 1
ao:
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bg {
		goto J
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bh
	if bh != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	y = aj
	H = ai
	bi = b + 56
	bj = 2
	goto al
am:
	S = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if S == 0 {
		N = j
		T = ak
		U = 0
		V = bq
		W = 2190
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = j
	u = S
	goto f
}
func Fn8515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, bR, b, bS, af, ag, aB, bT, bU, o, J, bV, bW, bX, K, aC int32
	var g, bY, s, bZ, b0, L, b1, b2, b3, aD, aE, ah, b4, b5, b6, b7 int32
	var aF, h, b8, b9, ca, cb, cc, ai, aG, aH, aI, aJ, cd, aK, ce, d int32
	var cf, N, cg, aL, ch, ci, aj, cj, ck, cl, ak, aM, t, cm, cn, O int32
	var al, co, aN, cp, am, cq, u, aO, aP, cr, cs, ct, aQ, k, cu, an int32
	var aR, P, cv, cw, cx, aS, i, aT, aU, cy, aV, ao, Q, cz, cA, cB int32
	var aW, l, aX, cC, cD, aY, cE, cF, ap, aZ, a0, a1, a2, v, a3, a4 int32
	var a5, a6, cG, cH, w, a7, a8, a9, aq, ba, bb, bc, bd, be, bf, R int32
	var ar, as, at, c, x, bg, bh, bi, cI, cJ, y, z, bj, bk, au, av int32
	var bl, bm, f, S, j, T, aw, cK, cL, p, bn, U, bo, bp, bq, br int32
	var bs, bt, bu, bv, bw, cM, ax, bx, cN, cO, cP, cQ, cR, cS, by, bz int32
	var bA, ay, bB, A, V, W, X, Y, bC, bD, Z, aa, ab, ac, bE, bF int32
	var B, C, D, E, F, G, bG, bH, H, ad, bI, az, q, r, bJ, bK int32
	var bL, bM, e, bN, n, ae, bO, bP, bQ, I int32
	var cT int64
	_, _, _ = bX, b3, cS
	aA = 0
	bR = m.G0
	b = bR - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	bS = m.G1
	cT = *(*int64)(unsafe.Add(a, uint32(bS)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cT
	if l3 == aA {
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af < 0 {
		goto b
	}
	if af == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L + 76770
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L + 95378
	b1 = m.G10
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, L+94797, b+16)
	a = m.M
b:
	bQ = m.G1
	Fn8063(m, bQ+76743, 2425, bQ+1558)
	a = m.M
	I = 0
d:
	m.G0 = b + 96
	return I
c:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ae == 0 {
		I = n
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bO {
		I = n
		goto d
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bP
	if bP != 0 {
		I = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	I = n
	goto d
a:
	bN = m.G1
	Fn8063(m, bN+76743, e, bN+1558)
	a = m.M
	n = 0
	goto c
s:
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	e = bL
	goto a
e:
	bJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bJ {
		n = r
		goto c
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bK
	if bK != 0 {
		n = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	n = r
	goto c
f:
	bI = m.G1
	Fn8063(m, bI+76743, ad, bI+1558)
	a = m.M
	az = 0
	if H == az {
		n = az
		goto c
	}
	q = H
	r = az
	goto e
j:
	bG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bG {
		H = E
		ad = G
		goto f
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bH
	if bH != 0 {
		H = E
		ad = G
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	H = E
	ad = G
	goto f
g:
	if C == 0 {
		H = B
		ad = D
		goto f
	}
	E = B
	F = C
	G = D
	goto j
t:
	bE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bE {
		B = Z
		C = aa
		D = ac
		goto g
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bF
	if bF != 0 {
		B = Z
		C = aa
		D = ac
		goto g
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	B = Z
	C = aa
	D = ac
	goto g
k:
	bC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bC {
		goto u
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bD
	if bD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	if X == 0 {
		B = V
		C = W
		D = Y
		goto g
	}
	Z = V
	aa = W
	ab = X
	ac = Y
	goto t
P:
	ay = 0
	bB = 2429
	if f == ay {
		Z = c
		aa = ay
		ab = j
		ac = bB
		goto t
	}
	A = f
	V = c
	W = ay
	X = j
	Y = bB
	goto k
v:
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	cP = m.G1
	cQ = m.G3
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, cP+84550, b)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < by {
		e = aK
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bz
	bA = 2427
	if bz == 0 {
		bL = bA
		bM = d
		goto s
	}
	e = bA
	goto a
w:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = x + 1
	if x == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bg {
		goto x
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bh
	if bh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bi + 1
Q:
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cJ = m.G21
	if cI == cJ {
		goto R
	}
	f = 0
	S = b + 84
	j = c
	T = -2147483647
m:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	aw = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cL
	p = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[103])))
	if p == 0 {
		goto P
	}
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bn {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bn + 1
S:
	U = m.Env.PyObject_Vectorcall(m, j, S, T, p)
	a = m.M
	if f == 0 {
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto n
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	if bp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	bq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bq {
		goto y
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = br
	if br != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bs {
		goto z
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bt
	if bt != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if U != 0 {
		goto T
	}
	bu = m.G1
	Fn8063(m, bu+76743, 2429, bu+1558)
	a = m.M
	q = c
	r = 0
	goto e
o:
	Fn8022(m, at)
	a = m.M
	Fn8022(m, as)
	a = m.M
	Fn8022(m, ar)
	a = m.M
	if R == 0 {
		goto v
	}
	c = R
	goto w
A:
	bf = 0
	R = ak
	ar = be
	as = bf
	at = bf
	goto o
B:
	be = 0
	goto A
U:
	aN = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[86])))
	am = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[104])))
	cq = *(*int32)(unsafe.Add(a, uint32(am)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, cp, am, cq)
	a = m.M
	if u == 0 {
		goto V
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		k = u
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aO + 1
	k = u
C:
	cu = m.G1
	an = 0
	aR = 2431
	P = m.Env.PyObject_Repr(m, k)
	a = m.M
	if P == an {
		E = an
		F = k
		G = aR
		goto j
	}
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[90])))
	cw = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cx = m.G20
	if cw == cx {
		i = P
		goto W
	}
	aS = Fn8249(m, P, cv)
	a = m.M
	if aS == 0 {
		E = an
		F = k
		G = aR
		goto j
	}
	i = aS
W:
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aT {
		goto D
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	cy = m.G1
	aV = 2431
	ao = 0
	Q = m.Env.PyObject_Repr(m, g)
	a = m.M
	if Q == ao {
		goto E
	}
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[90])))
	cA = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cB = m.G20
	if cA == cB {
		l = Q
		goto X
	}
	aW = Fn8249(m, Q, cz)
	a = m.M
	if aW == 0 {
		goto E
	}
	l = aW
X:
	aX = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	aY = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	cE = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ap = 25
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	a0 = 31
	a1 = 2
	a2 = 7
	v = Fn8292(m, b+80, 4, cE+cF+ap, aZ<<(uint(ap)%32)>>(uint(a0)%32)+int32(uint32(aZ)>>(uint(a1)%32))&a2|(aY<<(uint(ap)%32)>>(uint(a0)%32)+int32(uint32(aY)>>(uint(a1)%32))&a2))
	a = m.M
	if v != 0 {
		goto Y
	}
	A = i
	V = ao
	W = l
	X = 0
	Y = aV
	goto k
h:
	aJ = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cd
	aK = 2427
	ce = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[108])))
	d = Fn8050(m, ce, b+80, 1)
	a = m.M
	if d == 0 {
		e = aK
		goto a
	}
	cf = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[107])))
	cg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if aL == 0 {
		goto Z
	}
	ch = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, d, N)
	a = m.M
	aj = ch
aa:
	if aj != 0 {
		c = aj
		goto w
	}
	cj = m.G4
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_ExceptionMatches(m, ck)
	a = m.M
	if cl == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	ak = 0
	aM = m.Env.PyModule_GetName(m, d)
	a = m.M
	if aM == ak {
		goto B
	}
	t = m.Env.PyUnicode_FromString(m, aM)
	a = m.M
	if t == 0 {
		goto B
	}
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[109])))
	O = m.Env.PyUnicode_Concat(m, t, cn)
	a = m.M
	if O == 0 {
		be = t
		goto A
	}
	al = m.Env.PyUnicode_Concat(m, O, N)
	a = m.M
	if al != 0 {
		goto ab
	}
	R = ak
	ar = t
	as = O
	at = 0
	goto o
F:
	if aI == 0 {
		goto U
	}
	goto h
i:
	aF = 2426
	h = m.Env.PyObject_RichCompare(m, g, s, int32(2))
	a = m.M
	if h == 0 {
		e = aF
		goto a
	}
	b8 = m.G12
	if h == b8 {
		goto G
	}
	b9 = m.G11
	if h == b9 {
		goto G
	}
	ca = m.G5
	if h != ca {
		goto ac
	}
G:
	cb = m.G12
	ai = base.B2i32(h == cb)
ad:
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto H
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	if ai < 0 {
		e = aF
		goto a
	}
	aI = ai
	goto F
ae:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b4 = m.G33
	if ah == b4 {
		goto i
	}
	b5 = m.G34
	if ah != b5 {
		goto af
	}
	if g == s {
		goto h
	}
	goto i
ag:
	if o == 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	if aE != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
p:
	bY = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[101])))
	bZ = m.G5
	if s != bZ {
		goto ae
	}
	b0 = m.G5
	if g != b0 {
		goto i
	}
	goto h
q:
	if l2 != 1 {
		goto O
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aC {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aC + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	g = K
	goto p
r:
	bT = m.G1
	bU = Fn8248(m, l3, l1+l2<<2, b+80, b+68, l2, af, bT+76770)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bU < 0 {
		goto ag
	}
	if l2 != 0 {
		g = o
		goto p
	}
	if o != 0 {
		g = o
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J + 76770
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J + 95378
	bV = m.G10
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, J+94797, b+48)
	a = m.M
	goto b
N:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aB {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aB + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	goto r
af:
	b6 = m.G20
	if ah != b6 {
		goto i
	}
	if g == s {
		goto h
	}
	b7 = m.Env.PyUnicode_Equal(m, g, s)
	a = m.M
	aI = base.B2i32(b7 != 0)
	goto F
ac:
	cc = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	ai = cc
	goto ad
Z:
	ci = m.Env.PyObject_GetAttr(m, d, N)
	a = m.M
	aj = ci
	goto aa
ab:
	co = m.Env.PyImport_GetModule(m, al)
	a = m.M
	R = co
	ar = t
	as = O
	at = al
	goto o
V:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto I
	}
	cr = m.G15
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_GivenExceptionMatches(m, aP, cs)
	a = m.M
	if ct != 0 {
		goto aj
	}
	e = 2431
	goto a
I:
	aQ = Fn8070(m, am)
	a = m.M
	if aQ != 0 {
		k = aQ
		goto C
	}
	e = 2431
	goto a
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
E:
	bd = 0
	A = i
	V = ao
	W = bd
	X = bd
	Y = aV
	goto k
Y:
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto J
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a4
	if a4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a5 {
		goto K
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a6
	if a6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	cG = m.G4
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	w = Fn8056(m, cH, b+76, -2147483647)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a7 {
		goto L
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a8
	if a8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
L:
	a9 = 2431
	if w == 0 {
		e = a9
		goto a
	}
	aq = 0
	Fn8097(m, w, aq, aq, aq)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ba {
		e = a9
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bb
	bc = 2431
	if bb != 0 {
		e = bc
		goto a
	}
	bL = bc
	bM = w
	goto s
R:
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bj {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bj + 1
ak:
	bk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bk {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bk + 1
al:
	au = 2
	av = b + 80
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		f = z
		S = av
		j = y
		T = au
		goto m
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		f = z
		S = av
		j = y
		T = au
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = z
	S = av
	j = y
	T = au
	goto m
T:
	bv = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bv {
		goto M
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bw
	if bw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
M:
	cM = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[110])))
	bx = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bx {
		q = c
		r = ax
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bx + 1
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[110])))
	q = c
	r = cO
	goto e
}
func Fn8953(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var as, d, y, at, q, au, i, z, A, av, aw, ax, B, e, ay, az int32
	var r, s, C, D, E, F, j, G, H, g, I, b, J, K, L, N int32
	var O, aA, t, aB, k, P, Q, aC, aD, aE, R, S, c, aF, aG, aH int32
	var aI, aJ, T, u, U, v, V, W, X, aK, w, aL, l, Y, Z, aM int32
	var aN, aO, aa, h, aP, aQ, o, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, am, an, ao, ap, f, aq, aR, p, x, ar, n int32
	as = m.G0
	d = as - 16
	m.G0 = d
	y = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[111])))
	q = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[112])))
	au = *(*int32)(unsafe.Add(a, uint32(q)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, at, q, au)
	a = m.M
	if i == 0 {
		goto r
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		e = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
	e = i
f:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	az = m.G21
	if ay == az {
		goto s
	}
	j = e
	G = d + 12
	H = -2147483648
	g = 0
t:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn8842(m, j, G, H)
	a = m.M
	if g == I {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto d
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
d:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < L {
		goto g
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	if N != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if b == 0 {
		goto e
	}
	O = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[111])))
	t = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[113])))
	aB = *(*int32)(unsafe.Add(a, uint32(t)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aA, t, aB)
	a = m.M
	if k == 0 {
		goto u
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		c = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = P + 1
	c = k
h:
	aF = m.G12
	if c == aF {
		goto i
	}
	aG = m.G11
	if c == aG {
		goto i
	}
	aH = m.G5
	if c != aH {
		goto v
	}
i:
	aI = m.G12
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	U = base.B2i32(c == aI)
	v = aJ
w:
	if 1073741823 < v {
		goto j
	}
	V = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if U == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < W {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 1
x:
	X = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[111])))
	w = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[113])))
	aL = *(*int32)(unsafe.Add(a, uint32(w)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aK, w, aL)
	a = m.M
	if l == 0 {
		goto y
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		h = l
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = Y + 1
	h = l
k:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
	o = m.Env.PyObject_VectorcallMethod(m, aQ, d+8, int32(-2147483646), int32(0))
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
l:
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if o != 0 {
		goto z
	}
	f = 111
a:
	aq = m.G1
	Fn8838(m, aq+5872, f, aq+3178)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	p = 0
	x = aR
A:
	if 1073741823 < x {
		n = p
		goto c
	}
	ar = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	if ar != 0 {
		n = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	n = p
c:
	m.G0 = d + 16
	return n
e:
	S = m.G1
	Fn8838(m, S+5872, 109, S+3178)
	a = m.M
	n = 0
	goto c
r:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto B
	}
	av = m.G15
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_GivenExceptionMatches(m, A, aw)
	a = m.M
	if ax == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
B:
	B = Fn8858(m, q)
	a = m.M
	if B == 0 {
		goto e
	}
	e = B
	goto f
s:
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
C:
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
D:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto n
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	j = r
	G = d + 8
	H = 1
	g = s
	goto t
u:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto o
	}
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_GivenExceptionMatches(m, Q, aD)
	a = m.M
	if aE != 0 {
		goto E
	}
	f = 110
	goto a
o:
	R = Fn8858(m, t)
	a = m.M
	if R != 0 {
		c = R
		goto h
	}
	f = 110
	goto a
E:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
p:
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	f = ap
	goto a
F:
	am = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	an = 110
	if am != 0 {
		f = an
		goto a
	}
	ao = c
	ap = an
	goto p
q:
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if aj <= 1073741823 {
		goto G
	}
	f = 111
	goto a
H:
	if u <= 1073741823 {
		goto F
	}
	f = 110
	goto a
v:
	T = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if T < 0 {
		goto H
	}
	U = T
	v = u
	goto w
b:
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	if ah <= 1073741823 {
		goto I
	}
	n = b
	goto c
y:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto J
	}
	aM = m.G15
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_GivenExceptionMatches(m, Z, aN)
	a = m.M
	if aO == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	aa = Fn8858(m, w)
	a = m.M
	if aa == 0 {
		goto q
	}
	h = aa
	goto k
z:
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	if ag != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
I:
	ai = ah + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	p = b
	x = ai
	goto A
G:
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	al = 111
	if ak != 0 {
		f = al
		goto a
	}
	ao = b
	ap = al
	goto p
}
func Fn8997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bz, b, Z, bA, I, J, aa, K, ab, bB, bC, ac, bD, ad, bE, ae int32
	var L, bF, z, bG, bH, bI, A, af, ag, B, ah, N, O, ai, bJ, aj int32
	var bK, ak, c, bL, al, bM, bN, bO, bP, k, bQ, am, an, ao, bR, bS int32
	var bT, C, ap, aq, ar, as, at, au, bU, P, bV, p, av, aw, bW, bX int32
	var bY, ax, i, ay, D, az, aA, bZ, Q, b0, q, aB, aC, b1, b2, b3 int32
	var aD, aE, aF, d, aG, b4, R, b5, r, aH, aI, b6, b7, b8, aJ, g int32
	var b9, ca, S, T, aK, aL, aM, aN, s, l, aO, aP, t, aQ, aR, aS int32
	var aT, cb, cc, U, V, aU, aV, aW, aX, n, u, aY, aZ, E, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, j, a8, cd, W, ce, v, a9, ba, cf, cg int32
	var ch, bb, h, ci, cj, X, Y, bc, bd, be, bf, o, bg, w, bh, bi int32
	var bj, bk, bl, bm, bn, bo, bp, bq, br, e, f, bs, x, F, bt, bu int32
	var G, bv, bw, H, bx, by, y int32
	var ck int64
	_, _, _ = bI, bQ, bT
	bz = m.G0
	b = bz - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	Z = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bA
	ck = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ck
	if l3 == 0 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto f
	}
	if I == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 58590
	bQ = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto M
	}
	am = k + 7248
N:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	if l2 < 1 {
		goto O
	}
	an = 2
P:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	if l2 < 1 {
		goto Q
	}
	ao = k + 24961
R:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	bR = m.G10
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, k+94797, b)
	a = m.M
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	ar = m.G1
	Fn8838(m, ar+58583, 609, ar+3178)
	a = m.M
	y = 0
c:
	m.G0 = b + 80
	return y
r:
	bt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bt {
		goto s
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bu
	if bu != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if G == 0 {
		goto h
	}
	bv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bv {
		goto h
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bw
	if bw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H == 0 {
		y = x
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bx {
		y = x
		goto c
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = by
	if by != 0 {
		y = x
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	y = x
	goto c
a:
	bs = m.G1
	Fn8838(m, bs+58583, e, bs+3178)
	a = m.M
	x = 0
	F = f
	goto r
t:
	if at != 0 {
		goto S
	}
	j = c
d:
	a8 = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[111])))
	W = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[120])))
	ce = *(*int32)(unsafe.Add(a, uint32(W)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cd, W, ce)
	a = m.M
	if v == 0 {
		goto T
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a9 {
		h = v
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a9 + 1
	h = v
u:
	ci = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cj = m.G21
	if ci == cj {
		goto U
	}
	o = 0
	bg = b + 68
	w = h
	bh = -2147483646
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	bi = Fn8842(m, w, bg, bh)
	a = m.M
	if o == 0 {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bj {
		goto i
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bk
	if bk != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	bl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bl {
		goto v
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bm
	if bm != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	if bi == 0 {
		goto j
	}
	x = bi
	F = j
	goto r
W:
	as = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= as {
		at = as
		goto t
	}
	e = 621
	f = c
	goto a
e:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
X:
	bM = m.G12
	if c == bM {
		goto w
	}
	bN = m.G11
	if c == bN {
		goto w
	}
	bO = m.G5
	if c != bO {
		goto W
	}
w:
	bP = m.G12
	at = base.B2i32(c == bP)
	goto t
o:
	switch l2 + -1 {
	case 0:
		N = 0
		goto x
	case 1:
		goto Y
	default:
		goto L
	}
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ag
	if ag != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto b
p:
	bB = m.G1
	bC = Fn8934(m, l3, l1+l2<<2, b+64, b+56, l2, I, bB+58590)
	a = m.M
	if bC < 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ac != 0 {
		L = ac
		goto Z
	}
	bD = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ad {
		goto aa
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = ad + 1
aa:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	L = ae
Z:
	if l2 != 0 {
		c = L
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bF != 0 {
		c = L
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 58590
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 95378
	bG = m.G10
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, z+94797, b+32)
	a = m.M
	goto f
q:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	goto p
K:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto q
x:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	if N != 0 {
		c = N
		goto e
	}
	bJ = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < aj {
		goto ae
	}
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(bK))) = aj + 1
ae:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	c = ak
	goto e
Y:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ah {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ah + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	N = B
	goto x
M:
	am = k + 7675
	goto N
O:
	an = 1
	goto P
Q:
	ao = k + 95378
	goto R
j:
	e = 624
	f = j
	goto a
y:
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	e = bq
	f = c
	goto a
k:
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if bn <= 1073741823 {
		goto ag
	}
	e = 623
	f = c
	goto a
S:
	au = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[111])))
	P = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[117])))
	bV = *(*int32)(unsafe.Add(a, uint32(P)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bU, P, bV)
	a = m.M
	if p == 0 {
		goto ah
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		i = p
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = av + 1
	i = p
z:
	ay = m.Env.PyObject_IsInstance(m, c, i)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if ay == -1 {
		goto ai
	}
	if 1073741823 < D {
		goto A
	}
	az = D + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	if az != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	if ay == 0 {
		goto aj
	}
	j = c
	goto d
ah:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto B
	}
	bW = m.G15
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_GivenExceptionMatches(m, aw, bX)
	a = m.M
	if bY != 0 {
		goto ak
	}
	e = 621
	f = c
	goto a
B:
	ax = Fn8858(m, P)
	a = m.M
	if ax != 0 {
		i = ax
		goto z
	}
	e = 621
	f = c
	goto a
ak:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
l:
	aG = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[111])))
	R = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[119])))
	b5 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, b4, R, b5)
	a = m.M
	if r == 0 {
		goto al
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		g = r
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aH + 1
	g = r
C:
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ca = m.G21
	if b9 == ca {
		goto am
	}
	s = g
	l = 0
	aO = b + 68
	aP = -2147483647
an:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	t = Fn8842(m, s, aO, aP)
	a = m.M
	if l == 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aQ {
		goto m
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aR
	if aR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	aS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aS {
		goto D
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aT
	if aT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	if t == 0 {
		goto k
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cc = m.G21
	if cb == cc {
		goto ao
	}
	n = 0
	u = d
	aY = b + 68
	aZ = -2147483647
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	E = Fn8842(m, u, aY, aZ)
	a = m.M
	if n == 0 {
		goto n
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a0 {
		goto n
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a1
	if a1 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	a2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a2 {
		goto E
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a3
	if a3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
E:
	a4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a4 {
		goto F
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a5
	if a5 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	if E != 0 {
		goto aq
	}
	e = 623
	f = c
	goto a
ai:
	if D <= 1073741823 {
		goto ar
	}
	e = 621
	f = c
	goto a
aj:
	aA = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[111])))
	Q = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[118])))
	b0 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bZ, Q, b0)
	a = m.M
	if q == 0 {
		goto as
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		d = q
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aB + 1
	d = q
	goto l
as:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto G
	}
	b1 = m.G15
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_GivenExceptionMatches(m, aC, b2)
	a = m.M
	if b3 != 0 {
		goto at
	}
	e = 623
	f = c
	goto a
G:
	aD = Fn8858(m, Q)
	a = m.M
	if aD != 0 {
		d = aD
		goto l
	}
	e = 623
	f = c
	goto a
at:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
ar:
	aE = D + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	aF = 621
	if aE == 0 {
		bq = aF
		br = i
		goto y
	}
	e = aF
	f = c
	goto a
al:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto au
	}
	b6 = m.G15
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_GivenExceptionMatches(m, aI, b7)
	a = m.M
	if b8 == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	aJ = Fn8858(m, R)
	a = m.M
	if aJ == 0 {
		goto k
	}
	g = aJ
	goto C
am:
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	T = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aK {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aK + 1
av:
	aL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aL {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aL + 1
aw:
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		goto H
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aN
	if aN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	s = S
	l = T
	aO = b + 64
	aP = 2
	goto an
ao:
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aU {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aU + 1
ax:
	aV = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aV {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aV + 1
ay:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto I
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	n = V
	u = U
	aY = b + 64
	aZ = 2
	goto ap
aq:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		j = E
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		j = E
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = E
	goto d
T:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto az
	}
	cf = m.G15
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, ba, cg)
	a = m.M
	if ch == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	bb = Fn8858(m, W)
	a = m.M
	if bb == 0 {
		goto j
	}
	h = bb
	goto u
U:
	X = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bc {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bc + 1
aA:
	bd = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bd {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bd + 1
aB:
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto J
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	if bf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	o = Y
	bg = b + 64
	w = X
	bh = 3
	goto V
ag:
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bo
	bp = 623
	if bo != 0 {
		e = bp
		f = c
		goto a
	}
	bq = bp
	br = d
	goto y
}
func Fn10045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, bP, b, N, O, P, am, Q, an, R, ao, S, ap, T, aq, bQ int32
	var ar, bR, as, bS, at, bT, au, U, av, bU, aw, bV, ax, V, ay, bW int32
	var az, bX, aA, W, aB, bY, aC, bZ, aD, X, b0, p, b1, b2, b3, q int32
	var aE, aF, h, r, aG, aH, s, aI, aJ, aK, t, aL, aM, aN, aO, u int32
	var aP, Y, Z, aa, ab, ac, aQ, b4, aR, b5, aS, ad, b6, aT, b7, aU int32
	var ae, b8, aV, b9, aW, af, ca, aX, cb, aY, v, w, e, x, cc, aZ int32
	var cd, a0, ce, ag, cf, k, a1, i, cg, a2, a3, a4, ch, ci, cj, y int32
	var a5, a6, z, a7, a8, A, a9, ba, B, bb, bc, bd, be, ck, cl, cm int32
	var cn, co, bf, d, cp, cq, ah, ai, bg, bh, bi, bj, j, l, bk, bl int32
	var bm, C, bn, bo, bp, bq, cr, cs, br, ct, bs, cu, c, aj, bt, ak int32
	var cv, f, bu, cw, cx, bv, bw, bx, by, bz, al, bA, D, E, F, bB int32
	var G, n, bC, bD, H, bE, bF, I, bG, bH, J, bI, bJ, K, bK, bL int32
	var L, bM, bN, o int32
	var bO, cy, cz, cA int64
	_, _, _ = b3, cg, cj
	g = 0
	bP = m.G0
	b = bP - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bO
	N = m.G1
	cy = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cA
	if l3 == g {
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto g
	}
	if O == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	case 5:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 37571
	cg = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto K
	}
	a2 = i + 7248
L:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	if l2 < 1 {
		goto M
	}
	a3 = 5
N:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a3
	if l2 < 1 {
		goto O
	}
	a4 = i + 24961
P:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a4
	ch = m.G10
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, i+94797, b)
	a = m.M
a:
	y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if y == 0 {
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a5 {
		goto h
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a6
	if a6 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if z == 0 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a7 {
		goto i
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a8
	if a8 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if A == 0 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a9 {
		goto j
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ba
	if ba != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if B == 0 {
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bb {
		goto k
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bc
	if bc != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	bd = m.G1
	Fn9972(m, bd+37542, 497, bd+3962)
	a = m.M
	o = 0
b:
	m.G0 = b + 128
	return o
x:
	bC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bC {
		goto y
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bD
	if bD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
y:
	H = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if H == 0 {
		goto l
	}
	bE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bE {
		goto l
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bF
	if bF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	I = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if I == 0 {
		goto m
	}
	bG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bG {
		goto m
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bH
	if bH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
m:
	J = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if J == 0 {
		goto n
	}
	bI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bI {
		goto n
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bJ
	if bJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
n:
	K = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if K == 0 {
		goto o
	}
	bK = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bK {
		goto o
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bL
	if bL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
o:
	L = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if L == 0 {
		o = n
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bM {
		o = n
		goto b
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bN
	if bN != 0 {
		o = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	o = n
	goto b
c:
	bB = m.G1
	Fn9972(m, bB+37542, F, bB+3962)
	a = m.M
	G = E
	n = 0
	goto x
d:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		ak = aj
		goto Q
	}
	bt = aj + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	ak = bt
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	cv = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[124])))
	if f == 0 {
		goto R
	}
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bu + 1
S:
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[125])))
	bv = m.Env.PyObject_VectorcallMethod(m, cx, b+64, int32(-2147483646), f)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto z
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	if bx != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < by {
		goto A
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bz
	if bz != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	if bv == 0 {
		goto T
	}
	G = c
	n = bv
	goto x
p:
	cp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cq = m.G21
	if cp == cq {
		goto U
	}
	j = 0
	l = d
	bk = b + 68
	bl = -2147483648
V:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	C = Fn9965(m, l, bk, bl)
	a = m.M
	if j == bm {
		goto q
	}
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bn {
		goto q
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bo
	if bo != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bp {
		goto B
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bq
	if bq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	cr = m.G5
	if C != 0 {
		goto W
	}
	E = cr
	F = 512
	goto c
X:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto C
	}
	ck = m.G15
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.G5
	cn = m.Env.PyErr_GivenExceptionMatches(m, be, cl)
	a = m.M
	if cn != 0 {
		goto Y
	}
	E = cm
	F = 512
	goto c
e:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ + 1
Z:
	cd = m.G5
	if e != cd {
		c = e
		goto d
	}
	a0 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[126])))
	ag = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[127])))
	cf = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, ce, ag, cf)
	a = m.M
	if k == 0 {
		goto X
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a1 {
		d = k
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a1 + 1
	d = k
	goto p
r:
	h = 0
	switch l2 + -1 {
	case 0:
		Y = h
		Z = g
		aa = h
		ab = h
		goto D
	case 1:
		aM = g
		aN = h
		aO = h
		goto E
	case 2:
		aJ = g
		aK = h
		goto F
	case 3:
		aH = g
		goto G
	case 4:
		goto aa
	default:
		goto J
	}
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aF
	if aF != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
s:
	bQ = m.G1
	ar = 0
	bR = Fn10018(m, l3, l1+l2<<2, b+64, b+96, l2, O, bQ+37571, ar)
	a = m.M
	if bR < ar {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if as != 0 {
		U = as
		goto ab
	}
	bS = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < at {
		goto ac
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = at + 1
ac:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = au
	U = au
ab:
	av = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if av != 0 {
		V = av
		goto ad
	}
	bU = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < aw {
		goto ae
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = aw + 1
ae:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	V = ax
ad:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ay != 0 {
		W = ay
		goto af
	}
	bW = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < az {
		goto ag
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = az + 1
ag:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	W = aA
af:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aB != 0 {
		X = aB
		goto ah
	}
	bY = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < aC {
		goto ai
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aC + 1
ai:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
	X = aD
ah:
	if l2 != 0 {
		v = U
		w = X
		e = V
		x = W
		goto e
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if b0 != 0 {
		v = U
		w = X
		e = V
		x = W
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 37571
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 95378
	b1 = m.G10
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, p+94797, b+32)
	a = m.M
	goto g
t:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aq {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aq + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	goto s
u:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ap {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ap + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	goto t
v:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ao {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ao + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	goto u
w:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	an = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < an {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = an + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	goto v
I:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = P
	goto w
D:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aQ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aQ + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	if Y != 0 {
		ad = Y
		goto ap
	}
	b4 = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < aR {
		goto aq
	}
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b5))) = aR + 1
aq:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aS
	ad = aS
ap:
	if aa != 0 {
		ae = aa
		goto ar
	}
	b6 = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < aT {
		goto as
	}
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b7))) = aT + 1
as:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aU
	ae = aU
ar:
	if ab != 0 {
		af = ab
		goto at
	}
	b8 = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < aV {
		goto au
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = aV + 1
au:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aW
	af = aW
at:
	if Z != 0 {
		v = ad
		w = Z
		e = ae
		x = af
		goto e
	}
	ca = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < aX {
		goto av
	}
	cb = m.G5
	*(*int32)(unsafe.Add(a, uint32(cb))) = aX + 1
av:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aY
	v = ad
	w = aY
	e = ae
	x = af
	goto e
E:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aP {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aP + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	Y = u
	Z = aM
	aa = aO
	ab = aN
	goto D
F:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aL {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aL + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	aM = aJ
	aN = aK
	aO = t
	goto E
G:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aI {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aI + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	aJ = aH
	aK = s
	goto F
aa:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aG {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aG + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	aH = r
	goto G
K:
	a2 = i + 7675
	goto L
M:
	a3 = 1
	goto N
O:
	a4 = i + 95378
	goto P
C:
	co = m.G5
	bf = Fn9974(m, ag)
	a = m.M
	if bf != 0 {
		d = bf
		goto p
	}
	E = co
	F = 512
	goto c
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
U:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bg {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bg + 1
aA:
	bh = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bh {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bh + 1
aB:
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		goto H
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	if bj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	j = ai
	l = ah
	bk = b + 64
	bl = 1
	goto V
W:
	cs = m.G5
	br = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < br {
		c = C
		goto d
	}
	ct = m.G5
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = bs
	if bs != 0 {
		c = C
		goto d
	}
	cu = m.G5
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	c = C
	goto d
f:
	E = c
	F = D
	goto c
R:
	al = 513
	if 1073741823 < ak {
		D = al
		goto f
	}
	bA = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bA
	if bA != 0 {
		D = al
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	D = al
	goto f
T:
	D = 513
	goto f
}
func Fn10152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, by, b, C, o, D, ag, E, ah, F, ai, G, aj, bz, bA, H int32
	var ak, I, J, K, al, am, an, L, N, bB, ao, ap, bC, bD, O, aq int32
	var P, ar, bE, as, bF, bG, bH, bI, Q, at, bJ, bK, R, au, bL, bM int32
	var av, bN, bO, aw, S, T, ax, bP, ay, az, U, e, f, bQ, bR, bS int32
	var bT, aA, V, W, aB, aC, X, aD, aE, aF, Y, aG, Z, aH, bU, aa int32
	var aI, bV, ab, aJ, bW, aK, bX, bY, i, bZ, aL, aM, b0, b1, b2, aN int32
	var b3, ac, b4, j, aO, aP, b5, b6, b7, aQ, c, b8, aR, b9, aS, ca int32
	var cb, d, p, aT, cc, cd, ad, ae, aU, aV, aW, aX, g, k, aY, aZ int32
	var ce, cf, a0, q, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, h int32
	var r, bc, bd, s, be, bf, t, bg, bh, u, bi, bj, v, bk, bl, l int32
	var w, cg, ch, ci, x, bm, bn, y, bo, bp, z, bq, br, A, bs, bt int32
	var B, bu, bv, bw, n int32
	var bx, cj, ck, cl int64
	_, _, _ = bZ, b2, ci
	af = 0
	by = m.G0
	b = by - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = af
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bx
	C = m.G1
	cj = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cl
	if l3 == af {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 59119
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 24961
	bZ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto F
	}
	aL = i + 7248
G:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	if l2 < 2 {
		goto H
	}
	aM = 4
I:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, i+94797, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if y == 0 {
		goto g
	}
	bo = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bo {
		goto g
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bp
	if bp != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if z == 0 {
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bq {
		goto h
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = br
	if br != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if A == 0 {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bs {
		goto i
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bt
	if bt != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if B == 0 {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bu {
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bv
	if bv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	bw = m.G1
	Fn10076(m, bw+59081, 498, bw+4010)
	a = m.M
	n = 0
e:
	m.G0 = b + 128
	return n
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if x == 0 {
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bm {
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bn
	if bn != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 59119
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 24961
	cg = m.G10
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, w+94797, b+32)
	a = m.M
	goto c
J:
	l = f + 2
	goto b
K:
	l = f + 3
	goto b
f:
	aN = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[131])))
	ac = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[132])))
	b4 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, b3, ac, b4)
	a = m.M
	if j == 0 {
		goto L
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aO {
		c = j
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aO + 1
	c = j
u:
	b8 = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[133])))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if aS == 0 {
		goto M
	}
	ca = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, c, aR)
	a = m.M
	d = ca
N:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto O
	}
	if 1073741823 < p {
		goto v
	}
	aT = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	cc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cd = m.G21
	if cc == cd {
		goto P
	}
	g = 0
	k = d
	aY = b + 68
	aZ = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cf
	a0 = 0
	q = Fn10068(m, k, aY, aZ, a0)
	a = m.M
	if g == a0 {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto k
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	if a2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a3 {
		goto w
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	if a4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	if q == 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a5 {
		goto x
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a6
	if a6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	a7 = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < a8 {
		h = a7
		goto y
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8 + 1
	h = a9
y:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == 0 {
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bc {
		goto l
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bd
	if bd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if s == 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < be {
		goto m
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bf
	if bf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bg {
		goto n
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bh
	if bh != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u == 0 {
		goto o
	}
	bi = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bi {
		goto o
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bj
	if bj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v == 0 {
		n = h
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bk {
		n = h
		goto e
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bl
	if bl != 0 {
		n = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	n = h
	goto e
p:
	V = 1
	switch l2 + -2 {
	case 0:
		aE = V
		aF = V
		goto z
	case 1:
		aC = V
		goto A
	case 2:
		goto R
	default:
		goto E
	}
q:
	bz = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+87)))
	if bA&4 == 0 {
		goto S
	}
	H = l2 << 2
	ak = l1 + H
	I = b + 64 + H
	J = 0
T:
	K = J << 2
	al = *(*int32)(unsafe.Add(a, uint32(l3+16+K)))
	am = *(*int32)(unsafe.Add(a, uint32(I)))
	if am == 0 {
		goto U
	}
	an = am
	L = I + 4
	N = b + 96 + H
V:
	bB = *(*int32)(unsafe.Add(a, uint32(an)))
	if bB == al {
		goto W
	}
	ao = 4
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	if ap != 0 {
		an = ap
		L = L + ao
		N = N + ao
		goto V
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bC = m.G1
	bD = Fn10123(m, al, b+64, I, b+124, bC+59119)
	a = m.M
	switch bD + 1 {
	case 0:
		goto c
	default:
	case 2:
		goto X
	}
B:
	as = J + 1
	if as != o {
		J = as
		goto T
	}
Y:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bH != 0 {
		goto Z
	}
	bI = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[135])))
	at = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < at {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = at + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
Z:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bJ != 0 {
		goto ab
	}
	bK = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[135])))
	au = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < au {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = au + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
ab:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bL != 0 {
		goto ad
	}
	bM = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < av {
		goto ae
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = av + 1
ae:
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bO
ad:
	if 1 < l2 {
		goto f
	}
	aw = (2 - l2) & 3
	if aw == 0 {
		U = l2
		goto af
	}
	S = b + 96 + l2<<2
	T = l2
	ax = aw
ag:
	bP = *(*int32)(unsafe.Add(a, uint32(S)))
	if bP == 0 {
		l = T
		goto b
	}
	ay = T + 1
	az = ax + -1
	if az != 0 {
		S = S + 4
		T = ay
		ax = az
		goto ag
	}
	U = ay
af:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = b + 96 + U<<2
	f = U
ah:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if bQ == 0 {
		l = f
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bR != 0 {
		goto ai
	}
	l = f + 1
	goto b
r:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aj {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aj + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	goto q
s:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ai {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ai + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	goto r
t:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ah {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ah + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	goto s
D:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ag {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ag + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	goto t
S:
	bF = m.G1
	bG = Fn10124(m, l3, b+64, b+96, l2, o, bF+59119, 1)
	a = m.M
	if bG < 0 {
		goto c
	}
	goto Y
X:
	P = *(*int32)(unsafe.Add(a, uint32(ak+K)))
	ar = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ar {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ar + 1
an:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+bE<<2))) = P
	goto B
W:
	O = *(*int32)(unsafe.Add(a, uint32(ak+K)))
	aq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aq {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aq + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	goto B
ai:
	bS = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if bS == 0 {
		goto J
	}
	bT = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if bT == 0 {
		goto K
	}
	aA = f + 4
	if aA != 2 {
		e = e + 16
		f = aA
		goto ah
	}
	goto f
z:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aG {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aG + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aH {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aH + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Z
	if aE == 0 {
		goto ar
	}
	bU = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[135])))
	aI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aI {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aI + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
ar:
	if aF == 0 {
		goto at
	}
	bV = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[135])))
	aJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aJ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aJ + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
at:
	bW = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < aK {
		goto av
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = aK + 1
av:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bY
	goto f
A:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aD {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aD + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = X
	aE = 0
	aF = aC
	goto z
R:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aB {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aB + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	aC = 0
	goto A
F:
	aL = i + 7675
	goto G
H:
	aM = 2
	goto I
a:
	bb = m.G1
	Fn10076(m, bb+59081, 515, bb+4010)
	a = m.M
	h = 0
	goto y
L:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto ay
	}
	b5 = m.G15
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_GivenExceptionMatches(m, aP, b6)
	a = m.M
	if b7 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	aQ = Fn10078(m, ac)
	a = m.M
	if aQ == 0 {
		goto a
	}
	c = aQ
	goto u
M:
	cb = m.Env.PyObject_GetAttr(m, c, aR)
	a = m.M
	d = cb
	goto N
O:
	if 1073741823 < p {
		goto a
	}
	ba = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
P:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aU {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aU + 1
az:
	aV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aV {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aV + 1
aA:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto C
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	g = ae
	k = ad
	aY = b + 64
	aZ = 2
	goto Q
}
func Fn10799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, br, b, bs, L, N, X, O, bt, bu, k, E, bv, bw, bx, F int32
	var Y, c, by, Z, bz, aa, bA, G, bB, bC, bD, ab, ac, bE, f, bF int32
	var bG, bH, bI, ad, ae, af, ag, bJ, ah, bK, ai, bL, bM, P, aj, bN int32
	var Q, bO, v, ak, al, bP, bQ, bR, am, g, bS, bT, bU, bV, an, ao int32
	var ap, aq, ar, bW, R, bX, w, as, at, bY, bZ, b0, au, b1, av, b2 int32
	var aw, b3, b4, S, h, b5, ax, b6, ay, b7, b8, e, az, aA, aB, b9 int32
	var aC, ca, aD, cb, cc, i, aE, cd, aF, ce, aG, cf, cg, j, aH, ch int32
	var aI, ci, aJ, cj, ck, l, cl, aK, cm, aL, cn, co, s, cp, cq, T int32
	var U, aM, aN, aO, aP, aQ, x, t, aR, n, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, cr, a4, cs, a5, ct, cu, a6, a7, a8, cv int32
	var a9, cw, ba, cx, cy, V, y, u, z, A, bb, bc, H, I, J, bd int32
	var be, o, p, q, bf, bg, bh, bi, B, C, bj, bk, bl, bm, d, bn int32
	var r, K, bo, bp, bq, D int32
	var cz int64
	_, _ = bx, bD
	W = 0
	br = m.G0
	b = br - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	bs = m.G1
	cz = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cz
	if l3 == W {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto b
	}
	if L == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 39300
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 95378
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, G+94797, b)
	a = m.M
b:
	bq = m.G1
	Fn10677(m, bq+39268, 445, bq+4210)
	a = m.M
	D = 0
c:
	m.G0 = b + 96
	return D
m:
	if f != 0 {
		goto H
	}
	d = 447
a:
	bn = m.G1
	Fn10677(m, bn+39268, d, bn+4210)
	a = m.M
	r = 0
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		D = r
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bo {
		D = r
		goto c
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bp
	if bp != 0 {
		D = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	D = r
	goto c
I:
	bE = m.Env.PyObject_GetAttr(m, c, Z)
	a = m.M
	f = bE
	goto m
J:
	if k == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
e:
	by = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[137])))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if aa == 0 {
		goto I
	}
	bA = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, c, Z)
	a = m.M
	f = bA
	goto m
k:
	if l2 != 1 {
		goto G
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	c = F
	goto e
l:
	O = 0
	bt = m.G1
	bu = Fn10779(m, l3, l1+l2<<2, b+64, O, b+60, l2, L, bt+39300, O)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bu < O {
		goto J
	}
	if l2 != 0 {
		c = k
		goto e
	}
	if k != 0 {
		c = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 39300
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 95378
	bv = m.G10
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, E+94797, b+32)
	a = m.M
	goto b
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < X {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = X + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	goto l
H:
	bF = m.G12
	if f == bF {
		goto n
	}
	bG = m.G11
	if f == bG {
		goto n
	}
	bH = m.G5
	if f != bH {
		goto M
	}
n:
	bI = m.G12
	ae = base.B2i32(f == bI)
N:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if ae == 0 {
		goto O
	}
	bJ = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[137])))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if ai == 0 {
		goto P
	}
	bL = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	P = bL
Q:
	if P != 0 {
		r = P
		goto d
	}
	d = 448
	goto a
p:
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	d = bl
	goto a
f:
	bj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bj {
		d = B
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bk
	if bk != 0 {
		d = B
		goto a
	}
	bl = B
	bm = C
	goto p
M:
	ad = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= ad {
		ae = ad
		goto N
	}
	B = 447
	C = f
	goto f
O:
	aj = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[138])))
	Q = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[139])))
	bO = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bN, Q, bO)
	a = m.M
	if v == 0 {
		goto R
	}
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ak {
		g = v
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ak + 1
	g = v
q:
	bS = m.G12
	if g == bS {
		goto r
	}
	bT = m.G11
	if g == bT {
		goto r
	}
	bU = m.G5
	if g != bU {
		goto S
	}
r:
	bV = m.G12
	ao = base.B2i32(g == bV)
T:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto s
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if ao == 0 {
		goto U
	}
	ar = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[138])))
	R = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[139])))
	bX = *(*int32)(unsafe.Add(a, uint32(R)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bW, R, bX)
	a = m.M
	if w == 0 {
		goto V
	}
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < as {
		h = w
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = as + 1
	h = w
t:
	b5 = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[141])))
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if ay == 0 {
		goto W
	}
	b7 = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, h, ax)
	a = m.M
	e = b7
X:
	if e != 0 {
		goto Y
	}
	az = 0
	y = 451
	u = h
	z = az
	A = az
g:
	bb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bb {
		goto u
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bc
	if bc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	if e == 0 {
		o = y
		p = z
		q = A
		goto h
	}
	H = y
	I = z
	J = A
Z:
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bd {
		o = H
		p = I
		q = J
		goto h
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = be
	if be != 0 {
		o = H
		p = I
		q = J
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = H
	p = I
	q = J
h:
	if q == 0 {
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bf {
		goto i
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bg
	if bg != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	if p == 0 {
		d = o
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bh {
		d = o
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bi
	if bi == 0 {
		bl = o
		bm = p
		goto p
	}
	d = o
	goto a
P:
	bM = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	P = bM
	goto Q
R:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto v
	}
	bP = m.G15
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_GivenExceptionMatches(m, al, bQ)
	a = m.M
	if bR != 0 {
		goto aa
	}
	d = 450
	goto a
v:
	am = Fn10680(m, Q)
	a = m.M
	if am != 0 {
		g = am
		goto q
	}
	d = 450
	goto a
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
S:
	an = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= an {
		ao = an
		goto T
	}
	B = 450
	C = g
	goto f
U:
	b1 = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[140])))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	if aw == 0 {
		goto ab
	}
	b3 = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, c, av)
	a = m.M
	S = b3
ac:
	if S != 0 {
		r = S
		goto d
	}
	d = 458
	goto a
V:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto w
	}
	bY = m.G15
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_GivenExceptionMatches(m, at, bZ)
	a = m.M
	if b0 != 0 {
		goto ad
	}
	d = 451
	goto a
w:
	au = Fn10680(m, R)
	a = m.M
	if au != 0 {
		h = au
		goto t
	}
	d = 451
	goto a
ad:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
ab:
	b4 = m.Env.PyObject_GetAttr(m, c, av)
	a = m.M
	S = b4
	goto ac
W:
	b8 = m.Env.PyObject_GetAttr(m, h, ax)
	a = m.M
	e = b8
	goto X
Y:
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto x
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	b9 = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[142])))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aD == 0 {
		goto ae
	}
	cb = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, c, aC)
	a = m.M
	i = cb
af:
	if i != 0 {
		goto ag
	}
	aE = 0
	H = 452
	I = aE
	J = aE
	goto Z
ae:
	cc = m.Env.PyObject_GetAttr(m, c, aC)
	a = m.M
	i = cc
	goto af
ag:
	cd = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[143])))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aG == 0 {
		goto ah
	}
	cf = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, c, aF)
	a = m.M
	j = cf
ai:
	aH = 0
	if j != 0 {
		goto aj
	}
	y = 453
	u = i
	z = aH
	A = 0
	goto g
ah:
	cg = m.Env.PyObject_GetAttr(m, c, aF)
	a = m.M
	j = cg
	goto ai
aj:
	ch = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[144])))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if aJ == 0 {
		goto ak
	}
	cj = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, c, aI)
	a = m.M
	l = cj
al:
	if l != 0 {
		goto am
	}
	y = 454
	u = i
	z = aH
	A = j
	goto g
ak:
	ck = m.Env.PyObject_GetAttr(m, c, aI)
	a = m.M
	l = ck
	goto al
am:
	cl = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[145])))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aL == 0 {
		goto an
	}
	cn = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, c, aK)
	a = m.M
	s = cn
ao:
	if s != 0 {
		goto ap
	}
	y = 455
	u = i
	z = l
	A = j
	goto g
an:
	co = m.Env.PyObject_GetAttr(m, c, aK)
	a = m.M
	s = co
	goto ao
ap:
	cp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cq = m.G21
	if cp == cq {
		goto aq
	}
	aQ = b + 64 | 4
	x = e
	t = 0
	aR = -2147483644
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	n = Fn10663(m, x, aQ, aR)
	a = m.M
	if t == 0 {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aS {
		goto j
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aT
	if aT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aU {
		goto y
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	aW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aW {
		goto z
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aX
	if aX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aY {
		goto A
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aZ
	if aZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	a0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a0 {
		goto B
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a1
	if a1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	a2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a2 {
		goto C
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a3
	if a3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
C:
	if n != 0 {
		goto as
	}
	d = 451
	goto a
aq:
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aM {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aM + 1
at:
	aN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aN {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aN + 1
au:
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aO {
		goto D
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	aQ = b + 64
	x = T
	t = U
	aR = 5
	goto ar
as:
	cr = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[137])))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cs)+76))
	if a5 == 0 {
		goto av
	}
	ct = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, c, a4, n)
	a = m.M
	a6 = ct
aw:
	if 0 <= a6 {
		goto ax
	}
	B = 451
	C = n
	goto f
av:
	cu = m.Env.PyObject_SetAttr(m, c, a4, n)
	a = m.M
	a6 = cu
	goto aw
ax:
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a7 {
		goto E
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a8
	if a8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	cv = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[137])))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if ba == 0 {
		goto ay
	}
	cx = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, c, a9)
	a = m.M
	V = cx
az:
	if V != 0 {
		r = V
		goto d
	}
	d = 457
	goto a
ay:
	cy = m.Env.PyObject_GetAttr(m, c, a9)
	a = m.M
	V = cy
	goto az
}
func Fn10802(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, bA, b, c, bB, bC, N, af, bD, bE, bF, bG, ag, O, bH, ah int32
	var bI, bJ, f, bK, ai, bL, aj, bM, bN, d, ak, al, bO, i, am, bP int32
	var an, bQ, bR, P, bS, bT, bU, bV, Q, q, e, r, s, x, ao, R int32
	var S, T, y, g, ap, aq, ar, as, bW, bX, bY, bZ, at, au, av, aw int32
	var ax, ay, b0, az, b1, aA, b2, b3, U, aB, aC, b4, V, b5, b6, aD int32
	var b7, b8, b9, ca, t, aE, aF, aG, aH, aI, aJ, aK, h, aL, aM, aN int32
	var aO, W, cb, aP, aQ, j, cc, aR, aS, aT, u, cd, aU, aV, k, aW int32
	var aX, aY, D, ce, aZ, l, cf, E, X, a0, a1, a2, a3, z, v, a4 int32
	var a5, a6, w, a7, a8, a9, ba, bb, bc, bd, cg, Y, n, ch, be, Z int32
	var bf, aa, bg, ci, bh, bi, bj, bk, cj, bl, F, bm, bn, ck, cl, ab int32
	var ac, bo, bp, cm, cn, A, o, p, G, bq, br, H, I, bs, bt, B int32
	var J, bu, bv, K, bw, bx, ad, co, by, L, ae int32
	var bz int64
	C = 0
	bA = m.G0
	b = bA - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bB {
	case 0:
		goto I
	case 1:
		goto J
	default:
		ae = C
	}
s:
	m.G0 = b + 32
	return ae
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10690(m, l0)
	a = m.M
	ae = L
	goto s
b:
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if J == 0 {
		goto f
	}
	bu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bu {
		goto f
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bv
	if bv != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
f:
	K = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if K == 0 {
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bw {
		goto g
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bx
	if bx != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
g:
	ad = 0
	co = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if co == ad {
		L = ad
		goto e
	}
	by = m.G1
	Fn10806(m)
	a = m.M
	Fn10677(m, by+44467, B, by+4210)
	a = m.M
	L = ad
	goto e
t:
	bs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bs {
		B = H
		goto b
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bt
	if bt != 0 {
		B = H
		goto b
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	B = H
	goto b
a:
	G = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if G == 0 {
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bq {
		goto h
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = br
	if br != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	if p == 0 {
		B = o
		goto b
	}
	H = o
	I = p
	goto t
c:
	o = 465
	p = A
	goto a
i:
	A = 0
	goto c
u:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto v
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aN {
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aO
	if aO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	cb = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[146])))
	j = m.Env.X_PyType_Lookup(m, aP, aQ)
	a = m.M
	if j == W {
		goto K
	}
	cc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cc)+136))
	if aR != 0 {
		goto L
	}
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		u = j
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aS + 1
	u = j
x:
	cd = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[147])))
	k = m.Env.X_PyType_Lookup(m, aU, aV)
	a = m.M
	if k == 0 {
		goto M
	}
	aW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+136))
	if aX != 0 {
		goto N
	}
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aY {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aY + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	aZ = aW
	l = k
P:
	cf = m.G21
	if aZ == cf {
		goto Q
	}
	z = l
	v = 0
	a4 = b + 12
	a5 = -2147483648
R:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	w = Fn10663(m, z, a4, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	if v == a6 {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a7 {
		goto j
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a8
	if a8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	a9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a9 {
		goto y
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ba
	if ba != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bb
	if w == bb {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bc {
		goto z
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bd
	if bd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	Y = cg
S:
	n = *(*int32)(unsafe.Add(a, uint32(Y)))
	if n == 0 {
		goto T
	}
	ch = m.G5
	if n != ch {
		goto U
	}
T:
	be = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if be != 0 {
		Y = be
		goto S
	}
	Z = 0
	bh = Z
	bi = Z
	bj = Z
V:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = w
	bk = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bk {
		bl = w
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bk + 1
	cj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bl = cj
W:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bj
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bh
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bi
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = u
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if F == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bm {
		goto l
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bn
	if bn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ae = bl
	goto s
J:
	q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bz
	r = *(*int32)(unsafe.Add(a, uint32(c)+36))
	s = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bz
	if l2 != 0 {
		goto X
	}
	x = 0
	Fn10648(m, x)
	a = m.M
	Fn10648(m, x)
	a = m.M
	Fn10648(m, x)
	a = m.M
	ao = m.G1
	Fn10677(m, ao+44333, 466, ao+4210)
	a = m.M
	Fn10804(m, l1, b+20, b+24, b+28)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S
	T = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T
	y = m.Env.PyTuple_FromArray(m, b+8, int32(3))
	a = m.M
	if y == x {
		goto m
	}
	g = Fn10712(m, e, y, 0)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto A
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	ar = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ar {
		goto B
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = as
	if as != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
B:
	if g == 0 {
		goto m
	}
	bW = m.G12
	if g == bW {
		goto C
	}
	bX = m.G11
	if g == bX {
		goto C
	}
	bY = m.G5
	if g != bY {
		goto Y
	}
C:
	bZ = m.G12
	U = base.B2i32(g == bZ)
Z:
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto D
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	if U < 0 {
		goto m
	}
	if U != 0 {
		goto aa
	}
	b4 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn10702(m, b4, R, S, T)
	a = m.M
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = V
m:
	Fn10805(m, l1, q, s, r)
	a = m.M
	A = x
	goto c
I:
	bC = m.G5
	if l2 == bC {
		goto ab
	}
	N = 0
	af = 463
	if l2 == N {
		o = af
		p = N
		goto a
	}
	bD = m.G1
	bE = m.G10
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	m.Env.PyErr_SetString(m, bF, bD+32934)
	a = m.M
	o = af
	p = N
	goto a
ab:
	bG = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[148])))
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if ah == 0 {
		goto ac
	}
	bI = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, O, ag)
	a = m.M
	f = bI
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f != 0 {
		goto ae
	}
	B = 465
	goto b
ac:
	bJ = m.Env.PyObject_GetAttr(m, O, ag)
	a = m.M
	f = bJ
	goto ad
ae:
	bK = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[149])))
	bL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if aj == 0 {
		goto af
	}
	bM = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, f, ai)
	a = m.M
	d = bM
ag:
	if d == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto E
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = m.Env.PyDict_Copy(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i != 0 {
		goto ah
	}
	H = 465
	I = d
	goto t
af:
	bN = m.Env.PyObject_GetAttr(m, f, ai)
	a = m.M
	d = bN
	goto ag
ah:
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bP)+64))
	if an == 0 {
		goto ai
	}
	bQ = m.G1
	bR = m.Env.Py_EnterRecursiveCall(m, bQ+12646)
	a = m.M
	if bR != 0 {
		goto n
	}
	P = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, d, am, i)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if P == 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = P
	h = P
	goto u
ai:
	Q = m.Env.PyObject_Call(m, d, am, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	if Q != 0 {
		h = Q
		goto u
	}
	A = d
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	A = d
	goto c
aj:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS != 0 {
		goto n
	}
	bT = m.G1
	bU = m.G14
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	m.Env.PyErr_SetString(m, bV, bT+45831)
	a = m.M
	goto n
d:
	aI = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < aJ {
		L = aI
		goto e
	}
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ + 1
	L = aK
	goto e
aa:
	Fn10648(m, R)
	a = m.M
	Fn10648(m, S)
	a = m.M
	Fn10648(m, T)
	a = m.M
	Fn10805(m, l1, q, s, r)
	a = m.M
	goto d
o:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto F
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	if t == 0 {
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aH
	if aH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
ak:
	b5 = m.G1
	b6 = m.Env.Py_EnterRecursiveCall(m, b5+12646)
	a = m.M
	if b6 != 0 {
		goto G
	}
	aD = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, e, az, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aD != 0 {
		t = aD
		goto o
	}
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 != 0 {
		goto G
	}
	b8 = m.G1
	b9 = m.G14
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	m.Env.PyErr_SetString(m, ca, b8+45831)
	a = m.M
G:
	t = 0
	goto o
Y:
	b3 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	U = b3
	goto Z
X:
	if q == 0 {
		goto p
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < at {
		goto p
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	if au != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if s == 0 {
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto q
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	if r == 0 {
		goto r
	}
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		goto r
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	if e == 0 {
		goto d
	}
	b0 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[150])))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b1)+64))
	if aA != 0 {
		goto ak
	}
	b2 = m.Env.PyObject_Call(m, e, az, int32(0))
	a = m.M
	t = b2
	goto o
K:
	cm = m.G4
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	m.Env.PyErr_SetObject(m, cn, aQ)
	a = m.M
	A = W
	goto c
L:
	aT = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, j, h, aP)
	a = m.M
	if aT == 0 {
		goto i
	}
	u = aT
	goto x
k:
	ab = 0
	ac = 465
	bo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bo {
		o = ac
		p = ab
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bp
	if bp != 0 {
		o = ac
		p = ab
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	o = ac
	p = ab
	goto a
M:
	ck = m.G4
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	m.Env.PyErr_SetObject(m, cl, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto k
N:
	D = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, k, h, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	if D == 0 {
		goto k
	}
	ce = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aZ = ce
	l = D
	goto P
Q:
	E = *(*int32)(unsafe.Add(a, uint32(l)+8))
	X = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a0 + 1
al:
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a1 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a1 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a2 {
		goto H
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a3
	if a3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	z = E
	v = X
	a4 = b + 8
	a5 = 1
	goto R
U:
	bf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bf {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bf + 1
an:
	aa = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bg {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bg + 1
ao:
	ci = m.Env.PyException_GetTraceback(m, n)
	a = m.M
	bh = n
	bi = aa
	bj = ci
	goto V
}
func Fn11392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, bL, b, bM, W, X, ag, Y, bN, bO, o, I, bP, bQ, bR, J int32
	var ah, x, ai, bS, Z, bT, y, aj, K, bU, bV, bW, ak, al, am, bX int32
	var bY, bZ, an, ao, f, b0, ap, b1, aq, b2, b3, g, ar, as, at, b4 int32
	var b5, h, b6, b7, b8, b9, ca, aa, au, av, aw, ax, ay, cb, L, cc int32
	var e, az, aA, cd, ce, cf, aB, aC, aD, cg, ch, ci, aE, aF, aG, aH int32
	var i, cj, aI, ck, aJ, cl, cm, j, aK, aL, cn, co, ab, ac, aM, aN int32
	var aO, aP, z, s, aQ, aR, aS, aT, aU, aV, aW, k, cp, aX, cq, aY int32
	var cr, cs, d, aZ, a0, a1, a2, ct, ad, cu, A, a3, a4, cv, cw, cx int32
	var a5, l, cy, a6, cz, a7, cA, cB, n, a8, a9, cC, cD, N, B, ba int32
	var bb, bc, bd, cE, be, ae, cF, bf, bg, C, p, D, bh, bi, bj, bk int32
	var bl, bm, bn, bo, bp, bq, br, O, P, Q, R, bs, bt, bu, E, F int32
	var G, bv, bw, bx, by, bz, bA, bB, t, u, v, S, T, U, bC, bD int32
	var q, r, bE, bF, bG, bH, c, bI, w, V, bJ, bK, H int32
	var cG int64
	_, _ = bR, bW
	af = 0
	bL = m.G0
	b = bL - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	bM = m.G1
	cG = *(*int64)(unsafe.Add(a, uint32(bM)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cG
	if l3 == af {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto b
	}
	if W == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 54854
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 95378
	bU = m.G10
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, K+94797, b)
	a = m.M
b:
	ao = m.G1
	Fn11305(m, ao+54827, 21, ao+1361)
	a = m.M
	H = 0
c:
	m.G0 = b + 80
	return H
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if V == 0 {
		H = w
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bJ {
		H = w
		goto c
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bK
	if bK != 0 {
		H = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	H = w
	goto c
a:
	bI = m.G1
	Fn11305(m, bI+54827, c, bI+1361)
	a = m.M
	w = 0
	goto e
f:
	b0 = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[154])))
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if aq == 0 {
		goto M
	}
	b2 = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, f, ap)
	a = m.M
	g = b2
N:
	if g != 0 {
		goto O
	}
	ar = 0
	O = ar
	P = f
	Q = ar
	R = 22
P:
	bs = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bs {
		t = O
		u = Q
		v = R
		goto d
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bt
	if bt == 0 {
		by = O
		bz = P
		bA = Q
		bB = R
		goto o
	}
	t = O
	u = Q
	v = R
d:
	if u == 0 {
		q = t
		r = v
		goto g
	}
	S = t
	T = u
	U = v
Q:
	bC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bC {
		q = S
		r = U
		goto g
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bD
	if bD != 0 {
		q = S
		r = U
		goto g
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	q = S
	r = U
g:
	if q == 0 {
		c = r
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bE {
		c = r
		goto a
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bF
	if bF != 0 {
		c = r
		goto a
	}
	bG = q
	bH = r
R:
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	c = bH
	goto a
S:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto p
	}
	bX = m.G15
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_GivenExceptionMatches(m, am, bY)
	a = m.M
	if bZ != 0 {
		goto T
	}
	c = 22
	goto a
U:
	if o == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
h:
	ai = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[152])))
	Z = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[153])))
	bT = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bS, Z, bT)
	a = m.M
	if y == 0 {
		goto S
	}
	aj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aj {
		f = y
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aj + 1
	f = y
	goto f
m:
	if l2 != 1 {
		goto L
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ah {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ah + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	x = J
	goto h
n:
	Y = 0
	bN = m.G1
	bO = Fn11393(m, l3, l1+l2<<2, b+64, Y, b+60, l2, W, bN+54854, Y)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bO < Y {
		goto U
	}
	if l2 != 0 {
		x = o
		goto h
	}
	if o != 0 {
		x = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 54854
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 95378
	bP = m.G10
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, I+94797, b+32)
	a = m.M
	goto b
K:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ag {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ag + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	goto n
p:
	an = Fn11308(m, Z)
	a = m.M
	if an != 0 {
		f = an
		goto f
	}
	c = 22
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
M:
	b3 = m.Env.PyObject_GetAttr(m, f, ap)
	a = m.M
	g = b3
	goto N
o:
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	t = by
	u = bA
	v = bB
	goto d
i:
	bv = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bv {
		t = 0
		u = F
		v = G
		goto d
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bw
	bx = 0
	if bw != 0 {
		t = bx
		u = F
		v = G
		goto d
	}
	by = bx
	bz = E
	bA = F
	bB = G
	goto o
q:
	S = bu
	T = d
	U = 26
	goto Q
r:
	bu = 0
	goto q
O:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[155])))
	h = m.Env.PyObject_RichCompare(m, g, b5, int32(5))
	a = m.M
	if h == 0 {
		goto t
	}
	b6 = m.G12
	if h == b6 {
		goto u
	}
	b7 = m.G11
	if h == b7 {
		goto u
	}
	b8 = m.G5
	if h != b8 {
		goto X
	}
u:
	b9 = m.G12
	aa = base.B2i32(h == b9)
Y:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto v
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if aa < 0 {
		goto t
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto w
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	ay = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[152])))
	L = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[156])))
	cc = *(*int32)(unsafe.Add(a, uint32(L)+12))
	e = m.Env.X_PyDict_GetItem_KnownHash(m, cb, L, cc)
	a = m.M
	if aa == 0 {
		goto Z
	}
	if e == 0 {
		goto aa
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		k = e
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = az + 1
	k = e
x:
	cp = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[157])))
	cq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aY == 0 {
		goto ab
	}
	cr = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, k, aX)
	a = m.M
	d = cr
ac:
	aZ = 26
	if d != 0 {
		goto ad
	}
	E = k
	F = 0
	G = aZ
	goto i
j:
	cj = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[157])))
	ck = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(ck)+72))
	if aJ == 0 {
		goto ae
	}
	cl = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, i, aI)
	a = m.M
	j = cl
af:
	if j != 0 {
		goto ag
	}
	E = i
	F = 0
	G = 27
	goto i
t:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if aF <= 1073741823 {
		goto ah
	}
	c = 22
	goto a
X:
	ca = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	aa = ca
	goto Y
Z:
	if e == 0 {
		goto ai
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		i = e
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aC + 1
	i = e
	goto j
aa:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto y
	}
	cd = m.G15
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_GivenExceptionMatches(m, aA, ce)
	a = m.M
	if cf != 0 {
		goto aj
	}
	c = 26
	goto a
y:
	aB = Fn11308(m, L)
	a = m.M
	if aB != 0 {
		k = aB
		goto x
	}
	c = 26
	goto a
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
ai:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto z
	}
	cg = m.G15
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, aD, ch)
	a = m.M
	if ci != 0 {
		goto ak
	}
	c = 27
	goto a
z:
	aE = Fn11308(m, L)
	a = m.M
	if aE != 0 {
		i = aE
		goto j
	}
	c = 27
	goto a
ak:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
ah:
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	aH = 22
	if aG != 0 {
		c = aH
		goto a
	}
	bG = g
	bH = aH
	goto R
ae:
	cm = m.Env.PyObject_GetAttr(m, i, aI)
	a = m.M
	j = cm
	goto af
ag:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto A
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	if aL != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	cn = *(*int32)(unsafe.Add(a, uint32(j)+4))
	co = m.G21
	if cn == co {
		goto al
	}
	z = j
	s = 0
	aQ = b + 68
	aR = -2147483647
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	aS = Fn11296(m, z, aQ, aR)
	a = m.M
	if s == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		goto B
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	if aW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
B:
	if aS != 0 {
		w = aS
		goto e
	}
	c = 27
	goto a
al:
	ab = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aM {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aM + 1
an:
	aN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aN {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aN + 1
ao:
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aO {
		goto C
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aP
	if aP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	z = ab
	s = ac
	aQ = b + 64
	aR = 2
	goto am
ab:
	cs = m.Env.PyObject_GetAttr(m, k, aX)
	a = m.M
	d = cs
	goto ac
ad:
	a0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a0 {
		goto D
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a1
	if a1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	a2 = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[152])))
	ad = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[158])))
	cu = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, ct, ad, cu)
	a = m.M
	if A == 0 {
		goto ap
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a3 {
		l = A
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a3 + 1
	l = A
E:
	cy = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[159])))
	cz = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if a7 == 0 {
		goto aq
	}
	cA = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, l, a6)
	a = m.M
	n = cA
ar:
	if n == 0 {
		E = l
		F = d
		G = aZ
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a8 {
		goto F
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a9
	if a9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	cC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cD = m.G21
	if cC != cD {
		goto as
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ba {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ba + 1
at:
	bb = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bb {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bb + 1
au:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		goto G
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	if bd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	cE = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[160])))
	if be == 0 {
		goto av
	}
	bg = b + 64
	C = B
	p = be
	D = N
	bh = 2
aw:
	bi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bi {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bi + 1
ax:
	bj = m.Env.PyObject_Vectorcall(m, D, bg, bh, p)
	a = m.M
	if C == 0 {
		goto l
	}
	bk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bk {
		goto l
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bl
	if bl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	bm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bm {
		goto H
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bn
	if bn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bo {
		goto I
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bp
	if bp != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
I:
	bq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bq {
		goto J
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = br
	if br != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
J:
	if bj != 0 {
		w = bj
		goto e
	}
	c = 26
	goto a
ap:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto ay
	}
	cv = m.G15
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_GivenExceptionMatches(m, a4, cw)
	a = m.M
	if cx == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	a5 = Fn11308(m, ad)
	a = m.M
	if a5 == 0 {
		goto r
	}
	l = a5
	goto E
aq:
	cB = m.Env.PyObject_GetAttr(m, l, a6)
	a = m.M
	n = cB
	goto ar
av:
	O = n
	P = B
	Q = N
	R = 26
	goto P
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	cF = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[160])))
	if bf == ae {
		bu = n
		goto q
	}
	bg = b + 68
	C = ae
	p = bf
	D = d
	bh = -2147483647
	goto aw
}
