//go:build !arm64 && !amd64

package p91

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p90"
	"unsafe"
)

func Fn553(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aD, ct, b, ah, w, cu, ai, r, cv, aE, aj, aF, ak, aG, cw, N int32
	var c, d, aH, aI, cx, al, cy, C, aJ, aK, cz, cA, cB, aL, h, cC int32
	var aM, cD, aN, cE, cF, e, aO, aP, cG, cH, x, y, aQ, aR, am, an int32
	var aS, aT, O, l, s, P, aU, z, aV, aW, aX, aY, aZ, a0, Q, a1 int32
	var a2, a3, a4, a5, a6, D, R, a7, a8, f, a9, S, ba, bb, bc, bd int32
	var be, T, bf, bg, n, bh, cI, U, t, o, cJ, bi, cK, cL, cM, cN int32
	var cO, ao, bj, ap, bk, cP, bl, aq, bm, cQ, cR, ar, V, cS, as, cT int32
	var E, bn, bo, cU, cV, cW, bp, i, cX, cY, F, G, bq, br, at, au int32
	var bs, bt, W, X, p, u, bu, g, bv, bw, bx, by, Y, bz, cZ, av int32
	var c0, H, bA, bB, c1, c2, c3, bC, j, c4, bD, c5, bE, c6, c7, k int32
	var bF, bG, bH, c8, c9, aw, ax, bI, bJ, bK, bL, bM, bN, A, I, Z int32
	var bO, bP, bQ, bR, bS, bT, bU, ay, bV, bW, az, bX, bY, aA, bZ, b0 int32
	var b1, aa, b2, b3, b4, b5, b6, b7, b8, aB, J, K, q, B, L, b9 int32
	var ab, ca, cb, cc, cd, ce, cf, ac, cg, ch, ad, ci, cj, ae, ck, cl int32
	var cm, cn, co, aC, af, ag, cp, cq, cr, cs, v int32
	aD = 0
	ct = m.G0
	b = ct - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aD
	ah = b + 16
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(w)+92))
	ai = cu
S:
	r = *(*int32)(unsafe.Add(a, uint32(ai)))
	if r == 0 {
		goto T
	}
	cv = m.G5
	if r != cv {
		goto U
	}
T:
	aE = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aE != 0 {
		ai = aE
		goto S
	}
	aj = 0
	N = aj
	c = aj
	d = aj
V:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aH
	aI = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[0])))
	al = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[1])))
	cy = *(*int32)(unsafe.Add(a, uint32(al)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cx, al, cy)
	a = m.M
	if C == aH {
		goto W
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aJ {
		h = C
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aJ + 1
	h = C
B:
	cC = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[2])))
	cD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if aN == 0 {
		goto X
	}
	cE = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, h, aM)
	a = m.M
	e = cE
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		f = h
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		goto C
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	cG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cH = m.G43
	if cG == cH {
		goto Z
	}
	O = ah
	l = 0
	s = e
	P = -2147483648
f:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	z = Fn404(m, s, O, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	if l == aU {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		goto g
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aX {
		goto D
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aY
	if aY != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aZ
	if z == aZ {
		goto aa
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(w)+92))
	Q = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = N
	if Q == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
h:
	if d == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if c == 0 {
		v = z
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		v = z
		goto b
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 == 0 {
		cr = c
		cs = z
		goto E
	}
	v = z
b:
	m.G0 = b + 32
	return v
U:
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aF + 1
ab:
	ak = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aG {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aG + 1
ac:
	cw = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	N = r
	c = cw
	d = ak
	goto V
E:
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	v = cs
	goto b
a:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a9
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if S == a9 {
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bb
	if bb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bc
	if f == bc {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bd {
		goto k
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	if be != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	T = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if T == 0 {
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bf {
		goto l
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bg
	if bg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
l:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	bh = *(*int32)(unsafe.Add(a, uint32(w)+88))
	cI = m.G48
	U = 366
	if bh == n {
		J = n
		K = U
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	o = *(*int32)(unsafe.Add(a, uint32(cI)))
	if t == o {
		goto m
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(cJ)+84))
	if bi&67108864 == 0 {
		goto ad
	}
	cK = Fn416(m, t, o)
	a = m.M
	ar = cK
F:
	if ar == 0 {
		J = n
		K = U
		goto c
	}
m:
	V = m.G1
	Fn393(m, V+4469, 366, V+1936)
	a = m.M
	Fn394(m, w, b+28, b+20, b+24)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[0])))
	as = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[3])))
	cT = *(*int32)(unsafe.Add(a, uint32(as)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cS, as, cT)
	a = m.M
	if E == 0 {
		goto ae
	}
	bn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bn {
		i = E
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bn + 1
	i = E
G:
	cX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cY = m.G43
	if cX == cY {
		goto af
	}
	W = -2147483648
	X = ah
	p = 0
	u = i
n:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	g = Fn404(m, u, X, W)
	a = m.M
	if p == bu {
		goto o
	}
	bv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bv {
		goto o
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bw
	if bw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	bx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bx {
		goto H
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = by
	if by != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	Y = 0
	if g == Y {
		aB = Y
		goto p
	}
	bz = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[0])))
	av = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[1])))
	c0 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cZ, av, c0)
	a = m.M
	if H == 0 {
		goto ag
	}
	bA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bA {
		j = H
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bA + 1
	j = H
I:
	c4 = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[4])))
	c5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if bE == 0 {
		goto ah
	}
	c6 = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, j, bD)
	a = m.M
	k = c6
ai:
	bF = 369
	if k != 0 {
		goto aj
	}
	q = j
	B = g
	L = bF
