//go:build !arm64 && !amd64

package p91

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p90"
	"unsafe"
)

func Fn2562(m *base.Module) int32 {
	a := m.M
	var p, b, h, q, i, r, j, s, t, u, v, w, x, e, y, k int32
	var z, l, A, B, C, D, E, F, f, G, n, H, o, I, J, K int32
	var L, N, O, c, P, g, d int32
	_, _, _, _, _, _ = r, w, z, E, H, N
	p = m.G0
	b = p - 48
	m.G0 = b
	h = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[0])))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[1])))
	r = m.Env.PyObject_GetOptionalAttr(m, q, i, b+44)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if j != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2]))) = j
		y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[0])))
		k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3])))
		z = m.Env.PyObject_GetOptionalAttr(m, y, k, b+44)
		a = m.M
		l = *(*int32)(unsafe.Add(a, uint32(b)+44))
		if l != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[4]))) = l
			G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[0])))
			n = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[5])))
			H = m.Env.PyObject_GetOptionalAttr(m, G, n, b+44)
			a = m.M
			o = *(*int32)(unsafe.Add(a, uint32(b)+44))
			if o != 0 {
				c = m.G1
				P = m.G33
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))) = P
				g = m.G9
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))) = g
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))) = g
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))) = g
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[10]))) = o
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))) = c + 926016
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))) = c + 926092
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = c + 925876
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = c + 925668
				d = 0
			} else {
				I = m.Env.PyErr_Occurred(m)
				a = m.M
				if I != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
					J = m.G1
					K = m.G17
					L = *(*int32)(unsafe.Add(a, uint32(K)))
					N = m.Env.PyErr_Format(m, L, J+77045, b+32)
					a = m.M
				}
				O = m.G1
				*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[10]))) = 0
				d = -1
			}
		} else {
			A = m.Env.PyErr_Occurred(m)
			a = m.M
			if A != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
				B = m.G1
				C = m.G17
				D = *(*int32)(unsafe.Add(a, uint32(C)))
				E = m.Env.PyErr_Format(m, D, B+77045, b+16)
				a = m.M
			}
			F = m.G1
			*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[4]))) = 0
			d = -1
		}
	} else {
		s = m.Env.PyErr_Occurred(m)
		a = m.M
		if s != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i
			t = m.G1
			u = m.G17
			v = *(*int32)(unsafe.Add(a, uint32(u)))
			w = m.Env.PyErr_Format(m, v, t+77045, b)
			a = m.M
		}
		x = m.G1
		*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[2]))) = 0
		d = -1
	}
	m.G0 = b + 48
	return d
}
func Fn2760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, dl, b, c, aV, W, aW, at, aX, au, aY, av, aZ, dm, dn, aw int32
	var a0, ax, a1, ay, a2, X, do, dp, dq, dr, ds, a3, a4, az, aA, dt int32
	var aB, aC, B, C, du, dv, dw, dx, a5, a6, dy, dz, a7, d, a8, a9 int32
	var ba, aD, dA, bb, bc, h, i, dB, aE, bd, dC, e, aF, be, dD, j int32
	var bf, bg, bh, bi, dE, dF, bj, dG, bk, dH, dI, f, bl, dJ, dK, bm int32
	var dL, bn, dM, dN, dO, bo, dP, dQ, dR, dS, dT, dU, dV, bp, bq, l int32
	var br, bs, bt, Y, bu, dW, dX, dY, bv, dZ, aG, d0, H, bw, bx, d1 int32
	var d2, d3, by, g, d4, bz, d5, bA, d6, d7, n, Z, aa, d8, bB, d9 int32
	var bC, ea, eb, bD, ec, ed, ee, ef, aH, bE, I, bF, bG, eg, eh, aI int32
	var aJ, bH, bI, bJ, bK, bL, D, J, bM, o, bN, bO, bP, bQ, bR, bS int32
	var bT, bU, ab, bV, ei, ej, bW, bX, ek, el, bY, em, aK, en, K, bZ int32
	var b0, eo, ep, eq, b1, p, er, b2, es, b3, et, eu, q, b4, b5, ev int32
	var ew, aL, aM, b6, b7, b8, b9, ca, L, E, cb, F, cc, cd, ce, cf int32
	var cg, ex, ch, ci, cj, ck, cl, ac, cm, cn, co, ad, cp, cq, cr, ey int32
	var cs, ct, ez, eA, eB, cu, cv, cw, cx, aN, aO, aP, aQ, aR, cy, cz int32
	var cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, aS, aT, aU int32
	var N, O, G, P, Q, r, s, R, cN, cO, cP, cQ, cR, cS, ae, af int32
	var ag, ah, ai, cT, cU, aj, ak, t, al, cV, cW, cX, u, v, w, x int32
	var y, cY, cZ, c0, c1, c2, c3, k, z, A, am, c4, c5, an, c6, c7 int32
	var ao, c8, c9, da, db, S, ap, eC, eD, eE, aq, dc, dd, ar, de, df int32
	var as, dg, dh, di, dj, dk, T, U int32
	var eF, eG int64
	_, _ = dq, eE
	V = 0
	dl = m.G0
	b = dl - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == V {
		T = b
		U = V
		goto c
	}
	aV = m.G1
	eF = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eG
	if l3 == 0 {
		goto A
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto d
	}
	if W == 0 {
		goto A
	}
	aW = l1 + l2<<2
	switch l2 {
	case 0:
		goto aj
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 43982
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 29034
	do = m.G16
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, X+105968, b)
	a = m.M
e:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ar == 0 {
		goto i
	}
	de = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < de {
		goto i
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = df
	if df != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
i:
	as = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if as == 0 {
		goto j
	}
	dg = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dg {
		goto j
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dh
	if dh != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
j:
	di = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= di {
		goto D
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dj
	if dj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	dk = m.G1
	Fn2583(m, dk+43960, 559, dk+2886)
	a = m.M
	T = b
	U = V
c:
	m.G0 = T + 112
	return U
d:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aq == 0 {
		goto e
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dc {
		goto e
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dd
	if dd != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap + 43982
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap + 29034
	eC = m.G16
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_Format(m, eD, ap+105968, b+32)
	a = m.M
	goto d
am:
	S = C + 2
	goto a
an:
	S = C + 3
	goto a
ao:
	S = l2 + aA
	goto a
f:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dy = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dz = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a7 = 0
	d = m.Env.PyList_New(m, a7)
	a = m.M
	if d != 0 {
		goto ap
	}
	a8 = m.G1
	Fn2583(m, a8+43960, 579, a8+2886)
	a = m.M
	k = b
	z = a7
	A = c
g:
	am = *(*int32)(unsafe.Add(a, uint32(k)+88))
	if am == 0 {
		goto k
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c4 {
		goto k
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c5
	if c5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
k:
	an = *(*int32)(unsafe.Add(a, uint32(k)+92))
	if an == 0 {
		goto l
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c6 {
		goto l
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c7
	if c7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
l:
	ao = *(*int32)(unsafe.Add(a, uint32(k)+96))
	if ao == 0 {
		goto m
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c8 {
		goto m
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c9
	if c9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
m:
	da = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741824 <= da {
		T = k
		U = z
		goto c
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = db
	if db != 0 {
		T = k
		U = z
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	T = k
	U = z
	goto c
E:
	a3 = 3
	a4 = l2 & a3
	if a4 == a3 {
		aC = l2
		goto aq
	}
	az = b + 88 + l2<<2
	aA = 0
ar:
	dt = *(*int32)(unsafe.Add(a, uint32(az)))
	if dt == 0 {
		goto ao
	}
	aB = aA + 1
	if a4^aB != 3 {
		az = az + 4
		aA = aB
		goto ar
	}
	aC = l2 + aB
aq:
	if uint32(l2) < 3 {
		goto f
	}
	B = b + 88 + aC<<2
	C = aC
as:
	du = *(*int32)(unsafe.Add(a, uint32(B)))
	if du == 0 {
		S = C
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if dv != 0 {
		goto at
	}
	S = C + 1
	goto a
aj:
	dr = m.G1
	ds = Fn2685(m, l3, aW, b+64, c, b+88, l2, W, dr+43982, 1)
	a = m.M
	if ds < 0 {
		goto d
	}
	goto E
A:
	if l2 != 3 {
		goto al
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a0 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a1 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a1 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a2 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a2 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ay
	goto f
B:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aZ {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aZ + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = av
	dm = m.G1
	dn = Fn2685(m, l3, aW, b+64, c, b+88, l2, W, dm+43982, 1)
	a = m.M
	if dn < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto E
C:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aY {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aY + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = au
	goto B
ak:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aX {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aX + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at
	goto C
at:
	dw = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if dw == 0 {
		goto am
	}
	dx = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if dx == 0 {
		goto an
	}
	a5 = C + 4
	if a5 != 3 {
		B = B + 16
		C = a5
		goto as
	}
	goto f
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	a9 = m.Env.PyDict_Size(m, c)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ba + 1
aA:
	aD = 0
	dA = m.Env.PyDict_Size(m, c)
	a = m.M
	if a9 != dA {
		cs = aD
		ct = aD
		goto F
	}
	bb = b + 68
	bc = 0
	h = bc
	i = bc
aB:
	dB = m.Env.PyDict_Next(m, c, b+104, b+64, b+108)
	a = m.M
	if dB == 0 {
		goto aC
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bd = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bd {
		e = aE
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bd + 1
	dC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	e = dC
aD:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	be = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < be {
		j = aF
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = be + 1
	dD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	j = dD
aE:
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
	if i == 0 {
		goto o
	}
	bh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bh {
		goto o
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bi
	if bi != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	dE = m.G5
	if j != dE {
		goto aF
	}
	dF = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[17])))
	dG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dG)+72))
	if bk == 0 {
		goto aG
	}
	dH = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, e, bj)
	a = m.M
	f = dH
aH:
	bl = 582
	dJ = m.G5
	if f != 0 {
		goto aI
	}
	cL = dJ
	cM = 0
aJ:
	aS = cL
	aT = 0
	aU = cM
G:
	N = e
	O = aS
	G = c
	P = 0
	Q = 0
	r = aT
	s = aU
	R = bl
p:
	cN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cN {
		goto H
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cO
	if cO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
H:
	if s == 0 {
		goto q
	}
	cP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cP {
		goto q
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cQ
	if cQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	if r == 0 {
		goto r
	}
	cR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cR {
		goto r
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cS
	if cS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	if Q == 0 {
		aj = N
		ak = O
		t = P
		al = R
		goto s
	}
	ae = N
	af = O
	ag = P
	ah = Q
	ai = R
aK:
	cT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cT {
		aj = ae
		ak = af
		t = ag
		al = ai
		goto s
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cU
	if cU != 0 {
		aj = ae
		ak = af
		t = ag
		al = ai
		goto s
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	aj = ae
	ak = af
	t = ag
	al = ai
s:
	if t == 0 {
		goto t
	}
	cV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cV {
		goto t
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cW
	if cW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	cX = m.G1
	Fn2583(m, cX+43960, al, cX+2886)
	a = m.M
	u = aj
	v = ak
	w = b
	x = 0
	y = c
u:
	cY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cY {
		goto I
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cZ
	if cZ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	if u == 0 {
		goto v
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c0 {
		goto v
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c1
	if c1 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	if v == 0 {
		k = w
		z = x
		A = y
		goto g
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c2 {
		k = w
		z = x
		A = y
		goto g
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c3
	if c3 != 0 {
		k = w
		z = x
		A = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	k = w
	z = x
	A = y
	goto g
J:
	aS = cK
	aT = f
	aU = 0
	goto G
K:
	N = e
	O = cF
	G = c
	P = 0
	Q = cG
	r = cH
	s = cI
	R = cJ
	goto p
L:
	cE = 0
	N = cy
	O = cz
	G = cA
	P = cE
	Q = cE
	r = cB
	s = cC
	R = cD
	goto p
w:
	cy = aN
	cz = aO
	cA = c
	cB = aP
	cC = aQ
	cD = aR
	goto L
M:
	aN = cu
	aO = cv
	aP = 0
	aQ = cw
	aR = cx
	goto w
F:
	ez = m.G1
	eA = m.G6
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	m.Env.PyErr_SetString(m, eB, ez+48930)
	a = m.M
	cu = cs
	cv = ct
	cw = aD
	cx = 580
	goto M
aL:
	cs = e
	ct = j
	goto F
b:
	ey = m.Env.PyDict_Size(m, c)
	a = m.M
	if a9 == ey {
		h = e
		i = j
		goto aB
	}
	goto aL
N:
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	goto b
O:
	cp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cp {
		goto b
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cq
	if cq != 0 {
		goto b
	}
	cr = l
	goto N
P:
	cu = e
	cv = j
	cw = 0
	cx = 584
	goto M
h:
	N = e
	O = j
	G = c
	P = n
	Q = g
	r = ad
	s = 0
	R = Z
	goto p
Q:
	cn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cn {
		goto b
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = co
	if co != 0 {
		goto b
	}
	cr = o
	goto N
aC:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto R
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bX
	if bX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	ek = m.G5
	if a6 == ek {
		goto S
	}
	el = m.Env.PyList_Insert(m, d, int32(0), a6)
	a = m.M
	if el != -1 {
		goto S
	}
	ac = 586
x:
	cm = m.G1
	Fn2583(m, cm+43960, ac, cm+2886)
	a = m.M
	u = h
	v = i
	w = b
	x = 0
	y = c
	goto u
aF:
	bv = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[18])))
	aG = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[19])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dZ, aG, d0)
	a = m.M
	if H == 0 {
		goto aM
	}
	bw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bw {
		g = H
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bw + 1
	g = H
T:
	d4 = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[17])))
	d5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(d5)+72))
	if bA == 0 {
		goto aN
	}
	d6 = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, e, bz)
	a = m.M
	n = d6
aO:
	Z = 584
	aa = 0
	if n != 0 {
		goto aP
	}
	cF = j
	cG = g
	cH = aa
	cI = 0
	cJ = Z
	goto K
aG:
	dI = m.Env.PyObject_GetAttr(m, e, bj)
	a = m.M
	f = dI
	goto aH
aI:
	dK = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[20])))
	dL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(dL)+64))
	if bn == 0 {
		goto aQ
	}
	dM = m.G1
	dN = m.G5
	dO = m.Env.Py_EnterRecursiveCall(m, dM+14034)
	a = m.M
	if dO != 0 {
		cK = dN
		goto J
	}
	bo = m.T0[bn].(func(*base.Module, int32, int32, int32) int32)(m, f, bm, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bo != 0 {
		l = bo
		goto U
	}
	dP = m.G5
	dQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dQ != 0 {
		cK = dP
		goto J
	}
	dR = m.G1
	dS = m.G24
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	m.Env.PyErr_SetString(m, dT, dR+52893)
	a = m.M
	dU = m.G5
	aS = dU
	aT = f
	aU = 0
	goto G
U:
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < br {
		goto V
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bs
	if bs != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bt <= Y {
		goto W
	}
	if Y <= bt>>1 {
		goto W
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bu {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bu + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Y + 1
	dW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(dW+Y<<2))) = l
	goto O
aQ:
	dV = m.G5
	bp = 0
	bq = m.Env.PyObject_Call(m, f, bm, bp)
	a = m.M
	if bq != 0 {
		l = bq
		goto U
	}
	cF = dV
	cG = bp
	cH = f
	cI = 0
	cJ = bl
	goto K
W:
	dX = m.Env.PyList_Append(m, d, l)
	a = m.M
	dY = m.G5
	if dX != -1 {
		goto O
	}
	cL = dY
	cM = l
	goto aJ
aM:
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto aS
	}
	d1 = m.G20
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_GivenExceptionMatches(m, bx, d2)
	a = m.M
	if d3 == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	by = Fn2586(m, aG)
	a = m.M
	if by == 0 {
		goto P
	}
	g = by
	goto T
aN:
	d7 = m.Env.PyObject_GetAttr(m, e, bz)
	a = m.M
	n = d7
	goto aO
aP:
	d8 = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[20])))
	d9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(d9)+64))
	if bC == 0 {
		goto aT
	}
	ea = m.G1
	eb = m.Env.Py_EnterRecursiveCall(m, ea+14034)
	a = m.M
	if eb != 0 {
		ad = aa
		goto h
	}
	bD = m.T0[bC].(func(*base.Module, int32, int32, int32) int32)(m, n, bB, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bD != 0 {
		I = bD
		goto X
	}
	ec = m.Env.PyErr_Occurred(m)
	a = m.M
	if ec != 0 {
		ad = aa
		goto h
	}
	ed = m.G1
	ee = m.G24
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	m.Env.PyErr_SetString(m, ef, ed+52893)
	a = m.M
	ad = aa
	goto h
X:
	bF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bF {
		goto Y
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bG
	if bG != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Y:
	eg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eh = m.G32
	if eg == eh {
		goto aU
	}
	bL = -2147483646
	D = 0
	J = g
	bM = bb
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	o = Fn2575(m, J, bM, bL)
	a = m.M
	if D == 0 {
		goto y
	}
	bN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bN {
		goto y
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bO
	if bO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	bP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bP {
		goto Z
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bQ
	if bQ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Z:
	bR = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bR {
		goto aa
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bS
	if bS != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aa:
	bT = 0
	if o != 0 {
		goto aW
	}
	aN = e
	aO = j
	aP = bT
	aQ = 0
	aR = Z
	goto w
aT:
	aH = 0
	bE = m.Env.PyObject_Call(m, n, bB, aH)
	a = m.M
	if bE == aH {
		ad = aH
		goto h
	}
	I = bE
	goto X
aU:
	aI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bH {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bH + 1
aX:
	bI = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bI {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bI + 1
aY:
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bJ {
		goto ab
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bK
	if bK != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ab:
	bL = 3
	D = aJ
	J = aI
	bM = b + 64
	goto aV
aW:
	bU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bU <= ab {
		goto ac
	}
	if ab <= bU>>1 {
		goto ac
	}
	bV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bV {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bV + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ab + 1
	ei = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ei+ab<<2))) = o
	goto Q
ac:
	ej = m.Env.PyList_Append(m, d, o)
	a = m.M
	if ej != -1 {
		goto Q
	}
	aN = e
	aO = j
	aP = bT
	aQ = o
	aR = Z
	goto w
S:
	bY = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[18])))
	aK = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[21])))
	en = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, em, aK, en)
	a = m.M
	if K == 0 {
		goto a0
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bZ {
		p = K
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bZ + 1
	p = K
ad:
	er = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[22])))
	es = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(es)+72))
	if b3 == 0 {
		goto a1
	}
	et = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, p, b2)
	a = m.M
	q = et
a2:
	if q != 0 {
		goto a3
	}
	ae = h
	af = i
	ag = 0
	ah = p
	ai = 587
	goto aK
a0:
	b0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b0 == 0 {
		goto ae
	}
	eo = m.G20
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_GivenExceptionMatches(m, b0, ep)
	a = m.M
	if eq != 0 {
		goto a4
	}
	ac = 587
	goto x
ae:
	b1 = Fn2586(m, aK)
	a = m.M
	if b1 != 0 {
		p = b1
		goto ad
	}
	ac = 587
	goto x
a4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
a1:
	eu = m.Env.PyObject_GetAttr(m, p, b2)
	a = m.M
	q = eu
	goto a2
a3:
	b4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b4 {
		goto af
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b5
	if b5 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
af:
	ev = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ew = m.G32
	if ev == ew {
		goto a5
	}
	ca = -2147483647
	L = q
	E = 0
	cb = bb
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	F = Fn2575(m, L, cb, ca)
	a = m.M
	if E == 0 {
		goto z
	}
	cc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cc {
		goto z
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cd
	if cd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	ce = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ce {
		goto ag
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cf
	if cf != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ag:
	if F != 0 {
		goto a7
	}
	ac = 587
	goto x
a5:
	aL = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(q)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < b6 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = b6 + 1
a8:
	b7 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < b7 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = b7 + 1
a9:
	b8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b8 {
		goto ah
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b9
	if b9 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ah:
	ca = 2
	L = aL
	E = aM
	cb = b + 64
	goto a6
a7:
	cg = 0
	ex = m.Env.PyObject_SetItem(m, dz, dy, F)
	a = m.M
	if !(cg <= ex) {
		cy = h
		cz = i
		cA = F
		cB = 0
		cC = cg
		cD = 587
		goto L
	}
	ch = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ch {
		goto ai
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ci
	if ci != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ai:
	cj = m.G5
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ck {
		u = h
		v = i
		w = b
		x = cj
		y = c
		goto u
	}
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(cl))) = ck + 1
	u = h
	v = i
	w = b
	x = cl
	y = c
	goto u
}
func Fn2771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dI, b, ay, dJ, az, aA, be, aB, bf, aC, bg, aD, bh, aE, dK, dL int32
	var bi, dM, bj, dN, bk, aF, bl, dO, X, bm, aG, bn, dP, bo, dQ, bp int32
	var aH, dR, Y, dS, dT, dU, Z, bq, br, B, aa, bs, bt, ab, bu, bv int32
	var bw, ac, bx, aI, aJ, aK, aL, by, dV, bz, dW, bA, aM, dX, ad, bB int32
	var aN, dY, bC, dZ, bD, ae, C, t, D, bE, d0, d1, bF, u, E, d2 int32
	var bG, bH, bI, d3, d4, d5, af, bJ, bK, ag, bL, bM, ah, bN, bO, bP int32
	var bQ, d6, d7, c, bR, bS, bT, d8, d9, ea, eb, bU, bV, I, bW, g int32
	var bX, ec, ed, bY, bZ, b0, b1, ai, aj, ak, ee, b2, aO, al, e, b3 int32
	var z, h, i, ef, eg, b4, eh, aP, b5, aQ, b6, aR, b7, aS, b8, b9 int32
	var ei, ej, ek, ca, cb, cc, cd, ce, cf, cg, d, ch, ci, el, em, cj int32
	var ck, am, cl, en, cm, aT, cn, co, J, eo, ep, eq, er, aU, cp, cq int32
	var es, et, eu, an, cr, aV, cs, ct, cu, aW, K, L, cv, cw, f, cx int32
	var cy, ev, aX, A, N, cz, ew, ex, cA, cB, cC, cD, cE, j, v, cF int32
	var cG, cH, cI, cJ, ey, aY, ez, O, cK, cL, eA, eB, eC, cM, k, eD int32
	var eE, aZ, a0, cN, cO, cP, cQ, cR, P, F, cS, a1, cT, cU, cV, cW int32
	var a2, l, cX, eF, a3, eG, a4, cY, cZ, ao, a5, c0, c1, a6, a7, c2 int32
	var c3, c4, c5, eH, c6, c7, eI, eJ, eK, c8, c9, da, ap, db, aq, ar int32
	var as, at, a8, a9, Q, ba, bb, bc, dc, dd, R, S, T, U, V, de int32
	var df, n, o, p, q, r, dg, dh, di, dj, dk, dl, dm, dn, do, dp int32
	var dq, dr, w, s, ds, dt, bd, du, G, H, dv, dw, x, y, dx, dy int32
	var au, dz, dA, av, dB, dC, aw, dD, dE, ax, dF, dG, W int32
	var dH, eL, eM int64
	_, _, _, _, _, _ = dU, d2, d5, er, eu, eK
	dI = m.G0
	b = dI - 160
	m.G0 = b
	dH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dH
	ay = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dJ
	eL = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eM
	if l3 == 0 {
		goto D
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if az < 0 {
		goto k
	}
	if az == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	case 4:
		goto aj
	default:
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 21225
	d2 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto al
	}
	bG = E + 7696
am:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bG
	if l2 < 1 {
		goto an
	}
	bH = 4
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bH
	if l2 < 1 {
		goto ap
	}
	bI = E + 29034
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bI
	d3 = m.G16
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_Format(m, d4, E+105968, b)
	a = m.M
d:
	af = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if af == 0 {
		goto l
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bJ {
		goto l
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bK
	if bK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
l:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ag == 0 {
		goto m
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bL {
		goto m
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bM
	if bM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
m:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ah == 0 {
		goto n
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bN {
		goto n
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bO
	if bO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
n:
	bP = m.G1
	Fn2583(m, bP+21203, 689, bP+2886)
	a = m.M
	W = 0
e:
	m.G0 = b + 160
	return W
b:
	if y == 0 {
		goto o
	}
	dx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dx {
		goto o
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dy
	if dy != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	au = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if au == 0 {
		goto p
	}
	dz = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dz {
		goto p
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dA
	if dA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
p:
	av = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if av == 0 {
		goto q
	}
	dB = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dB {
		goto q
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dC
	if dC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
q:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aw == 0 {
		goto r
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dD {
		goto r
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dE
	if dE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
r:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ax == 0 {
		W = x
		goto e
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dF {
		W = x
		goto e
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dG
	if dG != 0 {
		W = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	W = x
	goto e
f:
	dv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dv {
		x = G
		y = H
		goto b
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dw
	if dw != 0 {
		x = G
		y = H
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	x = G
	y = H
	goto b
I:
	G = du
	H = c
	goto f
J:
	*(*int32)(unsafe.Add(a, uint32(bd))) = dt + 1
	du = bd
	goto I
a:
	ds = m.G1
	Fn2583(m, ds+21203, w, ds+2886)
	a = m.M
	if u != 0 {
		G = bE
		H = s
		goto f
	}
	x = bE
	y = s
	goto b
ar:
	bQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bQ {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bQ + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
	c = m.Env.PyObject_VectorcallMethod(m, d7, b+112, int32(-2147483645), int32(0))
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bR {
		goto K
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bS
	if bS != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
K:
	if c != 0 {
		goto at
	}
	w = 703
	s = 0
	goto a
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	bE = 0
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[4])))
	bF = b + 116
	u = Fn2575(m, d1, bF, -2147483648)
	a = m.M
	if u != 0 {
		goto ar
	}
	w = 702
	s = 0
	goto a
D:
	B = 0
	switch l2 + -1 {
	case 0:
		aI = B
		aJ = B
		aK = B
		goto L
	case 1:
		bv = B
		bw = B
		goto M
	case 2:
		bt = B
		goto N
	case 3:
		goto au
	default:
		goto ak
	}
k:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if Z == 0 {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bq {
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = br
	if br != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto d
E:
	aE = 0
	dK = m.G1
	dL = Fn2685(m, l3, l1+l2<<2, b+112, aE, b+144, l2, az, dK+21225, aE)
	a = m.M
	if dL < aE {
		goto k
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bi != 0 {
		aF = bi
		goto av
	}
	dM = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < bj {
		goto aw
	}
	dN = m.G5
	*(*int32)(unsafe.Add(a, uint32(dN))) = bj + 1
aw:
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bk
	aF = bk
av:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bl != 0 {
		aG = bl
		goto ax
	}
	dO = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[27])))
	bm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bm {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bm + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = X
	aG = X
ax:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bn != 0 {
		aH = bn
		goto az
	}
	dP = m.G26
	bo = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < bo {
		goto aA
	}
	dQ = m.G26
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bo + 1
aA:
	bp = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bp
	aH = bp
az:
	if l2 != 0 {
		ae = aG
		C = aF
		t = aH
		goto g
	}
	dR = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if dR != 0 {
		ae = aG
		C = aF
		t = aH
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y + 21225
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Y + 106588
	dS = m.G16
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, Y+105968, b+80)
	a = m.M
	goto k
F:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bh {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bh + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aD
	goto E
G:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bg {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bg + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aC
	goto F
H:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bf {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bf + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aB
	goto G
aj:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	be = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < be {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = be + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aA
	goto H
L:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < by {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = by + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aL
	if aJ != 0 {
		aM = aJ
		goto aG
	}
	dV = m.G5
	bz = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < bz {
		goto aH
	}
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(dW))) = bz + 1
aH:
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bA
	aM = bA
aG:
	if aI != 0 {
		aN = aI
		goto aI
	}
	dX = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[27])))
	bB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bB {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bB + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ad
	aN = ad
aI:
	if aK != 0 {
		ae = aN
		C = aM
		t = aK
		goto g
	}
	dY = m.G26
	bC = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < bC {
		goto aK
	}
	dZ = m.G26
	*(*int32)(unsafe.Add(a, uint32(dZ))) = bC + 1
aK:
	bD = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bD
	ae = aN
	C = aM
	t = bD
	goto g
M:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bx {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bx + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ac
	aI = bw
	aJ = ac
	aK = bv
	goto L
N:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bu {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bu + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ab
	bv = bt
	bw = ab
	goto M
au:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bs {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bs + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aa
	bt = aa
	goto N
al:
	bG = E + 8377
	goto am
an:
	bH = 1
	goto ao
ap:
	bI = E + 106588
	goto aq
at:
	if c != u {
		goto aO
	}
	bT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741824 <= bT {
		du = C
		goto I
	}
	dt = bT
	bd = C
	goto J
aO:
	d8 = m.G26
	if t == d8 {
		goto O
	}
	d9 = m.G14
	if t == d9 {
		goto O
	}
	ea = m.G5
	if t != ea {
		goto aP
	}
O:
	eb = m.G26
	bV = base.B2i32(t == eb)
aQ:
	if bV == 0 {
		goto aR
	}
	I = 707
	bW = 0
	g = m.Env.PyList_New(m, bW)
	a = m.M
	if g == bW {
		w = I
		s = c
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ec = m.G11
	if bX == ec {
		goto aS
	}
	ed = m.G13
	if bX != ed {
		goto aT
	}
aS:
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		aO = bY
		al = bY
		e = c
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ + 1
	b0 = 0
	aO = b0
	al = b0
	e = c
P:
	b3 = 0
	z = aO
	h = b3
	i = b3
aU:
	if al != 0 {
		goto aV
	}
	ef = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eg = m.G11
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ef != eg {
		goto aW
	}
	if b4 <= z {
		goto h
	}
	eh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(eh+z<<2)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if b5 < 1073741824 {
		aR = aP
		b7 = b5
		goto Q
	}
	aS = aP
R:
	d = aS
	ch = z + 1
aX:
	ci = *(*int32)(unsafe.Add(a, uint32(d)+4))
	el = m.G13
	if ci == el {
		goto aY
	}
	em = m.G11
	if ci != em {
		goto aZ
	}
	cj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cj != 2 {
		J = cj
		goto S
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d)+12))
	am = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cl {
		cm = ck
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cl + 1
	en = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cm = en
a0:
	aT = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(aT)))
	if cn <= 1073741823 {
		ct = cn
		cu = am
		aW = aT
		goto T
	}
	K = am
	L = aT
U:
	cv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cv {
		j = K
		v = L
		goto i
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cw
	if cw == 0 {
		cC = d
		cD = K
		cE = L
		goto V
	}
	j = K
	v = L
i:
	if h == 0 {
		goto s
	}
	cF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cF {
		goto s
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cG
	if cG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	if i == 0 {
		goto t
	}
	cH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cH {
		goto t
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cI
	if cI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	cJ = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[18])))
	aY = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[28])))
	ez = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, ey, aY, ez)
	a = m.M
	if O == 0 {
		goto a1
	}
	cK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cK {
		k = O
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cK + 1
	k = O
W:
	eD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eE = m.G32
	if eD == eE {
		goto a2
	}
	cR = -2147483647
	P = k
	F = 0
	cS = bF
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	a1 = Fn2575(m, P, cS, cR)
	a = m.M
	if F == 0 {
		goto u
	}
	cT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cT {
		goto u
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cU
	if cU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
u:
	cV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cV {
		goto X
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cW
	if cW != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
X:
	a2 = 0
	if a1 != 0 {
		goto a4
	}
	a6 = 0
	a7 = a2
Y:
	c2 = 0
	a8 = a6
	a9 = c2
	Q = j
	ba = a7
	bb = c2
	bc = v
Z:
	dc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dc {
		goto aa
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dd
	if dd != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aa:
	R = a8
	S = a9
	T = bc
	U = ba
	V = bb
a5:
	if T == 0 {
		n = R
		o = S
		p = e
		q = U
		r = V
		goto c
	}
	de = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < de {
		n = R
		o = S
		p = e
		q = U
		r = V
		goto c
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = df
	if df != 0 {
		n = R
		o = S
		p = e
		q = U
		r = V
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	n = R
	o = S
	p = e
	q = U
	r = V
c:
	dg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dg {
		goto ab
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dh
	if dh != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ab:
	if p == 0 {
		goto v
	}
	di = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < di {
		goto v
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dj
	if dj != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	if n == 0 {
		goto w
	}
	dk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dk {
		goto w
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dl
	if dl != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	if o == 0 {
		goto x
	}
	dm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dm {
		goto x
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dn
	if dn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	if r == 0 {
		goto y
	}
	do = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < do {
		goto y
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dp
	if dp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	if q == 0 {
		w = I
		s = c
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dq {
		w = I
		s = c
		goto a
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dr
	if dr != 0 {
		w = I
		s = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	w = I
	s = c
	goto a
aP:
	bU = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= bU {
		bV = bU
		goto aQ
	}
	w = 706
	s = c
	goto a
z:
	if h == 0 {
		R = aq
		S = ar
		T = i
		U = as
		V = at
		goto a5
	}
	a8 = aq
	a9 = ar
	Q = h
	ba = as
	bb = at
	bc = i
	goto Z
j:
	db = 0
	aq = d
	ar = ap
	as = db
	at = db
	goto z
ac:
	da = 0
	aq = da
	ar = c8
	as = da
	at = c9
	goto z
ad:
	c4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c4 {
		goto ae
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c5
	if c5 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ae:
	eH = Fn2720(m)
	a = m.M
	if eH != 0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c3
	c6 = m.G1
	if A != 0 {
		goto a7
	}
	c7 = 29034
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c6 + c7
	eI = m.G34
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_Format(m, eJ, c6+55203, b+64)
	a = m.M
a6:
	c8 = A
	c9 = 0
	goto ac
af:
	c1 = 0
	a6 = c1
	a7 = c1
	goto Y
aR:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c0 < 1073741824 {
		dt = c0
		bd = c
		goto J
	}
	G = c
	H = c
	goto f
aT:
	b1 = 0
	ai = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if ai == 0 {
		aj = 0
		n = b1
		o = aj
		p = aj
		q = aj
		r = aj
		goto c
	}
	ak = 0
	ee = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(ee)+112))
	if b2 == ak {
		n = b1
		o = ak
		p = ai
		q = ak
		r = ak
		goto c
	}
	aO = -1
	al = b2
	e = ai
	goto P
h:
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cb {
		goto ag
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cc
	if cc != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ag:
	if h == 0 {
		goto A
	}
	cd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cd {
		goto A
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ce
	if ce != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if i == 0 {
		goto B
	}
	cf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cf {
		goto B
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cg
	if cg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	if u != 0 {
		G = g
		H = c
		goto f
	}
	x = g
	y = c
	goto b
aV:
	b8 = m.T0[al].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if b8 != 0 {
		d = b8
		ch = z
		goto aX
	}
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 == 0 {
		goto h
	}
	ei = m.G15
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = Fn2607(m, b9, ej)
	a = m.M
	if ek != 0 {
		goto a9
	}
	ca = 0
	c8 = ca
	c9 = ca
	goto ac
Q:
	*(*int32)(unsafe.Add(a, uint32(aR))) = b7 + 1
	aS = aR
	goto R
aW:
	if b4 <= z {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e+16+z<<2)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < b6 {
		aS = aQ
		goto R
	}
	aR = aQ
	b7 = b6
	goto Q
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
V:
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
	j = cD
	v = cE
	goto i
aZ:
	f = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if f != 0 {
		goto ba
	}
	ap = 0
	goto j
T:
	*(*int32)(unsafe.Add(a, uint32(aW))) = ct + 1
	K = cu
	L = aW
	goto U
bb:
	an = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cr {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cr + 1
bc:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cs = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741824 <= cs {
		K = an
		L = aV
		goto U
	}
	ct = cs
	cu = an
	aW = aV
	goto T
S:
	if J < 3 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	eo = m.G1
	ep = m.G34
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_Format(m, eq, eo+106052, b+32)
	a = m.M
	ap = 0
	goto j
aY:
	co = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if co == 2 {
		goto bb
	}
	J = co
	goto S
bd:
	aU = 0
	if J < aU {
		ap = aU
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	cp = m.G1
	if J == 1 {
		goto be
	}
	cq = 29034
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cp + cq
	es = m.G34
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_Format(m, et, cp+55203, b+48)
	a = m.M
	ap = aU
	goto j
be:
	cq = 106588
	goto bf
ba:
	cx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cx {
		goto ah
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cy
	if cy != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ah:
	ev = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ev)+112))
	A = m.T0[aX].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if A == 0 {
		c3 = 0
		goto ad
	}
	N = m.T0[aX].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if N == 0 {
		c3 = 1
		goto ad
	}
	cz = 0
	ew = m.T0[aX].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ex = Fn2719(m, ew, 2)
	a = m.M
	if !(cz <= ex) {
		aq = cz
		ar = A
		as = f
		at = N
		goto z
	}
	cA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cA {
		j = A
		v = N
		goto i
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cB
	if cB != 0 {
		j = A
		v = N
		goto i
	}
	cC = f
	cD = A
	cE = N
	goto V
a1:
	cL = m.Env.PyErr_Occurred(m)
	a = m.M
	if cL == 0 {
		goto bg
	}
	eA = m.G20
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_GivenExceptionMatches(m, cL, eB)
	a = m.M
	if eC == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cM = Fn2586(m, aY)
	a = m.M
	if cM == 0 {
		goto af
	}
	k = cM
	goto W
a2:
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cN {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cN + 1
bh:
	cO = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cO {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cO + 1
bi:
	cP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cP {
		goto ai
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cQ
	if cQ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ai:
	cR = 2
	P = aZ
	F = a0
	cS = b + 112
	goto a3
a4:
	l = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if l == 0 {
		a6 = a1
		a7 = a2
		goto Y
	}
	cX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cX {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cX + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = a1
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = j
	eF = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if eF <= a3 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a3 + 1
	eG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(eG+a3<<2))) = l
	ao = 0
C:
	a5 = 0
	if ao == a5 {
		z = ch
		h = j
		i = v
		goto aU
	}
	a8 = a5
	a9 = l
	Q = j
	ba = a2
	bb = a5
	bc = v
	goto Z
bk:
	a4 = m.Env.PyList_Append(m, g, l)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cY {
		ao = a4
		goto C
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cZ
	if cZ != 0 {
		ao = a4
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	ao = a4
	goto C
a7:
	c7 = 106588
	goto a8
}
func Fn3180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, df, b, aR, au, av, aS, aw, aT, ax, aU, dg, dh, w, di, aV int32
	var dj, aW, Y, aX, dk, aY, dl, aZ, Z, a0, dm, a1, dn, aa, a2, a3 int32
	var ab, a4, ay, az, H, a5, do, a6, dp, a7, a8, a9, dq, ba, dr, bb int32
	var ac, aA, ad, ds, bc, dt, I, du, bd, be, dv, dw, dx, bf, bg, ae int32
	var bh, bi, af, bj, bk, bl, ag, ah, bm, x, d, q, bn, bo, dy, bp int32
	var dz, aB, dA, J, bq, br, dB, dC, dD, dE, dF, bs, g, dG, bt, dH int32
	var bu, dI, dJ, h, dK, aC, bv, bw, dL, dM, aD, aE, bx, by, bz, bA int32
	var K, y, bB, bC, bD, bE, bF, bG, bH, bI, dN, dO, bJ, dP, bK, dQ int32
	var f, bL, dR, aF, dS, L, bM, bN, dT, dU, dV, bO, i, dW, bP, dX int32
	var bQ, dY, dZ, e, bR, bS, bT, bU, d0, aG, d1, N, bV, bW, d2, d3 int32
	var d4, bX, j, d5, bY, d6, bZ, d7, d8, k, b0, b1, d9, b2, ea, b3 int32
	var eb, ec, z, b4, b5, ed, ee, c, b6, b7, b8, b9, ca, cb, ef, eg int32
	var eh, ei, cc, ai, cd, ce, cf, cg, ch, ej, ek, aj, ci, cj, ck, cl int32
	var el, cm, em, cn, en, co, cp, eo, ep, eq, er, cq, cr, cs, es, et int32
	var r, ct, eu, ev, ak, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, n int32
	var o, cE, ew, aH, ex, O, cF, cG, ey, ez, eA, cH, l, eB, eC, aI int32
	var aJ, cI, cJ, cK, cL, cM, P, A, cN, cO, cP, cQ, cR, cS, aK, aL int32
	var aM, aN, aO, al, am, an, cT, cU, B, C, D, E, F, G, cV, cW int32
	var s, Q, R, t, ao, cX, cY, cZ, c0, c1, aP, S, T, U, V, c2 int32
	var c3, aQ, ap, aq, c4, p, u, v, c5, c6, c7, c8, ar, c9, da, as int32
	var db, dc, at, dd, de, W int32
	var eD, eE int64
	_, _ = du, dx
	X = 0
	df = m.G0
	b = df - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	aR = m.G1
	eD = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eE
	if l3 == X {
		goto u
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au <= -1 {
		goto b
	}
	if au == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto aj
	default:
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 63047
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 29034
	du = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto al
	}
	bd = I + 7696
am:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bd
	if l2 < 0 {
		goto an
	}
	be = 3
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = be
	dv = m.G16
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_Format(m, dw, I+105968, b)
	a = m.M
b:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ae == 0 {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bh {
		goto h
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bi
	if bi != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
h:
	af = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if af == 0 {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bj {
		goto i
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bk
	if bk != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
i:
	bl = m.G1
	Fn3051(m, bl+63035, 239, bl+1860)
	a = m.M
	W = 0
c:
	m.G0 = b + 64
	return W
j:
	bn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bn {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bn + 1
ap:
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bo {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bo + 1
aq:
	dy = m.G5
	if x != dy {
		f = x
		goto y
	}
	bp = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[31])))
	aB = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[33])))
	dA = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dz, aB, dA)
	a = m.M
	if J == 0 {
		goto ar
	}
	bq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bq {
		g = J
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bq + 1
	g = J
z:
	dG = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[33])))
	dH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dH)+72))
	if bu == 0 {
		goto as
	}
	dI = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, g, bt)
	a = m.M
	h = dI
at:
	dK = m.G5
	if h != 0 {
		goto au
	}
	aC = 0
	B = aC
	C = g
	D = dK
	E = aC
	F = aC
	G = 258
k:
	cV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cV {
		s = B
		Q = D
		R = E
		t = F
		ao = G
		goto l
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cW
	if cW != 0 {
		s = B
		Q = D
		R = E
		t = F
		ao = G
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	s = B
	Q = D
	R = E
	t = F
	ao = G
l:
	if s == 0 {
		goto m
	}
	cX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cX {
		goto m
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cY
	if cY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	if t == 0 {
		goto n
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cZ {
		goto n
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c0
	if c0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	c1 = m.G1
	Fn3051(m, c1+63035, ao, c1+1860)
	a = m.M
	aP = 0
	if R == aP {
		p = aP
		u = Q
		v = d
		goto d
	}
	S = aP
	T = Q
	U = d
	V = R
A:
	c2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c2 {
		p = S
		u = T
		v = U
		goto d
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = c3
	if c3 != 0 {
		p = S
		u = T
		v = U
		goto d
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	p = S
	u = T
	v = U
d:
	c5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c5 {
		goto B
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c6
	if c6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	c7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c7 {
		goto C
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c8
	if c8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ar == 0 {
		goto o
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c9 {
		goto o
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = da
	if da != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
o:
	as = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if as == 0 {
		goto p
	}
	db = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < db {
		goto p
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dc
	if dc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
p:
	at = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if at == 0 {
		W = p
		goto c
	}
	dd = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dd {
		W = p
		goto c
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = de
	if de != 0 {
		W = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	W = p
	goto c
e:
	bm = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bm
	x = ag
	d = bm
	q = ah
	goto j
av:
	if w == 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bf {
		goto b
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bg
	if bg != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
u:
	switch l2 {
	case 0:
		goto aw
	case 1:
		ay = X
		az = 0
		goto D
	case 2:
		a3 = X
		goto E
	case 3:
		goto ax
	default:
		goto ak
	}
v:
	dg = m.G1
	dh = Fn3139(m, l3, l1+l2<<2, b+32, b+48, l2, au, dg+63047)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if dh < 0 {
		goto av
	}
	if w != 0 {
		Y = w
		goto ay
	}
	di = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < aV {
		goto az
	}
	dj = m.G5
	*(*int32)(unsafe.Add(a, uint32(dj))) = aV + 1
az:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aW
	Y = aW
ay:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aX != 0 {
		Z = aX
		goto aA
	}
	dk = m.G14
	aY = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < aY {
		goto aB
	}
	dl = m.G14
	*(*int32)(unsafe.Add(a, uint32(dl))) = aY + 1
aB:
	aZ = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZ
	Z = aZ
aA:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a0 != 0 {
		x = Y
		d = a0
		q = Z
		goto j
	}
	dm = m.G14
	a1 = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < a1 {
		ag = Y
		ah = Z
		goto e
	}
	dn = m.G14
	*(*int32)(unsafe.Add(a, uint32(dn))) = a1 + 1
	ag = Y
	ah = Z
	goto e
w:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aU {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aU + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax
	goto v
x:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aT {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aT + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	goto w
aj:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aS {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aS + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = av
	goto x
F:
	if aA != 0 {
		x = ac
		d = aA
		q = ad
		goto j
	}
	ds = m.G14
	bc = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < bc {
		ag = ac
		ah = ad
		goto e
	}
	dt = m.G14
	*(*int32)(unsafe.Add(a, uint32(dt))) = bc + 1
	ag = ac
	ah = ad
	goto e
G:
	dq = m.G14
	ba = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < ba {
		goto aF
	}
	dr = m.G14
	*(*int32)(unsafe.Add(a, uint32(dr))) = ba + 1
aF:
	bb = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bb
	ac = a8
	aA = a9
	ad = bb
	goto F
aw:
	do = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < a6 {
		goto aG
	}
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(dp))) = a6 + 1
aG:
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a7
	a8 = a7
	a9 = 0
	goto G
D:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a5 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a5 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	if az == 0 {
		a8 = H
		a9 = ay
		goto G
	}
	ac = H
	aA = ay
	ad = az
	goto F
E:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a4 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a4 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	ay = a3
	az = ab
	goto D
ax:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a2 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a2 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	a3 = aa
	goto E
al:
	bd = I + 8377
	goto am
an:
	be = 0
	goto ao
f:
	c4 = m.G1
	Fn3051(m, c4+63035, ap, c4+1860)
	a = m.M
	p = 0
	u = aq
	v = d
	goto d
q:
	ap = 258
	aq = aQ
	goto f
y:
	bL = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[31])))
	aF = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[32])))
	dS = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dR, aF, dS)
	a = m.M
	if L == 0 {
		goto aK
	}
	bM = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bM {
		i = L
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bM + 1
	i = L
H:
	dW = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[32])))
	dX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(dX)+72))
	if bQ == 0 {
		goto aL
	}
	dY = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, i, bP)
	a = m.M
	e = dY
aM:
	if e == 0 {
		ai = i
		goto I
	}
	bR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bR {
		goto J
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bS
	if bS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bT {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bT + 1
aN:
	bU = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[31])))
	aG = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[32])))
	d1 = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, d0, aG, d1)
	a = m.M
	if N == 0 {
		goto aO
	}
	bV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bV {
		j = N
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bV + 1
	j = N
K:
	d5 = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[34])))
	d6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if bZ == 0 {
		goto aP
	}
	d7 = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, j, bY)
	a = m.M
	k = d7
aQ:
	if k == 0 {
		ai = j
		goto I
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b0 {
		goto L
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b1
	if b1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	d9 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[35])))
	ea = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if b3 == 0 {
		goto aR
	}
	eb = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, k, b2)
	a = m.M
	z = eb
aS:
	if z != 0 {
		goto aT
	}
	B = e
	C = e
	D = f
	E = 0
	F = k
	G = 259
	goto k
ar:
	br = m.Env.PyErr_Occurred(m)
	a = m.M
	if br == 0 {
		goto aU
	}
	dB = m.G20
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.G5
	dE = m.Env.PyErr_GivenExceptionMatches(m, br, dC)
	a = m.M
	if dE == 0 {
		aQ = dD
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	dF = m.G5
	bs = Fn3054(m, aB)
	a = m.M
	if bs == 0 {
		aQ = dF
		goto q
	}
	g = bs
	goto z
as:
	dJ = m.Env.PyObject_GetAttr(m, g, bt)
	a = m.M
	h = dJ
	goto at
au:
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bv {
		goto M
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bw
	if bw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
M:
	dL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dM = m.G32
	if dL == dM {
		goto aV
	}
	K = h
	y = 0
	bB = b + 36
	bC = -2147483648
aW:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	bE = Fn3049(m, K, bB, bC)
	a = m.M
	if y == bD {
		goto r
	}
	bF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bF {
		goto r
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bG
	if bG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	bH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bH {
		goto N
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bI
	if bI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
N:
	dN = m.G5
	if bE == 0 {
		aQ = dN
		goto q
	}
	dO = m.G5
	bJ = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < bJ {
		goto O
	}
	dP = m.G5
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = bK
	if bK != 0 {
		goto O
	}
	dQ = m.G5
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
O:
	f = bE
	goto y
aV:
	aD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bx {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bx + 1
aX:
	by = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < by {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = by + 1
aY:
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bz {
		goto P
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bA
	if bA != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	K = aD
	y = aE
	bB = b + 32
	bC = 1
	goto aW
aK:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto Q
	}
	dT = m.G20
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_GivenExceptionMatches(m, bN, dU)
	a = m.M
	if dV != 0 {
		goto aZ
	}
	ap = 259
	aq = f
	goto f
Q:
	bO = Fn3054(m, aF)
	a = m.M
	if bO != 0 {
		i = bO
		goto H
	}
	ap = 259
	aq = f
	goto f
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
aL:
	dZ = m.Env.PyObject_GetAttr(m, i, bP)
	a = m.M
	e = dZ
	goto aM
R:
	cU = 0
	B = e
	C = e
	D = f
	E = cU
	F = cU
	G = 259
	goto k
g:
	cT = m.G1
	Fn3051(m, cT+63035, al, cT+1860)
	a = m.M
	S = 0
	T = f
	U = am
	V = an
	goto A
s:
	al = 266
	am = o
	an = n
	goto g
S:
	aO = 0
	if aL == aO {
		s = aK
		Q = f
		R = aM
		t = aO
		ao = aN
		goto l
	}
	B = aK
	C = aL
	D = f
	E = aM
	F = aO
	G = aN
	goto k
T:
	if cf == 0 {
		goto a0
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cg {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cg + 1
a1:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ch
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	aj = m.Env.PyObject_VectorcallMethod(m, ek, b+32, int32(-2147483647), ch)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		goto U
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cj
	if cj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	if aj != 0 {
		goto a2
	}
	al = 262
	am = d
	an = c
	goto g
I:
	cd = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cd {
		goto V
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ce
	if ce != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
V:
	aK = e
	aL = e
	aM = 0
	aN = 259
	goto S
aO:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto a3
	}
	d2 = m.G20
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_GivenExceptionMatches(m, bW, d3)
	a = m.M
	if d4 == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	bX = Fn3054(m, aG)
	a = m.M
	if bX == 0 {
		goto R
	}
	j = bX
	goto K
aP:
	d8 = m.Env.PyObject_GetAttr(m, j, bY)
	a = m.M
	k = d8
	goto aQ
aR:
	ec = m.Env.PyObject_GetAttr(m, k, b2)
	a = m.M
	z = ec
	goto aS
aT:
	b4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b4 {
		goto W
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b5
	if b5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	c = m.Env.PyObject_VectorcallMethod(m, ee, b+32, int32(-2147483645), int32(0))
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b6 {
		goto X
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b7
	if b7 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
X:
	b8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b8 {
		goto Y
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b9
	if b9 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Y:
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ca {
		goto Z
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cb
	if cb != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Z:
	if c == 0 {
		ap = 259
		aq = f
		goto f
	}
	ef = m.G26
	if q == ef {
		goto aa
	}
	eg = m.G14
	if q == eg {
		goto aa
	}
	eh = m.G5
	if q != eh {
		goto a4
	}
aa:
	ei = m.G26
	cf = base.B2i32(q == ei)
	goto T
a4:
	cc = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= cc {
		cf = cc
		goto T
	}
	al = 261
	am = d
	an = c
	goto g
a:
	cE = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[31])))
	aH = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[38])))
	ex = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, ew, aH, ex)
	a = m.M
	if O == 0 {
		goto a5
	}
	cF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cF {
		l = O
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cF + 1
	l = O
ab:
	eB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eC = m.G32
	if eB == eC {
		goto a6
	}
	cM = b + 36
	P = l
	A = 0
	cN = -2147483646
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	cO = Fn3049(m, P, cM, cN)
	a = m.M
	if A == 0 {
		goto t
	}
	cP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cP {
		goto t
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cQ
	if cQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
t:
	cR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cR {
		goto ac
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cS
	if cS != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ac:
	if cO == 0 {
		goto s
	}
	S = cO
	T = f
	U = o
	V = n
	goto A
ad:
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
	n = cB
	o = cD
	goto a
a0:
	eo = m.G26
	if d == eo {
		goto ae
	}
	ep = m.G14
	if d == ep {
		goto ae
	}
	eq = m.G5
	if d != eq {
		goto a8
	}
ae:
	er = m.G26
	cr = base.B2i32(d == er)
a9:
	if cr == 0 {
		goto ba
	}
	n = c
	o = d
	goto a
a2:
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ck {
		goto af
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	if cl != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	el = m.G14
	cm = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < cm {
		goto bb
	}
	em = m.G14
	*(*int32)(unsafe.Add(a, uint32(em))) = cm + 1
bb:
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	en = m.G14
	if 1073741823 < cn {
		n = aj
		o = en
		goto a
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = co
	cp = m.G14
	if co == 0 {
		cB = aj
		cC = d
		cD = cp
		goto ad
	}
	n = aj
	o = cp
	goto a
a8:
	cq = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= cq {
		cr = cq
		goto a9
	}
	al = 264
	am = d
	an = c
	goto g
ba:
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cs {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cs + 1
bc:
	es = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	et = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[39])))
	if r == 0 {
		cy = c
		goto bd
	}
	ct = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ct {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ct + 1
be:
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[40])))
	ak = m.Env.PyObject_VectorcallMethod(m, ev, b+32, int32(-2147483647), r)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cu {
		goto ag
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cv
	if cv != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	cw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cw {
		goto ah
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cx
	if cx != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ah:
	if ak != 0 {
		goto bf
	}
	cy = 0
bd:
	aK = 0
	aL = cy
	aM = c
	aN = 265
	goto S
bf:
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(cz <= 1073741823) {
		n = ak
		o = d
		goto a
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cA
	if cA != 0 {
		n = ak
		o = d
		goto a
	}
	cB = ak
	cC = c
	cD = d
	goto ad
a5:
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto bg
	}
	ey = m.G20
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_GivenExceptionMatches(m, cG, ez)
	a = m.M
	if eA == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cH = Fn3054(m, aH)
	a = m.M
	if cH == 0 {
		goto s
	}
	l = cH
	goto ab
a6:
	aI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cI {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cI + 1
bh:
	cJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cJ {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cJ + 1
bi:
	cK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cK {
		goto ai
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cL
	if cL != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ai:
	cM = b + 32
	P = aI
	A = aJ
	cN = 3
	goto a7
}
func Fn6854(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var al, el, d, b, em, en, bu, eo, ep, eq, P, bv, er, es, bw, bx int32
	var am, et, by, Q, bz, aX, eu, ev, bA, an, bB, bC, ao, bD, bE, bF int32
	var ew, ex, ey, ez, aY, aZ, a0, bG, bH, c, J, bI, bJ, bK, f, a1 int32
	var o, ap, K, eA, eB, bL, eC, a2, bM, a3, bN, bO, a4, a5, bP, aq int32
	var bQ, ar, bR, bS, bT, eD, a6, eE, R, bU, bV, eF, eG, eH, bW, eI int32
	var eJ, eK, bX, t, eL, bY, bZ, b0, a7, b1, eM, b2, as, b3, b4, b5 int32
	var eN, a8, eO, S, b6, b7, eP, eQ, eR, b8, j, at, L, b9, a9, ca int32
	var eS, cb, eT, eU, eV, T, U, cc, cd, ba, bb, ce, cf, au, u, av int32
	var p, cg, g, ch, ci, cj, ck, cl, cm, aw, cn, eW, eX, co, cp, cq int32
	var ax, cr, cs, ct, cu, eY, cv, eZ, cw, bc, cx, cy, cz, ay, q, r int32
	var e0, e1, cA, e2, bd, cB, be, cC, bf, cD, bg, cE, cF, e3, e4, e5 int32
	var cG, az, v, aA, cH, cI, cJ, cK, cL, cM, cN, bh, e, h, bi, bj int32
	var cO, e6, e7, cP, cQ, aB, cR, e8, cS, bk, cT, cU, V, e9, fa, fb int32
	var fc, cV, bl, cW, cX, cY, cZ, c0, c1, c2, fd, fe, ff, aC, c3, bm int32
	var c4, bn, c5, c6, W, X, c7, c8, aD, i, c9, da, db, fg, bo, s int32
	var Y, dc, fh, fi, dd, de, df, dg, dh, w, Z, aE, di, dj, aF, dk int32
	var dl, fj, bp, fk, dm, fl, aG, fm, k, dn, do, fn, fo, fp, dp, l int32
	var fq, fr, bq, br, dq, dr, ds, dt, du, N, dv, aa, fs, dw, dx, dy int32
	var dz, dA, dB, dC, dD, ft, fu, fv, dE, n, fw, fx, bs, bt, dF, dG int32
	var dH, dI, dJ, O, dK, ab, fy, fz, dL, dM, dN, dO, dP, dQ, aH, dR int32
	var dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, fA, d3, d4, fB, fC int32
	var fD, ac, ad, ae, af, ag, ah, ai, aj, d5, x, y, z, A, B, d6 int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, d7, d8 int32
	var C, D, E, F, G, H, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei int32
	var I, fE, ej, ek, aW, ak int32
	_, _, _ = fc, ff, fD
	al = 0
	el = m.G0
	d = el - 64
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	em = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch em {
	case 0:
		goto ak
	case 1:
		goto al
	case 2:
		goto am
	case 3:
		goto an
	default:
		ak = al
	}
e:
	m.G0 = d + 64
	return ak
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6244(m, l0)
	a = m.M
	ak = aW
	goto e
a:
	fE = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if fE != 0 {
		goto ao
	}
	aW = 0
	goto f
g:
	if C == 0 {
		goto k
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d9 {
		goto k
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ea
	if ea != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	if E == 0 {
		goto l
	}
	eb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eb {
		goto l
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ec
	if ec != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	if F == 0 {
		goto m
	}
	ed = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ed {
		goto m
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ee
	if ee != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	if G == 0 {
		goto n
	}
	ef = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ef {
		goto n
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eg
	if eg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
n:
	if H == 0 {
		I = D
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eh {
		I = D
		goto a
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ei
	if ei != 0 {
		I = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	I = D
	goto a
B:
	d7 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < d7 {
		C = aP
		D = aQ
		E = aS
		F = aT
		G = aU
		H = aV
		goto g
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = d8
	if d8 != 0 {
		C = aP
		D = aQ
		E = aS
		F = aT
		G = aU
		H = aV
		goto g
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	C = aP
	D = aQ
	E = aS
	F = aT
	G = aU
	H = aV
	goto g
o:
	if aK == 0 {
		C = aI
		D = aJ
		E = aL
		F = aM
		G = aN
		H = aO
		goto g
	}
	aP = aI
	aQ = aJ
	aR = aK
	aS = aL
	aT = aM
	aU = aN
	aV = aO
	goto B
b:
	d6 = 0
	aI = d6
	aJ = x
	aK = y
	aL = d6
	aM = z
	aN = A
	aO = B
	goto o
c:
	d5 = 0
	x = ah
	y = ai
	z = d5
	A = d5
	B = aj
	goto b
C:
	ah = 2205
	ai = c
	aj = 0
	goto c
D:
	ah = 2208
	ai = c
	aj = 0
	goto c
d:
	aI = ac
	aJ = ad
	aK = c
	aL = 0
	aM = ae
	aN = af
	aO = ag
	goto o
E:
	d0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d0 {
		goto F
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d1
	if d1 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	d2 = 0
	fA = Fn6713(m)
	a = m.M
	if fA != 0 {
		x = aD
		y = c
		z = h
		A = s
		B = d2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = dZ
	d3 = m.G1
	if s != 0 {
		goto ap
	}
	d4 = 29034
aq:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = d3 + d4
	fB = m.G34
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.Env.PyErr_Format(m, fC, d3+55203, d+32)
	a = m.M
	x = aD
	y = c
	z = h
	A = s
	B = d2
	goto b
G:
	x = 2210
	y = dW
	z = dX
	A = 0
	B = dY
	goto b
p:
	dW = c
	dX = h
	dY = 0
	goto G
H:
	x = 2212
	y = dT
	z = dU
	A = 0
	B = dV
	goto b
I:
	f = bG
	a1 = bH
	o = bI
	ap = bJ
	K = bK
J:
	switch a1 {
	case 0:
		goto ar
	default:
	}
	if ap != 0 {
		goto as
	}
	ay = f
	q = o
	r = K
at:
	e0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e1 = m.G11
	cA = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e0 != e1 {
		goto au
	}
	if cA <= r {
		az = ay
		v = q
		aA = r
		goto h
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(e2+r<<2)))
	cB = *(*int32)(unsafe.Add(a, uint32(bd)))
	if cB < 1073741824 {
		bf = bd
		cD = cB
		goto K
	}
	bg = bd
L:
	bh = ay
	e = bg
	h = q
	bi = 0
	bj = r + 1
av:
	cO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e6 = m.G13
	if cO == e6 {
		goto aw
	}
	e7 = m.G11
	if cO != e7 {
		goto ax
	}
	cP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cP != 2 {
		V = cP
		goto M
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cR {
		cS = cQ
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cR + 1
	e8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cS = e8
ay:
	bk = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(bk)))
	if cT <= 1073741823 {
		bn = bk
		c5 = aB
		c6 = cT
		goto N
	}
	W = bk
	X = aB
O:
	c7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c7 {
		w = W
		Z = X
		goto i
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c8
	if c8 == 0 {
		df = e
		dg = W
		dh = X
		goto P
	}
	w = W
	Z = X
i:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	if aE == 0 {
		goto q
	}
	di = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < di {
		goto q
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dj
	if dj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
q:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	if aF == 0 {
		bp = w
		goto Q
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dk {
		bp = w
		goto Q
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dl
	if dl != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
az:
	fj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bp = fj
Q:
	fk = m.G5
	dm = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[41])))
	aG = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[42])))
	fm = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, fl, aG, fm)
	a = m.M
	if bp != fk {
		goto aA
	}
	if k == 0 {
		goto aB
	}
	dn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dn {
		l = k
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dn + 1
	l = k
R:
	fq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fr = m.G32
	if fq == fr {
		goto aC
	}
	du = d + 56
	N = 0
	dv = -2147483647
	aa = l
aD:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = N
	fs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = fs
	dw = 0
	dx = Fn6211(m, aa, du, dv, dw)
	a = m.M
	if N == dw {
		goto r
	}
	dy = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dy {
		goto r
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dz
	if dz != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
r:
	dA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dA {
		goto S
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dB
	if dB != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
S:
	if dx == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn6255(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	ak = dx
	goto e
s:
	bG = aY
	bH = 0
	c = aZ
	J = a0
	bI = al
	bJ = al
	bK = al
	goto I
T:
	ew = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bG = ez
	bH = 1
	c = bE
	J = ey
	bI = bF
	bJ = ew
	bK = ex
	goto I
an:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ao
	bD = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao
	if l2 == ao {
		dT = bC
		dU = bD
		dV = ao
		goto H
	}
	bE = bC
	bF = bD
	goto T
am:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = an
	bB = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an
	if l2 == an {
		dW = bA
		dX = bB
		dY = an
		goto G
	}
	bE = bA
	bF = bB
	goto T
al:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aX
	if l2 == aX {
		goto aE
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aY = ev
	aZ = bz
	a0 = eu
	goto s
ak:
	en = m.G5
	if l2 == en {
		goto aF
	}
	bu = 2201
	if l2 == 0 {
		I = bu
		goto a
	}
	eo = m.G1
	ep = m.G16
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	m.Env.PyErr_SetString(m, eq, eo+38691)
	a = m.M
	I = bu
	goto a
aF:
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(P)+4))
	er = m.G11
	if bv == er {
		goto aG
	}
	es = m.G13
	if bv != es {
		goto aH
	}
aG:
	bw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bw {
		bx = 0
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bw + 1
	bx = 0
aI:
	aY = 0
	aZ = P
	a0 = bx
	goto s
aH:
	am = m.Env.PyObject_GetIter(m, P)
	a = m.M
	if am == 0 {
		I = 2204
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(am)+4))
	by = *(*int32)(unsafe.Add(a, uint32(et)+112))
	if by != 0 {
		aY = -1
		aZ = am
		a0 = by
		goto s
	}
	Q = 0
	aP = Q
	aQ = 2204
	aR = am
	aS = Q
	aT = Q
	aU = Q
	aV = Q
	goto B
aE:
	ah = 2206
	ai = bz
	aj = aX
	goto c
P:
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
	w = dg
	Z = dh
	goto i
ax:
	aD = 2208
	i = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if i != 0 {
		goto aJ
	}
	c9 = 0
	ac = e
	ad = aD
	ae = h
	af = c9
	ag = c9
	goto d
N:
	*(*int32)(unsafe.Add(a, uint32(bn))) = c6 + 1
	W = bn
	X = c5
	goto O
aK:
	aC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c3 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < c3 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = c3 + 1
aL:
	bm = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c4 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741824 <= c4 {
		W = bm
		X = aC
		goto O
	}
	bn = bm
	c5 = aC
	c6 = c4
	goto N
aM:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = V
	c1 = m.G1
	if V == 1 {
		goto aN
	}
	c2 = 29034
aO:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c1 + c2
	fd = m.G34
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_Format(m, fe, c1+55203, d+16)
	a = m.M
	ac = e
	ad = cW
	ae = h
	af = 0
	ag = bl
	goto d
U:
	ac = cX
	ad = cY
	ae = cZ
	af = 0
	ag = c0
	goto d
t:
	f = az
	a1 = 0
	o = v
	K = aA
	goto J
j:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cJ {
		goto V
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cK
	if cK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	cL = m.G5
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < cM {
		aW = cL
		goto f
	}
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(cN))) = cM + 1
	aW = cN
	goto f
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
h:
	cH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cH {
		goto t
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cI
	if cI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto t
as:
	cE = m.T0[ap].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if cE != 0 {
		bh = f
		e = cE
		h = o
		bi = ap
		bj = K
		goto av
	}
	cF = m.Env.PyErr_Occurred(m)
	a = m.M
	if cF == 0 {
		az = f
		v = o
		aA = K
		goto h
	}
	e3 = m.G15
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = Fn6268(m, cF, e4)
	a = m.M
	if e5 != 0 {
		goto aQ
	}
	cG = 0
	x = 2208
	y = c
	z = o
	A = cG
	B = cG
	goto b
ar:
	if J != 0 {
		goto aR
	}
	eA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eB = m.G11
	bL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eA != eB {
		goto aS
	}
	if bL <= f {
		goto j
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(eC+f<<2)))
	bM = *(*int32)(unsafe.Add(a, uint32(a2)))
	if bM < 1073741824 {
		bO = bM
		a4 = a2
		goto W
	}
	a5 = a2
X:
	aq = f + 1
	bQ = a5
aT:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bQ
	if ar == 0 {
		goto u
	}
	bR = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bR {
		goto u
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bS
	if bS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
u:
	bT = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[41])))
	a6 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[42])))
	eE = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, eD, a6, eE)
	a = m.M
	if R == 0 {
		goto aU
	}
	bU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bU {
		t = R
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bU + 1
	t = R
Y:
	eL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bY = m.Env.PyObject_IsInstance(m, eL, t)
	a = m.M
	if bY != -1 {
		goto aV
	}
	cr = t
	cs = 2205
	ct = 0
aW:
	cu = 0
	ac = cr
	ad = cs
	ae = cu
	af = cu
	ag = ct
	goto d
aU:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto aX
	}
	eI = m.G20
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_GivenExceptionMatches(m, bW, eJ)
	a = m.M
	if eK == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	bX = Fn6234(m, a6)
	a = m.M
	if bX == 0 {
		goto C
	}
	t = bX
	goto Y
aY:
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV == 0 {
		goto j
	}
	eF = m.G15
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = Fn6268(m, bV, eG)
	a = m.M
	if eH != 0 {
		goto aP
	}
	ah = 2204
	ai = c
	aj = 0
	goto c
aR:
	bP = m.T0[J].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if bP == 0 {
		goto aY
	}
	aq = f
	bQ = bP
	goto aT
W:
	*(*int32)(unsafe.Add(a, uint32(a4))) = bO + 1
	a5 = a4
	goto X
aS:
	if bL <= f {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c+f<<2+16)))
	bN = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bN {
		a5 = a3
		goto X
	}
	bO = bN
	a4 = a3
	goto W
Z:
	if 1073741823 < bc {
		goto aa
	}
	cz = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cz
	if cz != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aa:
	f = aq
	a1 = 1
	o = cw
	ap = cx
	K = cy
	goto J
aZ:
	eY = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(eY)+112))
	if cv == 0 {
		cX = g
		cY = at
		cZ = ax
		c0 = aw
		goto U
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(g)))
	cw = ax
	bc = eZ
	cx = cv
	cy = -1
	goto Z
aV:
	bZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bZ {
		goto ab
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b0
	if b0 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ab:
	if bY == 0 {
		goto a0
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < b1 {
		b2 = a7
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = b1 + 1
	eM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b2 = eM
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aq
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if as == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < b3 {
		goto v
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = b4
	if b4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ak = b2
	goto e
a0:
	b5 = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[41])))
	a8 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[43])))
	eO = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, eN, a8, eO)
	a = m.M
	if S == 0 {
		goto a2
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b6 {
		j = S
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = b6 + 1
	j = S
ac:
	at = 2208
	L = m.Env.PyList_New(m, int32(1))
	a = m.M
	if L != 0 {
		goto a3
	}
	b9 = 0
	x = at
	y = c
	z = j
	A = b9
	B = b9
	goto b
a2:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto a4
	}
	eP = m.G20
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = m.Env.PyErr_GivenExceptionMatches(m, b7, eQ)
	a = m.M
	if eR == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a4:
	b8 = Fn6234(m, a8)
	a = m.M
	if b8 == 0 {
		goto D
	}
	j = b8
	goto ac
a3:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ca {
		cb = a9
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = ca + 1
	eS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cb = eS
a5:
	eT = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(eT))) = cb
	eU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eV = m.G32
	if eU == eV {
		goto a6
	}
	au = -2147483647
	u = j
	av = d + 56
	p = 0
w:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = p
	cg = 0
	g = Fn6211(m, u, av, au, cg)
	a = m.M
	if p == cg {
		goto x
	}
	ch = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ch {
		goto x
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ci
	if ci != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	cj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cj {
		goto ad
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ck
	if ck != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ad:
	cl = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cl {
		goto ae
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cm
	if cm != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ae:
	aw = 0
	if g == aw {
		ah = at
		ai = c
		aj = aw
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eW = m.G11
	if cn == eW {
		goto a7
	}
	eX = m.G13
	if cn != eX {
		goto a8
	}
a7:
	co = *(*int32)(unsafe.Add(a, uint32(g)))
	if co <= 1073741823 {
		goto a9
	}
	ay = aq
	q = g
	r = 0
	goto at
a6:
	T = *(*int32)(unsafe.Add(a, uint32(j)+8))
	U = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cc {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cc + 1
ba:
	cd = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cd {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cd + 1
bb:
	ba = 2
	bb = d + 52
	ce = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ce {
		au = ba
		u = T
		av = bb
		p = U
		goto w
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cf
	if cf != 0 {
		au = ba
		u = T
		av = bb
		p = U
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	au = ba
	u = T
	av = bb
	p = U
	goto w
a8:
	ax = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if ax != 0 {
		goto aZ
	}
	cr = g
	cs = at
	ct = aw
	goto aW
a9:
	cp = co + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cp
	cq = 0
	cw = g
	bc = cp
	cx = cq
	cy = cq
	goto Z
K:
	*(*int32)(unsafe.Add(a, uint32(bf))) = cD + 1
	bg = bf
	goto L
au:
	if cA <= r {
		az = ay
		v = q
		aA = r
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(q+r<<2+16)))
	cC = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cC {
		bg = be
		goto L
	}
	bf = be
	cD = cC
	goto K
aQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	az = f
	v = o
	aA = K
	goto h
M:
	if V < 3 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	e9 = m.G1
	fa = m.G34
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_Format(m, fb, e9+106052, d)
	a = m.M
	cV = 0
	ac = e
	ad = 2208
	ae = h
	af = cV
	ag = cV
	goto d
aw:
	cU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cU == 2 {
		goto aK
	}
	V = cU
	goto M
bc:
	bl = 0
	cW = 2208
	if bl <= V {
		goto aM
	}
	cX = e
	cY = cW
	cZ = h
	c0 = bl
	goto U
aN:
	c2 = 106588
	goto aO
aJ:
	da = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < da {
		goto af
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = db
	if db != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
af:
	fg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(fg)+112))
	s = m.T0[bo].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if s == 0 {
		dZ = 0
		goto E
	}
	Y = m.T0[bo].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if Y == 0 {
		dZ = 1
		goto E
	}
	dc = 0
	fh = m.T0[bo].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	fi = Fn6716(m, fh, 2)
	a = m.M
	if fi < dc {
		aI = dc
		aJ = aD
		aK = c
		aL = Y
		aM = h
		aN = s
		aO = i
		goto o
	}
	dd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dd {
		w = Y
		Z = s
		goto i
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = de
	if de != 0 {
		w = Y
		Z = s
		goto i
	}
	df = i
	dg = Y
	dh = s
	goto P
aA:
	if k == 0 {
		goto bd
	}
	dC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dC {
		n = k
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dC + 1
	n = k
ag:
	fw = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fx = m.G32
	if fw == fx {
		goto be
	}
	dJ = d + 56
	O = 0
	dK = -2147483646
	ab = n
bf:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = O
	fy = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = fz
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = fy
	dL = 0
	dM = Fn6211(m, ab, dJ, dK, dL)
	a = m.M
	if O == dL {
		goto y
	}
	dN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dN {
		goto y
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dO
	if dO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
y:
	dP = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dP {
		goto ah
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dQ
	if dQ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ah:
	if dM == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bj
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aH == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dR = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dR {
		goto A
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dS
	if dS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	ak = dM
	goto e
aB:
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do == 0 {
		goto bg
	}
	fn = m.G20
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_GivenExceptionMatches(m, do, fo)
	a = m.M
	if fp == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	dp = Fn6234(m, aG)
	a = m.M
	if dp == 0 {
		goto p
	}
	l = dp
	goto R
aC:
	bq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	br = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dq {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dq + 1
bh:
	dr = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dr {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = dr + 1
bi:
	ds = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ds {
		goto ai
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dt
	if dt != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ai:
	du = d + 52
	N = br
	dv = 2
	aa = bq
	goto aD
z:
	dT = c
	dU = h
	dV = 0
	goto H
bd:
	dD = m.Env.PyErr_Occurred(m)
	a = m.M
	if dD == 0 {
		goto bj
	}
	ft = m.G20
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_GivenExceptionMatches(m, dD, fu)
	a = m.M
	if fv == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bj:
	dE = Fn6234(m, aG)
	a = m.M
	if dE == 0 {
		goto z
	}
	n = dE
	goto ag
be:
	bs = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dF {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = dF + 1
bk:
	dG = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dG {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = dG + 1
bl:
	dH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dH {
		goto aj
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dI
	if dI != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aj:
	dJ = d + 52
	O = bt
	dK = 3
	ab = bs
	goto bf
ap:
	d4 = 106588
	goto aq
ao:
	ej = 0
	Fn6671(m, ej)
	a = m.M
	ek = m.G1
	Fn6231(m, ek+15129, I, ek+2714)
	a = m.M
	aW = ej
	goto f
}
func Fn6878(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aU, db, b, e, dc, dd, aV, de, df, dg, aW, dh, au, di, N, aX int32
	var aY, dj, dk, dl, aZ, a0, k, dm, a1, av, dn, a2, do, dp, E, dq int32
	var dr, aw, ax, a3, a4, a5, a6, O, a7, F, a8, ds, a9, P, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, dt, af, bk, bl, d, bm, du, dv int32
	var bn, bo, ag, bp, dw, bq, ay, br, bs, Q, dx, dy, dz, dA, bt, bu int32
	var bv, dB, dC, dD, ah, bw, az, bx, by, bz, aA, R, S, bA, bB, j int32
	var bC, bD, dE, aB, r, T, dF, dG, bE, bF, bG, bH, bI, U, G, dH int32
	var bJ, dI, aC, dJ, V, bK, bL, dK, dL, dM, bM, q, dN, bN, dO, bO int32
	var dP, dQ, l, bP, bQ, dR, bR, aD, dS, bS, dT, dU, H, bT, dV, dW int32
	var aE, aF, bU, bV, bW, bX, bY, bZ, W, I, b0, n, b1, b2, b3, b4 int32
	var b5, b6, dX, dY, dZ, d0, b7, b8, b9, ca, y, cb, d1, d2, d3, d4 int32
	var d5, z, cc, d6, d7, cd, ce, cf, cg, ch, ci, A, aG, d8, cj, d9 int32
	var ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, X, g, el, ck, aH int32
	var em, cl, en, eo, f, cm, aI, cn, aJ, ep, co, cp, eq, er, es, et int32
	var eu, ev, ew, ex, ey, ez, eA, ai, eB, aj, aK, cq, h, eC, cr, aL int32
	var eD, cs, eE, eF, B, aM, i, ct, cu, aN, eG, cv, cw, eH, eI, eJ int32
	var eK, eL, eM, eN, eO, eP, eQ, eR, ak, eS, aO, al, cx, o, am, eT int32
	var eU, eV, eW, cy, an, eX, eY, eZ, cz, aP, aQ, aR, cA, Y, cB, cC int32
	var cD, cE, cF, cG, cH, e0, e1, Z, cI, cJ, ao, aS, cK, cL, ap, cM int32
	var cN, aq, ar, as, at, cO, cP, cQ, cR, cS, cT, cU, e2, cV, cW, e3 int32
	var e4, e5, J, K, L, aa, C, D, cX, cY, cZ, c0, aT, s, p, t int32
	var u, v, c1, c2, ab, ac, ad, ae, c3, c4, c5, c6, w, x, c7, c8 int32
	var c, e6, c9, e7, da int32
	_, _, _ = dA, dD, e5
	aU = 0
	db = m.G0
	b = db - 80
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aU
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dc {
	case 0:
		goto ac
	case 1:
		goto ad
	default:
		da = aU
	}
ae:
	m.G0 = b + 80
	return da
q:
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	da = e7
	goto ae
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6244(m, l0)
	a = m.M
	goto q
a:
	e6 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if e6 == 0 {
		goto c
	}
	Fn6671(m, 0)
	a = m.M
	c9 = m.G1
	Fn6231(m, c9+65046, c, c9+2714)
	a = m.M
	goto c
d:
	if x == 0 {
		c = w
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c7 {
		c = w
		goto a
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c8
	if c8 != 0 {
		c = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	c = w
	goto a
r:
	if ae == 0 {
		goto h
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c3 {
		goto h
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = c4
	if c4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
h:
	if ab == 0 {
		w = ac
		x = ad
		goto d
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c5 {
		w = ac
		x = ad
		goto d
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = c6
	if c6 != 0 {
		w = ac
		x = ad
		goto d
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	w = ac
	x = ad
	goto d
b:
	c1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c1 {
		goto s
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c2
	if c2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	ab = s
	ac = t
	ad = v
	ae = u
	goto r
t:
	aT = 0
	s = aT
	p = cZ
	t = c0
	u = aT
	v = aT
	goto b
i:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	du = m.G13
	if bm == du {
		goto af
	}
	dv = m.G11
	if bm != dv {
		goto ag
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bn != 2 {
		Q = bn
		goto u
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bp {
		bq = bo
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bp + 1
	dw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bq = dw
ah:
	ay = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	br = *(*int32)(unsafe.Add(a, uint32(ay)))
	if br <= 1073741823 {
		by = ag
		bz = br
		aA = ay
		goto v
	}
	R = ag
	S = ay
w:
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bA {
		U = R
		G = S
		goto g
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bB
	if bB == 0 {
		bG = d
		bH = R
		bI = S
		goto x
	}
	U = R
	G = S
g:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = U
	dH = m.G5
	if G == dH {
		goto y
	}
	bJ = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[41])))
	aC = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[46])))
	dJ = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, dI, aC, dJ)
	a = m.M
	if V == 0 {
		goto ai
	}
	bK = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bK {
		q = V
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bK + 1
	q = V
z:
	dN = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[47])))
	dO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bO == 0 {
		goto aj
	}
	dP = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, q, bN)
	a = m.M
	l = dP
ak:
	if l != 0 {
		goto al
	}
	cZ = q
	c0 = 2385
	goto t
j:
	dm = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[45])))
	av = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dn = *(*int32)(unsafe.Add(a, uint32(av)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if a2 == 0 {
		goto am
	}
	do = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, av, a1)
	a = m.M
	E = do
an:
	if E != 0 {
		goto ao
	}
	cZ = k
	c0 = 2384
	goto t
ad:
	if l2 != 0 {
		goto ap
	}
	c = 2384
	goto a
ac:
	dd = m.G5
	if l2 == dd {
		goto aq
	}
	aV = 2381
	if l2 == 0 {
		c = aV
		goto a
	}
	de = m.G1
	df = m.G16
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	m.Env.PyErr_SetString(m, dg, de+67704)
	a = m.M
	c = aV
	goto a
aq:
	aW = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[41])))
	au = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[44])))
	di = *(*int32)(unsafe.Add(a, uint32(au)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dh, au, di)
	a = m.M
	if N == 0 {
		goto ar
	}
	aX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aX {
		k = N
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aX + 1
	k = N
	goto j
ar:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto A
	}
	dj = m.G20
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_GivenExceptionMatches(m, aY, dk)
	a = m.M
	if dl != 0 {
		goto as
	}
	c = 2384
	goto a
A:
	aZ = Fn6234(m, au)
	a = m.M
	if aZ != 0 {
		k = aZ
		goto j
	}
	c = 2384
	goto a
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
ap:
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < a0 {
		d = l2
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = a0 + 1
	d = l2
	goto i
am:
	dp = m.Env.PyObject_GetAttr(m, av, a1)
	a = m.M
	E = dp
	goto an
ao:
	dq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dr = m.G32
	if dq == dr {
		goto at
	}
	O = k
	a7 = -2147483646
	F = 0
	a8 = b + 52
au:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F
	ds = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ds
	a9 = 0
	P = Fn6211(m, O, a8, a7, a9)
	a = m.M
	if F == a9 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ba {
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bb
	if bb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	bc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bc {
		goto B
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bd
	if bd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
B:
	be = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < be {
		goto C
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bf
	if bf != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
C:
	bg = 2384
	if P == 0 {
		c = bg
		goto a
	}
	bh = Fn6676(m, l0, P, b+76)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bi {
		goto D
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bj
	if bj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
D:
	if bh == 1 {
		goto av
	}
	if bh != 0 {
		c = bg
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	d = dt
	goto i
at:
	aw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a3 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a3 + 1
aw:
	a4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a4 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a4 + 1
ax:
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a5 {
		goto E
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	if a6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	O = aw
	a7 = 3
	F = ax
	a8 = b + 48
	goto au
av:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if af == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bk = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bk {
		goto l
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bl
	if bl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto q
e:
	cX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cX {
		c = D
		goto a
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cY
	if cY != 0 {
		c = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	c = D
	goto a
f:
	aa = 0
	if J == aa {
		ab = aa
		ac = K
		ad = aa
		ae = L
		goto r
	}
	s = aa
	p = J
	t = K
	u = L
	v = aa
	goto b
F:
	cR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cR {
		goto G
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cS
	if cS != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	cT = 0
	cU = 2384
	e2 = Fn6713(m)
	a = m.M
	if e2 != 0 {
		J = r
		K = cU
		L = cT
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cQ
	cV = m.G1
	if r != 0 {
		goto ay
	}
	cW = 29034
az:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cV + cW
	e3 = m.G34
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = m.Env.PyErr_Format(m, e4, cV+55203, b+32)
	a = m.M
	J = r
	K = cU
	L = cT
	goto f
H:
	cO = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cO {
		J = aq
		K = ar
		L = at
		goto f
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cP
	if cP != 0 {
		J = aq
		K = ar
		L = at
		goto f
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	J = aq
	K = ar
	L = at
	goto f
x:
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	U = bH
	G = bI
	goto g
ag:
	j = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if j != 0 {
		goto aA
	}
	C = d
	D = 2384
	goto e
v:
	*(*int32)(unsafe.Add(a, uint32(aA))) = bz + 1
	R = by
	S = aA
	goto w
aB:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bw {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bw + 1
aC:
	az = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741824 <= bx {
		R = ah
		S = az
		goto w
	}
	by = ah
	bz = bx
	aA = az
	goto v
u:
	if Q < 3 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	dx = m.G1
	dy = m.G34
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_Format(m, dz, dx+106052, b)
	a = m.M
	C = d
	D = 2384
	goto e
af:
	bs = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bs == 2 {
		goto aB
	}
	Q = bs
	goto u
aD:
	bt = 2384
	if Q < 0 {
		C = d
		D = bt
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	bu = m.G1
	if Q == 1 {
		goto aE
	}
	bv = 29034
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bu + bv
	dB = m.G34
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_Format(m, dC, bu+55203, b+16)
	a = m.M
	C = d
	D = bt
	goto e
aE:
	bv = 106588
	goto aF
aA:
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		goto I
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bD
	if bD != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	dE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(dE)+112))
	r = m.T0[aB].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if r == 0 {
		cQ = 0
		goto F
	}
	T = m.T0[aB].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if T == 0 {
		cQ = 1
		goto F
	}
	dF = m.T0[aB].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	dG = Fn6716(m, dF, 2)
	a = m.M
	if !(0 <= dG) {
		aq = r
		ar = 2384
		as = j
		at = T
		goto H
	}
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bE {
		U = r
		G = T
		goto g
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bF
	if bF != 0 {
		U = r
		G = T
		goto g
	}
	bG = j
	bH = r
	bI = T
	goto x
aG:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cd
	if ap == 0 {
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cM {
		goto c
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cN
	if cN != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto c
y:
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(A)+4))
	d8 = m.G33
	if aG != d8 {
		goto aH
	}
	cj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cj {
		g = A
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cj + 1
	d9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = d9
m:
	if X != 0 {
		g = X
		goto J
	}
	c = 2387
	goto a
ai:
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		goto K
	}
	dK = m.G20
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_GivenExceptionMatches(m, bL, dL)
	a = m.M
	if dM != 0 {
		goto aI
	}
	c = 2385
	goto a
K:
	bM = Fn6234(m, aC)
	a = m.M
	if bM != 0 {
		q = bM
		goto z
	}
	c = 2385
	goto a
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
aj:
	dQ = m.Env.PyObject_GetAttr(m, q, bN)
	a = m.M
	l = dQ
	goto ak
al:
	bP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bP {
		goto L
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bQ
	if bQ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
L:
	dR = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[48])))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dS = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if bS == 0 {
		goto aJ
	}
	dT = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, aD, bR)
	a = m.M
	H = dT
aK:
	if H != 0 {
		goto aL
	}
	bT = 0
	aq = bT
	ar = 2385
	as = l
	at = bT
	goto H
aJ:
	dU = m.Env.PyObject_GetAttr(m, aD, bR)
	a = m.M
	H = dU
	goto aK
aL:
	dV = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dW = m.G32
	if dV == dW {
		goto aM
	}
	bY = b + 52
	bZ = -2147483647
	W = l
	I = 0
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	b0 = 0
	n = Fn6211(m, W, bY, bZ, b0)
	a = m.M
	if I == b0 {
		goto n
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b1 {
		goto n
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b2
	if b2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	b3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b3 {
		goto M
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b4
	if b4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
M:
	b5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b5 {
		goto N
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b6
	if b6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
N:
	if n != 0 {
		goto aO
	}
	c = 2385
	goto a
aM:
	aE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bU {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bU + 1
aP:
	bV = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bV {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bV + 1
aQ:
	bW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bW {
		goto O
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bX
	if bX != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	bY = b + 48
	bZ = 2
	W = aE
	I = aF
	goto aN
aO:
	dX = m.G26
	if n == dX {
		goto P
	}
	dY = m.G14
	if n == dY {
		goto P
	}
	dZ = m.G5
	if n != dZ {
		goto aR
	}
P:
	d0 = m.G26
	b8 = base.B2i32(n == d0)
aS:
	b9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b9 {
		goto Q
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ca
	if ca != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Q:
	if b8 == 0 {
		goto y
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cb {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cb + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	d1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d3 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d1
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d4
	d5 = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[49])))
	if z == 0 {
		ci = y
		goto aU
	}
	cc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cc {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cc + 1
aV:
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[50])))
	cd = m.Env.PyObject_VectorcallMethod(m, d7, b+48, int32(-2147483644), z)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ce {
		goto R
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cf
	if cf != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
R:
	cg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cg {
		goto S
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ch
	if ch != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
S:
	if cd != 0 {
		goto aG
	}
	ci = 0
aU:
	w = 2391
	x = ci
	goto d
aR:
	b7 = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= b7 {
		b8 = b7
		goto aS
	}
	C = n
	D = 2385
	goto e
J:
	el = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[51])))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+20))
	em = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if cl == 0 {
		goto aW
	}
	en = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, aH, ck)
	a = m.M
	f = en
aX:
	cm = 2388
	aI = 0
	if f != 0 {
		goto aY
	}
	cn = 0
	s = cn
	p = g
	t = cm
	u = cn
	v = aI
	goto b
aH:
	ea = m.G27
	if aG == ea {
		eb = m.G27
		ec = *(*int32)(unsafe.Add(a, uint32(eb)+44))
		ed = m.T0[ec].(func(*base.Module, int32) int32)(m, A)
		a = m.M
		X = ed
		goto m
	}
	ee = m.G25
	if aG == ee {
		ef = m.G25
		eg = *(*int32)(unsafe.Add(a, uint32(ef)+44))
		eh = m.T0[eg].(func(*base.Module, int32) int32)(m, A)
		a = m.M
		X = eh
		goto m
	}
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[52])))
	ek = m.Env.PyObject_Format(m, A, ej)
	a = m.M
	X = ek
	goto m
aW:
	eo = m.Env.PyObject_GetAttr(m, aH, ck)
	a = m.M
	f = eo
	goto aX
aY:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ep = m.G33
	if aJ != ep {
		goto aZ
	}
	co = *(*int32)(unsafe.Add(a, uint32(f)))
	if co <= 1073741823 {
		goto a0
	}
	h = f
o:
	eC = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[53])))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	eD = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(eD)+72))
	if cs == 0 {
		goto a1
	}
	eE = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, aL, cr)
	a = m.M
	B = eE
a2:
	aM = 2389
	if B != 0 {
		goto a3
	}
	s = h
	p = g
	t = aM
	u = 0
	v = aI
	goto b
T:
	if 1073741823 < aK {
		h = aj
		goto o
	}
	cq = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cq
	if cq != 0 {
		h = aj
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = aj
	goto o
aZ:
	eq = m.G27
	if aJ != eq {
		goto a4
	}
	er = m.G27
	es = *(*int32)(unsafe.Add(a, uint32(er)+44))
	et = m.T0[es].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ai = et
U:
	if ai != 0 {
		goto a5
	}
	s = 0
	p = g
	t = cm
	u = f
	v = aI
	goto b
a0:
	cp = co + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cp
	aj = f
	aK = cp
	goto T
a4:
	eu = m.G25
	if aJ == eu {
		ev = m.G25
		ew = *(*int32)(unsafe.Add(a, uint32(ev)+44))
		ex = m.T0[ew].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		ai = ex
		goto U
	}
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[52])))
	eA = m.Env.PyObject_Format(m, f, ez)
	a = m.M
	ai = eA
	goto U
a5:
	eB = *(*int32)(unsafe.Add(a, uint32(f)))
	aj = ai
	aK = eB
	goto T
a1:
	eF = m.Env.PyObject_GetAttr(m, aL, cr)
	a = m.M
	B = eF
	goto a2
a3:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	i = Fn6211(m, B, b+48|4, -2147483648, 0)
	a = m.M
	if i == 0 {
		s = h
		p = g
		t = aM
		u = B
		v = 0
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ct {
		goto V
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cu
	if cu != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
V:
	aN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eG = m.G33
	if aN != eG {
		goto a6
	}
	cv = *(*int32)(unsafe.Add(a, uint32(i)))
	if cv <= 1073741823 {
		goto a7
	}
	o = i
p:
	am = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	cy = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	an = 7
	eX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	eY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aP = 25
	aQ = 31
	aR = 2
	cA = *(*int32)(unsafe.Add(a, uint32(o)+16))
	Y = Fn6725(m, b+48, an, eX+eY+eZ+89, cz<<(uint(aP)%32)>>(uint(aQ)%32)+int32(uint32(cz)>>(uint(aR)%32))&an|(cy<<(uint(aP)%32)>>(uint(aQ)%32)+int32(uint32(cy)>>(uint(aR)%32))&an)|(cA<<(uint(aP)%32)>>(uint(aQ)%32)+int32(uint32(cA)>>(uint(aR)%32))&an))
	a = m.M
	if Y != 0 {
		goto a8
	}
	s = h
	p = g
	t = 2387
	u = o
	v = 0
	goto b
W:
	if 1073741823 < aO {
		o = al
		goto p
	}
	cx = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cx
	if cx != 0 {
		o = al
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	o = al
	goto p
a6:
	eH = m.G27
	if aN != eH {
		goto a9
	}
	eI = m.G27
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+44))
	eK = m.T0[eJ].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	ak = eK
X:
	if ak != 0 {
		goto ba
	}
	s = h
	p = g
	t = aM
	u = 0
	v = i
	goto b
a7:
	cw = cv + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = cw
	aO = cw
	al = i
	goto W
a9:
	eL = m.G25
	if aN == eL {
		eM = m.G25
		eN = *(*int32)(unsafe.Add(a, uint32(eM)+44))
		eO = m.T0[eN].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		ak = eO
		goto X
	}
	eP = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[52])))
	eR = m.Env.PyObject_Format(m, i, eQ)
	a = m.M
	ak = eR
	goto X
ba:
	eS = *(*int32)(unsafe.Add(a, uint32(i)))
	aO = eS
	al = ak
	goto W
a8:
	cB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cB {
		goto Y
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cC
	if cC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	cD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cD {
		goto Z
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cE
	if cE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Z:
	cF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cF {
		goto aa
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cG
	if cG != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aa:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y
	e0 = m.G6
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	Z = Fn6211(m, e1, b+44, -2147483647, cH)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cI {
		goto ab
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cJ
	if cJ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ab:
	ao = 2386
	if Z == 0 {
		c = ao
		goto a
	}
	aS = 0
	Fn6267(m, Z, aS, aS, aS)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cK {
		c = ao
		goto a
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cL
	if cL != 0 {
		c = ao
		goto a
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	c = ao
	goto a
ay:
	cW = 106588
	goto az
}
func Fn7964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a5, dj, b, dk, aR, aS, a6, dl, dm, p, an, dn, do, dp, ao, a7 int32
	var c, dq, a8, dr, a9, ds, ap, dt, du, dv, ba, bb, dw, g, bc, dx int32
	var dy, bd, dz, dA, dB, f, Q, be, bf, dC, dD, dE, dF, bg, bh, aT int32
	var bi, q, bj, bk, dG, aU, dH, R, bl, bm, dI, dJ, dK, bn, h, dL int32
	var bo, dM, bp, dN, dO, i, aV, bq, br, dP, dQ, aW, aX, bs, bt, bu int32
	var bv, bw, S, A, bx, by, j, bz, bA, bB, bC, T, aY, d, dR, bD int32
	var dS, bE, dT, dU, B, bF, bG, bH, bI, dV, aZ, dW, U, bJ, bK, dX int32
	var dY, dZ, bL, k, bM, d0, a0, d1, V, bN, bO, d2, d3, d4, bP, r int32
	var bQ, d5, s, bR, d6, d7, e, bS, bT, bU, bV, bW, bX, bY, bZ, a1 int32
	var b0, b1, b2, b3, b4, b5, d8, a2, d9, W, b6, b7, ea, eb, ec, b8 int32
	var t, aq, ed, ee, ef, u, b9, eg, eh, v, ca, cb, cc, cd, ce, cf int32
	var cg, ch, ci, cj, ei, ck, ej, cl, ek, el, cm, cn, co, cp, cq, ar int32
	var em, en, eo, w, cr, ep, eq, x, cs, ct, cu, cv, cw, er, cx, es int32
	var cy, et, eu, cz, cA, cB, cC, ev, cD, ew, cE, ex, ey, cF, cG, cH int32
	var cI, cJ, l, ez, eA, eB, cK, eC, cL, eD, eE, C, a3, cM, cN, eF int32
	var eG, cO, eH, cP, eI, eJ, D, cQ, cR, eK, eL, eM, cS, eN, cT, eO int32
	var cU, eP, eQ, X, eR, cV, eS, cW, eT, eU, as, cX, at, E, F, cY int32
	var au, av, aw, G, cZ, c0, c1, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, c2, c3, H, I, J, K, L, N, aK, aL, aM, aN int32
	var aO, aP, c4, c5, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, c6, c7 int32
	var ai, O, P, n, c8, c9, da, a4, aj, ak, al, db, dc, y, z, dd int32
	var de, df, o, aQ, dg, dh, di, am int32
	var eV int64
	_, _ = dp, dv
	a5 = 0
	dj = m.G0
	b = dj - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5
	dk = m.G1
	eV = *(*int64)(unsafe.Add(a, uint32(dk)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eV
	if l3 == a5 {
		goto p
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aR < 0 {
		goto b
	}
	if aR == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ap + 16410
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap + 106588
	dt = m.G16
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, ap+105968, b)
	a = m.M
b:
	di = m.G1
	Fn7800(m, di+16370, 213, di+2662)
	a = m.M
	am = 0
d:
	m.G0 = b + 96
	return am
r:
	if g == 0 {
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dx = m.G9
	dy = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[60])))
	if bc == dx {
		goto ab
	}
	dz = m.G10
	if bc != dz {
		goto ac
	}
ab:
	dA = Fn7942(m, g, bd)
	a = m.M
	f = dA
ad:
	if f != 0 {
		goto ae
	}
	Q = 0
	aD = 214
	aE = Q
	aF = g
	aG = Q
	aH = Q
	aI = Q
	aJ = Q
af:
	c2 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < c2 {
		H = aD
		I = aE
		J = aG
		K = aH
		L = aI
		N = aJ
		goto f
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = c3
	if c3 != 0 {
		H = aD
		I = aE
		J = aG
		K = aH
		L = aI
		N = aJ
		goto f
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	H = aD
	I = aE
	J = aG
	K = aH
	L = aI
	N = aJ
f:
	if L == 0 {
		Y = H
		Z = I
		aa = J
		ab = K
		ac = N
		goto j
	}
	aK = H
	aL = I
	aM = J
	aN = K
	aO = L
	aP = N
ag:
	c4 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < c4 {
		Y = aK
		Z = aL
		aa = aM
		ab = aN
		ac = aP
		goto j
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = c5
	if c5 != 0 {
		Y = aK
		Z = aL
		aa = aM
		ab = aN
		ac = aP
		goto j
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	Y = aK
	Z = aL
	aa = aM
	ab = aN
	ac = aP
j:
	if ab == 0 {
		ai = Y
		O = Z
		P = aa
		n = ac
		goto g
	}
	ad = Y
	ae = Z
	af = aa
	ag = ab
	ah = ac
s:
	c6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c6 {
		ai = ad
		O = ae
		P = af
		n = ah
		goto g
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c7
	if c7 != 0 {
		ai = ad
		O = ae
		P = af
		n = ah
		goto g
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	ai = ad
	O = ae
	P = af
	n = ah
g:
	if n == 0 {
		goto k
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c8 {
		goto k
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c9
	if c9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	da = m.G1
	Fn7800(m, da+16370, ai, da+2662)
	a = m.M
	a4 = 0
	if O == a4 {
		y = P
		z = a4
		goto l
	}
	aj = O
	ak = P
	al = a4
t:
	db = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < db {
		y = ak
		z = al
		goto l
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dc
	if dc != 0 {
		y = ak
		z = al
		goto l
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	y = ak
	z = al
l:
	if y == 0 {
		o = z
		goto h
	}
	dd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dd {
		o = z
		goto h
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = de
	if de != 0 {
		o = z
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	o = z
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aQ == 0 {
		am = o
		goto d
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dg {
		am = o
		goto d
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dh
	if dh != 0 {
		am = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	am = o
	goto d
ah:
	dw = m.Env.PyObject_GetAttr(m, c, a8)
	a = m.M
	g = dw
	goto r
ai:
	if p == 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ba {
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bb
	if bb != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
m:
	dq = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[59])))
	dr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(dr)+72))
	if a9 == 0 {
		goto ah
	}
	ds = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, c, a8)
	a = m.M
	g = ds
	goto r
p:
	if l2 != 1 {
		goto aa
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a7 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a7 + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao
	c = ao
	goto m
q:
	dl = m.G1
	dm = Fn7931(m, l3, l1+l2<<2, b+64, b+60, l2, aR, dl+16410)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dm < 0 {
		goto ai
	}
	if l2 != 0 {
		c = p
		goto m
	}
	if p != 0 {
		c = p
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an + 16410
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an + 106588
	dn = m.G16
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_Format(m, do, an+105968, b+32)
	a = m.M
	goto b
Z:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < a6 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = a6 + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	goto q
e:
	df = m.G1
	Fn7800(m, df+16370, 214, df+2662)
	a = m.M
	o = 0
	goto h
ac:
	dB = m.Env.PyObject_GetItem(m, g, bd)
	a = m.M
	f = dB
	goto ad
ae:
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < be {
		goto u
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	if bf != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	dC = m.G26
	if f == dC {
		goto v
	}
	dD = m.G14
	if f == dD {
		goto v
	}
	dE = m.G5
	if f != dE {
		goto al
	}
v:
	dF = m.G26
	bi = base.B2i32(f == dF)
am:
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if bi != 0 {
		goto an
	}
	if 1073741823 < q {
		goto w
	}
	bj = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bj
	if bj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	bk = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[61])))
	aU = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[62])))
	dH = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, dG, aU, dH)
	a = m.M
	if R == 0 {
		goto ao
	}
	bl = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bl {
		h = R
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bl + 1
	h = R
x:
	dL = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[63])))
	dM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if bp == 0 {
		goto ap
	}
	dN = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, h, bo)
	a = m.M
	i = dN
aq:
	if i != 0 {
		goto ar
	}
	aV = 0
	ad = 214
	ae = aV
	af = aV
	ag = h
	ah = aV
	goto s
al:
	bg = 0
	bh = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if bg <= bh {
		bi = bh
		goto am
	}
	aT = 0
	H = 214
	I = aT
	J = aT
	K = bg
	L = f
	N = aT
	goto f
a:
	dR = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[64])))
	dS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if bE == 0 {
		goto as
	}
	dT = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, c, bD)
	a = m.M
	B = dT
at:
	if B != 0 {
		goto au
	}
	E = 215
	F = 0
c:
	cY = m.G1
	Fn7800(m, cY+16370, E, cY+2662)
	a = m.M
	aj = d
	ak = F
	al = 0
	goto t
y:
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	d = aY
	goto a
an:
	if 1073741823 < q {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q + 1
	if q == 1073741823 {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q == 0 {
		aY = f
		goto y
	}
	d = f
	goto a
ao:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto av
	}
	dI = m.G20
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_GivenExceptionMatches(m, bm, dJ)
	a = m.M
	if dK == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	bn = Fn7803(m, aU)
	a = m.M
	if bn != 0 {
		h = bn
		goto x
	}
	goto e
ap:
	dO = m.Env.PyObject_GetAttr(m, h, bo)
	a = m.M
	i = dO
	goto aq
ar:
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		goto z
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = br
	if br != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	dP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dQ = m.G32
	if dP == dQ {
		goto aw
	}
	bw = b + 68
	S = i
	A = 0
	bx = -2147483648
ax:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	j = Fn7799(m, S, bw, bx)
	a = m.M
	if A == by {
		goto n
	}
	bz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bz {
		goto n
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bA
	if bA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	bB = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bB {
		goto A
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bC
	if bC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
A:
	if j == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		d = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = T + 1
	if T == 1073741823 {
		d = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		d = j
		goto a
	}
	aY = j
	goto y
aw:
	aW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bs {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bs + 1
ay:
	bt = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bt {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bt + 1
az:
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bu {
		goto B
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bv
	if bv != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	bw = b + 64
	S = aW
	A = aX
	bx = 1
	goto ax
as:
	dU = m.Env.PyObject_GetAttr(m, c, bD)
	a = m.M
	B = dU
	goto at
o:
	if ay == 0 {
		H = ax
		I = d
		J = az
		K = aA
		L = aB
		N = aC
		goto f
	}
	aD = ax
	aE = d
	aF = ay
	aG = az
	aH = aA
	aI = aB
	aJ = aC
	goto af
i:
	cZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cZ {
		goto C
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c0
	if c0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
C:
	c1 = 0
	ax = au
	ay = av
	az = aw
	aA = c1
	aB = c1
	aC = 0
	goto o
au:
	bF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bF {
		goto D
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bG
	if bG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
D:
	if d != B {
		goto aA
	}
	l = 0
aB:
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[65])))
	if eA == 0 {
		goto E
	}
	eB = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[66])))
	eC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(eC)+72))
	if cL == 0 {
		goto aC
	}
	eD = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, c, cK)
	a = m.M
	C = eD
aD:
	a3 = 229
	if C == 0 {
		E = a3
		F = l
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cM {
		goto F
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cN
	if cN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
F:
	eF = m.G5
	if C == eF {
		goto aE
	}
	eG = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[67])))
	eH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(eH)+72))
	if cP == 0 {
		goto aF
	}
	eI = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, c, cO)
	a = m.M
	D = eI
aG:
	if D == 0 {
		E = a3
		F = l
		goto c
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cQ {
		goto G
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cR
	if cR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	eK = m.G5
	if D != eK {
		goto E
	}
aE:
	eL = m.G12
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	cS = 0
	Fn7835(m, eM, cS, cS)
	a = m.M
	E = a3
	F = l
	goto c
aA:
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bH {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bH + 1
aH:
	bI = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[61])))
	aZ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[68])))
	dW = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, dV, aZ, dW)
	a = m.M
	if U == 0 {
		goto aI
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bJ {
		k = U
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bJ + 1
	k = U
H:
	bM = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[61])))
	a0 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[69])))
	d1 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, d0, a0, d1)
	a = m.M
	if V == 0 {
		goto aJ
	}
	bN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bN {
		r = V
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bN + 1
	r = V
I:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	bQ = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d5
	s = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[71])))
	if s != 0 {
		goto aK
	}
	b0 = r
	b1 = d
	b2 = k
aL:
	b3 = 0
	ax = 216
	ay = b0
	az = b3
	aA = b3
	aB = b1
	aC = b2
	goto o
J:
	aK = cH
	aL = d
	aM = cI
	aN = 0
	aO = d
	aP = cJ
	goto ag
K:
	cG = 0
	cH = 216
	cI = cG
	cJ = cG
	goto J
aI:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto aM
	}
	dX = m.G20
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_GivenExceptionMatches(m, bK, dY)
	a = m.M
	if dZ == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	bL = Fn7803(m, aZ)
	a = m.M
	if bL == 0 {
		goto K
	}
	k = bL
	goto H
L:
	cH = 216
	cI = 0
	cJ = k
	goto J
aJ:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto aN
	}
	d2 = m.G20
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_GivenExceptionMatches(m, bO, d3)
	a = m.M
	if d4 == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	bP = Fn7803(m, a0)
	a = m.M
	if bP == 0 {
		goto L
	}
	r = bP
	goto I
aO:
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b4 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b4 + 1
aP:
	b5 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[61])))
	a2 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[72])))
	d9 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, d8, a2, d9)
	a = m.M
	if W == 0 {
		goto aQ
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b6 {
		t = W
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = b6 + 1
	t = W
M:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	aq = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ef
	u = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[76])))
	if u != 0 {
		goto aR
	}
	ch = t
	ci = e
aS:
	cj = 0
	ax = 217
	ay = ch
	az = e
	aA = ci
	aB = cj
	aC = cj
	goto o
aK:
	bR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bR {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bR + 1
aT:
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[77])))
	e = m.Env.PyObject_VectorcallMethod(m, d7, b+64, int32(-2147483645), s)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bS {
		goto N
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bT
	if bT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	bU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bU {
		goto O
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bV
	if bV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
O:
	bW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bW {
		goto P
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bX
	if bX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	bY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bY {
		goto Q
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bZ
	if bZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Q:
	if e != 0 {
		goto aO
	}
	a1 = 0
	b0 = a1
	b1 = a1
	b2 = a1
	goto aL
R:
	ad = 221
	ae = d
	af = e
	ag = e
	ah = 0
	goto s
aQ:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto aU
	}
	ea = m.G20
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_GivenExceptionMatches(m, b7, eb)
	a = m.M
	if ec == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	b8 = Fn7803(m, a2)
	a = m.M
	if b8 == 0 {
		goto R
	}
	t = b8
	goto M
aV:
	ei = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[66])))
	ej = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(ej)+76))
	if cl == 0 {
		goto aW
	}
	ek = m.T0[cl].(func(*base.Module, int32, int32, int32) int32)(m, c, ck, v)
	a = m.M
	cm = ek
aX:
	cn = 0
	if cn <= cm {
		goto aY
	}
	au = 217
	av = cn
	aw = e
	G = v
	goto i
aR:
	b9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b9 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = b9 + 1
aZ:
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[78])))
	v = m.Env.PyObject_VectorcallMethod(m, eh, b+64, int32(-2147483646), u)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ca {
		goto S
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cb
	if cb != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
S:
	cc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cc {
		goto T
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cd
	if cd != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
T:
	ce = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ce {
		goto U
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cf
	if cf != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
U:
	if v != 0 {
		goto aV
	}
	cg = 0
	ch = cg
	ci = cg
	goto aS
aW:
	el = m.Env.PyObject_SetAttr(m, c, ck, v)
	a = m.M
	cm = el
	goto aX
aY:
	co = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < co {
		goto V
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cp
	if cp != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
V:
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cq {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cq + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ar = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = em
	en = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eo
	w = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[82])))
	if w == 0 {
		cw = e
		goto a1
	}
	cr = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cr {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cr + 1
a2:
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[83])))
	x = m.Env.PyObject_VectorcallMethod(m, eq, b+64, int32(-2147483646), w)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cs {
		goto W
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ct
	if ct != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	cu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cu {
		goto X
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cv
	if cv != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
X:
	if x != 0 {
		goto a3
	}
	cw = 0
a1:
	ai = 223
	O = d
	P = e
	n = cw
	goto g
a3:
	er = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[67])))
	es = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(es)+76))
	if cy == 0 {
		goto a4
	}
	et = m.T0[cy].(func(*base.Module, int32, int32, int32) int32)(m, c, cx, x)
	a = m.M
	cz = et
a5:
	cA = 0
	if cA <= cz {
		goto a6
	}
	au = 223
	av = cA
	aw = e
	G = x
	goto i
a4:
	eu = m.Env.PyObject_SetAttr(m, c, cx, x)
	a = m.M
	cz = eu
	goto a5
a6:
	cB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cB {
		goto Y
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cC
	if cC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	ev = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[64])))
	ew = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(ew)+76))
	if cE == 0 {
		goto a7
	}
	ex = m.T0[cE].(func(*base.Module, int32, int32, int32) int32)(m, c, cD, d)
	a = m.M
	cF = ex
a8:
	if 0 <= cF {
		l = e
		goto aB
	}
	E = 228
	F = e
	goto c
a7:
	ey = m.Env.PyObject_SetAttr(m, c, cD, d)
	a = m.M
	cF = ey
	goto a8
E:
	eN = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[66])))
	eO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(eO)+72))
	if cU == 0 {
		goto a9
	}
	eP = m.T0[cU].(func(*base.Module, int32, int32) int32)(m, c, cT)
	a = m.M
	X = eP
ba:
	if X != 0 {
		goto bb
	}
	E = 230
	F = l
	goto c
aC:
	eE = m.Env.PyObject_GetAttr(m, c, cK)
	a = m.M
	C = eE
	goto aD
aF:
	eJ = m.Env.PyObject_GetAttr(m, c, cO)
	a = m.M
	D = eJ
	goto aG
a9:
	eQ = m.Env.PyObject_GetAttr(m, c, cT)
	a = m.M
	X = eQ
	goto ba
bb:
	eR = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[67])))
	eS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(eS)+72))
	if cW == 0 {
		goto bc
	}
	eT = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, c, cV)
	a = m.M
	as = eT
bd:
	cX = 230
	if as != 0 {
		goto be
	}
	au = cX
	av = 0
	aw = l
	G = X
	goto i
bc:
	eU = m.Env.PyObject_GetAttr(m, c, cV)
	a = m.M
	as = eU
	goto bd
be:
	at = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if at == 0 {
		au = cX
		av = as
		aw = l
		G = X
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(at)+20)) = as
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = X
	aj = d
	ak = l
	al = at
	goto t
}
func Fn9042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cN, b, Z, cO, F, aK, aa, aL, ab, aM, ac, aN, ad, aO, ae, cP int32
	var cQ, af, aP, ag, aQ, ah, aR, ai, aS, G, cR, cS, cT, aj, cU, cV int32
	var aT, aU, ak, aV, al, cW, aW, aX, am, p, q, cX, cY, cZ, c0, aY int32
	var aZ, a0, H, an, ao, ap, aq, a1, c1, a2, a3, I, c2, c3, a4, a5 int32
	var a6, a7, a8, c, a9, ba, bb, bc, r, t, c4, c5, c6, c7, bd, c8 int32
	var c9, J, da, db, u, ar, be, bf, dc, dd, bg, bh, de, as, df, v int32
	var bi, bj, dg, dh, di, bk, at, bl, dj, au, bm, dk, dl, bn, dm, av int32
	var bo, dn, do, bp, dp, bq, dq, dr, ds, br, aw, dt, bs, du, dv, ax int32
	var dw, bt, ay, dx, bu, dy, dz, az, bv, dA, aA, dB, w, bw, bx, dC int32
	var dD, dE, by, h, dF, dG, aB, aC, bz, bA, bB, bC, bD, s, x, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, g, aD, bM, dH, bN, bO, aE, bP, dI int32
	var dJ, bQ, y, dK, K, dL, bR, dM, dN, bS, bT, bU, bV, dO, dP, dQ int32
	var dR, dS, dT, dU, dV, bW, bX, dW, z, bY, bZ, dX, dY, dZ, d0, b0 int32
	var aF, A, d1, d2, d3, d4, b1, d5, d6, aG, b2, b3, b4, b5, d7, b6 int32
	var b7, d8, b8, f, b9, B, d9, ea, eb, ec, k, ca, C, ed, ee, ef int32
	var eg, l, eh, cb, ei, cc, ej, ek, cd, el, ce, em, cf, en, eo, cg int32
	var ch, ci, L, N, cj, ep, aH, aI, aJ, ck, O, P, cl, cm, n, o int32
	var cn, co, cp, cq, cr, d, e, cs, j, i, ct, cu, Q, cv, cw, R int32
	var cx, cy, S, cz, cA, T, cB, cC, D, U, eq, er, es, V, cD, cE int32
	var W, cF, cG, X, cH, cI, Y, cJ, cK, cL, E int32
	var cM, et, eu int64
	var ev float64
	_, _, _, _ = cT, c2, dS, es
	cN = m.G0
	b = cN - 128
	m.G0 = b
	cM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cM
	Z = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cO
	et = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eu
	if l3 == 0 {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto d
	}
	if F == 0 {
		goto r
	}
	aK = l1 + l2<<2
	switch l2 {
	case 0:
		goto L
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G + 41398
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G + 29034
	cR = m.G16
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, G+105968, b+16)
	a = m.M
