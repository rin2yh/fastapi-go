//go:build !arm64 && !amd64

package p19

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p18"
	"unsafe"
)

func Fn322(m *base.Module, l0 int32) int32 {
	Fn316(m, l0)
	return 0
}
func Fn4299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cL, b, aH, cM, Q, aI, aj, aJ, ak, aK, cN, cO, al, aL, am, aM int32
	var R, cP, cQ, cR, cS, cT, aN, an, ao, aO, cU, aP, aQ, ap, w, x int32
	var cV, cW, cX, cY, aR, p, c, aq, cZ, aS, c0, aT, c1, c2, e, c3 int32
	var c4, c5, c6, aU, aV, aW, aX, aY, aZ, a0, c7, c8, q, a1, c9, da int32
	var C, a2, a3, a4, a5, a6, a7, a8, a9, db, ar, dc, D, ba, bb, dd int32
	var de, df, as, S, dg, at, r, dh, bc, au, bd, av, be, di, y, i int32
	var j, bf, bg, dj, aw, dk, E, bh, bi, dl, dm, dn, bj, f, do, dp int32
	var bk, bl, s, l, bm, bn, z, bo, bp, bq, br, ax, dq, dr, F, bs int32
	var bt, ds, dt, T, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF int32
	var U, bG, bH, ay, bI, V, W, t, u, bJ, bK, bL, bM, bN, bO, bP int32
	var bQ, du, X, v, n, dv, bR, dw, dx, dy, dz, dA, az, bS, bT, aA int32
	var dB, bU, aB, bV, dC, dD, aC, Y, dE, aD, dF, G, bW, bX, dG, dH int32
	var dI, bY, k, dJ, dK, aE, aF, bZ, b0, b1, b2, A, b3, H, b4, dL int32
	var dM, I, b5, b6, b7, b8, Z, aG, b9, ca, d, cb, aa, cc, cd, ce int32
	var cf, J, cg, ch, K, dN, dO, L, ci, cj, ck, cl, cm, cn, co, cp int32
	var cq, cr, cs, g, h, ab, ct, cu, o, N, ac, cv, cw, cx, cy, ad int32
	var cz, cA, cB, B, ae, cC, cD, af, cE, cF, O, ag, dP, dQ, dR, ah int32
	var cG, cH, ai, cI, cJ, cK, P int32
	var dS int64
	_, _ = cR, dR
	cL = m.G0
	b = cL - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aH = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cM
	dS = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dS
	if l3 == 0 {
		goto z
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto f
	}
	if Q == 0 {
		goto z
	}
	aI = l1 + l2<<2
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto A
	case 2:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 18461
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 27635
	cP = m.G15
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, R+124861, b)
	a = m.M
g:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ai == 0 {
		goto n
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cI {
		goto n
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cJ
	if cJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
n:
	cK = m.G1
	Fn4121(m, cK+18445, 640, cK+3506)
	a = m.M
	P = 0
h:
	m.G0 = b + 96
	return P
f:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ah == 0 {
		goto g
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cG {
		goto g
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cH
	if cH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag + 18461
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag + 27635
	dP = m.G15
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_Format(m, dQ, ag+124861, b+32)
	a = m.M
	goto f
ag:
	O = w + 2
	goto d
ah:
	O = w + 3
	goto d
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	cZ = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[2])))
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(c0)+72))
	if aT == aq {
		goto ai
	}
	c1 = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, c, aS)
	a = m.M
	e = c1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	if e != 0 {
		goto ak
	}
	o = 0
	N = 642
j:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ac == 0 {
		goto o
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cv {
		goto o
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cw
	if cw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
o:
	if o == 0 {
		goto p
	}
	cx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cx {
		goto p
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cy
	if cy != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ad == 0 {
		goto q
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cz {
		goto q
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cA
	if cA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
q:
	cB = m.G1
	Fn4121(m, cB+18445, N, cB+3506)
	a = m.M
	B = 0
B:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ae == 0 {
		goto r
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cC {
		goto r
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cD
	if cD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
r:
	af = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if af == 0 {
		P = B
		goto h
	}
	cE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cE {
		P = B
		goto h
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cF
	if cF != 0 {
		P = B
		goto h
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	P = B
	goto h
C:
	aN = (2 - l2) & 3
	if aN == 0 {
		ap = l2
		goto al
	}
	an = l2
	ao = b + 64 + l2<<2
	aO = aN
am:
	cU = *(*int32)(unsafe.Add(a, uint32(ao)))
	if cU == 0 {
		O = an
		goto d
	}
	aP = an + 1
	aQ = aO + -1
	if aQ != 0 {
		an = aP
		ao = ao + 4
		aO = aQ
		goto am
	}
	ap = aP
al:
	if uint32(l2+1) < 3 {
		goto i
	}
	w = ap
	x = b + 64 + ap<<2
an:
	cV = *(*int32)(unsafe.Add(a, uint32(x)))
	if cV == 0 {
		O = w
		goto d
	}
	cW = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if cW != 0 {
		goto ao
	}
	O = w + 1
	goto d
ad:
	cS = m.G1
	cT = Fn4214(m, l3, aI, b+72, b+64, l2, Q, cS+18461)
	a = m.M
	if cT < 0 {
		goto f
	}
	goto C
z:
	if l2 != 2 {
		goto af
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aL {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aL + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aM {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aM + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	goto i
A:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aK {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aK + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	cN = m.G1
	cO = Fn4214(m, l3, aI, b+72, b+64, l2, Q, cN+18461)
	a = m.M
	if cO < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto C
ae:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aJ {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aJ + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	goto A
ao:
	cX = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if cX == 0 {
		goto ag
	}
	cY = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if cY == 0 {
		goto ah
	}
	aR = w + 4
	if aR != 2 {
		w = aR
		x = x + 16
		goto an
	}
	goto i
ai:
	c2 = m.Env.PyObject_GetAttr(m, c, aS)
	a = m.M
	e = c2
	goto aj
ak:
	c3 = m.G18
	if e == c3 {
		goto D
	}
	c4 = m.G17
	if e == c4 {
		goto D
	}
	c5 = m.G5
	if e != c5 {
		goto at
	}
D:
	c6 = m.G18
	aW = base.B2i32(e == c6)
au:
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aX {
		goto E
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aZ
	if aW == aZ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a0 + 1
aw:
	c7 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	c8 = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[3])))
	if q == 0 {
		goto ax
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a1 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a1 + 1
ay:
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[4])))
	C = m.Env.PyObject_VectorcallMethod(m, da, b+72, int32(-2147483646), q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto F
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a4 {
		goto G
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a5
	if a5 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
G:
	if C != 0 {
		goto az
	}
ax:
	g = 0
	h = 643
b:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ab == 0 {
		o = g
		N = h
		goto j
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ct {
		o = g
		N = h
		goto j
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cu
	if cu != 0 {
		o = g
		N = h
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	o = g
	N = h
	goto j
at:
	aU = 0
	aV = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aU <= aV {
		aW = aV
		goto au
	}
	g = aU
	h = 642
	goto b
c:
	cq = m.G5
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < cr {
		B = cq
		goto B
	}
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(cs))) = cr + 1
	B = cs
	goto B
H:
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	goto c
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	L = m.Env.PyObject_VectorcallMethod(m, dO, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		goto J
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cj
	if cj != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	ck = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ck {
		goto K
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cl
	if cl != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
K:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cm
	if L != 0 {
		goto aA
	}
	g = cm
	h = 644
	goto b
av:
	S = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(S)+92))
	at = dg
aB:
	r = *(*int32)(unsafe.Add(a, uint32(at)))
	if r == 0 {
		goto aC
	}
	dh = m.G5
	if r != dh {
		goto aD
	}
aC:
	bc = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if bc != 0 {
		at = bc
		goto aB
	}
	au = 0
	y = au
	i = au
	j = au
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bf + 1
aF:
	bg = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[6])))
	aw = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[7])))
	dk = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, dj, aw, dk)
	a = m.M
	if E == 0 {
		goto aG
	}
	bh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bh {
		f = E
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bh + 1
	f = E
L:
	do = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dp = m.G27
	if do != dp {
		goto aH
	}
	bk = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bk {
		s = p
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bk + 1
	s = p
M:
	l = m.Env.PyUnicode_AsASCIIString(m, s)
	a = m.M
	if l == 0 {
		V = s
		W = f
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bm {
		goto N
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bn
	if bn != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
N:
	z = m.Env.PyNumber_Add(m, f, l)
	a = m.M
	if z == 0 {
		goto aI
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto O
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	if bp != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	bq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bq {
		goto P
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = br
	if br != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
P:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[8])))
	F = m.Env.PyNumber_Add(m, z, dr)
	a = m.M
	if F == ax {
		V = z
		W = ax
		goto k
	}
	bs = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bs {
		goto Q
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bt
	if bt != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	T = m.Env.PyObject_VectorcallMethod(m, dt, b+72, int32(-2147483646), int32(0))
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		goto R
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	if bv != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	bw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bw {
		goto S
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bx
	if bx != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
S:
	if T == 0 {
		goto aJ
	}
	by = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < by {
		goto T
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bz
	if bz != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
T:
	if j == 0 {
		goto s
	}
	bA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bA {
		goto s
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bB
	if bB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if y == 0 {
		goto t
	}
	bC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bC {
		goto t
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bD
	if bD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
t:
	if i == 0 {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bE {
		goto c
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bF
	if bF == 0 {
		cp = i
		goto H
	}
	goto c
az:
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a6 {
		goto U
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a7
	if a7 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a8 + 1
aK:
	a9 = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[6])))
	ar = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[9])))
	dc = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, db, ar, dc)
	a = m.M
	if D == 0 {
		goto aL
	}
	ba = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ba {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ba + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	K = D
	goto I
aL:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto V
	}
	dd = m.G22
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_GivenExceptionMatches(m, bb, de)
	a = m.M
	if df != 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
aO:
	g = c
	h = 644
	goto b
V:
	as = Fn4134(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	if as != 0 {
		K = as
		goto I
	}
	goto aO
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
aD:
	bd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bd {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bd + 1
aP:
	av = *(*int32)(unsafe.Add(a, uint32(r)+4))
	be = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < be {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = be + 1
aQ:
	di = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	y = r
	i = di
	j = av
	goto aE
e:
	bQ = *(*int32)(unsafe.Add(a, uint32(S)+88))
	du = m.G59
	X = 647
	if bQ == 0 {
		d = X
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	n = *(*int32)(unsafe.Add(a, uint32(du)))
	if v == n {
		goto u
	}
	dv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(dv)+84))
	if bR&67108864 == 0 {
		goto aR
	}
	dw = Fn4135(m, v, n)
	a = m.M
	aC = dw
W:
	if aC == 0 {
		d = X
		goto a
	}
u:
	Y = m.G1
	Fn4121(m, Y+18445, 647, Y+3506)
	a = m.M
	Fn4122(m, S, b+92, b+84, b+88)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[6])))
	aD = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[10])))
	dF = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dE, aD, dF)
	a = m.M
	if G == 0 {
		goto aS
	}
	bW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bW {
		k = G
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bW + 1
	k = G
X:
	dJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dK = m.G12
	if dJ == dK {
		goto aT
	}
	A = 0
	b3 = -2147483647
	H = k
	b4 = b + 76
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dM
	I = Fn4130(m, H, b4, b3)
	a = m.M
	if A == 0 {
		goto v
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b5 {
		goto v
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b6
	if b6 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	b7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b7 {
		goto Y
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b8
	if b8 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Y:
	Z = 649
	if I == 0 {
		d = Z
		goto a
	}
	aG = 0
	Fn4169(m, I, aG, aG, aG)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b9 {
		d = Z
		goto a
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ca
	if ca != 0 {
		d = Z
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	d = Z
a:
	cb = *(*int32)(unsafe.Add(a, uint32(S)+92))
	aa = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = y
	if aa == 0 {
		goto w
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cc {
		goto w
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cd
	if cd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
w:
	if j == 0 {
		goto x
	}
	ce = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ce {
		goto x
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cf
	if cf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	J = 0
	if i == J {
		g = J
		h = d
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cg {
		g = J
		h = d
		goto b
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ch
	if ch != 0 {
		g = J
		h = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = J
	h = d
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bJ {
		goto Z
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bK
	if bK != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bL
	if u == bL {
		goto y
	}
	bM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bM {
		goto y
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bN
	if bN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	if t == 0 {
		goto e
	}
	bO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bO {
		goto e
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bP
	if bP != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto e
k:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	t = V
	u = W
	goto l
aa:
	bI = 0
	V = bI
	W = bI
	goto k
aG:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto aV
	}
	dl = m.G22
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_GivenExceptionMatches(m, bi, dm)
	a = m.M
	if dn == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	bj = Fn4134(m, aw)
	a = m.M
	if bj == 0 {
		goto aa
	}
	f = bj
	goto L
aH:
	bl = m.Env.PyObject_Str(m, p)
	a = m.M
	if bl != 0 {
		s = bl
		goto M
	}
	V = 0
	W = f
	goto k
aJ:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ay
	goto e
aI:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	bG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bG {
		t = U
		u = f
		goto l
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bH
	if bH != 0 {
		t = U
		u = f
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	t = U
	u = f
	goto l
aR:
	dx = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+84))
	if -1 < dy {
		goto m
	}
	if -1 < bR {
		goto m
	}
	dz = *(*int32)(unsafe.Add(a, uint32(v)+84))
	if dz&1073741824 == 0 {
		goto m
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if dA&64 == 0 {
		goto m
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)+172))
	if az == 0 {
		goto aW
	}
	bS = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if bS < 1 {
		d = X
		goto a
	}
	bT = bS
	aA = az + 16
aX:
	dB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if dB == n {
		goto u
	}
	bU = bT + -1
	if bU == 0 {
		d = X
		goto a
	}
	bT = bU
	aA = aA + 4
	goto aX
m:
	dD = m.Env.PyErr_GivenExceptionMatches(m, v, n)
	a = m.M
	aC = dD
	goto W
aW:
	aB = v
aY:
	if aB == 0 {
		goto aZ
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aB)+128))
	if bV != n {
		aB = bV
		goto aY
	}
	goto u
aZ:
	dC = m.G24
	aC = base.B2i32(n == dC)
	goto W
aS:
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto ab
	}
	dG = m.G22
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_GivenExceptionMatches(m, bX, dH)
	a = m.M
	if dI != 0 {
		goto a0
	}
	d = 649
	goto a
ab:
	bY = Fn4134(m, aD)
	a = m.M
	if bY != 0 {
		k = bY
		goto X
	}
	d = 649
	goto a
a0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
aT:
	aE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bZ {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bZ + 1
a1:
	b0 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < b0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = b0 + 1
a2:
	b1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b1 {
		goto ac
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b2
	if b2 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ac:
	A = aF
	b3 = 2
	H = aE
	b4 = b + 72
	goto aU
aA:
	cn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cn {
		goto c
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = co
	if co != 0 {
		goto c
	}
	cp = L
	goto H
}
func Fn4999(m *base.Module, l0 int32) int32 {
	a := m.M
	var EK, b, EL, ma, EM, EN, EO, mb, mc, hY, j3, md, me, mf, mg, mh int32
	var mi, j4, EP, EQ, ER, ES, j5, mj, j6, mk, ET, ml, j7, EU, mm, EV int32
	var mn, mo, mp, mq, mr, ms, mt, j8, ap, fm, mu, mv, j9, EW, EX, dC int32
	var hZ, cq, EY, EZ, mw, mx, E0, my, mz, ka, fn, E1, E2, kb, h0, kc int32
	var kd, h1, h2, ke, kf, h3, kg, E3, E4, mA, mB, h4, E5, h5, mC, mD int32
	var E6, mE, mF, kh, h6, mG, E7, mH, mI, ki, kj, mJ, mK, mL, mM, mN int32
	var kk, fo, mO, E8, E9, Fa, mP, Fb, mQ, h7, Fc, mR, Fd, mS, Fe, mT int32
	var Ff, Fg, mU, fp, mV, mW, mX, mY, Fh, Fi, mZ, Fj, Fk, m0, Fl, fq int32
	var fr, m1, m2, m3, m4, m5, Fm, m6, Fn, Fo, kl, Fp, m7, Fq, Fr, Fs int32
	var km, Ft, Fu, Fv, Fw, kn, Fx, Fy, m8, Fz, FA, FB, FC, FD, FE, FF int32
	var FG, FH, g, FI, fs, FJ, FK, dD, m9, FL, FM, FN, na, nb, nc, FO int32
	var ko, FP, cr, nd, FQ, ne, dE, nf, FR, FS, FT, ng, nh, ni, nj, kp int32
	var FU, FV, kq, FW, bc, nk, nl, h8, nm, dF, nn, FX, FY, FZ, no, np int32
	var dG, nq, F0, F1, F2, nr, ns, nt, nu, F3, nv, kr, cs, nw, F4, nx int32
	var dH, ny, F5, F6, F7, nz, nA, nB, nC, ks, F8, F9, kt, Ga, bd, nD int32
	var nE, h9, nF, dI, nG, Gb, Gc, Gd, nH, nI, dJ, nJ, Ge, Gf, Gg, nK int32
	var nL, nM, nN, ku, Gh, kv, Gi, aq, kw, nO, nP, dK, nQ, dL, nR, Gj int32
	var Gk, Gl, nS, nT, dM, nU, Gm, Gn, Go, nV, nW, dN, nX, Gp, Gq, Gr int32
	var nY, nZ, n0, n1, ft, Gs, Gt, Gu, Gv, kx, Gw, Z, ia, n2, n3, n4 int32
	var bV, n5, dO, n6, Gx, Gy, Gz, n7, n8, dP, n9, GA, GB, GC, oa, ob int32
	var dQ, oc, GD, GE, GF, od, oe, dR, of, GG, GH, GI, og, oh, oi, oj int32
	var ok, GJ, ky, GK, ct, ol, GL, om, dS, on, GM, GN, GO, oo, op, oq int32
	var or, bW, GP, GQ, GR, GS, GT, GU, GV, GW, os, dT, cu, GX, GY, GZ int32
	var G2, G4, G9, Ha, kz, ot, dU, Hb, Hc, Hd, ou, ov, ow, ox, oy, kA int32
	var He, kB, Hf, ar, kC, oz, oA, dV, oB, dW, oC, Hg, Hh, Hi, oD, oE int32
	var dX, oF, Hj, Hk, Hl, oG, oH, dY, oI, Hm, Hn, Ho, oJ, oK, oL, oM int32
	var ib, Hp, Hq, Hr, kD, Hs, as, kE, oN, oO, dZ, oP, d0, oQ, Ht, Hu int32
	var Hv, oR, oS, d1, oT, Hw, Hx, Hy, oU, oV, d2, oW, Hz, HA, HB, oX int32
	var oY, oZ, o0, kF, HC, HD, HE, cv, o1, HF, o2, d3, o3, HG, HH, HI int32
	var o4, o5, o6, o7, kG, HJ, HK, o8, HL, cw, o9, HM, pa, d4, pb, HN int32
	var HO, HP, pc, pd, pe, pf, ic, HQ, HR, HS, HT, be, pg, ph, id, pi int32
	var d5, pj, HU, HV, HW, pk, pl, d6, pm, HX, HY, HZ, pn, po, pp, pq int32
	var ie, H0, H1, H2, H3, bf, pr, ps, ig, pt, d7, pu, H4, H5, H6, pv int32
	var pw, d8, px, H7, H8, H9, py, pz, pA, pB, kH, Ia, Ib, pC, Ic, cx int32
	var pD, Id, pE, d9, pF, Ie, If, Ig, pG, pH, pI, pJ, Ih, Ii, bg, Ij int32
	var Ik, Il, Im, pK, pL, kI, pM, pN, pO, kJ, In, Io, Ip, cy, pP, Iq int32
	var pQ, ea, pR, Ir, Is, It, pS, pT, pU, pV, kK, Iu, Iv, Iw, cz, pW int32
	var Ix, pX, eb, pY, Iy, Iz, IA, pZ, p0, p1, p2, kL, IB, IC, p3, ID int32
	var cA, p4, IE, p5, ec, p6, IF, IG, IH, p7, p8, p9, qa, qb, ih, II int32
	var qc, IJ, IK, G, at, qd, qe, IL, IM, IN, qf, qg, IO, IP, IQ, qh int32
	var qi, IR, IS, IT, qj, qk, IU, IV, IW, ql, qm, IX, IY, IZ, qn, qo int32
	var I0, I1, I2, I3, I4, I5, qp, I6, I7, qq, qr, qs, qt, I8, I9, qu int32
	var qv, qw, Ja, Jb, qx, ii, qy, Jc, Jd, Je, aK, Jf, ij, Jg, Jh, ed int32
	var qz, Ji, ik, Jj, cB, qA, fu, qB, qC, qD, qE, ee, qF, qG, qH, Jk int32
	var Jl, Jm, qI, qJ, qK, qL, qM, qN, qO, il, Jn, qP, Jo, Jp, H, aJ int32
	var qQ, qR, Jq, Jr, Js, qS, qT, Jt, Ju, Jv, qU, qV, Jw, Jx, Jy, qW int32
	var qX, Jz, JA, JB, qY, qZ, JC, JD, JE, JF, JG, JH, q0, JI, JJ, q1 int32
	var q2, q3, q4, JK, JL, q5, q6, q7, JM, JN, q8, im, q9, JO, JP, JQ int32
	var aL, JR, in, JS, JT, ef, JU, kM, JV, cC, ra, fv, rb, rc, rd, re int32
	var eg, rf, rg, rh, JW, JX, JY, ri, rj, rk, rl, rm, rn, ro, io, JZ int32
	var rp, J0, J1, I, bu, rq, rr, J2, J3, J4, rs, rt, J5, J6, J7, J8 int32
	var J9, Ka, ru, Kb, Kc, rv, rw, rx, ry, Kd, Ke, rz, rA, rB, Kf, Kg int32
	var rC, ip, rD, Kh, Ki, Kj, aM, Kk, iq, Kl, Km, eh, Kn, ir, Ko, cD int32
	var rE, fw, rF, rG, rH, rI, ei, rJ, rK, rL, Kp, Kq, Kr, rM, rN, rO int32
	var rP, rQ, rR, rS, is, Ks, rT, Kt, Ku, J, au, rU, rV, Kv, Kw, Kx int32
	var rW, rX, Ky, Kz, KA, rY, rZ, KB, KC, KD, r0, r1, KE, KF, KG, r2 int32
	var r3, KH, KI, KJ, r4, r5, KK, KL, KM, KN, KO, KP, r6, KQ, KR, r7 int32
	var r8, r9, sa, KS, KT, sb, sc, sd, KU, KV, se, it, sf, KW, KX, KY int32
	var aN, KZ, iu, K0, K1, ej, K2, iv, K3, cE, sg, fx, sh, si, sj, sk int32
	var ek, sl, sm, sn, K4, K5, K6, so, sp, sq, sr, ss, st, su, iw, K7 int32
	var sv, K8, K9, K, aO, sw, sx, La, Lb, Lc, sy, sz, Ld, Le, Lf, sA int32
	var sB, Lg, Lh, Li, sC, sD, Lj, Lk, Ll, Lm, Ln, Lo, sE, Lp, Lq, sF int32
	var sG, sH, sI, Lr, Ls, sJ, sK, sL, Lt, Lu, sM, ix, sN, Lv, Lw, Lx int32
	var aP, Ly, iy, Lz, LA, el, LB, kN, LC, cF, sO, fy, sP, sQ, sR, sS int32
	var em, sT, sU, sV, LD, LE, LF, sW, sX, sY, sZ, s0, s1, s2, iz, LG int32
	var s3, LH, LI, L, bv, s4, s5, LJ, LK, LL, s6, s7, LM, LN, LO, LP int32
	var LQ, LR, s8, LS, LT, s9, ta, tb, tc, LU, LV, td, te, tf, LW, LX int32
	var tg, iA, th, LY, LZ, L0, aQ, L3, iB, L5, L7, en, Ma, iC, Mb, cG int32
	var ti, fz, tj, tk, tl, tm, eo, tn, to, tp, Mc, Md, Me, tq, tr, ts int32
	var tt, tu, tv, kO, Mf, Mg, Mh, Mi, tw, Mj, Mk, fA, Ml, Mm, ep, tx int32
	var ty, tz, tA, Mn, Mo, Mp, tB, tC, kP, Mq, Mr, Ms, Mt, Mu, Mv, cH int32
	var tD, tE, Mw, Mx, eq, kQ, kR, kS, tF, er, tG, tH, tI, tJ, R, tK int32
	var tL, tM, i, tN, tO, tP, bh, k, kT, kU, tQ, My, Mz, h, fB, tR int32
	var MA, MB, iD, tS, tT, av, tU, tV, MC, MD, ME, tW, tX, MF, MG, MH int32
	var tY, tZ, MI, MJ, MK, ML, MM, MN, t0, MO, MP, t1, t2, t3, t4, MQ int32
	var MR, MS, t5, MT, MU, MV, MW, t6, t7, kV, fC, MX, MY, MZ, M0, bX int32
	var M1, M2, M3, M4, t8, M5, M6, t9, ua, ub, bi, uc, ud, M7, M8, M9 int32
	var ue, uf, Na, Nb, Nc, ug, uh, Nd, Ne, Nf, iE, fD, Ng, Nh, Ni, Nj int32
	var bw, Nk, fE, Nl, Nm, Nn, ui, No, Np, uj, uk, iF, ul, um, bj, un int32
	var uo, Nq, Nr, Ns, up, uq, Nt, Nu, Nv, ur, us, Nw, Nx, Ny, iG, fF int32
	var Nz, NA, NB, NC, bk, ND, NE, kW, ut, fG, NF, NG, NH, uu, NI, NJ int32
	var uv, fH, uw, ux, bl, uy, uz, NK, NL, NM, uA, uB, NN, NO, NP, uC int32
	var uD, NQ, NR, NS, iH, fI, NT, NU, NV, NW, bx, NX, fJ, NY, NZ, N0 int32
	var uE, N1, N2, uF, uG, iI, uH, uI, by, uJ, uK, N3, N4, N5, uL, uM int32
	var N6, N7, N8, iJ, fK, N9, Oa, Ob, Oc, bz, Od, fL, Oe, Of, Og, uN int32
	var Oh, Oi, uO, fM, uP, uQ, kX, Oj, Ok, bA, Ol, Om, On, fN, es, uR int32
	var uS, uT, Oo, Op, Oq, iK, uU, uV, uW, uX, uY, uZ, u0, u1, u2, u3 int32
	var Or, Os, cI, Ot, Ou, et, u4, kY, u5, Ov, cJ, u6, eu, u7, u8, u9 int32
	var va, vb, vc, vd, ve, vf, iL, vg, Ow, Ox, Oy, vh, vi, Oz, OA, cK int32
	var vj, OB, OC, ev, iM, ew, iN, vk, vl, vm, vn, S, vo, vp, vq, y int32
	var vr, vs, vt, N, vu, kZ, vv, OD, OE, j, vw, OF, OG, vx, vy, T int32
	var vz, vA, OH, OI, OJ, vB, vC, OK, OL, OM, vD, vE, ON, OO, OP, vF int32
	var vG, OQ, OR, OS, vH, vI, OT, OU, OV, OW, OX, OY, vJ, OZ, O0, vK int32
	var vL, vM, vN, fO, bm, vO, O1, O2, O3, O4, ae, vP, vQ, O5, O6, O7 int32
	var vR, vS, O8, O9, Pa, vT, vU, Pb, Pc, Pd, vV, vW, Pe, Pf, Pg, vX int32
	var vY, Ph, Pi, Pj, vZ, v0, Pk, Pl, Pm, k0, fP, Pn, Po, Pp, Pq, bY int32
	var Pr, v1, v2, v3, v4, v5, v6, v7, Ps, Pt, cL, v8, v9, Pu, Pv, Pw int32
	var wa, Px, Py, wb, wc, iO, wd, we, ex, aw, wf, wg, Pz, PA, PB, wh int32
	var wi, PC, PD, PE, wj, wk, PF, PG, PH, iP, fQ, PI, PJ, PK, PL, bB int32
	var PM, fR, PN, PO, PP, wl, PQ, PR, wm, wn, wo, wp, wq, PS, PT, aR int32
	var PU, iQ, PV, PW, ey, PX, k1, PY, cM, wr, fS, ws, wt, wu, wv, ww int32
	var ez, wx, wy, wz, wA, wB, wC, k2, wD, wE, PZ, P0, P1, k3, wF, wG int32
	var wH, wI, wJ, wK, wL, wM, wN, wO, aS, wP, k4, wQ, P2, P3, P4, wR int32
	var wS, P5, P6, P7, iR, fT, P8, P9, Qa, Qb, bZ, Qc, fU, wT, wU, Qd int32
	var Qe, Qf, wV, wW, bC, wX, wY, Qg, Qh, Qi, wZ, w0, Qj, Qk, Ql, iS int32
	var fV, Qm, Qn, Qo, Qp, b0, Qq, fW, w1, w2, Qr, Qs, Qt, w3, w4, aT int32
	var w5, k5, w6, Qu, Qv, Qw, w7, w8, Qx, Qy, Qz, iT, fX, QA, QB, QC int32
	var QD, b1, QE, fY, w9, xa, QF, QG, QH, xb, xc, QI, QJ, eA, xd, xe int32
	var QK, QL, QM, xf, xg, bn, xh, xi, QN, QO, QP, xj, xk, QQ, QR, QS int32
	var xl, xm, QT, QU, QV, iU, fZ, QW, QX, QY, QZ, b2, Q0, f0, xn, xo int32
	var Q1, Q2, Q3, xp, xq, ax, xr, iV, xs, Q4, Q5, Q6, xt, xu, Q7, Q8 int32
	var Q9, xv, xw, Ra, Rb, Rc, iW, f1, Rd, Re, Rf, Rg, b3, Rh, f2, xx int32
	var xy, Ri, Rj, Rk, xz, xA, xB, iX, Rl, xC, Rm, Rn, f, D, xD, b4 int32
	var xE, Ro, Rp, Rq, xF, xG, Rr, Rs, Rt, xH, xI, Ru, Rv, Rw, xJ, xK int32
	var Rx, Ry, Rz, xL, xM, RA, RB, RC, xN, xO, RD, RE, RF, xP, xQ, RG int32
	var RH, RI, RJ, RK, RL, xR, RM, RN, xS, xT, xU, xV, k6, RO, RP, eB int32
	var RQ, k7, RR, cN, xW, cO, xX, xY, xZ, x0, RS, RT, RU, x1, RV, RW int32
	var x2, x3, x4, x5, RX, RY, eC, RZ, k8, R0, cP, x6, cQ, x7, x8, x9 int32
	var ya, yb, R1, R2, R3, yc, R4, R5, yd, ye, yf, yg, R6, R7, eD, R8 int32
	var k9, R9, cR, yh, cS, yi, yj, yk, yl, ym, Sa, Sb, Sc, yn, Sd, Se int32
	var yo, yp, yq, yr, la, Sf, Sg, eE, Sh, lb, Si, cT, ys, cU, yt, yu int32
	var yv, yw, Sj, Sk, Sl, yx, Sm, Sn, yy, yz, yA, yB, So, Sp, eF, Sq int32
	var lc, Sr, cV, yC, cW, yD, yE, yF, yG, yH, Ss, St, Su, yI, Sv, Sw int32
	var yJ, yK, yL, yM, Sx, Sy, eG, Sz, ld, SA, cX, yN, cY, yO, yP, yQ int32
	var yR, yS, SB, SC, SD, yT, SE, SF, yU, yV, yW, yX, le, SG, SH, eH int32
	var SI, lf, SJ, cZ, yY, c0, yZ, y0, y1, y2, SK, SL, SM, y3, SN, SO int32
	var y4, y5, y6, y7, ay, y8, iY, y9, SP, SQ, SR, za, zb, SS, ST, SU int32
	var zc, zd, SV, SW, SX, lg, f3, SY, SZ, S0, S1, bD, S2, S3, lh, ze int32
	var f4, c1, zf, zg, S4, S5, S6, zh, S7, S8, zi, zj, zk, zl, bE, zm int32
	var zn, zo, S9, Ta, Tb, iZ, f5, Tc, Td, Te, Tf, bF, Tg, f6, Th, Ti int32
	var Tj, zp, Tk, Tl, zq, zr, zs, zt, zu, bG, zv, zw, Tm, Tn, To, zx int32
	var zy, Tp, Tq, Tr, i0, f7, Ts, Tt, Tu, Tv, bH, Tw, f8, Tx, Ty, Tz int32
	var zz, TA, TB, zA, zB, zC, zD, zE, TC, TD, TE, aU, TF, i1, TG, TH int32
	var eI, TI, i2, TJ, c2, zF, f9, zG, zH, zI, zJ, zK, eJ, zL, zM, zN int32
	var zO, TK, TL, TM, zP, zQ, zR, zS, zT, zU, zV, aV, zW, zX, TN, TO int32
	var TP, zY, zZ, TQ, TR, TS, z0, z1, TT, TU, TV, z2, z3, TW, TX, TY int32
	var i3, ga, TZ, T1, T2, T3, b5, T4, gb, z4, z5, T5, T6, T7, z6, z7 int32
	var ab, z8, gc, z9, T8, T9, Ua, Aa, Ab, Ub, Uc, Ud, Ac, Ad, Ue, Uf int32
	var Ug, Ae, Af, Uh, Ui, Uj, i4, gd, Uk, Ul, Um, Un, b6, Uo, ge, Ag int32
	var Ah, Up, Uq, Ur, Ai, Aj, bo, Ak, Al, Us, Ut, Uu, Am, An, Uv, Uw int32
	var Ux, Ao, Ap, Uy, Uz, UA, i5, gf, UB, UC, UD, UE, b7, UF, gg, Aq int32
	var Ar, UG, UH, UI, As, At, az, Au, i6, Av, UJ, UK, UL, Aw, Ax, UM int32
	var UN, UO, Ay, Az, UP, UQ, UR, i7, gh, US, UT, UU, UV, b8, UW, gi int32
	var AA, AB, UX, UY, UZ, AC, AD, bp, AE, AF, U0, U1, U2, AG, AH, U3 int32
	var U4, U5, AI, AJ, U6, U7, U8, i8, gj, U9, Va, Vb, Vc, b9, Vd, gk int32
	var AK, AL, Ve, Vf, Vg, AM, AN, aA, AO, i9, AP, Vh, Vi, Vj, AQ, AR int32
	var Vk, Vl, Vm, AS, AT, Vn, Vo, Vp, ja, gl, Vq, Vr, Vs, Vt, ca, Vu int32
	var gm, AU, AV, Vv, Vw, Vx, AW, AX, li, Vy, Vz, VA, VB, bI, AY, AZ int32
	var VC, VD, VE, A0, A1, VF, VG, VH, jb, gn, VI, VJ, VK, VL, cb, VM int32
	var gp, A2, A3, VN, VO, VP, A4, A5, aW, A6, lj, A7, VQ, VR, VS, A8 int32
	var A9, VT, VU, VV, jc, gq, VW, VX, VY, VZ, cc, V0, gr, Ba, Bb, V1 int32
	var V2, V3, Bc, Bd, bJ, Be, Bf, V4, V5, V6, Bg, Bh, V7, V8, V9, jd int32
	var gs, Wa, Wb, Wc, Wd, cd, We, gt, Bi, Bj, Wf, Wg, Wh, Bk, Bl, af int32
	var Bm, gu, Wi, Wj, Wk, Wl, lk, Wm, Wn, Wo, Wp, aB, Bn, Bo, Wq, Wr int32
	var Ws, je, Bp, Bq, Wt, Wu, Wv, Br, Bs, Ww, Wx, Wy, Bt, Bu, Wz, WA int32
	var WB, jf, gv, WC, WD, WE, WF, bK, WG, Bv, Bw, Bx, By, Bz, BA, ll int32
	var BB, WH, WI, WJ, BC, BD, WK, WL, U, WM, WN, aa, WO, WP, ce, BE int32
	var WQ, BF, WR, BG, WS, WT, ac, lm, BH, BI, WU, WV, cf, gw, WW, BJ int32
	var WX, BK, WY, WZ, aC, BL, BM, BN, W0, W1, cg, jg, W2, BO, W3, BP int32
	var W4, W5, aX, jh, BQ, BR, W6, W7, ch, ji, W8, BS, W9, BT, Xa, Xb int32
	var bq, BU, BV, BW, Xc, Xd, ci, Xe, BX, Xf, BY, Xg, Xh, bL, BZ, B0 int32
	var Xi, Xj, cj, B1, B2, B3, Xk, B4, Xl, B5, Xm, Xn, c3, B6, B7, eK int32
	var B8, B9, Ca, Cb, Cc, Cd, Ce, Cf, Cg, Ch, Ci, Cj, Ck, Cl, Cm, Cn int32
	var Co, Cp, Xo, Xp, Xq, Cq, Cr, ad, Cs, gx, Ct, Xr, Xs, Xt, Cu, Cv int32
	var Xu, Xv, Xw, Cw, Cx, Xx, Xy, Xz, Cy, Cz, XA, XB, XC, jj, gy, XD int32
	var XE, XF, XG, bM, XH, XI, ln, CA, gz, CB, XJ, XK, XL, CC, CD, aY int32
	var lo, CE, XM, XN, XO, CF, XP, XQ, XR, gA, lp, XS, XT, XU, XV, ck int32
	var XW, gB, CG, CH, XX, XY, XZ, CI, CJ, aZ, CK, lq, CL, X0, X1, X2 int32
	var CM, CN, X3, X4, X5, jk, gC, X6, X7, X8, X9, cl, Ya, gD, CO, Yb int32
	var Yc, Yd, CP, CQ, eL, CR, Ye, Yf, Yg, CS, CT, CU, CV, CW, CX, jl int32
	var jm, lr, jn, ls, jo, jp, jq, bN, bO, bP, gE, jr, js, gF, jt, lt int32
	var CY, CZ, C0, ju, br, bs, bt, C1, C2, C3, C4, C5, C6, lu, lv, eM int32
	var eN, eO, jv, a0, a1, a2, jw, jx, jy, lw, jz, O, P, Q, C7, jA int32
	var jB, jC, jD, jE, C8, c4, c5, c6, gG, aD, aE, aF, jF, C9, Da, Db int32
	var Dc, Dd, De, Df, c7, lx, Dg, Dh, Di, Dj, Dk, Dl, Dm, Dn, Do, Dp int32
	var Dq, gH, gI, gJ, gK, gL, gM, gN, ly, c8, c9, lz, lA, lB, lC, gO int32
	var Dr, Ds, Dt, Du, jG, lD, lE, lF, lG, lH, gP, lI, jH, jI, jJ, Dv int32
	var Dw, gQ, ag, ah, ai, aj, ak, al, jK, eP, eQ, Dx, Dy, Dz, DA, DB int32
	var DC, jL, DD, DE, eR, gR, gS, gT, gU, jM, lJ, lK, lL, lM, lN, lO int32
	var lP, lQ, DF, lR, gV, da, gW, gX, gY, gZ, g0, lS, DG, DH, DI, DJ int32
	var lT, DK, DL, DM, DN, DO, g1, g2, g3, g4, DP, eS, am, an, ao, g5 int32
	var DQ, DR, DS, DT, db, g6, g7, g8, lU, g9, ha, hb, hc, dc, dd, de int32
	var df, dg, DU, E, F, cm, cn, co, cp, jN, jO, jP, jQ, jR, dh, di int32
	var dj, dk, dl, dm, DV, DW, DX, DY, DZ, D0, D1, lV, lW, lX, lY, lZ int32
	var l1, l2, l3, D2, z, A, B, C, eT, aG, aH, aI, D3, hd, he, hf int32
	var V, W, X, Y, D4, D5, D6, D7, D8, D9, Ea, Eb, Ec, Ed, Ee, eU int32
	var eV, eW, eX, eY, eZ, e0, hg, hh, hi, hj, hk, hl, hm, hn, Ef, l int32
	var n, o, p, q, r, s, t, u, v, w, x, Eg, Eh, l4, dn, do int32
	var dp, dq, dr, ds, dt, du, dv, dw, dx, dy, Ei, Ej, e1, e2, e3, e4 int32
	var e5, e6, e7, e8, e9, fa, fb, ho, hp, hq, hr, hs, ht, hu, hv, hw int32
	var hx, hy, Ek, El, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, jS, jT int32
	var jU, jV, jW, jX, jY, jZ, j0, j1, Em, En, hz, hA, hB, hC, hD, hE int32
	var hF, hG, hH, a3, a4, a5, a6, a7, a8, a9, ba, bb, Eo, Ep, hI, hJ int32
	var hK, hL, dz, dA, hM, hN, Eq, Er, Es, Et, hO, hP, hQ, hR, hS, hT int32
	var Eu, Ev, hU, hV, hW, dB, hX, Ew, Ex, bQ, bR, bS, bT, Ey, Ez, EA int32
	var Yh, Yi, Yj, l5, l6, EB, EC, ED, EE, c, d, e, Yk, EF, Yl, Ym int32
	var l7, EG, j2, Yn, EH, EI, Yo, Yp, Yq, Yr, bU, Ys, Yt, EJ, l8, l9 int32
	var Yu, Yv int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ET, Jf, JR, Kk, KZ, Ly, L3, M1, Nk, ND, NX, Od, Ol, Pr, PM, PU
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Qc, Qq, QE, Q0, Rh, S2, Tg, Tw, TF, T4, Uo, UF, UW, Vd, Vu, VM
	_, _, _, _, _, _ = V0, We, WG, XH, XW, Ya
	EK = m.G0
	b = EK - 256
	m.G0 = b
	EL = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(EL)+uint32(_consts[12])))
	if ma == 0 {
		goto eD
	}
	if ma != l0 {
		goto eE
	}
	l8 = 0
	l9 = b
aT:
	m.G0 = l9 + 256
	return l8
eD:
	mb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < mb {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = mb + 1
eF:
	mc = m.G1
	*(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[12]))) = l0
	hY = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[13]))) = hY
	j3 = 0
	if hY != 0 {
		goto eG
	}
	c = b
	d = j3
	e = 1
a:
	Yk = m.G1
	EF = *(*int32)(unsafe.Add(a, uint32(Yk)+uint32(_consts[12])))
	if EF == 0 {
		goto eH
	}
	Yl = m.G1
	Ym = *(*int32)(unsafe.Add(a, uint32(Yl)+uint32(_consts[13])))
	if d^1|base.B2i32(Ym == 0) != 0 {
		j2 = EF
		goto eI
	}
	l7 = m.G1
	Fn5020(m, l7+16917, e, l7+1555)
	a = m.M
	EG = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[12])))
	if EG == 0 {
		bU = c
		goto o
	}
	j2 = EG
eI:
	Yn = m.G1
	*(*int32)(unsafe.Add(a, uint32(Yn)+uint32(_consts[12]))) = 0
	EH = *(*int32)(unsafe.Add(a, uint32(j2)))
	if 1073741823 < EH {
		bU = c
		goto o
	}
	EI = EH + -1
	*(*int32)(unsafe.Add(a, uint32(j2))) = EI
	if EI != 0 {
		bU = c
		goto o
	}
	m.Env.X_Py_Dealloc(m, j2)
	a = m.M
	bU = c
o:
	Ys = m.G1
	Yt = *(*int32)(unsafe.Add(a, uint32(Ys)+uint32(_consts[12])))
	if Yt != 0 {
		goto eJ
	}
	EJ = -1
eK:
	l8 = EJ
	l9 = bU
	goto aT
eE:
	EM = m.G1
	EN = m.G6
	EO = *(*int32)(unsafe.Add(a, uint32(EN)))
	m.Env.PyErr_SetString(m, EO, EM+118816)
	a = m.M
	l8 = -1
	l9 = b
	goto aT
eG:
	md = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < md {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(hY))) = md + 1
eL:
	me = m.G1
	mf = m.Env.PyImport_AddModuleRef(m, me+19681)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[14]))) = mf
	if mf == 0 {
		c = b
		d = j3
		e = 1
		goto a
	}
	mg = m.G1
	mh = m.Env.PyImport_AddModuleRef(m, mg+63466)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[15]))) = mh
	if mh == 0 {
		c = b
		d = j3
		e = 1
		goto a
	}
	mi = 0
	j4 = m.G1
	EP = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[12])))
	EQ = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[14])))
	ER = m.Env.PyObject_SetAttrString(m, EP, j4+95811, EQ)
	a = m.M
	if !(mi <= ER) {
		c = b
		d = mi
		e = 1
		goto a
	}
	ES = m.G7
	j5 = *(*int32)(unsafe.Add(a, uint32(ES)))
	if j5&-65536 == 51314688 {
		goto eM
	}
	mj = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(j5) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(j5)>>(uint(mj)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	j6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j6 + 16922
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j6 + 54375
	mk = b + 48
	ET = m.Env.PyOS_snprintf(m, mk, int32(200), j6+72655, b+mj)
	a = m.M
	ml = 1
	j7 = 0
	EU = m.Env.PyErr_WarnEx(m, j7, mk, ml)
	a = m.M
	if EU < j7 {
		c = b
		d = j7
		e = ml
		goto a
	}
eM:
	mm = 0
	EV = m.G1
	mn = m.Env.PyTuple_New(m, mm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(EV)+uint32(_consts[16]))) = mn
	if mn == 0 {
		c = b
		d = mm
		e = 1
		goto a
	}
	mo = 0
	mp = m.G1
	mq = m.Env.PyBytes_FromStringAndSize(m, mp+125320, mo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[17]))) = mq
	if mq == 0 {
		c = b
		d = mo
		e = 1
		goto a
	}
	mr = 0
	ms = m.G1
	mt = m.Env.PyUnicode_FromStringAndSize(m, ms+125320, mr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[18]))) = mt
	if mt == 0 {
		c = b
		d = mr
		e = 1
		goto a
	}
	j8 = 0
	ap = m.Env.PyBytes_FromStringAndSize(m, j8, int32(13048))
	a = m.M
	if ap == j8 {
		c = b
		d = j8
		e = 1
		goto a
	}
	fm = ap + 16
	mu = 0
	mv = mu
	j9 = mu
eN:
	EW = m.G1
	EX = int32(*(*uint8)(unsafe.Add(a, uint32(EW+359872+j9))))
	dC = mv
	hZ = EX | 65280
	cq = j9 + 1
eO:
	if hZ&1 == 0 {
		goto eP
	}
	EY = m.G1
	EZ = int32(*(*uint8)(unsafe.Add(a, uint32(EY+359872+cq))))
	*(*uint8)(unsafe.Add(a, uint32(fm+dC))) = uint8(EZ)
	mw = 1
	h1 = dC + mw
	h2 = cq + mw
eQ:
	if 13048 <= uint32(h1) {
		goto eR
	}
	if hZ&512 == 0 {
		mv = h1
		j9 = h2
		goto eN
	}
	dC = h1
	hZ = int32(uint32(hZ) >> 1)
	cq = h2
	goto eO
eR:
	if h2 != 6376 {
		goto eS
	}
	ke = 0
	kf = ke
	h3 = ke
	kg = ke
eT:
	E3 = m.G1
	E4 = int32(*(*uint16)(unsafe.Add(a, uint32(E3+358320+h3))))
	mA = E4 & 1023
	mB = 0
	h4 = m.Env.PyUnicode_DecodeUTF8(m, fm+kf, mA, mB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h4
	if h4 == mB {
		h5 = h4
		goto aU
	}
	if uint32(kg) < 91 {
		h5 = h4
		goto aU
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	E5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	h5 = E5
aU:
	if h5 != 0 {
		goto eU
	}
	mC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < mC {
		goto aV
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = mD
	if mD != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aV:
	c = b
	d = 0
	e = 1
	goto a
eP:
	mx = cq + 2
	E0 = m.G1
	my = E0 + 359872 + cq
	mz = int32(*(*int8)(unsafe.Add(a, uint32(my))))
	ka = mz & 255
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(my+1))))
	if mz <= -1 {
		goto eV
	}
	kb = mx
	h0 = fn
	kc = ka
aW:
	kd = h0 + 3
	if kd == 0 {
		goto eW
	}
	base.MemoryCopy(m, fm+dC, fm+(dC-(kc+h0))+-3, kd)
eW:
	h1 = kd + dC
	h2 = kb
	goto eQ
eV:
	if !(base.I32_extend8_s(fn) < 0) {
		kb = mx
		h0 = fn & 31
		kc = fn<<2&384 + ka
		goto aW
	}
	E1 = m.G1
	E2 = int32(*(*uint8)(unsafe.Add(a, uint32(E1+359872+cq+2))))
	kb = cq + 3
	h0 = E2
	kc = fn<<7&16256 + ka
	goto aW
aX:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	c = b
	d = ED
	e = EE
	goto a
eS:
	Yh = m.G1
	Yi = m.G6
	Yj = *(*int32)(unsafe.Add(a, uint32(Yi)))
	m.Env.PyErr_SetString(m, Yj, Yh+71636)
	a = m.M
	l5 = 0
	l6 = 1
	EB = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < EB {
		c = b
		d = l5
		e = l6
		goto a
	}
	EC = EB + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = EC
	if EC != 0 {
		c = b
		d = l5
		e = l6
		goto a
	}
	ED = l5
	EE = l6
	goto aX
eX:
	kh = mE
	h6 = -128
eY:
	mG = m.G1
	E7 = int32(*(*uint16)(unsafe.Add(a, uint32(mG+359744+h6+128))))
	mH = E7 & 1023
	mI = m.Env.PyBytes_FromStringAndSize(m, fm+kh, mH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mG+993572+h6+1868))) = mI
	if mI != 0 {
		goto eZ
	}
	ki = 0
	kj = 1
	mJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < mJ {
		c = b
		d = ki
		e = kj
		goto a
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = mK
	if mK == 0 {
		ED = ki
		EE = kj
		goto aX
	}
	c = b
	d = ki
	e = kj
	goto a
eU:
	E6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(E6+993572+h3+316))) = h5
	mE = kf + mA
	mF = kg + 1
	if mF != 356 {
		kf = mE
		h3 = h3 + 4
		kg = mF
		goto eT
	}
	goto eX
e0:
	mM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < mM {
		goto aY
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = mN
	if mN != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aY:
	kk = 316
e1:
	fo = 0
	mO = 1
	E8 = m.G1
	E9 = *(*int32)(unsafe.Add(a, uint32(E8+993572+kk)))
	Fa = m.Env.PyObject_Hash(m, E9)
	a = m.M
	if Fa == -1 {
		c = b
		d = fo
		e = mO
		goto a
	}
	mP = kk + 4
	if mP != 1868 {
		kk = mP
		goto e1
	}
	Fb = m.G1
	mQ = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Fb)+uint32(_consts[19]))) = mQ
	if mQ == 0 {
		c = b
		d = fo
		e = mO
		goto a
	}
	h7 = 1
	Fc = m.G1
	mR = m.Env.PyLong_FromLong(m, h7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Fc)+uint32(_consts[20]))) = mR
	if mR == 0 {
		c = b
		d = fo
		e = h7
		goto a
	}
	Fd = m.G1
	mS = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Fd)+uint32(_consts[21]))) = mS
	if mS == 0 {
		c = b
		d = fo
		e = h7
		goto a
	}
	Fe = m.G1
	mT = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Fe)+uint32(_consts[22]))) = mT
	if mT == 0 {
		c = b
		d = fo
		e = h7
		goto a
	}
	Ff = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ff != 0 {
		goto g
	}
	Fg = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = Fg
	mU = 1
	fp = m.Env.PyTuple_Pack(m, mU, b)
	a = m.M
	if fp == 0 {
		goto e2
	}
	mV = m.G1
	mW = Fn5000(m, 0, mV+840320, fp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[23]))) = mW
	mX = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < mX {
		mZ = mW
		goto e3
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = mY
	if mY != 0 {
		goto e4
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
e4:
	Fh = m.G1
	Fi = *(*int32)(unsafe.Add(a, uint32(Fh)+uint32(_consts[23])))
	mZ = Fi
e3:
	if mZ != 0 {
		goto aZ
	}
e2:
	Fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if Fj == 0 {
		goto aZ
	}
	c = b
	d = 1
	e = mU
	goto a
eZ:
	mL = h6 + 4
	if mL != 0 {
		kh = kh + mH
		h6 = mL
		goto eY
	}
	goto e0
g:
	EA = 1
	c = b
	d = EA
	e = EA
	goto a
aZ:
	Fk = m.Env.PyErr_Occurred(m)
	a = m.M
	if Fk != 0 {
		goto g
	}
	m0 = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if m0 == 0 {
		goto L
	}
	Fl = m.G1
	fq = m.Env.PyUnicode_FromStringAndSize(m, Fl+105021, int32(9))
	a = m.M
	if fq == 0 {
		goto L
	}
	fr = m.Env.PyObject_GetItem(m, m0, fq)
	a = m.M
	m1 = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < m1 {
		goto a0
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = m2
	if m2 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
a0:
	if fr == 0 {
		goto L
	}
	m3 = m.Env.PyObject_IsTrue(m, fr)
	a = m.M
	m4 = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < m4 {
		goto a1
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = m5
	if m5 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
a1:
	if m3 == -1 {
		goto L
	}
	Fm = m.G1
	*(*int32)(unsafe.Add(a, uint32(Fm)+uint32(_consts[24]))) = m3
e5:
	kl = m.G1
	Fp = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[23])))
	m7 = Fn5000(m, Fp, kl+840408, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[25]))) = m7
	if m7 != 0 {
		goto e6
	}
	Fq = m.Env.PyErr_Occurred(m)
	a = m.M
	if Fq != 0 {
		goto g
	}
e6:
	Fr = m.G1
	Fs = *(*int32)(unsafe.Add(a, uint32(Fr)+uint32(_consts[26])))
	if Fs == 0 {
		goto e7
	}
	km = m.G1
	Ft = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[12])))
	Fu = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[27])))
	Fv = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[28])))
	Fw = m.Env.PyObject_SetAttr(m, Ft, Fu, Fv)
	a = m.M
	if Fw < 0 {
		goto g
	}
e7:
	kn = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if kn == 0 {
		goto g
	}
	Fx = m.G1
	Fy = m.Env.PyDict_GetItemString(m, kn, Fx+16922)
	a = m.M
	if Fy != 0 {
		goto e8
	}
	m8 = m.G1
	Fz = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[12])))
	FA = m.Env.PyDict_SetItemString(m, kn, m8+16922, Fz)
	a = m.M
	if FA < 0 {
		goto g
	}
e8:
	FB = Fn5001(m)
	a = m.M
	if FB < 0 {
		goto g
	}
	FC = Fn5002(m)
	a = m.M
	if FC < 0 {
		goto g
	}
	FD = Fn5003(m)
	a = m.M
	if FD < 0 {
		goto g
	}
	FE = Fn5004(m)
	a = m.M
	if FE < 0 {
		goto g
	}
	FF = Fn5005(m)
	a = m.M
	if FF < 0 {
		goto g
	}
	FG = Fn5006(m)
	a = m.M
	if FG < 0 {
		goto g
	}
	FH = Fn5007(m)
	a = m.M
	if FH < 0 {
		goto g
	}
	g = 1
	FI = Fn5008(m)
	a = m.M
	if 0 <= FI {
		goto e9
	}
	c = b
	d = g
	e = 1
	goto a
L:
	m6 = 1
	Fn = m.G1
	*(*int32)(unsafe.Add(a, uint32(Fn)+uint32(_consts[24]))) = m6
	Fo = m.Env.PyErr_Occurred(m)
	a = m.M
	if Fo == 0 {
		goto e5
	}
	c = b
	d = 1
	e = m6
	goto a
e9:
	fs = 0
	FJ = m.G1
	FK = *(*int32)(unsafe.Add(a, uint32(FJ)+uint32(_consts[29])))
	dD = Fn5009(m, FK, fs, fs, fs, fs)
	a = m.M
	if dD == 0 {
		c = b
		d = g
		e = 5
		goto a
	}
	m9 = m.G1
	FL = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[13])))
	FM = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[29])))
	FN = m.Env.PyDict_SetItem(m, FL, FM, dD)
	a = m.M
	if 0 <= FN {
		goto fa
	}
	hd = dD
	he = 5
	hf = fs
M:
	V = hd
	W = he
	X = 0
	Y = hf
f:
	D4 = V
	D5 = W
	D6 = X
	D7 = 0
	D8 = Y
fb:
	D9 = D4
	Ea = D5
	Eb = D6
	Ec = 0
	Ed = D7
	Ee = D8
fc:
	eU = D9
	eV = Ea
	eW = Eb
	eX = Ec
	eY = Ed
	eZ = Ee
	e0 = 0
C:
	hg = eU
	hh = eV
	hi = eW
	hj = eX
	hk = eY
	hl = eZ
	hm = e0
	hn = 0
N:
	Ef = 0
	l = hg
	n = b
	o = g
	p = hh
	q = hi
	r = Ef
	s = hj
	t = hk
	u = hl
	v = Ef
	w = hm
	x = hn
b:
	Eg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Eg {
		goto a2
	}
	Eh = Eg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Eh
	if Eh != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a2:
	l4 = 0
	if r == l4 {
		e1 = n
		e2 = o
		e3 = p
		e4 = q
		e5 = s
		e6 = t
		e7 = u
		e8 = v
		e9 = w
		fa = l4
		fb = x
		goto O
	}
	dn = n
	do = o
	dp = p
	dq = q
	dr = r
	ds = s
	dt = t
	du = u
	dv = v
	dw = w
	dx = l4
	dy = x
P:
	Ei = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < Ei {
		e1 = dn
		e2 = do
		e3 = dp
		e4 = dq
		e5 = ds
		e6 = dt
		e7 = du
		e8 = dv
		e9 = dw
		fa = dx
		fb = dy
		goto O
	}
	Ej = Ei + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = Ej
	if Ej != 0 {
		e1 = dn
		e2 = do
		e3 = dp
		e4 = dq
		e5 = ds
		e6 = dt
		e7 = du
		e8 = dv
		e9 = dw
		fa = dx
		fb = dy
		goto O
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
	e1 = dn
	e2 = do
	e3 = dp
	e4 = dq
	e5 = ds
	e6 = dt
	e7 = du
	e8 = dv
	e9 = dw
	fa = dx
	fb = dy
O:
	if e8 == 0 {
		fc = e1
		fd = e2
		fe = e3
		ff = e4
		fg = e5
		fh = e6
		fi = e7
		fj = e9
		fk = fa
		fl = fb
		goto Q
	}
	ho = e1
	hp = e2
	hq = e3
	hr = e4
	hs = e5
	ht = e6
	hu = e7
	hv = e8
	hw = e9
	hx = fa
	hy = fb
a3:
	Ek = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < Ek {
		fc = ho
		fd = hp
		fe = hq
		ff = hr
		fg = hs
		fh = ht
		fi = hu
		fj = hw
		fk = hx
		fl = hy
		goto Q
	}
	El = Ek + -1
	*(*int32)(unsafe.Add(a, uint32(hv))) = El
	if El != 0 {
		fc = ho
		fd = hp
		fe = hq
		ff = hr
		fg = hs
		fh = ht
		fi = hu
		fj = hw
		fk = hx
		fl = hy
		goto Q
	}
	m.Env.X_Py_Dealloc(m, hv)
	a = m.M
	fc = ho
	fd = hp
	fe = hq
	ff = hr
	fg = hs
	fh = ht
	fi = hu
	fj = hw
	fk = hx
	fl = hy
Q:
	if fl == 0 {
		hz = fc
		hA = fd
		hB = fe
		hC = ff
		hD = fg
		hE = fh
		hF = fi
		hG = fj
		hH = fk
		goto ac
	}
	jS = fc
	jT = fd
	jU = fe
	jV = ff
	jW = fg
	jX = fh
	jY = fi
	jZ = fj
	j0 = fk
	j1 = fl
fd:
	Em = *(*int32)(unsafe.Add(a, uint32(j1)))
	if 1073741823 < Em {
		hz = jS
		hA = jT
		hB = jU
		hC = jV
		hD = jW
		hE = jX
		hF = jY
		hG = jZ
		hH = j0
		goto ac
	}
	En = Em + -1
	*(*int32)(unsafe.Add(a, uint32(j1))) = En
	if En != 0 {
		hz = jS
		hA = jT
		hB = jU
		hC = jV
		hD = jW
		hE = jX
		hF = jY
		hG = jZ
		hH = j0
		goto ac
	}
	m.Env.X_Py_Dealloc(m, j1)
	a = m.M
	hz = jS
	hA = jT
	hB = jU
	hC = jV
	hD = jW
	hE = jX
	hF = jY
	hG = jZ
	hH = j0
ac:
	if hG == 0 {
		hI = hz
		hJ = hA
		hK = hB
		hL = hC
		dz = hD
		dA = hE
		hM = hF
		hN = hH
		goto ad
	}
	a3 = hz
	a4 = hA
	a5 = hB
	a6 = hC
	a7 = hD
	a8 = hE
	a9 = hF
	ba = hG
	bb = hH
p:
	Eo = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < Eo {
		hI = a3
		hJ = a4
		hK = a5
		hL = a6
		dz = a7
		dA = a8
		hM = a9
		hN = bb
		goto ad
	}
	Ep = Eo + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = Ep
	if Ep != 0 {
		hI = a3
		hJ = a4
		hK = a5
		hL = a6
		dz = a7
		dA = a8
		hM = a9
		hN = bb
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	hI = a3
	hJ = a4
	hK = a5
	hL = a6
	dz = a7
	dA = a8
	hM = a9
	hN = bb
ad:
	if dz == 0 {
		goto ae
	}
	Eq = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < Eq {
		goto ae
	}
	Er = Eq + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = Er
	if Er != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
ae:
	if dA == 0 {
		goto af
	}
	Es = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < Es {
		goto af
	}
	Et = Es + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = Et
	if Et != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
af:
	if hL == 0 {
		hU = hI
		hV = hJ
		hW = hK
		dB = hM
		hX = hN
		goto ag
	}
	hO = hI
	hP = hJ
	hQ = hK
	hR = hL
	hS = hM
	hT = hN
a4:
	Eu = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < Eu {
		hU = hO
		hV = hP
		hW = hQ
		dB = hS
		hX = hT
		goto ag
	}
	Ev = Eu + -1
	*(*int32)(unsafe.Add(a, uint32(hR))) = Ev
	if Ev != 0 {
		hU = hO
		hV = hP
		hW = hQ
		dB = hS
		hX = hT
		goto ag
	}
	m.Env.X_Py_Dealloc(m, hR)
	a = m.M
	hU = hO
	hV = hP
	hW = hQ
	dB = hS
	hX = hT
ag:
	if dB == 0 {
		goto ah
	}
	Ew = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < Ew {
		goto ah
	}
	Ex = Ew + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = Ex
	if Ex != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
ah:
	if hX == 0 {
		c = hU
		d = hV
		e = hW
		goto a
	}
	bQ = hU
	bR = hV
	bS = hW
	bT = hX
y:
	Ey = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < Ey {
		c = bQ
		d = bR
		e = bS
		goto a
	}
	Ez = Ey + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = Ez
	if Ez != 0 {
		c = bQ
		d = bR
		e = bS
		goto a
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	c = bQ
	d = bR
	e = bS
	goto a
fa:
	na = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < na {
		goto a5
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = nb
	if nb != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
a5:
	nc = m.G1
	FO = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = FO
	ko = 0
	FP = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[31])))
	cr = Fn5009(m, FP, b+48, 1, ko, ko)
	a = m.M
	if cr == 0 {
		c = b
		d = 1
		e = 6
		goto a
	}
	nd = 6
	FQ = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(FQ)+uint32(_consts[30])))
	dE = Fn5010(m, cr, ne)
	a = m.M
	if dE == 0 {
		aG = cr
		aH = nd
		aI = ko
		goto j
	}
	nf = 0
	FR = m.G1
	FS = *(*int32)(unsafe.Add(a, uint32(FR)+uint32(_consts[13])))
	FT = m.Env.PyDict_SetItem(m, FS, ne, dE)
	a = m.M
	if FT < nf {
		z = cr
		A = nd
		B = dE
		C = nf
		goto c
	}
	ng = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < ng {
		goto a6
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = nh
	if nh != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
a6:
	ni = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < ni {
		goto a7
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = nj
	if nj != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
a7:
	kp = m.G1
	FU = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = FU
	FV = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = FV
	kq = 0
	FW = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[34])))
	bc = Fn5009(m, FW, b+48, 2, kq, kq)
	a = m.M
	if bc != 0 {
		goto fe
	}
	c = b
	d = 1
	e = 7
	goto a
j:
	D3 = 0
	D4 = aG
	D5 = aH
	D6 = D3
	D7 = aI
	D8 = D3
	goto fb
c:
	eT = 0
	l = z
	n = b
	o = g
	p = A
	q = eT
	r = B
	s = eT
	t = eT
	u = eT
	v = C
	w = eT
	x = eT
	goto b
fe:
	nk = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[33])))
	h8 = 7
	nm = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[32])))
	dF = Fn5010(m, bc, nm)
	a = m.M
	if dF == 0 {
		aG = bc
		aH = h8
		aI = kq
		goto j
	}
	nn = 0
	FX = m.G1
	FY = *(*int32)(unsafe.Add(a, uint32(FX)+uint32(_consts[13])))
	FZ = m.Env.PyDict_SetItem(m, FY, nm, dF)
	a = m.M
	if FZ < nn {
		cm = bc
		cn = h8
		co = dF
		cp = nn
		goto q
	}
	no = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < no {
		goto a8
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = np
	if np != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
a8:
	dG = Fn5010(m, bc, nl)
	a = m.M
	if dG == 0 {
		E = bc
		F = h8
		goto d
	}
	nq = 0
	F0 = m.G1
	F1 = *(*int32)(unsafe.Add(a, uint32(F0)+uint32(_consts[13])))
	F2 = m.Env.PyDict_SetItem(m, F1, nl, dG)
	a = m.M
	if F2 < nq {
		z = bc
		A = h8
		B = dG
		C = nq
		goto c
	}
	nr = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < nr {
		goto a9
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = ns
	if ns != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
a9:
	nt = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < nt {
		goto ba
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = nu
	if nu != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ba:
	F3 = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(F3)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nv
	kr = 0
	cs = Fn5009(m, nv, b+48, 1, kr, kr)
	a = m.M
	if cs != 0 {
		goto ff
	}
	c = b
	d = 1
	e = 8
	goto a
ai:
	D2 = 0
	l = lV
	n = b
	o = g
	p = lW
	q = lX
	r = lY
	s = lZ
	t = l1
	u = l2
	v = D2
	w = l3
	x = D2
	goto b
bb:
	lV = DV
	lW = DW
	lX = DX
	lY = DY
	lZ = DZ
	l1 = D0
	l2 = D1
	l3 = 0
	goto ai
r:
	DV = dh
	DW = di
	DX = dj
	DY = dk
	DZ = 0
	D0 = dl
	D1 = dm
	goto bb
R:
	dh = jN
	di = jO
	dj = 0
	dk = jP
	dl = jQ
	dm = jR
	goto r
q:
	jN = cm
	jO = cn
	jP = co
	jQ = cp
	jR = 0
	goto R
d:
	hd = E
	he = F
	hf = 0
	goto M
ff:
	nw = 8
	F4 = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(F4)+uint32(_consts[35])))
	dH = Fn5010(m, cs, nx)
	a = m.M
	if dH == 0 {
		aG = cs
		aH = nw
		aI = kr
		goto j
	}
	ny = 0
	F5 = m.G1
	F6 = *(*int32)(unsafe.Add(a, uint32(F5)+uint32(_consts[13])))
	F7 = m.Env.PyDict_SetItem(m, F6, nx, dH)
	a = m.M
	if F7 < ny {
		z = cs
		A = nw
		B = dH
		C = ny
		goto c
	}
	nz = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < nz {
		goto bc
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = nA
	if nA != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
bc:
	nB = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < nB {
		goto bd
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = nC
	if nC != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
bd:
	ks = m.G1
	F8 = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F8
	F9 = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F9
	kt = 0
	Ga = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[38])))
	bd = Fn5009(m, Ga, b+48, 2, kt, kt)
	a = m.M
	if bd == 0 {
		c = b
		d = 1
		e = 9
		goto a
	}
	nD = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[37])))
	h9 = 9
	nF = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[36])))
	dI = Fn5010(m, bd, nF)
	a = m.M
	if dI == 0 {
		aG = bd
		aH = h9
		aI = kt
		goto j
	}
	nG = 0
	Gb = m.G1
	Gc = *(*int32)(unsafe.Add(a, uint32(Gb)+uint32(_consts[13])))
	Gd = m.Env.PyDict_SetItem(m, Gc, nF, dI)
	a = m.M
	if Gd < nG {
		cm = bd
		cn = h9
		co = dI
		cp = nG
		goto q
	}
	nH = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < nH {
		goto be
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = nI
	if nI != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
be:
	dJ = Fn5010(m, bd, nE)
	a = m.M
	if dJ == 0 {
		E = bd
		F = h9
		goto d
	}
	nJ = 0
	Ge = m.G1
	Gf = *(*int32)(unsafe.Add(a, uint32(Ge)+uint32(_consts[13])))
	Gg = m.Env.PyDict_SetItem(m, Gf, nE, dJ)
	a = m.M
	if Gg < nJ {
		z = bd
		A = h9
		B = dJ
		C = nJ
		goto c
	}
	nK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < nK {
		goto bf
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = nL
	if nL != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
bf:
	nM = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < nM {
		goto bg
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = nN
	if nN != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bg:
	ku = m.G1
	Gh = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Gh
	Yu = *(*int64)(unsafe.Add(a, uint32(ku)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = Yu
	kv = 0
	Gi = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[41])))
	aq = Fn5009(m, Gi, b+48, 3, kv, kv)
	a = m.M
	if aq == 0 {
		c = b
		d = 1
		e = 10
		goto a
	}
	kw = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[42])))
	nP = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[40])))
	dK = 10
	nQ = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[39])))
	dL = Fn5010(m, aq, nQ)
	a = m.M
	if dL == 0 {
		aG = aq
		aH = dK
		aI = kv
		goto j
	}
	nR = 0
	Gj = m.G1
	Gk = *(*int32)(unsafe.Add(a, uint32(Gj)+uint32(_consts[13])))
	Gl = m.Env.PyDict_SetItem(m, Gk, nQ, dL)
	a = m.M
	if Gl < nR {
		cm = aq
		cn = dK
		co = dL
		cp = nR
		goto q
	}
	nS = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < nS {
		goto bh
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = nT
	if nT != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
bh:
	dM = Fn5010(m, aq, nP)
	a = m.M
	if dM == 0 {
		E = aq
		F = dK
		goto d
	}
	nU = 0
	Gm = m.G1
	Gn = *(*int32)(unsafe.Add(a, uint32(Gm)+uint32(_consts[13])))
	Go = m.Env.PyDict_SetItem(m, Gn, nP, dM)
	a = m.M
	if Go < nU {
		cm = aq
		cn = dK
		co = dM
		cp = nU
		goto q
	}
	nV = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < nV {
		goto bi
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = nW
	if nW != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
bi:
	dN = Fn5010(m, aq, nO)
	a = m.M
	if dN == 0 {
		E = aq
		F = dK
		goto d
	}
	nX = 0
	Gp = m.G1
	Gq = *(*int32)(unsafe.Add(a, uint32(Gp)+uint32(_consts[13])))
	Gr = m.Env.PyDict_SetItem(m, Gq, nO, dN)
	a = m.M
	if Gr < nX {
		z = aq
		A = dK
		B = dN
		C = nX
		goto c
	}
	nY = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < nY {
		goto bj
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = nZ
	if nZ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
bj:
	n0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < n0 {
		goto bk
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = n1
	if n1 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bk:
	ft = m.G1
	Gs = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Gs
	Gt = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Gt
	Gu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Gu
	Gv = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Gv
	kx = 0
	Gw = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[47])))
	Z = Fn5009(m, Gw, b+48, 4, kx, kx)
	a = m.M
	if Z == 0 {
		c = b
		d = 1
		e = 11
		goto a
	}
	ia = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[46])))
	n3 = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[45])))
	n4 = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[44])))
	bV = 11
	n5 = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[43])))
	dO = Fn5010(m, Z, n5)
	a = m.M
	if dO == 0 {
		aG = Z
		aH = bV
		aI = kx
		goto j
	}
	n6 = 0
	Gx = m.G1
	Gy = *(*int32)(unsafe.Add(a, uint32(Gx)+uint32(_consts[13])))
	Gz = m.Env.PyDict_SetItem(m, Gy, n5, dO)
	a = m.M
	if Gz < n6 {
		cm = Z
		cn = bV
		co = dO
		cp = n6
		goto q
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < n7 {
		goto bl
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = n8
	if n8 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
bl:
	dP = Fn5010(m, Z, n4)
	a = m.M
	if dP == 0 {
		E = Z
		F = bV
		goto d
	}
	n9 = 0
	GA = m.G1
	GB = *(*int32)(unsafe.Add(a, uint32(GA)+uint32(_consts[13])))
	GC = m.Env.PyDict_SetItem(m, GB, n4, dP)
	a = m.M
	if GC < n9 {
		cm = Z
		cn = bV
		co = dP
		cp = n9
		goto q
	}
	oa = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < oa {
		goto bm
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = ob
	if ob != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
bm:
	dQ = Fn5010(m, Z, n3)
	a = m.M
	if dQ == 0 {
		E = Z
		F = bV
		goto d
	}
	oc = 0
	GD = m.G1
	GE = *(*int32)(unsafe.Add(a, uint32(GD)+uint32(_consts[13])))
	GF = m.Env.PyDict_SetItem(m, GE, n3, dQ)
	a = m.M
	if GF < oc {
		cm = Z
		cn = bV
		co = dQ
		cp = oc
		goto q
	}
	od = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < od {
		goto bn
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = oe
	if oe != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
bn:
	dR = Fn5010(m, Z, n2)
	a = m.M
	if dR == 0 {
		E = Z
		F = bV
		goto d
	}
	of = 0
	GG = m.G1
	GH = *(*int32)(unsafe.Add(a, uint32(GG)+uint32(_consts[13])))
	GI = m.Env.PyDict_SetItem(m, GH, n2, dR)
	a = m.M
	if GI < of {
		z = Z
		A = bV
		B = dR
		C = of
		goto c
	}
	og = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < og {
		goto bo
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = oh
	if oh != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
bo:
	oi = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < oi {
		goto bp
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = oj
	if oj != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bp:
	ok = m.G1
	GJ = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = GJ
	ky = 0
	GK = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[49])))
	ct = Fn5009(m, GK, b+48, 1, ky, ky)
	a = m.M
	if ct == 0 {
		c = b
		d = 1
		e = 12
		goto a
	}
	ol = 12
	GL = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(GL)+uint32(_consts[48])))
	dS = Fn5010(m, ct, om)
	a = m.M
	if dS == 0 {
		aG = ct
		aH = ol
		aI = ky
		goto j
	}
	on = 0
	GM = m.G1
	GN = *(*int32)(unsafe.Add(a, uint32(GM)+uint32(_consts[13])))
	GO = m.Env.PyDict_SetItem(m, GN, om, dS)
	a = m.M
	if GO < on {
		z = ct
		A = ol
		B = dS
		C = on
		goto c
	}
	oo = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < oo {
		goto bq
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = op
	if op != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
bq:
	oq = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < oq {
		goto br
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = or
	if or != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
br:
	bW = m.G1
	GP = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = GP
	GQ = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = GQ
	GR = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = GR
	GS = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = GS
	GT = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = GT
	GU = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = GU
	GV = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = GV
	GW = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[57])))
	os = 0
	dT = Fn5009(m, GW, b+48, 7, os, os)
	a = m.M
	if dT == 0 {
		c = b
		d = 1
		e = 13
		goto a
	}
	cu = m.G1
	GX = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = GX
	GY = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = GY
	GZ = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = GZ
	G2 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G2
	G4 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G4
	G9 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G9
	Ha = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Ha
	kz = 0
fg:
	ot = *(*int32)(unsafe.Add(a, uint32(b+48+kz)))
	dU = Fn5010(m, dT, ot)
	a = m.M
	if dU == 0 {
		goto bs
	}
	Hb = m.G1
	Hc = *(*int32)(unsafe.Add(a, uint32(Hb)+uint32(_consts[13])))
	Hd = m.Env.PyDict_SetItem(m, Hc, ot, dU)
	a = m.M
	if Hd < 0 {
		goto bs
	}
	ou = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < ou {
		goto bt
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = ov
	if ov != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
bt:
	ow = kz + 4
	if ow != 28 {
		kz = ow
		goto fg
	}
	ox = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < ox {
		goto bu
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = oy
	if oy != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
bu:
	kA = m.G1
	Yv = *(*int64)(unsafe.Add(a, uint32(kA)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Yv
	He = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = He
	kB = 0
	Hf = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[60])))
	ar = Fn5009(m, Hf, b+48, 3, kB, kB)
	a = m.M
	if ar != 0 {
		goto fh
	}
	c = b
	d = 1
	e = 15
	goto a
s:
	DU = 0
	DV = dc
	DW = dd
	DX = DU
	DY = de
	DZ = df
	D0 = DU
	D1 = dg
	goto bb
D:
	dc = g9
	dd = ha
	de = hb
	df = hc
	dg = 0
	goto s
E:
	lU = 0
	D9 = g6
	Ea = g7
	Eb = lU
	Ec = g8
	Ed = lU
	Ee = lU
	goto fc
bv:
	pN = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < pN {
		goto bw
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = pO
	if pO != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bw:
	if pM == 0 {
		goto S
	}
	kJ = m.G1
	In = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = In
	Io = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[62])))
	Ip = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[63])))
	cy = Fn5009(m, Io, b+48, 1, Ip, 2)
	a = m.M
	if cy != 0 {
		goto fi
	}
	c = b
	d = 1
	e = 25
	goto a
bs:
	kI = 0
	dh = dT
	di = 13
	dj = kI
	dk = dU
	dl = kI
	dm = kI
	goto r
fh:
	kC = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[59])))
	oA = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[64])))
	dV = 15
	oB = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[58])))
	dW = Fn5010(m, ar, oB)
	a = m.M
	if dW == 0 {
		aG = ar
		aH = dV
		aI = kB
		goto j
	}
	oC = 0
	Hg = m.G1
	Hh = *(*int32)(unsafe.Add(a, uint32(Hg)+uint32(_consts[13])))
	Hi = m.Env.PyDict_SetItem(m, Hh, oB, dW)
	a = m.M
	if Hi < oC {
		cm = ar
		cn = dV
		co = dW
		cp = oC
		goto q
	}
	oD = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < oD {
		goto bx
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = oE
	if oE != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
bx:
	dX = Fn5010(m, ar, oA)
	a = m.M
	if dX == 0 {
		E = ar
		F = dV
		goto d
	}
	oF = 0
	Hj = m.G1
	Hk = *(*int32)(unsafe.Add(a, uint32(Hj)+uint32(_consts[13])))
	Hl = m.Env.PyDict_SetItem(m, Hk, oA, dX)
	a = m.M
	if Hl < oF {
		g9 = ar
		ha = dV
		hb = dX
		hc = oF
		goto D
	}
	oG = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < oG {
		goto by
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = oH
	if oH != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
by:
	dY = Fn5010(m, ar, oz)
	a = m.M
	if dY == 0 {
		E = ar
		F = dV
		goto d
	}
	oI = 0
	Hm = m.G1
	Hn = *(*int32)(unsafe.Add(a, uint32(Hm)+uint32(_consts[13])))
	Ho = m.Env.PyDict_SetItem(m, Hn, oz, dY)
	a = m.M
	if Ho < oI {
		z = ar
		A = dV
		B = dY
		C = oI
		goto c
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < oJ {
		goto bz
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = oK
	if oK != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
bz:
	oL = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < oL {
		goto bA
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = oM
	if oM != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bA:
	ib = m.G1
	Hp = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Hp
	Hq = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Hq
	Hr = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Hr
	kD = 0
	Hs = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[68])))
	as = Fn5009(m, Hs, b+48, 3, kD, kD)
	a = m.M
	if as == 0 {
		c = b
		d = 1
		e = 16
		goto a
	}
	kE = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[67])))
	oO = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[66])))
	dZ = 16
	oP = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[65])))
	d0 = Fn5010(m, as, oP)
	a = m.M
	if d0 == 0 {
		g6 = as
		g7 = dZ
		g8 = kD
		goto E
	}
	oQ = 0
	Ht = m.G1
	Hu = *(*int32)(unsafe.Add(a, uint32(Ht)+uint32(_consts[13])))
	Hv = m.Env.PyDict_SetItem(m, Hu, oP, d0)
	a = m.M
	if Hv < oQ {
		g9 = as
		ha = dZ
		hb = d0
		hc = oQ
		goto D
	}
	oR = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < oR {
		goto bB
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = oS
	if oS != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
bB:
	d1 = Fn5010(m, as, oO)
	a = m.M
	if d1 == 0 {
		E = as
		F = dZ
		goto d
	}
	oT = 0
	Hw = m.G1
	Hx = *(*int32)(unsafe.Add(a, uint32(Hw)+uint32(_consts[13])))
	Hy = m.Env.PyDict_SetItem(m, Hx, oO, d1)
	a = m.M
	if Hy < oT {
		g9 = as
		ha = dZ
		hb = d1
		hc = oT
		goto D
	}
	oU = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < oU {
		goto bC
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = oV
	if oV != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
bC:
	d2 = Fn5010(m, as, oN)
	a = m.M
	if d2 == 0 {
		E = as
		F = dZ
		goto d
	}
	oW = 0
	Hz = m.G1
	HA = *(*int32)(unsafe.Add(a, uint32(Hz)+uint32(_consts[13])))
	HB = m.Env.PyDict_SetItem(m, HA, oN, d2)
	a = m.M
	if HB < oW {
		z = as
		A = dZ
		B = d2
		C = oW
		goto c
	}
	oX = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < oX {
		goto bD
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = oY
	if oY != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
bD:
	oZ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < oZ {
		goto bE
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = o0
	if o0 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bE:
	kF = m.G1
	HC = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = HC
	HD = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[70])))
	HE = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[71])))
	cv = Fn5009(m, HD, b+48, 1, HE, 2)
	a = m.M
	if cv == 0 {
		c = b
		d = 1
		e = 18
		goto a
	}
	o1 = 18
	HF = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(HF)+uint32(_consts[69])))
	d3 = Fn5010(m, cv, o2)
	a = m.M
	if d3 == 0 {
		E = cv
		F = o1
		goto d
	}
	o3 = 0
	HG = m.G1
	HH = *(*int32)(unsafe.Add(a, uint32(HG)+uint32(_consts[13])))
	HI = m.Env.PyDict_SetItem(m, HH, o2, d3)
	a = m.M
	if HI < o3 {
		z = cv
		A = o1
		B = d3
		C = o3
		goto c
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < o4 {
		goto bF
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = o5
	if o5 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
bF:
	o6 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < o6 {
		goto bG
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = o7
	if o7 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
bG:
	kG = m.G1
	HJ = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = HJ
	HK = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[73])))
	o8 = 1
	HL = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[74])))
	cw = Fn5009(m, HK, b+48, o8, HL, o8)
	a = m.M
	if cw == 0 {
		c = b
		d = 1
		e = 19
		goto a
	}
	o9 = 19
	HM = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(HM)+uint32(_consts[72])))
	d4 = Fn5010(m, cw, pa)
	a = m.M
	if d4 == 0 {
		E = cw
		F = o9
		goto d
	}
	pb = 0
	HN = m.G1
	HO = *(*int32)(unsafe.Add(a, uint32(HN)+uint32(_consts[13])))
	HP = m.Env.PyDict_SetItem(m, HO, pa, d4)
	a = m.M
	if HP < pb {
		z = cw
		A = o9
		B = d4
		C = pb
		goto c
	}
	pc = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < pc {
		goto bH
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = pd
	if pd != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
bH:
	pe = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < pe {
		goto bI
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = pf
	if pf != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
bI:
	ic = m.G1
	HQ = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = HQ
	HR = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = HR
	HS = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[77])))
	HT = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[78])))
	be = Fn5009(m, HS, b+48, 2, HT, 1)
	a = m.M
	if be == 0 {
		c = b
		d = 1
		e = 20
		goto a
	}
	pg = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[76])))
	id = 20
	pi = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[75])))
	d5 = Fn5010(m, be, pi)
	a = m.M
	if d5 == 0 {
		E = be
		F = id
		goto d
	}
	pj = 0
	HU = m.G1
	HV = *(*int32)(unsafe.Add(a, uint32(HU)+uint32(_consts[13])))
	HW = m.Env.PyDict_SetItem(m, HV, pi, d5)
	a = m.M
	if HW < pj {
		g9 = be
		ha = id
		hb = d5
		hc = pj
		goto D
	}
	pk = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < pk {
		goto bJ
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = pl
	if pl != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
bJ:
	d6 = Fn5010(m, be, ph)
	a = m.M
	if d6 == 0 {
		E = be
		F = id
		goto d
	}
	pm = 0
	HX = m.G1
	HY = *(*int32)(unsafe.Add(a, uint32(HX)+uint32(_consts[13])))
	HZ = m.Env.PyDict_SetItem(m, HY, ph, d6)
	a = m.M
	if HZ < pm {
		z = be
		A = id
		B = d6
		C = pm
		goto c
	}
	pn = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < pn {
		goto bK
	}
	po = pn + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = po
	if po != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
bK:
	pp = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < pp {
		goto bL
	}
	pq = pp + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = pq
	if pq != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bL:
	ie = m.G1
	H0 = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H0
	H1 = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H1
	H2 = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[81])))
	H3 = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[82])))
	bf = Fn5009(m, H2, b+48, 2, H3, 1)
	a = m.M
	if bf == 0 {
		c = b
		d = 1
		e = 21
		goto a
	}
	pr = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[80])))
	ig = 21
	pt = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[79])))
	d7 = Fn5010(m, bf, pt)
	a = m.M
	if d7 == 0 {
		E = bf
		F = ig
		goto d
	}
	pu = 0
	H4 = m.G1
	H5 = *(*int32)(unsafe.Add(a, uint32(H4)+uint32(_consts[13])))
	H6 = m.Env.PyDict_SetItem(m, H5, pt, d7)
	a = m.M
	if H6 < pu {
		g9 = bf
		ha = ig
		hb = d7
		hc = pu
		goto D
	}
	pv = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < pv {
		goto bM
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = pw
	if pw != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
bM:
	d8 = Fn5010(m, bf, ps)
	a = m.M
	if d8 == 0 {
		E = bf
		F = ig
		goto d
	}
	px = 0
	H7 = m.G1
	H8 = *(*int32)(unsafe.Add(a, uint32(H7)+uint32(_consts[13])))
	H9 = m.Env.PyDict_SetItem(m, H8, ps, d8)
	a = m.M
	if H9 < px {
		z = bf
		A = ig
		B = d8
		C = px
		goto c
	}
	py = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < py {
		goto bN
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = pz
	if pz != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
bN:
	pA = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < pA {
		goto bO
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = pB
	if pB != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bO:
	kH = m.G1
	Ia = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ia
	Ib = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[84])))
	pC = 1
	Ic = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[85])))
	cx = Fn5009(m, Ib, b+48, pC, Ic, pC)
	a = m.M
	if cx == 0 {
		c = b
		d = 1
		e = 22
		goto a
	}
	pD = 22
	Id = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(Id)+uint32(_consts[83])))
	d9 = Fn5010(m, cx, pE)
	a = m.M
	if d9 == 0 {
		E = cx
		F = pD
		goto d
	}
	pF = 0
	Ie = m.G1
	If = *(*int32)(unsafe.Add(a, uint32(Ie)+uint32(_consts[13])))
	Ig = m.Env.PyDict_SetItem(m, If, pE, d9)
	a = m.M
	if Ig < pF {
		z = cx
		A = pD
		B = d9
		C = pF
		goto c
	}
	pG = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < pG {
		goto bP
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = pH
	if pH != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
bP:
	pI = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < pI {
		goto bQ
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = pJ
	if pJ != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
bQ:
	Ih = m.G1
	Ii = *(*int32)(unsafe.Add(a, uint32(Ih)+uint32(_consts[50])))
	bg = Fn5011(m, Ii)
	a = m.M
	if bg == 0 {
		c = b
		d = 1
		e = 24
		goto a
	}
	Ij = m.G18
	if bg == Ij {
		goto bR
	}
	Ik = m.G17
	if bg == Ik {
		goto bR
	}
	Il = m.G5
	if bg != Il {
		goto fj
	}
bR:
	Im = m.G18
	pM = base.B2i32(bg == Im)
	goto bv
fj:
	pK = 0
	pL = m.Env.PyObject_IsTrue(m, bg)
	a = m.M
	if pK <= pL {
		pM = pL
		goto bv
	}
	hd = bg
	he = 24
	hf = pK
	goto M
S:
	qb = 0
	ih = m.G1
	II = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[16])))
	qc = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[86])))
	IJ = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[87])))
	IK = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[88])))
	G = Fn5012(m, qb, II, qc, qc, IJ, IK)
	a = m.M
	if G != 0 {
		goto fk
	}
	c = b
	d = 1
	e = 31
	goto a
fi:
	pP = 25
	Iq = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(Iq)+uint32(_consts[61])))
	ea = Fn5010(m, cy, pQ)
	a = m.M
	if ea == 0 {
		E = cy
		F = pP
		goto d
	}
	pR = 0
	Ir = m.G1
	Is = *(*int32)(unsafe.Add(a, uint32(Ir)+uint32(_consts[13])))
	It = m.Env.PyDict_SetItem(m, Is, pQ, ea)
	a = m.M
	if It < pR {
		z = cy
		A = pP
		B = ea
		C = pR
		goto c
	}
	pS = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < pS {
		goto bS
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = pT
	if pT != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
bS:
	pU = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < pU {
		goto bT
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = pV
	if pV != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
bT:
	kK = m.G1
	Iu = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Iu
	Iv = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[90])))
	Iw = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[91])))
	cz = Fn5009(m, Iv, b+48, 1, Iw, 2)
	a = m.M
	if cz == 0 {
		c = b
		d = 1
		e = 26
		goto a
	}
	pW = 26
	Ix = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(Ix)+uint32(_consts[89])))
	eb = Fn5010(m, cz, pX)
	a = m.M
	if eb == 0 {
		E = cz
		F = pW
		goto d
	}
	pY = 0
	Iy = m.G1
	Iz = *(*int32)(unsafe.Add(a, uint32(Iy)+uint32(_consts[13])))
	IA = m.Env.PyDict_SetItem(m, Iz, pX, eb)
	a = m.M
	if IA < pY {
		z = cz
		A = pW
		B = eb
		C = pY
		goto c
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < pZ {
		goto bU
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = p0
	if p0 != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
bU:
	p1 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < p1 {
		goto bV
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = p2
	if p2 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
bV:
	kL = m.G1
	IB = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = IB
	IC = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[93])))
	p3 = 1
	ID = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[94])))
	cA = Fn5009(m, IC, b+48, p3, ID, p3)
	a = m.M
	if cA == 0 {
		c = b
		d = 1
		e = 27
		goto a
	}
	p4 = 27
	IE = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(IE)+uint32(_consts[92])))
	ec = Fn5010(m, cA, p5)
	a = m.M
	if ec == 0 {
		E = cA
		F = p4
		goto d
	}
	p6 = 0
	IF = m.G1
	IG = *(*int32)(unsafe.Add(a, uint32(IF)+uint32(_consts[13])))
	IH = m.Env.PyDict_SetItem(m, IG, p5, ec)
	a = m.M
	if IH < p6 {
		z = cA
		A = p4
		B = ec
		C = p6
		goto c
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < p7 {
		goto bW
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = p8
	if p8 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
bW:
	p9 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < p9 {
		goto S
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = qa
	if qa != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
	goto S
fk:
	at = m.Env.PyDict_New(m)
	a = m.M
	if at == 0 {
		g6 = G
		g7 = 31
		g8 = qb
		goto E
	}
	qd = 0
	qe = m.G1
	IL = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[95])))
	IM = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[96])))
	IN = m.Env.PyDict_SetItem(m, at, IL, IM)
	a = m.M
	if IN < qd {
		db = qd
		goto t
	}
	qf = 0
	qg = m.G1
	IO = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[62])))
	IP = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[97])))
	IQ = m.Env.PyDict_SetItem(m, at, IO, IP)
	a = m.M
	if IQ < qf {
		db = qf
		goto t
	}
	qh = 0
	qi = m.G1
	IR = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[98])))
	IS = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[99])))
	IT = m.Env.PyDict_SetItem(m, at, IR, IS)
	a = m.M
	if IT < qh {
		db = qh
		goto t
	}
	qj = 0
	qk = m.G1
	IU = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[100])))
	IV = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[101])))
	IW = m.Env.PyDict_SetItem(m, at, IU, IV)
	a = m.M
	if IW < qj {
		db = qj
		goto t
	}
	ql = 0
	qm = m.G1
	IX = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[102])))
	IY = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[101])))
	IZ = m.Env.PyDict_SetItem(m, at, IX, IY)
	a = m.M
	if IZ < ql {
		db = ql
		goto t
	}
	qn = 0
	qo = m.G1
	I0 = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[103])))
	I1 = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[104])))
	I2 = m.Env.PyDict_SetItem(m, at, I0, I1)
	a = m.M
	if I2 < qn {
		db = qn
		goto t
	}
	I3 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	I4 = m.G16
	I5 = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(I5)+uint32(_consts[105])))
	if I3 != I4 {
		goto fl
	}
	I6 = m.Env.PyDict_SetItem(m, G, qp, at)
	a = m.M
	qq = I6
fm:
	qr = 0
	if qq < qr {
		db = qr
		goto t
	}
	qs = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < qs {
		goto bX
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = qt
	if qt != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bX:
	I8 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	I9 = m.G16
	qu = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[106])))
	qw = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[95])))
	if I8 != I9 {
		goto fn
	}
	Ja = m.Env.PyDict_SetItem(m, G, qw, qv)
	a = m.M
	qx = Ja
fo:
	ii = 0
	if ii <= qx {
		goto fp
	}
	hd = G
	he = 45
	hf = ii
	goto M
t:
	dc = G
	dd = 31
	de = at
	df = db
	dg = 0
	goto s
fl:
	I7 = m.Env.PyObject_SetItem(m, G, qp, at)
	a = m.M
	qq = I7
	goto fm
fn:
	Jb = m.Env.PyObject_SetItem(m, G, qw, qv)
	a = m.M
	qx = Jb
	goto fo
fp:
	qy = m.G1
	Jc = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[16])))
	Jd = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[86])))
	Je = m.G8
	aK = Fn5013(m, Je, Jd, Jc, G)
	a = m.M
	if aK == 0 {
		hd = G
		he = 31
		hf = ii
		goto M
	}
	Jf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	ij = 30
	Jg = m.G1
	Jh = *(*int32)(unsafe.Add(a, uint32(Jg)+uint32(_consts[36])))
	ed = Fn5011(m, Jh)
	a = m.M
	if ed == 0 {
		qz = 0
		dh = G
		di = ij
		dj = qz
		dk = aK
		dl = qz
		dm = ii
		goto r
	}
	Ji = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ji
	ik = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ik
	Jj = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(Jj)+uint32(_consts[107])))
	if cB == ik {
		jN = G
		jO = ij
		jP = aK
		jQ = ed
		jR = ik
		goto R
	}
	qA = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < qA {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = qA + 1
fq:
	fu = m.Env.PyObject_Vectorcall(m, ed, b+52, int32(-2147483648), cB)
	a = m.M
	qB = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < qB {
		goto bY
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = qC
	if qC != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
bY:
	qD = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < qD {
		goto bZ
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = qE
	if qE != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
bZ:
	if fu == 0 {
		DQ = G
		DR = ij
		DS = aK
		DT = ik
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	ee = Fn5014(m, fu, b+52, -2147483647)
	a = m.M
	qF = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < qF {
		goto b1
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = qG
	if qG != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
b1:
	if ee == 0 {
		am = G
		an = ij
		ao = aK
		goto h
	}
	qH = m.G1
	Jk = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[13])))
	Jl = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[86])))
	Jm = m.Env.PyDict_SetItem(m, Jk, Jl, ee)
	a = m.M
	if 0 <= Jm {
		goto fr
	}
	z = G
	A = 31
	B = aK
	C = ee
	goto c
b0:
	jN = DQ
	jO = DR
	jP = DS
	jQ = 0
	jR = DT
	goto R
h:
	g5 = 0
	lV = am
	lW = an
	lX = g5
	lY = ao
	lZ = g5
	l1 = g5
	l2 = g5
	l3 = g5
	goto ai
fr:
	qI = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < qI {
		goto b2
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = qJ
	if qJ != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
b2:
	qK = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < qK {
		goto b3
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = qL
	if qL != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
b3:
	qM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < qM {
		goto b4
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = qN
	if qN != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
b4:
	qO = 0
	il = m.G1
	Jn = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[16])))
	qP = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[108])))
	Jo = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[87])))
	Jp = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[109])))
	H = Fn5012(m, qO, Jn, qP, qP, Jo, Jp)
	a = m.M
	if H == 0 {
		c = b
		d = 1
		e = 55
		goto a
	}
	aJ = m.Env.PyDict_New(m)
	a = m.M
	if aJ == 0 {
		g6 = H
		g7 = 55
		g8 = qO
		goto E
	}
	qQ = 0
	qR = m.G1
	Jq = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[95])))
	Jr = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[96])))
	Js = m.Env.PyDict_SetItem(m, aJ, Jq, Jr)
	a = m.M
	if Js < qQ {
		eS = qQ
		goto z
	}
	qS = 0
	qT = m.G1
	Jt = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[62])))
	Ju = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[97])))
	Jv = m.Env.PyDict_SetItem(m, aJ, Jt, Ju)
	a = m.M
	if Jv < qS {
		eS = qS
		goto z
	}
	qU = 0
	qV = m.G1
	Jw = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[98])))
	Jx = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[89])))
	Jy = m.Env.PyDict_SetItem(m, aJ, Jw, Jx)
	a = m.M
	if Jy < qU {
		eS = qU
		goto z
	}
	qW = 0
	qX = m.G1
	Jz = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[103])))
	JA = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[104])))
	JB = m.Env.PyDict_SetItem(m, aJ, Jz, JA)
	a = m.M
	if JB < qW {
		eS = qW
		goto z
	}
	qY = 0
	qZ = m.G1
	JC = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[110])))
	JD = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[51])))
	JE = m.Env.PyDict_SetItem(m, aJ, JC, JD)
	a = m.M
	if JE < qY {
		eS = qY
		goto z
	}
	JF = *(*int32)(unsafe.Add(a, uint32(H)+4))
	JG = m.G16
	JH = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(JH)+uint32(_consts[105])))
	if JF != JG {
		goto fs
	}
	JI = m.Env.PyDict_SetItem(m, H, q0, aJ)
	a = m.M
	q1 = JI
ft:
	q2 = 0
	if q1 < q2 {
		eS = q2
		goto z
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < q3 {
		goto b5
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = q4
	if q4 != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
b5:
	JK = *(*int32)(unsafe.Add(a, uint32(H)+4))
	JL = m.G16
	q5 = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[111])))
	q7 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[95])))
	if JK != JL {
		goto fu
	}
	JM = m.Env.PyDict_SetItem(m, H, q7, q6)
	a = m.M
	q8 = JM
fv:
	im = 0
	if im <= q8 {
		goto fw
	}
	V = H
	W = 69
	X = im
	Y = 0
	goto f
z:
	dc = H
	dd = 55
	de = aJ
	df = eS
	dg = 0
	goto s
fs:
	JJ = m.Env.PyObject_SetItem(m, H, q0, aJ)
	a = m.M
	q1 = JJ
	goto ft
fu:
	JN = m.Env.PyObject_SetItem(m, H, q7, q6)
	a = m.M
	q8 = JN
	goto fv
fw:
	q9 = m.G1
	JO = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[16])))
	JP = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[108])))
	JQ = m.G8
	aL = Fn5013(m, JQ, JP, JO, H)
	a = m.M
	if aL == 0 {
		V = H
		W = 55
		X = im
		Y = 0
		goto f
	}
	JR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	in = 54
	JS = m.G1
	JT = *(*int32)(unsafe.Add(a, uint32(JS)+uint32(_consts[36])))
	ef = Fn5011(m, JT)
	a = m.M
	if ef == 0 {
		g1 = H
		g2 = in
		g3 = im
		g4 = aL
		goto F
	}
	JU = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = JU
	kM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kM
	JV = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(JV)+uint32(_consts[107])))
	if cC != 0 {
		goto fx
	}
	dh = H
	di = in
	dj = ef
	dk = aL
	dl = 0
	dm = kM
	goto r
F:
	DP = 0
	dh = g1
	di = g2
	dj = g3
	dk = g4
	dl = DP
	dm = DP
	goto r
fx:
	ra = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < ra {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = ra + 1
fy:
	fv = m.Env.PyObject_Vectorcall(m, ef, b+52, int32(-2147483648), cC)
	a = m.M
	rb = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < rb {
		goto b6
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = rc
	if rc != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
b6:
	rd = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < rd {
		goto b7
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = re
	if re != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
b7:
	if fv == 0 {
		DK = H
		DL = in
		DM = aL
		DN = kM
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	eg = Fn5014(m, fv, b+52, -2147483647)
	a = m.M
	rf = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < rf {
		goto b9
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = rg
	if rg != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
b9:
	if eg == 0 {
		am = H
		an = in
		ao = aL
		goto h
	}
	rh = m.G1
	JW = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[13])))
	JX = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[108])))
	JY = m.Env.PyDict_SetItem(m, JW, JX, eg)
	a = m.M
	if 0 <= JY {
		goto fz
	}
	z = H
	A = 55
	B = aL
	C = eg
	goto c
b8:
	DO = 0
	dh = DK
	di = DL
	dj = DO
	dk = DM
	dl = DO
	dm = DN
	goto r
fz:
	ri = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < ri {
		goto ca
	}
	rj = ri + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = rj
	if rj != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
ca:
	rk = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < rk {
		goto cb
	}
	rl = rk + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = rl
	if rl != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
cb:
	rm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < rm {
		goto cc
	}
	rn = rm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = rn
	if rn != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
cc:
	ro = 0
	io = m.G1
	JZ = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[16])))
	rp = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[112])))
	J0 = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[87])))
	J1 = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[113])))
	I = Fn5012(m, ro, JZ, rp, rp, J0, J1)
	a = m.M
	if I == 0 {
		c = b
		d = 1
		e = 78
		goto a
	}
	bu = m.Env.PyDict_New(m)
	a = m.M
	if bu == 0 {
		g6 = I
		g7 = 78
		g8 = ro
		goto E
	}
	rq = 0
	rr = m.G1
	J2 = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[95])))
	J3 = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[96])))
	J4 = m.Env.PyDict_SetItem(m, bu, J2, J3)
	a = m.M
	if J4 < rq {
		lT = rq
		goto aj
	}
	rs = 0
	rt = m.G1
	J5 = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[98])))
	J6 = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[99])))
	J7 = m.Env.PyDict_SetItem(m, bu, J5, J6)
	a = m.M
	if J7 < rs {
		lT = rs
		goto aj
	}
	J8 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	J9 = m.G16
	Ka = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(Ka)+uint32(_consts[105])))
	if J8 != J9 {
		goto fA
	}
	Kb = m.Env.PyDict_SetItem(m, I, ru, bu)
	a = m.M
	rv = Kb
fB:
	rw = 0
	if rv < rw {
		lT = rw
		goto aj
	}
	rx = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < rx {
		goto cd
	}
	ry = rx + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = ry
	if ry != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
cd:
	Kd = *(*int32)(unsafe.Add(a, uint32(I)+4))
	Ke = m.G16
	rz = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[114])))
	rB = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[95])))
	if Kd != Ke {
		goto fC
	}
	Kf = m.Env.PyDict_SetItem(m, I, rB, rA)
	a = m.M
	rC = Kf
fD:
	ip = 0
	if ip <= rC {
		goto fE
	}
	V = I
	W = 87
	X = ip
	Y = 0
	goto f
aj:
	dc = I
	dd = 78
	de = bu
	df = lT
	dg = 0
	goto s
fA:
	Kc = m.Env.PyObject_SetItem(m, I, ru, bu)
	a = m.M
	rv = Kc
	goto fB
fC:
	Kg = m.Env.PyObject_SetItem(m, I, rB, rA)
	a = m.M
	rC = Kg
	goto fD
fE:
	rD = m.G1
	Kh = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[16])))
	Ki = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[112])))
	Kj = m.G8
	aM = Fn5013(m, Kj, Ki, Kh, I)
	a = m.M
	if aM == 0 {
		V = I
		W = 78
		X = ip
		Y = 0
		goto f
	}
	Kk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	iq = 77
	Kl = m.G1
	Km = *(*int32)(unsafe.Add(a, uint32(Kl)+uint32(_consts[36])))
	eh = Fn5011(m, Km)
	a = m.M
	if eh == 0 {
		g1 = I
		g2 = iq
		g3 = ip
		g4 = aM
		goto F
	}
	Kn = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Kn
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ir
	Ko = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(Ko)+uint32(_consts[107])))
	if cD == ir {
		dc = I
		dd = iq
		de = aM
		df = eh
		dg = ir
		goto s
	}
	rE = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < rE {
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = rE + 1
fF:
	fw = m.Env.PyObject_Vectorcall(m, eh, b+52, int32(-2147483648), cD)
	a = m.M
	rF = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < rF {
		goto ce
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = rG
	if rG != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
ce:
	rH = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < rH {
		goto cf
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = rI
	if rI != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
cf:
	if fw == 0 {
		DG = I
		DH = iq
		DI = aM
		DJ = ir
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	ei = Fn5014(m, fw, b+52, -2147483647)
	a = m.M
	rJ = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < rJ {
		goto ch
	}
	rK = rJ + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = rK
	if rK != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
ch:
	if ei == 0 {
		am = I
		an = iq
		ao = aM
		goto h
	}
	rL = m.G1
	Kp = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[13])))
	Kq = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[112])))
	Kr = m.Env.PyDict_SetItem(m, Kp, Kq, ei)
	a = m.M
	if 0 <= Kr {
		goto fG
	}
	z = I
	A = 78
	B = aM
	C = ei
	goto c
cg:
	dc = DG
	dd = DH
	de = DI
	df = 0
	dg = DJ
	goto s
fG:
	rM = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < rM {
		goto ci
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = rN
	if rN != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
ci:
	rO = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < rO {
		goto cj
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = rP
	if rP != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
cj:
	rQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < rQ {
		goto ck
	}
	rR = rQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = rR
	if rR != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ck:
	rS = 0
	is = m.G1
	Ks = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[16])))
	rT = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[115])))
	Kt = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[87])))
	Ku = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[116])))
	J = Fn5012(m, rS, Ks, rT, rT, Kt, Ku)
	a = m.M
	if J == 0 {
		c = b
		d = 1
		e = 92
		goto a
	}
	au = m.Env.PyDict_New(m)
	a = m.M
	if au == 0 {
		g6 = J
		g7 = 92
		g8 = rS
		goto E
	}
	rU = 0
	rV = m.G1
	Kv = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[95])))
	Kw = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[96])))
	Kx = m.Env.PyDict_SetItem(m, au, Kv, Kw)
	a = m.M
	if Kx < rU {
		da = rU
		goto u
	}
	rW = 0
	rX = m.G1
	Ky = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[62])))
	Kz = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[97])))
	KA = m.Env.PyDict_SetItem(m, au, Ky, Kz)
	a = m.M
	if KA < rW {
		da = rW
		goto u
	}
	rY = 0
	rZ = m.G1
	KB = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[98])))
	KC = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[117])))
	KD = m.Env.PyDict_SetItem(m, au, KB, KC)
	a = m.M
	if KD < rY {
		da = rY
		goto u
	}
	r0 = 0
	r1 = m.G1
	KE = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[118])))
	KF = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[119])))
	KG = m.Env.PyDict_SetItem(m, au, KE, KF)
	a = m.M
	if KG < r0 {
		da = r0
		goto u
	}
	r2 = 0
	r3 = m.G1
	KH = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[120])))
	KI = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[121])))
	KJ = m.Env.PyDict_SetItem(m, au, KH, KI)
	a = m.M
	if KJ < r2 {
		da = r2
		goto u
	}
	r4 = 0
	r5 = m.G1
	KK = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[103])))
	KL = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[104])))
	KM = m.Env.PyDict_SetItem(m, au, KK, KL)
	a = m.M
	if KM < r4 {
		da = r4
		goto u
	}
	KN = *(*int32)(unsafe.Add(a, uint32(J)+4))
	KO = m.G16
	KP = m.G1
	r6 = *(*int32)(unsafe.Add(a, uint32(KP)+uint32(_consts[105])))
	if KN != KO {
		goto fH
	}
	KQ = m.Env.PyDict_SetItem(m, J, r6, au)
	a = m.M
	r7 = KQ
fI:
	r8 = 0
	if r7 < r8 {
		da = r8
		goto u
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < r9 {
		goto cl
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = sa
	if sa != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
cl:
	KS = *(*int32)(unsafe.Add(a, uint32(J)+4))
	KT = m.G16
	sb = m.G1
	sc = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[122])))
	sd = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[95])))
	if KS != KT {
		goto fJ
	}
	KU = m.Env.PyDict_SetItem(m, J, sd, sc)
	a = m.M
	se = KU
fK:
	it = 0
	if it <= se {
		goto fL
	}
	V = J
	W = 106
	X = it
	Y = 0
	goto f
G:
	lS = 0
	lV = gW
	lW = gX
	lX = lS
	lY = gY
	lZ = lS
	l1 = lS
	l2 = gZ
	l3 = g0
	goto ai
u:
	gW = J
	gX = 92
	gY = au
	gZ = 0
	g0 = da
	goto G
fH:
	KR = m.Env.PyObject_SetItem(m, J, r6, au)
	a = m.M
	r7 = KR
	goto fI
fJ:
	KV = m.Env.PyObject_SetItem(m, J, sd, sc)
	a = m.M
	se = KV
	goto fK
fL:
	sf = m.G1
	KW = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[16])))
	KX = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[115])))
	KY = m.G8
	aN = Fn5013(m, KY, KX, KW, J)
	a = m.M
	if aN == 0 {
		V = J
		W = 92
		X = it
		Y = 0
		goto f
	}
	KZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	iu = 91
	K0 = m.G1
	K1 = *(*int32)(unsafe.Add(a, uint32(K0)+uint32(_consts[36])))
	ej = Fn5011(m, K1)
	a = m.M
	if ej == 0 {
		g1 = J
		g2 = iu
		g3 = it
		g4 = aN
		goto F
	}
	K2 = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K2
	iv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iv
	K3 = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(K3)+uint32(_consts[107])))
	if cE == iv {
		jN = J
		jO = iu
		jP = aN
		jQ = ej
		jR = iv
		goto R
	}
	sg = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < sg {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = sg + 1
fM:
	fx = m.Env.PyObject_Vectorcall(m, ej, b+52, int32(-2147483648), cE)
	a = m.M
	sh = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < sh {
		goto cm
	}
	si = sh + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = si
	if si != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
cm:
	sj = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < sj {
		goto cn
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = sk
	if sk != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
cn:
	if fx == 0 {
		DQ = J
		DR = iu
		DS = aN
		DT = iv
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	ek = Fn5014(m, fx, b+52, -2147483647)
	a = m.M
	sl = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < sl {
		goto co
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = sm
	if sm != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
co:
	if ek == 0 {
		am = J
		an = iu
		ao = aN
		goto h
	}
	sn = m.G1
	K4 = *(*int32)(unsafe.Add(a, uint32(sn)+uint32(_consts[13])))
	K5 = *(*int32)(unsafe.Add(a, uint32(sn)+uint32(_consts[115])))
	K6 = m.Env.PyDict_SetItem(m, K4, K5, ek)
	a = m.M
	if !(0 <= K6) {
		z = J
		A = 92
		B = aN
		C = ek
		goto c
	}
	so = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < so {
		goto cp
	}
	sp = so + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = sp
	if sp != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
cp:
	sq = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < sq {
		goto cq
	}
	sr = sq + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = sr
	if sr != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
cq:
	ss = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ss {
		goto cr
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = st
	if st != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
cr:
	su = 0
	iw = m.G1
	K7 = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[16])))
	sv = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[123])))
	K8 = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[87])))
	K9 = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[124])))
	K = Fn5012(m, su, K7, sv, sv, K8, K9)
	a = m.M
	if K == 0 {
		c = b
		d = 1
		e = 115
		goto a
	}
	aO = m.Env.PyDict_New(m)
	a = m.M
	if aO != 0 {
		goto fN
	}
	kQ = K
	kR = 115
	kS = su
cs:
	tF = 0
	C1 = kQ
	C2 = kR
	C3 = tF
	C4 = tF
	C5 = kS
fO:
	C6 = 0
	eU = C1
	eV = C2
	eW = C3
	eX = C6
	eY = C6
	eZ = C4
	e0 = C5
	goto C
H:
	gW = K
	gX = 115
	gY = aO
	gZ = 0
	g0 = gV
	goto G
ak:
	gW = L
	gX = 134
	gY = bv
	gZ = 0
	g0 = lR
	goto G
al:
	DF = 0
	l = lJ
	n = b
	o = g
	p = lK
	q = lL
	r = DF
	s = lM
	t = lN
	u = lO
	v = lP
	w = lQ
	x = DF
	goto b
I:
	jM = 0
	lJ = gR
	lK = gS
	lL = jM
	lM = jM
	lN = jM
	lO = jM
	lP = gT
	lQ = gU
	goto al
ct:
	eR = 0
	dn = b
	do = g
	dp = 156
	dq = eR
	dr = DD
	ds = eR
	dt = eR
	du = eR
	dv = DE
	dw = eR
	dx = 0
	dy = eR
	goto P
cu:
	jL = 0
	l = Dx
	n = b
	o = g
	p = Dy
	q = Dz
	r = DA
	s = jL
	t = jL
	u = DB
	v = jL
	w = jL
	x = DC
	goto b
A:
	Dx = i
	Dy = eP
	Dz = eQ
	DA = k
	DB = 0
	DC = h
	goto cu
i:
	jK = 0
	l = ag
	n = b
	o = g
	p = ah
	q = jK
	r = ai
	s = jK
	t = jK
	u = jK
	v = aj
	w = ak
	x = al
	goto b
cv:
	gQ = 0
	l = i
	n = b
	o = g
	p = Dv
	q = gQ
	r = k
	s = gQ
	t = gQ
	u = gQ
	v = Dw
	w = gQ
	x = h
	goto b
T:
	ag = i
	ah = 180
	ai = k
	aj = bi
	ak = jJ
	al = h
	goto i
U:
	ag = i
	ah = 190
	ai = k
	aj = jI
	ak = bj
	al = h
	goto i
V:
	ag = i
	ah = 197
	ai = k
	aj = bl
	ak = jH
	al = h
	goto i
am:
	ag = i
	ah = 201
	ai = k
	aj = lI
	ak = by
	al = h
	goto i
an:
	gP = 0
	l = lD
	n = b
	o = g
	p = lE
	q = gP
	r = lF
	s = gP
	t = gP
	u = gP
	v = gP
	w = lG
	x = lH
	goto b
cw:
	jG = 0
	jS = b
	jT = g
	jU = Dr
	jV = jG
	jW = Ds
	jX = jG
	jY = jG
	jZ = Dt
	j0 = jG
	j1 = Du
	goto fd
ao:
	gO = 0
	e1 = b
	e2 = g
	e3 = lz
	e4 = gO
	e5 = gO
	e6 = gO
	e7 = gO
	e8 = lA
	e9 = lB
	fa = gO
	fb = lC
	goto O
v:
	ag = y
	ah = 210
	ai = c8
	aj = j
	ak = N
	al = c9
	goto i
J:
	ly = 0
	l = gH
	n = b
	o = g
	p = gI
	q = gJ
	r = ly
	s = ly
	t = gK
	u = gL
	v = gM
	w = gN
	x = ly
	goto b
cx:
	Dq = 0
	gH = y
	gI = Do
	gJ = Dp
	gK = Dq
	gL = Dq
	gM = j
	gN = N
	goto J
cy:
	Do = Dn
	Dp = 0
	goto cx
cz:
	Dm = 0
	l = y
	n = b
	o = g
	p = Dh
	q = Di
	r = Dm
	s = Dm
	t = Dj
	u = Dk
	v = j
	w = N
	x = Dl
	goto b
cA:
	Dg = 0
	Dh = fO
	Di = Dg
	Dj = bm
	Dk = Dg
	Dl = vO
	goto cz
w:
	lx = 0
	l = y
	n = b
	o = g
	p = fO
	q = lx
	r = lx
	s = ae
	t = bm
	u = lx
	v = j
	w = N
	x = c7
	goto b
cB:
	Dh = Dc
	Di = Dd
	Dj = 0
	Dk = De
	Dl = Df
	goto cz
cC:
	Db = 0
	Dc = C9
	Dd = Db
	De = Db
	Df = Da
	goto cB
k:
	jF = 0
	eU = aD
	eV = aE
	eW = jF
	eX = jF
	eY = jF
	eZ = jF
	e0 = aF
	goto C
x:
	gG = 0
	lJ = c4
	lK = c5
	lL = gG
	lM = gG
	lN = gG
	lO = gG
	lP = c6
	lQ = gG
	goto al
W:
	C8 = 0
	a3 = b
	a4 = g
	a5 = jA
	a6 = jB
	a7 = C8
	a8 = C8
	a9 = jC
	ba = jD
	bb = jE
	goto p
e:
	C7 = 0
	jA = O
	jB = C7
	jC = C7
	jD = P
	jE = Q
	goto W
ap:
	jz = 0
	a3 = b
	a4 = g
	a5 = 308
	a6 = jz
	a7 = jz
	a8 = jz
	a9 = jz
	ba = bC
	bb = lw
	goto p
X:
	jy = 0
	a3 = b
	a4 = g
	a5 = 357
	a6 = jy
	a7 = jy
	a8 = jy
	a9 = jy
	ba = bn
	bb = jx
	goto p
l:
	jw = 0
	hg = a0
	hh = a1
	hi = jw
	hj = jw
	hk = jw
	hl = jw
	hm = f
	hn = a2
	goto N
Y:
	O = jv
	P = f
	Q = 0
	goto e
B:
	jA = eM
	jB = eN
	jC = 0
	jD = f
	jE = eO
	goto W
aq:
	eM = lu
	eN = 0
	eO = lv
	goto B
fP:
	er = Fn5015(m, cH, eq)
	a = m.M
	if er == 0 {
		gR = cH
		gS = tE
		gT = eq
		gU = tD
		goto I
	}
	tG = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < tG {
		goto cD
	}
	tH = tG + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = tH
	if tH != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
cD:
	tI = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < tI {
		goto cE
	}
	tJ = tI + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = tJ
	if tJ != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = er
	R = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if R != 0 {
		goto fQ
	}
	DD = er
	DE = 0
	goto ct
fN:
	sw = 0
	sx = m.G1
	La = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[95])))
	Lb = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[96])))
	Lc = m.Env.PyDict_SetItem(m, aO, La, Lb)
	a = m.M
	if Lc < sw {
		gV = sw
		goto H
	}
	sy = 0
	sz = m.G1
	Ld = *(*int32)(unsafe.Add(a, uint32(sz)+uint32(_consts[98])))
	Le = *(*int32)(unsafe.Add(a, uint32(sz)+uint32(_consts[117])))
	Lf = m.Env.PyDict_SetItem(m, aO, Ld, Le)
	a = m.M
	if Lf < sy {
		gV = sy
		goto H
	}
	sA = 0
	sB = m.G1
	Lg = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[118])))
	Lh = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[119])))
	Li = m.Env.PyDict_SetItem(m, aO, Lg, Lh)
	a = m.M
	if Li < sA {
		gV = sA
		goto H
	}
	sC = 0
	sD = m.G1
	Lj = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[120])))
	Lk = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[121])))
	Ll = m.Env.PyDict_SetItem(m, aO, Lj, Lk)
	a = m.M
	if Ll < sC {
		gV = sC
		goto H
	}
	Lm = *(*int32)(unsafe.Add(a, uint32(K)+4))
	Ln = m.G16
	Lo = m.G1
	sE = *(*int32)(unsafe.Add(a, uint32(Lo)+uint32(_consts[105])))
	if Lm != Ln {
		goto fR
	}
	Lp = m.Env.PyDict_SetItem(m, K, sE, aO)
	a = m.M
	sF = Lp
fS:
	sG = 0
	if sF < sG {
		gV = sG
		goto H
	}
	sH = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < sH {
		goto cF
	}
	sI = sH + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = sI
	if sI != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
cF:
	Lr = *(*int32)(unsafe.Add(a, uint32(K)+4))
	Ls = m.G16
	sJ = m.G1
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[125])))
	sL = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[95])))
	if Lr != Ls {
		goto fT
	}
	Lt = m.Env.PyDict_SetItem(m, K, sL, sK)
	a = m.M
	sM = Lt
fU:
	ix = 0
	if ix <= sM {
		goto fV
	}
	V = K
	W = 127
	X = ix
	Y = 0
	goto f
fR:
	Lq = m.Env.PyObject_SetItem(m, K, sE, aO)
	a = m.M
	sF = Lq
	goto fS
fT:
	Lu = m.Env.PyObject_SetItem(m, K, sL, sK)
	a = m.M
	sM = Lu
	goto fU
fV:
	sN = m.G1
	Lv = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[16])))
	Lw = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[123])))
	Lx = m.G8
	aP = Fn5013(m, Lx, Lw, Lv, K)
	a = m.M
	if aP == 0 {
		V = K
		W = 115
		X = ix
		Y = 0
		goto f
	}
	Ly = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	iy = 114
	Lz = m.G1
	LA = *(*int32)(unsafe.Add(a, uint32(Lz)+uint32(_consts[36])))
	el = Fn5011(m, LA)
	a = m.M
	if el == 0 {
		g1 = K
		g2 = iy
		g3 = ix
		g4 = aP
		goto F
	}
	LB = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = LB
	kN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kN
	LC = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(LC)+uint32(_consts[107])))
	if cF == 0 {
		dh = K
		di = iy
		dj = el
		dk = aP
		dl = 0
		dm = kN
		goto r
	}
	sO = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < sO {
		goto fW
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = sO + 1
fW:
	fy = m.Env.PyObject_Vectorcall(m, el, b+52, int32(-2147483648), cF)
	a = m.M
	sP = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < sP {
		goto cG
	}
	sQ = sP + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = sQ
	if sQ != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
cG:
	sR = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < sR {
		goto cH
	}
	sS = sR + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = sS
	if sS != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
cH:
	if fy == 0 {
		DK = K
		DL = iy
		DM = aP
		DN = kN
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	em = Fn5014(m, fy, b+52, -2147483647)
	a = m.M
	sT = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < sT {
		goto cI
	}
	sU = sT + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = sU
	if sU != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
cI:
	if em == 0 {
		am = K
		an = iy
		ao = aP
		goto h
	}
	sV = m.G1
	LD = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[13])))
	LE = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[123])))
	LF = m.Env.PyDict_SetItem(m, LD, LE, em)
	a = m.M
	if !(0 <= LF) {
		z = K
		A = 115
		B = aP
		C = em
		goto c
	}
	sW = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < sW {
		goto cJ
	}
	sX = sW + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = sX
	if sX != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
cJ:
	sY = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < sY {
		goto cK
	}
	sZ = sY + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = sZ
	if sZ != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
cK:
	s0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < s0 {
		goto cL
	}
	s1 = s0 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = s1
	if s1 != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
cL:
	s2 = 0
	iz = m.G1
	LG = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[16])))
	s3 = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[126])))
	LH = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[87])))
	LI = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[127])))
	L = Fn5012(m, s2, LG, s3, s3, LH, LI)
	a = m.M
	if L == 0 {
		c = b
		d = 1
		e = 134
		goto a
	}
	bv = m.Env.PyDict_New(m)
	a = m.M
	if bv == 0 {
		kQ = L
		kR = 134
		kS = s2
		goto cs
	}
	s4 = 0
	s5 = m.G1
	LJ = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[95])))
	LK = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[96])))
	LL = m.Env.PyDict_SetItem(m, bv, LJ, LK)
	a = m.M
	if LL < s4 {
		lR = s4
		goto ak
	}
	s6 = 0
	s7 = m.G1
	LM = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[98])))
	LN = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[128])))
	LO = m.Env.PyDict_SetItem(m, bv, LM, LN)
	a = m.M
	if LO < s6 {
		lR = s6
		goto ak
	}
	LP = *(*int32)(unsafe.Add(a, uint32(L)+4))
	LQ = m.G16
	LR = m.G1
	s8 = *(*int32)(unsafe.Add(a, uint32(LR)+uint32(_consts[105])))
	if LP != LQ {
		goto fX
	}
	LS = m.Env.PyDict_SetItem(m, L, s8, bv)
	a = m.M
	s9 = LS
fY:
	ta = 0
	if s9 < ta {
		lR = ta
		goto ak
	}
	tb = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < tb {
		goto cM
	}
	tc = tb + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = tc
	if tc != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
cM:
	LU = *(*int32)(unsafe.Add(a, uint32(L)+4))
	LV = m.G16
	td = m.G1
	te = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[129])))
	tf = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[95])))
	if LU != LV {
		goto fZ
	}
	LW = m.Env.PyDict_SetItem(m, L, tf, te)
	a = m.M
	tg = LW
f0:
	iA = 0
	if iA <= tg {
		goto f1
	}
	V = L
	W = 143
	X = iA
	Y = 0
	goto f
fX:
	LT = m.Env.PyObject_SetItem(m, L, s8, bv)
	a = m.M
	s9 = LT
	goto fY
fZ:
	LX = m.Env.PyObject_SetItem(m, L, tf, te)
	a = m.M
	tg = LX
	goto f0
f1:
	th = m.G1
	LY = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[16])))
	LZ = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[126])))
	L0 = m.G8
	aQ = Fn5013(m, L0, LZ, LY, L)
	a = m.M
	if aQ == 0 {
		V = L
		W = 134
		X = iA
		Y = 0
		goto f
	}
	L3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	iB = 133
	L5 = m.G1
	L7 = *(*int32)(unsafe.Add(a, uint32(L5)+uint32(_consts[36])))
	en = Fn5011(m, L7)
	a = m.M
	if en == 0 {
		g1 = L
		g2 = iB
		g3 = iA
		g4 = aQ
		goto F
	}
	Ma = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ma
	iC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iC
	Mb = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(Mb)+uint32(_consts[107])))
	if cG == iC {
		dc = L
		dd = iB
		de = aQ
		df = en
		dg = iC
		goto s
	}
	ti = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ti {
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = ti + 1
f2:
	fz = m.Env.PyObject_Vectorcall(m, en, b+52, int32(-2147483648), cG)
	a = m.M
	tj = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < tj {
		goto cN
	}
	tk = tj + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = tk
	if tk != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
cN:
	tl = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < tl {
		goto cO
	}
	tm = tl + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = tm
	if tm != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
cO:
	if fz == 0 {
		DG = L
		DH = iB
		DI = aQ
		DJ = iC
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	eo = Fn5014(m, fz, b+52, -2147483647)
	a = m.M
	tn = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < tn {
		goto cP
	}
	to = tn + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = to
	if to != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
cP:
	if eo == 0 {
		am = L
		an = iB
		ao = aQ
		goto h
	}
	tp = m.G1
	Mc = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[13])))
	Md = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[126])))
	Me = m.Env.PyDict_SetItem(m, Mc, Md, eo)
	a = m.M
	if !(0 <= Me) {
		z = L
		A = 134
		B = aQ
		C = eo
		goto c
	}
	tq = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < tq {
		goto cQ
	}
	tr = tq + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = tr
	if tr != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
cQ:
	ts = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ts {
		goto cR
	}
	tt = ts + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = tt
	if tt != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
cR:
	tu = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < tu {
		goto cS
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = tv
	if tv != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
cS:
	kO = m.G1
	Mf = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[13])))
	Mg = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[130])))
	Mh = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[131])))
	Mi = m.Env.PyDict_SetItem(m, Mf, Mg, Mh)
	a = m.M
	if !(0 <= Mi) {
		c = b
		d = 1
		e = 147
		goto a
	}
	tw = 149
	Mj = m.G1
	Mk = *(*int32)(unsafe.Add(a, uint32(Mj)+uint32(_consts[56])))
	fA = Fn5011(m, Mk)
	a = m.M
	if fA == 0 {
		c = b
		d = 1
		e = tw
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	Ml = m.G1
	Mm = *(*int32)(unsafe.Add(a, uint32(Ml)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Mm
	ep = Fn5014(m, fA, b+52, -2147483647)
	a = m.M
	tx = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < tx {
		goto cT
	}
	ty = tx + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = ty
	if ty != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
cT:
	if ep == 0 {
		c = b
		d = 1
		e = tw
		goto a
	}
	tz = 0
	tA = m.G1
	Mn = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[13])))
	Mo = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[132])))
	Mp = m.Env.PyDict_SetItem(m, Mn, Mo, ep)
	a = m.M
	if !(tz <= Mp) {
		V = ep
		W = 149
		X = tz
		Y = 0
		goto f
	}
	tB = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < tB {
		goto cU
	}
	tC = tB + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = tC
	if tC != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
cU:
	kP = m.G1
	Mq = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[13])))
	Mr = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[133])))
	Ms = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[134])))
	Mt = m.Env.PyDict_SetItem(m, Mq, Mr, Ms)
	a = m.M
	if !(0 <= Mt) {
		c = b
		d = 1
		e = 150
		goto a
	}
	Mu = m.G1
	Mv = *(*int32)(unsafe.Add(a, uint32(Mu)+uint32(_consts[53])))
	cH = Fn5011(m, Mv)
	a = m.M
	if cH == 0 {
		c = b
		d = 1
		e = 156
		goto a
	}
	tD = 0
	tE = 156
	Mw = m.G1
	Mx = *(*int32)(unsafe.Add(a, uint32(Mw)+uint32(_consts[132])))
	eq = Fn5011(m, Mx)
	a = m.M
	if eq != 0 {
		goto fP
	}
	kQ = cH
	kR = tE
	kS = tD
	goto cs
fQ:
	tK = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < tK {
		goto cV
	}
	tL = tK + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = tL
	if tL != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
cV:
	tM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < tM {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = tM + 1
f3:
	i = Fn5016(m, R)
	a = m.M
	if i == 0 {
		DD = R
		DE = R
		goto ct
	}
	tN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < tN {
		goto cW
	}
	tO = tN + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = tO
	if tO != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
cW:
	tP = 0
	bh = 156
	k = Fn5017(m, i)
	a = m.M
	if k == 0 {
		kT = 0
		gH = i
		gI = bh
		gJ = kT
		gK = kT
		gL = kT
		gM = R
		gN = tP
		goto J
	}
	kU = m.G1
	tQ = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[135])))
	My = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[87])))
	Mz = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[136])))
	h = Fn5012(m, k, i, tQ, tQ, My, Mz)
	a = m.M
	if h == 0 {
		fB = 0
		l = i
		n = b
		o = g
		p = bh
		q = fB
		r = k
		s = fB
		t = fB
		u = fB
		v = R
		w = tP
		x = fB
		goto b
	}
	if i == R {
		goto f4
	}
	tR = 0
	MA = m.G1
	MB = m.Env.PyDict_SetItemString(m, h, MA+96764, R)
	a = m.M
	if !(tR <= MB) {
		iD = 0
		l = i
		n = b
		o = g
		p = bh
		q = iD
		r = k
		s = iD
		t = iD
		u = iD
		v = R
		w = tR
		x = h
		goto b
	}
f4:
	tS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < tS {
		goto cX
	}
	tT = tS + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = tT
	if tT != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
cX:
	av = m.Env.PyDict_New(m)
	a = m.M
	if av == 0 {
		eP = bh
		eQ = 0
		goto A
	}
	tU = 0
	tV = m.G1
	MC = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[137])))
	MD = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[138])))
	ME = m.Env.PyDict_SetItem(m, av, MC, MD)
	a = m.M
	if ME < tU {
		ag = i
		ah = bh
		ai = k
		aj = av
		ak = tU
		al = h
		goto i
	}
	tW = 0
	tX = m.G1
	MF = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[139])))
	MG = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[130])))
	MH = m.Env.PyDict_SetItem(m, av, MF, MG)
	a = m.M
	if MH < tW {
		ag = i
		ah = bh
		ai = k
		aj = av
		ak = tW
		al = h
		goto i
	}
	tY = 0
	tZ = m.G1
	MI = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[140])))
	MJ = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[141])))
	MK = m.Env.PyDict_SetItem(m, av, MI, MJ)
	a = m.M
	if MK < tY {
		ag = i
		ah = bh
		ai = k
		aj = av
		ak = tY
		al = h
		goto i
	}
	ML = *(*int32)(unsafe.Add(a, uint32(h)+4))
	MM = m.G16
	MN = m.G1
	t0 = *(*int32)(unsafe.Add(a, uint32(MN)+uint32(_consts[105])))
	if ML != MM {
		goto f5
	}
	MO = m.Env.PyDict_SetItem(m, h, t0, av)
	a = m.M
	t1 = MO
f6:
	t2 = 0
	if t1 < t2 {
		ag = i
		ah = bh
		ai = k
		aj = av
		ak = t2
		al = h
		goto i
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < t3 {
		goto cY
	}
	t4 = t3 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = t4
	if t4 != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
cY:
	MQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	MR = m.G16
	MS = m.G1
	t5 = *(*int32)(unsafe.Add(a, uint32(MS)+uint32(_consts[140])))
	if MQ != MR {
		goto f7
	}
	MT = m.G5
	MU = m.Env.PyDict_SetItem(m, h, t5, MT)
	a = m.M
	t6 = MU
f8:
	t7 = 0
	if t7 <= t6 {
		goto f9
	}
	eP = 172
	eQ = t7
	goto A
f5:
	MP = m.Env.PyObject_SetItem(m, h, t0, av)
	a = m.M
	t1 = MP
	goto f6
f7:
	MV = m.G5
	MW = m.Env.PyObject_SetItem(m, h, t5, MV)
	a = m.M
	t6 = MW
	goto f8
f9:
	kV = 0
	fC = m.G1
	MX = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[142])))
	MY = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[87])))
	MZ = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[13])))
	M0 = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[143])))
	bX = Fn5018(m, fC+839872, kV, MX, kV, MY, MZ, M0)
	a = m.M
	if bX == 0 {
		lD = i
		lE = 174
		lF = k
		lG = kV
		lH = h
		goto an
	}
	M1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bX)
	a = m.M
	M2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	M3 = m.G16
	M4 = m.G1
	t8 = *(*int32)(unsafe.Add(a, uint32(M4)+uint32(_consts[144])))
	if M2 != M3 {
		goto ga
	}
	M5 = m.Env.PyDict_SetItem(m, h, t8, bX)
	a = m.M
	t9 = M5
gb:
	if 0 <= t9 {
		goto gc
	}
	Dv = 174
	Dw = bX
	goto cv
ga:
	M6 = m.Env.PyObject_SetItem(m, h, t8, bX)
	a = m.M
	t9 = M6
	goto gb
gc:
	ua = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ua {
		goto cZ
	}
	ub = ua + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = ub
	if ub != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
cZ:
	bi = m.Env.PyDict_New(m)
	a = m.M
	if bi == 0 {
		eP = 180
		eQ = 0
		goto A
	}
	uc = 0
	ud = m.G1
	M7 = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[145])))
	M8 = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[146])))
	M9 = m.Env.PyDict_SetItem(m, bi, M7, M8)
	a = m.M
	if M9 < uc {
		jJ = uc
		goto T
	}
	ue = 0
	uf = m.G1
	Na = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[147])))
	Nb = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[148])))
	Nc = m.Env.PyDict_SetItem(m, bi, Na, Nb)
	a = m.M
	if Nc < ue {
		jJ = ue
		goto T
	}
	ug = 0
	uh = m.G1
	Nd = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[149])))
	Ne = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[150])))
	Nf = m.Env.PyDict_SetItem(m, bi, Nd, Ne)
	a = m.M
	if Nf < ug {
		jJ = ug
		goto T
	}
	iE = 0
	fD = m.G1
	Ng = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[151])))
	Nh = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[87])))
	Ni = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[13])))
	Nj = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[152])))
	bw = Fn5018(m, fD+839888, iE, Ng, iE, Nh, Ni, Nj)
	a = m.M
	if bw == iE {
		jJ = iE
		goto T
	}
	Nk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bw)+76)) = bi
	fE = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fE {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = fE + 1
	if fE == 1073741823 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = fE
	if fE != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ar:
	Nl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Nm = m.G16
	Nn = m.G1
	ui = *(*int32)(unsafe.Add(a, uint32(Nn)+uint32(_consts[153])))
	if Nl != Nm {
		goto gd
	}
	No = m.Env.PyDict_SetItem(m, h, ui, bw)
	a = m.M
	uj = No
ge:
	uk = 0
	if uk <= uj {
		goto gf
	}
	iF = 0
	l = i
	n = b
	o = g
	p = 180
	q = iF
	r = k
	s = iF
	t = iF
	u = iF
	v = uk
	w = bw
	x = h
	goto b
gd:
	Np = m.Env.PyObject_SetItem(m, h, ui, bw)
	a = m.M
	uj = Np
	goto ge
gf:
	ul = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ul {
		goto c0
	}
	um = ul + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = um
	if um != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
c0:
	bj = m.Env.PyDict_New(m)
	a = m.M
	if bj == 0 {
		eP = 190
		eQ = 0
		goto A
	}
	un = 0
	uo = m.G1
	Nq = *(*int32)(unsafe.Add(a, uint32(uo)+uint32(_consts[154])))
	Nr = *(*int32)(unsafe.Add(a, uint32(uo)+uint32(_consts[155])))
	Ns = m.Env.PyDict_SetItem(m, bj, Nq, Nr)
	a = m.M
	if Ns < un {
		jI = un
		goto U
	}
	up = 0
	uq = m.G1
	Nt = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[156])))
	Nu = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[157])))
	Nv = m.Env.PyDict_SetItem(m, bj, Nt, Nu)
	a = m.M
	if Nv < up {
		jI = up
		goto U
	}
	ur = 0
	us = m.G1
	Nw = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[149])))
	Nx = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[150])))
	Ny = m.Env.PyDict_SetItem(m, bj, Nw, Nx)
	a = m.M
	if Ny < ur {
		jI = ur
		goto U
	}
	iG = 0
	fF = m.G1
	Nz = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[158])))
	NA = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[87])))
	NB = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[13])))
	NC = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[159])))
	bk = Fn5018(m, fF+839904, iG, Nz, iG, NA, NB, NC)
	a = m.M
	if bk == iG {
		jI = iG
		goto U
	}
	ND = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bk)
	a = m.M
	NE = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(NE)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(bk)+64)) = kW
	ut = *(*int32)(unsafe.Add(a, uint32(kW)))
	if 1073741823 < ut {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(kW))) = ut + 1
gg:
	*(*int32)(unsafe.Add(a, uint32(bk)+76)) = bj
	fG = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fG {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = fG + 1
	if fG == 1073741823 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = fG
	if fG != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
as:
	NF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	NG = m.G16
	NH = m.G1
	uu = *(*int32)(unsafe.Add(a, uint32(NH)+uint32(_consts[161])))
	if NF != NG {
		goto gh
	}
	NI = m.Env.PyDict_SetItem(m, h, uu, bk)
	a = m.M
	uv = NI
gi:
	if 0 <= uv {
		goto gj
	}
	fH = 0
	l = i
	n = b
	o = g
	p = 190
	q = fH
	r = k
	s = fH
	t = fH
	u = fH
	v = bk
	w = fH
	x = h
	goto b
gh:
	NJ = m.Env.PyObject_SetItem(m, h, uu, bk)
	a = m.M
	uv = NJ
	goto gi
gj:
	uw = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < uw {
		goto c1
	}
	ux = uw + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = ux
	if ux != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
c1:
	bl = m.Env.PyDict_New(m)
	a = m.M
	if bl == 0 {
		eP = 197
		eQ = 0
		goto A
	}
	uy = 0
	uz = m.G1
	NK = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[162])))
	NL = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[51])))
	NM = m.Env.PyDict_SetItem(m, bl, NK, NL)
	a = m.M
	if NM < uy {
		jH = uy
		goto V
	}
	uA = 0
	uB = m.G1
	NN = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[147])))
	NO = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[148])))
	NP = m.Env.PyDict_SetItem(m, bl, NN, NO)
	a = m.M
	if NP < uA {
		jH = uA
		goto V
	}
	uC = 0
	uD = m.G1
	NQ = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[149])))
	NR = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[163])))
	NS = m.Env.PyDict_SetItem(m, bl, NQ, NR)
	a = m.M
	if NS < uC {
		jH = uC
		goto V
	}
	iH = 0
	fI = m.G1
	NT = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[164])))
	NU = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[87])))
	NV = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[13])))
	NW = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[165])))
	bx = Fn5018(m, fI+839920, iH, NT, iH, NU, NV, NW)
	a = m.M
	if bx == iH {
		jH = iH
		goto V
	}
	NX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx)+76)) = bl
	fJ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fJ {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = fJ + 1
	if fJ == 1073741823 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = fJ
	if fJ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
at:
	NY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	NZ = m.G16
	N0 = m.G1
	uE = *(*int32)(unsafe.Add(a, uint32(N0)+uint32(_consts[166])))
	if NY != NZ {
		goto gk
	}
	N1 = m.Env.PyDict_SetItem(m, h, uE, bx)
	a = m.M
	uF = N1
gl:
	uG = 0
	if uG <= uF {
		goto gm
	}
	iI = 0
	l = i
	n = b
	o = g
	p = 197
	q = iI
	r = k
	s = iI
	t = iI
	u = iI
	v = uG
	w = bx
	x = h
	goto b
gk:
	N2 = m.Env.PyObject_SetItem(m, h, uE, bx)
	a = m.M
	uF = N2
	goto gl
gm:
	uH = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < uH {
		goto c2
	}
	uI = uH + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = uI
	if uI != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
c2:
	by = m.Env.PyDict_New(m)
	a = m.M
	if by == 0 {
		eP = 201
		eQ = 0
		goto A
	}
	uJ = 0
	uK = m.G1
	N3 = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[147])))
	N4 = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[148])))
	N5 = m.Env.PyDict_SetItem(m, by, N3, N4)
	a = m.M
	if N5 < uJ {
		lI = uJ
		goto am
	}
	uL = 0
	uM = m.G1
	N6 = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[149])))
	N7 = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[51])))
	N8 = m.Env.PyDict_SetItem(m, by, N6, N7)
	a = m.M
	if N8 < uL {
		lI = uL
		goto am
	}
	iJ = 0
	fK = m.G1
	N9 = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[167])))
	Oa = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[87])))
	Ob = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[13])))
	Oc = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[168])))
	bz = Fn5018(m, fK+839936, iJ, N9, iJ, Oa, Ob, Oc)
	a = m.M
	if bz == iJ {
		lI = iJ
		goto am
	}
	Od = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bz)+76)) = by
	fL = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fL {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = fL + 1
	if fL == 1073741823 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = fL
	if fL != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
au:
	Oe = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Of = m.G16
	Og = m.G1
	uN = *(*int32)(unsafe.Add(a, uint32(Og)+uint32(_consts[169])))
	if Oe != Of {
		goto gn
	}
	Oh = m.Env.PyDict_SetItem(m, h, uN, bz)
	a = m.M
	uO = Oh
gp:
	if 0 <= uO {
		goto gq
	}
	fM = 0
	l = i
	n = b
	o = g
	p = 201
	q = fM
	r = k
	s = fM
	t = fM
	u = fM
	v = bz
	w = fM
	x = h
	goto b
gn:
	Oi = m.Env.PyObject_SetItem(m, h, uN, bz)
	a = m.M
	uO = Oi
	goto gp
gq:
	uP = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < uP {
		goto c3
	}
	uQ = uP + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = uQ
	if uQ != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
c3:
	kX = 0
	Oj = m.G1
	Ok = *(*int32)(unsafe.Add(a, uint32(Oj)+uint32(_consts[135])))
	bA = Fn5013(m, k, Ok, i, h)
	a = m.M
	if bA == kX {
		lD = i
		lE = bh
		lF = k
		lG = kX
		lH = h
		goto an
	}
	Ol = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bA)
	a = m.M
	Om = m.G1
	On = *(*int32)(unsafe.Add(a, uint32(Om)+uint32(_consts[36])))
	fN = Fn5011(m, On)
	a = m.M
	if fN == 0 {
		ag = i
		ah = 155
		ai = k
		aj = bA
		ak = kX
		al = h
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	es = Fn5014(m, fN, b+52, -2147483647)
	a = m.M
	uR = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < uR {
		goto c4
	}
	uS = uR + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = uS
	if uS != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
c4:
	if es == 0 {
		Dv = 155
		Dw = bA
		goto cv
	}
	uT = m.G1
	Oo = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[13])))
	Op = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[135])))
	Oq = m.Env.PyDict_SetItem(m, Oo, Op, es)
	a = m.M
	if !(0 <= Oq) {
		iK = 0
		l = i
		n = b
		o = g
		p = bh
		q = iK
		r = k
		s = iK
		t = iK
		u = iK
		v = bA
		w = es
		x = h
		goto b
	}
	uU = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < uU {
		goto c5
	}
	uV = uU + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = uV
	if uV != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
c5:
	uW = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < uW {
		goto c6
	}
	uX = uW + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = uX
	if uX != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
c6:
	uY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < uY {
		goto c7
	}
	uZ = uY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = uZ
	if uZ != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
c7:
	u0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u0 {
		goto c8
	}
	u1 = u0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = u1
	if u1 != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
c8:
	u2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u2 {
		goto c9
	}
	u3 = u2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u3
	if u3 != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
c9:
	Or = m.G1
	Os = *(*int32)(unsafe.Add(a, uint32(Or)+uint32(_consts[56])))
	cI = Fn5011(m, Os)
	a = m.M
	if cI == 0 {
		c = b
		d = 1
		e = 206
		goto a
	}
	Ot = m.G1
	Ou = *(*int32)(unsafe.Add(a, uint32(Ot)+uint32(_consts[130])))
	et = Fn5011(m, Ou)
	a = m.M
	if et == 0 {
		u4 = 0
		Dr = 206
		Ds = u4
		Dt = u4
		Du = cI
		goto cw
	}
	kY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kY
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = et
	u5 = m.G1
	Ov = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ov
	cJ = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[171])))
	if cJ == kY {
		ve = et
		vf = cI
		goto gr
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < u6 {
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = u6 + 1
gs:
	eu = m.Env.PyObject_Vectorcall(m, cI, b+52, int32(-2147483647), cJ)
	a = m.M
	u7 = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < u7 {
		goto da
	}
	u8 = u7 + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = u8
	if u8 != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
da:
	u9 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < u9 {
		goto db
	}
	va = u9 + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = va
	if va != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
db:
	vb = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < vb {
		goto dc
	}
	vc = vb + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = vc
	if vc != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
dc:
	if eu != 0 {
		goto gt
	}
	vd = 0
	ve = vd
	vf = vd
gr:
	lz = 206
	lA = ve
	lB = kY
	lC = vf
	goto ao
gt:
	iL = 0
	vg = m.G1
	Ow = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[13])))
	Ox = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[170])))
	Oy = m.Env.PyDict_SetItem(m, Ow, Ox, eu)
	a = m.M
	if !(iL <= Oy) {
		V = eu
		W = 206
		X = iL
		Y = 0
		goto f
	}
	vh = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < vh {
		goto dd
	}
	vi = vh + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = vi
	if vi != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
dd:
	Oz = m.G1
	OA = *(*int32)(unsafe.Add(a, uint32(Oz)+uint32(_consts[53])))
	cK = Fn5011(m, OA)
	a = m.M
	if cK == 0 {
		c = b
		d = 1
		e = 210
		goto a
	}
	vj = 210
	OB = m.G1
	OC = *(*int32)(unsafe.Add(a, uint32(OB)+uint32(_consts[170])))
	ev = Fn5011(m, OC)
	a = m.M
	if ev == 0 {
		iM = 0
		eU = cK
		eV = vj
		eW = iL
		eX = iM
		eY = iM
		eZ = iM
		e0 = iM
		goto C
	}
	ew = Fn5015(m, cK, ev)
	a = m.M
	if ew == 0 {
		iN = 0
		hg = cK
		hh = vj
		hi = iL
		hj = iN
		hk = iN
		hl = iN
		hm = iN
		hn = ev
		goto N
	}
	vk = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < vk {
		goto de
	}
	vl = vk + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = vl
	if vl != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
de:
	vm = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < vm {
		goto df
	}
	vn = vm + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = vn
	if vn != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
df:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ew
	S = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if S == 0 {
		O = 210
		P = ew
		Q = 0
		goto e
	}
	vo = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < vo {
		goto dg
	}
	vp = vo + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = vp
	if vp != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
dg:
	vq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < vq {
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = vq + 1
gu:
	y = Fn5016(m, S)
	a = m.M
	if y == 0 {
		Dr = 210
		Ds = 0
		Dt = S
		Du = S
		goto cw
	}
	vr = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < vr {
		goto dh
	}
	vs = vr + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = vs
	if vs != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
dh:
	vt = 0
	N = Fn5017(m, y)
	a = m.M
	if N == 0 {
		vu = 0
		Dx = y
		Dy = 210
		Dz = vu
		DA = vt
		DB = vu
		DC = S
		goto cu
	}
	kZ = m.G1
	vv = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[172])))
	OD = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[87])))
	OE = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[173])))
	j = Fn5012(m, N, y, vv, vv, OD, OE)
	a = m.M
	if j == 0 {
		lD = y
		lE = 210
		lF = vt
		lG = N
		lH = S
		goto an
	}
	if y == S {
		goto gv
	}
	vw = 0
	OF = m.G1
	OG = m.Env.PyDict_SetItemString(m, j, OF+96764, S)
	a = m.M
	if OG < vw {
		c8 = vw
		c9 = S
		goto v
	}
gv:
	vx = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < vx {
		goto di
	}
	vy = vx + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = vy
	if vy != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
di:
	T = m.Env.PyDict_New(m)
	a = m.M
	if T == 0 {
		Do = 210
		Dp = 0
		goto cx
	}
	vz = 0
	vA = m.G1
	OH = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[174])))
	OI = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[148])))
	OJ = m.Env.PyDict_SetItem(m, T, OH, OI)
	a = m.M
	if OJ < vz {
		c8 = vz
		c9 = T
		goto v
	}
	vB = 0
	vC = m.G1
	OK = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[175])))
	OL = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[148])))
	OM = m.Env.PyDict_SetItem(m, T, OK, OL)
	a = m.M
	if OM < vB {
		c8 = vB
		c9 = T
		goto v
	}
	vD = 0
	vE = m.G1
	ON = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[145])))
	OO = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[176])))
	OP = m.Env.PyDict_SetItem(m, T, ON, OO)
	a = m.M
	if OP < vD {
		c8 = vD
		c9 = T
		goto v
	}
	vF = 0
	vG = m.G1
	OQ = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[140])))
	OR = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[177])))
	OS = m.Env.PyDict_SetItem(m, T, OQ, OR)
	a = m.M
	if OS < vF {
		c8 = vF
		c9 = T
		goto v
	}
	vH = 0
	vI = m.G1
	OT = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[178])))
	OU = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[170])))
	OV = m.Env.PyDict_SetItem(m, T, OT, OU)
	a = m.M
	if OV < vH {
		c8 = vH
		c9 = T
		goto v
	}
	OW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	OX = m.G16
	OY = m.G1
	vJ = *(*int32)(unsafe.Add(a, uint32(OY)+uint32(_consts[105])))
	if OW != OX {
		goto gw
	}
	OZ = m.Env.PyDict_SetItem(m, j, vJ, T)
	a = m.M
	vK = OZ
gx:
	vL = 0
	if vK < vL {
		c8 = vL
		c9 = T
		goto v
	}
	vM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < vM {
		goto dj
	}
	vN = vM + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = vN
	if vN != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
dj:
	fO = 230
	bm = m.Env.PyDict_New(m)
	a = m.M
	if bm == 0 {
		Dn = fO
		goto cy
	}
	vO = 0
	O1 = m.G1
	O2 = *(*int32)(unsafe.Add(a, uint32(O1)+uint32(_consts[174])))
	O3 = m.G5
	O4 = m.Env.PyDict_SetItem(m, bm, O2, O3)
	a = m.M
	if O4 < vO {
		goto cA
	}
	ae = m.Env.PyDict_New(m)
	a = m.M
	if ae == 0 {
		goto cA
	}
	vP = 0
	vQ = m.G1
	O5 = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[179])))
	O6 = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[51])))
	O7 = m.Env.PyDict_SetItem(m, ae, O5, O6)
	a = m.M
	if O7 < vP {
		c7 = vP
		goto w
	}
	vR = 0
	vS = m.G1
	O8 = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[175])))
	O9 = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[148])))
	Pa = m.Env.PyDict_SetItem(m, ae, O8, O9)
	a = m.M
	if Pa < vR {
		c7 = vR
		goto w
	}
	vT = 0
	vU = m.G1
	Pb = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[174])))
	Pc = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[180])))
	Pd = m.Env.PyDict_SetItem(m, ae, Pb, Pc)
	a = m.M
	if Pd < vT {
		c7 = vT
		goto w
	}
	vV = 0
	vW = m.G1
	Pe = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[140])))
	Pf = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[177])))
	Pg = m.Env.PyDict_SetItem(m, ae, Pe, Pf)
	a = m.M
	if Pg < vV {
		c7 = vV
		goto w
	}
	vX = 0
	vY = m.G1
	Ph = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[178])))
	Pi = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[170])))
	Pj = m.Env.PyDict_SetItem(m, ae, Ph, Pi)
	a = m.M
	if Pj < vX {
		c7 = vX
		goto w
	}
	vZ = 0
	v0 = m.G1
	Pk = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[149])))
	Pl = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[181])))
	Pm = m.Env.PyDict_SetItem(m, ae, Pk, Pl)
	a = m.M
	if Pm < vZ {
		c7 = vZ
		goto w
	}
	k0 = 0
	fP = m.G1
	Pn = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[182])))
	Po = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[87])))
	Pp = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[13])))
	Pq = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[183])))
	bY = Fn5018(m, fP+839952, 1, Pn, k0, Po, Pp, Pq)
	a = m.M
	if bY == k0 {
		c7 = k0
		goto w
	}
	Pr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bY)+68)) = bm
	v1 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < v1 {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = v1 + 1
gy:
	*(*int32)(unsafe.Add(a, uint32(bY)+76)) = ae
	v2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < v2 {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = v2 + 1
gz:
	v3 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < v3 {
		goto dk
	}
	v4 = v3 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = v4
	if v4 != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
dk:
	v5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < v5 {
		goto dl
	}
	v6 = v5 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = v6
	if v6 != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
dl:
	v7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v7
	Ps = m.G1
	Pt = *(*int32)(unsafe.Add(a, uint32(Ps)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bY
	cL = Fn5014(m, Pt, b+52, -2147483647)
	a = m.M
	v8 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < v8 {
		goto dm
	}
	v9 = v8 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = v9
	if v9 != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
dm:
	if cL == 0 {
		C9 = fO
		Da = v7
		goto cC
	}
	Pu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Pv = m.G16
	Pw = m.G1
	wa = *(*int32)(unsafe.Add(a, uint32(Pw)+uint32(_consts[185])))
	if Pu != Pv {
		goto gA
	}
	Px = m.Env.PyDict_SetItem(m, j, wa, cL)
	a = m.M
	wb = Px
gB:
	wc = 0
	if wc <= wb {
		goto gC
	}
	iO = 0
	l = y
	n = b
	o = g
	p = fO
	q = iO
	r = wc
	s = iO
	t = iO
	u = iO
	v = j
	w = N
	x = cL
	goto b
gw:
	O0 = m.Env.PyObject_SetItem(m, j, vJ, T)
	a = m.M
	vK = O0
	goto gx
gA:
	Py = m.Env.PyObject_SetItem(m, j, wa, cL)
	a = m.M
	wb = Py
	goto gB
gC:
	wd = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < wd {
		goto dn
	}
	we = wd + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = we
	if we != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
dn:
	ex = 272
	aw = m.Env.PyDict_New(m)
	a = m.M
	if aw == 0 {
		Dn = ex
		goto cy
	}
	wf = 0
	wg = m.G1
	Pz = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[186])))
	PA = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[51])))
	PB = m.Env.PyDict_SetItem(m, aw, Pz, PA)
	a = m.M
	if PB < wf {
		ag = y
		ah = ex
		ai = wf
		aj = j
		ak = N
		al = aw
		goto i
	}
	wh = 0
	wi = m.G1
	PC = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[174])))
	PD = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[148])))
	PE = m.Env.PyDict_SetItem(m, aw, PC, PD)
	a = m.M
	if PE < wh {
		ag = y
		ah = ex
		ai = wh
		aj = j
		ak = N
		al = aw
		goto i
	}
	wj = 0
	wk = m.G1
	PF = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[149])))
	PG = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[181])))
	PH = m.Env.PyDict_SetItem(m, aw, PF, PG)
	a = m.M
	if PH < wj {
		ag = y
		ah = ex
		ai = wj
		aj = j
		ak = N
		al = aw
		goto i
	}
	iP = 0
	fQ = m.G1
	PI = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[187])))
	PJ = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[87])))
	PK = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[13])))
	PL = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[188])))
	bB = Fn5018(m, fQ+839968, iP, PI, iP, PJ, PK, PL)
	a = m.M
	if bB == iP {
		ag = y
		ah = ex
		ai = iP
		aj = j
		ak = N
		al = aw
		goto i
	}
	PM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bB)+76)) = aw
	fR = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fR {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = fR + 1
	if fR == 1073741823 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = fR
	if fR != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
av:
	PN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	PO = m.G16
	PP = m.G1
	wl = *(*int32)(unsafe.Add(a, uint32(PP)+uint32(_consts[189])))
	if PN != PO {
		goto gD
	}
	PQ = m.Env.PyDict_SetItem(m, j, wl, bB)
	a = m.M
	wm = PQ
gE:
	wn = 0
	if wn <= wm {
		goto gF
	}
	wz = ex
	wA = bB
	wB = wn
	wC = 0
gG:
	k2 = 0
	l = y
	n = b
	o = g
	p = wz
	q = wA
	r = wB
	s = k2
	t = k2
	u = wC
	v = j
	w = N
	x = k2
	goto b
gD:
	PR = m.Env.PyObject_SetItem(m, j, wl, bB)
	a = m.M
	wm = PR
	goto gE
gH:
	wD = 0
	wE = m.G1
	PZ = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[13])))
	P0 = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[172])))
	P1 = m.Env.PyDict_SetItem(m, PZ, P0, ez)
	a = m.M
	if wD <= P1 {
		goto gI
	}
	k3 = 0
	l = y
	n = b
	o = g
	p = 210
	q = aR
	r = wD
	s = k3
	t = k3
	u = k3
	v = j
	w = N
	x = ez
	goto b
gF:
	wo = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < wo {
		goto do
	}
	wp = wo + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = wp
	if wp != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
do:
	wq = 0
	PS = m.G1
	PT = *(*int32)(unsafe.Add(a, uint32(PS)+uint32(_consts[172])))
	aR = Fn5013(m, N, PT, y, j)
	a = m.M
	if aR == 0 {
		C9 = 210
		Da = wq
		goto cC
	}
	PU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	iQ = 209
	PV = m.G1
	PW = *(*int32)(unsafe.Add(a, uint32(PV)+uint32(_consts[36])))
	ey = Fn5011(m, PW)
	a = m.M
	if ey == 0 {
		Dc = iQ
		Dd = aR
		De = 0
		Df = wq
		goto cB
	}
	PX = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = PX
	k1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k1
	PY = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(PY)+uint32(_consts[107])))
	if cM == 0 {
		gH = y
		gI = iQ
		gJ = aR
		gK = k1
		gL = ey
		gM = j
		gN = N
		goto J
	}
	wr = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < wr {
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = wr + 1
gJ:
	fS = m.Env.PyObject_Vectorcall(m, ey, b+52, int32(-2147483648), cM)
	a = m.M
	ws = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < ws {
		goto dp
	}
	wt = ws + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = wt
	if wt != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
dp:
	wu = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < wu {
		goto dq
	}
	wv = wu + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = wv
	if wv != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
dq:
	if fS == 0 {
		gH = y
		gI = iQ
		gJ = aR
		gK = k1
		gL = 0
		gM = j
		gN = N
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aR
	ww = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ww
	ez = Fn5014(m, fS, b+52, -2147483647)
	a = m.M
	wx = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < wx {
		goto dr
	}
	wy = wx + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = wy
	if wy != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
dr:
	if ez != 0 {
		goto gH
	}
	wz = iQ
	wA = aR
	wB = ww
	wC = 0
	goto gG
gI:
	wF = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < wF {
		goto ds
	}
	wG = wF + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = wG
	if wG != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
ds:
	wH = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < wH {
		goto dt
	}
	wI = wH + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = wI
	if wI != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
dt:
	wJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < wJ {
		goto du
	}
	wK = wJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = wK
	if wK != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
du:
	wL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < wL {
		goto dv
	}
	wM = wL + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = wM
	if wM != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
dv:
	wN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < wN {
		goto dw
	}
	wO = wN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = wO
	if wO != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
dw:
	aS = m.Env.PyDict_New(m)
	a = m.M
	if aS == 0 {
		c = b
		d = 1
		e = 291
		goto a
	}
	wP = 0
	k4 = 291
	wQ = m.G1
	P2 = *(*int32)(unsafe.Add(a, uint32(wQ)+uint32(_consts[190])))
	P3 = *(*int32)(unsafe.Add(a, uint32(wQ)+uint32(_consts[191])))
	P4 = m.Env.PyDict_SetItem(m, aS, P2, P3)
	a = m.M
	if P4 < wP {
		aD = aS
		aE = k4
		aF = wP
		goto k
	}
	wR = 0
	wS = m.G1
	P5 = *(*int32)(unsafe.Add(a, uint32(wS)+uint32(_consts[149])))
	P6 = *(*int32)(unsafe.Add(a, uint32(wS)+uint32(_consts[192])))
	P7 = m.Env.PyDict_SetItem(m, aS, P5, P6)
	a = m.M
	if P7 < wR {
		aD = aS
		aE = k4
		aF = wR
		goto k
	}
	iR = 0
	fT = m.G1
	P8 = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[193])))
	P9 = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[87])))
	Qa = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[13])))
	Qb = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[194])))
	bZ = Fn5018(m, fT+839984, iR, P8, iR, P9, Qa, Qb)
	a = m.M
	if bZ == iR {
		c4 = aS
		c5 = k4
		c6 = iR
		goto x
	}
	Qc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+76)) = aS
	fU = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fU {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = fU + 1
	if fU == 1073741823 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = fU
	if fU != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aw:
	wT = 0
	wU = m.G1
	Qd = *(*int32)(unsafe.Add(a, uint32(wU)+uint32(_consts[13])))
	Qe = *(*int32)(unsafe.Add(a, uint32(wU)+uint32(_consts[193])))
	Qf = m.Env.PyDict_SetItem(m, Qd, Qe, bZ)
	a = m.M
	if !(wT <= Qf) {
		O = 291
		P = bZ
		Q = wT
		goto e
	}
	wV = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < wV {
		goto dx
	}
	wW = wV + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = wW
	if wW != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
dx:
	bC = m.Env.PyDict_New(m)
	a = m.M
	if bC == 0 {
		c = b
		d = 1
		e = 308
		goto a
	}
	wX = 0
	wY = m.G1
	Qg = *(*int32)(unsafe.Add(a, uint32(wY)+uint32(_consts[190])))
	Qh = *(*int32)(unsafe.Add(a, uint32(wY)+uint32(_consts[191])))
	Qi = m.Env.PyDict_SetItem(m, bC, Qg, Qh)
	a = m.M
	if Qi < wX {
		lw = wX
		goto ap
	}
	wZ = 0
	w0 = m.G1
	Qj = *(*int32)(unsafe.Add(a, uint32(w0)+uint32(_consts[149])))
	Qk = *(*int32)(unsafe.Add(a, uint32(w0)+uint32(_consts[192])))
	Ql = m.Env.PyDict_SetItem(m, bC, Qj, Qk)
	a = m.M
	if Ql < wZ {
		lw = wZ
		goto ap
	}
	iS = 0
	fV = m.G1
	Qm = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[195])))
	Qn = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[87])))
	Qo = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[13])))
	Qp = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[196])))
	b0 = Fn5018(m, fV+840000, iS, Qm, iS, Qn, Qo, Qp)
	a = m.M
	if b0 == iS {
		lw = iS
		goto ap
	}
	Qq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+76)) = bC
	fW = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fW {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = fW + 1
	if fW == 1073741823 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = fW
	if fW != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
ax:
	w1 = 0
	w2 = m.G1
	Qr = *(*int32)(unsafe.Add(a, uint32(w2)+uint32(_consts[13])))
	Qs = *(*int32)(unsafe.Add(a, uint32(w2)+uint32(_consts[195])))
	Qt = m.Env.PyDict_SetItem(m, Qr, Qs, b0)
	a = m.M
	if !(w1 <= Qt) {
		V = b0
		W = 308
		X = w1
		Y = 0
		goto f
	}
	w3 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < w3 {
		goto dy
	}
	w4 = w3 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = w4
	if w4 != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
dy:
	aT = m.Env.PyDict_New(m)
	a = m.M
	if aT == 0 {
		c = b
		d = 1
		e = 326
		goto a
	}
	w5 = 0
	k5 = 326
	w6 = m.G1
	Qu = *(*int32)(unsafe.Add(a, uint32(w6)+uint32(_consts[197])))
	Qv = *(*int32)(unsafe.Add(a, uint32(w6)+uint32(_consts[192])))
	Qw = m.Env.PyDict_SetItem(m, aT, Qu, Qv)
	a = m.M
	if Qw < w5 {
		aD = aT
		aE = k5
		aF = w5
		goto k
	}
	w7 = 0
	w8 = m.G1
	Qx = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[149])))
	Qy = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[192])))
	Qz = m.Env.PyDict_SetItem(m, aT, Qx, Qy)
	a = m.M
	if Qz < w7 {
		aD = aT
		aE = k5
		aF = w7
		goto k
	}
	iT = 0
	fX = m.G1
	QA = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[198])))
	QB = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[87])))
	QC = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[13])))
	QD = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[199])))
	b1 = Fn5018(m, fX+840016, iT, QA, iT, QB, QC, QD)
	a = m.M
	if b1 == iT {
		am = aT
		an = k5
		ao = iT
		goto h
	}
	QE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b1)+76)) = aT
	fY = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fY {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = fY + 1
	if fY == 1073741823 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = fY
	if fY != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ay:
	w9 = 0
	xa = m.G1
	QF = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[13])))
	QG = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[198])))
	QH = m.Env.PyDict_SetItem(m, QF, QG, b1)
	a = m.M
	if !(w9 <= QH) {
		O = 326
		P = b1
		Q = w9
		goto e
	}
	xb = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < xb {
		goto dz
	}
	xc = xb + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = xc
	if xc != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
dz:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	QI = m.G1
	QJ = *(*int32)(unsafe.Add(a, uint32(QI)+uint32(_consts[200])))
	eA = Fn5014(m, QJ, b+52, -2147483648)
	a = m.M
	if eA == 0 {
		c = b
		d = 1
		e = 354
		goto a
	}
	xd = 0
	xe = m.G1
	QK = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[13])))
	QL = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[201])))
	QM = m.Env.PyDict_SetItem(m, QK, QL, eA)
	a = m.M
	if !(xd <= QM) {
		O = 354
		P = eA
		Q = xd
		goto e
	}
	xf = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < xf {
		goto dA
	}
	xg = xf + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = xg
	if xg != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
dA:
	bn = m.Env.PyDict_New(m)
	a = m.M
	if bn == 0 {
		c = b
		d = 1
		e = 357
		goto a
	}
	xh = 0
	xi = m.G1
	QN = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[190])))
	QO = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[202])))
	QP = m.Env.PyDict_SetItem(m, bn, QN, QO)
	a = m.M
	if QP < xh {
		jx = xh
		goto X
	}
	xj = 0
	xk = m.G1
	QQ = *(*int32)(unsafe.Add(a, uint32(xk)+uint32(_consts[147])))
	QR = *(*int32)(unsafe.Add(a, uint32(xk)+uint32(_consts[148])))
	QS = m.Env.PyDict_SetItem(m, bn, QQ, QR)
	a = m.M
	if QS < xj {
		jx = xj
		goto X
	}
	xl = 0
	xm = m.G1
	QT = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[149])))
	QU = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[51])))
	QV = m.Env.PyDict_SetItem(m, bn, QT, QU)
	a = m.M
	if QV < xl {
		jx = xl
		goto X
	}
	iU = 0
	fZ = m.G1
	QW = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[203])))
	QX = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[87])))
	QY = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[13])))
	QZ = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[204])))
	b2 = Fn5018(m, fZ+840032, iU, QW, iU, QX, QY, QZ)
	a = m.M
	if b2 == iU {
		jx = iU
		goto X
	}
	Q0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b2)+76)) = bn
	f0 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < f0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = f0 + 1
	if f0 == 1073741823 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = f0
	if f0 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
az:
	xn = 0
	xo = m.G1
	Q1 = *(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[13])))
	Q2 = *(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[203])))
	Q3 = m.Env.PyDict_SetItem(m, Q1, Q2, b2)
	a = m.M
	if !(xn <= Q3) {
		V = b2
		W = 357
		X = xn
		Y = 0
		goto f
	}
	xp = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < xp {
		goto dB
	}
	xq = xp + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = xq
	if xq != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
dB:
	ax = m.Env.PyDict_New(m)
	a = m.M
	if ax == 0 {
		c = b
		d = 1
		e = 392
		goto a
	}
	xr = 0
	iV = 392
	xs = m.G1
	Q4 = *(*int32)(unsafe.Add(a, uint32(xs)+uint32(_consts[190])))
	Q5 = *(*int32)(unsafe.Add(a, uint32(xs)+uint32(_consts[191])))
	Q6 = m.Env.PyDict_SetItem(m, ax, Q4, Q5)
	a = m.M
	if Q6 < xr {
		aD = ax
		aE = iV
		aF = xr
		goto k
	}
	xt = 0
	xu = m.G1
	Q7 = *(*int32)(unsafe.Add(a, uint32(xu)+uint32(_consts[147])))
	Q8 = *(*int32)(unsafe.Add(a, uint32(xu)+uint32(_consts[148])))
	Q9 = m.Env.PyDict_SetItem(m, ax, Q7, Q8)
	a = m.M
	if Q9 < xt {
		aD = ax
		aE = iV
		aF = xt
		goto k
	}
	xv = 0
	xw = m.G1
	Ra = *(*int32)(unsafe.Add(a, uint32(xw)+uint32(_consts[149])))
	Rb = *(*int32)(unsafe.Add(a, uint32(xw)+uint32(_consts[51])))
	Rc = m.Env.PyDict_SetItem(m, ax, Ra, Rb)
	a = m.M
	if Rc < xv {
		aD = ax
		aE = iV
		aF = xv
		goto k
	}
	iW = 0
	f1 = m.G1
	Rd = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[205])))
	Re = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[87])))
	Rf = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[13])))
	Rg = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[206])))
	b3 = Fn5018(m, f1+840048, iW, Rd, iW, Re, Rf, Rg)
	a = m.M
	if b3 == iW {
		am = ax
		an = iV
		ao = iW
		goto h
	}
	Rh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b3)+76)) = ax
	f2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < f2 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = f2 + 1
	if f2 == 1073741823 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = f2
	if f2 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aA:
	xx = 0
	xy = m.G1
	Ri = *(*int32)(unsafe.Add(a, uint32(xy)+uint32(_consts[13])))
	Rj = *(*int32)(unsafe.Add(a, uint32(xy)+uint32(_consts[205])))
	Rk = m.Env.PyDict_SetItem(m, Ri, Rj, b3)
	a = m.M
	if !(xx <= Rk) {
		O = 392
		P = b3
		Q = xx
		goto e
	}
	xz = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < xz {
		goto dC
	}
	xA = xz + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = xA
	if xA != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
dC:
	xB = 0
	iX = m.G1
	Rl = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[16])))
	xC = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[207])))
	Rm = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[87])))
	Rn = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[208])))
	f = Fn5012(m, xB, Rl, xC, xC, Rm, Rn)
	a = m.M
	if f == 0 {
		c = b
		d = 1
		e = 414
		goto a
	}
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		O = 414
		P = f
		Q = xB
		goto e
	}
	xD = 0
	b4 = 414
	xE = m.G1
	Ro = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[209])))
	Rp = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[210])))
	Rq = m.Env.PyDict_SetItem(m, D, Ro, Rp)
	a = m.M
	if Rq < xD {
		a0 = D
		a1 = b4
		a2 = xD
		goto l
	}
	xF = 0
	xG = m.G1
	Rr = *(*int32)(unsafe.Add(a, uint32(xG)+uint32(_consts[211])))
	Rs = *(*int32)(unsafe.Add(a, uint32(xG)+uint32(_consts[212])))
	Rt = m.Env.PyDict_SetItem(m, D, Rr, Rs)
	a = m.M
	if Rt < xF {
		a0 = D
		a1 = b4
		a2 = xF
		goto l
	}
	xH = 0
	xI = m.G1
	Ru = *(*int32)(unsafe.Add(a, uint32(xI)+uint32(_consts[213])))
	Rv = *(*int32)(unsafe.Add(a, uint32(xI)+uint32(_consts[214])))
	Rw = m.Env.PyDict_SetItem(m, D, Ru, Rv)
	a = m.M
	if Rw < xH {
		a0 = D
		a1 = b4
		a2 = xH
		goto l
	}
	xJ = 0
	xK = m.G1
	Rx = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[215])))
	Ry = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[216])))
	Rz = m.Env.PyDict_SetItem(m, D, Rx, Ry)
	a = m.M
	if Rz < xJ {
		a0 = D
		a1 = b4
		a2 = xJ
		goto l
	}
	xL = 0
	xM = m.G1
	RA = *(*int32)(unsafe.Add(a, uint32(xM)+uint32(_consts[217])))
	RB = *(*int32)(unsafe.Add(a, uint32(xM)+uint32(_consts[218])))
	RC = m.Env.PyDict_SetItem(m, D, RA, RB)
	a = m.M
	if RC < xL {
		a0 = D
		a1 = b4
		a2 = xL
		goto l
	}
	xN = 0
	xO = m.G1
	RD = *(*int32)(unsafe.Add(a, uint32(xO)+uint32(_consts[219])))
	RE = *(*int32)(unsafe.Add(a, uint32(xO)+uint32(_consts[220])))
	RF = m.Env.PyDict_SetItem(m, D, RD, RE)
	a = m.M
	if RF < xN {
		a0 = D
		a1 = b4
		a2 = xN
		goto l
	}
	xP = 0
	xQ = m.G1
	RG = *(*int32)(unsafe.Add(a, uint32(xQ)+uint32(_consts[221])))
	RH = *(*int32)(unsafe.Add(a, uint32(xQ)+uint32(_consts[222])))
	RI = m.Env.PyDict_SetItem(m, D, RG, RH)
	a = m.M
	if RI < xP {
		a0 = D
		a1 = b4
		a2 = xP
		goto l
	}
	RJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	RK = m.G16
	RL = m.G1
	xR = *(*int32)(unsafe.Add(a, uint32(RL)+uint32(_consts[105])))
	if RJ != RK {
		goto gK
	}
	RM = m.Env.PyDict_SetItem(m, f, xR, D)
	a = m.M
	xS = RM
gL:
	xT = 0
	if xS < xT {
		gR = D
		gS = b4
		gT = xT
		gU = f
		goto I
	}
	xU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < xU {
		goto dD
	}
	xV = xU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = xV
	if xV != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
dD:
	k6 = 421
	RO = m.G1
	RP = *(*int32)(unsafe.Add(a, uint32(RO)+uint32(_consts[37])))
	eB = Fn5011(m, RP)
	a = m.M
	if eB == 0 {
		jv = k6
		goto Y
	}
	RQ = m.G16
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = RQ
	k7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k7
	RR = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(RR)+uint32(_consts[223])))
	if cN != 0 {
		goto gM
	}
	eM = k6
	eN = eB
	eO = k7
	goto B
gK:
	RN = m.Env.PyObject_SetItem(m, f, xR, D)
	a = m.M
	xS = RN
	goto gL
gM:
	xW = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < xW {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = xW + 1
gN:
	cO = m.Env.PyObject_Vectorcall(m, eB, b+52, int32(-2147483648), cN)
	a = m.M
	xX = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < xX {
		goto dE
	}
	xY = xX + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = xY
	if xY != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
dE:
	xZ = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < xZ {
		goto dF
	}
	x0 = xZ + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = x0
	if x0 != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
dF:
	if cO == 0 {
		lu = k6
		lv = k7
		goto aq
	}
	RS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	RT = m.G16
	RU = m.G1
	x1 = *(*int32)(unsafe.Add(a, uint32(RU)+uint32(_consts[209])))
	if RS != RT {
		goto gO
	}
	RV = m.Env.PyDict_SetItem(m, f, x1, cO)
	a = m.M
	x2 = RV
gP:
	x3 = 0
	if x3 <= x2 {
		goto gQ
	}
	br = cO
	bs = 421
	bt = x3
m:
	C1 = br
	C2 = bs
	C3 = bt
	C4 = 0
	C5 = f
	goto fO
gO:
	RW = m.Env.PyObject_SetItem(m, f, x1, cO)
	a = m.M
	x2 = RW
	goto gP
gQ:
	x4 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < x4 {
		goto dG
	}
	x5 = x4 + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = x5
	if x5 != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
dG:
	RX = m.G1
	RY = *(*int32)(unsafe.Add(a, uint32(RX)+uint32(_consts[37])))
	eC = Fn5011(m, RY)
	a = m.M
	if eC == 0 {
		O = 422
		P = f
		Q = 0
		goto e
	}
	RZ = m.G16
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = RZ
	k8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k8
	R0 = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(R0)+uint32(_consts[223])))
	if cP == k8 {
		yb = eC
		goto gR
	}
	x6 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < x6 {
		goto gS
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = x6 + 1
gS:
	cQ = m.Env.PyObject_Vectorcall(m, eC, b+52, int32(-2147483648), cP)
	a = m.M
	x7 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < x7 {
		goto dH
	}
	x8 = x7 + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = x8
	if x8 != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
dH:
	x9 = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < x9 {
		goto dI
	}
	ya = x9 + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = ya
	if ya != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
dI:
	if cQ != 0 {
		goto gT
	}
	yb = 0
gR:
	CY = 422
	CZ = k8
	C0 = yb
gU:
	ju = 0
	fc = b
	fd = g
	fe = CY
	ff = ju
	fg = ju
	fh = ju
	fi = ju
	fj = f
	fk = CZ
	fl = C0
	goto Q
gT:
	R1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R2 = m.G16
	R3 = m.G1
	yc = *(*int32)(unsafe.Add(a, uint32(R3)+uint32(_consts[211])))
	if R1 != R2 {
		goto gV
	}
	R4 = m.Env.PyDict_SetItem(m, f, yc, cQ)
	a = m.M
	yd = R4
gW:
	ye = 0
	if ye <= yd {
		goto gX
	}
	br = cQ
	bs = 422
	bt = ye
	goto m
gV:
	R5 = m.Env.PyObject_SetItem(m, f, yc, cQ)
	a = m.M
	yd = R5
	goto gW
gX:
	yf = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < yf {
		goto dJ
	}
	yg = yf + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = yg
	if yg != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
dJ:
	R6 = m.G1
	R7 = *(*int32)(unsafe.Add(a, uint32(R6)+uint32(_consts[37])))
	eD = Fn5011(m, R7)
	a = m.M
	if eD == 0 {
		O = 423
		P = f
		Q = 0
		goto e
	}
	R8 = m.G16
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R8
	k9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k9
	R9 = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(R9)+uint32(_consts[223])))
	if cR == k9 {
		ym = eD
		goto gY
	}
	yh = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < yh {
		goto gZ
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = yh + 1
gZ:
	cS = m.Env.PyObject_Vectorcall(m, eD, b+52, int32(-2147483648), cR)
	a = m.M
	yi = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < yi {
		goto dK
	}
	yj = yi + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = yj
	if yj != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
dK:
	yk = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < yk {
		goto dL
	}
	yl = yk + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = yl
	if yl != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
dL:
	if cS != 0 {
		goto g0
	}
	ym = 0
gY:
	lz = 423
	lA = ym
	lB = f
	lC = k9
	goto ao
g0:
	Sa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Sb = m.G16
	Sc = m.G1
	yn = *(*int32)(unsafe.Add(a, uint32(Sc)+uint32(_consts[213])))
	if Sa != Sb {
		goto g1
	}
	Sd = m.Env.PyDict_SetItem(m, f, yn, cS)
	a = m.M
	yo = Sd
g2:
	yp = 0
	if yp <= yo {
		goto g3
	}
	br = cS
	bs = 423
	bt = yp
	goto m
g1:
	Se = m.Env.PyObject_SetItem(m, f, yn, cS)
	a = m.M
	yo = Se
	goto g2
g3:
	yq = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < yq {
		goto dM
	}
	yr = yq + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = yr
	if yr != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
dM:
	la = 424
	Sf = m.G1
	Sg = *(*int32)(unsafe.Add(a, uint32(Sf)+uint32(_consts[37])))
	eE = Fn5011(m, Sg)
	a = m.M
	if eE == 0 {
		jv = la
		goto Y
	}
	Sh = m.G16
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Sh
	lb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lb
	Si = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(Si)+uint32(_consts[223])))
	if cT == 0 {
		eM = la
		eN = eE
		eO = lb
		goto B
	}
	ys = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ys {
		goto g4
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = ys + 1
g4:
	cU = m.Env.PyObject_Vectorcall(m, eE, b+52, int32(-2147483648), cT)
	a = m.M
	yt = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < yt {
		goto dN
	}
	yu = yt + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = yu
	if yu != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
dN:
	yv = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < yv {
		goto dO
	}
	yw = yv + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = yw
	if yw != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
dO:
	if cU == 0 {
		lu = la
		lv = lb
		goto aq
	}
	Sj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Sk = m.G16
	Sl = m.G1
	yx = *(*int32)(unsafe.Add(a, uint32(Sl)+uint32(_consts[215])))
	if Sj != Sk {
		goto g5
	}
	Sm = m.Env.PyDict_SetItem(m, f, yx, cU)
	a = m.M
	yy = Sm
g6:
	yz = 0
	if yz <= yy {
		goto g7
	}
	br = cU
	bs = 424
	bt = yz
	goto m
g5:
	Sn = m.Env.PyObject_SetItem(m, f, yx, cU)
	a = m.M
	yy = Sn
	goto g6
g7:
	yA = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < yA {
		goto dP
	}
	yB = yA + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = yB
	if yB != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
dP:
	So = m.G1
	Sp = *(*int32)(unsafe.Add(a, uint32(So)+uint32(_consts[37])))
	eF = Fn5011(m, Sp)
	a = m.M
	if eF == 0 {
		O = 425
		P = f
		Q = 0
		goto e
	}
	Sq = m.G16
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Sq
	lc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lc
	Sr = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(Sr)+uint32(_consts[223])))
	if cV == lc {
		yH = eF
		goto g8
	}
	yC = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < yC {
		goto g9
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = yC + 1
g9:
	cW = m.Env.PyObject_Vectorcall(m, eF, b+52, int32(-2147483648), cV)
	a = m.M
	yD = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < yD {
		goto dQ
	}
	yE = yD + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = yE
	if yE != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
dQ:
	yF = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < yF {
		goto dR
	}
	yG = yF + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = yG
	if yG != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
dR:
	if cW != 0 {
		goto ha
	}
	yH = 0
g8:
	CY = 425
	CZ = lc
	C0 = yH
	goto gU
ha:
	Ss = *(*int32)(unsafe.Add(a, uint32(f)+4))
	St = m.G16
	Su = m.G1
	yI = *(*int32)(unsafe.Add(a, uint32(Su)+uint32(_consts[217])))
	if Ss != St {
		goto hb
	}
	Sv = m.Env.PyDict_SetItem(m, f, yI, cW)
	a = m.M
	yJ = Sv
hc:
	yK = 0
	if yK <= yJ {
		goto hd
	}
	br = cW
	bs = 425
	bt = yK
	goto m
hb:
	Sw = m.Env.PyObject_SetItem(m, f, yI, cW)
	a = m.M
	yJ = Sw
	goto hc
hd:
	yL = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < yL {
		goto dS
	}
	yM = yL + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = yM
	if yM != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
dS:
	Sx = m.G1
	Sy = *(*int32)(unsafe.Add(a, uint32(Sx)+uint32(_consts[37])))
	eG = Fn5011(m, Sy)
	a = m.M
	if eG == 0 {
		O = 426
		P = f
		Q = 0
		goto e
	}
	Sz = m.G16
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Sz
	ld = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ld
	SA = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(SA)+uint32(_consts[223])))
	if cX == ld {
		yS = eG
		goto he
	}
	yN = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < yN {
		goto hf
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = yN + 1
hf:
	cY = m.Env.PyObject_Vectorcall(m, eG, b+52, int32(-2147483648), cX)
	a = m.M
	yO = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < yO {
		goto dT
	}
	yP = yO + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = yP
	if yP != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
dT:
	yQ = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < yQ {
		goto dU
	}
	yR = yQ + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = yR
	if yR != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
dU:
	if cY != 0 {
		goto hg
	}
	yS = 0
he:
	lz = 426
	lA = yS
	lB = f
	lC = ld
	goto ao
hg:
	SB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	SC = m.G16
	SD = m.G1
	yT = *(*int32)(unsafe.Add(a, uint32(SD)+uint32(_consts[219])))
	if SB != SC {
		goto hh
	}
	SE = m.Env.PyDict_SetItem(m, f, yT, cY)
	a = m.M
	yU = SE
hi:
	yV = 0
	if yV <= yU {
		goto hj
	}
	br = cY
	bs = 426
	bt = yV
	goto m
hh:
	SF = m.Env.PyObject_SetItem(m, f, yT, cY)
	a = m.M
	yU = SF
	goto hi
hj:
	yW = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < yW {
		goto dV
	}
	yX = yW + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = yX
	if yX != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
dV:
	le = 427
	SG = m.G1
	SH = *(*int32)(unsafe.Add(a, uint32(SG)+uint32(_consts[37])))
	eH = Fn5011(m, SH)
	a = m.M
	if eH == 0 {
		jv = le
		goto Y
	}
	SI = m.G16
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = SI
	lf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lf
	SJ = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(SJ)+uint32(_consts[223])))
	if cZ == 0 {
		eM = le
		eN = eH
		eO = lf
		goto B
	}
	yY = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < yY {
		goto hk
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = yY + 1
hk:
	c0 = m.Env.PyObject_Vectorcall(m, eH, b+52, int32(-2147483648), cZ)
	a = m.M
	yZ = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < yZ {
		goto dW
	}
	y0 = yZ + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = y0
	if y0 != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
dW:
	y1 = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < y1 {
		goto dX
	}
	y2 = y1 + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = y2
	if y2 != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
dX:
	if c0 == 0 {
		lu = le
		lv = lf
		goto aq
	}
	SK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	SL = m.G16
	SM = m.G1
	y3 = *(*int32)(unsafe.Add(a, uint32(SM)+uint32(_consts[221])))
	if SK != SL {
		goto hl
	}
	SN = m.Env.PyDict_SetItem(m, f, y3, c0)
	a = m.M
	y4 = SN
hm:
	y5 = 0
	if y5 <= y4 {
		goto hn
	}
	br = c0
	bs = 427
	bt = y5
	goto m
hl:
	SO = m.Env.PyObject_SetItem(m, f, y3, c0)
	a = m.M
	y4 = SO
	goto hm
hn:
	y6 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < y6 {
		goto dY
	}
	y7 = y6 + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = y7
	if y7 != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
dY:
	ay = m.Env.PyDict_New(m)
	a = m.M
	if ay == 0 {
		O = 429
		P = f
		Q = 0
		goto e
	}
	y8 = 0
	iY = 429
	y9 = m.G1
	SP = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[224])))
	SQ = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[191])))
	SR = m.Env.PyDict_SetItem(m, ay, SP, SQ)
	a = m.M
	if SR < y8 {
		a0 = ay
		a1 = iY
		a2 = y8
		goto l
	}
	za = 0
	zb = m.G1
	SS = *(*int32)(unsafe.Add(a, uint32(zb)+uint32(_consts[225])))
	ST = *(*int32)(unsafe.Add(a, uint32(zb)+uint32(_consts[101])))
	SU = m.Env.PyDict_SetItem(m, ay, SS, ST)
	a = m.M
	if SU < za {
		a0 = ay
		a1 = iY
		a2 = za
		goto l
	}
	zc = 0
	zd = m.G1
	SV = *(*int32)(unsafe.Add(a, uint32(zd)+uint32(_consts[149])))
	SW = *(*int32)(unsafe.Add(a, uint32(zd)+uint32(_consts[65])))
	SX = m.Env.PyDict_SetItem(m, ay, SV, SW)
	a = m.M
	if SX < zc {
		a0 = ay
		a1 = iY
		a2 = zc
		goto l
	}
	lg = 0
	f3 = m.G1
	SY = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[226])))
	SZ = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[87])))
	S0 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[13])))
	S1 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[227])))
	bD = Fn5018(m, f3+840064, 2, SY, lg, SZ, S0, S1)
	a = m.M
	if bD == lg {
		gR = ay
		gS = iY
		gT = lg
		gU = f
		goto I
	}
	S2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bD)
	a = m.M
	S3 = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(S3)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(bD)+64)) = lh
	ze = *(*int32)(unsafe.Add(a, uint32(lh)))
	if 1073741823 < ze {
		goto ho
	}
	*(*int32)(unsafe.Add(a, uint32(lh))) = ze + 1
ho:
	*(*int32)(unsafe.Add(a, uint32(bD)+76)) = ay
	f4 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < f4 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = f4 + 1
	if f4 == 1073741823 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = f4
	if f4 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aB:
	c1 = Fn5019(m, bD)
	a = m.M
	if c1 == 0 {
		eM = 429
		eN = bD
		eO = 0
		goto B
	}
	zf = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < zf {
		goto dZ
	}
	zg = zf + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = zg
	if zg != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
dZ:
	S4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	S5 = m.G16
	S6 = m.G1
	zh = *(*int32)(unsafe.Add(a, uint32(S6)+uint32(_consts[185])))
	if S4 != S5 {
		goto hp
	}
	S7 = m.Env.PyDict_SetItem(m, f, zh, c1)
	a = m.M
	zi = S7
hq:
	zj = 0
	if zj <= zi {
		goto hr
	}
	br = c1
	bs = 429
	bt = zj
	goto m
hp:
	S8 = m.Env.PyObject_SetItem(m, f, zh, c1)
	a = m.M
	zi = S8
	goto hq
hr:
	zk = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < zk {
		goto d0
	}
	zl = zk + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = zl
	if zl != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
d0:
	bE = m.Env.PyDict_New(m)
	a = m.M
	if bE == 0 {
		O = 511
		P = f
		Q = 0
		goto e
	}
	zm = 0
	zn = 511
	zo = m.G1
	S9 = *(*int32)(unsafe.Add(a, uint32(zo)+uint32(_consts[149])))
	Ta = *(*int32)(unsafe.Add(a, uint32(zo)+uint32(_consts[163])))
	Tb = m.Env.PyDict_SetItem(m, bE, S9, Ta)
	a = m.M
	if Tb < zm {
		a0 = bE
		a1 = zn
		a2 = zm
		goto l
	}
	iZ = 0
	f5 = m.G1
	Tc = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[229])))
	Td = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[87])))
	Te = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[13])))
	Tf = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[230])))
	bF = Fn5018(m, f5+840080, iZ, Tc, iZ, Td, Te, Tf)
	a = m.M
	if bF == iZ {
		gR = bE
		gS = zn
		gT = iZ
		gU = f
		goto I
	}
	Tg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bF)+76)) = bE
	f6 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < f6 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = f6 + 1
	if f6 == 1073741823 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = f6
	if f6 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
aC:
	Th = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Ti = m.G16
	Tj = m.G1
	zp = *(*int32)(unsafe.Add(a, uint32(Tj)+uint32(_consts[231])))
	if Th != Ti {
		goto hs
	}
	Tk = m.Env.PyDict_SetItem(m, f, zp, bF)
	a = m.M
	zq = Tk
ht:
	zr = 0
	if zr <= zq {
		goto hu
	}
	eM = 511
	eN = bF
	eO = zr
	goto B
hs:
	Tl = m.Env.PyObject_SetItem(m, f, zp, bF)
	a = m.M
	zq = Tl
	goto ht
hu:
	zs = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < zs {
		goto d1
	}
	zt = zs + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = zt
	if zt != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
d1:
	zu = 522
	bG = m.Env.PyDict_New(m)
	a = m.M
	if bG == 0 {
		jv = zu
		goto Y
	}
	zv = 0
	zw = m.G1
	Tm = *(*int32)(unsafe.Add(a, uint32(zw)+uint32(_consts[232])))
	Tn = *(*int32)(unsafe.Add(a, uint32(zw)+uint32(_consts[92])))
	To = m.Env.PyDict_SetItem(m, bG, Tm, Tn)
	a = m.M
	if To < zv {
		lt = zv
		goto aD
	}
	zx = 0
	zy = m.G1
	Tp = *(*int32)(unsafe.Add(a, uint32(zy)+uint32(_consts[149])))
	Tq = *(*int32)(unsafe.Add(a, uint32(zy)+uint32(_consts[163])))
	Tr = m.Env.PyDict_SetItem(m, bG, Tp, Tq)
	a = m.M
	if Tr < zx {
		lt = zx
		goto aD
	}
	i0 = 0
	f7 = m.G1
	Ts = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[233])))
	Tt = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[87])))
	Tu = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[13])))
	Tv = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[234])))
	bH = Fn5018(m, f7+840096, i0, Ts, i0, Tt, Tu, Tv)
	a = m.M
	if bH == i0 {
		lt = i0
		goto aD
	}
	Tw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bH)+76)) = bG
	f8 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < f8 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = f8 + 1
	if f8 == 1073741823 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = f8
	if f8 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aE:
	Tx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Ty = m.G16
	Tz = m.G1
	zz = *(*int32)(unsafe.Add(a, uint32(Tz)+uint32(_consts[235])))
	if Tx != Ty {
		goto hv
	}
	TA = m.Env.PyDict_SetItem(m, f, zz, bH)
	a = m.M
	zA = TA
hw:
	zB = 0
	if zB <= zA {
		goto hx
	}
	br = bH
	bs = 522
	bt = zB
	goto m
aD:
	jA = zu
	jB = bG
	jC = 0
	jD = f
	jE = lt
	goto W
hv:
	TB = m.Env.PyObject_SetItem(m, f, zz, bH)
	a = m.M
	zA = TB
	goto hw
hx:
	zC = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < zC {
		goto d2
	}
	zD = zC + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = zD
	if zD != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
d2:
	zE = m.G1
	TC = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[16])))
	TD = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[207])))
	TE = m.G8
	aU = Fn5013(m, TE, TD, TC, f)
	a = m.M
	if aU == 0 {
		O = 414
		P = f
		Q = 0
		goto e
	}
	TF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aU)
	a = m.M
	i1 = 413
	TG = m.G1
	TH = *(*int32)(unsafe.Add(a, uint32(TG)+uint32(_consts[36])))
	eI = Fn5011(m, TH)
	a = m.M
	if eI == 0 {
		br = aU
		bs = i1
		bt = 0
		goto m
	}
	TI = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = TI
	i2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i2
	TJ = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(TJ)+uint32(_consts[107])))
	if c2 == i2 {
		gW = aU
		gX = i1
		gY = eI
		gZ = i2
		g0 = f
		goto G
	}
	zF = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < zF {
		goto hy
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = zF + 1
hy:
	f9 = m.Env.PyObject_Vectorcall(m, eI, b+52, int32(-2147483648), c2)
	a = m.M
	zG = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < zG {
		goto d3
	}
	zH = zG + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = zH
	if zH != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
d3:
	zI = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < zI {
		goto d4
	}
	zJ = zI + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = zJ
	if zJ != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
d4:
	if f9 == 0 {
		gW = aU
		gX = i1
		gY = 0
		gZ = i2
		g0 = f
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aU
	zK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zK
	eJ = Fn5014(m, f9, b+52, -2147483647)
	a = m.M
	zL = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < zL {
		goto d5
	}
	zM = zL + -1
	*(*int32)(unsafe.Add(a, uint32(f9))) = zM
	if zM != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
d5:
	if eJ == 0 {
		gR = aU
		gS = i1
		gT = zK
		gU = f
		goto I
	}
	zN = 0
	zO = m.G1
	TK = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[13])))
	TL = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[207])))
	TM = m.Env.PyDict_SetItem(m, TK, TL, eJ)
	a = m.M
	if !(zN <= TM) {
		zP = 0
		eU = aU
		eV = 414
		eW = eJ
		eX = zP
		eY = zN
		eZ = zP
		e0 = f
		goto C
	}
	zQ = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < zQ {
		goto d6
	}
	zR = zQ + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = zR
	if zR != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
d6:
	zS = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < zS {
		goto d7
	}
	zT = zS + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = zT
	if zT != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
d7:
	zU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < zU {
		goto d8
	}
	zV = zU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = zV
	if zV != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d8:
	aV = m.Env.PyDict_New(m)
	a = m.M
	if aV == 0 {
		c = b
		d = 1
		e = 528
		goto a
	}
	zW = 0
	zX = m.G1
	TN = *(*int32)(unsafe.Add(a, uint32(zX)+uint32(_consts[224])))
	TO = *(*int32)(unsafe.Add(a, uint32(zX)+uint32(_consts[191])))
	TP = m.Env.PyDict_SetItem(m, aV, TN, TO)
	a = m.M
	if TP < zW {
		gF = zW
		goto K
	}
	zY = 0
	zZ = m.G1
	TQ = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[174])))
	TR = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[236])))
	TS = m.Env.PyDict_SetItem(m, aV, TQ, TR)
	a = m.M
	if TS < zY {
		gF = zY
		goto K
	}
	z0 = 0
	z1 = m.G1
	TT = *(*int32)(unsafe.Add(a, uint32(z1)+uint32(_consts[237])))
	TU = *(*int32)(unsafe.Add(a, uint32(z1)+uint32(_consts[101])))
	TV = m.Env.PyDict_SetItem(m, aV, TT, TU)
	a = m.M
	if TV < z0 {
		gF = z0
		goto K
	}
	z2 = 0
	z3 = m.G1
	TW = *(*int32)(unsafe.Add(a, uint32(z3)+uint32(_consts[149])))
	TX = *(*int32)(unsafe.Add(a, uint32(z3)+uint32(_consts[238])))
	TY = m.Env.PyDict_SetItem(m, aV, TW, TX)
	a = m.M
	if TY < z2 {
		gF = z2
		goto K
	}
	i3 = 0
	ga = m.G1
	TZ = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[239])))
	T1 = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[87])))
	T2 = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[13])))
	T3 = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[240])))
	b5 = Fn5018(m, ga+840112, i3, TZ, i3, T1, T2, T3)
	a = m.M
	if b5 == i3 {
		gF = i3
		goto K
	}
	T4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b5)+76)) = aV
	gb = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gb {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = gb + 1
	if gb == 1073741823 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = gb
	if gb != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aF:
	z4 = 0
	z5 = m.G1
	T5 = *(*int32)(unsafe.Add(a, uint32(z5)+uint32(_consts[13])))
	T6 = *(*int32)(unsafe.Add(a, uint32(z5)+uint32(_consts[239])))
	T7 = m.Env.PyDict_SetItem(m, T5, T6, b5)
	a = m.M
	if z4 <= T7 {
		goto hz
	}
	V = b5
	W = 528
	X = z4
	Y = 0
	goto f
K:
	jt = 0
	a3 = b
	a4 = g
	a5 = 528
	a6 = jt
	a7 = jt
	a8 = jt
	a9 = jt
	ba = aV
	bb = gF
	goto p
hz:
	z6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < z6 {
		goto d9
	}
	z7 = z6 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = z7
	if z7 != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
d9:
	ab = m.Env.PyDict_New(m)
	a = m.M
	if ab == 0 {
		c = b
		d = 1
		e = 583
		goto a
	}
	z8 = 0
	gc = 583
	z9 = m.G1
	T8 = *(*int32)(unsafe.Add(a, uint32(z9)+uint32(_consts[241])))
	T9 = *(*int32)(unsafe.Add(a, uint32(z9)+uint32(_consts[176])))
	Ua = m.Env.PyDict_SetItem(m, ab, T8, T9)
	a = m.M
	if Ua < z8 {
		aD = ab
		aE = gc
		aF = z8
		goto k
	}
	Aa = 0
	Ab = m.G1
	Ub = *(*int32)(unsafe.Add(a, uint32(Ab)+uint32(_consts[98])))
	Uc = *(*int32)(unsafe.Add(a, uint32(Ab)+uint32(_consts[89])))
	Ud = m.Env.PyDict_SetItem(m, ab, Ub, Uc)
	a = m.M
	if Ud < Aa {
		aD = ab
		aE = gc
		aF = Aa
		goto k
	}
	Ac = 0
	Ad = m.G1
	Ue = *(*int32)(unsafe.Add(a, uint32(Ad)+uint32(_consts[242])))
	Uf = *(*int32)(unsafe.Add(a, uint32(Ad)+uint32(_consts[243])))
	Ug = m.Env.PyDict_SetItem(m, ab, Ue, Uf)
	a = m.M
	if Ug < Ac {
		aD = ab
		aE = gc
		aF = Ac
		goto k
	}
	Ae = 0
	Af = m.G1
	Uh = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[149])))
	Ui = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[101])))
	Uj = m.Env.PyDict_SetItem(m, ab, Uh, Ui)
	a = m.M
	if Uj < Ae {
		aD = ab
		aE = gc
		aF = Ae
		goto k
	}
	i4 = 0
	gd = m.G1
	Uk = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[244])))
	Ul = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[87])))
	Um = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[13])))
	Un = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[245])))
	b6 = Fn5018(m, gd+840128, i4, Uk, i4, Ul, Um, Un)
	a = m.M
	if b6 == i4 {
		am = ab
		an = gc
		ao = i4
		goto h
	}
	Uo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b6)+76)) = ab
	ge = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ge {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ge + 1
	if ge == 1073741823 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ge
	if ge != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aG:
	Ag = 0
	Ah = m.G1
	Up = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[13])))
	Uq = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[244])))
	Ur = m.Env.PyDict_SetItem(m, Up, Uq, b6)
	a = m.M
	if !(Ag <= Ur) {
		O = 583
		P = b6
		Q = Ag
		goto e
	}
	Ai = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < Ai {
		goto ea
	}
	Aj = Ai + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = Aj
	if Aj != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
ea:
	bo = m.Env.PyDict_New(m)
	a = m.M
	if bo == 0 {
		c = b
		d = 1
		e = 623
		goto a
	}
	Ak = 0
	Al = m.G1
	Us = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[246])))
	Ut = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[176])))
	Uu = m.Env.PyDict_SetItem(m, bo, Us, Ut)
	a = m.M
	if Uu < Ak {
		jr = Ak
		goto Z
	}
	Am = 0
	An = m.G1
	Uv = *(*int32)(unsafe.Add(a, uint32(An)+uint32(_consts[98])))
	Uw = *(*int32)(unsafe.Add(a, uint32(An)+uint32(_consts[117])))
	Ux = m.Env.PyDict_SetItem(m, bo, Uv, Uw)
	a = m.M
	if Ux < Am {
		jr = Am
		goto Z
	}
	Ao = 0
	Ap = m.G1
	Uy = *(*int32)(unsafe.Add(a, uint32(Ap)+uint32(_consts[149])))
	Uz = *(*int32)(unsafe.Add(a, uint32(Ap)+uint32(_consts[247])))
	UA = m.Env.PyDict_SetItem(m, bo, Uy, Uz)
	a = m.M
	if UA < Ao {
		jr = Ao
		goto Z
	}
	i5 = 0
	gf = m.G1
	UB = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[248])))
	UC = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[87])))
	UD = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[13])))
	UE = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[249])))
	b7 = Fn5018(m, gf+840144, i5, UB, i5, UC, UD, UE)
	a = m.M
	if b7 == i5 {
		jr = i5
		goto Z
	}
	UF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b7)+76)) = bo
	gg = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gg {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = gg + 1
	if gg == 1073741823 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = gg
	if gg != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aH:
	Aq = 0
	Ar = m.G1
	UG = *(*int32)(unsafe.Add(a, uint32(Ar)+uint32(_consts[13])))
	UH = *(*int32)(unsafe.Add(a, uint32(Ar)+uint32(_consts[248])))
	UI = m.Env.PyDict_SetItem(m, UG, UH, b7)
	a = m.M
	if Aq <= UI {
		goto hA
	}
	V = b7
	W = 623
	X = Aq
	Y = 0
	goto f
Z:
	js = 0
	a3 = b
	a4 = g
	a5 = 623
	a6 = js
	a7 = js
	a8 = js
	a9 = js
	ba = bo
	bb = jr
	goto p
hA:
	As = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < As {
		goto eb
	}
	At = As + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = At
	if At != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
eb:
	az = m.Env.PyDict_New(m)
	a = m.M
	if az == 0 {
		c = b
		d = 1
		e = 662
		goto a
	}
	Au = 0
	i6 = 662
	Av = m.G1
	UJ = *(*int32)(unsafe.Add(a, uint32(Av)+uint32(_consts[246])))
	UK = *(*int32)(unsafe.Add(a, uint32(Av)+uint32(_consts[176])))
	UL = m.Env.PyDict_SetItem(m, az, UJ, UK)
	a = m.M
	if UL < Au {
		aD = az
		aE = i6
		aF = Au
		goto k
	}
	Aw = 0
	Ax = m.G1
	UM = *(*int32)(unsafe.Add(a, uint32(Ax)+uint32(_consts[98])))
	UN = *(*int32)(unsafe.Add(a, uint32(Ax)+uint32(_consts[117])))
	UO = m.Env.PyDict_SetItem(m, az, UM, UN)
	a = m.M
	if UO < Aw {
		aD = az
		aE = i6
		aF = Aw
		goto k
	}
	Ay = 0
	Az = m.G1
	UP = *(*int32)(unsafe.Add(a, uint32(Az)+uint32(_consts[149])))
	UQ = *(*int32)(unsafe.Add(a, uint32(Az)+uint32(_consts[101])))
	UR = m.Env.PyDict_SetItem(m, az, UP, UQ)
	a = m.M
	if UR < Ay {
		bN = az
		bO = i6
		bP = Ay
		goto n
	}
	i7 = 0
	gh = m.G1
	US = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[250])))
	UT = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[87])))
	UU = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[13])))
	UV = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[251])))
	b8 = Fn5018(m, gh+840160, i7, US, i7, UT, UU, UV)
	a = m.M
	if b8 == i7 {
		am = az
		an = i6
		ao = i7
		goto h
	}
	UW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b8)+76)) = az
	gi = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gi {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = gi + 1
	if gi == 1073741823 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = gi
	if gi != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aI:
	AA = 0
	AB = m.G1
	UX = *(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[13])))
	UY = *(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[250])))
	UZ = m.Env.PyDict_SetItem(m, UX, UY, b8)
	a = m.M
	if AA <= UZ {
		goto hB
	}
	O = 662
	P = b8
	Q = AA
	goto e
n:
	gE = 0
	hg = bN
	hh = bO
	hi = gE
	hj = gE
	hk = gE
	hl = gE
	hm = gE
	hn = bP
	goto N
hB:
	AC = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < AC {
		goto ec
	}
	AD = AC + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = AD
	if AD != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
ec:
	bp = m.Env.PyDict_New(m)
	a = m.M
	if bp == 0 {
		c = b
		d = 1
		e = 690
		goto a
	}
	AE = 0
	AF = m.G1
	U0 = *(*int32)(unsafe.Add(a, uint32(AF)+uint32(_consts[246])))
	U1 = *(*int32)(unsafe.Add(a, uint32(AF)+uint32(_consts[176])))
	U2 = m.Env.PyDict_SetItem(m, bp, U0, U1)
	a = m.M
	if U2 < AE {
		jp = AE
		goto aa
	}
	AG = 0
	AH = m.G1
	U3 = *(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[98])))
	U4 = *(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[117])))
	U5 = m.Env.PyDict_SetItem(m, bp, U3, U4)
	a = m.M
	if U5 < AG {
		jp = AG
		goto aa
	}
	AI = 0
	AJ = m.G1
	U6 = *(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[149])))
	U7 = *(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[101])))
	U8 = m.Env.PyDict_SetItem(m, bp, U6, U7)
	a = m.M
	if U8 < AI {
		jp = AI
		goto aa
	}
	i8 = 0
	gj = m.G1
	U9 = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[252])))
	Va = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[87])))
	Vb = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[13])))
	Vc = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[253])))
	b9 = Fn5018(m, gj+840176, i8, U9, i8, Va, Vb, Vc)
	a = m.M
	if b9 == i8 {
		jp = i8
		goto aa
	}
	Vd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b9)+76)) = bp
	gk = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gk {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = gk + 1
	if gk == 1073741823 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = gk
	if gk != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aJ:
	AK = 0
	AL = m.G1
	Ve = *(*int32)(unsafe.Add(a, uint32(AL)+uint32(_consts[13])))
	Vf = *(*int32)(unsafe.Add(a, uint32(AL)+uint32(_consts[252])))
	Vg = m.Env.PyDict_SetItem(m, Ve, Vf, b9)
	a = m.M
	if AK <= Vg {
		goto hC
	}
	aG = b9
	aH = 690
	aI = AK
	goto j
aa:
	jq = 0
	a3 = b
	a4 = g
	a5 = 690
	a6 = jq
	a7 = jq
	a8 = jq
	a9 = jq
	ba = bp
	bb = jp
	goto p
hC:
	AM = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < AM {
		goto ed
	}
	AN = AM + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = AN
	if AN != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
ed:
	aA = m.Env.PyDict_New(m)
	a = m.M
	if aA == 0 {
		c = b
		d = 1
		e = 718
		goto a
	}
	AO = 0
	i9 = 718
	AP = m.G1
	Vh = *(*int32)(unsafe.Add(a, uint32(AP)+uint32(_consts[98])))
	Vi = *(*int32)(unsafe.Add(a, uint32(AP)+uint32(_consts[117])))
	Vj = m.Env.PyDict_SetItem(m, aA, Vh, Vi)
	a = m.M
	if Vj < AO {
		bN = aA
		bO = i9
		bP = AO
		goto n
	}
	AQ = 0
	AR = m.G1
	Vk = *(*int32)(unsafe.Add(a, uint32(AR)+uint32(_consts[254])))
	Vl = *(*int32)(unsafe.Add(a, uint32(AR)+uint32(_consts[255])))
	Vm = m.Env.PyDict_SetItem(m, aA, Vk, Vl)
	a = m.M
	if Vm < AQ {
		bN = aA
		bO = i9
		bP = AQ
		goto n
	}
	AS = 0
	AT = m.G1
	Vn = *(*int32)(unsafe.Add(a, uint32(AT)+uint32(_consts[149])))
	Vo = *(*int32)(unsafe.Add(a, uint32(AT)+uint32(_consts[104])))
	Vp = m.Env.PyDict_SetItem(m, aA, Vn, Vo)
	a = m.M
	if Vp < AS {
		bN = aA
		bO = i9
		bP = AS
		goto n
	}
	ja = 0
	gl = m.G1
	Vq = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[256])))
	Vr = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[87])))
	Vs = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[13])))
	Vt = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[257])))
	ca = Fn5018(m, gl+840192, ja, Vq, ja, Vr, Vs, Vt)
	a = m.M
	if ca == ja {
		am = aA
		an = i9
		ao = ja
		goto h
	}
	Vu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ca)+76)) = aA
	gm = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gm {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = gm + 1
	if gm == 1073741823 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = gm
	if gm != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aK:
	AU = 0
	AV = m.G1
	Vv = *(*int32)(unsafe.Add(a, uint32(AV)+uint32(_consts[13])))
	Vw = *(*int32)(unsafe.Add(a, uint32(AV)+uint32(_consts[256])))
	Vx = m.Env.PyDict_SetItem(m, Vv, Vw, ca)
	a = m.M
	if !(AU <= Vx) {
		O = 718
		P = ca
		Q = AU
		goto e
	}
	AW = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < AW {
		goto ee
	}
	AX = AW + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = AX
	if AX != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
ee:
	li = m.G1
	Vy = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[13])))
	Vz = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[258])))
	VA = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[259])))
	VB = m.Env.PyDict_SetItem(m, Vy, Vz, VA)
	a = m.M
	if !(0 <= VB) {
		c = b
		d = 1
		e = 738
		goto a
	}
	bI = m.Env.PyDict_New(m)
	a = m.M
	if bI == 0 {
		c = b
		d = 1
		e = 743
		goto a
	}
	AY = 0
	AZ = m.G1
	VC = *(*int32)(unsafe.Add(a, uint32(AZ)+uint32(_consts[260])))
	VD = *(*int32)(unsafe.Add(a, uint32(AZ)+uint32(_consts[258])))
	VE = m.Env.PyDict_SetItem(m, bI, VC, VD)
	a = m.M
	if VE < AY {
		ls = AY
		goto aL
	}
	A0 = 0
	A1 = m.G1
	VF = *(*int32)(unsafe.Add(a, uint32(A1)+uint32(_consts[149])))
	VG = *(*int32)(unsafe.Add(a, uint32(A1)+uint32(_consts[101])))
	VH = m.Env.PyDict_SetItem(m, bI, VF, VG)
	a = m.M
	if VH < A0 {
		ls = A0
		goto aL
	}
	jb = 0
	gn = m.G1
	VI = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[261])))
	VJ = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[87])))
	VK = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[13])))
	VL = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[262])))
	cb = Fn5018(m, gn+840208, jb, VI, jb, VJ, VK, VL)
	a = m.M
	if cb == jb {
		ls = jb
		goto aL
	}
	VM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cb)+76)) = bI
	gp = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gp {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = gp + 1
	if gp == 1073741823 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = gp
	if gp != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aM:
	A2 = 0
	A3 = m.G1
	VN = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[13])))
	VO = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[261])))
	VP = m.Env.PyDict_SetItem(m, VN, VO, cb)
	a = m.M
	if A2 <= VP {
		goto hD
	}
	aG = cb
	aH = 743
	aI = A2
	goto j
aL:
	jo = 0
	a3 = b
	a4 = g
	a5 = 743
	a6 = jo
	a7 = jo
	a8 = jo
	a9 = jo
	ba = bI
	bb = ls
	goto p
hD:
	A4 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < A4 {
		goto ef
	}
	A5 = A4 + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = A5
	if A5 != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
ef:
	aW = m.Env.PyDict_New(m)
	a = m.M
	if aW == 0 {
		c = b
		d = 1
		e = 762
		goto a
	}
	A6 = 0
	lj = 762
	A7 = m.G1
	VQ = *(*int32)(unsafe.Add(a, uint32(A7)+uint32(_consts[260])))
	VR = *(*int32)(unsafe.Add(a, uint32(A7)+uint32(_consts[258])))
	VS = m.Env.PyDict_SetItem(m, aW, VQ, VR)
	a = m.M
	if VS < A6 {
		bN = aW
		bO = lj
		bP = A6
		goto n
	}
	A8 = 0
	A9 = m.G1
	VT = *(*int32)(unsafe.Add(a, uint32(A9)+uint32(_consts[149])))
	VU = *(*int32)(unsafe.Add(a, uint32(A9)+uint32(_consts[51])))
	VV = m.Env.PyDict_SetItem(m, aW, VT, VU)
	a = m.M
	if VV < A8 {
		bN = aW
		bO = lj
		bP = A8
		goto n
	}
	jc = 0
	gq = m.G1
	VW = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[263])))
	VX = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[87])))
	VY = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[13])))
	VZ = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[264])))
	cc = Fn5018(m, gq+840224, jc, VW, jc, VX, VY, VZ)
	a = m.M
	if cc == jc {
		am = aW
		an = lj
		ao = jc
		goto h
	}
	V0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cc)+76)) = aW
	gr = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gr {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = gr + 1
	if gr == 1073741823 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = gr
	if gr != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aN:
	Ba = 0
	Bb = m.G1
	V1 = *(*int32)(unsafe.Add(a, uint32(Bb)+uint32(_consts[13])))
	V2 = *(*int32)(unsafe.Add(a, uint32(Bb)+uint32(_consts[263])))
	V3 = m.Env.PyDict_SetItem(m, V1, V2, cc)
	a = m.M
	if !(Ba <= V3) {
		O = 762
		P = cc
		Q = Ba
		goto e
	}
	Bc = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < Bc {
		goto eg
	}
	Bd = Bc + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = Bd
	if Bd != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
eg:
	bJ = m.Env.PyDict_New(m)
	a = m.M
	if bJ == 0 {
		c = b
		d = 1
		e = 778
		goto a
	}
	Be = 0
	Bf = m.G1
	V4 = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[260])))
	V5 = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[258])))
	V6 = m.Env.PyDict_SetItem(m, bJ, V4, V5)
	a = m.M
	if V6 < Be {
		lr = Be
		goto aO
	}
	Bg = 0
	Bh = m.G1
	V7 = *(*int32)(unsafe.Add(a, uint32(Bh)+uint32(_consts[149])))
	V8 = *(*int32)(unsafe.Add(a, uint32(Bh)+uint32(_consts[101])))
	V9 = m.Env.PyDict_SetItem(m, bJ, V7, V8)
	a = m.M
	if V9 < Bg {
		lr = Bg
		goto aO
	}
	jd = 0
	gs = m.G1
	Wa = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[265])))
	Wb = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[87])))
	Wc = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[13])))
	Wd = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[266])))
	cd = Fn5018(m, gs+840240, jd, Wa, jd, Wb, Wc, Wd)
	a = m.M
	if cd == jd {
		lr = jd
		goto aO
	}
	We = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cd)+76)) = bJ
	gt = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gt {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gt + 1
	if gt == 1073741823 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gt
	if gt != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
aP:
	Bi = 0
	Bj = m.G1
	Wf = *(*int32)(unsafe.Add(a, uint32(Bj)+uint32(_consts[13])))
	Wg = *(*int32)(unsafe.Add(a, uint32(Bj)+uint32(_consts[265])))
	Wh = m.Env.PyDict_SetItem(m, Wf, Wg, cd)
	a = m.M
	if Bi <= Wh {
		goto hE
	}
	aG = cd
	aH = 778
	aI = Bi
	goto j
aO:
	jn = 0
	a3 = b
	a4 = g
	a5 = 778
	a6 = jn
	a7 = jn
	a8 = jn
	a9 = jn
	ba = bJ
	bb = lr
	goto p
hE:
	Bk = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < Bk {
		goto eh
	}
	Bl = Bk + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = Bl
	if Bl != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
eh:
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		c = b
		d = 1
		e = 786
		goto a
	}
	Bm = 0
	gu = 786
	Wi = m.G1
	Wj = *(*int32)(unsafe.Add(a, uint32(Wi)+uint32(_consts[267])))
	Wk = m.G18
	Wl = m.Env.PyDict_SetItem(m, af, Wj, Wk)
	a = m.M
	if Wl < Bm {
		bN = af
		bO = gu
		bP = Bm
		goto n
	}
	lk = 0
	Wm = m.G1
	Wn = *(*int32)(unsafe.Add(a, uint32(Wm)+uint32(_consts[268])))
	Wo = m.G18
	Wp = m.Env.PyDict_SetItem(m, af, Wn, Wo)
	a = m.M
	if Wp < lk {
		bN = af
		bO = gu
		bP = lk
		goto n
	}
	aB = m.Env.PyDict_New(m)
	a = m.M
	if aB == 0 {
		bN = af
		bO = gu
		bP = lk
		goto n
	}
	Bn = 0
	Bo = m.G1
	Wq = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[145])))
	Wr = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[51])))
	Ws = m.Env.PyDict_SetItem(m, aB, Wq, Wr)
	a = m.M
	if !(Bn <= Ws) {
		je = 0
		hg = af
		hh = gu
		hi = je
		hj = je
		hk = je
		hl = je
		hm = aB
		hn = Bn
		goto N
	}
	Bp = 0
	Bq = m.G1
	Wt = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[267])))
	Wu = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[101])))
	Wv = m.Env.PyDict_SetItem(m, aB, Wt, Wu)
	a = m.M
	if Wv < Bp {
		jl = Bp
		goto ab
	}
	Br = 0
	Bs = m.G1
	Ww = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[268])))
	Wx = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[101])))
	Wy = m.Env.PyDict_SetItem(m, aB, Ww, Wx)
	a = m.M
	if Wy < Br {
		jl = Br
		goto ab
	}
	Bt = 0
	Bu = m.G1
	Wz = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[149])))
	WA = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[51])))
	WB = m.Env.PyDict_SetItem(m, aB, Wz, WA)
	a = m.M
	if WB < Bt {
		jl = Bt
		goto ab
	}
	jf = 0
	gv = m.G1
	WC = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[269])))
	WD = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[87])))
	WE = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[13])))
	WF = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[270])))
	bK = Fn5018(m, gv+840256, jf, WC, jf, WD, WE, WF)
	a = m.M
	if bK == jf {
		jl = jf
		goto ab
	}
	WG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bK)+68)) = af
	Bv = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < Bv {
		goto hF
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = Bv + 1
hF:
	*(*int32)(unsafe.Add(a, uint32(bK)+76)) = aB
	Bw = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < Bw {
		goto hG
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = Bw + 1
hG:
	Bx = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < Bx {
		goto ei
	}
	By = Bx + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = By
	if By != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ei:
	Bz = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < Bz {
		goto ej
	}
	BA = Bz + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = BA
	if BA != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ej:
	ll = 0
	BB = m.G1
	WH = *(*int32)(unsafe.Add(a, uint32(BB)+uint32(_consts[13])))
	WI = *(*int32)(unsafe.Add(a, uint32(BB)+uint32(_consts[269])))
	WJ = m.Env.PyDict_SetItem(m, WH, WI, bK)
	a = m.M
	if ll <= WJ {
		goto hH
	}
	hO = b
	hP = g
	hQ = 786
	hR = bK
	hS = 0
	hT = ll
	goto a4
ab:
	jm = 0
	lJ = af
	lK = gu
	lL = jm
	lM = jm
	lN = jm
	lO = jm
	lP = jl
	lQ = aB
	goto al
hH:
	BC = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < BC {
		goto ek
	}
	BD = BC + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = BD
	if BD != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ek:
	WK = m.G1
	WL = *(*int32)(unsafe.Add(a, uint32(WK)+uint32(_consts[40])))
	U = Fn5011(m, WL)
	a = m.M
	if U == 0 {
		c = b
		d = 1
		e = 827
		goto a
	}
	WM = m.G1
	WN = *(*int32)(unsafe.Add(a, uint32(WM)+uint32(_consts[42])))
	aa = Fn5011(m, WN)
	a = m.M
	if aa == 0 {
		hO = b
		hP = g
		hQ = 828
		hR = U
		hS = 0
		hT = ll
		goto a4
	}
	WO = m.G1
	WP = *(*int32)(unsafe.Add(a, uint32(WO)+uint32(_consts[29])))
	ce = Fn5011(m, WP)
	a = m.M
	if ce == 0 {
		BE = 0
		jA = 829
		jB = U
		jC = BE
		jD = aa
		jE = BE
		goto W
	}
	WQ = m.G1
	BF = *(*int32)(unsafe.Add(a, uint32(WQ)+uint32(_consts[271])))
	WR = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	BG = *(*int32)(unsafe.Add(a, uint32(WR)+72))
	if BG == 0 {
		goto hI
	}
	WS = m.T0[BG].(func(*base.Module, int32, int32) int32)(m, ce, BF)
	a = m.M
	ac = WS
hJ:
	if ac != 0 {
		goto hK
	}
	lm = 0
	eU = ce
	eV = 829
	eW = U
	eX = lm
	eY = lm
	eZ = lm
	e0 = aa
	goto C
hI:
	WT = m.Env.PyObject_GetAttr(m, ce, BF)
	a = m.M
	ac = WT
	goto hJ
hK:
	BH = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < BH {
		goto el
	}
	BI = BH + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = BI
	if BI != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
el:
	WU = m.G1
	WV = *(*int32)(unsafe.Add(a, uint32(WU)+uint32(_consts[29])))
	cf = Fn5011(m, WV)
	a = m.M
	if cf == 0 {
		gw = 0
		ho = b
		hp = g
		hq = 830
		hr = U
		hs = gw
		ht = gw
		hu = gw
		hv = ac
		hw = aa
		hx = gw
		hy = gw
		goto a3
	}
	WW = m.G1
	BJ = *(*int32)(unsafe.Add(a, uint32(WW)+uint32(_consts[272])))
	WX = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	BK = *(*int32)(unsafe.Add(a, uint32(WX)+72))
	if BK == 0 {
		goto hL
	}
	WY = m.T0[BK].(func(*base.Module, int32, int32) int32)(m, cf, BJ)
	a = m.M
	aC = WY
hM:
	if aC != 0 {
		goto hN
	}
	BL = 0
	gH = cf
	gI = 830
	gJ = U
	gK = BL
	gL = BL
	gM = ac
	gN = aa
	goto J
hL:
	WZ = m.Env.PyObject_GetAttr(m, cf, BJ)
	a = m.M
	aC = WZ
	goto hM
hN:
	BM = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < BM {
		goto em
	}
	BN = BM + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = BN
	if BN != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
em:
	W0 = m.G1
	W1 = *(*int32)(unsafe.Add(a, uint32(W0)+uint32(_consts[29])))
	cg = Fn5011(m, W1)
	a = m.M
	if cg == 0 {
		jg = 0
		ho = b
		hp = g
		hq = 831
		hr = U
		hs = jg
		ht = jg
		hu = jg
		hv = ac
		hw = aa
		hx = jg
		hy = aC
		goto a3
	}
	W2 = m.G1
	BO = *(*int32)(unsafe.Add(a, uint32(W2)+uint32(_consts[273])))
	W3 = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	BP = *(*int32)(unsafe.Add(a, uint32(W3)+72))
	if BP == 0 {
		goto hO
	}
	W4 = m.T0[BP].(func(*base.Module, int32, int32) int32)(m, cg, BO)
	a = m.M
	aX = W4
hP:
	if aX != 0 {
		goto hQ
	}
	jh = 0
	l = cg
	n = b
	o = g
	p = 831
	q = U
	r = jh
	s = jh
	t = jh
	u = jh
	v = ac
	w = aa
	x = aC
	goto b
hO:
	W5 = m.Env.PyObject_GetAttr(m, cg, BO)
	a = m.M
	aX = W5
	goto hP
hQ:
	BQ = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < BQ {
		goto en
	}
	BR = BQ + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = BR
	if BR != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
en:
	W6 = m.G1
	W7 = *(*int32)(unsafe.Add(a, uint32(W6)+uint32(_consts[29])))
	ch = Fn5011(m, W7)
	a = m.M
	if ch == 0 {
		ji = 0
		dn = b
		do = g
		dp = 832
		dq = U
		dr = aX
		ds = ji
		dt = ji
		du = ji
		dv = ac
		dw = aa
		dx = ji
		dy = aC
		goto P
	}
	W8 = m.G1
	BS = *(*int32)(unsafe.Add(a, uint32(W8)+uint32(_consts[274])))
	W9 = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	BT = *(*int32)(unsafe.Add(a, uint32(W9)+72))
	if BT == 0 {
		goto hR
	}
	Xa = m.T0[BT].(func(*base.Module, int32, int32) int32)(m, ch, BS)
	a = m.M
	bq = Xa
hS:
	if bq != 0 {
		goto hT
	}
	BU = 0
	CU = ch
	CV = 832
	CW = BU
	CX = BU
hU:
	l = CU
	n = b
	o = g
	p = CV
	q = U
	r = aX
	s = 0
	t = CW
	u = CX
	v = ac
	w = aa
	x = aC
	goto b
hR:
	Xb = m.Env.PyObject_GetAttr(m, ch, BS)
	a = m.M
	bq = Xb
	goto hS
hT:
	BV = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < BV {
		goto eo
	}
	BW = BV + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = BW
	if BW != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
eo:
	Xc = m.G1
	Xd = *(*int32)(unsafe.Add(a, uint32(Xc)+uint32(_consts[29])))
	ci = Fn5011(m, Xd)
	a = m.M
	if ci != 0 {
		goto hV
	}
	B1 = 833
	B2 = 0
hW:
	B3 = 0
	dn = b
	do = g
	dp = B1
	dq = U
	dr = aX
	ds = B2
	dt = B3
	du = bq
	dv = ac
	dw = aa
	dx = B3
	dy = aC
	goto P
hX:
	Xk = m.G1
	B4 = *(*int32)(unsafe.Add(a, uint32(Xk)+uint32(_consts[275])))
	Xl = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	B5 = *(*int32)(unsafe.Add(a, uint32(Xl)+72))
	if B5 == 0 {
		goto hY
	}
	Xm = m.T0[B5].(func(*base.Module, int32, int32) int32)(m, cj, B4)
	a = m.M
	c3 = Xm
hZ:
	if c3 != 0 {
		goto h0
	}
	l = cj
	n = b
	o = g
	p = 834
	q = U
	r = aX
	s = bL
	t = 0
	u = bq
	v = ac
	w = aa
	x = aC
	goto b
hV:
	Xe = m.G1
	BX = *(*int32)(unsafe.Add(a, uint32(Xe)+uint32(_consts[276])))
	Xf = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	BY = *(*int32)(unsafe.Add(a, uint32(Xf)+72))
	if BY == 0 {
		goto h1
	}
	Xg = m.T0[BY].(func(*base.Module, int32, int32) int32)(m, ci, BX)
	a = m.M
	bL = Xg
h2:
	if bL != 0 {
		goto h3
	}
	CU = ci
	CV = 833
	CW = 0
	CX = bq
	goto hU
h1:
	Xh = m.Env.PyObject_GetAttr(m, ci, BX)
	a = m.M
	bL = Xh
	goto h2
h3:
	BZ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < BZ {
		goto ep
	}
	B0 = BZ + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = B0
	if B0 != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
ep:
	Xi = m.G1
	Xj = *(*int32)(unsafe.Add(a, uint32(Xi)+uint32(_consts[29])))
	cj = Fn5011(m, Xj)
	a = m.M
	if cj != 0 {
		goto hX
	}
	B1 = 834
	B2 = bL
	goto hW
hY:
	Xn = m.Env.PyObject_GetAttr(m, cj, B4)
	a = m.M
	c3 = Xn
	goto hZ
h0:
	B6 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < B6 {
		goto eq
	}
	B7 = B6 + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = B7
	if B7 != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
eq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	eK = m.Env.PyTuple_FromArray(m, b+48, int32(8))
	a = m.M
	if eK == 0 {
		dn = b
		do = g
		dp = 827
		dq = U
		dr = aX
		ds = bL
		dt = 0
		du = bq
		dv = ac
		dw = aa
		dx = c3
		dy = aC
		goto P
	}
	B8 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < B8 {
		goto er
	}
	B9 = B8 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = B9
	if B9 != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
er:
	Ca = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < Ca {
		goto es
	}
	Cb = Ca + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = Cb
	if Cb != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
es:
	Cc = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < Cc {
		goto et
	}
	Cd = Cc + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = Cd
	if Cd != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
et:
	Ce = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < Ce {
		goto eu
	}
	Cf = Ce + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = Cf
	if Cf != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
eu:
	Cg = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < Cg {
		goto ev
	}
	Ch = Cg + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = Ch
	if Ch != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ev:
	Ci = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < Ci {
		goto ew
	}
	Cj = Ci + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = Cj
	if Cj != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
ew:
	Ck = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < Ck {
		goto ex
	}
	Cl = Ck + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = Cl
	if Cl != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ex:
	Cm = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < Cm {
		goto ey
	}
	Cn = Cm + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = Cn
	if Cn != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
ey:
	Co = 0
	Cp = m.G1
	Xo = *(*int32)(unsafe.Add(a, uint32(Cp)+uint32(_consts[13])))
	Xp = *(*int32)(unsafe.Add(a, uint32(Cp)+uint32(_consts[277])))
	Xq = m.Env.PyDict_SetItem(m, Xo, Xp, eK)
	a = m.M
	if !(Co <= Xq) {
		aG = eK
		aH = 826
		aI = Co
		goto j
	}
	Cq = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < Cq {
		goto ez
	}
	Cr = Cq + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = Cr
	if Cr != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
ez:
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		c = b
		d = 1
		e = 838
		goto a
	}
	Cs = 0
	gx = 838
	Ct = m.G1
	Xr = *(*int32)(unsafe.Add(a, uint32(Ct)+uint32(_consts[278])))
	Xs = *(*int32)(unsafe.Add(a, uint32(Ct)+uint32(_consts[51])))
	Xt = m.Env.PyDict_SetItem(m, ad, Xr, Xs)
	a = m.M
	if Xt < Cs {
		c4 = ad
		c5 = gx
		c6 = Cs
		goto x
	}
	Cu = 0
	Cv = m.G1
	Xu = *(*int32)(unsafe.Add(a, uint32(Cv)+uint32(_consts[279])))
	Xv = *(*int32)(unsafe.Add(a, uint32(Cv)+uint32(_consts[280])))
	Xw = m.Env.PyDict_SetItem(m, ad, Xu, Xv)
	a = m.M
	if Xw < Cu {
		c4 = ad
		c5 = gx
		c6 = Cu
		goto x
	}
	Cw = 0
	Cx = m.G1
	Xx = *(*int32)(unsafe.Add(a, uint32(Cx)+uint32(_consts[281])))
	Xy = *(*int32)(unsafe.Add(a, uint32(Cx)+uint32(_consts[282])))
	Xz = m.Env.PyDict_SetItem(m, ad, Xx, Xy)
	a = m.M
	if Xz < Cw {
		c4 = ad
		c5 = gx
		c6 = Cw
		goto x
	}
	Cy = 0
	Cz = m.G1
	XA = *(*int32)(unsafe.Add(a, uint32(Cz)+uint32(_consts[149])))
	XB = *(*int32)(unsafe.Add(a, uint32(Cz)+uint32(_consts[283])))
	XC = m.Env.PyDict_SetItem(m, ad, XA, XB)
	a = m.M
	if XC < Cy {
		c4 = ad
		c5 = gx
		c6 = Cy
		goto x
	}
	jj = 0
	gy = m.G1
	XD = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[284])))
	XE = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[87])))
	XF = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[13])))
	XG = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[285])))
	bM = Fn5018(m, gy+840272, jj, XD, jj, XE, XF, XG)
	a = m.M
	if bM == jj {
		am = ad
		an = gx
		ao = jj
		goto h
	}
	XH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bM)
	a = m.M
	XI = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(XI)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(bM)+64)) = ln
	CA = *(*int32)(unsafe.Add(a, uint32(ln)))
	if 1073741823 < CA {
		goto h4
	}
	*(*int32)(unsafe.Add(a, uint32(ln))) = CA + 1
h4:
	*(*int32)(unsafe.Add(a, uint32(bM)+76)) = ad
	gz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gz {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = gz + 1
	if gz == 1073741823 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = gz
	if gz != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aQ:
	CB = m.G1
	XJ = *(*int32)(unsafe.Add(a, uint32(CB)+uint32(_consts[13])))
	XK = *(*int32)(unsafe.Add(a, uint32(CB)+uint32(_consts[284])))
	XL = m.Env.PyDict_SetItem(m, XJ, XK, bM)
	a = m.M
	if !(0 <= XL) {
		bQ = b
		bR = g
		bS = 838
		bT = bM
		goto y
	}
	CC = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < CC {
		goto eA
	}
	CD = CC + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = CD
	if CD != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
eA:
	aY = m.Env.PyDict_New(m)
	a = m.M
	if aY == 0 {
		c = b
		d = 1
		e = 872
		goto a
	}
	lo = 872
	CE = m.G1
	XM = *(*int32)(unsafe.Add(a, uint32(CE)+uint32(_consts[287])))
	XN = *(*int32)(unsafe.Add(a, uint32(CE)+uint32(_consts[44])))
	XO = m.Env.PyDict_SetItem(m, aY, XM, XN)
	a = m.M
	if XO < 0 {
		bQ = b
		bR = g
		bS = lo
		bT = aY
		goto y
	}
	CF = m.G1
	XP = *(*int32)(unsafe.Add(a, uint32(CF)+uint32(_consts[149])))
	XQ = *(*int32)(unsafe.Add(a, uint32(CF)+uint32(_consts[255])))
	XR = m.Env.PyDict_SetItem(m, aY, XP, XQ)
	a = m.M
	if XR < 0 {
		bQ = b
		bR = g
		bS = lo
		bT = aY
		goto y
	}
	gA = m.G1
	lp = 0
	XS = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[288])))
	XT = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[87])))
	XU = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[13])))
	XV = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[289])))
	ck = Fn5018(m, gA+840288, lp, XS, lp, XT, XU, XV)
	a = m.M
	if ck == lp {
		bQ = b
		bR = g
		bS = lo
		bT = aY
		goto y
	}
	XW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ck)+76)) = aY
	gB = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gB {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = gB + 1
	if gB == 1073741823 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = gB
	if gB != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aR:
	CG = 0
	CH = m.G1
	XX = *(*int32)(unsafe.Add(a, uint32(CH)+uint32(_consts[13])))
	XY = *(*int32)(unsafe.Add(a, uint32(CH)+uint32(_consts[288])))
	XZ = m.Env.PyDict_SetItem(m, XX, XY, ck)
	a = m.M
	if !(CG <= XZ) {
		aG = ck
		aH = 872
		aI = CG
		goto j
	}
	CI = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < CI {
		goto eB
	}
	CJ = CI + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = CJ
	if CJ != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
eB:
	aZ = m.Env.PyDict_New(m)
	a = m.M
	if aZ == 0 {
		c = b
		d = 1
		e = 894
		goto a
	}
	CK = 0
	lq = 894
	CL = m.G1
	X0 = *(*int32)(unsafe.Add(a, uint32(CL)+uint32(_consts[290])))
	X1 = *(*int32)(unsafe.Add(a, uint32(CL)+uint32(_consts[51])))
	X2 = m.Env.PyDict_SetItem(m, aZ, X0, X1)
	a = m.M
	if X2 < CK {
		c4 = aZ
		c5 = lq
		c6 = CK
		goto x
	}
	CM = 0
	CN = m.G1
	X3 = *(*int32)(unsafe.Add(a, uint32(CN)+uint32(_consts[149])))
	X4 = *(*int32)(unsafe.Add(a, uint32(CN)+uint32(_consts[51])))
	X5 = m.Env.PyDict_SetItem(m, aZ, X3, X4)
	a = m.M
	if X5 < CM {
		c4 = aZ
		c5 = lq
		c6 = CM
		goto x
	}
	jk = 0
	gC = m.G1
	X6 = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[291])))
	X7 = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[87])))
	X8 = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[13])))
	X9 = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[292])))
	cl = Fn5018(m, gC+840304, jk, X6, jk, X7, X8, X9)
	a = m.M
	if cl == jk {
		am = aZ
		an = lq
		ao = jk
		goto h
	}
	Ya = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl)+76)) = aZ
	gD = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gD {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gD + 1
	if gD == 1073741823 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gD
	if gD != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aS:
	CO = m.G1
	Yb = *(*int32)(unsafe.Add(a, uint32(CO)+uint32(_consts[13])))
	Yc = *(*int32)(unsafe.Add(a, uint32(CO)+uint32(_consts[291])))
	Yd = m.Env.PyDict_SetItem(m, Yb, Yc, cl)
	a = m.M
	if !(0 <= Yd) {
		bQ = b
		bR = g
		bS = 894
		bT = cl
		goto y
	}
	CP = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < CP {
		goto eC
	}
	CQ = CP + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = CQ
	if CQ != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
eC:
	eL = m.Env.PyDict_New(m)
	a = m.M
	if eL == 0 {
		goto g
	}
	CR = m.G1
	Ye = *(*int32)(unsafe.Add(a, uint32(CR)+uint32(_consts[13])))
	Yf = *(*int32)(unsafe.Add(a, uint32(CR)+uint32(_consts[293])))
	Yg = m.Env.PyDict_SetItem(m, Ye, Yf, eL)
	a = m.M
	if !(0 <= Yg) {
		bQ = b
		bR = g
		bS = 1
		bT = eL
		goto y
	}
	CS = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < CS {
		bU = b
		goto o
	}
	CT = CS + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = CT
	if CT != 0 {
		bU = b
		goto o
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
	bU = b
	goto o
eH:
	Yo = m.Env.PyErr_Occurred(m)
	a = m.M
	if Yo != 0 {
		bU = c
		goto o
	}
	Yp = m.G1
	Yq = m.G3
	Yr = *(*int32)(unsafe.Add(a, uint32(Yq)))
	m.Env.PyErr_SetString(m, Yr, Yp+16917)
	a = m.M
	bU = c
	goto o
eJ:
	EJ = 0
	goto eK
}
func Fn5151(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var gG, vK, b, jF, eo, jG, vL, jH, jI, dk, vM, vN, jJ, jK, jL, jM int32
	var jN, jO, f, jP, jQ, vO, vP, gH, gI, jR, jS, jT, jU, dl, bR, jV int32
	var jW, jX, c, jY, jZ, j0, j1, j2, vQ, j3, vR, vS, aB, bl, j4, j5 int32
	var vT, vU, vV, j6, dm, vW, vX, vY, vZ, d, dn, j7, v0, gJ, v1, do int32
	var j8, j9, v2, v3, v4, ka, at, v5, v6, gK, gL, kb, kc, kd, ke, dp int32
	var kf, bS, kg, v7, bm, kh, ki, kj, kk, kl, km, kn, v8, v9, wa, wb int32
	var wc, wd, we, dq, ae, ko, kp, kq, wf, wg, L, kr, ks, kt, wh, wi int32
	var ku, kv, kw, kx, ky, ep, bn, wj, kz, gM, wk, gN, eq, er, es, kA int32
	var et, l, dr, kB, gO, h, au, g, j, wl, wm, kC, wn, gP, kD, gQ int32
	var kE, kF, gR, gS, kG, kH, wo, wp, wq, kI, kJ, wr, ws, aC, eu, wt int32
	var wu, gT, gU, kK, kL, kM, kN, bT, kO, ev, kP, wv, ww, wx, bo, kQ int32
	var q, kR, kS, kT, kU, kV, kW, kX, gV, kY, wy, wz, kZ, k0, ew, k1 int32
	var wA, k2, gW, k3, k4, ds, wB, wC, wD, wE, gX, k5, k6, k7, wF, wG int32
	var wH, ex, k8, gY, k9, la, lb, gZ, dt, du, lc, ld, N, le, lf, wI int32
	var g0, bp, dv, lg, wJ, wK, ey, lh, li, lj, lk, ll, e, i, wL, lm int32
	var wM, ln, wN, wO, O, lo, wP, lp, wQ, lq, wR, wS, bU, wT, wU, ez int32
	var lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, wV, lB, wW, lC, wX, wY int32
	var P, lD, wZ, lE, w0, lF, w1, w2, bV, w3, w4, eA, lG, lH, lI, lJ int32
	var lK, lL, g1, lM, lN, w5, lO, w6, lP, w7, w8, Q, lQ, w9, lR, xa int32
	var lS, xb, xc, bW, xd, xe, eB, lT, lU, lV, lW, lX, lY, g2, lZ, l3 int32
	var xf, l4, xg, l5, xh, xi, R, l6, xj, l7, xk, l8, xl, xm, bX, xn int32
	var xo, eC, l9, ma, mb, mc, md, me, g3, mf, mg, xp, mh, xq, mi, xr int32
	var xs, S, mj, xt, mk, xu, ml, xv, xw, bY, xx, xy, eD, mm, mn, mo int32
	var mp, mq, mr, g4, ms, mt, xz, mu, xA, mv, xB, xC, T, mw, xD, mx int32
	var xE, my, xF, xG, bZ, xH, xI, eE, mz, mA, mB, mC, mD, mE, g5, mF int32
	var mG, xJ, mH, xK, mI, xL, xM, U, mJ, xN, mK, xO, mL, xP, xQ, b0 int32
	var xR, xS, eF, mM, mN, mO, mP, mQ, mR, mS, mT, xT, xU, xV, xW, mU int32
	var mV, mW, mX, xX, xY, xZ, x0, mY, mZ, m0, m1, m2, x1, x2, m3, m4 int32
	var m5, eG, m6, x3, m7, g6, eH, D, m8, av, af, ag, x4, x5, m9, x6 int32
	var g7, na, g8, nb, g9, nc, ha, nd, ne, x7, x8, x9, nf, ng, eI, t int32
	var nh, ya, yb, ni, nj, eJ, nk, yc, nl, hb, nm, nn, dw, yd, ye, yf int32
	var yg, hc, no, np, nq, yh, yi, yj, eK, nr, hd, ns, nt, he, nu, dx int32
	var dy, nv, nw, V, nx, ny, yk, hf, bq, dz, yl, ym, nz, nA, nB, nC int32
	var nD, aw, ax, br, nE, yn, nF, nG, bs, bt, nH, nI, yo, yp, eL, nJ int32
	var nK, nL, nM, nN, nO, nP, yq, nQ, nR, yr, ys, yt, hg, hh, nS, nT int32
	var nU, nV, nW, nX, hi, nY, nZ, n0, hj, hk, n1, hl, eM, eN, n2, n3 int32
	var n4, yu, n5, n6, yv, yw, yx, hm, n7, n8, n9, oa, ob, oc, eO, n int32
	var od, oe, yy, of, yz, og, yA, yB, ah, eP, oh, oi, yC, yD, hn, oj int32
	var ho, ok, ol, om, on, oo, yE, op, yF, hp, yG, dA, oq, or, yH, yI int32
	var yJ, yK, yL, os, an, dB, yM, yN, yO, yP, hq, yQ, b1, eQ, hr, hs int32
	var ht, hu, hv, hw, hx, hy, hz, hA, hB, yR, yS, hC, hD, ot, ou, ov int32
	var ow, b2, bu, ox, oy, yT, yU, bv, oz, o, oA, oB, oC, oD, oE, oF int32
	var oG, oH, hE, oI, oJ, oK, yV, oL, oM, yW, yX, oN, oO, eR, oP, yY int32
	var oQ, hF, oR, oS, dC, yZ, y0, y1, y2, y3, hG, oT, y4, oU, oV, y5 int32
	var y6, y7, y8, eS, oW, hH, oX, oY, oZ, hI, dD, dE, o0, o1, y9, W int32
	var o2, o3, za, hJ, bw, dF, o4, zb, zc, zd, dG, o5, o6, o7, o8, o9 int32
	var dH, dI, ze, pa, zf, pb, zg, pc, pd, k, X, zh, pe, zi, pf, zj int32
	var zk, r, pg, ph, eT, aD, b3, pi, zl, pj, zm, pk, zn, zo, E, zp int32
	var pl, zq, zr, zs, hK, zt, zu, pm, pn, zv, po, aE, pp, zw, pq, pr int32
	var ps, pt, zx, zy, hL, hM, pu, pv, zz, aF, b4, bx, hN, pw, px, eU int32
	var zA, hO, by, bz, zB, zC, hP, py, pz, ay, pA, pB, pC, pD, dJ, zD int32
	var zE, zF, b5, pE, pF, pG, pH, zG, pI, pJ, pK, pL, pM, zH, zI, eV int32
	var pN, pO, pP, pQ, pR, pS, pT, pU, pV, zJ, pW, zK, pX, zL, zM, Y int32
	var pY, pZ, p0, bA, p1, zN, p2, zO, p3, zP, zQ, aG, zR, p4, zS, zT int32
	var zU, zV, zW, bB, p5, p6, eW, zX, zY, bC, bD, hQ, zZ, z0, hR, p7 int32
	var p8, az, p9, qa, qb, qc, dK, z1, z2, z3, b6, qd, qe, qf, qg, z4 int32
	var qh, qi, qj, qk, ql, z5, z6, eX, qm, qn, qo, qp, qq, qr, hS, qs int32
	var qt, z7, qu, z8, qv, z9, Aa, Z, qw, qx, qy, aH, qz, Ab, qA, Ac int32
	var qB, Ad, Ae, aI, Af, qC, Ag, Ah, Ai, Aj, Ak, aJ, qD, qE, aK, qF int32
	var Al, qG, Am, bE, hT, ai, qH, eY, dL, An, Ao, Ap, qI, b7, qJ, qK int32
	var Aq, qL, qM, hU, hV, hW, eZ, e0, dM, e1, dN, e2, dO, Ar, As, ao int32
	var G, qN, dP, At, Au, Av, qO, aL, qP, qQ, Aw, qR, qS, hX, hY, hZ int32
	var h0, h1, qT, qU, qV, qW, qX, Ax, Ay, e3, qY, qZ, q0, q1, q2, q3 int32
	var h2, q4, q5, Az, q6, AA, q7, AB, AC, aa, q8, q9, ra, aM, rb, AD int32
	var rc, AE, rd, AF, AG, aN, AH, re, AI, AJ, AK, AL, AM, aO, rf, rg int32
	var aP, rh, AN, ri, AO, bF, h3, aj, rj, e4, dQ, AP, AQ, AR, rk, b8 int32
	var rl, rm, AS, rn, ro, h4, h5, h6, e5, e6, e7, e8, dR, dS, dT, AT int32
	var AU, ap, H, rp, dU, AV, AW, AX, rq, aQ, rr, rs, AY, rt, ru, h7 int32
	var h8, h9, ia, ib, rv, rw, rx, ry, rz, AZ, A0, e9, rA, rB, rC, rD int32
	var rE, rF, ic, rG, rH, A1, rI, A2, rJ, A3, A4, ab, rK, rL, rM, aR int32
	var rN, A5, rO, A6, rP, A7, A8, aS, A9, rQ, Ba, Bb, Bc, Bd, Be, aT int32
	var rR, rS, aU, rT, Bf, rU, Bg, bG, id, ak, rV, fa, dV, Bh, Bi, Bj int32
	var rW, b9, rX, rY, Bk, rZ, r0, ie, ig, ih, fb, fc, fd, fe, dW, dX int32
	var dY, Bl, Bm, aq, I, r1, dZ, Bn, Bo, Bp, r2, aV, r3, r4, Bq, r5 int32
	var r6, ii, ij, ik, il, im, r7, r8, r9, sa, sb, Br, Bs, ff, sc, sd int32
	var se, sf, sg, sh, in, si, sj, Bt, sk, Bu, sl, Bv, Bw, ac, sm, sn int32
	var so, aW, sp, Bx, sq, By, sr, Bz, BA, aX, BB, ss, BC, BD, BE, BF int32
	var BG, aY, st, su, aZ, sv, BH, sw, BI, bH, io, al, sx, fg, d0, BJ int32
	var BK, BL, sy, ca, sz, sA, BM, sB, sC, ip, iq, ir, fh, fi, d1, fj int32
	var d2, fk, d3, BN, BO, ar, J, sD, d4, BP, BQ, BR, sE, a0, sF, sG int32
	var BS, sH, sI, is, it, iu, iv, iw, sJ, sK, sL, sM, sN, BT, BU, fl int32
	var sO, sP, sQ, sR, sS, sT, ix, sU, sV, BV, sW, BW, sX, BX, BY, ad int32
	var sY, sZ, s0, a1, s1, BZ, s2, B0, s3, B1, B2, a2, B3, s4, B4, B5 int32
	var B6, B7, B8, a3, s5, s6, a4, s7, B9, s8, Ca, bI, iy, am, s9, fm int32
	var d5, Cb, Cc, Cd, ta, cb, tb, tc, Ce, td, te, iz, iA, iB, fn, fo int32
	var fp, fq, d6, d7, d8, Cf, Cg, as, K, tf, d9, Ch, Ci, Cj, tg, a5 int32
	var th, ti, Ck, tj, tk, iC, iD, iE, iF, iG, tl, tm, tn, to, tp, Cl int32
	var Cm, fr, tq, tr, ts, tt, tu, tv, tw, tx, ty, tz, tA, tB, tC, tD int32
	var tE, tF, tG, tH, tI, cc, cd, ce, iH, iI, iJ, iK, tJ, tK, tL, cf int32
	var cg, ch, iL, iM, iN, iO, tM, tN, tO, ci, cj, ck, iP, iQ, iR, iS int32
	var tP, tQ, tR, cl, cm, cn, iT, iU, iV, iW, tS, tT, tU, tV, tW, iX int32
	var tX, tY, co, cp, cq, iY, iZ, i0, i1, tZ, t0, t1, t2, t3, t4, i2 int32
	var t5, a6, a7, t6, t7, t8, i3, t9, ua, ub, uc, ud, ue, i4, uf, ea int32
	var eb, ug, uh, ui, i5, uj, ec, ed, uk, ul, um, un, uo, fs, ee, up int32
	var uq, ur, Cn, Co, us, ut, Cp, Cq, Cr, Cs, uu, i6, ef, eg, eh, ei int32
	var ej, ek, el, em, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, aA, uv int32
	var bJ, bK, bL, bM, bN, bO, uw, ux, uy, uz, uA, uB, uC, uD, uE, uF int32
	var uG, cr, uH, uI, bi, uJ, uK, uL, uM, uN, uO, uP, uQ, uR, uS, uT int32
	var uU, i7, i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, uV, bj int32
	var cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, uW, uX int32
	var jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw, jx, ft, fu int32
	var fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, uY int32
	var uZ, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU int32
	var cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da int32
	var db, u0, u1, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, bP, fV int32
	var fW, fX, u2, u3, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9 int32
	var ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq int32
	var u4, u5, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, bQ, gB, gC, u6 int32
	var u7, jy, jz, jA, bk, u, v, p, w, s, x, F, y, z, A, B int32
	var C, gD, u8, u9, gE, va, vb, gF, vc, vd, ve, Ct, vf, vg, vh, jB int32
	var vi, vj, vk, vl, vm, vn, vo, jC, vp, vq, dc, dd, jD, en, de, jE int32
	var df, dg, dh, di, dj, vr, vs, vt, vu, vv, vw, vx, vy, vz, vA, vB int32
	var vC, vD, vE, vF, vG, vH, vI int32
	var vJ int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = vM, wc, wE, wH, yg, yj, yt, yx, y2, y7, zs, zU, Ai, AK, Bc, BE
	_, _ = B6, Cr
	gG = 0
	vK = m.G0
	b = vK - 320
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = gG
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = gG
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gG
	jF = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[294])))
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[295])))
	if jG < 1 {
		goto az
	}
	vL = *(*int32)(unsafe.Add(a, uint32(eo)+16))
	if vL != 16 {
		goto az
	}
	jH = m.G1
	jI = jG + -1
	*(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[295]))) = jI
	dk = *(*int32)(unsafe.Add(a, uint32(jH+993572+jI<<2)+1928))
	vJ = 0
	*(*int64)(unsafe.Add(a, uint32(dk)+8)) = vJ
	*(*int64)(unsafe.Add(a, uint32(dk))) = vJ
	vM = m.Env.PyObject_Init(m, dk, eo)
	a = m.M
	m.Env.PyObject_GC_Track(m, dk)
	a = m.M
	f = dk
dv:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l1
	jP = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < jP {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = jP + 1
dw:
	jQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jQ {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jQ + 1
dx:
	vO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	vP = m.G12
	if vO == vP {
		goto dy
	}
	dl = l0
	bR = 0
	jV = b + 276
	jW = -2147483648
dz:
	jX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = jX
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bR
	c = Fn5014(m, dl, jV, jW)
	a = m.M
	if bR == jX {
		goto B
	}
	jY = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < jY {
		goto B
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = jZ
	if jZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
B:
	j0 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < j0 {
		goto aA
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = j1
	if j1 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
aA:
	j2 = 0
	if c != 0 {
		goto dA
	}
	jy = j2
	jz = f
	jA = 454
aB:
	bk = 0
	u = bk
	v = jy
	p = b
	w = jz
	s = bk
	x = bk
	F = jA
	y = bk
	z = bk
	A = bk
	B = bk
	C = bk
a:
	gD = *(*int32)(unsafe.Add(a, uint32(p)+304))
	if gD == 0 {
		goto C
	}
	u8 = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < u8 {
		goto C
	}
	u9 = u8 + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = u9
	if u9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, gD)
	a = m.M
C:
	gE = *(*int32)(unsafe.Add(a, uint32(p)+300))
	if gE == 0 {
		goto D
	}
	va = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < va {
		goto D
	}
	vb = va + -1
	*(*int32)(unsafe.Add(a, uint32(gE))) = vb
	if vb != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, gE)
	a = m.M
D:
	gF = *(*int32)(unsafe.Add(a, uint32(p)+296))
	if gF == 0 {
		goto E
	}
	vc = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < vc {
		goto E
	}
	vd = vc + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = vd
	if vd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
E:
	ve = m.G1
	Fn5020(m, ve+69789, F, ve+1555)
	a = m.M
	if s != 0 {
		goto dB
	}
	dc = u
	dd = v
	jD = p
	en = w
	de = x
	jE = 0
	df = y
	dg = z
	dh = A
	di = B
	dj = C
aC:
	if df == 0 {
		goto F
	}
	vr = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < vr {
		goto F
	}
	vs = vr + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = vs
	if vs != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
F:
	if dj == 0 {
		goto G
	}
	vt = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < vt {
		goto G
	}
	vu = vt + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = vu
	if vu != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
G:
	if de == 0 {
		goto H
	}
	vv = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < vv {
		goto H
	}
	vw = vv + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = vw
	if vw != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
H:
	if di == 0 {
		goto I
	}
	vx = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < vx {
		goto I
	}
	vy = vx + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = vy
	if vy != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
I:
	if dc == 0 {
		goto J
	}
	vz = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < vz {
		goto J
	}
	vA = vz + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = vA
	if vA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
J:
	if dh == 0 {
		goto K
	}
	vB = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < vB {
		goto K
	}
	vC = vB + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = vC
	if vC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
K:
	if dg == 0 {
		goto L
	}
	vD = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < vD {
		goto L
	}
	vE = vD + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = vE
	if vE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
L:
	if dd == 0 {
		goto M
	}
	vF = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < vF {
		goto M
	}
	vG = vF + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = vG
	if vG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
M:
	vH = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < vH {
		goto aD
	}
	vI = vH + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = vI
	if vI != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
aD:
	m.G0 = jD + 320
	return jE
aE:
	if 1073741823 < jC {
		goto aF
	}
	vq = jC + -1
	*(*int32)(unsafe.Add(a, uint32(jB))) = vq
	if vq != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, jB)
	a = m.M
aF:
	dc = vf
	dd = vp
	jD = vg
	en = vh
	de = vi
	jE = vj
	df = vk
	dg = vl
	dh = vm
	di = vn
	dj = vo
	goto aC
az:
	vN = *(*int32)(unsafe.Add(a, uint32(eo)+152))
	jJ = m.T0[vN].(func(*base.Module, int32, int32) int32)(m, eo, 0)
	a = m.M
	if jJ != 0 {
		f = jJ
		goto dv
	}
	jK = 0
	jL = 429
	jM = m.G5
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	if 1073741823 < jN {
		jy = jK
		jz = jM
		jA = jL
		goto aB
	}
	jO = m.G5
	*(*int32)(unsafe.Add(a, uint32(jO))) = jN + 1
	jy = jK
	jz = jO
	jA = jL
	goto aB
dy:
	gH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	gI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	jR = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < jR {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(gI))) = jR + 1
dC:
	jS = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < jS {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(gH))) = jS + 1
dD:
	jT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jT {
		goto aG
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = jU
	if jU != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aG:
	dl = gH
	bR = gI
	jV = b + 272
	jW = 1
	goto dz
dA:
	vQ = m.G5
	j3 = *(*int32)(unsafe.Add(a, uint32(vQ)))
	if 1073741823 < j3 {
		goto dE
	}
	vR = m.G5
	*(*int32)(unsafe.Add(a, uint32(vR))) = j3 + 1
dE:
	vS = m.G5
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = vS
	aB = m.Env.PyDict_New(m)
	a = m.M
	if aB == 0 {
		bl = 0
		u = bl
		v = j2
		p = b
		w = f
		s = c
		x = bl
		F = 458
		y = bl
		z = bl
		A = bl
		B = bl
		C = bl
		goto a
	}
	j4 = 0
	j5 = m.G1
	vT = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[149])))
	vU = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[148])))
	vV = m.Env.PyDict_SetItem(m, aB, vT, vU)
	a = m.M
	if j4 <= vV {
		goto dF
	}
	uH = j4
	uI = 0
dG:
	bi = 0
	uJ = aB
	uK = bi
	uL = 458
	uM = uH
	uN = bi
	uO = bi
	uP = bi
	uQ = uI
	uR = bi
	uS = bi
	uT = bi
	uU = bi
dH:
	i7 = uJ
	i8 = uK
	i9 = uL
	ja = uM
	jb = uN
	jc = uO
	jd = uP
	je = uQ
	jf = 0
	jg = uR
	jh = uS
	ji = uT
	jj = uU
aH:
	uV = 0
	bj = i7
	cs = i8
	ct = i9
	cu = ja
	cv = jb
	cw = jc
	cx = jd
	cy = je
	cz = uV
	cA = uV
	cB = jf
	cC = jg
	cD = jh
	cE = ji
	cF = jj
k:
	uW = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < uW {
		goto aI
	}
	uX = uW + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = uX
	if uX != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aI:
	jk = cs
	jl = cF
	jm = ct
	jn = cu
	jo = cx
	jp = cw
	jq = cy
	jr = cz
	js = cA
	jt = cB
	ju = cC
	jv = cv
	jw = cD
	jx = cE
dI:
	if jk == 0 {
		cG = jl
		cH = b
		cI = f
		cJ = c
		cK = jm
		cL = jn
		cM = jo
		cN = jp
		cO = jq
		cP = jr
		cQ = js
		cR = jt
		cS = ju
		cT = jv
		cU = jw
		cV = jx
		goto n
	}
	ft = jk
	fu = jl
	fv = b
	fw = f
	fx = c
	fy = jm
	fz = jn
	fA = jo
	fB = jp
	fC = jq
	fD = jr
	fE = js
	fF = jt
	fG = ju
	fH = jv
	fI = jw
	fJ = jx
dJ:
	uY = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < uY {
		cG = fu
		cH = fv
		cI = fw
		cJ = fx
		cK = fy
		cL = fz
		cM = fA
		cN = fB
		cO = fC
		cP = fD
		cQ = fE
		cR = fF
		cS = fG
		cT = fH
		cU = fI
		cV = fJ
		goto n
	}
	uZ = uY + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = uZ
	if uZ != 0 {
		cG = fu
		cH = fv
		cI = fw
		cJ = fx
		cK = fy
		cL = fz
		cM = fA
		cN = fB
		cO = fC
		cP = fD
		cQ = fE
		cR = fF
		cS = fG
		cT = fH
		cU = fI
		cV = fJ
		goto n
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
	cG = fu
	cH = fv
	cI = fw
	cJ = fx
	cK = fy
	cL = fz
	cM = fA
	cN = fB
	cO = fC
	cP = fD
	cQ = fE
	cR = fF
	cS = fG
	cT = fH
	cU = fI
	cV = fJ
n:
	if cS == 0 {
		fK = cG
		fL = cH
		fM = cI
		fN = cJ
		fO = cK
		fP = cL
		fQ = cM
		fR = cN
		fS = cO
		fT = cP
		fU = cQ
		bP = cR
		fV = cT
		fW = cU
		fX = cV
		goto N
	}
	cW = cG
	cX = cH
	cY = cI
	cZ = cJ
	c0 = cK
	c1 = cL
	c2 = cM
	c3 = cN
	c4 = cO
	c5 = cP
	c6 = cQ
	c7 = cR
	c8 = cS
	c9 = cT
	da = cU
	db = cV
O:
	u0 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < u0 {
		fK = cW
		fL = cX
		fM = cY
		fN = cZ
		fO = c0
		fP = c1
		fQ = c2
		fR = c3
		fS = c4
		fT = c5
		fU = c6
		bP = c7
		fV = c9
		fW = da
		fX = db
		goto N
	}
	u1 = u0 + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = u1
	if u1 != 0 {
		fK = cW
		fL = cX
		fM = cY
		fN = cZ
		fO = c0
		fP = c1
		fQ = c2
		fR = c3
		fS = c4
		fT = c5
		fU = c6
		bP = c7
		fV = c9
		fW = da
		fX = db
		goto N
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
	fK = cW
	fL = cX
	fM = cY
	fN = cZ
	fO = c0
	fP = c1
	fQ = c2
	fR = c3
	fS = c4
	fT = c5
	fU = c6
	bP = c7
	fV = c9
	fW = da
	fX = db
N:
	if bP == 0 {
		goto P
	}
	u2 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < u2 {
		goto P
	}
	u3 = u2 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = u3
	if u3 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
P:
	fY = fL
	fZ = fM
	f0 = fN
	f1 = fX
	f2 = fO
	f3 = fP
	f4 = fV
	f5 = fQ
	f6 = fR
	f7 = fS
	f8 = fT
	f9 = fU
	ga = fW
	gb = fK
aJ:
	if f9 == 0 {
		gr = fY
		gs = fZ
		gt = f0
		gu = f1
		gv = f2
		gw = f3
		gx = f4
		gy = f5
		gz = f6
		gA = f7
		bQ = f8
		gB = ga
		gC = gb
		goto Q
	}
	gc = fY
	gd = fZ
	ge = f0
	gf = f1
	gg = f2
	gh = f3
	gi = f4
	gj = f5
	gk = f6
	gl = f7
	gm = f8
	gn = f9
	gp = ga
	gq = gb
dK:
	u4 = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < u4 {
		gr = gc
		gs = gd
		gt = ge
		gu = gf
		gv = gg
		gw = gh
		gx = gi
		gy = gj
		gz = gk
		gA = gl
		bQ = gm
		gB = gp
		gC = gq
		goto Q
	}
	u5 = u4 + -1
	*(*int32)(unsafe.Add(a, uint32(gn))) = u5
	if u5 != 0 {
		gr = gc
		gs = gd
		gt = ge
		gu = gf
		gv = gg
		gw = gh
		gx = gi
		gy = gj
		gz = gk
		gA = gl
		bQ = gm
		gB = gp
		gC = gq
		goto Q
	}
	m.Env.X_Py_Dealloc(m, gn)
	a = m.M
	gr = gc
	gs = gd
	gt = ge
	gu = gf
	gv = gg
	gw = gh
	gx = gi
	gy = gj
	gz = gk
	gA = gl
	bQ = gm
	gB = gp
	gC = gq
Q:
	if bQ == 0 {
		goto R
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < u6 {
		goto R
	}
	u7 = u6 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = u7
	if u7 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
R:
	u = gB
	v = gC
	p = gr
	w = gs
	s = gt
	x = gu
	F = gv
	y = gw
	z = gx
	A = gy
	B = gz
	C = gA
	goto a
dF:
	j6 = 0
	dm = m.G1
	vW = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[296])))
	vX = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[87])))
	vY = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[13])))
	vZ = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[297])))
	d = Fn5018(m, dm+842480, j6, vW, f, vX, vY, vZ)
	a = m.M
	if d == 0 {
		uH = 0
		uI = j6
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = aB
	dn = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dn {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dn + 1
	if dn == 1073741823 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dn
	if dn != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
S:
	j7 = m.G1
	v0 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[13])))
	gJ = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[195])))
	v1 = *(*int32)(unsafe.Add(a, uint32(gJ)+12))
	do = m.Env.X_PyDict_GetItem_KnownHash(m, v0, gJ, v1)
	a = m.M
	if do == 0 {
		goto dL
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < j8 {
		at = do
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = j8 + 1
	at = do
aK:
	v5 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	v6 = m.G12
	if v5 == v6 {
		goto dM
	}
	dp = at
	kf = b + 276
	bS = 0
	kg = -2147483647
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bS
	v7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = v7
	bm = Fn5014(m, dp, kf, kg)
	a = m.M
	if bS == 0 {
		goto T
	}
	kh = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < kh {
		goto T
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = ki
	if ki != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
T:
	kj = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < kj {
		goto aL
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = kk
	if kk != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
aL:
	if bm == 0 {
		goto U
	}
	kl = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	km = *(*int32)(unsafe.Add(a, uint32(kl)+56))
	if km == 0 {
		goto dO
	}
	kn = *(*int32)(unsafe.Add(a, uint32(km)+4))
	if kn != 0 {
		goto dP
	}
dO:
	v8 = *(*int32)(unsafe.Add(a, uint32(kl)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = v8
	v9 = m.G1
	wa = m.G15
	wb = *(*int32)(unsafe.Add(a, uint32(wa)))
	wc = m.Env.PyErr_Format(m, wb, v9+65850, b)
	a = m.M
dQ:
	ae = 0
	ft = bm
	fu = ae
	fv = b
	fw = f
	fx = c
	fy = 468
	fz = d
	fA = ae
	fB = ae
	fC = ae
	fD = ae
	fE = ae
	fF = ae
	fG = ae
	fH = ae
	fI = ae
	fJ = ae
	goto dJ
aM:
	cr = 0
	u = cr
	v = uG
	p = b
	w = f
	s = c
	x = cr
	F = 468
	y = d
	z = cr
	A = cr
	B = cr
	C = cr
	goto a
U:
	uG = 0
	goto aM
dL:
	j9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j9 == 0 {
		goto dR
	}
	v2 = m.G22
	v3 = *(*int32)(unsafe.Add(a, uint32(v2)))
	v4 = m.Env.PyErr_GivenExceptionMatches(m, j9, v3)
	a = m.M
	if v4 == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dR:
	ka = Fn5023(m, gJ)
	a = m.M
	if ka == 0 {
		goto U
	}
	at = ka
	goto aK
dM:
	gK = *(*int32)(unsafe.Add(a, uint32(at)+8))
	gL = *(*int32)(unsafe.Add(a, uint32(at)+12))
	kb = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < kb {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(gL))) = kb + 1
dS:
	kc = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < kc {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(gK))) = kc + 1
dT:
	kd = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < kd {
		goto aN
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ke
	if ke != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aN:
	dp = gK
	kf = b + 272
	bS = gL
	kg = 2
	goto dN
dU:
	ko = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ko {
		goto aO
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = kp
	if kp != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
aO:
	kq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = kq
	wf = m.G1
	wg = *(*int32)(unsafe.Add(a, uint32(wf)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dq
	L = Fn5014(m, wg, b+276, -2147483647)
	a = m.M
	kr = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < kr {
		goto aP
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = ks
	if ks != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
aP:
	if L == 0 {
		uG = kq
		goto aM
	}
	kt = *(*int32)(unsafe.Add(a, uint32(L)+4))
	wh = m.G14
	if kt == wh {
		goto dV
	}
	wi = m.G13
	if kt != wi {
		goto dW
	}
dV:
	ku = *(*int32)(unsafe.Add(a, uint32(L)))
	if ku <= 1073741823 {
		goto dX
	}
	et = 0
	l = L
	dr = 0
V:
	kB = b + 272 | 4
	gO = 0
	h = gO
	au = et
	g = gO
	j = gO
W:
	if dr != 0 {
		goto dY
	}
	wl = *(*int32)(unsafe.Add(a, uint32(l)+4))
	wm = m.G14
	kC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if wl != wm {
		goto dZ
	}
	if kC <= au {
		goto o
	}
	wn = *(*int32)(unsafe.Add(a, uint32(l)+12))
	gP = *(*int32)(unsafe.Add(a, uint32(wn+au<<2)))
	kD = *(*int32)(unsafe.Add(a, uint32(gP)))
	if kD < 1073741824 {
		kF = kD
		gR = gP
		goto aQ
	}
	gS = gP
aR:
	eO = au + 1
	n = gS
d0:
	if j == 0 {
		goto X
	}
	od = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < od {
		goto X
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = oe
	if oe != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
X:
	yy = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(yy)+uint32(_consts[299])))
	yz = *(*int32)(unsafe.Add(a, uint32(n)+4))
	og = *(*int32)(unsafe.Add(a, uint32(yz)+72))
	if og == 0 {
		goto d1
	}
	yA = m.T0[og].(func(*base.Module, int32, int32) int32)(m, n, of)
	a = m.M
	ah = yA
d2:
	eP = 0
	if ah == eP {
		goto aS
	}
	oh = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < oh {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = oh + 1
d3:
	oi = m.G1
	yC = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = yC
	yD = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ah
	hn = m.Env.PyObject_VectorcallMethod(m, yD, b+272, int32(-2147483646), int32(0))
	a = m.M
	oj = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < oj {
		goto Y
	}
	ho = oj + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ho
	if ho != 0 {
		ol = ho
		goto d4
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	ok = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ok {
		goto Y
	}
	ol = ok
d4:
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = om
	if om != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
Y:
	if hn == 0 {
		goto aS
	}
	if h == 0 {
		goto Z
	}
	on = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < on {
		goto Z
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = oo
	if oo != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Z:
	yE = m.G5
	if hn == yE {
		goto d5
	}
	k = hn
	X = g
d6:
	zh = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(zh)+uint32(_consts[209])))
	zi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pf = *(*int32)(unsafe.Add(a, uint32(zi)+72))
	if pf == 0 {
		goto d7
	}
	zj = m.T0[pf].(func(*base.Module, int32, int32) int32)(m, c, pe)
	a = m.M
	r = zj
d8:
	if r != 0 {
		goto d9
	}
	bJ = k
	bK = 478
	bL = X
	bM = n
	bN = l
	bO = eP
d:
	uw = 0
	ux = bJ
	uy = bK
	uz = uw
	uA = uw
	uB = bL
	uC = bM
	uD = bN
	uE = bO
ea:
	uF = 0
	gc = b
	gd = f
	ge = c
	gf = ux
	gg = uy
	gh = d
	gi = uz
	gj = uA
	gk = uB
	gl = uC
	gm = uF
	gn = uD
	gp = uE
	gq = uF
	goto dK
dP:
	wd = m.G1
	we = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[302])))
	dq = m.T0[kn].(func(*base.Module, int32, int32) int32)(m, bm, we)
	a = m.M
	if dq != 0 {
		goto dU
	}
	goto dQ
aS:
	bJ = h
	bK = 469
	bL = g
	bM = n
	bN = l
	bO = eP
	goto d
aT:
	bJ = uv
	bK = 471
	bL = g
	bM = n
	bN = l
	bO = eP
	goto d
c:
	aA = 0
	if a8 == aA {
		jk = a9
		jl = aA
		jm = ba
		jn = d
		jo = aA
		jp = bb
		jq = bc
		jr = bd
		js = be
		jt = bf
		ju = bg
		jv = aA
		jw = aA
		jx = bh
		goto dI
	}
	bj = a8
	cs = a9
	ct = ba
	cu = d
	cv = aA
	cw = bb
	cx = aA
	cy = bc
	cz = bd
	cA = be
	cB = bf
	cC = bg
	cD = aA
	cE = bh
	cF = aA
	goto k
l:
	em = 0
	cW = em
	cX = b
	cY = f
	cZ = c
	c0 = ef
	c1 = d
	c2 = em
	c3 = eg
	c4 = eh
	c5 = em
	c6 = ei
	c7 = em
	c8 = ej
	c9 = em
	da = ek
	db = el
	goto O
aU:
	uq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < uq {
		goto aV
	}
	ur = uq + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ur
	if ur != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aV:
	Cn = m.G5
	Co = Fn5153(m)
	a = m.M
	if Co != 0 {
		uu = Cn
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = up
	us = m.G1
	if bw != 0 {
		goto ec
	}
	ut = 27635
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = us + ut
	Cp = m.G9
	Cq = *(*int32)(unsafe.Add(a, uint32(Cp)))
	Cr = m.Env.PyErr_Format(m, Cq, us+53039, b+160)
	a = m.M
	Cs = m.G5
	uu = Cs
eb:
	i6 = 0
	a8 = bw
	a9 = i6
	ba = 471
	bb = g
	bc = n
	bd = 0
	be = l
	bf = i6
	bg = i6
	bh = uu
	goto c
p:
	ee = 0
	bj = r
	cs = ee
	ct = ph
	cu = d
	cv = ee
	cw = X
	cx = ee
	cy = n
	cz = r
	cA = l
	cB = aD
	cC = ee
	cD = fs
	cE = k
	cF = ee
	goto k
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = uj
	if ec == 0 {
		goto aa
	}
	uk = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < uk {
		goto aa
	}
	ul = uk + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = ul
	if ul != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
aa:
	um = 0
	if ed == um {
		goto ab
	}
	un = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < un {
		goto ab
	}
	uo = un + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = uo
	if uo != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
ab:
	a8 = r
	a9 = bx
	ba = 478
	bb = X
	bc = n
	bd = r
	be = l
	bf = aD
	bg = um
	bh = k
	goto c
ac:
	uj = pD
	ec = hP
	ed = ay
	goto aW
aX:
	i5 = 0
	fY = b
	fZ = f
	f0 = c
	f1 = k
	f2 = ug
	f3 = d
	f4 = i5
	f5 = i5
	f6 = X
	f7 = n
	f8 = uh
	f9 = l
	ga = i5
	gb = ui
	goto aJ
m:
	ug = ea
	uh = eb
	ui = 0
	goto aX
aY:
	a8 = i4
	a9 = uc
	ba = ud
	bb = X
	bc = n
	bd = ue
	be = l
	bf = i4
	bg = uf
	bh = k
	goto c
aZ:
	Fn4998(m, t9)
	a = m.M
	Fn4998(m, ub)
	a = m.M
	uc = ua
	ud = 480
	ue = bA
	i4 = Y
	uf = p0
	goto aY
q:
	i3 = 0
	t9 = i3
	ua = i3
	ub = i3
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = t8
	t9 = t6
	ua = bB
	ub = t7
	goto aZ
ad:
	t6 = hR
	t7 = az
	t8 = qc
	goto a0
b:
	ug = a6
	uh = 0
	ui = a7
	goto aX
a1:
	a8 = t2
	a9 = t3
	ba = t4
	bb = X
	bc = n
	bd = i2
	be = l
	bf = i2
	bg = t5
	bh = k
	goto c
a2:
	Fn4998(m, t1)
	a = m.M
	Fn4998(m, t0)
	a = m.M
	t2 = aH
	t3 = tZ
	t4 = 482
	i2 = Z
	t5 = qy
	goto a1
r:
	i1 = 0
	tZ = i1
	t0 = i1
	t1 = i1
	goto a2
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = iY
	tZ = aJ
	t0 = iZ
	t1 = i0
	goto a2
e:
	iY = cp
	iZ = co
	i0 = cq
	goto ae
a3:
	a8 = iX
	a9 = tV
	ba = tW
	bb = X
	bc = n
	bd = iX
	be = l
	bf = tX
	bg = tY
	bh = k
	goto c
a4:
	Fn4998(m, tT)
	a = m.M
	Fn4998(m, tU)
	a = m.M
	tV = tS
	tW = 484
	iX = aa
	tX = aM
	tY = ra
	goto a3
s:
	iW = 0
	tS = iW
	tT = iW
	tU = iW
	goto a4
af:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = iT
	tS = aO
	tT = iU
	tU = iV
	goto a4
f:
	iT = cm
	iU = cn
	iV = cl
	goto af
a5:
	Fn4998(m, tQ)
	a = m.M
	Fn4998(m, tR)
	a = m.M
	uc = tP
	ud = 487
	ue = aR
	i4 = ab
	uf = rM
	goto aY
t:
	iS = 0
	tP = iS
	tQ = iS
	tR = iS
	goto a5
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = iP
	tP = aT
	tQ = iQ
	tR = iR
	goto a5
g:
	iP = cj
	iQ = ck
	iR = ci
	goto ag
a6:
	Fn4998(m, tO)
	a = m.M
	Fn4998(m, tN)
	a = m.M
	t2 = aW
	t3 = tM
	t4 = 490
	i2 = ac
	t5 = so
	goto a1
u:
	iO = 0
	tM = iO
	tN = iO
	tO = iO
	goto a6
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = iL
	tM = aY
	tN = iM
	tO = iN
	goto a6
h:
	iL = cg
	iM = cf
	iN = ch
	goto ah
a7:
	Fn4998(m, tK)
	a = m.M
	Fn4998(m, tL)
	a = m.M
	tV = tJ
	tW = 492
	iX = ad
	tX = a1
	tY = s0
	goto a3
v:
	iK = 0
	tJ = iK
	tK = iK
	tL = iK
	goto a7
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = iH
	tJ = a3
	tK = iI
	tL = iJ
	goto a7
i:
	iH = cd
	iI = ce
	iJ = cc
	goto ai
a8:
	tI = 0
	cW = ty
	cX = b
	cY = f
	cZ = c
	c0 = tz
	c1 = d
	c2 = tA
	c3 = tB
	c4 = tC
	c5 = tI
	c6 = tI
	c7 = tD
	c8 = tE
	c9 = tF
	da = tG
	db = tH
	goto O
a9:
	if 1073741823 < gN {
		et = eq
		l = er
		dr = es
		goto V
	}
	kA = gN + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = kA
	if kA != 0 {
		et = eq
		l = er
		dr = es
		goto V
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	et = eq
	l = er
	dr = es
	goto V
dW:
	kx = 468
	ky = 0
	ep = m.Env.PyObject_GetIter(m, L)
	a = m.M
	if ep != 0 {
		goto ee
	}
	bn = 0
	ty = bn
	tz = kx
	tA = bn
	tB = bn
	tC = ky
	tD = bn
	tE = L
	tF = bn
	tG = bn
	tH = bn
	goto a8
dX:
	kv = ku + 1
	*(*int32)(unsafe.Add(a, uint32(L))) = kv
	kw = 0
	gN = kv
	eq = kw
	er = L
	es = kw
	goto a9
ee:
	wj = *(*int32)(unsafe.Add(a, uint32(ep)+4))
	kz = *(*int32)(unsafe.Add(a, uint32(wj)+112))
	if kz == 0 {
		gM = 0
		ef = kx
		eg = gM
		eh = ky
		ei = ep
		ej = L
		ek = gM
		el = gM
		goto l
	}
	wk = *(*int32)(unsafe.Add(a, uint32(L)))
	gN = wk
	eq = -1
	er = ep
	es = kz
	goto a9
ef:
	yR = *(*int32)(unsafe.Add(a, uint32(an)+4))
	yS = m.G12
	if yR == yS {
		goto eg
	}
	b2 = an
	bu = 0
	ox = -2147483647
	oy = kB
eh:
	yT = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = yT
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bu
	yU = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[303])))
	if bv == 0 {
		oI = b2
		oJ = bu
		oK = b1
		goto ei
	}
	oz = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < oz {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = oz + 1
ej:
	o = m.Env.PyObject_Vectorcall(m, b2, oy, ox, bv)
	a = m.M
	if bu == 0 {
		goto aj
	}
	oA = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < oA {
		goto aj
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = oB
	if oB != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aj:
	oC = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < oC {
		goto ba
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = oD
	if oD != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
ba:
	oE = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < oE {
		goto bb
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = oF
	if oF != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bb:
	oG = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < oG {
		goto bc
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = oH
	if oH != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
bc:
	if o != 0 {
		goto ek
	}
	hE = 0
	oI = hE
	oJ = hE
	oK = hE
ei:
	yV = m.G5
	oL = 0
	a8 = oI
	a9 = oJ
	ba = 471
	bb = g
	bc = n
	bd = oL
	be = l
	bf = oK
	bg = oL
	bh = yV
	goto c
ak:
	hB = 0
	bj = hr
	cs = hs
	ct = ht
	cu = d
	cv = hu
	cw = g
	cx = hv
	cy = hw
	cz = hB
	cA = hx
	cB = hB
	cC = hB
	cD = hy
	cE = hz
	cF = hA
	goto k
o:
	kI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < kI {
		goto bd
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = kJ
	if kJ != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bd:
	wr = m.G1
	ws = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[239])))
	aC = Fn5011(m, ws)
	a = m.M
	if aC != 0 {
		goto el
	}
	eu = 0
	u = eu
	v = eu
	p = b
	w = f
	s = c
	x = h
	F = 494
	y = d
	z = eu
	A = eu
	B = g
	C = j
	goto a
dY:
	kG = m.T0[dr].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if kG != 0 {
		eO = au
		n = kG
		goto d0
	}
	kH = m.Env.PyErr_Occurred(m)
	a = m.M
	if kH == 0 {
		goto o
	}
	wo = m.G25
	wp = *(*int32)(unsafe.Add(a, uint32(wo)))
	wq = Fn5044(m, kH, wp)
	a = m.M
	if wq != 0 {
		goto em
	}
	bJ = h
	bK = 468
	bL = g
	bM = j
	bN = l
	bO = 0
	goto d
aQ:
	*(*int32)(unsafe.Add(a, uint32(gR))) = kF + 1
	gS = gR
	goto aR
dZ:
	if kC <= au {
		goto o
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(l+16+au<<2)))
	kE = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < kE {
		gS = gQ
		goto aR
	}
	kF = kE
	gR = gQ
	goto aQ
em:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
el:
	wt = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	wu = m.G12
	if wt == wu {
		goto en
	}
	bT = aC
	kO = -2147483647
	ev = 0
	kP = kB
eo:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ev
	wv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = d
	ww = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ww
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = wv
	wx = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[303])))
	if bo == 0 {
		kW = bT
		kX = ev
		goto ep
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < kQ {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = kQ + 1
eq:
	q = m.Env.PyObject_Vectorcall(m, bT, kP, kO, bo)
	a = m.M
	Fn4998(m, ev)
	a = m.M
	kR = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < kR {
		goto be
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = kS
	if kS != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
be:
	kT = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < kT {
		goto bf
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = kU
	if kU != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
bf:
	if q != 0 {
		goto er
	}
	kV = 0
	kW = kV
	kX = kV
ep:
	gV = 0
	n7 = kW
	n8 = 494
	n9 = gV
	oa = gV
	ob = gV
	oc = kX
es:
	a8 = n7
	a9 = 0
	ba = n8
	bb = g
	bc = j
	bd = n9
	be = oa
	bf = ob
	bg = oc
	bh = h
	goto c
en:
	gT = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	gU = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	kK = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < kK {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(gU))) = kK + 1
et:
	kL = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < kL {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(gT))) = kL + 1
eu:
	kM = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kM {
		goto bg
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = kN
	if kN != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bg:
	bT = gT
	kO = 2
	ev = gU
	kP = b + 272
	goto eo
er:
	kY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	wy = m.G13
	if kY == wy {
		goto ev
	}
	wz = m.G14
	if kY != wz {
		goto ew
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if kZ != 2 {
		ds = kZ
		goto bh
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(k0)))
	k1 = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < k1 {
		k2 = k0
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = k1 + 1
	wA = *(*int32)(unsafe.Add(a, uint32(q)+12))
	k2 = wA
ex:
	gW = *(*int32)(unsafe.Add(a, uint32(k2)+4))
	k3 = *(*int32)(unsafe.Add(a, uint32(gW)))
	if k3 <= 1073741823 {
		la = ew
		lb = k3
		gZ = gW
		goto bi
	}
	dt = ew
	du = gW
bj:
	lc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < lc {
		e = dt
		i = du
		goto w
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ld
	if ld == 0 {
		lj = dt
		lk = du
		ll = q
		goto bk
	}
	e = dt
	i = du
w:
	wL = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[209])))
	wM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ln = *(*int32)(unsafe.Add(a, uint32(wM)+72))
	if ln == 0 {
		goto ey
	}
	wN = m.T0[ln].(func(*base.Module, int32, int32) int32)(m, c, lm)
	a = m.M
	O = wN
ez:
	if O != 0 {
		goto eA
	}
	ly = 0
eB:
	u = e
	v = ly
	p = b
	w = f
	s = c
	x = h
	F = 496
	y = d
	z = 0
	A = i
	B = g
	C = j
	goto a
bl:
	n3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < n3 {
		goto bm
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = n4
	if n4 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bm:
	yu = Fn5153(m)
	a = m.M
	if yu != 0 {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = n2
	n5 = m.G1
	if bp != 0 {
		goto eD
	}
	n6 = 27635
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = n5 + n6
	yv = m.G9
	yw = *(*int32)(unsafe.Add(a, uint32(yv)))
	yx = m.Env.PyErr_Format(m, yw, n5+53039, b+256)
	a = m.M
eC:
	hm = 0
	n7 = bp
	n8 = 494
	n9 = 0
	oa = hm
	ob = hm
	oc = hm
	goto es
bk:
	m.Env.X_Py_Dealloc(m, ll)
	a = m.M
	e = lj
	i = lk
	goto w
eF:
	le = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < le {
		goto bn
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = lf
	if lf != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bn:
	wI = *(*int32)(unsafe.Add(a, uint32(N)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(wI)+112))
	bp = m.T0[g0].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	if bp != 0 {
		goto eG
	}
	n2 = 0
	goto bl
bo:
	bJ = h
	bK = 494
	bL = g
	bM = j
	bN = q
	bO = 0
	goto d
ew:
	N = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if N != 0 {
		goto eF
	}
	goto bo
bi:
	*(*int32)(unsafe.Add(a, uint32(gZ))) = lb + 1
	dt = la
	du = gZ
	goto bj
eH:
	ex = *(*int32)(unsafe.Add(a, uint32(q)+16))
	k8 = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < k8 {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = k8 + 1
eI:
	gY = *(*int32)(unsafe.Add(a, uint32(q)+20))
	k9 = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741824 <= k9 {
		dt = ex
		du = gY
		goto bj
	}
	la = ex
	lb = k9
	gZ = gY
	goto bi
bh:
	if ds < 3 {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 2
	wB = m.G1
	wC = m.G9
	wD = *(*int32)(unsafe.Add(a, uint32(wC)))
	wE = m.Env.PyErr_Format(m, wD, wB+124945, b+224)
	a = m.M
	goto bo
ev:
	k4 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if k4 == 2 {
		goto eH
	}
	ds = k4
	goto bh
eJ:
	gX = 0
	k5 = 494
	if ds < gX {
		bJ = h
		bK = k5
		bL = g
		bM = j
		bN = q
		bO = gX
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ds
	k6 = m.G1
	if ds == 1 {
		goto eK
	}
	k7 = 27635
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = k6 + k7
	wF = m.G9
	wG = *(*int32)(unsafe.Add(a, uint32(wF)))
	wH = m.Env.PyErr_Format(m, wG, k6+53039, b+240)
	a = m.M
	bJ = h
	bK = k5
	bL = g
	bM = j
	bN = q
	bO = gX
	goto d
eK:
	k7 = 125320
	goto eL
eG:
	dv = m.T0[g0].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	if dv == 0 {
		n2 = 1
		goto bl
	}
	lg = 0
	wJ = m.T0[g0].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	wK = Fn5152(m, wJ)
	a = m.M
	if !(lg <= wK) {
		ey = 0
		i7 = bp
		i8 = ey
		i9 = 494
		ja = d
		jb = ey
		jc = g
		jd = ey
		je = j
		jf = dv
		jg = N
		jh = lg
		ji = h
		jj = ey
		goto aH
	}
	lh = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < lh {
		e = bp
		i = dv
		goto w
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = li
	if li != 0 {
		e = bp
		i = dv
		goto w
	}
	lj = bp
	lk = dv
	ll = N
	goto bk
ey:
	wO = m.Env.PyObject_GetAttr(m, c, lm)
	a = m.M
	O = wO
	goto ez
al:
	eN = 0
	i7 = eM
	i8 = eN
	i9 = hl
	ja = d
	jb = eN
	jc = g
	jd = i
	je = j
	jf = eM
	jg = eN
	jh = e
	ji = h
	jj = eN
	goto aH
eM:
	lz = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < lz {
		goto bp
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = lA
	if lA != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
bp:
	wV = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[211])))
	wW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lC = *(*int32)(unsafe.Add(a, uint32(wW)+72))
	if lC == 0 {
		goto eN
	}
	wX = m.T0[lC].(func(*base.Module, int32, int32) int32)(m, c, lB)
	a = m.M
	P = wX
eO:
	if P == 0 {
		n1 = lx
		goto bq
	}
	lD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < lD {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = lD + 1
eP:
	wZ = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(wZ)+uint32(_consts[211])))
	w0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	lF = *(*int32)(unsafe.Add(a, uint32(w0)+72))
	if lF == 0 {
		goto eQ
	}
	w1 = m.T0[lF].(func(*base.Module, int32, int32) int32)(m, e, lE)
	a = m.M
	bV = w1
eR:
	if bV != 0 {
		goto eS
	}
	n0 = 497
	hj = P
eT:
	hk = 0
	uJ = hj
	uK = hk
	uL = n0
	uM = d
	uN = hk
	uO = g
	uP = i
	uQ = j
	uR = hj
	uS = e
	uT = h
	uU = hk
	goto dH
eA:
	lo = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < lo {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = lo + 1
eU:
	wP = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[209])))
	wQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	lq = *(*int32)(unsafe.Add(a, uint32(wQ)+72))
	if lq == 0 {
		goto eV
	}
	wR = m.T0[lq].(func(*base.Module, int32, int32) int32)(m, e, lp)
	a = m.M
	bU = wR
eW:
	if bU != 0 {
		goto eX
	}
	hl = 496
	eM = O
	goto al
eV:
	wS = m.Env.PyObject_GetAttr(m, e, lp)
	a = m.M
	bU = wS
	goto eW
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bU
	wT = m.G1
	wU = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = O
	ez = m.Env.PyObject_VectorcallMethod(m, wU, b+272, int32(-2147483646), int32(0))
	a = m.M
	lr = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < lr {
		goto br
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ls
	if ls != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
br:
	lt = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < lt {
		goto bs
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = lu
	if lu != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
bs:
	lv = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < lv {
		goto bt
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = lw
	if lw != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bt:
	lx = 0
	if ez != 0 {
		goto eM
	}
	ly = lx
	goto eB
eN:
	wY = m.Env.PyObject_GetAttr(m, c, lB)
	a = m.M
	P = wY
	goto eO
bq:
	u = e
	v = n1
	p = b
	w = f
	s = c
	x = h
	F = 497
	y = d
	z = 0
	A = i
	B = g
	C = j
	goto a
eQ:
	w2 = m.Env.PyObject_GetAttr(m, e, lE)
	a = m.M
	bV = w2
	goto eR
eS:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bV
	w3 = m.G1
	w4 = *(*int32)(unsafe.Add(a, uint32(w3)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = P
	eA = m.Env.PyObject_VectorcallMethod(m, w4, b+272, int32(-2147483646), int32(0))
	a = m.M
	lG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < lG {
		goto bu
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = lH
	if lH != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bu:
	lI = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < lI {
		goto bv
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = lJ
	if lJ != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
bv:
	lK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < lK {
		goto bw
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = lL
	if lL != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bw:
	g1 = 0
	if eA == g1 {
		n1 = g1
		goto bq
	}
	lM = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < lM {
		goto bx
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = lN
	if lN != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
bx:
	w5 = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[213])))
	w6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lP = *(*int32)(unsafe.Add(a, uint32(w6)+72))
	if lP == 0 {
		goto eY
	}
	w7 = m.T0[lP].(func(*base.Module, int32, int32) int32)(m, c, lO)
	a = m.M
	Q = w7
eZ:
	if Q == 0 {
		nZ = g1
		goto by
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < lQ {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = lQ + 1
e0:
	w9 = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(w9)+uint32(_consts[213])))
	xa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	lS = *(*int32)(unsafe.Add(a, uint32(xa)+72))
	if lS == 0 {
		goto e1
	}
	xb = m.T0[lS].(func(*base.Module, int32, int32) int32)(m, e, lR)
	a = m.M
	bW = xb
e2:
	if bW != 0 {
		goto e3
	}
	nX = 498
	hi = Q
e4:
	nY = 0
	ty = nY
	tz = nX
	tA = i
	tB = g
	tC = j
	tD = hi
	tE = hi
	tF = nY
	tG = e
	tH = h
	goto a8
eY:
	w8 = m.Env.PyObject_GetAttr(m, c, lO)
	a = m.M
	Q = w8
	goto eZ
by:
	u = e
	v = nZ
	p = b
	w = f
	s = c
	x = h
	F = 498
	y = d
	z = 0
	A = i
	B = g
	C = j
	goto a
e1:
	xc = m.Env.PyObject_GetAttr(m, e, lR)
	a = m.M
	bW = xc
	goto e2
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bW
	xd = m.G1
	xe = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = Q
	eB = m.Env.PyObject_VectorcallMethod(m, xe, b+272, int32(-2147483646), int32(0))
	a = m.M
	lT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < lT {
		goto bz
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = lU
	if lU != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bz:
	lV = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < lV {
		goto bA
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = lW
	if lW != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
bA:
	lX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < lX {
		goto bB
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = lY
	if lY != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bB:
	g2 = 0
	if eB == g2 {
		nZ = g2
		goto by
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < lZ {
		goto bC
	}
	l3 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = l3
	if l3 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
bC:
	xf = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[215])))
	xg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l5 = *(*int32)(unsafe.Add(a, uint32(xg)+72))
	if l5 == 0 {
		goto e5
	}
	xh = m.T0[l5].(func(*base.Module, int32, int32) int32)(m, c, l4)
	a = m.M
	R = xh
e6:
	if R == 0 {
		nW = g2
		goto bD
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < l6 {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = l6 + 1
e7:
	xj = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[215])))
	xk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l8 = *(*int32)(unsafe.Add(a, uint32(xk)+72))
	if l8 == 0 {
		goto e8
	}
	xl = m.T0[l8].(func(*base.Module, int32, int32) int32)(m, e, l7)
	a = m.M
	bX = xl
e9:
	if bX != 0 {
		goto fa
	}
	hl = 499
	eM = R
	goto al
e5:
	xi = m.Env.PyObject_GetAttr(m, c, l4)
	a = m.M
	R = xi
	goto e6
bD:
	u = e
	v = nW
	p = b
	w = f
	s = c
	x = h
	F = 499
	y = d
	z = 0
	A = i
	B = g
	C = j
	goto a
e8:
	xm = m.Env.PyObject_GetAttr(m, e, l7)
	a = m.M
	bX = xm
	goto e9
fa:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bX
	xn = m.G1
	xo = *(*int32)(unsafe.Add(a, uint32(xn)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = R
	eC = m.Env.PyObject_VectorcallMethod(m, xo, b+272, int32(-2147483646), int32(0))
	a = m.M
	l9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < l9 {
		goto bE
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ma
	if ma != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bE:
	mb = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < mb {
		goto bF
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = mc
	if mc != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
bF:
	md = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < md {
		goto bG
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = me
	if me != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bG:
	g3 = 0
	if eC == g3 {
		nW = g3
		goto bD
	}
	mf = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < mf {
		goto bH
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = mg
	if mg != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
bH:
	xp = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(xp)+uint32(_consts[217])))
	xq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mi = *(*int32)(unsafe.Add(a, uint32(xq)+72))
	if mi == 0 {
		goto fb
	}
	xr = m.T0[mi].(func(*base.Module, int32, int32) int32)(m, c, mh)
	a = m.M
	S = xr
fc:
	if S == 0 {
		nV = g3
		goto bI
	}
	mj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < mj {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = mj + 1
fd:
	xt = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(xt)+uint32(_consts[217])))
	xu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ml = *(*int32)(unsafe.Add(a, uint32(xu)+72))
	if ml == 0 {
		goto fe
	}
	xv = m.T0[ml].(func(*base.Module, int32, int32) int32)(m, e, mk)
	a = m.M
	bY = xv
ff:
	if bY != 0 {
		goto fg
	}
	n0 = 500
	hj = S
	goto eT
fb:
	xs = m.Env.PyObject_GetAttr(m, c, mh)
	a = m.M
	S = xs
	goto fc
bI:
	u = e
	v = nV
	p = b
	w = f
	s = c
	x = h
	F = 500
	y = d
	z = 0
	A = i
	B = g
	C = j
	goto a
fe:
	xw = m.Env.PyObject_GetAttr(m, e, mk)
	a = m.M
	bY = xw
	goto ff
fg:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bY
	xx = m.G1
	xy = *(*int32)(unsafe.Add(a, uint32(xx)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = S
	eD = m.Env.PyObject_VectorcallMethod(m, xy, b+272, int32(-2147483646), int32(0))
	a = m.M
	mm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < mm {
		goto bJ
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = mn
	if mn != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bJ:
	mo = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < mo {
		goto bK
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = mp
	if mp != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bK:
	mq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < mq {
		goto bL
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = mr
	if mr != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bL:
	g4 = 0
	if eD == g4 {
		nV = g4
		goto bI
	}
	ms = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < ms {
		goto bM
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = mt
	if mt != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
bM:
	xz = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(xz)+uint32(_consts[219])))
	xA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mv = *(*int32)(unsafe.Add(a, uint32(xA)+72))
	if mv == 0 {
		goto fh
	}
	xB = m.T0[mv].(func(*base.Module, int32, int32) int32)(m, c, mu)
	a = m.M
	T = xB
fi:
	if T == 0 {
		nU = g4
		goto bN
	}
	mw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < mw {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = mw + 1
fj:
	xD = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(xD)+uint32(_consts[219])))
	xE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	my = *(*int32)(unsafe.Add(a, uint32(xE)+72))
	if my == 0 {
		goto fk
	}
	xF = m.T0[my].(func(*base.Module, int32, int32) int32)(m, e, mx)
	a = m.M
	bZ = xF
fl:
	if bZ != 0 {
		goto fm
	}
	nX = 501
	hi = T
	goto e4
fh:
	xC = m.Env.PyObject_GetAttr(m, c, mu)
	a = m.M
	T = xC
	goto fi
bN:
	u = e
	v = nU
	p = b
	w = f
	s = c
	x = h
	F = 501
	y = d
	z = 0
	A = i
	B = g
	C = j
	goto a
fk:
	xG = m.Env.PyObject_GetAttr(m, e, mx)
	a = m.M
	bZ = xG
	goto fl
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bZ
	xH = m.G1
	xI = *(*int32)(unsafe.Add(a, uint32(xH)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = T
	eE = m.Env.PyObject_VectorcallMethod(m, xI, b+272, int32(-2147483646), int32(0))
	a = m.M
	mz = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < mz {
		goto bO
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = mA
	if mA != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bO:
	mB = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < mB {
		goto bP
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = mC
	if mC != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
bP:
	mD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < mD {
		goto bQ
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = mE
	if mE != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bQ:
	g5 = 0
	if eE == g5 {
		nU = g5
		goto bN
	}
	mF = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < mF {
		goto bR
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = mG
	if mG != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
bR:
	xJ = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(xJ)+uint32(_consts[221])))
	xK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mI = *(*int32)(unsafe.Add(a, uint32(xK)+72))
	if mI == 0 {
		goto fn
	}
	xL = m.T0[mI].(func(*base.Module, int32, int32) int32)(m, c, mH)
	a = m.M
	U = xL
fo:
	if U == 0 {
		nT = g5
		goto bS
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < mJ {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = mJ + 1
fp:
	xN = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(xN)+uint32(_consts[221])))
	xO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	mL = *(*int32)(unsafe.Add(a, uint32(xO)+72))
	if mL == 0 {
		goto fq
	}
	xP = m.T0[mL].(func(*base.Module, int32, int32) int32)(m, e, mK)
	a = m.M
	b0 = xP
fr:
	if b0 != 0 {
		goto fs
	}
	hl = 502
	eM = U
	goto al
fn:
	xM = m.Env.PyObject_GetAttr(m, c, mH)
	a = m.M
	U = xM
	goto fo
bS:
	u = e
	v = nT
	p = b
	w = f
	s = c
	x = h
	F = 502
	y = d
	z = 0
	A = i
	B = g
	C = j
	goto a
fq:
	xQ = m.Env.PyObject_GetAttr(m, e, mK)
	a = m.M
	b0 = xQ
	goto fr
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = b0
	xR = m.G1
	xS = *(*int32)(unsafe.Add(a, uint32(xR)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = U
	eF = m.Env.PyObject_VectorcallMethod(m, xS, b+272, int32(-2147483646), int32(0))
	a = m.M
	mM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < mM {
		goto bT
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = mN
	if mN != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bT:
	mO = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < mO {
		goto bU
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = mP
	if mP != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
bU:
	mQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < mQ {
		goto bV
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = mR
	if mR != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bV:
	if eF == 0 {
		nT = 0
		goto bS
	}
	mS = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < mS {
		goto bW
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = mT
	if mT != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
bW:
	xT = m.G18
	if l2 == xT {
		goto bX
	}
	xU = m.G17
	if l2 == xU {
		goto bX
	}
	xV = m.G5
	if l2 != xV {
		goto ft
	}
bX:
	xW = m.G18
	mW = base.B2i32(l2 == xW)
fu:
	mX = 0
	if mW != 0 {
		goto fv
	}
	bs = 0
	bt = mX
x:
	nH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < nH {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = nH + 1
fw:
	nI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = nI
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = c
	yo = m.G1
	yp = *(*int32)(unsafe.Add(a, uint32(yo)+uint32(_consts[231])))
	eL = m.Env.PyObject_VectorcallMethod(m, yp, b+272, int32(-2147483647), nI)
	a = m.M
	Fn4998(m, c)
	a = m.M
	if eL != 0 {
		goto fx
	}
	u = e
	v = bt
	p = b
	w = f
	s = c
	x = h
	F = 508
	y = d
	z = bs
	A = i
	B = g
	C = j
	goto a
bY:
	u = e
	v = nS
	p = b
	w = f
	s = c
	x = h
	F = 504
	y = d
	z = 0
	A = i
	B = g
	C = j
	goto a
ft:
	mU = 0
	mV = m.Env.PyObject_IsTrue(m, l2)
	a = m.M
	if mV < mU {
		nS = mU
		goto bY
	}
	mW = mV
	goto fu
am:
	hr = t
	hs = hg
	ht = hh
	hu = af
	hv = i
	hw = j
	hx = D
	hy = e
	hz = h
	hA = ag
	goto ak
bZ:
	nO = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < nO {
		goto b0
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = nP
	if nP != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
b0:
	yq = Fn5153(m)
	a = m.M
	if yq != 0 {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = nN
	nQ = m.G1
	if bq != 0 {
		goto fz
	}
	nR = 27635
fA:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = nQ + nR
	yr = m.G9
	ys = *(*int32)(unsafe.Add(a, uint32(yr)))
	yt = m.Env.PyErr_Format(m, ys, nQ+53039, b+208)
	a = m.M
fy:
	cG = ag
	cH = b
	cI = f
	cJ = c
	cK = 505
	cL = d
	cM = i
	cN = g
	cO = j
	cP = 0
	cQ = D
	cR = 0
	cS = bq
	cT = af
	cU = e
	cV = h
	goto n
fv:
	xX = m.G18
	if i == xX {
		goto b1
	}
	xY = m.G17
	if i == xY {
		goto b1
	}
	xZ = m.G5
	if i != xZ {
		goto fB
	}
b1:
	x0 = m.G18
	m0 = base.B2i32(i == x0)
fC:
	m1 = 0
	if m0 == m1 {
		bs = m1
		bt = mX
		goto x
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	x1 = m.G14
	if m2 == x1 {
		goto fD
	}
	x2 = m.G13
	if m2 != x2 {
		goto fE
	}
fD:
	m3 = 0
	m4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < m4 {
		g6 = m3
		eH = m3
		D = i
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = m4 + 1
	m5 = 0
	g6 = m5
	eH = m5
	D = i
b2:
	m8 = 0
	av = g6
	af = m8
	ag = m8
an:
	if eH != 0 {
		goto fF
	}
	x4 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	x5 = m.G14
	m9 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if x4 != x5 {
		goto fG
	}
	if m9 <= av {
		goto y
	}
	x6 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	g7 = *(*int32)(unsafe.Add(a, uint32(x6+av<<2)))
	na = *(*int32)(unsafe.Add(a, uint32(g7)))
	if na < 1073741824 {
		g9 = g7
		nc = na
		goto b3
	}
	ha = g7
b4:
	eI = av + 1
	t = ha
fH:
	nh = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ya = m.G13
	if nh == ya {
		goto fI
	}
	yb = m.G14
	if nh != yb {
		goto fJ
	}
	ni = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if ni != 2 {
		dw = ni
		goto b5
	}
	nj = *(*int32)(unsafe.Add(a, uint32(t)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(nj)))
	nk = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < nk {
		nl = nj
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(eJ))) = nk + 1
	yc = *(*int32)(unsafe.Add(a, uint32(t)+12))
	nl = yc
fK:
	hb = *(*int32)(unsafe.Add(a, uint32(nl)+4))
	nm = *(*int32)(unsafe.Add(a, uint32(hb)))
	if nm <= 1073741823 {
		nt = nm
		he = hb
		nu = eJ
		goto b6
	}
	dx = hb
	dy = eJ
b7:
	nv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < nv {
		aw = dx
		ax = dy
		goto z
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = nw
	if nw == 0 {
		nB = t
		nC = dx
		nD = dy
		goto b8
	}
	aw = dx
	ax = dy
z:
	Fn4998(m, af)
	a = m.M
	Fn4998(m, ag)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(f)+8))
	nE = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < nE {
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = nE + 1
fL:
	yn = m.Env.PyObject_SetAttr(m, br, ax, aw)
	a = m.M
	if yn != -1 {
		goto fM
	}
	hr = br
	hs = 0
	ht = 506
	hu = ax
	hv = i
	hw = j
	hx = D
	hy = e
	hz = h
	hA = aw
	goto ak
fB:
	mY = 0
	mZ = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if mZ < mY {
		nS = mY
		goto bY
	}
	m0 = mZ
	goto fC
fE:
	eG = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if eG == 0 {
		m6 = 0
		u = e
		v = m6
		p = b
		w = f
		s = c
		x = h
		F = 505
		y = d
		z = m6
		A = i
		B = g
		C = j
		goto a
	}
	x3 = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	m7 = *(*int32)(unsafe.Add(a, uint32(x3)+112))
	if m7 != 0 {
		g6 = -1
		eH = m7
		D = eG
		goto b2
	}
	ux = h
	uy = 505
	uz = 0
	uA = i
	uB = g
	uC = j
	uD = eG
	uE = e
	goto ea
y:
	nf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < nf {
		bs = af
		bt = ag
		goto x
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ng
	if ng != 0 {
		bs = af
		bt = ag
		goto x
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	bs = af
	bt = ag
	goto x
fF:
	nd = m.T0[eH].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if nd != 0 {
		eI = av
		t = nd
		goto fH
	}
	ne = m.Env.PyErr_Occurred(m)
	a = m.M
	if ne == 0 {
		goto y
	}
	x7 = m.G25
	x8 = *(*int32)(unsafe.Add(a, uint32(x7)))
	x9 = Fn5044(m, ne, x8)
	a = m.M
	if x9 != 0 {
		goto fN
	}
	fY = b
	fZ = f
	f0 = c
	f1 = h
	f2 = 505
	f3 = d
	f4 = af
	f5 = i
	f6 = g
	f7 = j
	f8 = 0
	f9 = D
	ga = e
	gb = ag
	goto aJ
b3:
	*(*int32)(unsafe.Add(a, uint32(g9))) = nc + 1
	ha = g9
	goto b4
fG:
	if m9 <= av {
		goto y
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(D+16+av<<2)))
	nb = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < nb {
		ha = g8
		goto b4
	}
	g9 = g8
	nc = nb
	goto b3
fN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
b8:
	m.Env.X_Py_Dealloc(m, nB)
	a = m.M
	aw = nC
	ax = nD
	goto z
fO:
	nx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < nx {
		goto b9
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ny
	if ny != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
b9:
	yk = *(*int32)(unsafe.Add(a, uint32(V)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(yk)+112))
	bq = m.T0[hf].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	if bq != 0 {
		goto fP
	}
	nN = 0
	goto bZ
ca:
	hg = 0
	hh = 505
	goto am
fJ:
	V = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if V != 0 {
		goto fO
	}
	goto ca
b6:
	*(*int32)(unsafe.Add(a, uint32(he))) = nt + 1
	dx = he
	dy = nu
	goto b7
fQ:
	eK = *(*int32)(unsafe.Add(a, uint32(t)+16))
	nr = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < nr {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(eK))) = nr + 1
fR:
	hd = *(*int32)(unsafe.Add(a, uint32(t)+20))
	ns = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741824 <= ns {
		dx = hd
		dy = eK
		goto b7
	}
	nt = ns
	he = hd
	nu = eK
	goto b6
b5:
	if dw < 3 {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 2
	yd = m.G1
	ye = m.G9
	yf = *(*int32)(unsafe.Add(a, uint32(ye)))
	yg = m.Env.PyErr_Format(m, yf, yd+124945, b+176)
	a = m.M
	goto ca
fI:
	nn = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if nn == 2 {
		goto fQ
	}
	dw = nn
	goto b5
fS:
	hc = 0
	no = 505
	if dw < hc {
		hg = hc
		hh = no
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dw
	np = m.G1
	if dw == 1 {
		goto fT
	}
	nq = 27635
fU:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = np + nq
	yh = m.G9
	yi = *(*int32)(unsafe.Add(a, uint32(yh)))
	yj = m.Env.PyErr_Format(m, yi, np+53039, b+192)
	a = m.M
	hg = hc
	hh = no
	goto am
fT:
	nq = 125320
	goto fU
fP:
	dz = m.T0[hf].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	if dz == 0 {
		nN = 1
		goto bZ
	}
	yl = m.T0[hf].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	ym = Fn5152(m, yl)
	a = m.M
	if !(0 <= ym) {
		cW = ag
		cX = b
		cY = f
		cZ = c
		c0 = 505
		c1 = d
		c2 = i
		c3 = g
		c4 = j
		c5 = V
		c6 = D
		c7 = dz
		c8 = bq
		c9 = af
		da = e
		db = h
		goto O
	}
	nz = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < nz {
		aw = dz
		ax = bq
		goto z
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = nA
	if nA != 0 {
		aw = dz
		ax = bq
		goto z
	}
	nB = V
	nC = dz
	nD = bq
	goto b8
fM:
	nF = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < nF {
		av = eI
		af = ax
		ag = aw
		goto an
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = nG
	if nG != 0 {
		av = eI
		af = ax
		ag = aw
		goto an
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	av = eI
	af = ax
	ag = aw
	goto an
fx:
	nJ = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < nJ {
		goto cb
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = nK
	if nK != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
cb:
	nL = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(nL <= 1073741823) {
		dc = e
		dd = bt
		jD = b
		en = f
		de = h
		jE = c
		df = d
		dg = bs
		dh = i
		di = g
		dj = j
		goto aC
	}
	nM = nL + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = nM
	vf = e
	vg = b
	vh = f
	jB = c
	vi = h
	vj = c
	vk = d
	vl = bs
	vm = i
	vn = g
	vo = j
	jC = nM
	vp = bt
	goto aE
fz:
	nR = 125320
	goto fA
eD:
	n6 = 125320
	goto eE
d1:
	yB = m.Env.PyObject_GetAttr(m, n, of)
	a = m.M
	ah = yB
	goto d2
d5:
	op = m.G1
	yF = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[13])))
	hp = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[239])))
	yG = *(*int32)(unsafe.Add(a, uint32(hp)+12))
	dA = m.Env.X_PyDict_GetItem_KnownHash(m, yF, hp, yG)
	a = m.M
	if dA == 0 {
		goto fV
	}
	oq = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < oq {
		an = dA
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = oq + 1
	an = dA
cc:
	dB = m.G1
	yM = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[305])))
	yN = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[13])))
	yO = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[87])))
	yP = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[306])))
	hq = 0
	yQ = m.G5
	b1 = Fn5018(m, dB+842496, hq, yP, hq, yO, yN, yM)
	a = m.M
	if b1 != 0 {
		goto ef
	}
	eQ = 0
	hr = an
	hs = eQ
	ht = 475
	hu = eQ
	hv = eQ
	hw = n
	hx = l
	hy = hq
	hz = yQ
	hA = eQ
	goto ak
fV:
	or = m.Env.PyErr_Occurred(m)
	a = m.M
	if or == 0 {
		goto fW
	}
	yH = m.G22
	yI = *(*int32)(unsafe.Add(a, uint32(yH)))
	yJ = m.G5
	yK = m.Env.PyErr_GivenExceptionMatches(m, or, yI)
	a = m.M
	if yK == 0 {
		uv = yJ
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fW:
	yL = m.G5
	os = Fn5023(m, hp)
	a = m.M
	if os == 0 {
		uv = yL
		goto aT
	}
	an = os
	goto cc
eg:
	hC = *(*int32)(unsafe.Add(a, uint32(an)+8))
	hD = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ot = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < ot {
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(hD))) = ot + 1
fX:
	ou = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < ou {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(hC))) = ou + 1
fY:
	ov = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ov {
		goto cd
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ow
	if ow != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
cd:
	b2 = hC
	bu = hD
	ox = 2
	oy = b + 272
	goto eh
ek:
	oM = *(*int32)(unsafe.Add(a, uint32(o)+4))
	yW = m.G13
	if oM == yW {
		goto fZ
	}
	yX = m.G14
	if oM != yX {
		goto f0
	}
	oN = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if oN != 2 {
		dC = oN
		goto ce
	}
	oO = *(*int32)(unsafe.Add(a, uint32(o)+12))
	eR = *(*int32)(unsafe.Add(a, uint32(oO)))
	oP = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < oP {
		oQ = oO
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = oP + 1
	yY = *(*int32)(unsafe.Add(a, uint32(o)+12))
	oQ = yY
f1:
	hF = *(*int32)(unsafe.Add(a, uint32(oQ)+4))
	oR = *(*int32)(unsafe.Add(a, uint32(hF)))
	if oR <= 1073741823 {
		oY = oR
		oZ = eR
		hI = hF
		goto cf
	}
	dD = eR
	dE = hF
cg:
	o0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < o0 {
		dH = dD
		dI = dE
		goto A
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = o1
	if o1 == 0 {
		o7 = dD
		o8 = dE
		o9 = o
		goto ch
	}
	dH = dD
	dI = dE
A:
	ze = m.G5
	pa = *(*int32)(unsafe.Add(a, uint32(ze)))
	if 1073741823 < pa {
		goto ci
	}
	zf = m.G5
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(zf))) = pb
	if pb != 0 {
		goto ci
	}
	zg = m.G5
	m.Env.X_Py_Dealloc(m, zg)
	a = m.M
ci:
	if g == 0 {
		goto ao
	}
	pc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < pc {
		goto ao
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = pd
	if pd != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ao:
	k = dH
	X = dI
	goto d6
ch:
	m.Env.X_Py_Dealloc(m, o9)
	a = m.M
	dH = o7
	dI = o8
	goto A
f0:
	y9 = m.G5
	W = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if W != 0 {
		goto f2
	}
	ef = 471
	eg = g
	eh = n
	ei = l
	ej = o
	ek = 0
	el = y9
	goto l
cf:
	*(*int32)(unsafe.Add(a, uint32(hI))) = oY + 1
	dD = oZ
	dE = hI
	goto cg
f3:
	eS = *(*int32)(unsafe.Add(a, uint32(o)+16))
	oW = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < oW {
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = oW + 1
f4:
	hH = *(*int32)(unsafe.Add(a, uint32(o)+20))
	oX = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741824 <= oX {
		dD = eS
		dE = hH
		goto cg
	}
	oY = oX
	oZ = eS
	hI = hH
	goto cf
ce:
	if dC < 3 {
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	yZ = m.G1
	y0 = m.G9
	y1 = *(*int32)(unsafe.Add(a, uint32(y0)))
	y2 = m.Env.PyErr_Format(m, y1, yZ+124945, b+128)
	a = m.M
	y3 = m.G5
	ef = 471
	eg = g
	eh = n
	ei = l
	ej = o
	ek = 0
	el = y3
	goto l
fZ:
	oS = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if oS == 2 {
		goto f3
	}
	dC = oS
	goto ce
f5:
	hG = 0
	oT = 471
	y4 = m.G5
	if dC < hG {
		ef = oT
		eg = g
		eh = n
		ei = l
		ej = o
		ek = hG
		el = y4
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dC
	oU = m.G1
	if dC == 1 {
		goto f6
	}
	oV = 27635
f7:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = oU + oV
	y5 = m.G9
	y6 = *(*int32)(unsafe.Add(a, uint32(y5)))
	y7 = m.Env.PyErr_Format(m, y6, oU+53039, b+144)
	a = m.M
	y8 = m.G5
	ef = oT
	eg = g
	eh = n
	ei = l
	ej = o
	ek = hG
	el = y8
	goto l
f6:
	oV = 125320
	goto f7
f2:
	o2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < o2 {
		goto cj
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = o3
	if o3 != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
cj:
	za = *(*int32)(unsafe.Add(a, uint32(W)+4))
	hJ = *(*int32)(unsafe.Add(a, uint32(za)+112))
	bw = m.T0[hJ].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	if bw == 0 {
		up = 0
		goto aU
	}
	dF = m.T0[hJ].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	if dF == 0 {
		up = 1
		goto aU
	}
	o4 = 0
	zb = m.T0[hJ].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	zc = Fn5152(m, zb)
	a = m.M
	zd = m.G5
	if !(o4 <= zc) {
		dG = 0
		bj = bw
		cs = dG
		ct = 471
		cu = d
		cv = dG
		cw = g
		cx = dG
		cy = n
		cz = dF
		cA = l
		cB = W
		cC = dG
		cD = o4
		cE = zd
		cF = dG
		goto k
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < o5 {
		dH = bw
		dI = dF
		goto A
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = o6
	if o6 != 0 {
		dH = bw
		dI = dF
		goto A
	}
	o7 = bw
	o8 = dF
	o9 = W
	goto ch
d7:
	zk = m.Env.PyObject_GetAttr(m, c, pe)
	a = m.M
	r = zk
	goto d8
d9:
	pg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < pg {
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = pg + 1
f8:
	ph = 478
	eT = 0
	aD = m.Env.PyDict_New(m)
	a = m.M
	if aD == 0 {
		b3 = 0
		bj = r
		cs = b3
		ct = ph
		cu = d
		cv = b3
		cw = X
		cx = b3
		cy = n
		cz = r
		cA = l
		cB = b3
		cC = b3
		cD = eT
		cE = k
		cF = b3
		goto k
	}
	pi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = pi
	zl = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(zl)+uint32(_consts[209])))
	zm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	pk = *(*int32)(unsafe.Add(a, uint32(zm)+72))
	if pk == pi {
		goto f9
	}
	zn = m.T0[pk].(func(*base.Module, int32, int32) int32)(m, k, pj)
	a = m.M
	E = zn
ga:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = E
	if E == 0 {
		fs = eT
		goto p
	}
	zp = m.G5
	if E != zp {
		goto gb
	}
	pl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = pl + 20102
	zq = m.G4
	zr = *(*int32)(unsafe.Add(a, uint32(zq)))
	zs = m.Env.PyErr_Format(m, zr, pl+125025, b+16)
	a = m.M
	fs = eT
	goto p
f9:
	zo = m.Env.PyObject_GetAttr(m, k, pj)
	a = m.M
	E = zo
	goto ga
gb:
	hK = *(*int32)(unsafe.Add(a, uint32(E)+4))
	zt = m.G16
	zu = m.G1
	if hK == zt {
		goto gc
	}
	pm = *(*int32)(unsafe.Add(a, uint32(zu)+uint32(_consts[307])))
	pn = m.G35
	zv = base.B2i32(hK == pn)
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = zv
	if hK == pn {
		goto ck
	}
	po = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = po
	if pm == po {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = E
	aE = m.Env.PyObject_VectorcallMethod(m, pm, b+272, int32(-2147483647), int32(0))
	a = m.M
	if aE != 0 {
		goto ge
	}
	pp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = pp
	fs = pp
	goto p
ap:
	pw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < pw {
		goto cl
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = px
	if px != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
cl:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = eU
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = eU
	zA = *(*int32)(unsafe.Add(a, uint32(b)+296))
	hO = zA
	by = eU
	bz = eU
gf:
	zB = *(*int32)(unsafe.Add(a, uint32(b)+312))
	zC = Fn5154(m, bx, zB, b+316, b+300, b+304, hN)
	a = m.M
	switch zC + 1 {
	case 0:
		uj = hO
		ec = by
		ed = bz
		goto aW
	case 1:
		goto gg
	default:
	}
	hP = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if by == 0 {
		goto aq
	}
	py = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < py {
		goto aq
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = pz
	if pz != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aq:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if bz == 0 {
		goto ar
	}
	pA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < pA {
		goto ar
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = pB
	if pB != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ay
	pC = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < pC {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = pC + 1
gh:
	pD = 0
	dJ = Fn5155(m, d)
	a = m.M
	if dJ == pD {
		goto ac
	}
	zD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = zD
	zE = m.G1
	zF = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ay
	b5 = m.Env.PyObject_VectorcallMethod(m, zF, b+272, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = b5
	pE = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < pE {
		goto cm
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = pF
	if pF != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	pG = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < pG {
		goto cn
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = pH
	if pH != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
cn:
	if b5 == 0 {
		goto ac
	}
	zG = m.Env.PyDict_SetItem(m, aD, hP, b5)
	a = m.M
	if zG != 0 {
		goto ac
	}
	pI = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < pI {
		goto co
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = pJ
	if pJ != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
co:
	pK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = pK
	hO = pK
	by = hP
	bz = ay
	goto gf
j:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aF
	if aF == 0 {
		fs = eT
		goto p
	}
	bx = aF
	hN = b4
	goto ap
gd:
	zz = m.Env.PyObject_GetIter(m, E)
	a = m.M
	aF = zz
	b4 = 0
	goto j
ge:
	ps = 0
	pt = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	zx = m.G13
	if pt != zx {
		goto gi
	}
	bx = aE
	hN = ps
	goto ap
ck:
	zw = m.Env.PyDict_Size(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = zw
	pq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < pq {
		aF = E
		b4 = 1
		goto j
	}
	pr = 1
	*(*int32)(unsafe.Add(a, uint32(E))) = pq + pr
	aF = E
	b4 = pr
	goto j
gc:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 1
	goto ck
gi:
	zy = m.G14
	if pt == zy {
		bx = aE
		hN = ps
		goto ap
	}
	hL = m.Env.PyObject_GetIter(m, aE)
	a = m.M
	hM = 0
	pu = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < pu {
		aF = hL
		b4 = hM
		goto j
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = pv
	if pv != 0 {
		aF = hL
		b4 = hM
		goto j
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	aF = hL
	b4 = hM
	goto j
gg:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hO
	pL = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < pL {
		goto cp
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = pM
	if pM != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
cp:
	Fn4998(m, by)
	a = m.M
	Fn4998(m, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aD
	zH = m.G1
	zI = *(*int32)(unsafe.Add(a, uint32(zH)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = r
	eV = m.Env.PyObject_VectorcallMethod(m, zI, b+272, int32(-2147483646), int32(0))
	a = m.M
	pN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < pN {
		goto cq
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = pO
	if pO != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
cq:
	pP = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < pP {
		goto cr
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = pQ
	if pQ != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
cr:
	pR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < pR {
		goto cs
	}
	pS = pR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = pS
	if pS != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
cs:
	pT = 0
	if eV == 0 {
		ea = 478
		eb = pT
		goto m
	}
	pU = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < pU {
		goto ct
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = pV
	if pV != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
ct:
	zJ = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(zJ)+uint32(_consts[211])))
	zK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pX = *(*int32)(unsafe.Add(a, uint32(zK)+72))
	if pX == 0 {
		goto gj
	}
	zL = m.T0[pX].(func(*base.Module, int32, int32) int32)(m, c, pW)
	a = m.M
	Y = zL
gk:
	pY = 479
	if Y == 0 {
		ea = pY
		eb = pT
		goto m
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < pZ {
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = pZ + 1
gl:
	p0 = 0
	bA = m.Env.PyDict_New(m)
	a = m.M
	if bA == p0 {
		goto q
	}
	p1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = p1
	zN = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[211])))
	zO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	p3 = *(*int32)(unsafe.Add(a, uint32(zO)+72))
	if p3 == p1 {
		goto gm
	}
	zP = m.T0[p3].(func(*base.Module, int32, int32) int32)(m, k, p2)
	a = m.M
	aG = zP
gn:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aG
	if aG == 0 {
		goto q
	}
	zR = m.G5
	if aG != zR {
		goto gp
	}
	p4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p4 + 20102
	zS = m.G4
	zT = *(*int32)(unsafe.Add(a, uint32(zS)))
	zU = m.Env.PyErr_Format(m, zT, p4+125025, b+32)
	a = m.M
	goto q
gj:
	zM = m.Env.PyObject_GetAttr(m, c, pW)
	a = m.M
	Y = zM
	goto gk
gm:
	zQ = m.Env.PyObject_GetAttr(m, k, p2)
	a = m.M
	aG = zQ
	goto gn
gp:
	zV = m.G1
	zW = *(*int32)(unsafe.Add(a, uint32(zV)+uint32(_consts[307])))
	bB = Fn5156(m, aG, zW, b+316, b+308)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bB
	if bB == 0 {
		goto q
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < p5 {
		goto cu
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = p6
	if p6 != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
cu:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = eW
	zX = *(*int32)(unsafe.Add(a, uint32(b)+300))
	zY = *(*int32)(unsafe.Add(a, uint32(b)+308))
	bC = eW
	bD = eW
	hQ = zX
gq:
	zZ = *(*int32)(unsafe.Add(a, uint32(b)+316))
	z0 = Fn5154(m, bB, zZ, b+312, b+296, b+304, zY)
	a = m.M
	switch z0 + 1 {
	case 0:
		t6 = bC
		t7 = bD
		t8 = hQ
		goto a0
	case 1:
		goto gr
	default:
	}
	hR = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if bC == 0 {
		goto as
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < p7 {
		goto as
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = p8
	if p8 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
as:
	az = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if bD == 0 {
		goto at
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < p9 {
		goto at
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = qa
	if qa != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = az
	qb = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < qb {
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = qb + 1
gs:
	qc = 0
	dK = Fn5155(m, d)
	a = m.M
	if dK == qc {
		goto ad
	}
	z1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dK
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = z1
	z2 = m.G1
	z3 = *(*int32)(unsafe.Add(a, uint32(z2)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = az
	b6 = m.Env.PyObject_VectorcallMethod(m, z3, b+272, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = b6
	qd = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < qd {
		goto cv
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = qe
	if qe != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	qf = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < qf {
		goto cw
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = qg
	if qg != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
cw:
	if b6 == 0 {
		goto ad
	}
	z4 = m.Env.PyDict_SetItem(m, bA, hR, b6)
	a = m.M
	if z4 != 0 {
		goto ad
	}
	qh = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < qh {
		goto cx
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = qi
	if qi != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
cx:
	qj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = qj
	bC = hR
	bD = az
	hQ = qj
	goto gq
gr:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = hQ
	qk = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < qk {
		goto cy
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = ql
	if ql != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
cy:
	Fn4998(m, bC)
	a = m.M
	Fn4998(m, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bA
	z5 = m.G1
	z6 = *(*int32)(unsafe.Add(a, uint32(z5)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = Y
	eX = m.Env.PyObject_VectorcallMethod(m, z6, b+272, int32(-2147483646), int32(0))
	a = m.M
	qm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < qm {
		goto cz
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = qn
	if qn != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
cz:
	qo = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < qo {
		goto cA
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = qp
	if qp != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
cA:
	qq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < qq {
		goto cB
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = qr
	if qr != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
cB:
	hS = 0
	if eX == hS {
		a6 = pY
		a7 = hS
		goto b
	}
	qs = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < qs {
		goto cC
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = qt
	if qt != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
cC:
	z7 = m.G1
	qu = *(*int32)(unsafe.Add(a, uint32(z7)+uint32(_consts[213])))
	z8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qv = *(*int32)(unsafe.Add(a, uint32(z8)+72))
	if qv == 0 {
		goto gt
	}
	z9 = m.T0[qv].(func(*base.Module, int32, int32) int32)(m, c, qu)
	a = m.M
	Z = z9
gu:
	qw = 482
	if Z == 0 {
		a6 = qw
		a7 = hS
		goto b
	}
	qx = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < qx {
		goto gv
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = qx + 1
gv:
	qy = 0
	aH = m.Env.PyDict_New(m)
	a = m.M
	if aH == qy {
		goto r
	}
	qz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = qz
	Ab = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(Ab)+uint32(_consts[213])))
	Ac = *(*int32)(unsafe.Add(a, uint32(k)+4))
	qB = *(*int32)(unsafe.Add(a, uint32(Ac)+72))
	if qB == qz {
		goto gw
	}
	Ad = m.T0[qB].(func(*base.Module, int32, int32) int32)(m, k, qA)
	a = m.M
	aI = Ad
gx:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aI
	if aI == 0 {
		goto r
	}
	Af = m.G5
	if aI != Af {
		goto gy
	}
	qC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qC + 20102
	Ag = m.G4
	Ah = *(*int32)(unsafe.Add(a, uint32(Ag)))
	Ai = m.Env.PyErr_Format(m, Ah, qC+125025, b+48)
	a = m.M
	goto r
gt:
	Aa = m.Env.PyObject_GetAttr(m, c, qu)
	a = m.M
	Z = Aa
	goto gu
gw:
	Ae = m.Env.PyObject_GetAttr(m, k, qA)
	a = m.M
	aI = Ae
	goto gx
gy:
	Aj = m.G1
	Ak = *(*int32)(unsafe.Add(a, uint32(Aj)+uint32(_consts[307])))
	aJ = Fn5156(m, aI, Ak, b+312, b+308)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aJ
	if aJ == 0 {
		goto r
	}
	qD = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < qD {
		goto cD
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = qE
	if qE != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
cD:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aK
	qF = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Al = *(*int32)(unsafe.Add(a, uint32(b)+312))
	qG = *(*int32)(unsafe.Add(a, uint32(b)+308))
	Am = Fn5154(m, aJ, Al, b+316, b+300, b+304, qG)
	a = m.M
	switch Am + 1 {
	case 0:
		iY = qF
		iZ = aK
		i0 = aK
		goto ae
	case 1:
		qT = aK
		qU = qF
		qV = aK
		goto cE
	default:
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+300))
	hT = 0
	Fn4998(m, hT)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(b)+304))
	Fn4998(m, hT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = hT
	qH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < qH {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = qH + 1
gz:
	eY = 0
	dL = Fn5155(m, d)
	a = m.M
	if dL == eY {
		co = ai
		cp = eY
		cq = bE
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ai
	An = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = An
	Ao = m.G1
	Ap = *(*int32)(unsafe.Add(a, uint32(Ao)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dL
	qI = 0
	b7 = m.Env.PyObject_VectorcallMethod(m, Ap, b+272, int32(-2147483645), qI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = b7
	Fn4998(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = qI
	qJ = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < qJ {
		goto cF
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = qK
	if qK != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
cF:
	if b7 == 0 {
		co = ai
		cp = eY
		cq = bE
		goto e
	}
	Aq = m.Env.PyDict_SetItem(m, aH, bE, b7)
	a = m.M
	if Aq != 0 {
		co = ai
		cp = eY
		cq = bE
		goto e
	}
	qL = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < qL {
		goto gA
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = qM
	if qM != 0 {
		goto gB
	}
	hU = 0
	hV = ai
	hW = bE
cG:
	eZ = ai
	e0 = hU
	dM = hV
	e1 = bE
	dN = hW
	e2 = b7
au:
	switch e0 {
	case 0:
		goto gC
	case 1:
		goto gD
	default:
	}
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = dO
	Ar = *(*int32)(unsafe.Add(a, uint32(b)+312))
	As = Fn5154(m, aJ, Ar, b+316, b+300, b+304, qG)
	a = m.M
	switch As + 1 {
	case 0:
		iY = dO
		iZ = dM
		i0 = dN
		goto ae
	case 1:
		goto gE
	default:
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Fn4998(m, dN)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+304))
	Fn4998(m, dM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	qN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < qN {
		goto gF
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = qN + 1
gF:
	dP = Fn5155(m, d)
	a = m.M
	if dP == 0 {
		co = G
		cp = dO
		cq = ao
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = G
	At = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = At
	Au = m.G1
	Av = *(*int32)(unsafe.Add(a, uint32(Au)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dP
	qO = 0
	aL = m.Env.PyObject_VectorcallMethod(m, Av, b+272, int32(-2147483645), qO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aL
	Fn4998(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = qO
	qP = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < qP {
		goto cH
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = qQ
	if qQ != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
cH:
	if aL == 0 {
		co = G
		cp = dO
		cq = ao
		goto e
	}
	Aw = m.Env.PyDict_SetItem(m, aH, ao, aL)
	a = m.M
	if Aw != 0 {
		co = G
		cp = dO
		cq = ao
		goto e
	}
	qR = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < qR {
		hX = G
		hY = G
		hZ = ao
		h0 = ao
		h1 = aL
		goto cI
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = qS
	if qS == 0 {
		goto gG
	}
	hX = G
	hY = G
	hZ = ao
	h0 = ao
	h1 = aL
cI:
	eZ = hX
	e0 = 2
	dM = hY
	e1 = hZ
	dN = h0
	e2 = h1
	goto au
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = qU
	qW = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < qW {
		goto cJ
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = qX
	if qX != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
cJ:
	Fn4998(m, qT)
	a = m.M
	Fn4998(m, qV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aH
	Ax = m.G1
	Ay = *(*int32)(unsafe.Add(a, uint32(Ax)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = Z
	e3 = m.Env.PyObject_VectorcallMethod(m, Ay, b+272, int32(-2147483646), int32(0))
	a = m.M
	qY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < qY {
		goto cK
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = qZ
	if qZ != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
cK:
	q0 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < q0 {
		goto cL
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = q1
	if q1 != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
cL:
	q2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < q2 {
		goto cM
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = q3
	if q3 != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
cM:
	h2 = 0
	if e3 == h2 {
		a6 = qw
		a7 = h2
		goto b
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < q4 {
		goto cN
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = q5
	if q5 != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
cN:
	Az = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(Az)+uint32(_consts[215])))
	AA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q7 = *(*int32)(unsafe.Add(a, uint32(AA)+72))
	if q7 == 0 {
		goto gH
	}
	AB = m.T0[q7].(func(*base.Module, int32, int32) int32)(m, c, q6)
	a = m.M
	aa = AB
gI:
	q8 = 483
	if aa == 0 {
		a6 = q8
		a7 = h2
		goto b
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < q9 {
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = q9 + 1
gJ:
	ra = 0
	aM = m.Env.PyDict_New(m)
	a = m.M
	if aM == ra {
		goto s
	}
	rb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = rb
	AD = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(AD)+uint32(_consts[215])))
	AE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	rd = *(*int32)(unsafe.Add(a, uint32(AE)+72))
	if rd == rb {
		goto gK
	}
	AF = m.T0[rd].(func(*base.Module, int32, int32) int32)(m, k, rc)
	a = m.M
	aN = AF
gL:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aN
	if aN == 0 {
		goto s
	}
	AH = m.G5
	if aN != AH {
		goto gM
	}
	re = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = re + 20102
	AI = m.G4
	AJ = *(*int32)(unsafe.Add(a, uint32(AI)))
	AK = m.Env.PyErr_Format(m, AJ, re+125025, b+64)
	a = m.M
	goto s
gA:
	hU = 1
	hV = aK
	hW = aK
	goto cG
gB:
	hU = 2
	hV = ai
	hW = bE
	goto cG
gG:
	eZ = G
	e0 = 0
	dM = G
	e1 = ao
	dN = ao
	e2 = aL
	goto au
gE:
	qT = dN
	qU = 0
	qV = dM
	goto cE
gD:
	hX = eZ
	hY = eZ
	hZ = e1
	h0 = e1
	h1 = e2
	goto cI
gC:
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
	e0 = 1
	goto au
gH:
	AC = m.Env.PyObject_GetAttr(m, c, q6)
	a = m.M
	aa = AC
	goto gI
gK:
	AG = m.Env.PyObject_GetAttr(m, k, rc)
	a = m.M
	aN = AG
	goto gL
gM:
	AL = m.G1
	AM = *(*int32)(unsafe.Add(a, uint32(AL)+uint32(_consts[307])))
	aO = Fn5156(m, aN, AM, b+316, b+308)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aO
	if aO == 0 {
		goto s
	}
	rf = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < rf {
		goto cO
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = rg
	if rg != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
cO:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aP
	rh = *(*int32)(unsafe.Add(a, uint32(b)+300))
	AN = *(*int32)(unsafe.Add(a, uint32(b)+316))
	ri = *(*int32)(unsafe.Add(a, uint32(b)+308))
	AO = Fn5154(m, aO, AN, b+312, b+296, b+304, ri)
	a = m.M
	switch AO + 1 {
	case 0:
		iT = rh
		iU = aP
		iV = aP
		goto af
	case 1:
		rv = aP
		rw = rh
		rx = aP
		goto cP
	default:
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+296))
	h3 = 0
	Fn4998(m, h3)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)+304))
	Fn4998(m, h3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = h3
	rj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < rj {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = rj + 1
gN:
	e4 = 0
	dQ = Fn5155(m, d)
	a = m.M
	if dQ == e4 {
		cl = aj
		cm = e4
		cn = bF
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aj
	AP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = AP
	AQ = m.G1
	AR = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dQ
	rk = 0
	b8 = m.Env.PyObject_VectorcallMethod(m, AR, b+272, int32(-2147483645), rk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = b8
	Fn4998(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = rk
	rl = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < rl {
		goto cQ
	}
	rm = rl + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = rm
	if rm != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
cQ:
	if b8 == 0 {
		cl = aj
		cm = e4
		cn = bF
		goto f
	}
	AS = m.Env.PyDict_SetItem(m, aM, bF, b8)
	a = m.M
	if AS != 0 {
		cl = aj
		cm = e4
		cn = bF
		goto f
	}
	rn = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < rn {
		goto gO
	}
	ro = rn + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = ro
	if ro != 0 {
		goto gP
	}
	h4 = 0
	h5 = bF
	h6 = aj
cR:
	e5 = aj
	e6 = h4
	e7 = b8
	e8 = bF
	dR = h5
	dS = h6
av:
	switch e6 {
	case 0:
		goto gQ
	case 1:
		goto gR
	default:
	}
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = dT
	AT = *(*int32)(unsafe.Add(a, uint32(b)+316))
	AU = Fn5154(m, aO, AT, b+312, b+296, b+304, ri)
	a = m.M
	switch AU + 1 {
	case 0:
		iT = dT
		iU = dR
		iV = dS
		goto af
	case 1:
		goto gS
	default:
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn4998(m, dR)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+304))
	Fn4998(m, dS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	rp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < rp {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = rp + 1
gT:
	dU = Fn5155(m, d)
	a = m.M
	if dU == 0 {
		cl = H
		cm = dT
		cn = ap
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = H
	AV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = AV
	AW = m.G1
	AX = *(*int32)(unsafe.Add(a, uint32(AW)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dU
	rq = 0
	aQ = m.Env.PyObject_VectorcallMethod(m, AX, b+272, int32(-2147483645), rq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aQ
	Fn4998(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = rq
	rr = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < rr {
		goto cS
	}
	rs = rr + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = rs
	if rs != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
cS:
	if aQ == 0 {
		cl = H
		cm = dT
		cn = ap
		goto f
	}
	AY = m.Env.PyDict_SetItem(m, aM, ap, aQ)
	a = m.M
	if AY != 0 {
		cl = H
		cm = dT
		cn = ap
		goto f
	}
	rt = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < rt {
		h7 = H
		h8 = aQ
		h9 = ap
		ia = ap
		ib = H
		goto cT
	}
	ru = rt + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ru
	if ru == 0 {
		goto gU
	}
	h7 = H
	h8 = aQ
	h9 = ap
	ia = ap
	ib = H
cT:
	e5 = h7
	e6 = 2
	e7 = h8
	e8 = h9
	dR = ia
	dS = ib
	goto av
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = rw
	ry = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ry {
		goto cU
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = rz
	if rz != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
cU:
	Fn4998(m, rv)
	a = m.M
	Fn4998(m, rx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aM
	AZ = m.G1
	A0 = *(*int32)(unsafe.Add(a, uint32(AZ)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aa
	e9 = m.Env.PyObject_VectorcallMethod(m, A0, b+272, int32(-2147483646), int32(0))
	a = m.M
	rA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < rA {
		goto cV
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = rB
	if rB != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
cV:
	rC = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < rC {
		goto cW
	}
	rD = rC + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = rD
	if rD != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
cW:
	rE = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < rE {
		goto cX
	}
	rF = rE + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = rF
	if rF != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
cX:
	ic = 0
	if e9 == ic {
		ea = q8
		eb = ic
		goto m
	}
	rG = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < rG {
		goto cY
	}
	rH = rG + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = rH
	if rH != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
cY:
	A1 = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(A1)+uint32(_consts[217])))
	A2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	rJ = *(*int32)(unsafe.Add(a, uint32(A2)+72))
	if rJ == 0 {
		goto gV
	}
	A3 = m.T0[rJ].(func(*base.Module, int32, int32) int32)(m, c, rI)
	a = m.M
	ab = A3
gW:
	rK = 486
	if ab == 0 {
		ea = rK
		eb = ic
		goto m
	}
	rL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < rL {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = rL + 1
gX:
	rM = 0
	aR = m.Env.PyDict_New(m)
	a = m.M
	if aR == rM {
		goto t
	}
	rN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = rN
	A5 = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(A5)+uint32(_consts[217])))
	A6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	rP = *(*int32)(unsafe.Add(a, uint32(A6)+72))
	if rP == rN {
		goto gY
	}
	A7 = m.T0[rP].(func(*base.Module, int32, int32) int32)(m, k, rO)
	a = m.M
	aS = A7
gZ:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aS
	if aS == 0 {
		goto t
	}
	A9 = m.G5
	if aS != A9 {
		goto g0
	}
	rQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = rQ + 20102
	Ba = m.G4
	Bb = *(*int32)(unsafe.Add(a, uint32(Ba)))
	Bc = m.Env.PyErr_Format(m, Bb, rQ+125025, b+80)
	a = m.M
	goto t
gO:
	h4 = 1
	h5 = aP
	h6 = aP
	goto cR
gP:
	h4 = 2
	h5 = bF
	h6 = aj
	goto cR
gU:
	e5 = H
	e6 = 0
	e7 = aQ
	e8 = ap
	dR = ap
	dS = H
	goto av
gS:
	rv = dR
	rw = 0
	rx = dS
	goto cP
gR:
	h7 = e5
	h8 = e7
	h9 = e8
	ia = e8
	ib = e5
	goto cT
gQ:
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
	e6 = 1
	goto av
gV:
	A4 = m.Env.PyObject_GetAttr(m, c, rI)
	a = m.M
	ab = A4
	goto gW
gY:
	A8 = m.Env.PyObject_GetAttr(m, k, rO)
	a = m.M
	aS = A8
	goto gZ
g0:
	Bd = m.G1
	Be = *(*int32)(unsafe.Add(a, uint32(Bd)+uint32(_consts[307])))
	aT = Fn5156(m, aS, Be, b+312, b+308)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aT
	if aT == 0 {
		goto t
	}
	rR = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < rR {
		goto cZ
	}
	rS = rR + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = rS
	if rS != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
cZ:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aU
	rT = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Bf = *(*int32)(unsafe.Add(a, uint32(b)+312))
	rU = *(*int32)(unsafe.Add(a, uint32(b)+308))
	Bg = Fn5154(m, aT, Bf, b+316, b+300, b+304, rU)
	a = m.M
	switch Bg + 1 {
	case 0:
		iP = rT
		iQ = aU
		iR = aU
		goto ag
	case 1:
		r7 = aU
		r8 = rT
		r9 = aU
		goto c0
	default:
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+300))
	id = 0
	Fn4998(m, id)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+304))
	Fn4998(m, id)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = id
	rV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < rV {
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = rV + 1
g1:
	fa = 0
	dV = Fn5155(m, d)
	a = m.M
	if dV == fa {
		ci = ak
		cj = fa
		ck = bG
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ak
	Bh = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = Bh
	Bi = m.G1
	Bj = *(*int32)(unsafe.Add(a, uint32(Bi)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dV
	rW = 0
	b9 = m.Env.PyObject_VectorcallMethod(m, Bj, b+272, int32(-2147483645), rW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = b9
	Fn4998(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = rW
	rX = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < rX {
		goto c1
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = rY
	if rY != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
c1:
	if b9 == 0 {
		ci = ak
		cj = fa
		ck = bG
		goto g
	}
	Bk = m.Env.PyDict_SetItem(m, aR, bG, b9)
	a = m.M
	if Bk != 0 {
		ci = ak
		cj = fa
		ck = bG
		goto g
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < rZ {
		goto g2
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = r0
	if r0 != 0 {
		goto g3
	}
	ie = 0
	ig = bG
	ih = ak
c2:
	fb = ak
	fc = ie
	fd = b9
	fe = bG
	dW = ig
	dX = ih
aw:
	switch fc {
	case 0:
		goto g4
	case 1:
		goto g5
	default:
	}
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = dY
	Bl = *(*int32)(unsafe.Add(a, uint32(b)+312))
	Bm = Fn5154(m, aT, Bl, b+316, b+300, b+304, rU)
	a = m.M
	switch Bm + 1 {
	case 0:
		iP = dY
		iQ = dW
		iR = dX
		goto ag
	case 1:
		goto g6
	default:
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Fn4998(m, dW)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+304))
	Fn4998(m, dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	r1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < r1 {
		goto g7
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = r1 + 1
g7:
	dZ = Fn5155(m, d)
	a = m.M
	if dZ == 0 {
		ci = I
		cj = dY
		ck = aq
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = I
	Bn = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = Bn
	Bo = m.G1
	Bp = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dZ
	r2 = 0
	aV = m.Env.PyObject_VectorcallMethod(m, Bp, b+272, int32(-2147483645), r2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aV
	Fn4998(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = r2
	r3 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < r3 {
		goto c3
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = r4
	if r4 != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
c3:
	if aV == 0 {
		ci = I
		cj = dY
		ck = aq
		goto g
	}
	Bq = m.Env.PyDict_SetItem(m, aR, aq, aV)
	a = m.M
	if Bq != 0 {
		ci = I
		cj = dY
		ck = aq
		goto g
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < r5 {
		ii = I
		ij = aV
		ik = aq
		il = aq
		im = I
		goto c4
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = r6
	if r6 == 0 {
		goto g8
	}
	ii = I
	ij = aV
	ik = aq
	il = aq
	im = I
c4:
	fb = ii
	fc = 2
	fd = ij
	fe = ik
	dW = il
	dX = im
	goto aw
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = r8
	sa = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < sa {
		goto c5
	}
	sb = sa + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = sb
	if sb != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
c5:
	Fn4998(m, r7)
	a = m.M
	Fn4998(m, r9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aR
	Br = m.G1
	Bs = *(*int32)(unsafe.Add(a, uint32(Br)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ab
	ff = m.Env.PyObject_VectorcallMethod(m, Bs, b+272, int32(-2147483646), int32(0))
	a = m.M
	sc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < sc {
		goto c6
	}
	sd = sc + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = sd
	if sd != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
c6:
	se = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < se {
		goto c7
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = sf
	if sf != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
c7:
	sg = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < sg {
		goto c8
	}
	sh = sg + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = sh
	if sh != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
c8:
	in = 0
	if ff == in {
		a6 = rK
		a7 = in
		goto b
	}
	si = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < si {
		goto c9
	}
	sj = si + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = sj
	if sj != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
c9:
	Bt = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(Bt)+uint32(_consts[219])))
	Bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sl = *(*int32)(unsafe.Add(a, uint32(Bu)+72))
	if sl == 0 {
		goto g9
	}
	Bv = m.T0[sl].(func(*base.Module, int32, int32) int32)(m, c, sk)
	a = m.M
	ac = Bv
ha:
	sm = 489
	if ac == 0 {
		a6 = sm
		a7 = in
		goto b
	}
	sn = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < sn {
		goto hb
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = sn + 1
hb:
	so = 0
	aW = m.Env.PyDict_New(m)
	a = m.M
	if aW == so {
		goto u
	}
	sp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = sp
	Bx = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(Bx)+uint32(_consts[219])))
	By = *(*int32)(unsafe.Add(a, uint32(k)+4))
	sr = *(*int32)(unsafe.Add(a, uint32(By)+72))
	if sr == sp {
		goto hc
	}
	Bz = m.T0[sr].(func(*base.Module, int32, int32) int32)(m, k, sq)
	a = m.M
	aX = Bz
hd:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aX
	if aX == 0 {
		goto u
	}
	BB = m.G5
	if aX != BB {
		goto he
	}
	ss = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ss + 20102
	BC = m.G4
	BD = *(*int32)(unsafe.Add(a, uint32(BC)))
	BE = m.Env.PyErr_Format(m, BD, ss+125025, b+96)
	a = m.M
	goto u
g2:
	ie = 1
	ig = aU
	ih = aU
	goto c2
g3:
	ie = 2
	ig = bG
	ih = ak
	goto c2
g8:
	fb = I
	fc = 0
	fd = aV
	fe = aq
	dW = aq
	dX = I
	goto aw
g6:
	r7 = dW
	r8 = 0
	r9 = dX
	goto c0
g5:
	ii = fb
	ij = fd
	ik = fe
	il = fe
	im = fb
	goto c4
g4:
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
	fc = 1
	goto aw
g9:
	Bw = m.Env.PyObject_GetAttr(m, c, sk)
	a = m.M
	ac = Bw
	goto ha
hc:
	BA = m.Env.PyObject_GetAttr(m, k, sq)
	a = m.M
	aX = BA
	goto hd
he:
	BF = m.G1
	BG = *(*int32)(unsafe.Add(a, uint32(BF)+uint32(_consts[307])))
	aY = Fn5156(m, aX, BG, b+316, b+308)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aY
	if aY == 0 {
		goto u
	}
	st = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < st {
		goto da
	}
	su = st + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = su
	if su != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
da:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aZ
	sv = *(*int32)(unsafe.Add(a, uint32(b)+300))
	BH = *(*int32)(unsafe.Add(a, uint32(b)+316))
	sw = *(*int32)(unsafe.Add(a, uint32(b)+308))
	BI = Fn5154(m, aY, BH, b+312, b+296, b+304, sw)
	a = m.M
	switch BI + 1 {
	case 0:
		iL = sv
		iM = aZ
		iN = aZ
		goto ah
	case 1:
		sJ = aZ
		sK = sv
		sL = aZ
		goto db
	default:
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+296))
	io = 0
	Fn4998(m, io)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(b)+304))
	Fn4998(m, io)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = io
	sx = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < sx {
		goto hf
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = sx + 1
hf:
	fg = 0
	d0 = Fn5155(m, d)
	a = m.M
	if d0 == fg {
		cf = al
		cg = fg
		ch = bH
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = al
	BJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = BJ
	BK = m.G1
	BL = *(*int32)(unsafe.Add(a, uint32(BK)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = d0
	sy = 0
	ca = m.Env.PyObject_VectorcallMethod(m, BL, b+272, int32(-2147483645), sy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ca
	Fn4998(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = sy
	sz = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < sz {
		goto dc
	}
	sA = sz + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = sA
	if sA != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
dc:
	if ca == 0 {
		cf = al
		cg = fg
		ch = bH
		goto h
	}
	BM = m.Env.PyDict_SetItem(m, aW, bH, ca)
	a = m.M
	if BM != 0 {
		cf = al
		cg = fg
		ch = bH
		goto h
	}
	sB = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < sB {
		goto hg
	}
	sC = sB + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = sC
	if sC != 0 {
		goto hh
	}
	ip = 0
	iq = al
	ir = bH
dd:
	fh = al
	fi = ip
	d1 = iq
	fj = bH
	d2 = ir
	fk = ca
ax:
	switch fi {
	case 0:
		goto hi
	case 1:
		goto hj
	default:
	}
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = d3
	BN = *(*int32)(unsafe.Add(a, uint32(b)+316))
	BO = Fn5154(m, aY, BN, b+312, b+296, b+304, sw)
	a = m.M
	switch BO + 1 {
	case 0:
		iL = d3
		iM = d1
		iN = d2
		goto ah
	case 1:
		goto hk
	default:
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn4998(m, d2)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+304))
	Fn4998(m, d1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	sD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < sD {
		goto hl
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = sD + 1
hl:
	d4 = Fn5155(m, d)
	a = m.M
	if d4 == 0 {
		cf = J
		cg = d3
		ch = ar
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = J
	BP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = BP
	BQ = m.G1
	BR = *(*int32)(unsafe.Add(a, uint32(BQ)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = d4
	sE = 0
	a0 = m.Env.PyObject_VectorcallMethod(m, BR, b+272, int32(-2147483645), sE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = a0
	Fn4998(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = sE
	sF = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < sF {
		goto de
	}
	sG = sF + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = sG
	if sG != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
de:
	if a0 == 0 {
		cf = J
		cg = d3
		ch = ar
		goto h
	}
	BS = m.Env.PyDict_SetItem(m, aW, ar, a0)
	a = m.M
	if BS != 0 {
		cf = J
		cg = d3
		ch = ar
		goto h
	}
	sH = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < sH {
		is = J
		it = J
		iu = ar
		iv = ar
		iw = a0
		goto df
	}
	sI = sH + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = sI
	if sI == 0 {
		goto hm
	}
	is = J
	it = J
	iu = ar
	iv = ar
	iw = a0
df:
	fh = is
	fi = 2
	d1 = it
	fj = iu
	d2 = iv
	fk = iw
	goto ax
db:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = sK
	sM = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < sM {
		goto dg
	}
	sN = sM + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = sN
	if sN != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
dg:
	Fn4998(m, sJ)
	a = m.M
	Fn4998(m, sL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aW
	BT = m.G1
	BU = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ac
	fl = m.Env.PyObject_VectorcallMethod(m, BU, b+272, int32(-2147483646), int32(0))
	a = m.M
	sO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < sO {
		goto dh
	}
	sP = sO + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = sP
	if sP != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
dh:
	sQ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < sQ {
		goto di
	}
	sR = sQ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = sR
	if sR != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
di:
	sS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < sS {
		goto dj
	}
	sT = sS + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = sT
	if sT != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
dj:
	ix = 0
	if fl == ix {
		a6 = sm
		a7 = ix
		goto b
	}
	sU = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < sU {
		goto dk
	}
	sV = sU + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = sV
	if sV != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
dk:
	BV = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(BV)+uint32(_consts[221])))
	BW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sX = *(*int32)(unsafe.Add(a, uint32(BW)+72))
	if sX == 0 {
		goto hn
	}
	BX = m.T0[sX].(func(*base.Module, int32, int32) int32)(m, c, sW)
	a = m.M
	ad = BX
ho:
	sY = 492
	if ad == 0 {
		a6 = sY
		a7 = ix
		goto b
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < sZ {
		goto hp
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = sZ + 1
hp:
	s0 = 0
	a1 = m.Env.PyDict_New(m)
	a = m.M
	if a1 == s0 {
		goto v
	}
	s1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = s1
	BZ = m.G1
	s2 = *(*int32)(unsafe.Add(a, uint32(BZ)+uint32(_consts[221])))
	B0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	s3 = *(*int32)(unsafe.Add(a, uint32(B0)+72))
	if s3 == s1 {
		goto hq
	}
	B1 = m.T0[s3].(func(*base.Module, int32, int32) int32)(m, k, s2)
	a = m.M
	a2 = B1
hr:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = a2
	if a2 == 0 {
		goto v
	}
	B3 = m.G5
	if a2 != B3 {
		goto hs
	}
	s4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s4 + 20102
	B4 = m.G4
	B5 = *(*int32)(unsafe.Add(a, uint32(B4)))
	B6 = m.Env.PyErr_Format(m, B5, s4+125025, b+112)
	a = m.M
	goto v
hg:
	ip = 1
	iq = aZ
	ir = aZ
	goto dd
hh:
	ip = 2
	iq = al
	ir = bH
	goto dd
hm:
	fh = J
	fi = 0
	d1 = J
	fj = ar
	d2 = ar
	fk = a0
	goto ax
hk:
	sJ = d2
	sK = 0
	sL = d1
	goto db
hj:
	is = fh
	it = fh
	iu = fj
	iv = fj
	iw = fk
	goto df
hi:
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
	fi = 1
	goto ax
hn:
	BY = m.Env.PyObject_GetAttr(m, c, sW)
	a = m.M
	ad = BY
	goto ho
hq:
	B2 = m.Env.PyObject_GetAttr(m, k, s2)
	a = m.M
	a2 = B2
	goto hr
hs:
	B7 = m.G1
	B8 = *(*int32)(unsafe.Add(a, uint32(B7)+uint32(_consts[307])))
	a3 = Fn5156(m, a2, B8, b+312, b+308)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = a3
	if a3 == 0 {
		goto v
	}
	s5 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < s5 {
		goto dl
	}
	s6 = s5 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = s6
	if s6 != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
dl:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = a4
	s7 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	B9 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	s8 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	Ca = Fn5154(m, a3, B9, b+316, b+300, b+304, s8)
	a = m.M
	switch Ca + 1 {
	case 0:
		iH = s7
		iI = a4
		iJ = a4
		goto ai
	case 1:
		tl = a4
		tm = s7
		tn = a4
		goto dm
	default:
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+300))
	iy = 0
	Fn4998(m, iy)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(b)+304))
	Fn4998(m, iy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = iy
	s9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < s9 {
		goto ht
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = s9 + 1
ht:
	fm = 0
	d5 = Fn5155(m, d)
	a = m.M
	if d5 == fm {
		cc = am
		cd = fm
		ce = bI
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = am
	Cb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = Cb
	Cc = m.G1
	Cd = *(*int32)(unsafe.Add(a, uint32(Cc)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = d5
	ta = 0
	cb = m.Env.PyObject_VectorcallMethod(m, Cd, b+272, int32(-2147483645), ta)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cb
	Fn4998(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ta
	tb = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < tb {
		goto dn
	}
	tc = tb + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = tc
	if tc != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
dn:
	if cb == 0 {
		cc = am
		cd = fm
		ce = bI
		goto i
	}
	Ce = m.Env.PyDict_SetItem(m, a1, bI, cb)
	a = m.M
	if Ce != 0 {
		cc = am
		cd = fm
		ce = bI
		goto i
	}
	td = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < td {
		goto hu
	}
	te = td + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = te
	if te != 0 {
		goto hv
	}
	iz = 0
	iA = bI
	iB = am
do:
	fn = am
	fo = iz
	fp = cb
	fq = bI
	d6 = iA
	d7 = iB
ay:
	switch fo {
	case 0:
		goto hw
	case 1:
		goto hx
	default:
	}
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = d8
	Cf = *(*int32)(unsafe.Add(a, uint32(b)+312))
	Cg = Fn5154(m, a3, Cf, b+316, b+300, b+304, s8)
	a = m.M
	switch Cg + 1 {
	case 0:
		iH = d8
		iI = d6
		iJ = d7
		goto ai
	case 1:
		goto hy
	default:
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Fn4998(m, d6)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+304))
	Fn4998(m, d7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	tf = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < tf {
		goto hz
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = tf + 1
hz:
	d9 = Fn5155(m, d)
	a = m.M
	if d9 == 0 {
		cc = K
		cd = d8
		ce = as
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = K
	Ch = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = Ch
	Ci = m.G1
	Cj = *(*int32)(unsafe.Add(a, uint32(Ci)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = d9
	tg = 0
	a5 = m.Env.PyObject_VectorcallMethod(m, Cj, b+272, int32(-2147483645), tg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = a5
	Fn4998(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = tg
	th = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < th {
		goto dp
	}
	ti = th + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = ti
	if ti != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
dp:
	if a5 == 0 {
		cc = K
		cd = d8
		ce = as
		goto i
	}
	Ck = m.Env.PyDict_SetItem(m, a1, as, a5)
	a = m.M
	if Ck != 0 {
		cc = K
		cd = d8
		ce = as
		goto i
	}
	tj = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < tj {
		iC = K
		iD = a5
		iE = as
		iF = as
		iG = K
		goto dq
	}
	tk = tj + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = tk
	if tk == 0 {
		goto hA
	}
	iC = K
	iD = a5
	iE = as
	iF = as
	iG = K
dq:
	fn = iC
	fo = 2
	fp = iD
	fq = iE
	d6 = iF
	d7 = iG
	goto ay
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = tm
	to = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < to {
		goto dr
	}
	tp = to + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = tp
	if tp != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
dr:
	Fn4998(m, tl)
	a = m.M
	Fn4998(m, tn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = a1
	Cl = m.G1
	Cm = *(*int32)(unsafe.Add(a, uint32(Cl)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ad
	fr = m.Env.PyObject_VectorcallMethod(m, Cm, b+272, int32(-2147483646), int32(0))
	a = m.M
	tq = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < tq {
		goto ds
	}
	tr = tq + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = tr
	if tr != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ds:
	ts = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ts {
		goto dt
	}
	tt = ts + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = tt
	if tt != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
dt:
	tu = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < tu {
		goto du
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = tv
	if tv != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
du:
	if fr != 0 {
		goto hB
	}
	ea = sY
	eb = 0
	goto m
hu:
	iz = 1
	iA = a4
	iB = a4
	goto do
hv:
	iz = 2
	iA = bI
	iB = am
	goto do
hA:
	fn = K
	fo = 0
	fp = a5
	fq = as
	d6 = as
	d7 = K
	goto ay
hy:
	tl = d6
	tm = 0
	tn = d7
	goto dm
hx:
	iC = fn
	iD = fp
	iE = fq
	iF = fq
	iG = fn
	goto dq
hw:
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
	fo = 1
	goto ay
hB:
	tw = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < tw {
		h = k
		au = eO
		g = X
		j = n
		goto W
	}
	tx = tw + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = tx
	if tx != 0 {
		h = k
		au = eO
		g = X
		j = n
		goto W
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
	h = k
	au = eO
	g = X
	j = n
	goto W
ec:
	ut = 125320
	goto ed
dB:
	Ct = *(*int32)(unsafe.Add(a, uint32(s)))
	vf = u
	vg = p
	vh = w
	jB = s
	vi = x
	vj = 0
	vk = y
	vl = z
	vm = A
	vn = B
	vo = C
	jC = Ct
	vp = v
	goto aE
}