d:
	b9 = *(*int32)(unsafe.Add(a, uint32(w)+92))
	ab = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = N
	if ab == 0 {
		goto q
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ca {
		goto q
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cb
	if cb != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
q:
	if d == 0 {
		goto r
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto r
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if c == 0 {
		goto s
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ce {
		goto s
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cf
	if cf != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ac == 0 {
		goto t
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cg {
		goto t
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ch
	if ch != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
t:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ad == 0 {
		goto u
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ci {
		goto u
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cj
	if cj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
u:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ae == 0 {
		goto v
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ck {
		goto v
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cl
	if cl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
v:
	if q == 0 {
		goto w
	}
	cm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cm {
		goto w
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cn
	if cn != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	co = m.G1
	Fn393(m, co+4469, L, co+1936)
	a = m.M
	aC = 0
	if B == aC {
		v = aC
		goto b
	}
	af = B
	ag = aC
ak:
	cp = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cp {
		v = ag
		goto b
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cq
	if cq != 0 {
		v = ag
		goto b
	}
	cr = af
	cs = ag
	goto E
W:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto J
	}
	cz = m.G11
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_GivenExceptionMatches(m, aK, cA)
	a = m.M
	if cB != 0 {
		goto al
	}
	f = 0
	goto a
J:
	aL = Fn415(m, al)
	a = m.M
	if aL != 0 {
		h = aL
		goto B
	}
	f = 0
	goto a
al:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
X:
	cF = m.Env.PyObject_GetAttr(m, h, aM)
	a = m.M
	e = cF
	goto Y
Z:
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ + 1
am:
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aR + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	am = 1
	an = b + 12
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aS {
		O = an
		l = x
		s = y
		P = am
		goto f
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	if aT != 0 {
		O = an
		l = x
		s = y
		P = am
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	O = an
	l = x
	s = y
	P = am
	goto f
aa:
	D = 0
	R = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if R == D {
		f = D
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a7 {
		f = D
		goto a
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = a8
	if a8 != 0 {
		f = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	f = D
	goto a
c:
	q = J
	B = 0
	L = K
	goto d
ad:
	cL = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+84))
	if -1 < cM {
		goto e
	}
	if -1 < bi {
		goto e
	}
	cN = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if cN&1073741824 == 0 {
		goto e
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if cO&64 == 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)+172))
	if ao == 0 {
		goto ao
	}
	bj = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if bj < 1 {
		J = n
		K = U
		goto c
	}
	ap = ao + 16
	bk = bj
ap:
	cP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if cP == o {
		goto m
	}
	bl = bk + -1
	if bl == 0 {
		J = n
		K = U
		goto c
	}
	ap = ap + 4
	bk = bl
	goto ap
e:
	cR = m.Env.PyErr_GivenExceptionMatches(m, t, o)
	a = m.M
	ar = cR
	goto F
ao:
	aq = t
aq:
	if aq == 0 {
		goto ar
	}
	bm = *(*int32)(unsafe.Add(a, uint32(aq)+128))
	if bm != o {
		aq = bm
		goto aq
	}
	goto m
ar:
	cQ = m.G14
	ar = base.B2i32(o == cQ)
	goto F
p:
	J = aB
	K = 368
	goto c
ae:
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto as
	}
	cU = m.G11
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_GivenExceptionMatches(m, bo, cV)
	a = m.M
	if cW == 0 {
		aB = n
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	bp = Fn415(m, as)
	a = m.M
	if bp == 0 {
		aB = n
		goto p
	}
	i = bp
	goto G
af:
	F = *(*int32)(unsafe.Add(a, uint32(i)+8))
	G = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bq {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bq + 1
at:
	br = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < br {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = br + 1
au:
	at = 1
	au = b + 12
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bs {
		W = at
		X = au
		p = G
		u = F
		goto n
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bt
	if bt != 0 {
		W = at
		X = au
		p = G
		u = F
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	W = at
	X = au
	p = G
	u = F
	goto n
ag:
	bB = m.Env.PyErr_Occurred(m)
	a = m.M
	if bB == 0 {
		goto K
	}
	c1 = m.G11
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_GivenExceptionMatches(m, bB, c2)
	a = m.M
	if c3 != 0 {
		goto av
	}
	q = Y
	B = g
	L = 369
	goto d
K:
	bC = Fn415(m, av)
	a = m.M
	if bC != 0 {
		j = bC
		goto I
	}
	q = Y
	B = g
	L = 369
	goto d
av:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
ah:
	c7 = m.Env.PyObject_GetAttr(m, j, bD)
	a = m.M
	k = c7
	goto ai
aj:
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bG {
		goto L
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bH
	if bH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	c8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c9 = m.G43
	if c8 == c9 {
		goto aw
	}
	bM = -2147483647
	bN = ah
	A = 0
	I = k
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	Z = Fn404(m, I, bN, bM)
	a = m.M
	if A == 0 {
		goto x
	}
	bO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bO {
		goto x
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bP
	if bP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
x:
	bQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bQ {
		goto M
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bR
	if bR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
M:
	if Z != 0 {
		goto ay
	}
	q = 0
	B = g
	L = bF
	goto d
aw:
	aw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bI {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bI + 1
az:
	bJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bJ {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bJ + 1
aA:
	bK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bK {
		goto N
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bL
	if bL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	bM = 2
	bN = b + 12
	A = ax
	I = aw
	goto ax
ay:
	bS = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bS {
		goto O
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bT
	if bT != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
O:
	bU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bU {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bU + 1
aB:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bV = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bV {
		goto P
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = bW
	if bW != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bX {
		goto Q
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = bY
	if bY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bZ {
		goto R
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = b0
	if b0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
R:
	b1 = *(*int32)(unsafe.Add(a, uint32(w)+92))
	aa = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = N
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b2
	if aa == b2 {
		goto y
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b3 {
		goto y
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b4
	if b4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
y:
	if d == 0 {
		goto z
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b5 {
		goto z
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b6
	if b6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if c == 0 {
		goto A
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b7 {
		goto A
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b8
	if b8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	af = g
	ag = g
	goto ak
}
func Fn600(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, n, o, y, z, A, b, f, p, g, q, r, s, t, c, u int32
	var h, i, j, B, C, k, v, D, E, l, F, G, d, w, e int32
	x = m.G5
	if l1 == x {
		goto d
	}
	n = 1
	if l0 == l1 {
		l = n
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = m.G35
	if o != y {
		goto e
	}
	z = Fn587(m, l0, l1)
	a = m.M
	return z
a:
	return int32(uint32(e^-1) >> 31)
c:
	if d != 0 {
		goto f
	}
	return 1
g:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = F - G
	goto c
b:
	return l
d:
	D = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	E = Fn428(m, D)
	a = m.M
	l = E
	goto b
e:
	A = m.G36
	if o != A {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto h
	}
	c = int32(uint32(b) >> 3)
i:
	if c == 0 {
		l = n
		goto b
	}
	if c == 1 {
		goto g
	}
	u = c<<2 + 8
	h = l0 + u
	i = l1 + u
	j = c
j:
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	k = B - C
	if uint32(j) < 2 {
		d = k
		goto c
	}
	v = -4
	if k == 0 {
		h = h + v
		i = i + v
		j = j + -1
		goto j
	}
	d = k
	goto c
h:
	p = 3
	g = b & p
	q = f & p
	if !(uint32(g) <= uint32(q)) {
		e = -1
		goto a
	}
	if !(uint32(q) <= uint32(g)) {
		e = 1
		goto a
	}
	r = 3
	s = int32(uint32(b) >> (uint(r) % 32))
	t = (s - int32(uint32(f)>>(uint(r)%32))) * (1 - g)
	if t != 0 {
		e = t
		goto a
	}
	c = s
	goto i
f:
	if b&2 != 0 {
		goto k
	}
	w = d
l:
	e = w
	goto a
k:
	w = 0 - d
	goto l
}
func Fn634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b2, b, am, b3, U, V, an, W, ao, X, b4, b5, ap, b6, aq, b7 int32
	var ar, Y, b8, F, b9, ca, cb, G, as, at, H, au, Z, aa, av, cc int32
	var aw, cd, ax, e, c, ay, ce, az, cf, aA, cg, x, ch, aB, aC, aD int32
	var ci, cj, ck, I, aE, aF, aG, cl, k, aH, cm, cn, co, cp, aI, aJ int32
	var aK, aL, aM, aN, cq, r, aO, cr, cs, g, aP, aQ, aR, aS, aT, ct int32
	var cu, cv, cw, aU, aV, aW, aX, d, cx, aY, cy, ab, cz, z, aZ, a0 int32
	var cA, cB, cC, cD, cE, a1, n, cF, cG, ac, ad, a2, a3, a4, a5, A int32
	var y, a6, a7, a8, a9, ba, bb, bc, bd, cH, cI, be, cJ, bf, cK, h int32
	var cL, cM, cN, cO, bg, bh, cP, cQ, bi, cR, bj, cS, cT, p, bk, cU int32
	var ae, cV, B, bl, bm, cW, cX, cY, bn, s, bo, bp, bq, br, bs, af int32
	var bt, cZ, c0, C, bu, bv, bw, bx, ag, by, c1, c2, D, bz, bA, bB int32
	var bC, bD, f, bE, c3, c4, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var bP, J, K, L, N, O, bQ, bR, t, u, v, w, bS, bT, l, i int32
	var j, bU, ah, ai, aj, P, c5, ak, Q, R, al, bV, o, q, bW, bX int32
	var S, bY, bZ, T, b0, b1, E int32
	var c6 int64
	_, _, _ = cb, ch, ck
	b2 = m.G0
	b = b2 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	am = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b3
	c6 = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c6
	if l3 == 0 {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto h
	}
	if U == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 89691
	ch = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto R
	}
	aB = x + 5792
S:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	if l2 < 1 {
		goto T
	}
	aC = 2
U:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aC
	if l2 < 1 {
		goto V
	}
	aD = x + 24710
W:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD
	ci = m.G10
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, x+98279, b)
	a = m.M
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aE {
		goto i
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aF
	if aF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	aG = m.G1
	Fn393(m, aG+89672, 1137, aG+1936)
	a = m.M
	E = 0
e:
	m.G0 = b + 80
	return E
o:
	if k != 0 {
		goto X
	}
	aH = m.G1
	Fn393(m, aH+89672, 1142, aH+1936)
	a = m.M
	o = 0
	q = e
c:
	bW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bW {
		goto p
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bX
	if bX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		goto j
	}
	bY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bY {
		goto j
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bZ
	if bZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T == 0 {
		E = o
		goto e
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b0 {
		E = o
		goto e
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b1
	if b1 != 0 {
		E = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	E = o
	goto e
Y:
	cl = m.Env.PyObject_GetAttr(m, c, az)
	a = m.M
	k = cl
	goto o
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ay + 1
Z:
	ce = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[7])))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if aA == 0 {
		goto Y
	}
	cg = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, c, az)
	a = m.M
	k = cg
	goto o
l:
	switch l2 + -1 {
	case 0:
		Z = 0
		goto q
	case 1:
		goto aa
	default:
		goto Q
	}
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G == 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < as {
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = at
	if at != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto d
m:
	X = 0
	b4 = m.G1
	b5 = Fn529(m, l3, l1+l2<<2, b+56, X, b+72, l2, U, b4+89691, X)
	a = m.M
	if b5 < X {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ap != 0 {
		Y = ap
		goto ab
	}
	b6 = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < aq {
		goto ac
	}
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b7))) = aq + 1
ac:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	Y = ar
ab:
	if l2 != 0 {
		e = Y
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if b8 != 0 {
		e = Y
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 89691
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 98896
	b9 = m.G10
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, F+98279, b+32)
	a = m.M
	goto h
n:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ao {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ao + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	goto m
P:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < an {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = an + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = V
	goto n
q:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < av {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = av + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	if Z != 0 {
		e = Z
		goto f
	}
	cc = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < aw {
		goto ag
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = aw + 1
ag:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	e = ax
	goto f
aa:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < au {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = au + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	Z = H
	goto q
R:
	aB = x + 6863
	goto S
T:
	aC = 1
	goto U
V:
	aD = x + 98896
	goto W
X:
	cm = m.G31
	if k == cm {
		goto r
	}
	cn = m.G30
	if k == cn {
		goto r
	}
	co = m.G5
	if k != co {
		goto ai
	}
r:
	cp = m.G31
	aK = base.B2i32(k == cp)
aj:
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aL {
		goto s
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aM
	if aM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	if aK != 0 {
		goto ak
	}
	d = 0
al:
	cx = m.G5
	if e != cx {
		h = e
		goto t
	}
	aY = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[0])))
	ab = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[14])))
	cz = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cy, ab, cz)
	a = m.M
	if z == 0 {
		goto am
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aZ {
		n = z
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ + 1
	n = z
u:
	cF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cG = m.G43
	if cF == cG {
		goto an
	}
	A = n
	y = 0
	a6 = b + 60
	a7 = -2147483648
ao:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	a9 = Fn404(m, A, a6, a7)
	a = m.M
	if y == a8 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ba {
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bb
	if bb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	bc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bc {
		goto v
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bd
	if bd != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	cH = m.G5
	if a9 != 0 {
		goto ap
	}
	l = 1148
	i = cH
	j = d
a:
	bU = m.G1
	Fn393(m, bU+89672, l, bU+1936)
	a = m.M
	ah = 0
	if j == ah {
		o = ah
		q = i
		goto c
	}
	ai = ah
	aj = i
	P = j
w:
	c5 = *(*int32)(unsafe.Add(a, uint32(P)))
	ak = c5
	Q = ai
	R = aj
	al = P
aq:
	if 1073741823 < ak {
		o = Q
		q = R
		goto c
	}
	bV = ak + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bV
	if bV != 0 {
		o = Q
		q = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	o = Q
	q = R
	goto c
g:
	if w == 0 {
		l = t
		i = u
		j = v
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bS {
		l = t
		i = u
		j = v
		goto a
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bT
	if bT != 0 {
		l = t
		i = u
		j = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	l = t
	i = u
	j = v
	goto a
x:
	bQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bQ {
		t = K
		u = L
		v = N
		w = O
		goto g
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bR
	if bR != 0 {
		t = K
		u = L
		v = N
		w = O
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	t = K
	u = L
	v = N
	w = O
	goto g
y:
	J = bM
	K = bN
	L = bO
	N = bP
	O = 0
	goto x
ai:
	aI = 0
	aJ = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if aI <= aJ {
		aK = aJ
		goto aj
	}
	bM = k
	bN = 1142
	bO = e
	bP = aI
	goto y
z:
	bL = m.G1
	Fn393(m, bL+89672, bI, bL+1936)
	a = m.M
	ai = 0
	aj = bJ
	P = bK
	goto w
ak:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aN + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	cq = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[8])))
	if r != 0 {
		goto as
	}
	aT = c
at:
	t = 1143
	u = e
	v = 0
	w = aT
	goto g
au:
	ct = m.G31
	if g == ct {
		goto A
	}
	cu = m.G30
	if g == cu {
		goto A
	}
	cv = m.G5
	if g != cv {
		goto av
	}
A:
	cw = m.G31
	aV = base.B2i32(g == cw)
aw:
	if aV == 0 {
		d = g
		goto al
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if aW <= 1073741823 {
		goto ax
	}
	o = g
	q = e
	goto c
as:
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aO {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aO + 1
ay:
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[9])))
	g = m.Env.PyObject_VectorcallMethod(m, cs, b+56, int32(-2147483647), r)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto B
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aS
	if aS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	if g != 0 {
		goto au
	}
	aT = 0
	goto at
av:
	aU = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= aU {
		aV = aU
		goto aw
	}
	bI = 1144
	bJ = e
	bK = g
	goto z
ax:
	aX = aW + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	ak = aX
	Q = g
	R = e
	al = g
	goto aq
t:
	cL = m.G31
	if c == cL {
		goto D
	}
	cM = m.G30
	if c == cM {
		goto D
	}
	cN = m.G5
	if c != cN {
		goto az
	}
D:
	cO = m.G31
	bh = base.B2i32(c == cO)
aA:
	if bh == 0 {
		goto aB
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = cP
aC:
	if 1073741823 < ag {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ag + 1
aD:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = by
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	D = m.Env.PyObject_VectorcallMethod(m, c2, b+56, int32(-2147483647), by)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bz {
		goto E
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bA
	if bA != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	if D != 0 {
		goto aE
	}
	l = 1155
	i = h
	j = d
	goto a
am:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto F
	}
	cA = m.G11
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.G5
	cD = m.Env.PyErr_GivenExceptionMatches(m, a0, cB)
	a = m.M
	if cD != 0 {
		goto aF
	}
	l = 1148
	i = cC
	j = d
	goto a
F:
	cE = m.G5
	a1 = Fn415(m, ab)
	a = m.M
	if a1 != 0 {
		n = a1
		goto u
	}
	l = 1148
	i = cE
	j = d
	goto a
aF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
an:
	ac = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a2 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a2 + 1
aG:
	a3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a3 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a3 + 1
aH:
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a4 {
		goto G
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a5
	if a5 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	A = ac
	y = ad
	a6 = b + 56
	a7 = 1
	goto ao
ap:
	cI = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < be {
		goto H
	}
	cJ = m.G5
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = bf
	if bf != 0 {
		goto H
	}
	cK = m.G5
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
H:
	h = a9
	goto t
az:
	bg = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bg {
		bh = bg
		goto aA
	}
	l = 1150
	i = h
	j = d
	goto a
b:
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bE {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bE + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	bF = m.Env.PyObject_VectorcallMethod(m, c4, b+56, int32(-2147483646), int32(0))
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bG {
		goto I
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	if bH != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	if bF == 0 {
		goto aJ
	}
	ai = bF
	aj = h
	P = f
	goto w
J:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = bD
	goto b
aB:
	cQ = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[10])))
	cR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if bj == 0 {
		goto aK
	}
	cS = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, h, bi)
	a = m.M
	p = cS
aL:
	if p != 0 {
		goto aM
	}
	l = 1150
	i = h
	j = d
	goto a
aK:
	cT = m.Env.PyObject_GetAttr(m, h, bi)
	a = m.M
	p = cT
	goto aL
aM:
	bk = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[0])))
	ae = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[11])))
	cV = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cU, ae, cV)
	a = m.M
	if B == 0 {
		goto aN
	}
	bl = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bl {
		s = B
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bl + 1
	s = B
K:
	bo = Fn635(m, p, s)
	a = m.M
	if 0 <= bo {
		goto aO
	}
	J = p
	K = 1150
	L = h
	N = d
	O = s
	goto x
L:
	bM = p
	bN = 1150
	bO = h
	bP = d
	goto y
aN:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto aP
	}
	cW = m.G11
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_GivenExceptionMatches(m, bm, cX)
	a = m.M
	if cY == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aP:
	bn = Fn415(m, ae)
	a = m.M
	if bn == 0 {
		goto L
	}
	s = bn
	goto K
aO:
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bp {
		goto M
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bq
	if bq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	br = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < br {
		goto N
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bs
	if bs != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
N:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if bo == 0 {
		ag = af
		goto aC
	}
	if 1073741823 < af {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 1
aQ:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bt
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	C = m.Env.PyObject_VectorcallMethod(m, c0, b+56, int32(-2147483647), bt)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		goto O
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	if bv != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	if C == 0 {
		l = 1153
		i = h
		j = d
		goto a
	}
	if d == 0 {
		f = C
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bw {
		f = C
		goto b
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bx
	if bx == 0 {
		bD = C
		goto J
	}
	f = C
	goto b
aE:
	if d == 0 {
		f = D
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bB {
		f = D
		goto b
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bC
	if bC != 0 {
		f = D
		goto b
	}
	bD = D
	goto J
aJ:
	bI = 1157
	bJ = h
	bK = f
	goto z
}
func Fn746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bH, b, ag, bI, L, N, ah, O, ai, P, bJ, bK, aj, bL, ak, bM int32
	var al, Q, bN, F, bO, bP, bQ, G, am, an, H, ao, R, S, ap, bR int32
	var aq, bS, ar, g, f, as, bT, at, bU, au, bV, t, bW, av, aw, ax int32
	var bX, bY, bZ, I, ay, az, aA, b0, h, aB, b1, b2, b3, b4, aC, aD int32
	var aE, aF, aG, b5, b6, b7, b8, aH, aI, aJ, aK, aL, b9, aM, ca, T int32
	var cb, y, aN, aO, cc, cd, ce, cf, cg, aP, l, ch, ci, U, V, aQ int32
	var aR, aS, aT, z, u, aU, aV, aW, aX, aY, aZ, a0, a1, cj, ck, a2 int32
	var cl, a3, cm, i, cn, a4, co, a5, cp, cq, d, a6, W, cr, cs, c int32
	var a7, a8, X, A, ct, a9, cu, cv, cw, Y, cx, cy, cz, ba, cA, cB int32
	var cC, cD, bb, cE, B, Z, cF, bc, aa, bd, be, bf, bg, C, cG, bh int32
	var ab, ac, ad, cH, cI, ae, bi, cJ, af, cK, cL, cM, bj, cN, cO, cP int32
	var cQ, cR, cS, bk, cT, cU, cV, bl, cW, cX, cY, cZ, c0, c1, bm, c2 int32
	var c3, c4, c5, c6, c7, bn, c8, c9, bo, da, D, db, bp, bq, dc, dd int32
	var o, br, e, bs, bt, bu, bv, v, q, r, s, bw, bx, by, bz, j int32
	var k, bA, n, p, bB, bC, J, bD, bE, K, bF, bG, E int32
	var de int64
	var df, dg, w, x float64
	_, _, _ = bQ, bW, bZ
	bH = m.G0
	b = bH - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ag = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bI
	de = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = de
	if l3 == 0 {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto k
	}
	if L == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 47932
	bW = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto M
	}
	av = t + 5792
N:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	if l2 < 1 {
		goto O
	}
	aw = 2
P:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	if l2 < 1 {
		goto Q
	}
	ax = t + 24710
R:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, t+98279, b)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ay {
		goto l
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = az
	if az != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	aA = m.G1
	Fn393(m, aA+47913, 3200, aA+1936)
	a = m.M
	E = 0
h:
	m.G0 = b + 80
	return E
s:
	aB = 3202
	if h == 0 {
		j = g
		k = aB
		goto b
	}
	b1 = m.G31
	if h == b1 {
		goto t
	}
	b2 = m.G30
	if h == b2 {
		goto t
	}
	b3 = m.G5
	if h != b3 {
		goto S
	}
t:
	b4 = m.G31
	aE = base.B2i32(h == b4)
T:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto u
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if aE != 0 {
		goto U
	}
	b5 = m.G31
	if f == b5 {
		goto v
	}
	b6 = m.G30
	if f == b6 {
		goto v
	}
	b7 = m.G5
	if f != b7 {
		goto V
	}
v:
	b8 = m.G31
	aI = base.B2i32(f == b8)
W:
	if aI != 0 {
		goto X
	}
U:
	aJ = m.G30
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aK {
		n = aJ
		p = g
		goto e
	}
	aL = m.G30
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK + 1
	n = aL
	p = g
e:
	bB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bB {
		goto w
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bC
	if bC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto m
	}
	bD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bD {
		goto m
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bE
	if bE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		E = n
		goto h
	}
	bF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bF {
		E = n
		goto h
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bG
	if bG != 0 {
		E = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	E = n
	goto h
Y:
	b0 = m.Env.PyObject_GetAttr(m, f, at)
	a = m.M
	h = b0
	goto s
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = as + 1
Z:
	bT = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[7])))
	bU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if au == 0 {
		goto Y
	}
	bV = m.T0[au].(func(*base.Module, int32, int32) int32)(m, f, at)
	a = m.M
	h = bV
	goto s
p:
	switch l2 + -1 {
	case 0:
		R = 0
		goto x
	case 1:
		goto aa
	default:
		goto L
	}
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < am {
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = an
	if an != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto g
q:
	P = 0
	bJ = m.G1
	bK = Fn529(m, l3, l1+l2<<2, b+56, P, b+72, l2, L, bJ+47932, P)
	a = m.M
	if bK < P {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aj != 0 {
		Q = aj
		goto ab
	}
	bL = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ak {
		goto ac
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = ak + 1
ac:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	Q = al
ab:
	if l2 != 0 {
		g = Q
		goto i
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bN != 0 {
		g = Q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 47932
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 98896
	bO = m.G10
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, F+98279, b+32)
	a = m.M
	goto k
r:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	goto q
K:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	goto r
x:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ap {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ap + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	if R != 0 {
		g = R
		goto i
	}
	bR = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < aq {
		goto ag
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = aq + 1
ag:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	g = ar
	goto i
aa:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ao {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ao + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	R = H
	goto x
M:
	av = t + 6863
	goto N
O:
	aw = 1
	goto P
Q:
	ax = t + 98896
	goto R
b:
	bA = m.G1
	Fn393(m, bA+47913, k, bA+1936)
	a = m.M
	n = 0
	p = j
	goto e
j:
	bw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bw {
		goto y
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bx
	if bx != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	if r == 0 {
		j = q
		k = s
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < by {
		j = q
		k = s
		goto b
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bz
	if bz != 0 {
		j = q
		k = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = q
	k = s
	goto b
S:
	aC = 0
	aD = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if aC <= aD {
		aE = aD
		goto T
	}
	v = h
	q = g
	r = aC
	s = 3202
	goto j
X:
	b9 = m.G5
	if g != b9 {
		i = g
		goto z
	}
	aM = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[0])))
	T = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[14])))
	cb = *(*int32)(unsafe.Add(a, uint32(T)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, ca, T, cb)
	a = m.M
	if y == 0 {
		goto ai
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		l = y
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aN + 1
	l = y
A:
	ch = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ci = m.G43
	if ch == ci {
		goto aj
	}
	z = l
	u = 0
	aU = b + 60
	aV = -2147483648
ak:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	aX = Fn404(m, z, aU, aV)
	a = m.M
	if u == aW {
		goto n
	}
	aY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aY {
		goto n
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aZ
	if aZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		goto B
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	if a1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
B:
	cj = m.G5
	if aX != 0 {
		goto al
	}
	j = cj
	k = 3205
	goto b
V:
	aH = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aH < 0 {
		j = g
		k = aB
		goto b
	}
	aI = aH
	goto W
z:
	cn = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[16])))
	co = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(co)+72))
	if a5 == 0 {
		goto am
	}
	cp = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, i, a4)
	a = m.M
	d = cp
an:
	if d != 0 {
		goto ao
	}
	j = i
	k = 3206
	goto b
ai:
	aO = m.Env.PyErr_Occurred(m)
	a = m.M
	if aO == 0 {
		goto C
	}
	cc = m.G11
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.G5
	cf = m.Env.PyErr_GivenExceptionMatches(m, aO, cd)
	a = m.M
	if cf != 0 {
		goto ap
	}
	j = ce
	k = 3205
	goto b
C:
	cg = m.G5
	aP = Fn415(m, T)
	a = m.M
	if aP != 0 {
		l = aP
		goto A
	}
	j = cg
	k = 3205
	goto b
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
aj:
	U = *(*int32)(unsafe.Add(a, uint32(l)+8))
	V = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aQ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aQ + 1
aq:
	aR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aR {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aR + 1
ar:
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aS {
		goto D
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aT
	if aT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	z = U
	u = V
	aU = b + 56
	aV = 1
	goto ak
al:
	ck = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < a2 {
		goto E
	}
	cl = m.G5
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = a3
	if a3 != 0 {
		goto E
	}
	cm = m.G5
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
E:
	i = aX
	goto z
am:
	cq = m.Env.PyObject_GetAttr(m, i, a4)
	a = m.M
	d = cq
	goto an
ao:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a6 + 1
as:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	c = m.Env.PyObject_VectorcallMethod(m, cs, b+56, int32(-2147483647), W)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a7 {
		goto F
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a8
	if a8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	X = 3206
	if c == 0 {
		v = d
		q = i
		r = W
		s = X
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ct = m.G35
	if A != ct {
		goto at
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cu = m.G35
	if a9 != cu {
		goto au
	}
	df = *(*float64)(unsafe.Add(a, uint32(c)+8))
	dg = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cv = m.G31
	if base.F64_le(dg, df) == 0 {
		goto d
	}
	e = cv
a:
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bs {
		goto G
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bt
	if bt != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		n = e
		p = i
		goto e
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	if bv != 0 {
		n = e
		p = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = e
	p = i
	goto e
f:
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < br {
		e = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = br + 1
	e = o
	goto a
H:
	dd = m.G30
	o = dd
	goto f
I:
	dc = m.G31
	if bq < 1 {
		o = dc
		goto f
	}
	goto H
o:
	db = m.G31
	if D == 0 {
		o = db
		goto f
	}
	if B&2 != 0 {
		goto av
	}
	bp = D
aw:
	bq = bp
	goto I
d:
	da = m.G30
	e = da
	goto a
c:
	bo = m.Env.PyObject_RichCompare(m, d, c, int32(1))
	a = m.M
	if bo != 0 {
		e = bo
		goto a
	}
	v = d
	q = i
	r = c
	s = X
	goto j
at:
	cC = m.G36
	if A != cC {
		goto ax
	}
	cD = m.G31
	if d == c {
		e = cD
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cE = m.G36
	if bb != cE {
		goto ay
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if B != Z {
		goto az
	}
	C = int32(uint32(B) >> 3)
aA:
	cG = m.G31
	if C == 0 {
		o = cG
		goto f
	}
	if C == 1 {
		goto aB
	}
	bh = C<<2 + 8
	ab = d + bh
	ac = C
	ad = c + bh
aC:
	cH = *(*int32)(unsafe.Add(a, uint32(ab)))
	cI = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = cH - cI
	if uint32(ac) < 2 {
		D = ae
		goto o
	}
	bi = -4
	if ae == 0 {
		ab = ab + bi
		ac = ac + -1
		ad = ad + bi
		goto aC
	}
	D = ae
	goto o
au:
	cw = m.G36
	if a9 != cw {
		goto c
	}
	w = *(*float64)(unsafe.Add(a, uint32(d)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(Y) {
		goto aD
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cy = m.G31
	if base.F64_le(w, base.F64_convert_i32_s(cx*(1-Y&3))) == 0 {
		goto d
	}
	e = cy
	goto a
aD:
	if uint64(base.I64_reinterpret_f64(w)<<1) < 18437736874454810624 {
		goto aE
	}
	cz = m.G31
	if base.F64_le(w, float64(0)) == 0 {
		goto d
	}
	e = cz
	goto a
aE:
	ba = Y & 3
	if base.F64_ge(w, float64(0)) == 0 {
		goto aF
	}
	if 1 < uint32(ba) {
		goto d
	}
	cA = m.G31
	if base.F64_lt(w, float64(1.073741824e+09)) == 0 {
		goto c
	}
	e = cA
	goto a
aF:
	cB = m.G31
	if ba == 0 {
		e = cB
		goto a
	}
	if base.F64_gt(w, float64(-1.073741824e+09)) != 0 {
		goto d
	}
	goto c
aB:
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = c8 - c9
	goto o
ax:
	cP = m.G17
	if A != cP {
		goto aG
	}
	cQ = m.G31
	if d == c {
		e = cQ
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cS = m.G17
	if cR != cS {
		goto c
	}
	bk = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if bk != -1 {
		goto J
	}
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT == 0 {
		goto J
	}
	v = d
	q = i
	r = c
	s = X
	goto j
ay:
	cJ = m.G35
	if bb != cJ {
		goto c
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)+8))
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(af) {
		goto aH
	}
	cK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cL = m.G31
	if base.F64_ge(x, base.F64_convert_i32_s(cK*(1-af&3))) != 0 {
		e = cL
		goto a
	}
	goto d
az:
	cF = m.G31
	bc = 3
	aa = B & bc
	bd = Z & bc
	if uint32(bd) < uint32(aa) {
		o = cF
		goto f
	}
	if uint32(aa) < uint32(bd) {
		goto H
	}
	be = 3
	bf = int32(uint32(B) >> (uint(be) % 32))
	bg = (bf - int32(uint32(Z)>>(uint(be)%32))) * (1 - aa)
	if bg != 0 {
		bq = bg
		goto I
	}
	C = bf
	goto aA
aH:
	if uint64(base.I64_reinterpret_f64(x)<<1) < 18437736874454810624 {
		goto aI
	}
	cM = m.G31
	if base.F64_ge(x, float64(0)) == 0 {
		goto d
	}
	e = cM
	goto a
aI:
	bj = af & 3
	if base.F64_ge(x, float64(0)) == 0 {
		goto aJ
	}
	cN = m.G31
	if 1 < uint32(bj) {
		e = cN
		goto a
	}
	if base.F64_lt(x, float64(1.073741824e+09)) != 0 {
		goto d
	}
	goto c
aJ:
	if bj == 0 {
		goto d
	}
	cO = m.G31
	if base.F64_gt(x, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	e = cO
	goto a
J:
	c6 = m.G30
	c7 = m.G31
	if bk < 1 {
		goto aK
	}
	bn = c6
aL:
	e = bn
	goto a
aG:
	cU = m.G37
	if A != cU {
		goto aM
	}
	cV = m.G31
	if d == c {
		e = cV
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cW = m.G37
	if bl != cW {
		goto aN
	}
	cX = Fn747(m, d, c)
	a = m.M
	e = cX
	goto a
aM:
	c0 = m.G38
	if A != c0 {
		goto c
	}
	c1 = m.G31
	if d == c {
		e = c1
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c2 = m.G38
	if bm != c2 {
		goto aO
	}
	c3 = Fn749(m, d, c)
	a = m.M
	e = c3
	goto a
aN:
	cY = m.G38
	if bl != cY {
		goto c
	}
	cZ = Fn748(m, d, c)
	a = m.M
	e = cZ
	goto a
aO:
	c4 = m.G37
	if bm != c4 {
		goto c
	}
	c5 = Fn750(m, d, c)
	a = m.M
	e = c5
	goto a
aK:
	bn = c7
	goto aL
av:
	bp = 0 - D
	goto aw
}
func Fn1557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b8, b, av, b9, N, aw, aa, ax, ab, ay, ac, ca, cb, ad, az, ae int32
	var aA, O, cc, cd, ce, af, cf, cg, aB, ag, ah, aC, ch, aD, aE, ai int32
	var B, C, ci, cj, ck, cl, aF, aG, P, f, aj, aH, cm, aI, aJ, E int32
	var cn, co, aK, aL, aM, aN, aO, c, aP, cp, cq, aQ, F, cr, cs, ct int32
	var cu, s, aR, cv, ak, cw, G, aS, aT, cx, cy, cz, aU, i, cA, aV int32
	var cB, aW, cC, cD, d, aX, aY, cE, aZ, cF, a0, cG, cH, t, e, a1 int32
	var a2, cI, a3, cJ, a4, cK, cL, u, a5, a6, a7, g, al, am, an, a8 int32
	var a9, cM, ba, cN, bb, cO, cP, v, j, bc, bd, cQ, cR, ao, ap, be int32
	var bf, bg, bh, h, k, bi, bj, cS, w, bk, H, bl, bm, bn, bo, bp int32
	var bq, br, bs, bt, bu, bv, bw, Q, aq, bx, cT, by, D, bz, cU, cV int32
	var bA, bB, bC, bD, bE, bF, R, bG, bH, S, ar, as, at, bI, bJ, au int32
	var l, n, o, p, q, bK, bL, x, y, T, z, bM, bN, bO, bP, bQ int32
	var bR, bS, U, bT, bU, I, J, bV, r, A, bW, bX, V, bY, bZ, W int32
	var b0, b1, K, X, cW, cX, cY, Y, b2, b3, Z, b4, b5, b6, L int32
	var cZ, b7 int64
	_, _, _ = ce, cn, cY
	b8 = m.G0
	b = b8 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	av = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b9
	cZ = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cZ
	if l3 == 0 {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto d
	}
	if N == 0 {
		goto q
	}
	aw = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto r
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 44428
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 24710
	cc = m.G10
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, O+98279, b)
	a = m.M
e:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z == 0 {
		goto k
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b4 {
		goto k
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b5
	if b5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
k:
	b6 = m.G1
	Fn1375(m, b6+44401, 440, b6+2201)
	a = m.M
	L = 0
f:
	m.G0 = b + 80
	return L
d:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Y == 0 {
		goto e
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b2 {
		goto e
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b3
	if b3 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 44428
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 24710
	cW = m.G10
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, X+98279, b+32)
	a = m.M
	goto d
P:
	K = B + 2
	goto c
Q:
	K = B + 3
	goto c
g:
	aG = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[20])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[21])))
	if aH < 1 {
		goto s
	}
	cm = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if cm != 16 {
		goto s
	}
	aI = m.G1
	aJ = aH + -1
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[21]))) = aJ
	E = *(*int32)(unsafe.Add(a, uint32(aI+782420+aJ<<2)+2492))
	b7 = 0
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = b7
	*(*int64)(unsafe.Add(a, uint32(E))) = b7
	cn = m.Env.PyObject_Init(m, E, P)
	a = m.M
	m.Env.PyObject_GC_Track(m, E)
	a = m.M
	c = E
R:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aj
	aP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aP {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aP + 1
S:
	cp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cq = m.G60
	if cp != cq {
		goto T
	}
	aQ = m.Env.PyDict_New(m)
	a = m.M
	if aQ != 0 {
		goto U
	}
	I = 442
	J = c
h:
	bV = m.G1
	Fn1375(m, bV+44401, I, bV+2201)
	a = m.M
	r = 0
	A = J
i:
	bW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bW {
		goto t
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bX
	if bX != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
t:
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if V == 0 {
		goto l
	}
	bY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bY {
		goto l
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bZ
	if bZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
l:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W == 0 {
		L = r
		goto f
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b0 {
		L = r
		goto f
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b1
	if b1 != 0 {
		L = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	L = r
	goto f
u:
	aB = (2 - l2) & 3
	if aB == 0 {
		ai = l2
		goto V
	}
	ag = l2
	ah = b + 56 + l2<<2
	aC = aB
W:
	ch = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ch == 0 {
		K = ag
		goto c
	}
	aD = ag + 1
	aE = aC + -1
	if aE != 0 {
		ag = aD
		ah = ah + 4
		aC = aE
		goto W
	}
	ai = aD
V:
	if uint32(l2+1) < 3 {
		goto g
	}
	B = ai
	C = b + 56 + ai<<2
X:
	ci = *(*int32)(unsafe.Add(a, uint32(C)))
	if ci == 0 {
		K = B
		goto c
	}
	cj = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if cj != 0 {
		goto Y
	}
	K = B + 1
	goto c
M:
	af = 0
	cf = m.G1
	cg = Fn1500(m, l3, aw, b+64, af, b+56, l2, N, cf+44428, af)
	a = m.M
	if cg < af {
		goto d
	}
	goto u
q:
	if l2 != 2 {
		goto O
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < az {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = az + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aA {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aA + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	goto g
r:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ay {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ay + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = 0
	ca = m.G1
	cb = Fn1500(m, l3, aw, b+64, ac, b+56, l2, N, ca+44428, ac)
	a = m.M
	if cb < ac {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto u
N:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ax {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ax + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	goto r
Y:
	ck = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if ck == 0 {
		goto P
	}
	cl = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if cl == 0 {
		goto Q
	}
	aF = B + 4
	if aF != 2 {
		B = aF
		C = C + 16
		goto X
	}
	goto g
s:
	co = *(*int32)(unsafe.Add(a, uint32(P)+152))
	aK = m.T0[co].(func(*base.Module, int32, int32) int32)(m, P, 0)
	a = m.M
	if aK != 0 {
		c = aK
		goto R
	}
	aL = 440
	aM = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < aN {
		I = aL
		J = aM
		goto h
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = aN + 1
	I = aL
	J = aO
	goto h
v:
	bT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bT {
		r = U
		A = c
		goto i
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bU
	if bU != 0 {
		r = U
		A = c
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	r = U
	A = c
	goto i
w:
	U = 0
	goto v
j:
	if x == 0 {
		goto m
	}
	bM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bM {
		goto m
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bN
	if bN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	if y == 0 {
		goto n
	}
	bO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bO {
		goto n
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bP
	if bP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	if z == 0 {
		goto o
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bQ {
		goto o
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bR
	if bR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	bS = m.G1
	Fn1375(m, bS+44401, T, bS+2201)
	a = m.M
	goto w
a:
	bK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bK {
		x = n
		y = o
		T = p
		z = q
		goto j
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bL
	if bL != 0 {
		x = n
		y = o
		T = p
		z = q
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	x = n
	y = o
	T = p
	z = q
	goto j
x:
	bI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bI {
		goto y
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bJ
	if bJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
y:
	au = 0
	if d == au {
		x = ar
		y = as
		T = at
		z = au
		goto j
	}
	l = d
	n = ar
	o = as
	p = at
	q = au
	goto a
ad:
	R = 452
	if h == 0 {
		l = k
		n = e
		o = g
		p = R
		q = j
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bG {
		l = k
		n = e
		o = g
		p = R
		q = j
		goto a
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bH
	if bH != 0 {
		l = k
		n = e
		o = g
		p = R
		q = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = k
	n = e
	o = g
	p = R
	q = j
	goto a
b:
	bF = m.G1
	Fn1375(m, bF+44401, 452, bF+2201)
	a = m.M
	goto w
ae:
	bD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bD {
		goto b
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bE
	if bE != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto b
T:
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bz + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	bA = m.Env.PyObject_VectorcallMethod(m, cV, b+64, int32(-2147483646), int32(0))
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bB {
		goto z
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bC
	if bC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
z:
	if bA != 0 {
		r = bA
		A = c
		goto i
	}
	I = 458
	J = c
	goto h
U:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aQ
	F = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[23])))
	cs = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[24])))
	ct = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[25])))
	cu = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[26])))
	s = Fn1368(m, F+633796, 0, cr, c, cs, ct, cu)
	a = m.M
	if s == 0 {
		I = 444
		J = c
		goto h
	}
	aR = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[25])))
	ak = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[27])))
	cw = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, cv, ak, cw)
	a = m.M
	if G == 0 {
		goto ag
	}
	aS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aS {
		i = G
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aS + 1
	i = G
A:
	cA = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[28])))
	cB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if aW == 0 {
		goto ah
	}
	cC = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, i, aV)
	a = m.M
	d = cC
ai:
	if d != 0 {
		goto aj
	}
	al = i
	am = 0
	an = 452
B:
	S = al
	ar = am
	as = 0
	at = an
	goto x
ag:
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto ak
	}
	cx = m.G11
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_GivenExceptionMatches(m, aT, cy)
	a = m.M
	if cz == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	aU = Fn1378(m, ak)
	a = m.M
	if aU == 0 {
		goto b
	}
	i = aU
	goto A
ah:
	cD = m.Env.PyObject_GetAttr(m, i, aV)
	a = m.M
	d = cD
	goto ai
al:
	a8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a8 {
		goto C
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a9
	if a9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	cM = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[29])))
	cN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if bb == 0 {
		goto am
	}
	cO = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, f, ba)
	a = m.M
	v = cO
an:
	if v != 0 {
		goto ao
	}
	l = d
	n = e
	o = g
	p = 455
	q = 0
	goto a
aj:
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
	cE = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[30])))
	cF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if a0 == 0 {
		goto ap
	}
	cG = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, f, aZ)
	a = m.M
	t = cG
aq:
	if t != 0 {
		goto ar
	}
	a5 = 0
	a6 = 453
as:
	a7 = 0
	l = d
	n = a5
	o = a7
	p = a6
	q = a7
	goto a
ap:
	cH = m.Env.PyObject_GetAttr(m, f, aZ)
	a = m.M
	t = cH
	goto aq
at:
	g = Fn1558(m, s, u)
	a = m.M
	if g != 0 {
		goto al
	}
	al = u
	am = e
	an = 454
	goto B
ar:
	e = Fn1558(m, s, t)
	a = m.M
	if e == 0 {
		al = t
		am = 0
		an = 453
		goto B
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a1 {
		goto E
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a2
	if a2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
E:
	cI = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[31])))
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if a4 == 0 {
		goto au
	}
	cK = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, f, a3)
	a = m.M
	u = cK
av:
	if u != 0 {
		goto at
	}
	a5 = e
	a6 = 454
	goto as
au:
	cL = m.Env.PyObject_GetAttr(m, f, a3)
	a = m.M
	u = cL
	goto av
am:
	cP = m.Env.PyObject_GetAttr(m, f, ba)
	a = m.M
	v = cP
	goto an
ao:
	j = Fn1558(m, s, v)
	a = m.M
	if j == 0 {
		S = v
		ar = e
		as = g
		at = 455
		goto x
	}
	bc = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bc {
		goto F
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bd
	if bd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cR = m.G43
	if cQ == cR {
		goto aw
	}
	h = 0
	k = d
	bi = b + 64 | 4
	bj = -2147483648
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	cS = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[32])))
	if w == 0 {
		goto ad
	}
	bk = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bk {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bk + 1
ay:
	H = m.Env.PyObject_Vectorcall(m, k, bi, bj, w)
	a = m.M
	if h == 0 {
		goto p
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		goto p
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bn {
		goto G
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bo
	if bo != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bp {
		goto H
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bq
	if bq != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	br = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < br {
		goto I
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bs
	if bs != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	bt = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bt {
		goto J
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bu
	if bu != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
J:
	bv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bv {
		goto K
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bw
	if bw != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	if H == 0 {
		goto b
	}
	Q = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if Q == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = H
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bx {
		by = aq
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bx + 1
	cT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	by = cT
az:
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = by
	U = Q
	goto v
aw:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+12))
	be = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < be {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = be + 1
aA:
	bf = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bf {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bf + 1
aB:
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bg {
		goto L
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bh
	if bh != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	h = ap
	k = ao
	bi = b + 64
	bj = 1
	goto ax
}
func Fn1844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, ck, b, cl, am, an, aK, ao, cm, cn, q, R, co, cp, cq, S int32
	var aL, ap, aM, H, cr, aq, r, cs, aN, ar, T, ct, cu, cv, aO, aP int32
	var aQ, as, aR, cw, s, d, e, aS, aT, cx, at, cy, I, aU, aV, cz int32
	var cA, cB, au, h, cC, cD, y, z, aW, aX, av, aw, aY, aZ, i, t int32
	var U, V, ax, A, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, W int32
	var bb, bc, f, X, bd, be, ay, bf, cE, B, u, j, cF, bg, cG, cH int32
	var cI, cJ, cK, az, bh, bi, aA, cL, bj, aB, bk, cM, cN, Y, cO, aC int32
	var cP, v, cQ, cR, C, bl, cS, cT, cU, bm, bn, bo, bp, bq, cV, aD int32
	var cW, J, br, bs, cX, cY, cZ, bt, g, c0, c1, K, L, bu, bv, aE int32
	var aF, bw, bx, k, w, Z, aa, aG, N, by, bz, bA, bB, ab, bC, bD int32
	var bE, ac, bF, bG, bH, ad, bI, bJ, bK, ae, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, c, bT, c2, c3, bU, aH, bV, bW, l, n, D, E, F, bX int32
	var af, bY, bZ, b0, b1, O, b2, b3, o, G, p, P, ag, b4, b5, ah int32
	var b6, b7, ai, b8, b9, ca, cb, cc, cd, ce, aI, aj, ak, cf, cg, x int32
	var al, ch, ci, cj, Q int32
	var c4 int64
	_, _ = cq, cv
	aJ = 0
	ck = m.G0
	b = ck - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJ
	cl = m.G1
	c4 = *(*int64)(unsafe.Add(a, uint32(cl)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c4
	if l3 == aJ {
		goto F
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto b
	}
	if am == 0 {
		goto F
	}
	switch l2 {
	case 0:
		goto G
	case 1:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 59836
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 98896
	ct = m.G10
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, T+98279, b)
	a = m.M
b:
	cj = m.G1
	Fn1639(m, cj+59832, 653, cj+787)
	a = m.M
	Q = 0
f:
	m.G0 = b + 80
	return Q
H:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[34])))
	at = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[35])))
	cy = *(*int32)(unsafe.Add(a, uint32(at)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, cx, at, cy)
	a = m.M
	if I == aS {
		goto R
	}
	aU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aU {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aU + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	h = I
T:
	cC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cD = m.G43
	if cC == cD {
		goto U
	}
	i = 0
	t = h
	U = aM
	V = -2147483648
i:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	A = Fn1637(m, t, U, V, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	if i == ax {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a0 {
		goto j
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a1
	if a1 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a2 {
		goto I
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a3
	if a3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	if A == 0 {
		goto V
	}
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a4
	if d == a4 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a5 {
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a6
	if a6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if s == 0 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a7 {
		goto l
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a8
	if a8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	if e == 0 {
		c = A
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a9 {
		c = A
		goto c
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	if ba == 0 {
		bS = A
		goto J
	}
	c = A
c:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bT {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bT + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	bU = 0
	aH = m.Env.PyObject_VectorcallMethod(m, c3, b+56, int32(-2147483646), bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bV {
		goto K
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bW
	if bW != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if aH != 0 {
		goto X
	}
	o = bU
	G = c
	p = 0
	P = 660
g:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag == 0 {
		goto m
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b4 {
		goto m
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = b5
	if b5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
m:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ah == 0 {
		goto n
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b6 {
		goto n
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = b7
	if b7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
n:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ai == 0 {
		goto o
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b8 {
		goto o
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = b9
	if b9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
o:
	if o == 0 {
		goto p
	}
	ca = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ca {
		goto p
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cb
	if cb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	if p == 0 {
		goto q
	}
	cc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cc {
		goto q
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cd
	if cd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	ce = m.G1
	Fn1639(m, ce+59832, P, ce+787)
	a = m.M
	aI = 0
	if G == aI {
		x = aI
		goto r
	}
	aj = aI
	ak = G
Y:
	cf = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cf {
		x = aj
		goto r
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cg
	if cg != 0 {
		x = aj
		goto r
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	x = aj
r:
	al = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if al == 0 {
		Q = x
		goto f
	}
	ch = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ch {
		Q = x
		goto f
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ci
	if ci != 0 {
		Q = x
		goto f
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	Q = x
	goto f
Z:
	aQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aQ {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aQ + 1
aa:
	as = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aR {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aR + 1
ab:
	cw = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	s = r
	d = as
	e = cw
	goto H
ac:
	if q == 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aO {
		goto b
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aP
	if aP != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	aM = b + 60
	H = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(H)+92))
	aq = cr
ad:
	r = *(*int32)(unsafe.Add(a, uint32(aq)))
	if r == 0 {
		goto ae
	}
	cs = m.G5
	if r != cs {
		goto Z
	}
ae:
	aN = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if aN != 0 {
		aq = aN
		goto ad
	}
	ar = 0
	s = ar
	d = ar
	e = ar
	goto H
F:
	if l2 != 1 {
		goto Q
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aL {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aL + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	ap = S
	goto s
G:
	ao = 0
	cm = m.G1
	cn = Fn1757(m, l3, l1+l2<<2, b+56, ao, b+52, l2, am, cm+59836, ao)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cn < ao {
		goto ac
	}
	if l2 != 0 {
		ap = q
		goto s
	}
	if q != 0 {
		ap = q
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 59836
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 98896
	co = m.G10
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, R+98279, b+32)
	a = m.M
	goto b
P:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aK {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aK + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	goto G
t:
	bX = *(*int32)(unsafe.Add(a, uint32(H)+92))
	af = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = s
	if af == 0 {
		goto u
	}
	bY = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bY {
		goto u
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bZ
	if bZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
u:
	if d == 0 {
		goto v
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b0 {
		goto v
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b1
	if b1 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	O = 0
	if e == O {
		o = D
		G = O
		p = E
		P = F
		goto g
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b2 {
		o = D
		G = O
		p = E
		P = F
		goto g
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b3
	if b3 != 0 {
		o = D
		G = O
		p = E
		P = F
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = D
	G = O
	p = E
	P = F
	goto g
a:
	D = 0
	E = l
	F = n
	goto t
w:
	l = 0
	n = 659
	goto a
J:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = bS
	goto c
d:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if X == f {
		goto x
	}
	bd = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bd {
		goto x
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = be
	if be != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
x:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	bf = *(*int32)(unsafe.Add(a, uint32(H)+88))
	cE = m.G15
	B = 656
	if bf == ay {
		l = f
		n = B
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	j = *(*int32)(unsafe.Add(a, uint32(cE)))
	if u == j {
		goto e
	}
	cF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cF)+84))
	if bg&67108864 == 0 {
		goto ah
	}
	cG = Fn1799(m, u, j)
	a = m.M
	if cG != 0 {
		goto e
	}
	l = f
	n = B
	goto a
R:
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto ai
	}
	cz = m.G11
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_GivenExceptionMatches(m, aV, cA)
	a = m.M
	if cB == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	au = Fn1646(m, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	if au == 0 {
		goto d
	}
	h = au
	goto T
U:
	y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aW + 1
aj:
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aX {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aX + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	av = 1
	aw = b + 56
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aY {
		i = y
		t = z
		U = aw
		V = av
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ != 0 {
		i = y
		t = z
		U = aw
		V = av
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = y
	t = z
	U = aw
	V = av
	goto i
V:
	W = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W == 0 {
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bb {
		goto d
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bc
	if bc != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto d
e:
	Y = m.G1
	Fn1639(m, Y+59832, 656, Y+787)
	a = m.M
	Fn1792(m, H, b+76, b+68, b+72)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cO
	aC = 658
	cP = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[38])))
	v = Fn1628(m, cP, b+56, 1)
	a = m.M
	if v == 0 {
		l = f
		n = aC
		goto a
	}
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[37])))
	C = Fn1783(m, v, cR)
	a = m.M
	if C == 0 {
		D = v
		E = f
		F = aC
		goto t
	}
	bl = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[34])))
	cT = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[35])))
	cU = m.Env.PyDict_SetItem(m, cS, cT, C)
	a = m.M
	if 0 <= cU {
		goto al
	}
	D = v
	E = C
	F = aC
	goto t
ah:
	cH = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+84))
	if -1 < cI {
		goto h
	}
	if -1 < bg {
		goto h
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(u)+84))
	if cJ&1073741824 == 0 {
		goto h
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if cK&64 == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(u)+172))
	if az == 0 {
		goto am
	}
	bh = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if bh < 1 {
		l = f
		n = B
		goto a
	}
	bi = bh
	aA = az + 16
an:
	cL = *(*int32)(unsafe.Add(a, uint32(aA)))
	if cL == j {
		goto e
	}
	bj = bi + -1
	if bj == 0 {
		l = f
		n = B
		goto a
	}
	bi = bj
	aA = aA + 4
	goto an
h:
	cN = m.Env.PyErr_GivenExceptionMatches(m, u, j)
	a = m.M
	if cN == 0 {
		l = f
		n = B
		goto a
	}
	goto e
am:
	aB = u
ao:
	if aB == 0 {
		goto ap
	}
	bk = *(*int32)(unsafe.Add(a, uint32(aB)+128))
	if bk == j {
		goto e
	}
	aB = bk
	goto ao
ap:
	cM = m.G14
	if j == cM {
		goto e
	}
	l = f
	n = B
	goto a
al:
	bm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bm {
		goto L
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bn
	if bn != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
L:
	bo = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bo {
		goto M
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bp
	if bp != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
M:
	bq = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[34])))
	aD = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[35])))
	cW = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, cV, aD, cW)
	a = m.M
	if J == 0 {
		goto aq
	}
	br = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < br {
		g = J
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = br + 1
	g = J
N:
	c0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c1 = m.G43
	if c0 == c1 {
		goto ar
	}
	k = 0
	w = g
	Z = -2147483648
	aa = aM
y:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	N = Fn1637(m, w, aa, Z, aG)
	a = m.M
	if k == aG {
		goto z
	}
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < by {
		goto z
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bz
	if bz != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	bA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bA {
		goto O
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bB
	if bB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
O:
	if N == 0 {
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == 0 {
		goto A
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bC {
		goto A
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bD
	if bD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
A:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bE
	ac = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ac == bE {
		goto B
	}
	bF = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bF {
		goto B
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bG
	if bG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
B:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bH
	ad = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ad == bH {
		goto C
	}
	bI = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bI {
		goto C
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bJ
	if bJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
C:
	bK = *(*int32)(unsafe.Add(a, uint32(H)+92))
	ae = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = s
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bL
	if ae == bL {
		goto D
	}
	bM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bM {
		goto D
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bN
	if bN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
D:
	if d == 0 {
		goto E
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bO {
		goto E
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bP
	if bP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	if e == 0 {
		c = N
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		c = N
		goto c
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR != 0 {
		c = N
		goto c
	}
	bS = N
	goto J
aq:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto as
	}
	cX = m.G11
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_GivenExceptionMatches(m, bs, cY)
	a = m.M
	if cZ == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	bt = Fn1646(m, aD)
	a = m.M
	if bt == 0 {
		goto w
	}
	g = bt
	goto N
ar:
	K = *(*int32)(unsafe.Add(a, uint32(g)+8))
	L = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bu {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bu + 1
at:
	bv = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bv {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bv + 1
au:
	aE = 1
	aF = b + 56
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bw {
		k = L
		w = K
		Z = aE
		aa = aF
		goto y
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bx
	if bx != 0 {
		k = L
		w = K
		Z = aE
		aa = aF
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = L
	w = K
	Z = aE
	aa = aF
	goto y
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aj = aH
	ak = c
	goto Y
}
func Fn2460(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, b1, b, c, b2, b3, Q, aj, b4, b5, b6, ak, R, al, b7, h int32
	var b8, b9, z, A, am, an, ao, ap, aq, s, o, ar, S, T, as, at int32
	var au, av, aw, j, ax, U, ca, cb, B, ay, az, k, aA, cc, aB, cd int32
	var ce, aC, V, aD, aE, cf, W, l, cg, aF, X, aG, Y, aH, ch, C int32
	var D, E, ci, aI, cj, F, aJ, aK, Z, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, G, aX, aY, ck, cl, H, aZ, a0, cm, cn, co int32
	var cp, aa, a1, t, u, v, a2, a3, a4, a5, a6, a7, cq, a8, ab, cr int32
	var a9, cs, ct, f, ba, cu, cv, cw, cx, bb, bc, bd, be, bf, bg, bh int32
	var bi, cy, ac, cz, w, bj, bk, cA, cB, cC, bl, ad, n, cD, bm, cE int32
	var bn, cF, cG, g, bo, bp, bq, p, br, bs, cH, cI, ae, bt, bu, cJ int32
	var cK, I, af, bv, bw, bx, by, bz, x, bA, bB, cL, cM, cN, cO, bC int32
	var cP, J, bD, bE, ag, bF, bG, bH, bI, K, bJ, bK, y, ah, bL, cQ int32
	var bM, ai, bN, cR, bO, L, bP, bQ, d, e, N, bR, bS, i, q, O int32
	var bT, bU, P, bV, bW, bX, bY, cS, bZ, cT, b0 int32
	var cU int64
	r = 0
	b1 = m.G0
	b = b1 - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch b2 {
	case 0:
		goto E
	case 1:
		goto F
	default:
		b0 = r
	}
G:
	m.G0 = b + 48
	return b0
n:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	b0 = cT
	goto G
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1986(m, l0)
	a = m.M
	goto n
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if O == 0 {
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bT {
		goto e
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bU
	if bU != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
e:
	P = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if P == 0 {
		goto f
	}
	bV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bV {
		goto f
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bW
	if bW != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
f:
	if i == 0 {
		goto g
	}
	bX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bX {
		goto g
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bY
	if bY != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cS == 0 {
		goto b
	}
	bZ = m.G1
	Fn2290(m)
	a = m.M
	Fn1958(m, bZ+63885, q, bZ+1003)
	a = m.M
	goto b
a:
	N = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if N == 0 {
		i = d
		q = e
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bR {
		i = d
		q = e
		goto c
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bS
	if bS != 0 {
		i = d
		q = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	i = d
	q = e
	goto c
o:
	if t == 0 {
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a2 {
		goto h
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a3
	if a3 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	if u == 0 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a4 {
		goto i
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a5
	if a5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	if v == 0 {
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a6 {
		goto j
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a7
	if a7 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	cq = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[39])))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cr = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if a9 == 0 {
		goto H
	}
	cs = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, ab, a8)
	a = m.M
	f = cs
I:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	ba = 1725
	if f != 0 {
		goto J
	}
	d = 0
	e = ba
	goto a
p:
	aV = 0
	Fn1910(m, aV)
	a = m.M
	Fn1910(m, aT)
	a = m.M
	Fn1910(m, aV)
	a = m.M
	aW = m.G1
	Fn1958(m, aW+63851, 1720, aW+1003)
	a = m.M
	Fn1959(m, l1, b+40, b+32, b+36)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aX {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aX + 1
K:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[40])))
	H = m.Env.PyObject_VectorcallMethod(m, cl, b, int32(-2147483647), aY)
	a = m.M
	Fn1910(m, G)
	a = m.M
	if H != 0 {
		goto L
	}
	a1 = 1722
M:
	Fn1960(m, l1, aR, aS, aU)
	a = m.M
	d = 0
	e = a1
	goto a
F:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aQ
	if l2 != 0 {
		t = aO
		u = aN
		v = aP
		goto o
	}
	aR = aO
	aS = aN
	aT = aQ
	aU = aP
	goto p
E:
	b3 = m.G5
	if l2 == b3 {
		goto N
	}
	Q = 0
	aj = 1714
	if l2 == Q {
		d = Q
		e = aj
		goto a
	}
	b4 = m.G1
	b5 = m.G10
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	m.Env.PyErr_SetString(m, b6, b4+64609)
	a = m.M
	d = Q
	e = aj
	goto a
N:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	al = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < al {
		h = R
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = al + 1
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h = b7
O:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b9 = m.G43
	if b8 == b9 {
		goto P
	}
	aq = b + 4
	s = h
	o = ak
	ar = -2147483648
Q:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	T = Fn1968(m, s, aq, ar, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T
	if o == S {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = at
	if at != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto q
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw
	if T != 0 {
		goto R
	}
	d = aw
	e = 1715
	goto a
P:
	z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	A = *(*int32)(unsafe.Add(a, uint32(h)+8))
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < am {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = am + 1
S:
	an = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < an {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = an + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	aq = b
	s = A
	o = z
	ar = 1
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ax {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ax + 1
U:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	ca = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	B = m.Env.PyObject_VectorcallMethod(m, cb, b, int32(-2147483647), U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		goto s
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	if B == 0 {
		d = U
		e = 1716
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = B
	k = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		aB = B
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aA + 1
	cc = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aB = cc
V:
	cU = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = cU
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	aC = 0
	V = m.Env.PyObject_VectorcallMethod(m, ce, b, int32(-2147483644), aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = V
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto t
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aE
	if aE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	if V == 0 {
		d = aC
		e = 1717
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	W = cf
W:
	l = *(*int32)(unsafe.Add(a, uint32(W)))
	if l == 0 {
		goto X
	}
	cg = m.G5
	if l != cg {
		goto Y
	}
X:
	aF = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if aF != 0 {
		W = aF
		goto W
	}
	X = 0
	C = X
	D = X
	E = X
Z:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aI = Fn2298(m, l0, ci, b+44)
	a = m.M
	if aI == 1 {
		goto aa
	}
	if aI == 0 {
		goto ab
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aR = C
	aS = D
	aT = cj
	aU = E
	goto p
Y:
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aG {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aG + 1
ac:
	Y = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aH {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aH + 1
ad:
	ch = m.Env.PyException_GetTraceback(m, l)
	a = m.M
	C = Y
	D = l
	E = ch
	goto Z
ab:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	t = C
	u = D
	v = E
	goto o
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = C
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if F == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aJ {
		goto l
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aK
	if aK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto n
L:
	aZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aZ {
		goto v
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a0
	if a0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
v:
	cm = m.Env.PyThreadState_Get(m)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	co = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn2003(m, cm, cn, co, cp)
	a = m.M
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa
	a1 = 1723
	goto M
H:
	ct = m.Env.PyObject_GetAttr(m, ab, a8)
	a = m.M
	f = ct
	goto I
J:
	cu = m.G31
	if f == cu {
		goto w
	}
	cv = m.G30
	if f == cv {
		goto w
	}
	cw = m.G5
	if f != cw {
		goto ae
	}
w:
	cx = m.G31
	bd = base.B2i32(f == cx)
af:
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < be {
		goto x
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bf
	if bf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bg
	if bd == bg {
		goto d
	}
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bh
	bi = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[43])))
	ac = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[44])))
	cz = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cy, ac, cz)
	a = m.M
	if w == bh {
		goto ag
	}
	bj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bj {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bj + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	n = w
ai:
	cD = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[45])))
	cE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if bn == 0 {
		goto aj
	}
	cF = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, n, bm)
	a = m.M
	g = cF
ak:
	bo = 1726
	if g != 0 {
		goto al
	}
	d = 0
	e = bo
	goto a
ae:
	bb = 0
	bc = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if bc < bb {
		d = bb
		e = ba
		goto a
	}
	bd = bc
	goto af
d:
	y = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	if y != 0 {
		goto am
	}
	d = 0
	e = 1728
	goto a
ag:
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk == 0 {
		goto y
	}
	cA = m.G11
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_GivenExceptionMatches(m, bk, cB)
	a = m.M
	if cC != 0 {
		goto an
	}
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bl
	i = bl
	q = 1726
	goto c
y:
	ad = Fn1978(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ad
	if ad != 0 {
		n = ad
		goto ai
	}
	i = 0
	q = 1726
	goto c
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
aj:
	cG = m.Env.PyObject_GetAttr(m, n, bm)
	a = m.M
	g = cG
	goto ak
al:
	bp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bp {
		goto z
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bq
	if bq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	br = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < br {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = br + 1
ao:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bs
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	ae = m.Env.PyObject_VectorcallMethod(m, cI, b, int32(-2147483647), bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ae
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bt {
		goto A
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bu
	if bu != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	if ae == 0 {
		d = g
		e = 1727
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cK = m.G43
	if cJ == cK {
		goto ap
	}
	bz = 0
	x = g
	bA = b | 4
	bB = -2147483644
aq:
	cL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cL
	*(*int32)(unsafe.Add(a, uint32(b))) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cO
	bC = 0
	cP = Fn1968(m, x, bA, bB, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cP
	J = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if J == bC {
		goto m
	}
	bD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bD {
		goto m
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bE
	if bE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bF {
		goto B
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bG
	if bG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bH {
		goto C
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bI
	if bI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
C:
	K = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if K != 0 {
		goto ar
	}
	d = 0
	e = bo
	goto a
ap:
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bv {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bv + 1
as:
	bw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bw {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bw + 1
at:
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bx {
		goto D
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = by
	if by != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	bz = I
	x = af
	bA = b
	bB = 5
	goto aq
ar:
	bJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bJ {
		goto d
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bK
	if bK != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto d
am:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bL {
		bM = ah
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bL + 1
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bM = cQ
au:
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = bM
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bN {
		bO = ai
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bN + 1
	cR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bO = cR
av:
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = bO
	L = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y
	if L == 0 {
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bP {
		goto b
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bQ
	if bQ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto b
}
func Fn2462(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, b1, b, c, b2, b3, Q, aj, b4, b5, b6, ak, R, al, b7, h int32
	var b8, b9, z, A, am, an, ao, ap, aq, s, o, ar, S, T, as, at int32
	var au, av, aw, j, ax, U, ca, cb, B, ay, az, k, aA, cc, aB, cd int32
	var ce, aC, V, aD, aE, cf, W, l, cg, aF, X, aG, Y, aH, ch, C int32
	var D, E, ci, aI, cj, F, aJ, aK, Z, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, G, aX, aY, ck, cl, H, aZ, a0, cm, cn, co int32
	var cp, aa, a1, t, u, v, a2, a3, a4, a5, a6, a7, cq, a8, ab, cr int32
	var a9, cs, ct, f, ba, cu, cv, cw, cx, bb, bc, bd, be, bf, bg, bh int32
	var bi, cy, ac, cz, w, bj, bk, cA, cB, cC, bl, ad, n, cD, bm, cE int32
	var bn, cF, cG, g, bo, bp, bq, p, br, bs, cH, cI, ae, bt, bu, cJ int32
	var cK, I, af, bv, bw, bx, by, bz, x, bA, bB, cL, cM, cN, cO, bC int32
	var cP, J, bD, bE, ag, bF, bG, bH, bI, K, bJ, bK, y, ah, bL, cQ int32
	var bM, ai, bN, cR, bO, L, bP, bQ, d, e, N, bR, bS, i, q, O int32
	var bT, bU, P, bV, bW, bX, bY, cS, bZ, cT, b0 int32
	var cU int64
	r = 0
	b1 = m.G0
	b = b1 - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch b2 {
	case 0:
		goto E
	case 1:
		goto F
	default:
		b0 = r
	}
G:
	m.G0 = b + 48
	return b0
n:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	b0 = cT
	goto G
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1986(m, l0)
	a = m.M
	goto n
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if O == 0 {
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bT {
		goto e
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bU
	if bU != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
e:
	P = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if P == 0 {
		goto f
	}
	bV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bV {
		goto f
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bW
	if bW != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
f:
	if i == 0 {
		goto g
	}
	bX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bX {
		goto g
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bY
	if bY != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cS == 0 {
		goto b
	}
	bZ = m.G1
	Fn2290(m)
	a = m.M
	Fn1958(m, bZ+63772, q, bZ+1003)
	a = m.M
	goto b
a:
	N = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if N == 0 {
		i = d
		q = e
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bR {
		i = d
		q = e
		goto c
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bS
	if bS != 0 {
		i = d
		q = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	i = d
	q = e
	goto c
o:
	if t == 0 {
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a2 {
		goto h
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a3
	if a3 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	if u == 0 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a4 {
		goto i
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a5
	if a5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	if v == 0 {
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a6 {
		goto j
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a7
	if a7 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	cq = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[39])))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cr = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if a9 == 0 {
		goto H
	}
	cs = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, ab, a8)
	a = m.M
	f = cs
I:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	ba = 1741
	if f != 0 {
		goto J
	}
	d = 0
	e = ba
	goto a
p:
	aV = 0
	Fn1910(m, aV)
	a = m.M
	Fn1910(m, aT)
	a = m.M
	Fn1910(m, aV)
	a = m.M
	aW = m.G1
	Fn1958(m, aW+63738, 1736, aW+1003)
	a = m.M
	Fn1959(m, l1, b+40, b+32, b+36)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aX {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aX + 1
K:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[40])))
	H = m.Env.PyObject_VectorcallMethod(m, cl, b, int32(-2147483647), aY)
	a = m.M
	Fn1910(m, G)
	a = m.M
	if H != 0 {
		goto L
	}
	a1 = 1738
M:
	Fn1960(m, l1, aR, aS, aU)
	a = m.M
	d = 0
	e = a1
	goto a
F:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aQ
	if l2 != 0 {
		t = aO
		u = aN
		v = aP
		goto o
	}
	aR = aO
	aS = aN
	aT = aQ
	aU = aP
	goto p
E:
	b3 = m.G5
	if l2 == b3 {
		goto N
	}
	Q = 0
	aj = 1730
	if l2 == Q {
		d = Q
		e = aj
		goto a
	}
	b4 = m.G1
	b5 = m.G10
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	m.Env.PyErr_SetString(m, b6, b4+64609)
	a = m.M
	d = Q
	e = aj
	goto a
N:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	al = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < al {
		h = R
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = al + 1
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h = b7
O:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b9 = m.G43
	if b8 == b9 {
		goto P
	}
	aq = b + 4
	s = h
	o = ak
	ar = -2147483648
Q:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	T = Fn1968(m, s, aq, ar, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T
	if o == S {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = at
	if at != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto q
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw
	if T != 0 {
		goto R
	}
	d = aw
	e = 1731
	goto a
P:
	z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	A = *(*int32)(unsafe.Add(a, uint32(h)+8))
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < am {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = am + 1
S:
	an = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < an {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = an + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	aq = b
	s = A
	o = z
	ar = 1
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ax {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ax + 1
U:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	ca = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	B = m.Env.PyObject_VectorcallMethod(m, cb, b, int32(-2147483647), U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		goto s
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	if B == 0 {
		d = U
		e = 1732
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = B
	k = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		aB = B
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aA + 1
	cc = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aB = cc
V:
	cU = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = cU
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	aC = 0
	V = m.Env.PyObject_VectorcallMethod(m, ce, b, int32(-2147483644), aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = V
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto t
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aE
	if aE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	if V == 0 {
		d = aC
		e = 1733
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	W = cf
W:
	l = *(*int32)(unsafe.Add(a, uint32(W)))
	if l == 0 {
		goto X
	}
	cg = m.G5
	if l != cg {
		goto Y
	}
X:
	aF = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if aF != 0 {
		W = aF
		goto W
	}
	X = 0
	C = X
	D = X
	E = X
Z:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aI = Fn2298(m, l0, ci, b+44)
	a = m.M
	if aI == 1 {
		goto aa
	}
	if aI == 0 {
		goto ab
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aR = C
	aS = D
	aT = cj
	aU = E
	goto p
Y:
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aG {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aG + 1
ac:
	Y = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aH {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aH + 1
ad:
	ch = m.Env.PyException_GetTraceback(m, l)
	a = m.M
	C = Y
	D = l
	E = ch
	goto Z
ab:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	t = C
	u = D
	v = E
	goto o
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = C
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if F == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aJ {
		goto l
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aK
	if aK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto n
L:
	aZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aZ {
		goto v
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a0
	if a0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
v:
	cm = m.Env.PyThreadState_Get(m)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	co = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn2003(m, cm, cn, co, cp)
	a = m.M
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa
	a1 = 1739
	goto M
H:
	ct = m.Env.PyObject_GetAttr(m, ab, a8)
	a = m.M
	f = ct
	goto I
J:
	cu = m.G31
	if f == cu {
		goto w
	}
	cv = m.G30
	if f == cv {
		goto w
	}
	cw = m.G5
	if f != cw {
		goto ae
	}
w:
	cx = m.G31
	bd = base.B2i32(f == cx)
af:
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < be {
		goto x
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bf
	if bf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bg
	if bd == bg {
		goto d
	}
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bh
	bi = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[43])))
	ac = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[44])))
	cz = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cy, ac, cz)
	a = m.M
	if w == bh {
		goto ag
	}
	bj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bj {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bj + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	n = w
ai:
	cD = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[45])))
	cE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if bn == 0 {
		goto aj
	}
	cF = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, n, bm)
	a = m.M
	g = cF
ak:
	bo = 1742
	if g != 0 {
		goto al
	}
	d = 0
	e = bo
	goto a
ae:
	bb = 0
	bc = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if bc < bb {
		d = bb
		e = ba
		goto a
	}
	bd = bc
	goto af
d:
	y = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	if y != 0 {
		goto am
	}
	d = 0
	e = 1744
	goto a
ag:
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk == 0 {
		goto y
	}
	cA = m.G11
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_GivenExceptionMatches(m, bk, cB)
	a = m.M
	if cC != 0 {
		goto an
	}
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bl
	i = bl
	q = 1742
	goto c
y:
	ad = Fn1978(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ad
	if ad != 0 {
		n = ad
		goto ai
	}
	i = 0
	q = 1742
	goto c
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
aj:
	cG = m.Env.PyObject_GetAttr(m, n, bm)
	a = m.M
	g = cG
	goto ak
al:
	bp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bp {
		goto z
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bq
	if bq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	br = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < br {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = br + 1
ao:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bs
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	ae = m.Env.PyObject_VectorcallMethod(m, cI, b, int32(-2147483647), bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ae
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bt {
		goto A
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bu
	if bu != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	if ae == 0 {
		d = g
		e = 1743
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cK = m.G43
	if cJ == cK {
		goto ap
	}
	bz = 0
	x = g
	bA = b | 4
	bB = -2147483644
aq:
	cL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cL
	*(*int32)(unsafe.Add(a, uint32(b))) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cO
	bC = 0
	cP = Fn1968(m, x, bA, bB, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cP
	J = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if J == bC {
		goto m
	}
	bD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bD {
		goto m
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bE
	if bE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bF {
		goto B
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bG
	if bG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bH {
		goto C
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bI
	if bI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
C:
	K = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if K != 0 {
		goto ar
	}
	d = 0
	e = bo
	goto a
ap:
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bv {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bv + 1
as:
	bw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bw {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bw + 1
at:
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bx {
		goto D
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = by
	if by != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	bz = I
	x = af
	bA = b
	bB = 5
	goto aq
ar:
	bJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bJ {
		goto d
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bK
	if bK != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto d
am:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bL {
		bM = ah
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bL + 1
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bM = cQ
au:
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = bM
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bN {
		bO = ai
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bN + 1
	cR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bO = cR
av:
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = bO
	L = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y
	if L == 0 {
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bP {
		goto b
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bQ
	if bQ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto b
}
func Fn2742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bV, b, aj, bW, A, ak, Q, al, R, am, S, bX, bY, T, an, U int32
	var ao, B, bZ, b0, b1, V, b2, b3, ap, W, X, aq, b4, ar, as, Y int32
	var p, q, b5, b6, b7, b8, at, e, au, b9, av, ca, cb, C, aw, ax int32
	var ay, az, cc, aA, cd, aB, ce, cf, r, aC, aD, cg, aE, aF, aG, k int32
	var ch, Z, l, ci, aH, aa, aI, ab, aJ, cj, n, c, f, aK, ck, ac int32
	var cl, v, aL, aM, cm, cn, co, aN, g, cp, aO, cq, aP, cr, cs, d int32
	var aQ, aR, ct, aS, cu, aT, cv, cw, h, cx, aU, cy, aV, cz, cA, s int32
	var aW, aX, cB, cC, ad, ae, aY, aZ, a0, a1, w, t, a2, a3, D, a4 int32
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, E, bi, bj int32
	var bk, bl, x, cD, o, i, cE, bm, cF, cG, cH, cI, cJ, af, bn, ag int32
	var bo, cK, bp, ah, bq, cL, cM, ai, cN, F, br, G, bs, bt, bu, H int32
	var bv, bw, bx, by, bz, bA, bB, I, bC, bD, bE, bF, J, bG, bH, u int32
	var bI, bJ, bK, bL, j, K, bM, bN, L, bO, bP, y, N, cO, cP, cQ int32
	var O, bQ, bR, P, bS, bT, bU, z int32
	var cR int64
	_, _ = b1, cQ
	bV = m.G0
	b = bV - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aj = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bW
	cR = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cR
	if l3 == 0 {
		goto v
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto e
	}
	if A == 0 {
		goto v
	}
	ak = l1 + l2<<2
	switch l2 {
	case 0:
		goto O
	case 1:
		goto w
	case 2:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 47808
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 24710
	bZ = m.G10
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, B+98279, b)
	a = m.M
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		goto l
	}
	bS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bS {
		goto l
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bT
	if bT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
l:
	bU = m.G1
	Fn2586(m, bU+47670, 166, bU+1061)
	a = m.M
	z = 0
g:
	m.G0 = b + 80
	return z
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto f
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bQ {
		goto f
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bR
	if bR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 47808
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 24710
	cO = m.G10
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, N+98279, b+32)
	a = m.M
	goto e
R:
	y = p + 2
	goto c
S:
	y = p + 3
	goto c
h:
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = au + 1
T:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	ca = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	C = m.Env.PyObject_VectorcallMethod(m, cb, b+64, int32(-2147483647), av)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto x
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if C != 0 {
		goto U
	}
	u = 167
d:
	bI = m.G1
	Fn2586(m, bI+47670, u, bI+1061)
	a = m.M
	j = 0
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if K == 0 {
		goto m
	}
	bM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bM {
		goto m
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bN
	if bN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
m:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		z = j
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bO {
		z = j
		goto g
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bP
	if bP != 0 {
		z = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	z = j
	goto g
y:
	ap = (2 - l2) & 3
	if ap == 0 {
		Y = l2
		goto V
	}
	W = l2
	X = b + 56 + l2<<2
	aq = ap
W:
	b4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if b4 == 0 {
		y = W
		goto c
	}
	ar = W + 1
	as = aq + -1
	if as != 0 {
		W = ar
		X = X + 4
		aq = as
		goto W
	}
	Y = ar
V:
	if uint32(l2+1) < 3 {
		goto h
	}
	p = Y
	q = b + 56 + Y<<2
X:
	b5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if b5 == 0 {
		y = p
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if b6 != 0 {
		goto Y
	}
	y = p + 1
	goto c
O:
	V = 0
	b2 = m.G1
	b3 = Fn2696(m, l3, ak, b+64, V, b+56, l2, A, b2+47808, V)
	a = m.M
	if b3 < V {
		goto e
	}
	goto y
v:
	if l2 != 2 {
		goto Q
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < an {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = an + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ao {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ao + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	goto h
w:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	S = 0
	bX = m.G1
	bY = Fn2696(m, l3, ak, b+64, S, b+56, l2, A, bX+47808, S)
	a = m.M
	if bY < S {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto y
P:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	goto w
Y:
	b7 = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if b7 == 0 {
		goto R
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if b8 == 0 {
		goto S
	}
	at = p + 4
	if at != 2 {
		p = at
		q = q + 16
		goto X
	}
	goto h
a:
	bJ = m.G5
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < bK {
		j = bJ
		goto i
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = bK + 1
	j = bL
	goto i
z:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
U:
	ay = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ay {
		goto A
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = az
	if az != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
A:
	cc = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[53])))
	cd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if aB == 0 {
		goto ad
	}
	ce = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, e, aA)
	a = m.M
	r = ce
ae:
	if r != 0 {
		goto af
	}
	u = 168
	goto d
ad:
	cf = m.Env.PyObject_GetAttr(m, e, aA)
	a = m.M
	r = cf
	goto ae
af:
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		goto B
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aD
	if aD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	cg = m.G5
	if r == cg {
		goto ag
	}
	aE = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < aF {
		j = aE
		goto i
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF + 1
	j = aG
	goto i
ag:
	k = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(k)+92))
	Z = ch
ah:
	l = *(*int32)(unsafe.Add(a, uint32(Z)))
	if l == 0 {
		goto ai
	}
	ci = m.G5
	if l != ci {
		goto aj
	}
ai:
	aH = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if aH != 0 {
		Z = aH
		goto ah
	}
	aa = 0
	n = aa
	c = aa
	f = aa
ak:
	aK = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[54])))
	ac = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[55])))
	cl = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, ck, ac, cl)
	a = m.M
	if v == 0 {
		goto al
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		g = v
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aL + 1
	g = v
C:
	cp = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[56])))
	cq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aP == 0 {
		goto am
	}
	cr = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, g, aO)
	a = m.M
	d = cr
an:
	if d == 0 {
		E = g
		goto D
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		goto E
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	if aR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	ct = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[57])))
	cu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if aT == 0 {
		goto ao
	}
	cv = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, e, aS)
	a = m.M
	h = cv
ap:
	if h == 0 {
		goto F
	}
	cx = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[58])))
	cy = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cy)+72))
	if aV == 0 {
		goto aq
	}
	cz = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, h, aU)
	a = m.M
	s = cz
ar:
	if s == 0 {
		E = h
		goto D
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aW {
		goto G
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	if aX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	cB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cC = m.G43
	if cB == cC {
		goto as
	}
	w = d
	t = 0
	a2 = b + 68
	a3 = -2147483646
at:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	D = Fn2590(m, w, a2, a3)
	a = m.M
	if t == 0 {
		goto n
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a4 {
		goto n
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a5
	if a5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a6 {
		goto H
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a7
	if a7 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a8 {
		goto I
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a9
	if a9 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	if D == 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ba {
		goto J
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bb
	if bb != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
J:
	if c == 0 {
		goto o
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto o
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if n == 0 {
		goto p
	}
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < be {
		goto p
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bf
	if bf != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	if f == 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bg {
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		goto a
	}
	goto z
aj:
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aI {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aI + 1
au:
	ab = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aJ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aJ + 1
av:
	cj = m.Env.PyException_GetTraceback(m, l)
	a = m.M
	n = l
	c = ab
	f = cj
	goto ak
b:
	x = *(*int32)(unsafe.Add(a, uint32(k)+88))
	cD = m.G74
	if x == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(x)+4))
	i = *(*int32)(unsafe.Add(a, uint32(cD)))
	if o != i {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = 0
	G = x
ax:
	bs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bs {
		goto q
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bt
	if bt != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
q:
	bu = *(*int32)(unsafe.Add(a, uint32(k)+92))
	H = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = n
	if H == 0 {
		goto r
	}
	bv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bv {
		goto r
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bw
	if bw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
r:
	if c == 0 {
		goto s
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto s
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if f == 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bz {
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bA
	if bA == 0 {
		goto z
	}
	goto a
al:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto ay
	}
	cm = m.G11
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, aM, cn)
	a = m.M
	if co == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	aN = Fn2589(m, ac)
	a = m.M
	if aN == 0 {
		goto b
	}
	g = aN
	goto C
am:
	cs = m.Env.PyObject_GetAttr(m, g, aO)
	a = m.M
	d = cs
	goto an
F:
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bk {
		goto b
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bl
	if bl != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
D:
	bi = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bi {
		goto K
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bj
	if bj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
K:
	if d == 0 {
		goto b
	}
	goto F
ao:
	cw = m.Env.PyObject_GetAttr(m, e, aS)
	a = m.M
	h = cw
	goto ap
aq:
	cA = m.Env.PyObject_GetAttr(m, h, aU)
	a = m.M
	s = cA
	goto ar
as:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aY {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aY + 1
az:
	aZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aZ {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aZ + 1
aA:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		goto L
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	w = ad
	t = ae
	a2 = b + 64
	a3 = 3
	goto at
j:
	bB = *(*int32)(unsafe.Add(a, uint32(k)+92))
	I = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = n
	if I == 0 {
		goto t
	}
	bC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bC {
		goto t
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bD
	if bD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
t:
	if c == 0 {
		goto u
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto u
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	if bF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	J = 172
	if f == 0 {
		u = J
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bG {
		u = J
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	if bH != 0 {
		u = J
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	u = J
	goto d
aw:
	cE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(cE)+84))
	if bm&67108864 == 0 {
		goto aB
	}
	cF = Fn2743(m, o, i)
	a = m.M
	ai = cF
M:
	if ai == 0 {
		goto j
	}
	cN = *(*int32)(unsafe.Add(a, uint32(k)+88))
	F = cN
N:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = br
	if F == br {
		goto q
	}
	G = F
	goto ax
aB:
	cG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+84))
	if -1 < cH {
		goto k
	}
	if -1 < bm {
		goto k
	}
	cI = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if cI&1073741824 == 0 {
		goto k
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if cJ&64 == 0 {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)+172))
	if af == 0 {
		goto aC
	}
	bn = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if bn < 1 {
		goto j
	}
	ag = af + 16
	bo = bn
aD:
	cK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cK == i {
		F = x
		goto N
	}
	bp = bo + -1
	if bp == 0 {
		goto j
	}
	ag = ag + 4
	bo = bp
	goto aD
k:
	cM = m.Env.PyErr_GivenExceptionMatches(m, o, i)
	a = m.M
	ai = cM
	goto M
aC:
	ah = o
aE:
	if ah == 0 {
		goto aF
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ah)+128))
	if bq != i {
		ah = bq
		goto aE
	}
	F = x
	goto N
aF:
	cL = m.G14
	ai = base.B2i32(i == cL)
	goto M
}
func Fn3764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, bP, bQ, bR, bS, af, ag int64
	var bT, b, P, bU, A, ah, Q, ai, R, aj, S, ak, T, al, bV, bW int32
	var U, am, V, an, W, ao, X, ap, B, bX, bY, bZ, b0, b1, aq, ar int32
	var Y, as, Z, b2, at, au, aa, k, l, b3, b4, b5, b6, av, aw, b7 int32
	var ax, f, g, b8, ay, b9, ca, d, az, cb, cc, n, ab, aA, aB, aC int32
	var cd, ce, cf, cg, ch, ci, cj, ck, aD, aE, cl, o, j, aF, aG, cm int32
	var aH, cn, aI, co, cp, aJ, aK, aL, cq, aM, cr, aN, cs, ct, h, aO int32
	var cu, aP, aQ, cv, cw, cx, cy, aR, cz, q, aS, aT, aU, aV, cA, cB int32
	var i, aW, aX, cC, cD, cE, cF, aY, aZ, a0, a1, a2, a3, cG, cH, C int32
	var a4, a5, a6, a7, cI, a8, cJ, a9, cK, cL, e, ba, r, cM, cN, cO int32
	var cP, s, cQ, cR, D, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var bm, cS, cT, t, bn, bo, bp, bq, u, v, br, bs, w, E, x, bt int32
	var bu, bv, bw, ac, ad, c, bx, p, F, by, bz, G, bA, bB, H, bC int32
	var bD, I, bE, bF, y, J, cU, cV, cW, K, bG, bH, L, bI, bJ, N int32
	var bK, bL, O, bM, bN, bO, z int32
	var cX, cY float64
	_, _ = bZ, cW
	ae = 0
	bT = m.G0
	b = bT - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ae
	P = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bU
	bP = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bQ
	if l3 == 0 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto d
	}
	if A == 0 {
		goto p
	}
	ah = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 10112
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 24710
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, B+98279, b)
	a = m.M
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if L == 0 {
		goto i
	}
	bI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bI {
		goto i
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bJ
	if bJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if N == 0 {
		goto j
	}
	bK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bK {
		goto j
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bL
	if bL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if O == 0 {
		goto k
	}
	bM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bM {
		goto k
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bN
	if bN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
k:
	bO = m.G1
	Fn3649(m, bO+10089, 160, bO+1173)
	a = m.M
	z = 0
f:
	m.G0 = b + 112
	return z
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if K == 0 {
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bG {
		goto e
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bH
	if bH != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 10112
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 24710
	cU = m.G10
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, J+98279, b+32)
	a = m.M
	goto d
P:
	y = l + 2
	goto b
Q:
	y = l + 3
	goto b
g:
	b7 = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[62])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+108))
	g = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	if ay == 0 {
		goto R
	}
	b9 = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, g, ax)
	a = m.M
	d = b9
S:
	if d != 0 {
		goto T
	}
	c = 161
a:
	bx = m.G1
	Fn3649(m, bx+10089, c, bx+1173)
	a = m.M
	p = 0
t:
	F = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if F == 0 {
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < by {
		goto l
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bz
	if bz != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if G == 0 {
		goto m
	}
	bA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bA {
		goto m
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bB
	if bB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if H == 0 {
		goto n
	}
	bC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bC {
		goto n
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bD
	if bD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if I == 0 {
		z = p
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bE {
		z = p
		goto f
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bF
	if bF != 0 {
		z = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	z = p
	goto f
u:
	aq = 0
	ar = (aq - l2) & 3
	if ar == aq {
		aa = l2
		goto U
	}
	Y = b + 96 + l2<<2
	as = ar
	Z = l2
V:
	b2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if b2 == 0 {
		y = Z
		goto b
	}
	at = Z + 1
	au = as + -1
	if au != 0 {
		Y = Y + 4
		as = au
		Z = at
		goto V
	}
	aa = at
U:
	if uint32(l2+-1) < 3 {
		goto g
	}
	k = b + 96 + aa<<2
	l = aa
W:
	b3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if b3 == 0 {
		y = l
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if b4 != 0 {
		goto X
	}
	y = l + 1
	goto b
M:
	b0 = m.G1
	b1 = Fn3737(m, l3, ah, b+64, b+96, l2, A, b0+10112)
	a = m.M
	if b1 < 0 {
		goto d
	}
	goto u
p:
	if l2 != 4 {
		goto O
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < am {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = am + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < an {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = an + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ao {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ao + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ap {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ap + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	goto g
q:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < al {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = al + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	bV = m.G1
	bW = Fn3737(m, l3, ah, b+64, b+96, l2, A, bV+10112)
	a = m.M
	if bW < 0 {
		goto d
	}
	if 3 < uint32(l2) {
		goto g
	}
	goto u
r:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ak {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ak + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	goto q
s:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aj {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aj + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	goto r
N:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ai {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ai + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	goto s
X:
	b5 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if b5 == 0 {
		goto P
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if b6 == 0 {
		goto Q
	}
	av = 4
	aw = l + av
	if aw != av {
		k = k + 16
		l = aw
		goto W
	}
	goto g
R:
	ca = m.Env.PyObject_GetAttr(m, g, ax)
	a = m.M
	d = ca
	goto S
T:
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cb = m.G36
	cc = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[63])))
	if az != cb {
		goto ag
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ab&1 == 0 {
		goto ah
	}
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aA {
		j = n
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aA + 1
	j = n
v:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	cm = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[62])))
	cn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cn)+76))
	if aI == 0 {
		goto ai
	}
	co = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, g, aH, j)
	a = m.M
	aJ = co
aj:
	if 0 <= aJ {
		goto ak
	}
	u = j
	v = 161
x:
	br = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < br {
		c = v
		goto a
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bs
	if bs == 0 {
		ac = u
		ad = v
		goto o
	}
	c = v
	goto a
o:
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	c = ad
	goto a
y:
	bt = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bt {
		goto z
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bu
	if bu != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	if w == 0 {
		c = x
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bv {
		c = x
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bw
	if bw != 0 {
		c = x
		goto a
	}
	ac = w
	ad = x
	goto o
c:
	if o != 0 {
		j = o
		goto v
	}
	w = 0
	E = d
	x = 161
	goto y
al:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aB != 0 {
		goto am
	}
	aE = aD
an:
	cl = m.Env.PyLong_FromLong(m, aE+1)
	a = m.M
	o = cl
	goto c
ag:
	ci = m.G35
	if az != ci {
		goto ao
	}
	cX = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cj = m.Env.PyFloat_FromDouble(m, base.F64_add(cX, float64(1)))
	a = m.M
	o = cj
	goto c
ah:
	aB = ab & 2
	aC = int32(uint32(ab) >> 3)
	if aC == 1 {
		goto al
	}
	if aC != 2 {
		goto ap
	}
	bR = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	bS = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	af = bR<<30 | bS
	if aB != 0 {
		goto aq
	}
	ag = af
ar:
	cd = m.Env.PyLong_FromLongLong(m, ag+1)
	a = m.M
	o = cd
	goto c
ap:
	ce = m.G36
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+48))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, d, n)
	a = m.M
	o = ch
	goto c
aq:
	ag = 0 - af
	goto ar
ao:
	ck = m.Env.PyNumber_InPlaceAdd(m, d, n)
	a = m.M
	o = ck
	goto c
am:
	aE = 0 - aD
	goto an
ai:
	cp = m.Env.PyObject_SetAttr(m, g, aH, j)
	a = m.M
	aJ = cp
	goto aj
ak:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto A
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	cq = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[62])))
	cr = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if aN == 0 {
		goto as
	}
	cs = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, g, aM)
	a = m.M
	h = cs
at:
	aO = 162
	if h == 0 {
		c = aO
		goto a
	}
	cu = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[63])))
	if h != aP {
		goto au
	}
	q = 1
h:
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aS {
		goto B
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aT
	if aT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	if q == 0 {
		goto C
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aU + 1
av:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aV
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	i = m.Env.PyObject_VectorcallMethod(m, cB, b+64, int32(-2147483647), aV)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		goto D
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	if i == 0 {
		c = aO
		goto a
	}
	cC = m.G31
	if i == cC {
		goto E
	}
	cD = m.G30
	if i == cD {
		goto E
	}
	cE = m.G5
	if i != cE {
		goto aw
	}
E:
	cF = m.G31
	aZ = base.B2i32(i == cF)
ax:
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a0 {
		goto F
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a1
	if a1 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	if aZ != 0 {
		goto C
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a2 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a2 + 1
ay:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	C = m.Env.PyObject_VectorcallMethod(m, cH, b+64, int32(-2147483647), a3)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a4 {
		goto G
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	if a5 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	if C != 0 {
		goto az
	}
	c = 163
	goto a
as:
	ct = m.Env.PyObject_GetAttr(m, g, aM)
	a = m.M
	h = ct
	goto at
au:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cv = m.G36
	if aQ != cv {
		goto aA
	}
	cw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cw&-6 != 8 {
		q = 0
		goto h
	}
	cz = *(*int32)(unsafe.Add(a, uint32(h)+12))
	q = base.B2i32(cz == 1)
	goto h
aA:
	cx = m.G35
	if aQ == cx {
		cY = *(*float64)(unsafe.Add(a, uint32(h)+8))
		q = base.F64_eq(cY, float64(1))
		goto h
	}
	cy = m.Env.PyObject_RichCompare(m, h, aP, int32(2))
	a = m.M
	aR = Fn3759(m, cy)
	a = m.M
	if 0 <= aR {
		q = aR
		goto h
	}
	u = h
	v = 162
	goto x
C:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bm = 167
	cS = m.G65
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	t = Fn3652(m, cT, b+68, -2147483648)
	a = m.M
	if t == 0 {
		c = bm
		goto a
	}
	bn = 0
	Fn3681(m, t, bn, bn)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bo {
		c = bm
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bp
	bq = 167
	if bp != 0 {
		c = bq
		goto a
	}
	ac = t
	ad = bq
	goto o
aw:
	aY = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= aY {
		aZ = aY
		goto ax
	}
	u = i
	v = 162
	goto x
az:
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a6 {
		goto H
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a7
	if a7 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
H:
	cI = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[66])))
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if a9 == 0 {
		goto aB
	}
	cK = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, g, a8)
	a = m.M
	e = cK
aC:
	if e != 0 {
		goto aD
	}
	c = 165
	goto a
aB:
	cL = m.Env.PyObject_GetAttr(m, g, a8)
	a = m.M
	e = cL
	goto aC
aD:
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ba + 1
aE:
	r = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[67])))
	cN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[68])))
	cO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[69])))
	cP = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[70])))
	s = Fn3648(m, r+672004, 0, cM, cN, cO, cP)
	a = m.M
	if s == 0 {
		w = e
		E = e
		x = 165
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	D = m.Env.PyObject_VectorcallMethod(m, cR, b+64, int32(-2147483646), int32(0))
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bb {
		goto I
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	if bc != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	bd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bd {
		goto J
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = be
	if be != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
J:
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bf {
		goto K
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	if bg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	if D == 0 {
		c = 165
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bh {
		goto L
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bi
	if bi != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
L:
	bj = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bk {
		p = bj
		goto t
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk + 1
	p = bl
	goto t
}
func Fn5238(m *base.Module) int32 {
	a := m.M
	var aA, b, O, c, l, aB, aC, aD, aE, aF, aG, P, d, aH, aI, aJ int32
	var aK, aL, aM, aN, Q, s, aO, aP, aQ, aR, aS, R, t, aT, aU, aV int32
	var aW, aX, S, n, aY, aZ, a0, a1, a2, a3, T, u, a4, a5, a6, a7 int32
	var a8, U, v, a9, ba, bb, bc, bd, V, w, be, bf, bg, bh, bi, W int32
	var x, bj, bk, bl, bm, bn, X, e, bo, bp, bq, br, bs, bt, bu, Y int32
	var y, bv, bw, bx, by, bz, Z, z, bA, bB, bC, bD, bE, aa, o, bF int32
	var bG, bH, bI, bJ, bK, ab, f, bL, bM, bN, bO, bP, bQ, bR, ac, A int32
	var bS, bT, bU, bV, bW, ad, B, bX, bY, bZ, b0, b1, ae, C, b2, b3 int32
	var b4, b5, b6, af, g, b7, b8, b9, ca, cb, cc, cd, ag, D, ce, cf int32
	var cg, ch, ci, ah, E, cj, ck, cl, cm, cn, ai, F, co, cp, cq, cr int32
	var cs, aj, p, ct, cu, cv, cw, cx, cy, ak, q, cz, cA, cB, cC, cD int32
	var cE, al, G, cF, cG, cH, cI, cJ, am, H, cK, cL, cM, cN, cO, an int32
	var h, cP, cQ, cR, cS, cT, cU, cV, ao, i, cW, cX, cY, cZ, c0, c1 int32
	var c2, ap, r, c3, c4, c5, c6, c7, c8, aq, I, c9, da, db, dc, dd int32
	var ar, j, de, df, dg, dh, di, dj, dk, as, k, dl, dm, dn, do, dp int32
	var dq, dr, at, J, ds, dt, du, dv, dw, au, av, aw, L, ax, N, ay int32
	var az, K int32
	aA = m.G0
	b = aA - 144
	m.G0 = b
	O = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		K = O
		goto b
	}
	l = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[75])))
	aF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[76])))
	aG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[77])))
	P = Fn5248(m, b+128, b+132, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[78]))) = P
	if P == 0 {
		goto a
	}
	d = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	Q = Fn5248(m, b+124, b+132, aL, aM, aN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84]))) = Q
	if Q == 0 {
		goto a
	}
	s = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[75])))
	aR = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[86])))
	aS = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[87])))
	R = Fn5248(m, b+120, b+132, aQ, aR, aS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[88]))) = R
	if R == 0 {
		goto a
	}
	t = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[75])))
	aW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[90])))
	aX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[91])))
	S = Fn5248(m, b+116, b+132, aV, aW, aX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[92]))) = S
	if S == 0 {
		goto a
	}
	n = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[75])))
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[95])))
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[87])))
	T = Fn5248(m, b+112, b+132, a1, a2, a3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[96]))) = T
	if T == 0 {
		goto a
	}
	u = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[75])))
	a7 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[98])))
	a8 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[87])))
	U = Fn5248(m, b+108, b+132, a6, a7, a8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[99]))) = U
	if U == 0 {
		goto a
	}
	v = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[75])))
	bc = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[101])))
	bd = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[87])))
	V = Fn5248(m, b+104, b+132, bb, bc, bd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[102]))) = V
	if V == 0 {
		goto a
	}
	w = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[75])))
	bh = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[104])))
	bi = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[105])))
	W = Fn5248(m, b+100, b+132, bg, bh, bi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[106]))) = W
	if W == 0 {
		goto a
	}
	x = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[75])))
	bm = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[108])))
	bn = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[105])))
	X = Fn5248(m, b+96, b+132, bl, bm, bn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[109]))) = X
	if X == 0 {
		goto a
	}
	e = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[75])))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113])))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114])))
	Y = Fn5248(m, b+92, b+132, bs, bt, bu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115]))) = Y
	if Y == 0 {
		goto a
	}
	y = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[75])))
	by = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[117])))
	bz = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[87])))
	Z = Fn5248(m, b+88, b+132, bx, by, bz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[118]))) = Z
	if Z == 0 {
		goto a
	}
	z = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[75])))
	bD = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[120])))
	bE = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[121])))
	aa = Fn5248(m, b+84, b+132, bC, bD, bE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[122]))) = aa
	if aa == 0 {
		goto a
	}
	o = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[75])))
	bJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[125])))
	bK = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[105])))
	ab = Fn5248(m, b+80, b+132, bI, bJ, bK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[126]))) = ab
	if ab == 0 {
		goto a
	}
	f = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[75])))
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[129])))
	bR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[130])))
	ac = Fn5248(m, b+76, b+132, bP, bQ, bR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[131]))) = ac
	if ac == 0 {
		goto a
	}
	A = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[75])))
	bV = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[133])))
	bW = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[134])))
	ad = Fn5248(m, b+72, b+132, bU, bV, bW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[135]))) = ad
	if ad == 0 {
		goto a
	}
	B = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[75])))
	b0 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[137])))
	b1 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[87])))
	ae = Fn5248(m, b+68, b+132, bZ, b0, b1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[138]))) = ae
	if ae == 0 {
		goto a
	}
	C = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[75])))
	b5 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[140])))
	b6 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[134])))
	af = Fn5248(m, b+64, b+132, b4, b5, b6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[141]))) = af
	if af == 0 {
		goto a
	}
	g = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[75])))
	cc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[144])))
	cd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[145])))
	ag = Fn5248(m, b+60, b+132, cb, cc, cd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[146]))) = ag
	if ag == 0 {
		goto a
	}
	D = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[75])))
	ch = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[140])))
	ci = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[134])))
	ah = Fn5248(m, b+56, b+132, cg, ch, ci, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[148]))) = ah
	if ah == 0 {
		goto a
	}
	E = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[75])))
	cm = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[150])))
	cn = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[87])))
	ai = Fn5248(m, b+52, b+132, cl, cm, cn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[151]))) = ai
	if ai == 0 {
		goto a
	}
	F = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[75])))
	cr = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[153])))
	cs = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[105])))
	aj = Fn5248(m, b+48, b+132, cq, cr, cs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[154]))) = aj
	if aj == 0 {
		goto a
	}
	p = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[75])))
	cx = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[157])))
	cy = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[87])))
	ak = Fn5248(m, b+44, b+132, cw, cx, cy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[158]))) = ak
	if ak == 0 {
		goto a
	}
	q = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[75])))
	cD = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[161])))
	cE = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[105])))
	al = Fn5248(m, b+40, b+132, cC, cD, cE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[162]))) = al
	if al == 0 {
		goto a
	}
	G = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[75])))
	cI = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[164])))
	cJ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[165])))
	am = Fn5248(m, b+36, b+132, cH, cI, cJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[166]))) = am
	if am == 0 {
		goto a
	}
	H = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[75])))
	cN = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[168])))
	cO = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[169])))
	an = Fn5248(m, b+32, b+132, cM, cN, cO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[170]))) = an
	if an == 0 {
		goto a
	}
	h = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[75])))
	cU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[76])))
	cV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[173])))
	ao = Fn5248(m, b+28, b+132, cT, cU, cV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[174]))) = ao
	if ao == 0 {
		goto a
	}
	i = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[75])))
	c1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[178])))
	c2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[179])))
	ap = Fn5248(m, b+24, b+132, c0, c1, c2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[180]))) = ap
	if ap == 0 {
		goto a
	}
	r = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[75])))
	c7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[182])))
	c8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[183])))
	aq = Fn5248(m, b+20, b+132, c6, c7, c8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[184]))) = aq
	if aq == 0 {
		goto a
	}
	I = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = da
	db = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[75])))
	dc = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[120])))
	dd = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[186])))
	ar = Fn5248(m, b+16, b+132, db, dc, dd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[187]))) = ar
	if ar == 0 {
		goto a
	}
	j = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = de
	df = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[75])))
	dj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[189])))
	dk = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[190])))
	as = Fn5248(m, b+12, b+132, di, dj, dk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[191]))) = as
	if as == 0 {
		goto a
	}
	k = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[75])))
	dq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[113])))
	dr = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[193])))
	at = Fn5248(m, b+8, b+132, dp, dq, dr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[194]))) = at
	if at == 0 {
		goto a
	}
	J = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[75])))
	dv = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[117])))
	dw = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[196])))
	au = Fn5248(m, b+4, b+132, du, dv, dw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[197]))) = au
	if au == 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		K = 0
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	L = 0
	if aw == L {
		az = L
		goto c
	}
	K = L