e:
	W = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if W == 0 {
		goto h
	}
	cF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cF {
		goto h
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cG
	if cG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
h:
	X = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if X == 0 {
		goto i
	}
	cH = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cH {
		goto i
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cI
	if cI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
i:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if Y == 0 {
		goto j
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cJ {
		goto j
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cK
	if cK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
j:
	cL = m.G1
	Fn8790(m, cL+41388, 604, cL+1770)
	a = m.M
	E = 0
f:
	m.G0 = b + 128
	return E
d:
	V = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if V == 0 {
		goto e
	}
	cD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cD {
		goto e
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cE
	if cE != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U + 41398
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U + 29034
	eq = m.G16
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_Format(m, er, U+105968, b+48)
	a = m.M
	goto d
O:
	D = q + 2
	goto b
P:
	D = q + 3
	goto b
g:
	a0 = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[87])))
	an = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[88])))
	if a1 < 1 {
		goto v
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if c1 != 80 {
		goto v
	}
	a2 = m.G1
	a3 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[88]))) = a3
	I = *(*int32)(unsafe.Add(a, uint32(a2+979956+a3<<2)+2724))
	base.MemoryFill(m, I, int32(0), int32(80))
	c2 = m.Env.PyObject_Init(m, I, H)
	a = m.M
	m.Env.PyObject_GC_Track(m, I)
	a = m.M
	c = I
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aq
	a9 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < a9 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = a9 + 1
R:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ap
	ba = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ba {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = ba + 1
S:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ao
	bb = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bb {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bb + 1
T:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = an
	bc = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bc {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bc + 1
U:
	r = *(*int32)(unsafe.Add(a, uint32(c)+76))
	t = *(*int32)(unsafe.Add(a, uint32(r)))
	if t < 1073741824 {
		goto V
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+64))
	if c5 == 0 {
		goto w
	}
W:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[89])))
	bg = Fn8778(m, dd, b+84, -2147483648)
	a = m.M
	if bg != 0 {
		goto X
	}
	d = c
	e = 609
a:
	cs = m.G1
	Fn8790(m, cs+41388, e, cs+1770)
	a = m.M
	j = d
	i = 0
c:
	ct = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ct {
		goto x
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cu
	if cu != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Q == 0 {
		goto k
	}
	cv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cv {
		goto k
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cw
	if cw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if R == 0 {
		goto l
	}
	cx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cx {
		goto l
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cy
	if cy != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	S = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if S == 0 {
		goto m
	}
	cz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cz {
		goto m
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cA
	if cA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
m:
	T = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if T == 0 {
		E = i
		goto f
	}
	cB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cB {
		E = i
		goto f
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cC
	if cC != 0 {
		E = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	E = i
	goto f
y:
	aT = 0
	aU = (aT - l2) & 3
	if aU == aT {
		am = l2
		goto Y
	}
	ak = b + 112 + l2<<2
	aV = aU
	al = l2
Z:
	cW = *(*int32)(unsafe.Add(a, uint32(ak)))
	if cW == 0 {
		D = al
		goto b
	}
	aW = al + 1
	aX = aV + -1
	if aX != 0 {
		ak = ak + 4
		aV = aX
		al = aW
		goto Z
	}
	am = aW
Y:
	if uint32(l2+-1) < 3 {
		goto g
	}
	p = b + 112 + am<<2
	q = am
aa:
	cX = *(*int32)(unsafe.Add(a, uint32(p)))
	if cX == 0 {
		D = q
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if cY != 0 {
		goto ab
	}
	D = q + 1
	goto b
L:
	aj = 0
	cU = m.G1
	cV = Fn8950(m, l3, aK, b+80, aj, b+112, l2, F, cU+41398, aj)
	a = m.M
	if cV < aj {
		goto d
	}
	goto y
r:
	if l2 != 4 {
		goto N
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aP {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aP + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aQ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aQ + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aR {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aR + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aS {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aS + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai
	goto g
s:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aO {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aO + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = 0
	cP = m.G1
	cQ = Fn8950(m, l3, aK, b+80, ae, b+112, l2, F, cP+41398, ae)
	a = m.M
	if cQ < ae {
		goto d
	}
	if 3 < uint32(l2) {
		goto g
	}
	goto y
t:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aN {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aN + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ac
	goto s
u:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aM {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aM + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ab
	goto t
M:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aL {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aL + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aa
	goto u
ab:
	cZ = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if cZ == 0 {
		goto O
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if c0 == 0 {
		goto P
	}
	aY = 4
	aZ = q + aY
	if aZ != aY {
		p = p + 16
		q = aZ
		goto aa
	}
	goto g
v:
	c3 = *(*int32)(unsafe.Add(a, uint32(H)+152))
	a4 = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, H, 0)
	a = m.M
	if a4 != 0 {
		c = a4
		goto Q
	}
	a5 = 604
	a6 = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < a7 {
		d = a6
		e = a5
		goto a
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = a7 + 1
	d = a8
	e = a5
	goto a
w:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bd
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c9
	J = 606
	da = m.G16
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	u = Fn8778(m, db, b+84, -2147483647)
	a = m.M
	if u == bd {
		d = c
		e = J
		goto a
	}
	ar = 0
	Fn8823(m, u, ar, ar, ar)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < be {
		d = c
		e = J
		goto a
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bf
	if bf != 0 {
		d = c
		e = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	d = c
	e = J
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 1
	c6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+64))
	if t == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = t
	if t != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	if c7 != 0 {
		goto W
	}
	goto w
X:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bg
	bh = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[91])))
	as = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[92])))
	df = *(*int32)(unsafe.Add(a, uint32(as)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, de, as, df)
	a = m.M
	if v == 0 {
		goto ak
	}
	bi = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bi {
		at = v
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bi + 1
	at = v
A:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = at
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 12884901888
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967298
	bl = m.Env.PyDict_New(m)
	a = m.M
	if bl != 0 {
		goto al
	}
	d = c
	e = 613
	goto a
ak:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto B
	}
	dg = m.G20
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_GivenExceptionMatches(m, bj, dh)
	a = m.M
	if di != 0 {
		goto am
	}
	d = c
	e = 610
	goto a
B:
	bk = Fn8788(m, as)
	a = m.M
	if bk != 0 {
		at = bk
		goto A
	}
	d = c
	e = 610
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
al:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bl
	dj = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[93])))
	bm = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bm {
		bn = au
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bm + 1
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[93])))
	bn = dl
an:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bn
	dm = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[93])))
	bo = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bo {
		bp = av
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bo + 1
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[93])))
	bp = do
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bp
	dp = m.G14
	bq = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < bq {
		goto ap
	}
	dq = m.G14
	*(*int32)(unsafe.Add(a, uint32(dq))) = bq + 1
ap:
	dr = m.G14
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dr
	ds = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[94])))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dt = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if bs == 0 {
		goto aq
	}
	du = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, aw, br)
	a = m.M
	ax = du
ar:
	if ax != 0 {
		goto as
	}
	d = c
	e = 616
	goto a
aq:
	dv = m.Env.PyObject_GetAttr(m, aw, br)
	a = m.M
	ax = dv
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ax
	dw = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[95])))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dx = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dx)+72))
	if bu == 0 {
		goto at
	}
	dy = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, ay, bt)
	a = m.M
	az = dy
au:
	if az != 0 {
		goto av
	}
	d = c
	e = 617
	goto a
at:
	dz = m.Env.PyObject_GetAttr(m, ay, bt)
	a = m.M
	az = dz
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = az
	bv = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[91])))
	aA = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[96])))
	dB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, dA, aA, dB)
	a = m.M
	if w == 0 {
		goto aw
	}
	bw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bw {
		h = w
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bw + 1
	h = w
C:
	dF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dG = m.G32
	if dF == dG {
		goto ax
	}
	bD = b + 84
	s = 0
	x = h
	bE = -2147483648
ay:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	bG = Fn8778(m, x, bD, bE)
	a = m.M
	if s == bF {
		goto n
	}
	bH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bH {
		goto n
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bI
	if bI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	bJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bJ {
		goto D
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bK
	if bK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
D:
	if bG != 0 {
		goto az
	}
	d = c
	e = 618
	goto a
aw:
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto E
	}
	dC = m.G20
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_GivenExceptionMatches(m, bx, dD)
	a = m.M
	if dE != 0 {
		goto aA
	}
	d = c
	e = 618
	goto a
E:
	by = Fn8788(m, aA)
	a = m.M
	if by != 0 {
		h = by
		goto C
	}
	d = c
	e = 618
	goto a
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
ax:
	aB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bz {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bz + 1
aB:
	bA = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bA {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bA + 1
aC:
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bB {
		goto F
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bC
	if bC != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	bD = b + 80
	s = aC
	x = aB
	bE = 1
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bG
	bL = m.Env.PyList_New(m, int32(0))
	a = m.M
	if bL == 0 {
		d = c
		e = 619
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bL
	g = m.Env.PyList_New(m, int32(4))
	a = m.M
	if g == 0 {
		d = c
		e = 620
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bM = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bM {
		bN = aD
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bM + 1
	dH = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bN = dH
aD:
	bO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bN
	aE = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bP = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bP {
		bQ = aE
		y = bO
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bP + 1
	dI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bQ = dJ
	y = dI
aE:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bQ
	dK = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(dK)))
	if K < 1073741824 {
		goto aF
	}
	dL = m.G5
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = dL
G:
	dN = m.G5
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = dN
	bS = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+56))
	if bU == 0 {
		goto aG
	}
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	if bV != 0 {
		goto aH
	}
aG:
	dO = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = dO
	dP = m.G1
	dQ = m.G16
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_Format(m, dR, dP+10588, b)
	a = m.M
aI:
	cp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cp {
		goto H
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cq
	if cq != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	cr = m.G1
	Fn8790(m, cr+41388, 620, cr+1770)
	a = m.M
	j = c
	i = 0
	goto c
aF:
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bR
	*(*int32)(unsafe.Add(a, uint32(bR))) = K + 1
	if K == 1073741823 {
		goto G
	}
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(dM))) = K + 2
	goto G
aH:
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[97])))
	dV = m.T0[bV].(func(*base.Module, int32, int32, int32) int32)(m, bS, dU, g)
	a = m.M
	if dV < 0 {
		goto aI
	}
	bW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bW {
		goto I
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bX
	if bX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	dW = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bY = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[93])))
	if z == bY {
		goto aJ
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dX = m.G27
	if bZ != dX {
		goto aK
	}
	dY = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aF = dY & 1
J:
	if aF == 0 {
		goto aL
	}
aJ:
	A = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[98])))
	d2 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[99])))
	d3 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[91])))
	d4 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[100])))
	b1 = Fn8774(m, A+850740, 0, d1, c, d2, d3, d4)
	a = m.M
	if b1 != 0 {
		f = b1
		goto o
	}
	d = c
	e = 624
	goto a
o:
	b9 = 0
	B = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[101])))
	ea = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[99])))
	eb = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[91])))
	ec = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[102])))
	k = Fn8774(m, B+850788, b9, d9, c, ea, eb, ec)
	a = m.M
	if k != 0 {
		goto aM
	}
	L = 0
	N = 718
p:
	cj = m.G1
	Fn8790(m, cj+41388, N, cj+1770)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(f)))
	aH = L
	aI = b9
	aJ = ep
aN:
	if 1073741823 < aJ {
		goto K
	}
	ck = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ck
	if ck != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	if k == 0 {
		n = aH
		o = aI
		goto q
	}
	O = aH
	P = aI