b:
	m.G0 = b + 144
	return K
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	K = az
	goto b
a:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		K = O
		goto b
	}
	N = -1
	ay = ax + N
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		K = N
		goto b
	}
	az = N
	goto c
}
func Fn5704(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cq, c, aG, cr, al, cs, F, aH, aI, ct, cu, cv, aJ, o, cw, cx int32
	var aK, X, aL, aM, aN, aO, am, v, cy, an, w, cz, aP, ao, aQ, ap int32
	var aR, cA, x, d, e, aS, cB, aq, cC, G, aT, aU, cD, cE, cF, aV int32
	var k, cG, aW, cH, aX, cI, cJ, l, aY, aZ, cK, cL, H, I, a0, a1 int32
	var ar, as, a2, a3, p, Y, y, Z, at, f, a4, a5, a6, a7, a8, cM int32
	var au, cN, J, a9, ba, cO, cP, cQ, bb, av, aw, bc, i, cR, bd, cS int32
	var be, cT, cU, h, aa, bf, bg, cV, ax, cW, K, bh, bi, cX, cY, cZ int32
	var bj, j, c0, bk, c1, bl, c2, c3, n, ab, bm, c4, c5, L, N, bn int32
	var bo, ay, az, bp, bq, q, ac, z, ad, c6, c7, br, O, bs, bt, bu int32
	var bv, c8, c9, P, Q, bw, bx, aA, aB, by, bz, r, ae, af, A, bA int32
	var ag, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var bQ, bR, bS, bT, bU, R, S, T, bV, bW, bX, bY, bZ, b, g, U int32
	var da, B, s, db, b0, dc, dd, de, df, dg, aC, b1, aD, b2, dh, b3 int32
	var aE, b4, di, dj, aF, dk, ah, b5, ai, b6, b7, dl, b8, dm, b9, aj int32
	var ca, cb, cc, cd, dn, ce, do, cf, dp, dq, cg, ak, ch, ci, cj, ck int32
	var cl, cm, t, u, cn, C, D, V, W, co, cp, E int32
	cq = m.G0
	c = cq - 16
	m.G0 = c
	aG = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[198])))
	al = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[199])))
	cs = *(*int32)(unsafe.Add(a, uint32(al)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, cr, al, cs)
	a = m.M
	if F == 0 {
		goto R
	}
	aH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aH {
		o = F
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aH + 1
	o = F
z:
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[200])))
	aK = m.Env.PyObject_HasAttrWithError(m, o, cx)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if aK == -1 {
		goto S
	}
	if 1073741823 < X {
		goto A
	}
	aL = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aL
	if aL != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	if aK != 0 {
		goto T
	}
	aM = m.G30
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < aN {
		E = aM
		goto c
	}
	aO = m.G30
	*(*int32)(unsafe.Add(a, uint32(aO))) = aN + 1
	E = aO