aO:
	cl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cl {
		n = O
		o = P
		goto q
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cm
	if cm != 0 {
		n = O
		o = P
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	n = O
	o = P
q:
	if n == 0 {
		j = c
		i = o
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cn {
		j = c
		i = o
		goto c
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = co
	if co != 0 {
		j = c
		i = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = c
	i = o
	goto c
aL:
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	d6 = m.G5
	aG = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[91])))
	b3 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[99])))
	b4 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[98])))
	if d5 != d6 {
		goto aP
	}
	b5 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[103])))
	b6 = Fn8774(m, b5+850756, 0, b4, c, b3, b2, d7)
	a = m.M
	if b6 != 0 {
		f = b6
		goto o
	}
	d = c
	e = 634
	goto a
aK:
	dZ = m.G25
	if bZ == dZ {
		ev = *(*float64)(unsafe.Add(a, uint32(z)+8))
		aF = base.F64_eq(ev, float64(0))
		goto J
	}
	d0 = m.Env.PyObject_RichCompare(m, z, bY, int32(2))
	a = m.M
	b0 = Fn9014(m, d0)
	a = m.M
	if 0 <= b0 {
		aF = b0
		goto J
	}
	d = c
	e = 622
	goto a
aP:
	b7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[104])))
	b8 = Fn8774(m, b7+850772, 0, b4, c, b3, b2, d8)
	a = m.M
	if b8 != 0 {
		f = b8
		goto o
	}
	d = c
	e = 650
	goto a
aM:
	ca = 0
	C = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[105])))
	ee = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[99])))
	ef = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[91])))
	eg = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[106])))
	l = Fn8774(m, C+850804, ca, ed, c, ee, ef, eg)
	a = m.M
	if l == 0 {
		L = ca
		N = 723
		goto p
	}
	eh = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[107])))
	ei = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(ei)+76))
	if cc == 0 {
		goto aQ
	}
	ej = m.T0[cc].(func(*base.Module, int32, int32, int32) int32)(m, f, cb, k)
	a = m.M
	cd = ej
aR:
	if 0 <= cd {
		goto aS
	}
	L = l
	N = 733
	goto p
aQ:
	ek = m.Env.PyObject_SetAttr(m, f, cb, k)
	a = m.M
	cd = ek
	goto aR
aS:
	el = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[108])))
	em = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(em)+76))
	if cf == 0 {
		goto aT
	}
	en = m.T0[cf].(func(*base.Module, int32, int32, int32) int32)(m, f, ce, l)
	a = m.M
	cg = en
aU:
	if 0 <= cg {
		goto aV
	}
	L = l
	N = 734
	goto p
aT:
	eo = m.Env.PyObject_SetAttr(m, f, ce, l)
	a = m.M
	cg = eo
	goto aU
aV:
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(ch <= 1073741823) {
		O = l
		P = f
		goto aO
	}
	ci = ch + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ci
	aH = l
	aI = f
	aJ = ci
	goto aN
}
func Fn9088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c5, b, ak, c6, O, aO, al, aP, am, aQ, an, aR, ao, aS, ap, c7 int32
	var c8, aq, aT, ar, aU, as, aV, at, aW, P, c9, da, db, au, dc, dd int32
	var aX, aY, av, aZ, aw, de, a0, a1, ax, E, F, df, dg, dh, di, a2 int32
	var a3, dj, a4, a5, ay, k, c, dk, a6, dl, dm, a7, a8, dn, a9, do int32
	var ba, dp, dq, g, dr, bb, ds, bc, dt, du, l, bd, be, dv, bf, dw int32
	var bg, dx, dy, bh, bi, bj, bk, dz, bl, dA, bm, dB, dC, bn, dD, bo int32
	var dE, bp, dF, dG, bq, dH, br, dI, bs, dJ, dK, d, dL, bt, dM, az int32
	var dN, H, bu, bv, dO, dP, dQ, bw, r, bx, by, bz, bA, aA, bB, bC int32
	var aB, bD, bE, bF, bG, dR, h, dS, bH, dT, bI, dU, dV, bJ, bK, bL int32
	var s, dW, aC, t, dX, bM, aD, bN, aE, bO, dY, u, f, i, dZ, bP int32
	var d0, bQ, d1, d2, j, d3, bR, d4, bS, d5, d6, bT, Q, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, I, d7, v, n, d8, b2, d9, ea, eb, ec, ed int32
	var aF, b3, b4, aG, ee, b5, aH, b6, ef, eg, aI, eh, R, b7, S, b8 int32
	var b9, ca, T, cb, cc, cd, ce, cf, cg, G, ei, aJ, w, ej, ch, aK int32
	var ci, aL, cj, ek, x, y, z, el, ck, em, cl, en, eo, o, ep, cm int32
	var eq, cn, er, es, co, cp, cq, cr, cs, ct, cu, cv, cw, et, eu, ev int32
	var U, cx, cy, cz, cA, cB, cC, V, W, X, cD, cE, aM, cF, cG, Y int32
	var Z, aa, cH, cI, A, p, cJ, aN, B, C, D, cK, cL, J, cM, e int32
	var q, ab, cN, cO, ac, cP, cQ, ad, cR, cS, ae, cT, cU, K, af, ew int32
	var ex, ey, ag, cV, cW, ah, cX, cY, ai, cZ, c0, aj, c1, c2, c3, L int32
	var N int32
	var c4, ez, eA int64
	_, _ = db, ey
	c5 = m.G0
	b = c5 - 112
	m.G0 = b
	c4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c4
	ak = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c6
	ez = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eA
	if l3 == 0 {
		goto E
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto d
	}
	if O == 0 {
		goto E
	}
	aO = l1 + l2<<2
	switch l2 {
	case 0:
		goto X
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	case 4:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 86488
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 29034
	c9 = m.G16
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, P+105968, b)
	a = m.M
e:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ah == 0 {
		goto o
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cX {
		goto o
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cY
	if cY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
o:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ai == 0 {
		goto p
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cZ {
		goto p
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c0
	if c0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
p:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aj == 0 {
		goto q
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c1 {
		goto q
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c2
	if c2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
q:
	c3 = m.G1
	Fn8790(m, c3+82808, 1055, c3+1770)
	a = m.M
	L = b
	N = 0
f:
	m.G0 = L + 112
	return N
d:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ag == 0 {
		goto e
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cV {
		goto e
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cW
	if cW != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 86488
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 29034
	ew = m.G16
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, af+105968, b+32)
	a = m.M
	goto d
aa:
	K = F + 2
	goto c
ab:
	K = F + 3
	goto c
g:
	dj = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[112])))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+104))
	k = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(dk)+76))
	if a6 == 0 {
		goto ac
	}
	dl = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, c, a4, k)
	a = m.M
	a7 = dl
ad:
	a8 = 0
	if a8 <= a7 {
		goto ae
	}
	J = 1056
h:
	cM = m.G1
	Fn8790(m, cM+82808, J, cM+1770)
	a = m.M
	e = b
	q = a8
i:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if ab == 0 {
		goto r
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cN {
		goto r
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cO
	if cO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
r:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if ac == 0 {
		goto s
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cP {
		goto s
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cQ
	if cQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
s:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if ad == 0 {
		goto t
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cR {
		goto t
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cS
	if cS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
t:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if ae == 0 {
		L = e
		N = q
		goto f
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cT {
		L = e
		N = q
		goto f
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cU
	if cU != 0 {
		L = e
		N = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	L = e
	N = q
	goto f
I:
	aX = 0
	aY = (aX - l2) & 3
	if aY == aX {
		ax = l2
		goto af
	}
	av = b + 96 + l2<<2
	aZ = aY
	aw = l2
ag:
	de = *(*int32)(unsafe.Add(a, uint32(av)))
	if de == 0 {
		K = aw
		goto c
	}
	a0 = aw + 1
	a1 = aZ + -1
	if a1 != 0 {
		av = av + 4
		aZ = a1
		aw = a0
		goto ag
	}
	ax = a0
af:
	if uint32(l2+-1) < 3 {
		goto g
	}
	E = b + 96 + ax<<2
	F = ax
ah:
	df = *(*int32)(unsafe.Add(a, uint32(E)))
	if df == 0 {
		K = F
		goto c
	}
	dg = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if dg != 0 {
		goto ai
	}
	K = F + 1
	goto c
X:
	au = 0
	dc = m.G1
	dd = Fn8950(m, l3, aO, b+64, au, b+96, l2, O, dc+86488, au)
	a = m.M
	if dd < au {
		goto d
	}
	goto I
E:
	if l2 != 4 {
		goto Z
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aT {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aT + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aU {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aU + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aV {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aV + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aW {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aW + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	goto g
F:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aS {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aS + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ao
	ap = 0
	c7 = m.G1
	c8 = Fn8950(m, l3, aO, b+64, ap, b+96, l2, O, c7+86488, ap)
	a = m.M
	if c8 < ap {
		goto d
	}
	if 3 < uint32(l2) {
		goto g
	}
	goto I
G:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aR {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aR + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = an
	goto F
H:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aQ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aQ + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	goto G
Y:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aP {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aP + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	goto H
ai:
	dh = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if dh == 0 {
		goto aa
	}
	di = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if di == 0 {
		goto ab
	}
	a2 = 4
	a3 = F + a2
	if a3 != a2 {
		E = E + 16
		F = a3
		goto ah
	}
	goto g
ac:
	dm = m.Env.PyObject_SetAttr(m, c, a4, k)
	a = m.M
	a7 = dm
	goto ad
ae:
	dn = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[113])))
	do = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if ba == 0 {
		goto ar
	}
	dp = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, k, a9)
	a = m.M
	g = dp
as:
	if g != 0 {
		goto at
	}
	J = 1057
	goto h
ar:
	dq = m.Env.PyObject_GetAttr(m, k, a9)
	a = m.M
	g = dq
	goto as
at:
	dr = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[114])))
	ds = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(ds)+72))
	if bc == 0 {
		goto au
	}
	dt = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, g, bb)
	a = m.M
	l = dt
av:
	if l != 0 {
		goto aw
	}
	Y = 1057
	Z = g
	aa = 0
ax:
	cH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cH {
		A = Y
		p = aa
		goto a
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cI
	if cI != 0 {
		A = Y
		p = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	A = Y
	p = aa
a:
	cJ = m.G1
	Fn8790(m, cJ+82808, A, cJ+1770)
	a = m.M
	aN = 0
	if p == aN {
		e = b
		q = aN
		goto i
	}
	B = b
	C = aN
	D = p
j:
	cK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cK {
		e = B
		q = C
		goto i
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cL
	if cL != 0 {
		e = B
		q = C
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	e = B
	q = C
	goto i
au:
	du = m.Env.PyObject_GetAttr(m, g, bb)
	a = m.M
	l = du
	goto av
aw:
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		goto J
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	if be != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	dv = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[115])))
	dw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(dw)+76))
	if bg == 0 {
		goto ay
	}
	dx = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, c, bf, l)
	a = m.M
	bh = dx
az:
	bi = 0
	if bi <= bh {
		goto aA
	}
	V = 1057
	W = l
	X = bi
aB:
	cD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cD {
		A = V
		p = X
		goto a
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cE
	if cE != 0 {
		A = V
		p = X
		goto a
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	A = V
	p = X
	goto a
ay:
	dy = m.Env.PyObject_SetAttr(m, c, bf, l)
	a = m.M
	bh = dy
	goto az
aC:
	cG = m.G1
	Fn8790(m, cG+82808, 1066, cG+1770)
	a = m.M
	B = b
	C = 0
	D = d
	goto j
k:
	Fn8781(m, s, f, u, i)
	a = m.M
	A = 1069
	p = d
	goto a
u:
	cF = m.G1
	Fn8790(m, cF+82808, aM, cF+1770)
	a = m.M
	B = b
	C = 0
	D = d
	goto j
aD:
	Fn8781(m, G, x, y, z)
	a = m.M
	aM = 1073
	goto u
aA:
	bj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bj {
		goto K
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bk
	if bk != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	dz = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[116])))
	dA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dA)+76))
	if bm == 0 {
		goto aE
	}
	dB = m.T0[bm].(func(*base.Module, int32, int32, int32) int32)(m, c, bl, ay)
	a = m.M
	bn = dB
aF:
	if 0 <= bn {
		goto aG
	}
	J = 1058
	goto h
aE:
	dC = m.Env.PyObject_SetAttr(m, c, bl, ay)
	a = m.M
	bn = dC
	goto aF
aG:
	dD = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[117])))
	dE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(dE)+76))
	if bp == 0 {
		goto aH
	}
	dF = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, c, bo, a5)
	a = m.M
	bq = dF
aI:
	if 0 <= bq {
		goto aJ
	}
	J = 1059
	goto h
aH:
	dG = m.Env.PyObject_SetAttr(m, c, bo, a5)
	a = m.M
	bq = dG
	goto aI
aJ:
	dH = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[118])))
	dI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if bs == 0 {
		goto aK
	}
	dJ = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, k, br)
	a = m.M
	d = dJ
aL:
	if d != 0 {
		goto aM
	}
	J = 1062
	goto h
aK:
	dK = m.Env.PyObject_GetAttr(m, k, br)
	a = m.M
	d = dK
	goto aL
aM:
	dL = m.G5
	if ay != dL {
		goto L
	}
	bt = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[91])))
	az = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[119])))
	dN = *(*int32)(unsafe.Add(a, uint32(az)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dM, az, dN)
	a = m.M
	if H == 0 {
		goto aN
	}
	bu = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bu {
		r = H
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bu + 1
	r = H
M:
	bx = m.Env.PyObject_IsInstance(m, d, r)
	a = m.M
	if bx != -1 {
		goto aO
	}
	Y = 1066
	Z = r
	aa = d
	goto ax
v:
	dS = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[120])))
	dT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(dT)+76))
	if bI == 0 {
		goto aP
	}
	dU = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, c, bH, h)
	a = m.M
	bJ = dU
aQ:
	if bJ < 0 {
		goto aR
	}
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bK {
		goto N
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bL
	if bL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	s = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(s)+92))
	aC = dW
aS:
	t = *(*int32)(unsafe.Add(a, uint32(aC)))
	if t == 0 {
		goto aT
	}
	dX = m.G5
	if t != dX {
		goto aU
	}
aT:
	bM = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if bM != 0 {
		aC = bM
		goto aS
	}
	aD = 0
	u = aD
	f = aD
	i = aD
aV:
	dZ = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[121])))
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(d0)+72))
	if bQ == 0 {
		goto aW
	}
	d1 = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, d, bP)
	a = m.M
	j = d1
aX:
	if j == 0 {
		goto l
	}
	d3 = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[121])))
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(d4)+76))
	if bS == 0 {
		goto aY
	}
	d5 = m.T0[bS].(func(*base.Module, int32, int32, int32) int32)(m, c, bR, j)
	a = m.M
	bT = d5
aZ:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if bT < 0 {
		goto a0
	}
	if 1073741823 < Q {
		goto O
	}
	bU = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bU
	if bU != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	if f == 0 {
		goto w
	}
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bV {
		goto w
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bW
	if bW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	if u == 0 {
		goto x
	}
	bX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bX {
		goto x
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bY
	if bY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	if i == 0 {
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bZ {
		goto b
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b0
	if b0 == 0 {
		goto P
	}
b:
	G = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(G)+92))
	aJ = ei
a1:
	w = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if w == 0 {
		goto a2
	}
	ej = m.G5
	if w != ej {
		goto a3
	}
a2:
	ch = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if ch != 0 {
		aJ = ch
		goto a1
	}
	aK = 0
	x = aK
	y = aK
	z = aK
a4:
	el = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[122])))
	em = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if cl == 0 {
		goto a5
	}
	en = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, d, ck)
	a = m.M
	o = en
a6:
	if o == 0 {
		goto Q
	}
	ep = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[122])))
	eq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(eq)+76))
	if cn == 0 {
		goto a7
	}
	er = m.T0[cn].(func(*base.Module, int32, int32, int32) int32)(m, c, cm, o)
	a = m.M
	co = er
a8:
	if co < 0 {
		goto Q
	}
	cp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cp {
		goto R
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cq
	if cq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	if x == 0 {
		goto y
	}
	cr = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cr {
		goto y
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cs
	if cs != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	if y == 0 {
		goto z
	}
	ct = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ct {
		goto z
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cu
	if cu != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	if z == 0 {
		goto m
	}
	cv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cv {
		goto m
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cw
	if cw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	cA = m.G5
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < cB {
		B = b
		C = cA
		D = d
		goto j
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = cB + 1
	B = b
	C = cC
	D = d
	goto j
S:
	*(*int32)(unsafe.Add(a, uint32(bF))) = bG + 1
	dR = *(*int32)(unsafe.Add(a, uint32(bE)))
	h = dR
	goto v
L:
	bC = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[93])))
	bD = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bD {
		h = aB
		goto v
	}
	bE = bC + 982516
	bF = aB
	bG = bD
	goto S
aN:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto T
	}
	dO = m.G20
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_GivenExceptionMatches(m, bv, dP)
	a = m.M
	if dQ != 0 {
		goto a9
	}
	aM = 1066
	goto u
T:
	bw = Fn8788(m, az)
	a = m.M
	if bw != 0 {
		r = bw
		goto M
	}
	aM = 1066
	goto u
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aO:
	by = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < by {
		goto U
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bz
	if bz != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
U:
	if bx == 0 {
		goto L
	}
	bA = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[123])))
	bB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741824 <= bB {
		h = aA
		goto v
	}
	bE = bA + 982520
	bF = aA
	bG = bB
	goto S
aP:
	dV = m.Env.PyObject_SetAttr(m, c, bH, h)
	a = m.M
	bJ = dV
	goto aQ
aR:
	if h == 0 {
		goto aC
	}
	V = 1066
	W = h
	X = d
	goto aB
aU:
	bN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bN {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bN + 1
ba:
	aE = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bO {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bO + 1
bb:
	dY = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	u = t
	f = aE
	i = dY
	goto aV
aW:
	d2 = m.Env.PyObject_GetAttr(m, d, bP)
	a = m.M
	j = d2
	goto aX
P:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
l:
	I = *(*int32)(unsafe.Add(a, uint32(s)+88))
	d7 = m.G4
	if I == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(I)+4))
	n = *(*int32)(unsafe.Add(a, uint32(d7)))
	if v != n {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = 0
	S = I
bd:
	b8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b8 {
		goto A
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b9
	if b9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
A:
	ca = *(*int32)(unsafe.Add(a, uint32(s)+92))
	T = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = u
	if T == 0 {
		goto B
	}
	cb = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cb {
		goto B
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cc
	if cc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
B:
	if f == 0 {
		goto C
	}
	cd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cd {
		goto C
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ce
	if ce != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	if i == 0 {
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cf {
		goto b
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cg
	if cg != 0 {
		goto b
	}
	goto P
aY:
	d6 = m.Env.PyObject_SetAttr(m, c, bR, j)
	a = m.M
	bT = d6
	goto aZ
a0:
	if 1073741823 < Q {
		goto l
	}
	b1 = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b1
	if b1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto l
bc:
	d8 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(d8)+84))
	if b2&67108864 == 0 {
		goto be
	}
	d9 = Fn8797(m, v, n)
	a = m.M
	aI = d9
V:
	if aI == 0 {
		goto k
	}
	eh = *(*int32)(unsafe.Add(a, uint32(s)+88))
	R = eh
W:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = b7
	if R == b7 {
		goto A
	}
	S = R
	goto bd
be:
	ea = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+84))
	if -1 < eb {
		goto n
	}
	if -1 < b2 {
		goto n
	}
	ec = *(*int32)(unsafe.Add(a, uint32(v)+84))
	if ec&1073741824 == 0 {
		goto n
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if ed&64 == 0 {
		goto n
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)+172))
	if aF == 0 {
		goto bf
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if b3 < 1 {
		goto k
	}
	b4 = b3
	aG = aF + 16
bg:
	ee = *(*int32)(unsafe.Add(a, uint32(aG)))
	if ee == n {
		R = I
		goto W
	}
	b5 = b4 + -1
	if b5 == 0 {
		goto k
	}
	b4 = b5
	aG = aG + 4
	goto bg
n:
	eg = m.Env.PyErr_GivenExceptionMatches(m, v, n)
	a = m.M
	aI = eg
	goto V
bf:
	aH = v
bh:
	if aH == 0 {
		goto bi
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aH)+128))
	if b6 != n {
		aH = b6
		goto bh
	}
	R = I
	goto W
bi:
	ef = m.G23
	aI = base.B2i32(n == ef)
	goto V
a3:
	ci = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ci {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ci + 1
bj:
	aL = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cj {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cj + 1
bk:
	ek = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	x = aL
	y = w
	z = ek
	goto a4
a5:
	eo = m.Env.PyObject_GetAttr(m, d, ck)
	a = m.M
	o = eo
	goto a6
Q:
	Fn8749(m, o)
	a = m.M
	et = m.G4
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = Fn8780(m, G, eu)
	a = m.M
	if ev == 0 {
		goto aD
	}
	U = *(*int32)(unsafe.Add(a, uint32(G)+88))
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(G)+88)) = cx
	if U == cx {
		goto D
	}
	cy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cy {
		goto D
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cz
	if cz != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
D:
	Fn8781(m, G, x, y, z)
	a = m.M
	goto m
a7:
	es = m.Env.PyObject_SetAttr(m, c, cm, o)
	a = m.M
	co = es
	goto a8
}
func Fn9317(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dM, c, b, dN, dO, bd, dP, dQ, dR, be, dS, aH, dT, W, bf, bg int32
	var dU, dV, dW, bh, e, aj, ak, al, X, dX, dY, dZ, d0, bi, bj, bk int32
	var bl, am, bm, d1, d2, d3, d4, bn, bo, d5, aI, d6, Y, bp, bq, d7 int32
	var d8, d9, br, i, ea, eb, aJ, aK, bs, bt, bu, bv, Z, K, bw, bx int32
	var ec, ed, by, bz, bA, bB, bC, aL, bD, ee, aM, an, bE, bF, bG, ef int32
	var aN, eg, aa, bH, bI, eh, ei, ej, bJ, j, ek, el, aO, aP, bK, bL int32
	var bM, bN, L, w, bO, bP, em, en, eo, ep, eq, x, bQ, f, bR, bS int32
	var bT, bU, bV, bW, bX, bY, bZ, b0, er, es, b1, b2, b3, b4, b5, ao int32
	var et, b6, eu, aQ, ap, aq, ar, b7, y, k, u, z, ab, N, as, v int32
	var at, au, O, ev, ew, b8, ex, aR, b9, aS, ca, cb, aT, aU, cc, cd int32
	var ey, ez, eA, ce, P, Q, R, S, cf, cg, ch, ci, aV, aW, cj, ck int32
	var cl, av, cm, cn, co, eB, aX, eC, ac, cp, cq, eD, eE, eF, cr, l int32
	var eG, eH, aY, aZ, cs, ct, cu, cv, cw, ad, T, cx, cy, cz, cA, cB int32
	var cC, aw, cD, cE, cF, cG, cH, n, eI, eJ, a0, a1, cI, cJ, cK, cL int32
	var cM, ae, U, cN, eK, A, cO, cP, cQ, cR, cS, eL, eM, cT, cU, ax int32
	var eN, cV, a2, af, d, B, C, eO, eP, cW, eQ, a3, cX, a4, cY, cZ int32
	var a5, a6, c0, c1, eR, eS, eT, c2, c3, c4, c5, c6, a7, c7, ay, c8 int32
	var c9, ag, eU, eV, eW, eX, da, db, dc, dd, eY, a8, eZ, ah, de, df int32
	var e0, e1, e2, dg, o, e3, e4, a9, ba, dh, di, dj, dk, dl, dm, ai int32
	var V, e5, g, dn, do, dp, dq, dr, e6, e7, e8, e9, ds, dt, du, dv int32
	var dw, dx, D, E, F, dy, p, q, r, s, t, az, aA, aB, aC, aD int32
	var dz, dA, G, H, I, J, dB, dC, dD, dE, dF, dG, bb, dH, fa, dI int32
	var aE, dJ, dK, h, bc, fb, dL, aF, aG int32
	var fc, fd int64
	dM = m.G0
	c = dM - 32
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dN {
	case 0:
		goto aj
	case 1:
		goto ak
	case 2:
		goto al
	default:
		aG = 0
	}
j:
	m.G0 = c + 32
	return aG
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9144(m, l0)
	a = m.M
	aG = aF
	goto j
a:
	bc = 0
	fb = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if fb == bc {
		aF = bc
		goto e
	}
	dL = m.G1
	Fn9300(m)
	a = m.M
	Fn9133(m, dL+39922, h, dL+3054)
	a = m.M
	aF = bc
	goto e
z:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dH = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dH {
		dI = bb
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = dH + 1
	fa = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dI = fa
am:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a7
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aE == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dJ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dJ {
		goto k
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dK
	if dK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aG = dI
	goto j
f:
	if G == 0 {
		goto l
	}
	dB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dB {
		goto l
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dC
	if dC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	if J == 0 {
		goto m
	}
	dD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dD {
		goto m
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dE
	if dE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	if I == 0 {
		h = H
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dF {
		h = H
		goto a
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dG
	if dG != 0 {
		h = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	h = H
	goto a
A:
	dz = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dz {
		G = az
		H = aA
		I = aB
		J = aD
		goto f
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dA
	if dA != 0 {
		G = az
		H = aA
		I = aB
		J = aD
		goto f
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	G = az
	H = aA
	I = aB
	J = aD
	goto f
b:
	if s == 0 {
		G = p
		H = q
		I = r
		J = t
		goto f
	}
	az = p
	aA = q
	aB = r
	aC = s
	aD = t
	goto A
c:
	dy = 0
	p = dy
	q = D
	r = E
	s = F
	t = dy
	goto b
d:
	C = af
an:
	if B != 0 {
		goto ao
	}
	eO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eP = m.G11
	cW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eO != eP {
		goto ap
	}
	if cW <= C {
		goto g
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(eQ+C<<2)))
	cX = *(*int32)(unsafe.Add(a, uint32(a3)))
	if cX < 1073741824 {
		cZ = cX
		a5 = a3
		goto B
	}
	a6 = a3
C:
	a7 = C + 1
	c7 = a6
aq:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c7
	if ay == 0 {
		goto n
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c8 {
		goto n
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c9
	if c9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
n:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eU = m.G26
	if ag == eU {
		goto D
	}
	eV = m.G14
	if ag == eV {
		goto D
	}
	eW = m.G5
	if ag != eW {
		goto ar
	}
D:
	eX = m.G26
	dc = base.B2i32(ag == eX)
as:
	if dc != 0 {
		goto z
	}
	dd = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[124])))
	a8 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[125])))
	eZ = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, eY, a8, eZ)
	a = m.M
	if ah == 0 {
		goto at
	}
	de = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < de {
		o = ah
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = de + 1
	o = ah
E:
	e3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e4 = m.G32
	if e3 == e4 {
		goto au
	}
	dl = -2147483647
	dm = c + 4
	ai = o
	V = 0
av:
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e5
	g = Fn9126(m, ai, dm, dl)
	a = m.M
	if V == 0 {
		goto o
	}
	dn = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dn {
		goto o
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = do
	if do != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
o:
	dp = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dp {
		goto F
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dq
	if dq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
F:
	dr = 206
	if g != 0 {
		goto aw
	}
	D = dr
	E = 0
	F = d
	goto c
p:
	eI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eJ = m.G32
	if eI == eJ {
		goto ax
	}
	cM = c | 4
	ae = n
	U = 0
	cN = -2147483645
ay:
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	fd = *(*int64)(unsafe.Add(a, uint32(b)+8))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eK
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = base.I64_rotl(fd, int64(32))
	A = Fn9126(m, ae, cM, cN)
	a = m.M
	if U == 0 {
		goto q
	}
	cO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cO {
		goto q
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cP
	if cP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
q:
	cQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cQ {
		goto G
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cR
	if cR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
G:
	if A != 0 {
		goto az
	}
	h = 204
	goto a
H:
	D = 208
	E = aj
	F = e
	goto c
I:
	D = 209
	E = aj
	F = e
	goto c
J:
	p = 0
	q = 211
	r = cF
	s = cG
	t = cH
	goto b
K:
	av = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ci
	if av == 0 {
		goto r
	}
	cm = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cm {
		goto r
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cn
	if cn != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
r:
	co = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[124])))
	aX = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[126])))
	eC = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, eB, aX, eC)
	a = m.M
	if ac == 0 {
		goto aA
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cp {
		l = ac
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cp + 1
	l = ac
L:
	eG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eH = m.G32
	if eG == eH {
		goto aB
	}
	cw = c + 4
	ad = l
	T = 0
	cx = -2147483646
aC:
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	fc = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = fc
	cy = Fn9126(m, ad, cw, cx)
	a = m.M
	if T == 0 {
		goto s
	}
	cz = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cz {
		goto s
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cA
	if cA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
s:
	cB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cB {
		goto M
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cC
	if cC != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
M:
	if cy == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ck
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aw == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cD {
		goto u
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cE
	if cE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	aG = cy
	goto j
h:
	cf = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cf {
		af = P
		d = R
		B = S
		goto d
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cg
	if cg != 0 {
		af = P
		d = R
		B = S
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	af = P
	d = R
	B = S
	goto d
aD:
	cc = m.T0[N].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if cc != 0 {
		ch = y
		ci = cc
		aV = k
		aW = u
		cj = z
		ck = ab
		cl = N
		goto K
	}
	cd = m.Env.PyErr_Occurred(m)
	a = m.M
	if cd == 0 {
		P = y
		Q = k
		R = u
		S = z
		goto h
	}
	ey = m.G15
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = Fn9157(m, cd, ez)
	a = m.M
	if eA != 0 {
		goto aE
	}
	ce = 0
	p = ce
	q = 209
	r = k
	s = u
	t = ce
	goto b
N:
	ev = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ew = m.G11
	b8 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if ev != ew {
		goto aF
	}
	if b8 <= O {
		P = as
		Q = v
		R = at
		S = au
		goto h
	}
	ex = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(ex+O<<2)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if b9 < 1073741824 {
		cb = b9
		aT = aR
		goto O
	}
	aU = aR
P:
	ch = as
	ci = aU
	aV = v
	aW = at
	cj = au
	ck = O + 1
	cl = 0
	goto K
i:
	if N != 0 {
		goto aD
	}
	as = y
	v = k
	at = u
	au = z
	O = ab
	goto N
Q:
	if bn == 0 {
		goto aG
	}
	bo = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[124])))
	aI = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[126])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, d5, aI, d6)
	a = m.M
	if Y == 0 {
		goto aH
	}
	bp = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bp {
		i = Y
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bp + 1
	i = Y
R:
	ea = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eb = m.G32
	if ea == eb {
		goto aI
	}
	Z = i
	K = 0
	bw = c + 4
	bx = -2147483646
aJ:
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	ec = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ed
	by = Fn9126(m, Z, bw, bx)
	a = m.M
	if K == 0 {
		goto v
	}
	bz = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bz {
		goto v
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bA
	if bA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
v:
	bB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bB {
		goto S
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bC
	if bC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
S:
	if by != 0 {
		aM = by
		goto w
	}
	D = 208
	E = 0
	F = e
	goto c
al:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = am
	bm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am
	if l2 == am {
		cF = bm
		cG = bl
		cH = am
		goto J
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	y = d4
	k = bm
	u = bl
	z = d3
	ab = d2
	N = d1
	goto i
ak:
	e = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aj
	if l2 != 0 {
		goto aK
	}
	D = 207
	E = aj
	F = e
	goto c
aj:
	dO = m.G5
	if l2 == dO {
		goto aL
	}
	bd = 203
	if l2 == 0 {
		h = bd
		goto a
	}
	dP = m.G1
	dQ = m.G16
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	m.Env.PyErr_SetString(m, dR, dP+38691)
	a = m.M
	h = bd
	goto a
aL:
	be = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[124])))
	aH = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[127])))
	dT = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, dS, aH, dT)
	a = m.M
	if W == 0 {
		goto aM
	}
	bf = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bf {
		n = W
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bf + 1
	n = W
	goto p
aM:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto T
	}
	dU = m.G20
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_GivenExceptionMatches(m, bg, dV)
	a = m.M
	if dW != 0 {
		goto aN
	}
	h = 204
	goto a
T:
	bh = Fn9140(m, aH)
	a = m.M
	if bh != 0 {
		n = bh
		goto p
	}
	h = 204
	goto a
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aK:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+48))
	al = *(*int32)(unsafe.Add(a, uint32(b)+44))
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dX = m.G26
	if X == dX {
		goto U
	}
	dY = m.G14
	if X == dY {
		goto U
	}
	dZ = m.G5
	if X != dZ {
		goto aO
	}