c:
	m.G0 = c + 16
	return E
g:
	co = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < co {
		E = V
		goto c
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cp
	if cp != 0 {
		E = V
		goto c
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	E = V
	goto c
d:
	if D == 0 {
		E = C
		goto c
	}
	V = C
	W = D
	goto g
b:
	cn = m.G1
	Fn5456(m, cn+71324, u, cn+939)
	a = m.M
	C = 0
	D = t
	goto d
B:
	t = 0
	u = 1013
	goto b
R:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto U
	}
	ct = m.G11
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_GivenExceptionMatches(m, aI, cu)
	a = m.M
	if cv == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	aJ = Fn5459(m, al)
	a = m.M
	if aJ == 0 {
		goto B
	}
	o = aJ
	goto z
a:
	U = *(*int32)(unsafe.Add(a, uint32(v)+88))
	da = m.G63
	if U == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(U)+4))
	s = *(*int32)(unsafe.Add(a, uint32(da)))
	if B != s {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(v)+88)) = 0
	ai = U
W:
	b6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b6 {
		goto h
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = b7
	if b7 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
h:
	dl = m.G30
	b8 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < b8 {
		goto X
	}
	dm = m.G30
	*(*int32)(unsafe.Add(a, uint32(dm))) = b8 + 1
X:
	b9 = *(*int32)(unsafe.Add(a, uint32(v)+92))
	aj = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = x
	if aj == 0 {
		goto i
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ca {
		goto i
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cb
	if cb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
i:
	if d == 0 {
		goto j
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto j
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	dn = m.G30
	if e == 0 {
		C = dn
		D = b
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(e)))
	do = m.G30
	if 1073741823 < ce {
		C = do
		D = b
		goto d
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cf
	dp = m.G30
	if cf != 0 {
		C = dp
		D = b
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	dq = m.G30
	C = dq
	D = b
	goto d
k:
	b = 0
	g = 1016
	goto a
C:
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	b = bY
	g = bZ
	goto a
l:
	bV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bV {
		b = S
		g = T
		goto a
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bW
	if bW != 0 {
		b = S
		g = T
		goto a
	}
	bX = R
	bY = S
	bZ = T
	goto C
m:
	cR = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[201])))
	cS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if be == 0 {
		goto Y
	}
	cT = m.T0[be].(func(*base.Module, int32, int32) int32)(m, i, bd)
	a = m.M
	h = cT
Z:
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if h == 0 {
		goto aa
	}
	if 1073741823 < aa {
		goto D
	}
	bf = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	bg = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[198])))
	ax = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[199])))
	cW = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, cV, ax, cW)
	a = m.M
	if K == 0 {
		goto ab
	}
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		j = K
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bh + 1
	j = K
E:
	c0 = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[200])))
	c1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(c1)+72))
	if bl == 0 {
		goto ac
	}
	c2 = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, j, bk)
	a = m.M
	n = c2
ad:
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if n == 0 {
		goto ae
	}
	if 1073741823 < ab {
		goto F
	}
	bm = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bm
	if bm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	c4 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c5 = m.G43
	if c4 == c5 {
		goto af
	}
	q = 0
	ac = am
	z = n
	ad = -2147483646
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c7
	br = 0
	O = Fn5445(m, z, ac, ad, br)
	a = m.M
	if q == br {
		goto o
	}
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bs {
		goto o
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bt
	if bt != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	bu = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bu {
		goto G
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bv
	if bv != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
G:
	if O == 0 {
		goto p
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c9 = m.G43
	if c8 == c9 {
		goto ag
	}
	r = 0
	ae = -2147483647
	af = am
	A = h
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	bA = 0
	ag = Fn5445(m, A, af, ae, bA)
	a = m.M
	if r == bA {
		goto r
	}
	bB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bB {
		goto r
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bC
	if bC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	bD = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bD {
		goto H
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bE
	if bE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
H:
	bF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bF {
		goto I
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bG
	if bG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
I:
	if ag != 0 {
		goto ah
	}
	b = f
	g = 1017
	goto a
S:
	av = 1013
	aw = 0
	if 1073741823 < X {
		t = aw
		u = av
		goto b
	}
	bc = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bc
	if bc != 0 {
		t = aw
		u = av
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	t = aw
	u = av
	goto b
T:
	am = c + 8
	v = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(v)+92))
	an = cy
ai:
	w = *(*int32)(unsafe.Add(a, uint32(an)))
	if w == 0 {
		goto aj
	}
	cz = m.G5
	if w != cz {
		goto ak
	}
aj:
	aP = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if aP != 0 {
		an = aP
		goto ai
	}
	ao = 0
	x = ao
	d = ao
	e = ao
al:
	aS = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[198])))
	aq = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[199])))
	cC = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, cB, aq, cC)
	a = m.M
	if G == 0 {
		goto am
	}
	aT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aT {
		k = G
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aT + 1
	k = G
J:
	cG = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[203])))
	cH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if aX == 0 {
		goto an
	}
	cI = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, k, aW)
	a = m.M
	l = cI
ao:
	if l != 0 {
		goto ap
	}
	R = k
	S = 0
	T = 1016
	goto l
ak:
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aQ + 1
aq:
	ap = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aR {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aR + 1
ar:
	cA = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	x = w
	d = ap
	e = cA
	goto al
am:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto as
	}
	cD = m.G11
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_GivenExceptionMatches(m, aU, cE)
	a = m.M
	if cF == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	aV = Fn5459(m, aq)
	a = m.M
	if aV == 0 {
		goto k
	}
	k = aV
	goto J
an:
	cJ = m.Env.PyObject_GetAttr(m, k, aW)
	a = m.M
	l = cJ
	goto ao