U:
	d0 = m.G26
	bn = base.B2i32(X == d0)
	goto Q
aO:
	bi = 0
	bj = m.Env.PyObject_IsTrue(m, X)
	a = m.M
	if bi <= bj {
		bn = bj
		goto Q
	}
	bk = 0
	p = bk
	q = 208
	r = bk
	s = e
	t = bi
	goto b
w:
	an = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aM
	if an == 0 {
		goto x
	}
	bE = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bE {
		goto x
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = bF
	if bF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
x:
	bG = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[124])))
	aN = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[128])))
	eg = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, ef, aN, eg)
	a = m.M
	if aa == 0 {
		goto aP
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bH {
		j = aa
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bH + 1
	j = aa
V:
	ek = *(*int32)(unsafe.Add(a, uint32(j)+4))
	el = m.G32
	if ek == el {
		goto aQ
	}
	L = j
	w = 0
	bO = c | 4
	bP = -2147483645
aR:
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	em = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = em
	en = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ep
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eo
	eq = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[129])))
	if x != 0 {
		goto aS
	}
	bY = L
	bZ = w
aT:
	p = 0
	q = 209
	r = bY
	s = e
	t = bZ
	goto b
aG:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bD = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bD {
		aM = aL
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bD + 1
	ee = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aM = ee
	goto w
aH:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto aU
	}
	d7 = m.G20
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_GivenExceptionMatches(m, bq, d8)
	a = m.M
	if d9 == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	br = Fn9140(m, aI)
	a = m.M
	if br == 0 {
		goto H
	}
	i = br
	goto R