ap:
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aY {
		goto K
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aZ
	if aZ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	cK = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cL = m.G43
	if cK == cL {
		goto at
	}
	p = 0
	Y = am
	y = l
	Z = -2147483648
s:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	f = Fn5445(m, y, Y, Z, at)
	a = m.M
	if p == at {
		goto t
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a4 {
		goto t
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a5
	if a5 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	a6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a6 {
		goto L
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a7
	if a7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
L:
	if f == 0 {
		goto k
	}
	a8 = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[198])))
	au = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[199])))
	cN = *(*int32)(unsafe.Add(a, uint32(au)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, cM, au, cN)
	a = m.M
	if J == 0 {
		goto au
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a9 {
		i = J
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a9 + 1
	i = J
	goto m
at:
	H = *(*int32)(unsafe.Add(a, uint32(l)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = a0 + 1
av:
	a1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a1 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a1 + 1
aw:
	ar = 1
	as = c + 4
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a2 {
		p = I
		Y = as
		y = H
		Z = ar
		goto s
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a3
	if a3 != 0 {
		p = I
		Y = as
		y = H
		Z = ar
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	p = I
	Y = as
	y = H
	Z = ar
	goto s
au:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto M
	}
	cO = m.G11
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_GivenExceptionMatches(m, ba, cP)
	a = m.M
	if cQ != 0 {
		goto ax
	}
	b = f
	g = 1017
	goto a
M:
	bb = Fn5459(m, au)
	a = m.M
	if bb != 0 {
		i = bb
		goto m
	}
	b = f
	g = 1017
	goto a
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
Y:
	cU = m.Env.PyObject_GetAttr(m, i, bd)
	a = m.M
	h = cU
	goto Z
p:
	R = h
	S = f
	T = 1017
	goto l
aa:
	if aa <= 1073741823 {
		goto ay
	}
	b = f
	g = 1017
	goto a
ab:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto az
	}
	cX = m.G11
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_GivenExceptionMatches(m, bi, cY)
	a = m.M
	if cZ == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	bj = Fn5459(m, ax)
	a = m.M
	if bj == 0 {
		goto p
	}
	j = bj
	goto E
ac:
	c3 = m.Env.PyObject_GetAttr(m, j, bk)
	a = m.M
	n = c3
	goto ad
ae:
	if 1073741823 < ab {
		goto N
	}
	bS = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bS
	if bS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	R = h
	S = f
	T = 1017
	goto l
af:
	L = *(*int32)(unsafe.Add(a, uint32(n)+8))
	N = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bn {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bn + 1
aA:
	bo = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bo {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bo + 1
aB:
	ay = 3
	az = c + 4
	bp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bp {
		q = N
		ac = az
		z = L
		ad = ay
		goto n
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bq
	if bq != 0 {
		q = N
		ac = az
		z = L
		ad = ay
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	q = N
	ac = az
	z = L
	ad = ay
	goto n
ag:
	P = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bw {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bw + 1
aC:
	bx = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bx {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bx + 1
aD:
	aA = 2
	aB = c + 4
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < by {
		r = Q
		ae = aA
		af = aB
		A = P
		goto q
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bz
	if bz != 0 {
		r = Q
		ae = aA
		af = aB
		A = P
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	r = Q
	ae = aA
	af = aB
	A = P
	goto q
ah:
	bH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bH {
		goto O
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bI
	if bI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
O:
	if d == 0 {
		goto u
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bJ {
		goto u
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bK
	if bK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if x == 0 {
		goto v
	}
	bL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bL {
		goto v
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bM
	if bM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	if e == 0 {
		goto w
	}
	bN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bN {
		goto w
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bO
	if bO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	bP = m.G31
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < bQ {
		V = bP
		W = f
		goto g
	}
	bR = m.G31
	*(*int32)(unsafe.Add(a, uint32(bR))) = bQ + 1
	V = bR
	W = f
	goto g
ay:
	bT = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bT
	bU = 1017
	if bT != 0 {
		b = f
		g = bU
		goto a
	}
	bX = i
	bY = f
	bZ = bU
	goto C
e:
	cg = *(*int32)(unsafe.Add(a, uint32(v)+92))
	ak = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = x
	if ak == 0 {
		goto x
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ch {
		goto x
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ci
	if ci != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
x:
	if d == 0 {
		goto y
	}
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cj {
		goto y
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ck
	if ck != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	if e == 0 {
		t = b
		u = g
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cl {
		t = b
		u = g
		goto b
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cm
	if cm != 0 {
		t = b
		u = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	t = b
	u = g
	goto b
V:
	db = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(db)+84))
	if b0&67108864 == 0 {
		goto aE
	}
	dc = Fn5582(m, B, s)
	a = m.M
	aF = dc
P:
	if aF == 0 {
		goto e
	}
	dk = *(*int32)(unsafe.Add(a, uint32(v)+88))
	ah = dk
Q:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(v)+88)) = b5
	if ah == b5 {
		goto h
	}
	ai = ah
	goto W
aE:
	dd = *(*int32)(unsafe.Add(a, uint32(B)+4))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+84))
	if -1 < de {
		goto f
	}
	if -1 < b0 {
		goto f
	}
	df = *(*int32)(unsafe.Add(a, uint32(B)+84))
	if df&1073741824 == 0 {
		goto f
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(s)+87)))
	if dg&64 == 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(B)+172))
	if aC == 0 {
		goto aF
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if b1 < 1 {
		goto e
	}
	aD = aC + 16
	b2 = b1
aG:
	dh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if dh == s {
		ah = U
		goto Q
	}
	b3 = b2 + -1
	if b3 == 0 {
		goto e
	}
	aD = aD + 4
	b2 = b3
	goto aG
f:
	dj = m.Env.PyErr_GivenExceptionMatches(m, B, s)
	a = m.M
	aF = dj
	goto P
aF:
	aE = B
aH:
	if aE == 0 {
		goto aI
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aE)+128))
	if b4 != s {
		aE = b4
		goto aH
	}
	ah = U
	goto Q
aI:
	di = m.G14
	aF = base.B2i32(s == di)
	goto P
}
func Fn6072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, bS, b, ax, P, ay, ag, az, ah, aA, ai, aB, bT, bU, aj, aC int32
	var ak, aD, al, aE, Q, bV, bW, bX, bY, bZ, aF, aG, am, an, b0, ao int32
	var ap, v, w, b1, b2, b3, b4, aH, d, aI, x, j, aJ, b5, b6, b7 int32
	var b8, aq, b9, ca, cb, cc, c, aK, aL, aM, aN, aO, aP, cd, ar, ce int32
	var E, aQ, aR, cf, cg, ch, aS, l, aT, aU, aV, aW, R, S, y, e int32
	var aX, aY, aZ, ci, cj, T, ck, cl, cm, cn, co, cp, h, a0, a1, U int32
	var a2, a3, cq, F, cr, a4, cs, ct, cu, cv, cw, as, a5, a6, a7, cx int32
	var at, cy, G, a8, a9, cz, cA, cB, ba, n, bb, bc, bd, be, V, z int32
	var k, bf, cC, au, cD, H, bg, bh, cE, cF, cG, bi, o, A, bj, bk int32
	var f, bl, bm, bn, bo, bp, cH, cI, W, cJ, cK, cL, cM, cN, cO, i int32
	var bq, br, bs, X, bt, bu, bv, bw, g, I, J, K, B, C, D, p int32
	var q, r, s, t, bx, Y, L, by, bz, Z, bA, bB, aa, bC, bD, ab int32
	var bE, bF, N, ac, cP, cQ, cR, ad, bG, bH, ae, bI, bJ, af, bK, bL int32
	var bM, O int32
	var cS, cT int64
	var cU, bN, u, av, bO, bP, bQ, bR, cV, cW, cX, cY, cZ, c0 float64
	_, _ = bX, cR
	aw = 0
	bS = m.G0
	b = bS - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ax = m.G1
	cS = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cT
	if l3 == aw {
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto e
	}
	if P == 0 {
		goto q
	}
	ay = l1 + l2<<2
	switch l2 {
	case 0:
		goto O
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 4250
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 24710
	bV = m.G10
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, Q+98279, b)
	a = m.M
f:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ae == 0 {
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bI {
		goto k
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bJ
	if bJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
k:
	af = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if af == 0 {
		goto l
	}
	bK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bK {
		goto l
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bL
	if bL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
l:
	bM = m.G1
	Fn5999(m, bM+4241, 109, bM+864)
	a = m.M
	O = 0
g:
	m.G0 = b + 96
	return O
e:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ad == 0 {
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bG {
		goto f
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bH
	if bH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac + 4250
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac + 24710
	cP = m.G10
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, ac+98279, b+32)
	a = m.M
	goto e
R:
	N = w + 2
	goto d
S:
	N = w + 3
	goto d
T:
	N = l2 + an
	goto d
h:
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aI + 1
U:
	x = *(*int32)(unsafe.Add(a, uint32(b)+84))
	j = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b5 = m.G35
	b6 = m.G1
	if aJ != b5 {
		goto V
	}
	cU = *(*float64)(unsafe.Add(a, uint32(d)+8))
	u = cU
i:
	av = base.F64_copysign(base.F64_sub(u, base.F64_trunc(u)), u)
	bO = float64(0)
	if base.F64_lt(av, bO) != 0 {
		goto W
	}
	bP = bO
X:
	bQ = float64(0)
	if base.F64_ne(av, bQ) != 0 {
		goto Y
	}
	bR = bQ
Z:
	cc = m.Env.PyFloat_FromDouble(m, bR)
	a = m.M
	c = cc
aa:
	aK = 0
	if c != 0 {
		goto ab
	}
	aL = aK
ac:
	aM = 0
	p = aM
	q = d
	r = aM
	s = aL
	t = 110
b:
	Fn5992(m, p)
	a = m.M
	Fn5992(m, r)
	a = m.M
	Fn5992(m, s)
	a = m.M
	bx = m.G1
	Fn5999(m, bx+4241, t, bx+864)
	a = m.M
	Y = q
	L = 0
ad:
	by = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < by {
		goto t
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bz
	if bz != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
t:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Z == 0 {
		goto m
	}
	bA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bA {
		goto m
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bB
	if bB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
m:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aa == 0 {
		goto n
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bC {
		goto n
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bD
	if bD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
n:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ab == 0 {
		O = L
		goto g
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bE {
		O = L
		goto g
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bF
	if bF != 0 {
		O = L
		goto g
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	O = L
	goto g
u:
	aF = 3
	aG = l2 & aF
	if aG == aF {
		ap = l2
		goto ae
	}
	am = b + 80 + l2<<2
	an = 0
af:
	b0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if b0 == 0 {
		goto T
	}
	ao = an + 1
	if aG^ao != 3 {
		am = am + 4
		an = ao
		goto af
	}
	ap = l2 + ao
ae:
	if uint32(l2) < 3 {
		goto h
	}
	v = b + 80 + ap<<2
	w = ap
ag:
	b1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if b1 == 0 {
		N = w
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if b2 != 0 {
		goto ah
	}
	N = w + 1
	goto d
O:
	bY = m.G1
	bZ = Fn6039(m, l3, ay, b+64, b+80, l2, P, bY+4250)
	a = m.M
	if bZ < 0 {
		goto e
	}
	goto u
q:
	if l2 != 3 {
		goto Q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aC {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aC + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aD {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aD + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aE {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aE + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	goto h
r:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aB {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aB + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ai
	bT = m.G1
	bU = Fn6039(m, l3, ay, b+64, b+80, l2, P, bT+4250)
	a = m.M
	if bU < 0 {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto u
s:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aA {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aA + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah
	goto r
P:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < az {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = az + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	goto s
ah:
	b3 = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if b3 == 0 {
		goto R
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if b4 == 0 {
		goto S
	}
	aH = w + 4
	if aH != 3 {
		v = v + 16
		w = aH
		goto ag
	}
	goto h
ab:
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto v
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	aP = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[206])))
	ar = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[207])))
	ce = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cd, ar, ce)
	a = m.M
	if E == 0 {
		goto ao
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aQ {
		l = E
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aQ + 1
	l = E
w:
	aT = 0
	aU = Fn6054(m, c, l)
	a = m.M
	if aT <= aU {
		goto ap
	}
	I = l
	J = aT
	K = 111
j:
	p = I
	q = c
	r = 0
	s = J
	t = K
	goto b
V:
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[208])))
	b8 = m.G36
	if aJ != b8 {
		goto aq
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aq&1 != 0 {
		u = float64(0)
		goto i
	}
	if 15 < uint32(aq) {
		goto ar
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = base.F64_convert_i32_s(b9 * (1 - aq&2))
	goto i
aq:
	cb = m.Env.PyNumber_Remainder(m, d, b7)
	a = m.M
	c = cb
	goto aa
ar:
	bN = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(bN, float64(-1)) != 0 {
		u = bN
		goto i
	}
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		u = float64(-1)
		goto i
	}
	aL = 0
	goto ac
W:
	bP = float64(1)
	goto X
Y:
	bR = base.F64_add(av, bP)
	goto Z
c:
	p = 0
	q = c
	r = B
	s = C
	t = D
	goto b
x:
	B = 0
	C = aK
	D = 111
	goto c
ao:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto as
	}
	cf = m.G11
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, aR, cg)
	a = m.M
	if ch == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	aS = Fn6071(m, ar)
	a = m.M
	if aS == 0 {
		goto x
	}
	l = aS
	goto w
ap:
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		goto y
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	if aU == 0 {
		goto at
	}
	R = 0
	S = 112
	y = Fn6042(m, x, j)
	a = m.M
	if y != 0 {
		goto au
	}
	B = 0
	C = R
	D = S
	goto c
a:
	Y = c
	L = g
	goto ad
at:
	cq = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[209])))
	cr = m.G5
	if F == cr {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cs = m.G35
	if a4 != cs {
		goto av
	}
	cX = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cY = *(*float64)(unsafe.Add(a, uint32(F)+8))
	if base.F64_lt(cX, cY) != 0 {
		goto A
	}
B:
	a7 = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[206])))
	at = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[210])))
	cy = *(*int32)(unsafe.Add(a, uint32(at)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, cx, at, cy)
	a = m.M
	if G == 0 {
		goto aw
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a8 {
		n = G
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a8 + 1
	n = G
C:
	bb = 0
	bc = Fn6054(m, c, n)
	a = m.M
	if bb <= bc {
		goto ax
	}
	B = n
	C = bb
	D = 115
	goto c
au:
	e = Fn6070(m, y, c)
	a = m.M
	if e == 0 {
		I = y
		J = R
		K = S
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		goto D
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	if aY != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
D:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ci = m.G35
	cj = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[211])))
	if aZ != ci {
		goto ay
	}
	ck = m.G5
	if T == ck {
		goto az
	}
	cV = *(*float64)(unsafe.Add(a, uint32(T)+8))
	cW = *(*float64)(unsafe.Add(a, uint32(e)+8))
	cl = m.Env.PyFloat_FromDouble(m, base.F64_mul(cV, cW))
	a = m.M
	h = cl
o:
	if h == 0 {
		B = e
		C = R
		D = S
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a0 {
		goto E
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	if a1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	U = Fn6041(m, j, h)
	a = m.M
	if U == 0 {
		I = h
		J = R
		K = S
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a2 {
		g = U
		goto a
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a3
	if a3 != 0 {
		g = U
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = U
	goto a
ay:
	cn = m.G36
	if aZ != cn {
		goto aA
	}
	co = Fn6074(m, e, T)
	a = m.M
	h = co
	goto o
az:
	cm = Fn6073(m, e)
	a = m.M
	h = cm
	goto o
aA:
	cp = m.Env.PyNumber_Multiply(m, e, T)
	a = m.M
	h = cp
	goto o
A:
	a6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a6 {
		g = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a6 + 1
	g = x
	goto a
F:
	a5 = 0
	if a5 <= as {
		goto aB
	}
	B = 0
	C = a5
	D = 113
	goto c
z:
	cv = m.Env.PyObject_RichCompare(m, c, F, int32(0))
	a = m.M
	cw = Fn6050(m, cv)
	a = m.M
	as = cw
	goto F
av:
	ct = m.G36
	if a4 != ct {
		goto z
	}
	if c == F {
		goto B
	}
	cu = Fn6049(m, c, F)
	a = m.M
	as = cu
	goto F
aB:
	if as == 0 {
		goto B
	}
	goto A
G:
	bw = 0
	B = bw
	C = bw
	D = 115
	goto c
aw:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto aC
	}
	cz = m.G11
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_GivenExceptionMatches(m, a9, cA)
	a = m.M
	if cB == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aC:
	ba = Fn6071(m, at)
	a = m.M
	if ba == 0 {
		goto G
	}
	n = ba
	goto C
ax:
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bd {
		goto H
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = be
	if be != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	if bc == 0 {
		goto aD
	}
	V = 0
	z = 116
	k = Fn6042(m, x, j)
	a = m.M
	if k != 0 {
		goto aE
	}
	I = V
	J = 0
	K = z
	goto j
I:
	p = V
	q = c
	r = k
	s = 0
	t = z
	goto b
aD:
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	if bv <= 1073741823 {
		goto aF
	}
	g = j
	goto a
aE:
	bf = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[206])))
	au = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[210])))
	cD = *(*int32)(unsafe.Add(a, uint32(au)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cC, au, cD)
	a = m.M
	if H == 0 {
		goto aG
	}
	bg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bg {
		o = H
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bg + 1
	o = H
J:
	A = Fn6042(m, o, c)
	a = m.M
	if A != 0 {
		goto aH
	}
	p = o
	q = c
	r = k
	s = 0
	t = z
	goto b
aG:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto aI
	}
	cE = m.G11
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_GivenExceptionMatches(m, bh, cF)
	a = m.M
	if cG == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bi = Fn6071(m, au)
	a = m.M
	if bi == 0 {
		goto I
	}
	o = bi
	goto J
aH:
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bj {
		goto K
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bk
	if bk != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	f = Fn6070(m, k, A)
	a = m.M
	if f == 0 {
		p = V
		q = c
		r = k
		s = A
		t = z
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bl {
		goto L
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bm
	if bm != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	bn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bn {
		goto M
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bo
	if bo != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
M:
	bp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cH = m.G35
	cI = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[211])))
	if bp != cH {
		goto aJ
	}
	cJ = m.G5
	if W == cJ {
		goto aK
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(W)+8))
	c0 = *(*float64)(unsafe.Add(a, uint32(f)+8))
	cK = m.Env.PyFloat_FromDouble(m, base.F64_mul(cZ, c0))
	a = m.M
	i = cK
p:
	if i != 0 {
		goto aL
	}
	bq = 0
	p = f
	q = c
	r = bq
	s = bq
	t = z
	goto b
aJ:
	cM = m.G36
	if bp != cM {
		goto aM
	}
	cN = Fn6074(m, f, W)
	a = m.M
	i = cN
	goto p
aK:
	cL = Fn6073(m, f)
	a = m.M
	i = cL
	goto p
aM:
	cO = m.Env.PyNumber_Multiply(m, f, W)
	a = m.M
	i = cO
	goto p
aL:
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < br {
		goto N
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bs
	if bs != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	X = Fn6041(m, j, i)
	a = m.M
	if X == 0 {
		I = V
		J = i
		K = z
		goto j
	}
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		g = X
		goto a
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bu
	if bu != 0 {
		g = X
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = X
	goto a
aF:
	*(*int32)(unsafe.Add(a, uint32(j))) = bv + 1
	g = j
	goto a
}
func Fn6409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, bS, b, bT, T, U, aj, bU, ak, bV, k, G, bW, bX, bY, H int32
	var al, g, V, bZ, am, b0, an, b1, I, b2, b3, b4, ao, ap, b5, d int32
	var b6, aq, ar, l, b7, as, at, au, c, b8, av, aw, n, ax, ay, az int32
	var J, b9, o, aA, ca, K, W, aB, aC, aD, aE, z, s, aF, aG, aH int32
	var A, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, B, cb, X, p, cc, aR int32
	var Y, aS, Z, aT, cd, L, q, r, ce, aU, cf, aV, cg, ch, h, aW int32
	var aX, ci, aa, cj, C, aY, aZ, ck, cl, cm, ab, a0, t, a1, a2, a3 int32
	var cn, a4, co, ac, cp, D, a5, a6, cq, cr, cs, ad, a7, u, a8, a9 int32
	var ba, ct, cu, bb, v, bc, bd, be, bf, N, bg, bh, bi, bj, bk, bl int32
	var bm, cv, bn, cw, bo, cx, bp, w, bq, br, ae, af, x, E, e, bs int32
	var bt, bu, bv, cy, cz, cA, cB, cC, ag, bw, bx, cD, O, P, cE, cF int32
	var by, cG, cH, cI, cJ, y, bz, bA, bB, bC, cK, cL, ah, bD, bE, bF int32
	var bG, bH, cM, cN, i, Q, bI, bJ, j, R, bK, bL, bM, bN, bO, f int32
	var S, bP, bQ, bR, F int32
	var cO int64
	_, _ = bY, b4
	ai = 0
	bS = m.G0
	b = bS - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	bT = m.G1
	cO = *(*int64)(unsafe.Add(a, uint32(bT)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cO
	if l3 == ai {
		goto r
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto a
	}
	if T == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 73740
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 98896
	b2 = m.G10
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, I+98279, b)
	a = m.M
a:
	bR = m.G1
	Fn6214(m, bR+73708, 378, bR+2050)
	a = m.M
	F = 0
d:
	m.G0 = b + 80
	return F
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	if d != 0 {
		goto M
	}
	j = 0
e:
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if R == 0 {
		goto g
	}
	bK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bK {
		goto g
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bL
	if bL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
g:
	if j == 0 {
		goto h
	}
	bM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bM {
		goto h
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bN
	if bN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	bO = m.G1
	Fn6214(m, bO+73708, 380, bO+2050)
	a = m.M
	f = 0
b:
	S = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if S == 0 {
		F = f
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bP {
		F = f
		goto d
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bQ
	if bQ != 0 {
		F = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	F = f
	goto d
N:
	b5 = m.Env.PyObject_GetAttr(m, g, am)
	a = m.M
	d = b5
	goto t
O:
	if k == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	if ap != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
i:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	bZ = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[213])))
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	an = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if an == V {
		goto N
	}
	b1 = m.T0[an].(func(*base.Module, int32, int32) int32)(m, g, am)
	a = m.M
	d = b1
	goto t
r:
	if l2 != 1 {
		goto L
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < al {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = al + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	g = H
	goto i
s:
	bU = m.G1
	ak = 0
	bV = Fn6335(m, l3, l1+l2<<2, b+56, b+52, l2, T, bU+73740, ak)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bV < ak {
		goto O
	}
	if l2 != 0 {
		g = k
		goto i
	}
	if k != 0 {
		g = k
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 73740
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 98896
	bW = m.G10
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, G+98279, b+32)
	a = m.M
	goto a
K:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aj {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aj + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U
	goto s
M:
	b6 = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[214])))
	l = m.Env.X_PyType_Lookup(m, aq, ar)
	a = m.M
	if l == 0 {
		goto R
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	as = *(*int32)(unsafe.Add(a, uint32(b7)+136))
	if as != 0 {
		goto S
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		c = l
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = at + 1
	c = l
u:
	b8 = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[215])))
	n = m.Env.X_PyType_Lookup(m, av, aw)
	a = m.M
	if n == 0 {
		goto T
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+136))
	if ay != 0 {
		goto U
	}
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = az + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	o = n
	aA = ax
W:
	ca = m.G43
	if aA == ca {
		goto X
	}
	z = o
	s = 0
	aF = b + 60
	aG = -2147483648
Y:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	A = Fn6204(m, z, aF, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	if s == aH {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aI {
		goto j
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aJ
	if aJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aK {
		goto v
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aL
	if aL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM
	if A == aM {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto x
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	B = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(B)+92))
	X = cb
Z:
	p = *(*int32)(unsafe.Add(a, uint32(X)))
	if p == 0 {
		goto aa
	}
	cc = m.G5
	if p != cc {
		goto ab
	}
aa:
	aR = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aR != 0 {
		X = aR
		goto Z
	}
	Y = 0
	L = Y
	q = Y
	r = Y
ac:
	ce = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[216])))
	cf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if aV == 0 {
		goto ad
	}
	cg = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, g, aU)
	a = m.M
	h = cg
ae:
	aW = 0
	if h == aW {
		w = aW
		goto c
	}
	aX = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[217])))
	aa = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[218])))
	cj = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, ci, aa, cj)
	a = m.M
	if C == 0 {
		goto af
	}
	aY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aY {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aY + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	t = C
ah:
	a1 = Fn6361(m, h, t)
	a = m.M
	if 0 <= a1 {
		goto ai
	}
	w = t
c:
	Fn6185(m, h)
	a = m.M
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bq
	Fn6185(m, w)
	a = m.M
	br = m.G1
	Fn6214(m, br+73708, 381, br+2050)
	a = m.M
	Fn6345(m, B, b+76, b+72, b+68)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	E = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if E == bq {
		P = x
		goto l
	}
	e = Fn6211(m, c, E)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		goto y
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	bu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bu {
		goto z
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bv
	if bv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	if e == 0 {
		P = x
		goto l
	}
	cy = m.G31
	if e == cy {
		goto A
	}
	cz = m.G30
	if e == cz {
		goto A
	}
	cA = m.G5
	if e != cA {
		goto aj
	}
A:
	cB = m.G31
	ag = base.B2i32(e == cB)
ak:
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		goto B
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	if bx != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	if ag < 0 {
		P = x
		goto l
	}
	if ag != 0 {
		goto al
	}
	cD = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn6238(m, cD, ae, af, x)
	a = m.M
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	P = O
l:
	Fn6346(m, B, q, L, r)
	a = m.M
	i = P
f:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q == 0 {
		j = i
		goto e
	}
	bI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bI {
		j = i
		goto e
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bJ
	if bJ != 0 {
		j = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	j = i
	goto e
m:
	i = 0
	goto f
R:
	cM = m.G4
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	m.Env.PyErr_SetObject(m, cN, ar)
	a = m.M
	goto m
S:
	au = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, l, d, aq)
	a = m.M
	if au == 0 {
		goto m
	}
	c = au
	goto u
al:
	Fn6185(m, ae)
	a = m.M
	Fn6185(m, af)
	a = m.M
	Fn6185(m, x)
	a = m.M
	Fn6346(m, B, q, L, r)
	a = m.M
	bF = m.G5
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < bG {
		f = bF
		goto b
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = bG + 1
	f = bH
	goto b
k:
	ah = 0
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bD {
		i = ah
		goto f
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	if bE != 0 {
		i = ah
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = ah
	goto f
T:
	cK = m.G4
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	m.Env.PyErr_SetObject(m, cL, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto k
U:
	J = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, n, d, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	if J == 0 {
		goto k
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	o = J
	aA = b9
	goto W
X:
	K = *(*int32)(unsafe.Add(a, uint32(o)+8))
	W = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aB {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aB + 1
am:
	aC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aC {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aC + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto C
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	if aE != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	z = K
	s = W
	aF = b + 56
	aG = 1
	goto Y
ab:
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aS {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aS + 1
ao:
	Z = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aT {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aT + 1
ap:
	cd = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	L = p
	q = Z
	r = cd
	goto ac
ad:
	ch = m.Env.PyObject_GetAttr(m, g, aU)
	a = m.M
	h = ch
	goto ae
n:
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bz {
		goto D
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bA
	if bA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	if y == 0 {
		goto m
	}
	bB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bB {
		f = v
		goto b
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bC
	if bC != 0 {
		f = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	f = v
	goto b
aq:
	cE = m.G1
	cF = m.Env.Py_EnterRecursiveCall(m, cE+15237)
	a = m.M
	if cF != 0 {
		goto E
	}
	by = m.T0[bo].(func(*base.Module, int32, int32, int32) int32)(m, c, bn, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if by != 0 {
		y = by
		goto n
	}
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG != 0 {
		goto E
	}
	cH = m.G1
	cI = m.G12
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	m.Env.PyErr_SetString(m, cJ, cH+46857)
	a = m.M
E:
	y = 0
	goto n
F:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bp
	w = bp
	goto c
af:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto ar
	}
	ck = m.G11
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_GivenExceptionMatches(m, aZ, cl)
	a = m.M
	if cm == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ar:
	ab = Fn6217(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	a0 = 0
	if ab == a0 {
		w = a0
		goto c
	}
	t = ab
	goto ah
ai:
	a2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a2 {
		goto G
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a3
	if a3 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	cn = m.G31
	if a1 != 0 {
		v = cn
		goto H
	}
	a4 = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[217])))
	ac = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[219])))
	cp = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, co, ac, cp)
	a = m.M
	if D == 0 {
		goto as
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a5 + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	u = D
au:
	a8 = Fn6361(m, h, u)
	a = m.M
	if 0 <= a8 {
		goto av
	}
	w = u
	goto c
H:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bc {
		goto I
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bd
	if bd != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	be = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < be {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = be + 1
aw:
	bf = *(*int32)(unsafe.Add(a, uint32(B)+92))
	N = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = L
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bg
	if N == bg {
		goto o
	}
	bh = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bh {
		goto o
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bi
	if bi != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	if q == 0 {
		goto p
	}
	bj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bj {
		goto p
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bk
	if bk != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if r == 0 {
		goto q
	}
	bl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bl {
		goto q
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bm
	if bm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	cv = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[220])))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(cw)+64))
	if bo != 0 {
		goto aq
	}
	cx = m.Env.PyObject_Call(m, c, bn, int32(0))
	a = m.M
	y = cx
	goto n
as:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto ax
	}
	cq = m.G11
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_GivenExceptionMatches(m, a6, cr)
	a = m.M
	if cs == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	ad = Fn6217(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	a7 = 0
	if ad == a7 {
		w = a7
		goto c
	}
	u = ad
	goto au
av:
	a9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a9 {
		goto J
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ba
	if ba != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ct = m.G30
	cu = m.G31
	if a8 != 0 {
		goto ay
	}
	bb = ct
az:
	v = bb
	goto H
ay:
	bb = cu
	goto az
aj:
	cC = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	ag = cC
	goto ak
}
func Fn7150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cc, b, V, cd, C, ap, W, aq, X, ar, Y, as, Z, at, aa, ce int32
	var cf, ab, au, ac, av, ad, aw, ae, ax, D, cg, ch, ci, af, cj, ck int32
	var ay, az, ag, aA, ah, cl, aB, aC, ai, p, q, cm, cn, co, cp, aD int32
	var aE, cq, aj, aF, aG, aH, k, r, cr, aI, cs, aJ, ct, cu, l, aK int32
	var aL, aM, aN, aO, aP, aQ, cv, ak, cw, u, aR, aS, cx, cy, cz, aT int32
	var n, aU, aV, aW, aX, cA, aY, cB, aZ, cC, cD, s, a0, cE, cF, c int32
	var a1, a2, a3, a4, a5, cG, cH, a6, a7, E, a8, cI, a9, al, ba, bb int32
	var v, cJ, cK, cL, cM, bc, bd, be, cN, cO, cP, F, bf, am, bg, an int32
	var bh, bi, w, x, bj, bk, e, bl, bm, cQ, ao, g, y, cR, cS, bn int32
	var bo, bp, bq, br, f, o, cT, bs, bt, bu, bv, bw, bx, G, by, z int32
	var bz, bA, bB, bC, bD, bE, bF, bG, cU, bH, bI, cV, cW, cX, h, t int32
	var bJ, bK, bL, H, I, J, bM, bN, i, j, bO, bP, bQ, bR, bS, K int32
	var bT, d, L, bU, bV, N, bW, bX, O, bY, bZ, P, b0, b1, A, Q int32
	var cY, cZ, c0, R, b2, b3, S, b4, b5, T, b6, b7, U, b8, b9, ca int32
	var B int32
	var cb, c1, c2 int64
	_, _, _, _, _ = ci, cM, cP, cX, c0
	cc = m.G0
	b = cc - 160
	m.G0 = b
	cb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cb
	V = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cd
	c1 = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c2
	if l3 == 0 {
		goto t
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto e
	}
	if C == 0 {
		goto t
	}
	ap = l1 + l2<<2
	switch l2 {
	case 0:
		goto O
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D + 78436
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D + 24710
	cg = m.G10
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, D+98279, b+48)
	a = m.M
f:
	S = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if S == 0 {
		goto j
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b4 {
		goto j
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b5
	if b5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	T = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if T == 0 {
		goto k
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b6 {
		goto k
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b7
	if b7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
k:
	U = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if U == 0 {
		goto l
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b8 {
		goto l
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b9
	if b9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
l:
	ca = m.G1
	Fn6817(m, ca+78047, 512, ca+2180)
	a = m.M
	B = 0
g:
	m.G0 = b + 160
	return B
e:
	R = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if R == 0 {
		goto f
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b2 {
		goto f
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b3
	if b3 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 4
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q + 78436
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q + 24710
	cY = m.G10
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_Format(m, cZ, Q+98279, b+80)
	a = m.M
	goto e
R:
	A = q + 2
	goto b
S:
	A = q + 3
	goto b
h:
	cq = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cq != aj {
		goto T
	}
	aF = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aG {
		d = aF
		goto a
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG + 1
	d = aH
a:
	L = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if L == 0 {
		goto m
	}
	bU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bU {
		goto m
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bV
	if bV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
m:
	N = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if N == 0 {
		goto n
	}
	bW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bW {
		goto n
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bX
	if bX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
n:
	O = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if O == 0 {
		goto o
	}
	bY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bY {
		goto o
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bZ
	if bZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
o:
	P = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if P == 0 {
		B = d
		goto g
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b0 {
		B = d
		goto g
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b1
	if b1 != 0 {
		B = d
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	B = d
	goto g
x:
	ay = 0
	az = (ay - l2) & 3
	if az == ay {
		ai = l2
		goto U
	}
	ag = b + 144 + l2<<2
	aA = az
	ah = l2
V:
	cl = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cl == 0 {
		A = ah
		goto b
	}
	aB = ah + 1
	aC = aA + -1
	if aC != 0 {
		ag = ag + 4
		aA = aC
		ah = aB
		goto V
	}
	ai = aB
U:
	if uint32(l2+-1) < 3 {
		goto h
	}
	p = b + 144 + ai<<2
	q = ai
W:
	cm = *(*int32)(unsafe.Add(a, uint32(p)))
	if cm == 0 {
		A = q
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if cn != 0 {
		goto X
	}
	A = q + 1
	goto b
O:
	af = 0
	cj = m.G1
	ck = Fn7073(m, l3, ap, b+112, af, b+144, l2, C, cj+78436, af)
	a = m.M
	if ck < af {
		goto e
	}
	goto x
t:
	if l2 != 4 {
		goto Q
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < au {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = au + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < av {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = av + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aw {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aw + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ax {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ax + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ae
	goto h
u:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < at {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = at + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Z
	aa = 0
	ce = m.G1
	cf = Fn7073(m, l3, ap, b+112, aa, b+144, l2, C, ce+78436, aa)
	a = m.M
	if cf < aa {
		goto e
	}
	if 3 < uint32(l2) {
		goto h
	}
	goto x
v:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < as {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = as + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Y
	goto u
w:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ar {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ar + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = X
	goto v
P:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aq {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aq + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = W
	goto w
X:
	co = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if co == 0 {
		goto R
	}
	cp = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if cp == 0 {
		goto S
	}
	aD = 4
	aE = q + aD
	if aE != aD {
		p = p + 16
		q = aE
		goto W
	}
	goto h
T:
	k = *(*int32)(unsafe.Add(a, uint32(b)+152))
	r = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cr = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[224])))
	cs = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if aJ == 0 {
		goto ag
	}
	ct = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, r, aI)
	a = m.M
	l = ct
ah:
	if l != 0 {
		goto ai
	}
	K = 524
p:
	bT = m.G1
	Fn6817(m, bT+78047, K, bT+2180)
	a = m.M
	d = 0
	goto a
ag:
	cu = m.Env.PyObject_GetAttr(m, r, aI)
	a = m.M
	l = cu
	goto ah
ai:
	aK = m.Env.PyObject_IsSubclass(m, aj, l)
	a = m.M
	if aK != -1 {
		goto aj
	}
	h = l
	t = 524
c:
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bJ {
		goto y
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bK
	if bK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	bL = m.G1
	Fn6817(m, bL+78047, t, bL+2180)
	a = m.M
	d = 0
	goto a
d:
	if j == 0 {
		goto q
	}
	bO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bO {
		goto q
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bP
	if bP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	if i == 0 {
		goto r
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bQ {
		goto r
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bR
	if bR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	bS = m.G1
	Fn6817(m, bS+78047, 527, bS+2180)
	a = m.M
	d = 0
	goto a
z:
	bM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bM {
		i = I
		j = J
		goto d
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bN
	if bN != 0 {
		i = I
		j = J
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	i = I
	j = J
	goto d
aj:
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto A
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	if aK == 0 {
		goto ak
	}
	aN = m.G31
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < aO {
		d = aN
		goto a
	}
	aP = m.G31
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO + 1
	d = aP
	goto a
ak:
	aQ = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[225])))
	ak = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[226])))
	cw = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, cv, ak, cw)
	a = m.M
	if u == 0 {
		goto al
	}
	aR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aR {
		n = u
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aR + 1
	n = u
B:
	aU = m.Env.PyObject_IsSubclass(m, aj, n)
	a = m.M
	if aU != -1 {
		goto am
	}
	h = n
	t = 526
	goto c
al:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto C
	}
	cx = m.G11
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_GivenExceptionMatches(m, aS, cy)
	a = m.M
	if cz != 0 {
		goto an
	}
	K = 526
	goto p
C:
	aT = Fn6820(m, ak)
	a = m.M
	if aT != 0 {
		n = aT
		goto B
	}
	K = 526
	goto p
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
am:
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	if aU == 0 {
		goto ao
	}
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aX {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aX + 1
ap:
	cA = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[224])))
	cB = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if aZ == 0 {
		goto aq
	}
	cC = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, r, aY)
	a = m.M
	s = cC
ar:
	if s != 0 {
		goto as
	}
	a0 = 0
	H = k
	I = a0
	J = a0
	goto z
E:
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bE {
		goto F
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bF
	if bF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	bG = 0
	cU = Fn7152(m)
	a = m.M
	if cU != 0 {
		i = bG
		j = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bD
	bH = m.G1
	if g != 0 {
		goto at
	}
	bI = 24710
au:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bH + bI
	cV = m.G25
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, bH+49421, b+32)
	a = m.M
	i = bG
	j = g
	goto d
s:
	bz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bz {
		goto G
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bA
	if bA != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		d = z
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	if bC != 0 {
		d = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = z
	goto a
av:
	G = 0
	Fn6850(m, f, G, G, G)
	a = m.M
	by = m.G1
	Fn6817(m, by+78047, 530, by+2180)
	a = m.M
	z = G
	goto s
ao:
	bv = m.G30
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < bw {
		d = bv
		goto a
	}
	bx = m.G30
	*(*int32)(unsafe.Add(a, uint32(bx))) = bw + 1
	d = bx
	goto a
aq:
	cD = m.Env.PyObject_GetAttr(m, r, aY)
	a = m.M
	s = cD
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	c = m.Env.PyObject_VectorcallMethod(m, cF, b+112, int32(-2147483646), int32(0))
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a1 {
		goto H
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a2
	if a2 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a3 {
		goto I
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a4
	if a4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	if c == 0 {
		K = 527
		goto p
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cG = m.G21
	if a5 == cG {
		goto aw
	}
	cH = m.G20
	if a5 != cH {
		goto ax
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a6 != 2 {
		v = a6
		goto J
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a8 {
		a9 = a7
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a8 + 1
	cI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a9 = cI
ay:
	al = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(al)))
	if ba <= 1073741823 {
		an = al
		bh = ba
		bi = E
		goto K
	}
	w = al
	x = E
L:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		f = w
		o = x
		goto i
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk == 0 {
		bp = c
		bq = w
		br = x
		goto M
	}
	f = w
	o = x
i:
	cT = m.G5
	if f != cT {
		goto av
	}
	bs = m.G31
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < bt {
		z = bs
		goto s
	}
	bu = m.G31
	*(*int32)(unsafe.Add(a, uint32(bu))) = bt + 1
	z = bu
	goto s
M:
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	f = bq
	o = br
	goto i
ax:
	e = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e != 0 {
		goto az
	}
	h = c
	t = 527
	goto c
K:
	*(*int32)(unsafe.Add(a, uint32(an))) = bh + 1
	w = an
	x = bi
	goto L
aA:
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bf {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bf + 1
aB:
	am = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741824 <= bg {
		w = am
		x = F
		goto L
	}
	an = am
	bh = bg
	bi = F
	goto K
J:
	if v < 3 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cJ = m.G1
	cK = m.G25
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, cJ+98363, b)
	a = m.M
	h = c
	t = 527
	goto c
aw:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bb == 2 {
		goto aA
	}
	v = bb
	goto J
aC:
	bc = 527
	if v < 0 {
		h = c
		t = bc
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	bd = m.G1
	if v != 0 {
		goto aD
	}
	be = 24710
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bd + be
	cN = m.G25
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, bd+49421, b+16)
	a = m.M
	h = c
	t = bc
	goto c
aD:
	be = 98896
	goto aE
az:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto N
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(cQ)+112))
	g = m.T0[ao].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if g == 0 {
		bD = 0
		goto E
	}
	y = m.T0[ao].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if y == 0 {
		bD = 1
		goto E
	}
	cR = m.T0[ao].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	cS = Fn7151(m, cR)
	a = m.M
	if cS < 0 {
		H = y
		I = e
		J = g
		goto z
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bn {
		f = y
		o = g
		goto i
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bo
	if bo != 0 {
		f = y
		o = g
		goto i
	}
	bp = e
	bq = y
	br = g
	goto M
at:
	bI = 98896
	goto au
}
func Fn7299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, cm, b, aN, aO, au, av, aP, aw, aQ, ax, aR, ay, cn, co, aS int32
	var P, aT, Q, cp, az, cq, R, aU, aA, S, aV, T, aW, U, aX, I int32
	var cr, aY, aZ, cs, ct, cu, V, cv, cw, d, c, W, aB, e, X, cx int32
	var cy, w, a0, cz, a1, a2, a3, a4, cA, a5, cB, cC, cD, a6, cE, cF int32
	var a7, cG, a8, a9, ba, bb, p, bc, bd, cH, cI, aC, aD, be, bf, cJ int32
	var Y, Z, J, aE, aF, f, bg, bh, bi, aa, g, h, cK, ab, bj, bk int32
	var ac, bl, bm, bn, cL, cM, x, K, bo, bp, aG, aH, bq, br, ad, i int32
	var q, ae, bs, y, bt, bu, bv, bw, bx, by, cN, cO, z, L, bz, bA int32
	var aI, aJ, bB, bC, j, af, r, ag, bD, A, bE, bF, bG, bH, cP, bI int32
	var bJ, bK, bL, bM, bN, bO, bP, B, C, D, E, F, bQ, bR, aK, aL int32
	var bS, bT, bU, bV, s, t, u, v, ah, bW, bX, G, H, k, N, ai int32
	var bY, bZ, b0, b1, b2, cQ, aj, aM, ak, al, b3, l, n, o, b4, b5 int32
	var b6, b7, am, b8, b9, an, ca, cb, ao, cc, cd, ce, ap, cR, cS, cT int32
	var aq, cf, cg, ar, ch, ci, as, cj, ck, cl, O int32
	var cU, cV int64
	_, _, _, _ = cr, cu, cD, cT
	at = 0
	cm = m.G0
	b = cm - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	aN = m.G1
	cU = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cV
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == at {
		goto x
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au < 0 {
		goto g
	}
	if au == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 14845
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 24710
	cr = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto S
	}
	aY = I + 5792
T:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	if l2 < 2 {
		goto U
	}
	aZ = 3
V:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aZ
	cs = m.G10
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, I+98279, b)
	a = m.M
a:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ar == 0 {
		goto h
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ch {
		goto h
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ci
	if ci != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
h:
	as = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if as == 0 {
		goto i
	}
	cj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cj {
		goto i
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ck
	if ck != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
i:
	cl = m.G1
	Fn7225(m, cl+14840, 197, cl+772)
	a = m.M
	O = 0
b:
	m.G0 = b + 128
	return O
g:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aq == 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cf {
		goto a
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cg
	if cg != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap + 14845
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap + 24710
	cR = m.G10
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, ap+98279, b+48)
	a = m.M
	goto g
C:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aB
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto W
	}
	bT = aB
	bU = 198
X:
	bV = 0
	s = bT
	t = bV
	u = bV
	v = bU
j:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ah == 0 {
		G = s
		H = t
		k = u
		N = v
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bW {
		G = s
		H = t
		k = u
		N = v
		goto c
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bX
	if bX != 0 {
		G = s
		H = t
		k = u
		N = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	G = s
	H = t
	k = u
	N = v
c:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ai == 0 {
		goto k
	}
	bY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bY {
		goto k
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bZ
	if bZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
k:
	if k == 0 {
		goto l
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b0 {
		goto l
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b1
	if b1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	b2 = m.G1
	Fn7225(m, b2+14840, N, b2+772)
	a = m.M
	if e != 0 {
		goto Y
	}
	l = G
	n = H
	o = 0
d:
	if l == 0 {
		goto m
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b4 {
		goto m
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b5
	if b5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if n == 0 {
		goto n
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b6 {
		goto n
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b7
	if b7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	am = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if am == 0 {
		goto o
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < b8 {
		goto o
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = b9
	if b9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
o:
	an = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if an == 0 {
		goto p
	}
	ca = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ca {
		goto p
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cb
	if cb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
p:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ao == 0 {
		O = o
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cc {
		O = o
		goto b
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cd
	if cd != 0 {
		O = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	O = o
	goto b
e:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	d = cw
	c = V
	W = cv
	goto C
x:
	switch l2 + -2 {
	case 0:
		aA = at
		goto D
	case 1:
		goto Z
	default:
		goto R
	}
y:
	ay = 0
	cn = m.G1
	co = Fn7273(m, l3, l1+l2<<2, b+80, ay, b+104, l2, au, cn+14845, ay)
	a = m.M
	if co < ay {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aS != 0 {
		Q = aS
		goto aa
	}
	P = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aT {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aT + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = P
	Q = P
aa:
	if 1 < uint32(l2) {
		V = Q
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b+104+l2<<2)))
	if cp == 0 {
		ce = l2
		goto B
	}
	az = l2 + 1
	if az == 2 {
		V = Q
		goto e
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b+104+az<<2)))
	if cq == 0 {
		ce = az
		goto B
	}
	V = Q
	goto e
z:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aR {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aR + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	goto y
A:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aQ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aQ + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	goto z
Q:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aP {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aP + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	goto A
D:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aV {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aV + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aW {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aW + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	if aA != 0 {
		d = T
		c = aA
		W = S
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aX {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aX + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	V = U
	goto e
Z:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aU {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aU + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	aA = R
	goto D
S:
	aY = I + 6863
	goto T
U:
	aZ = 2
	goto V
E:
	if 1073741823 < aM {
		l = aj
		n = ak
		o = al
		goto d
	}
	b3 = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b3
	if b3 != 0 {
		l = aj
		n = ak
		o = al
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = aj
	n = ak
	o = al
	goto d
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[230])))
	w = Fn7227(m, cy, b+84, -2147483647, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = X
	if w != 0 {
		goto aj
	}
	aK = X
	aL = 199
F:
	bS = 0
	G = bS
	H = bS
	k = aK
	N = aL
	goto c
aj:
	a0 = 0
	cz = m.Env.PyObject_SetItem(m, W, w, e)
	a = m.M
	if a0 <= cz {
		goto ak
	}
	a1 = 0
	B = a0
	C = w
	D = a1
	E = a1
	F = 199
q:
	bQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bQ {
		s = B
		t = D
		u = E
		v = F
		goto j
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bR
	if bR != 0 {
		s = B
		t = D
		u = E
		v = F
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	s = B
	t = D
	u = E
	v = F
	goto j
ak:
	a2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a2 {
		goto G
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a3
	if a3 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
G:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a4
	cA = m.G5
	if d == cA {
		a5 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = a5 + 20833
		cB = m.G4
		cC = *(*int32)(unsafe.Add(a, uint32(cB)))
		cD = m.Env.PyErr_Format(m, cC, a5+98539, b+32)
		a = m.M
		bT = a4
		bU = 200
		goto X
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cE = m.G9
	cF = m.G1
	if a6 == cE {
		goto al
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[231])))
	cG = m.G28
	if a6 != cG {
		goto am
	}
al:
	a8 = m.Env.PyDict_Size(m, d)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a9 <= 1073741823 {
		goto an
	}
	J = d
	aE = a8
	aF = 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	if J != 0 {
		f = J
		bg = aE
		bh = aF
		goto I
	}
	aK = 0
	aL = 200
	goto F
I:
	bi = b + 84
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aa
	g = aa
	h = aa
ao:
	cK = Fn7300(m, f, bg, b+120, b+124, b+116, bh)
	a = m.M
	switch cK + 1 {
	case 0:
		B = g
		C = f
		D = h
		E = aa
		F = 200
		goto q
	case 1:
		goto ap
	default:
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if g == 0 {
		goto r
	}
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bj {
		goto r
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bk
	if bk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if h == 0 {
		goto s
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		goto s
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bn + 1
aq:
	cL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cM = m.G43
	if cL == cM {
		goto ar
	}
	ad = -2147483646
	i = 0
	q = c
	ae = bi
t:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	bs = 0
	y = Fn7227(m, q, ae, ad, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = y
	if i == bs {
		goto u
	}
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		goto u
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bu
	if bu != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bv {
		goto J
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bw
	if bw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	bx = 201
	if y == 0 {
		goto K
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = by + 1
as:
	cN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cO = m.G43
	if cN == cO {
		goto at
	}
	j = 0
	af = -2147483646
	r = c
	ag = bi
v:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	bD = 0
	A = Fn7227(m, r, ag, af, bD)
	a = m.M
	if j == bD {
		goto w
	}
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bE {
		goto w
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bF
	if bF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bG {
		goto L
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bH
	if bH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	if A == 0 {
		goto K
	}
	cP = m.Env.PyDict_SetItem(m, e, A, y)
	a = m.M
	if 0 <= cP {
		goto au
	}
	B = ab
	C = f
	D = ac
	E = A
	F = bx
	goto q
M:
	f = p
	bg = 0
	bh = bb
	goto I
am:
	if a7 == 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	bb = 0
	p = m.Env.PyObject_VectorcallMethod(m, a7, b+80, int32(-2147483647), bb)
	a = m.M
	if p != 0 {
		goto aw
	}
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bc
	aK = bc
	aL = 200
	goto F
an:
	ba = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9 + ba
	J = d
	aE = a8
	aF = ba
	goto H
f:
	J = Y
	aE = Z
	aF = 0
	goto H
av:
	cJ = m.Env.PyObject_GetIter(m, d)
	a = m.M
	Y = cJ
	Z = 0
	goto f
aw:
	bd = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cH = m.G21
	if bd == cH {
		goto M
	}
	cI = m.G20
	if bd == cI {
		goto M
	}
	aC = m.Env.PyObject_GetIter(m, p)
	a = m.M
	aD = 0
	be = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < be {
		Y = aC
		Z = aD
		goto f
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bf
	if bf != 0 {
		Y = aC
		Z = aD
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	Y = aC
	Z = aD
	goto f
K:
	B = ab
	C = f
	D = ac
	E = 0
	F = bx
	goto q
ap:
	bM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bM {
		goto N
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bN
	if bN != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	if bO <= 1073741823 {
		goto ax
	}
	l = g
	n = h
	o = e
	goto d
ar:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = x
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bo {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bo + 1
ay:
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bp {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bp + 1
az:
	aG = 3
	aH = b + 80
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		ad = aG
		i = x
		q = K
		ae = aH
		goto t
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	if br != 0 {
		ad = aG
		i = x
		q = K
		ae = aH
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ad = aG
	i = x
	q = K
	ae = aH
	goto t
at:
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = z
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bz {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bz + 1
aA:
	bA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bA {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bA + 1
aB:
	aI = 3
	aJ = b + 80
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		j = z
		af = aI
		r = L
		ag = aJ
		goto v
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bC
	if bC != 0 {
		j = z
		af = aI
		r = L
		ag = aJ
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = z
	af = aI
	r = L
	ag = aJ
	goto v
au:
	bI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bI {
		goto O
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bJ
	if bJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
O:
	bK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bK {
		goto P
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bL
	if bL != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	g = ab
	h = ac
	goto ao
ax:
	bP = bO + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bP
	aj = g
	aM = bP
	ak = h
	al = e
	goto E
Y:
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = G
	aM = cQ
	ak = H
	al = 0
	goto E
}
func Fn8611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bI, b, af, bJ, B, ag, R, ah, S, ai, T, bK, bL, U, aj, V int32
	var ak, C, bM, bN, bO, W, bP, bQ, al, X, Y, am, bR, an, ao, Z int32
	var r, s, bS, bT, bU, bV, ap, e, g, aq, ar, bW, as, bX, at, bY int32
	var bZ, k, b0, au, b1, av, aa, b2, b3, aw, b4, b5, b6, b7, ax, t int32
	var ay, az, f, aA, aB, aC, aD, b8, aE, b9, aF, ca, cb, h, cc, aG int32
	var cd, aH, ce, cf, aI, cg, ch, ci, cj, aJ, u, aK, aL, c, aM, aN int32
	var aO, aP, ck, cl, d, aQ, cm, D, cn, co, cp, aR, cq, aS, aT, cr int32
	var cs, ct, cu, aU, aV, cv, aW, aX, cw, aY, cx, aZ, cy, a0, cz, cA int32
	var cB, cC, cD, cE, cF, cG, cH, cI, ab, cJ, a1, cK, a2, a3, a4, cL int32
	var a5, a6, cM, cN, a7, cO, a8, a9, cP, cQ, ba, cR, bb, bc, bd, cS int32
	var cT, be, bf, cU, bg, cV, bh, cW, bi, cX, cY, cZ, c0, c1, c2, c3 int32
	var c4, c5, c6, i, E, c7, F, G, ac, bj, H, I, J, bk, bl, K int32
	var v, w, x, y, bm, bn, bo, bp, bq, br, o, p, q, bs, j, l int32
	var n, bt, bu, bv, bw, L, bx, by, N, bz, bA, z, O, c8, c9, da int32
	var P, bB, bC, Q, bD, bE, bF, A int32
	var db int64
	var dc, dd, bG, ad, de, bH, ae, df float64
	_, _, _, _ = bO, cH, c5, da
	bI = m.G0
	b = bI - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	af = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bJ
	db = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = db
	if l3 == 0 {
		goto v
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto e
	}
	if B == 0 {
		goto v
	}
	ag = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto w
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 74658
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 24710
	bM = m.G10
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, C+98279, b+32)
	a = m.M
f:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Q == 0 {
		goto m
	}
	bD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bD {
		goto m
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bE
	if bE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
m:
	bF = m.G1
	Fn8517(m, bF+74640, 103, bF+2022)
	a = m.M
	A = 0
g:
	m.G0 = b + 112
	return A
e:
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if P == 0 {
		goto f
	}
	bB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bB {
		goto f
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bC
	if bC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O + 74658
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O + 24710
	c8 = m.G10
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, O+98279, b+64)
	a = m.M
	goto e
P:
	z = r + 2
	goto d
Q:
	z = r + 3
	goto d
h:
	e = *(*int32)(unsafe.Add(a, uint32(b)+108))
	g = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aq + 1
R:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ar + 1
S:
	bW = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[234])))
	bX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if at == 0 {
		goto T
	}
	bY = m.T0[at].(func(*base.Module, int32, int32) int32)(m, g, as)
	a = m.M
	k = bY
U:
	if k != 0 {
		goto V
	}
	o = e
	p = g
	q = 104
b:
	bs = m.G1
	Fn8517(m, bs+74640, q, bs+2022)
	a = m.M
	j = 0
	l = o
	n = p
c:
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bt {
		goto x
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bu
	if bu != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	bv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bv {
		goto y
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bw
	if bw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	L = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if L == 0 {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bx {
		goto n
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = by
	if by != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
n:
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if N == 0 {
		A = j
		goto g
	}
	bz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bz {
		A = j
		goto g
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bA
	if bA != 0 {
		A = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	A = j
	goto g
z:
	al = (2 - l2) & 3
	if al == 0 {
		Z = l2
		goto W
	}
	X = l2
	Y = b + 104 + l2<<2
	am = al
X:
	bR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bR == 0 {
		z = X
		goto d
	}
	an = X + 1
	ao = am + -1
	if ao != 0 {
		X = an
		Y = Y + 4
		am = ao
		goto X
	}
	Z = an
W:
	if uint32(l2+1) < 3 {
		goto h
	}
	r = Z
	s = b + 104 + Z<<2
Y:
	bS = *(*int32)(unsafe.Add(a, uint32(s)))
	if bS == 0 {
		z = r
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if bT != 0 {
		goto Z
	}
	z = r + 1
	goto d
M:
	W = 0
	bP = m.G1
	bQ = Fn8592(m, l3, ag, b+88, W, b+104, l2, B, bP+74658, W)
	a = m.M
	if bQ < W {
		goto e
	}
	goto z
v:
	if l2 != 2 {
		goto O
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aj {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aj + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ak {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ak + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	goto h
w:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ai {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ai + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	T = 0
	bK = m.G1
	bL = Fn8592(m, l3, ag, b+88, T, b+104, l2, B, bK+74658, T)
	a = m.M
	if bL < T {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto z
N:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ah {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ah + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	goto w
Z:
	bU = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if bU == 0 {
		goto P
	}
	bV = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if bV == 0 {
		goto Q
	}
	ap = r + 4
	if ap != 2 {
		r = ap
		s = s + 16
		goto Y
	}
	goto h
T:
	bZ = m.Env.PyObject_GetAttr(m, g, as)
	a = m.M
	k = bZ
	goto U
V:
	b0 = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[235])))
	b1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	av = *(*int32)(unsafe.Add(a, uint32(b1)+64))
	if av == 0 {
		goto ae
	}
	aa = 104
	b2 = m.G1
	b3 = m.Env.Py_EnterRecursiveCall(m, b2+15237)
	a = m.M
	if b3 != 0 {
		K = aa
		goto o
	}
	aw = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, k, au, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aw != 0 {
		t = aw
		goto A
	}
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 != 0 {
		K = aa
		goto o
	}
	b5 = m.G1
	b6 = m.G12
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	m.Env.PyErr_SetString(m, b7, b5+46857)
	a = m.M
	K = aa
o:
	v = e
	w = k
	x = g
	y = K
p:
	bm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bm {
		o = v
		p = x
		q = y
		goto b
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bn
	if bn != 0 {
		o = v
		p = x
		q = y
		goto b
	}
	bo = v
	bp = w
	bq = x
	br = y
af:
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	o = bo
	p = bq
	q = br
	goto b
A:
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ay {
		goto B
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = az
	if az != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	f = Fn8612(m, t, 0)
	a = m.M
	if f != 0 {
		goto ag
	}
	H = t
	I = g
	J = 104
ah:
	bk = *(*int32)(unsafe.Add(a, uint32(H)))
	if bk <= 1073741823 {
		goto ai
	}
	o = e
	p = I
	q = J
	goto b
ae:
	ax = m.Env.PyObject_Call(m, k, au, int32(0))
	a = m.M
	if ax != 0 {
		t = ax
		goto A
	}
	K = 104
	goto o
ag:
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aA {
		goto C
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aB
	if aB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto D
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	b8 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[236])))
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if aF == 0 {
		goto aj
	}
	ca = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, e, aE)
	a = m.M
	h = ca
ak:
	if h != 0 {
		goto al
	}
	o = e
	p = f
	q = 105
	goto b
aj:
	cb = m.Env.PyObject_GetAttr(m, e, aE)
	a = m.M
	h = cb
	goto ak
al:
	cc = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[235])))
	cd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cd)+64))
	if aH == 0 {
		goto am
	}
	ce = m.G1
	cf = m.Env.Py_EnterRecursiveCall(m, ce+15237)
	a = m.M
	if cf != 0 {
		goto E
	}
	aI = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, h, aG, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aI != 0 {
		u = aI
		goto F
	}
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg != 0 {
		goto E
	}
	ch = m.G1
	ci = m.G12
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	m.Env.PyErr_SetString(m, cj, ch+46857)
	a = m.M
E:
	v = e
	w = h
	x = f
	y = 105
	goto p
F:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto G
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	c = Fn8612(m, u, 1)
	a = m.M
	if c != 0 {
		goto an
	}
	H = u
	I = f
	J = 105
	goto ah
am:
	aJ = m.Env.PyObject_Call(m, h, aG, int32(0))
	a = m.M
	if aJ != 0 {
		u = aJ
		goto F
	}
	v = e
	w = h
	x = f
	y = 105
	goto p
an:
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aM {
		goto H
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aN
	if aN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aO {
		goto I
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[237])))
	d = m.Env.PyNumber_Add(m, f, cl)
	a = m.M
	if d == 0 {
		o = c
		p = f
		q = 106
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cm = m.G35
	if aQ != cm {
		goto ao
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cn = m.G35
	if D != cn {
		goto ap
	}
	dc = *(*float64)(unsafe.Add(a, uint32(c)+8))
	dd = *(*float64)(unsafe.Add(a, uint32(d)+8))
	co = m.Env.PyFloat_FromDouble(m, base.F64_add(dc, dd))
	a = m.M
	i = co
a:
	if i != 0 {
		E = i
		goto i
	}
j:
	v = c
	w = d
	x = f
	y = 106
	goto p
J:
	if 1073741823 < ac {
		j = G
		l = c
		n = f
		goto c
	}
	bj = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	if bj != 0 {
		j = G
		l = c
		n = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = G
	l = c
	n = f
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	G = d
	ac = F
	goto J
i:
	c7 = *(*int32)(unsafe.Add(a, uint32(d)))
	G = E
	ac = c7
	goto J
ao:
	cI = m.G36
	if aQ != cI {
		goto aq
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cJ = m.G36
	if ab != cJ {
		goto ar
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(a1) {
		goto as
	}
	cK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a2 = cK * (1 - a1&3)
	if a2 != 0 {
		goto at
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a3 < 1073741824 {
		bd = a3
		goto K
	}
	E = c
	goto i
ap:
	cp = m.G36
	if D != cp {
		goto au
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aR) {
		goto av
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = cq * (1 - aR&3)
	if aS != 0 {
		goto aw
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if aT <= 1073741823 {
		goto ax
	}
	j = d
	l = c
	n = f
	goto c
au:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(D)+87)))
	if ct&1 == 0 {
		goto r
	}
	cu = m.G35
	aU = *(*int32)(unsafe.Add(a, uint32(cu)+48))
	if aU == 0 {
		goto r
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV == 0 {
		goto r
	}
	cv = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	i = cv
	goto a
s:
	de = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cs = m.Env.PyFloat_FromDouble(m, base.F64_add(ad, de))
	a = m.M
	i = cs
	goto a
aw:
	ad = base.F64_convert_i32_s(aS)
	goto s
av:
	bG = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(bG, float64(-1)) != 0 {
		ad = bG
		goto s
	}
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		ad = float64(-1)
		goto s
	}
	goto j
ax:
	F = aT + 1
	goto q
r:
	aW = *(*int32)(unsafe.Add(a, uint32(D)+48))
	if aW == 0 {
		goto k
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if aX == 0 {
		goto k
	}
	cw = m.G41
	aY = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if cw != aY {
		i = aY
		goto a
	}
	cx = m.G41
	aZ = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < aZ {
		goto k
	}
	cy = m.G41
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = a0
	if a0 != 0 {
		goto k
	}
	cz = m.G41
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 43
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cB
	cE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 88
	cF = m.G10
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, cE+98679, b)
	a = m.M
	goto j
aq:
	c6 = m.Env.PyNumber_Add(m, d, c)
	a = m.M
	i = c6
	goto a
t:
	be = *(*int32)(unsafe.Add(a, uint32(ab)+48))
	if be == 0 {
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	if bf == 0 {
		goto l
	}
	cU = m.G41
	bg = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if cU != bg {
		i = bg
		goto a
	}
	cV = m.G41
	bh = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < bh {
		goto l
	}
	cW = m.G41
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = bi
	if bi != 0 {
		goto l
	}
	cX = m.G41
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 43
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cZ
	c2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 88
	c3 = m.G10
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, c2+98679, b+16)
	a = m.M
	goto j
u:
	df = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cT = m.Env.PyFloat_FromDouble(m, base.F64_add(ae, df))
	a = m.M
	i = cT
	goto a
ay:
	ae = base.F64_convert_i32_s(bb)
	goto u
az:
	bH = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(bH, float64(-1)) != 0 {
		ae = bH
		goto u
	}
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == 0 {
		ae = float64(-1)
		goto u
	}
	goto j
K:
	*(*int32)(unsafe.Add(a, uint32(c))) = bd + 1
	E = c
	goto i
ar:
	cQ = m.G35
	if ab != cQ {
		goto t
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(ba) {
		goto az
	}
	cR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bb = cR * (1 - ba&3)
	if bb != 0 {
		goto ay
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= bc {
		E = c
		goto i
	}
	bd = bc
	goto K
L:
	cO = m.G36
	a8 = *(*int32)(unsafe.Add(a, uint32(cO)+48))
	if a8 == 0 {
		goto t
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if a9 == 0 {
		goto t
	}
	cP = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	i = cP
	goto a
as:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cN&1 == 0 {
		goto L
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a7 <= 1073741823 {
		goto aA
	}
	j = d
	l = c
	n = f
	goto c
at:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(a4) {
		goto L
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a5 = cL * (1 - a4&3)
	if a5 != 0 {
		goto aB
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a6 <= 1073741823 {
		goto aC
	}
	j = d
	l = c
	n = f
	goto c
aB:
	cM = m.Env.PyLong_FromSsize_t(m, a5+a2)
	a = m.M
	i = cM
	goto a
aC:
	F = a6 + 1
	goto q
aA:
	F = a7 + 1
	goto q
ai:
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bl
	if bl != 0 {
		o = e
		p = I
		q = J
		goto b
	}
	bo = e
	bp = H
	bq = I
	br = J
	goto af
}
func Fn9198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, ca, b, cb, ag, ah, az, cc, cd, u, O, ce, cf, cg, P, aA int32
	var e, ch, aB, ci, aC, cj, Q, ck, cl, cm, aD, aE, cn, h, co, cp int32
	var cq, cr, aF, aG, aH, aI, aJ, cs, R, ct, aK, cu, cv, i, cw, cx int32
	var cy, cz, aL, aM, cA, aN, cB, cC, j, aO, aP, S, cD, cE, d, aQ int32
	var ai, aR, aS, aT, cF, aU, cG, aV, cH, cI, B, aW, aX, cJ, cK, g int32
	var aY, aZ, a0, cL, cM, a1, a2, a3, a4, a5, T, cN, a6, cO, U, aj int32
	var V, W, a7, X, c, D, v, o, cP, cQ, a8, cR, ak, a9, al, ba int32
	var am, bb, an, bc, bd, cS, cT, cU, be, bf, bg, bh, bi, f, bj, bk int32
	var bl, cV, cW, E, F, bm, bn, ao, ap, bo, bp, Y, p, w, Z, l int32
	var bq, br, bs, bt, cX, cY, cZ, c0, bu, bv, bw, bx, c1, by, c2, bz int32
	var c3, c4, k, bA, bB, c5, c6, aa, bC, aq, bD, bE, bF, bG, bH, c7 int32
	var ar, bI, c8, c9, bJ, bK, bL, bM, bN, bO, da, as, bP, db, dc, bQ int32
	var dd, at, de, G, bR, bS, df, dg, dh, bT, ab, bU, bV, bW, bX, bY int32
	var H, C, I, J, K, bZ, b0, x, y, z, A, b1, b2, q, r, s int32
	var b3, au, av, ac, di, aw, ad, ae, ax, b4, t, L, b5, b6, n, af int32
	var b7, b8, b9, N int32
	var dj int64
	_, _ = cg, cm
	ay = 0
	ca = m.G0
	b = ca - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ay
	cb = m.G1
	dj = *(*int64)(unsafe.Add(a, uint32(cb)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dj
	if l3 == ay {
		goto r
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag < 0 {
		goto b
	}
	if ag == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 64883
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 98896
	ck = m.G10
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, Q+98279, b)
	a = m.M
b:
	b9 = m.G1
	Fn9098(m, b9+64850, 79, b9+1671)
	a = m.M
	N = 0
e:
	m.G0 = b + 64
	return N
t:
	if h != 0 {
		goto N
	}
	ab = 80
i:
	bU = 0
	q = ab
	r = bU
	s = bU
a:
	b3 = m.G1
	Fn9098(m, b3+64850, q, b3+1671)
	a = m.M
	au = r
	av = 0
	ac = s
O:
	if ac == 0 {
		t = au
		L = av
		goto f
	}
	di = *(*int32)(unsafe.Add(a, uint32(ac)))
	aw = di
	ad = au
	ae = av
	ax = ac
P:
	if 1073741823 < aw {
		t = ad
		L = ae
		goto f
	}
	b4 = aw + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = b4
	if b4 != 0 {
		t = ad
		L = ae
		goto f
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	t = ad
	L = ae
f:
	if t == 0 {
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b5 {
		goto j
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b6
	if b6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	n = L
c:
	af = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if af == 0 {
		N = n
		goto e
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b7 {
		N = n
		goto e
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = b8
	if b8 != 0 {
		N = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	N = n
	goto e
Q:
	cn = m.Env.PyObject_GetAttr(m, e, aB)
	a = m.M
	h = cn
	goto t
R:
	if u == 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
k:
	ch = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[239])))
	ci = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if aC == 0 {
		goto Q
	}
	cj = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, e, aB)
	a = m.M
	h = cj
	goto t
r:
	if l2 != 1 {
		goto M
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aA {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aA + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	e = P
	goto k
s:
	cc = m.G1
	cd = Fn9184(m, l3, l1+l2<<2, b+56, b+52, l2, ag, cc+64883)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cd < 0 {
		goto R
	}
	if l2 != 0 {
		e = u
		goto k
	}
	if u != 0 {
		e = u
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 64883
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 98896
	ce = m.G10
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, O+98279, b+32)
	a = m.M
	goto b
L:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < az {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = az + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	goto s
d:
	b1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b1 {
		q = x
		r = y
		s = A
		goto a
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b2
	if b2 != 0 {
		q = x
		r = y
		s = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	q = x
	r = y
	s = A
	goto a
g:
	bZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bZ {
		goto u
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b0
	if b0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
u:
	if J == 0 {
		q = H
		r = I
		s = K
		goto a
	}
	x = H
	y = I
	z = J
	A = K
	goto d
v:
	bY = 0
	H = bV
	C = bW
	I = bY
	J = bY
	K = bX
	goto g
N:
	co = m.G31
	if h == co {
		goto w
	}
	cp = m.G30
	if h == cp {
		goto w
	}
	cq = m.G5
	if h != cq {
		goto U
	}
w:
	cr = m.G31
	aH = base.B2i32(h == cr)
V:
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	cs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	R = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if aH != 0 {
		goto W
	}
	ct = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[240])))
	if R == 0 {
		goto X
	}
	cu = m.T0[R].(func(*base.Module, int32, int32) int32)(m, e, aK)
	a = m.M
	i = cu
Y:
	if i != 0 {
		goto Z
	}
	ab = 81
	goto i
U:
	aF = 0
	aG = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if aF <= aG {
		aH = aG
		goto V
	}
	bV = 80
	bW = h
	bX = aF
	goto v
y:
	bN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bN {
		goto z
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bO
	if bO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	if bM == 0 {
		goto aa
	}
	da = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[241])))
	bP = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bP {
		n = as
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bP + 1
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[241])))
	n = dc
	goto c
W:
	cA = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[239])))
	if R == 0 {
		goto ab
	}
	cB = m.T0[R].(func(*base.Module, int32, int32) int32)(m, e, aN)
	a = m.M
	j = cB
ac:
	aO = 86
	if j == 0 {
		ab = aO
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aP + 1
ad:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	d = m.Env.PyObject_VectorcallMethod(m, cE, b+56, int32(-2147483647), S)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		goto l
	}
	ai = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	if ai != 0 {
		aS = ai
		goto ae
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		goto l
	}
	aS = aR
ae:
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	if aT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if d != 0 {
		goto af
	}
	q = aO
	r = S
	s = 0
	goto a
X:
	cv = m.Env.PyObject_GetAttr(m, e, aK)
	a = m.M
	i = cv
	goto Y
Z:
	cw = m.G31
	if i == cw {
		goto A
	}
	cx = m.G30
	if i == cx {
		goto A
	}
	cy = m.G5
	if i != cy {
		goto ag
	}
A:
	cz = m.G31
	bM = base.B2i32(i == cz)
	goto y
ag:
	aL = 0
	aM = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if aL <= aM {
		bM = aM
		goto y
	}
	bV = 81
	bW = i
	bX = aL
	goto v
ab:
	cC = m.Env.PyObject_GetAttr(m, e, aN)
	a = m.M
	j = cC
	goto ac
af:
	cF = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[243])))
	cG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if aV == 0 {
		goto ah
	}
	cH = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, e, aU)
	a = m.M
	B = cH
ai:
	aW = 90
	if B == 0 {
		q = aW
		r = S
		s = d
		goto a
	}
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aX
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	g = Fn9090(m, cK, b+60, -2147483647)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		goto B
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ
	if aZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	if g == 0 {
		q = aW
		r = aX
		s = d
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cL = m.G20
	if a0 == cL {
		goto aj
	}
	cM = m.G21
	if a0 != cM {
		goto ak
	}
aj:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a1 <= 1073741823 {
		goto al
	}
	X = 0
	c = g
	D = 0
m:
	v = X
	o = 0
am:
	if D != 0 {
		goto an
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cQ = m.G20
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cP != cQ {
		goto ao
	}
	if a8 <= v {
		goto h
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(cR+v<<2)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if a9 < 1073741824 {
		am = ak
		bb = a9
		goto C
	}
	an = ak
D:
	bi = v + 1
	f = an
ap:
	if o == 0 {
		goto n
	}
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bj {
		goto n
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bk
	if bk != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bl {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bl + 1
aq:
	cV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cW = m.G43
	if cV == cW {
		goto ar
	}
	Y = -2147483647
	p = 0
	w = f
	Z = b + 60
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	l = Fn9090(m, w, Z, Y)
	a = m.M
	if p == 0 {
		goto p
	}
	bq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bq {
		goto p
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = br
	if br != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	bs = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bs {
		goto E
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bt
	if bt != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	if l != 0 {
		goto as
	}
	x = 91
	y = f
	z = c
	A = d
	goto d
ah:
	cI = m.Env.PyObject_GetAttr(m, e, aU)
	a = m.M
	B = cI
	goto ai
F:
	if 1073741823 < aj {
		X = U
		c = V
		D = W
		goto m
	}
	a7 = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		X = U
		c = V
		D = W
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	X = U
	c = V
	D = W
	goto m
ak:
	a4 = 90
	a5 = 0
	T = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if T != 0 {
		goto at
	}
	H = a4
	C = g
	I = a5
	J = 0
	K = d
	goto g
al:
	a2 = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	a3 = 0
	U = a3
	aj = a2
	V = g
	W = a3
	goto F
at:
	cN = *(*int32)(unsafe.Add(a, uint32(T)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cN)+112))
	if a6 == 0 {
		H = a4
		C = g
		I = a5
		J = T
		K = d
		goto g
	}
	cO = *(*int32)(unsafe.Add(a, uint32(g)))
	U = -1
	aj = cO
	V = T
	W = a6
	goto F
au:
	c1 = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[239])))
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(c2)+72))
	if bz == 0 {
		goto av
	}
	c3 = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, e, by)
	a = m.M
	k = c3
aw:
	bA = 93
	if k != 0 {
		goto ax
	}
	x = bA
	y = f
	z = c
	A = d
	goto d
h:
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto G
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bf
	if bf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if bg <= 1073741823 {
		goto ay
	}
	t = o
	L = d
	goto f
an:
	bc = m.T0[D].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if bc != 0 {
		bi = v
		f = bc
		goto ap
	}
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto h
	}
	cS = m.G22
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = Fn9121(m, bd, cT)
	a = m.M
	if cU != 0 {
		goto az
	}
	x = 90
	y = o
	z = c
	A = d
	goto d
C:
	*(*int32)(unsafe.Add(a, uint32(am))) = bb + 1
	an = am
	goto D
ao:
	if a8 <= v {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+16+v<<2)))
	ba = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ba {
		an = al
		goto D
	}
	am = al
	bb = ba
	goto C
az:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
ay:
	bh = bg + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bh
	aw = bh
	ad = o
	ae = d
	ax = d
	goto P
ar:
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bm {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bm + 1
aA:
	bn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bn {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bn + 1
aB:
	ao = 2
	ap = b + 56
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		Y = ao
		p = F
		w = E
		Z = ap
		goto o
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	if bp != 0 {
		Y = ao
		p = F
		w = E
		Z = ap
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	Y = ao
	p = F
	w = E
	Z = ap
	goto o
as:
	cX = m.G31
	if l == cX {
		goto H
	}
	cY = m.G30
	if l == cY {
		goto H
	}
	cZ = m.G5
	if l != cZ {
		goto aC
	}
H:
	c0 = m.G31
	bv = base.B2i32(l == c0)
aD:
	bw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bw {
		goto I
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bx
	if bx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	if bv == 0 {
		v = bi
		o = f
		goto am
	}
	goto au
aC:
	bu = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= bu {
		bv = bu
		goto aD
	}
	H = 91
	C = l
	I = f
	J = c
	K = d
	goto g
av:
	c4 = m.Env.PyObject_GetAttr(m, e, by)
	a = m.M
	k = c4
	goto aw
ax:
	bB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bB {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bB + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	aa = m.Env.PyObject_VectorcallMethod(m, c6, b+56, int32(-2147483646), int32(0))
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bC {
		goto q
	}
	aq = bC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		bE = aq
		goto aF
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bD {
		goto q
	}
	bE = bD
aF:
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bF
	if bF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	if aa == 0 {
		x = bA
		y = f
		z = c
		A = d
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bG {
		goto J
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bH
	if bH != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
J:
	c7 = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[241])))
	bI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bI {
		bJ = ar
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bI + 1
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[241])))
	bJ = c9
aG:
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		goto K
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bL
	if bL != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	au = f
	av = bJ
	ac = d
	goto O
aa:
	bQ = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[246])))
	at = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[247])))
	de = *(*int32)(unsafe.Add(a, uint32(at)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dd, at, de)
	a = m.M
	if G == 0 {
		goto aH
	}
	bR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bR {
		n = G
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bR + 1
	n = G
	goto c
aH:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto aI
	}
	df = m.G11
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_GivenExceptionMatches(m, bS, dg)
	a = m.M
	if dh == 0 {
		goto aJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bT = Fn9101(m, at)
	a = m.M
	if bT != 0 {
		n = bT
		goto c
	}
aJ:
	ab = 83
	goto i
}
func Fn9216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, bJ, b, bK, Q, R, af, bL, bM, r, C, bN, bO, bP, D, ag int32
	var c, bQ, ah, bR, ai, bS, E, bT, bU, bV, aj, ak, bW, f, al, am int32
	var an, bX, bY, F, ao, S, ap, aq, ar, as, at, au, av, bZ, b0, G int32
	var aw, ax, ay, az, aA, aB, b1, b2, d, aC, aD, b3, b4, b5, aE, b6 int32
	var aF, b7, b8, g, aG, b9, ca, cb, cc, aH, aI, aJ, aK, T, cd, ce int32
	var aL, U, cf, cg, e, aM, aN, ch, y, ci, cj, V, ck, cl, cm, aO int32
	var n, cn, co, cp, cq, cr, W, aP, aQ, cs, z, aR, aS, aT, X, ct int32
	var cu, l, aU, aV, aW, cv, cw, cx, cy, aX, aY, aZ, a0, cz, a1, cA int32
	var a2, cB, cC, h, cD, cE, cF, cG, a3, a4, a5, a6, H, Y, cH, cI int32
	var o, cJ, a7, cK, a8, cL, cM, p, I, a9, cN, cO, Z, aa, ba, bb int32
	var bc, bd, ab, be, A, bf, s, bg, bh, cP, bi, cQ, bj, cR, cS, i int32
	var bk, bl, cT, cU, J, bm, ac, bn, bo, bp, bq, br, t, bs, bt, bu int32
	var bv, u, v, bw, bx, by, bz, bA, K, j, k, bB, cV, ad, L, N int32
	var bC, w, x, bD, bE, O, bF, q, P, bG, bH, bI, B int32
	var cW int64
	_, _ = bP, bV
	ae = 0
	bJ = m.G0
	b = bJ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	bK = m.G1
	cW = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cW
	if l3 == ae {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto b
	}
	if Q == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 61545
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 98896
	bT = m.G10
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, E+98279, b)
	a = m.M
b:
	bI = m.G1
	Fn9098(m, bI+61229, 184, bI+1671)
	a = m.M
	B = 0
e:
	m.G0 = b + 80
	return B
q:
	al = 186
	if f == 0 {
		O = al
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = am + 1
N:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	F = m.Env.PyObject_VectorcallMethod(m, bY, b+64, int32(-2147483647), an)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto k
	}
	S = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		aq = S
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto k
	}
	aq = ap
O:
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if F == 0 {
		O = al
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
r:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 1
P:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	G = m.Env.PyObject_VectorcallMethod(m, b0, b+64, int32(-2147483647), av)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if G != 0 {
		goto Q
	}
	O = 187
j:
	bF = m.G1
	Fn9098(m, bF+61229, O, bF+1671)
	a = m.M
	q = 0
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		B = q
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bG {
		B = q
		goto e
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bH
	if bH != 0 {
		B = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	B = q
	goto e
R:
	bW = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	f = bW
	goto q
S:
	if r == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
l:
	bQ = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[248])))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if ai == 0 {
		goto R
	}
	bS = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	f = bS
	goto q
o:
	if l2 != 1 {
		goto M
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ag {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ag + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	c = D
	goto l
p:
	bL = m.G1
	bM = Fn9184(m, l3, l1+l2<<2, b+64, b+60, l2, Q, bL+61545)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bM < 0 {
		goto S
	}
	if l2 != 0 {
		c = r
		goto l
	}
	if r != 0 {
		c = r
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 61545
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 98896
	bN = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, C+98279, b+32)
	a = m.M
	goto b
L:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < af {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = af + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto p
Q:
	ay = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
t:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aA + 1
V:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d = m.Env.PyObject_VectorcallMethod(m, b2, b+64, int32(-2147483647), aB)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if d == 0 {
		O = 188
		goto j
	}
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[252])))
	if b4 == 0 {
		goto v
	}
	b5 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[253])))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aF == 0 {
		goto W
	}
	b7 = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, c, aE)
	a = m.M
	g = b7
X:
	aG = 189
	if g == 0 {
		K = aG
		goto g
	}
	b9 = m.G31
	if g == b9 {
		goto w
	}
	ca = m.G30
	if g == ca {
		goto w
	}
	cb = m.G5
	if g != cb {
		goto Y
	}
w:
	cc = m.G31
	aI = base.B2i32(g == cc)
Z:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto x
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	if aI == 0 {
		goto v
	}
	T = 0
	cd = m.G23
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	Fn9132(m, ce, T, T)
	a = m.M
	j = T
	k = aG
a:
	bB = m.G1
	Fn9098(m, bB+61229, k, bB+1671)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = cV
	L = 0
	N = j
aa:
	if 1073741823 < ad {
		w = L
		x = N
		goto m
	}
	bC = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bC
	if bC != 0 {
		w = L
		x = N
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	w = L
	x = N
m:
	if x == 0 {
		q = w
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bD {
		q = w
		goto f
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bE
	if bE != 0 {
		q = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	q = w
	goto f
g:
	j = 0
	k = K
	goto a
y:
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	K = bA
	goto g
c:
	bw = 0
	bx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bx {
		j = bw
		k = v
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = by
	if by != 0 {
		j = bw
		k = v
		goto a
	}
	bz = u
	bA = v
	goto y
v:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aL + 1
ab:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	e = m.Env.PyObject_VectorcallMethod(m, cg, b+64, int32(-2147483647), U)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto z
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if e != 0 {
		goto ac
	}
	j = U
	k = 191
	goto a
W:
	b8 = m.Env.PyObject_GetAttr(m, c, aE)
	a = m.M
	g = b8
	goto X
Y:
	aH = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= aH {
		aI = aH
		goto Z
	}
	u = g
	v = 189
	goto c
ac:
	ch = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[255])))
	ci = m.G5
	if y != ci {
		goto ad
	}
	cj = m.G5
	if e != cj {
		goto h
	}
	z = 1
i:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		goto A
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	if z != 0 {
		goto ae
	}
	t = 0
d:
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if bs <= 1073741823 {
		goto af
	}
	w = d
	x = t
	goto m
ag:
	cs = m.Env.PyUnicode_Equal(m, e, y)
	a = m.M
	z = base.B2i32(cs != 0)
	goto i
h:
	aO = 191
	n = m.Env.PyObject_RichCompare(m, e, y, int32(2))
	a = m.M
	if n == 0 {
		u = e
		v = aO
		goto c
	}
	cn = m.G31
	if n == cn {
		goto B
	}
	co = m.G30
	if n == co {
		goto B
	}
	cp = m.G5
	if n != cp {
		goto ah
	}
B:
	cq = m.G31
	W = base.B2i32(n == cq)
ai:
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aP {
		goto C
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aQ
	if aQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	if W < 0 {
		u = e
		v = aO
		goto c
	}
	z = W
	goto i
ad:
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ck = m.G35
	if V == ck {
		goto h
	}
	cl = m.G36
	if V != cl {
		goto aj
	}
	if e != y {
		goto h
	}
	z = 1
	goto i
aj:
	cm = m.G17
	if V != cm {
		goto h
	}
	if e != y {
		goto ag
	}
	z = 1
	goto i
ah:
	cr = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	W = cr
	goto ai
ak:
	if 1073741823 < I {
		j = H
		k = Y
		goto a
	}
	bu = I + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bu
	bv = 193
	if bu != 0 {
		j = H
		k = bv
		goto a
	}
	bz = o
	bA = bv
	goto y
ae:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aT + 1
al:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	l = m.Env.PyObject_VectorcallMethod(m, cu, b+64, int32(-2147483647), X)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto D
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	aW = 192
	if l == 0 {
		j = X
		k = aW
		goto a
	}
	cv = m.G31
	if l == cv {
		goto E
	}
	cw = m.G30
	if l == cw {
		goto E
	}
	cx = m.G5
	if l != cx {
		goto am
	}
E:
	cy = m.G31
	aY = base.B2i32(l == cy)
an:
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aZ {
		goto F
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a0
	if a0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	if aY == 0 {
		goto ao
	}
	t = 0
	goto d
am:
	aX = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= aX {
		aY = aX
		goto an
	}
	u = l
	v = 192
	goto c
ao:
	cz = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[257])))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cA)+72))
	if a2 == 0 {
		goto ap
	}
	cB = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, c, a1)
	a = m.M
	h = cB
aq:
	if h == 0 {
		K = aW
		goto g
	}
	cD = m.G31
	if h == cD {
		goto G
	}
	cE = m.G30
	if h == cE {
		goto G
	}
	cF = m.G5
	if h != cF {
		goto ar
	}
G:
	cG = m.G31
	a4 = base.B2i32(h == cG)
as:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a5 {
		goto H
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a6
	if a6 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	if a4 == 0 {
		goto at
	}
	t = 0
	goto d
ap:
	cC = m.Env.PyObject_GetAttr(m, c, a1)
	a = m.M
	h = cC
	goto aq
ar:
	a3 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= a3 {
		a4 = a3
		goto as
	}
	u = h
	v = 192
	goto c
at:
	H = 0
	Y = 193
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[258])))
	o = Fn9089(m, cI)
	a = m.M
	if o == H {
		j = H
		k = Y
		goto a
	}
	cJ = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[259])))
	cK = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if a8 == 0 {
		goto au
	}
	cL = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, o, a7)
	a = m.M
	p = cL
av:
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto ak
	}
	if 1073741823 < I {
		goto I
	}
	a9 = I + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a9
	if a9 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	cN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cO = m.G43
	if cN == cO {
		goto aw
	}
	ab = 0
	be = b + 68
	A = p
	bf = -2147483648
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	s = Fn9090(m, A, be, bf)
	a = m.M
	Fn9077(m, ab)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bg {
		goto J
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bh
	if bh != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
J:
	if s == 0 {
		K = Y
		goto g
	}
	cP = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[260])))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if bj == 0 {
		goto ay
	}
	cR = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, c, bi)
	a = m.M
	i = cR
az:
	bk = 194
	if i == 0 {
		j = s
		k = bk
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bl {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bl + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	J = m.Env.PyObject_VectorcallMethod(m, cU, b+64, int32(-2147483645), int32(0))
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bm {
		goto n
	}
	ac = bm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		bo = ac
		goto aB
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bn {
		goto n
	}
	bo = bn
aB:
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bp
	if bp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if J == 0 {
		j = s
		k = bk
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bq {
		t = s
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = br
	if br != 0 {
		t = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	t = s
	goto d
au:
	cM = m.Env.PyObject_GetAttr(m, o, a7)
	a = m.M
	p = cM
	goto av
aw:
	Z = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ba {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ba + 1
aC:
	bb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bb {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bb + 1
aD:
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bc {
		goto K
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bd
	if bd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
K:
	ab = aa
	be = b + 64
	A = Z
	bf = 1
	goto ax
ay:
	cS = m.Env.PyObject_GetAttr(m, c, bi)
	a = m.M
	i = cS
	goto az
af:
	bt = bs + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bt
	ad = bt
	L = d
	N = t
	goto aa
}
func Fn9622(m *base.Module, l0 int32) int32 {
	a := m.M
	var bD, d, bE, ac, bF, bG, bH, ad, ae, A, H, af, ag, ah, ai, aj int32
	var ak, I, bI, bJ, bK, bL, J, al, K, am, bM, an, L, bN, ao, bO int32
	var ap, aq, ar, as, N, at, au, O, B, P, Q, av, bP, aw, ax, C int32
	var bQ, D, bR, ay, az, aA, E, aB, o, p, bS, aC, bT, aD, bU, aE int32
	var R, bV, bW, bX, aF, u, bY, aG, S, bZ, aH, b0, aI, b1, aJ, v int32
	var aK, aL, aM, aN, b2, b3, T, b4, b5, b6, aO, aP, aQ, b7, b8, b9 int32
	var ca, U, cb, cc, cd, ce, V, cf, cg, aR, ch, ci, cj, ck, cl, cm int32
	var cn, co, k, cp, W, cq, cr, cs, q, aS, aT, ct, cu, cv, aU, aV int32
	var F, cw, cx, r, aW, cy, cz, cA, aX, aY, aZ, cB, cC, l, a0, cD int32
	var a1, s, cE, cF, cG, a2, a3, a4, a5, w, cH, cI, cJ, cK, n, cL int32
	var a6, a7, cM, cN, cO, a8, a9, x, cP, cQ, cR, cS, h, cT, cU, X int32
	var ba, bb, bc, cV, cW, cX, bd, be, y, cY, cZ, c0, c1, i, c2, c3 int32
	var Y, bf, bg, bh, c4, c5, c6, bi, bj, z, c7, c8, c9, da, j, db int32
	var dc, Z, bk, bl, bm, dd, de, df, bn, bo, t, bp, bq, dg, dh, di int32
	var br, bs, g, e, f, bt, bu, bv, bw, bx, b, c, dj, by, dk, dl int32
	var aa, bz, G, dm, bA, bB, dn, do, dp, dq, dr, ds, bC, ab int32
	_, _, _, _, _ = bM, cL, cT, c2, db
	bD = m.G0
	d = bD - 256
	m.G0 = d
	bE = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[262])))
	if ac == 0 {
		goto q
	}
	if ac != l0 {
		goto r
	}
	ab = 0
e:
	m.G0 = d + 256
	return ab
q:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ad {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ad + 1
s:
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[262]))) = l0
	A = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[263]))) = A
	H = 0
	if A != 0 {
		goto t
	}
	b = H
	c = 1
a:
	dj = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[262])))
	if by == 0 {
		goto u
	}
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[263])))
	if b^1|base.B2i32(dl == 0) != 0 {
		G = by
		goto v
	}
	aa = m.G1
	Fn9635(m, aa+19480, c, aa+1124)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[262])))
	if bz == 0 {
		goto c
	}
	G = bz
v:
	dm = m.G1
	*(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[262]))) = 0
	bA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bA {
		goto c
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bB
	if bB != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
c:
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[262])))
	if ds != 0 {
		goto w
	}
	bC = -1
x:
	ab = bC
	goto e
r:
	bF = m.G1
	bG = m.G6
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	m.Env.PyErr_SetString(m, bH, bF+94216)
	a = m.M
	ab = -1
	goto e
t:
	af = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < af {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = af + 1
y:
	ag = m.G1
	ah = m.Env.PyImport_AddModuleRef(m, ag+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[264]))) = ah
	if ah == 0 {
		b = H
		c = 1
		goto a
	}
	ai = m.G1
	aj = m.Env.PyImport_AddModuleRef(m, ai+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[265]))) = aj
	if aj == 0 {
		b = H
		c = 1
		goto a
	}
	ak = 0
	I = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[262])))
	bJ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[264])))
	bK = m.Env.PyObject_SetAttrString(m, bI, I+83040, bJ)
	a = m.M
	if !(ak <= bK) {
		b = ak
		c = 1
		goto a
	}
	bL = m.G7
	J = *(*int32)(unsafe.Add(a, uint32(bL)))
	if J&-65536 == 51314688 {
		goto z
	}
	al = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(J) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(J)>>(uint(al)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = K + 19485
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = K + 50801
	am = d + 48
	bM = m.Env.PyOS_snprintf(m, am, int32(200), K+74492, d+al)
	a = m.M
	an = 1
	L = 0
	bN = m.Env.PyErr_WarnEx(m, L, am, an)
	a = m.M
	if bN < L {
		b = L
		c = an
		goto a
	}
z:
	ao = 0
	bO = m.G1
	ap = m.Env.PyTuple_New(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[266]))) = ap
	if ap == 0 {
		b = ao
		c = 1
		goto a
	}
	aq = 0
	ar = m.G1
	as = m.Env.PyBytes_FromStringAndSize(m, ar+98896, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[267]))) = as
	if as == 0 {
		b = aq
		c = 1
		goto a
	}
	N = 0
	at = m.G1
	au = m.Env.PyUnicode_FromStringAndSize(m, at+98896, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[268]))) = au
	if au == N {
		b = N
		c = 1
		goto a
	}
	O = 0
	B = O
	P = O
	Q = O
A:
	av = m.G1
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(av+586576+B))))
	aw = bP & 31
	ax = 0
	C = m.Env.PyUnicode_DecodeUTF8(m, av+586832+P, aw, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = C
	if C == ax {
		D = C
		goto f
	}
	if uint32(Q) < 10 {
		D = C
		goto f
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+48))
	D = bQ
f:
	if D != 0 {
		goto B
	}
	b = 0
	c = 1
	goto a
C:
	aA = m.G1
	E = aA + 586832 + ay
	aB = m.Env.PyBytes_FromStringAndSize(m, E, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[269]))) = aB
	o = 0
	p = 1
	if aB == o {
		b = o
		c = p
		goto a
	}
	bS = m.G1
	aC = m.Env.PyBytes_FromStringAndSize(m, E+2, int32(133))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[270]))) = aC
	if aC == 0 {
		b = o
		c = p
		goto a
	}
	bT = m.G1
	aD = m.Env.PyBytes_FromStringAndSize(m, E+135, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[271]))) = aD
	if aD == 0 {
		b = o
		c = p
		goto a
	}
	bU = m.G1
	aE = m.Env.PyBytes_FromStringAndSize(m, E+140, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[272]))) = aE
	if aE == 0 {
		b = o
		c = p
		goto a
	}
	R = 148
D:
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV+851924+R)))
	bX = m.Env.PyObject_Hash(m, bW)
	a = m.M
	if bX == -1 {
		b = o
		c = p
		goto a
	}
	aF = R + 4
	if aF != 408 {
		R = aF
		goto D
	}
	u = 0
	bY = m.G1
	aG = m.Env.PyLong_FromLong(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[273]))) = aG
	if aG == u {
		b = u
		c = p
		goto a
	}
	S = 1
	bZ = m.G1
	aH = m.Env.PyLong_FromLong(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[274]))) = aH
	if aH == 0 {
		b = u
		c = S
		goto a
	}
	b0 = m.G1
	aI = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[275]))) = aI
	if aI == 0 {
		b = u
		c = S
		goto a
	}
	b1 = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = b1
	aJ = 1
	v = m.Env.PyTuple_Pack(m, aJ, d)
	a = m.M
	if v == 0 {
		goto E
	}
	aK = m.G1
	aL = Fn9623(m, 0, aK+762128, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[276]))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aM {
		T = aL
		goto F
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aN
	if aN != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
G:
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[276])))
	T = b3
F:
	if T != 0 {
		aO = T
		goto g
	}
E:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto H
	}
	b = 1
	c = aJ
	goto a
B:
	bR = m.G1
	*(*int32)(unsafe.Add(a, uint32(bR+851924+B+148))) = D
	ay = P + aw
	az = Q + 1
	if az != 61 {
		B = B + 4
		P = ay
		Q = az
		goto A
	}
	goto C
g:
	aP = m.G1
	aQ = Fn9623(m, aO, aP+762216, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[277]))) = aQ
	if aQ != 0 {
		goto I
	}
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 != 0 {
		goto b
	}
I:
	b8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b8 != 0 {
		goto b
	}
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[278])))
	if ca == 0 {
		goto J
	}
	U = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[262])))
	cc = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[279])))
	cd = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[280])))
	ce = m.Env.PyObject_SetAttr(m, cb, cc, cd)
	a = m.M
	if ce < 0 {
		goto b
	}
J:
	V = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if V == 0 {
		goto b
	}
	cf = m.G1
	cg = m.Env.PyDict_GetItemString(m, V, cf+19485)
	a = m.M
	if cg != 0 {
		goto K
	}
	aR = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[262])))
	ci = m.Env.PyDict_SetItemString(m, V, aR+19485, ch)
	a = m.M
	if ci < 0 {
		goto b
	}
K:
	cj = Fn9624(m)
	a = m.M
	if cj < 0 {
		goto b
	}
	ck = Fn9625(m)
	a = m.M
	if ck < 0 {
		goto b
	}
	cl = Fn9626(m)
	a = m.M
	if cl < 0 {
		goto b
	}
	cm = Fn9627(m)
	a = m.M
	if cm < 0 {
		goto b
	}
	cn = Fn9628(m)
	a = m.M
	if cn < 0 {
		goto b
	}
	co = Fn9629(m)
	a = m.M
	if co < 0 {
		goto b
	}
	k = 1
	cp = Fn9630(m)
	a = m.M
	if 0 <= cp {
		goto L
	}
	b = k
	c = 1
	goto a
H:
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[276])))
	aO = b6
	goto g
b:
	bx = 1
	b = bx
	c = bx
	goto a
L:
	W = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = cs
	q = Fn9631(m, d+48, 3)
	a = m.M
	if q == 0 {
		b = k
		c = 7
		goto a
	}
	aS = 0
	aT = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[263])))
	cu = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[284])))
	cv = m.Env.PyDict_SetItem(m, ct, cu, q)
	a = m.M
	if aS <= cv {
		goto M
	}
	g = q
	e = 7
	f = aS