aI:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bs {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bs + 1
aV:
	bt = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bt {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bt + 1
aW:
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bu {
		goto W
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bv
	if bv != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
W:
	Z = aJ
	K = aK
	bw = c
	bx = 3
	goto aJ
aP:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto aX
	}
	eh = m.G20
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_GivenExceptionMatches(m, bI, ei)
	a = m.M
	if ej == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	bJ = Fn9140(m, aN)
	a = m.M
	if bJ == 0 {
		goto I
	}
	j = bJ
	goto V
aQ:
	aO = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bK {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bK + 1
aY:
	bL = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bL {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bL + 1
aZ:
	bM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bM {
		goto X
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bN
	if bN != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
X:
	L = aO
	w = aP
	bO = c
	bP = 4
	goto aR
a0:
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	er = m.G11
	if b0 == er {
		goto a1
	}
	es = m.G13
	if b0 != es {
		goto a2
	}
a1:
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if b1 <= 1073741823 {
		goto a3
	}
	as = al
	v = f
	at = e
	au = ak
	O = 0
	goto N
aS:
	bQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bQ {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bQ + 1
a4:
	f = m.Env.PyObject_Vectorcall(m, L, bO, bP, x)
	a = m.M
	if w == 0 {
		goto y
	}
	bR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bR {
		goto y
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bS
	if bS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	bT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bT {
		goto Y
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bU
	if bU != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	bV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bV {
		goto Z
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bW
	if bW != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Z:
	if f != 0 {
		goto a0
	}
	bX = 0
	bY = bX
	bZ = bX
	goto aT
aa:
	if 1073741823 < aQ {
		y = al
		k = ap
		u = e
		z = ak
		ab = aq
		N = ar
		goto i
	}
	b7 = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b7
	if b7 != 0 {
		y = al
		k = ap
		u = e
		z = ak
		ab = aq
		N = ar
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	y = al
	k = ap
	u = e
	z = ak
	ab = aq
	N = ar
	goto i
a2:
	b4 = 0
	b5 = 209
	ao = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if ao != 0 {
		goto a5
	}
	p = f
	q = b5
	r = 0
	s = e
	t = b4
	goto b
a3:
	b2 = b1 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = b2
	b3 = 0
	aQ = b2
	ap = f
	aq = b3
	ar = b3
	goto aa
a5:
	et = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(et)+112))
	if b6 == 0 {
		p = f
		q = b5
		r = ao
		s = e
		t = b4
		goto b
	}
	eu = *(*int32)(unsafe.Add(a, uint32(f)))
	aQ = eu
	ap = ao
	aq = -1
	ar = b6
	goto aa
O:
	*(*int32)(unsafe.Add(a, uint32(aT))) = cb + 1
	aU = aT
	goto P
aF:
	if b8 <= O {
		P = as
		Q = v
		R = at
		S = au
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(v+O<<2+16)))
	ca = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ca {
		aU = aS
		goto P
	}
	cb = ca
	aT = aS
	goto O
aE:
	m.Env.PyErr_Clear(m)
	a = m.M
	P = y
	Q = k
	R = u
	S = z
	goto h
t:
	cF = aV
	cG = aW
	cH = 0
	goto J
aA:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto a6
	}
	eD = m.G20
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_GivenExceptionMatches(m, cq, eE)
	a = m.M
	if eF == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	cr = Fn9140(m, aX)
	a = m.M
	if cr == 0 {
		goto t
	}
	l = cr
	goto L
aB:
	aY = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cs {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cs + 1
a7:
	ct = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ct {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = ct + 1
a8:
	cu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cu {
		goto ab
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cv
	if cv != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ab:
	cw = c
	ad = aY
	T = aZ
	cx = 3
	goto aC
ax:
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cI {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cI + 1
a9:
	cJ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cJ {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cJ + 1
ba:
	cK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cK {
		goto ac
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cL
	if cL != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ac:
	cM = c
	ae = a0
	U = a1
	cN = 4
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	cS = *(*int32)(unsafe.Add(a, uint32(A)+4))
	eL = m.G11
	if cS == eL {
		goto bb
	}
	eM = m.G13
	if cS != eM {
		goto bc
	}
bb:
	cT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cT {
		cU = 0
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cT + 1
	cU = 0
bd:
	af = 0
	d = A
	B = cU
	goto d
bc:
	ax = m.Env.PyObject_GetIter(m, A)
	a = m.M
	if ax == 0 {
		h = 205
		goto a
	}
	eN = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(eN)+112))
	if cV != 0 {
		af = -1
		d = ax
		B = cV
		goto d
	}
	a2 = 0
	az = a2
	aA = 205
	aB = a2
	aC = ax
	aD = a2
	goto A
ad:
	D = 206
	E = dx
	F = d
	goto c
be:
	dx = 0
	goto ad
g:
	c2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c2 {
		goto ae
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c3
	if c3 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ae:
	c4 = m.G5
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < c5 {
		aF = c4
		goto e
	}
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c6))) = c5 + 1
	aF = c6
	goto e
ao:
	c0 = m.T0[B].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if c0 != 0 {
		a7 = C
		c7 = c0
		goto aq
	}
	c1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c1 == 0 {
		goto g
	}
	eR = m.G15
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = Fn9157(m, c1, eS)
	a = m.M
	if eT != 0 {
		goto bf
	}
	D = 205
	E = 0
	F = d
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(a5))) = cZ + 1
	a6 = a5
	goto C
ap:
	if cW <= C {
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d+16+C<<2)))
	cY = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cY {
		a6 = a4
		goto C
	}
	cZ = cY
	a5 = a4
	goto B
bf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
ar:
	da = 0
	db = m.Env.PyObject_IsTrue(m, ag)
	a = m.M
	if db < da {
		dx = da
		goto ad
	}
	dc = db
	goto as
af:
	goto be
at:
	df = m.Env.PyErr_Occurred(m)
	a = m.M
	if df == 0 {
		goto bg
	}
	e0 = m.G20
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_GivenExceptionMatches(m, df, e1)
	a = m.M
	if e2 == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	dg = Fn9140(m, a8)
	a = m.M
	if dg == 0 {
		goto af
	}
	o = dg
	goto E
au:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dh {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = dh + 1
bh:
	di = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < di {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = di + 1
bi:
	dj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dj {
		goto ag
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dk
	if dk != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ag:
	dl = 2
	dm = c
	ai = a9
	V = ba
	goto av
aw:
	e6 = m.G26
	if g == e6 {
		goto ah
	}
	e7 = m.G14
	if g == e7 {
		goto ah
	}
	e8 = m.G5
	if g != e8 {
		goto bj
	}
ah:
	e9 = m.G26
	du = base.B2i32(g == e9)
bk:
	dv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dv {
		goto ai
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dw
	if dw != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ai:
	if du != 0 {
		C = a7
		goto an
	}
	goto z
bj:
	ds = 0
	dt = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if ds <= dt {
		du = dt
		goto bk
	}
	p = g
	q = dr
	r = ds
	s = d
	t = 0
	goto b
}
func Fn9447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, c5, b, c6, at, au, aO, av, aP, X, c7, c8, aQ, c9, Y, aR int32
	var aw, aS, ax, aT, da, Z, aU, aa, db, dc, dd, ab, aV, aW, ac, aX int32
	var aY, ad, aZ, a0, a1, C, a2, e, n, a3, de, a4, df, ay, dg, D int32
	var a5, a6, dh, di, dj, a7, a8, dk, az, aA, a9, ba, bb, bc, bd, z int32
	var E, be, bf, bg, bh, bi, bj, bk, o, dl, dm, aB, aC, bl, bm, bn int32
	var bo, bp, F, A, bq, br, bs, bt, bu, bv, d, ae, dn, do, dp, bw int32
	var bx, by, dq, dr, G, bz, bA, ds, dt, af, bB, bC, bD, bE, bF, bG int32
	var bH, bI, aD, aE, du, dv, dw, aF, dx, dy, dz, bJ, aG, dA, dB, l int32
	var bK, bL, bM, dC, dD, dE, dF, bN, bO, bP, bQ, bR, dG, bS, ag, dH int32
	var dI, dJ, ah, bT, q, bU, dK, dL, dM, bV, H, bW, bX, bY, dN, dO int32
	var I, bZ, b0, b1, ai, b2, b3, s, b4, aH, dP, j, b5, k, r, b6 int32
	var dQ, dR, c, b7, b8, b9, ca, dS, cb, dT, dU, dV, dW, J, dX, cc int32
	var cd, dY, ce, cf, cg, dZ, ch, ci, d0, d1, d2, d3, cj, aI, ck, aJ int32
	var cl, cm, d4, d5, cn, co, cp, cq, d6, K, aK, cr, cs, B, d7, d8 int32
	var aL, aj, aM, ct, cu, L, d9, ea, ak, cv, cw, cx, cy, cz, cA, cB int32
	var cC, cD, cE, cF, cG, cH, cI, cJ, t, cK, al, am, cL, cM, u, cN int32
	var N, O, P, Q, R, an, ao, cO, f, g, h, i, cP, eb, ap, S int32
	var T, U, V, cQ, v, w, x, y, cR, cS, cT, cU, cV, cW, cX, cY int32
	var p, aq, cZ, c0, ar, c1, c2, as, c3, c4, W int32
	var ec int64
	var ed float64
	_ = dd
	aN = 0
	c5 = m.G0
	b = c5 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	c6 = m.G1
	ec = *(*int64)(unsafe.Add(a, uint32(c6)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ec
	if l3 == aN {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if at <= -1 {
		goto b
	}
	if at == 0 {
		goto v
	}
	if l2 != 2 {
		goto w
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aO {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aO + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aP {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aP + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = av
	X = 0
	c7 = m.G1
	c8 = Fn9434(m, l3, l1+l2<<2, b+48, X, b+32, X, at, c7+8336, X)
	a = m.M
	if c8 < X {
		goto Z
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aQ != 0 {
		a2 = aQ
		goto aa
	}
	c9 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[131])))
	aR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aR {
		C = Y
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aR + 1
	C = Y
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	a2 = C
aa:
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+87)))
	if de&16 == 0 {
		goto ab
	}
	a4 = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[132])))
	ay = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[133])))
	dg = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, df, ay, dg)
	a = m.M
	if D == 0 {
		goto ac
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		o = D
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a5 + 1
	o = D
x:
	dl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dm = m.G32
	if dl == dm {
		goto ad
	}
	bp = b + 52
	F = o
	A = 0
	bq = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A
	br = Fn9380(m, F, bp, bq)
	a = m.M
	if A == 0 {
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bs {
		goto j
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bt
	if bt != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	bu = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bu {
		goto y
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bv
	if bv != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
y:
	if br == 0 {
		goto k
	}
	d = br
af:
	ae = 0
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[134])))
	dp = m.Env.PyObject_HasAttrWithError(m, e, do)
	a = m.M
	switch dp + 1 {
	case 0:
		f = ae
		g = ae
		h = ae
		i = 234
		goto a
	case 1:
		goto ag
	default:
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bw {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bw + 1
ah:
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bx {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bx + 1
ai:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = by
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	G = m.Env.PyObject_VectorcallMethod(m, dr, b+48, int32(-2147483647), by)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bz {
		goto z
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bA
	if bA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if G != 0 {
		goto aj
	}
	al = d
	am = 236
ak:
	cL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cL {
		cN = am
		goto A
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cM
	u = 0
	if cM == u {
		N = al
		O = u
		P = u
		Q = u
		R = am
		goto c
	}
	f = u
	g = u
	h = u
	i = am
a:
	cP = m.G1
	Fn9382(m, cP+8328, i, cP+3069)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = eb
	S = f
	T = g
	U = h
	V = ae
B:
	if 1073741823 < ap {
		v = S
		w = T
		x = U
		y = V
		goto l
	}
	cQ = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cQ
	if cQ != 0 {
		v = S
		w = T
		x = U
		y = V
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	v = S
	w = T
	x = U
	y = V
l:
	if w == 0 {
		goto m
	}
	cR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cR {
		goto m
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cS
	if cS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	if x == 0 {
		goto n
	}
	cT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cT {
		goto n
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cU
	if cU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	if v == 0 {
		p = y
		goto d
	}
	cV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cV {
		p = y
		goto d
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cW
	if cW != 0 {
		p = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = y
d:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aq == 0 {
		goto o
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cZ {
		goto o
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c0
	if c0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
o:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ar == 0 {
		goto p
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c1 {
		goto p
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c2
	if c2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
p:
	as = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if as == 0 {
		W = p
		goto e
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c3 {
		W = p
		goto e
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c4
	if c4 != 0 {
		W = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	W = p
e:
	m.G0 = b + 64
	return W
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ac == 0 {
		goto q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aX {
		goto q
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = aY
	if aY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
q:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ad == 0 {
		goto r
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aZ {
		goto r
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = a0
	if a0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
r:
	a1 = m.G1
	Fn9382(m, a1+8328, 216, a1+3069)
	a = m.M
	W = 0
	goto e
Z:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ab == 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aV {
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = aW
	if aW != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 8336
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 29034
	db = m.G16
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, aa+105968, b)
	a = m.M
	goto b
v:
	if l2 != 2 {
		goto w
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aS {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aS + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aT {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aT + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ax
	da = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[131])))
	aU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aU {
		C = Z
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aU + 1
	C = Z
	goto i
C:
	cY = m.G1
	Fn9382(m, cY+8328, cX, cY+3069)
	a = m.M
	p = 0
	goto d
k:
	cX = 230
	goto C
ab:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a8 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a8 + 1
an:
	dk = m.G32
	if a3 == dk {
		goto ao
	}
	bd = b + 52
	z = 0
	E = n
	be = -2147483648
ap:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	bg = Fn9380(m, E, bd, be)
	a = m.M
	if z == bf {
		goto s
	}
	bh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bh {
		goto s
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bi
	if bi != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	bj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bj {
		goto D
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bk
	if bk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	if bg != 0 {
		d = bg
		goto af
	}
	cX = 232
	goto C
ac:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto aq
	}
	dh = m.G20
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_GivenExceptionMatches(m, a6, di)
	a = m.M
	if dj == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	a7 = Fn9391(m, ay)
	a = m.M
	if a7 != 0 {
		o = a7
		goto x
	}
	goto k
ao:
	az = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a9 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a9 + 1
ar:
	ba = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ba {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ba + 1
as:
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bb {
		goto E
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bc
	if bc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	bd = b + 48
	z = aA
	E = az
	be = 1
	goto ap
ad:
	aB = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bl {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bl + 1
at:
	bm = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bm {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bm + 1
au:
	bn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bn {
		goto F
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bo
	if bo != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	bp = b + 48
	F = aB
	A = aC
	bq = 2
	goto ae
f:
	cO = 0
	f = cO
	g = an
	h = cO
	i = ao
	goto a
c:
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	f = O
	g = P
	h = Q
	i = R
	goto a
A:
	an = 0
	ao = cN
	goto f
ag:
	aE = 0
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[135])))
	dw = m.Env.PyObject_HasAttrWithError(m, e, dv)
	a = m.M
	switch dw + 1 {
	case 0:
		f = aE
		g = aE
		h = aE
		i = 241
		goto a
	case 1:
		goto G
	default:
	}
	aF = 0
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[136])))
	dz = m.Env.PyObject_HasAttrWithError(m, e, dy)
	a = m.M
	switch dz + 1 {
	case 0:
		f = aF
		g = aF
		h = aF
		i = 242
		goto a
	case 1:
		goto G
	default:
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bJ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bJ + 1
av:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	l = m.Env.PyObject_VectorcallMethod(m, dB, b+48, int32(-2147483647), aG)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bK {
		goto H
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bL
	if bL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	bM = 243
	if l == 0 {
		an = aG
		ao = bM
		goto f
	}
	dC = m.G26
	if l == dC {
		goto I
	}
	dD = m.G14
	if l == dD {
		goto I
	}
	dE = m.G5
	if l != dE {
		goto aw
	}
I:
	dF = m.G26
	bP = base.B2i32(l == dF)
ax:
	bQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bQ {
		goto J
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bR
	if bR != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	if bP != 0 {
		goto ay
	}
G:
	dG = m.G1
	bS = 246
	ag = m.Env.PyObject_Repr(m, e)
	a = m.M
	if ag == 0 {
		cN = bS
		goto A
	}
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[137])))
	dI = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dJ = m.G33
	if dI == dJ {
		q = ag
		goto az
	}
	ah = 0
	bT = Fn9448(m, ag, dH)
	a = m.M
	if bT == ah {
		f = ah
		g = ah
		h = ah
		i = bS
		goto a
	}
	q = bT
az:
	bU = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	dM = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(q)+16))
	H = Fn9387(m, b+48, 3, dM+52, bV<<25>>31+int32(uint32(bV)>>2)&7)
	a = m.M
	if H != 0 {
		goto aA
	}
	al = q
	am = 246
	goto ak
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	af = m.Env.PyObject_VectorcallMethod(m, dt, b+48, int32(-2147483646), int32(0))
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bB {
		goto K
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bC
	if bC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	bD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bD {
		goto L
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bE
	if bE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
L:
	if af == 0 {
		an = 0
		ao = 236
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bF {
		goto M
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bG
	if bG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
M:
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(bH <= 1073741823) {
		p = d
		goto d
	}
	bI = bH + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bI
	aD = 0
	ap = bI
	S = aD
	T = aD
	U = aD
	V = d
	goto B
aB:
	cH = 0
	cI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cI {
		f = cH
		g = bN
		h = cH
		i = bM
		goto a
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cJ
	t = 0
	cK = 243
	if cJ == t {
		N = l
		O = t
		P = t
		Q = t
		R = cK
		goto c
	}
	f = t
	g = t
	h = t
	i = cK
	goto a
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a2
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aH
	dP = m.G38
	j = Fn9380(m, dP, b+52, -2147483647)
	a = m.M
	if j != 0 {
		goto aC
	}
	b5 = 0
	f = aH
	g = b5
	h = b5
	i = 251
	goto a
aw:
	bN = 0
	bO = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if bO < bN {
		goto aB
	}
	bP = bO
	goto ax
aA:
	bW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bW {
		goto N
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bX
	if bX != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H
	dN = m.G34
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	I = Fn9380(m, dO, b+44, -2147483647)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bZ {
		goto O
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b0
	if b0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
O:
	b1 = 245
	if I == 0 {
		an = bY
		ao = b1
		goto f
	}
	ai = 0
	Fn9435(m, I, ai)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b2 {
		f = ai
		g = ai
		h = ai
		i = b1
		goto a
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b3
	s = 0
	b4 = 245
	if b3 == s {
		N = I
		O = s
		P = s
		Q = s
		R = b4
		goto c
	}
	f = s
	g = s
	h = s
	i = b4
	goto a
aC:
	k = m.Env.PyMemoryView_FromObject(m, j)
	a = m.M
	if k == 0 {
		f = aH
		g = j
		h = 0
		i = 252
		goto a
	}
	r = 0
t:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b6 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b6 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	c = m.Env.PyObject_VectorcallMethod(m, dR, b+48, int32(-2147483646), int32(0))
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b7 {
		goto P
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b8
	if b8 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	if c != 0 {
		goto aE
	}
	f = r
	g = j
	h = k
	i = 254
	goto a
g:
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if cE <= 1073741823 {
		goto aF
	}
	f = c
	g = j
	h = k
	i = 259
	goto a
aG:
	if 1073741823 < aL {
		goto g
	}
	cD = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cD
	if cD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto g
aH:
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	if cB <= 1073741823 {
		goto aI
	}
	v = c
	w = j
	x = k
	y = d
	goto l
aE:
	if r == 0 {
		goto u
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b9 {
		goto u
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ca
	if ca != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	dS = m.G5
	if c != dS {
		goto aJ
	}
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cb
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dU
	dV = m.G77
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	J = Fn9380(m, dW, b+52, -2147483647)
	a = m.M
	dX = m.G5
	cc = 256
	if J == cb {
		f = dX
		g = j
		h = k
		i = cc
		goto a
	}
	Fn9435(m, J, 0)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(J)))
	dY = m.G5
	if 1073741823 < cd {
		f = dY
		g = j
		h = k
		i = cc
		goto a
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ce
	cf = m.G5
	cg = 256
	if ce == 0 {
		N = J
		O = cf
		P = j
		Q = k
		R = cg
		goto c
	}
	f = cf
	g = j
	h = k
	i = cg
	goto a
aJ:
	dZ = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[142])))
	if c == ch {
		goto Q
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d0 = m.G27
	if ci != d0 {
		goto aK
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aI = d1 & 1
R:
	if aI != 0 {
		goto Q
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ck {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ck + 1
aL:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		cm = aJ
		goto aM
	}
	cl = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	cm = cl
aM:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(d4)+87)))
	if d5&1 == 0 {
		goto aN
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	co = int32(uint32(cn) >> 3)
	switch co {
	case 0:
		aj = cm
		aM = co
		goto S
	case 1:
		goto aO
	default:
	}
	d6 = m.Env.PyLong_AsSsize_t(m, c)
	a = m.M
	B = d6
h:
	if B == -1 {
		goto T
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = d7
	aM = B
S:
	if 1073741823 < aj {
		goto U
	}
	ct = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ct
	if ct != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	cu = 0
	L = m.Env.PySequence_GetSlice(m, k, cu, aM)
	a = m.M
	if L == cu {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	ak = m.Env.PyObject_VectorcallMethod(m, ea, b+48, int32(-2147483646), int32(0))
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cv {
		goto V
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cw
	if cw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
V:
	cx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cx {
		goto W
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cy
	if cy != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
W:
	if ak != 0 {
		goto aP
	}
	f = c
	g = j
	h = k
	i = 259
	goto a
Q:
	goto aH
aK:
	d2 = m.G25
	if ci == d2 {
		ed = *(*float64)(unsafe.Add(a, uint32(c)+8))
		aI = base.F64_eq(ed, float64(0))
		goto R
	}
	d3 = m.Env.PyObject_RichCompare(m, c, ch, int32(2))
	a = m.M
	cj = Fn9442(m, d3)
	a = m.M
	if 0 <= cj {
		aI = cj
		goto R
	}
	f = c
	g = j
	h = k
	i = 257
	goto a
T:
	d8 = m.Env.PyErr_Occurred(m)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if d8 != 0 {
		goto aG
	}
	aj = aL
	aM = -1
	goto S
aN:
	K = m.Env.PyNumber_Index(m, c)
	a = m.M
	if K == 0 {
		goto T
	}
	aK = Fn9449(m, K)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cr {
		B = aK
		goto h
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cs
	if cs != 0 {
		B = aK
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	B = aK
	goto h
aO:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cn&2 != 0 {
		goto aQ
	}
	cq = cp
aR:
	B = cq
	goto h
aQ:
	cq = 0 - cp
	goto aR
aP:
	cz = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cz {
		r = c
		goto t
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cA
	if cA != 0 {
		r = c
		goto t
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	r = c
	goto t
aI:
	cC = cB + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cC
	ap = cC
	S = c
	T = j
	U = k
	V = d
	goto B
aF:
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cF
	cG = 259
	if cF != 0 {
		f = c
		g = j
		h = k
		i = cG
		goto a
	}
	N = d
	O = c
	P = j
	Q = k
	R = cG
	goto c
}
func Fn11076(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, de, b, aX, S, aY, aj, aZ, ak, a0, al, a1, df, a2, dg, am int32
	var a3, an, a4, ao, a5, T, dh, di, dj, dk, a6, dl, a7, a8, ap, aq int32
	var dm, ar, as, t, u, dn, do, dp, dq, a9, dr, ba, ds, o, v, dt int32
	var bb, du, dv, d, bc, bd, be, dw, at, dx, z, bf, bg, dy, dz, dA int32
	var bh, l, dB, bi, dC, bj, dD, dE, h, au, bk, bl, bm, av, A, dF int32
	var dG, dH, dI, w, bn, dJ, dK, aw, ax, bo, bp, bq, br, x, q, bs int32
	var bt, bu, dL, r, bv, i, bw, bx, by, bz, bA, bB, bC, bD, ay, bE int32
	var bF, bG, bH, az, dM, dN, j, bI, aA, bJ, bK, bL, bM, aB, dO, dP int32
	var B, bN, aC, bO, bP, bQ, dQ, dR, e, bR, bS, bT, bU, bV, bW, aD int32
	var dS, bX, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, U, f, aE int32
	var d4, bY, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, V, W, g int32
	var eg, bZ, eh, b0, ei, ej, c, b1, aF, ek, b2, b3, el, em, en, eo int32
	var ep, eq, er, es, et, eu, ev, X, ew, aG, Y, b4, k, b5, ex, b6 int32
	var b7, ey, ez, eA, Z, b8, aH, aI, aJ, b9, ca, cb, aK, eB, n, aa int32
	var cc, cd, eC, ce, cf, cg, y, aL, C, D, aM, ch, eD, ci, cj, ck int32
	var eE, cl, cm, cn, co, cp, cq, cr, cs, eF, eG, eH, ct, cu, E, F int32
	var G, cv, cw, cx, s, aN, aO, cy, cz, cA, cB, cC, aP, aQ, aR, aS int32
	var aT, cD, cE, cF, cG, cH, cI, cJ, ab, cK, cL, H, I, J, K, cM int32
	var L, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, aU, aV, cY, p int32
	var N, O, cZ, c0, ac, c1, c2, ad, c3, c4, ae, c5, c6, P, af, eI int32
	var eJ, eK, ag, c7, c8, ah, c9, da, ai, db, dc, dd, Q, R int32
	var eL, eM int64
	_, _ = dj, eK
	aW = 0
	de = m.G0
	b = de - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aX = m.G1
	eL = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eM
	if l3 == aW {
		goto x
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto b
	}
	if S == 0 {
		goto x
	}
	aY = l1 + l2<<2
	switch l2 {
	case 0:
		goto ab
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 75327
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 29034
	dh = m.G16
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, T+105968, b)
	a = m.M
c:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ah == 0 {
		goto g
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c9 {
		goto g
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = da
	if da != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
g:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ai == 0 {
		goto h
	}
	db = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < db {
		goto h
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dc
	if dc != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
h:
	dd = m.G1
	Fn11031(m, dd+75079, 10, dd+1381)
	a = m.M
	Q = b
	R = 0
d:
	m.G0 = Q + 96
	return R
b:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ag == 0 {
		goto c
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c7 {
		goto c
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c8
	if c8 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 75327
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 29034
	eI = m.G16
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_Format(m, eJ, af+105968, b+32)
	a = m.M
	goto b
ae:
	P = u + 2
	goto a
af:
	P = u + 3
	goto a
ag:
	P = l2 + aq
	goto a
e:
	dr = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[145])))
	ds = *(*int32)(unsafe.Add(a, uint32(b)+72))
	o = *(*int32)(unsafe.Add(a, uint32(b)+68))
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dt = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if bb == 0 {
		goto ah
	}
	du = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, v, ba)
	a = m.M
	d = du
ai:
	bc = 0
	if d == bc {
		goto A
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bd + 1
aj:
	be = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[146])))
	at = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[147])))
	dx = *(*int32)(unsafe.Add(a, uint32(at)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, dw, at, dx)
	a = m.M
	if z == 0 {
		goto ak
	}
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bf {
		l = z
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bf + 1
	l = z
B:
	dB = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[148])))
	dC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if bj == 0 {
		goto al
	}
	dD = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, l, bi)
	a = m.M
	h = dD
am:
	au = 13
	if h != 0 {
		goto an
	}
	bk = 0
	cz = l
	cA = bk
	cB = au
	cC = bk
ao:
	aP = cz
	aQ = 0
	aR = cA
	aS = cB
	aT = cC
C:
	cD = aP
	cE = d
	cF = aQ
	cG = aR
	cH = aS
	cI = aT
	cJ = 0
	ab = d
ap:
	cK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cK {
		goto D
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cL
	if cL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
D:
	H = cD
	I = cE
	J = cG
	K = cF
	cM = cH
	L = cI
	cN = cJ
aq:
	if I == 0 {
		goto i
	}
	cO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cO {
		goto i
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cP
	if cP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	if L == 0 {
		goto j
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cQ {
		goto j
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cR
	if cR != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	if J == 0 {
		goto k
	}
	cS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cS {
		goto k
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cT
	if cT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	if H == 0 {
		goto l
	}
	cU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cU {
		goto l
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cV
	if cV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	if K == 0 {
		goto m
	}
	cW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cW {
		goto m
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cX
	if cX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
m:
	aU = cM
	aV = cN
E:
	cY = m.G1
	Fn11031(m, cY+75079, aU, cY+1381)
	a = m.M
	p = b
	N = bc
	O = aV
ar:
	if O == 0 {
		goto n
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cZ {
		goto n
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c0
	if c0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
n:
	ac = *(*int32)(unsafe.Add(a, uint32(p)+64))
	if ac == 0 {
		goto o
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c1 {
		goto o
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = c2
	if c2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
o:
	ad = *(*int32)(unsafe.Add(a, uint32(p)+68))
	if ad == 0 {
		goto p
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < c3 {
		goto p
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = c4
	if c4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
p:
	ae = *(*int32)(unsafe.Add(a, uint32(p)+72))
	if ae == 0 {
		Q = p
		R = N
		goto d
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c5 {
		Q = p
		R = N
		goto d
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = c6
	if c6 != 0 {
		Q = p
		R = N
		goto d
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	Q = p
	R = N
	goto d
F:
	a7 = 3
	a8 = l2 & a7
	if a8 == a7 {
		as = l2
		goto as
	}
	ap = b + 64 + l2<<2
	aq = 0
at:
	dm = *(*int32)(unsafe.Add(a, uint32(ap)))
	if dm == 0 {
		goto ag
	}
	ar = aq + 1
	if a8^ar != 3 {
		ap = ap + 4
		aq = ar
		goto at
	}
	as = l2 + ar
as:
	if uint32(l2) < 3 {
		goto e
	}
	t = b + 64 + as<<2
	u = as
au:
	dn = *(*int32)(unsafe.Add(a, uint32(t)))
	if dn == 0 {
		P = u
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if do != 0 {
		goto av
	}
	P = u + 1
	goto a
ab:
	dk = m.G1
	a6 = 0
	dl = Fn11077(m, l3, aY, b+80, b+64, l2, S, dk+75327, a6)
	a = m.M
	if dl < a6 {
		goto b
	}
	goto F
x:
	if l2 != 3 {
		goto ad
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a3 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a3 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a4 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a4 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a5 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a5 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	goto e
y:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a1 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a1 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	df = m.G1
	a2 = 0
	dg = Fn11077(m, l3, aY, b+80, b+64, l2, S, df+75327, a2)
	a = m.M
	if dg < a2 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto F
z:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a0 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	goto y
ac:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aZ {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aZ + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	goto z
av:
	dp = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if dp == 0 {
		goto ae
	}
	dq = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if dq == 0 {
		goto af
	}
	a9 = u + 4
	if a9 != 3 {
		t = t + 16
		u = a9
		goto au
	}
	goto e
ah:
	dv = m.Env.PyObject_GetAttr(m, v, ba)
	a = m.M
	d = dv
	goto ai
q:
	cy = 0
	cz = cy
	cA = cy
	cB = aN
	cC = aO
	goto ao
G:
	aN = 12
	aO = 0
	goto q
aC:
	aD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dS = m.G33
	if aD != dS {
		goto aD
	}
	bX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bX {
		f = o
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bX + 1
	f = o
H:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d4 = m.G33
	if aE != d4 {
		goto aE
	}
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bY {
		g = e
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bY + 1
	g = e
I:
	eg = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[145])))
	eh = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(eh)+72))
	if b0 == 0 {
		goto aF
	}
	ei = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, v, bZ)
	a = m.M
	c = ei
aG:
	b1 = 0
	if c != 0 {
		goto aH
	}
	E = g
	F = b1
	G = 0
r:
	cv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cv {
		goto J
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cw
	if cw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	cx = 17
	s = 0
	if G == s {
		H = s
		I = E
		J = s
		K = s
		cM = cx
		L = F
		cN = e
		goto aq
	}
	cD = s
	cE = E
	cF = s
	cG = s
	cH = cx
	cI = F
	cJ = e
	ab = G
	goto ap
A:
	aU = 11
	aV = 0
	goto E
ak:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto aI
	}
	dy = m.G20
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_GivenExceptionMatches(m, bg, dz)
	a = m.M
	if dA == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bh = Fn11033(m, at)
	a = m.M
	if bh == 0 {
		goto G
	}
	l = bh
	goto B
al:
	dE = m.Env.PyObject_GetAttr(m, l, bi)
	a = m.M
	h = dE
	goto am
an:
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bl {
		goto K
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bm
	if bm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	av = 0
	A = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[149])))
	dG = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[150])))
	dH = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[146])))
	dI = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[151])))
	w = Fn11025(m, A+881648, av, dF, av, dG, dH, dI)
	a = m.M
	if w == 0 {
		bn = 0
		aP = bn
		aQ = h
		aR = bn
		aS = au
		aT = av
		goto C
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dK = m.G32
	if dJ == dK {
		goto aJ
	}
	x = h
	q = 0
	bs = b + 80 | 4
	bt = -2147483647
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ds
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	bu = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dL
	r = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[153])))
	if r == 0 {
		bE = w
		bF = x
		bG = q
		goto aL
	}
	bv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bv {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bv + 1
aM:
	i = m.Env.PyObject_Vectorcall(m, x, bs, bt, r)
	a = m.M
	if q == 0 {
		goto s
	}
	bw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bw {
		goto s
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bx
	if bx != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	by = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < by {
		goto L
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bz
	if bz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	bA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bA {
		goto M
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bB
	if bB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
M:
	bC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bC {
		goto N
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bD
	if bD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
N:
	if i != 0 {
		goto aN
	}
	ay = 0
	bE = ay
	bF = ay
	bG = ay
aL:
	aP = bE
	aQ = bF
	aR = bG
	aS = au
	aT = 0
	goto C
aJ:
	aw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bo {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bo + 1
aO:
	bp = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bp {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bp + 1
aP:
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		goto O
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = br
	if br != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	x = aw
	q = ax
	bs = b + 80
	bt = 2
	goto aK
aN:
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bH {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bH + 1
aQ:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	j = m.Env.PyObject_VectorcallMethod(m, dN, b+80, int32(-2147483647), az)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bI {
		goto t
	}
	aA = bI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		bK = aA
		goto aR
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bJ {
		goto t
	}
	bK = bJ
aR:
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bL
	if bL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	if j == 0 {
		aN = 14
		aO = az
		goto q
	}
	bM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bM {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bM + 1
aS:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	B = m.Env.PyObject_VectorcallMethod(m, dP, b+80, int32(-2147483647), aB)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bN {
		goto u
	}
	aC = bN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		bP = aC
		goto aT
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bO {
		goto u
	}
	bP = bO
aT:
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bQ
	if bQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	if B == 0 {
		aN = 15
		aO = aB
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	e = m.Env.PyObject_VectorcallMethod(m, dR, b+80, int32(-2147483646), int32(0))
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bR {
		goto P
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bS
	if bS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	bT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bT {
		goto Q
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bU
	if bU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Q:
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		goto R
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bW
	if bW != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
R:
	if e != 0 {
		goto aC
	}
	goto A
aD:
	dT = m.G27
	if aD != dT {
		goto aU
	}
	dU = m.G27
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+44))
	dW = m.T0[dV].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	U = dW
S:
	if U != 0 {
		f = U
		goto H
	}
	aU = 17
	aV = e
	goto E
aU:
	dX = m.G25
	if aD == dX {
		dY = m.G25
		dZ = *(*int32)(unsafe.Add(a, uint32(dY)+44))
		d0 = m.T0[dZ].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		U = d0
		goto S
	}
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[157])))
	d3 = m.Env.PyObject_Format(m, o, d2)
	a = m.M
	U = d3
	goto S
aE:
	d5 = m.G27
	if aE != d5 {
		goto aV
	}
	d6 = m.G27
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+44))
	d8 = m.T0[d7].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	V = d8
T:
	W = 0
	if V == W {
		E = W
		F = W
		G = W
		goto r
	}
	g = V
	goto I
aV:
	d9 = m.G25
	if aE == d9 {
		ea = m.G25
		eb = *(*int32)(unsafe.Add(a, uint32(ea)+44))
		ec = m.T0[eb].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		V = ec
		goto T
	}
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[157])))
	ef = m.Env.PyObject_Format(m, e, ee)
	a = m.M
	V = ef
	goto T
aF:
	ej = m.Env.PyObject_GetAttr(m, v, bZ)
	a = m.M
	c = ej
	goto aG
aH:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ek = m.G33
	if aF != ek {
		goto aW
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b2 <= 1073741823 {
		goto aX
	}
	k = c
v:
	b5 = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	ey = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(g)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Z = 2
	b8 = ey + ez + eA + Z
	aH = 25
	aI = 31
	aJ = 7
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ca = b7<<(uint(aH)%32)>>(uint(aI)%32) + int32(uint32(b7)>>(uint(Z)%32))&aJ | (b6<<(uint(aH)%32)>>(uint(aI)%32) + int32(uint32(b6)>>(uint(Z)%32))&aJ) | (b9<<(uint(aH)%32)>>(uint(aI)%32) + int32(uint32(b9)>>(uint(Z)%32))&aJ)
	cb = 4
	if ca < cb {
		goto aY
	}
	aK = cb
aZ:
	eB = *(*int32)(unsafe.Add(a, uint32(b5+625840+aK<<2)))
	n = m.Env.PyUnicode_New(m, b8, eB)
	a = m.M
	if n == 0 {
		goto f
	}
	aa = aK >> 1
	cc = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if cc&32 == 0 {
		goto a0
	}
	if cc&64 != 0 {
		goto a1
	}
	cd = 28
a2:
	ce = n + cd
a3:
	cf = int32(base.Ui32(int32(2147483647)) >> (uint(aa) % 32))
	if cf < b8 {
		goto U
	}
	cg = 0
	y = cg
	aL = cg
a4:
	C = *(*int32)(unsafe.Add(a, uint32(b+80+aL)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if D == 0 {
		cl = y
		goto a5
	}
	if cf-D < y {
		goto U
	}
	aM = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if aM&32 == 0 {
		goto a6
	}
	if aM&64 != 0 {
		goto a7
	}
	ch = 28
a8:
	ci = C + ch
a9:
	if int32(uint32(aM)>>2)&7 != int32(1)<<(uint(aa)%32) {
		goto ba
	}
	cj = D << (uint(aa) % 32)
	if cj == 0 {
		goto w
	}
	base.MemoryCopy(m, int32(int64(ce)+int64(y<<(uint(aa)%32))), ci, cj)
w:
	cl = D + y
a5:
	cm = aL + 4
	if cm != 16 {
		y = cl
		aL = cm
		goto a4
	}
	cn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cn {
		goto V
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = co
	if co != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	cp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cp {
		goto W
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cq
	if cq != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
W:
	cr = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cr {
		goto X
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cs
	if cs != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
X:
	p = b
	N = n
	O = e
	goto ar
Y:
	if 1073741823 < aG {
		k = Y
		goto v
	}
	b4 = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b4
	if b4 != 0 {
		k = Y
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = Y
	goto v
aW:
	el = m.G27
	if aF != el {
		goto bb
	}
	em = m.G27
	en = *(*int32)(unsafe.Add(a, uint32(em)+44))
	eo = m.T0[en].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	X = eo
Z:
	if X != 0 {
		goto bc
	}
	E = g
	F = c
	G = 0
	goto r
aX:
	b3 = b2 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = b3
	aG = b3
	Y = c
	goto Y
bb:
	ep = m.G25
	if aF == ep {
		eq = m.G25
		er = *(*int32)(unsafe.Add(a, uint32(eq)+44))
		es = m.T0[er].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		X = es
		goto Z
	}
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[157])))
	ev = m.Env.PyObject_Format(m, c, eu)
	a = m.M
	X = ev
	goto Z
bc:
	ew = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = ew
	Y = X
	goto Y
f:
	E = g
	F = b1
	G = k
	goto r
aY:
	aK = ca
	goto aZ
a0:
	eC = *(*int32)(unsafe.Add(a, uint32(n)+28))
	ce = eC
	goto a3
a1:
	cd = 20
	goto a2
aa:
	ct = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ct {
		goto f
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cu
	if cu != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto f
U:
	eF = m.G1
	eG = m.G40
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	m.Env.PyErr_SetString(m, eH, eF+58360)
	a = m.M
	goto aa
a6:
	eD = *(*int32)(unsafe.Add(a, uint32(C)+28))
	ci = eD
	goto a9
a7:
	ch = 20
	goto a8
ba:
	ck = 0
	eE = m.Env.PyUnicode_CopyCharacters(m, n, y, C, ck, D)
	a = m.M
	if eE < ck {
		goto aa
	}
	goto w
	goto w
}
func Fn12100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var do, b, a1, dp, aq, a2, aA, a3, aB, a4, dq, dr, aC, a5, aD, a6 int32
	var ar, ds, dt, du, dv, dw, a7, aE, aF, a8, dx, a9, ba, aG, H, I int32
	var dy, dz, dA, dB, bb, dC, c, bc, dD, dE, f, bd, be, bf, bg, dF int32
	var dG, bh, bi, as, bj, dH, bk, aH, bl, bm, V, dI, dJ, dK, dL, bn int32
	var bo, bp, dM, dN, dO, at, bq, aI, br, bs, bt, aJ, W, X, bu, bv int32
	var g, bw, bx, by, dP, aK, r, Y, bz, dQ, dR, bA, bB, bC, bD, bE int32
	var d, e, bF, dS, aL, dT, Z, bG, bH, dU, dV, dW, bI, i, dX, bJ int32
	var dY, bK, dZ, d0, j, bL, bM, bN, d1, d2, aM, aN, bO, bP, bQ, bR int32
	var bS, aa, J, bT, au, bU, bV, bW, bX, bY, bZ, b0, d3, aO, d4, ab int32
	var b1, b2, d5, d6, d7, b3, h, n, b4, b5, d8, d9, aP, aQ, b6, b7 int32
	var b8, b9, K, ca, s, cb, ea, eb, t, cc, u, cd, ce, cf, cg, ch int32
	var ci, cj, ck, aR, cl, cm, cn, ec, co, ed, cp, ee, ef, cq, cr, cs int32
	var eg, ct, eh, cu, ei, ej, k, ek, cv, el, cw, em, en, o, cx, cy int32
	var eo, cz, ep, cA, eq, er, cB, aS, cC, cD, es, cE, et, cF, eu, ev int32
	var l, ew, cG, ex, cH, ey, ez, p, cI, cJ, eA, cK, eB, cL, eC, eD int32
	var cM, cN, cO, cP, cQ, cR, v, w, x, y, cS, cT, ac, cU, cV, cW int32
	var cX, eE, cY, cZ, eF, eG, eH, aT, aU, aV, aW, aX, aY, aZ, ad, ae int32
	var af, ag, ah, ai, c0, c1, aj, ak, al, am, an, L, N, O, P, Q int32
	var c2, c3, z, A, B, C, c4, c5, c6, c7, c8, c9, R, D, E, da int32
	var a0, S, T, U, db, dc, F, G, dd, de, q, av, df, dg, aw, dh int32
	var di, ao, ax, eI, eJ, eK, ay, dj, dk, az, dl, dm, dn, ap int32
	var eL int64
	_, _, _, _, _ = du, dL, dO, eH, eK
	do = m.G0
	b = do - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	a1 = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dp
	eL = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eL
	if l3 == 0 {
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto e
	}
	if aq == 0 {
		goto u
	}
	a2 = l1 + l2<<2
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto v
	case 2:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar + 86488
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar + 29034
	ds = m.G16
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, ar+105968, b+48)
	a = m.M
f:
	az = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if az == 0 {
		goto k
	}
	dl = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dl {
		goto k
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dm
	if dm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
k:
	dn = m.G1
	Fn11719(m, dn+86141, 1415, dn+1278)
	a = m.M
	ap = 0
g:
	m.G0 = b + 128
	return ap
e:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ay == 0 {
		goto f
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dj {
		goto f
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dk
	if dk != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto f
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax + 86488
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax + 29034
	eI = m.G16
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_Format(m, eJ, ax+105968, b+80)
	a = m.M
	goto e
ac:
	ao = H + 2
	goto a
ad:
	ao = H + 3
	goto a
h:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bc + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dC
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	f = m.Env.PyObject_VectorcallMethod(m, dE, b+112, int32(-2147483646), int32(0))
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		goto w
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = be
	if be != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if f != 0 {
		goto af
	}
	bf = m.G1
	Fn11719(m, bf+86141, 1416, bf+1278)
	a = m.M
	q = 0
i:
	av = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if av == 0 {
		goto l
	}
	df = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < df {
		goto l
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dg
	if dg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
l:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aw == 0 {
		ap = q
		goto g
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dh {
		ap = q
		goto g
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = di
	if di != 0 {
		ap = q
		goto g
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	ap = q
	goto g
x:
	a7 = (2 - l2) & 3
	if a7 == 0 {
		aG = l2
		goto ag
	}
	aE = l2
	aF = b + 104 + l2<<2
	a8 = a7
ah:
	dx = *(*int32)(unsafe.Add(a, uint32(aF)))
	if dx == 0 {
		ao = aE
		goto a
	}
	a9 = aE + 1
	ba = a8 + -1
	if ba != 0 {
		aE = a9
		aF = aF + 4
		a8 = ba
		goto ah
	}
	aG = a9
ag:
	if uint32(l2+1) < 3 {
		goto h
	}
	H = aG
	I = b + 104 + aG<<2
ai:
	dy = *(*int32)(unsafe.Add(a, uint32(I)))
	if dy == 0 {
		ao = H
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if dz != 0 {
		goto aj
	}
	ao = H + 1
	goto a
Z:
	dv = m.G1
	dw = Fn11904(m, l3, a2, b+112, b+104, l2, aq, dv+86488)
	a = m.M
	if dw < 0 {
		goto e
	}
	goto x
u:
	if l2 != 2 {
		goto ab
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a5 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a5 + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a6 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a6 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	goto h
v:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a4 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a4 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	dq = m.G1
	dr = Fn11904(m, l3, a2, b+112, b+104, l2, aq, dq+86488)
	a = m.M
	if dr < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto x
aa:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a3 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a3 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	goto v
aj:
	dA = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if dA == 0 {
		goto ac
	}
	dB = *(*int32)(unsafe.Add(a, uint32(I+12)))
	if dB == 0 {
		goto ad
	}
	bb = H + 4
	if bb != 2 {
		H = bb
		I = I + 16
		goto ai
	}
	goto h
af:
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dF = m.G13
	if bg == dF {
		goto ao
	}
	dG = m.G11
	if bg != dG {
		goto ap
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bh != 2 {
		V = bh
		goto y
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f)+12))
	as = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bj {
		bk = bi
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bj + 1
	dH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bk = dH
aq:
	aH = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bl <= 1073741823 {
		bs = bl
		bt = as
		aJ = aH
		goto z
	}
	W = as
	X = aH
A:
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		d = W
		e = X
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv == 0 {
		bC = f
		bD = W
		bE = X
		goto B
	}
	d = W
	e = X
j:
	bF = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[162])))
	aL = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[163])))
	dT = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, dS, aL, dT)
	a = m.M
	if Z == 0 {
		goto ar
	}
	bG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bG {
		i = Z
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bG + 1
	i = Z
C:
	dX = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[164])))
	dY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if bK == 0 {
		goto as
	}
	dZ = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, i, bJ)
	a = m.M
	j = dZ
at:
	if j != 0 {
		goto au
	}
	bL = 0
	ad = 1418
	ae = bL
	af = bL
	ag = i
	ah = e
	ai = d
D:
	c0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c0 {
		aj = ad
		ak = ae
		al = af
		am = ah
		an = ai
		goto m
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c1
	if c1 != 0 {
		aj = ad
		ak = ae
		al = af
		am = ah
		an = ai
		goto m
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	aj = ad
	ak = ae
	al = af
	am = ah
	an = ai
m:
	if ak == 0 {
		z = aj
		A = al
		B = am
		C = an
		goto n
	}
	L = aj
	N = ak
	O = al
	P = am
	Q = an
o:
	c2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c2 {
		z = L
		A = O
		B = P
		C = Q
		goto n
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c3
	if c3 != 0 {
		z = L
		A = O
		B = P
		C = Q
		goto n
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	z = L
	A = O
	B = P
	C = Q
n:
	if A != 0 {
		goto av
	}
	R = z
	D = C
	E = B
b:
	da = m.G1
	Fn11719(m, da+86141, R, da+1278)
	a = m.M
	a0 = 0
	if D == a0 {
		F = a0
		G = E
		goto p
	}
	S = a0
	T = D
	U = E
q:
	db = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < db {
		F = S
		G = U
		goto p
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dc
	if dc != 0 {
		F = S
		G = U
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	F = S
	G = U
p:
	if G == 0 {
		q = F
		goto i
	}
	dd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dd {
		q = F
		goto i
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = de
	if de != 0 {
		q = F
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	q = F
	goto i
E:
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
	R = c6
	D = c8
	E = c9
	goto b
F:
	if aX == 0 {
		aj = aU
		ak = aV
		al = aW
		am = aY
		an = aZ
		goto m
	}
	ad = aU
	ae = aV
	af = aW
	ag = aX
	ah = aY
	ai = aZ
	goto D
G:
	cW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cW {
		goto H
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cX
	if cX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	eE = Fn11979(m)
	a = m.M
	if eE != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cV
	cY = m.G1
	if r != 0 {
		goto ax
	}
	cZ = 29034
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cY + cZ
	eF = m.G34
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_Format(m, eG, cY+55203, b+32)
	a = m.M
aw:
	aT = 0
	aU = 1416
	aV = aT
	aW = aT
	aX = r
	aY = aT
	aZ = 0
	goto F
c:
	cU = m.G1
	Fn11719(m, cU+86141, ac, cU+1278)
	a = m.M
	S = 0
	T = d
	U = e
	goto q
r:
	ac = 1418
	goto c
d:
	cS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cS {
		R = v
		D = x
		E = y
		goto b
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cT
	if cT == 0 {
		c6 = v
		c7 = w
		c8 = x
		c9 = y
		goto E
	}
	R = v
	D = x
	E = y
	goto b
B:
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	d = bD
	e = bE
	goto j
az:
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		goto I
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	dP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(dP)+112))
	r = m.T0[aK].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if r != 0 {
		goto aA
	}
	cV = 0
	goto G
J:
	bw = 0
	v = 1416
	w = f
	x = bw
	y = bw
	goto d
ap:
	g = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if g != 0 {
		goto az
	}
	goto J
z:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bs + 1
	W = bt
	X = aJ
	goto A
aB:
	at = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bq {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bq + 1
aC:
	aI = *(*int32)(unsafe.Add(a, uint32(f)+20))
	br = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741824 <= br {
		W = at
		X = aI
		goto A
	}
	bs = br
	bt = at
	aJ = aI
	goto z
y:
	if V < 3 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	dI = m.G1
	dJ = m.G34
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_Format(m, dK, dI+106052, b)
	a = m.M
	goto J
ao:
	bm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bm == 2 {
		goto aB
	}
	V = bm
	goto y
aD:
	bn = 0
	if V < bn {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	bo = m.G1
	if V == 1 {
		goto aF
	}
	bp = 29034
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bo + bp
	dM = m.G34
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = m.Env.PyErr_Format(m, dN, bo+55203, b+16)
	a = m.M
aE:
	v = 1416
	w = f
	x = bn
	y = 0
	goto d
aF:
	bp = 106588
	goto aG
aA:
	Y = m.T0[aK].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if Y == 0 {
		cV = 1
		goto G
	}
	bz = 0
	dQ = m.T0[aK].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	dR = Fn11980(m, dQ, 2)
	a = m.M
	if !(bz <= dR) {
		ad = 1416
		ae = Y
		af = g
		ag = r
		ah = 0
		ai = bz
		goto D
	}
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bA {
		d = r
		e = Y
		goto j
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bB
	if bB != 0 {
		d = r
		e = Y
		goto j
	}
	bC = g
	bD = r
	bE = Y
	goto B
ar:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto aH
	}
	dU = m.G20
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_GivenExceptionMatches(m, bH, dV)
	a = m.M
	if dW == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	bI = Fn11726(m, aL)
	a = m.M
	if bI == 0 {
		goto r
	}
	i = bI
	goto C
as:
	d0 = m.Env.PyObject_GetAttr(m, i, bJ)
	a = m.M
	j = d0
	goto at
au:
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bM {
		goto K
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bN
	if bN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d2 = m.G32
	if d1 == d2 {
		goto aI
	}
	bS = b + 116
	aa = j
	J = 0
	bT = -2147483646
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
	au = Fn11712(m, aa, bS, bT)
	a = m.M
	if J == 0 {
		goto s
	}
	bU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bU {
		goto s
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bV
	if bV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
s:
	bW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bW {
		goto L
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bX
	if bX != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
L:
	if au == 0 {
		goto r
	}
	bY = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bY {
		goto M
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = bZ
	if bZ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
M:
	b0 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[162])))
	aO = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[165])))
	d4 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, d3, aO, d4)
	a = m.M
	if ab == 0 {
		goto aK
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b1 {
		h = ab
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = b1 + 1
	h = ab
N:
	n = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if n != 0 {
		goto aL
	}
	L = 1419
	N = h
	O = 0
	P = e
	Q = d
	goto o
aI:
	aM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bO {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bO + 1
aM:
	bP = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bP {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bP + 1
aN:
	bQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bQ {
		goto O
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bR
	if bR != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	bS = b + 112
	aa = aM
	J = aN
	bT = 3
	goto aJ
aK:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto P
	}
	d5 = m.G20
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_GivenExceptionMatches(m, b2, d6)
	a = m.M
	if d7 != 0 {
		goto aO
	}
	ac = 1419
	goto c
P:
	b3 = Fn11726(m, aO)
	a = m.M
	if b3 != 0 {
		h = b3
		goto N
	}
	ac = 1419
	goto c
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
aL:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b4 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = d
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b5 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b5 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = e
	d8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d9 = m.G32
	if d8 == d9 {
		goto aR
	}
	K = h
	ca = b + 116
	s = 0
	cb = -2147483647
aS:
	ea = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	eb = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[166])))
	if t != 0 {
		goto aT
	}
	cl = K
	cm = s
	cn = n
aU:
	aU = 1419
	aV = cl
	aW = cm
	aX = cn
	aY = e
	aZ = d
	goto F
aR:
	aP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < b6 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = b6 + 1
aV:
	b7 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < b7 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = b7 + 1
aW:
	b8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b8 {
		goto Q
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b9
	if b9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	K = aP
	ca = b + 112
	s = aQ
	cb = 2
	goto aS
aX:
	ec = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[167])))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(ed)+76))
	if cp == 0 {
		goto aY
	}
	ee = m.T0[cp].(func(*base.Module, int32, int32, int32) int32)(m, c, co, u)
	a = m.M
	cq = ee
aZ:
	if 0 <= cq {
		goto a0
	}
	v = 1419
	w = u
	x = d
	y = e
	goto d
aT:
	cc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cc {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cc + 1
a1:
	u = m.Env.PyObject_Vectorcall(m, K, ca, cb, t)
	a = m.M
	if s == 0 {
		goto t
	}
	cd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cd {
		goto t
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ce
	if ce != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	cf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cf {
		goto R
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cg
	if cg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	ch = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ch {
		goto S
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ci
	if ci != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
S:
	cj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cj {
		goto T
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ck
	if ck != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
T:
	if u != 0 {
		goto aX
	}
	aR = 0
	cl = aR
	cm = aR
	cn = aR
	goto aU
aY:
	ef = m.Env.PyObject_SetAttr(m, c, co, u)
	a = m.M
	cq = ef
	goto aZ
a0:
	cr = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cr {
		goto U
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cs
	if cs != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
U:
	eg = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[167])))
	eh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(eh)+72))
	if cu == 0 {
		goto a2
	}
	ei = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, c, ct)
	a = m.M
	k = ei
a3:
	if k != 0 {
		goto a4
	}
	ac = 1420
	goto c
a2:
	ej = m.Env.PyObject_GetAttr(m, c, ct)
	a = m.M
	k = ej
	goto a3
a4:
	ek = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[168])))
	el = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(el)+72))
	if cw == 0 {
		goto a5
	}
	em = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, k, cv)
	a = m.M
	o = em
a6:
	if o != 0 {
		goto a7
	}
	v = 1420
	w = k
	x = d
	y = e
	goto d
a5:
	en = m.Env.PyObject_GetAttr(m, k, cv)
	a = m.M
	o = en
	goto a6
a7:
	cx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cx {
		goto V
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cy
	if cy != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	eo = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[168])))
	ep = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(ep)+76))
	if cA == 0 {
		goto a8
	}
	eq = m.T0[cA].(func(*base.Module, int32, int32, int32) int32)(m, c, cz, o)
	a = m.M
	cB = eq
a9:
	aS = 0
	if aS <= cB {
		goto ba
	}
	L = 1420
	N = o
	O = aS
	P = e
	Q = d
	goto o
a8:
	er = m.Env.PyObject_SetAttr(m, c, cz, o)
	a = m.M
	cB = er
	goto a9
ba:
	cC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cC {
		goto W
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cD
	if cD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	es = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[167])))
	et = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(et)+72))
	if cF == 0 {
		goto bb
	}
	eu = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, c, cE)
	a = m.M
	l = eu
bc:
	if l != 0 {
		goto bd
	}
	ac = 1421
	goto c
bb:
	ev = m.Env.PyObject_GetAttr(m, c, cE)
	a = m.M
	l = ev
	goto bc
bd:
	ew = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[169])))
	ex = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(ex)+72))
	if cH == 0 {
		goto be
	}
	ey = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, l, cG)
	a = m.M
	p = ey
bf:
	if p != 0 {
		goto bg
	}
	L = 1421
	N = l
	O = aS
	P = e
	Q = d
	goto o
be:
	ez = m.Env.PyObject_GetAttr(m, l, cG)
	a = m.M
	p = ez
	goto bf
bg:
	cI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cI {
		goto X
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cJ
	if cJ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
X:
	eA = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[169])))
	eB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(eB)+76))
	if cL == 0 {
		goto bh
	}
	eC = m.T0[cL].(func(*base.Module, int32, int32, int32) int32)(m, c, cK, p)
	a = m.M
	cM = eC
bi:
	if 0 <= cM {
		goto bj
	}
	v = 1421
	w = p
	x = d
	y = e
	goto d
bh:
	eD = m.Env.PyObject_SetAttr(m, c, cK, p)
	a = m.M
	cM = eD
	goto bi
bj:
	cN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cN {
		goto Y
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cO
	if cO != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	cP = m.G5
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < cQ {
		S = cP
		T = d
		U = e
		goto q
	}
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(cR))) = cQ + 1
	S = cR
	T = d
	U = e
	goto q
ax:
	cZ = 106588
	goto ay
av:
	c4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if !(c4 <= 1073741823) {
		R = z
		D = C
		E = B
		goto b
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c5
	if c5 != 0 {
		R = z
		D = C
		E = B
		goto b
	}
	c6 = z
	c7 = A
	c8 = C
	c9 = B
	goto E
}
func Fn12129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cU, b, aB, cV, O, aC, ai, aD, aj, aE, cW, cX, ak, aF, al, aG int32
	var P, cY, cZ, c0, c1, c2, aH, am, an, aI, c3, aJ, aK, ao, B, C int32
	var c4, c5, c6, c7, aL, c, g, aM, aN, aO, c8, c9, Q, aP, aQ, aR int32
	var aS, da, aT, db, aU, dc, dd, aV, de, aW, df, aX, dg, dh, di, dj int32
	var aY, aZ, a0, a1, a2, a3, dk, dl, R, a4, a5, a6, a7, dm, a8, dn int32
	var a9, do, dp, ba, u, bb, dq, bc, dr, ds, bd, dt, be, du, dv, bf int32
	var bg, bh, bi, dw, bj, dx, bk, dy, dz, dA, dB, bl, bm, bn, bo, dC int32
	var bp, bq, d, br, dD, dE, bs, dF, dG, i, dH, ap, aq, S, dI, dJ int32
	var dK, bt, D, dL, dM, F, bu, bv, dN, dO, ar, as, bw, bx, by, bz int32
	var bA, at, bB, G, H, bC, bD, bE, bF, T, au, bG, bH, bI, dP, dQ int32
	var e, bJ, bK, bL, dR, dS, bM, bN, U, bO, dT, bP, av, bQ, bR, I int32
	var dU, dV, dW, dX, bS, bT, bU, dY, dZ, d0, V, bV, aw, bW, ax, bX int32
	var bY, J, K, bZ, b0, f, b1, b2, d1, ay, j, v, W, d2, d3, X int32
	var b3, b4, b5, b6, k, l, b7, b8, d4, b9, d5, ca, d6, d7, cb, cc int32
	var cd, ce, d8, d9, w, cf, cg, ea, ch, eb, ci, ec, ed, cj, ck, cl int32
	var cm, cn, co, az, cp, cq, cr, cs, ee, ct, cu, ef, eg, eh, aA, cv int32
	var n, r, s, o, cw, cx, cy, cz, Y, Z, aa, cA, cB, ab, ac, cC int32
	var t, x, E, cD, cE, cF, cG, p, q, cH, y, z, cI, cJ, A, cK int32
	var h, ad, cL, cM, ae, cN, cO, L, af, ei, ej, ek, ag, cP, cQ, ah int32
	var cR, cS, cT, N int32
	var el int64
	_, _, _, _, _ = c0, dX, d0, eh, ek
	cU = m.G0
	b = cU - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	aB = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cV
	el = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = el
	if l3 == 0 {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto h
	}
	if O == 0 {
		goto q
	}
	aC = l1 + l2<<2
	switch l2 {
	case 0:
		goto U
	case 1:
		goto r
	case 2:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P + 86488
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P + 29034
	cY = m.G16
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_Format(m, cZ, P+105968, b+48)
	a = m.M
i:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ah == 0 {
		goto n
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cR {
		goto n
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cS
	if cS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
n:
	cT = m.G1
	Fn11719(m, cT+83090, 1921, cT+1278)
	a = m.M
	N = 0
j:
	m.G0 = b + 128
	return N
h:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ag == 0 {
		goto i
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cP {
		goto i
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cQ
	if cQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto i
f:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af + 86488
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = af + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = af + 29034
	ei = m.G16
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, af+105968, b+80)
	a = m.M
	goto h
X:
	L = B + 2
	goto f
Y:
	L = B + 3
	goto f
k:
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	g = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+84))
	if aN&16777216 == 0 {
		goto Z
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aO + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, c9, b+112, int32(-2147483646), int32(0))
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto s
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if Q != 0 {
		goto ab
	}
	A = 1940
d:
	cK = m.G1
	Fn11719(m, cK+83090, A, cK+1278)
	a = m.M
	h = 0
b:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ad == 0 {
		goto o
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cL {
		goto o
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cM
	if cM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ae == 0 {
		N = h
		goto j
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cN {
		N = h
		goto j
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cO
	if cO != 0 {
		N = h
		goto j
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	N = h
	goto j
t:
	aH = (2 - l2) & 3
	if aH == 0 {
		ao = l2
		goto ac
	}
	am = l2
	an = b + 104 + l2<<2
	aI = aH
ad:
	c3 = *(*int32)(unsafe.Add(a, uint32(an)))
	if c3 == 0 {
		L = am
		goto f
	}
	aJ = am + 1
	aK = aI + -1
	if aK != 0 {
		am = aJ
		an = an + 4
		aI = aK
		goto ad
	}
	ao = aJ
ac:
	if uint32(l2+1) < 3 {
		goto k
	}
	B = ao
	C = b + 104 + ao<<2
ae:
	c4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if c4 == 0 {
		L = B
		goto f
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if c5 != 0 {
		goto af
	}
	L = B + 1
	goto f
U:
	c1 = m.G1
	c2 = Fn11904(m, l3, aC, b+112, b+104, l2, O, c1+86488)
	a = m.M
	if c2 < 0 {
		goto h
	}
	goto t
q:
	if l2 != 2 {
		goto W
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aF {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aF + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aG {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aG + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	goto k
r:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aE {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aE + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	cW = m.G1
	cX = Fn11904(m, l3, aC, b+112, b+104, l2, O, cW+86488)
	a = m.M
	if cX < 0 {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto t
V:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aD {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aD + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	goto r
af:
	c6 = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if c6 == 0 {
		goto X
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if c7 == 0 {
		goto Y
	}
	aL = B + 4
	if aL != 2 {
		B = aL
		C = C + 16
		goto ae
	}
	goto k
Z:
	if aN&134217728 == 0 {
		goto ak
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a2 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	a3 = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	R = m.Env.PyObject_VectorcallMethod(m, dl, b+112, int32(-2147483645), int32(0))
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto u
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if R != 0 {
		goto am
	}
	A = 1947
	goto d
ab:
	aR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aR {
		goto v
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aS
	if aS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
v:
	da = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[173])))
	db = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(db)+76))
	if aU == 0 {
		goto an
	}
	dc = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, c, aT, g)
	a = m.M
	aV = dc
ao:
	if 0 <= aV {
		goto ap
	}
	A = 1941
	goto d
an:
	dd = m.Env.PyObject_SetAttr(m, c, aT, g)
	a = m.M
	aV = dd
	goto ao
ap:
	de = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[174])))
	df = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(df)+76))
	if aX == 0 {
		goto aq
	}
	dg = m.G5
	dh = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, c, aW, dg)
	a = m.M
	aY = dh
ar:
	if 0 <= aY {
		goto as
	}
	A = 1942
	goto d
aq:
	di = m.G5
	dj = m.Env.PyObject_SetAttr(m, c, aW, di)
	a = m.M
	aY = dj
	goto ar
as:
	aZ = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < a0 {
		h = aZ
		goto b
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = a0 + 1
	h = a1
	goto b
g:
	cI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cI {
		h = z
		goto b
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cJ
	if cJ != 0 {
		h = z
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	h = z
	goto b
a:
	cH = m.G1
	Fn11719(m, cH+83090, q, cH+1278)
	a = m.M
	y = p
	z = br
	goto g
e:
	cD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cD {
		goto w
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cE
	if cE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	cF = m.G1
	Fn11719(m, cF+83090, E, cF+1278)
	a = m.M
	cG = 0
	if x != 0 {
		y = x
		z = cG
		goto g
	}
	h = cG
	goto b
ak:
	dC = m.G33
	if aM != dC {
		goto at
	}
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bp {
		d = g
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bp + 1
	d = g
x:
	br = 0
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[175])))
	bs = m.Env.PySequence_Contains(m, d, dE)
	a = m.M
	if br <= bs {
		goto au
	}
	p = d
	q = 1955
	goto a
am:
	a6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a6 {
		goto y
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = a7
	if a7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
y:
	dm = m.G27
	a8 = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < a8 {
		goto av
	}
	dn = m.G27
	*(*int32)(unsafe.Add(a, uint32(dn))) = a8 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	a9 = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[177])))
	ba = m.G27
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ba
	u = m.Env.PyObject_VectorcallMethod(m, dp, b+112, int32(-2147483645), int32(0))
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bb {
		goto z
	}
	dq = m.G27
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = bc
	if bc != 0 {
		goto z
	}
	dr = m.G27
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
z:
	if u == 0 {
		A = 1948
		goto d
	}
	ds = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[173])))
	dt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = *(*int32)(unsafe.Add(a, uint32(dt)+76))
	if be == 0 {
		goto aw
	}
	du = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, c, bd, u)
	a = m.M
	bf = du
ax:
	bg = 0
	if bg <= bf {
		goto ay
	}
	t = u
	x = bg
	E = 1948
	goto e
aw:
	dv = m.Env.PyObject_SetAttr(m, c, bd, u)
	a = m.M
	bf = dv
	goto ax
ay:
	bh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bh {
		goto A
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bi
	if bi != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	dw = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[174])))
	dx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dx)+76))
	if bk == 0 {
		goto az
	}
	dy = m.G5
	dz = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, c, bj, dy)
	a = m.M
	bl = dz
aA:
	if 0 <= bl {
		goto aB
	}
	A = 1949
	goto d
az:
	dA = m.G5
	dB = m.Env.PyObject_SetAttr(m, c, bj, dA)
	a = m.M
	bl = dB
	goto aA
aB:
	bm = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < bn {
		h = bm
		goto b
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = bn + 1
	h = bo
	goto b
at:
	bq = m.Env.PyObject_Str(m, g)
	a = m.M
	if bq != 0 {
		d = bq
		goto x
	}
	A = 1954
	goto d
au:
	if bs != 1 {
		goto aC
	}
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[178])))
	i = Fn11714(m, dG)
	a = m.M
	if i != 0 {
		goto aD
	}
	p = d
	q = 1956
	goto a
l:
	cC = m.G1
	Fn11719(m, cC+83090, ac, cC+1278)
	a = m.M
	y = ab
	z = 0
	goto g
B:
	cA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cA {
		ab = Y
		ac = Z
		goto l
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cB
	if cB != 0 {
		ab = Y
		ac = Z
		goto l
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	ab = Y
	ac = Z
	goto l
c:
	cw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cw {
		goto C
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cx
	if cx != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	if n == 0 {
		goto p
	}
	cy = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cy {
		goto p
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cz
	if cz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	if s == 0 {
		ab = d
		ac = r
		goto l
	}
	Y = d
	Z = r
	aa = s
	goto B
aC:
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bI {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bI + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	e = m.Env.PyObject_VectorcallMethod(m, dQ, b+112, int32(-2147483646), int32(0))
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bJ {
		goto D
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bK
	if bK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	if e != 0 {
		goto aF
	}
	p = d
	q = 1957
	goto a
aD:
	dH = m.G1
	ap = 0
	aq = 1956
	S = m.Env.PyObject_Repr(m, g)
	a = m.M
	if S == 0 {
		n = 0
		r = aq
		s = ap
		o = i
		goto c
	}
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[180])))
	dJ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dK = m.G33
	if dJ == dK {
		D = S
		goto E
	}
	bt = Fn11905(m, S, dI)
	a = m.M
	if bt != 0 {
		D = bt
		goto E
	}
	n = 0
	r = aq
	s = ap
	o = i
	goto c
E:
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[181])))
	F = m.Env.PyUnicode_Concat(m, dM, D)
	a = m.M
	if F == 0 {
		n = D
		r = aq
		s = ap
		o = i
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bu {
		goto F
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bv
	if bv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
F:
	dN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dO = m.G32
	if dN == dO {
		goto aG
	}
	bA = b + 116
	at = 0
	bB = -2147483647
	G = i
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	H = Fn11712(m, G, bA, bB)
	a = m.M
	Fn11678(m, at)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bC {
		goto G
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bD
	if bD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
G:
	bE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bE {
		goto H
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bF
	if bF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
H:
	T = 1956
	if H == 0 {
		p = d
		q = T
		goto a
	}
	au = 0
	Fn11753(m, H, au, au, au)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bG {
		p = d
		q = T
		goto a
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bH
	if bH != 0 {
		p = d
		q = T
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	p = d
	q = T
	goto a
aG:
	ar = *(*int32)(unsafe.Add(a, uint32(i)+8))
	as = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bw {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bw + 1
aI:
	bx = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bx {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bx + 1
aJ:
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < by {
		goto I
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	if bz != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	bA = b + 112
	at = as
	bB = 2
	G = ar
	goto aH
aF:
	bL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dR = m.G13
	if bL == dR {
		goto aK
	}
	dS = m.G11
	if bL != dS {
		goto aL
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bM != 2 {
		I = bM
		goto J
	}
	bN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	U = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bO {
		bP = bN
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bO + 1
	dT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bP = dT
aM:
	av = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(av)))
	if bQ <= 1073741823 {
		ax = av
		bX = U
		bY = bQ
		goto K
	}
	J = av
	K = U
L:
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bZ {
		k = J
		l = K
		goto m
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b0
	if b0 == 0 {
		b4 = e
		b5 = J
		b6 = K
		goto M
	}
	k = J
	l = K
m:
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b7 {
		goto N
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b8
	if b8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	d4 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[174])))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(d5)+76))
	if ca == 0 {
		goto aN
	}
	d6 = m.T0[ca].(func(*base.Module, int32, int32, int32) int32)(m, c, b9, k)
	a = m.M
	cb = d6
aO:
	if 0 <= cb {
		goto aP
	}
	Y = l
	Z = 1957
	aa = k
	goto B
O:
	cr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cr {
		goto P
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cs
	if cs != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	ee = Fn11979(m)
	a = m.M
	if ee != 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cq
	ct = m.G1
	if j != 0 {
		goto aR
	}
	cu = 29034
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ct + cu
	ef = m.G34
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_Format(m, eg, ct+55203, b+32)
	a = m.M
aQ:
	aA = 0
	cv = 1957
	if j == aA {
		p = d
		q = cv
		goto a
	}
	n = aA
	r = cv
	s = aA
	o = j
	goto c
aT:
	az = 1957
	if 1073741823 < X {
		n = W
		r = az
		s = v
		o = j
		goto c
	}
	cp = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cp
	if cp != 0 {
		n = W
		r = az
		s = v
		o = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = W
	r = az
	s = v
	o = j
	goto c
M:
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	k = b5
	l = b6
	goto m
aL:
	f = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if f != 0 {
		goto aU
	}
	t = e
	x = d
	E = 1957
	goto e
K:
	*(*int32)(unsafe.Add(a, uint32(ax))) = bY + 1
	J = ax
	K = bX
	goto L
aV:
	V = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bV {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bV + 1
aW:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741824 <= bW {
		J = aw
		K = V
		goto L
	}
	ax = aw
	bX = V
	bY = bW
	goto K
J:
	if I < 3 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	dU = m.G1
	dV = m.G34
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_Format(m, dW, dU+106052, b)
	a = m.M
	t = e
	x = d
	E = 1957
	goto e
aK:
	bR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bR == 2 {
		goto aV
	}
	I = bR
	goto J
aX:
	bS = 1957
	if I < 0 {
		t = e
		x = d
		E = bS
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	bT = m.G1
	if I == 1 {
		goto aY
	}
	bU = 29034
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bT + bU
	dY = m.G34
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, bT+55203, b+16)
	a = m.M
	t = e
	x = d
	E = bS
	goto e
aY:
	bU = 106588
	goto aZ
aU:
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b1 {
		goto Q
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b2
	if b2 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(d1)+112))
	j = m.T0[ay].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if j == 0 {
		cq = 0
		goto O
	}
	v = m.T0[ay].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if v == 0 {
		cq = 1
		goto O
	}
	W = 0
	d2 = m.T0[ay].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	d3 = Fn11980(m, d2, 2)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if d3 < W {
		goto aT
	}
	if 1073741823 < X {
		k = v
		l = j
		goto m
	}
	b3 = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b3
	if b3 != 0 {
		k = v
		l = j
		goto m
	}
	b4 = f
	b5 = v
	b6 = j
	goto M
aN:
	d7 = m.Env.PyObject_SetAttr(m, c, b9, k)
	a = m.M
	cb = d7
	goto aO
aP:
	cc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cc {
		goto R
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cd
	if cd != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ce {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ce + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	d8 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	w = m.Env.PyObject_VectorcallMethod(m, d9, b+112, int32(-2147483646), int32(0))
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cf {
		goto S
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	if cg != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	if w == 0 {
		p = l
		q = 1959
		goto a
	}
	ea = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[173])))
	eb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(eb)+76))
	if ci == 0 {
		goto a1
	}
	ec = m.T0[ci].(func(*base.Module, int32, int32, int32) int32)(m, c, ch, w)
	a = m.M
	cj = ec
a2:
	if 0 <= cj {
		goto a3
	}
	t = w
	x = l
	E = 1959
	goto e
a1:
	ed = m.Env.PyObject_SetAttr(m, c, ch, w)
	a = m.M
	cj = ed
	goto a2
a3:
	ck = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ck {
		goto T
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cl
	if cl != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
T:
	cm = m.G5
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	if !(cn <= 1073741823) {
		y = l
		z = cm
		goto g
	}
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(co))) = cn + 1
	y = l
	z = co
	goto g
aR:
	cu = 106588
	goto aS
}
func Fn12154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var do, b, a1, dp, aq, a2, aA, a3, aB, a4, dq, dr, aC, a5, aD, a6 int32
	var ar, ds, dt, du, dv, dw, a7, aE, aF, a8, dx, a9, ba, aG, H, I int32
	var dy, dz, dA, dB, bb, dC, c, bc, dD, dE, f, bd, be, bf, bg, dF int32
	var dG, bh, bi, as, bj, dH, bk, aH, bl, bm, V, dI, dJ, dK, dL, bn int32
	var bo, bp, dM, dN, dO, at, bq, aI, br, bs, bt, aJ, W, X, bu, bv int32
	var g, bw, bx, by, dP, aK, r, Y, bz, dQ, dR, bA, bB, bC, bD, bE int32
	var d, e, bF, dS, aL, dT, Z, bG, bH, dU, dV, dW, bI, i, dX, bJ int32
	var dY, bK, dZ, d0, j, bL, bM, bN, d1, d2, aM, aN, bO, bP, bQ, bR int32
	var bS, aa, J, bT, au, bU, bV, bW, bX, bY, bZ, b0, d3, aO, d4, ab int32
	var b1, b2, d5, d6, d7, b3, h, n, b4, b5, d8, d9, aP, aQ, b6, b7 int32
	var b8, b9, K, ca, s, cb, ea, eb, t, cc, u, cd, ce, cf, cg, ch int32
	var ci, cj, ck, aR, cl, cm, cn, ec, co, ed, cp, ee, ef, cq, cr, cs int32
	var eg, ct, eh, cu, ei, ej, k, ek, cv, el, cw, em, en, o, cx, cy int32
	var eo, cz, ep, cA, eq, er, cB, aS, cC, cD, es, cE, et, cF, eu, ev int32
	var l, ew, cG, ex, cH, ey, ez, p, cI, cJ, eA, cK, eB, cL, eC, eD int32
	var cM, cN, cO, cP, cQ, cR, v, w, x, y, cS, cT, ac, cU, cV, cW int32
	var cX, eE, cY, cZ, eF, eG, eH, aT, aU, aV, aW, aX, aY, aZ, ad, ae int32
	var af, ag, ah, ai, c0, c1, aj, ak, al, am, an, L, N, O, P, Q int32
	var c2, c3, z, A, B, C, c4, c5, c6, c7, c8, c9, R, D, E, da int32
	var a0, S, T, U, db, dc, F, G, dd, de, q, av, df, dg, aw, dh int32
	var di, ao, ax, eI, eJ, eK, ay, dj, dk, az, dl, dm, dn, ap int32
	var eL int64
	_, _, _, _, _ = du, dL, dO, eH, eK
	do = m.G0
	b = do - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	a1 = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dp
	eL = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eL
	if l3 == 0 {
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto e
	}
	if aq == 0 {
		goto u
	}
	a2 = l1 + l2<<2
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto v
	case 2:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar + 86488
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar + 29034
	ds = m.G16
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, ar+105968, b+48)
	a = m.M
f:
	az = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if az == 0 {
		goto k
	}
	dl = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dl {
		goto k
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dm
	if dm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
k:
	dn = m.G1
	Fn11719(m, dn+86108, 2209, dn+1278)
	a = m.M
	ap = 0
g:
	m.G0 = b + 128
	return ap
e:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ay == 0 {
		goto f
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dj {
		goto f
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dk
	if dk != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto f
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax + 86488
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax + 29034
	eI = m.G16
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_Format(m, eJ, ax+105968, b+80)
	a = m.M
	goto e
ac:
	ao = H + 2
	goto a
ad:
	ao = H + 3
	goto a
h:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bc + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dC
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	f = m.Env.PyObject_VectorcallMethod(m, dE, b+112, int32(-2147483646), int32(0))
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		goto w
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = be
	if be != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if f != 0 {
		goto af
	}
	bf = m.G1
	Fn11719(m, bf+86108, 2210, bf+1278)
	a = m.M
	q = 0
i:
	av = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if av == 0 {
		goto l
	}
	df = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < df {
		goto l
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dg
	if dg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
l:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aw == 0 {
		ap = q
		goto g
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dh {
		ap = q
		goto g
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = di
	if di != 0 {
		ap = q
		goto g
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	ap = q
	goto g
x:
	a7 = (2 - l2) & 3
	if a7 == 0 {
		aG = l2
		goto ag
	}
	aE = l2
	aF = b + 104 + l2<<2
	a8 = a7
ah:
	dx = *(*int32)(unsafe.Add(a, uint32(aF)))
	if dx == 0 {
		ao = aE
		goto a
	}
	a9 = aE + 1
	ba = a8 + -1
	if ba != 0 {
		aE = a9
		aF = aF + 4
		a8 = ba
		goto ah
	}
	aG = a9
ag:
	if uint32(l2+1) < 3 {
		goto h
	}
	H = aG
	I = b + 104 + aG<<2
ai:
	dy = *(*int32)(unsafe.Add(a, uint32(I)))
	if dy == 0 {
		ao = H
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if dz != 0 {
		goto aj
	}
	ao = H + 1
	goto a
Z:
	dv = m.G1
	dw = Fn11904(m, l3, a2, b+112, b+104, l2, aq, dv+86488)
	a = m.M
	if dw < 0 {
		goto e
	}
	goto x
u:
	if l2 != 2 {
		goto ab
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a5 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a5 + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a6 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a6 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	goto h
v:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a4 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a4 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	dq = m.G1
	dr = Fn11904(m, l3, a2, b+112, b+104, l2, aq, dq+86488)
	a = m.M
	if dr < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto x
aa:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a3 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a3 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	goto v
aj:
	dA = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if dA == 0 {
		goto ac
	}
	dB = *(*int32)(unsafe.Add(a, uint32(I+12)))
	if dB == 0 {
		goto ad
	}
	bb = H + 4
	if bb != 2 {
		H = bb
		I = I + 16
		goto ai
	}
	goto h
af:
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dF = m.G13
	if bg == dF {
		goto ao
	}
	dG = m.G11
	if bg != dG {
		goto ap
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bh != 2 {
		V = bh
		goto y
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f)+12))
	as = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bj {
		bk = bi
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bj + 1
	dH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bk = dH
aq:
	aH = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bl <= 1073741823 {
		bs = bl
		bt = as
		aJ = aH
		goto z
	}
	W = as
	X = aH
A:
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		d = W
		e = X
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv == 0 {
		bC = f
		bD = W
		bE = X
		goto B
	}
	d = W
	e = X
j:
	bF = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[162])))
	aL = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[183])))
	dT = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, dS, aL, dT)
	a = m.M
	if Z == 0 {
		goto ar
	}
	bG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bG {
		i = Z
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bG + 1
	i = Z
C:
	dX = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[164])))
	dY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if bK == 0 {
		goto as
	}
	dZ = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, i, bJ)
	a = m.M
	j = dZ
at:
	if j != 0 {
		goto au
	}
	bL = 0
	ad = 2212
	ae = bL
	af = bL
	ag = i
	ah = e
	ai = d
D:
	c0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c0 {
		aj = ad
		ak = ae
		al = af
		am = ah
		an = ai
		goto m
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c1
	if c1 != 0 {
		aj = ad
		ak = ae
		al = af
		am = ah
		an = ai
		goto m
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	aj = ad
	ak = ae
	al = af
	am = ah
	an = ai
m:
	if ak == 0 {
		z = aj
		A = al
		B = am
		C = an
		goto n
	}
	L = aj
	N = ak
	O = al
	P = am
	Q = an
o:
	c2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c2 {
		z = L
		A = O
		B = P
		C = Q
		goto n
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c3
	if c3 != 0 {
		z = L
		A = O
		B = P
		C = Q
		goto n
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	z = L
	A = O
	B = P
	C = Q
n:
	if A != 0 {
		goto av
	}
	R = z
	D = C
	E = B
b:
	da = m.G1
	Fn11719(m, da+86108, R, da+1278)
	a = m.M
	a0 = 0
	if D == a0 {
		F = a0
		G = E
		goto p
	}
	S = a0
	T = D
	U = E
q:
	db = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < db {
		F = S
		G = U
		goto p
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dc
	if dc != 0 {
		F = S
		G = U
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	F = S
	G = U
p:
	if G == 0 {
		q = F
		goto i
	}
	dd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dd {
		q = F
		goto i
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = de
	if de != 0 {
		q = F
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	q = F
	goto i
E:
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
	R = c6
	D = c8
	E = c9
	goto b
F:
	if aX == 0 {
		aj = aU
		ak = aV
		al = aW
		am = aY
		an = aZ
		goto m
	}
	ad = aU
	ae = aV
	af = aW
	ag = aX
	ah = aY
	ai = aZ
	goto D
G:
	cW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cW {
		goto H
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cX
	if cX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	eE = Fn11979(m)
	a = m.M
	if eE != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cV
	cY = m.G1
	if r != 0 {
		goto ax
	}
	cZ = 29034
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cY + cZ
	eF = m.G34
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_Format(m, eG, cY+55203, b+32)
	a = m.M
aw:
	aT = 0
	aU = 2210
	aV = aT
	aW = aT
	aX = r
	aY = aT
	aZ = 0
	goto F
c:
	cU = m.G1
	Fn11719(m, cU+86108, ac, cU+1278)
	a = m.M
	S = 0
	T = d
	U = e
	goto q
r:
	ac = 2212
	goto c
d:
	cS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cS {
		R = v
		D = x
		E = y
		goto b
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cT
	if cT == 0 {
		c6 = v
		c7 = w
		c8 = x
		c9 = y
		goto E
	}
	R = v
	D = x
	E = y
	goto b
B:
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	d = bD
	e = bE
	goto j
az:
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		goto I
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	dP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(dP)+112))
	r = m.T0[aK].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if r != 0 {
		goto aA
	}
	cV = 0
	goto G
J:
	bw = 0
	v = 2210
	w = f
	x = bw
	y = bw
	goto d
ap:
	g = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if g != 0 {
		goto az
	}
	goto J
z:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bs + 1
	W = bt
	X = aJ
	goto A
aB:
	at = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bq {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bq + 1
aC:
	aI = *(*int32)(unsafe.Add(a, uint32(f)+20))
	br = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741824 <= br {
		W = at
		X = aI
		goto A
	}
	bs = br
	bt = at
	aJ = aI
	goto z
y:
	if V < 3 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	dI = m.G1
	dJ = m.G34
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_Format(m, dK, dI+106052, b)
	a = m.M
	goto J
ao:
	bm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bm == 2 {
		goto aB
	}
	V = bm
	goto y
aD:
	bn = 0
	if V < bn {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	bo = m.G1
	if V == 1 {
		goto aF
	}
	bp = 29034
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bo + bp
	dM = m.G34
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = m.Env.PyErr_Format(m, dN, bo+55203, b+16)
	a = m.M
aE:
	v = 2210
	w = f
	x = bn
	y = 0
	goto d
aF:
	bp = 106588
	goto aG
aA:
	Y = m.T0[aK].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if Y == 0 {
		cV = 1
		goto G
	}
	bz = 0
	dQ = m.T0[aK].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	dR = Fn11980(m, dQ, 2)
	a = m.M
	if !(bz <= dR) {
		ad = 2210
		ae = Y
		af = g
		ag = r
		ah = 0
		ai = bz
		goto D
	}
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bA {
		d = r
		e = Y
		goto j
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bB
	if bB != 0 {
		d = r
		e = Y
		goto j
	}
	bC = g
	bD = r
	bE = Y
	goto B
ar:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto aH
	}
	dU = m.G20
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_GivenExceptionMatches(m, bH, dV)
	a = m.M
	if dW == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	bI = Fn11726(m, aL)
	a = m.M
	if bI == 0 {
		goto r
	}
	i = bI
	goto C
as:
	d0 = m.Env.PyObject_GetAttr(m, i, bJ)
	a = m.M
	j = d0
	goto at
au:
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bM {
		goto K
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bN
	if bN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d2 = m.G32
	if d1 == d2 {
		goto aI
	}
	bS = b + 116
	aa = j
	J = 0
	bT = -2147483646
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
	au = Fn11712(m, aa, bS, bT)
	a = m.M
	if J == 0 {
		goto s
	}
	bU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bU {
		goto s
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bV
	if bV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
s:
	bW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bW {
		goto L
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bX
	if bX != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
L:
	if au == 0 {
		goto r
	}
	bY = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bY {
		goto M
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = bZ
	if bZ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
M:
	b0 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[162])))
	aO = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[184])))
	d4 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, d3, aO, d4)
	a = m.M
	if ab == 0 {
		goto aK
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b1 {
		h = ab
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = b1 + 1
	h = ab
N:
	n = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if n != 0 {
		goto aL
	}
	L = 2213
	N = h
	O = 0
	P = e
	Q = d
	goto o
aI:
	aM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bO {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bO + 1
aM:
	bP = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bP {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bP + 1
aN:
	bQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bQ {
		goto O
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bR
	if bR != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	bS = b + 112
	aa = aM
	J = aN
	bT = 3
	goto aJ
aK:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto P
	}
	d5 = m.G20
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_GivenExceptionMatches(m, b2, d6)
	a = m.M
	if d7 != 0 {
		goto aO
	}
	ac = 2213
	goto c
P:
	b3 = Fn11726(m, aO)
	a = m.M
	if b3 != 0 {
		h = b3
		goto N
	}
	ac = 2213
	goto c
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
aL:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b4 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = d
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b5 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b5 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = e
	d8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d9 = m.G32
	if d8 == d9 {
		goto aR
	}
	K = h
	ca = b + 116
	s = 0
	cb = -2147483647
aS:
	ea = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	eb = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[166])))
	if t != 0 {
		goto aT
	}
	cl = K
	cm = s
	cn = n
aU:
	aU = 2213
	aV = cl
	aW = cm
	aX = cn
	aY = e
	aZ = d
	goto F
aR:
	aP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < b6 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = b6 + 1
aV:
	b7 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < b7 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = b7 + 1
aW:
	b8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b8 {
		goto Q
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b9
	if b9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	K = aP
	ca = b + 112
	s = aQ
	cb = 2
	goto aS
aX:
	ec = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[167])))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(ed)+76))
	if cp == 0 {
		goto aY
	}
	ee = m.T0[cp].(func(*base.Module, int32, int32, int32) int32)(m, c, co, u)
	a = m.M
	cq = ee
aZ:
	if 0 <= cq {
		goto a0
	}
	v = 2213
	w = u
	x = d
	y = e
	goto d
aT:
	cc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cc {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cc + 1
a1:
	u = m.Env.PyObject_Vectorcall(m, K, ca, cb, t)
	a = m.M
	if s == 0 {
		goto t
	}
	cd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cd {
		goto t
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ce
	if ce != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	cf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cf {
		goto R
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cg
	if cg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	ch = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ch {
		goto S
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ci
	if ci != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
S:
	cj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cj {
		goto T
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ck
	if ck != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
T:
	if u != 0 {
		goto aX
	}
	aR = 0
	cl = aR
	cm = aR
	cn = aR
	goto aU
aY:
	ef = m.Env.PyObject_SetAttr(m, c, co, u)
	a = m.M
	cq = ef
	goto aZ
a0:
	cr = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cr {
		goto U
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cs
	if cs != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
U:
	eg = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[167])))
	eh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(eh)+72))
	if cu == 0 {
		goto a2
	}
	ei = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, c, ct)
	a = m.M
	k = ei
a3:
	if k != 0 {
		goto a4
	}
	ac = 2214
	goto c
a2:
	ej = m.Env.PyObject_GetAttr(m, c, ct)
	a = m.M
	k = ej
	goto a3
a4:
	ek = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[168])))
	el = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(el)+72))
	if cw == 0 {
		goto a5
	}
	em = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, k, cv)
	a = m.M
	o = em
a6:
	if o != 0 {
		goto a7
	}
	v = 2214
	w = k
	x = d
	y = e
	goto d
a5:
	en = m.Env.PyObject_GetAttr(m, k, cv)
	a = m.M
	o = en
	goto a6
a7:
	cx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cx {
		goto V
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cy
	if cy != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	eo = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[168])))
	ep = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(ep)+76))
	if cA == 0 {
		goto a8
	}
	eq = m.T0[cA].(func(*base.Module, int32, int32, int32) int32)(m, c, cz, o)
	a = m.M
	cB = eq
a9:
	aS = 0
	if aS <= cB {
		goto ba
	}
	L = 2214
	N = o
	O = aS
	P = e
	Q = d
	goto o
a8:
	er = m.Env.PyObject_SetAttr(m, c, cz, o)
	a = m.M
	cB = er
	goto a9
ba:
	cC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cC {
		goto W
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cD
	if cD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	es = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[167])))
	et = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(et)+72))
	if cF == 0 {
		goto bb
	}
	eu = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, c, cE)
	a = m.M
	l = eu
bc:
	if l != 0 {
		goto bd
	}
	ac = 2215
	goto c
bb:
	ev = m.Env.PyObject_GetAttr(m, c, cE)
	a = m.M
	l = ev
	goto bc
bd:
	ew = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[169])))
	ex = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(ex)+72))
	if cH == 0 {
		goto be
	}
	ey = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, l, cG)
	a = m.M
	p = ey