d:
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bt {
		goto h
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bu
	if bu != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	if f == 0 {
		b = k
		c = e
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bv {
		b = k
		c = e
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bw
	if bw != 0 {
		b = k
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = k
	c = e
	goto a
M:
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	F = 0
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[285])))
	r = Fn9632(m, cx, F, F)
	a = m.M
	if r == 0 {
		b = k
		c = 14
		goto a
	}
	aW = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[263])))
	cz = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[285])))
	cA = m.Env.PyDict_SetItem(m, cy, cz, r)
	a = m.M
	if !(0 <= cA) {
		g = r
		e = 14
		f = F
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aX {
		goto j
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aY
	if aY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	aZ = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[287])))
	l = Fn9632(m, cC, d+48, 1)
	a = m.M
	if l == 0 {
		b = 1
		c = 15
		goto a
	}
	a0 = 15
	cD = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[286])))
	s = Fn9633(m, l, a1)
	a = m.M
	if s == 0 {
		g = l
		e = a0
		f = F
		goto d
	}
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[263])))
	cG = m.Env.PyDict_SetItem(m, cF, a1, s)
	a = m.M
	if !(0 <= cG) {
		g = l
		e = a0
		f = s
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a2 {
		goto k
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a3
	if a3 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto l
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	w = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[283])))
	cI = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[288])))
	cJ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[263])))
	cK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[289])))
	n = Fn9634(m, w+762064, cH, cI, cJ, cK)
	a = m.M
	if n == 0 {
		b = 1
		c = 19
		goto a
	}
	cL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, n)
	a = m.M
	a6 = 0
	a7 = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[263])))
	cN = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[283])))
	cO = m.Env.PyDict_SetItem(m, cM, cN, n)
	a = m.M
	if !(a6 <= cO) {
		g = n
		e = 19
		f = a6
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a8 {
		goto m
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a9
	if a9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	x = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[281])))
	cQ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[288])))
	cR = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[263])))
	cS = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[290])))
	h = Fn9634(m, x+762080, cP, cQ, cR, cS)
	a = m.M
	if h == 0 {
		b = 1
		c = 32
		goto a
	}
	cT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h)
	a = m.M
	cU = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = X
	ba = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ba {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ba + 1
N:
	bb = 0
	bc = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[263])))
	cW = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[281])))
	cX = m.Env.PyDict_SetItem(m, cV, cW, h)
	a = m.M
	if !(bb <= cX) {
		g = h
		e = 32
		f = bb
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bd {
		goto n
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = be
	if be != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	y = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[282])))
	cZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[288])))
	c0 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[263])))
	c1 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[292])))
	i = Fn9634(m, y+762096, cY, cZ, c0, c1)
	a = m.M
	if i == 0 {
		b = 1
		c = 43
		goto a
	}
	c2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i)
	a = m.M
	c3 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = Y
	bf = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bf {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bf + 1
O:
	bg = 0
	bh = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[263])))
	c5 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[282])))
	c6 = m.Env.PyDict_SetItem(m, c4, c5, i)
	a = m.M
	if !(bg <= c6) {
		g = i
		e = 43
		f = bg
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bi {
		goto o
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bj
	if bj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	z = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[294])))
	c8 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[288])))
	c9 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[263])))
	da = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[295])))
	j = Fn9634(m, z+762112, c7, c8, c9, da)
	a = m.M
	if j == 0 {
		b = 1
		c = 56
		goto a
	}
	db = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j)
	a = m.M
	dc = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = Z
	bk = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bk {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bk + 1
P:
	bl = 0
	bm = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[263])))
	de = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[294])))
	df = m.Env.PyDict_SetItem(m, dd, de, j)
	a = m.M
	if !(bl <= df) {
		g = j
		e = 56
		f = bl
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bn {
		goto p
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bo
	if bo != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		goto b
	}
	bp = 0
	bq = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[263])))
	dh = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[297])))
	di = m.Env.PyDict_SetItem(m, dg, dh, t)
	a = m.M
	if !(bp <= di) {
		g = t
		e = 1
		f = bp
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < br {
		goto c
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bs
	if bs != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
u:
	dn = m.Env.PyErr_Occurred(m)
	a = m.M
	if dn != 0 {
		goto c
	}
	do = m.G1
	dp = m.G3
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	m.Env.PyErr_SetString(m, dq, do+19480)
	a = m.M
	goto c
w:
	bC = 0
	goto x
}