bf:
	if p != 0 {
		goto bg
	}
	L = 2215
	N = l
	O = aS
	P = e
	Q = d
	goto o
be:
	ez = m.Env.PyObject_GetAttr(m, l, cG)
	a = m.M
	p = ez
	goto bf
bg:
	cI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cI {
		goto X
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cJ
	if cJ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
X:
	eA = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[169])))
	eB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(eB)+76))
	if cL == 0 {
		goto bh
	}
	eC = m.T0[cL].(func(*base.Module, int32, int32, int32) int32)(m, c, cK, p)
	a = m.M
	cM = eC
bi:
	if 0 <= cM {
		goto bj
	}
	v = 2215
	w = p
	x = d
	y = e
	goto d
bh:
	eD = m.Env.PyObject_SetAttr(m, c, cK, p)
	a = m.M
	cM = eD
	goto bi
bj:
	cN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cN {
		goto Y
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cO
	if cO != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	cP = m.G5
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < cQ {
		S = cP
		T = d
		U = e
		goto q
	}
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(cR))) = cQ + 1
	S = cR
	T = d
	U = e
	goto q
ax:
	cZ = 106588
	goto ay
av:
	c4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if !(c4 <= 1073741823) {
		R = z
		D = C
		E = B
		goto b
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c5
	if c5 != 0 {
		R = z
		D = C
		E = B
		goto b
	}
	c6 = z
	c7 = A
	c8 = C
	c9 = B
	goto E
}
