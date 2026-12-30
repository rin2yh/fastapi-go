//go:build !arm64 && !amd64

package p26

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p25"
	"unsafe"
)

func Fn2156(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aL, aM, i, dA, aN, aO, dB, j, dC, aP, aQ, aR, U, aS, aT, k int32
	var dD, dE, l, dF, aU, aV, aW, V, n, o, dG, aX, aY, dH, b, dI int32
	var aZ, a0, W, dJ, a1, dK, X, dL, a2, a3, dM, Y, a4, dN, a5, Z int32
	var dO, a6, dP, a7, dQ, a8, dR, aa, a9, dS, ba, dT, dU, ab, bb, c int32
	var h, bc, bd, dV, dW, be, bf, bg, bh, bi, dX, bj, dY, bk, dZ, d0 int32
	var bl, bm, ac, bn, bo, p, d1, d2, q, d3, bp, bq, br, ad, bs, bt int32
	var r, d4, d5, s, d6, bu, bv, bw, ae, bx, by, t, d7, d8, u, d9 int32
	var bz, bA, bB, af, bC, bD, v, ea, eb, w, ec, bE, bF, bG, ag, bH int32
	var bI, ah, ed, ee, bJ, ai, bK, bL, x, ef, eg, y, eh, bM, bN, bO int32
	var aj, bP, bQ, z, ei, ej, A, ek, bR, bS, bT, ak, bU, bV, B, el int32
	var em, C, en, bW, bX, bY, al, bZ, b0, D, eo, ep, E, eq, b1, b2 int32
	var b3, am, b4, b5, F, er, es, G, et, b6, b7, b8, an, b9, ca, H int32
	var eu, ev, I, ew, cb, cc, cd, ao, ce, cf, J, ex, ey, K, ez, cg int32
	var ch, ci, ap, cj, ck, aq, eA, eB, cl, ar, cm, cn, as, eC, eD, co int32
	var at, cp, cq, L, eE, eF, N, eG, cr, cs, ct, au, cu, cv, d, eH int32
	var eI, eJ, cw, cx, av, cy, eK, cz, eL, cA, eM, eN, cB, eO, eP, cC int32
	var cD, cE, aw, cF, cG, e, eQ, eR, eS, cH, cI, ax, cJ, eT, cK, eU int32
	var cL, eV, eW, cM, eX, eY, cN, cO, cP, ay, cQ, cR, O, eZ, e0, P int32
	var e1, cS, cT, cU, az, cV, cW, aA, e2, e3, cX, aB, cY, cZ, aC, e4 int32
	var e5, c0, aD, c1, c2, aE, e6, e7, c3, aF, c4, c5, Q, e8, e9, R int32
	var fa, c6, c7, c8, aG, c9, da, f, fb, fc, fd, db, dc, aH, dd, fe int32
	var de, ff, df, fg, fh, dg, fi, fj, dh, di, dj, aI, dk, dl, g, fk int32
	var fl, fm, dm, dn, aJ, do, fn, dp, fo, dq, fp, fq, dr, fr, fs, ds int32
	var dt, du, aK, dv, dw, S, ft, fu, T, fv, dx, dy, dz int32
	_, _ = dU, d0
	aL = m.G0
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aM == 0 {
		goto w
	}
	i = aM
x:
	dA = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = dA
	aN = 4
	aO = l0 + aN
	dB = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = dB + -1
	j = *(*int32)(unsafe.Add(a, uint32(i+aN)))
	dC = *(*int32)(unsafe.Add(a, uint32(j+160)))
	m.T0[dC].(func(*base.Module, int32))(m, i)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		goto b
	}
	Fn2144(m, j)
	a = m.M
b:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aR != 0 {
		i = aR
		goto x
	}
w:
	if l1 == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = -1
y:
	U = l0 + 8
	aS = *(*int32)(unsafe.Add(a, uint32(U)))
	if aS == 0 {
		goto z
	}
	aT = l0 + 12
	k = aS
A:
	dD = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(U))) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = dE + -1
	l = *(*int32)(unsafe.Add(a, uint32(k+4)))
	dF = *(*int32)(unsafe.Add(a, uint32(l+160)))
	m.T0[dF].(func(*base.Module, int32))(m, k)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aU {
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aV
	if aV != 0 {
		goto c
	}
	Fn2144(m, l)
	a = m.M
c:
	aW = *(*int32)(unsafe.Add(a, uint32(U)))
	if aW != 0 {
		k = aW
		goto A
	}
z:
	if l1 == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = -1
B:
	V = 0
C:
	n = l0 + 24 + V<<3
a:
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == 0 {
		goto D
	}
	dG = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n))) = dG
	aX = 4
	aY = n + aX
	dH = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = dH + -1
	b = *(*int32)(unsafe.Add(a, uint32(o+aX)))
	dI = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[dI].(func(*base.Module, int32))(m, o)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aZ {
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	if a0 != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b+4)))
	dJ = *(*int32)(unsafe.Add(a, uint32(W+84)))
	a1 = dJ & 16384
	dK = *(*int32)(unsafe.Add(a, uint32(W+24)))
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	dL = *(*int32)(unsafe.Add(a, uint32(X+788)))
	a2 = (aL - dL) >> 13
	if 1 < a2 {
		goto d
	}
	if a1 == 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(W+164)))
	if a3 == 0 {
		goto e
	}
	dM = m.T0[a3].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if dM != 0 {
		goto e
	}
	aa = 0
f:
	a9 = X + 116
	dS = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = b
	*(*int32)(unsafe.Add(a, uint32(b+-8))) = aa | dS
	goto a
E:
	ac = l0 + 184
	bn = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bn == 0 {
		goto F
	}
	bo = l0 + 188
	p = bn
G:
	d1 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = d2 + -1
	q = *(*int32)(unsafe.Add(a, uint32(p+4)))
	d3 = *(*int32)(unsafe.Add(a, uint32(q+160)))
	m.T0[d3].(func(*base.Module, int32))(m, p)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bp {
		goto g
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bq
	if bq != 0 {
		goto g
	}
	Fn2144(m, q)
	a = m.M
g:
	br = *(*int32)(unsafe.Add(a, uint32(ac)))
	if br != 0 {
		p = br
		goto G
	}
F:
	if l1 == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0+188))) = -1
H:
	ad = l0 + 192
	bs = *(*int32)(unsafe.Add(a, uint32(ad)))
	if bs == 0 {
		goto I
	}
	bt = l0 + 196
	r = bs
J:
	d4 = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = d5 + -1
	s = *(*int32)(unsafe.Add(a, uint32(r+4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(s+160)))
	m.T0[d6].(func(*base.Module, int32))(m, r)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bu {
		goto h
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bv
	if bv != 0 {
		goto h
	}
	Fn2144(m, s)
	a = m.M
h:
	bw = *(*int32)(unsafe.Add(a, uint32(ad)))
	if bw != 0 {
		r = bw
		goto J
	}
I:
	if l1 == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0+196))) = -1
K:
	ae = l0 + 200
	bx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if bx == 0 {
		goto L
	}
	by = l0 + 204
	t = bx
M:
	d7 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = d8 + -1
	u = *(*int32)(unsafe.Add(a, uint32(t+4)))
	d9 = *(*int32)(unsafe.Add(a, uint32(u+160)))
	m.T0[d9].(func(*base.Module, int32))(m, t)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bz {
		goto i
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bA
	if bA != 0 {
		goto i
	}
	Fn2144(m, u)
	a = m.M
i:
	bB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if bB != 0 {
		t = bB
		goto M
	}
L:
	if l1 == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0+204))) = -1
N:
	af = l0 + 208
	bC = *(*int32)(unsafe.Add(a, uint32(af)))
	if bC == 0 {
		goto O
	}
	bD = l0 + 212
	v = bC
P:
	ea = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = eb + -1
	w = *(*int32)(unsafe.Add(a, uint32(v+4)))
	ec = *(*int32)(unsafe.Add(a, uint32(w+160)))
	m.T0[ec].(func(*base.Module, int32))(m, v)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bE {
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bF
	if bF != 0 {
		goto j
	}
	Fn2144(m, w)
	a = m.M
j:
	bG = *(*int32)(unsafe.Add(a, uint32(af)))
	if bG != 0 {
		v = bG
		goto P
	}
O:
	if l1 == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+212))) = -1
Q:
	ag = l0 + 216
	bH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bH == 0 {
		goto R
	}
	bI = l0 + 220
	ah = bH
S:
	ed = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = ee + -1
	Fn2365(m, ah)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bJ != 0 {
		ah = bJ
		goto S
	}
R:
	if l1 == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0+220))) = -1
T:
	ai = l0 + 224
	bK = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bK == 0 {
		goto U
	}
	bL = l0 + 228
	x = bK
V:
	ef = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = eg + -1
	y = *(*int32)(unsafe.Add(a, uint32(x+4)))
	eh = *(*int32)(unsafe.Add(a, uint32(y+160)))
	m.T0[eh].(func(*base.Module, int32))(m, x)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bM {
		goto k
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bN
	if bN != 0 {
		goto k
	}
	Fn2144(m, y)
	a = m.M
k:
	bO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bO != 0 {
		x = bO
		goto V
	}
U:
	if l1 == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0+228))) = -1
W:
	aj = l0 + 232
	bP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bP == 0 {
		goto X
	}
	bQ = l0 + 236
	z = bP
Y:
	ei = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ej + -1
	A = *(*int32)(unsafe.Add(a, uint32(z+4)))
	ek = *(*int32)(unsafe.Add(a, uint32(A+160)))
	m.T0[ek].(func(*base.Module, int32))(m, z)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bR {
		goto l
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bS
	if bS != 0 {
		goto l
	}
	Fn2144(m, A)
	a = m.M
l:
	bT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bT != 0 {
		z = bT
		goto Y
	}
X:
	if l1 == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0+236))) = -1
Z:
	ak = l0 + 240
	bU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bU == 0 {
		goto aa
	}
	bV = l0 + 244
	B = bU
ab:
	el = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = el
	em = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = em + -1
	C = *(*int32)(unsafe.Add(a, uint32(B+4)))
	en = *(*int32)(unsafe.Add(a, uint32(C+160)))
	m.T0[en].(func(*base.Module, int32))(m, B)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bW {
		goto m
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bX
	if bX != 0 {
		goto m
	}
	Fn2144(m, C)
	a = m.M
m:
	bY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bY != 0 {
		B = bY
		goto ab
	}
aa:
	if l1 == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l0+244))) = -1
ac:
	al = l0 + 248
	bZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if bZ == 0 {
		goto ad
	}
	b0 = l0 + 252
	D = bZ
ae:
	eo = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(al))) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = ep + -1
	E = *(*int32)(unsafe.Add(a, uint32(D+4)))
	eq = *(*int32)(unsafe.Add(a, uint32(E+160)))
	m.T0[eq].(func(*base.Module, int32))(m, D)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b1 {
		goto n
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b2
	if b2 != 0 {
		goto n
	}
	Fn2144(m, E)
	a = m.M
n:
	b3 = *(*int32)(unsafe.Add(a, uint32(al)))
	if b3 != 0 {
		D = b3
		goto ae
	}
ad:
	if l1 == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l0+252))) = -1
af:
	am = l0 + 256
	b4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if b4 == 0 {
		goto ag
	}
	b5 = l0 + 260
	F = b4
ah:
	er = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(am))) = er
	es = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = es + -1
	G = *(*int32)(unsafe.Add(a, uint32(F+4)))
	et = *(*int32)(unsafe.Add(a, uint32(G+160)))
	m.T0[et].(func(*base.Module, int32))(m, F)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b6 {
		goto o
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b7
	if b7 != 0 {
		goto o
	}
	Fn2144(m, G)
	a = m.M
o:
	b8 = *(*int32)(unsafe.Add(a, uint32(am)))
	if b8 != 0 {
		F = b8
		goto ah
	}
ag:
	if l1 == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l0+260))) = -1
ai:
	an = l0 + 264
	b9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if b9 == 0 {
		goto aj
	}
	ca = l0 + 268
	H = b9
ak:
	eu = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(an))) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = ev + -1
	I = *(*int32)(unsafe.Add(a, uint32(H+4)))
	ew = *(*int32)(unsafe.Add(a, uint32(I+160)))
	m.T0[ew].(func(*base.Module, int32))(m, H)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cb {
		goto p
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cc
	if cc != 0 {
		goto p
	}
	Fn2144(m, I)
	a = m.M
p:
	cd = *(*int32)(unsafe.Add(a, uint32(an)))
	if cd != 0 {
		H = cd
		goto ak
	}
aj:
	if l1 == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l0+268))) = -1
al:
	ao = l0 + 272
	ce = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ce == 0 {
		goto am
	}
	cf = l0 + 276
	J = ce
an:
	ex = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ey + -1
	K = *(*int32)(unsafe.Add(a, uint32(J+4)))
	ez = *(*int32)(unsafe.Add(a, uint32(K+160)))
	m.T0[ez].(func(*base.Module, int32))(m, J)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cg {
		goto q
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ch
	if ch != 0 {
		goto q
	}
	Fn2144(m, K)
	a = m.M
q:
	ci = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ci != 0 {
		J = ci
		goto an
	}
am:
	if l1 != 0 {
		goto ao
	}
	ap = l0 + 288
	cj = *(*int32)(unsafe.Add(a, uint32(ap)))
	if cj == 0 {
		goto ap
	}
	ck = l0 + 292
	aq = cj
aq:
	eA = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = eB + -1
	Fn2365(m, aq)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(ap)))
	if cl != 0 {
		aq = cl
		goto aq
	}
ap:
	ar = l0 + 296
	cm = *(*int32)(unsafe.Add(a, uint32(ar)))
	if cm == 0 {
		goto ar
	}
	cn = l0 + 300
	as = cm
as:
	eC = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = eD + -1
	Fn2365(m, as)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(ar)))
	if co != 0 {
		as = co
		goto as
	}
ar:
	at = l0 + 16
	cp = *(*int32)(unsafe.Add(a, uint32(at)))
	if cp == 0 {
		goto at
	}
	cq = l0 + 20
	L = cp
au:
	eE = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(at))) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = eF + -1
	N = *(*int32)(unsafe.Add(a, uint32(L+4)))
	eG = *(*int32)(unsafe.Add(a, uint32(N+160)))
	m.T0[eG].(func(*base.Module, int32))(m, L)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cr {
		goto r
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cs
	if cs != 0 {
		goto r
	}
	Fn2144(m, N)
	a = m.M
r:
	ct = *(*int32)(unsafe.Add(a, uint32(at)))
	if ct != 0 {
		L = ct
		goto au
	}
at:
	au = l0 + 304
	cu = *(*int32)(unsafe.Add(a, uint32(au)))
	if cu == 0 {
		goto av
	}
	cv = l0 + 308
	d = cu
aw:
	eH = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(au))) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = eI + -1
	eJ = *(*int32)(unsafe.Add(a, uint32(d+4)))
	cw = *(*int32)(unsafe.Add(a, uint32(eJ+84)))
	cx = d + -8
	av = *(*int32)(unsafe.Add(a, uint32(cx)))
	if av == 0 {
		goto ax
	}
	cy = -4
	eK = *(*int32)(unsafe.Add(a, uint32(d+cy)))
	cz = eK & cy
	*(*int32)(unsafe.Add(a, uint32(cz))) = av
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(cx))) = eL
	cA = av + 4
	eM = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = eM&3 | cz
	eN = *(*int32)(unsafe.Add(a, _consts[3]))
	cB = eN + 3824
	eO = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = eO + -1
ax:
	eP = *(*int32)(unsafe.Add(a, _consts[3]))
	cC = eP + 3752
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	if cD < 1 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = cD + -1
ay:
	Fn2375(m, d+(cw<<17>>31-base.B2i32(cw&24 != 0))<<3)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(au)))
	if cE != 0 {
		d = cE
		goto aw
	}
av:
	aw = l0 + 312
	cF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if cF == 0 {
		goto az
	}
	cG = l0 + 316
	e = cF
aA:
	eQ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = eR + -1
	eS = *(*int32)(unsafe.Add(a, uint32(e+4)))
	cH = *(*int32)(unsafe.Add(a, uint32(eS+84)))
	cI = e + -8
	ax = *(*int32)(unsafe.Add(a, uint32(cI)))
	if ax == 0 {
		goto aB
	}
	cJ = -4
	eT = *(*int32)(unsafe.Add(a, uint32(e+cJ)))
	cK = eT & cJ
	*(*int32)(unsafe.Add(a, uint32(cK))) = ax
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(cI))) = eU
	cL = ax + 4
	eV = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = eV&3 | cK
	eW = *(*int32)(unsafe.Add(a, _consts[3]))
	cM = eW + 3824
	eX = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = eX + -1
aB:
	eY = *(*int32)(unsafe.Add(a, _consts[3]))
	cN = eY + 3752
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	if cO < 1 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = cO + -1
aC:
	Fn2375(m, e+(cH<<17>>31-base.B2i32(cH&24 != 0))<<3)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(aw)))
	if cP != 0 {
		e = cP
		goto aA
	}
az:
	ay = l0 + 320
	cQ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if cQ == 0 {
		goto s
	}
	cR = l0 + 324
	O = cQ
aD:
	eZ = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = e0 + -1
	P = *(*int32)(unsafe.Add(a, uint32(O+4)))
	e1 = *(*int32)(unsafe.Add(a, uint32(P+160)))
	m.T0[e1].(func(*base.Module, int32))(m, O)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cS {
		goto t
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cT
	if cT != 0 {
		goto t
	}
	Fn2144(m, P)
	a = m.M
t:
	cU = *(*int32)(unsafe.Add(a, uint32(ay)))
	if cU != 0 {
		O = cU
		goto aD
	}
s:
	m.G0 = aL
	return
D:
	if l1 == 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(n+4))) = -1
aE:
	bm = V + 1
	if bm != 20 {
		V = bm
		goto C
	}
	goto E
d:
	ba = *(*int32)(unsafe.Add(a, _consts[1]))
	if ba == 0 {
		goto aF
	}
	dT = *(*int32)(unsafe.Add(a, _consts[2]))
	dU = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, dT)
	a = m.M
aF:
	m.T0[dK].(func(*base.Module, int32))(m, b)
	a = m.M
	if a2 < 4 {
		goto a
	}
	ab = X + 116
	bb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bb == 0 {
		goto a
	}
	if a1 == 0 {
		goto a
	}
	c = bb
aG:
	h = c + -8
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = bd
	*(*int32)(unsafe.Add(a, uint32(ab))) = bc & -2
	dV = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV+24)))
	if bc&1 == bd {
		goto aH
	}
	be = *(*int32)(unsafe.Add(a, _consts[3]))
	bf = *(*int32)(unsafe.Add(a, uint32(be+3836)))
	bg = bf + 4
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = h
	bi = c + -4
	dX = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bh | dX&3
	bj = be + 3824
	dY = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = dY + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	*(*int32)(unsafe.Add(a, uint32(bg))) = h
aH:
	bk = *(*int32)(unsafe.Add(a, _consts[1]))
	if bk == 0 {
		goto aI
	}
	dZ = *(*int32)(unsafe.Add(a, _consts[2]))
	d0 = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, c, 1, dZ)
	a = m.M
aI:
	m.T0[dW].(func(*base.Module, int32))(m, c)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bl == 0 {
		goto a
	}
	c = bl
	goto aG
e:
	Y = *(*int32)(unsafe.Add(a, uint32(b+-8)))
	if Y == 0 {
		aa = 0
		goto f
	}
	a4 = Y + 4
	dN = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = -4
	Z = b + a5
	dO = *(*int32)(unsafe.Add(a, uint32(Z)))
	a6 = dO & a5
	*(*int32)(unsafe.Add(a, uint32(a4))) = dN&3 | a6
	*(*int32)(unsafe.Add(a, uint32(a6))) = Y
	dP = *(*int32)(unsafe.Add(a, _consts[3]))
	a7 = dP + 3824
	dQ = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = dQ + -1
	a8 = 1
	dR = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = dR & a8
	aa = a8
	goto f
ao:
	*(*int32)(unsafe.Add(a, uint32(l0+276))) = -1
	az = l0 + 280
	cV = *(*int32)(unsafe.Add(a, uint32(az)))
	if cV == 0 {
		goto aJ
	}
	cW = l0 + 284
	aA = cV
aK:
	e2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = e3 + -1
	Fn2361(m, aA)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(az)))
	if cX != 0 {
		aA = cX
		goto aK
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(l0+284))) = -1
	aB = l0 + 288
	cY = *(*int32)(unsafe.Add(a, uint32(aB)))
	if cY == 0 {
		goto aL
	}
	cZ = l0 + 292
	aC = cY
aM:
	e4 = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = e5 + -1
	Fn2365(m, aC)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if c0 != 0 {
		aC = c0
		goto aM
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(l0+292))) = -1
	aD = l0 + 296
	c1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if c1 == 0 {
		goto aN
	}
	c2 = l0 + 300
	aE = c1
aO:
	e6 = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = e7 + -1
	Fn2365(m, aE)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if c3 != 0 {
		aE = c3
		goto aO
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(l0+300))) = -1
	aF = l0 + 16
	c4 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if c4 == 0 {
		goto aP
	}
	c5 = l0 + 20
	Q = c4
aQ:
	e8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = e9 + -1
	R = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	fa = *(*int32)(unsafe.Add(a, uint32(R+160)))
	m.T0[fa].(func(*base.Module, int32))(m, Q)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c6 {
		goto u
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c7
	if c7 != 0 {
		goto u
	}
	Fn2144(m, R)
	a = m.M
u:
	c8 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if c8 != 0 {
		Q = c8
		goto aQ
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = -1
	aG = l0 + 304
	c9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if c9 == 0 {
		goto aR
	}
	da = l0 + 308
	f = c9
aS:
	fb = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(da))) = fc + -1
	fd = *(*int32)(unsafe.Add(a, uint32(f+4)))
	db = *(*int32)(unsafe.Add(a, uint32(fd+84)))
	dc = f + -8
	aH = *(*int32)(unsafe.Add(a, uint32(dc)))
	if aH == 0 {
		goto aT
	}
	dd = -4
	fe = *(*int32)(unsafe.Add(a, uint32(f+dd)))
	de = fe & dd
	*(*int32)(unsafe.Add(a, uint32(de))) = aH
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(dc))) = ff
	df = aH + 4
	fg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(df))) = fg&3 | de
	fh = *(*int32)(unsafe.Add(a, _consts[3]))
	dg = fh + 3824
	fi = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = fi + -1
aT:
	fj = *(*int32)(unsafe.Add(a, _consts[3]))
	dh = fj + 3752
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	if di < 1 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = di + -1
aU:
	Fn2375(m, f+(db<<17>>31-base.B2i32(db&24 != 0))<<3)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(aG)))
	if dj != 0 {
		f = dj
		goto aS
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(l0+308))) = -1
	aI = l0 + 312
	dk = *(*int32)(unsafe.Add(a, uint32(aI)))
	if dk == 0 {
		goto aV
	}
	dl = l0 + 316
	g = dk
aW:
	fk = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = fl + -1
	fm = *(*int32)(unsafe.Add(a, uint32(g+4)))
	dm = *(*int32)(unsafe.Add(a, uint32(fm+84)))
	dn = g + -8
	aJ = *(*int32)(unsafe.Add(a, uint32(dn)))
	if aJ == 0 {
		goto aX
	}
	do = -4
	fn = *(*int32)(unsafe.Add(a, uint32(g+do)))
	dp = fn & do
	*(*int32)(unsafe.Add(a, uint32(dp))) = aJ
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(dn))) = fo
	dq = aJ + 4
	fp = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = fp&3 | dp
	fq = *(*int32)(unsafe.Add(a, _consts[3]))
	dr = fq + 3824
	fr = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = fr + -1
aX:
	fs = *(*int32)(unsafe.Add(a, _consts[3]))
	ds = fs + 3752
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	if dt < 1 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = dt + -1
aY:
	Fn2375(m, g+(dm<<17>>31-base.B2i32(dm&24 != 0))<<3)
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(aI)))
	if du != 0 {
		g = du
		goto aW
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(l0+316))) = -1
	aK = l0 + 320
	dv = *(*int32)(unsafe.Add(a, uint32(aK)))
	if dv == 0 {
		goto aZ
	}
	dw = l0 + 324
	S = dv
a0:
	ft = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = fu + -1
	T = *(*int32)(unsafe.Add(a, uint32(S+4)))
	fv = *(*int32)(unsafe.Add(a, uint32(T+160)))
	m.T0[fv].(func(*base.Module, int32))(m, S)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dx {
		goto v
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dy
	if dy != 0 {
		goto v
	}
	Fn2144(m, T)
	a = m.M
v:
	dz = *(*int32)(unsafe.Add(a, uint32(aK)))
	if dz != 0 {
		S = dz
		goto a0
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(l0+324))) = -1
	goto s
}
func Fn3000(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[4])))
	c = Fn2996(m, l0, 0, b)
	a = m.M
	return c
}
func Fn4510(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var kk, b, kl, e, eo, ep, ac, g, eq, er, es, et, eu, ev, ew, ex int32
	var ey, ez, eA, eB, eC, bu, ad, km, kn, ko, kp, i, kq, eD, kr, ks int32
	var kt, ku, kv, kw, eE, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, kH int32
	var kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS, kT, kU, eF, kV, h int32
	var kW, eG, j, kX, kY, eH, kZ, k0, eI, k1, k2, eJ, k3, k4, eK, k5 int32
	var k6, ae, k7, k8, bv, k9, la, eL, lb, lc, eM, ld, le, eN, lf, lg int32
	var eO, lh, li, eP, lj, lk, eQ, ll, lm, eR, ln, lo, eS, lp, lq, eT int32
	var bw, lr, bx, ls, lt, lu, eU, by, A, eV, eW, lv, eX, lw, lx, bz int32
	var ly, lz, lA, I, af, eY, lB, lC, eZ, J, lD, lE, lF, e0, lG, lH int32
	var e1, lI, e2, lJ, lK, e3, lL, e4, e5, e6, lM, bA, lN, e7, lO, e8 int32
	var e9, fa, lP, fb, fc, fd, K, bB, L, fe, ff, lQ, bC, lR, bD, fg int32
	var ag, r, lS, fh, fi, bE, bF, fj, fk, fl, bG, fm, fn, fo, ah, lT int32
	var fp, lU, fq, lV, fr, ai, bH, aj, lW, ak, bI, bJ, fs, ft, al, fu int32
	var N, bK, fv, bL, fw, fx, fy, fz, bM, fA, bN, fB, fC, bO, fD, fE int32
	var fF, am, lX, fG, bP, fH, fI, bQ, lY, bR, fJ, lZ, an, bS, bT, l2 int32
	var fK, l3, l4, l5, fL, l6, l7, bU, l8, l9, ma, bV, fM, bW, mb, fN int32
	var bX, mc, fO, md, me, fP, mf, bY, fQ, ao, f, mg, mh, fR, ap, fS int32
	var mi, fT, fU, mj, aq, fV, ar, fW, k, as, O, fX, bZ, b0, mk, fY int32
	var ml, mm, mn, fZ, mo, mp, b1, mq, mr, ms, b2, f0, b3, mt, b4, b5 int32
	var f1, f2, mu, b6, mv, b7, f3, at, s, mw, f4, f5, b8, b9, f6, f7 int32
	var f8, ca, f9, ga, gb, au, mx, gc, my, gd, mz, ge, av, cb, aw, mA int32
	var ax, cc, cd, gf, gg, ay, gh, P, ce, gi, cf, gj, gk, gl, gm, cg int32
	var gn, ch, gp, gq, ci, gr, gs, gt, az, mB, gu, cj, gv, gw, ck, mC int32
	var cl, gx, mD, x, mE, cm, mF, gy, gz, cn, gA, gB, gC, gD, gE, aA int32
	var co, cp, mG, gF, mH, mI, mJ, gG, mK, mL, cq, mM, mN, mO, cr, gH int32
	var cs, mP, gI, ct, mQ, mR, aB, mS, gJ, mT, cu, gK, mU, aC, gL, cv int32
	var gM, gN, gO, gP, cw, gQ, mV, gR, gS, gT, gU, gV, gW, gX, t, aD int32
	var B, gY, aE, aF, aG, mW, mX, gZ, mY, mZ, m0, m1, g0, m2, m3, cx int32
	var m4, m5, m6, cy, g1, m7, g2, aH, aI, cz, Q, g3, g4, aJ, aK, aL int32
	var m8, m9, g5, na, nb, nc, nd, g6, ne, nf, cA, ng, nh, ni, cB, g7 int32
	var nj, g8, aM, aN, g9, ha, hb, hc, hd, he, hf, cC, aO, hg, hh, nk int32
	var nl, nm, nn, hi, no, np, cD, nq, nr, ns, cE, hj, cF, nt, hk, cG int32
	var hl, nu, R, C, aP, cH, hm, cI, hn, ho, hp, hq, D, hr, aQ, aR int32
	var nv, nw, hs, nx, ny, cJ, ht, hu, hv, hw, hx, cK, hy, cL, hz, nz int32
	var hA, hB, cM, cN, cO, nA, hC, nB, nC, nD, hD, nE, nF, cP, nG, nH int32
	var nI, cQ, hE, cR, nJ, cS, hF, cT, nK, hG, hH, aS, nL, hI, cU, nM int32
	var aT, nN, cV, hJ, nO, hK, cW, hL, hM, hN, hO, cX, hP, hQ, aU, S int32
	var nP, cY, hR, nQ, hS, cZ, c0, nR, hT, nS, nT, nU, hU, nV, nW, c1 int32
	var nX, nY, nZ, c2, hV, c3, n0, c4, aV, c5, hW, c6, hX, hY, hZ, h0 int32
	var h1, E, aW, aX, n1, n2, h2, n3, n4, c7, h3, h4, h5, h6, h7, c8 int32
	var h8, c9, h9, n5, ia, ib, da, ic, n6, id, n7, n8, db, n9, oa, ob int32
	var dc, ie, oc, od, ig, oe, ih, aY, aZ, of, ii, og, oh, oi, oj, ok int32
	var ol, om, dd, de, on, oo, op, oq, ij, or, os, ik, ot, il, a0, F int32
	var ou, a1, ov, a2, ow, ox, oy, oz, oA, oB, df, im, dg, in, oC, oD int32
	var oE, io, oF, c, oG, a3, oH, oI, a4, oJ, oK, a5, oL, oM, a6, oN int32
	var oO, a7, oP, oQ, a8, oR, oS, a9, oT, oU, ba, oV, oW, bb, oX, oY int32
	var bc, oZ, o0, bd, o1, o2, be, o3, o4, bf, o5, o6, bg, o7, o8, bh int32
	var o9, pa, bi, dh, pb, pc, ip, d, pd, iq, pe, ir, pf, is, pg, it int32
	var ph, iu, pi, iv, pj, iw, pk, ix, pl, iy, pm, iz, pn, iA, po, iB int32
	var pp, iC, pq, iD, pr, iE, ps, T, U, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, dt, du, dv, pt, pu, pv, pw, px, py, pz, pA, pB int32
	var pC, pD, pE, pF, pG, pH, pI, iF, y, iG, l, u, bj, bk, dw, pJ int32
	var pK, iH, pL, pM, pN, pO, iI, pP, pQ, dx, pR, pS, pT, dy, iJ, pU int32
	var bl, bm, bn, pV, pW, iK, dz, dA, bo, iL, iM, iN, pX, pY, pZ, p0 int32
	var p1, iO, dB, iP, p2, iQ, p3, iR, dC, p4, iS, p5, iT, iU, dD, p6 int32
	var p7, iV, dE, iW, iX, p8, p9, qa, bp, iY, iZ, qb, i0, qc, i1, dF int32
	var qd, i2, qe, i3, dG, i4, qf, qg, qh, dH, dI, qi, i5, qj, qk, ql int32
	var i6, qm, qn, dJ, qo, qp, qq, dK, i7, dL, qr, i8, qs, i9, dM, dN int32
	var ja, jb, bq, qt, jc, p, qu, qv, V, jd, je, qw, jf, jg, dO, qx int32
	var jh, qy, ji, qz, qA, jj, qB, jk, qC, qD, qE, dP, dQ, qF, jl, qG int32
	var qH, qI, jm, qJ, qK, dR, qL, qM, qN, dS, jn, dT, qO, jo, qP, jp int32
	var jq, z, dU, n, W, X, jr, Y, qQ, qR, qS, qT, js, qU, qV, dV int32
	var qW, qX, qY, dW, jt, dX, qZ, ju, jv, jw, q0, q1, q2, q3, jx, q4 int32
	var q5, dY, q6, q7, q8, dZ, jy, br, jz, jA, q9, jB, ra, jC, d0, jD int32
	var rb, jE, rc, jF, jG, rd, jH, re, rf, d1, d2, rg, jI, rh, ri, rj int32
	var jJ, rk, rl, d3, rm, rn, ro, d4, jK, G, rp, d5, rq, jL, jM, jN int32
	var Z, rr, jO, q, rs, rt, ru, jP, jQ, rv, rw, jR, jS, rx, jT, ry int32
	var rz, rA, d6, d7, rB, jU, rC, rD, rE, jV, rF, rG, d8, rH, rI, rJ int32
	var d9, jW, ea, rK, jX, rL, jY, jZ, v, eb, o, bs, aa, j0, ab, rM int32
	var rN, rO, rP, j1, rQ, rR, ec, rS, rT, rU, ed, j2, ee, rV, j3, j4 int32
	var j5, rW, rX, rY, rZ, j6, r0, r1, ef, r2, r3, r4, eg, j7, j8, j9 int32
	var ka, r5, r6, r7, r8, eh, ei, kb, r9, kc, sa, kd, bt, ke, sb, kf int32
	var sc, sd, ej, ek, se, kg, sf, sg, sh, kh, si, sj, el, sk, sl, sm int32
	var em, ki, H, sn, en, so, kj, sp, sq, sr, ss, st, w int32
	var su, sv int64
	_, _, _, _, _, _, _ = lu, lB, me, mh, ob, sr, st
	kk = m.G0
	b = kk - 48
	m.G0 = b
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(l0+27))))
	if kl&2 != 0 {
		w = 0
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	eo = l0 + 112
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	if ep != 0 {
		g = ep
		goto ag
	}
	ac = Fn2362(m, 84)
	a = m.M
	if ac == 0 {
		goto ah
	}
	base.MemoryFill(m, ac, int32(0), int32(84))
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = ac
	g = ac
ag:
	eq = g + 2
	er = g + 3
	es = g + 5
	et = g + 6
	eu = g + 7
	ev = g + 8
	ew = g + 9
	ex = g + 10
	ey = g + 11
	ez = g + 12
	eA = g + 13
	eB = g + 14
	eC = g + 15
	bu = 0
	ad = 114704
ai:
	km = *(*int32)(unsafe.Add(a, uint32(eo)))
	kn = *(*int32)(unsafe.Add(a, uint32(km+ad)+uint32(_consts[5])))
	ko = *(*int32)(unsafe.Add(a, uint32(l1+ad)))
	if kn == ko {
		goto aj
	}
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	i = base.I32_rotl(int32(-2), bu)
	kq = kp & i
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(kq)
	eD = g + 1
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(eD))))
	ks = kr & i
	*(*uint8)(unsafe.Add(a, uint32(eD))) = uint8(ks)
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(eq))))
	ku = kt & i
	*(*uint8)(unsafe.Add(a, uint32(eq))) = uint8(ku)
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	kw = kv & i
	*(*uint8)(unsafe.Add(a, uint32(er))) = uint8(kw)
	eE = g + 4
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(eE))))
	ky = kx & i
	*(*uint8)(unsafe.Add(a, uint32(eE))) = uint8(ky)
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	kA = kz & i
	*(*uint8)(unsafe.Add(a, uint32(es))) = uint8(kA)
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(et))))
	kC = kB & i
	*(*uint8)(unsafe.Add(a, uint32(et))) = uint8(kC)
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(eu))))
	kE = kD & i
	*(*uint8)(unsafe.Add(a, uint32(eu))) = uint8(kE)
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(ev))))
	kG = kF & i
	*(*uint8)(unsafe.Add(a, uint32(ev))) = uint8(kG)
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(ew))))
	kI = kH & i
	*(*uint8)(unsafe.Add(a, uint32(ew))) = uint8(kI)
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(ex))))
	kK = kJ & i
	*(*uint8)(unsafe.Add(a, uint32(ex))) = uint8(kK)
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(ey))))
	kM = kL & i
	*(*uint8)(unsafe.Add(a, uint32(ey))) = uint8(kM)
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	kO = kN & i
	*(*uint8)(unsafe.Add(a, uint32(ez))) = uint8(kO)
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(eA))))
	kQ = kP & i
	*(*uint8)(unsafe.Add(a, uint32(eA))) = uint8(kQ)
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(eB))))
	kS = kR & i
	*(*uint8)(unsafe.Add(a, uint32(eB))) = uint8(kS)
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(eC))))
	kU = kT & i
	*(*uint8)(unsafe.Add(a, uint32(eC))) = uint8(kU)
aj:
	eF = ad + 4
	if eF != 114736 {
		bu = bu + 1
		ad = eF
		goto ai
	}
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[6]))))
	h = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	eG = kV | kW
	j = -1
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[7]))))
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	eH = kX | kY
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[8]))))
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	eI = kZ | k0
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[9]))))
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	eJ = k1 | k2
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[10]))))
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	eK = k3 | k4
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[11]))))
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	ae = k5 | k6
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[12]))))
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	bv = k7 | k8
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[13]))))
	la = int32(*(*uint8)(unsafe.Add(a, uint32(h)+7)))
	eL = k9 | la
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[14]))))
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	eM = lb | lc
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[15]))))
	le = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	eN = ld | le
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[16]))))
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(h)+10)))
	eO = lf | lg
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[17]))))
	li = int32(*(*uint8)(unsafe.Add(a, uint32(h)+11)))
	eP = lh | li
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[18]))))
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	eQ = lj | lk
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[19]))))
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(h)+13)))
	eR = ll | lm
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[20]))))
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(h)+14)))
	eS = ln | lo
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[21]))))
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+15)))
	eT = lp | lq
	bw = base.B2i32((eG&(eG+j)|eH&(eH+j)|eI&(eI+j)|eJ&(eJ+j)|eK&(eK+j)|ae&(ae+j)|bv&(bv+j)|eL&(eL+j)|eM&(eM+j)|eN&(eN+j)|eO&(eO+j)|eP&(eP+j)|eQ&(eQ+j)|eR&(eR+j)|eS&(eS+j)|eT&(eT+j))&255 != 0)
	lr = *(*int32)(unsafe.Add(a, uint32(h+32)))
	if lr != 0 {
		goto i
	}
	if bw == 0 {
		goto i
	}
	bx = Fn2362(m, e)
	a = m.M
	ls = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	*(*int32)(unsafe.Add(a, uint32(ls+32))) = bx
	if bx != 0 {
		goto ak
	}
	lt = *(*int32)(unsafe.Add(a, _consts[0]))
	lu = Fn1132(m, lt)
	a = m.M
	w = -1
b:
	m.G0 = b + 48
	return w
c:
	if bv&255 == 0 {
		goto f
	}
	ie = l0 + 112
	oc = *(*int32)(unsafe.Add(a, uint32(ie)))
	od = *(*int32)(unsafe.Add(a, uint32(oc+76)))
	if od != 0 {
		goto l
	}
	ig = Fn2362(m, e<<1)
	a = m.M
	oe = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(oe+76))) = ig
	if ig == 0 {
		goto al
	}
	if e < 1 {
		goto l
	}
	if e == 1 {
		de = 0
		goto am
	}
	ih = l0 + 112
	aY = 0
	aZ = l0 + 130
an:
	of = *(*int32)(unsafe.Add(a, uint32(ih)))
	ii = 76
	og = *(*int32)(unsafe.Add(a, uint32(of+ii)))
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+-2))))
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(oh)+uint32(_consts[22]))))
	*(*uint8)(unsafe.Add(a, uint32(og+aY))) = uint8(oi)
	oj = *(*int32)(unsafe.Add(a, uint32(ih)))
	ok = *(*int32)(unsafe.Add(a, uint32(oj+ii)))
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	om = int32(*(*uint8)(unsafe.Add(a, uint32(ol)+uint32(_consts[22]))))
	*(*uint8)(unsafe.Add(a, uint32(ok+aY+1))) = uint8(om)
	dd = aY + 2
	if e&2147483646 != dd {
		aY = dd
		aZ = aZ + 4
		goto an
	}
	if e&1 == 0 {
		goto l
	}
	de = dd
am:
	on = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	oo = *(*int32)(unsafe.Add(a, uint32(on+76)))
	op = int32(*(*uint8)(unsafe.Add(a, uint32(l0+128+de<<1))))
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(op)+uint32(_consts[22]))))
	*(*uint8)(unsafe.Add(a, uint32(oo+de))) = uint8(oq)
l:
	if bw == 0 {
		goto f
	}
	ij = l0 + 112
	or = *(*int32)(unsafe.Add(a, uint32(ij)))
	os = *(*int32)(unsafe.Add(a, uint32(or+80)))
	if os != 0 {
		goto f
	}
	ik = Fn2362(m, e)
	a = m.M
	ot = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ot+80))) = ik
	if ik == 0 {
		goto ao
	}
	if e < 1 {
		goto f
	}
	il = e & 3
	if uint32(e) < 4 {
		im = 0
		goto ap
	}
	a0 = l0 + 112
	F = 0
aq:
	ou = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = 80
	ov = *(*int32)(unsafe.Add(a, uint32(ou+a1)))
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(ov+F))) = uint8(a2)
	ow = *(*int32)(unsafe.Add(a, uint32(a0)))
	ox = *(*int32)(unsafe.Add(a, uint32(ow+a1)))
	*(*uint8)(unsafe.Add(a, uint32(ox+F+1))) = uint8(a2)
	oy = *(*int32)(unsafe.Add(a, uint32(a0)))
	oz = *(*int32)(unsafe.Add(a, uint32(oy+a1)))
	*(*uint8)(unsafe.Add(a, uint32(oz+F+2))) = uint8(a2)
	oA = *(*int32)(unsafe.Add(a, uint32(a0)))
	oB = *(*int32)(unsafe.Add(a, uint32(oA+a1)))
	*(*uint8)(unsafe.Add(a, uint32(oB+F+3))) = uint8(a2)
	df = F + 4
	if e&2147483644 != df {
		F = df
		goto aq
	}
	if il == 0 {
		goto f
	}
	im = df
ap:
	dg = im
	in = il
ar:
	oC = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	oD = *(*int32)(unsafe.Add(a, uint32(oC+80)))
	oE = 0
	*(*uint8)(unsafe.Add(a, uint32(oD+dg))) = uint8(oE)
	io = in + -1
	if io != 0 {
		dg = dg + 1
		in = io
		goto ar
	}
f:
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[21]))))
	c = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	a3 = oF | oG
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[20]))))
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	a4 = oH | oI
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[19]))))
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	a5 = oJ | oK
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[18]))))
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	a6 = oL | oM
	oN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[17]))))
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	a7 = oN | oO
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[16]))))
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	a8 = oP | oQ
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[15]))))
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	a9 = oR | oS
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[14]))))
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	ba = oT | oU
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[13]))))
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	bb = oV | oW
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[12]))))
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	bc = oX | oY
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[11]))))
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	bd = oZ | o0
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[10]))))
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	be = o1 | o2
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[9]))))
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	bf = o3 | o4
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[8]))))
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bg = o5 | o6
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[7]))))
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bh = o7 | o8
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[6]))))
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bi = o9 | pa
	dh = c + 16
	pb = *(*int32)(unsafe.Add(a, uint32(l1+3680)))
	pc = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	if uint32(pb) <= uint32(pc) {
		goto as
	}
	su = *(*int64)(unsafe.Add(a, uint32(dh)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = su
	sv = *(*int64)(unsafe.Add(a, uint32(dh)))
	*(*int64)(unsafe.Add(a, uint32(b))) = sv
	T = bd
	U = bc
	di = bg
	dj = bh
	dk = bi
	dl = bf
	dm = be
	dn = bb
	do = ba
	dp = a9
	dq = a8
	dr = a7
	ds = a6
	dt = a5
	du = a4
	dv = a3
at:
	*(*uint8)(unsafe.Add(a, uint32(c+31))) = uint8(a3)
	*(*uint8)(unsafe.Add(a, uint32(c+30))) = uint8(a4)
	*(*uint8)(unsafe.Add(a, uint32(c+29))) = uint8(a5)
	*(*uint8)(unsafe.Add(a, uint32(c+28))) = uint8(a6)
	*(*uint8)(unsafe.Add(a, uint32(c+27))) = uint8(a7)
	*(*uint8)(unsafe.Add(a, uint32(c+26))) = uint8(a8)
	*(*uint8)(unsafe.Add(a, uint32(c+25))) = uint8(a9)
	*(*uint8)(unsafe.Add(a, uint32(c+24))) = uint8(ba)
	*(*uint8)(unsafe.Add(a, uint32(c+23))) = uint8(bb)
	*(*uint8)(unsafe.Add(a, uint32(c+22))) = uint8(bc)
	*(*uint8)(unsafe.Add(a, uint32(c+21))) = uint8(bd)
	*(*uint8)(unsafe.Add(a, uint32(c+20))) = uint8(be)
	*(*uint8)(unsafe.Add(a, uint32(c+19))) = uint8(bf)
	*(*uint8)(unsafe.Add(a, uint32(c+18))) = uint8(bg)
	*(*uint8)(unsafe.Add(a, uint32(c+17))) = uint8(bh)
	*(*uint8)(unsafe.Add(a, uint32(c+16))) = uint8(bi)
	*(*uint8)(unsafe.Add(a, uint32(b)+39)) = uint8(dv)
	*(*uint8)(unsafe.Add(a, uint32(b)+38)) = uint8(du)
	*(*uint8)(unsafe.Add(a, uint32(b)+37)) = uint8(dt)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(ds)
	*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(dr)
	*(*uint8)(unsafe.Add(a, uint32(b)+34)) = uint8(dq)
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(dp)
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(do)
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(dn)
	*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(dm)
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(dl)
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(di)
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(dj)
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(dk)
	if dk&255 != 0 {
		goto a
	}
	if dj&255 != 0 {
		goto a
	}
	if di&255 != 0 {
		goto a
	}
	if dl&255 != 0 {
		goto a
	}
	if dm&255 != 0 {
		goto a
	}
	if T&255 != 0 {
		goto a
	}
	if U&255 != 0 {
		goto a
	}
	if dn&255 != 0 {
		goto a
	}
	if do&255 != 0 {
		goto a
	}
	if dp&255 != 0 {
		goto a
	}
	if dq&255 != 0 {
		goto a
	}
	if dr&255 != 0 {
		goto a
	}
	if ds&255 != 0 {
		goto a
	}
	if dt&255 != 0 {
		goto a
	}
	if du&255 != 0 {
		goto a
	}
	if dv&255 != 0 {
		goto a
	}
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if pt != 0 {
		goto a
	}
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if pu&255 != 0 {
		goto a
	}
	pv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if pv&255 != 0 {
		goto a
	}
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if pw&255 != 0 {
		goto a
	}
	px = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if px&255 != 0 {
		goto a
	}
	py = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if py&255 != 0 {
		goto a
	}
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if pz&255 != 0 {
		goto a
	}
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if pA&255 != 0 {
		goto a
	}
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if pB&255 != 0 {
		goto a
	}
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if pC&255 != 0 {
		goto a
	}
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if pD&255 != 0 {
		goto a
	}
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if pE&255 != 0 {
		goto a
	}
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if pF&255 != 0 {
		goto a
	}
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	if pG&255 != 0 {
		goto a
	}
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	if pH&255 != 0 {
		goto a
	}
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if pI&255 == 0 {
		goto m
	}
a:
	iF = *(*int32)(unsafe.Add(a, uint32(l0+120)))
	if e <= iF {
		goto au
	}
	y = l0 + 112
	iG = l0 + 100
	l = iF
av:
	u = l0 + 128 + l<<1
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	bk = int32(uint32(bj) >> 8)
	dw = bj & 255
	if 232 < uint32(dw) {
		goto aw
	}
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(dw)+uint32(_consts[22]))))
	bl = pJ
	bm = bk
n:
	bn = bl & 255
	if bn == 253 {
		goto g
	}
	pV = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[23]))))
	if pV == 0 {
		goto g
	}
	if bn != 128 {
		goto ax
	}
	iK = base.B2i32(bm&255 != 0)
ay:
	dz = base.I32_extend8_s(iK)
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(b+dz))))
	if dA == 0 {
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(y)))
	iL = bo + 32
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	if iM == 0 {
		goto az
	}
	iN = iM + l
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(iN))))
	pY = pX & (dA ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(iN))) = uint8(pY)
	pZ = *(*int32)(unsafe.Add(a, uint32(iL)))
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(pZ+l))))
	if p0 != 0 {
		goto h
	}
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	dB = p1
aA:
	if dB&255 != 253 {
		iR = u
		dC = dB
		goto aB
	}
	iP = *(*int32)(unsafe.Add(a, uint32(bo+68)))
	p2 = int32(*(*uint8)(unsafe.Add(a, uint32(iP))))
	iQ = iP + l*p2 + 1
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(iQ))))
	iR = iQ
	dC = p3
aB:
	if dC&255 != 237 {
		iT = iR
		iU = dC
		goto aC
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(bo+76)))
	iS = p4 + l
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(iS))))
	iT = iS
	iU = p5
aC:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(iU&255)+uint32(_consts[24]))))
	if dD == 0 {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(iT))) = uint8(dD)
	p6 = int32(*(*uint8)(unsafe.Add(a, uint32(dD)+uint32(_consts[25]))))
	if p6 == 0 {
		goto h
	}
	p7 = 9
	*(*uint16)(unsafe.Add(a, uint32(u+2))) = uint16(p7)
h:
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(b+24+dz))))
	if iV == 0 {
		goto g
	}
	dE = *(*int32)(unsafe.Add(a, uint32(y)))
	if dE != 0 {
		goto aD
	}
	bp = 0
u:
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if iY != 253 {
		i1 = u
		dF = iY
		goto aE
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(bp+68)))
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(iZ))))
	i0 = iZ + l*qb + 1
	qc = int32(*(*uint8)(unsafe.Add(a, uint32(i0))))
	i1 = i0
	dF = qc
aE:
	if dF&255 != 237 {
		i3 = i1
		dG = dF
		goto aF
	}
	qd = *(*int32)(unsafe.Add(a, uint32(bp+76)))
	i2 = qd + l
	qe = int32(*(*uint8)(unsafe.Add(a, uint32(i2))))
	i3 = i2
	dG = qe
aF:
	if uint32((dG+23)&255) < 21 {
		goto g
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(dG&255)+uint32(_consts[22]))))
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(i4)+uint32(_consts[23]))))
	*(*uint8)(unsafe.Add(a, uint32(i3))) = uint8(qf)
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(i4)+uint32(_consts[25]))))
	if qg == 0 {
		goto g
	}
	qh = 9
	*(*uint16)(unsafe.Add(a, uint32(u+2))) = uint16(qh)
g:
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	dI = dH & 255
	if uint32(dI) < 233 {
		dL = dI
		goto v
	}
	switch dH&255 + -253 {
	case 0:
		goto aG
	case 1:
		goto aH
	default:
		dJ = dI
	}
aI:
	if dJ != 237 {
		dK = dJ
		goto aJ
	}
	qo = *(*int32)(unsafe.Add(a, uint32(y)))
	qp = *(*int32)(unsafe.Add(a, uint32(qo+76)))
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(qp+l))))
	dK = qq
aJ:
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(dK)+uint32(_consts[24]))))
	if i7 != 0 {
		i8 = i7
		goto aK
	}
	dL = dK
v:
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(dL)+uint32(_consts[22]))))
	i8 = qr
aK:
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(i8&255)+uint32(_consts[25]))))
	i9 = l + qs + 1
	if i9 < e {
		l = i9
		goto av
	}
au:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if dN == 0 {
		goto w
	}
	ja = *(*int32)(unsafe.Add(a, uint32(l0+120)))
	if e <= ja {
		goto w
	}
	jb = l0 + 128
	bq = l0 + 112
	qt = *(*int32)(unsafe.Add(a, uint32(bq)))
	jc = *(*int32)(unsafe.Add(a, uint32(qt+68)))
	p = ja
aL:
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(jc))))
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(jc+1+p*qu))))
	if qv == 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(bq)))
	jd = *(*int32)(unsafe.Add(a, uint32(V+72)))
	if jd == 0 {
		goto aM
	}
	je = jd + p
	qw = int32(*(*uint8)(unsafe.Add(a, uint32(je))))
	jf = qw & (dN ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(je))) = uint8(jf)
	if jf&255 == 0 {
		goto x
	}
j:
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(jb+p<<1))))
	dQ = dP & 255
	if uint32(dQ) < 233 {
		dT = dQ
		goto y
	}
	switch dP&255 + -253 {
	case 0:
		goto aN
	case 1:
		goto aO
	default:
		dR = dQ
	}
aP:
	if dR != 237 {
		dS = dR
		goto aQ
	}
	qL = *(*int32)(unsafe.Add(a, uint32(bq)))
	qM = *(*int32)(unsafe.Add(a, uint32(qL+76)))
	qN = int32(*(*uint8)(unsafe.Add(a, uint32(qM+p))))
	dS = qN
aQ:
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(dS)+uint32(_consts[24]))))
	if jn != 0 {
		jo = jn
		goto aR
	}
	dT = dS
y:
	qO = int32(*(*uint8)(unsafe.Add(a, uint32(dT)+uint32(_consts[22]))))
	jo = qO
aR:
	qP = int32(*(*uint8)(unsafe.Add(a, uint32(jo&255)+uint32(_consts[25]))))
	jp = p + qP + 1
	if jp < e {
		p = jp
		goto aL
	}
w:
	if dM&255 == 0 {
		goto z
	}
	jq = *(*int32)(unsafe.Add(a, uint32(l0+120)))
	if e <= jq {
		goto z
	}
	z = l0 + 112
	dU = l0 + 100
	n = jq
aS:
	W = l0 + 128 + n<<1
	X = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	jr = int32(uint32(X) >> 8)
	Y = X & 255
	if uint32(Y) < 233 {
		dX = Y
		goto A
	}
	switch X&255 + -253 {
	case 0:
		goto aT
	case 1:
		goto aU
	default:
		dV = Y
	}
aV:
	if dV != 237 {
		dW = dV
		goto aW
	}
	qW = *(*int32)(unsafe.Add(a, uint32(z)))
	qX = *(*int32)(unsafe.Add(a, uint32(qW+76)))
	qY = int32(*(*uint8)(unsafe.Add(a, uint32(qX+n))))
	dW = qY
aW:
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(dW)+uint32(_consts[24]))))
	if jt != 0 {
		ju = jt
		goto aX
	}
	dX = dW
A:
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(dX)+uint32(_consts[22]))))
	ju = qZ
aX:
	jv = ju & 255
	if jv == 128 {
		goto aY
	}
	if jv != 9 {
		goto aZ
	}
aY:
	jw = X & 255
	if uint32(jw) < 233 {
		G = Y
		goto d
	}
	switch jw + -253 {
	case 0:
		goto a0
	case 1:
		goto a1
	default:
		dY = Y
	}
a2:
	if dY != 237 {
		dZ = dY
		goto a3
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(z)))
	q7 = *(*int32)(unsafe.Add(a, uint32(q6+76)))
	q8 = int32(*(*uint8)(unsafe.Add(a, uint32(q7+n))))
	dZ = q8
a3:
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(dZ)+uint32(_consts[24]))))
	if jy == 0 {
		G = dZ
		goto d
	}
	d5 = jy
B:
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(d5&255)+uint32(_consts[25]))))
	jL = n + rq + 1
	if jL < e {
		n = jL
		goto aS
	}
z:
	if T&255 == 0 {
		goto C
	}
	jM = *(*int32)(unsafe.Add(a, uint32(l0+120)))
	if e <= jM {
		goto C
	}
	jN = l0 + 128
	Z = l0 + 112
	rr = *(*int32)(unsafe.Add(a, uint32(Z)))
	jO = *(*int32)(unsafe.Add(a, uint32(rr+68)))
	q = jM
a4:
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(jO))))
	rt = int32(*(*uint8)(unsafe.Add(a, uint32(jO+1+q*rs))))
	if rt == 0 {
		goto D
	}
	ru = *(*int32)(unsafe.Add(a, uint32(Z)))
	jP = *(*int32)(unsafe.Add(a, uint32(ru+72)))
	if jP == 0 {
		goto a5
	}
	jQ = jP + q
	rv = int32(*(*uint8)(unsafe.Add(a, uint32(jQ))))
	rw = rv | T
	*(*uint8)(unsafe.Add(a, uint32(jQ))) = uint8(rw)
a5:
	jR = jN + q<<1
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(jR))))
	if jS == 253 {
		goto D
	}
	rx = *(*int32)(unsafe.Add(a, uint32(Z)))
	jT = *(*int32)(unsafe.Add(a, uint32(rx+68)))
	ry = int32(*(*uint8)(unsafe.Add(a, uint32(jT))))
	rz = int32(*(*uint8)(unsafe.Add(a, uint32(jS)+uint32(_consts[22]))))
	*(*uint8)(unsafe.Add(a, uint32(jT+q*ry+1))) = uint8(rz)
	rA = 253
	*(*uint8)(unsafe.Add(a, uint32(jR))) = uint8(rA)
D:
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(jN+q<<1))))
	d7 = d6 & 255
	if uint32(d7) < 233 {
		ea = d7
		goto E
	}
	switch d6&255 + -253 {
	case 0:
		goto a6
	case 1:
		goto a7
	default:
		d8 = d7
	}
a8:
	if d8 != 237 {
		d9 = d8
		goto a9
	}
	rH = *(*int32)(unsafe.Add(a, uint32(Z)))
	rI = *(*int32)(unsafe.Add(a, uint32(rH+76)))
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(rI+q))))
	d9 = rJ
a9:
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(d9)+uint32(_consts[24]))))
	if jW != 0 {
		jX = jW
		goto ba
	}
	ea = d9
E:
	rK = int32(*(*uint8)(unsafe.Add(a, uint32(ea)+uint32(_consts[22]))))
	jX = rK
ba:
	rL = int32(*(*uint8)(unsafe.Add(a, uint32(jX&255)+uint32(_consts[25]))))
	jY = q + rL + 1
	if jY < e {
		q = jY
		goto a4
	}
C:
	if U&255 == 0 {
		goto m
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(l0+120)))
	if e <= jZ {
		goto m
	}
	v = l0 + 112
	eb = l0 + 100
	o = jZ
bb:
	bs = l0 + 128 + o<<1
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(bs))))
	j0 = int32(uint32(aa) >> 8)
	ab = aa & 255
	if uint32(ab) < 233 {
		ee = ab
		goto F
	}
	switch aa&255 + -253 {
	case 0:
		goto bc
	case 1:
		goto bd
	default:
		ec = ab
	}
be:
	if ec != 237 {
		ed = ec
		goto bf
	}
	rS = *(*int32)(unsafe.Add(a, uint32(v)))
	rT = *(*int32)(unsafe.Add(a, uint32(rS+76)))
	rU = int32(*(*uint8)(unsafe.Add(a, uint32(rT+o))))
	ed = rU
bf:
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(ed)+uint32(_consts[24]))))
	if j2 != 0 {
		j3 = j2
		goto bg
	}
	ee = ed
F:
	rV = int32(*(*uint8)(unsafe.Add(a, uint32(ee)+uint32(_consts[22]))))
	j3 = rV
bg:
	j4 = j3 & 255
	if j4 == 128 {
		goto bh
	}
	if j4 != 9 {
		goto bi
	}
bh:
	j5 = aa & 255
	if uint32(j5) < 233 {
		H = ab
		goto e
	}
	switch j5 + -253 {
	case 0:
		goto bj
	case 1:
		goto bk
	default:
		ef = ab
	}
bl:
	if ef != 237 {
		eg = ef
		goto bm
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(v)))
	r3 = *(*int32)(unsafe.Add(a, uint32(r2+76)))
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(r3+o))))
	eg = r4
bm:
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(eg)+uint32(_consts[24]))))
	if j7 == 0 {
		H = eg
		goto e
	}
	en = j7
G:
	so = int32(*(*uint8)(unsafe.Add(a, uint32(en&255)+uint32(_consts[25]))))
	kj = o + so + 1
	if kj < e {
		o = kj
		goto bb
	}
m:
	sp = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = sp
	w = 0
	goto b
H:
	if bw == 0 {
		goto c
	}
	id = l0 + 112
	n7 = *(*int32)(unsafe.Add(a, uint32(id)))
	n8 = *(*int32)(unsafe.Add(a, uint32(n7+72)))
	if n8 != 0 {
		goto c
	}
	db = Fn2362(m, e)
	a = m.M
	n9 = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(n9+72))) = db
	if db != 0 {
		goto bn
	}
	oa = *(*int32)(unsafe.Add(a, _consts[0]))
	ob = Fn1132(m, oa)
	a = m.M
	w = -1
	goto b
I:
	mf = *(*int32)(unsafe.Add(a, uint32(bA)))
	bY = fP - mf
	if 254 <= bY {
		goto bo
	}
	ao = 2
J:
	f = Fn2362(m, ao*e+1)
	a = m.M
	if f != 0 {
		goto bp
	}
	mg = *(*int32)(unsafe.Add(a, _consts[0]))
	mh = Fn1132(m, mg)
	a = m.M
	w = -1
	goto b
ah:
	md = *(*int32)(unsafe.Add(a, _consts[0]))
	me = Fn1132(m, md)
	a = m.M
	w = -1
	goto b
i:
	if ae&255 == 0 {
		goto c
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	lK = *(*int32)(unsafe.Add(a, uint32(lJ+68)))
	if lK != 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 4294967295
	e3 = 8
	*(*int32)(unsafe.Add(a, uint32(b+e3))) = -1
	lL = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = lL
	e4 = 16
	e5 = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	e6 = e5 + e4
	*(*int32)(unsafe.Add(a, uint32(b+e4))) = e6
	lM = *(*int32)(unsafe.Add(a, uint32(e5+e3)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = e6 + lM
	bA = l0 + 44
	lN = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int64)(unsafe.Add(a, uint32(b))) = 4294967295
	e7 = 8
	*(*int32)(unsafe.Add(a, uint32(b+e7))) = -1
	lO = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = lO
	e8 = 16
	e9 = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	fa = e9 + e8
	*(*int32)(unsafe.Add(a, uint32(b+e8))) = fa
	lP = *(*int32)(unsafe.Add(a, uint32(e9+e7)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = fa + lP
	fb = lN + 1
	fc = *(*int32)(unsafe.Add(a, uint32(l0+120)))
	if e <= fc {
		fP = fb
		goto I
	}
	fd = l0 + 112
	K = fc
	bB = fb
bq:
	L = K << 1
	fe = b + 4
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	if ff <= L {
		goto br
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(b)))
	bJ = lQ
bs:
	if bJ <= L {
		goto bt
	}
	fs = b + 16
	ft = b + 12
	al = bJ
bu:
	if 1 <= al {
		goto bv
	}
	an = -1
K:
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(l0+128+L))))
	bT = bS & 255
	if uint32(bT) < 233 {
		bW = bT
		goto L
	}
	switch bS&255 + -253 {
	case 0:
		goto bw
	case 1:
		goto bx
	default:
		bU = bT
	}
by:
	if bU != 237 {
		bV = bU
		goto bz
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(fd)))
	l9 = *(*int32)(unsafe.Add(a, uint32(l8+76)))
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(l9+K))))
	bV = ma
bz:
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+uint32(_consts[24]))))
	if fM != 0 {
		fN = fM
		goto bA
	}
	bW = bV
L:
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+uint32(_consts[22]))))
	fN = mb
bA:
	if bB < an {
		goto bB
	}
	bX = bB
bC:
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(fN&255)+uint32(_consts[25]))))
	fO = K + mc + 1
	if fO < e {
		K = fO
		bB = bX
		goto bq
	}
	fP = bX
	goto I
ak:
	eU = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if eU < 1 {
		goto i
	}
	by = l0 + 112
	A = 0
bD:
	eV = l0 + 128 + A<<1
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(eV))))
	if eW != 253 {
		bz = eW
		goto bE
	}
	lv = *(*int32)(unsafe.Add(a, uint32(by)))
	eX = *(*int32)(unsafe.Add(a, uint32(lv+68)))
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(eX))))
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(eX+A*lw+1))))
	bz = lx
bE:
	if bz&255 != 237 {
		I = bz
		goto bF
	}
	ly = *(*int32)(unsafe.Add(a, uint32(by)))
	lz = *(*int32)(unsafe.Add(a, uint32(ly+76)))
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(lz+A))))
	I = lA
bF:
	af = 255
	eY = I & af
	lB = base.B2i32(20 < uint32((I+23)&af))
	if 20 < uint32((I+23)&af) {
		eZ = eY
		goto bG
	}
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(eY)+uint32(_consts[24]))))
	eZ = lC
bG:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(eZ)+uint32(_consts[22]))))
	if J == 253 {
		goto M
	}
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[23]))))
	if lD == 0 {
		goto M
	}
	if 20 < uint32((I+23)&af) {
		e1 = 0
		goto bH
	}
	if J != 128 {
		goto bI
	}
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(eV+1))))
	e0 = base.B2i32(lE != 0)
bJ:
	lG = *(*int32)(unsafe.Add(a, uint32(by)))
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(lG+base.I32_extend8_s(e0)+16))))
	e1 = lH
bH:
	*(*uint8)(unsafe.Add(a, uint32(bx+A))) = uint8(e1)
M:
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[25]))))
	e2 = A + lI + 1
	if e2 < eU {
		A = e2
		goto bD
	}
	goto i
bI:
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[26]))))
	e0 = lF
	goto bJ
bt:
	lZ = *(*int32)(unsafe.Add(a, uint32(b+8)))
	an = lZ
	goto K
N:
	an = fJ
	goto K
br:
	bC = b + 16
	lR = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(b+20)))
	fg = b + 12
	ag = ff
	r = lR
bK:
	if uint32(bD) <= uint32(r) {
		fJ = -1
		goto N
	}
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	switch int32(uint32(lS)>>3)&15 + -11 {
	case 0:
		ah = 1
		goto o
	case 1:
		goto bL
	case 2, 3:
		goto bM
	default:
	}
	ah = 0
o:
	lT = *(*int32)(unsafe.Add(a, uint32(fg)))
	fp = lT + ah
	*(*int32)(unsafe.Add(a, uint32(fg))) = fp
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	if uint32(lU) < 248 {
		goto bN
	}
	fq = -1
bO:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = fq
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	fr = 1
	ai = r + fr
	*(*int32)(unsafe.Add(a, uint32(bC))) = ai
	bH = lV<<(uint(fr)%32)&14 + ag + 2
	*(*int32)(unsafe.Add(a, uint32(fe))) = bH
	if uint32(bD) <= uint32(ai) {
		bI = ai
		goto O
	}
	aj = ai
bP:
	lW = int32(*(*int8)(unsafe.Add(a, uint32(aj))))
	if lW <= -1 {
		bI = aj
		goto O
	}
	ak = aj + 1
	*(*int32)(unsafe.Add(a, uint32(bC))) = ak
	if uint32(ak) < uint32(bD) {
		aj = ak
		goto bP
	}
	bI = ak
O:
	if bH <= L {
		ag = bH
		r = bI
		goto bK
	}
	bJ = ag
	goto bs
bL:
	ah = 2
	goto o
bM:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(r+1))))
	fi = fh & 63
	if fh&64 == 0 {
		bG = fi
		goto bQ
	}
	bE = 6
	bF = r + 2
	fj = fi
bR:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	fl = int32(int64(fk&63<<(uint(bE)%32)) | int64(fj))
	if fk&64 != 0 {
		bE = bE + 6
		bF = bF + 1
		fj = fl
		goto bR
	}
	bG = fl
bQ:
	fm = 1
	fn = int32(uint32(bG) >> (uint(fm) % 32))
	if bG&fm != 0 {
		goto bS
	}
	fo = fn
bT:
	ah = fo
	goto o
bS:
	fo = 0 - fn
	goto bT
bN:
	fq = fp
	goto bO
bU:
	fJ = bR
	goto N
bv:
	fu = *(*int32)(unsafe.Add(a, uint32(fs)))
	N = fu + 1
	bK = fu + -2
bV:
	fv = N + -2
	*(*int32)(unsafe.Add(a, uint32(fs))) = fv
	bL = -1
	fw = N + bL
	fx = int32(*(*int8)(unsafe.Add(a, uint32(fv))))
	if bL < fx {
		N = fw
		bK = bK + bL
		goto bV
	}
	switch int32(uint32(fx)>>3)&15 + -11 {
	case 0:
		am = -1
		goto p
	case 1:
		goto bW
	case 2, 3:
		goto bX
	default:
	}
	am = 0
p:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = al
	lX = *(*int32)(unsafe.Add(a, uint32(ft)))
	fG = lX + am
	*(*int32)(unsafe.Add(a, uint32(ft))) = fG
	bP = bK
bY:
	fH = int32(*(*int8)(unsafe.Add(a, uint32(bP))))
	fI = -1
	if fI < fH {
		bP = bP + fI
		goto bY
	}
	bQ = al - fH<<1&14 + -2
	*(*int32)(unsafe.Add(a, uint32(b))) = bQ
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(N+-3))))
	if uint32(lY) < 248 {
		goto bZ
	}
	bR = -1
b0:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = bR
	if L < bQ {
		al = bQ
		goto bu
	}
	goto bU
bW:
	am = -2
	goto p
bX:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(fw))))
	fz = fy & 63
	if fy&64 == 0 {
		bO = fz
		goto b1
	}
	bM = N
	fA = fz
	bN = 6
b2:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	fC = int32(int64(fB&63<<(uint(bN)%32)) | int64(fA))
	if fB&64 != 0 {
		bM = bM + 1
		fA = fC
		bN = bN + 6
		goto b2
	}
	bO = fC
b1:
	fD = 1
	fE = int32(uint32(bO) >> (uint(fD) % 32))
	if bO&fD != 0 {
		goto b3
	}
	fF = 0 - fE
b4:
	am = fF
	goto p
b3:
	fF = fE
	goto b4
bZ:
	bR = fG
	goto b0
bw:
	l5 = *(*int32)(unsafe.Add(a, uint32(fd)))
	fL = *(*int32)(unsafe.Add(a, uint32(l5+68)))
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(fL))))
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(fL+K*l6+1))))
	bU = l7
	goto by
bx:
	l2 = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	fK = 8
	l3 = *(*int32)(unsafe.Add(a, uint32(l2+int32(uint32(bS)>>(uint(fK)%32))<<2+fK)))
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+16))))
	bW = l4
	goto L
bB:
	bX = an
	goto bC
bo:
	if !(65534 <= uint32(bY)) {
		ao = 3
		goto J
	}
	if uint32(bY) < 16777214 {
		goto b5
	}
	fQ = 5
b6:
	ao = fQ
	goto J
b5:
	fQ = 4
	goto b6
bp:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ao)
	fR = 8
	ap = *(*int32)(unsafe.Add(a, uint32(l0+fR)))
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b+32))) = -1
	fS = 44
	mi = *(*int32)(unsafe.Add(a, uint32(l0+fS)))
	*(*int32)(unsafe.Add(a, uint32(b+36))) = mi
	fT = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	fU = fT + 16
	*(*int32)(unsafe.Add(a, uint32(b+40))) = fU
	mj = *(*int32)(unsafe.Add(a, uint32(fT+fR)))
	*(*int32)(unsafe.Add(a, uint32(b+fS))) = fU + mj
	if ap < 1 {
		goto b7
	}
	aq = f + 1
	fV = f + 2
	ar = l0 + 112
	fW = l0 + 100
	k = 0
	as = -1
b8:
	O = k << 1
	fX = l0 + 128 + O
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(fX))))
	b0 = bZ & 255
	if uint32(b0) < 233 {
		b3 = b0
		goto P
	}
	switch bZ&255 + -253 {
	case 0:
		goto b9
	case 1:
		goto ca
	default:
		b1 = b0
	}
cb:
	if b1 != 237 {
		b2 = b1
		goto cc
	}
	mq = *(*int32)(unsafe.Add(a, uint32(ar)))
	mr = *(*int32)(unsafe.Add(a, uint32(mq+76)))
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(mr+k))))
	b2 = ms
cc:
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+uint32(_consts[24]))))
	if f0 != 0 {
		b4 = f0
		goto cd
	}
	b3 = b2
P:
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+uint32(_consts[22]))))
	b4 = mt
cd:
	b5 = b + 24
	f1 = b + 28
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	if f2 <= O {
		goto ce
	}
	mu = *(*int32)(unsafe.Add(a, uint32(b5)))
	cd = mu
cf:
	if cd <= O {
		goto cg
	}
	gf = b + 40
	gg = b + 36
	ay = cd
ch:
	if 1 <= ay {
		goto ci
	}
	x = -1
Q:
	if x < 0 {
		cm = 0
		goto cj
	}
	mE = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	cm = x - mE + 2
cj:
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	gy = k * mF
	*(*uint8)(unsafe.Add(a, uint32(fV+gy))) = uint8(cm)
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32(gz) < 3 {
		aA = gz
		goto ck
	}
	cn = 2
	gA = cm
cl:
	gB = 1
	gC = int32(uint32(gA) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(f+gy+cn+gB))) = uint8(gC)
	gD = cn + gB
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32(gD) < uint32(gE) {
		cn = gD
		gA = gC
		goto cl
	}
	aA = gE
ck:
	co = int32(*(*uint16)(unsafe.Add(a, uint32(fX))))
	cp = co & 255
	if uint32(cp) < 233 {
		cs = cp
		goto R
	}
	switch co&255 + -253 {
	case 0:
		goto cm
	case 1:
		goto cn
	default:
		cq = cp
	}
co:
	if cq != 237 {
		cr = cq
		goto cp
	}
	mM = *(*int32)(unsafe.Add(a, uint32(ar)))
	mN = *(*int32)(unsafe.Add(a, uint32(mM+76)))
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(mN+k))))
	cr = mO
cp:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+uint32(_consts[24]))))
	if gH != 0 {
		gI = gH
		goto cq
	}
	cs = cr
R:
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+uint32(_consts[22]))))
	gI = mP
cq:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(gI&255)+uint32(_consts[25]))))
	mQ = *(*int32)(unsafe.Add(a, uint32(l0+120)))
	if mQ <= k {
		goto cr
	}
	mR = 0
	*(*uint8)(unsafe.Add(a, uint32(aq+k*aA))) = uint8(mR)
	cu = as
S:
	if ct == 0 {
		goto cs
	}
	gK = 1
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aC = gK
	gL = mU
	cv = k + gK
ct:
	gM = aC + k
	gN = 0
	*(*uint8)(unsafe.Add(a, uint32(aq+gM*(gL&255)))) = uint8(gN)
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(fV+gM*gO))) = uint8(gN)
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32(gP) < 3 {
		gT = gP
		goto cu
	}
	cw = 2
cv:
	gQ = 1
	mV = 0
	*(*uint8)(unsafe.Add(a, uint32(f+cv*gO+cw+gQ))) = uint8(mV)
	gR = cw + gQ
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32(gR) < uint32(gS) {
		cw = gR
		goto cv
	}
	gT = gS
cu:
	gU = 1
	if base.B2i32(aC == ct) == 0 {
		aC = aC + gU
		gL = gT
		cv = cv + gU
		goto ct
	}
cs:
	gV = k + ct + 1
	if gV < ap {
		k = gV
		as = cu
		goto b8
	}
b7:
	gW = *(*int32)(unsafe.Add(a, uint32(l0+120)))
	if ap <= gW {
		goto cw
	}
	gX = l0 + 128
	t = l0 + 112
	aD = l0 + 100
	B = gW
cx:
	gY = B << 1
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(gX+gY))))
	aF = int32(uint32(aE) >> 8)
	aG = aE & 255
	if 232 < uint32(aG) {
		goto cy
	}
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[22]))))
	g2 = mW
cz:
	aH = g2
	aI = aF
T:
	if aH&255 == 67 {
		goto cA
	}
	hb = aH
	hc = 0
	hd = aE
	he = aF
	hf = aI
	cC = aG
	aO = B
cB:
	hg = 255
	hh = hd & hg
	if uint32(hh) < 233 {
		cF = cC
		goto U
	}
	switch hh + -253 {
	case 0:
		goto cC
	case 1:
		goto cD
	default:
		cD = cC
	}
cE:
	if cD != 237 {
		cE = cD
		goto cF
	}
	nq = *(*int32)(unsafe.Add(a, uint32(t)))
	nr = *(*int32)(unsafe.Add(a, uint32(nq+76)))
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(nr+aO))))
	cE = ns
cF:
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+uint32(_consts[24]))))
	if hj != 0 {
		hk = hj
		goto cG
	}
	cF = cE
U:
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+uint32(_consts[22]))))
	hk = nt
cG:
	cG = hc | hf&hg
	hl = 255
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(hk&hl)+uint32(_consts[25]))))
	R = aO + nu + 1
	switch hb&hl + -68 {
	case 0, 37:
		goto cH
	default:
	case 6, 7:
		goto cI
	case 8, 31, 32, 33, 34:
		goto cJ
	}
q:
	if R < ap {
		B = R
		goto cx
	}
cw:
	hF = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	cT = hF + 16
	nK = *(*int32)(unsafe.Add(a, uint32(hF+8)))
	hG = cT + nK
	if uint32(hG) <= uint32(cT) {
		goto cK
	}
	hH = l0 + 112
	aS = cT
cL:
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if nL&64 == 0 {
		aT = aS
		goto cM
	}
	hI = aS
cN:
	cU = hI + 1
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	if nM&64 != 0 {
		hI = cU
		goto cN
	}
	aT = cU
cM:
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(aT+1))))
	if nN&64 == 0 {
		hK = aT
		goto cO
	}
	cV = aT
cP:
	hJ = cV + 1
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(cV+2))))
	if nO&64 != 0 {
		cV = hJ
		goto cP
	}
	hK = hJ
cO:
	cW = hK + 2
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	hM = hL & 63
	if hL&64 == 0 {
		aU = cW
		S = hM
		goto cQ
	}
	hN = cW
	hO = hM
cR:
	cX = hN + 1
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	hQ = hO<<6 | hP&63
	if hP&64 != 0 {
		hN = cX
		hO = hQ
		goto cR
	}
	aU = cX
	S = hQ
cQ:
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(aU+1))))
	if nP&64 == 0 {
		hS = aU
		goto cS
	}
	cY = aU
cT:
	hR = cY + 1
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(cY+2))))
	if nQ&64 != 0 {
		cY = hR
		goto cT
	}
	hS = hR
cS:
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(l0+128+S<<1))))
	c0 = cZ & 255
	if uint32(c0) < 233 {
		c3 = c0
		goto V
	}
	switch cZ&255 + -253 {
	case 0:
		goto cU
	case 1:
		goto cV
	default:
		c1 = c0
	}
cW:
	if c1 != 237 {
		c2 = c1
		goto cX
	}
	nX = *(*int32)(unsafe.Add(a, uint32(hH)))
	nY = *(*int32)(unsafe.Add(a, uint32(nX+76)))
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(nY+S))))
	c2 = nZ
cX:
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+uint32(_consts[24]))))
	if hV != 0 {
		c4 = hV
		goto cY
	}
	c3 = c2
V:
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+uint32(_consts[22]))))
	c4 = n0
cY:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	c5 = S * aV
	hW = f + 2 + c5
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(hW))))
	if uint32(aV) < 3 {
		da = c6
		goto W
	}
	hX = aV + -2
	hY = 3
	hZ = hX & hY
	if uint32((aV+-3)&255) < uint32(hY) {
		h5 = c6
		h6 = hW
		h7 = 2
		goto cZ
	}
	h0 = f + c5
	h1 = c6
	E = 32
	aW = 0
c0:
	aX = h0 + aW
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(aX+6))))
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(aX+5))))
	h2 = 4
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(aX+h2))))
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(aX+3))))
	c7 = int32(int64(n1<<(uint(E)%32)) | int64(int32(int64(n2<<(uint(E+-8)%32))|int64(int32(int64(n3<<(uint(E+-16)%32))|int64(int32(int64(n4<<(uint(E+-24)%32))|int64(h1))))))))
	h3 = aW + h2
	if hX&-4 != h3 {
		h1 = c7
		E = E + 32
		aW = h3
		goto c0
	}
	if hZ == 0 {
		da = c7
		goto W
	}
	h4 = aW + 6
	h5 = c7
	h6 = h4 + h0
	h7 = h4
cZ:
	c8 = h7<<3 + -8
	h8 = h5
	c9 = h6 + 1
	h9 = hZ
c1:
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	ia = int32(int64(n5<<(uint(c8)%32)) | int64(h8))
	ib = h9 + -1
	if ib != 0 {
		c8 = c8 + 8
		h8 = ia
		c9 = c9 + 1
		h9 = ib
		goto c1
	}
	da = ia
W:
	ic = hS + 2
	if da == 0 {
		goto X
	}
	if c4&255 == 66 {
		goto X
	}
	*(*uint8)(unsafe.Add(a, uint32(f+1+c5))) = uint8(c4)
X:
	if uint32(ic) < uint32(hG) {
		aS = ic
		goto cL
	}
cK:
	n6 = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	*(*int32)(unsafe.Add(a, uint32(n6+68))) = f
	goto H
b9:
	mn = *(*int32)(unsafe.Add(a, uint32(ar)))
	fZ = *(*int32)(unsafe.Add(a, uint32(mn+68)))
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(fZ))))
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(fZ+k*mo+1))))
	b1 = mp
	goto cb
ca:
	mk = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = 8
	ml = *(*int32)(unsafe.Add(a, uint32(mk+int32(uint32(bZ)>>(uint(fY)%32))<<2+fY)))
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(ml+16))))
	b3 = mm
	goto P
cg:
	mD = *(*int32)(unsafe.Add(a, uint32(b+32)))
	x = mD
	goto Q
Y:
	x = gx
	goto Q
ce:
	b6 = b + 40
	mv = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b+44)))
	f3 = b + 36
	at = f2
	s = mv
c2:
	if uint32(b7) <= uint32(s) {
		gx = -1
		goto Y
	}
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	switch int32(uint32(mw)>>3)&15 + -11 {
	case 0:
		au = 1
		goto r
	case 1:
		goto c3
	case 2, 3:
		goto c4
	default:
	}
	au = 0
r:
	mx = *(*int32)(unsafe.Add(a, uint32(f3)))
	gc = mx + au
	*(*int32)(unsafe.Add(a, uint32(f3))) = gc
	my = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*int32)(unsafe.Add(a, uint32(b5))) = at
	if uint32(my) < 248 {
		goto c5
	}
	gd = -1
c6:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = gd
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ge = 1
	av = s + ge
	*(*int32)(unsafe.Add(a, uint32(b6))) = av
	cb = mz<<(uint(ge)%32)&14 + at + 2
	*(*int32)(unsafe.Add(a, uint32(f1))) = cb
	if uint32(b7) <= uint32(av) {
		cc = av
		goto Z
	}
	aw = av
c7:
	mA = int32(*(*int8)(unsafe.Add(a, uint32(aw))))
	if mA <= -1 {
		cc = aw
		goto Z
	}
	ax = aw + 1
	*(*int32)(unsafe.Add(a, uint32(b6))) = ax
	if uint32(ax) < uint32(b7) {
		aw = ax
		goto c7
	}
	cc = ax
Z:
	if cb <= O {
		at = cb
		s = cc
		goto c2
	}
	cd = at
	goto cf
c3:
	au = 2
	goto r
c4:
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(s+1))))
	f5 = f4 & 63
	if f4&64 == 0 {
		ca = f5
		goto c8
	}
	b8 = 6
	b9 = s + 2
	f6 = f5
c9:
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	f8 = int32(int64(f7&63<<(uint(b8)%32)) | int64(f6))
	if f7&64 != 0 {
		b8 = b8 + 6
		b9 = b9 + 1
		f6 = f8
		goto c9
	}
	ca = f8
c8:
	f9 = 1
	ga = int32(uint32(ca) >> (uint(f9) % 32))
	if ca&f9 != 0 {
		goto da
	}
	gb = ga
db:
	au = gb
	goto r
da:
	gb = 0 - ga
	goto db
c5:
	gd = gc
	goto c6
dc:
	gx = cl
	goto Y
ci:
	gh = *(*int32)(unsafe.Add(a, uint32(gf)))
	P = gh + 1
	ce = gh + -2
dd:
	gi = P + -2
	*(*int32)(unsafe.Add(a, uint32(gf))) = gi
	cf = -1
	gj = P + cf
	gk = int32(*(*int8)(unsafe.Add(a, uint32(gi))))
	if cf < gk {
		P = gj
		ce = ce + cf
		goto dd
	}
	switch int32(uint32(gk)>>3)&15 + -11 {
	case 0:
		az = -1
		goto s
	case 1:
		goto de
	case 2, 3:
		goto df
	default:
	}
	az = 0
s:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = ay
	mB = *(*int32)(unsafe.Add(a, uint32(gg)))
	gu = mB + az
	*(*int32)(unsafe.Add(a, uint32(gg))) = gu
	cj = ce
dg:
	gv = int32(*(*int8)(unsafe.Add(a, uint32(cj))))
	gw = -1
	if gw < gv {
		cj = cj + gw
		goto dg
	}
	ck = ay - gv<<1&14 + -2
	*(*int32)(unsafe.Add(a, uint32(b5))) = ck
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(P+-3))))
	if uint32(mC) < 248 {
		goto dh
	}
	cl = -1
di:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = cl
	if O < ck {
		ay = ck
		goto ch
	}
	goto dc
de:
	az = -2
	goto s
df:
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(gj))))
	gm = gl & 63
	if gl&64 == 0 {
		ci = gm
		goto dj
	}
	cg = P
	gn = gm
	ch = 6
dk:
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	gq = int32(int64(gp&63<<(uint(ch)%32)) | int64(gn))
	if gp&64 != 0 {
		cg = cg + 1
		gn = gq
		ch = ch + 6
		goto dk
	}
	ci = gq
dj:
	gr = 1
	gs = int32(uint32(ci) >> (uint(gr) % 32))
	if ci&gr != 0 {
		goto dl
	}
	gt = 0 - gs
dm:
	az = gt
	goto s
dl:
	gt = gs
	goto dm
dh:
	cl = gu
	goto di
cm:
	mJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	gG = *(*int32)(unsafe.Add(a, uint32(mJ+68)))
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(gG))))
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(gG+k*mK+1))))
	cq = mL
	goto co
cn:
	mG = *(*int32)(unsafe.Add(a, uint32(fW)))
	gF = 8
	mH = *(*int32)(unsafe.Add(a, uint32(mG+int32(uint32(co)>>(uint(gF)%32))<<2+gF)))
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(mH+16))))
	cs = mI
	goto R
cr:
	aB = b4 & 255
	if 28 < uint32(aB) {
		goto dn
	}
	if int32(1)<<(uint(aB)%32)&268436992 != 0 {
		goto aa
	}
dn:
	if aB == 128 {
		goto aa
	}
	if aB != 66 {
		goto do
	}
aa:
	mS = 0
	*(*uint8)(unsafe.Add(a, uint32(aq+k*aA))) = uint8(mS)
	cu = as
	goto S
do:
	gJ = aq + k*aA
	if x == as {
		goto ab
	}
	if x < 0 {
		goto ab
	}
	*(*uint8)(unsafe.Add(a, uint32(gJ))) = uint8(b4)
dp:
	cu = x
	goto S
ab:
	mT = 0
	*(*uint8)(unsafe.Add(a, uint32(gJ))) = uint8(mT)
	goto dp
cy:
	switch aE&255 + -253 {
	case 0:
		goto dq
	case 1:
		goto dr
	default:
		cx = aG
	}
ds:
	if cx != 237 {
		cy = cx
		goto dt
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(t)))
	m5 = *(*int32)(unsafe.Add(a, uint32(m4+76)))
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(m5+B))))
	cy = m6
dt:
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+uint32(_consts[24]))))
	if g1 != 0 {
		aH = g1
		aI = aF
		goto T
	}
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+uint32(_consts[22]))))
	g2 = m7
	goto cz
dq:
	m1 = *(*int32)(unsafe.Add(a, uint32(t)))
	g0 = *(*int32)(unsafe.Add(a, uint32(m1+68)))
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(g0))))
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(g0+B*m2+1))))
	cx = m3
	goto ds
dr:
	mX = *(*int32)(unsafe.Add(a, uint32(aD)))
	gZ = *(*int32)(unsafe.Add(a, uint32(mX+aF<<2+8)))
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(gZ+17))))
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(gZ+16))))
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(mZ)+uint32(_consts[22]))))
	aH = m0
	aI = mY
	goto T
cA:
	cz = l0 + 130 + gY
	Q = B + 1
	g3 = aI
	g4 = 0
du:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(cz))))
	aK = int32(uint32(aJ) >> 8)
	aL = aJ & 255
	if 232 < uint32(aL) {
		goto dv
	}
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[22]))))
	g8 = m8
dw:
	aM = g8
	aN = aK
ac:
	g9 = 255
	ha = g4<<8 | g3&g9
	if aM&g9 == 67 {
		cz = cz + 2
		Q = Q + 1
		g3 = aN
		g4 = ha
		goto du
	}
	hb = aM
	hc = ha << 8
	hd = aJ
	he = aK
	hf = aN
	cC = aL
	aO = Q + 0
	goto cB
dv:
	switch aJ&255 + -253 {
	case 0:
		goto dx
	case 1:
		goto dy
	default:
		cA = aL
	}
dz:
	if cA != 237 {
		cB = cA
		goto dA
	}
	ng = *(*int32)(unsafe.Add(a, uint32(t)))
	nh = *(*int32)(unsafe.Add(a, uint32(ng+76)))
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(nh+Q))))
	cB = ni
dA:
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+uint32(_consts[24]))))
	if g7 != 0 {
		aM = g7
		aN = aK
		goto ac
	}
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+uint32(_consts[22]))))
	g8 = nj
	goto dw
dx:
	nd = *(*int32)(unsafe.Add(a, uint32(t)))
	g6 = *(*int32)(unsafe.Add(a, uint32(nd+68)))
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(g6))))
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(g6+Q*ne+1))))
	cA = nf
	goto dz
dy:
	m9 = *(*int32)(unsafe.Add(a, uint32(aD)))
	g5 = *(*int32)(unsafe.Add(a, uint32(m9+aK<<2+8)))
	na = int32(*(*uint8)(unsafe.Add(a, uint32(g5+17))))
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(g5+16))))
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(nb)+uint32(_consts[22]))))
	aM = nc
	aN = na
	goto ac
cC:
	nn = *(*int32)(unsafe.Add(a, uint32(t)))
	hi = *(*int32)(unsafe.Add(a, uint32(nn+68)))
	no = int32(*(*uint8)(unsafe.Add(a, uint32(hi))))
	np = int32(*(*uint8)(unsafe.Add(a, uint32(hi+aO*no+1))))
	cD = np
	goto cE
cD:
	nk = *(*int32)(unsafe.Add(a, uint32(aD)))
	nl = *(*int32)(unsafe.Add(a, uint32(nk+he<<2+8)))
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(nl+16))))
	cF = nm
	goto U
t:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	cH = C * aP
	hm = f + 2 + cH
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(hm))))
	if uint32(aP) < 3 {
		cM = cI
		goto ad
	}
	hn = aP + -2
	ho = 3
	hp = hn & ho
	if uint32((aP+-3)&255) < uint32(ho) {
		hv = hm
		hw = cI
		hx = 2
		goto dB
	}
	hq = f + cH
	D = 32
	hr = cI
	aQ = 0
dC:
	aR = hq + aQ
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(aR+6))))
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(aR+5))))
	hs = 4
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(aR+hs))))
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(aR+3))))
	cJ = int32(int64(nv<<(uint(D)%32)) | int64(int32(int64(nw<<(uint(D+-8)%32))|int64(int32(int64(nx<<(uint(D+-16)%32))|int64(int32(int64(ny<<(uint(D+-24)%32))|int64(hr))))))))
	ht = aQ + hs
	if hn&-4 != ht {
		D = D + 32
		hr = cJ
		aQ = ht
		goto dC
	}
	if hp == 0 {
		cM = cJ
		goto ad
	}
	hu = aQ + 6
	hv = hu + hq
	hw = cJ
	hx = hu
dB:
	cK = hv + 1
	hy = hp
	cL = hx<<3 + -8
	hz = hw
dD:
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	hA = int32(int64(nz<<(uint(cL)%32)) | int64(hz))
	hB = hy + -1
	if hB != 0 {
		cK = cK + 1
		hy = hB
		cL = cL + 8
		hz = hA
		goto dD
	}
	cM = hA
ad:
	if cM == 0 {
		goto q
	}
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(gX+C<<1))))
	cO = cN & 255
	if uint32(cO) < 233 {
		cR = cO
		goto ae
	}
	switch cN&255 + -253 {
	case 0:
		goto dE
	case 1:
		goto dF
	default:
		cP = cO
	}
dG:
	if cP != 237 {
		cQ = cP
		goto dH
	}
	nG = *(*int32)(unsafe.Add(a, uint32(t)))
	nH = *(*int32)(unsafe.Add(a, uint32(nG+76)))
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(nH+C))))
	cQ = nI
dH:
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+uint32(_consts[24]))))
	if hE != 0 {
		cS = hE
		goto dI
	}
	cR = cQ
ae:
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+uint32(_consts[22]))))
	cS = nJ
dI:
	if cS&255 == 28 {
		goto q
	}
	*(*uint8)(unsafe.Add(a, uint32(f+1+cH))) = uint8(cS)
	goto q
cI:
	C = R - cG
	goto t
cH:
	C = cG + R + 1
	goto t
cJ:
	C = R + cG
	goto t
dE:
	nD = *(*int32)(unsafe.Add(a, uint32(t)))
	hD = *(*int32)(unsafe.Add(a, uint32(nD+68)))
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(hD))))
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(hD+C*nE+1))))
	cP = nF
	goto dG
dF:
	nA = *(*int32)(unsafe.Add(a, uint32(aD)))
	hC = 8
	nB = *(*int32)(unsafe.Add(a, uint32(nA+int32(uint32(cN)>>(uint(hC)%32))<<2+hC)))
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(nB+16))))
	cR = nC
	goto ae
cU:
	nU = *(*int32)(unsafe.Add(a, uint32(hH)))
	hU = *(*int32)(unsafe.Add(a, uint32(nU+68)))
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(hU))))
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(hU+S*nV+1))))
	c1 = nW
	goto cW
cV:
	nR = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	hT = 8
	nS = *(*int32)(unsafe.Add(a, uint32(nR+int32(uint32(cZ)>>(uint(hT)%32))<<2+hT)))
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(nS+16))))
	c3 = nT
	goto V
bn:
	dc = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if dc < 1 {
		goto c
	}
	if dc == 0 {
		goto c
	}
	base.MemoryFill(m, db, ae, dc)
	goto c
ao:
	ss = *(*int32)(unsafe.Add(a, _consts[0]))
	st = Fn1132(m, ss)
	a = m.M
	w = -1
	goto b
al:
	sq = *(*int32)(unsafe.Add(a, _consts[0]))
	sr = Fn1132(m, sq)
	a = m.M
	w = -1
	goto b
as:
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(c+31))))
	d = -1
	pd = ip & (a3 ^ d)
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(pd)
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(c+30))))
	pe = iq & (a4 ^ d)
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(pe)
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(c+29))))
	pf = ir & (a5 ^ d)
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(pf)
	is = int32(*(*uint8)(unsafe.Add(a, uint32(c+28))))
	pg = is & (a6 ^ d)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(pg)
	it = int32(*(*uint8)(unsafe.Add(a, uint32(c+27))))
	ph = it & (a7 ^ d)
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(ph)
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(c+26))))
	pi = iu & (a8 ^ d)
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(pi)
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(c+25))))
	pj = iv & (a9 ^ d)
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(pj)
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(c+24))))
	pk = iw & (ba ^ d)
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(pk)
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(c+23))))
	pl = ix & (bb ^ d)
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(pl)
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(c+22))))
	pm = iy & (bc ^ d)
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(pm)
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(c+21))))
	pn = iz & (bd ^ d)
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(pn)
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(c+20))))
	po = iA & (be ^ d)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(po)
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(c+19))))
	pp = iB & (bf ^ d)
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(pp)
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(c+18))))
	pq = iC & (bg ^ d)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(pq)
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(c+17))))
	pr = iD & (bh ^ d)
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(pr)
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	ps = iE & (bi ^ d)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ps)
	T = bd & (iz ^ d)
	U = bc & (iy ^ d)
	di = bg & (iC ^ d)
	dj = bh & (iD ^ d)
	dk = bi & (iE ^ d)
	dl = bf & (iB ^ d)
	dm = be & (iA ^ d)
	dn = bb & (ix ^ d)
	do = ba & (iw ^ d)
	dp = a9 & (iv ^ d)
	dq = a8 & (iu ^ d)
	dr = a7 & (it ^ d)
	ds = a6 & (is ^ d)
	dt = a5 & (ir ^ d)
	du = a4 & (iq ^ d)
	dv = a3 & (ip ^ d)
	goto at
aw:
	switch bj&255 + -253 {
	case 0:
		goto dJ
	case 1:
		goto dK
	default:
		dx = dw
	}
dL:
	if dx != 237 {
		dy = dx
		goto dM
	}
	pR = *(*int32)(unsafe.Add(a, uint32(y)))
	pS = *(*int32)(unsafe.Add(a, uint32(pR+76)))
	pT = int32(*(*uint8)(unsafe.Add(a, uint32(pS+l))))
	dy = pT
dM:
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(dy)+uint32(_consts[24]))))
	if iJ != 0 {
		bl = iJ
		bm = bk
		goto n
	}
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(dy)+uint32(_consts[22]))))
	bl = pU
	bm = bk
	goto n
dJ:
	pO = *(*int32)(unsafe.Add(a, uint32(y)))
	iI = *(*int32)(unsafe.Add(a, uint32(pO+68)))
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(iI))))
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(iI+l*pP+1))))
	dx = pQ
	goto dL
dK:
	pK = *(*int32)(unsafe.Add(a, uint32(iG)))
	iH = *(*int32)(unsafe.Add(a, uint32(pK+bk<<2+8)))
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(iH+17))))
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(iH+16))))
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(pM)+uint32(_consts[22]))))
	bl = pN
	bm = pL
	goto n
ax:
	pW = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[26]))))
	iK = pW
	goto ay
az:
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(bo+dz+16))))
	if iO&dA != iO {
		goto h
	}
	dB = bj
	goto aA
aD:
	iW = *(*int32)(unsafe.Add(a, uint32(dE+32)))
	if iW == 0 {
		bp = dE
		goto u
	}
	iX = iW + l
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(iX))))
	p9 = p8 | iV
	*(*uint8)(unsafe.Add(a, uint32(iX))) = uint8(p9)
	qa = *(*int32)(unsafe.Add(a, uint32(y)))
	bp = qa
	goto u
aG:
	ql = *(*int32)(unsafe.Add(a, uint32(y)))
	i6 = *(*int32)(unsafe.Add(a, uint32(ql+68)))
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(i6))))
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(i6+l*qm+1))))
	dJ = qn
	goto aI
aH:
	qi = *(*int32)(unsafe.Add(a, uint32(iG)))
	i5 = 8
	qj = *(*int32)(unsafe.Add(a, uint32(qi+int32(uint32(dH)>>(uint(i5)%32))<<2+i5)))
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(qj+16))))
	dL = qk
	goto v
x:
	dO = jb + p<<1
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	if qx != 253 {
		goto af
	}
	jh = *(*int32)(unsafe.Add(a, uint32(V+68)))
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(jh))))
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(jh+p*qy+1))))
	*(*uint8)(unsafe.Add(a, uint32(dO))) = uint8(ji)
	qz = int32(*(*uint8)(unsafe.Add(a, uint32(ji)+uint32(_consts[25]))))
	if qz == 0 {
		goto af
	}
	qA = 9
	*(*uint16)(unsafe.Add(a, uint32(dO+2))) = uint16(qA)
af:
	jj = *(*int32)(unsafe.Add(a, uint32(V+68)))
	qB = int32(*(*uint8)(unsafe.Add(a, uint32(jj))))
	jk = jj + p*qB + 1
	qC = int32(*(*uint8)(unsafe.Add(a, uint32(jk))))
	if qC != 237 {
		goto j
	}
	qD = *(*int32)(unsafe.Add(a, uint32(V+76)))
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(qD+p))))
	*(*uint8)(unsafe.Add(a, uint32(jk))) = uint8(qE)
	goto j
aM:
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(V+21))))
	if jg&dN != jg {
		goto j
	}
	goto x
aN:
	qI = *(*int32)(unsafe.Add(a, uint32(bq)))
	jm = *(*int32)(unsafe.Add(a, uint32(qI+68)))
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(jm))))
	qK = int32(*(*uint8)(unsafe.Add(a, uint32(jm+p*qJ+1))))
	dR = qK
	goto aP
aO:
	qF = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	jl = 8
	qG = *(*int32)(unsafe.Add(a, uint32(qF+int32(uint32(dP)>>(uint(jl)%32))<<2+jl)))
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(qG+16))))
	dT = qH
	goto y
aT:
	qT = *(*int32)(unsafe.Add(a, uint32(z)))
	js = *(*int32)(unsafe.Add(a, uint32(qT+68)))
	qU = int32(*(*uint8)(unsafe.Add(a, uint32(js))))
	qV = int32(*(*uint8)(unsafe.Add(a, uint32(js+n*qU+1))))
	dV = qV
	goto aV
aU:
	qQ = *(*int32)(unsafe.Add(a, uint32(dU)))
	qR = *(*int32)(unsafe.Add(a, uint32(qQ+jr<<2+8)))
	qS = int32(*(*uint8)(unsafe.Add(a, uint32(qR+16))))
	dX = qS
	goto A
d:
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[22]))))
	d5 = rp
	goto B
aZ:
	br = *(*int32)(unsafe.Add(a, uint32(z)))
	jz = *(*int32)(unsafe.Add(a, uint32(br+80)))
	if jz == 0 {
		goto dN
	}
	jA = jz + n
	q9 = int32(*(*uint8)(unsafe.Add(a, uint32(jA))))
	jB = q9 & (dM ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(jA))) = uint8(jB)
	if jB&255 != 0 {
		goto k
	}
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	d0 = ra
dO:
	if d0&255 != 253 {
		jF = W
		jG = d0
		goto dP
	}
	jD = *(*int32)(unsafe.Add(a, uint32(br+68)))
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(jD))))
	jE = jD + n*rb + 1
	rc = int32(*(*uint8)(unsafe.Add(a, uint32(jE))))
	jF = jE
	jG = rc
dP:
	if jG&255 != 237 {
		goto k
	}
	rd = *(*int32)(unsafe.Add(a, uint32(br+76)))
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(rd+n))))
	*(*uint8)(unsafe.Add(a, uint32(jF))) = uint8(jH)
	re = int32(*(*uint8)(unsafe.Add(a, uint32(jH)+uint32(_consts[25]))))
	if re == 0 {
		goto k
	}
	rf = 9
	*(*uint16)(unsafe.Add(a, uint32(W+2))) = uint16(rf)
k:
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	d2 = d1 & 255
	if uint32(d2) < 233 {
		G = d2
		goto d
	}
	switch d1&255 + -253 {
	case 0:
		goto dQ
	case 1:
		goto dR
	default:
		d3 = d2
	}
dS:
	if d3 != 237 {
		d4 = d3
		goto dT
	}
	rm = *(*int32)(unsafe.Add(a, uint32(z)))
	rn = *(*int32)(unsafe.Add(a, uint32(rm+76)))
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(rn+n))))
	d4 = ro
dT:
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(d4)+uint32(_consts[24]))))
	if jK != 0 {
		d5 = jK
		goto B
	}
	G = d4
	goto d
a0:
	q3 = *(*int32)(unsafe.Add(a, uint32(z)))
	jx = *(*int32)(unsafe.Add(a, uint32(q3+68)))
	q4 = int32(*(*uint8)(unsafe.Add(a, uint32(jx))))
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(jx+n*q4+1))))
	dY = q5
	goto a2
a1:
	q0 = *(*int32)(unsafe.Add(a, uint32(dU)))
	q1 = *(*int32)(unsafe.Add(a, uint32(q0+jr<<2+8)))
	q2 = int32(*(*uint8)(unsafe.Add(a, uint32(q1+16))))
	G = q2
	goto d
dN:
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(br+22))))
	if jC&dM != jC {
		goto k
	}
	d0 = X
	goto dO
dQ:
	rj = *(*int32)(unsafe.Add(a, uint32(z)))
	jJ = *(*int32)(unsafe.Add(a, uint32(rj+68)))
	rk = int32(*(*uint8)(unsafe.Add(a, uint32(jJ))))
	rl = int32(*(*uint8)(unsafe.Add(a, uint32(jJ+n*rk+1))))
	d3 = rl
	goto dS
dR:
	rg = *(*int32)(unsafe.Add(a, uint32(dU)))
	jI = 8
	rh = *(*int32)(unsafe.Add(a, uint32(rg+int32(uint32(d1)>>(uint(jI)%32))<<2+jI)))
	ri = int32(*(*uint8)(unsafe.Add(a, uint32(rh+16))))
	G = ri
	goto d
a6:
	rE = *(*int32)(unsafe.Add(a, uint32(Z)))
	jV = *(*int32)(unsafe.Add(a, uint32(rE+68)))
	rF = int32(*(*uint8)(unsafe.Add(a, uint32(jV))))
	rG = int32(*(*uint8)(unsafe.Add(a, uint32(jV+q*rF+1))))
	d8 = rG
	goto a8
a7:
	rB = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	jU = 8
	rC = *(*int32)(unsafe.Add(a, uint32(rB+int32(uint32(d6)>>(uint(jU)%32))<<2+jU)))
	rD = int32(*(*uint8)(unsafe.Add(a, uint32(rC+16))))
	ea = rD
	goto E
bc:
	rP = *(*int32)(unsafe.Add(a, uint32(v)))
	j1 = *(*int32)(unsafe.Add(a, uint32(rP+68)))
	rQ = int32(*(*uint8)(unsafe.Add(a, uint32(j1))))
	rR = int32(*(*uint8)(unsafe.Add(a, uint32(j1+o*rQ+1))))
	ec = rR
	goto be
bd:
	rM = *(*int32)(unsafe.Add(a, uint32(eb)))
	rN = *(*int32)(unsafe.Add(a, uint32(rM+j0<<2+8)))
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(rN+16))))
	ee = rO
	goto F
e:
	sn = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[22]))))
	en = sn
	goto G
bi:
	j8 = *(*int32)(unsafe.Add(a, uint32(v)))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8+80)))
	if j9 == 0 {
		eh = j8
		ei = aa
		goto dU
	}
	ka = j9 + o
	r5 = int32(*(*uint8)(unsafe.Add(a, uint32(ka))))
	r6 = r5 | U
	*(*uint8)(unsafe.Add(a, uint32(ka))) = uint8(r6)
	r7 = *(*int32)(unsafe.Add(a, uint32(v)))
	r8 = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	eh = r7
	ei = r8
dU:
	if ei&255 != 253 {
		kd = bs
		bt = ei
		goto dV
	}
	kb = *(*int32)(unsafe.Add(a, uint32(eh+68)))
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(kb))))
	kc = kb + o*r9 + 1
	sa = int32(*(*uint8)(unsafe.Add(a, uint32(kc))))
	kd = kc
	bt = sa
dV:
	ke = bt & 255
	if ke == 237 {
		goto dW
	}
	if uint32((bt+23)&255) < 21 {
		kf = bt
		goto dX
	}
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(ke)+uint32(_consts[22]))))
	kf = sb
dX:
	sc = *(*int32)(unsafe.Add(a, uint32(eh+76)))
	*(*uint8)(unsafe.Add(a, uint32(sc+o))) = uint8(kf)
	sd = 237
	*(*uint8)(unsafe.Add(a, uint32(kd))) = uint8(sd)
dW:
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(bs))))
	ek = ej & 255
	if uint32(ek) < 233 {
		H = ek
		goto e
	}
	switch ej&255 + -253 {
	case 0:
		goto dY
	case 1:
		goto dZ
	default:
		el = ek
	}
d0:
	if el != 237 {
		em = el
		goto d1
	}
	sk = *(*int32)(unsafe.Add(a, uint32(v)))
	sl = *(*int32)(unsafe.Add(a, uint32(sk+76)))
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(sl+o))))
	em = sm
d1:
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(em)+uint32(_consts[24]))))
	if ki != 0 {
		en = ki
		goto G
	}
	H = em
	goto e
bj:
	rZ = *(*int32)(unsafe.Add(a, uint32(v)))
	j6 = *(*int32)(unsafe.Add(a, uint32(rZ+68)))
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(j6))))
	r1 = int32(*(*uint8)(unsafe.Add(a, uint32(j6+o*r0+1))))
	ef = r1
	goto bl
bk:
	rW = *(*int32)(unsafe.Add(a, uint32(eb)))
	rX = *(*int32)(unsafe.Add(a, uint32(rW+j0<<2+8)))
	rY = int32(*(*uint8)(unsafe.Add(a, uint32(rX+16))))
	H = rY
	goto e
dY:
	sh = *(*int32)(unsafe.Add(a, uint32(v)))
	kh = *(*int32)(unsafe.Add(a, uint32(sh+68)))
	si = int32(*(*uint8)(unsafe.Add(a, uint32(kh))))
	sj = int32(*(*uint8)(unsafe.Add(a, uint32(kh+o*si+1))))
	el = sj
	goto d0
dZ:
	se = *(*int32)(unsafe.Add(a, uint32(eb)))
	kg = 8
	sf = *(*int32)(unsafe.Add(a, uint32(se+int32(uint32(ej)>>(uint(kg)%32))<<2+kg)))
	sg = int32(*(*uint8)(unsafe.Add(a, uint32(sf+16))))
	H = sg
	goto e
}
func Fn4965(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var dH, lk, b, dI, ll, f, x, dJ, lm, az, dK, ln, lo, lp, lq, lr int32
	var bH, ls, lt, dL, lu, lv, bI, lw, lx, dM, ly, lz, y, lA, K, lB int32
	var lC, lD, lE, lF, lG, dN, lH, lI, lJ, dO, lK, lL, dP, bJ, aA, lM int32
	var dQ, bK, dR, lN, lO, dS, lP, lQ, bL, aB, dT, bM, dU, dV, dW, lR int32
	var lS, bN, dX, aC, lT, dY, bO, dZ, lU, lV, d0, lW, bP, lX, aD, bQ int32
	var lY, lZ, d1, d2, l2, bR, d3, l3, d4, aE, l4, l5, l6, l7, l8, l9 int32
	var aF, ma, d5, bS, d6, mb, mc, d7, md, me, mf, mg, mh, mi, j, d int32
	var bT, L, mj, d8, mk, d9, ml, ea, eb, mm, ec, N, ed, mn, mo, mp int32
	var mq, mr, ee, ef, eg, ms, mt, eh, O, ei, mu, aG, mv, ej, aH, ek int32
	var mw, mx, my, mz, mA, bU, el, P, bV, mB, mC, mD, mE, p, aI, em int32
	var en, mF, mG, aJ, mH, bW, eo, mI, mJ, ep, mK, eq, er, Q, es, mL int32
	var bX, mM, mN, mO, bY, et, eu, mP, ev, ew, R, ex, mQ, bZ, mR, mS int32
	var mT, b0, ey, b1, mU, mV, mW, mX, z, mY, S, mZ, m0, m1, m2, m3 int32
	var m4, ez, m5, m6, m7, eA, m8, m9, eB, aK, na, eC, b2, eD, nb, nc int32
	var eE, nd, ne, b3, nf, ng, nh, ni, nj, eF, nk, nl, aL, nm, nn, aM int32
	var o, eG, eH, eI, eJ, b4, eK, no, eL, np, b5, nq, aN, nr, eM, b6 int32
	var eN, ns, nt, eO, nu, aO, nv, eP, b7, eQ, nw, nx, eR, ny, eS, aP int32
	var eT, eU, eV, b8, eW, T, eX, nz, nA, nB, nC, nD, nE, b9, eY, eZ int32
	var nF, nG, nH, e0, ca, e1, aQ, nI, e2, cb, e3, nJ, nK, nL, e4, nM int32
	var nN, nO, nP, nQ, e5, nR, nS, nT, e6, nU, e7, nV, e8, nW, e9, nX int32
	var fa, nY, cc, A, nZ, U, n0, n1, n2, n3, n4, n5, fb, n6, n7, n8 int32
	var fc, n9, oa, fd, ob, oc, od, oe, of, og, fe, cd, V, oh, ff, oi int32
	var fg, oj, fh, fi, ok, fj, W, ol, fk, om, on, aR, oo, fl, ce, fm int32
	var op, oq, fn, or, fo, fp, X, fq, os, cf, ot, ou, ov, cg, fr, fs int32
	var ow, ch, ft, Y, fu, ox, ci, oy, oz, oA, cj, fv, fw, fx, oB, oC int32
	var fy, oD, fz, oE, fA, ck, cl, oF, oG, oH, oI, oJ, oK, aS, oL, aT int32
	var fB, oM, fC, cm, fD, oN, oO, fE, fF, oP, fG, fH, oQ, fI, oR, fJ int32
	var oS, oT, aU, oU, fK, cn, fL, oV, oW, fM, oX, aV, oY, fN, co, fO int32
	var oZ, o0, fP, o1, o2, o3, cp, fQ, o4, fR, o5, o6, g, o7, aW, o8 int32
	var fS, B, o9, Z, fT, fU, fV, fW, C, fX, fY, pa, pb, fZ, f0, cq int32
	var f1, f2, pc, pd, aa, f3, f4, D, pe, pf, pg, ph, pi, pj, pk, f5 int32
	var pl, pm, pn, po, f6, pp, pq, pr, cr, ps, pt, pu, pv, E, pw, ab int32
	var px, py, pz, pA, pB, pC, f7, pD, pE, pF, f8, pG, pH, f9, pI, cs int32
	var pJ, pK, pL, pM, F, pN, ac, pO, pP, pQ, pR, pS, pT, ga, pU, pV int32
	var pW, gb, pX, pY, gc, pZ, p0, p1, p2, p3, p4, p5, gd, p6, p7, p8 int32
	var ge, gf, p9, aX, qa, gg, ct, gh, qb, qc, gi, qd, aY, qe, gj, cu int32
	var gk, qf, qg, gl, qh, qi, gm, qj, qk, gn, ql, qm, qn, gp, gq, qo int32
	var aZ, qp, gr, cv, gs, qq, qr, gt, qs, a0, qt, gu, cw, gv, qu, qv int32
	var gw, qw, qx, gx, qy, qz, gy, qA, qB, qC, gz, gA, qD, a1, qE, gB int32
	var cx, gC, qF, qG, gD, qH, a2, qI, gE, cy, gF, qJ, qK, gG, qL, qM int32
	var gH, qN, qO, gI, qP, qQ, qR, gJ, gK, gL, qS, gM, cz, a3, gN, qT int32
	var gO, cA, cB, qU, qV, gP, qW, a4, qX, gQ, cC, gR, qY, qZ, gS, q0 int32
	var q1, gT, q2, q3, gU, q4, gV, q5, gW, gX, q6, gY, gZ, g0, q7, q8 int32
	var g1, g2, q9, a5, ra, g3, cD, g4, rb, rc, g5, rd, a6, re, g6, cE int32
	var g7, v, rf, l, g8, rg, cF, g9, ha, hb, hc, rh, ri, rj, rk, hd int32
	var rl, rm, cG, cH, he, hf, hg, rn, ro, rp, a7, hh, rq, a8, rr, hi int32
	var cI, hj, rs, rt, hk, ru, a9, rv, hl, cJ, hm, rw, rx, hn, ry, ho int32
	var rz, hp, hq, rA, rB, rC, hr, rD, rE, hs, ht, rF, hu, hv, hw, rG int32
	var rH, hx, hy, rI, ba, rJ, hz, cK, hA, rK, rL, hB, rM, bb, rN, hC int32
	var cL, hD, w, rO, n, hE, rP, cM, hF, hG, hH, hI, rQ, rR, rS, rT int32
	var hJ, rU, rV, cN, cO, hK, hL, hM, rW, rX, rY, bc, hN, rZ, bd, r0 int32
	var hO, cP, hP, r1, r2, hQ, r3, be, r4, hR, cQ, hS, r5, r6, hT, r7 int32
	var hU, r8, hV, hW, r9, sa, sb, hX, sc, sd, se, sf, hY, sg, sh, hZ int32
	var si, h0, bf, h1, sj, sk, cR, sl, sm, sn, so, sp, sq, h2, sr, ss int32
	var h3, bg, st, h4, cS, h5, su, sv, h6, sw, sx, sy, h7, bh, h8, sz int32
	var sA, cT, sB, sC, sD, sE, sF, sG, h9, sH, sI, ia, ib, ic, id, cU int32
	var ad, ie, ig, ih, sJ, ae, ii, cV, ij, sK, ik, sL, il, sM, cW, sN int32
	var cX, sO, sP, sQ, sR, sS, im, sT, sU, cY, sV, cZ, in, io, c0, ip int32
	var sW, sX, iq, sY, bi, sZ, bj, ir, is, it, iu, iv, c1, iw, s0, ix int32
	var h, s1, af, iy, iz, iA, iB, G, iC, iD, s2, s3, iE, iF, c2, iG int32
	var iH, s4, s5, ag, iI, iJ, q, iK, c3, s6, s7, s8, s9, ta, tb, iL int32
	var tc, td, te, tf, tg, th, ti, tj, tk, tl, tm, tn, bk, to, iM, r int32
	var iN, iO, tp, c4, iP, iQ, iR, tq, iS, iT, iU, iV, iW, c5, tr, ts int32
	var tt, tu, ah, tv, tw, tx, iX, iY, ai, iZ, ty, bl, tz, bm, i0, i1 int32
	var i2, i3, i4, c6, i5, tA, i6, i, tB, aj, i7, i8, i9, ja, H, jb int32
	var jc, tC, tD, jd, je, c7, jf, jg, tE, tF, ak, jh, ji, s, jj, c8 int32
	var tG, tH, tI, tJ, tK, tL, jk, tM, tN, tO, tP, tQ, tR, tS, tT, tU int32
	var tV, tW, tX, bn, tY, jl, t, jm, jn, tZ, c9, jo, jp, jq, t0, jr int32
	var js, jt, ju, jv, da, t1, t2, t3, t4, al, t5, t6, t7, jw, jx, am int32
	var jy, t8, t9, ua, jz, ub, jA, jB, uc, bo, ud, db, dc, jC, jD, ue int32
	var uf, jE, ug, jF, uh, bp, ui, jG, dd, jH, uj, uk, jI, ul, um, jJ int32
	var un, uo, de, up, uq, ur, us, I, ut, an, uu, uv, uw, ux, uy, uz int32
	var jK, uA, uB, uC, jL, uD, uE, jM, df, bq, uF, jN, dg, jO, uG, uH int32
	var jP, uI, uJ, dh, br, jQ, di, jR, jS, jT, uK, uL, dj, jU, bs, uM int32
	var jV, dk, jW, uN, uO, jX, uP, dl, uQ, bt, dm, uR, uS, jY, jZ, uT int32
	var dn, j0, uU, j1, bu, uV, uW, uX, uY, uZ, u0, bv, u1, j2, do, j3 int32
	var u2, u3, j4, u4, u5, u6, u7, u8, u9, k, e, dp, ao, va, j5, vb int32
	var j6, vc, j7, j8, vd, j9, ap, ka, ve, vf, vg, vh, vi, kb, kc, kd int32
	var vj, vk, ke, aq, kf, vl, bw, vm, kg, bx, kh, vn, vo, vp, vq, vr int32
	var dq, ki, ar, dr, vs, vt, vu, vv, u, by, kj, kk, vw, kl, vx, vy int32
	var vz, vA, bz, vB, ds, km, vC, vD, kn, vE, ko, kp, as, kq, vF, dt int32
	var vG, vH, vI, du, kr, ks, vJ, kt, ku, at, kv, vK, dv, vL, vM, vN int32
	var dw, kw, kx, vO, vP, ky, vQ, kz, vR, vS, vT, vU, vV, vW, bA, vX int32
	var vY, vZ, v0, v1, v2, v3, kA, v4, v5, kB, kC, v6, kD, kE, v7, bB int32
	var v8, dx, dy, kF, kG, v9, wa, kH, wb, kI, wc, bC, wd, kJ, dz, kK int32
	var we, wf, kL, wg, wh, kM, wi, wj, kN, wk, wl, kO, wm, kP, wn, wo int32
	var wp, wq, wr, ws, bD, wt, wu, kQ, wv, ww, wx, wy, kR, wz, wA, wB int32
	var wC, kS, wD, wE, wF, kT, kU, wG, bE, wH, kV, dA, kW, wI, wJ, kX int32
	var wK, bF, wL, kY, dB, kZ, wM, wN, k0, wO, wP, k1, wQ, wR, k2, au int32
	var k3, wS, dC, wT, wU, wV, wW, k4, k5, wX, wY, wZ, w0, w1, w2, k6 int32
	var w3, w4, J, k7, w5, w6, w7, w8, k8, w9, av, xa, xb, xc, xd, k9 int32
	var xe, aw, xf, la, xg, lb, xh, bG, xi, xj, xk, xl, xm, xn, xo, xp int32
	var lc, ld, ax, le, xq, dD, xr, xs, xt, dE, lf, lg, lh, ay, li, xu int32
	var dF, xv, xw, xx, dG, lj, c int32
	var xy, xz, xA, xB, xC, xD, xE, xF, xG, xH, xI, xJ, xK, xL, xM, xN int64
	var xO, xP, xQ, xR, xS, xT, xU, xV, xW, xX, xY, xZ, x0, x1, x2, x3 int64
	var x4, x5, x6, x7, x8, x9, ya, yb, yc, yd, ye, yf, yg, yh, yi, yj int64
	var yk, yl, ym, yn, yo, yp, yq, yr, ys, yt, yu, yv int64
	_, _, _, _, _, _, _ = lq, lu, pl, sn, sD, s8, tI
	dH = 0
	lk = m.G0
	b = lk - 608
	m.G0 = b
	dI = 16886299
	ll = m.G0
	f = ll - 112
	m.G0 = f
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	dJ = *(*int32)(unsafe.Add(a, uint32(x+788)))
	if uint32(dJ) <= uint32(f) {
		bH = dH
		goto F
	}
	if uint32(f) < uint32(dJ+-16384) {
		bH = dH
		goto F
	}
	lm = *(*int32)(unsafe.Add(a, uint32(x+792)))
	if uint32(f) < uint32(lm) {
		goto bk
	}
	az = x + 44
	dK = *(*int32)(unsafe.Add(a, uint32(az)))
	if dK != 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = 1
	ln = *(*int32)(unsafe.Add(a, uint32(x+784)))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = dI
	lo = base.I32_div_s(ln-f, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = lo
	lp = *(*int32)(unsafe.Add(a, _consts[27]))
	lq = Fn4108(m, x, lp, 16857192, f+16)
	a = m.M
	lr = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = lr + -1
bl:
	bH = base.B2i32(dK == 0)
F:
	m.G0 = f + 112
	if bH == 0 {
		goto bm
	}
	c = 0
a:
	m.G0 = b + 608
	return c
bm:
	lv = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch lv + -1 {
	case 0:
		goto bn
	case 1:
		goto bo
	case 2:
		goto bp
	case 3:
		goto bq
	case 4:
		goto br
	case 5:
		goto bs
	case 6:
		goto bt
	case 7:
		goto bu
	case 8:
		goto bv
	case 9:
		goto bw
	case 10:
		goto bx
	case 11:
		goto by
	case 12:
		goto bz
	case 13:
		goto bA
	case 14:
		goto bB
	case 15:
		goto bC
	case 16:
		goto bD
	case 17:
		goto bE
	case 18:
		goto bF
	case 19:
		goto bG
	case 20:
		goto bH
	case 21:
		goto bI
	case 22:
		goto bJ
	case 23:
		goto bK
	case 24:
		goto bL
	default:
	}
b:
	c = 1
	goto a
bk:
	ls = *(*int32)(unsafe.Add(a, uint32(x+784)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = dI
	lt = base.I32_div_s(ls-f, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(f))) = lt
	dL = f + 32
	lu = Fn12657(m, dL, 80, 16857148, f)
	a = m.M
	Fn4734(m, 16893317, dL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	xa = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = xa
	xb = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = xb
	xc = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = xc
	xd = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = xd
	ys = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ys
	yt = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = yt
	k9 = 0
	xe = Fn4968(m, l0, fA, 4, l1, b+144)
	a = m.M
	if xe == k9 {
		c = k9
		goto a
	}
	aw = 0
	xf = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	la = xf + 60
	xg = int32(*(*uint16)(unsafe.Add(a, uint32(la))))
	if fz == 1 {
		goto bM
	}
	lb = aw
bN:
	xh = xg&65407 | lb
	*(*uint16)(unsafe.Add(a, uint32(la))) = uint16(xh)
	if fz != 1 {
		goto bO
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	xi = *(*int32)(unsafe.Add(a, uint32(bG+24)))
	xj = *(*int32)(unsafe.Add(a, uint32(bG+32)))
	xk = *(*int32)(unsafe.Add(a, uint32(bG+20)))
	xl = *(*int32)(unsafe.Add(a, uint32(bG+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = xl
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = xk
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = xj
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = xi
	xm = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	yu = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = yu
	yv = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = yv
	xn = Fn4969(m, l0, 20277540, 16, xm, b+128)
	a = m.M
	if xn == 0 {
		c = aw
		goto a
	}
bO:
	xo = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	xp = Fn4966(m, l0, xo)
	a = m.M
	if xp == 0 {
		c = aw
		goto a
	}
	lc = 0
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = lc
	ld = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ax = *(*int32)(unsafe.Add(a, uint32(ld+8)))
	if ax != 0 {
		goto bP
	}
	lf = 1
bQ:
	if lf == 0 {
		c = aw
		goto a
	}
	if av == 0 {
		goto b
	}
	lg = 0
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = lg
	lh = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ay = *(*int32)(unsafe.Add(a, uint32(lh+8)))
	if ay != 0 {
		goto bR
	}
	lj = 1
bS:
	if lj == 0 {
		c = aw
		goto a
	}
	goto b
p:
	k7 = 8
	w5 = *(*int32)(unsafe.Add(a, uint32(l1+k7)))
	w6 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w7 = *(*int32)(unsafe.Add(a, uint32(w6+k7)))
	w8 = Fn4985(m, l0, w5, w7+1)
	a = m.M
	if w8 != 0 {
		goto bT
	}
	c = 0
	goto a
f:
	k2 = 0
	au = 1
	k3 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if k3 == k2 {
		J = au
		goto g
	}
	wS = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if wS != 0 {
		J = au
		goto g
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	wT = *(*int32)(unsafe.Add(a, uint32(dC+16)))
	wU = *(*int32)(unsafe.Add(a, uint32(dC+8)))
	wV = *(*int32)(unsafe.Add(a, uint32(dC+4)))
	wW = Fn3172(m, k3, 16966529)
	a = m.M
	if wW == 0 {
		J = au
		goto g
	}
	k4 = l1 + 32
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	if wV < k5 {
		goto bU
	}
	if k5 != wU {
		J = au
		goto g
	}
	wX = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	if wX <= wT {
		J = au
		goto g
	}
bU:
	wY = 0
	wZ = *(*int32)(unsafe.Add(a, _consts[28]))
	Fn4116(m, wZ, 16925605)
	a = m.M
	w0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	w1 = *(*int32)(unsafe.Add(a, uint32(k4)))
	w2 = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	k6 = 1
	w3 = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	w4 = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	Fn4160(m, w0, w1, w2+k6, w3, w4+k6)
	a = m.M
	J = wY
g:
	if J != 0 {
		goto b
	}
	c = k2
	goto a
bx:
	kN = 32
	wk = *(*int32)(unsafe.Add(a, uint32(l0+kN)))
	wl = int32(*(*uint8)(unsafe.Add(a, uint32(wk)+1)))
	if wl&kN == 0 {
		goto G
	}
	kO = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	wm = *(*int32)(unsafe.Add(a, uint32(kO+40)))
	if wm != 2 {
		goto G
	}
	kP = kO + 52
	wn = int32(*(*uint8)(unsafe.Add(a, uint32(kP))))
	wo = wn | 2
	*(*uint8)(unsafe.Add(a, uint32(kP))) = uint8(wo)
G:
	wp = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = wp
	wq = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = wq
	wr = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = wr
	ws = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = ws
	yq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = yq
	yr = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = yr
	bD = b + 320
	wt = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	wu = int32(*(*uint8)(unsafe.Add(a, uint32(wt+52))))
	kQ = wu & 2
	if kQ != 0 {
		goto bV
	}
	wv = *(*int32)(unsafe.Add(a, _consts[28]))
	Fn4116(m, wv, 16880236)
	a = m.M
	ww = *(*int32)(unsafe.Add(a, uint32(l0)))
	wx = *(*int32)(unsafe.Add(a, uint32(bD)))
	wy = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	kR = 1
	wz = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	wA = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	Fn4160(m, ww, wx, wy+kR, wz, wA+kR)
	a = m.M
bV:
	if kQ != 0 {
		goto bW
	}
	c = 0
	goto a
bB:
	kx = 32
	vO = *(*int32)(unsafe.Add(a, uint32(l0+kx)))
	vP = int32(*(*uint8)(unsafe.Add(a, uint32(vO)+1)))
	if vP&kx == 0 {
		goto H
	}
	ky = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	vQ = *(*int32)(unsafe.Add(a, uint32(ky+40)))
	if vQ != 2 {
		goto H
	}
	kz = ky + 52
	vR = int32(*(*uint8)(unsafe.Add(a, uint32(kz))))
	vS = vR | 2
	*(*uint8)(unsafe.Add(a, uint32(kz))) = uint8(vS)
H:
	vT = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = vT
	vU = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = vU
	vV = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = vV
	vW = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = vW
	yo = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = yo
	yp = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = yp
	bA = b + 336
	vX = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	vY = int32(*(*uint8)(unsafe.Add(a, uint32(vX+52))))
	if vY&2 != 0 {
		kB = 1
		goto bX
	}
	vZ = 0
	v0 = *(*int32)(unsafe.Add(a, _consts[28]))
	Fn4116(m, v0, 16880271)
	a = m.M
	v1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	v2 = *(*int32)(unsafe.Add(a, uint32(bA)))
	v3 = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	kA = 1
	v4 = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	v5 = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	Fn4160(m, v1, v2, v3+kA, v4, v5+kA)
	a = m.M
	kB = vZ
bX:
	if kB == 0 {
		c = 0
		goto a
	}
	kC = 4
	v6 = *(*int32)(unsafe.Add(a, uint32(l0+kC)))
	kD = v6 + 60
	kE = int32(*(*uint16)(unsafe.Add(a, uint32(kD))))
	v7 = kE | 2048
	*(*uint16)(unsafe.Add(a, uint32(kD))) = uint16(v7)
	bB = *(*int32)(unsafe.Add(a, uint32(l1+kC)))
	if bB == 0 {
		goto I
	}
	v8 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if v8 < 1 {
		goto I
	}
	dx = 0
	dy = bB + 8
	kF = dx
bY:
	kG = *(*int32)(unsafe.Add(a, uint32(dy)))
	v9 = *(*int32)(unsafe.Add(a, uint32(kG)))
	wa = Fn4966(m, l0, v9)
	a = m.M
	if wa == 0 {
		c = dx
		goto a
	}
	kH = *(*int32)(unsafe.Add(a, uint32(kG+4)))
	if kH == 0 {
		goto bZ
	}
	wb = Fn4966(m, l0, kH)
	a = m.M
	if wb == 0 {
		c = dx
		goto a
	}
bZ:
	kI = kF + 1
	wc = *(*int32)(unsafe.Add(a, uint32(bB)))
	if kI < wc {
		dy = dy + 4
		kF = kI
		goto bY
	}
I:
	bC = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if bC == 0 {
		goto J
	}
	wd = *(*int32)(unsafe.Add(a, uint32(bC)))
	if wd < 1 {
		goto J
	}
	kJ = 0
	dz = bC + 8
	kK = kJ
b0:
	we = *(*int32)(unsafe.Add(a, uint32(dz)))
	wf = Fn4965(m, l0, we)
	a = m.M
	if wf == 0 {
		c = kJ
		goto a
	}
	kL = kK + 1
	wg = *(*int32)(unsafe.Add(a, uint32(bC)))
	if kL < wg {
		dz = dz + 4
		kK = kL
		goto b0
	}
J:
	wh = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	kM = wh + 60
	wi = int32(*(*uint16)(unsafe.Add(a, uint32(kM))))
	wj = wi&63487 | kE&2048
	*(*uint16)(unsafe.Add(a, uint32(kM))) = uint16(wj)
	goto b
bo:
	de = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	up = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	uq = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	ur = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	us = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = us
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = ur
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = uq
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = up
	yg = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = yg
	yh = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = yh
	I = b + 384
	ut = m.G0
	an = ut - 16
	m.G0 = an
	uu = *(*int32)(unsafe.Add(a, uint32(I)+12))
	uv = *(*int32)(unsafe.Add(a, uint32(I)+8))
	uw = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ux = *(*int32)(unsafe.Add(a, uint32(I)))
	switch int32(0) {
	case 0:
		goto b1
	case 1:
		goto b2
	default:
	}
K:
	uD = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	yi = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = yi
	yj = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(an))) = yj
	uE = Fn4969(m, l0, de, 2, uD, an)
	a = m.M
	jM = uE
b3:
	m.G0 = an + 16
	if jM == 0 {
		c = 0
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	bq = *(*int32)(unsafe.Add(a, uint32(df+24)))
	if bq == 0 {
		dh = df
		goto L
	}
	uF = *(*int32)(unsafe.Add(a, uint32(bq)))
	if uF < 1 {
		dh = df
		goto L
	}
	jN = 0
	dg = bq + 8
	jO = jN
b4:
	uG = *(*int32)(unsafe.Add(a, uint32(dg)))
	uH = Fn4966(m, l0, uG)
	a = m.M
	if uH == 0 {
		c = jN
		goto a
	}
	jP = jO + 1
	uI = *(*int32)(unsafe.Add(a, uint32(bq)))
	if jP < uI {
		dg = dg + 4
		jO = jP
		goto b4
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	dh = uJ
L:
	br = *(*int32)(unsafe.Add(a, uint32(dh+16)))
	if br == 0 {
		goto q
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(br)))
	if jQ < 1 {
		goto q
	}
	di = br + 8
	jR = 0
	jS = jQ
b5:
	jT = *(*int32)(unsafe.Add(a, uint32(di)))
	if jT == 0 {
		dj = jS
		goto M
	}
	uK = Fn4966(m, l0, jT)
	a = m.M
	if uK != 0 {
		goto b6
	}
	c = 0
	goto a
bA:
	jz = 4
	ub = *(*int32)(unsafe.Add(a, uint32(l0+jz)))
	jA = ub + 60
	jB = int32(*(*uint16)(unsafe.Add(a, uint32(jA))))
	uc = jB | 2048
	*(*uint16)(unsafe.Add(a, uint32(jA))) = uint16(uc)
	bo = *(*int32)(unsafe.Add(a, uint32(l1+jz)))
	if bo == 0 {
		goto N
	}
	ud = *(*int32)(unsafe.Add(a, uint32(bo)))
	if ud < 1 {
		goto N
	}
	db = 0
	dc = bo + 8
	jC = db
b7:
	jD = *(*int32)(unsafe.Add(a, uint32(dc)))
	ue = *(*int32)(unsafe.Add(a, uint32(jD)))
	uf = Fn4966(m, l0, ue)
	a = m.M
	if uf == 0 {
		c = db
		goto a
	}
	jE = *(*int32)(unsafe.Add(a, uint32(jD+4)))
	if jE == 0 {
		goto b8
	}
	ug = Fn4966(m, l0, jE)
	a = m.M
	if ug == 0 {
		c = db
		goto a
	}
b8:
	jF = jC + 1
	uh = *(*int32)(unsafe.Add(a, uint32(bo)))
	if jF < uh {
		dc = dc + 4
		jC = jF
		goto b7
	}
N:
	bp = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if bp == 0 {
		goto O
	}
	ui = *(*int32)(unsafe.Add(a, uint32(bp)))
	if ui < 1 {
		goto O
	}
	jG = 0
	dd = bp + 8
	jH = jG
b9:
	uj = *(*int32)(unsafe.Add(a, uint32(dd)))
	uk = Fn4965(m, l0, uj)
	a = m.M
	if uk == 0 {
		c = jG
		goto a
	}
	jI = jH + 1
	ul = *(*int32)(unsafe.Add(a, uint32(bp)))
	if jI < ul {
		dd = dd + 4
		jH = jI
		goto b9
	}
O:
	um = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	jJ = um + 60
	un = int32(*(*uint16)(unsafe.Add(a, uint32(jJ))))
	uo = un&63487 | jB&2048
	*(*uint16)(unsafe.Add(a, uint32(jJ))) = uint16(uo)
	goto b
bL:
	t9 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ua = Fn4966(m, l0, t9)
	a = m.M
	if ua != 0 {
		goto b
	}
	c = 0
	goto a
bK:
	bl = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if bl == 0 {
		goto b
	}
	tz = *(*int32)(unsafe.Add(a, uint32(bl)))
	if tz < 1 {
		goto b
	}
	bm = 0
	i0 = l0 + 4
	i1 = l1 + 36
	i2 = l1 + 44
	i3 = l1 + 32
	i4 = l1 + 40
	c6 = bl + 8
	i5 = bm
ca:
	tA = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	i6 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i = *(*int32)(unsafe.Add(a, uint32(c6)))
	tB = m.G0
	aj = tB - 16
	m.G0 = aj
	i7 = *(*int32)(unsafe.Add(a, uint32(i6+36)))
	if i7 == 0 {
		goto P
	}
	i8 = Fn2466(m, i7, i)
	a = m.M
	if i8 < 0 {
		goto Q
	}
	if i8 != 0 {
		goto P
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < i9 {
		H = i
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = i9 + 1
	H = i
R:
	jb = 0
	jc = 12
	tC = *(*int32)(unsafe.Add(a, uint32(i6+jc)))
	tD = Fn1799(m, tC, H, aj+jc)
	a = m.M
	if tD < jb {
		goto S
	}
	jd = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if jd == 0 {
		ak = jb
		goto T
	}
	je = Fn1654(m, jd)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	jf = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < jf {
		goto U
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = jg
	if jg != 0 {
		goto U
	}
	Fn2144(m, c7)
	a = m.M
U:
	if -1 < je {
		ak = je
		goto T
	}
	tE = Fn4117(m)
	a = m.M
	if tE != 0 {
		goto S
	}
	tF = *(*int32)(unsafe.Add(a, _consts[29]))
	Fn4116(m, tF, 16892806)
	a = m.M
S:
	ak = -1
T:
	jh = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jh {
		s = ak
		goto r
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ji
	if ji != 0 {
		s = ak
		goto r
	}
	Fn2144(m, H)
	a = m.M
	s = ak
r:
	m.G0 = aj + 16
	if s < 0 {
		c = bm
		goto a
	}
	if s&278 == 0 {
		goto cb
	}
	if s&4 == 0 {
		goto cc
	}
	c8 = 16895064
V:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = i
	tG = 0
	tH = *(*int32)(unsafe.Add(a, _consts[28]))
	tI = Fn4103(m, tH, c8, b+304)
	a = m.M
	tJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	tK = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	tL = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	jk = 1
	tM = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	tN = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	Fn4157(m, tJ, tK, tL+jk, tM, tN+jk)
	a = m.M
	c = tG
	goto a
bJ:
	bi = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if bi == 0 {
		goto b
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(bi)))
	if sZ < 1 {
		goto b
	}
	bj = 0
	ir = l0 + 4
	is = l1 + 36
	it = l1 + 44
	iu = l1 + 32
	iv = l1 + 40
	c1 = bi + 8
	iw = bj
cd:
	s0 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	ix = *(*int32)(unsafe.Add(a, uint32(ir)))
	h = *(*int32)(unsafe.Add(a, uint32(c1)))
	s1 = m.G0
	af = s1 - 16
	m.G0 = af
	iy = *(*int32)(unsafe.Add(a, uint32(ix+36)))
	if iy == 0 {
		goto W
	}
	iz = Fn2466(m, iy, h)
	a = m.M
	if iz < 0 {
		goto X
	}
	if iz != 0 {
		goto W
	}
	iA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iA {
		G = h
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = iA + 1
	G = h
Y:
	iC = 0
	iD = 12
	s2 = *(*int32)(unsafe.Add(a, uint32(ix+iD)))
	s3 = Fn1799(m, s2, G, af+iD)
	a = m.M
	if s3 < iC {
		goto Z
	}
	iE = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if iE == 0 {
		ag = iC
		goto aa
	}
	iF = Fn1654(m, iE)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	iG = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < iG {
		goto ab
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = iH
	if iH != 0 {
		goto ab
	}
	Fn2144(m, c2)
	a = m.M
ab:
	if -1 < iF {
		ag = iF
		goto aa
	}
	s4 = Fn4117(m)
	a = m.M
	if s4 != 0 {
		goto Z
	}
	s5 = *(*int32)(unsafe.Add(a, _consts[29]))
	Fn4116(m, s5, 16892806)
	a = m.M
Z:
	ag = -1
aa:
	iI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < iI {
		q = ag
		goto s
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = iJ
	if iJ != 0 {
		q = ag
		goto s
	}
	Fn2144(m, G)
	a = m.M
	q = ag
s:
	m.G0 = af + 16
	if q < 0 {
		c = bj
		goto a
	}
	if q&278 == 0 {
		goto ce
	}
	if q&4 == 0 {
		goto cf
	}
	c3 = 16895232
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = h
	s6 = 0
	s7 = *(*int32)(unsafe.Add(a, _consts[28]))
	s8 = Fn4103(m, s7, c3, b+256)
	a = m.M
	s9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ta = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	tb = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	iL = 1
	tc = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	td = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	Fn4157(m, s9, ta, tb+iL, tc, td+iL)
	a = m.M
	c = s6
	goto a
bI:
	sx = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if sx == 0 {
		goto cg
	}
	sy = m.G0
	h7 = 16
	bh = sy - h7
	m.G0 = bh
	h8 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(h8+61))))
	if sz&h7 == 0 {
		goto ch
	}
	cT = 16837969
ad:
	*(*int32)(unsafe.Add(a, uint32(bh))) = 16789276
	sB = 0
	sC = *(*int32)(unsafe.Add(a, _consts[28]))
	sD = Fn4103(m, sC, cT, bh)
	a = m.M
	sE = *(*int32)(unsafe.Add(a, uint32(l0)))
	sF = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	sG = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	h9 = 1
	sH = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	sI = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	Fn4160(m, sE, sF, sG+h9, sH, sI+h9)
	a = m.M
	ia = sB
ci:
	m.G0 = bh + 16
	if ia != 0 {
		goto cj
	}
	c = 0
	goto a
bH:
	sh = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if sh == 0 {
		goto ck
	}
	hZ = 0
	si = m.G0
	h0 = 16
	bf = si - h0
	m.G0 = bf
	h1 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	sj = int32(*(*uint8)(unsafe.Add(a, uint32(h1+61))))
	if sj&h0 == hZ {
		goto cl
	}
	cR = 16837969
ae:
	*(*int32)(unsafe.Add(a, uint32(bf))) = 16789285
	sl = 0
	sm = *(*int32)(unsafe.Add(a, _consts[28]))
	sn = Fn4103(m, sm, cR, bf)
	a = m.M
	so = *(*int32)(unsafe.Add(a, uint32(l0)))
	sp = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	sq = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	h2 = 1
	sr = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	ss = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	Fn4160(m, so, sp, sq+h2, sr, ss+h2)
	a = m.M
	h3 = sl
cm:
	m.G0 = bf + 16
	if h3 == 0 {
		c = hZ
		goto a
	}
ck:
	bg = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if bg == 0 {
		goto b
	}
	st = *(*int32)(unsafe.Add(a, uint32(bg)))
	if st < 1 {
		goto b
	}
	h4 = 0
	cS = bg + 8
	h5 = h4
cn:
	su = *(*int32)(unsafe.Add(a, uint32(cS)))
	sv = Fn4981(m, l0, su)
	a = m.M
	if sv == 0 {
		c = h4
		goto a
	}
	h6 = h5 + 1
	sw = *(*int32)(unsafe.Add(a, uint32(bg)))
	if sw <= h6 {
		goto b
	}
	cS = cS + 4
	h5 = h6
	goto cn
bG:
	se = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	sf = Fn4966(m, l0, se)
	a = m.M
	if sf != 0 {
		goto co
	}
	c = 0
	goto a
bF:
	hs = 4
	ht = l0 + hs
	rF = *(*int32)(unsafe.Add(a, uint32(ht)))
	hu = 60
	hv = rF + hu
	hw = int32(*(*uint16)(unsafe.Add(a, uint32(hv))))
	rG = hw | 2048
	*(*uint16)(unsafe.Add(a, uint32(hv))) = uint16(rG)
	rH = *(*int32)(unsafe.Add(a, uint32(ht)))
	hx = rH + hu
	hy = int32(*(*uint16)(unsafe.Add(a, uint32(hx))))
	rI = hy | 4096
	*(*uint16)(unsafe.Add(a, uint32(hx))) = uint16(rI)
	ba = *(*int32)(unsafe.Add(a, uint32(l1+hs)))
	if ba == 0 {
		goto af
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if rJ < 1 {
		goto af
	}
	hz = 0
	cK = ba + 8
	hA = hz
cp:
	rK = *(*int32)(unsafe.Add(a, uint32(cK)))
	rL = Fn4965(m, l0, rK)
	a = m.M
	if rL == 0 {
		c = hz
		goto a
	}
	hB = hA + 1
	rM = *(*int32)(unsafe.Add(a, uint32(ba)))
	if hB < rM {
		cK = cK + 4
		hA = hB
		goto cp
	}
af:
	bb = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if bb == 0 {
		goto ag
	}
	rN = *(*int32)(unsafe.Add(a, uint32(bb)))
	if rN < 1 {
		goto ag
	}
	hC = 0
	cL = bb + 8
	hD = hC
cq:
	w = *(*int32)(unsafe.Add(a, uint32(cL)))
	rO = m.G0
	n = rO - 32
	m.G0 = n
	hE = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if hE == 0 {
		goto cr
	}
	rP = Fn4966(m, l0, hE)
	a = m.M
	if rP == 0 {
		goto t
	}
cr:
	cM = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if cM == 0 {
		goto ah
	}
	hF = *(*int32)(unsafe.Add(a, uint32(w+16)))
	hG = *(*int32)(unsafe.Add(a, uint32(w+24)))
	hH = *(*int32)(unsafe.Add(a, uint32(w+20)))
	hI = *(*int32)(unsafe.Add(a, uint32(w+28)))
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = hI
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = hH
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = hG
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = hF
	rQ = Fn3172(m, cM, 16966298)
	a = m.M
	if rQ == 0 {
		goto cs
	}
	rR = 0
	rS = *(*int32)(unsafe.Add(a, _consts[28]))
	Fn4116(m, rS, 16966257)
	a = m.M
	rT = *(*int32)(unsafe.Add(a, uint32(l0)))
	hJ = 1
	Fn4160(m, rT, hF, hH+hJ, hG, hI+hJ)
	a = m.M
	bc = rR
u:
	m.G0 = n + 32
	if bc == 0 {
		c = hC
		goto a
	}
	hN = hD + 1
	rZ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if hN < rZ {
		cL = cL + 4
		hD = hN
		goto cq
	}
ag:
	bd = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if bd == 0 {
		goto ai
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if r0 < 1 {
		goto ai
	}
	hO = 0
	cP = bd + 8
	hP = hO
ct:
	r1 = *(*int32)(unsafe.Add(a, uint32(cP)))
	r2 = Fn4965(m, l0, r1)
	a = m.M
	if r2 == 0 {
		c = hO
		goto a
	}
	hQ = hP + 1
	r3 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if hQ < r3 {
		cP = cP + 4
		hP = hQ
		goto ct
	}
ai:
	be = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if be == 0 {
		goto aj
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(be)))
	if r4 < 1 {
		goto aj
	}
	hR = 0
	cQ = be + 8
	hS = hR
cu:
	r5 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	r6 = Fn4965(m, l0, r5)
	a = m.M
	if r6 == 0 {
		c = hR
		goto a
	}
	hT = hS + 1
	r7 = *(*int32)(unsafe.Add(a, uint32(be)))
	if hT < r7 {
		cQ = cQ + 4
		hS = hT
		goto cu
	}
aj:
	hU = l0 + 4
	r8 = *(*int32)(unsafe.Add(a, uint32(hU)))
	hV = 60
	hW = r8 + hV
	r9 = int32(*(*uint16)(unsafe.Add(a, uint32(hW))))
	sa = r9&61439 | hy&4096
	*(*uint16)(unsafe.Add(a, uint32(hW))) = uint16(sa)
	sb = *(*int32)(unsafe.Add(a, uint32(hU)))
	hX = sb + hV
	sc = int32(*(*uint16)(unsafe.Add(a, uint32(hX))))
	sd = sc&63487 | hw&2048
	*(*uint16)(unsafe.Add(a, uint32(hX))) = uint16(sd)
	goto b
bE:
	gW = 4
	gX = l0 + gW
	q6 = *(*int32)(unsafe.Add(a, uint32(gX)))
	gY = 60
	gZ = q6 + gY
	g0 = int32(*(*uint16)(unsafe.Add(a, uint32(gZ))))
	q7 = g0 | 2048
	*(*uint16)(unsafe.Add(a, uint32(gZ))) = uint16(q7)
	q8 = *(*int32)(unsafe.Add(a, uint32(gX)))
	g1 = q8 + gY
	g2 = int32(*(*uint16)(unsafe.Add(a, uint32(g1))))
	q9 = g2 | 4096
	*(*uint16)(unsafe.Add(a, uint32(g1))) = uint16(q9)
	a5 = *(*int32)(unsafe.Add(a, uint32(l1+gW)))
	if a5 == 0 {
		goto ak
	}
	ra = *(*int32)(unsafe.Add(a, uint32(a5)))
	if ra < 1 {
		goto ak
	}
	g3 = 0
	cD = a5 + 8
	g4 = g3
cv:
	rb = *(*int32)(unsafe.Add(a, uint32(cD)))
	rc = Fn4965(m, l0, rb)
	a = m.M
	if rc == 0 {
		c = g3
		goto a
	}
	g5 = g4 + 1
	rd = *(*int32)(unsafe.Add(a, uint32(a5)))
	if g5 < rd {
		cD = cD + 4
		g4 = g5
		goto cv
	}
ak:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if a6 == 0 {
		goto al
	}
	re = *(*int32)(unsafe.Add(a, uint32(a6)))
	if re < 1 {
		goto al
	}
	g6 = 0
	cE = a6 + 8
	g7 = g6
cw:
	v = *(*int32)(unsafe.Add(a, uint32(cE)))
	rf = m.G0
	l = rf - 32
	m.G0 = l
	g8 = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if g8 == 0 {
		goto cx
	}
	rg = Fn4966(m, l0, g8)
	a = m.M
	if rg == 0 {
		goto v
	}
cx:
	cF = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if cF == 0 {
		goto am
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(v+16)))
	ha = *(*int32)(unsafe.Add(a, uint32(v+24)))
	hb = *(*int32)(unsafe.Add(a, uint32(v+20)))
	hc = *(*int32)(unsafe.Add(a, uint32(v+28)))
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = hc
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = hb
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ha
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = g9
	rh = Fn3172(m, cF, 16966298)
	a = m.M
	if rh == 0 {
		goto cy
	}
	ri = 0
	rj = *(*int32)(unsafe.Add(a, _consts[28]))
	Fn4116(m, rj, 16966257)
	a = m.M
	rk = *(*int32)(unsafe.Add(a, uint32(l0)))
	hd = 1
	Fn4160(m, rk, g9, hb+hd, ha, hc+hd)
	a = m.M
	a7 = ri
w:
	m.G0 = l + 32
	if a7 == 0 {
		c = g6
		goto a
	}
	hh = g7 + 1
	rq = *(*int32)(unsafe.Add(a, uint32(a6)))
	if hh < rq {
		cE = cE + 4
		g7 = hh
		goto cw
	}
al:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if a8 == 0 {
		goto an
	}
	rr = *(*int32)(unsafe.Add(a, uint32(a8)))
	if rr < 1 {
		goto an
	}
	hi = 0
	cI = a8 + 8
	hj = hi
cz:
	rs = *(*int32)(unsafe.Add(a, uint32(cI)))
	rt = Fn4965(m, l0, rs)
	a = m.M
	if rt == 0 {
		c = hi
		goto a
	}
	hk = hj + 1
	ru = *(*int32)(unsafe.Add(a, uint32(a8)))
	if hk < ru {
		cI = cI + 4
		hj = hk
		goto cz
	}
an:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if a9 == 0 {
		goto ao
	}
	rv = *(*int32)(unsafe.Add(a, uint32(a9)))
	if rv < 1 {
		goto ao
	}
	hl = 0
	cJ = a9 + 8
	hm = hl
cA:
	rw = *(*int32)(unsafe.Add(a, uint32(cJ)))
	rx = Fn4965(m, l0, rw)
	a = m.M
	if rx == 0 {
		c = hl
		goto a
	}
	hn = hm + 1
	ry = *(*int32)(unsafe.Add(a, uint32(a9)))
	if hn < ry {
		cJ = cJ + 4
		hm = hn
		goto cA
	}
ao:
	ho = l0 + 4
	rz = *(*int32)(unsafe.Add(a, uint32(ho)))
	hp = 60
	hq = rz + hp
	rA = int32(*(*uint16)(unsafe.Add(a, uint32(hq))))
	rB = rA&61439 | g2&4096
	*(*uint16)(unsafe.Add(a, uint32(hq))) = uint16(rB)
	rC = *(*int32)(unsafe.Add(a, uint32(ho)))
	hr = rC + hp
	rD = int32(*(*uint16)(unsafe.Add(a, uint32(hr))))
	rE = rD&63487 | g0&2048
	*(*uint16)(unsafe.Add(a, uint32(hr))) = uint16(rE)
	goto b
bD:
	gU = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if gU == 0 {
		goto b
	}
	q4 = Fn4966(m, l0, gU)
	a = m.M
	if q4 != 0 {
		goto cB
	}
	c = 0
	goto a
bC:
	gI = 0
	qP = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	qQ = Fn4966(m, l0, qP)
	a = m.M
	if qQ == gI {
		c = gI
		goto a
	}
	qR = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	gJ = qR + 60
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(gJ))))
	gL = 2048
	qS = gK | gL
	*(*uint16)(unsafe.Add(a, uint32(gJ))) = uint16(qS)
	gM = 8
	cz = *(*int32)(unsafe.Add(a, uint32(l1+gM)))
	a3 = 0
cC:
	gN = 0
	if cz == gN {
		gO = gN
		goto cD
	}
	qT = *(*int32)(unsafe.Add(a, uint32(cz)))
	gO = qT
cD:
	if gO <= a3 {
		goto cE
	}
	cA = 0
	cB = *(*int32)(unsafe.Add(a, uint32(cz+gM+a3<<2)))
	qU = *(*int32)(unsafe.Add(a, uint32(cB)))
	qV = Fn4978(m, l0, qU)
	a = m.M
	if qV == cA {
		c = cA
		goto a
	}
	gP = *(*int32)(unsafe.Add(a, uint32(cB+4)))
	if gP == 0 {
		goto cF
	}
	qW = Fn4966(m, l0, gP)
	a = m.M
	if qW == 0 {
		c = cA
		goto a
	}
cF:
	a4 = *(*int32)(unsafe.Add(a, uint32(cB+8)))
	if a4 == 0 {
		goto ap
	}
	qX = *(*int32)(unsafe.Add(a, uint32(a4)))
	if qX < 1 {
		goto ap
	}
	gQ = 0
	cC = a4 + 8
	gR = gQ
cG:
	qY = *(*int32)(unsafe.Add(a, uint32(cC)))
	qZ = Fn4965(m, l0, qY)
	a = m.M
	if qZ == 0 {
		c = gQ
		goto a
	}
	gS = gR + 1
	q0 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if gS < q0 {
		cC = cC + 4
		gR = gS
		goto cG
	}
ap:
	a3 = a3 + 1
	goto cC
bz:
	gy = 0
	qA = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	qB = Fn4966(m, l0, qA)
	a = m.M
	if qB == gy {
		c = gy
		goto a
	}
	qC = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	gz = qC + 60
	gA = int32(*(*uint16)(unsafe.Add(a, uint32(gz))))
	qD = gA | 2048
	*(*uint16)(unsafe.Add(a, uint32(gz))) = uint16(qD)
	a1 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if a1 == 0 {
		goto aq
	}
	qE = *(*int32)(unsafe.Add(a, uint32(a1)))
	if qE < 1 {
		goto aq
	}
	gB = 0
	cx = a1 + 8
	gC = gB
cH:
	qF = *(*int32)(unsafe.Add(a, uint32(cx)))
	qG = Fn4965(m, l0, qF)
	a = m.M
	if qG == 0 {
		c = gB
		goto a
	}
	gD = gC + 1
	qH = *(*int32)(unsafe.Add(a, uint32(a1)))
	if gD < qH {
		cx = cx + 4
		gC = gD
		goto cH
	}
aq:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if a2 == 0 {
		goto ar
	}
	qI = *(*int32)(unsafe.Add(a, uint32(a2)))
	if qI < 1 {
		goto ar
	}
	gE = 0
	cy = a2 + 8
	gF = gE
cI:
	qJ = *(*int32)(unsafe.Add(a, uint32(cy)))
	qK = Fn4965(m, l0, qJ)
	a = m.M
	if qK == 0 {
		c = gE
		goto a
	}
	gG = gF + 1
	qL = *(*int32)(unsafe.Add(a, uint32(a2)))
	if gG < qL {
		cy = cy + 4
		gF = gG
		goto cI
	}
ar:
	qM = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	gH = qM + 60
	qN = int32(*(*uint16)(unsafe.Add(a, uint32(gH))))
	qO = qN&63487 | gA&2048
	*(*uint16)(unsafe.Add(a, uint32(gH))) = uint16(qO)
	goto b
by:
	gn = 0
	ql = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	qm = Fn4966(m, l0, ql)
	a = m.M
	if qm == gn {
		c = gn
		goto a
	}
	qn = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	gp = qn + 60
	gq = int32(*(*uint16)(unsafe.Add(a, uint32(gp))))
	qo = gq | 2048
	*(*uint16)(unsafe.Add(a, uint32(gp))) = uint16(qo)
	aZ = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if aZ == 0 {
		goto as
	}
	qp = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if qp < 1 {
		goto as
	}
	gr = 0
	cv = aZ + 8
	gs = gr
cJ:
	qq = *(*int32)(unsafe.Add(a, uint32(cv)))
	qr = Fn4965(m, l0, qq)
	a = m.M
	if qr == 0 {
		c = gr
		goto a
	}
	gt = gs + 1
	qs = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if gt < qs {
		cv = cv + 4
		gs = gt
		goto cJ
	}
as:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if a0 == 0 {
		goto at
	}
	qt = *(*int32)(unsafe.Add(a, uint32(a0)))
	if qt < 1 {
		goto at
	}
	gu = 0
	cw = a0 + 8
	gv = gu
cK:
	qu = *(*int32)(unsafe.Add(a, uint32(cw)))
	qv = Fn4965(m, l0, qu)
	a = m.M
	if qv == 0 {
		c = gu
		goto a
	}
	gw = gv + 1
	qw = *(*int32)(unsafe.Add(a, uint32(a0)))
	if gw < qw {
		cw = cw + 4
		gv = gw
		goto cK
	}
at:
	qx = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	gx = qx + 60
	qy = int32(*(*uint16)(unsafe.Add(a, uint32(gx))))
	qz = qy&63487 | gq&2048
	*(*uint16)(unsafe.Add(a, uint32(gx))) = uint16(qz)
	goto b
bw:
	p4 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	p5 = Fn4966(m, l0, p4)
	a = m.M
	if p5 != 0 {
		goto cL
	}
	c = 0
	goto a
bu:
	p0 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	p1 = Fn4966(m, l0, p0)
	a = m.M
	if p1 != 0 {
		goto cM
	}
	c = 0
	goto a
bv:
	cp = 4
	fQ = l0 + cp
	o4 = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fR = o4 + 52
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(fR))))
	o6 = o5 | cp
	*(*uint8)(unsafe.Add(a, uint32(fR))) = uint8(o6)
	g = *(*int32)(unsafe.Add(a, uint32(l1+cp)))
	o7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if o7 != 26 {
		goto cN
	}
	aW = 0
	o8 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	fS = *(*int32)(unsafe.Add(a, uint32(fQ)))
	B = *(*int32)(unsafe.Add(a, uint32(g+4)))
	o9 = m.G0
	Z = o9 - 16
	m.G0 = Z
	fT = *(*int32)(unsafe.Add(a, uint32(fS+36)))
	if fT == aW {
		goto au
	}
	fU = Fn2466(m, fT, B)
	a = m.M
	if fU < 0 {
		goto av
	}
	if fU != 0 {
		goto au
	}
	fV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fV {
		C = B
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = fV + 1
	C = B
aw:
	fX = 0
	fY = 12
	pa = *(*int32)(unsafe.Add(a, uint32(fS+fY)))
	pb = Fn1799(m, pa, C, Z+fY)
	a = m.M
	if pb < fX {
		goto ax
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if fZ == 0 {
		aa = fX
		goto ay
	}
	f0 = Fn1654(m, fZ)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	f1 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < f1 {
		goto az
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = f2
	if f2 != 0 {
		goto az
	}
	Fn2144(m, cq)
	a = m.M
az:
	if -1 < f0 {
		aa = f0
		goto ay
	}
	pc = Fn4117(m)
	a = m.M
	if pc != 0 {
		goto ax
	}
	pd = *(*int32)(unsafe.Add(a, _consts[29]))
	Fn4116(m, pd, 16892806)
	a = m.M
ax:
	aa = -1
ay:
	f3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < f3 {
		D = aa
		goto x
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = f4
	if f4 != 0 {
		D = aa
		goto x
	}
	Fn2144(m, C)
	a = m.M
	D = aa
x:
	m.G0 = Z + 16
	if D < 0 {
		c = aW
		goto a
	}
	if D&9 == 0 {
		goto y
	}
	pe = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	pf = *(*int32)(unsafe.Add(a, uint32(pe+12)))
	pg = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if pf == pg {
		goto y
	}
	ph = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if ph == 0 {
		goto y
	}
	pi = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = pi
	pj = 0
	pk = *(*int32)(unsafe.Add(a, _consts[28]))
	if D&1 != 0 {
		goto cO
	}
	f5 = 16895026
cP:
	pl = Fn4103(m, pk, f5, b+208)
	a = m.M
	pm = *(*int32)(unsafe.Add(a, uint32(l0)))
	pn = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	po = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	f6 = 1
	pp = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	pq = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	Fn4157(m, pm, pn, po+f6, pp, pq+f6)
	a = m.M
	c = pj
	goto a
bs:
	aV = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aV == 0 {
		goto aA
	}
	oY = *(*int32)(unsafe.Add(a, uint32(aV)))
	if oY < 1 {
		goto aA
	}
	fN = 0
	co = aV + 8
	fO = fN
cQ:
	oZ = *(*int32)(unsafe.Add(a, uint32(co)))
	o0 = Fn4966(m, l0, oZ)
	a = m.M
	if o0 == 0 {
		c = fN
		goto a
	}
	fP = fO + 1
	o1 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if fP < o1 {
		co = co + 4
		fO = fP
		goto cQ
	}
aA:
	o2 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	o3 = Fn4966(m, l0, o2)
	a = m.M
	if o3 != 0 {
		goto b
	}
	c = 0
	goto a
br:
	aU = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aU == 0 {
		goto b
	}
	oU = *(*int32)(unsafe.Add(a, uint32(aU)))
	if oU < 1 {
		goto b
	}
	fK = 0
	cn = aU + 8
	fL = fK
cR:
	oV = *(*int32)(unsafe.Add(a, uint32(cn)))
	oW = Fn4966(m, l0, oV)
	a = m.M
	if oW == 0 {
		c = fK
		goto a
	}
	fM = fL + 1
	oX = *(*int32)(unsafe.Add(a, uint32(aU)))
	if oX <= fM {
		goto b
	}
	cn = cn + 4
	fL = fM
	goto cR
bq:
	fG = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if fG == 0 {
		goto b
	}
	fH = 0
	oQ = Fn4966(m, l0, fG)
	a = m.M
	if oQ == fH {
		c = fH
		goto a
	}
	fI = 4
	oR = *(*int32)(unsafe.Add(a, uint32(l0+fI)))
	fJ = oR + 60
	oS = int32(*(*uint16)(unsafe.Add(a, uint32(fJ))))
	oT = oS | fI
	*(*uint16)(unsafe.Add(a, uint32(fJ))) = uint16(oT)
	goto b
bt:
	fw = 0
	fx = l1 + 4
	oB = *(*int32)(unsafe.Add(a, uint32(fx)))
	oC = Fn4966(m, l0, oB)
	a = m.M
	if oC == fw {
		c = fw
		goto a
	}
	fy = 4
	oD = *(*int32)(unsafe.Add(a, uint32(l0+fy)))
	fz = *(*int32)(unsafe.Add(a, uint32(oD+40)))
	oE = *(*int32)(unsafe.Add(a, uint32(fx)))
	fA = *(*int32)(unsafe.Add(a, uint32(oE+fy)))
	ck = 0
	cl = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if cl == ck {
		av = ck
		goto e
	}
	oF = *(*int32)(unsafe.Add(a, uint32(cl)))
	if oF < 1 {
		av = ck
		goto e
	}
	oG = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = oG
	oH = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = oH
	oI = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = oI
	oJ = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = oJ
	oK = *(*int32)(unsafe.Add(a, uint32(l1)))
	xU = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = xU
	xV = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = xV
	aS = 0
	oL = Fn4971(m, l0, fA, cl, aS, aS, oK, b+160)
	a = m.M
	if oL == aS {
		c = aS
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if aT != 0 {
		goto cS
	}
	av = 1
	goto e
bp:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	mU = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	mV = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	mW = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	mX = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = mX
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = mW
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = mV
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = mU
	xG = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = xG
	xH = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = xH
	z = b + 112
	mY = m.G0
	S = mY - 16
	m.G0 = S
	mZ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	m0 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	m1 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m2 = *(*int32)(unsafe.Add(a, uint32(z)))
	switch int32(0) {
	case 0:
		goto cT
	case 1:
		goto cU
	default:
	}
aB:
	m8 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	xI = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = xI
	xJ = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(S))) = xJ
	m9 = Fn4969(m, l0, b1, 2, m8, S)
	a = m.M
	eB = m9
cV:
	m.G0 = S + 16
	if eB != 0 {
		goto cW
	}
	c = 0
	goto a
bn:
	bI = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	lw = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	lx = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	dM = 32
	ly = *(*int32)(unsafe.Add(a, uint32(l1+dM)))
	lz = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = lz
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = ly
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = lx
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = lw
	xy = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = xy
	xz = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = xz
	y = b + dM
	lA = m.G0
	K = lA - 16
	m.G0 = K
	lB = *(*int32)(unsafe.Add(a, uint32(y)+12))
	lC = *(*int32)(unsafe.Add(a, uint32(y)+8))
	lD = *(*int32)(unsafe.Add(a, uint32(y)+4))
	lE = *(*int32)(unsafe.Add(a, uint32(y)))
	switch int32(0) {
	case 0:
		goto cX
	case 1:
		goto cY
	default:
	}
aC:
	lK = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	xA = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = xA
	xB = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(K))) = xB
	lL = Fn4969(m, l0, bI, 2, lK, K)
	a = m.M
	dP = lL
cZ:
	m.G0 = K + 16
	if dP == 0 {
		c = 0
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aA = *(*int32)(unsafe.Add(a, uint32(bJ+24)))
	if aA == 0 {
		bL = bJ
		goto aD
	}
	lM = *(*int32)(unsafe.Add(a, uint32(aA)))
	if lM < 1 {
		bL = bJ
		goto aD
	}
	dQ = 0
	bK = aA + 8
	dR = dQ
c0:
	lN = *(*int32)(unsafe.Add(a, uint32(bK)))
	lO = Fn4966(m, l0, lN)
	a = m.M
	if lO == 0 {
		c = dQ
		goto a
	}
	dS = dR + 1
	lP = *(*int32)(unsafe.Add(a, uint32(aA)))
	if dS < lP {
		bK = bK + 4
		dR = dS
		goto c0
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	bL = lQ
aD:
	aB = *(*int32)(unsafe.Add(a, uint32(bL+16)))
	if aB == 0 {
		goto z
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aB)))
	if dT < 1 {
		goto z
	}
	bM = aB + 8
	dU = 0
	dV = dT
c1:
	dW = *(*int32)(unsafe.Add(a, uint32(bM)))
	if dW == 0 {
		bN = dV
		goto aE
	}
	lR = Fn4966(m, l0, dW)
	a = m.M
	if lR != 0 {
		goto c2
	}
	c = 0
	goto a
aF:
	lH = 0
	lI = *(*int32)(unsafe.Add(a, _consts[28]))
	Fn4116(m, lI, dN)
	a = m.M
	lJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	dO = 1
	Fn4160(m, lJ, lE, lC+dO, lD, lB+dO)
	a = m.M
	dP = lH
	goto cZ
cY:
	lG = Fn3172(m, bI, 16966298)
	a = m.M
	if lG == 0 {
		goto aC
	}
	dN = 16966284
	goto aF
cX:
	lF = Fn3172(m, bI, 16966298)
	a = m.M
	if lF == 0 {
		goto aC
	}
	dN = 16966257
	goto aF
z:
	aC = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if aC == 0 {
		goto aG
	}
	lT = *(*int32)(unsafe.Add(a, uint32(aC)))
	if lT < 1 {
		goto aG
	}
	dY = 0
	bO = aC + 8
	dZ = dY
c3:
	lU = *(*int32)(unsafe.Add(a, uint32(bO)))
	lV = Fn4966(m, l0, lU)
	a = m.M
	if lV == 0 {
		c = dY
		goto a
	}
	d0 = dZ + 1
	lW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if d0 < lW {
		bO = bO + 4
		dZ = d0
		goto c3
	}
aG:
	bP = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if bP == 0 {
		goto h
	}
	lX = *(*int32)(unsafe.Add(a, uint32(bP)))
	if lX < 1 {
		goto h
	}
	aD = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	lY = *(*int32)(unsafe.Add(a, uint32(bQ+24)))
	lZ = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	d1 = *(*int32)(unsafe.Add(a, uint32(bQ+12)))
	if d1 == aD {
		aE = aD
		goto A
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	if d2 < 1 {
		aE = 0
		goto A
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(bQ+16)))
	bR = l2 + 8
	d3 = d2
c4:
	l3 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if l3 != 0 {
		goto c5
	}
	d4 = d3 + -1
	if d4 != 0 {
		bR = bR + 4
		d3 = d4
		goto c4
	}
	aE = 0
A:
	l4 = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = l4
	l5 = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = l5
	l6 = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = l6
	l7 = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = l7
	l8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	xC = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = xC
	xD = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = xD
	l9 = Fn4971(m, l0, lZ, bP, base.B2i32(lY != aD), aE, l8, b+16)
	a = m.M
	if l9 == 0 {
		c = aD
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if aF == 0 {
		goto h
	}
	ma = *(*int32)(unsafe.Add(a, uint32(aF)))
	if ma < 1 {
		goto h
	}
	d5 = 0
	bS = aF + 8
	d6 = d5
c6:
	mb = *(*int32)(unsafe.Add(a, uint32(bS)))
	mc = Fn4972(m, l0, mb)
	a = m.M
	if mc == 0 {
		c = d5
		goto a
	}
	d7 = d6 + 1
	md = *(*int32)(unsafe.Add(a, uint32(aF)))
	if d7 < md {
		bS = bS + 4
		d6 = d7
		goto c6
	}
h:
	me = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = me
	mf = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = mf
	mg = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = mg
	mh = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = mh
	mi = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	xE = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = xE
	xF = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = xF
	j = 0
	d = Fn4963(m, l0, mi, j, l1, b)
	a = m.M
	if d == j {
		c = j
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	L = 0
	if bT == L {
		N = L
		goto i
	}
	mj = *(*int32)(unsafe.Add(a, uint32(bT)))
	if mj == 0 {
		N = L
		goto i
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(bT+8)))
	mk = *(*int32)(unsafe.Add(a, uint32(d8)))
	if mk != 25 {
		N = L
		goto i
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(d8+4)))
	ml = *(*int32)(unsafe.Add(a, uint32(d9)))
	if ml != 22 {
		N = L
		goto i
	}
	ea = 4
	eb = *(*int32)(unsafe.Add(a, uint32(d9+ea)))
	mm = *(*int32)(unsafe.Add(a, uint32(eb+ea)))
	if mm == 20225472 {
		goto c7
	}
	ec = 0
c8:
	N = ec
i:
	if N == 0 {
		goto c9
	}
	ed = d + 60
	mn = int32(*(*uint16)(unsafe.Add(a, uint32(ed))))
	mo = mn | 256
	*(*uint16)(unsafe.Add(a, uint32(ed))) = uint16(mo)
c9:
	mp = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	mq = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	mr = Fn4973(m, l0, l1, mp, mq, d)
	a = m.M
	if mr != 0 {
		goto da
	}
	ee = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ee {
		c = j
		goto a
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ef
	if ef != 0 {
		c = j
		goto a
	}
	Fn2144(m, d)
	a = m.M
	c = j
	goto a
aE:
	dX = dU + 1
	if dX < bN {
		bM = bM + 4
		dU = dX
		dV = bN
		goto c1
	}
	goto z
c2:
	lS = *(*int32)(unsafe.Add(a, uint32(aB)))
	bN = lS
	goto aE
c5:
	aE = 1
	goto A
c7:
	ec = eb
	goto c8
da:
	eg = 0
	ms = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	mt = Fn1567(m, ms, d)
	a = m.M
	if mt < eg {
		p = eg
		goto c
	}
	eh = l0 + 4
	O = *(*int32)(unsafe.Add(a, uint32(eh)))
	if O == 0 {
		goto B
	}
	ei = 64
	mu = *(*int32)(unsafe.Add(a, uint32(O+ei)))
	*(*int32)(unsafe.Add(a, uint32(d+ei))) = mu
	aG = *(*int32)(unsafe.Add(a, uint32(O+36)))
	if aG == 0 {
		goto B
	}
	mv = *(*int32)(unsafe.Add(a, uint32(d+40)))
	if mv == 1 {
		goto B
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ej {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = ej + 1
db:
	*(*int32)(unsafe.Add(a, uint32(d+36))) = aG
B:
	*(*int32)(unsafe.Add(a, uint32(eh))) = d
	aH = 1
	ek = *(*int32)(unsafe.Add(a, uint32(d+40)))
	mw = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(mw)+3)))
	if mx&aH == 0 {
		goto dc
	}
	if ek == 3 {
		p = aH
		goto c
	}
dc:
	if ek != 2 {
		goto dd
	}
	my = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = my
dd:
	if O == 0 {
		p = aH
		goto c
	}
	mz = *(*int32)(unsafe.Add(a, uint32(O+28)))
	mA = Fn1567(m, mz, d)
	a = m.M
	if -1 < mA {
		p = aH
		goto c
	}
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = bU
	el = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	P = *(*int32)(unsafe.Add(a, uint32(el+8)))
	if P == bU {
		p = bU
		goto c
	}
	bV = 0
	mB = Fn1573(m, el, P+-1, P, bV)
	a = m.M
	if P == 1 {
		p = bV
		goto c
	}
	if mB < 0 {
		p = bV
		goto c
	}
	mC = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	mD = *(*int32)(unsafe.Add(a, uint32(mC+12)))
	mE = *(*int32)(unsafe.Add(a, uint32(mD+P<<2+-8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = mE
	p = 0
c:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if p != 0 {
		goto de
	}
	if 1073741823 < aI {
		c = j
		goto a
	}
	em = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = em
	if em != 0 {
		c = j
		goto a
	}
	Fn2144(m, d)
	a = m.M
	c = j
	goto a
de:
	if 1073741823 < aI {
		goto aH
	}
	en = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = en
	if en != 0 {
		goto aH
	}
	Fn2144(m, d)
	a = m.M
aH:
	mF = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	mG = Fn4974(m, l0, mF)
	a = m.M
	if mG == 0 {
		c = j
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if aJ == 0 {
		goto aI
	}
	mH = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if mH < 1 {
		goto aI
	}
	bW = aJ + 8
	eo = 0
df:
	mI = *(*int32)(unsafe.Add(a, uint32(bW)))
	mJ = Fn4965(m, l0, mI)
	a = m.M
	if mJ == 0 {
		goto dg
	}
	ep = eo + 1
	mK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if !(mK <= ep) {
		bW = bW + 4
		eo = ep
		goto df
	}
aI:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = eq
	er = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	Q = *(*int32)(unsafe.Add(a, uint32(er+8)))
	if Q != 0 {
		goto dh
	}
	et = 1
di:
	if et == 0 {
		c = j
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if eu == 0 {
		goto b
	}
	mP = *(*int32)(unsafe.Add(a, uint32(eu)))
	if mP < 1 {
		goto b
	}
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	R = *(*int32)(unsafe.Add(a, uint32(ew+8)))
	if R != 0 {
		goto dj
	}
	ey = 1
dk:
	if ey != 0 {
		goto b
	}
	c = j
	goto a
dg:
	c = 0
	goto a
dh:
	es = 0
	mL = Fn1573(m, er, Q+-1, Q, es)
	a = m.M
	if mL < es {
		bY = eq
		goto aJ
	}
	bX = 1
	if Q == bX {
		bY = bX
		goto aJ
	}
	mM = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	mN = *(*int32)(unsafe.Add(a, uint32(mM+12)))
	mO = *(*int32)(unsafe.Add(a, uint32(mN+Q<<2+-8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = mO
	bY = bX
aJ:
	et = bY
	goto di
dj:
	ex = 0
	mQ = Fn1573(m, ew, R+-1, R, ex)
	a = m.M
	if mQ < ex {
		b0 = ev
		goto aK
	}
	bZ = 1
	if R == bZ {
		b0 = bZ
		goto aK
	}
	mR = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	mS = *(*int32)(unsafe.Add(a, uint32(mR+12)))
	mT = *(*int32)(unsafe.Add(a, uint32(mS+R<<2+-8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = mT
	b0 = bZ
aK:
	ey = b0
	goto dk
cW:
	aK = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if aK == 0 {
		goto aL
	}
	na = *(*int32)(unsafe.Add(a, uint32(aK)))
	if na < 1 {
		goto aL
	}
	eC = 0
	b2 = aK + 8
	eD = eC
dl:
	nb = *(*int32)(unsafe.Add(a, uint32(b2)))
	nc = Fn4966(m, l0, nb)
	a = m.M
	if nc == 0 {
		c = eC
		goto a
	}
	eE = eD + 1
	nd = *(*int32)(unsafe.Add(a, uint32(aK)))
	if eE < nd {
		b2 = b2 + 4
		eD = eE
		goto dl
	}
aL:
	ne = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	b3 = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if b3 == 0 {
		goto j
	}
	nf = *(*int32)(unsafe.Add(a, uint32(b3)))
	if nf < 1 {
		goto j
	}
	ng = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = ng
	nh = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = nh
	ni = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ni
	nj = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = nj
	eF = l1 + 4
	nk = *(*int32)(unsafe.Add(a, uint32(eF)))
	nl = *(*int32)(unsafe.Add(a, uint32(l1)))
	xK = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = xK
	xL = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = xL
	aL = 0
	nm = Fn4971(m, l0, nk, b3, aL, aL, nl, b+96)
	a = m.M
	if nm == aL {
		c = aL
		goto a
	}
	nn = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = nn
	aM = 0
	o = Fn2624(m, 20213584, aM)
	a = m.M
	if o == aM {
		b5 = aM
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(o+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(o+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(o+20))) = o + 32
	*(*int32)(unsafe.Add(a, uint32(o+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(o+8))) = 0
	eG = *(*int32)(unsafe.Add(a, _consts[3]))
	eH = *(*int32)(unsafe.Add(a, uint32(eG+3836)))
	eI = eH + 4
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	b4 = o + -8
	*(*int32)(unsafe.Add(a, uint32(eJ))) = b4
	eK = o + -4
	no = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eJ | no&3
	eL = eG + 3824
	np = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = np + 1
	*(*int32)(unsafe.Add(a, uint32(b4))) = eH
	*(*int32)(unsafe.Add(a, uint32(eI))) = b4
	b5 = o
dm:
	nq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(nq+36))) = b5
	if b5 == 0 {
		c = aM
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if aN == 0 {
		goto j
	}
	nr = *(*int32)(unsafe.Add(a, uint32(aN)))
	if nr < 1 {
		goto j
	}
	eM = 0
	b6 = aN + 8
	eN = eM
dn:
	ns = *(*int32)(unsafe.Add(a, uint32(b6)))
	nt = Fn4972(m, l0, ns)
	a = m.M
	if nt == 0 {
		c = eM
		goto a
	}
	eO = eN + 1
	nu = *(*int32)(unsafe.Add(a, uint32(aN)))
	if eO < nu {
		b6 = b6 + 4
		eN = eO
		goto dn
	}
j:
	aO = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if aO == 0 {
		goto aM
	}
	nv = *(*int32)(unsafe.Add(a, uint32(aO)))
	if nv < 1 {
		goto aM
	}
	eP = 0
	b7 = aO + 8
	eQ = eP
do:
	nw = *(*int32)(unsafe.Add(a, uint32(b7)))
	nx = Fn4966(m, l0, nw)
	a = m.M
	if nx == 0 {
		c = eP
		goto a
	}
	eR = eQ + 1
	ny = *(*int32)(unsafe.Add(a, uint32(aO)))
	if eR < ny {
		b7 = b7 + 4
		eQ = eR
		goto do
	}
aM:
	eS = l1 + 12
	aP = *(*int32)(unsafe.Add(a, uint32(eS)))
	if aP != 0 {
		goto dp
	}
	e1 = 1
dq:
	if e1 != 0 {
		goto dr
	}
	c = 0
	goto a
aN:
	m5 = 0
	m6 = *(*int32)(unsafe.Add(a, _consts[28]))
	Fn4116(m, m6, ez)
	a = m.M
	m7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	eA = 1
	Fn4160(m, m7, m2, m0+eA, m1, mZ+eA)
	a = m.M
	eB = m5
	goto cV
cU:
	m4 = Fn3172(m, b1, 16966298)
	a = m.M
	if m4 == 0 {
		goto aB
	}
	ez = 16966284
	goto aN
cT:
	m3 = Fn3172(m, b1, 16966298)
	a = m.M
	if m3 == 0 {
		goto aB
	}
	ez = 16966257
	goto aN
dr:
	aQ = *(*int32)(unsafe.Add(a, uint32(eS)))
	if aQ == 0 {
		goto aO
	}
	nI = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if nI < 1 {
		goto aO
	}
	e2 = 0
	cb = aQ + 8
	e3 = e2
ds:
	nJ = *(*int32)(unsafe.Add(a, uint32(cb)))
	nK = *(*int32)(unsafe.Add(a, uint32(nJ+4)))
	nL = Fn4966(m, l0, nK)
	a = m.M
	if nL == 0 {
		c = e2
		goto a
	}
	e4 = e3 + 1
	nM = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if e4 < nM {
		cb = cb + 4
		e3 = e4
		goto ds
	}
aO:
	nN = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = nN
	nO = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = nO
	nP = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = nP
	nQ = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = nQ
	e5 = l1 + 4
	nR = *(*int32)(unsafe.Add(a, uint32(e5)))
	xM = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = xM
	xN = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = xN
	nS = Fn4968(m, l0, nR, 1, l1, b+80)
	a = m.M
	if nS != 0 {
		goto dt
	}
	c = 0
	goto a
dp:
	eT = 1
	eU = *(*int32)(unsafe.Add(a, uint32(aP)))
	if eU < eT {
		ca = eT
		goto aP
	}
	eV = eU
	b8 = aP + 8
	eW = 0
du:
	T = *(*int32)(unsafe.Add(a, uint32(b8)))
	eX = *(*int32)(unsafe.Add(a, uint32(T)))
	if eX == 0 {
		b9 = eV
		goto dv
	}
	nz = *(*int32)(unsafe.Add(a, uint32(T+20)))
	nA = *(*int32)(unsafe.Add(a, uint32(T+12)))
	nB = *(*int32)(unsafe.Add(a, uint32(T+16)))
	nC = *(*int32)(unsafe.Add(a, uint32(T+8)))
	nD = Fn3172(m, eX, 16966298)
	a = m.M
	if nD != 0 {
		goto dw
	}
	nE = *(*int32)(unsafe.Add(a, uint32(aP)))
	b9 = nE
dv:
	eY = 1
	eZ = eW + eY
	if eZ < b9 {
		eV = b9
		b8 = b8 + 4
		eW = eZ
		goto du
	}
	ca = eY
aP:
	e1 = ca
	goto dq
dw:
	nF = 0
	nG = *(*int32)(unsafe.Add(a, _consts[28]))
	Fn4116(m, nG, 16966257)
	a = m.M
	nH = *(*int32)(unsafe.Add(a, uint32(l0)))
	e0 = 1
	Fn4160(m, nH, nC, nA+e0, nB, nz+e0)
	a = m.M
	ca = nF
	goto aP
dt:
	nT = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = nT
	e6 = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if e6 == 0 {
		goto C
	}
	nU = *(*int32)(unsafe.Add(a, uint32(e6)))
	if nU < 1 {
		goto C
	}
	e7 = l1 + 36
	nV = *(*int32)(unsafe.Add(a, uint32(e7)))
	e8 = l1 + 44
	nW = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = l1 + 32
	nX = *(*int32)(unsafe.Add(a, uint32(e9)))
	fa = l1 + 40
	nY = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = nY
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = nX
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = nW
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = nV
	xO = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = xO
	xP = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = xP
	cc = 20281832
	A = b + 64
	nZ = m.G0
	U = nZ - 16
	m.G0 = U
	n0 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	n1 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	n2 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	n3 = *(*int32)(unsafe.Add(a, uint32(A)))
	switch int32(0) {
	case 0:
		goto dx
	case 1:
		goto dy
	default:
	}
aQ:
	n9 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	xQ = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = xQ
	xR = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(U))) = xR
	oa = Fn4969(m, l0, cc, 2, n9, U)
	a = m.M
	fd = oa
dz:
	m.G0 = U + 16
	if fd != 0 {
		goto dA
	}
	c = 0
	goto a
C:
	fe = l1 + 16
	cd = *(*int32)(unsafe.Add(a, uint32(fe)))
	V = 0
	if cd == V {
		W = V
		goto k
	}
	oh = *(*int32)(unsafe.Add(a, uint32(cd)))
	if oh == 0 {
		W = V
		goto k
	}
	ff = *(*int32)(unsafe.Add(a, uint32(cd+8)))
	oi = *(*int32)(unsafe.Add(a, uint32(ff)))
	if oi != 25 {
		W = V
		goto k
	}
	fg = *(*int32)(unsafe.Add(a, uint32(ff+4)))
	oj = *(*int32)(unsafe.Add(a, uint32(fg)))
	if oj != 22 {
		W = V
		goto k
	}
	fh = 4
	fi = *(*int32)(unsafe.Add(a, uint32(fg+fh)))
	ok = *(*int32)(unsafe.Add(a, uint32(fi+fh)))
	if ok == 20225472 {
		goto dB
	}
	fj = 0
dC:
	W = fj
k:
	if W == 0 {
		goto dD
	}
	ol = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	fk = ol + 60
	om = int32(*(*uint16)(unsafe.Add(a, uint32(fk))))
	on = om | 256
	*(*uint16)(unsafe.Add(a, uint32(fk))) = uint16(on)
dD:
	aR = *(*int32)(unsafe.Add(a, uint32(fe)))
	if aR == 0 {
		goto aR
	}
	oo = *(*int32)(unsafe.Add(a, uint32(aR)))
	if oo < 1 {
		goto aR
	}
	fl = 0
	ce = aR + 8
	fm = fl
dE:
	op = *(*int32)(unsafe.Add(a, uint32(ce)))
	oq = Fn4965(m, l0, op)
	a = m.M
	if oq == 0 {
		c = fl
		goto a
	}
	fn = fm + 1
	or = *(*int32)(unsafe.Add(a, uint32(aR)))
	if fn < or {
		ce = ce + 4
		fm = fn
		goto dE
	}
aR:
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	X = *(*int32)(unsafe.Add(a, uint32(fp+8)))
	if X != 0 {
		goto dF
	}
	fr = 1
dG:
	if fr != 0 {
		goto dH
	}
	c = 0
	goto a
dA:
	ob = *(*int32)(unsafe.Add(a, uint32(e7)))
	oc = *(*int32)(unsafe.Add(a, uint32(e8)))
	od = *(*int32)(unsafe.Add(a, uint32(e9)))
	oe = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = oe
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = od
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = oc
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = ob
	of = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	xS = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = xS
	xT = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = xT
	og = Fn4969(m, l0, 20275704, 16, of, b+48)
	a = m.M
	if og != 0 {
		goto C
	}
	c = 0
	goto a
aS:
	n6 = 0
	n7 = *(*int32)(unsafe.Add(a, _consts[28]))
	Fn4116(m, n7, fb)
	a = m.M
	n8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	fc = 1
	Fn4160(m, n8, n3, n1+fc, n2, n0+fc)
	a = m.M
	fd = n6
	goto dz
dy:
	n5 = Fn3172(m, cc, 16966298)
	a = m.M
	if n5 == 0 {
		goto aQ
	}
	fb = 16966284
	goto aS
dx:
	n4 = Fn3172(m, cc, 16966298)
	a = m.M
	if n4 == 0 {
		goto aQ
	}
	fb = 16966257
	goto aS
dB:
	fj = fi
	goto dC
dH:
	fs = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if fs == 0 {
		goto aT
	}
	ow = *(*int32)(unsafe.Add(a, uint32(fs)))
	if ow < 1 {
		goto aT
	}
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = ch
	ft = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	Y = *(*int32)(unsafe.Add(a, uint32(ft+8)))
	if Y != 0 {
		goto dI
	}
	fv = 1
dJ:
	if fv == 0 {
		c = ch
		goto a
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = ne
	goto b
dF:
	fq = 0
	os = Fn1573(m, fp, X+-1, X, fq)
	a = m.M
	if os < fq {
		cg = fo
		goto aU
	}
	cf = 1
	if X == cf {
		cg = cf
		goto aU
	}
	ot = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ou = *(*int32)(unsafe.Add(a, uint32(ot+12)))
	ov = *(*int32)(unsafe.Add(a, uint32(ou+X<<2+-8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = ov
	cg = cf
aU:
	fr = cg
	goto dG
dI:
	fu = 0
	ox = Fn1573(m, ft, Y+-1, Y, fu)
	a = m.M
	if ox < fu {
		cj = ch
		goto aV
	}
	ci = 1
	if Y == ci {
		cj = ci
		goto aV
	}
	oy = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	oz = *(*int32)(unsafe.Add(a, uint32(oy+12)))
	oA = *(*int32)(unsafe.Add(a, uint32(oz+Y<<2+-8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = oA
	cj = ci
aV:
	fv = cj
	goto dJ
cS:
	fB = 1
	oM = *(*int32)(unsafe.Add(a, uint32(aT)))
	if oM < fB {
		av = fB
		goto e
	}
	fC = 0
	cm = aT + 8
	fD = fC
dK:
	oN = *(*int32)(unsafe.Add(a, uint32(cm)))
	oO = Fn4972(m, l0, oN)
	a = m.M
	if oO == 0 {
		c = fC
		goto a
	}
	fE = 1
	fF = fD + fE
	oP = *(*int32)(unsafe.Add(a, uint32(aT)))
	if oP <= fF {
		av = fE
		goto e
	}
	cm = cm + 4
	fD = fF
	goto dK
cN:
	pZ = Fn4966(m, l0, g)
	a = m.M
	if pZ != 0 {
		goto p
	}
	c = 0
	goto a
av:
	D = -1
	goto x
au:
	fW = Fn4998(m, o8, B)
	a = m.M
	if fW != 0 {
		C = fW
		goto aw
	}
	goto av
y:
	pr = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if pr == 0 {
		goto dL
	}
	cr = *(*int32)(unsafe.Add(a, uint32(g+4)))
	ps = *(*int32)(unsafe.Add(a, uint32(g+24)))
	pt = *(*int32)(unsafe.Add(a, uint32(g+32)))
	pu = *(*int32)(unsafe.Add(a, uint32(g+20)))
	pv = *(*int32)(unsafe.Add(a, uint32(g+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = pv
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = pu
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = pt
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = ps
	xW = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = xW
	xX = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = xX
	E = b + 192
	pw = m.G0
	ab = pw - 16
	m.G0 = ab
	px = *(*int32)(unsafe.Add(a, uint32(E)+12))
	py = *(*int32)(unsafe.Add(a, uint32(E)+8))
	pz = *(*int32)(unsafe.Add(a, uint32(E)+4))
	pA = *(*int32)(unsafe.Add(a, uint32(E)))
	switch int32(0) {
	case 0:
		goto dM
	case 1:
		goto dN
	default:
	}
aW:
	pG = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	xY = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = xY
	xZ = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(ab))) = xZ
	pH = Fn4969(m, l0, cr, 258, pG, ab)
	a = m.M
	f9 = pH
dO:
	m.G0 = ab + 16
	if f9 == 0 {
		c = aW
		goto a
	}
dL:
	pI = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if pI == 0 {
		goto p
	}
	cs = *(*int32)(unsafe.Add(a, uint32(g+4)))
	pJ = *(*int32)(unsafe.Add(a, uint32(g+24)))
	pK = *(*int32)(unsafe.Add(a, uint32(g+32)))
	pL = *(*int32)(unsafe.Add(a, uint32(g+20)))
	pM = *(*int32)(unsafe.Add(a, uint32(g+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = pM
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = pL
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = pK
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = pJ
	x0 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = x0
	x1 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x1
	F = b + 176
	pN = m.G0
	ac = pN - 16
	m.G0 = ac
	pO = *(*int32)(unsafe.Add(a, uint32(F)+12))
	pP = *(*int32)(unsafe.Add(a, uint32(F)+8))
	pQ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	pR = *(*int32)(unsafe.Add(a, uint32(F)))
	switch int32(0) {
	case 0:
		goto dP
	case 1:
		goto dQ
	default:
	}
aX:
	pX = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	x2 = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = x2
	x3 = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(ac))) = x3
	pY = Fn4969(m, l0, cs, 2, pX, ac)
	a = m.M
	gc = pY
dR:
	m.G0 = ac + 16
	if gc == 0 {
		c = aW
		goto a
	}
	goto p
cO:
	f5 = 16895196
	goto cP
aY:
	pD = 0
	pE = *(*int32)(unsafe.Add(a, _consts[28]))
	Fn4116(m, pE, f7)
	a = m.M
	pF = *(*int32)(unsafe.Add(a, uint32(l0)))
	f8 = 1
	Fn4160(m, pF, pA, py+f8, pz, px+f8)
	a = m.M
	f9 = pD
	goto dO
dN:
	pC = Fn3172(m, cr, 16966298)
	a = m.M
	if pC == 0 {
		goto aW
	}
	f7 = 16966284
	goto aY
dM:
	pB = Fn3172(m, cr, 16966298)
	a = m.M
	if pB == 0 {
		goto aW
	}
	f7 = 16966257
	goto aY
aZ:
	pU = 0
	pV = *(*int32)(unsafe.Add(a, _consts[28]))
	Fn4116(m, pV, ga)
	a = m.M
	pW = *(*int32)(unsafe.Add(a, uint32(l0)))
	gb = 1
	Fn4160(m, pW, pR, pP+gb, pQ, pO+gb)
	a = m.M
	gc = pU
	goto dR
dQ:
	pT = Fn3172(m, cs, 16966298)
	a = m.M
	if pT == 0 {
		goto aX
	}
	ga = 16966284
	goto aZ
dP:
	pS = Fn3172(m, cs, 16966298)
	a = m.M
	if pS == 0 {
		goto aX
	}
	ga = 16966257
	goto aZ
cM:
	p2 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	p3 = Fn4966(m, l0, p2)
	a = m.M
	if p3 != 0 {
		goto b
	}
	c = 0
	goto a
cL:
	gd = 0
	p6 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	p7 = Fn4966(m, l0, p6)
	a = m.M
	if p7 == gd {
		c = gd
		goto a
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ge = p8 + 60
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(ge))))
	p9 = gf | 2048
	*(*uint16)(unsafe.Add(a, uint32(ge))) = uint16(p9)
	aX = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if aX == 0 {
		goto a0
	}
	qa = *(*int32)(unsafe.Add(a, uint32(aX)))
	if qa < 1 {
		goto a0
	}
	gg = 0
	ct = aX + 8
	gh = gg
dS:
	qb = *(*int32)(unsafe.Add(a, uint32(ct)))
	qc = Fn4965(m, l0, qb)
	a = m.M
	if qc == 0 {
		c = gg
		goto a
	}
	gi = gh + 1
	qd = *(*int32)(unsafe.Add(a, uint32(aX)))
	if gi < qd {
		ct = ct + 4
		gh = gi
		goto dS
	}
a0:
	aY = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if aY == 0 {
		goto a1
	}
	qe = *(*int32)(unsafe.Add(a, uint32(aY)))
	if qe < 1 {
		goto a1
	}
	gj = 0
	cu = aY + 8
	gk = gj
dT:
	qf = *(*int32)(unsafe.Add(a, uint32(cu)))
	qg = Fn4965(m, l0, qf)
	a = m.M
	if qg == 0 {
		c = gj
		goto a
	}
	gl = gk + 1
	qh = *(*int32)(unsafe.Add(a, uint32(aY)))
	if gl < qh {
		cu = cu + 4
		gk = gl
		goto dT
	}
a1:
	qi = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	gm = qi + 60
	qj = int32(*(*uint16)(unsafe.Add(a, uint32(gm))))
	qk = qj&63487 | gf&2048
	*(*uint16)(unsafe.Add(a, uint32(gm))) = uint16(qk)
	goto b
cE:
	q1 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	gT = q1 + 60
	q2 = int32(*(*uint16)(unsafe.Add(a, uint32(gT))))
	q3 = q2&63487 | gK&gL
	*(*uint16)(unsafe.Add(a, uint32(gT))) = uint16(q3)
	goto b
cB:
	gV = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if gV == 0 {
		goto b
	}
	q5 = Fn4966(m, l0, gV)
	a = m.M
	if q5 != 0 {
		goto b
	}
	c = 0
	goto a
v:
	a7 = 0
	goto w
am:
	cG = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if cG != 0 {
		goto dU
	}
	a7 = 1
	goto w
cy:
	rl = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	x4 = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = x4
	x5 = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(l))) = x5
	rm = Fn4969(m, l0, cF, 2, rl, l)
	a = m.M
	if rm == 0 {
		goto v
	}
	goto am
dU:
	cH = cG + 8
	he = -1
dV:
	hf = 1
	hg = he + hf
	rn = *(*int32)(unsafe.Add(a, uint32(cG)))
	if rn <= hg {
		a7 = hf
		goto w
	}
	ro = *(*int32)(unsafe.Add(a, uint32(cH)))
	rp = Fn4965(m, l0, ro)
	a = m.M
	if rp != 0 {
		cH = cH + 4
		he = hg
		goto dV
	}
	goto v
t:
	bc = 0
	goto u
ah:
	cN = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if cN != 0 {
		goto dW
	}
	bc = 1
	goto u
cs:
	rU = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	x6 = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = x6
	x7 = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(n))) = x7
	rV = Fn4969(m, l0, cM, 2, rU, n)
	a = m.M
	if rV == 0 {
		goto t
	}
	goto ah
dW:
	cO = cN + 8
	hK = -1
dX:
	hL = 1
	hM = hK + hL
	rW = *(*int32)(unsafe.Add(a, uint32(cN)))
	if rW <= hM {
		bc = hL
		goto u
	}
	rX = *(*int32)(unsafe.Add(a, uint32(cO)))
	rY = Fn4965(m, l0, rX)
	a = m.M
	if rY != 0 {
		cO = cO + 4
		hK = hM
		goto dX
	}
	goto t
co:
	hY = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if hY == 0 {
		goto b
	}
	sg = Fn4966(m, l0, hY)
	a = m.M
	if sg != 0 {
		goto b
	}
	c = 0
	goto a
cl:
	sk = *(*int32)(unsafe.Add(a, uint32(h1+40)))
	switch sk {
	case 0:
		cR = 16835136
		goto ae
	case 1:
	default:
		h3 = 1
		goto cm
	}
	cR = 16842322
	goto ae
a2:
	if in < 1 {
		goto f
	}
	io = 0
	c0 = cZ + 8
	ip = io
dY:
	sW = *(*int32)(unsafe.Add(a, uint32(c0)))
	sX = Fn4981(m, l0, sW)
	a = m.M
	if sX == 0 {
		c = io
		goto a
	}
	iq = ip + 1
	sY = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if sY <= iq {
		goto f
	}
	c0 = c0 + 4
	ip = iq
	goto dY
cg:
	cY = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if cY == 0 {
		goto f
	}
	sV = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = cY
	in = sV
	goto a2
cj:
	ib = 8
	ic = l1 + ib
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	if id == 0 {
		goto f
	}
	cU = ib
	ad = id
	ie = -1
dZ:
	ig = ie + 1
	ih = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ih <= ig {
		cZ = ad
		in = ih
		goto a2
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(ad+cU)))
	ae = *(*int32)(unsafe.Add(a, uint32(sJ)))
	if ae == 0 {
		cX = ad
		goto d0
	}
	ii = 17022690
	cV = 0
	ij = *(*int32)(unsafe.Add(a, uint32(ae+16)))
	if ij&64 == cV {
		cW = cV
		goto a3
	}
	sK = Fn12685(m, ii)
	a = m.M
	ik = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	if sK != ik {
		cW = cV
		goto a3
	}
	if ij&32 == 0 {
		goto d1
	}
	il = ae + 20
d2:
	sM = Fn12675(m, il, ii, ik)
	a = m.M
	cW = base.B2i32(sM == 0)
a3:
	if cW != 0 {
		goto d3
	}
	sN = *(*int32)(unsafe.Add(a, uint32(ic)))
	cX = sN
d0:
	if cX != 0 {
		cU = cU + 4
		ad = cX
		ie = ig
		goto dZ
	}
	goto f
ch:
	sA = *(*int32)(unsafe.Add(a, uint32(h8+40)))
	switch sA {
	case 0:
		cT = 16835136
		goto ad
	case 1:
	default:
		ia = 1
		goto ci
	}
	cT = 16842322
	goto ad
d3:
	sO = 0
	sP = *(*int32)(unsafe.Add(a, _consts[28]))
	Fn4116(m, sP, 16947505)
	a = m.M
	sQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	sR = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	sS = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	im = 1
	sT = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	sU = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	Fn4157(m, sQ, sR, sS+im, sT, sU+im)
	a = m.M
	c = sO
	goto a
d1:
	sL = *(*int32)(unsafe.Add(a, uint32(ae+28)))
	il = sL
	goto d2
X:
	q = -1
	goto s
W:
	iB = Fn4998(m, s0, h)
	a = m.M
	if iB != 0 {
		G = iB
		goto Y
	}
	goto X
ce:
	te = *(*int32)(unsafe.Add(a, uint32(is)))
	tf = *(*int32)(unsafe.Add(a, uint32(it)))
	tg = *(*int32)(unsafe.Add(a, uint32(iu)))
	th = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = th
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = tg
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = tf
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = te
	ti = *(*int32)(unsafe.Add(a, uint32(ir)))
	x8 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = x8
	x9 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = x9
	tj = Fn4969(m, l0, h, 1, ti, b+240)
	a = m.M
	if tj == 0 {
		c = bj
		goto a
	}
	tk = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = tk
	tl = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = tl
	tm = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = tm
	tn = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = tn
	ya = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ya
	yb = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = yb
	bk = b + 224
	to = m.G0
	iM = 32
	r = to - iM
	m.G0 = r
	iN = l0 + 4
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	tp = *(*int32)(unsafe.Add(a, uint32(iO+iM)))
	if tp != 0 {
		iR = iO
		goto d4
	}
	c4 = 0
	iP = Fn1558(m, c4)
	a = m.M
	iQ = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iQ+32))) = iP
	if iP == c4 {
		ai = c4
		goto l
	}
	iR = iQ
d4:
	tq = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	iS = *(*int32)(unsafe.Add(a, uint32(iR+36)))
	if iS == 0 {
		goto a4
	}
	iT = 0
	iU = Fn2466(m, iS, h)
	a = m.M
	if iU < iT {
		ai = iT
		goto l
	}
	if iU != 0 {
		goto a4
	}
	iV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iV {
		c5 = h
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = iV + 1
	c5 = h
a5:
	tr = *(*int32)(unsafe.Add(a, uint32(bk)))
	ts = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	tt = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	tu = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	*(*int32)(unsafe.Add(a, uint32(r+16))) = tu
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = tt
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ts
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = tr
	*(*int32)(unsafe.Add(a, uint32(r))) = c5
	ah = Fn4647(m, 17030185, r)
	a = m.M
	if ah != 0 {
		goto d5
	}
	ai = 0
l:
	m.G0 = r + 32
	if ai == 0 {
		c = bj
		goto a
	}
	iZ = iw + 1
	ty = *(*int32)(unsafe.Add(a, uint32(bi)))
	if ty <= iZ {
		goto b
	}
	c1 = c1 + 4
	iw = iZ
	goto cd
cf:
	if q&16 != 0 {
		c3 = 16885900
		goto ac
	}
	if q&256 != 0 {
		goto d6
	}
	iK = 16885946
d7:
	c3 = iK
	goto ac
d6:
	iK = 16895196
	goto d7
a4:
	iW = Fn4998(m, tq, h)
	a = m.M
	if iW != 0 {
		c5 = iW
		goto a5
	}
	ai = 0
	goto l
d5:
	tv = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	tw = *(*int32)(unsafe.Add(a, uint32(tv+32)))
	tx = Fn1567(m, tw, ah)
	a = m.M
	iX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < iX {
		goto a6
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = iY
	if iY != 0 {
		goto a6
	}
	Fn2144(m, ah)
	a = m.M
a6:
	ai = base.B2i32(tx == 0)
	goto l
Q:
	s = -1
	goto r
P:
	ja = Fn4998(m, tA, i)
	a = m.M
	if ja != 0 {
		H = ja
		goto R
	}
	goto Q
cb:
	tO = *(*int32)(unsafe.Add(a, uint32(i1)))
	tP = *(*int32)(unsafe.Add(a, uint32(i2)))
	tQ = *(*int32)(unsafe.Add(a, uint32(i3)))
	tR = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = tR
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = tQ
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = tP
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = tO
	tS = *(*int32)(unsafe.Add(a, uint32(i0)))
	yc = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = yc
	yd = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = yd
	tT = Fn4969(m, l0, i, 8, tS, b+288)
	a = m.M
	if tT == 0 {
		c = bm
		goto a
	}
	tU = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = tU
	tV = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = tV
	tW = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = tW
	tX = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = tX
	ye = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ye
	yf = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = yf
	bn = b + 272
	tY = m.G0
	jl = 32
	t = tY - jl
	m.G0 = t
	jm = l0 + 4
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	tZ = *(*int32)(unsafe.Add(a, uint32(jn+jl)))
	if tZ != 0 {
		jq = jn
		goto d8
	}
	c9 = 0
	jo = Fn1558(m, c9)
	a = m.M
	jp = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jp+32))) = jo
	if jo == c9 {
		am = c9
		goto m
	}
	jq = jp
d8:
	t0 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	jr = *(*int32)(unsafe.Add(a, uint32(jq+36)))
	if jr == 0 {
		goto a7
	}
	js = 0
	jt = Fn2466(m, jr, i)
	a = m.M
	if jt < js {
		am = js
		goto m
	}
	if jt != 0 {
		goto a7
	}
	ju = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ju {
		da = i
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ju + 1
	da = i
a8:
	t1 = *(*int32)(unsafe.Add(a, uint32(bn)))
	t2 = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	t3 = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	t4 = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	*(*int32)(unsafe.Add(a, uint32(t+16))) = t4
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = t3
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = t2
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = t1
	*(*int32)(unsafe.Add(a, uint32(t))) = da
	al = Fn4647(m, 17030185, t)
	a = m.M
	if al != 0 {
		goto d9
	}
	am = 0
m:
	m.G0 = t + 32
	if am == 0 {
		c = bm
		goto a
	}
	jy = i5 + 1
	t8 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if t8 <= jy {
		goto b
	}
	c6 = c6 + 4
	i5 = jy
	goto ca
cc:
	if s&16 != 0 {
		c8 = 16885799
		goto V
	}
	if s&256 != 0 {
		goto ea
	}
	jj = 16885847
eb:
	c8 = jj
	goto V
ea:
	jj = 16895026
	goto eb
a7:
	jv = Fn4998(m, t0, i)
	a = m.M
	if jv != 0 {
		da = jv
		goto a8
	}
	am = 0
	goto m
d9:
	t5 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	t6 = *(*int32)(unsafe.Add(a, uint32(t5+32)))
	t7 = Fn1567(m, t6, al)
	a = m.M
	jw = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < jw {
		goto a9
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = jx
	if jx != 0 {
		goto a9
	}
	Fn2144(m, al)
	a = m.M
a9:
	am = base.B2i32(t7 == 0)
	goto m
ba:
	uA = 0
	uB = *(*int32)(unsafe.Add(a, _consts[28]))
	Fn4116(m, uB, jK)
	a = m.M
	uC = *(*int32)(unsafe.Add(a, uint32(l0)))
	jL = 1
	Fn4160(m, uC, ux, uv+jL, uw, uu+jL)
	a = m.M
	jM = uA
	goto b3
b2:
	uz = Fn3172(m, de, 16966298)
	a = m.M
	if uz == 0 {
		goto K
	}
	jK = 16966284
	goto ba
b1:
	uy = Fn3172(m, de, 16966298)
	a = m.M
	if uy == 0 {
		goto K
	}
	jK = 16966257
	goto ba
q:
	bs = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if bs == 0 {
		goto bb
	}
	uM = *(*int32)(unsafe.Add(a, uint32(bs)))
	if uM < 1 {
		goto bb
	}
	jV = 0
	dk = bs + 8
	jW = jV
ec:
	uN = *(*int32)(unsafe.Add(a, uint32(dk)))
	uO = Fn4966(m, l0, uN)
	a = m.M
	if uO == 0 {
		c = jV
		goto a
	}
	jX = jW + 1
	uP = *(*int32)(unsafe.Add(a, uint32(bs)))
	if jX < uP {
		dk = dk + 4
		jW = jX
		goto ec
	}
bb:
	dl = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if dl == 0 {
		goto n
	}
	uQ = *(*int32)(unsafe.Add(a, uint32(dl)))
	if uQ < 1 {
		goto n
	}
	bt = 0
	dm = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	uR = *(*int32)(unsafe.Add(a, uint32(dm+24)))
	uS = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	jY = *(*int32)(unsafe.Add(a, uint32(dm+12)))
	if jY == bt {
		bu = bt
		goto D
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	if jZ < 1 {
		bu = 0
		goto D
	}
	uT = *(*int32)(unsafe.Add(a, uint32(dm+16)))
	dn = uT + 8
	j0 = jZ
ed:
	uU = *(*int32)(unsafe.Add(a, uint32(dn)))
	if uU != 0 {
		goto ee
	}
	j1 = j0 + -1
	if j1 != 0 {
		dn = dn + 4
		j0 = j1
		goto ed
	}
	bu = 0
D:
	uV = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = uV
	uW = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = uW
	uX = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = uX
	uY = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = uY
	uZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	yk = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = yk
	yl = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = yl
	u0 = Fn4971(m, l0, uS, dl, base.B2i32(uR != bt), bu, uZ, b+368)
	a = m.M
	if u0 == 0 {
		c = bt
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if bv == 0 {
		goto n
	}
	u1 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if u1 < 1 {
		goto n
	}
	j2 = 0
	do = bv + 8
	j3 = j2
ef:
	u2 = *(*int32)(unsafe.Add(a, uint32(do)))
	u3 = Fn4972(m, l0, u2)
	a = m.M
	if u3 == 0 {
		c = j2
		goto a
	}
	j4 = j3 + 1
	u4 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if j4 < u4 {
		do = do + 4
		j3 = j4
		goto ef
	}
n:
	u5 = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = u5
	u6 = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = u6
	u7 = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = u7
	u8 = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = u8
	u9 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ym = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ym
	yn = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = yn
	k = 0
	e = Fn4963(m, l0, u9, k, l1, b+352)
	a = m.M
	if e == k {
		c = k
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	ao = 0
	if dp == ao {
		ap = ao
		goto o
	}
	va = *(*int32)(unsafe.Add(a, uint32(dp)))
	if va == 0 {
		ap = ao
		goto o
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(dp+8)))
	vb = *(*int32)(unsafe.Add(a, uint32(j5)))
	if vb != 25 {
		ap = ao
		goto o
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(j5+4)))
	vc = *(*int32)(unsafe.Add(a, uint32(j6)))
	if vc != 22 {
		ap = ao
		goto o
	}
	j7 = 4
	j8 = *(*int32)(unsafe.Add(a, uint32(j6+j7)))
	vd = *(*int32)(unsafe.Add(a, uint32(j8+j7)))
	if vd == 20225472 {
		goto eg
	}
	j9 = 0
eh:
	ap = j9
o:
	if ap == 0 {
		goto ei
	}
	ka = e + 60
	ve = int32(*(*uint16)(unsafe.Add(a, uint32(ka))))
	vf = ve | 256
	*(*uint16)(unsafe.Add(a, uint32(ka))) = uint16(vf)
ei:
	vg = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	vh = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	vi = Fn4973(m, l0, l1, vg, vh, e)
	a = m.M
	if vi != 0 {
		goto ej
	}
	kb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < kb {
		c = k
		goto a
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = kc
	if kc != 0 {
		c = k
		goto a
	}
	Fn2144(m, e)
	a = m.M
	c = k
	goto a
M:
	jU = jR + 1
	if jU < dj {
		di = di + 4
		jR = jU
		jS = dj
		goto b5
	}
	goto q
b6:
	uL = *(*int32)(unsafe.Add(a, uint32(br)))
	dj = uL
	goto M
ee:
	bu = 1
	goto D
eg:
	j9 = j8
	goto eh
ej:
	kd = 0
	vj = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	vk = Fn1567(m, vj, e)
	a = m.M
	if vk < kd {
		u = kd
		goto d
	}
	ke = l0 + 4
	aq = *(*int32)(unsafe.Add(a, uint32(ke)))
	if aq == 0 {
		goto E
	}
	kf = 64
	vl = *(*int32)(unsafe.Add(a, uint32(aq+kf)))
	*(*int32)(unsafe.Add(a, uint32(e+kf))) = vl
	bw = *(*int32)(unsafe.Add(a, uint32(aq+36)))
	if bw == 0 {
		goto E
	}
	vm = *(*int32)(unsafe.Add(a, uint32(e+40)))
	if vm == 1 {
		goto E
	}
	kg = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < kg {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = kg + 1
ek:
	*(*int32)(unsafe.Add(a, uint32(e+36))) = bw
E:
	*(*int32)(unsafe.Add(a, uint32(ke))) = e
	bx = 1
	kh = *(*int32)(unsafe.Add(a, uint32(e+40)))
	vn = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	vo = int32(*(*uint8)(unsafe.Add(a, uint32(vn)+3)))
	if vo&bx == 0 {
		goto el
	}
	if kh == 3 {
		u = bx
		goto d
	}
el:
	if kh != 2 {
		goto em
	}
	vp = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = vp
em:
	if aq == 0 {
		u = bx
		goto d
	}
	vq = *(*int32)(unsafe.Add(a, uint32(aq+28)))
	vr = Fn1567(m, vq, e)
	a = m.M
	if -1 < vr {
		u = bx
		goto d
	}
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = dq
	ki = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ar = *(*int32)(unsafe.Add(a, uint32(ki+8)))
	if ar == dq {
		u = dq
		goto d
	}
	dr = 0
	vs = Fn1573(m, ki, ar+-1, ar, dr)
	a = m.M
	if ar == 1 {
		u = dr
		goto d
	}
	if vs < 0 {
		u = dr
		goto d
	}
	vt = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	vu = *(*int32)(unsafe.Add(a, uint32(vt+12)))
	vv = *(*int32)(unsafe.Add(a, uint32(vu+ar<<2+-8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = vv
	u = 0
d:
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	if u != 0 {
		goto en
	}
	if 1073741823 < by {
		c = k
		goto a
	}
	kj = by + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = kj
	if kj != 0 {
		c = k
		goto a
	}
	Fn2144(m, e)
	a = m.M
	c = k
	goto a
en:
	if 1073741823 < by {
		goto bc
	}
	kk = by + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = kk
	if kk != 0 {
		goto bc
	}
	Fn2144(m, e)
	a = m.M
bc:
	vw = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	kl = vw + 52
	vx = int32(*(*uint8)(unsafe.Add(a, uint32(kl))))
	vy = vx | 2
	*(*uint8)(unsafe.Add(a, uint32(kl))) = uint8(vy)
	vz = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	vA = Fn4974(m, l0, vz)
	a = m.M
	if vA == 0 {
		c = k
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if bz == 0 {
		goto bd
	}
	vB = *(*int32)(unsafe.Add(a, uint32(bz)))
	if vB < 1 {
		goto bd
	}
	ds = bz + 8
	km = 0
eo:
	vC = *(*int32)(unsafe.Add(a, uint32(ds)))
	vD = Fn4965(m, l0, vC)
	a = m.M
	if vD == 0 {
		goto ep
	}
	kn = km + 1
	vE = *(*int32)(unsafe.Add(a, uint32(bz)))
	if !(vE <= kn) {
		ds = ds + 4
		km = kn
		goto eo
	}
bd:
	ko = 0
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	as = *(*int32)(unsafe.Add(a, uint32(kp+8)))
	if as != 0 {
		goto eq
	}
	kr = 1
er:
	if kr == 0 {
		c = k
		goto a
	}
	ks = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if ks == 0 {
		goto b
	}
	vJ = *(*int32)(unsafe.Add(a, uint32(ks)))
	if vJ < 1 {
		goto b
	}
	kt = 0
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	at = *(*int32)(unsafe.Add(a, uint32(ku+8)))
	if at != 0 {
		goto es
	}
	kw = 1
et:
	if kw != 0 {
		goto b
	}
	c = k
	goto a
ep:
	c = 0
	goto a
eq:
	kq = 0
	vF = Fn1573(m, kp, as+-1, as, kq)
	a = m.M
	if vF < kq {
		du = ko
		goto be
	}
	dt = 1
	if as == dt {
		du = dt
		goto be
	}
	vG = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	vH = *(*int32)(unsafe.Add(a, uint32(vG+12)))
	vI = *(*int32)(unsafe.Add(a, uint32(vH+as<<2+-8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = vI
	du = dt
be:
	kr = du
	goto er
es:
	kv = 0
	vK = Fn1573(m, ku, at+-1, at, kv)
	a = m.M
	if vK < kv {
		dw = kt
		goto bf
	}
	dv = 1
	if at == dv {
		dw = dv
		goto bf
	}
	vL = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	vM = *(*int32)(unsafe.Add(a, uint32(vL+12)))
	vN = *(*int32)(unsafe.Add(a, uint32(vM+at<<2+-8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = vN
	dw = dv
bf:
	kw = dw
	goto et
bW:
	wB = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	wC = Fn4966(m, l0, wB)
	a = m.M
	if wC == 0 {
		c = 0
		goto a
	}
	kS = 0
	wD = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	wE = Fn4966(m, l0, wD)
	a = m.M
	if wE == kS {
		c = kS
		goto a
	}
	wF = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	kT = wF + 60
	kU = int32(*(*uint16)(unsafe.Add(a, uint32(kT))))
	wG = kU | 2048
	*(*uint16)(unsafe.Add(a, uint32(kT))) = uint16(wG)
	bE = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if bE == 0 {
		goto bg
	}
	wH = *(*int32)(unsafe.Add(a, uint32(bE)))
	if wH < 1 {
		goto bg
	}
	kV = 0
	dA = bE + 8
	kW = kV
eu:
	wI = *(*int32)(unsafe.Add(a, uint32(dA)))
	wJ = Fn4965(m, l0, wI)
	a = m.M
	if wJ == 0 {
		c = kV
		goto a
	}
	kX = kW + 1
	wK = *(*int32)(unsafe.Add(a, uint32(bE)))
	if kX < wK {
		dA = dA + 4
		kW = kX
		goto eu
	}
bg:
	bF = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if bF == 0 {
		goto bh
	}
	wL = *(*int32)(unsafe.Add(a, uint32(bF)))
	if wL < 1 {
		goto bh
	}
	kY = 0
	dB = bF + 8
	kZ = kY
ev:
	wM = *(*int32)(unsafe.Add(a, uint32(dB)))
	wN = Fn4965(m, l0, wM)
	a = m.M
	if wN == 0 {
		c = kY
		goto a
	}
	k0 = kZ + 1
	wO = *(*int32)(unsafe.Add(a, uint32(bF)))
	if k0 < wO {
		dB = dB + 4
		kZ = k0
		goto ev
	}
bh:
	wP = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	k1 = wP + 60
	wQ = int32(*(*uint16)(unsafe.Add(a, uint32(k1))))
	wR = wQ&63487 | kU&2048
	*(*uint16)(unsafe.Add(a, uint32(k1))) = uint16(wR)
	goto b
bT:
	k8 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if k8 == 0 {
		goto b
	}
	w9 = Fn4966(m, l0, k8)
	a = m.M
	if w9 != 0 {
		goto b
	}
	c = 0
	goto a
bM:
	lb = 128
	goto bN
bP:
	le = 0
	xq = Fn1573(m, ld, ax+-1, ax, le)
	a = m.M
	if xq < le {
		dE = lc
		goto bi
	}
	dD = 1
	if ax == dD {
		dE = dD
		goto bi
	}
	xr = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	xs = *(*int32)(unsafe.Add(a, uint32(xr+12)))
	xt = *(*int32)(unsafe.Add(a, uint32(xs+ax<<2+-8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = xt
	dE = dD
bi:
	lf = dE
	goto bQ
bR:
	li = 0
	xu = Fn1573(m, lh, ay+-1, ay, li)
	a = m.M
	if xu < li {
		dG = lg
		goto bj
	}
	dF = 1
	if ay == dF {
		dG = dF
		goto bj
	}
	xv = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	xw = *(*int32)(unsafe.Add(a, uint32(xv+12)))
	xx = *(*int32)(unsafe.Add(a, uint32(xw+ay<<2+-8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = xx
	dG = dF
bj:
	lj = dG
	goto bS
}
func Fn4979(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, b, i, y, c, j, k, l, n, o, p, e, q, z, r, A int32
	var s, B, f, C, D, E, t, F, G, g, h, u, v, w, H, I int32
	var J, d int32
	var K, L int64
	x = m.G0
	b = x - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if i == 0 {
		goto e
	}
	y = Fn4966(m, l0, i)
	a = m.M
	if y == 0 {
		goto a
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if c == 0 {
		goto c
	}
	j = 16
	k = *(*int32)(unsafe.Add(a, uint32(l1+j)))
	l = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	n = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	o = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	p = 16966298
	e = 0
	q = *(*int32)(unsafe.Add(a, uint32(c+j)))
	if q&64 == e {
		f = e
		goto d
	}
	z = Fn12685(m, p)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if z != r {
		f = e
		goto d
	}
	if q&32 == 0 {
		goto f
	}
	s = c + 20
g:
	B = Fn12675(m, s, p, r)
	a = m.M
	f = base.B2i32(B == 0)
d:
	if f == 0 {
		goto h
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[28]))
	Fn4116(m, D, 16966257)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = 1
	Fn4157(m, E, k, n+t, l, o+t)
	a = m.M
	d = C
b:
	m.G0 = b + 32
	return d
a:
	d = 0
	goto b
c:
	g = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if g != 0 {
		goto i
	}
	d = 1
	goto b
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	K = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	G = Fn4969(m, l0, c, 2, F, b)
	a = m.M
	if G == 0 {
		goto a
	}
	goto c
f:
	A = *(*int32)(unsafe.Add(a, uint32(c+28)))
	s = A
	goto g
i:
	h = g + 8
	u = -1
j:
	v = 1
	w = u + v
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if H <= w {
		d = v
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	J = Fn4965(m, l0, I)
	a = m.M
	if J != 0 {
		h = h + 4
		u = w
		goto j
	}
	goto a
	goto a
}
func Fn5570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, ac, ct, cu, d4, b, d5, d6, h, d7, ad, ae, d8, d9, U, ea int32
	var cv, af, cw, cx, B, eb, cy, cz, aN, aO, cA, p, cB, ec, ed, cC int32
	var cD, d, ee, ef, eg, aP, eh, ei, C, cE, cF, ej, n, ek, ag, el int32
	var em, en, eo, ep, cG, eq, cH, er, es, cI, et, eu, D, cJ, cK, ev int32
	var o, ew, ah, ex, ey, ez, eA, eB, cL, eC, cM, eD, eE, cN, eF, eG int32
	var ai, aQ, eH, eI, eJ, aR, aS, eK, eL, eM, aT, eN, eO, eP, aU, aj int32
	var aV, eQ, eR, eS, aW, aX, eT, eU, eV, aY, eW, eX, eY, aZ, ak, a0 int32
	var eZ, e0, e1, a1, a2, e2, e3, e4, a3, a4, e5, e6, e7, a5, e8, e9 int32
	var fa, a6, al, a7, fb, fc, fd, a8, fe, ff, fg, a9, E, fh, fi, fj int32
	var cO, cP, cQ, am, ba, fk, fl, fm, bb, bc, fn, fo, fp, bd, be, fq int32
	var fr, fs, bf, bg, ft, fu, fv, bh, bi, fw, fx, fy, bj, bk, fz, fA int32
	var fB, bl, fC, fD, fE, bm, F, fF, fG, fH, cR, cS, cT, an, bn, fI int32
	var fJ, fK, bo, bp, fL, fM, fN, bq, br, fO, fP, fQ, bs, bt, fR, fS int32
	var fT, bu, bv, fU, fV, fW, bw, bx, fX, fY, fZ, by, bz, f0, f1, f2 int32
	var bA, f3, f4, f5, bB, G, f6, f7, f8, cU, cV, cW, cX, f9, c, ga int32
	var gb, gc, bC, ao, k, gd, ap, aq, ge, gf, V, gg, cY, ar, cZ, c0 int32
	var H, gh, c1, c2, bD, bE, c3, q, c4, gi, gj, c5, c6, gk, gl, gm int32
	var bF, gn, gp, gq, bG, as, bH, c7, c8, at, I, au, gr, gs, gt, bI int32
	var gu, gv, gw, bJ, c9, gx, gy, gz, bK, j, da, gA, av, aw, gB, gC int32
	var W, gD, db, ax, dc, dd, J, gE, de, df, bL, bM, dg, r, dh, gF int32
	var gG, di, dj, gH, gI, gJ, bN, K, gK, gL, gM, bO, dk, gN, gO, gP int32
	var bP, bQ, dl, L, ay, az, gQ, gR, gS, bR, gT, gU, gV, bS, dm, bT int32
	var i, N, gW, gX, gY, bU, gZ, g0, g1, bV, s, g2, g3, g4, bW, g5 int32
	var g6, g7, bX, x, dn, aA, O, aB, g8, g9, ha, bY, hb, hc, hd, bZ int32
	var do, X, dp, P, he, hf, hg, b0, hh, hi, hj, aC, hk, dq, aD, dr int32
	var ds, dt, du, b1, aE, dv, Q, u, hl, hm, dw, dx, dy, b2, Y, dz int32
	var Z, dA, hn, b3, ho, b4, R, dB, dC, hp, dD, hq, hr, hs, ht, b5 int32
	var t, hu, v, b6, l, hv, hw, hx, hy, y, dE, hz, dF, dG, dH, f int32
	var dI, dJ, S, b7, aF, hA, hB, dK, hC, hD, b8, b9, ca, cb, dL, hE int32
	var dM, dN, aG, aH, aI, hF, hG, hH, hI, cc, cd, dO, ce, cf, hJ, dP int32
	var dQ, dR, dS, T, cg, aJ, dT, hK, dU, hL, hM, hN, ch, ci, cj, ck int32
	var dV, hO, dW, cl, hP, g, cm, dX, cn, hQ, hR, dY, hS, dZ, hT, co int32
	var hU, cp, hV, cq, hW, hX, hY, hZ, aK, aL, z, aM, d0, d1, A, h0 int32
	var cr, cs, aa, d2, d3, w int32
	var ab int64
	_, _, _, _, _, _, _, _, _, _, _ = ea, eb, ep, et, eB, eF, gg, gh, gD, gE, hZ
	e = m.G0
	ac = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	ct = ac & 32
	if ct == 0 {
		goto az
	}
	if ac&64 != 0 {
		goto aA
	}
	cu = 28
aB:
	b = l2 + cu
aC:
	if -1 < l3 {
		goto aD
	}
	d5 = 0
	d6 = *(*int32)(unsafe.Add(a, _consts[30]))
	Fn4116(m, d6, 16908558)
	a = m.M
	m.G0 = e
	return d5
az:
	d4 = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	b = d4
	goto aC
aA:
	cu = 20
	goto aB
aD:
	h = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if l3 < h {
		goto aE
	}
	if 1029 < uint32(l3+5) {
		goto aF
	}
	p = l3<<4 + 20252432
g:
	if p != 0 {
		goto aG
	}
	m.G0 = e
	return 0
b:
	m.G0 = e
	return w
aE:
	d = int32(uint32(ac)>>2) & 7
	switch d + -1 {
	case 0:
		goto aH
	case 1:
		goto aI
	default:
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b+l3<<2)))
	aP = eg
r:
	switch aP + -34 {
	case 0:
		goto aJ
	default:
	case 11:
		goto aK
	case 39:
		goto aL
	case 44:
		goto aM
	case 57:
		goto aN
	case 68:
		goto aO
	case 76:
		goto aP
	case 82:
		goto aQ
	case 89:
		goto aR
	}
a:
	if ct == 0 {
		goto aS
	}
	if ac&64 != 0 {
		goto aT
	}
	cX = 28
aU:
	c = l2 + cX
aV:
	switch d + -1 {
	case 0:
		goto aW
	case 1:
		goto aX
	default:
	}
	gc = *(*int32)(unsafe.Add(a, uint32(c+l3<<2)))
	bC = gc
s:
	ao = h + -1
	if bC != 45 {
		k = l3
		goto aY
	}
	if uint32(ao) <= uint32(l3) {
		goto aZ
	}
	k = l3 + 1
aY:
	switch d + -1 {
	case 0:
		goto a0
	case 1:
		goto a1
	default:
	}
	gm = *(*int32)(unsafe.Add(a, uint32(c+k<<2)))
	bF = gm
t:
	if uint32(bF) < 49 {
		goto u
	}
	switch d + -1 {
	case 0:
		goto a2
	case 1:
		goto a3
	default:
	}
	gq = *(*int32)(unsafe.Add(a, uint32(c+k<<2)))
	bG = gq
v:
	if 57 < uint32(bG) {
		goto u
	}
	as = k + 1
	if uint32(as) < uint32(h) {
		goto a4
	}
	bH = as
a5:
	if h <= as {
		j = bH
		goto h
	}
	c7 = 2
	c8 = d + -1
	at = k<<1 + c + c7
	I = as
	au = k<<(uint(c7)%32) + 4
a6:
	switch c8 {
	case 0:
		goto a7
	case 1:
		goto a8
	default:
	}
	gt = *(*int32)(unsafe.Add(a, uint32(c+au)))
	bI = gt
w:
	if 48 <= uint32(bI) {
		goto a9
	}
	j = I
h:
	da = 1
	if ao <= j {
		i = j
		N = da
		goto f
	}
	switch d + -1 {
	case 0:
		goto ba
	case 1:
		goto bb
	default:
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(c+j<<2)))
	bN = gJ
x:
	if bN != 46 {
		i = j
		N = da
		goto f
	}
	K = j + 1
	switch d + -1 {
	case 0:
		goto bc
	case 1:
		goto bd
	default:
	}
	gM = *(*int32)(unsafe.Add(a, uint32(c+K<<2)))
	bO = gM
y:
	dk = 1
	if uint32(bO) < 48 {
		i = j
		N = dk
		goto f
	}
	switch d + -1 {
	case 0:
		goto be
	case 1:
		goto bf
	default:
	}
	gP = *(*int32)(unsafe.Add(a, uint32(c+K<<2)))
	bP = gP
z:
	if 57 < uint32(bP) {
		i = j
		N = dk
		goto f
	}
	bQ = j + 2
	if h <= bQ {
		bT = bQ
		goto k
	}
	dl = d + -1
	L = bQ
	ay = j<<1 + 4
	az = j<<2 + c + 8
bg:
	switch dl {
	case 0:
		goto bh
	case 1:
		goto bi
	default:
	}
	gS = *(*int32)(unsafe.Add(a, uint32(az)))
	bR = gS
A:
	if uint32(bR) < 48 {
		bT = L
		goto k
	}
	switch dl {
	case 0:
		goto bj
	case 1:
		goto bk
	default:
	}
	gV = *(*int32)(unsafe.Add(a, uint32(az)))
	bS = gV
B:
	if 57 < uint32(bS) {
		bT = L
		goto k
	}
	dm = L + 1
	if h != dm {
		L = dm
		ay = ay + 2
		az = az + 4
		goto bg
	}
	aD = h
C:
	dr = 0
	ds = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if ds != 20182860 {
		b1 = ds
		aE = aD
		dv = dr
		goto D
	}
	v = aD
	b6 = dr
E:
	l = v - l3
	if -1 < l {
		goto bl
	}
	hv = 0
	hw = *(*int32)(unsafe.Add(a, _consts[29]))
	Fn4116(m, hw, 16907759)
	a = m.M
	f = hv
l:
	if f == 0 {
		w = 0
		goto b
	}
	if l < 1 {
		goto c
	}
	switch d + -1 {
	case 0:
		goto bm
	case 1:
		goto bn
	default:
	}
	dR = l & 3
	dS = l3 << 2
	if 4294967292 < uint32(l3-v) {
		ci = 0
		goto bo
	}
	T = c + dS
	cg = 0
bp:
	aJ = f + cg
	dT = 16
	hK = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*uint8)(unsafe.Add(a, uint32(aJ+dT))) = uint8(hK)
	dU = 4
	hL = *(*int32)(unsafe.Add(a, uint32(T+dU)))
	*(*uint8)(unsafe.Add(a, uint32(aJ+17))) = uint8(hL)
	hM = *(*int32)(unsafe.Add(a, uint32(T+8)))
	*(*uint8)(unsafe.Add(a, uint32(aJ+18))) = uint8(hM)
	hN = *(*int32)(unsafe.Add(a, uint32(T+12)))
	*(*uint8)(unsafe.Add(a, uint32(aJ+19))) = uint8(hN)
	ch = cg + dU
	if l&2147483644 != ch {
		T = T + dT
		cg = ch
		goto bp
	}
	if dR == 0 {
		goto c
	}
	ci = ch
bo:
	cj = ci + f + 16
	ck = c + (ci<<2 + dS)
	dV = dR
bq:
	hO = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*uint8)(unsafe.Add(a, uint32(cj))) = uint8(hO)
	dW = dV + -1
	if dW != 0 {
		cj = cj + 1
		ck = ck + 4
		dV = dW
		goto bq
	}
c:
	if b6 != 0 {
		goto br
	}
	cl = 0
	hP = m.G0
	g = hP - 64
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = cl
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = ab
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = ab
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = ab
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ab
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ab
	cm = *(*int32)(unsafe.Add(a, uint32(f+4)))
	dX = *(*int32)(unsafe.Add(a, uint32(cm+84)))
	if dX&268435456 == cl {
		goto bs
	}
	cn = Fn3150(m, f)
	a = m.M
	if cn == 0 {
		A = cl
		goto d
	}
	hQ = Fn3114(m, cn, g+60)
	a = m.M
	hR = *(*int32)(unsafe.Add(a, uint32(g)+60))
	aK = hQ
	aL = hR
	z = cn
m:
	aM = Fn5196(m, aK, aL, 16802750, f, f, 549)
	a = m.M
	Fn515(m, g+16)
	a = m.M
	if z == 0 {
		A = aM
		goto d
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d0 {
		A = aM
		goto d
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d1
	if d1 != 0 {
		A = aM
		goto d
	}
	Fn2144(m, z)
	a = m.M
	A = aM
d:
	m.G0 = g + 64
	cr = A
	cs = v
	aa = f
F:
	d2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d2 {
		goto G
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = d3
	if d3 != 0 {
		goto G
	}
	Fn2144(m, aa)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(l4))) = cs
	w = cr
	goto b
aG:
	cB = 0
	ec = *(*int32)(unsafe.Add(a, _consts[31]))
	ed = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4107(m, ed, ec, p)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cC {
		w = cB
		goto b
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cD
	if cD != 0 {
		w = cB
		goto b
	}
	Fn2144(m, p)
	a = m.M
	m.G0 = e
	return 0
aF:
	if 2147483646 < uint32(l3+1073741823) {
		goto bt
	}
	d7 = 0
	ad = *(*int32)(unsafe.Add(a, _consts[3]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[32])))
	if ae == d7 {
		goto bu
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[32]))) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[33]))) = d9 + -1
	Fn2197(m, ae)
	a = m.M
	af = ae
bv:
	cw = l3 >> 31
	*(*int32)(unsafe.Add(a, uint32(af+12))) = l3 ^ cw - cw
	cx = 8
	*(*int32)(unsafe.Add(a, uint32(af+cx))) = int32(uint32(l3)>>30)&2 | cx
	p = af
	goto g
bt:
	B = Fn2372(m, 20)
	a = m.M
	if B != 0 {
		goto bw
	}
	eb = Fn4137(m)
	a = m.M
	p = 0
	goto g
bu:
	U = Fn2372(m, 16)
	a = m.M
	if U == 0 {
		ea = Fn4137(m)
		a = m.M
		p = 0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(U+4))) = 20189268
	cv = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < cv {
		goto bx
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = cv + 1
bx:
	Fn2197(m, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U+8))) = 1
	af = U
	goto bv
bw:
	cy = l3 >> 31
	*(*int32)(unsafe.Add(a, uint32(B+4))) = 20189268
	cz = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < cz {
		goto by
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = cz + 1
by:
	Fn2197(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B+8))) = int32(uint32(l3)>>30)&2 | 16
	aN = B + 12
	aO = l3 ^ cy - cy
bz:
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO & 1073741823
	cA = int32(uint32(aO) >> 30)
	if cA != 0 {
		aN = aN + 4
		aO = cA
		goto bz
	}
	p = B
	goto g
aI:
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(b+l3<<1))))
	aP = ef
	goto r
aH:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(b+l3))))
	aP = ee
	goto r
aK:
	an = l3 + 8
	if h <= an {
		goto a
	}
	bn = l3 + 1
	switch d + -1 {
	case 0:
		goto bA
	case 1:
		goto bB
	default:
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b+bn<<2)))
	bo = fK
H:
	if bo != 73 {
		goto a
	}
	bp = l3 + 2
	switch d + -1 {
	case 0:
		goto bC
	case 1:
		goto bD
	default:
	}
	fN = *(*int32)(unsafe.Add(a, uint32(b+bp<<2)))
	bq = fN
I:
	if bq != 110 {
		goto a
	}
	br = l3 + 3
	switch d + -1 {
	case 0:
		goto bE
	case 1:
		goto bF
	default:
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(b+br<<2)))
	bs = fQ
J:
	if bs != 102 {
		goto a
	}
	bt = l3 + 4
	switch d + -1 {
	case 0:
		goto bG
	case 1:
		goto bH
	default:
	}
	fT = *(*int32)(unsafe.Add(a, uint32(b+bt<<2)))
	bu = fT
K:
	if bu != 105 {
		goto a
	}
	bv = l3 + 5
	switch d + -1 {
	case 0:
		goto bI
	case 1:
		goto bJ
	default:
	}
	fW = *(*int32)(unsafe.Add(a, uint32(b+bv<<2)))
	bw = fW
L:
	if bw != 110 {
		goto a
	}
	bx = l3 + 6
	switch d + -1 {
	case 0:
		goto bK
	case 1:
		goto bL
	default:
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(b+bx<<2)))
	by = fZ
M:
	if by != 105 {
		goto a
	}
	bz = l3 + 7
	switch d + -1 {
	case 0:
		goto bM
	case 1:
		goto bN
	default:
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(b+bz<<2)))
	bA = f2
N:
	if bA != 116 {
		goto a
	}
	switch d + -1 {
	case 0:
		goto bO
	case 1:
		goto bP
	default:
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(b+an<<2)))
	bB = f5
O:
	if bB != 121 {
		goto a
	}
	G = Fn3211(m, 16782054)
	a = m.M
	if G != 0 {
		goto bQ
	}
	cW = 0
bR:
	m.G0 = e
	return cW
aL:
	am = l3 + 7
	if h <= am {
		goto a
	}
	ba = l3 + 1
	switch d + -1 {
	case 0:
		goto bS
	case 1:
		goto bT
	default:
	}
	fm = *(*int32)(unsafe.Add(a, uint32(b+ba<<2)))
	bb = fm
P:
	if bb != 110 {
		goto a
	}
	bc = l3 + 2
	switch d + -1 {
	case 0:
		goto bU
	case 1:
		goto bV
	default:
	}
	fp = *(*int32)(unsafe.Add(a, uint32(b+bc<<2)))
	bd = fp
Q:
	if bd != 102 {
		goto a
	}
	be = l3 + 3
	switch d + -1 {
	case 0:
		goto bW
	case 1:
		goto bX
	default:
	}
	fs = *(*int32)(unsafe.Add(a, uint32(b+be<<2)))
	bf = fs
R:
	if bf != 105 {
		goto a
	}
	bg = l3 + 4
	switch d + -1 {
	case 0:
		goto bY
	case 1:
		goto bZ
	default:
	}
	fv = *(*int32)(unsafe.Add(a, uint32(b+bg<<2)))
	bh = fv
S:
	if bh != 110 {
		goto a
	}
	bi = l3 + 5
	switch d + -1 {
	case 0:
		goto b0
	case 1:
		goto b1
	default:
	}
	fy = *(*int32)(unsafe.Add(a, uint32(b+bi<<2)))
	bj = fy
T:
	if bj != 105 {
		goto a
	}
	bk = l3 + 6
	switch d + -1 {
	case 0:
		goto b2
	case 1:
		goto b3
	default:
	}
	fB = *(*int32)(unsafe.Add(a, uint32(b+bk<<2)))
	bl = fB
U:
	if bl != 116 {
		goto a
	}
	switch d + -1 {
	case 0:
		goto b4
	case 1:
		goto b5
	default:
	}
	fE = *(*int32)(unsafe.Add(a, uint32(b+am<<2)))
	bm = fE
V:
	if bm != 121 {
		goto a
	}
	F = Fn3211(m, 16782055)
	a = m.M
	if F != 0 {
		goto b6
	}
	cT = 0
b7:
	m.G0 = e
	return cT
aM:
	al = l3 + 2
	if h <= al {
		goto a
	}
	a7 = l3 + 1
	switch d + -1 {
	case 0:
		goto b8
	case 1:
		goto b9
	default:
	}
	fd = *(*int32)(unsafe.Add(a, uint32(b+a7<<2)))
	a8 = fd
W:
	if a8 != 97 {
		goto a
	}
	switch d + -1 {
	case 0:
		goto ca
	case 1:
		goto cb
	default:
	}
	fg = *(*int32)(unsafe.Add(a, uint32(b+al<<2)))
	a9 = fg
X:
	if a9 != 78 {
		goto a
	}
	E = Fn3211(m, 16985070)
	a = m.M
	if E != 0 {
		goto cc
	}
	cQ = 0
cd:
	m.G0 = e
	return cQ
aO:
	ak = l3 + 4
	if h <= ak {
		goto a
	}
	a0 = l3 + 1
	switch d + -1 {
	case 0:
		goto ce
	case 1:
		goto cf
	default:
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(b+a0<<2)))
	a1 = e1
Y:
	if a1 != 97 {
		goto a
	}
	a2 = l3 + 2
	switch d + -1 {
	case 0:
		goto cg
	case 1:
		goto ch
	default:
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(b+a2<<2)))
	a3 = e4
Z:
	if a3 != 108 {
		goto a
	}
	a4 = l3 + 3
	switch d + -1 {
	case 0:
		goto ci
	case 1:
		goto cj
	default:
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(b+a4<<2)))
	a5 = e7
aa:
	if a5 != 115 {
		goto a
	}
	switch d + -1 {
	case 0:
		goto ck
	case 1:
		goto cl
	default:
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b+ak<<2)))
	a6 = fa
ab:
	if a6 != 101 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = l3 + 5
	m.G0 = e
	return 20150632
aQ:
	aj = l3 + 3
	if h <= aj {
		goto a
	}
	aV = l3 + 1
	switch d + -1 {
	case 0:
		goto cm
	case 1:
		goto cn
	default:
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b+aV<<2)))
	aW = eS
ac:
	if aW != 114 {
		goto a
	}
	aX = l3 + 2
	switch d + -1 {
	case 0:
		goto co
	case 1:
		goto cp
	default:
	}
	eV = *(*int32)(unsafe.Add(a, uint32(b+aX<<2)))
	aY = eV
ad:
	if aY != 117 {
		goto a
	}
	switch d + -1 {
	case 0:
		goto cq
	case 1:
		goto cr
	default:
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b+aj<<2)))
	aZ = eY
ae:
	if aZ != 101 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = l3 + 4
	m.G0 = e
	return 20150616
aP:
	ai = l3 + 3
	if h <= ai {
		goto a
	}
	aQ = l3 + 1
	switch d + -1 {
	case 0:
		goto cs
	case 1:
		goto ct
	default:
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b+aQ<<2)))
	aR = eJ
af:
	if aR != 117 {
		goto a
	}
	aS = l3 + 2
	switch d + -1 {
	case 0:
		goto cu
	case 1:
		goto cv
	default:
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b+aS<<2)))
	aT = eM
ag:
	if aT != 108 {
		goto a
	}
	switch d + -1 {
	case 0:
		goto cw
	case 1:
		goto cx
	default:
	}
	eP = *(*int32)(unsafe.Add(a, uint32(b+ai<<2)))
	aU = eP
ah:
	if aU != 108 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = l3 + 4
	m.G0 = e
	return 20198636
aN:
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	cJ = *(*int32)(unsafe.Add(a, uint32(D+788)))
	if uint32(cJ) <= uint32(e) {
		goto n
	}
	if uint32(e) < uint32(cJ+-16384) {
		goto n
	}
	cK = 16902295
	ev = m.G0
	o = ev - 112
	m.G0 = o
	ew = *(*int32)(unsafe.Add(a, uint32(D+792)))
	if uint32(o) < uint32(ew) {
		goto cy
	}
	ah = D + 44
	ex = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ex != 0 {
		cM = 0
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = 1
	ey = *(*int32)(unsafe.Add(a, uint32(D+784)))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = cK
	ez = base.I32_div_s(ey-o, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ez
	eA = *(*int32)(unsafe.Add(a, _consts[27]))
	eB = Fn4108(m, D, eA, 16857192, o+16)
	a = m.M
	cL = -1
	eC = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = eC + cL
	cM = cL
cz:
	m.G0 = o + 112
	if cM == 0 {
		goto n
	}
	m.G0 = e
	return 0
aR:
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	cE = *(*int32)(unsafe.Add(a, uint32(C+788)))
	if uint32(cE) <= uint32(e) {
		goto o
	}
	if uint32(e) < uint32(cE+-16384) {
		goto o
	}
	cF = 16902346
	ej = m.G0
	n = ej - 112
	m.G0 = n
	ek = *(*int32)(unsafe.Add(a, uint32(C+792)))
	if uint32(n) < uint32(ek) {
		goto cA
	}
	ag = C + 44
	el = *(*int32)(unsafe.Add(a, uint32(ag)))
	if el != 0 {
		cH = 0
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = 1
	em = *(*int32)(unsafe.Add(a, uint32(C+784)))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = cF
	en = base.I32_div_s(em-n, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = en
	eo = *(*int32)(unsafe.Add(a, _consts[27]))
	ep = Fn4108(m, C, eo, 16857192, n+16)
	a = m.M
	cG = -1
	eq = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = eq + cG
	cH = cG
cB:
	m.G0 = n + 112
	if cH == 0 {
		goto o
	}
	m.G0 = e
	return 0
aJ:
	eh = int32(*(*int8)(unsafe.Add(a, uint32(l0+8))))
	ei = Fn5564(m, l2, l3+1, eh, l4)
	a = m.M
	m.G0 = e
	return ei
o:
	eu = Fn5573(m, l0, l1, l2, l3+1, l4)
	a = m.M
	m.G0 = e
	return eu
cA:
	er = *(*int32)(unsafe.Add(a, uint32(C+784)))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = cF
	es = base.I32_div_s(er-n, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(n))) = es
	cI = n + 32
	et = Fn12657(m, cI, 80, 16857148, n)
	a = m.M
	Fn4734(m, 16893317, cI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eG = Fn5574(m, l0, l1, l2, l3+1, l4)
	a = m.M
	m.G0 = e
	return eG
cy:
	eD = *(*int32)(unsafe.Add(a, uint32(D+784)))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = cK
	eE = base.I32_div_s(eD-o, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(o))) = eE
	cN = o + 32
	eF = Fn12657(m, cN, 80, 16857148, o)
	a = m.M
	Fn4734(m, 16893317, cN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(b+aQ<<1))))
	aR = eI
	goto af
cs:
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(b+aQ))))
	aR = eH
	goto af
cv:
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(b+aS<<1))))
	aT = eL
	goto ag
cu:
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(b+aS))))
	aT = eK
	goto ag
cx:
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(b+ai<<1))))
	aU = eO
	goto ah
cw:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(b+ai))))
	aU = eN
	goto ah
cn:
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(b+aV<<1))))
	aW = eR
	goto ac
cm:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(b+aV))))
	aW = eQ
	goto ac
cp:
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(b+aX<<1))))
	aY = eU
	goto ad
co:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(b+aX))))
	aY = eT
	goto ad
cr:
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(b+aj<<1))))
	aZ = eX
	goto ae
cq:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(b+aj))))
	aZ = eW
	goto ae
cf:
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(b+a0<<1))))
	a1 = e0
	goto Y
ce:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(b+a0))))
	a1 = eZ
	goto Y
ch:
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(b+a2<<1))))
	a3 = e3
	goto Z
cg:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(b+a2))))
	a3 = e2
	goto Z
cj:
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(b+a4<<1))))
	a5 = e6
	goto aa
ci:
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(b+a4))))
	a5 = e5
	goto aa
cl:
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(b+ak<<1))))
	a6 = e9
	goto ab
ck:
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+ak))))
	a6 = e8
	goto ab
b9:
	fc = int32(*(*uint16)(unsafe.Add(a, uint32(b+a7<<1))))
	a8 = fc
	goto W
b8:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(b+a7))))
	a8 = fb
	goto W
cb:
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(b+al<<1))))
	a9 = ff
	goto X
ca:
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(b+al))))
	a9 = fe
	goto X
cc:
	fh = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	fi = Fn862(m, fh, E)
	a = m.M
	fj = *(*int32)(unsafe.Add(a, uint32(E+8)))
	cO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cO {
		goto ai
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cP
	if cP != 0 {
		goto ai
	}
	Fn2144(m, E)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(l4))) = fj + l3
	cQ = fi
	goto cd
bT:
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(b+ba<<1))))
	bb = fl
	goto P
bS:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(b+ba))))
	bb = fk
	goto P
bV:
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(b+bc<<1))))
	bd = fo
	goto Q
bU:
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(b+bc))))
	bd = fn
	goto Q
bX:
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(b+be<<1))))
	bf = fr
	goto R
bW:
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(b+be))))
	bf = fq
	goto R
bZ:
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(b+bg<<1))))
	bh = fu
	goto S
bY:
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(b+bg))))
	bh = ft
	goto S
b1:
	fx = int32(*(*uint16)(unsafe.Add(a, uint32(b+bi<<1))))
	bj = fx
	goto T
b0:
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(b+bi))))
	bj = fw
	goto T
b3:
	fA = int32(*(*uint16)(unsafe.Add(a, uint32(b+bk<<1))))
	bl = fA
	goto U
b2:
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(b+bk))))
	bl = fz
	goto U
b5:
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(b+am<<1))))
	bm = fD
	goto V
b4:
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(b+am))))
	bm = fC
	goto V
b6:
	fF = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	fG = Fn862(m, fF, F)
	a = m.M
	fH = *(*int32)(unsafe.Add(a, uint32(F+8)))
	cR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cR {
		goto aj
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cS
	if cS != 0 {
		goto aj
	}
	Fn2144(m, F)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(l4))) = fH + l3
	cT = fG
	goto b7
bB:
	fJ = int32(*(*uint16)(unsafe.Add(a, uint32(b+bn<<1))))
	bo = fJ
	goto H
bA:
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(b+bn))))
	bo = fI
	goto H
bD:
	fM = int32(*(*uint16)(unsafe.Add(a, uint32(b+bp<<1))))
	bq = fM
	goto I
bC:
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(b+bp))))
	bq = fL
	goto I
bF:
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(b+br<<1))))
	bs = fP
	goto J
bE:
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(b+br))))
	bs = fO
	goto J
bH:
	fS = int32(*(*uint16)(unsafe.Add(a, uint32(b+bt<<1))))
	bu = fS
	goto K
bG:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(b+bt))))
	bu = fR
	goto K
bJ:
	fV = int32(*(*uint16)(unsafe.Add(a, uint32(b+bv<<1))))
	bw = fV
	goto L
bI:
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(b+bv))))
	bw = fU
	goto L
bL:
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(b+bx<<1))))
	by = fY
	goto M
bK:
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(b+bx))))
	by = fX
	goto M
bN:
	f1 = int32(*(*uint16)(unsafe.Add(a, uint32(b+bz<<1))))
	bA = f1
	goto N
bM:
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(b+bz))))
	bA = f0
	goto N
bP:
	f4 = int32(*(*uint16)(unsafe.Add(a, uint32(b+an<<1))))
	bB = f4
	goto O
bO:
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(b+an))))
	bB = f3
	goto O
bQ:
	f6 = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	f7 = Fn862(m, f6, G)
	a = m.M
	f8 = *(*int32)(unsafe.Add(a, uint32(G+8)))
	cU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cU {
		goto ak
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cV
	if cV != 0 {
		goto ak
	}
	Fn2144(m, G)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(l4))) = f8 + l3
	cW = f7
	goto bR
aS:
	f9 = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	c = f9
	goto aV
aT:
	cX = 20
	goto aU
aX:
	gb = int32(*(*uint16)(unsafe.Add(a, uint32(c+l3<<1))))
	bC = gb
	goto s
aW:
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(c+l3))))
	bC = ga
	goto s
a1:
	gl = int32(*(*uint16)(unsafe.Add(a, uint32(c+k<<1))))
	bF = gl
	goto t
a0:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(c+k))))
	bF = gk
	goto t
aZ:
	if 1029 < uint32(l3+5) {
		goto cC
	}
	q = l3<<4 + 20252432
i:
	if q == 0 {
		m.G0 = e
		return 0
	}
	c4 = 0
	gi = *(*int32)(unsafe.Add(a, _consts[31]))
	gj = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4107(m, gj, gi, q)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c5 {
		w = c4
		goto b
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c6
	if c6 != 0 {
		w = c4
		goto b
	}
	Fn2144(m, q)
	a = m.M
	m.G0 = e
	return 0
cC:
	if 2147483646 < uint32(l3+1073741823) {
		goto cD
	}
	gd = 0
	ap = *(*int32)(unsafe.Add(a, _consts[3]))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[32])))
	if aq == gd {
		goto cE
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[32]))) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[33]))) = gf + -1
	Fn2197(m, aq)
	a = m.M
	ar = aq
cF:
	cZ = l3 >> 31
	*(*int32)(unsafe.Add(a, uint32(ar+12))) = l3 ^ cZ - cZ
	c0 = 8
	*(*int32)(unsafe.Add(a, uint32(ar+c0))) = int32(uint32(l3)>>30)&2 | c0
	q = ar
	goto i
cD:
	H = Fn2372(m, 20)
	a = m.M
	if H != 0 {
		goto cG
	}
	gh = Fn4137(m)
	a = m.M
	q = 0
	goto i
cE:
	V = Fn2372(m, 16)
	a = m.M
	if V == 0 {
		gg = Fn4137(m)
		a = m.M
		q = 0
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(V+4))) = 20189268
	cY = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < cY {
		goto cH
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = cY + 1
cH:
	Fn2197(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V+8))) = 1
	ar = V
	goto cF
cG:
	c1 = l3 >> 31
	*(*int32)(unsafe.Add(a, uint32(H+4))) = 20189268
	c2 = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < c2 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = c2 + 1
cI:
	Fn2197(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H+8))) = int32(uint32(l3)>>30)&2 | 16
	bD = H + 12
	bE = l3 ^ c1 - c1
cJ:
	*(*int32)(unsafe.Add(a, uint32(bD))) = bE & 1073741823
	c3 = int32(uint32(bE) >> 30)
	if c3 != 0 {
		bD = bD + 4
		bE = c3
		goto cJ
	}
	q = H
	goto i
D:
	if b1 == 0 {
		v = aE
		b6 = dv
		goto E
	}
	Q = c + d*l3
	u = aE - l3
	if -1 < u {
		goto cK
	}
	hl = 0
	hm = *(*int32)(unsafe.Add(a, _consts[30]))
	Fn4116(m, hm, 16908232)
	a = m.M
	t = hl
e:
	if t != 0 {
		goto cL
	}
	m.G0 = e
	return 0
al:
	dt = 1
	du = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if du == 20189268 {
		v = i
		b6 = dt
		goto E
	}
	b1 = du
	aE = i
	dv = dt
	goto D
f:
	if ao <= i {
		goto p
	}
	switch d + -1 {
	case 0:
		goto cM
	case 1:
		goto cN
	default:
	}
	gY = *(*int32)(unsafe.Add(a, uint32(c+i<<2)))
	bU = gY
am:
	if bU == 101 {
		goto cO
	}
	switch d + -1 {
	case 0:
		goto cP
	case 1:
		goto cQ
	default:
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(c+i<<2)))
	bV = g1
an:
	if bV != 69 {
		goto p
	}
cO:
	s = i + 1
	if ao <= s {
		x = s
		goto ao
	}
	switch d + -1 {
	case 0:
		goto cR
	case 1:
		goto cS
	default:
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(c+s<<2)))
	bW = g4
ap:
	if bW == 45 {
		goto cT
	}
	switch d + -1 {
	case 0:
		goto cU
	case 1:
		goto cV
	default:
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(c+s<<2)))
	bX = g7
aq:
	if bX != 43 {
		x = s
		goto ao
	}
cT:
	x = i + 2
ao:
	if h <= x {
		X = x
		goto q
	}
	dn = d + -1
	aA = c + x<<2
	O = x
	aB = x << 1
cW:
	switch dn {
	case 0:
		goto cX
	case 1:
		goto cY
	default:
	}
	ha = *(*int32)(unsafe.Add(a, uint32(aA)))
	bY = ha
ar:
	if uint32(bY) < 48 {
		X = O
		goto q
	}
	switch dn {
	case 0:
		goto cZ
	case 1:
		goto c0
	default:
	}
	hd = *(*int32)(unsafe.Add(a, uint32(aA)))
	bZ = hd
as:
	if 57 < uint32(bZ) {
		X = O
		goto q
	}
	do = O + 1
	if h != do {
		aA = aA + 4
		O = do
		aB = aB + 2
		goto cW
	}
	X = h
q:
	dp = -1
	P = X + dp
	switch d + dp {
	case 0:
		goto c1
	case 1:
		goto c2
	default:
	}
	hg = *(*int32)(unsafe.Add(a, uint32(c+P<<2)))
	b0 = hg
at:
	if uint32(b0) < 48 {
		goto p
	}
	switch d + -1 {
	case 0:
		goto c3
	case 1:
		goto c4
	default:
	}
	hj = *(*int32)(unsafe.Add(a, uint32(c+P<<2)))
	aC = hj
au:
	hk = base.B2i32(57 < uint32(aC))
	if hk&N != 0 {
		goto al
	}
	if 57 < uint32(aC) {
		goto c5
	}
	dq = X
c6:
	aD = dq
	goto C
bb:
	gI = int32(*(*uint16)(unsafe.Add(a, uint32(c+j<<1))))
	bN = gI
	goto x
ba:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(c+j))))
	bN = gH
	goto x
c7:
	if 1029 < uint32(l3+5) {
		goto c8
	}
	r = l3<<4 + 20252432
j:
	if r != 0 {
		goto c9
	}
	m.G0 = e
	return 0
u:
	switch d + -1 {
	case 0:
		goto da
	case 1:
		goto db
	default:
	}
	gz = *(*int32)(unsafe.Add(a, uint32(c+k<<2)))
	bK = gz
av:
	if bK != 48 {
		goto c7
	}
	j = k + 1
	goto h
a3:
	gp = int32(*(*uint16)(unsafe.Add(a, uint32(c+k<<1))))
	bG = gp
	goto v
a2:
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(c+k))))
	bG = gn
	goto v
a4:
	bH = h
	goto a5
dc:
	j = I
	goto h
a8:
	gs = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	bI = gs
	goto w
a7:
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(c+I))))
	bI = gr
	goto w
a9:
	switch c8 {
	case 0:
		goto dd
	case 1:
		goto de
	default:
	}
	gw = *(*int32)(unsafe.Add(a, uint32(c+au)))
	bJ = gw
aw:
	if 58 <= uint32(bJ) {
		goto dc
	}
	c9 = I + 1
	if h <= c9 {
		j = bH
		goto h
	}
	at = at + 2
	I = c9
	au = au + 4
	goto a6
de:
	gv = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	bJ = gv
	goto aw
dd:
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(c+I))))
	bJ = gu
	goto aw
db:
	gy = int32(*(*uint16)(unsafe.Add(a, uint32(c+k<<1))))
	bK = gy
	goto av
da:
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(c+k))))
	bK = gx
	goto av
c9:
	dh = 0
	gF = *(*int32)(unsafe.Add(a, _consts[31]))
	gG = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4107(m, gG, gF, r)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < di {
		w = dh
		goto b
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dj
	if dj != 0 {
		w = dh
		goto b
	}
	Fn2144(m, r)
	a = m.M
	m.G0 = e
	return 0
c8:
	if 2147483646 < uint32(l3+1073741823) {
		goto df
	}
	gA = 0
	av = *(*int32)(unsafe.Add(a, _consts[3]))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[32])))
	if aw == gA {
		goto dg
	}
	gB = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[32]))) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[33]))) = gC + -1
	Fn2197(m, aw)
	a = m.M
	ax = aw
dh:
	dc = l3 >> 31
	*(*int32)(unsafe.Add(a, uint32(ax+12))) = l3 ^ dc - dc
	dd = 8
	*(*int32)(unsafe.Add(a, uint32(ax+dd))) = int32(uint32(l3)>>30)&2 | dd
	r = ax
	goto j
df:
	J = Fn2372(m, 20)
	a = m.M
	if J != 0 {
		goto di
	}
	gE = Fn4137(m)
	a = m.M
	r = 0
	goto j
dg:
	W = Fn2372(m, 16)
	a = m.M
	if W == 0 {
		gD = Fn4137(m)
		a = m.M
		r = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(W+4))) = 20189268
	db = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < db {
		goto dj
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = db + 1
dj:
	Fn2197(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W+8))) = 1
	ax = W
	goto dh
di:
	de = l3 >> 31
	*(*int32)(unsafe.Add(a, uint32(J+4))) = 20189268
	df = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < df {
		goto dk
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = df + 1
dk:
	Fn2197(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J+8))) = int32(uint32(l3)>>30)&2 | 16
	bL = J + 12
	bM = l3 ^ de - de
dl:
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM & 1073741823
	dg = int32(uint32(bM) >> 30)
	if dg != 0 {
		bL = bL + 4
		bM = dg
		goto dl
	}
	r = J
	goto j
bd:
	gL = int32(*(*uint16)(unsafe.Add(a, uint32(c+K<<1))))
	bO = gL
	goto y
bc:
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(c+K))))
	bO = gK
	goto y
bf:
	gO = int32(*(*uint16)(unsafe.Add(a, uint32(c+K<<1))))
	bP = gO
	goto z
be:
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(c+K))))
	bP = gN
	goto z
k:
	i = bT
	N = 0
	goto f
bi:
	gR = int32(*(*uint16)(unsafe.Add(a, uint32(c+ay))))
	bR = gR
	goto A
bh:
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+L))))
	bR = gQ
	goto A
bk:
	gU = int32(*(*uint16)(unsafe.Add(a, uint32(c+ay))))
	bS = gU
	goto B
bj:
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(c+L))))
	bS = gT
	goto B
p:
	if N != 0 {
		goto al
	}
	aD = i
	goto C
cN:
	gX = int32(*(*uint16)(unsafe.Add(a, uint32(c+i<<1))))
	bU = gX
	goto am
cM:
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(c+i))))
	bU = gW
	goto am
cQ:
	g0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+i<<1))))
	bV = g0
	goto an
cP:
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(c+i))))
	bV = gZ
	goto an
cS:
	g3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+s<<1))))
	bW = g3
	goto ap
cR:
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(c+s))))
	bW = g2
	goto ap
cV:
	g6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+s<<1))))
	bX = g6
	goto aq
cU:
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(c+s))))
	bX = g5
	goto aq
cY:
	g9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+aB))))
	bY = g9
	goto ar
cX:
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(c+O))))
	bY = g8
	goto ar
c0:
	hc = int32(*(*uint16)(unsafe.Add(a, uint32(c+aB))))
	bZ = hc
	goto as
cZ:
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(c+O))))
	bZ = hb
	goto as
c2:
	hf = int32(*(*uint16)(unsafe.Add(a, uint32(c+P<<1))))
	b0 = hf
	goto at
c1:
	he = int32(*(*uint8)(unsafe.Add(a, uint32(c+P))))
	b0 = he
	goto at
c4:
	hi = int32(*(*uint16)(unsafe.Add(a, uint32(c+P<<1))))
	aC = hi
	goto au
c3:
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(c+P))))
	aC = hh
	goto au
c5:
	dq = i
	goto c6
cL:
	hu = Fn862(m, b1, t)
	a = m.M
	cr = hu
	cs = aE
	aa = t
	goto F
cK:
	switch d + -1 {
	case 0:
		goto dm
	case 1:
		goto dn
	default:
	case 3:
		goto do
	}
	hs = 0
	ht = *(*int32)(unsafe.Add(a, _consts[29]))
	Fn4116(m, ht, 16944782)
	a = m.M
	b5 = hs
ax:
	t = b5
	goto e
do:
	hr = Fn3058(m, Q, u)
	a = m.M
	t = hr
	goto e
dn:
	hq = Fn3057(m, Q, u)
	a = m.M
	t = hq
	goto e
dm:
	switch u {
	case 0:
		b5 = 20275416
		goto ax
	case 1:
		goto dp
	default:
	}
	b2 = Q + u
	Y = Q
dq:
	dz = 127
	if uint32(b2) <= uint32(Y) {
		b4 = dz
		goto ay
	}
	if Y&3 == 0 {
		goto dr
	}
	b3 = Y
ds:
	ho = int32(*(*int8)(unsafe.Add(a, uint32(b3))))
	if -1 < ho {
		Y = b3 + 1
		goto dq
	}
dt:
	b4 = 255
ay:
	R = Fn3042(m, u, b4)
	a = m.M
	if R != 0 {
		goto du
	}
	t = 0
	goto e
dp:
	dw = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	dx = dw & 255
	if dw < 0 {
		goto dv
	}
	dy = dx*24 + 20302276
dw:
	t = dy
	goto e
dv:
	dy = dx<<5 + 20301252
	goto dw
dr:
	Z = Y
dx:
	dA = Z + 4
	if uint32(b2) < uint32(dA) {
		goto dy
	}
	hn = *(*int32)(unsafe.Add(a, uint32(Z)))
	if hn&-2139062144 == 0 {
		Z = dA
		goto dx
	}
	goto dt
dy:
	if Z == b2 {
		b4 = dz
		goto ay
	}
	b3 = Z
	goto ds
du:
	dB = *(*int32)(unsafe.Add(a, uint32(R+16)))
	if dB&32 == 0 {
		goto dz
	}
	if dB&64 != 0 {
		goto dA
	}
	dC = 28
dB:
	dD = R + dC
dC:
	if u == 0 {
		b5 = R
		goto ax
	}
	base.MemoryCopy(m, dD, Q, u)
	t = R
	goto e
dz:
	hp = *(*int32)(unsafe.Add(a, uint32(R+28)))
	dD = hp
	goto dC
dA:
	dC = 20
	goto dB
bl:
	if l == 0 {
		f = 20268832
		goto l
	}
	if !(uint32(l) < 2147483631) {
		hx = 0
		hy = *(*int32)(unsafe.Add(a, _consts[35]))
		Fn4116(m, hy, 16928966)
		a = m.M
		f = hx
		goto l
	}
	y = Fn2372(m, l+17)
	a = m.M
	if y == 0 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(y+4))) = 20154224
	dE = *(*int32)(unsafe.Add(a, _consts[36]))
	if 1073741823 < dE {
		goto dE
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = dE + 1
dE:
	Fn2197(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(y+8))) = l
	hz = 0
	*(*uint8)(unsafe.Add(a, uint32(y+l+16))) = uint8(hz)
	dG = y
dF:
	dH = dG
dG:
	f = dH
	goto l
dD:
	dF = Fn4137(m)
	a = m.M
	if dF != 0 {
		dG = dF
		goto dF
	}
	dH = 0
	goto dG
bm:
	dN = l & 3
	if 4294967292 < uint32(l3-v) {
		cd = 0
		goto dH
	}
	aG = 0
dI:
	aH = f + aG
	aI = c + l3 + aG
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	*(*uint8)(unsafe.Add(a, uint32(aH+16))) = uint8(hF)
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(aI+1))))
	*(*uint8)(unsafe.Add(a, uint32(aH+17))) = uint8(hG)
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(aI+2))))
	*(*uint8)(unsafe.Add(a, uint32(aH+18))) = uint8(hH)
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(aI+3))))
	*(*uint8)(unsafe.Add(a, uint32(aH+19))) = uint8(hI)
	cc = aG + 4
	if l&2147483644 != cc {
		aG = cc
		goto dI
	}
	if dN == 0 {
		goto c
	}
	cd = cc
dH:
	dO = dN
	ce = cd + f + 16
	cf = c + (cd + l3)
dJ:
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	*(*uint8)(unsafe.Add(a, uint32(ce))) = uint8(hJ)
	dP = 1
	dQ = dO + -1
	if dQ != 0 {
		dO = dQ
		ce = ce + dP
		cf = cf + dP
		goto dJ
	}
	goto c
bn:
	dI = l & 3
	dJ = l3 << 1
	if 4294967292 < uint32(l3-v) {
		b9 = 0
		goto dK
	}
	S = c + dJ
	b7 = 0
dL:
	aF = f + b7
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	*(*uint8)(unsafe.Add(a, uint32(aF+16))) = uint8(hA)
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(S+2))))
	*(*uint8)(unsafe.Add(a, uint32(aF+17))) = uint8(hB)
	dK = 4
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(S+dK))))
	*(*uint8)(unsafe.Add(a, uint32(aF+18))) = uint8(hC)
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(S+6))))
	*(*uint8)(unsafe.Add(a, uint32(aF+19))) = uint8(hD)
	b8 = b7 + dK
	if l&2147483644 != b8 {
		S = S + 8
		b7 = b8
		goto dL
	}
	if dI == 0 {
		goto c
	}
	b9 = b8
dK:
	ca = b9 + f + 16
	cb = c + (b9<<1 + dJ)
	dL = dI
dM:
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	*(*uint8)(unsafe.Add(a, uint32(ca))) = uint8(hE)
	dM = dL + -1
	if dM != 0 {
		ca = ca + 1
		cb = cb + 2
		dL = dM
		goto dM
	}
	goto c
br:
	h0 = Fn1686(m, f+16, 0, 10)
	a = m.M
	cr = h0
	cs = v
	aa = f
	goto F
bs:
	if dX&134217728 != 0 {
		dY = *(*int32)(unsafe.Add(a, uint32(f+8)))
		*(*int32)(unsafe.Add(a, uint32(g)+60)) = dY
		aK = f + 16
		aL = dY
		z = 0
		goto m
	}
	if cm == 20152128 {
		goto dN
	}
	hS = Fn2627(m, cm, 20152128)
	a = m.M
	if hS == 0 {
		goto dO
	}
dN:
	dZ = *(*int32)(unsafe.Add(a, uint32(f+8)))
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = dZ
	hT = *(*int32)(unsafe.Add(a, uint32(f+20)))
	aK = hT
	aL = dZ
	z = 0
	goto m
dO:
	co = 0
	hU = Fn516(m, f, g+16, co)
	a = m.M
	if hU != 0 {
		goto dP
	}
	cp = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = cp
	hV = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cq = Fn740(m, hV, cp)
	a = m.M
	if cq == 0 {
		Fn515(m, g+16)
		a = m.M
		A = co
		goto d
	}
	aK = cq + 16
	aL = cp
	z = cq
	goto m
dP:
	hW = *(*int32)(unsafe.Add(a, uint32(f+4)))
	hX = *(*int32)(unsafe.Add(a, uint32(hW+12)))
	*(*int32)(unsafe.Add(a, uint32(g))) = hX
	hY = *(*int32)(unsafe.Add(a, _consts[37]))
	hZ = Fn4103(m, hY, 17044058, g)
	a = m.M
	A = co
	goto d
}
func Fn5573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var cx, ai, n, aj, ak, bc, cy, b, cz, bd, be, V, W, cA, cB, bf int32
	var t, bg, bh, bi, bj, al, bk, cC, bl, cD, bm, cE, X, Y, cF, cG int32
	var bn, o, bo, bp, bq, br, bs, am, bt, cH, bu, cI, bv, d, an, h int32
	var Z, j, u, v, cJ, cK, cL, ao, cM, cN, cO, ap, cP, cQ, cR, aq int32
	var cS, cT, cU, ar, as, cV, cW, cX, at, au, c, w, cY, cZ, c0, av int32
	var c1, E, F, P, bw, bx, by, bz, c2, x, c3, e, bA, bB, Q, bC int32
	var bD, k, y, z, aw, ax, c4, c5, c6, ay, c7, c8, c9, az, da, db int32
	var dc, aA, dd, de, df, aB, bE, bF, aC, dg, dh, di, aD, aE, A, G int32
	var H, dj, dk, dl, aF, dm, dn, do, aG, dp, dq, dr, aH, ds, dt, du int32
	var aI, aJ, aa, f, dv, ab, ac, dw, dx, bG, bH, bI, aK, bJ, bK, p int32
	var dy, dz, dA, dB, bL, bM, bN, bO, aL, bP, dC, bQ, dD, ad, i, dE int32
	var dF, bR, dG, bS, aM, dH, dI, aN, bT, bU, aO, dJ, dK, dL, bV, bW int32
	var dM, aP, bX, bY, bZ, b0, R, b1, b2, b3, q, g, r, aQ, aR, dN int32
	var dO, dP, aS, dQ, dR, dS, aT, dT, dU, dV, aU, dW, dX, dY, aV, b4 int32
	var b5, aW, dZ, d0, d1, aX, d2, d3, d4, aY, b6, aZ, s, B, C, d5 int32
	var d6, d7, a0, d8, d9, ea, a1, eb, ec, ed, a2, ee, ef, eg, a3, b7 int32
	var a4, eh, ei, ej, a5, ek, I, J, S, b8, b9, ca, cb, ae, af, cc int32
	var el, a6, cd, ce, cf, a7, cg, ch, a8, em, K, L, T, ci, cj, ck int32
	var cl, a9, en, N, O, U, cm, cn, co, cp, ba, ag, ah, cq, cr, D int32
	var cs, ct, cu, cv, cw, bb, l int32
	cx = m.G0
	ai = 16
	n = cx - ai
	m.G0 = n
	aj = *(*int32)(unsafe.Add(a, uint32(l0+ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(l2+ai)))
	if ak&32 == 0 {
		goto aj
	}
	if ak&64 != 0 {
		goto ak
	}
	bc = 28
al:
	b = l2 + bc
am:
	cz = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if aj == 20198636 {
		goto an
	}
	bd = 0
	be = 0
	V = *(*int32)(unsafe.Add(a, _consts[3]))
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[38])))
	if W == be {
		goto ao
	}
	cA = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[38]))) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[39]))) = cB + -1
	Fn2197(m, W)
	a = m.M
	t = W
ap:
	*(*int32)(unsafe.Add(a, uint32(t+12))) = 0
	bg = *(*int32)(unsafe.Add(a, _consts[3]))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+3836)))
	bi = bh + 4
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	al = t + -8
	*(*int32)(unsafe.Add(a, uint32(bj))) = al
	bk = t + -4
	cC = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bj | cC&3
	*(*int32)(unsafe.Add(a, uint32(t+16))) = bd
	*(*int32)(unsafe.Add(a, uint32(t+8))) = bd
	bl = bg + 3824
	cD = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = cD + 1
	*(*int32)(unsafe.Add(a, uint32(al))) = bh
	*(*int32)(unsafe.Add(a, uint32(bi))) = al
	bm = t
aq:
	d = bm
ar:
	if d != 0 {
		goto as
	}
	l = 0
b:
	m.G0 = n + 16
	return l
aj:
	cy = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	b = cy
	goto am
ak:
	bc = 20
	goto al
an:
	cE = 0
	X = *(*int32)(unsafe.Add(a, _consts[3]))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[40])))
	if Y == cE {
		goto at
	}
	cF = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[40]))) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[41]))) = cG + -1
	Fn2197(m, Y)
	a = m.M
	o = Y
au:
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[3]))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+3836)))
	br = bq + 4
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	am = o + -8
	*(*int32)(unsafe.Add(a, uint32(bs))) = am
	bt = o + -4
	cH = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bs | cH&3
	*(*int32)(unsafe.Add(a, uint32(o+28))) = bo
	*(*int32)(unsafe.Add(a, uint32(o+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(o+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(o+8))) = bo
	bu = bp + 3824
	cI = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = cI + 1
	*(*int32)(unsafe.Add(a, uint32(am))) = bq
	*(*int32)(unsafe.Add(a, uint32(br))) = am
	bv = o
av:
	d = bv
	goto ar
aw:
	bm = be
	goto aq
ao:
	bf = Fn4220(m, 20187664)
	a = m.M
	if bf == 0 {
		goto aw
	}
	t = bf
	goto ap
at:
	bn = Fn4220(m, 20190240)
	a = m.M
	if bn != 0 {
		o = bn
		goto au
	}
	Fn1777(m, 20193444)
	a = m.M
	bv = 0
	goto av
as:
	an = int32(uint32(ak)>>2) & 7
	h = cz + -1
	if h < l3 {
		au = l3
		goto x
	}
	Z = an + -1
	j = l3
	u = l3 << 1
	v = b + l3<<2
ax:
	switch Z {
	case 0:
		goto ay
	case 1:
		goto az
	default:
	}
	cL = *(*int32)(unsafe.Add(a, uint32(v)))
	ao = cL
y:
	if ao == 32 {
		goto f
	}
	switch Z {
	case 0:
		goto aA
	case 1:
		goto aB
	default:
	}
	cO = *(*int32)(unsafe.Add(a, uint32(v)))
	ap = cO
z:
	if ap == 9 {
		goto f
	}
	switch Z {
	case 0:
		goto aC
	case 1:
		goto aD
	default:
	}
	cR = *(*int32)(unsafe.Add(a, uint32(v)))
	aq = cR
A:
	if aq == 10 {
		goto f
	}
	switch Z {
	case 0:
		goto aE
	case 1:
		goto aF
	default:
	}
	cU = *(*int32)(unsafe.Add(a, uint32(v)))
	ar = cU
B:
	if ar != 13 {
		goto aG
	}
f:
	as = j + 1
	if as <= h {
		j = as
		u = u + 2
		v = v + 4
		goto ax
	}
	au = as
x:
	c = an + -1
	w = au
aH:
	if h < w {
		goto aI
	}
	switch c {
	case 0:
		goto aJ
	case 1:
		goto aK
	default:
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b+w<<2)))
	av = c0
C:
	if av == 34 {
		goto aL
	}
aI:
	c1 = m.G0
	E = c1 - 16
	m.G0 = E
	F = Fn4417(m, 20275532, 20276328)
	a = m.M
	if F == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(E))) = 16842077
	P = Fn867(m, F, 16890622, E)
	a = m.M
	if P == 0 {
		goto h
	}
	Fn4111(m, F, P)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bw {
		goto h
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bx
	if bx != 0 {
		goto h
	}
	Fn2144(m, P)
	a = m.M
h:
	by = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < by {
		goto g
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bz
	if bz != 0 {
		goto g
	}
	Fn2144(m, F)
	a = m.M
g:
	m.G0 = E + 16
a:
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	if cu <= 1073741823 {
		goto aM
	}
	l = 0
	goto b
i:
	Fn2144(m, d)
	a = m.M
	l = bb
	goto b
c:
	if D == 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cs {
		goto a
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ct
	if ct != 0 {
		goto a
	}
	Fn2144(m, D)
	a = m.M
	goto a
D:
	cq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cq {
		D = ag
		goto c
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cr
	if cr != 0 {
		D = ag
		goto c
	}
	Fn2144(m, ah)
	a = m.M
	D = ag
	goto c
E:
	if e == 0 {
		D = ba
		goto c
	}
	ag = ba
	ah = e
	goto D
F:
	ba = 0
	goto E
j:
	en = m.G0
	N = en - 16
	m.G0 = N
	O = Fn4417(m, 20275532, 20276328)
	a = m.M
	if O == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(N))) = 16865568
	U = Fn867(m, O, 16890622, N)
	a = m.M
	if U == 0 {
		goto l
	}
	Fn4111(m, O, U)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cm {
		goto l
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cn
	if cn != 0 {
		goto l
	}
	Fn2144(m, U)
	a = m.M
l:
	co = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < co {
		goto k
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cp
	if cp != 0 {
		goto k
	}
	Fn2144(m, O)
	a = m.M
k:
	m.G0 = N + 16
	goto F
m:
	em = m.G0
	K = em - 16
	m.G0 = K
	L = Fn4417(m, 20275532, 20276328)
	a = m.M
	if L == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(K))) = 16865592
	T = Fn867(m, L, 16890622, K)
	a = m.M
	if T == 0 {
		goto o
	}
	Fn4111(m, L, T)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ci {
		goto o
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cj
	if cj != 0 {
		goto o
	}
	Fn2144(m, T)
	a = m.M
o:
	ck = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ck {
		goto n
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cl
	if cl != 0 {
		goto n
	}
	Fn2144(m, L)
	a = m.M
n:
	m.G0 = K + 16
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(l4))) = cc + 1
	if aj == 20198636 {
		goto aN
	}
	el = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	a6 = Fn862(m, el, d)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cd {
		l = a6
		goto b
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ce
	if ce == 0 {
		bb = a6
		goto i
	}
	l = a6
	goto b
aG:
	switch an + -1 {
	case 0:
		goto aO
	case 1:
		goto aP
	default:
	}
	cX = *(*int32)(unsafe.Add(a, uint32(v)))
	at = cX
H:
	if at == 125 {
		cc = j
		goto G
	}
	au = j
	goto x
az:
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(b+u))))
	ao = cK
	goto y
ay:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(b+j))))
	ao = cJ
	goto y
aB:
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(b+u))))
	ap = cN
	goto z
aA:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(b+j))))
	ap = cM
	goto z
aD:
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(b+u))))
	aq = cQ
	goto A
aC:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(b+j))))
	aq = cP
	goto A
aF:
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(b+u))))
	ar = cT
	goto B
aE:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(b+j))))
	ar = cS
	goto B
aP:
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(b+u))))
	at = cW
	goto H
aO:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(b+j))))
	at = cV
	goto H
aL:
	c2 = int32(*(*int8)(unsafe.Add(a, uint32(l0+8))))
	x = Fn5564(m, l2, w+1, c2, n+12)
	a = m.M
	if x == 0 {
		goto a
	}
	c3 = Fn1839(m, l1, x, x, n+8, 1)
	a = m.M
	if -1 < c3 {
		goto aQ
	}
	ag = 0
	ah = x
	goto D
aK:
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(b+w<<1))))
	av = cZ
	goto C
aJ:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(b+w))))
	av = cY
	goto C
aQ:
	e = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bA {
		goto I
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bB
	if bB != 0 {
		goto I
	}
	Fn2144(m, x)
	a = m.M
I:
	Q = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if h < Q {
		a9 = Q
		goto j
	}
	bC = Q << 2
	bD = Q << 1
	k = Q
	y = bD
	z = b + bC
	aw = bC + 4
	ax = b + 2 + bD
aR:
	switch c {
	case 0:
		goto aS
	case 1:
		goto aT
	default:
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(z)))
	ay = c6
J:
	if ay == 32 {
		goto p
	}
	switch c {
	case 0:
		goto aU
	case 1:
		goto aV
	default:
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(z)))
	az = c9
K:
	if az == 9 {
		goto p
	}
	switch c {
	case 0:
		goto aW
	case 1:
		goto aX
	default:
	}
	dc = *(*int32)(unsafe.Add(a, uint32(z)))
	aA = dc
L:
	if aA == 10 {
		goto p
	}
	switch c {
	case 0:
		goto aY
	case 1:
		goto aZ
	default:
	}
	df = *(*int32)(unsafe.Add(a, uint32(z)))
	aB = df
M:
	if aB != 13 {
		goto a0
	}
p:
	bE = 4
	bF = 2
	aC = k + 1
	if aC <= h {
		k = aC
		y = y + bF
		z = z + bE
		aw = aw + bE
		ax = ax + bF
		goto aR
	}
	a9 = aC
	goto j
a0:
	switch c {
	case 0:
		goto a1
	case 1:
		goto a2
	default:
	}
	di = *(*int32)(unsafe.Add(a, uint32(z)))
	aD = di
N:
	if aD != 58 {
		a9 = k
		goto j
	}
	aE = k + 1
	if h < aE {
		aa = aE
		goto O
	}
	A = aE
	G = aw
	H = ax
a3:
	switch c {
	case 0:
		goto a4
	case 1:
		goto a5
	default:
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b+G)))
	aF = dl
P:
	if aF == 32 {
		goto q
	}
	switch c {
	case 0:
		goto a6
	case 1:
		goto a7
	default:
	}
	do = *(*int32)(unsafe.Add(a, uint32(b+G)))
	aG = do
Q:
	if aG == 9 {
		goto q
	}
	switch c {
	case 0:
		goto a8
	case 1:
		goto a9
	default:
	}
	dr = *(*int32)(unsafe.Add(a, uint32(b+G)))
	aH = dr
R:
	if aH == 10 {
		goto q
	}
	switch c {
	case 0:
		goto ba
	case 1:
		goto bb
	default:
	}
	du = *(*int32)(unsafe.Add(a, uint32(b+G)))
	aI = du
S:
	if aI != 13 {
		aa = A
		goto O
	}
q:
	aJ = A + 1
	if aJ <= h {
		A = aJ
		G = G + 4
		H = H + 2
		goto a3
	}
	aa = aJ
O:
	f = Fn5570(m, l0, l1, l2, aa, n+12)
	a = m.M
	if f == 0 {
		goto F
	}
	if aj == 20198636 {
		goto bc
	}
	dv = 0
	ab = *(*int32)(unsafe.Add(a, _consts[3]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[42])))
	if ac == dv {
		goto bd
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[42]))) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[43]))) = dx + -1
	Fn2197(m, ac)
	a = m.M
	p = ac
be:
	*(*int32)(unsafe.Add(a, uint32(p+20))) = f
	*(*int32)(unsafe.Add(a, uint32(p+16))) = e
	*(*int32)(unsafe.Add(a, uint32(p+12))) = -1
	dy = *(*int32)(unsafe.Add(a, uint32(e+4)))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(dy+85))))
	if dz&64 != 0 {
		goto bf
	}
	dA = *(*int32)(unsafe.Add(a, uint32(f+4)))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(dA+85))))
	if dB&64 == 0 {
		ad = p
		goto d
	}
bf:
	bL = *(*int32)(unsafe.Add(a, _consts[3]))
	bM = *(*int32)(unsafe.Add(a, uint32(bL+3836)))
	bN = bM + 4
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aL = p + -8
	*(*int32)(unsafe.Add(a, uint32(bO))) = aL
	bP = p + -4
	dC = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bO | dC&3
	bQ = bL + 3824
	dD = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dD + 1
	*(*int32)(unsafe.Add(a, uint32(aL))) = bM
	*(*int32)(unsafe.Add(a, uint32(bN))) = aL
	i = p
bg:
	if i == 0 {
		goto a
	}
	if i == 0 {
		goto T
	}
	dE = *(*int32)(unsafe.Add(a, uint32(d+4)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE+84)))
	if dF&33554432 == 0 {
		goto T
	}
	bR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bR {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bR + 1
bh:
	dG = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bS = d + 8
	aM = *(*int32)(unsafe.Add(a, uint32(bS)))
	if dG <= aM {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = aM + 1
	dH = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(dH+aM<<2))) = i
	aN = 0
U:
	bT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bT {
		goto V
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bU
	if bU != 0 {
		goto V
	}
	Fn2144(m, i)
	a = m.M
V:
	if aN != -1 {
		goto e
	}
	ae = aa
	af = 0
r:
	if af != 0 {
		w = ae
		goto aH
	}
	goto a
aT:
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(b+y))))
	ay = c5
	goto J
aS:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(b+k))))
	ay = c4
	goto J
aV:
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(b+y))))
	az = c8
	goto K
aU:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(b+k))))
	az = c7
	goto K
aX:
	db = int32(*(*uint16)(unsafe.Add(a, uint32(b+y))))
	aA = db
	goto L
aW:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(b+k))))
	aA = da
	goto L
aZ:
	de = int32(*(*uint16)(unsafe.Add(a, uint32(b+y))))
	aB = de
	goto M
aY:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(b+k))))
	aB = dd
	goto M
a2:
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(b+y))))
	aD = dh
	goto N
a1:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(b+k))))
	aD = dg
	goto N
a5:
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	aF = dk
	goto P
a4:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(b+A))))
	aF = dj
	goto P
a7:
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	aG = dn
	goto Q
a6:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(b+A))))
	aG = dm
	goto Q
a9:
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	aH = dq
	goto R
a8:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(b+A))))
	aH = dp
	goto R
bb:
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	aI = dt
	goto S
ba:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(b+A))))
	aI = ds
	goto S
e:
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if h < R {
		a8 = R
		goto m
	}
	b1 = R << 1
	b2 = 2
	b3 = R << (uint(b2) % 32)
	q = b1
	g = R
	r = b + b3
	aQ = b + 4 + b3
	aR = b1 + b2
bj:
	switch c {
	case 0:
		goto bk
	case 1:
		goto bl
	default:
	}
	dP = *(*int32)(unsafe.Add(a, uint32(r)))
	aS = dP
W:
	if aS == 32 {
		goto s
	}
	switch c {
	case 0:
		goto bm
	case 1:
		goto bn
	default:
	}
	dS = *(*int32)(unsafe.Add(a, uint32(r)))
	aT = dS
X:
	if aT == 9 {
		goto s
	}
	switch c {
	case 0:
		goto bo
	case 1:
		goto bp
	default:
	}
	dV = *(*int32)(unsafe.Add(a, uint32(r)))
	aU = dV
Y:
	if aU == 10 {
		goto s
	}
	switch c {
	case 0:
		goto bq
	case 1:
		goto br
	default:
	}
	dY = *(*int32)(unsafe.Add(a, uint32(r)))
	aV = dY
Z:
	if aV != 13 {
		goto bs
	}
s:
	b4 = 2
	b5 = 4
	aW = g + 1
	if aW <= h {
		q = q + b4
		g = aW
		r = r + b5
		aQ = aQ + b5
		aR = aR + b4
		goto bj
	}
	a8 = aW
	goto m
bc:
	aO = *(*int32)(unsafe.Add(a, uint32(d+4)))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(aO+87))))
	if dJ&32 != 0 {
		goto bt
	}
	if aO == 20193232 {
		goto bu
	}
	dK = Fn2627(m, aO, 20193232)
	a = m.M
	if dK == 0 {
		goto bv
	}
bu:
	dL = *(*int32)(unsafe.Add(a, _consts[37]))
	Fn4116(m, dL, 16792923)
	a = m.M
	aP = -1
aa:
	if aP < 0 {
		ba = f
		goto E
	}
	if e == 0 {
		goto t
	}
	bX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bX {
		goto t
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bY
	if bY != 0 {
		goto t
	}
	Fn2144(m, e)
	a = m.M
t:
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bZ {
		goto e
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b0
	if b0 != 0 {
		goto e
	}
	Fn2144(m, f)
	a = m.M
	goto e
d:
	i = ad
	goto bg
bd:
	bG = Fn4222(m, 20216096, 2)
	a = m.M
	if bG != 0 {
		p = bG
		goto be
	}
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bH {
		goto ab
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bI
	if bI != 0 {
		goto ab
	}
	Fn2144(m, e)
	a = m.M
ab:
	aK = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bJ {
		ad = aK
		goto d
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bK
	if bK != 0 {
		ad = aK
		goto d
	}
	Fn2144(m, f)
	a = m.M
	ad = aK
	goto d
T:
	Fn4147(m, 16960581, 569)
	a = m.M
	aN = -1
	goto U
bi:
	dI = Fn1566(m, d, i)
	a = m.M
	aN = dI
	goto U
bt:
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bV {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bV + 1
bw:
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bW + 1
bx:
	dM = Fn1792(m, d, e, f)
	a = m.M
	aP = dM
	goto aa
bv:
	Fn4147(m, 16960634, 2799)
	a = m.M
	aP = -1
	goto aa
bs:
	switch c {
	case 0:
		goto by
	case 1:
		goto bz
	default:
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(r)))
	aX = d1
ac:
	if aX != 125 {
		goto bA
	}
	cc = g
	goto G
bl:
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(b+q))))
	aS = dO
	goto W
bk:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(b+g))))
	aS = dN
	goto W
bn:
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(b+q))))
	aT = dR
	goto X
bm:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(b+g))))
	aT = dQ
	goto X
bp:
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(b+q))))
	aU = dU
	goto Y
bo:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(b+g))))
	aU = dT
	goto Y
br:
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(b+q))))
	aV = dX
	goto Z
bq:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(b+g))))
	aV = dW
	goto Z
bz:
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(b+q))))
	aX = d0
	goto ac
by:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(b+g))))
	aX = dZ
	goto ac
bA:
	switch c {
	case 0:
		goto bB
	case 1:
		goto bC
	default:
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(r)))
	aY = d4
ad:
	if aY != 44 {
		a8 = g
		goto m
	}
	b6 = 1
	aZ = g + b6
	if h < aZ {
		ae = aZ
		af = b6
		goto r
	}
	s = aZ
	B = aQ
	C = aR
bD:
	switch c {
	case 0:
		goto bE
	case 1:
		goto bF
	default:
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(B)))
	a0 = d7
ae:
	if a0 == 32 {
		goto u
	}
	switch c {
	case 0:
		goto bG
	case 1:
		goto bH
	default:
	}
	ea = *(*int32)(unsafe.Add(a, uint32(B)))
	a1 = ea
af:
	if a1 == 9 {
		goto u
	}
	switch c {
	case 0:
		goto bI
	case 1:
		goto bJ
	default:
	}
	ed = *(*int32)(unsafe.Add(a, uint32(B)))
	a2 = ed
ag:
	if a2 == 10 {
		goto u
	}
	switch c {
	case 0:
		goto bK
	case 1:
		goto bL
	default:
	}
	eg = *(*int32)(unsafe.Add(a, uint32(B)))
	a3 = eg
ah:
	if a3 != 13 {
		goto bM
	}
u:
	b7 = 1
	a4 = s + b7
	if a4 <= h {
		s = a4
		B = B + 4
		C = C + 2
		goto bD
	}
	ae = a4
	af = b7
	goto r
bC:
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(b+q))))
	aY = d3
	goto ad
bB:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(b+g))))
	aY = d2
	goto ad
bM:
	switch c {
	case 0:
		goto bN
	case 1:
		goto bO
	default:
	}
	ej = *(*int32)(unsafe.Add(a, uint32(B)))
	a5 = ej
ai:
	if a5 != 125 {
		ae = s
		af = 1
		goto r
	}
	ek = m.G0
	I = ek - 16
	m.G0 = I
	J = Fn4417(m, 20275532, 20276328)
	a = m.M
	if J == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(I))) = 16800145
	S = Fn867(m, J, 16890622, I)
	a = m.M
	if S == 0 {
		goto w
	}
	Fn4111(m, J, S)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b8 {
		goto w
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b9
	if b9 != 0 {
		goto w
	}
	Fn2144(m, S)
	a = m.M
w:
	ca = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ca {
		goto v
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cb
	if cb != 0 {
		goto v
	}
	Fn2144(m, J)
	a = m.M
v:
	m.G0 = I + 16
	goto a
bF:
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(b+C))))
	a0 = d6
	goto ae
bE:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(b+s))))
	a0 = d5
	goto ae
bH:
	d9 = int32(*(*uint16)(unsafe.Add(a, uint32(b+C))))
	a1 = d9
	goto af
bG:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+s))))
	a1 = d8
	goto af
bJ:
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(b+C))))
	a2 = ec
	goto ag
bI:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(b+s))))
	a2 = eb
	goto ag
bL:
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(b+C))))
	a3 = ef
	goto ah
bK:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(b+s))))
	a3 = ee
	goto ah
bO:
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(b+C))))
	a5 = ei
	goto ai
bN:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(b+s))))
	a5 = eh
	goto ai
aN:
	cf = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cf == 20198636 {
		l = d
		goto b
	}
	a7 = Fn862(m, cf, d)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cg {
		l = a7
		goto b
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ch
	if ch == 0 {
		bb = a7
		goto i
	}
	l = a7
	goto b
aM:
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cv
	cw = 0
	if cv != 0 {
		l = cw
		goto b
	}
	bb = cw
	goto i
}
func Fn5574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var E, a3, y, aq, F, G, a4, a5, ar, k, as, at, au, av, K, aw int32
	var a6, ax, a7, c, L, ay, a8, b, H, a9, l, I, g, n, o, ba int32
	var bb, bc, N, bd, be, bf, O, bg, bh, bi, P, bj, bk, bl, Q, R int32
	var bm, bn, bo, S, T, az, e, bp, bq, aA, br, aB, U, bs, bt, V int32
	var J, aC, z, aD, aE, aF, d, h, i, W, X, f, bu, bv, bw, Y int32
	var bx, by, bz, Z, bA, bB, bC, aa, bD, bE, bF, ab, aG, aH, ac, bG int32
	var bH, bI, ad, bJ, bK, bL, ae, af, j, p, q, bM, bN, bO, ag, bP int32
	var bQ, bR, ah, bS, bT, bU, ai, bV, bW, bX, aj, ak, bY, bZ, b0, al int32
	var b1, s, t, A, aI, aJ, aK, aL, aM, am, aN, B, b2, b3, b4, an int32
	var b5, u, v, C, aO, aP, aQ, aR, aS, ao, aT, aU, ap, b6, w, x int32
	var D, aV, aW, aX, aY, aZ, a0, a1, a2, r int32
	E = 0
	a3 = m.G0
	y = a3 - 16
	m.G0 = y
	aq = 0
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[38])))
	if G == aq {
		goto J
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[38]))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[39]))) = a5 + -1
	Fn2197(m, G)
	a = m.M
	k = G
K:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = 0
	as = *(*int32)(unsafe.Add(a, _consts[3]))
	at = *(*int32)(unsafe.Add(a, uint32(as+3836)))
	au = at + 4
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	K = k + -8
	*(*int32)(unsafe.Add(a, uint32(av))) = K
	aw = k + -4
	a6 = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = av | a6&3
	*(*int32)(unsafe.Add(a, uint32(k+16))) = E
	*(*int32)(unsafe.Add(a, uint32(k+8))) = E
	ax = as + 3824
	a7 = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = at
	*(*int32)(unsafe.Add(a, uint32(au))) = K
	c = k
L:
	if c == 0 {
		r = E
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if L&32 == 0 {
		goto M
	}
	if L&64 != 0 {
		goto N
	}
	ay = 28
O:
	b = l2 + ay
P:
	H = int32(uint32(L)>>2) & 7
	a9 = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	l = a9 + -1
	if l < l3 {
		T = l3
		goto m
	}
	I = H + -1
	g = l3
	n = l3 << 1
	o = b + l3<<2
Q:
	switch I {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	N = bc
n:
	if N == 32 {
		goto c
	}
	switch I {
	case 0:
		goto T
	case 1:
		goto U
	default:
	}
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	O = bf
o:
	if O == 9 {
		goto c
	}
	switch I {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
	bi = *(*int32)(unsafe.Add(a, uint32(o)))
	P = bi
p:
	if P == 10 {
		goto c
	}
	switch I {
	case 0:
		goto X
	case 1:
		goto Y
	default:
	}
	bl = *(*int32)(unsafe.Add(a, uint32(o)))
	Q = bl
q:
	if Q != 13 {
		goto Z
	}
c:
	R = g + 1
	if R <= l {
		g = R
		n = n + 2
		o = o + 4
		goto Q
	}
	T = R
m:
	az = Fn5570(m, l0, l1, l2, T, y+12)
	a = m.M
	if az == 0 {
		goto a
	}
	e = az
aa:
	if e == 0 {
		goto r
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+84)))
	if bq&33554432 == 0 {
		goto r
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aA + 1
ab:
	br = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aB = c + 8
	U = *(*int32)(unsafe.Add(a, uint32(aB)))
	if br <= U {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = U + 1
	bs = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(bs+U<<2))) = e
	V = 0
s:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if V == -1 {
		goto ad
	}
	if 1073741823 < J {
		goto t
	}
	aC = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto t
	}
	Fn2144(m, e)
	a = m.M
t:
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if l < z {
		ap = z
		goto u
	}
	aD = z << 1
	aE = 2
	aF = z << (uint(aE) % 32)
	d = z
	h = aD
	i = b + aF
	W = b + 4 + aF
	X = aD + aE
ae:
	f = H + -1
	switch f {
	case 0:
		goto af
	case 1:
		goto ag
	default:
	}
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	Y = bw
v:
	if Y == 32 {
		goto d
	}
	switch f {
	case 0:
		goto ah
	case 1:
		goto ai
	default:
	}
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = bz
w:
	if Z == 9 {
		goto d
	}
	switch f {
	case 0:
		goto aj
	case 1:
		goto ak
	default:
	}
	bC = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = bC
x:
	if aa == 10 {
		goto d
	}
	switch f {
	case 0:
		goto al
	case 1:
		goto am
	default:
	}
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	ab = bF
y:
	if ab != 13 {
		goto an
	}
d:
	aG = 2
	aH = 4
	ac = d + 1
	if ac <= l {
		d = ac
		h = h + aG
		i = i + aH
		W = W + aH
		X = X + aG
		goto ae
	}
	ap = ac
u:
	b6 = m.G0
	w = b6 - 16
	m.G0 = w
	x = Fn4417(m, 20275532, 20276328)
	a = m.M
	if x == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(w))) = 16865592
	D = Fn867(m, x, 16890622, w)
	a = m.M
	if D == 0 {
		goto f
	}
	Fn4111(m, x, D)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aV {
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aW
	if aW != 0 {
		goto f
	}
	Fn2144(m, D)
	a = m.M
f:
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aX {
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aY
	if aY != 0 {
		goto e
	}
	Fn2144(m, x)
	a = m.M
e:
	m.G0 = w + 16
a:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		r = E
		goto b
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	a1 = 0
	if a0 != 0 {
		r = a1
		goto b
	}
	a2 = a1
ao:
	Fn2144(m, c)
	a = m.M
	r = a2
b:
	m.G0 = y + 16
	return r
ap:
	c = aq
	goto L
J:
	ar = Fn4220(m, 20187664)
	a = m.M
	if ar == 0 {
		goto ap
	}
	k = ar
	goto K
M:
	a8 = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	b = a8
	goto P
N:
	ay = 20
	goto O
z:
	switch H + -1 {
	case 0:
		goto aq
	case 1:
		goto ar
	default:
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b+B<<2)))
	an = b4
A:
	if an == 93 {
		goto as
	}
	b5 = m.G0
	u = b5 - 16
	m.G0 = u
	v = Fn4417(m, 20275532, 20276328)
	a = m.M
	if v == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(u))) = 16911753
	C = Fn867(m, v, 16890622, u)
	a = m.M
	if C == 0 {
		goto h
	}
	Fn4111(m, v, C)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aP
	if aP != 0 {
		goto h
	}
	Fn2144(m, C)
	a = m.M
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto g
	}
	Fn2144(m, v)
	a = m.M
g:
	m.G0 = u + 16
	goto a
Z:
	switch H + -1 {
	case 0:
		goto at
	case 1:
		goto au
	default:
	}
	bo = *(*int32)(unsafe.Add(a, uint32(o)))
	S = bo
B:
	if S == 93 {
		B = g
		goto z
	}
	T = g
	goto m
S:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(b+n))))
	N = bb
	goto n
R:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b+g))))
	N = ba
	goto n
U:
	be = int32(*(*uint16)(unsafe.Add(a, uint32(b+n))))
	O = be
	goto o
T:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b+g))))
	O = bd
	goto o
W:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(b+n))))
	P = bh
	goto p
V:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b+g))))
	P = bg
	goto p
Y:
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(b+n))))
	Q = bk
	goto q
X:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(b+g))))
	Q = bj
	goto q
au:
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(b+n))))
	S = bn
	goto B
at:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(b+g))))
	S = bm
	goto B
r:
	Fn4147(m, 16960581, 569)
	a = m.M
	V = -1
	goto s
ac:
	bt = Fn1566(m, c, e)
	a = m.M
	V = bt
	goto s
i:
	aN = Fn5570(m, l0, l1, l2, am, y+12)
	a = m.M
	if aN != 0 {
		e = aN
		goto aa
	}
	goto a
ad:
	if 1073741823 < J {
		goto a
	}
	aM = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto a
	}
	Fn2144(m, e)
	a = m.M
	goto a
an:
	switch f {
	case 0:
		goto av
	case 1:
		goto aw
	default:
	}
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	ad = bI
C:
	if ad == 93 {
		B = d
		goto z
	}
	switch f {
	case 0:
		goto ax
	case 1:
		goto ay
	default:
	}
	bL = *(*int32)(unsafe.Add(a, uint32(i)))
	ae = bL
D:
	if ae != 44 {
		ap = d
		goto u
	}
	af = d + 1
	if l < af {
		am = af
		goto i
	}
	j = af
	p = W
	q = X
az:
	switch f {
	case 0:
		goto aA
	case 1:
		goto aB
	default:
	}
	bO = *(*int32)(unsafe.Add(a, uint32(p)))
	ag = bO
E:
	if ag == 32 {
		goto j
	}
	switch f {
	case 0:
		goto aC
	case 1:
		goto aD
	default:
	}
	bR = *(*int32)(unsafe.Add(a, uint32(p)))
	ah = bR
F:
	if ah == 9 {
		goto j
	}
	switch f {
	case 0:
		goto aE
	case 1:
		goto aF
	default:
	}
	bU = *(*int32)(unsafe.Add(a, uint32(p)))
	ai = bU
G:
	if ai == 10 {
		goto j
	}
	switch f {
	case 0:
		goto aG
	case 1:
		goto aH
	default:
	}
	bX = *(*int32)(unsafe.Add(a, uint32(p)))
	aj = bX
H:
	if aj != 13 {
		goto aI
	}
j:
	ak = j + 1
	if ak <= l {
		j = ak
		p = p + 4
		q = q + 2
		goto az
	}
	am = ak
	goto i
ag:
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(b+h))))
	Y = bv
	goto v
af:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b+d))))
	Y = bu
	goto v
ai:
	by = int32(*(*uint16)(unsafe.Add(a, uint32(b+h))))
	Z = by
	goto w
ah:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b+d))))
	Z = bx
	goto w
ak:
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(b+h))))
	aa = bB
	goto x
aj:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(b+d))))
	aa = bA
	goto x
am:
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(b+h))))
	ab = bE
	goto y
al:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(b+d))))
	ab = bD
	goto y
aw:
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(b+h))))
	ad = bH
	goto C
av:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(b+d))))
	ad = bG
	goto C
ay:
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(b+h))))
	ae = bK
	goto D
ax:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(b+d))))
	ae = bJ
	goto D
aI:
	switch f {
	case 0:
		goto aJ
	case 1:
		goto aK
	default:
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(p)))
	al = b0
I:
	if al != 93 {
		am = j
		goto i
	}
	b1 = m.G0
	s = b1 - 16
	m.G0 = s
	t = Fn4417(m, 20275532, 20276328)
	a = m.M
	if t == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(s))) = 16784651
	A = Fn867(m, t, 16890622, s)
	a = m.M
	if A == 0 {
		goto l
	}
	Fn4111(m, t, A)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aI {
		goto l
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aJ
	if aJ != 0 {
		goto l
	}
	Fn2144(m, A)
	a = m.M
l:
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aK {
		goto k
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aL
	if aL != 0 {
		goto k
	}
	Fn2144(m, t)
	a = m.M
k:
	m.G0 = s + 16
	goto a
aB:
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(b+q))))
	ag = bN
	goto E
aA:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(b+j))))
	ag = bM
	goto E
aD:
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(b+q))))
	ah = bQ
	goto F
aC:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(b+j))))
	ah = bP
	goto F
aF:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(b+q))))
	ai = bT
	goto G
aE:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b+j))))
	ai = bS
	goto G
aH:
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(b+q))))
	aj = bW
	goto H
aG:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(b+j))))
	aj = bV
	goto H
aK:
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(b+q))))
	al = bZ
	goto I
aJ:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(b+j))))
	al = bY
	goto I
ar:
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(b+B<<1))))
	an = b3
	goto A
aq:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b+B))))
	an = b2
	goto A
as:
	*(*int32)(unsafe.Add(a, uint32(l4))) = B + 1
	aS = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if aS == 20198636 {
		r = c
		goto b
	}
	ao = Fn862(m, aS, c)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		r = ao
		goto b
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU == 0 {
		a2 = ao
		goto ao
	}
	r = ao
	goto b
}
func Fn8095(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Ar, bb, bw, As, At, aP, Au, g0, nd, ne, Av, nf, ng, Aw, Ax, nh int32
	var ni, e, as, k, at, g, au, aG, av, b, aw, G, o, j, ag, c int32
	var q, F, ax, aH, ay, ao, az, aI, aA, B, aB, al, aC, z, aD, am int32
	var aE, d, r, h, s, l, P, p, aF, f, t, i, ah, n, ai, Ay int32
	var Az, AA, AB, g1, nj, nk, AC, g2, nl, nm, AD, g3, g4, nn, no, AE int32
	var g5, g6, g7, np, nq, AF, g8, AG, ce, dG, bc, cf, AH, e2, nr, AI int32
	var AJ, ns, nt, nu, AK, AL, AM, nv, g9, ha, nw, nx, AN, dH, ny, hb int32
	var AO, dI, e3, bd, dJ, AP, AQ, nz, AR, nA, AS, AT, AU, nB, be, bx int32
	var hc, cR, nC, nD, AV, hd, nE, nF, nG, AW, he, nH, nI, nJ, AX, hf int32
	var nK, AY, dK, cS, dL, nL, AZ, A0, A1, A2, nM, cT, dM, hg, e4, nN int32
	var nO, A3, hh, nP, A4, e5, dN, e6, hi, A5, A6, A7, A8, e7, nQ, hj int32
	var hk, cU, dO, e8, hl, nR, nS, A9, hm, nT, Ba, hn, dP, ho, hp, nU int32
	var nV, Bb, Bc, Bd, nW, nX, nY, Be, hq, nZ, n0, n1, Bf, hr, n2, Bg int32
	var dQ, cg, dR, n3, n4, n5, hs, ht, hu, hv, Bh, hw, n6, hx, hy, hz int32
	var hA, cV, bR, dS, dT, Bi, Bj, hB, dU, hC, hD, n7, hE, Bk, cW, hF int32
	var hG, n8, n9, Bl, hH, hI, oa, ob, Bm, hJ, hK, oc, od, Bn, hL, Bo int32
	var ch, dV, ci, cj, oe, Bp, hM, of, og, oh, oi, dW, e9, fa, cX, hN int32
	var hO, by, Bq, Br, oj, Bs, fb, hP, cY, fc, ok, ol, om, on, oo, op int32
	var Bt, oq, hQ, or, hR, os, ot, ou, ov, hS, ow, dX, cZ, fd, fe, hT int32
	var Bu, hU, hV, hW, ox, oy, hX, Bv, Bw, oz, oA, Bx, oB, ff, hY, oC int32
	var oD, By, hZ, h0, oE, oF, Bz, h1, h2, oG, oH, BA, h3, BB, dY, bz int32
	var c0, c1, BC, dZ, BD, h4, oI, oJ, BE, BF, BG, h5, oK, h6, h7, oL int32
	var BH, oM, BI, BJ, oN, oO, oP, oQ, oR, oS, oT, oU, ck, h8, h9, ia int32
	var ib, oV, oW, ic, oX, BK, oY, BL, id, ie, c2, oZ, BM, fg, fh, BN int32
	var o0, BO, BP, o1, o2, BQ, u, o3, c3, fi, BR, bS, o4, BS, BT, BU int32
	var o5, BV, BW, o6, BX, o7, BY, BZ, B0, o8, B1, B2, ig, o9, ih, B3 int32
	var pa, pb, B4, B5, pc, pd, pe, aQ, B6, B7, B8, B9, Ca, Cb, Cc, Cd int32
	var Ce, Cf, Cg, Ch, Ci, Cj, pf, ii, ij, pg, ph, pi, ik, ap, aR, il int32
	var im, in, Ck, pj, fj, pk, pl, d0, io, bT, pm, aJ, fk, pn, po, pp int32
	var pq, pr, ps, pt, pu, pv, pw, px, py, pz, pA, pB, pC, pD, pE, pF int32
	var pG, pH, pI, pJ, pK, pL, pM, pN, Cl, pO, pP, pQ, pR, pS, pT, pU int32
	var pV, pW, pX, pY, pZ, Cm, fl, fm, p0, ip, p1, p2, Cn, p3, fn, p4 int32
	var p5, Co, Cp, fo, p6, iq, p7, p8, Cq, p9, d1, ir, is, it, iu, qa int32
	var qb, Cr, iv, qc, qd, qe, qf, d2, fp, qg, iw, ix, cl, d3, fq, qh int32
	var fr, qi, Cs, Ct, iy, iz, iA, iB, iC, d4, qj, qk, c4, ql, Cu, qm int32
	var qn, cm, fs, qo, Cv, Cw, bA, iD, d5, qp, qq, iE, qr, iF, Cx, qs int32
	var qt, qu, iG, qv, iH, qw, iI, qx, iJ, iK, qy, Cy, iL, Cz, CA, CB int32
	var qz, aj, CC, qA, iM, iN, iO, c5, iP, iQ, CD, bB, iR, qB, CE, qC int32
	var iS, ft, d6, d7, c6, bC, qD, qE, fu, qF, fv, iT, qG, CF, fw, qH int32
	var qI, iU, qJ, bU, bV, bW, ba, qK, a6, iV, qL, qM, qN, fx, iW, iX int32
	var fy, qO, CG, qP, qQ, iY, iZ, qR, i0, qS, qT, i1, CH, qU, CI, qV int32
	var fz, i2, i3, fA, qW, CJ, qX, qY, i4, qZ, q0, q1, q2, q3, q4, q5 int32
	var fB, i5, i6, fC, q6, CK, q7, q8, i7, q9, ra, rb, rc, rd, re, rf int32
	var rg, rh, ri, i8, i9, ja, jb, c7, c8, jc, jd, rj, rk, fD, rl, c9 int32
	var rm, rn, ro, rp, je, jf, jg, jh, ji, jj, da, db, dc, dd, CL, CM int32
	var CN, v, rq, rr, de, fE, CO, bX, rs, CP, CQ, CR, rt, CS, CT, ru int32
	var CU, rv, CV, CW, CX, rw, CY, CZ, jk, rx, ry, jl, C0, rz, rA, C1 int32
	var C2, rB, rC, rD, C3, aS, aT, C4, C5, C6, C7, C8, C9, Da, Db, Dc int32
	var Dd, De, Df, Dg, Dh, rE, jm, jn, rF, rG, rH, jo, aq, aU, aM, jp int32
	var jq, jr, Di, rI, fF, rJ, rK, d8, js, bY, rL, aK, fG, rM, rN, rO int32
	var rP, rQ, rR, rS, rT, rU, rV, rW, rX, rY, rZ, r0, r1, r2, r3, r4 int32
	var r5, r6, r7, r8, r9, sa, sb, sc, jt, sd, se, sf, sg, sh, si, sj int32
	var sk, sl, sm, sn, so, Dj, fH, fI, sp, ju, sq, sr, Dk, ss, fJ, st int32
	var su, Dl, Dm, jv, jw, sv, jx, sw, sx, Dn, sy, d9, jy, jz, jA, jB int32
	var sz, sA, Do, jC, sB, sC, sD, sE, ea, fK, sF, jD, jE, cn, eb, fL int32
	var sG, fM, sH, Dp, Dq, jF, jG, jH, jI, jJ, ec, sI, sJ, df, sK, Dr int32
	var sL, sM, co, fN, sN, Ds, Dt, bD, jK, ed, sO, sP, jL, sQ, jM, Du int32
	var sR, sS, sT, jN, sU, jO, sV, jP, sW, jQ, jR, sX, Dv, jS, Dw, Dx int32
	var Dy, sY, ak, Dz, DA, DB, ee, bZ, DC, w, sZ, s0, dg, fO, DD, b0 int32
	var s1, DE, DF, DG, s2, DH, DI, s3, DJ, s4, DK, DL, DM, s5, DN, DO int32
	var jT, s6, s7, jU, DP, s8, s9, DQ, DR, ta, tb, tc, DS, aV, aW, DT int32
	var DU, DV, DW, DX, DY, DZ, D0, D1, D2, D3, D4, D5, D6, td, jV, jW int32
	var te, tf, tg, jX, ar, aX, aN, jY, jZ, j0, D7, th, fP, ti, tj, ef int32
	var j1, bE, tk, aL, fQ, tl, tm, tn, to, tp, tq, tr, ts, tt, tu, tv int32
	var tw, tx, ty, tz, tA, tB, tC, tD, tE, tF, tG, tH, tI, tJ, tK, tL int32
	var j2, tM, tN, tO, tP, tQ, tR, tS, tT, tU, tV, tW, tX, D8, fR, fS int32
	var tY, j3, tZ, t0, D9, t1, fT, t2, t3, Ea, Eb, j4, j5, t4, j6, t5 int32
	var t6, Ec, t7, eg, j7, j8, j9, ka, t8, t9, Ed, kb, ua, ub, uc, ud int32
	var eh, fU, ue, kc, kd, cp, ei, fV, uf, fW, ug, Ee, Ef, ke, kf, kg int32
	var kh, ki, ej, uh, ui, dh, uj, Eg, uk, ul, cq, fX, um, Eh, Ei, bF int32
	var kj, ek, un, uo, kk, up, kl, Ej, uq, ur, us, km, ut, kn, uu, ko int32
	var uv, kp, kq, uw, Ek, kr, El, Em, En, ux, af, Eo, uy, uz, uA, uB int32
	var uC, Q, bG, bH, cr, R, b1, el, cs, ct, cu, cv, cw, cx, cy, cz int32
	var di, dj, bI, bJ, b2, bK, aY, fY, em, uD, aZ, a3, b3, ks, fZ, uE int32
	var uF, f0, uG, uH, Ep, uI, f1, Eq, Er, uJ, uK, uL, Es, Et, Eu, kt int32
	var ae, en, dk, Ev, Ew, ku, b4, uM, uN, uO, bL, bf, eo, kv, Ex, f2 int32
	var uP, ep, Ey, kw, uQ, uR, uS, dl, kx, eq, a7, Ez, EA, uT, ky, cA int32
	var f3, uU, uV, uW, kz, f4, kA, uX, kB, EB, uY, uZ, f5, u0, u1, u2 int32
	var kC, EC, u3, u4, u5, u6, kD, dm, u7, u8, cB, er, ED, u9, kE, EE int32
	var f6, bM, kF, va, cC, cD, cE, es, vb, a4, EF, kG, kH, kI, kJ, vc int32
	var vd, ve, vf, vg, vh, kK, kL, vi, EG, vj, kM, vk, vl, kN, vm, vn int32
	var bg, bh, vo, EH, vp, EI, vq, EJ, vr, EK, vs, EL, vt, EM, vu, EN int32
	var vv, EO, vw, vx, vy, vz, f7, vA, kO, kP, vB, EP, vC, kQ, vD, vE int32
	var kR, vF, vG, bi, bj, vH, EQ, vI, ER, vJ, ES, vK, ET, vL, EU, vM int32
	var EV, vN, EW, vO, EX, vP, vQ, vR, f8, kS, kT, kU, vS, EY, vT, vU int32
	var vV, vW, kV, vX, vY, bk, bl, vZ, EZ, v0, E0, v1, E1, v2, E2, v3 int32
	var E3, v4, E4, v5, E5, v6, E6, v7, v8, v9, kW, wa, wb, kX, kY, wc int32
	var E7, wd, kZ, we, wf, k0, wg, wh, bm, bn, wi, E8, wj, E9, wk, Fa int32
	var wl, Fb, wm, Fc, wn, Fd, wo, Fe, wp, Ff, wq, wr, ws, et, b5, b6 int32
	var bo, wt, wu, Fg, k1, eu, ev, wv, Fh, ww, Fi, wx, Fj, wy, wz, wA int32
	var wB, k2, k3, k4, a0, a1, wC, Fk, wD, Fl, k5, Fm, wE, Fn, wF, Fo int32
	var wG, Fp, wH, Fq, wI, Fr, wJ, Fs, wK, Ft, wL, Fu, wM, Fv, wN, wO int32
	var wP, k6, cF, f9, ga, Fw, wQ, gb, wR, k7, k8, Fx, wS, Fy, k9, Fz int32
	var ew, wT, ex, wU, FA, wV, FB, FC, bN, bp, bq, bO, la, gc, lb, gd int32
	var wW, wX, wY, wZ, w0, w1, w2, w3, w4, FD, FE, lc, w5, FF, w6, w7 int32
	var w8, ge, w9, gf, ld, xa, FG, gg, xb, xc, le, xd, ey, dn, cG, lf int32
	var br, do, xe, lg, xf, xg, xh, xi, xj, xk, gh, gi, xl, lh, FH, gj int32
	var xm, xn, xo, li, xp, xq, xr, xs, lj, xt, xu, FI, FJ, xv, ez, xw int32
	var eA, xx, xy, gk, xz, gl, gm, gn, xA, xB, FK, xC, lk, ll, lm, xD int32
	var bs, ln, eB, xE, xF, xG, xH, xI, xJ, xK, xL, dp, eC, lo, lp, cH int32
	var lq, lr, b7, FL, gp, xM, gq, ls, FM, lt, xN, lu, xO, xP, xQ, lv int32
	var xR, FN, FO, xS, xT, xU, xV, xW, xX, xY, dq, eD, eE, lw, aO, eF int32
	var gr, lx, ly, lz, lA, lB, lC, lD, lE, eG, eH, eI, eJ, dr, eK, eL int32
	var lF, xZ, FP, x0, x1, x2, gs, x3, gt, lG, x4, FQ, gu, x5, x6, lH int32
	var x7, eM, ds, cI, lI, bt, dt, x8, lJ, FR, x9, ya, yb, yc, yd, ye int32
	var gv, lK, yf, gw, FS, gx, yg, yh, yi, lL, yj, yk, yl, ym, lM, yn int32
	var yo, FT, FU, FV, lN, lO, yp, yq, lP, yr, gy, ys, yt, yu, FW, yv int32
	var lQ, lR, lS, yw, b8, lT, eN, yx, yy, yz, yA, yB, yC, yD, yE, du int32
	var eO, lU, lV, cJ, lW, lX, b9, gz, yF, gA, lY, FX, lZ, yG, l2, yH int32
	var yI, yJ, l3, yK, FY, FZ, yL, yM, yN, yO, yP, dv, eP, eQ, gB, an int32
	var dw, eR, gC, gD, gE, gF, gG, gH, gI, gJ, eS, eT, eU, eV, eW, cK int32
	var dx, yQ, yR, yS, yT, yU, yV, yW, yX, yY, yZ, y0, y1, l4, y2, eX int32
	var F0, F1, F2, l5, F3, F4, y3, F5, y4, l6, l7, y5, y6, l8, l9, y7 int32
	var cL, y8, ma, mb, y9, F6, za, zb, zc, zd, ze, mc, zf, bu, bv, zg int32
	var F7, zh, F8, zi, F9, zj, Ga, zk, Gb, zl, Gc, zm, Gd, zn, Ge, zo int32
	var zp, zq, md, zr, Gf, zs, me, mf, mg, mh, gK, mi, mj, mk, ml, mm int32
	var mn, mo, mp, mq, mr, ms, mt, mu, mv, mw, mx, my, Gg, zt, zu, zv int32
	var zw, zx, zy, zz, Gh, mz, mA, mB, zA, zB, zC, zD, zE, zF, zG, zH int32
	var zI, dy, mC, mD, dz, gL, gM, ca, gN, zJ, mE, Gi, gO, mF, Gj, gP int32
	var Gk, Gl, Gm, Gn, zK, zL, mG, mH, zM, zN, cb, gQ, gR, cM, Go, mI int32
	var mJ, mK, zO, mL, Gp, cN, Gq, Gr, Gs, Gt, zP, mM, mN, cc, gS, gT int32
	var cO, Gu, mO, mP, mQ, zQ, mR, Gv, cP, Gw, Gx, Gy, Gz, zR, mS, mT int32
	var cd, bP, eY, dA, zS, mU, zT, zU, GA, mV, GB, gU, mW, gV, gW, GC int32
	var GD, GE, zV, zW, zX, zY, zZ, mX, z0, mY, z1, z2, mZ, a5, a2, dB int32
	var bQ, cQ, GF, m0, z3, z4, GG, m1, m2, z5, z6, GH, m3, m4, z7, z8 int32
	var GI, m5, GJ, eZ, dC, dD, dE, GK, GL, z9, m6, m7, m8, m9, Aa, Ab int32
	var Ac, Ad, Ae, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, x int32
	var H, I, y, J, L, N, O, K, D, A, C, E, GM, Af, GN, GO int32
	var GP, e0, dF, GQ, GR, e1, GS, GT, GU, Ag, Ah, GV, GW, GX, na, GY int32
	var Ai, GZ, nb, Aj, Ak, Al, Am, nc, An, Ao, Ap, Aq, a8, a9 int32
	var gX, gY, gZ int64
	Ar = m.G0
	bb = Ar - 16
	m.G0 = bb
	bw = -2
	if l0 == 0 {
		a8 = bb
		a9 = bw
		goto j
	}
	As = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if As == 0 {
		a8 = bb
		a9 = bw
		goto j
	}
	At = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if At == 0 {
		a8 = bb
		a9 = bw
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aP == 0 {
		a8 = bb
		a9 = bw
		goto j
	}
	Au = *(*int32)(unsafe.Add(a, uint32(aP)))
	if Au != l0 {
		a8 = bb
		a9 = bw
		goto j
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if 31 < uint32(g0+-16180) {
		a8 = bb
		a9 = bw
		goto j
	}
	nd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if nd == 0 {
		a8 = bb
		a9 = bw
		goto j
	}
	ne = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ne != 0 {
		goto ba
	}
	Av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if Av != 0 {
		a8 = bb
		a9 = bw
		goto j
	}
ba:
	if g0 != 16191 {
		ng = g0
		goto bb
	}
	nf = 16192
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = nf
	ng = nf
bb:
	Aw = *(*int32)(unsafe.Add(a, uint32(aP)+64))
	Ax = *(*int32)(unsafe.Add(a, uint32(aP)+60))
	nh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ni = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	as = l0
	at = l1
	au = bb
	av = bw
	aw = aP
	o = ng
	ag = nd
	q = ne
	ax = aP + 116
	ay = l1 + -5
	az = aP + 92
	aA = aP + 114
	aB = aP + 756
	aC = aP + 88
	aD = aP + 112
	aE = aP + 1332
	r = Aw
	s = Ax
	P = 0
	aF = nh
	t = nh
	ah = ni
	ai = ni
	e = as
	k = at
	g = au
	aG = av
	b = aw
	G = o
	j = ag
	c = q
	F = ax
	aH = ay
	ao = az
	aI = aA
	B = aB
	al = aC
	z = aD
	am = aE
	d = r
	h = s
	l = P
	p = aF
	f = t
	i = ah
	n = ai
a:
	switch G + -16180 {
	case 0:
		goto bc
	case 1:
		goto bd
	case 2:
		goto be
	case 3:
		goto bf
	case 4:
		goto bg
	case 5:
		dy = c
		mC = d
		mD = h
		dz = f
		goto G
	case 6:
		cb = c
		gQ = d
		gR = h
		cM = f
		goto H
	case 7:
		cc = c
		gS = d
		gT = h
		cO = f
		goto I
	case 8:
		cd = c
		bP = d
		eY = h
		dA = f
		goto J
	case 9:
		goto bh
	case 10:
		hs = c
		ht = d
		hu = h
		hv = f
		goto K
	case 11:
		hx = c
		hy = d
		hz = h
		hA = f
		goto L
	case 12:
		cV = c
		bR = d
		dS = h
		dT = f
		goto M
	case 13:
		goto bi
	case 14:
		of = c
		og = d
		oh = h
		oi = f
		goto N
	case 15:
		dW = c
		e9 = d
		fa = h
		cX = f
		goto O
	case 16:
		goto bj
	case 17:
		goto bk
	case 18:
		goto bl
	case 19:
		uy = c
		uz = d
		uA = h
		uB = l
		uC = f
		goto P
	case 20:
		Q = e
		bG = k
		bH = g
		cr = aG
		R = b
		b1 = j
		el = c
		cs = F
		ct = aH
		cu = ao
		cv = aI
		cw = B
		cx = al
		cy = z
		cz = am
		di = d
		dj = h
		bI = l
		bJ = p
		b2 = f
		bK = i
		aY = n
		goto Q
	case 21:
		goto bm
	case 22:
		dq = e
		eD = k
		eE = g
		lw = aG
		aO = b
		eF = j
		gr = c
		lx = F
		ly = aH
		lz = ao
		lA = aI
		lB = B
		lC = al
		lD = z
		lE = am
		eG = d
		eH = h
		eI = l
		eJ = p
		dr = f
		eK = i
		eL = n
		goto R
	case 23:
		goto bn
	case 24:
		dv = e
		eP = k
		eQ = g
		gB = aG
		an = b
		dw = j
		eR = c
		gC = F
		gD = aH
		gE = ao
		gF = aI
		gG = B
		gH = al
		gI = z
		gJ = am
		eS = d
		eT = h
		eU = l
		eV = p
		eW = f
		cK = i
		dx = n
		goto S
	case 25:
		goto bo
	case 26:
		goto bp
	case 27:
		goto bq
	case 28:
		Aa = c
		Ab = d
		Ac = h
		Ad = f
		Ae = n
		goto T
	case 29:
		x = e
		H = k
		I = g
		y = b
		J = j
		L = c
		N = d
		O = h
		K = p
		D = f
		A = i
		C = n
		E = -3
		goto b
	case 30:
		Aq = g
		goto U
	default:
		a8 = g
		a9 = aG
	}
j:
	m.G0 = a8 + 16
	return a9
U:
	a8 = Aq
	a9 = -4
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(x))) = L
	*(*int32)(unsafe.Add(a, uint32(y)+64)) = N
	*(*int32)(unsafe.Add(a, uint32(y)+60)) = O
	GM = *(*int32)(unsafe.Add(a, uint32(y)+44))
	if GM != 0 {
		goto V
	}
	if C == A {
		e0 = D
		dF = A
		goto s
	}
	Af = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if 16208 < uint32(Af) {
		e0 = D
		dF = A
		goto s
	}
	if H != 4 {
		goto V
	}
	if 16205 < uint32(Af) {
		e0 = D
		dF = A
		goto s
	}
V:
	GN = Fn8096(m, x, J, C-A)
	a = m.M
	if GN != 0 {
		goto br
	}
	GO = *(*int32)(unsafe.Add(a, uint32(x)+16))
	GP = *(*int32)(unsafe.Add(a, uint32(x)+4))
	e0 = GP
	dF = GO
s:
	GQ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = K - e0 + GQ
	GR = *(*int32)(unsafe.Add(a, uint32(x)+20))
	e1 = C - dF
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = GR + e1
	GS = *(*int32)(unsafe.Add(a, uint32(y)+32))
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = GS + e1
	GT = int32(*(*uint8)(unsafe.Add(a, uint32(y)+12)))
	if GT&4 == 0 {
		goto W
	}
	if C == dF {
		goto W
	}
	GU = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Ag = GU - e1
	Ah = *(*int32)(unsafe.Add(a, uint32(y)+28))
	GV = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if GV == 0 {
		goto bs
	}
	GW = Fn8075(m, Ah, Ag, e1)
	a = m.M
	na = GW
bt:
	*(*int32)(unsafe.Add(a, uint32(x)+48)) = na
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = na
W:
	GY = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if GY != 0 {
		goto bu
	}
	Ai = 0
bv:
	GZ = *(*int32)(unsafe.Add(a, uint32(y)+64))
	nb = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if nb == 16191 {
		goto bw
	}
	Aj = 0
bx:
	Ak = 256
	if nb == 16194 {
		goto by
	}
	Al = 0
bz:
	if nb == 16199 {
		goto bA
	}
	Am = Al
bB:
	*(*int32)(unsafe.Add(a, uint32(x)+44)) = Ai + GZ + Aj + Am
	if E != 0 {
		goto bC
	}
	nc = -5
bD:
	if C == dF {
		goto bE
	}
	An = E
bF:
	if K == e0 {
		goto bG
	}
	Ao = E
bH:
	if H == 4 {
		goto bI
	}
	Ap = Ao
bJ:
	a8 = I
	a9 = Ap
	goto j
c:
	x = S
	H = T
	I = U
	y = V
	J = W
	L = X
	N = Y
	O = Z
	K = ab
	D = 0
	A = ac
	C = ad
	E = aa
	goto b
T:
	x = e
	H = k
	I = g
	y = b
	J = j
	L = Aa
	N = Ab
	O = Ac
	K = p
	D = Ad
	A = i
	C = Ae
	E = 1
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16208
	Aa = m6
	Ab = m7
	Ac = m8
	Ad = m9
	Ae = cQ
	goto T
bK:
	z9 = 0
	m6 = dE
	m7 = z9
	m8 = z9
	m9 = dD
	goto t
X:
	if mZ == 0 {
		m6 = a5
		m7 = a2
		m8 = dB
		m9 = bQ
		goto t
	}
	GF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if GF == 0 {
		m6 = a5
		m7 = a2
		m8 = dB
		m9 = bQ
		goto t
	}
	if uint32(a2) <= 31 {
		goto bL
	}
	eZ = a2
	dC = dB
	dD = bQ
	dE = a5
o:
	if mZ&4 == 0 {
		goto Y
	}
	GK = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if dC == GK {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 16896787
	GL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = GL
	q = dE
	r = eZ
	s = dC
	t = dD
	ai = cQ
	G = o
	c = q
	d = r
	h = s
	f = t
	n = ai
	goto a
J:
	zS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if zS&512 == 0 {
		zW = cd
		zX = bP
		zY = eY
		zZ = dA
		goto Z
	}
	if uint32(bP) <= 15 {
		goto bM
	}
	gU = cd
	mW = bP
	gV = eY
	gW = dA
aa:
	GC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if GC&4 == 0 {
		goto ab
	}
	GD = int32(*(*uint16)(unsafe.Add(a, uint32(b)+28)))
	if gV == GD {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 16899556
	GE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = GE
	q = gU
	r = mW
	s = gV
	t = gW
	G = o
	c = q
	d = r
	h = s
	f = t
	goto a
I:
	Gu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	if Gu&16 == 0 {
		goto bN
	}
	if cO == 0 {
		S = e
		T = k
		U = g
		V = b
		W = j
		X = cc
		Y = gS
		Z = gT
		aa = l
		ab = p
		ac = i
		ad = n
		goto c
	}
	mO = 0
bO:
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(cc+mO))))
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if mQ == 0 {
		goto u
	}
	zQ = *(*int32)(unsafe.Add(a, uint32(mQ)+36))
	if zQ == 0 {
		goto u
	}
	mR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Gv = *(*int32)(unsafe.Add(a, uint32(mQ)+40))
	if uint32(Gv) <= uint32(mR) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mR + 1
	*(*uint8)(unsafe.Add(a, uint32(zQ+mR))) = uint8(mP)
u:
	cP = mO + 1
	if mP&255 == 0 {
		goto bP
	}
	if uint32(cP) < uint32(cO) {
		mO = cP
		goto bO
	}
bP:
	Gw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	if Gw&2 == 0 {
		goto ac
	}
	Gx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if Gx&4 == 0 {
		goto ac
	}
	Gy = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Gz = Fn8075(m, Gy, cc, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Gz
ac:
	if mP&255 != 0 {
		goto bQ
	}
	mS = cc + cP
	mT = cO - cP
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16188
	cd = mS
	bP = gS
	eY = gT
	dA = mT
	goto J
H:
	Go = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	if Go&8 == 0 {
		goto bR
	}
	if cM == 0 {
		S = e
		T = k
		U = g
		V = b
		W = j
		X = cb
		Y = gQ
		Z = gR
		aa = l
		ab = p
		ac = i
		ad = n
		goto c
	}
	mI = 0
bS:
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(cb+mI))))
	mK = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if mK == 0 {
		goto v
	}
	zO = *(*int32)(unsafe.Add(a, uint32(mK)+28))
	if zO == 0 {
		goto v
	}
	mL = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Gp = *(*int32)(unsafe.Add(a, uint32(mK)+32))
	if uint32(Gp) <= uint32(mL) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mL + 1
	*(*uint8)(unsafe.Add(a, uint32(zO+mL))) = uint8(mJ)
v:
	cN = mI + 1
	if mJ&255 == 0 {
		goto bT
	}
	if uint32(cN) < uint32(cM) {
		mI = cN
		goto bS
	}
bT:
	Gq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	if Gq&2 == 0 {
		goto ae
	}
	Gr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if Gr&4 == 0 {
		goto ae
	}
	Gs = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Gt = Fn8075(m, Gs, cb, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Gt
ae:
	if mJ&255 != 0 {
		goto bU
	}
	mM = cb + cN
	mN = cM - cN
af:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16187
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	cc = mM
	gS = gQ
	gT = gR
	cO = mN
	goto I
G:
	gL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if gL&1024 == 0 {
		zM = dy
		zN = dz
		goto ag
	}
	gM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if uint32(gM) < uint32(dz) {
		goto bV
	}
	ca = dz
bW:
	if ca == 0 {
		zL = gM
		mG = dy
		mH = dz
		goto bX
	}
	gN = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if gN == 0 {
		gP = gL
		goto w
	}
	zJ = *(*int32)(unsafe.Add(a, uint32(gN)+16))
	if zJ == 0 {
		gP = gL
		goto w
	}
	mE = *(*int32)(unsafe.Add(a, uint32(gN)+24))
	Gi = *(*int32)(unsafe.Add(a, uint32(gN)+20))
	gO = Gi - gM
	if uint32(mE) <= uint32(gO) {
		gP = gL
		goto w
	}
	if uint32(mE) < uint32(gO+ca) {
		goto bY
	}
	mF = ca
bZ:
	if mF == 0 {
		goto b0
	}
	base.MemoryCopy(m, zJ+gO, dy, mF)
b0:
	Gj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gP = Gj
w:
	if gP&512 == 0 {
		goto ah
	}
	Gk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if Gk&4 == 0 {
		goto ah
	}
	Gl = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Gm = Fn8075(m, Gl, dy, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Gm
ah:
	Gn = *(*int32)(unsafe.Add(a, uint32(b)+68))
	zK = Gn - ca
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = zK
	zL = zK
	mG = dy + ca
	mH = dz - ca
bX:
	if zL == 0 {
		zM = mG
		zN = mH
		goto ag
	}
	x = e
	H = k
	I = g
	y = b
	J = j
	L = mG
	N = mC
	O = mD
	K = p
	D = mH
	A = i
	C = n
	E = l
	goto b
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16185
	dy = zF
	mC = zG
	mD = zH
	dz = zI
	goto G
aj:
	zE = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if zE == 0 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(zE)+16)) = 0
b1:
	zF = zB
	zG = zA
	zH = zC
	zI = zD
	goto ai
x:
	x = e
	H = k
	I = g
	y = b
	J = j
	L = mz
	N = mB
	O = mA
	K = p
	D = 0
	A = i
	C = n
	E = c5
	goto b
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 16803122
	Gh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = Gh
	q = i8
	r = i9
	s = ja
	P = c5
	t = jb
	G = o
	c = q
	d = r
	h = s
	l = P
	f = t
	goto a
ak:
	S = Q
	T = bG
	U = bH
	V = R
	W = b1
	X = el + b2
	Y = di + b2<<3
	Z = zz
	aa = bI
	ab = bJ
	ac = bK
	ad = aY
	goto c
al:
	S = Q
	T = bG
	U = bH
	V = R
	W = b1
	X = ey + cG
	Y = do + cG<<3
	Z = zy
	aa = bI
	ab = bJ
	ac = bK
	ad = aY
	goto c
am:
	S = lk
	T = ll
	U = lm
	V = bs
	W = ln
	X = eB + cH
	Y = dp + cH<<3
	Z = zx
	aa = lo
	ab = lp
	ac = lq
	ad = lr
	goto c
an:
	S = dq
	T = eD
	U = eE
	V = aO
	W = eF
	X = gr + dr
	Y = eG + dr<<3
	Z = zw
	aa = eI
	ab = eJ
	ac = eK
	ad = eL
	goto c
ao:
	S = dq
	T = eD
	U = eE
	V = aO
	W = eF
	X = eM + cI
	Y = dt + cI<<3
	Z = zv
	aa = eI
	ab = eJ
	ac = eK
	ad = eL
	goto c
ap:
	S = lQ
	T = lR
	U = lS
	V = b8
	W = lT
	X = eN + cJ
	Y = du + cJ<<3
	Z = zu
	aa = lU
	ab = lV
	ac = lW
	ad = lX
	goto c
aq:
	S = e
	T = k
	U = g
	V = b
	W = j
	X = ft + c6
	Y = d6 + c6<<3
	Z = zt
	aa = c5
	ab = p
	ac = i
	ad = n
	goto c
y:
	Gg = *(*int32)(unsafe.Add(a, uint32(gK)+4))
	as = me
	at = mf
	au = mg
	av = mh
	aw = gK
	o = Gg
	ag = mi
	q = mj
	ax = mk
	ay = ml
	az = mm
	aA = mn
	aB = mo
	aC = mp
	aD = mq
	aE = mr
	r = ms
	s = mt
	P = mu
	aF = mv
	t = mw
	ah = mx
	ai = my
	e = as
	k = at
	g = au
	aG = av
	b = aw
	G = o
	j = ag
	c = q
	F = ax
	aH = ay
	ao = az
	aI = aA
	B = aB
	al = aC
	z = aD
	am = aE
	d = r
	h = s
	l = P
	p = aF
	f = t
	i = ah
	n = ai
	goto a
b3:
	l4 = *(*int32)(unsafe.Add(a, uint32(an)+72))
	y2 = dx - cK
	if uint32(l4) <= uint32(y2) {
		goto b4
	}
	eX = l4 - y2
	F0 = *(*int32)(unsafe.Add(a, uint32(an)+48))
	if uint32(eX) <= uint32(F0) {
		goto ar
	}
	F1 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[44])))
	if F1 == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(dv)+24)) = 16897494
	F2 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	as = dv
	at = eP
	au = eQ
	av = gB
	aw = an
	o = F2
	ag = dw
	q = eR
	ax = gC
	ay = gD
	az = gE
	aA = gF
	aB = gG
	aC = gH
	aD = gI
	aE = gJ
	r = eS
	s = eT
	P = eU
	aF = eV
	t = eW
	ah = cK
	ai = dx
	e = as
	k = at
	g = au
	aG = av
	b = aw
	G = o
	j = ag
	c = q
	F = ax
	aH = ay
	ao = az
	aI = aA
	B = aB
	al = aC
	z = aD
	am = aE
	d = r
	h = s
	l = P
	p = aF
	f = t
	i = ah
	n = ai
	goto a
as:
	x = yQ
	H = yR
	I = yS
	y = yT
	J = yU
	L = yV
	N = yW
	O = yX
	K = yZ
	D = y0
	A = 0
	C = y1
	E = yY
	goto b
S:
	if cK != 0 {
		goto b3
	}
	yQ = dv
	yR = eP
	yS = eQ
	yT = an
	yU = dw
	yV = eR
	yW = eS
	yX = eT
	yY = eU
	yZ = eV
	y0 = eW
	y1 = dx
	goto as
at:
	if b9 == 0 {
		yM = eN
		yN = du
		yO = eO
		yP = cJ
		goto au
	}
	if uint32(b9) <= uint32(du) {
		yI = eN
		yJ = du
		l3 = eO
		yK = cJ
		goto av
	}
	if cJ == 0 {
		zu = eO
		goto ap
	}
	gz = du
	yF = eO
	gA = eN
	lY = 1 - cJ
b5:
	FX = int32(*(*uint8)(unsafe.Add(a, uint32(gA))))
	lZ = int32(int64(FX<<(uint(gz)%32)) + int64(yF))
	yG = gz + 8
	if uint32(b9) <= uint32(yG) {
		goto b6
	}
	l2 = 1
	yH = lY + l2
	if yH == l2 {
		zu = lZ
		goto ap
	}
	gz = yG
	yF = lZ
	gA = gA + l2
	lY = yH
	goto b5
R:
	lF = *(*int32)(unsafe.Add(a, uint32(aO)+84))
	xZ = -1
	FP = *(*int32)(unsafe.Add(a, uint32(aO)+92))
	x0 = int32(int64(xZ<<(uint(FP)%32)) ^ int64(xZ))
	x1 = lF + eH&x0<<2
	x2 = int32(*(*uint8)(unsafe.Add(a, uint32(x1)+1)))
	if uint32(eG) < uint32(x2) {
		goto b7
	}
	eM = gr
	ds = eH
	cI = dr
	lI = x1
	bt = x2
	dt = eG
b8:
	x8 = int32(*(*uint16)(unsafe.Add(a, uint32(lI)+2)))
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(lI))))
	if uint32(lJ) < 16 {
		goto b9
	}
	FR = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[45])))
	lN = lJ
	lO = eM
	yp = FR
	yq = ds
	lP = cI
	yr = x8
	gy = bt
	ys = dt
ca:
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[45]))) = yp + gy
	yt = ys - gy
	yu = int32(uint32(yq) >> (uint(gy) % 32))
	if lN&64 == 0 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(dq)+24)) = 16934693
	FW = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	as = dq
	at = eD
	au = eE
	av = lw
	aw = aO
	o = FW
	ag = eF
	q = lO
	ax = lx
	ay = ly
	az = lz
	aA = lA
	aB = lB
	aC = lC
	aD = lD
	aE = lE
	r = yt
	s = yu
	P = eI
	aF = eJ
	t = lP
	ah = eK
	ai = eL
	e = as
	k = at
	g = au
	aG = av
	b = aw
	G = o
	j = ag
	c = q
	F = ax
	aH = ay
	ao = az
	aI = aA
	B = aB
	al = aC
	z = aD
	am = aE
	d = r
	h = s
	l = P
	p = aF
	f = t
	i = ah
	n = ai
	goto a
aw:
	if b7 != 0 {
		goto cc
	}
	FL = *(*int32)(unsafe.Add(a, uint32(bs)+68))
	xU = FL
	xV = eB
	xW = dp
	xX = eC
	xY = cH
cd:
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = 16202
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[46]))) = xU
	dq = lk
	eD = ll
	eE = lm
	lw = xD
	aO = bs
	eF = ln
	gr = xV
	lx = xE
	ly = xF
	lz = xG
	lA = xH
	lB = xI
	lC = xJ
	lD = xK
	lE = xL
	eG = xW
	eH = xX
	eI = lo
	eJ = lp
	dr = xY
	eK = lq
	eL = lr
	goto R
Q:
	if uint32(b2) < 6 {
		goto ax
	}
	if uint32(bK) < 258 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = bK
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = b1
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(Q))) = el
	*(*int32)(unsafe.Add(a, uint32(R)+64)) = di
	*(*int32)(unsafe.Add(a, uint32(R)+60)) = dj
	fY = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	em = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	uD = aY - fY - em
	aZ = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	a3 = *(*int32)(unsafe.Add(a, uint32(aZ)+52))
	b3 = *(*int32)(unsafe.Add(a, uint32(aZ)+56))
	ks = *(*int32)(unsafe.Add(a, uint32(aZ)+44))
	fZ = b3 + ks
	uE = b3 + a3
	uF = a3 & 7
	f0 = em + fY
	uG = f0 + -257
	uH = *(*int32)(unsafe.Add(a, uint32(Q)))
	Ep = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	uI = uH + Ep + -5
	f1 = -1
	Eq = *(*int32)(unsafe.Add(a, uint32(aZ)+92))
	Er = *(*int32)(unsafe.Add(a, uint32(aZ)+88))
	uJ = a3 + aY
	uK = *(*int32)(unsafe.Add(a, uint32(aZ)+84))
	uL = *(*int32)(unsafe.Add(a, uint32(aZ)+80))
	Es = *(*int32)(unsafe.Add(a, uint32(aZ)+64))
	Et = *(*int32)(unsafe.Add(a, uint32(aZ)+60))
	Eu = *(*int32)(unsafe.Add(a, uint32(aZ)+48))
	kt = Et
	ae = em
	en = uH
	dk = Es
ce:
	if 14 < uint32(dk) {
		ku = kt
		b4 = en
		uM = dk
		goto cf
	}
	Ev = int32(*(*uint8)(unsafe.Add(a, uint32(en))))
	Ew = int32(*(*uint8)(unsafe.Add(a, uint32(en)+1)))
	ku = int32(int64(int32(int64(Ev<<(uint(dk)%32))+int64(kt))) + int64(Ew<<(uint(dk+8)%32)))
	b4 = en + 2
	uM = dk | 16
cf:
	uN = uL + ku&int32(int64(f1<<(uint(Er)%32))^int64(f1))<<2
	uO = int32(*(*uint8)(unsafe.Add(a, uint32(uN)+1)))
	bL = int32(uint32(ku) >> (uint(uO) % 32))
	bf = uM - uO
	eo = uN
cg:
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(eo))))
	if kv != 0 {
		goto ch
	}
	Ex = int32(*(*uint8)(unsafe.Add(a, uint32(eo)+2)))
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(Ex)
	bN = bL
	bp = ae + 1
	bq = b4
	bO = bf
k:
	if uint32(uI) <= uint32(bq) {
		la = bN
		gc = bp
		lb = bq
		gd = bO
		goto ay
	}
	if uint32(bp) < uint32(uG) {
		kt = bN
		ae = bp
		en = bq
		dk = bO
		goto ce
	}
	la = bN
	gc = bp
	lb = bq
	gd = bO
ay:
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = gc
	wW = gd & 7
	*(*int32)(unsafe.Add(a, uint32(aZ)+64)) = wW
	wX = lb - int32(uint32(gd)>>3)
	*(*int32)(unsafe.Add(a, uint32(Q))) = wX
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = uG - gc + 257
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = uI - wX + 5
	wY = -1
	*(*int32)(unsafe.Add(a, uint32(aZ)+60)) = la & int32(int64(wY<<(uint(wW)%32))^int64(wY))
	wZ = *(*int32)(unsafe.Add(a, uint32(R)+64))
	w0 = *(*int32)(unsafe.Add(a, uint32(R)+60))
	w1 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	w2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	w3 = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	w4 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	FD = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if FD != 16191 {
		me = Q
		mf = bG
		mg = bH
		mh = cr
		gK = R
		mi = w4
		mj = w2
		mk = cs
		ml = ct
		mm = cu
		mn = cv
		mo = cw
		mp = cx
		mq = cy
		mr = cz
		ms = wZ
		mt = w0
		mu = bI
		mv = bJ
		mw = w1
		mx = w3
		my = aY
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[45]))) = -1
	FE = *(*int32)(unsafe.Add(a, uint32(R)+4))
	as = Q
	at = bG
	au = bH
	av = cr
	aw = R
	o = FE
	ag = w4
	q = w2
	ax = cs
	ay = ct
	az = cu
	aA = cv
	aB = cw
	aC = cx
	aD = cy
	aE = cz
	r = wZ
	s = w0
	P = bI
	aF = bJ
	t = w1
	ah = w3
	ai = aY
	e = as
	k = at
	g = au
	aG = av
	b = aw
	G = o
	j = ag
	c = q
	F = ax
	aH = ay
	ao = az
	aI = aA
	B = aB
	al = aC
	z = aD
	am = aE
	d = r
	h = s
	l = P
	p = aF
	f = t
	i = ah
	n = ai
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16200
	Q = e
	bG = k
	bH = g
	cr = aG
	R = b
	b1 = j
	el = uy
	cs = F
	ct = aH
	cu = ao
	cv = aI
	cw = B
	cx = al
	cy = z
	cz = am
	di = uz
	dj = uA
	bI = uB
	bJ = p
	b2 = uC
	bK = i
	aY = n
	goto Q
az:
	CD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+100))
	iR = CD + bB
	if uint32(iR) <= uint32(iQ) {
		da = iM
		db = iN
		dc = iO
		dd = iP
		goto ci
	}
	qB = -1
	CE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	qC = int32(int64(qB<<(uint(CE)%32)) ^ int64(qB))
	iS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ft = iM
	d6 = iN
	d7 = iO
	c6 = iP
	bC = iQ
cj:
	qD = d7 & qC
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(iS+qD<<2)+1)))
	if uint32(d6) < uint32(qE) {
		goto ck
	}
	bU = ft
	bV = d7
	bW = c6
	ba = d6
	qK = qD
	a6 = qE
cl:
	iV = int32(*(*uint16)(unsafe.Add(a, uint32(iS+qK<<2)+2)))
	if 15 < uint32(iV) {
		goto cm
	}
	qL = 1
	qM = bC + qL
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = qM
	*(*uint16)(unsafe.Add(a, uint32(F+bC<<(uint(qL)%32)))) = uint16(iV)
	jf = bU
	jg = ba - a6
	jh = int32(uint32(bV) >> (uint(a6) % 32))
	ji = bW
	jj = qM
cn:
	if uint32(jj) < uint32(iR) {
		ft = jf
		d6 = jg
		d7 = jh
		c6 = ji
		bC = jj
		goto cj
	}
	da = jf
	db = jg
	dc = jh
	dd = ji
ci:
	CL = int32(*(*uint16)(unsafe.Add(a, uint32(b)+628)))
	if CL != 0 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 16895931
	CM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = CM
	q = da
	r = db
	s = dc
	P = c5
	t = dd
	G = o
	c = q
	d = r
	h = s
	l = P
	f = t
	goto a
aA:
	if 18 < uint32(ck) {
		goto cp
	}
	oV = 3
	oW = ck & oV
	if oW == oV {
		ie = ck
		goto cq
	}
	ic = ck<<1 + 19561584
	oX = 0
cr:
	BK = int32(*(*uint16)(unsafe.Add(a, uint32(ic))))
	oY = 1
	BL = 0
	*(*uint16)(unsafe.Add(a, uint32(F+BK<<(uint(oY)%32)))) = uint16(BL)
	id = oX + oY
	if oW^id != 3 {
		ic = ic + 2
		oX = id
		goto cr
	}
	ie = ck + id
cq:
	if 15 < uint32(ck) {
		goto cs
	}
	c2 = ie<<1 + 19561584
	oZ = ie + -19
ct:
	BM = int32(*(*uint16)(unsafe.Add(a, uint32(c2))))
	fg = 1
	fh = 0
	*(*uint16)(unsafe.Add(a, uint32(F+BM<<(uint(fg)%32)))) = uint16(fh)
	BN = int32(*(*uint16)(unsafe.Add(a, uint32(c2+2))))
	*(*uint16)(unsafe.Add(a, uint32(F+BN<<(uint(fg)%32)))) = uint16(fh)
	o0 = 4
	BO = int32(*(*uint16)(unsafe.Add(a, uint32(c2+o0))))
	*(*uint16)(unsafe.Add(a, uint32(F+BO<<(uint(fg)%32)))) = uint16(fh)
	BP = int32(*(*uint16)(unsafe.Add(a, uint32(c2+6))))
	*(*uint16)(unsafe.Add(a, uint32(F+BP<<(uint(fg)%32)))) = uint16(fh)
	o1 = oZ + o0
	if o1 != 0 {
		c2 = c2 + 8
		oZ = o1
		goto ct
	}
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 19
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = am
	o2 = 0
	BQ = m.G0
	u = BQ - 64
	gX = 0
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = gX
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = gX
	*(*int64)(unsafe.Add(a, uint32(u)+48)) = gX
	*(*int64)(unsafe.Add(a, uint32(u)+56)) = gX
	o3 = 0
	c3 = F
cu:
	fi = u + 32
	BR = int32(*(*uint16)(unsafe.Add(a, uint32(c3))))
	bS = 1
	o4 = fi + BR<<(uint(bS)%32)
	BS = int32(*(*uint16)(unsafe.Add(a, uint32(o4))))
	BT = BS + bS
	*(*uint16)(unsafe.Add(a, uint32(o4))) = uint16(BT)
	BU = int32(*(*uint16)(unsafe.Add(a, uint32(c3+2))))
	o5 = fi + BU<<(uint(bS)%32)
	BV = int32(*(*uint16)(unsafe.Add(a, uint32(o5))))
	BW = BV + bS
	*(*uint16)(unsafe.Add(a, uint32(o5))) = uint16(BW)
	o6 = 4
	BX = int32(*(*uint16)(unsafe.Add(a, uint32(c3+o6))))
	o7 = fi + BX<<(uint(bS)%32)
	BY = int32(*(*uint16)(unsafe.Add(a, uint32(o7))))
	BZ = BY + bS
	*(*uint16)(unsafe.Add(a, uint32(o7))) = uint16(BZ)
	B0 = int32(*(*uint16)(unsafe.Add(a, uint32(c3+6))))
	o8 = fi + B0<<(uint(bS)%32)
	B1 = int32(*(*uint16)(unsafe.Add(a, uint32(o8))))
	B2 = B1 + bS
	*(*uint16)(unsafe.Add(a, uint32(o8))) = uint16(B2)
	ig = o3 + o6
	if 16 != ig {
		o3 = ig
		c3 = c3 + 8
		goto cu
	}
	o9 = 3
	ih = F + ig<<1
cv:
	B3 = int32(*(*uint16)(unsafe.Add(a, uint32(ih))))
	pa = 1
	pb = u + 32 + B3<<(uint(pa)%32)
	B4 = int32(*(*uint16)(unsafe.Add(a, uint32(pb))))
	B5 = B4 + pa
	*(*uint16)(unsafe.Add(a, uint32(pb))) = uint16(B5)
	pc = o9 + -1
	if pc != 0 {
		o9 = pc
		ih = ih + 2
		goto cv
	}
	pd = *(*int32)(unsafe.Add(a, uint32(al)))
	pe = int32(*(*uint16)(unsafe.Add(a, uint32(u)+62)))
	if pe == 0 {
		goto cw
	}
	ap = 15
	aR = pe
g:
	if uint32(pd) < uint32(ap) {
		goto cx
	}
	il = ap
cy:
	im = 1
	in = u + 32 | 2
cz:
	Ck = int32(*(*uint16)(unsafe.Add(a, uint32(in))))
	if Ck != 0 {
		fj = im
		goto cA
	}
	pj = im + 1
	if ap != pj {
		im = pj
		in = in + 2
		goto cz
	}
	fj = ap
cA:
	if uint32(fj) < uint32(il) {
		goto cB
	}
	pk = fj
cC:
	pl = fj
	d0 = ap
	io = aR
	bT = pk
	pm = 1
cD:
	aJ = -1
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(u)+34)))
	if 2 < uint32(fk) {
		aj = aJ
		goto e
	}
	pn = int32(*(*uint16)(unsafe.Add(a, uint32(u)+36)))
	po = (4-fk<<1)&65534 - pn
	if po < 0 {
		aj = aJ
		goto e
	}
	pp = int32(*(*uint16)(unsafe.Add(a, uint32(u)+38)))
	pq = po<<1 - pp
	if pq < 0 {
		aj = aJ
		goto e
	}
	pr = int32(*(*uint16)(unsafe.Add(a, uint32(u)+40)))
	ps = pq<<1 - pr
	if ps < 0 {
		aj = aJ
		goto e
	}
	pt = int32(*(*uint16)(unsafe.Add(a, uint32(u)+42)))
	pu = ps<<1 - pt
	if pu < 0 {
		aj = aJ
		goto e
	}
	pv = int32(*(*uint16)(unsafe.Add(a, uint32(u)+44)))
	pw = pu<<1 - pv
	if pw < 0 {
		aj = aJ
		goto e
	}
	px = int32(*(*uint16)(unsafe.Add(a, uint32(u)+46)))
	py = pw<<1 - px
	if py < 0 {
		aj = aJ
		goto e
	}
	pz = int32(*(*uint16)(unsafe.Add(a, uint32(u)+48)))
	pA = py<<1 - pz
	if pA < 0 {
		aj = aJ
		goto e
	}
	pB = int32(*(*uint16)(unsafe.Add(a, uint32(u)+50)))
	pC = pA<<1 - pB
	if pC < 0 {
		aj = aJ
		goto e
	}
	pD = int32(*(*uint16)(unsafe.Add(a, uint32(u)+52)))
	pE = pC<<1 - pD
	if pE < 0 {
		aj = aJ
		goto e
	}
	pF = int32(*(*uint16)(unsafe.Add(a, uint32(u)+54)))
	pG = pE<<1 - pF
	if pG < 0 {
		aj = aJ
		goto e
	}
	pH = int32(*(*uint16)(unsafe.Add(a, uint32(u)+56)))
	pI = pG<<1 - pH
	if pI < 0 {
		aj = aJ
		goto e
	}
	pJ = int32(*(*uint16)(unsafe.Add(a, uint32(u)+58)))
	pK = pI<<1 - pJ
	if pK < 0 {
		aj = aJ
		goto e
	}
	pL = int32(*(*uint16)(unsafe.Add(a, uint32(u)+60)))
	pM = pK<<1 - pL
	if pM < 0 {
		aj = aJ
		goto e
	}
	pN = pM << 1
	if uint32(pN) < uint32(io) {
		aj = aJ
		goto e
	}
	if pN == io {
		goto cE
	}
	if 1|pm != 0 {
		aj = aJ
		goto e
	}
cE:
	Cl = 0
	*(*uint16)(unsafe.Add(a, uint32(u)+2)) = uint16(Cl)
	*(*uint16)(unsafe.Add(a, uint32(u)+4)) = uint16(fk)
	pO = pn + fk
	*(*uint16)(unsafe.Add(a, uint32(u)+6)) = uint16(pO)
	pP = pp + pO
	*(*uint16)(unsafe.Add(a, uint32(u)+8)) = uint16(pP)
	pQ = pr + pP
	*(*uint16)(unsafe.Add(a, uint32(u)+10)) = uint16(pQ)
	pR = pt + pQ
	*(*uint16)(unsafe.Add(a, uint32(u)+12)) = uint16(pR)
	pS = pv + pR
	*(*uint16)(unsafe.Add(a, uint32(u)+14)) = uint16(pS)
	pT = px + pS
	*(*uint16)(unsafe.Add(a, uint32(u)+16)) = uint16(pT)
	pU = pz + pT
	*(*uint16)(unsafe.Add(a, uint32(u)+18)) = uint16(pU)
	pV = pB + pU
	*(*uint16)(unsafe.Add(a, uint32(u)+20)) = uint16(pV)
	pW = pD + pV
	*(*uint16)(unsafe.Add(a, uint32(u)+22)) = uint16(pW)
	pX = pF + pW
	*(*uint16)(unsafe.Add(a, uint32(u)+24)) = uint16(pX)
	pY = pH + pX
	*(*uint16)(unsafe.Add(a, uint32(u)+26)) = uint16(pY)
	pZ = pJ + pY
	*(*uint16)(unsafe.Add(a, uint32(u)+28)) = uint16(pZ)
	Cm = pL + pZ
	*(*uint16)(unsafe.Add(a, uint32(u)+30)) = uint16(Cm)
	fl = 0
	fm = F
cF:
	p0 = int32(*(*uint16)(unsafe.Add(a, uint32(fm))))
	if p0 == 0 {
		goto cG
	}
	ip = 1
	p1 = u + p0<<(uint(ip)%32)
	p2 = int32(*(*uint16)(unsafe.Add(a, uint32(p1))))
	Cn = p2 + ip
	*(*uint16)(unsafe.Add(a, uint32(p1))) = uint16(Cn)
	*(*uint16)(unsafe.Add(a, uint32(B+p2<<(uint(ip)%32)))) = uint16(fl)
cG:
	p3 = int32(*(*uint16)(unsafe.Add(a, uint32(fm+2))))
	if p3 == 0 {
		goto cH
	}
	fn = 1
	p4 = u + p3<<(uint(fn)%32)
	p5 = int32(*(*uint16)(unsafe.Add(a, uint32(p4))))
	Co = p5 + fn
	*(*uint16)(unsafe.Add(a, uint32(p4))) = uint16(Co)
	Cp = fl + fn
	*(*uint16)(unsafe.Add(a, uint32(B+p5<<(uint(fn)%32)))) = uint16(Cp)
cH:
	fo = fl + 2
	if 18 != fo {
		fl = fo
		fm = fm + 4
		goto cF
	}
	p6 = int32(*(*uint16)(unsafe.Add(a, uint32(F+fo<<1))))
	if p6 == 0 {
		goto cI
	}
	iq = 1
	p7 = u + p6<<(uint(iq)%32)
	p8 = int32(*(*uint16)(unsafe.Add(a, uint32(p7))))
	Cq = p8 + iq
	*(*uint16)(unsafe.Add(a, uint32(p7))) = uint16(Cq)
	*(*uint16)(unsafe.Add(a, uint32(B+p8<<(uint(iq)%32)))) = uint16(fo)
cI:
	p9 = 0
	switch o2 {
	case 0:
		d1 = 20
		ir = B
		is = B
		it = p9
		iu = p9
		goto aB
	case 1:
		goto cJ
	default:
	}
	d1 = 0
	ir = 19563936
	is = 19564000
	it = 0
	iu = 0
aB:
	qa = int32(1) << (uint(bT) % 32)
	qb = -1
	Cr = *(*int32)(unsafe.Add(a, uint32(z)))
	iv = 0
	qc = pl
	qd = iv
	qe = bT
	qf = iv
	d2 = iv
	fp = Cr
	qg = qb
	iw = qa
cK:
	ix = int32(1) << (uint(qe) % 32)
	cl = qc
	d3 = qd
	fq = qf
aC:
	qh = 1
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(B+fq<<(uint(qh)%32)))))
	if uint32(d1) <= uint32(fr+qh) {
		goto cL
	}
	iy = fr
	iz = 0
aD:
	iA = 2
	iB = cl - d2
	iC = int32(-1) << (uint(iB) % 32)
	d4 = fp + (int32(uint32(d3)>>(uint(d2)%32))<<(uint(iA)%32) + int32(int64(ix)+int64(iC))<<(uint(iA)%32))
	qj = ix
cM:
	*(*uint8)(unsafe.Add(a, uint32(d4))) = uint8(iz)
	*(*uint16)(unsafe.Add(a, uint32(d4+2))) = uint16(iy)
	*(*uint8)(unsafe.Add(a, uint32(d4+1))) = uint8(iB)
	qk = int32(int64(qj) + int64(iC))
	if qk != 0 {
		d4 = d4 + iC<<(uint(iA)%32)
		qj = qk
		goto cM
	}
	c4 = int32(1) << (uint(cl+-1) % 32)
cN:
	if c4&d3 != 0 {
		c4 = int32(uint32(c4) >> 1)
		goto cN
	}
	ql = u + 32 + cl<<1
	Cu = int32(*(*uint16)(unsafe.Add(a, uint32(ql))))
	qm = -1
	qn = Cu + qm
	*(*uint16)(unsafe.Add(a, uint32(ql))) = uint16(qn)
	if c4 != 0 {
		goto cO
	}
	cm = 0
cP:
	fs = fq + 1
	if qn&65535 != 0 {
		bA = cl
		goto cQ
	}
	if cl == d0 {
		goto cR
	}
	qo = 1
	Cv = int32(*(*uint16)(unsafe.Add(a, uint32(B+fs<<(uint(qo)%32)))))
	Cw = int32(*(*uint16)(unsafe.Add(a, uint32(F+Cv<<(uint(qo)%32)))))
	bA = Cw
cQ:
	if uint32(bA) <= uint32(bT) {
		cl = bA
		d3 = cm
		fq = fs
		goto aC
	}
	iD = cm & int32(int64(qa)+int64(qb))
	if iD == qg {
		cl = bA
		d3 = cm
		fq = fs
		goto aC
	}
	if d2 != 0 {
		goto cS
	}
	d5 = bT
cT:
	qp = bA - d5
	qq = int32(1) << (uint(qp) % 32)
	if uint32(d0) <= uint32(bA) {
		qv = qq
		iH = qp
		goto cU
	}
	iE = bA
	qr = qq
	iF = u + 32 + bA<<1
cV:
	Cx = int32(*(*uint16)(unsafe.Add(a, uint32(iF))))
	qs = qr - Cx
	if qs < 1 {
		goto cW
	}
	qt = 1
	qu = iE + qt
	if uint32(qu) < uint32(d0) {
		iE = qu
		qr = qs << (uint(qt) % 32)
		iF = iF + 2
		goto cV
	}
	iG = d0 - d5
cX:
	qv = int32(1) << (uint(iG) % 32)
	iH = iG
cU:
	qw = 1
	iI = qv + iw
	if it&base.B2i32(852 < uint32(iI)) != 0 {
		aj = qw
		goto e
	}
	if iu&base.B2i32(592 < uint32(iI)) != 0 {
		aj = qw
		goto e
	}
	qx = *(*int32)(unsafe.Add(a, uint32(z)))
	iJ = 2
	iK = qx + iD<<(uint(iJ)%32)
	*(*uint8)(unsafe.Add(a, uint32(iK)+1)) = uint8(bT)
	*(*uint8)(unsafe.Add(a, uint32(iK))) = uint8(iH)
	qy = fp + ix<<(uint(iJ)%32)
	Cy = int32(uint32(qy-qx) >> (uint(iJ) % 32))
	*(*uint16)(unsafe.Add(a, uint32(iK)+2)) = uint16(Cy)
	qc = bA
	qd = cm
	qe = iH
	qf = fs
	d2 = d5
	fp = qy
	qg = iD
	iw = iI
	goto cK
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16207
	mZ = oP
	a5 = oQ
	a2 = oR
	dB = oS
	bQ = oT
	cQ = oU
	goto X
aF:
	oO = 0
	oP = h6
	oQ = c1
	oR = oO
	oS = oO
	oT = c0
	oU = i
	goto aE
cY:
	oN = 16206
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = oN
	o = oN
	q = cV
	r = bR & -8
	s = int32(uint32(dS) >> (uint(bR&7) % 32))
	t = dT
	G = o
	c = q
	d = r
	h = s
	f = t
	goto a
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16192
	me = e
	mf = k
	mg = g
	mh = aG
	gK = b
	mi = j
	mj = c
	mk = F
	ml = aH
	mm = ao
	mn = aI
	mo = B
	mp = al
	mq = z
	mr = am
	ms = d
	mt = h
	mu = l
	mv = p
	mw = f
	mx = i
	my = n
	goto y
bp:
	ff = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ff != 0 {
		goto c0
	}
	oP = 0
	oQ = c
	oR = d
	oS = h
	oT = f
	oU = n
	goto aE
bo:
	if i == 0 {
		yQ = e
		yR = k
		yS = g
		yT = b
		yU = j
		yV = c
		yW = d
		yX = h
		yY = l
		yZ = p
		y0 = f
		y1 = n
		goto as
	}
	Bx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(Bx)
	oB = 16200
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = oB
	o = oB
	ag = j + 1
	ah = i + -1
	G = o
	j = ag
	i = ah
	goto a
aG:
	ow = hR
	dX = os
	cZ = ot
	fd = ou
	fe = ov
	hT = hR<<1 + 19561584
c1:
	if uint32(cZ) <= 2 {
		goto c2
	}
	hU = dX
	hV = fd
	hW = fe
	ox = cZ
c3:
	oy = 1
	hX = ow + oy
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hX
	Bv = int32(*(*uint16)(unsafe.Add(a, uint32(hT))))
	Bw = hV & 7
	*(*uint16)(unsafe.Add(a, uint32(F+Bv<<(uint(oy)%32)))) = uint16(Bw)
	oz = ox + -3
	oA = int32(uint32(hV) >> 3)
	if hS != hX {
		ow = hX
		dX = hU
		cZ = oz
		fd = oA
		fe = hW
		hT = hT + 2
		goto c1
	}
	ck = hS
	h8 = hU
	h9 = oz
	ia = oA
	ib = hW
	goto aA
bk:
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	or = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if uint32(or) <= uint32(hQ) {
		ck = hQ
		h8 = c
		h9 = d
		ia = h
		ib = f
		goto aA
	}
	hR = hQ
	os = c
	ot = d
	ou = h
	ov = f
	hS = or
	goto aG
z:
	ok = 31
	ol = cY & ok
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ol + 257
	om = int32(uint32(cY)>>5) & ok
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = om + 1
	on = int32(uint32(cY)>>10)&15 + 4
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = on
	oo = hP + -14
	op = int32(uint32(cY) >> 14)
	if 29 < uint32(ol) {
		goto c4
	}
	if uint32(om) < 30 {
		goto c5
	}
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 16836482
	Bt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = Bt
	q = fb
	r = oo
	s = op
	t = fc
	G = o
	c = q
	d = r
	h = s
	f = t
	goto a
c6:
	if nk != 0 {
		goto c7
	}
	x = e
	H = k
	I = g
	y = b
	J = j
	L = nj
	N = g1
	O = g2
	K = p
	D = 0
	A = i
	C = n
	E = l
	goto b
O:
	hN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if hN == 0 {
		goto c8
	}
	if uint32(hN) < uint32(cX) {
		goto c9
	}
	hO = cX
da:
	if uint32(hO) < uint32(i) {
		goto db
	}
	by = i
dc:
	if by != 0 {
		goto dd
	}
	x = e
	H = k
	I = g
	y = b
	J = j
	L = dW
	N = e9
	O = fa
	K = p
	D = cX
	A = i
	C = n
	E = l
	goto b
N:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16195
	dW = of
	e9 = og
	fa = oh
	cX = oi
	goto O
bi:
	cW = d & -8
	hF = int32(uint32(h) >> (uint(d&7) % 32))
	if uint32(d) <= 31 {
		goto de
	}
	ch = c
	dV = cW
	ci = hF
	cj = f
p:
	oe = ci & 65535
	if oe == int32(uint32(ci^-1)>>16) {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 16838382
	Bp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = Bp
	q = ch
	r = dV
	s = ci
	t = cj
	G = o
	c = q
	d = r
	h = s
	f = t
	goto a
M:
	Bi = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Bi != 0 {
		goto cY
	}
	if uint32(bR) <= 2 {
		goto dg
	}
	hB = cV
	dU = dS
	hC = dT
	hD = bR
dh:
	n7 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dU & n7
	switch int32(uint32(dU)>>(uint(n7)%32)) & 3 {
	default:
		hE = 16193
	case 1:
		goto di
	case 2:
		goto dj
	case 3:
		goto dk
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hE
dl:
	Bk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = Bk
	q = hB
	r = hD + -3
	s = int32(uint32(dU) >> 3)
	t = hC
	G = o
	c = q
	d = r
	h = s
	f = t
	goto a
L:
	if 2 <= uint32(aH) {
		cV = hx
		bR = hy
		dS = hz
		dT = hA
		goto M
	}
	x = e
	H = k
	I = g
	y = b
	J = j
	L = hx
	N = hy
	O = hz
	K = p
	D = hA
	A = i
	C = n
	E = l
	goto b
K:
	Bh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if Bh != 0 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = hv
	*(*int32)(unsafe.Add(a, uint32(e))) = hs
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ht
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hu
	a8 = g
	a9 = 2
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16190
	n3 = 8
	n4 = int32(uint32((cg^base.I32_rotr(cg, int32(16)))&-16711936)>>(uint(n3)%32)) ^ base.I32_rotr(cg, n3)
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = n4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n4
	n5 = 0
	hs = dQ
	ht = n5
	hu = n5
	hv = dR
	goto K
dn:
	nW = d + 8
	if nm != 0 {
		goto do
	}
	x = e
	H = k
	I = g
	y = b
	J = j
	L = nl
	N = nW
	O = g3
	K = p
	D = 0
	A = i
	C = n
	E = l
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dP
	nU = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if nU == 0 {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(nU)+20)) = dP
dp:
	nV = 0
	if hp&512 == nV {
		goto aI
	}
	Bb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if Bb&4 == 0 {
		goto aI
	}
	*(*uint16)(unsafe.Add(a, uint32(g)+12)) = uint16(dP)
	Bc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Bd = Fn8075(m, Bc, g+12, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Bd
aI:
	zF = hn
	zG = nV
	zH = 0
	zI = ho
	goto ai
aJ:
	if e8 != 0 {
		goto dq
	}
	x = e
	H = k
	I = g
	y = b
	J = j
	L = cU
	N = dO
	O = hk
	K = p
	D = 0
	A = i
	C = n
	E = l
	goto b
bg:
	hj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if hj&1024 != 0 {
		goto dr
	}
	zA = d
	zB = c
	zC = h
	zD = f
	goto aj
B:
	hi = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if hi == 0 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(hi)+12)) = int32(uint32(dN) >> 8)
	*(*int32)(unsafe.Add(a, uint32(hi)+8)) = dN & 255
ds:
	A5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	if A5&2 == 0 {
		goto aK
	}
	A6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if A6&4 == 0 {
		goto aK
	}
	*(*uint16)(unsafe.Add(a, uint32(g)+12)) = uint16(dN)
	A7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	A8 = Fn8075(m, A7, g+12, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A8
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16184
	e7 = 0
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if nQ&1024 != 0 {
		hk = e7
		cU = e5
		dO = e7
		e8 = e6
		hl = nQ
		goto aJ
	}
	zA = e7
	zB = e5
	zC = e7
	zD = e6
	goto aj
aL:
	if e4 == 0 {
		S = e
		T = k
		U = g
		V = b
		W = j
		X = cT
		Y = dM
		Z = hg
		aa = l
		ab = p
		ac = i
		ad = n
		goto c
	}
	nN = cT + 1
	nO = e4 + -1
	A3 = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	hh = int32(int64(A3<<(uint(dM)%32)) + int64(hg))
	if uint32(dM) <= 7 {
		goto dt
	}
	e5 = nN
	dN = hh
	e6 = nO
	goto B
bf:
	if 15 < uint32(d) {
		e5 = c
		dN = h
		e6 = f
		goto B
	}
	cT = c
	dM = d
	hg = h
	e4 = f
	goto aL
m:
	nL = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if nL == 0 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(nL)+4)) = cS
du:
	AZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	if AZ&2 == 0 {
		goto aM
	}
	A0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if A0&4 == 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cS
	A1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	A2 = Fn8075(m, A1, g+12, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A2
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16183
	nM = 0
	cT = dK
	dM = nM
	hg = nM
	e4 = dL
	goto aL
aN:
	if cR == 0 {
		S = e
		T = k
		U = g
		V = b
		W = j
		X = be
		Y = bx
		Z = hc
		aa = l
		ab = p
		ac = i
		ad = n
		goto c
	}
	nC = be + 1
	nD = cR + -1
	AV = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	hd = int32(int64(AV<<(uint(bx)%32)) + int64(hc))
	if uint32(bx) <= 23 {
		goto dv
	}
	dK = nC
	cS = hd
	dL = nD
	goto m
be:
	if 31 < uint32(d) {
		dK = c
		cS = h
		dL = f
		goto m
	}
	be = c
	bx = d
	hc = h
	cR = f
	goto aN
C:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bd
	if bd&255 == 8 {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 16943223
	AP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = AP
	q = dI
	r = e3
	s = bd
	t = dJ
	G = o
	c = q
	d = r
	h = s
	f = t
	goto a
dx:
	if no != 0 {
		goto dy
	}
	x = e
	H = k
	I = g
	y = b
	J = j
	L = nn
	N = g4
	O = g5
	K = p
	D = 0
	A = i
	C = n
	E = l
	goto b
bc:
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g6 == 0 {
		goto cZ
	}
	if 16 <= uint32(d) {
		ce = c
		dG = d
		bc = h
		cf = f
		goto aO
	}
	if f == 0 {
		S = e
		T = k
		U = g
		V = b
		W = j
		X = c
		Y = d
		Z = h
		aa = l
		ab = p
		ac = i
		ad = n
		goto c
	}
	g7 = d + 8
	np = c + 1
	nq = f + -1
	AF = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	g8 = int32(int64(AF<<(uint(d)%32)) + int64(h))
	if uint32(d) <= 7 {
		goto dz
	}
	ce = np
	dG = g7
	bc = g8
	cf = nq
aO:
	if g6&2 == 0 {
		goto aP
	}
	if bc != 35615 {
		goto aP
	}
	AH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if AH != 0 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 15
dA:
	e2 = 0
	nr = Fn8075(m, e2, e2, e2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = nr
	AI = 35615
	*(*uint16)(unsafe.Add(a, uint32(g)+12)) = uint16(AI)
	AJ = Fn8075(m, nr, g+12, 2)
	a = m.M
	ns = 16181
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ns
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = AJ
	o = ns
	q = ce
	r = 0
	s = e2
	t = cf
	G = o
	c = q
	d = r
	h = s
	f = t
	goto a
bd:
	if 16 <= uint32(d) {
		dI = c
		e3 = d
		bd = h
		dJ = f
		goto C
	}
	if f == 0 {
		S = e
		T = k
		U = g
		V = b
		W = j
		X = c
		Y = d
		Z = h
		aa = l
		ab = p
		ac = i
		ad = n
		goto c
	}
	g4 = d + 8
	nn = c + 1
	no = f + -1
	AE = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	g5 = int32(int64(AE<<(uint(d)%32)) + int64(h))
	if uint32(d) <= 7 {
		goto dx
	}
	dI = nn
	e3 = g4
	bd = g5
	dJ = no
	goto C
bh:
	if 32 <= uint32(d) {
		dQ = c
		cg = h
		dR = f
		goto l
	}
	if f == 0 {
		S = e
		T = k
		U = g
		V = b
		W = j
		X = c
		Y = d
		Z = h
		aa = l
		ab = p
		ac = i
		ad = n
		goto c
	}
	nl = c + 1
	nm = f + -1
	AD = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	g3 = int32(int64(AD<<(uint(d)%32)) + int64(h))
	if uint32(d) <= 23 {
		goto dn
	}
	dQ = nl
	cg = g3
	dR = nm
	goto l
bj:
	if 14 <= uint32(d) {
		fb = c
		hP = d
		cY = h
		fc = f
		goto z
	}
	if f == 0 {
		S = e
		T = k
		U = g
		V = b
		W = j
		X = c
		Y = d
		Z = h
		aa = l
		ab = p
		ac = i
		ad = n
		goto c
	}
	g1 = d + 8
	nj = c + 1
	nk = f + -1
	AC = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	g2 = int32(int64(AC<<(uint(d)%32)) + int64(h))
	if uint32(d) <= 5 {
		goto c6
	}
	fb = nj
	hP = g1
	cY = g2
	fc = nk
	goto z
bq:
	AB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	mZ = AB
	a5 = c
	a2 = d
	dB = h
	bQ = f
	cQ = n
	goto X
bl:
	AA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	iM = c
	iN = d
	iO = h
	c5 = l
	iP = f
	iQ = AA
	goto az
bm:
	Az = *(*int32)(unsafe.Add(a, uint32(b)+76))
	lk = e
	ll = k
	lm = g
	xD = aG
	bs = b
	ln = j
	eB = c
	xE = F
	xF = aH
	xG = ao
	xH = aI
	xI = B
	xJ = al
	xK = z
	xL = am
	dp = d
	eC = h
	lo = l
	lp = p
	cH = f
	lq = i
	lr = n
	b7 = Az
	goto aw
bn:
	Ay = *(*int32)(unsafe.Add(a, uint32(b)+76))
	lQ = e
	lR = k
	lS = g
	yw = aG
	b8 = b
	lT = j
	eN = c
	yx = F
	yy = aH
	yz = ao
	yA = aI
	yB = B
	yC = al
	yD = z
	yE = am
	du = d
	eO = h
	lU = l
	lV = p
	cJ = f
	lW = i
	lX = n
	b9 = Ay
	goto at
dz:
	if nq == 0 {
		x = e
		H = k
		I = g
		y = b
		J = j
		L = np
		N = g7
		O = g8
		K = p
		D = 0
		A = i
		C = n
		E = l
		goto b
	}
	AG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	ce = c + 2
	dG = d | 16
	bc = int32(int64(AG<<(uint(g7)%32)) + int64(g8))
	cf = f + -2
	goto aO
aP:
	nt = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if nt == 0 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(nt)+48)) = -1
dB:
	if g6&1 == 0 {
		goto dC
	}
	nu = 8
	AK = base.I32_rem_u_s(bc<<(uint(nu)%32)&65280+int32(uint32(bc)>>(uint(nu)%32)), int32(31))
	if AK == 0 {
		goto dD
	}
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 16896764
	AL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = AL
	q = ce
	r = dG
	s = bc
	t = cf
	G = o
	c = q
	d = r
	h = s
	f = t
	goto a
dD:
	if bc&15 != 8 {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16209
		*(*int32)(unsafe.Add(a, uint32(e)+24)) = 16943223
		AM = *(*int32)(unsafe.Add(a, uint32(b)+4))
		o = AM
		q = ce
		r = dG
		s = bc
		t = cf
		G = o
		c = q
		d = r
		h = s
		f = t
		goto a
	}
	nv = int32(uint32(bc) >> 4)
	g9 = nv & 15
	ha = g9 + 8
	nw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if nw != 0 {
		nx = nw
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ha
	nx = ha
dE:
	if 7 < uint32(g9) {
		goto dF
	}
	if uint32(ha) <= uint32(nx) {
		goto dG
	}
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 16907282
	AN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = AN
	q = ce
	r = dG + -4
	s = nv
	t = cf
	G = o
	c = q
	d = r
	h = s
	f = t
	goto a
dG:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = int32(256) << (uint(g9) % 32)
	ny = Fn8072(m, dH, dH, dH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ny
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ny
	if bc&8192 != 0 {
		goto dH
	}
	hb = 16191
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hb
	o = hb
	q = ce
	r = dH
	s = 0
	t = cf
	G = o
	c = q
	d = r
	h = s
	f = t
	goto a
dH:
	hb = 16189
	goto dI
dy:
	AO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	dI = c + 2
	e3 = d | 16
	bd = int32(int64(AO<<(uint(g4)%32)) + int64(g5))
	dJ = f + -2
	goto C
dw:
	if bd&57344 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16209
		*(*int32)(unsafe.Add(a, uint32(e)+24)) = 16797270
		AQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
		o = AQ
		q = dI
		r = e3
		s = bd
		t = dJ
		G = o
		c = q
		d = r
		h = s
		f = t
		goto a
	}
	nz = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if nz == 0 {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(nz))) = int32(uint32(bd)>>8) & 1
dJ:
	if bd&512 == 0 {
		goto aQ
	}
	AR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if AR&4 == 0 {
		goto aQ
	}
	nA = 8
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(nA)
	AS = int32(uint32(bd) >> (uint(nA) % 32))
	*(*uint8)(unsafe.Add(a, uint32(g)+13)) = uint8(AS)
	AT = *(*int32)(unsafe.Add(a, uint32(b)+28))
	AU = Fn8075(m, AT, g+12, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = AU
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16182
	nB = 0
	be = dI
	bx = nB
	hc = nB
	cR = dJ
	goto aN
dv:
	nE = bx + 8
	if nD == 0 {
		x = e
		H = k
		I = g
		y = b
		J = j
		L = nC
		N = nE
		O = hd
		K = p
		D = 0
		A = i
		C = n
		E = l
		goto b
	}
	nF = be + 2
	nG = cR + -2
	AW = int32(*(*uint8)(unsafe.Add(a, uint32(be)+1)))
	he = int32(int64(AW<<(uint(nE)%32)) + int64(hd))
	if !(uint32(bx) <= 15) {
		dK = nF
		cS = he
		dL = nG
		goto m
	}
	nH = bx + 16
	if nG == 0 {
		x = e
		H = k
		I = g
		y = b
		J = j
		L = nF
		N = nH
		O = he
		K = p
		D = 0
		A = i
		C = n
		E = l
		goto b
	}
	nI = be + 3
	nJ = cR + -3
	AX = int32(*(*uint8)(unsafe.Add(a, uint32(be)+2)))
	hf = int32(int64(AX<<(uint(nH)%32)) + int64(he))
	if !(uint32(bx) <= 7) {
		dK = nI
		cS = hf
		dL = nJ
		goto m
	}
	nK = bx + 24
	if nJ == 0 {
		S = e
		T = k
		U = g
		V = b
		W = j
		X = nI
		Y = nK
		Z = hf
		aa = l
		ab = p
		ac = i
		ad = n
		goto c
	}
	AY = int32(*(*uint8)(unsafe.Add(a, uint32(be)+3)))
	dK = be + 4
	cS = int32(int64(AY<<(uint(nK)%32)) + int64(hf))
	dL = cR + -4
	goto m
dt:
	nP = dM + 8
	if nO == 0 {
		S = e
		T = k
		U = g
		V = b
		W = j
		X = nN
		Y = nP
		Z = hh
		aa = l
		ab = p
		ac = i
		ad = n
		goto c
	}
	A4 = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+1)))
	e5 = cT + 2
	dN = int32(int64(A4<<(uint(nP)%32)) + int64(hh))
	e6 = e4 + -2
	goto B
dr:
	if 15 < uint32(d) {
		hn = c
		dP = h
		ho = f
		hp = hj
		goto A
	}
	hk = h
	cU = c
	dO = d
	e8 = f
	hl = hj
	goto aJ
dq:
	nR = cU + 1
	nS = e8 + -1
	A9 = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	hm = int32(int64(A9<<(uint(dO)%32)) + int64(hk))
	if !(uint32(dO) <= 7) {
		hn = nR
		dP = hm
		ho = nS
		hp = hl
		goto A
	}
	nT = dO + 8
	if nS == 0 {
		S = e
		T = k
		U = g
		V = b
		W = j
		X = nR
		Y = nT
		Z = hm
		aa = l
		ab = p
		ac = i
		ad = n
		goto c
	}
	Ba = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+1)))
	hn = cU + 2
	dP = int32(int64(Ba<<(uint(nT)%32)) + int64(hm))
	ho = e8 + -2
	hp = hl
	goto A
do:
	nX = c + 2
	nY = f + -2
	Be = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	hq = int32(int64(Be<<(uint(nW)%32)) + int64(g3))
	if !(uint32(d) <= 15) {
		dQ = nX
		cg = hq
		dR = nY
		goto l
	}
	nZ = d + 16
	if nY == 0 {
		x = e
		H = k
		I = g
		y = b
		J = j
		L = nX
		N = nZ
		O = hq
		K = p
		D = 0
		A = i
		C = n
		E = l
		goto b
	}
	n0 = c + 3
	n1 = f + -3
	Bf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	hr = int32(int64(Bf<<(uint(nZ)%32)) + int64(hq))
	if !(uint32(d) <= 7) {
		dQ = n0
		cg = hr
		dR = n1
		goto l
	}
	n2 = d + 24
	if n1 == 0 {
		S = e
		T = k
		U = g
		V = b
		W = j
		X = n0
		Y = n2
		Z = hr
		aa = l
		ab = p
		ac = i
		ad = n
		goto c
	}
	Bg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	dQ = c + 4
	cg = int32(int64(Bg<<(uint(n2)%32)) + int64(hr))
	dR = f + -4
	goto l
dm:
	hw = 0
	n6 = Fn8072(m, hw, hw, hw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = n6
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16191
	hx = hs
	hy = ht
	hz = hu
	hA = hv
	goto L
dg:
	if dT == 0 {
		S = e
		T = k
		U = g
		V = b
		W = j
		X = cV
		Y = bR
		Z = dS
		aa = l
		ab = p
		ac = i
		ad = n
		goto c
	}
	Bj = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	hB = cV + 1
	dU = int32(int64(Bj<<(uint(bR)%32)) + int64(dS))
	hC = dT + -1
	hD = bR | 8
	goto dh
dk:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 16917500
	hE = 16209
	goto aH
dj:
	hE = 16196
	goto aH
di:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 19561632
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 21474836489
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 19563680
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16199
	if k != 6 {
		goto dl
	}
	x = e
	H = k
	I = g
	y = b
	J = j
	L = hB
	N = hD + -3
	O = int32(uint32(dU) >> 3)
	K = p
	D = hC
	A = i
	C = n
	E = l
	goto b
de:
	if f == 0 {
		x = e
		H = k
		I = g
		y = b
		J = j
		L = c
		N = cW
		O = hF
		K = p
		D = 0
		A = i
		C = n
		E = l
		goto b
	}
	hG = cW + 8
	n8 = c + 1
	n9 = f + -1
	Bl = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	hH = int32(int64(Bl<<(uint(cW)%32)) + int64(hF))
	if !(uint32(d) <= 23) {
		ch = n8
		dV = hG
		ci = hH
		cj = n9
		goto p
	}
	if n9 == 0 {
		x = e
		H = k
		I = g
		y = b
		J = j
		L = n8
		N = hG
		O = hH
		K = p
		D = 0
		A = i
		C = n
		E = l
		goto b
	}
	hI = cW + 16
	oa = c + 2
	ob = f + -2
	Bm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	hJ = int32(int64(Bm<<(uint(hG)%32)) + int64(hH))
	if !(uint32(d) <= 15) {
		ch = oa
		dV = hI
		ci = hJ
		cj = ob
		goto p
	}
	if ob == 0 {
		x = e
		H = k
		I = g
		y = b
		J = j
		L = oa
		N = hI
		O = hJ
		K = p
		D = 0
		A = i
		C = n
		E = l
		goto b
	}
	hK = cW + 24
	oc = c + 3
	od = f + -3
	Bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	hL = int32(int64(Bn<<(uint(hI)%32)) + int64(hJ))
	if !(uint32(d) <= 7) {
		ch = oc
		dV = hK
		ci = hL
		cj = od
		goto p
	}
	if od == 0 {
		x = e
		H = k
		I = g
		y = b
		J = j
		L = oc
		N = hK
		O = hL
		K = p
		D = 0
		A = i
		C = n
		E = l
		goto b
	}
	Bo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	ch = c + 4
	dV = 32
	ci = int32(int64(Bo<<(uint(hK)%32)) + int64(hL))
	cj = f + -4
	goto p
df:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16194
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oe
	hM = 0
	if k != 6 {
		of = ch
		og = hM
		oh = hM
		oi = cj
		goto N
	}
	x = e
	H = k
	I = g
	y = b
	J = j
	L = ch
	N = 0
	O = hM
	K = p
	D = cj
	A = i
	C = n
	E = l
	goto b
c8:
	oj = 16191
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = oj
	o = oj
	q = dW
	r = e9
	s = fa
	t = cX
	G = o
	c = q
	d = r
	h = s
	f = t
	goto a
dd:
	if by == 0 {
		goto dK
	}
	base.MemoryCopy(m, j, dW, by)
dK:
	Bq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Bq - by
	Br = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = Br
	ag = j + by
	q = dW + by
	r = e9
	s = fa
	t = cX - by
	ah = i - by
	G = o
	j = ag
	c = q
	d = r
	h = s
	f = t
	i = ah
	goto a
c9:
	hO = hN
	goto da
db:
	by = hO
	goto dc
c7:
	Bs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	fb = c + 2
	hP = d | 16
	cY = int32(int64(Bs<<(uint(g1)%32)) + int64(g2))
	fc = f + -2
	goto z
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16197
	oq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = oq
	hR = oq
	os = fb
	ot = oo
	ou = op
	ov = fc
	hS = on
	goto aG
c2:
	if fe == 0 {
		S = e
		T = k
		U = g
		V = b
		W = j
		X = dX
		Y = cZ
		Z = fd
		aa = l
		ab = p
		ac = i
		ad = n
		goto c
	}
	Bu = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	hU = dX + 1
	hV = int32(int64(Bu<<(uint(cZ)%32)) + int64(fd))
	hW = fe + -1
	ox = cZ | 8
	goto c3
c0:
	if uint32(d) <= 31 {
		goto dL
	}
	dY = d
	bz = h
	c0 = f
	c1 = c
q:
	BC = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dZ = n - i
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = BC + dZ
	BD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = BD + dZ
	h4 = ff & 4
	if h4 == 0 {
		h6 = ff
		h7 = h4
		goto aR
	}
	if n == i {
		h6 = ff
		h7 = h4
		goto aR
	}
	oI = j - dZ
	oJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	BE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if BE == 0 {
		goto dM
	}
	BF = Fn8075(m, oJ, oI, dZ)
	a = m.M
	h5 = BF
dN:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = h5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h5
	oK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h6 = oK
	h7 = oK & 4
aR:
	if h7 == 0 {
		goto aF
	}
	oL = 8
	BH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if BH != 0 {
		goto dO
	}
	oM = int32(uint32((bz^base.I32_rotr(bz, int32(16)))&-16711936)>>(uint(oL)%32)) ^ base.I32_rotr(bz, oL)
dP:
	BI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if oM == BI {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 16896810
	BJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = BJ
	q = c1
	r = dY
	s = bz
	t = c0
	ai = i
	G = o
	c = q
	d = r
	h = s
	f = t
	n = ai
	goto a
dL:
	if f == 0 {
		S = e
		T = k
		U = g
		V = b
		W = j
		X = c
		Y = d
		Z = h
		aa = l
		ab = p
		ac = i
		ad = n
		goto c
	}
	hY = d + 8
	oC = c + 1
	oD = f + -1
	By = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	hZ = int32(int64(By<<(uint(d)%32)) + int64(h))
	if !(uint32(d) <= 23) {
		dY = hY
		bz = hZ
		c0 = oD
		c1 = oC
		goto q
	}
	if oD == 0 {
		x = e
		H = k
		I = g
		y = b
		J = j
		L = oC
		N = hY
		O = hZ
		K = p
		D = 0
		A = i
		C = n
		E = l
		goto b
	}
	h0 = d + 16
	oE = c + 2
	oF = f + -2
	Bz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	h1 = int32(int64(Bz<<(uint(hY)%32)) + int64(hZ))
	if !(uint32(d) <= 15) {
		dY = h0
		bz = h1
		c0 = oF
		c1 = oE
		goto q
	}
	if oF == 0 {
		x = e
		H = k
		I = g
		y = b
		J = j
		L = oE
		N = h0
		O = h1
		K = p
		D = 0
		A = i
		C = n
		E = l
		goto b
	}
	h2 = d + 24
	oG = c + 3
	oH = f + -3
	BA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	h3 = int32(int64(BA<<(uint(h0)%32)) + int64(h1))
	if !(uint32(d) <= 7) {
		dY = h2
		bz = h3
		c0 = oH
		c1 = oG
		goto q
	}
	if oH == 0 {
		x = e
		H = k
		I = g
		y = b
		J = j
		L = oG
		N = h2
		O = h3
		K = p
		D = 0
		A = i
		C = n
		E = l
		goto b
	}
	BB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	dY = d | 32
	bz = int32(int64(BB<<(uint(h2)%32)) + int64(h3))
	c0 = f + -4
	c1 = c + 4
	goto q
dM:
	BG = Fn8072(m, oJ, oI, dZ)
	a = m.M
	h5 = BG
	goto dN
dO:
	oM = bz
	goto dP
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16198
	qA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = qA
	iM = h8
	iN = h9
	iO = ia
	c5 = qA
	iP = ib
	iQ = o2
	goto az
dR:
	if aj == 0 {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 16797245
	CC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = CC
	q = h8
	r = h9
	s = ia
	P = aj
	t = ib
	G = o
	c = q
	d = r
	h = s
	l = P
	f = t
	goto a
e:
	goto dR
aS:
	*(*int32)(unsafe.Add(a, uint32(al))) = qz
	aj = 0
	goto e
cw:
	aQ = 0
	B6 = int32(*(*uint16)(unsafe.Add(a, uint32(u)+60)))
	if B6 != aQ {
		ap = 14
		aR = aQ
		goto g
	}
	B7 = int32(*(*uint16)(unsafe.Add(a, uint32(u)+58)))
	if B7 != 0 {
		ap = 13
		aR = aQ
		goto g
	}
	B8 = int32(*(*uint16)(unsafe.Add(a, uint32(u)+56)))
	if B8 != 0 {
		ap = 12
		aR = aQ
		goto g
	}
	B9 = int32(*(*uint16)(unsafe.Add(a, uint32(u)+54)))
	if B9 != 0 {
		ap = 11
		aR = aQ
		goto g
	}
	Ca = int32(*(*uint16)(unsafe.Add(a, uint32(u)+52)))
	if Ca != 0 {
		ap = 10
		aR = aQ
		goto g
	}
	Cb = int32(*(*uint16)(unsafe.Add(a, uint32(u)+50)))
	if Cb != 0 {
		ap = 9
		aR = aQ
		goto g
	}
	Cc = int32(*(*uint16)(unsafe.Add(a, uint32(u)+48)))
	if Cc != 0 {
		ap = 8
		aR = aQ
		goto g
	}
	Cd = int32(*(*uint16)(unsafe.Add(a, uint32(u)+46)))
	if Cd != 0 {
		ap = 7
		aR = aQ
		goto g
	}
	Ce = int32(*(*uint16)(unsafe.Add(a, uint32(u)+44)))
	if Ce != 0 {
		ap = 6
		aR = aQ
		goto g
	}
	Cf = int32(*(*uint16)(unsafe.Add(a, uint32(u)+42)))
	if Cf != 0 {
		ap = 5
		aR = aQ
		goto g
	}
	Cg = int32(*(*uint16)(unsafe.Add(a, uint32(u)+40)))
	if Cg != 0 {
		ap = 4
		aR = aQ
		goto g
	}
	Ch = int32(*(*uint16)(unsafe.Add(a, uint32(u)+38)))
	if Ch != 0 {
		ap = 3
		aR = aQ
		goto g
	}
	Ci = int32(*(*uint16)(unsafe.Add(a, uint32(u)+36)))
	if Ci != 0 {
		ap = 2
		aR = aQ
		goto g
	}
	Cj = int32(*(*uint16)(unsafe.Add(a, uint32(u)+34)))
	if Cj != 0 {
		pf = 0
		ii = 1
		pl = ii
		d0 = ii
		io = pf
		bT = ii
		pm = pf
		goto cD
	}
	ij = *(*int32)(unsafe.Add(a, uint32(z)))
	pg = 4
	*(*int32)(unsafe.Add(a, uint32(z))) = ij + pg
	ph = 320
	*(*uint16)(unsafe.Add(a, uint32(ij))) = uint16(ph)
	pi = 0
	*(*uint16)(unsafe.Add(a, uint32(ij)+2)) = uint16(pi)
	ik = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ik + pg
	*(*uint16)(unsafe.Add(a, uint32(ik)+2)) = uint16(pi)
	*(*uint16)(unsafe.Add(a, uint32(ik))) = uint16(ph)
	qz = 1
	goto aS
cx:
	il = pd
	goto cy
cB:
	pk = il
	goto cC
cJ:
	if 9 < uint32(bT) {
		aj = 1
		goto e
	}
	d1 = 257
	ir = 19563808
	is = 19563872
	it = 1
	iu = 0
	goto aB
cR:
	if cm == 0 {
		goto dS
	}
	iL = fp + cm<<2
	Cz = 0
	*(*uint16)(unsafe.Add(a, uint32(iL)+2)) = uint16(Cz)
	*(*uint8)(unsafe.Add(a, uint32(iL)+1)) = uint8(iB)
	CA = 64
	*(*uint8)(unsafe.Add(a, uint32(iL))) = uint8(CA)
dS:
	CB = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = CB + iw<<2
	qz = bT
	goto aS
cL:
	if !(uint32(d1) <= uint32(fr)) {
		iy = 0
		iz = 96
		goto aD
	}
	qi = (fr - d1) << 1
	Cs = int32(*(*uint16)(unsafe.Add(a, uint32(ir+qi))))
	Ct = int32(*(*uint8)(unsafe.Add(a, uint32(is+qi))))
	iy = Cs
	iz = Ct
	goto aD
cO:
	cm = (c4+qm)&d3 + c4
	goto cP
cS:
	d5 = d2
	goto cT
cW:
	iG = iE - d5
	goto cX
ck:
	if c6 == 0 {
		zt = d7
		goto aq
	}
	fu = d6
	qF = d7
	fv = ft
	iT = 1 - c6
dT:
	qG = fu + 8
	CF = int32(*(*uint8)(unsafe.Add(a, uint32(fv))))
	fw = int32(int64(CF<<(uint(fu)%32)) + int64(qF))
	qH = fw & qC
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(iS+qH<<2)+1)))
	if uint32(qI) <= uint32(qG) {
		goto dU
	}
	iU = 1
	qJ = iT + iU
	if qJ == iU {
		zt = fw
		goto aq
	}
	fu = fu + 8
	qF = fw
	fv = fv + iU
	iT = qJ
	goto dT
dU:
	bU = fv + 1
	bV = fw
	bW = 0 - iT
	ba = qG
	qK = qH
	a6 = qI
	goto cl
cm:
	switch iV + -16 {
	case 0:
		goto dV
	case 1:
		goto dW
	default:
	}
	q5 = a6 + 7
	if uint32(q5) <= uint32(ba) {
		q9 = bU
		ra = bV
		rb = bW
		rc = ba
		goto dX
	}
	fB = bU
	i5 = bV
	i6 = bW
	fC = ba
dY:
	if i6 == 0 {
		mz = fB
		mA = i5
		mB = fC
		goto x
	}
	q6 = i6 + -1
	CK = int32(*(*uint8)(unsafe.Add(a, uint32(fB))))
	q7 = int32(int64(CK<<(uint(fC)%32)) + int64(i5))
	q8 = fB + 1
	i7 = fC + 8
	if uint32(i7) < uint32(q5) {
		fB = q8
		i5 = q7
		i6 = q6
		fC = i7
		goto dY
	}
	q9 = q8
	ra = q7
	rb = q6
	rc = i7
dX:
	rd = int32(uint32(ra) >> (uint(a6) % 32))
	re = q9
	rf = rc - a6 + -7
	rg = int32(uint32(rd) >> 7)
	rh = rb
	ri = rd&127 + 11
dZ:
	i8 = re
	i9 = rf
	ja = rg
	jb = rh
	c7 = 0
	c8 = ri
d0:
	if uint32(iR) < uint32(c8+bC) {
		goto b2
	}
	jc = c8 & 3
	if jc != 0 {
		goto d1
	}
	fD = bC
	rl = c8
d2:
	if uint32(c8) < 4 {
		je = fD
		goto d3
	}
	c9 = b + fD<<1
	rm = fD
	rn = rl
d4:
	*(*uint16)(unsafe.Add(a, uint32(c9+122))) = uint16(c7)
	*(*uint16)(unsafe.Add(a, uint32(c9+120))) = uint16(c7)
	*(*uint16)(unsafe.Add(a, uint32(c9+118))) = uint16(c7)
	*(*uint16)(unsafe.Add(a, uint32(c9+116))) = uint16(c7)
	ro = rm + 4
	rp = rn + -4
	if rp != 0 {
		c9 = c9 + 8
		rm = ro
		rn = rp
		goto d4
	}
	je = ro
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = je
	jf = i8
	jg = i9
	jh = ja
	ji = jb
	jj = je
	goto cn
dW:
	qV = a6 + 3
	if uint32(qV) <= uint32(ba) {
		qZ = bU
		q0 = bV
		q1 = bW
		q2 = ba
		goto d5
	}
	fz = bU
	i2 = bV
	i3 = bW
	fA = ba
d6:
	if i3 == 0 {
		mz = fz
		mA = i2
		mB = fA
		goto x
	}
	qW = i3 + -1
	CJ = int32(*(*uint8)(unsafe.Add(a, uint32(fz))))
	qX = int32(int64(CJ<<(uint(fA)%32)) + int64(i2))
	qY = fz + 1
	i4 = fA + 8
	if uint32(i4) < uint32(qV) {
		fz = qY
		i2 = qX
		i3 = qW
		fA = i4
		goto d6
	}
	qZ = qY
	q0 = qX
	q1 = qW
	q2 = i4
d5:
	q3 = int32(uint32(q0) >> (uint(a6) % 32))
	q4 = 3
	re = qZ
	rf = q2 - a6 + -3
	rg = int32(uint32(q3) >> (uint(q4) % 32))
	rh = q1
	ri = q3&7 + q4
	goto dZ
dV:
	qN = a6 + 2
	if uint32(qN) <= uint32(ba) {
		iZ = bU
		qR = bV
		i0 = bW
		qS = ba
		goto d7
	}
	fx = bU
	iW = bV
	iX = bW
	fy = ba
d8:
	if iX == 0 {
		mz = fx
		mA = iW
		mB = fy
		goto x
	}
	qO = iX + -1
	CG = int32(*(*uint8)(unsafe.Add(a, uint32(fx))))
	qP = int32(int64(CG<<(uint(fy)%32)) + int64(iW))
	qQ = fx + 1
	iY = fy + 8
	if uint32(iY) < uint32(qN) {
		fx = qQ
		iW = qP
		iX = qO
		fy = iY
		goto d8
	}
	iZ = qQ
	qR = qP
	i0 = qO
	qS = iY
d7:
	qT = qS - a6
	i1 = int32(uint32(qR) >> (uint(a6) % 32))
	if bC == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16209
		*(*int32)(unsafe.Add(a, uint32(e)+24)) = 16803122
		CH = *(*int32)(unsafe.Add(a, uint32(b)+4))
		o = CH
		q = iZ
		r = qT
		s = i1
		P = c5
		t = i0
		G = o
		c = q
		d = r
		h = s
		l = P
		f = t
		goto a
	}
	qU = 3
	CI = int32(*(*uint16)(unsafe.Add(a, uint32(aI+bC<<1))))
	i8 = iZ
	i9 = qT + -2
	ja = int32(uint32(i1) >> 2)
	jb = i0
	c7 = CI
	c8 = i1&qU + qU
	goto d0
d1:
	jd = F + bC<<1
	rj = jc
d9:
	*(*uint16)(unsafe.Add(a, uint32(jd))) = uint16(c7)
	rk = rj + -1
	if rk != 0 {
		jd = jd + 2
		rj = rk
		goto d9
	}
	fD = bC + jc
	rl = c8 & 252
	goto d2
co:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 9
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = am
	CN = m.G0
	v = CN - 64
	gY = 0
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = gY
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = gY
	*(*int64)(unsafe.Add(a, uint32(v)+48)) = gY
	*(*int64)(unsafe.Add(a, uint32(v)+56)) = gY
	if bB == 0 {
		goto ea
	}
	rq = bB & 3
	if uint32(bB) < 4 {
		rx = 0
		goto eb
	}
	rr = 0
	de = F
ec:
	fE = v + 32
	CO = int32(*(*uint16)(unsafe.Add(a, uint32(de))))
	bX = 1
	rs = fE + CO<<(uint(bX)%32)
	CP = int32(*(*uint16)(unsafe.Add(a, uint32(rs))))
	CQ = CP + bX
	*(*uint16)(unsafe.Add(a, uint32(rs))) = uint16(CQ)
	CR = int32(*(*uint16)(unsafe.Add(a, uint32(de+2))))
	rt = fE + CR<<(uint(bX)%32)
	CS = int32(*(*uint16)(unsafe.Add(a, uint32(rt))))
	CT = CS + bX
	*(*uint16)(unsafe.Add(a, uint32(rt))) = uint16(CT)
	ru = 4
	CU = int32(*(*uint16)(unsafe.Add(a, uint32(de+ru))))
	rv = fE + CU<<(uint(bX)%32)
	CV = int32(*(*uint16)(unsafe.Add(a, uint32(rv))))
	CW = CV + bX
	*(*uint16)(unsafe.Add(a, uint32(rv))) = uint16(CW)
	CX = int32(*(*uint16)(unsafe.Add(a, uint32(de+6))))
	rw = fE + CX<<(uint(bX)%32)
	CY = int32(*(*uint16)(unsafe.Add(a, uint32(rw))))
	CZ = CY + bX
	*(*uint16)(unsafe.Add(a, uint32(rw))) = uint16(CZ)
	jk = rr + ru
	if bB&-4 != jk {
		rr = jk
		de = de + 8
		goto ec
	}
	if rq == 0 {
		goto ed
	}
	rx = jk
eb:
	ry = rq
	jl = F + rx<<1
ee:
	C0 = int32(*(*uint16)(unsafe.Add(a, uint32(jl))))
	rz = 1
	rA = v + 32 + C0<<(uint(rz)%32)
	C1 = int32(*(*uint16)(unsafe.Add(a, uint32(rA))))
	C2 = C1 + rz
	*(*uint16)(unsafe.Add(a, uint32(rA))) = uint16(C2)
	rB = ry + -1
	if rB != 0 {
		ry = rB
		jl = jl + 2
		goto ee
	}
ed:
	rC = *(*int32)(unsafe.Add(a, uint32(al)))
	rD = int32(*(*uint16)(unsafe.Add(a, uint32(v)+62)))
	if rD == 0 {
		aS = rC
		goto aT
	}
	aq = 15
	aU = rD
	aM = rC
h:
	if uint32(aM) < uint32(aq) {
		goto ef
	}
	jp = aq
eg:
	jq = 1
	jr = v + 32 | 2
eh:
	Di = int32(*(*uint16)(unsafe.Add(a, uint32(jr))))
	if Di != 0 {
		fF = jq
		goto ei
	}
	rI = jq + 1
	if aq != rI {
		jq = rI
		jr = jr + 2
		goto eh
	}
	fF = aq
ei:
	if uint32(fF) < uint32(jp) {
		goto ej
	}
	rJ = fF
ek:
	rK = fF
	d8 = aq
	js = aU
	bY = rJ
	rL = 1
el:
	aK = -1
	fG = int32(*(*uint16)(unsafe.Add(a, uint32(v)+34)))
	if 2 < uint32(fG) {
		ak = aK
		goto f
	}
	rM = int32(*(*uint16)(unsafe.Add(a, uint32(v)+36)))
	rN = (4-fG<<1)&65534 - rM
	if rN < 0 {
		ak = aK
		goto f
	}
	rO = int32(*(*uint16)(unsafe.Add(a, uint32(v)+38)))
	rP = rN<<1 - rO
	if rP < 0 {
		ak = aK
		goto f
	}
	rQ = int32(*(*uint16)(unsafe.Add(a, uint32(v)+40)))
	rR = rP<<1 - rQ
	if rR < 0 {
		ak = aK
		goto f
	}
	rS = int32(*(*uint16)(unsafe.Add(a, uint32(v)+42)))
	rT = rR<<1 - rS
	if rT < 0 {
		ak = aK
		goto f
	}
	rU = int32(*(*uint16)(unsafe.Add(a, uint32(v)+44)))
	rV = rT<<1 - rU
	if rV < 0 {
		ak = aK
		goto f
	}
	rW = int32(*(*uint16)(unsafe.Add(a, uint32(v)+46)))
	rX = rV<<1 - rW
	if rX < 0 {
		ak = aK
		goto f
	}
	rY = int32(*(*uint16)(unsafe.Add(a, uint32(v)+48)))
	rZ = rX<<1 - rY
	if rZ < 0 {
		ak = aK
		goto f
	}
	r0 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+50)))
	r1 = rZ<<1 - r0
	if r1 < 0 {
		ak = aK
		goto f
	}
	r2 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+52)))
	r3 = r1<<1 - r2
	if r3 < 0 {
		ak = aK
		goto f
	}
	r4 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+54)))
	r5 = r3<<1 - r4
	if r5 < 0 {
		ak = aK
		goto f
	}
	r6 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+56)))
	r7 = r5<<1 - r6
	if r7 < 0 {
		ak = aK
		goto f
	}
	r8 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+58)))
	r9 = r7<<1 - r8
	if r9 < 0 {
		ak = aK
		goto f
	}
	sa = int32(*(*uint16)(unsafe.Add(a, uint32(v)+60)))
	sb = r9<<1 - sa
	if sb < 0 {
		ak = aK
		goto f
	}
	sc = sb << 1
	if uint32(sc) < uint32(js) {
		ak = aK
		goto f
	}
	if sc == js {
		goto em
	}
	if 0|rL != 0 {
		ak = aK
		goto f
	}
em:
	jt = 0
	*(*uint16)(unsafe.Add(a, uint32(v)+2)) = uint16(jt)
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(fG)
	sd = rM + fG
	*(*uint16)(unsafe.Add(a, uint32(v)+6)) = uint16(sd)
	se = rO + sd
	*(*uint16)(unsafe.Add(a, uint32(v)+8)) = uint16(se)
	sf = rQ + se
	*(*uint16)(unsafe.Add(a, uint32(v)+10)) = uint16(sf)
	sg = rS + sf
	*(*uint16)(unsafe.Add(a, uint32(v)+12)) = uint16(sg)
	sh = rU + sg
	*(*uint16)(unsafe.Add(a, uint32(v)+14)) = uint16(sh)
	si = rW + sh
	*(*uint16)(unsafe.Add(a, uint32(v)+16)) = uint16(si)
	sj = rY + si
	*(*uint16)(unsafe.Add(a, uint32(v)+18)) = uint16(sj)
	sk = r0 + sj
	*(*uint16)(unsafe.Add(a, uint32(v)+20)) = uint16(sk)
	sl = r2 + sk
	*(*uint16)(unsafe.Add(a, uint32(v)+22)) = uint16(sl)
	sm = r4 + sl
	*(*uint16)(unsafe.Add(a, uint32(v)+24)) = uint16(sm)
	sn = r6 + sm
	*(*uint16)(unsafe.Add(a, uint32(v)+26)) = uint16(sn)
	so = r8 + sn
	*(*uint16)(unsafe.Add(a, uint32(v)+28)) = uint16(so)
	Dj = sa + so
	*(*uint16)(unsafe.Add(a, uint32(v)+30)) = uint16(Dj)
	if bB == jt {
		goto D
	}
	if bB == 1 {
		jw = jt
		goto en
	}
	fH = 0
	fI = F
eo:
	sp = int32(*(*uint16)(unsafe.Add(a, uint32(fI))))
	if sp == 0 {
		goto ep
	}
	ju = 1
	sq = v + sp<<(uint(ju)%32)
	sr = int32(*(*uint16)(unsafe.Add(a, uint32(sq))))
	Dk = sr + ju
	*(*uint16)(unsafe.Add(a, uint32(sq))) = uint16(Dk)
	*(*uint16)(unsafe.Add(a, uint32(B+sr<<(uint(ju)%32)))) = uint16(fH)
ep:
	ss = int32(*(*uint16)(unsafe.Add(a, uint32(fI+2))))
	if ss == 0 {
		goto eq
	}
	fJ = 1
	st = v + ss<<(uint(fJ)%32)
	su = int32(*(*uint16)(unsafe.Add(a, uint32(st))))
	Dl = su + fJ
	*(*uint16)(unsafe.Add(a, uint32(st))) = uint16(Dl)
	Dm = fH + fJ
	*(*uint16)(unsafe.Add(a, uint32(B+su<<(uint(fJ)%32)))) = uint16(Dm)
eq:
	jv = fH + 2
	if bB&-2 != jv {
		fH = jv
		fI = fI + 4
		goto eo
	}
	if bB&1 == 0 {
		goto D
	}
	jw = jv
en:
	sv = int32(*(*uint16)(unsafe.Add(a, uint32(F+jw<<1))))
	if sv == 0 {
		goto D
	}
	jx = 1
	sw = v + sv<<(uint(jx)%32)
	sx = int32(*(*uint16)(unsafe.Add(a, uint32(sw))))
	Dn = sx + jx
	*(*uint16)(unsafe.Add(a, uint32(sw))) = uint16(Dn)
	*(*uint16)(unsafe.Add(a, uint32(B+sx<<(uint(jx)%32)))) = uint16(jw)
D:
	sy = 0
	switch int32(1) {
	case 0:
		d9 = 20
		jy = B
		jz = B
		jA = sy
		jB = sy
		goto aU
	case 1:
		goto er
	default:
	}
	d9 = 0
	jy = 19563936
	jz = 19564000
	jA = 0
	jB = 0
aU:
	sz = int32(1) << (uint(bY) % 32)
	sA = -1
	Do = *(*int32)(unsafe.Add(a, uint32(z)))
	jC = 0
	sB = rK
	sC = jC
	sD = bY
	sE = jC
	ea = jC
	fK = Do
	sF = sA
	jD = sz
es:
	jE = int32(1) << (uint(sD) % 32)
	cn = sB
	eb = sC
	fL = sE
aV:
	sG = 1
	fM = int32(*(*uint16)(unsafe.Add(a, uint32(B+fL<<(uint(sG)%32)))))
	if uint32(d9) <= uint32(fM+sG) {
		goto et
	}
	jF = fM
	jG = 0
aW:
	jH = 2
	jI = cn - ea
	jJ = int32(-1) << (uint(jI) % 32)
	ec = fK + (int32(uint32(eb)>>(uint(ea)%32))<<(uint(jH)%32) + int32(int64(jE)+int64(jJ))<<(uint(jH)%32))
	sI = jE
eu:
	*(*uint8)(unsafe.Add(a, uint32(ec))) = uint8(jG)
	*(*uint16)(unsafe.Add(a, uint32(ec+2))) = uint16(jF)
	*(*uint8)(unsafe.Add(a, uint32(ec+1))) = uint8(jI)
	sJ = int32(int64(sI) + int64(jJ))
	if sJ != 0 {
		ec = ec + jJ<<(uint(jH)%32)
		sI = sJ
		goto eu
	}
	df = int32(1) << (uint(cn+-1) % 32)
ev:
	if df&eb != 0 {
		df = int32(uint32(df) >> 1)
		goto ev
	}
	sK = v + 32 + cn<<1
	Dr = int32(*(*uint16)(unsafe.Add(a, uint32(sK))))
	sL = -1
	sM = Dr + sL
	*(*uint16)(unsafe.Add(a, uint32(sK))) = uint16(sM)
	if df != 0 {
		goto ew
	}
	co = 0
ex:
	fN = fL + 1
	if sM&65535 != 0 {
		bD = cn
		goto ey
	}
	if cn == d8 {
		goto ez
	}
	sN = 1
	Ds = int32(*(*uint16)(unsafe.Add(a, uint32(B+fN<<(uint(sN)%32)))))
	Dt = int32(*(*uint16)(unsafe.Add(a, uint32(F+Ds<<(uint(sN)%32)))))
	bD = Dt
ey:
	if uint32(bD) <= uint32(bY) {
		cn = bD
		eb = co
		fL = fN
		goto aV
	}
	jK = co & int32(int64(sz)+int64(sA))
	if jK == sF {
		cn = bD
		eb = co
		fL = fN
		goto aV
	}
	if ea != 0 {
		goto eA
	}
	ed = bY
eB:
	sO = bD - ed
	sP = int32(1) << (uint(sO) % 32)
	if uint32(d8) <= uint32(bD) {
		sU = sP
		jO = sO
		goto eC
	}
	jL = bD
	sQ = sP
	jM = v + 32 + bD<<1
eD:
	Du = int32(*(*uint16)(unsafe.Add(a, uint32(jM))))
	sR = sQ - Du
	if sR < 1 {
		goto eE
	}
	sS = 1
	sT = jL + sS
	if uint32(sT) < uint32(d8) {
		jL = sT
		sQ = sR << (uint(sS) % 32)
		jM = jM + 2
		goto eD
	}
	jN = d8 - ed
eF:
	sU = int32(1) << (uint(jN) % 32)
	jO = jN
eC:
	sV = 1
	jP = sU + jD
	if jA&base.B2i32(852 < uint32(jP)) != 0 {
		ak = sV
		goto f
	}
	if jB&base.B2i32(592 < uint32(jP)) != 0 {
		ak = sV
		goto f
	}
	sW = *(*int32)(unsafe.Add(a, uint32(z)))
	jQ = 2
	jR = sW + jK<<(uint(jQ)%32)
	*(*uint8)(unsafe.Add(a, uint32(jR)+1)) = uint8(bY)
	*(*uint8)(unsafe.Add(a, uint32(jR))) = uint8(jO)
	sX = fK + jE<<(uint(jQ)%32)
	Dv = int32(uint32(sX-sW) >> (uint(jQ) % 32))
	*(*uint16)(unsafe.Add(a, uint32(jR)+2)) = uint16(Dv)
	sB = bD
	sC = co
	sD = jO
	sE = fN
	ea = ed
	fK = sX
	sF = jK
	jD = jP
	goto es
eG:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 6
	DA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = DA
	DB = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ee = F + DB<<1
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	DC = m.G0
	w = DC - 64
	gZ = 0
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = gZ
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = gZ
	*(*int64)(unsafe.Add(a, uint32(w)+48)) = gZ
	*(*int64)(unsafe.Add(a, uint32(w)+56)) = gZ
	if bZ == 0 {
		goto eH
	}
	sZ = bZ & 3
	if uint32(bZ) < 4 {
		s6 = 0
		goto eI
	}
	s0 = 0
	dg = ee
eJ:
	fO = w + 32
	DD = int32(*(*uint16)(unsafe.Add(a, uint32(dg))))
	b0 = 1
	s1 = fO + DD<<(uint(b0)%32)
	DE = int32(*(*uint16)(unsafe.Add(a, uint32(s1))))
	DF = DE + b0
	*(*uint16)(unsafe.Add(a, uint32(s1))) = uint16(DF)
	DG = int32(*(*uint16)(unsafe.Add(a, uint32(dg+2))))
	s2 = fO + DG<<(uint(b0)%32)
	DH = int32(*(*uint16)(unsafe.Add(a, uint32(s2))))
	DI = DH + b0
	*(*uint16)(unsafe.Add(a, uint32(s2))) = uint16(DI)
	s3 = 4
	DJ = int32(*(*uint16)(unsafe.Add(a, uint32(dg+s3))))
	s4 = fO + DJ<<(uint(b0)%32)
	DK = int32(*(*uint16)(unsafe.Add(a, uint32(s4))))
	DL = DK + b0
	*(*uint16)(unsafe.Add(a, uint32(s4))) = uint16(DL)
	DM = int32(*(*uint16)(unsafe.Add(a, uint32(dg+6))))
	s5 = fO + DM<<(uint(b0)%32)
	DN = int32(*(*uint16)(unsafe.Add(a, uint32(s5))))
	DO = DN + b0
	*(*uint16)(unsafe.Add(a, uint32(s5))) = uint16(DO)
	jT = s0 + s3
	if bZ&-4 != jT {
		s0 = jT
		dg = dg + 8
		goto eJ
	}
	if sZ == 0 {
		goto eK
	}
	s6 = jT
eI:
	s7 = sZ
	jU = ee + s6<<1
eL:
	DP = int32(*(*uint16)(unsafe.Add(a, uint32(jU))))
	s8 = 1
	s9 = w + 32 + DP<<(uint(s8)%32)
	DQ = int32(*(*uint16)(unsafe.Add(a, uint32(s9))))
	DR = DQ + s8
	*(*uint16)(unsafe.Add(a, uint32(s9))) = uint16(DR)
	ta = s7 + -1
	if ta != 0 {
		s7 = ta
		jU = jU + 2
		goto eL
	}
eK:
	tb = *(*int32)(unsafe.Add(a, uint32(ao)))
	tc = int32(*(*uint16)(unsafe.Add(a, uint32(w)+62)))
	if tc == 0 {
		aV = tb
		goto aX
	}
	ar = 15
	aX = tc
	aN = tb
i:
	if uint32(aN) < uint32(ar) {
		goto eM
	}
	jY = ar
eN:
	jZ = 1
	j0 = w + 32 | 2
eO:
	D7 = int32(*(*uint16)(unsafe.Add(a, uint32(j0))))
	if D7 != 0 {
		fP = jZ
		goto eP
	}
	th = jZ + 1
	if ar != th {
		jZ = th
		j0 = j0 + 2
		goto eO
	}
	fP = ar
eP:
	if uint32(fP) < uint32(jY) {
		goto eQ
	}
	ti = fP
eR:
	tj = fP
	ef = ar
	j1 = aX
	bE = ti
	tk = 1
eS:
	aL = -1
	fQ = int32(*(*uint16)(unsafe.Add(a, uint32(w)+34)))
	if 2 < uint32(fQ) {
		af = aL
		goto d
	}
	tl = int32(*(*uint16)(unsafe.Add(a, uint32(w)+36)))
	tm = (4-fQ<<1)&65534 - tl
	if tm < 0 {
		af = aL
		goto d
	}
	tn = int32(*(*uint16)(unsafe.Add(a, uint32(w)+38)))
	to = tm<<1 - tn
	if to < 0 {
		af = aL
		goto d
	}
	tp = int32(*(*uint16)(unsafe.Add(a, uint32(w)+40)))
	tq = to<<1 - tp
	if tq < 0 {
		af = aL
		goto d
	}
	tr = int32(*(*uint16)(unsafe.Add(a, uint32(w)+42)))
	ts = tq<<1 - tr
	if ts < 0 {
		af = aL
		goto d
	}
	tt = int32(*(*uint16)(unsafe.Add(a, uint32(w)+44)))
	tu = ts<<1 - tt
	if tu < 0 {
		af = aL
		goto d
	}
	tv = int32(*(*uint16)(unsafe.Add(a, uint32(w)+46)))
	tw = tu<<1 - tv
	if tw < 0 {
		af = aL
		goto d
	}
	tx = int32(*(*uint16)(unsafe.Add(a, uint32(w)+48)))
	ty = tw<<1 - tx
	if ty < 0 {
		af = aL
		goto d
	}
	tz = int32(*(*uint16)(unsafe.Add(a, uint32(w)+50)))
	tA = ty<<1 - tz
	if tA < 0 {
		af = aL
		goto d
	}
	tB = int32(*(*uint16)(unsafe.Add(a, uint32(w)+52)))
	tC = tA<<1 - tB
	if tC < 0 {
		af = aL
		goto d
	}
	tD = int32(*(*uint16)(unsafe.Add(a, uint32(w)+54)))
	tE = tC<<1 - tD
	if tE < 0 {
		af = aL
		goto d
	}
	tF = int32(*(*uint16)(unsafe.Add(a, uint32(w)+56)))
	tG = tE<<1 - tF
	if tG < 0 {
		af = aL
		goto d
	}
	tH = int32(*(*uint16)(unsafe.Add(a, uint32(w)+58)))
	tI = tG<<1 - tH
	if tI < 0 {
		af = aL
		goto d
	}
	tJ = int32(*(*uint16)(unsafe.Add(a, uint32(w)+60)))
	tK = tI<<1 - tJ
	if tK < 0 {
		af = aL
		goto d
	}
	tL = tK << 1
	if uint32(tL) < uint32(j1) {
		af = aL
		goto d
	}
	if tL == j1 {
		goto eT
	}
	if 0|tk != 0 {
		af = aL
		goto d
	}
eT:
	j2 = 0
	*(*uint16)(unsafe.Add(a, uint32(w)+2)) = uint16(j2)
	*(*uint16)(unsafe.Add(a, uint32(w)+4)) = uint16(fQ)
	tM = tl + fQ
	*(*uint16)(unsafe.Add(a, uint32(w)+6)) = uint16(tM)
	tN = tn + tM
	*(*uint16)(unsafe.Add(a, uint32(w)+8)) = uint16(tN)
	tO = tp + tN
	*(*uint16)(unsafe.Add(a, uint32(w)+10)) = uint16(tO)
	tP = tr + tO
	*(*uint16)(unsafe.Add(a, uint32(w)+12)) = uint16(tP)
	tQ = tt + tP
	*(*uint16)(unsafe.Add(a, uint32(w)+14)) = uint16(tQ)
	tR = tv + tQ
	*(*uint16)(unsafe.Add(a, uint32(w)+16)) = uint16(tR)
	tS = tx + tR
	*(*uint16)(unsafe.Add(a, uint32(w)+18)) = uint16(tS)
	tT = tz + tS
	*(*uint16)(unsafe.Add(a, uint32(w)+20)) = uint16(tT)
	tU = tB + tT
	*(*uint16)(unsafe.Add(a, uint32(w)+22)) = uint16(tU)
	tV = tD + tU
	*(*uint16)(unsafe.Add(a, uint32(w)+24)) = uint16(tV)
	tW = tF + tV
	*(*uint16)(unsafe.Add(a, uint32(w)+26)) = uint16(tW)
	tX = tH + tW
	*(*uint16)(unsafe.Add(a, uint32(w)+28)) = uint16(tX)
	D8 = tJ + tX
	*(*uint16)(unsafe.Add(a, uint32(w)+30)) = uint16(D8)
	if bZ == j2 {
		goto E
	}
	if bZ == 1 {
		j5 = j2
		goto eU
	}
	fR = 0
	fS = ee
eV:
	tY = int32(*(*uint16)(unsafe.Add(a, uint32(fS))))
	if tY == 0 {
		goto eW
	}
	j3 = 1
	tZ = w + tY<<(uint(j3)%32)
	t0 = int32(*(*uint16)(unsafe.Add(a, uint32(tZ))))
	D9 = t0 + j3
	*(*uint16)(unsafe.Add(a, uint32(tZ))) = uint16(D9)
	*(*uint16)(unsafe.Add(a, uint32(B+t0<<(uint(j3)%32)))) = uint16(fR)
eW:
	t1 = int32(*(*uint16)(unsafe.Add(a, uint32(fS+2))))
	if t1 == 0 {
		goto eX
	}
	fT = 1
	t2 = w + t1<<(uint(fT)%32)
	t3 = int32(*(*uint16)(unsafe.Add(a, uint32(t2))))
	Ea = t3 + fT
	*(*uint16)(unsafe.Add(a, uint32(t2))) = uint16(Ea)
	Eb = fR + fT
	*(*uint16)(unsafe.Add(a, uint32(B+t3<<(uint(fT)%32)))) = uint16(Eb)
eX:
	j4 = fR + 2
	if bZ&-2 != j4 {
		fR = j4
		fS = fS + 4
		goto eV
	}
	if bZ&1 == 0 {
		goto E
	}
	j5 = j4
eU:
	t4 = int32(*(*uint16)(unsafe.Add(a, uint32(ee+j5<<1))))
	if t4 == 0 {
		goto E
	}
	j6 = 1
	t5 = w + t4<<(uint(j6)%32)
	t6 = int32(*(*uint16)(unsafe.Add(a, uint32(t5))))
	Ec = t6 + j6
	*(*uint16)(unsafe.Add(a, uint32(t5))) = uint16(Ec)
	*(*uint16)(unsafe.Add(a, uint32(B+t6<<(uint(j6)%32)))) = uint16(j5)
E:
	t7 = 0
	switch int32(2) {
	case 0:
		eg = 20
		j7 = B
		j8 = B
		j9 = t7
		ka = t7
		goto aY
	case 1:
		goto eY
	default:
	}
	if 9 < uint32(bE) {
		af = 1
		goto d
	}
	eg = 0
	j7 = 19563936
	j8 = 19564000
	j9 = 0
	ka = 1
aY:
	t8 = int32(1) << (uint(bE) % 32)
	t9 = -1
	Ed = *(*int32)(unsafe.Add(a, uint32(z)))
	kb = 0
	ua = tj
	ub = kb
	uc = bE
	ud = kb
	eh = kb
	fU = Ed
	ue = t9
	kc = t8
eZ:
	kd = int32(1) << (uint(uc) % 32)
	cp = ua
	ei = ub
	fV = ud
aZ:
	uf = 1
	fW = int32(*(*uint16)(unsafe.Add(a, uint32(B+fV<<(uint(uf)%32)))))
	if uint32(eg) <= uint32(fW+uf) {
		goto e0
	}
	ke = fW
	kf = 0
a0:
	kg = 2
	kh = cp - eh
	ki = int32(-1) << (uint(kh) % 32)
	ej = fU + (int32(uint32(ei)>>(uint(eh)%32))<<(uint(kg)%32) + int32(int64(kd)+int64(ki))<<(uint(kg)%32))
	uh = kd
e1:
	*(*uint8)(unsafe.Add(a, uint32(ej))) = uint8(kf)
	*(*uint16)(unsafe.Add(a, uint32(ej+2))) = uint16(ke)
	*(*uint8)(unsafe.Add(a, uint32(ej+1))) = uint8(kh)
	ui = int32(int64(uh) + int64(ki))
	if ui != 0 {
		ej = ej + ki<<(uint(kg)%32)
		uh = ui
		goto e1
	}
	dh = int32(1) << (uint(cp+-1) % 32)
e2:
	if dh&ei != 0 {
		dh = int32(uint32(dh) >> 1)
		goto e2
	}
	uj = w + 32 + cp<<1
	Eg = int32(*(*uint16)(unsafe.Add(a, uint32(uj))))
	uk = -1
	ul = Eg + uk
	*(*uint16)(unsafe.Add(a, uint32(uj))) = uint16(ul)
	if dh != 0 {
		goto e3
	}
	cq = 0
e4:
	fX = fV + 1
	if ul&65535 != 0 {
		bF = cp
		goto e5
	}
	if cp == ef {
		goto e6
	}
	um = 1
	Eh = int32(*(*uint16)(unsafe.Add(a, uint32(B+fX<<(uint(um)%32)))))
	Ei = int32(*(*uint16)(unsafe.Add(a, uint32(ee+Eh<<(uint(um)%32)))))
	bF = Ei
e5:
	if uint32(bF) <= uint32(bE) {
		cp = bF
		ei = cq
		fV = fX
		goto aZ
	}
	kj = cq & int32(int64(t8)+int64(t9))
	if kj == ue {
		cp = bF
		ei = cq
		fV = fX
		goto aZ
	}
	if eh != 0 {
		goto e7
	}
	ek = bE
e8:
	un = bF - ek
	uo = int32(1) << (uint(un) % 32)
	if uint32(ef) <= uint32(bF) {
		ut = uo
		kn = un
		goto e9
	}
	kk = bF
	up = uo
	kl = w + 32 + bF<<1
fa:
	Ej = int32(*(*uint16)(unsafe.Add(a, uint32(kl))))
	uq = up - Ej
	if uq < 1 {
		goto fb
	}
	ur = 1
	us = kk + ur
	if uint32(us) < uint32(ef) {
		kk = us
		up = uq << (uint(ur) % 32)
		kl = kl + 2
		goto fa
	}
	km = ef - ek
fc:
	ut = int32(1) << (uint(km) % 32)
	kn = km
e9:
	uu = 1
	ko = ut + kc
	if j9&base.B2i32(852 < uint32(ko)) != 0 {
		af = uu
		goto d
	}
	if ka&base.B2i32(592 < uint32(ko)) != 0 {
		af = uu
		goto d
	}
	uv = *(*int32)(unsafe.Add(a, uint32(z)))
	kp = 2
	kq = uv + kj<<(uint(kp)%32)
	*(*uint8)(unsafe.Add(a, uint32(kq)+1)) = uint8(bE)
	*(*uint8)(unsafe.Add(a, uint32(kq))) = uint8(kn)
	uw = fU + kd<<(uint(kp)%32)
	Ek = int32(uint32(uw-uv) >> (uint(kp) % 32))
	*(*uint16)(unsafe.Add(a, uint32(kq)+2)) = uint16(Ek)
	ua = bF
	ub = cq
	uc = kn
	ud = fX
	eh = ek
	fU = uw
	ue = kj
	kc = ko
	goto eZ
fd:
	if ak == 0 {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 16797217
	Dz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = Dz
	q = da
	r = db
	s = dc
	P = ak
	t = dd
	G = o
	c = q
	d = r
	h = s
	l = P
	f = t
	goto a
f:
	goto fd
a1:
	*(*int32)(unsafe.Add(a, uint32(al))) = sY
	ak = 0
	goto f
aT:
	aT = 0
	C4 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+60)))
	if C4 == aT {
		goto fe
	}
	aq = 14
	aU = aT
	aM = aS
	goto h
ea:
	C3 = *(*int32)(unsafe.Add(a, uint32(al)))
	aS = C3
	goto aT
fe:
	C5 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+58)))
	if C5 != 0 {
		aq = 13
		aU = aT
		aM = aS
		goto h
	}
	C6 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+56)))
	if C6 != 0 {
		aq = 12
		aU = aT
		aM = aS
		goto h
	}
	C7 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+54)))
	if C7 != 0 {
		aq = 11
		aU = aT
		aM = aS
		goto h
	}
	C8 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+52)))
	if C8 != 0 {
		aq = 10
		aU = aT
		aM = aS
		goto h
	}
	C9 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+50)))
	if C9 != 0 {
		aq = 9
		aU = aT
		aM = aS
		goto h
	}
	Da = int32(*(*uint16)(unsafe.Add(a, uint32(v)+48)))
	if Da != 0 {
		aq = 8
		aU = aT
		aM = aS
		goto h
	}
	Db = int32(*(*uint16)(unsafe.Add(a, uint32(v)+46)))
	if Db != 0 {
		aq = 7
		aU = aT
		aM = aS
		goto h
	}
	Dc = int32(*(*uint16)(unsafe.Add(a, uint32(v)+44)))
	if Dc != 0 {
		aq = 6
		aU = aT
		aM = aS
		goto h
	}
	Dd = int32(*(*uint16)(unsafe.Add(a, uint32(v)+42)))
	if Dd != 0 {
		aq = 5
		aU = aT
		aM = aS
		goto h
	}
	De = int32(*(*uint16)(unsafe.Add(a, uint32(v)+40)))
	if De != 0 {
		aq = 4
		aU = aT
		aM = aS
		goto h
	}
	Df = int32(*(*uint16)(unsafe.Add(a, uint32(v)+38)))
	if Df != 0 {
		aq = 3
		aU = aT
		aM = aS
		goto h
	}
	Dg = int32(*(*uint16)(unsafe.Add(a, uint32(v)+36)))
	if Dg != 0 {
		aq = 2
		aU = aT
		aM = aS
		goto h
	}
	Dh = int32(*(*uint16)(unsafe.Add(a, uint32(v)+34)))
	if Dh != 0 {
		rE = 0
		jm = 1
		rK = jm
		d8 = jm
		js = rE
		bY = jm
		rL = rE
		goto el
	}
	jn = *(*int32)(unsafe.Add(a, uint32(z)))
	rF = 4
	*(*int32)(unsafe.Add(a, uint32(z))) = jn + rF
	rG = 320
	*(*uint16)(unsafe.Add(a, uint32(jn))) = uint16(rG)
	rH = 0
	*(*uint16)(unsafe.Add(a, uint32(jn)+2)) = uint16(rH)
	jo = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = jo + rF
	*(*uint16)(unsafe.Add(a, uint32(jo)+2)) = uint16(rH)
	*(*uint16)(unsafe.Add(a, uint32(jo))) = uint16(rG)
	sY = 1
	goto a1
ef:
	jp = aM
	goto eg
ej:
	rJ = jp
	goto ek
er:
	if 9 < uint32(bY) {
		ak = 1
		goto f
	}
	d9 = 257
	jy = 19563808
	jz = 19563872
	jA = 1
	jB = 0
	goto aU
ez:
	if co == 0 {
		goto ff
	}
	jS = fK + co<<2
	Dw = 0
	*(*uint16)(unsafe.Add(a, uint32(jS)+2)) = uint16(Dw)
	*(*uint8)(unsafe.Add(a, uint32(jS)+1)) = uint8(jI)
	Dx = 64
	*(*uint8)(unsafe.Add(a, uint32(jS))) = uint8(Dx)
ff:
	Dy = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = Dy + jD<<2
	sY = bY
	goto a1
et:
	if !(uint32(d9) <= uint32(fM)) {
		jF = 0
		jG = 96
		goto aW
	}
	sH = (fM - d9) << 1
	Dp = int32(*(*uint16)(unsafe.Add(a, uint32(jy+sH))))
	Dq = int32(*(*uint8)(unsafe.Add(a, uint32(jz+sH))))
	jF = Dp
	jG = Dq
	goto aW
ew:
	co = (df+sL)&eb + df
	goto ex
eA:
	ed = ea
	goto eB
eE:
	jN = jL - ed
	goto eF
fg:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16199
	if k != 6 {
		uy = da
		uz = db
		uA = dc
		uB = 0
		uC = dd
		goto P
	}
	x = e
	H = k
	I = g
	y = b
	J = j
	L = da
	N = db
	O = dc
	K = p
	D = dd
	A = i
	C = n
	E = 0
	goto b
fh:
	if af == 0 {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 16797295
	Eo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = Eo
	q = da
	r = db
	s = dc
	P = af
	t = dd
	G = o
	c = q
	d = r
	h = s
	l = P
	f = t
	goto a
d:
	goto fh
a2:
	*(*int32)(unsafe.Add(a, uint32(ao))) = ux
	af = 0
	goto d
aX:
	aW = 0
	DT = int32(*(*uint16)(unsafe.Add(a, uint32(w)+60)))
	if DT == aW {
		goto fi
	}
	ar = 14
	aX = aW
	aN = aV
	goto i
eH:
	DS = *(*int32)(unsafe.Add(a, uint32(ao)))
	aV = DS
	goto aX
fi:
	DU = int32(*(*uint16)(unsafe.Add(a, uint32(w)+58)))
	if DU != 0 {
		ar = 13
		aX = aW
		aN = aV
		goto i
	}
	DV = int32(*(*uint16)(unsafe.Add(a, uint32(w)+56)))
	if DV != 0 {
		ar = 12
		aX = aW
		aN = aV
		goto i
	}
	DW = int32(*(*uint16)(unsafe.Add(a, uint32(w)+54)))
	if DW != 0 {
		ar = 11
		aX = aW
		aN = aV
		goto i
	}
	DX = int32(*(*uint16)(unsafe.Add(a, uint32(w)+52)))
	if DX != 0 {
		ar = 10
		aX = aW
		aN = aV
		goto i
	}
	DY = int32(*(*uint16)(unsafe.Add(a, uint32(w)+50)))
	if DY != 0 {
		ar = 9
		aX = aW
		aN = aV
		goto i
	}
	DZ = int32(*(*uint16)(unsafe.Add(a, uint32(w)+48)))
	if DZ != 0 {
		ar = 8
		aX = aW
		aN = aV
		goto i
	}
	D0 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+46)))
	if D0 != 0 {
		ar = 7
		aX = aW
		aN = aV
		goto i
	}
	D1 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+44)))
	if D1 != 0 {
		ar = 6
		aX = aW
		aN = aV
		goto i
	}
	D2 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+42)))
	if D2 != 0 {
		ar = 5
		aX = aW
		aN = aV
		goto i
	}
	D3 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+40)))
	if D3 != 0 {
		ar = 4
		aX = aW
		aN = aV
		goto i
	}
	D4 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+38)))
	if D4 != 0 {
		ar = 3
		aX = aW
		aN = aV
		goto i
	}
	D5 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+36)))
	if D5 != 0 {
		ar = 2
		aX = aW
		aN = aV
		goto i
	}
	D6 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+34)))
	if D6 != 0 {
		td = 0
		jV = 1
		tj = jV
		ef = jV
		j1 = td
		bE = jV
		tk = td
		goto eS
	}
	jW = *(*int32)(unsafe.Add(a, uint32(z)))
	te = 4
	*(*int32)(unsafe.Add(a, uint32(z))) = jW + te
	tf = 320
	*(*uint16)(unsafe.Add(a, uint32(jW))) = uint16(tf)
	tg = 0
	*(*uint16)(unsafe.Add(a, uint32(jW)+2)) = uint16(tg)
	jX = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = jX + te
	*(*uint16)(unsafe.Add(a, uint32(jX)+2)) = uint16(tg)
	*(*uint16)(unsafe.Add(a, uint32(jX))) = uint16(tf)
	ux = 1
	goto a2
eM:
	jY = aN
	goto eN
eQ:
	ti = jY
	goto eR
eY:
	if 9 < uint32(bE) {
		af = 1
		goto d
	}
	eg = 257
	j7 = 19563808
	j8 = 19563872
	j9 = 1
	ka = 0
	goto aY
e6:
	if cq == 0 {
		goto fj
	}
	kr = fU + cq<<2
	El = 0
	*(*uint16)(unsafe.Add(a, uint32(kr)+2)) = uint16(El)
	*(*uint8)(unsafe.Add(a, uint32(kr)+1)) = uint8(kh)
	Em = 64
	*(*uint8)(unsafe.Add(a, uint32(kr))) = uint8(Em)
fj:
	En = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = En + kc<<2
	ux = bE
	goto a2
e0:
	if !(uint32(eg) <= uint32(fW)) {
		ke = 0
		kf = 96
		goto a0
	}
	ug = (fW - eg) << 1
	Ee = int32(*(*uint16)(unsafe.Add(a, uint32(j7+ug))))
	Ef = int32(*(*uint8)(unsafe.Add(a, uint32(j8+ug))))
	ke = Ee
	kf = Ef
	goto a0
e3:
	cq = (dh+uk)&ei + dh
	goto e4
e7:
	ek = eh
	goto e8
fb:
	km = kk - ek
	goto fc
ax:
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[45]))) = 0
	lc = *(*int32)(unsafe.Add(a, uint32(R)+80))
	w5 = -1
	FF = *(*int32)(unsafe.Add(a, uint32(R)+88))
	w6 = int32(int64(w5<<(uint(FF)%32)) ^ int64(w5))
	w7 = lc + dj&w6<<2
	w8 = int32(*(*uint8)(unsafe.Add(a, uint32(w7)+1)))
	if uint32(di) < uint32(w8) {
		goto fk
	}
	ey = el
	dn = dj
	cG = b2
	lf = w7
	br = w8
	do = di
fl:
	xe = int32(*(*uint16)(unsafe.Add(a, uint32(lf)+2)))
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(lf))))
	if uint32((lg+-1)&255) <= 14 {
		goto fm
	}
	xv = xe
	ez = ey
	xw = dn
	eA = cG
	xx = 0
	xy = lg
	gk = br
	xz = do
fn:
	*(*int32)(unsafe.Add(a, uint32(R)+68)) = xv & 65535
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[45]))) = xx + gk
	gl = xz - gk
	gm = int32(uint32(xw) >> (uint(gk) % 32))
	gn = xy & 255
	if gn != 0 {
		goto fo
	}
	xA = 16205
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = xA
	as = Q
	at = bG
	au = bH
	av = cr
	aw = R
	o = xA
	ag = b1
	q = ez
	ax = cs
	ay = ct
	az = cu
	aA = cv
	aB = cw
	aC = cx
	aD = cy
	aE = cz
	r = gl
	s = gm
	P = bI
	aF = bJ
	t = eA
	ah = bK
	ai = aY
	e = as
	k = at
	g = au
	aG = av
	b = aw
	G = o
	j = ag
	c = q
	F = ax
	aH = ay
	ao = az
	aI = aA
	B = aB
	al = aC
	z = aD
	am = aE
	d = r
	h = s
	l = P
	p = aF
	f = t
	i = ah
	n = ai
	goto a
fp:
	FC = int32(*(*uint8)(unsafe.Add(a, uint32(f9)+1)))
	*(*uint8)(unsafe.Add(a, uint32(cF)+1)) = uint8(FC)
	bN = cE
	bp = cF + 2
	bq = bM
	bO = cD
	goto k
fq:
	wQ = ae - es
	gb = 0
	wR = a7
fr:
	k7 = ae + gb
	k8 = wQ + gb
	Fx = int32(*(*uint8)(unsafe.Add(a, uint32(k8))))
	*(*uint8)(unsafe.Add(a, uint32(k7))) = uint8(Fx)
	wS = 1
	Fy = int32(*(*uint8)(unsafe.Add(a, uint32(k8+wS))))
	*(*uint8)(unsafe.Add(a, uint32(k7+wS))) = uint8(Fy)
	k9 = 2
	Fz = int32(*(*uint8)(unsafe.Add(a, uint32(k8+k9))))
	*(*uint8)(unsafe.Add(a, uint32(k7+k9))) = uint8(Fz)
	ew = gb + 3
	wT = wR + -3
	if uint32(k9) < uint32(wT) {
		gb = ew
		wR = wT
		goto fr
	}
	ex = ae + ew
	if a7 == ew {
		bN = cE
		bp = ex
		bq = bM
		bO = cD
		goto k
	}
	wU = wQ + ew
	FA = int32(*(*uint8)(unsafe.Add(a, uint32(wU))))
	*(*uint8)(unsafe.Add(a, uint32(ex))) = uint8(FA)
	if a7+-2 == ew {
		goto fs
	}
	bN = cE
	bp = ex + 1
	bq = bM
	bO = cD
	goto k
a3:
	if a3 != 0 {
		goto ft
	}
	vg = b3 + (ks - a4)
	if uint32(a4) < uint32(a7) {
		goto fu
	}
	b5 = ae
	b6 = vg
	bo = a7
n:
	if uint32(bo) < 3 {
		cF = b5
		f9 = b6
		ga = bo
		goto a4
	}
	wt = bo + -3
	wu = 3
	Fg = base.I32_div_u_s(wt, wu)
	k1 = (Fg + 1) & wu
	if k1 == 0 {
		k2 = b5
		k3 = b6
		k4 = bo
		goto fv
	}
	eu = b5
	ev = b6
	wv = k1
fw:
	Fh = int32(*(*uint8)(unsafe.Add(a, uint32(ev))))
	*(*uint8)(unsafe.Add(a, uint32(eu))) = uint8(Fh)
	ww = 1
	Fi = int32(*(*uint8)(unsafe.Add(a, uint32(ev+ww))))
	*(*uint8)(unsafe.Add(a, uint32(eu+ww))) = uint8(Fi)
	wx = 2
	Fj = int32(*(*uint8)(unsafe.Add(a, uint32(ev+wx))))
	*(*uint8)(unsafe.Add(a, uint32(eu+wx))) = uint8(Fj)
	wy = 3
	wz = eu + wy
	wA = ev + wy
	wB = wv + -1
	if wB != 0 {
		eu = wz
		ev = wA
		wv = wB
		goto fw
	}
	k2 = wz
	k3 = wA
	k4 = bo - k1*3
fv:
	if uint32(wt) < 9 {
		cF = k2
		f9 = k3
		ga = k4
		goto a4
	}
	a0 = k2
	a1 = k3
	wC = k4
fx:
	Fk = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(Fk)
	wD = 1
	Fl = int32(*(*uint8)(unsafe.Add(a, uint32(a1+wD))))
	*(*uint8)(unsafe.Add(a, uint32(a0+wD))) = uint8(Fl)
	k5 = 2
	Fm = int32(*(*uint8)(unsafe.Add(a, uint32(a1+k5))))
	*(*uint8)(unsafe.Add(a, uint32(a0+k5))) = uint8(Fm)
	wE = 3
	Fn = int32(*(*uint8)(unsafe.Add(a, uint32(a1+wE))))
	*(*uint8)(unsafe.Add(a, uint32(a0+wE))) = uint8(Fn)
	wF = 4
	Fo = int32(*(*uint8)(unsafe.Add(a, uint32(a1+wF))))
	*(*uint8)(unsafe.Add(a, uint32(a0+wF))) = uint8(Fo)
	wG = 5
	Fp = int32(*(*uint8)(unsafe.Add(a, uint32(a1+wG))))
	*(*uint8)(unsafe.Add(a, uint32(a0+wG))) = uint8(Fp)
	wH = 6
	Fq = int32(*(*uint8)(unsafe.Add(a, uint32(a1+wH))))
	*(*uint8)(unsafe.Add(a, uint32(a0+wH))) = uint8(Fq)
	wI = 7
	Fr = int32(*(*uint8)(unsafe.Add(a, uint32(a1+wI))))
	*(*uint8)(unsafe.Add(a, uint32(a0+wI))) = uint8(Fr)
	wJ = 8
	Fs = int32(*(*uint8)(unsafe.Add(a, uint32(a1+wJ))))
	*(*uint8)(unsafe.Add(a, uint32(a0+wJ))) = uint8(Fs)
	wK = 9
	Ft = int32(*(*uint8)(unsafe.Add(a, uint32(a1+wK))))
	*(*uint8)(unsafe.Add(a, uint32(a0+wK))) = uint8(Ft)
	wL = 10
	Fu = int32(*(*uint8)(unsafe.Add(a, uint32(a1+wL))))
	*(*uint8)(unsafe.Add(a, uint32(a0+wL))) = uint8(Fu)
	wM = 11
	Fv = int32(*(*uint8)(unsafe.Add(a, uint32(a1+wM))))
	*(*uint8)(unsafe.Add(a, uint32(a0+wM))) = uint8(Fv)
	wN = 12
	wO = a0 + wN
	wP = a1 + wN
	k6 = wC + -12
	if uint32(k5) < uint32(k6) {
		a0 = wO
		a1 = wP
		wC = k6
		goto fx
	}
	cF = wO
	f9 = wP
	ga = k6
a4:
	if ga != 0 {
		goto fy
	}
	bN = cE
	bp = cF
	bq = bM
	bO = cD
	goto k
a5:
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = vf
	la = vc
	gc = ae
	lb = vd
	gd = ve
	goto ay
F:
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = kJ
	vc = kG
	vd = kH
	ve = kI
	vf = 16209
	goto a5
a6:
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(u7)+2)))
	er = u8 & 15
	if uint32(dm) < uint32(er) {
		goto fz
	}
	f6 = kD
	bM = cA
	kF = dm
a7:
	va = -1
	cC = f6 & int32(int64(va<<(uint(er)%32))^int64(va))
	cD = kF - er
	cE = int32(uint32(f6) >> (uint(er) % 32))
	es = cC + cB
	vb = ae - (em + (fY - aY))
	if uint32(es) <= uint32(vb) {
		goto fq
	}
	a4 = es - vb
	if uint32(a4) <= uint32(Eu) {
		goto a3
	}
	EF = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[44])))
	if EF == 0 {
		goto a3
	}
	kG = cE
	kH = bM
	kI = cD
	kJ = 16897494
	goto F
fA:
	if f2&32 != 0 {
		vc = bL
		vd = b4
		ve = bf
		vf = 16191
		goto a5
	}
	kG = bL
	kH = b4
	kI = bf
	kJ = 16934590
	goto F
ch:
	f2 = kv & 255
	if kv&16 == 0 {
		goto fB
	}
	uP = int32(*(*uint16)(unsafe.Add(a, uint32(eo)+2)))
	ep = f2 & 15
	if ep != 0 {
		goto fC
	}
	dl = bf
	kx = bL
	eq = b4
	a7 = uP
fD:
	if 14 < uint32(dl) {
		uT = dl
		ky = kx
		cA = eq
		goto fE
	}
	Ez = int32(*(*uint8)(unsafe.Add(a, uint32(eq))))
	EA = int32(*(*uint8)(unsafe.Add(a, uint32(eq)+1)))
	uT = dl | 16
	ky = int32(int64(int32(int64(Ez<<(uint(dl)%32))+int64(kx))) + int64(EA<<(uint(dl+8)%32)))
	cA = eq + 2
fE:
	f3 = uK + ky&int32(int64(f1<<(uint(Eq)%32))^int64(f1))<<2
	uU = int32(*(*uint8)(unsafe.Add(a, uint32(f3)+1)))
	uV = uT - uU
	uW = int32(uint32(ky) >> (uint(uU) % 32))
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(f3))))
	if kz&16 != 0 {
		kD = uW
		dm = uV
		u7 = f3
		u8 = kz
		goto a6
	}
	f4 = uW
	kA = uV
	uX = f3
	kB = kz
fF:
	if kB&64 != 0 {
		goto fG
	}
	EB = int32(*(*uint16)(unsafe.Add(a, uint32(uX)+2)))
	uY = 2
	uZ = -1
	f5 = uK + EB<<(uint(uY)%32) + f4&int32(int64(uZ<<(uint(kB)%32))^int64(uZ))<<(uint(uY)%32)
	u0 = int32(*(*uint8)(unsafe.Add(a, uint32(f5)+1)))
	u1 = kA - u0
	u2 = int32(uint32(f4) >> (uint(u0) % 32))
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(f5))))
	if kC&16 != 0 {
		kD = u2
		dm = u1
		u7 = f5
		u8 = kC
		goto a6
	}
	f4 = u2
	kA = u1
	uX = f5
	kB = kC
	goto fF
fB:
	if f2&64 != 0 {
		goto fA
	}
	EC = int32(*(*uint16)(unsafe.Add(a, uint32(eo)+2)))
	u3 = 2
	u4 = -1
	u5 = uL + EC<<(uint(u3)%32) + bL&int32(int64(u4<<(uint(f2)%32))^int64(u4))<<(uint(u3)%32)
	u6 = int32(*(*uint8)(unsafe.Add(a, uint32(u5)+1)))
	bL = int32(uint32(bL) >> (uint(u6) % 32))
	bf = bf - u6
	eo = u5
	goto cg
fC:
	if uint32(bf) < uint32(ep) {
		goto fH
	}
	kw = bL
	uQ = bf
	uR = b4
fI:
	uS = -1
	dl = uQ - ep
	kx = int32(uint32(kw) >> (uint(ep) % 32))
	eq = uR
	a7 = kw&int32(int64(uS<<(uint(ep)%32))^int64(uS)) + uP
	goto fD
fH:
	Ey = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	kw = int32(int64(Ey<<(uint(bf)%32)) + int64(bL))
	uQ = bf + 8
	uR = b4 + 1
	goto fI
fG:
	kG = f4
	kH = cA
	kI = kA
	kJ = 16934693
	goto F
fz:
	ED = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	u9 = int32(int64(ED<<(uint(dm)%32)) + int64(kD))
	kE = dm + 8
	if !(uint32(kE) < uint32(er)) {
		f6 = u9
		bM = cA + 1
		kF = kE
		goto a7
	}
	EE = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+1)))
	f6 = int32(int64(EE<<(uint(kE)%32)) + int64(u9))
	bM = cA + 2
	kF = dm + 16
	goto a7
r:
	b5 = et
	b6 = et - es
	bo = a7 - a4
	goto n
ft:
	if uint32(a4) <= uint32(a3) {
		goto fJ
	}
	vz = b3 + (a3 + ks - a4)
	f7 = a4 - a3
	if uint32(f7) < uint32(a7) {
		goto fK
	}
	b5 = ae
	b6 = vz
	bo = a7
	goto n
fu:
	vh = a4 & 7
	if vh == 0 {
		kN = ae
		vm = vg
		vn = a4
		goto fL
	}
	kK = ae
	kL = uD + ae - cC - cB
	vi = vh
fM:
	EG = int32(*(*uint8)(unsafe.Add(a, uint32(fZ+kL))))
	*(*uint8)(unsafe.Add(a, uint32(kK))) = uint8(EG)
	vj = 1
	kM = kL + vj
	vk = kK + vj
	vl = vi + -1
	if vl != 0 {
		kK = vk
		kL = kM
		vi = vl
		goto fM
	}
	kN = vk
	vm = fZ + kM
	vn = 0 - kM
fL:
	if 4294967288 < uint32(aY-(f0+cC+cB)+ae) {
		et = kN
		goto r
	}
	bg = kN
	bh = vm
	vo = vn
fN:
	EH = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(EH)
	vp = 1
	EI = int32(*(*uint8)(unsafe.Add(a, uint32(bh+vp))))
	*(*uint8)(unsafe.Add(a, uint32(bg+vp))) = uint8(EI)
	vq = 2
	EJ = int32(*(*uint8)(unsafe.Add(a, uint32(bh+vq))))
	*(*uint8)(unsafe.Add(a, uint32(bg+vq))) = uint8(EJ)
	vr = 3
	EK = int32(*(*uint8)(unsafe.Add(a, uint32(bh+vr))))
	*(*uint8)(unsafe.Add(a, uint32(bg+vr))) = uint8(EK)
	vs = 4
	EL = int32(*(*uint8)(unsafe.Add(a, uint32(bh+vs))))
	*(*uint8)(unsafe.Add(a, uint32(bg+vs))) = uint8(EL)
	vt = 5
	EM = int32(*(*uint8)(unsafe.Add(a, uint32(bh+vt))))
	*(*uint8)(unsafe.Add(a, uint32(bg+vt))) = uint8(EM)
	vu = 6
	EN = int32(*(*uint8)(unsafe.Add(a, uint32(bh+vu))))
	*(*uint8)(unsafe.Add(a, uint32(bg+vu))) = uint8(EN)
	vv = 7
	EO = int32(*(*uint8)(unsafe.Add(a, uint32(bh+vv))))
	*(*uint8)(unsafe.Add(a, uint32(bg+vv))) = uint8(EO)
	vw = 8
	vx = bg + vw
	vy = vo + -8
	if vy != 0 {
		bg = vx
		bh = bh + vw
		vo = vy
		goto fN
	}
	et = vx
	goto r
fJ:
	wa = b3 + (a3 - a4)
	if uint32(a4) < uint32(a7) {
		goto fO
	}
	b5 = ae
	b6 = wa
	bo = a7
	goto n
fK:
	vA = f7 & 7
	if vA == 0 {
		kR = ae
		vF = vz
		vG = f7
		goto fP
	}
	kO = ae
	kP = uJ - fY - em + ae - cC - cB
	vB = vA
fQ:
	EP = int32(*(*uint8)(unsafe.Add(a, uint32(fZ+kP))))
	*(*uint8)(unsafe.Add(a, uint32(kO))) = uint8(EP)
	vC = 1
	kQ = kP + vC
	vD = kO + vC
	vE = vB + -1
	if vE != 0 {
		kO = vD
		kP = kQ
		vB = vE
		goto fQ
	}
	kR = vD
	vF = fZ + kQ
	vG = 0 - kQ
fP:
	if 4294967288 < uint32(uJ-(f0+cC+cB)+ae) {
		f8 = kR
		goto fR
	}
	bi = kR
	bj = vF
	vH = vG
fS:
	EQ = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	*(*uint8)(unsafe.Add(a, uint32(bi))) = uint8(EQ)
	vI = 1
	ER = int32(*(*uint8)(unsafe.Add(a, uint32(bj+vI))))
	*(*uint8)(unsafe.Add(a, uint32(bi+vI))) = uint8(ER)
	vJ = 2
	ES = int32(*(*uint8)(unsafe.Add(a, uint32(bj+vJ))))
	*(*uint8)(unsafe.Add(a, uint32(bi+vJ))) = uint8(ES)
	vK = 3
	ET = int32(*(*uint8)(unsafe.Add(a, uint32(bj+vK))))
	*(*uint8)(unsafe.Add(a, uint32(bi+vK))) = uint8(ET)
	vL = 4
	EU = int32(*(*uint8)(unsafe.Add(a, uint32(bj+vL))))
	*(*uint8)(unsafe.Add(a, uint32(bi+vL))) = uint8(EU)
	vM = 5
	EV = int32(*(*uint8)(unsafe.Add(a, uint32(bj+vM))))
	*(*uint8)(unsafe.Add(a, uint32(bi+vM))) = uint8(EV)
	vN = 6
	EW = int32(*(*uint8)(unsafe.Add(a, uint32(bj+vN))))
	*(*uint8)(unsafe.Add(a, uint32(bi+vN))) = uint8(EW)
	vO = 7
	EX = int32(*(*uint8)(unsafe.Add(a, uint32(bj+vO))))
	*(*uint8)(unsafe.Add(a, uint32(bi+vO))) = uint8(EX)
	vP = 8
	vQ = bi + vP
	vR = vH + -8
	if vR != 0 {
		bi = vQ
		bj = bj + vP
		vH = vR
		goto fS
	}
	f8 = vQ
fR:
	kS = a7 - f7
	if !(uint32(a3) < uint32(kS)) {
		b5 = f8
		b6 = b3
		bo = kS
		goto n
	}
	if uF != 0 {
		goto fT
	}
	kV = f8
	vX = b3
	vY = a3
fU:
	if uint32(a3) < 8 {
		kW = kV
		goto fV
	}
	bk = kV
	bl = vX
	vZ = vY
fW:
	EZ = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	*(*uint8)(unsafe.Add(a, uint32(bk))) = uint8(EZ)
	v0 = 1
	E0 = int32(*(*uint8)(unsafe.Add(a, uint32(bl+v0))))
	*(*uint8)(unsafe.Add(a, uint32(bk+v0))) = uint8(E0)
	v1 = 2
	E1 = int32(*(*uint8)(unsafe.Add(a, uint32(bl+v1))))
	*(*uint8)(unsafe.Add(a, uint32(bk+v1))) = uint8(E1)
	v2 = 3
	E2 = int32(*(*uint8)(unsafe.Add(a, uint32(bl+v2))))
	*(*uint8)(unsafe.Add(a, uint32(bk+v2))) = uint8(E2)
	v3 = 4
	E3 = int32(*(*uint8)(unsafe.Add(a, uint32(bl+v3))))
	*(*uint8)(unsafe.Add(a, uint32(bk+v3))) = uint8(E3)
	v4 = 5
	E4 = int32(*(*uint8)(unsafe.Add(a, uint32(bl+v4))))
	*(*uint8)(unsafe.Add(a, uint32(bk+v4))) = uint8(E4)
	v5 = 6
	E5 = int32(*(*uint8)(unsafe.Add(a, uint32(bl+v5))))
	*(*uint8)(unsafe.Add(a, uint32(bk+v5))) = uint8(E5)
	v6 = 7
	E6 = int32(*(*uint8)(unsafe.Add(a, uint32(bl+v6))))
	*(*uint8)(unsafe.Add(a, uint32(bk+v6))) = uint8(E6)
	v7 = 8
	v8 = bk + v7
	v9 = vZ + -8
	if v9 != 0 {
		bk = v8
		bl = bl + v7
		vZ = v9
		goto fW
	}
	kW = v8
fV:
	b5 = kW
	b6 = kW - es
	bo = kS - a3
	goto n
fT:
	kT = f8
	kU = b3
	vS = uF
fX:
	EY = int32(*(*uint8)(unsafe.Add(a, uint32(kU))))
	*(*uint8)(unsafe.Add(a, uint32(kT))) = uint8(EY)
	vT = 1
	vU = kT + vT
	vV = kU + vT
	vW = vS + -1
	if vW != 0 {
		kT = vU
		kU = vV
		vS = vW
		goto fX
	}
	kV = vU
	vX = vV
	vY = a3 & -8
	goto fU
fO:
	wb = a4 & 7
	if wb == 0 {
		k0 = ae
		wg = wa
		wh = a4
		goto fY
	}
	kX = ae
	kY = uD + ae - cC - cB
	wc = wb
fZ:
	E7 = int32(*(*uint8)(unsafe.Add(a, uint32(uE+kY))))
	*(*uint8)(unsafe.Add(a, uint32(kX))) = uint8(E7)
	wd = 1
	kZ = kY + wd
	we = kX + wd
	wf = wc + -1
	if wf != 0 {
		kX = we
		kY = kZ
		wc = wf
		goto fZ
	}
	k0 = we
	wg = uE + kZ
	wh = 0 - kZ
fY:
	if 4294967288 < uint32(aY-(f0+cC+cB)+ae) {
		et = k0
		goto r
	}
	bm = k0
	bn = wg
	wi = wh
f0:
	E8 = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	*(*uint8)(unsafe.Add(a, uint32(bm))) = uint8(E8)
	wj = 1
	E9 = int32(*(*uint8)(unsafe.Add(a, uint32(bn+wj))))
	*(*uint8)(unsafe.Add(a, uint32(bm+wj))) = uint8(E9)
	wk = 2
	Fa = int32(*(*uint8)(unsafe.Add(a, uint32(bn+wk))))
	*(*uint8)(unsafe.Add(a, uint32(bm+wk))) = uint8(Fa)
	wl = 3
	Fb = int32(*(*uint8)(unsafe.Add(a, uint32(bn+wl))))
	*(*uint8)(unsafe.Add(a, uint32(bm+wl))) = uint8(Fb)
	wm = 4
	Fc = int32(*(*uint8)(unsafe.Add(a, uint32(bn+wm))))
	*(*uint8)(unsafe.Add(a, uint32(bm+wm))) = uint8(Fc)
	wn = 5
	Fd = int32(*(*uint8)(unsafe.Add(a, uint32(bn+wn))))
	*(*uint8)(unsafe.Add(a, uint32(bm+wn))) = uint8(Fd)
	wo = 6
	Fe = int32(*(*uint8)(unsafe.Add(a, uint32(bn+wo))))
	*(*uint8)(unsafe.Add(a, uint32(bm+wo))) = uint8(Fe)
	wp = 7
	Ff = int32(*(*uint8)(unsafe.Add(a, uint32(bn+wp))))
	*(*uint8)(unsafe.Add(a, uint32(bm+wp))) = uint8(Ff)
	wq = 8
	wr = bm + wq
	ws = wi + -8
	if ws != 0 {
		bm = wr
		bn = bn + wq
		wi = ws
		goto f0
	}
	et = wr
	goto r
fy:
	Fw = int32(*(*uint8)(unsafe.Add(a, uint32(f9))))
	*(*uint8)(unsafe.Add(a, uint32(cF))) = uint8(Fw)
	if ga == 2 {
		goto fp
	}
	bN = cE
	bp = cF + 1
	bq = bM
	bO = cD
	goto k
fs:
	wV = 1
	FB = int32(*(*uint8)(unsafe.Add(a, uint32(wU+wV))))
	*(*uint8)(unsafe.Add(a, uint32(ex+wV))) = uint8(FB)
	bN = cE
	bp = ex + 2
	bq = bM
	bO = cD
	goto k
fk:
	if b2 == 0 {
		zz = dj
		goto ak
	}
	ge = di
	w9 = dj
	gf = el
	ld = 1 - b2
f1:
	xa = ge + 8
	FG = int32(*(*uint8)(unsafe.Add(a, uint32(gf))))
	gg = int32(int64(FG<<(uint(ge)%32)) + int64(w9))
	xb = lc + gg&w6<<2
	xc = int32(*(*uint8)(unsafe.Add(a, uint32(xb)+1)))
	if uint32(xc) <= uint32(xa) {
		goto f2
	}
	le = 1
	xd = ld + le
	if xd == le {
		zz = gg
		goto ak
	}
	ge = ge + 8
	w9 = gg
	gf = gf + le
	ld = xd
	goto f1
f2:
	ey = gf + 1
	dn = gg
	cG = 0 - ld
	lf = xb
	br = xc
	do = xa
	goto fl
fm:
	xf = 2
	xg = lc + xe<<(uint(xf)%32)
	xh = -1
	xi = int32(int64(xh<<(uint(br+lg)%32)) ^ int64(xh))
	xj = xg + int32(uint32(dn&xi)>>(uint(br)%32))<<(uint(xf)%32)
	xk = int32(*(*uint8)(unsafe.Add(a, uint32(xj)+1)))
	if uint32(do) < uint32(br+xk) {
		goto f3
	}
	xq = ey
	xr = dn
	xs = cG
	lj = xj
	xt = xk
	xu = do
f4:
	FI = int32(*(*uint8)(unsafe.Add(a, uint32(lj))))
	FJ = int32(*(*uint16)(unsafe.Add(a, uint32(lj)+2)))
	xv = FJ
	ez = xq
	xw = int32(uint32(xr) >> (uint(br) % 32))
	eA = xs
	xx = br
	xy = FI
	gk = xt
	xz = xu - br
	goto fn
f3:
	if cG == 0 {
		zy = dn
		goto al
	}
	gh = do
	gi = ey
	xl = dn
	lh = 1 - cG
f5:
	FH = int32(*(*uint8)(unsafe.Add(a, uint32(gi))))
	gj = int32(int64(FH<<(uint(gh)%32)) + int64(xl))
	xm = xg + int32(uint32(gj&xi)>>(uint(br)%32))<<2
	xn = int32(*(*uint8)(unsafe.Add(a, uint32(xm)+1)))
	xo = gh + 8
	if uint32(br+xn) <= uint32(xo) {
		goto f6
	}
	li = 1
	xp = lh + li
	if xp == li {
		zy = gj
		goto al
	}
	gh = gh + 8
	gi = gi + li
	xl = gj
	lh = xp
	goto f5
f6:
	xq = gi + 1
	xr = gj
	xs = 0 - lh
	lj = xm
	xt = xn
	xu = xo
	goto f4
fo:
	if gn&32 != 0 {
		xB = 16191
		*(*int32)(unsafe.Add(a, uint32(R)+4)) = xB
		*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[45]))) = -1
		as = Q
		at = bG
		au = bH
		av = cr
		aw = R
		o = xB
		ag = b1
		q = ez
		ax = cs
		ay = ct
		az = cu
		aA = cv
		aB = cw
		aC = cx
		aD = cy
		aE = cz
		r = gl
		s = gm
		P = bI
		aF = bJ
		t = eA
		ah = bK
		ai = aY
		e = as
		k = at
		g = au
		aG = av
		b = aw
		G = o
		j = ag
		c = q
		F = ax
		aH = ay
		ao = az
		aI = aA
		B = aB
		al = aC
		z = aD
		am = aE
		d = r
		h = s
		l = P
		p = aF
		f = t
		i = ah
		n = ai
		goto a
	}
	if gn&64 != 0 {
		*(*int32)(unsafe.Add(a, uint32(R)+4)) = 16209
		*(*int32)(unsafe.Add(a, uint32(Q)+24)) = 16934590
		FK = *(*int32)(unsafe.Add(a, uint32(R)+4))
		as = Q
		at = bG
		au = bH
		av = cr
		aw = R
		o = FK
		ag = b1
		q = ez
		ax = cs
		ay = ct
		az = cu
		aA = cv
		aB = cw
		aC = cx
		aD = cy
		aE = cz
		r = gl
		s = gm
		P = bI
		aF = bJ
		t = eA
		ah = bK
		ai = aY
		e = as
		k = at
		g = au
		aG = av
		b = aw
		G = o
		j = ag
		c = q
		F = ax
		aH = ay
		ao = az
		aI = aA
		B = aB
		al = aC
		z = aD
		am = aE
		d = r
		h = s
		l = P
		p = aF
		f = t
		i = ah
		n = ai
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 16201
	xC = gn & 15
	*(*int32)(unsafe.Add(a, uint32(R)+76)) = xC
	lk = Q
	ll = bG
	lm = bH
	xD = cr
	bs = R
	ln = b1
	eB = ez
	xE = cs
	xF = ct
	xG = cu
	xH = cv
	xI = cw
	xJ = cx
	xK = cy
	xL = cz
	dp = gl
	eC = gm
	lo = bI
	lp = bJ
	cH = eA
	lq = bK
	lr = aY
	b7 = xC
	goto aw
cc:
	if uint32(b7) <= uint32(dp) {
		xP = eB
		xQ = dp
		lv = eC
		xR = cH
		goto a8
	}
	if cH == 0 {
		zx = eC
		goto am
	}
	gp = dp
	xM = eC
	gq = eB
	ls = 1 - cH
f7:
	FM = int32(*(*uint8)(unsafe.Add(a, uint32(gq))))
	lt = int32(int64(FM<<(uint(gp)%32)) + int64(xM))
	xN = gp + 8
	if uint32(b7) <= uint32(xN) {
		goto f8
	}
	lu = 1
	xO = ls + lu
	if xO == lu {
		zx = lt
		goto am
	}
	gp = xN
	xM = lt
	gq = gq + lu
	ls = xO
	goto f7
a8:
	FN = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[45]))) = FN + b7
	FO = *(*int32)(unsafe.Add(a, uint32(bs)+68))
	xS = -1
	xT = FO + lv&int32(int64(xS<<(uint(b7)%32))^int64(xS))
	*(*int32)(unsafe.Add(a, uint32(bs)+68)) = xT
	xU = xT
	xV = xP
	xW = xQ - b7
	xX = int32(uint32(lv) >> (uint(b7) % 32))
	xY = xR
	goto cd
f8:
	xP = gq + 1
	xQ = gp + 8
	lv = lt
	xR = 0 - ls
	goto a8
b7:
	if dr == 0 {
		zw = eH
		goto an
	}
	gs = eG
	x3 = eH
	gt = gr
	lG = 1 - dr
f9:
	x4 = gs + 8
	FQ = int32(*(*uint8)(unsafe.Add(a, uint32(gt))))
	gu = int32(int64(FQ<<(uint(gs)%32)) + int64(x3))
	x5 = lF + gu&x0<<2
	x6 = int32(*(*uint8)(unsafe.Add(a, uint32(x5)+1)))
	if uint32(x6) <= uint32(x4) {
		goto ga
	}
	lH = 1
	x7 = lG + lH
	if x7 == lH {
		zw = gu
		goto an
	}
	gs = gs + 8
	x3 = gu
	gt = gt + lH
	lG = x7
	goto f9
ga:
	eM = gt + 1
	ds = gu
	cI = 0 - lG
	lI = x5
	bt = x6
	dt = x4
	goto b8
b9:
	x9 = 2
	ya = lF + x8<<(uint(x9)%32)
	yb = -1
	yc = int32(int64(yb<<(uint(bt+lJ)%32)) ^ int64(yb))
	yd = ya + int32(uint32(ds&yc)>>(uint(bt)%32))<<(uint(x9)%32)
	ye = int32(*(*uint8)(unsafe.Add(a, uint32(yd)+1)))
	if uint32(dt) < uint32(bt+ye) {
		goto gb
	}
	yk = eM
	yl = ds
	ym = cI
	lM = yd
	yn = ye
	yo = dt
gc:
	FT = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[45])))
	FU = int32(*(*uint8)(unsafe.Add(a, uint32(lM))))
	FV = int32(*(*uint16)(unsafe.Add(a, uint32(lM)+2)))
	lN = FU
	lO = yk
	yp = FT + bt
	yq = int32(uint32(yl) >> (uint(bt) % 32))
	lP = ym
	yr = FV
	gy = yn
	ys = yo - bt
	goto ca
gb:
	if cI == 0 {
		zv = ds
		goto ao
	}
	gv = dt
	lK = 1 - cI
	yf = ds
	gw = eM
gd:
	FS = int32(*(*uint8)(unsafe.Add(a, uint32(gw))))
	gx = int32(int64(FS<<(uint(gv)%32)) + int64(yf))
	yg = ya + int32(uint32(gx&yc)>>(uint(bt)%32))<<2
	yh = int32(*(*uint8)(unsafe.Add(a, uint32(yg)+1)))
	yi = gv + 8
	if uint32(bt+yh) <= uint32(yi) {
		goto ge
	}
	lL = 1
	yj = lK + lL
	if yj == lL {
		zv = gx
		goto ao
	}
	gv = gv + 8
	lK = yj
	yf = gx
	gw = gw + lL
	goto gd
ge:
	yk = gw + 1
	yl = gx
	ym = 0 - lK
	lM = yg
	yn = yh
	yo = yi
	goto gc
cb:
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = 16203
	yv = lN & 255 & 15
	*(*int32)(unsafe.Add(a, uint32(aO)+76)) = yv
	*(*int32)(unsafe.Add(a, uint32(aO)+72)) = yr & 65535
	lQ = dq
	lR = eD
	lS = eE
	yw = lw
	b8 = aO
	lT = eF
	eN = lO
	yx = lx
	yy = ly
	yz = lz
	yA = lA
	yB = lB
	yC = lC
	yD = lD
	yE = lE
	du = yt
	eO = yu
	lU = eI
	lV = eJ
	cJ = lP
	lW = eK
	lX = eL
	b9 = yv
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = 16204
	dv = lQ
	eP = lR
	eQ = lS
	gB = yw
	an = b8
	dw = lT
	eR = yM
	gC = yx
	gD = yy
	gE = yz
	gF = yA
	gG = yB
	gH = yC
	gI = yD
	gJ = yE
	eS = yN
	eT = yO
	eU = lU
	eV = lV
	eW = yP
	cK = lW
	dx = lX
	goto S
av:
	FY = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[45]))) = FY + b9
	FZ = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	yL = -1
	*(*int32)(unsafe.Add(a, uint32(b8)+72)) = FZ + l3&int32(int64(yL<<(uint(b9)%32))^int64(yL))
	yM = yI
	yN = yJ - b9
	yO = int32(uint32(l3) >> (uint(b9) % 32))
	yP = yK
	goto au
b6:
	yI = gA + 1
	yJ = gz + 8
	l3 = lZ
	yK = 0 - lY
	goto av
a9:
	if uint32(l9) < uint32(cK) {
		goto gf
	}
	cL = cK
gg:
	*(*int32)(unsafe.Add(a, uint32(an)+68)) = y7 - cL
	y8 = cL & 7
	if y8 != 0 {
		goto gh
	}
	ze = l8
	mc = dw
	zf = cL
gi:
	if uint32(cL+-1) < 7 {
		md = mc
		goto gj
	}
	bu = ze
	bv = mc
	zg = zf
gk:
	F7 = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(F7)
	zh = 1
	F8 = int32(*(*uint8)(unsafe.Add(a, uint32(bu+zh))))
	*(*uint8)(unsafe.Add(a, uint32(bv+zh))) = uint8(F8)
	zi = 2
	F9 = int32(*(*uint8)(unsafe.Add(a, uint32(bu+zi))))
	*(*uint8)(unsafe.Add(a, uint32(bv+zi))) = uint8(F9)
	zj = 3
	Ga = int32(*(*uint8)(unsafe.Add(a, uint32(bu+zj))))
	*(*uint8)(unsafe.Add(a, uint32(bv+zj))) = uint8(Ga)
	zk = 4
	Gb = int32(*(*uint8)(unsafe.Add(a, uint32(bu+zk))))
	*(*uint8)(unsafe.Add(a, uint32(bv+zk))) = uint8(Gb)
	zl = 5
	Gc = int32(*(*uint8)(unsafe.Add(a, uint32(bu+zl))))
	*(*uint8)(unsafe.Add(a, uint32(bv+zl))) = uint8(Gc)
	zm = 6
	Gd = int32(*(*uint8)(unsafe.Add(a, uint32(bu+zm))))
	*(*uint8)(unsafe.Add(a, uint32(bv+zm))) = uint8(Gd)
	zn = 7
	Ge = int32(*(*uint8)(unsafe.Add(a, uint32(bu+zn))))
	*(*uint8)(unsafe.Add(a, uint32(bv+zn))) = uint8(Ge)
	zo = 8
	zp = bv + zo
	zq = zg + -8
	if zq != 0 {
		bu = bu + zo
		bv = zp
		zg = zq
		goto gk
	}
	md = zp
gj:
	zr = cK - cL
	Gf = *(*int32)(unsafe.Add(a, uint32(an)+68))
	if Gf != 0 {
		me = dv
		mf = eP
		mg = eQ
		mh = gB
		gK = an
		mi = md
		mj = eR
		mk = gC
		ml = gD
		mm = gE
		mn = gF
		mo = gG
		mp = gH
		mq = gI
		mr = gJ
		ms = eS
		mt = eT
		mu = eU
		mv = eV
		mw = eW
		mx = zr
		my = dx
		goto y
	}
	zs = 16200
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = zs
	as = dv
	at = eP
	au = eQ
	av = gB
	aw = an
	o = zs
	ag = md
	q = eR
	ax = gC
	ay = gD
	az = gE
	aA = gF
	aB = gG
	aC = gH
	aD = gI
	aE = gJ
	r = eS
	s = eT
	P = eU
	aF = eV
	t = eW
	ah = zr
	ai = dx
	e = as
	k = at
	g = au
	aG = av
	b = aw
	G = o
	j = ag
	c = q
	F = ax
	aH = ay
	ao = az
	aI = aA
	B = aB
	al = aC
	z = aD
	am = aE
	d = r
	h = s
	l = P
	p = aF
	f = t
	i = ah
	n = ai
	goto a
b4:
	y6 = *(*int32)(unsafe.Add(a, uint32(an)+68))
	l8 = dw - l4
	l9 = y6
	y7 = y6
	goto a9
ar:
	l5 = *(*int32)(unsafe.Add(a, uint32(an)+52))
	if uint32(eX) <= uint32(l5) {
		goto gl
	}
	F3 = *(*int32)(unsafe.Add(a, uint32(an)+56))
	F4 = *(*int32)(unsafe.Add(a, uint32(an)+44))
	y3 = eX - l5
	y4 = F3 + (F4 - y3)
	l6 = y3
gm:
	l7 = *(*int32)(unsafe.Add(a, uint32(an)+68))
	if uint32(l6) < uint32(l7) {
		goto gn
	}
	y5 = l7
gp:
	l8 = y4
	l9 = y5
	y7 = l7
	goto a9
gl:
	F5 = *(*int32)(unsafe.Add(a, uint32(an)+56))
	y4 = F5 + (l5 - eX)
	l6 = eX
	goto gm
gn:
	y5 = l6
	goto gp
gf:
	cL = l9
	goto gg
gh:
	ma = l8
	mb = dw
	y9 = y8
gq:
	F6 = int32(*(*uint8)(unsafe.Add(a, uint32(ma))))
	*(*uint8)(unsafe.Add(a, uint32(mb))) = uint8(F6)
	za = 1
	zb = mb + za
	zc = ma + za
	zd = y9 + -1
	if zd != 0 {
		ma = zc
		mb = zb
		y9 = zd
		goto gq
	}
	ze = zc
	mc = zb
	zf = cL & -8
	goto gi
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16186
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	cb = zM
	gQ = mC
	gR = mD
	cM = zN
	goto H
bV:
	ca = gM
	goto bW
bY:
	mF = mE - gO
	goto bZ
bR:
	zP = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if zP == 0 {
		mM = cb
		mN = cM
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(zP)+28)) = 0
	mM = cb
	mN = cM
	goto af
bU:
	x = e
	H = k
	I = g
	y = b
	J = j
	L = cb + cN
	N = gQ
	O = gR
	K = p
	D = cM - cN
	A = i
	C = n
	E = l
	goto b
bN:
	zR = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if zR == 0 {
		mS = cc
		mT = cO
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(zR)+36)) = 0
	mS = cc
	mT = cO
	goto ad
bQ:
	x = e
	H = k
	I = g
	y = b
	J = j
	L = cc + cP
	N = gS
	O = gT
	K = p
	D = cO - cP
	A = i
	C = n
	E = l
	goto b
Z:
	mX = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if mX == 0 {
		goto gr
	}
	z0 = 1
	*(*int32)(unsafe.Add(a, uint32(mX)+48)) = z0
	*(*int32)(unsafe.Add(a, uint32(mX)+44)) = int32(uint32(zS)>>9) & z0
gr:
	mY = 0
	z1 = Fn8075(m, mY, mY, mY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = z1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z1
	z2 = 16191
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z2
	o = z2
	q = zW
	r = zX
	s = zY
	t = zZ
	G = o
	c = q
	d = r
	h = s
	f = t
	goto a
bM:
	if dA == 0 {
		S = e
		T = k
		U = g
		V = b
		W = j
		X = cd
		Y = bP
		Z = eY
		aa = l
		ab = p
		ac = i
		ad = n
		goto c
	}
	mU = bP + 8
	zT = cd + 1
	zU = dA + -1
	GA = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	mV = int32(int64(GA<<(uint(bP)%32)) + int64(eY))
	if !(uint32(bP) <= 7) {
		gU = zT
		mW = mU
		gV = mV
		gW = zU
		goto aa
	}
	if zU == 0 {
		x = e
		H = k
		I = g
		y = b
		J = j
		L = zT
		N = mU
		O = mV
		K = p
		D = 0
		A = i
		C = n
		E = l
		goto b
	}
	GB = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+1)))
	gU = cd + 2
	mW = bP | 16
	gV = int32(int64(GB<<(uint(mU)%32)) + int64(mV))
	gW = dA + -2
	goto aa
ab:
	zV = 0
	zW = gU
	zX = zV
	zY = zV
	zZ = gW
	goto Z
bL:
	if bQ == 0 {
		S = e
		T = k
		U = g
		V = b
		W = j
		X = a5
		Y = a2
		Z = dB
		aa = l
		ab = p
		ac = i
		ad = cQ
		goto c
	}
	m0 = a2 + 8
	z3 = a5 + 1
	z4 = bQ + -1
	GG = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	m1 = int32(int64(GG<<(uint(a2)%32)) + int64(dB))
	if !(uint32(a2) <= 23) {
		eZ = m0
		dC = m1
		dD = z4
		dE = z3
		goto o
	}
	if z4 == 0 {
		x = e
		H = k
		I = g
		y = b
		J = j
		L = z3
		N = m0
		O = m1
		K = p
		D = 0
		A = i
		C = cQ
		E = l
		goto b
	}
	m2 = a2 + 16
	z5 = a5 + 2
	z6 = bQ + -2
	GH = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+1)))
	m3 = int32(int64(GH<<(uint(m0)%32)) + int64(m1))
	if !(uint32(a2) <= 15) {
		eZ = m2
		dC = m3
		dD = z6
		dE = z5
		goto o
	}
	if z6 == 0 {
		x = e
		H = k
		I = g
		y = b
		J = j
		L = z5
		N = m2
		O = m3
		K = p
		D = 0
		A = i
		C = cQ
		E = l
		goto b
	}
	m4 = a2 + 24
	z7 = a5 + 3
	z8 = bQ + -3
	GI = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+2)))
	m5 = int32(int64(GI<<(uint(m2)%32)) + int64(m3))
	if !(uint32(a2) <= 7) {
		eZ = m4
		dC = m5
		dD = z8
		dE = z7
		goto o
	}
	if z8 == 0 {
		x = e
		H = k
		I = g
		y = b
		J = j
		L = z7
		N = m4
		O = m5
		K = p
		D = 0
		A = i
		C = cQ
		E = l
		goto b
	}
	GJ = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+3)))
	eZ = a2 | 32
	dC = int32(int64(GJ<<(uint(m4)%32)) + int64(m5))
	dD = bQ + -4
	dE = a5 + 4
	goto o
Y:
	goto bK
br:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 16210
	Aq = I
	goto U
bs:
	GX = Fn8072(m, Ah, Ag, e1)
	a = m.M
	na = GX
	goto bt
bu:
	Ai = 64
	goto bv
bw:
	Aj = 128
	goto bx
by:
	Al = Ak
	goto bz
bA:
	Am = Ak
	goto bB
bC:
	nc = E
	goto bD
bE:
	An = nc
	goto bF
bG:
	Ao = An
	goto bH
bI:
	Ap = nc
	goto bJ
}
func Fn10114(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, g8, b, dN, g9, cG, ha, hb, dO, hc, aX, hd, he, hf, dP, hg int32
	var cH, hh, hi, dQ, hj, aY, hk, hl, hm, bF, bG, hn, ho, dR, ap, dS int32
	var dT, dU, dV, dW, cI, dX, hp, dY, hq, u, dZ, bH, bI, hr, hs, d0 int32
	var aq, d1, d2, d3, d4, d5, cJ, d6, ht, d7, hu, t, d8, d9, hv, ea int32
	var r, cK, bJ, Q, cL, cM, R, bK, cN, cO, aZ, a0, a1, hw, hx, A int32
	var hy, bL, hz, a2, cP, eb, hA, ec, cQ, ed, hB, hC, hD, hE, hF, ee int32
	var hG, hH, bM, cR, hI, bN, bO, hJ, hK, bl, hL, ef, bP, eg, eh, cS int32
	var cT, B, cU, hM, hN, hO, ei, ej, hP, bm, hQ, hR, hS, ek, bQ, el int32
	var hT, hU, hV, a5, em, en, hW, hX, hY, hZ, eo, h0, ep, v, h1, a6 int32
	var bR, eq, er, es, et, eu, ev, ew, ex, ey, cV, cW, cX, cY, cZ, s int32
	var ez, bn, C, eA, h2, eB, c0, h3, bS, bT, h4, h5, bo, h6, eC, bU int32
	var eD, eE, c1, c2, D, eF, ar, eG, eH, h7, bp, h8, h9, eI, eJ, a3 int32
	var eK, ia, eL, c3, ib, eM, eN, eO, ic, id, eP, bV, ie, ig, ih, ii int32
	var a7, eQ, eR, ij, ik, il, im, in, bW, io, eS, bX, c4, c5, ip, bY int32
	var bZ, iq, ir, bq, is, eT, b0, eU, eV, c6, c7, E, c8, it, iu, iv int32
	var eW, eX, iw, b1, ix, iy, eY, b2, iz, iA, iB, iC, a8, eZ, e0, iD int32
	var iE, iF, iG, e1, iH, e2, w, iI, a9, b3, e3, e4, e5, e6, e7, e8 int32
	var e9, c9, iJ, iK, iL, fa, fb, iM, br, iN, iO, iP, fc, b4, iQ, iR int32
	var iS, iT, ba, fd, fe, iU, iV, iW, iX, ff, iY, fg, x, iZ, bb, b5 int32
	var fh, i0, i1, i2, b6, bc, S, fi, fj, fk, i3, i4, i5, fl, fm, da int32
	var fn, i6, fo, db, i7, b7, i8, a4, dc, fp, i9, fq, dd, ja, jb, jc int32
	var jd, fr, fs, ft, fu, je, fv, y, jf, jg, bd, de, fw, jh, ji, jj int32
	var fx, fy, bs, b8, jk, be, bt, jl, b9, jm, jn, jo, ca, fz, fA, fB int32
	var fC, jp, df, jq, cb, cc, jr, js, bu, jt, fD, cd, fE, fF, dg, dh int32
	var F, di, ju, jv, jw, fG, fH, jx, bv, jy, jz, jA, fI, ce, jB, jC int32
	var jD, jE, bf, fJ, fK, jF, jG, jH, jI, fL, jJ, fM, z, jK, bg, cf int32
	var fN, fO, fP, as, at, au, av, aw, dj, fQ, fR, bw, cg, ch, ci, cj int32
	var fS, jL, dk, fT, fU, ck, fV, dl, cl, fW, cm, dm, fX, fY, jM, jN int32
	var fZ, f0, f1, jO, jP, f2, f3, dn, f4, cn, jQ, jR, f5, f6, f7, jS int32
	var f8, f9, do, ga, co, jT, jU, gb, gc, gd, jV, ge, gf, dp, gg, dq int32
	var dr, ds, gh, dt, gi, gj, gk, gl, du, gm, jW, jX, gn, gp, jY, dv int32
	var gq, jZ, gr, dw, cp, dx, gs, gt, cq, gu, dy, cr, gv, cs, dz, gw int32
	var gx, j0, j1, gy, gz, gA, j2, j3, dA, ct, gB, j4, dB, gC, cu, cv int32
	var gD, gE, dC, gF, cw, j5, dD, dE, j6, bx, j7, gG, gH, by, gI, gJ int32
	var dF, gK, cx, j8, j9, gL, gM, gN, gO, ka, bz, kb, gP, gQ, bA, kc int32
	var kd, ke, bB, bC, c, d, e, f, g, h, i, T, ax, U, cy, gR int64
	var V, ay, gS, W, az, G, X, cz, aA, cA, gT, Y, aB, gU, Z, aC int64
	var H, aD, aa, aE, ab, aF, I, aG, ac, aH, ad, aI, J, aJ, kf, kg int64
	var bD, bE, j, k, l, n, o, p, q, ae, aK, af, cB, gV, ag, aL int64
	var gW, ah, aM, K, ai, cC, aN, cD, gX, aj, aO, gY, ak, aP, L, aQ int64
	var al, aR, am, aS, N, aT, an, aU, ao, aV, O, aW, kh, ki, bh, dG int64
	var gZ, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx int64
	var ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, bi, dH, g0, kK int64
	var g1, cE, kL, kM, kN, kO, bj, dI, g2, kP, kQ, kR, kS, kT, kU, kV int64
	var kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7, k8, k9, la, lb int64
	var lc, ld, le, lf, lg, lh, li, lj, lk, g3, ll, lm, ln, lo, bk, dJ int64
	var g4, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, lD int64
	var lE, lF, dK, lG, g5, g6, cF, lH, lI, lJ, lK, lL, lM, lN, lO, lP int64
	var dL, dM, g7, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ int64
	_, _, _, _, _, _, _, _, _ = hf, hL, hQ, h2, h6, is, iN, jt, jy
	P = 0
	g8 = m.G0
	b = g8 - 384
	m.G0 = b
	dN = *(*int32)(unsafe.Add(a, _consts[47]))
	if dN != 0 {
		cG = dN
		goto Z
	}
	g9 = Fn8643(m)
	a = m.M
	cG = g9
Z:
	ha = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	hb = *(*int32)(unsafe.Add(a, uint32(cG)))
	dO = *(*int32)(unsafe.Add(a, _consts[48]))
	if dO != 0 {
		aX = dO
		goto aa
	}
	hc = Fn8644(m)
	a = m.M
	aX = hc
aa:
	hd = *(*int32)(unsafe.Add(a, uint32(ha)+12))
	he = m.T0[hd].(func(*base.Module, int32) int32)(m, hb)
	a = m.M
	hf = 0
	kd = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b))) = kd
	ke = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ke
	bB = *(*int64)(unsafe.Add(a, uint32(aX+8)))
	bC = bB ^ base.I64_extend_i32_u(he)
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	i = 8
	T = -6364136223846793006
	ax = (bC<<(uint(c)%64) | bC&d<<(uint(e)%64) | (bC&f<<(uint(g)%64) | bC&h<<(uint(i)%64)) | (int64(uint64(bB)>>(uint(i)%64))&h | int64(uint64(bB)>>(uint(g)%64))&f | (int64(uint64(bB)>>(uint(e)%64))&d | int64(uint64(bB)>>(uint(c)%64))))) * T
	U = 3278503208170049880
	cy = ax<<(uint(c)%64) | ax&d<<(uint(e)%64) | (ax&f<<(uint(g)%64) | ax&h<<(uint(i)%64)) | (int64(uint64(ax)>>(uint(i)%64))&h | int64(uint64(ax)>>(uint(g)%64))&f | (int64(uint64(ax)>>(uint(e)%64))&d | int64(uint64(ax)>>(uint(c)%64)))) ^ bC*U
	gR = *(*int64)(unsafe.Add(a, uint32(aX)+56))
	V = cy ^ gR
	ay = (V<<(uint(c)%64) | V&d<<(uint(e)%64) | (V&f<<(uint(g)%64) | V&h<<(uint(i)%64)) | (int64(uint64(V)>>(uint(i)%64))&h | int64(uint64(V)>>(uint(g)%64))&f | (int64(uint64(V)>>(uint(e)%64))&d | int64(uint64(V)>>(uint(c)%64))))) * T
	gS = *(*int64)(unsafe.Add(a, uint32(aX)+32))
	W = V*U ^ (ay<<(uint(c)%64) | ay&d<<(uint(e)%64) | (ay&f<<(uint(g)%64) | ay&h<<(uint(i)%64)) | (int64(uint64(ay)>>(uint(i)%64))&h | int64(uint64(ay)>>(uint(g)%64))&f | (int64(uint64(ay)>>(uint(e)%64))&d | int64(uint64(ay)>>(uint(c)%64))))) ^ gS
	az = (W<<(uint(c)%64) | W&d<<(uint(e)%64) | (W&f<<(uint(g)%64) | W&h<<(uint(i)%64)) | (int64(uint64(W)>>(uint(i)%64))&h | int64(uint64(W)>>(uint(g)%64))&f | (int64(uint64(W)>>(uint(e)%64))&d | int64(uint64(W)>>(uint(c)%64))))) * T
	G = az<<(uint(c)%64) | az&d<<(uint(e)%64) | (az&f<<(uint(g)%64) | az&h<<(uint(i)%64)) | (int64(uint64(az)>>(uint(i)%64))&h | int64(uint64(az)>>(uint(g)%64))&f | (int64(uint64(az)>>(uint(e)%64))&d | int64(uint64(az)>>(uint(c)%64)))) ^ W*U
	X = *(*int64)(unsafe.Add(a, uint32(aX)))
	cz = X ^ -1
	aA = (G<<(uint(c)%64) | G&d<<(uint(e)%64) | (G&f<<(uint(g)%64) | G&h<<(uint(i)%64)) | (int64(uint64(G)>>(uint(i)%64))&h | int64(uint64(G)>>(uint(g)%64))&f | (int64(uint64(G)>>(uint(e)%64))&d | int64(uint64(G)>>(uint(c)%64))))) * cz
	cA = X<<(uint(c)%64) | X&d<<(uint(e)%64) | (X&f<<(uint(g)%64) | X&h<<(uint(i)%64)) | (int64(uint64(X)>>(uint(i)%64))&h | int64(uint64(X)>>(uint(g)%64))&f | (int64(uint64(X)>>(uint(e)%64))&d | int64(uint64(X)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_rotl(aA<<(uint(c)%64)|aA&d<<(uint(e)%64)|(aA&f<<(uint(g)%64)|aA&h<<(uint(i)%64))|(int64(uint64(aA)>>(uint(i)%64))&h|int64(uint64(aA)>>(uint(g)%64))&f|(int64(uint64(aA)>>(uint(e)%64))&d|int64(uint64(aA)>>(uint(c)%64))))^G*cA, G)
	gT = *(*int64)(unsafe.Add(a, uint32(aX)+48))
	Y = cy ^ gT
	aB = (Y<<(uint(c)%64) | Y&d<<(uint(e)%64) | (Y&f<<(uint(g)%64) | Y&h<<(uint(i)%64)) | (int64(uint64(Y)>>(uint(i)%64))&h | int64(uint64(Y)>>(uint(g)%64))&f | (int64(uint64(Y)>>(uint(e)%64))&d | int64(uint64(Y)>>(uint(c)%64))))) * T
	gU = *(*int64)(unsafe.Add(a, uint32(aX)+40))
	Z = Y*U ^ (aB<<(uint(c)%64) | aB&d<<(uint(e)%64) | (aB&f<<(uint(g)%64) | aB&h<<(uint(i)%64)) | (int64(uint64(aB)>>(uint(i)%64))&h | int64(uint64(aB)>>(uint(g)%64))&f | (int64(uint64(aB)>>(uint(e)%64))&d | int64(uint64(aB)>>(uint(c)%64))))) ^ gU
	aC = (Z<<(uint(c)%64) | Z&d<<(uint(e)%64) | (Z&f<<(uint(g)%64) | Z&h<<(uint(i)%64)) | (int64(uint64(Z)>>(uint(i)%64))&h | int64(uint64(Z)>>(uint(g)%64))&f | (int64(uint64(Z)>>(uint(e)%64))&d | int64(uint64(Z)>>(uint(c)%64))))) * T
	H = aC<<(uint(c)%64) | aC&d<<(uint(e)%64) | (aC&f<<(uint(g)%64) | aC&h<<(uint(i)%64)) | (int64(uint64(aC)>>(uint(i)%64))&h | int64(uint64(aC)>>(uint(g)%64))&f | (int64(uint64(aC)>>(uint(e)%64))&d | int64(uint64(aC)>>(uint(c)%64)))) ^ Z*U
	aD = (H<<(uint(c)%64) | H&d<<(uint(e)%64) | (H&f<<(uint(g)%64) | H&h<<(uint(i)%64)) | (int64(uint64(H)>>(uint(i)%64))&h | int64(uint64(H)>>(uint(g)%64))&f | (int64(uint64(H)>>(uint(e)%64))&d | int64(uint64(H)>>(uint(c)%64))))) * cz
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_rotl(aD<<(uint(c)%64)|aD&d<<(uint(e)%64)|(aD&f<<(uint(g)%64)|aD&h<<(uint(i)%64))|(int64(uint64(aD)>>(uint(i)%64))&h|int64(uint64(aD)>>(uint(g)%64))&f|(int64(uint64(aD)>>(uint(e)%64))&d|int64(uint64(aD)>>(uint(c)%64))))^H*cA, H)
	aa = cy ^ gU
	aE = (aa<<(uint(c)%64) | aa&d<<(uint(e)%64) | (aa&f<<(uint(g)%64) | aa&h<<(uint(i)%64)) | (int64(uint64(aa)>>(uint(i)%64))&h | int64(uint64(aa)>>(uint(g)%64))&f | (int64(uint64(aa)>>(uint(e)%64))&d | int64(uint64(aa)>>(uint(c)%64))))) * T
	ab = gR ^ (aa*U ^ (aE<<(uint(c)%64) | aE&d<<(uint(e)%64) | (aE&f<<(uint(g)%64) | aE&h<<(uint(i)%64)) | (int64(uint64(aE)>>(uint(i)%64))&h | int64(uint64(aE)>>(uint(g)%64))&f | (int64(uint64(aE)>>(uint(e)%64))&d | int64(uint64(aE)>>(uint(c)%64))))))
	aF = (ab<<(uint(c)%64) | ab&d<<(uint(e)%64) | (ab&f<<(uint(g)%64) | ab&h<<(uint(i)%64)) | (int64(uint64(ab)>>(uint(i)%64))&h | int64(uint64(ab)>>(uint(g)%64))&f | (int64(uint64(ab)>>(uint(e)%64))&d | int64(uint64(ab)>>(uint(c)%64))))) * T
	I = aF<<(uint(c)%64) | aF&d<<(uint(e)%64) | (aF&f<<(uint(g)%64) | aF&h<<(uint(i)%64)) | (int64(uint64(aF)>>(uint(i)%64))&h | int64(uint64(aF)>>(uint(g)%64))&f | (int64(uint64(aF)>>(uint(e)%64))&d | int64(uint64(aF)>>(uint(c)%64)))) ^ ab*U
	aG = (I<<(uint(c)%64) | I&d<<(uint(e)%64) | (I&f<<(uint(g)%64) | I&h<<(uint(i)%64)) | (int64(uint64(I)>>(uint(i)%64))&h | int64(uint64(I)>>(uint(g)%64))&f | (int64(uint64(I)>>(uint(e)%64))&d | int64(uint64(I)>>(uint(c)%64))))) * cz
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(aG<<(uint(c)%64)|aG&d<<(uint(e)%64)|(aG&f<<(uint(g)%64)|aG&h<<(uint(i)%64))|(int64(uint64(aG)>>(uint(i)%64))&h|int64(uint64(aG)>>(uint(g)%64))&f|(int64(uint64(aG)>>(uint(e)%64))&d|int64(uint64(aG)>>(uint(c)%64))))^I*cA, I)
	ac = cy ^ gS
	aH = (ac<<(uint(c)%64) | ac&d<<(uint(e)%64) | (ac&f<<(uint(g)%64) | ac&h<<(uint(i)%64)) | (int64(uint64(ac)>>(uint(i)%64))&h | int64(uint64(ac)>>(uint(g)%64))&f | (int64(uint64(ac)>>(uint(e)%64))&d | int64(uint64(ac)>>(uint(c)%64))))) * T
	ad = gT ^ (ac*U ^ (aH<<(uint(c)%64) | aH&d<<(uint(e)%64) | (aH&f<<(uint(g)%64) | aH&h<<(uint(i)%64)) | (int64(uint64(aH)>>(uint(i)%64))&h | int64(uint64(aH)>>(uint(g)%64))&f | (int64(uint64(aH)>>(uint(e)%64))&d | int64(uint64(aH)>>(uint(c)%64))))))
	aI = (ad<<(uint(c)%64) | ad&d<<(uint(e)%64) | (ad&f<<(uint(g)%64) | ad&h<<(uint(i)%64)) | (int64(uint64(ad)>>(uint(i)%64))&h | int64(uint64(ad)>>(uint(g)%64))&f | (int64(uint64(ad)>>(uint(e)%64))&d | int64(uint64(ad)>>(uint(c)%64))))) * T
	J = aI<<(uint(c)%64) | aI&d<<(uint(e)%64) | (aI&f<<(uint(g)%64) | aI&h<<(uint(i)%64)) | (int64(uint64(aI)>>(uint(i)%64))&h | int64(uint64(aI)>>(uint(g)%64))&f | (int64(uint64(aI)>>(uint(e)%64))&d | int64(uint64(aI)>>(uint(c)%64)))) ^ ad*U
	aJ = (J<<(uint(c)%64) | J&d<<(uint(e)%64) | (J&f<<(uint(g)%64) | J&h<<(uint(i)%64)) | (int64(uint64(J)>>(uint(i)%64))&h | int64(uint64(J)>>(uint(g)%64))&f | (int64(uint64(J)>>(uint(e)%64))&d | int64(uint64(J)>>(uint(c)%64))))) * cz
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_rotl(aJ<<(uint(c)%64)|aJ&d<<(uint(e)%64)|(aJ&f<<(uint(g)%64)|aJ&h<<(uint(i)%64))|(int64(uint64(aJ)>>(uint(i)%64))&h|int64(uint64(aJ)>>(uint(g)%64))&f|(int64(uint64(aJ)>>(uint(e)%64))&d|int64(uint64(aJ)>>(uint(c)%64))))^J*cA, J)
	dP = *(*int32)(unsafe.Add(a, _consts[47]))
	if dP != 0 {
		cH = dP
		goto ab
	}
	hg = Fn8643(m)
	a = m.M
	cH = hg
ab:
	hh = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(cH)))
	dQ = *(*int32)(unsafe.Add(a, _consts[48]))
	if dQ != 0 {
		aY = dQ
		goto ac
	}
	hj = Fn8644(m)
	a = m.M
	aY = hj
ac:
	hk = *(*int32)(unsafe.Add(a, uint32(hh)+12))
	hl = m.T0[hk].(func(*base.Module, int32) int32)(m, hi)
	a = m.M
	hm = 0
	kf = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = kf
	kg = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = kg
	bD = *(*int64)(unsafe.Add(a, uint32(aY+8)))
	bE = bD ^ base.I64_extend_i32_u(hl)
	j = 56
	k = 65280
	l = 40
	n = 16711680
	o = 24
	p = 4278190080
	q = 8
	ae = -6364136223846793006
	aK = (bE<<(uint(j)%64) | bE&k<<(uint(l)%64) | (bE&n<<(uint(o)%64) | bE&p<<(uint(q)%64)) | (int64(uint64(bD)>>(uint(q)%64))&p | int64(uint64(bD)>>(uint(o)%64))&n | (int64(uint64(bD)>>(uint(l)%64))&k | int64(uint64(bD)>>(uint(j)%64))))) * ae
	af = 3278503208170049880
	cB = aK<<(uint(j)%64) | aK&k<<(uint(l)%64) | (aK&n<<(uint(o)%64) | aK&p<<(uint(q)%64)) | (int64(uint64(aK)>>(uint(q)%64))&p | int64(uint64(aK)>>(uint(o)%64))&n | (int64(uint64(aK)>>(uint(l)%64))&k | int64(uint64(aK)>>(uint(j)%64)))) ^ bE*af
	gV = *(*int64)(unsafe.Add(a, uint32(aY)+56))
	ag = cB ^ gV
	aL = (ag<<(uint(j)%64) | ag&k<<(uint(l)%64) | (ag&n<<(uint(o)%64) | ag&p<<(uint(q)%64)) | (int64(uint64(ag)>>(uint(q)%64))&p | int64(uint64(ag)>>(uint(o)%64))&n | (int64(uint64(ag)>>(uint(l)%64))&k | int64(uint64(ag)>>(uint(j)%64))))) * ae
	gW = *(*int64)(unsafe.Add(a, uint32(aY)+32))
	ah = ag*af ^ (aL<<(uint(j)%64) | aL&k<<(uint(l)%64) | (aL&n<<(uint(o)%64) | aL&p<<(uint(q)%64)) | (int64(uint64(aL)>>(uint(q)%64))&p | int64(uint64(aL)>>(uint(o)%64))&n | (int64(uint64(aL)>>(uint(l)%64))&k | int64(uint64(aL)>>(uint(j)%64))))) ^ gW
	aM = (ah<<(uint(j)%64) | ah&k<<(uint(l)%64) | (ah&n<<(uint(o)%64) | ah&p<<(uint(q)%64)) | (int64(uint64(ah)>>(uint(q)%64))&p | int64(uint64(ah)>>(uint(o)%64))&n | (int64(uint64(ah)>>(uint(l)%64))&k | int64(uint64(ah)>>(uint(j)%64))))) * ae
	K = aM<<(uint(j)%64) | aM&k<<(uint(l)%64) | (aM&n<<(uint(o)%64) | aM&p<<(uint(q)%64)) | (int64(uint64(aM)>>(uint(q)%64))&p | int64(uint64(aM)>>(uint(o)%64))&n | (int64(uint64(aM)>>(uint(l)%64))&k | int64(uint64(aM)>>(uint(j)%64)))) ^ ah*af
	ai = *(*int64)(unsafe.Add(a, uint32(aY)))
	cC = ai ^ -1
	aN = (K<<(uint(j)%64) | K&k<<(uint(l)%64) | (K&n<<(uint(o)%64) | K&p<<(uint(q)%64)) | (int64(uint64(K)>>(uint(q)%64))&p | int64(uint64(K)>>(uint(o)%64))&n | (int64(uint64(K)>>(uint(l)%64))&k | int64(uint64(K)>>(uint(j)%64))))) * cC
	cD = ai<<(uint(j)%64) | ai&k<<(uint(l)%64) | (ai&n<<(uint(o)%64) | ai&p<<(uint(q)%64)) | (int64(uint64(ai)>>(uint(q)%64))&p | int64(uint64(ai)>>(uint(o)%64))&n | (int64(uint64(ai)>>(uint(l)%64))&k | int64(uint64(ai)>>(uint(j)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_rotl(aN<<(uint(j)%64)|aN&k<<(uint(l)%64)|(aN&n<<(uint(o)%64)|aN&p<<(uint(q)%64))|(int64(uint64(aN)>>(uint(q)%64))&p|int64(uint64(aN)>>(uint(o)%64))&n|(int64(uint64(aN)>>(uint(l)%64))&k|int64(uint64(aN)>>(uint(j)%64))))^K*cD, K)
	gX = *(*int64)(unsafe.Add(a, uint32(aY)+48))
	aj = cB ^ gX
	aO = (aj<<(uint(j)%64) | aj&k<<(uint(l)%64) | (aj&n<<(uint(o)%64) | aj&p<<(uint(q)%64)) | (int64(uint64(aj)>>(uint(q)%64))&p | int64(uint64(aj)>>(uint(o)%64))&n | (int64(uint64(aj)>>(uint(l)%64))&k | int64(uint64(aj)>>(uint(j)%64))))) * ae
	gY = *(*int64)(unsafe.Add(a, uint32(aY)+40))
	ak = aj*af ^ (aO<<(uint(j)%64) | aO&k<<(uint(l)%64) | (aO&n<<(uint(o)%64) | aO&p<<(uint(q)%64)) | (int64(uint64(aO)>>(uint(q)%64))&p | int64(uint64(aO)>>(uint(o)%64))&n | (int64(uint64(aO)>>(uint(l)%64))&k | int64(uint64(aO)>>(uint(j)%64))))) ^ gY
	aP = (ak<<(uint(j)%64) | ak&k<<(uint(l)%64) | (ak&n<<(uint(o)%64) | ak&p<<(uint(q)%64)) | (int64(uint64(ak)>>(uint(q)%64))&p | int64(uint64(ak)>>(uint(o)%64))&n | (int64(uint64(ak)>>(uint(l)%64))&k | int64(uint64(ak)>>(uint(j)%64))))) * ae
	L = aP<<(uint(j)%64) | aP&k<<(uint(l)%64) | (aP&n<<(uint(o)%64) | aP&p<<(uint(q)%64)) | (int64(uint64(aP)>>(uint(q)%64))&p | int64(uint64(aP)>>(uint(o)%64))&n | (int64(uint64(aP)>>(uint(l)%64))&k | int64(uint64(aP)>>(uint(j)%64)))) ^ ak*af
	aQ = (L<<(uint(j)%64) | L&k<<(uint(l)%64) | (L&n<<(uint(o)%64) | L&p<<(uint(q)%64)) | (int64(uint64(L)>>(uint(q)%64))&p | int64(uint64(L)>>(uint(o)%64))&n | (int64(uint64(L)>>(uint(l)%64))&k | int64(uint64(L)>>(uint(j)%64))))) * cC
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_rotl(aQ<<(uint(j)%64)|aQ&k<<(uint(l)%64)|(aQ&n<<(uint(o)%64)|aQ&p<<(uint(q)%64))|(int64(uint64(aQ)>>(uint(q)%64))&p|int64(uint64(aQ)>>(uint(o)%64))&n|(int64(uint64(aQ)>>(uint(l)%64))&k|int64(uint64(aQ)>>(uint(j)%64))))^L*cD, L)
	al = cB ^ gY
	aR = (al<<(uint(j)%64) | al&k<<(uint(l)%64) | (al&n<<(uint(o)%64) | al&p<<(uint(q)%64)) | (int64(uint64(al)>>(uint(q)%64))&p | int64(uint64(al)>>(uint(o)%64))&n | (int64(uint64(al)>>(uint(l)%64))&k | int64(uint64(al)>>(uint(j)%64))))) * ae
	am = gV ^ (al*af ^ (aR<<(uint(j)%64) | aR&k<<(uint(l)%64) | (aR&n<<(uint(o)%64) | aR&p<<(uint(q)%64)) | (int64(uint64(aR)>>(uint(q)%64))&p | int64(uint64(aR)>>(uint(o)%64))&n | (int64(uint64(aR)>>(uint(l)%64))&k | int64(uint64(aR)>>(uint(j)%64))))))
	aS = (am<<(uint(j)%64) | am&k<<(uint(l)%64) | (am&n<<(uint(o)%64) | am&p<<(uint(q)%64)) | (int64(uint64(am)>>(uint(q)%64))&p | int64(uint64(am)>>(uint(o)%64))&n | (int64(uint64(am)>>(uint(l)%64))&k | int64(uint64(am)>>(uint(j)%64))))) * ae
	N = aS<<(uint(j)%64) | aS&k<<(uint(l)%64) | (aS&n<<(uint(o)%64) | aS&p<<(uint(q)%64)) | (int64(uint64(aS)>>(uint(q)%64))&p | int64(uint64(aS)>>(uint(o)%64))&n | (int64(uint64(aS)>>(uint(l)%64))&k | int64(uint64(aS)>>(uint(j)%64)))) ^ am*af
	aT = (N<<(uint(j)%64) | N&k<<(uint(l)%64) | (N&n<<(uint(o)%64) | N&p<<(uint(q)%64)) | (int64(uint64(N)>>(uint(q)%64))&p | int64(uint64(N)>>(uint(o)%64))&n | (int64(uint64(N)>>(uint(l)%64))&k | int64(uint64(N)>>(uint(j)%64))))) * cC
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_rotl(aT<<(uint(j)%64)|aT&k<<(uint(l)%64)|(aT&n<<(uint(o)%64)|aT&p<<(uint(q)%64))|(int64(uint64(aT)>>(uint(q)%64))&p|int64(uint64(aT)>>(uint(o)%64))&n|(int64(uint64(aT)>>(uint(l)%64))&k|int64(uint64(aT)>>(uint(j)%64))))^N*cD, N)
	an = cB ^ gW
	aU = (an<<(uint(j)%64) | an&k<<(uint(l)%64) | (an&n<<(uint(o)%64) | an&p<<(uint(q)%64)) | (int64(uint64(an)>>(uint(q)%64))&p | int64(uint64(an)>>(uint(o)%64))&n | (int64(uint64(an)>>(uint(l)%64))&k | int64(uint64(an)>>(uint(j)%64))))) * ae
	ao = gX ^ (an*af ^ (aU<<(uint(j)%64) | aU&k<<(uint(l)%64) | (aU&n<<(uint(o)%64) | aU&p<<(uint(q)%64)) | (int64(uint64(aU)>>(uint(q)%64))&p | int64(uint64(aU)>>(uint(o)%64))&n | (int64(uint64(aU)>>(uint(l)%64))&k | int64(uint64(aU)>>(uint(j)%64))))))
	aV = (ao<<(uint(j)%64) | ao&k<<(uint(l)%64) | (ao&n<<(uint(o)%64) | ao&p<<(uint(q)%64)) | (int64(uint64(ao)>>(uint(q)%64))&p | int64(uint64(ao)>>(uint(o)%64))&n | (int64(uint64(ao)>>(uint(l)%64))&k | int64(uint64(ao)>>(uint(j)%64))))) * ae
	O = aV<<(uint(j)%64) | aV&k<<(uint(l)%64) | (aV&n<<(uint(o)%64) | aV&p<<(uint(q)%64)) | (int64(uint64(aV)>>(uint(q)%64))&p | int64(uint64(aV)>>(uint(o)%64))&n | (int64(uint64(aV)>>(uint(l)%64))&k | int64(uint64(aV)>>(uint(j)%64)))) ^ ao*af
	aW = (O<<(uint(j)%64) | O&k<<(uint(l)%64) | (O&n<<(uint(o)%64) | O&p<<(uint(q)%64)) | (int64(uint64(O)>>(uint(q)%64))&p | int64(uint64(O)>>(uint(o)%64))&n | (int64(uint64(O)>>(uint(l)%64))&k | int64(uint64(O)>>(uint(j)%64))))) * cC
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_rotl(aW<<(uint(j)%64)|aW&k<<(uint(l)%64)|(aW&n<<(uint(o)%64)|aW&p<<(uint(q)%64))|(int64(uint64(aW)>>(uint(q)%64))&p|int64(uint64(aW)>>(uint(o)%64))&n|(int64(uint64(aW)>>(uint(l)%64))&k|int64(uint64(aW)>>(uint(j)%64))))^O*cD, O)
	bF = *(*int32)(unsafe.Add(a, _consts[3]))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[40])))
	if bG == hm {
		goto ad
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[40]))) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[41]))) = ho + -1
	Fn2197(m, bG)
	a = m.M
	ap = bG
ae:
	dS = 0
	dT = *(*int32)(unsafe.Add(a, _consts[3]))
	dU = *(*int32)(unsafe.Add(a, uint32(dT+3836)))
	dV = dU + 4
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	cI = ap + -8
	*(*int32)(unsafe.Add(a, uint32(dW))) = cI
	dX = ap + -4
	hp = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dW | hp&3
	*(*int32)(unsafe.Add(a, uint32(ap+28))) = dS
	*(*int32)(unsafe.Add(a, uint32(ap+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(ap+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(ap+8))) = dS
	dY = dT + 3824
	hq = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = hq + 1
	*(*int32)(unsafe.Add(a, uint32(cI))) = dU
	*(*int32)(unsafe.Add(a, uint32(dV))) = cI
	u = ap
af:
	if u == 0 {
		goto ag
	}
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 17179869184
	bH = *(*int32)(unsafe.Add(a, _consts[3]))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[40])))
	if bI == dZ {
		goto ah
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[40]))) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[41]))) = hs + -1
	Fn2197(m, bI)
	a = m.M
	aq = bI
ai:
	d1 = 0
	d2 = *(*int32)(unsafe.Add(a, _consts[3]))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2+3836)))
	d4 = d3 + 4
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	cJ = aq + -8
	*(*int32)(unsafe.Add(a, uint32(d5))) = cJ
	d6 = aq + -4
	ht = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d5 | ht&3
	*(*int32)(unsafe.Add(a, uint32(aq+28))) = d1
	*(*int32)(unsafe.Add(a, uint32(aq+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(aq+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(aq+8))) = d1
	d7 = d2 + 3824
	hu = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = hu + 1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = d3
	*(*int32)(unsafe.Add(a, uint32(d4))) = cJ
	t = aq
aj:
	if t == 0 {
		goto ak
	}
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = 17179869184
	kh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ki
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	hv = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if d9 != hv {
		goto al
	}
	ea = 0
	gr = d8
	dw = ea
	cp = ea
	dx = P
	gs = P
	gt = P
am:
	cq = b + 120
	gu = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	if gu == dy {
		goto an
	}
	cr = dy
	gv = int32(uint32(gu-dy) >> 3)
ao:
	cs = *(*int32)(unsafe.Add(a, uint32(cr+4)))
	dz = *(*int32)(unsafe.Add(a, uint32(cr)))
	gw = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < gw {
		goto w
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = gx
	if gx != 0 {
		goto w
	}
	Fn2144(m, dz)
	a = m.M
w:
	j0 = 0
	j1 = *(*int32)(unsafe.Add(a, _consts[51]))
	if j0 < j1 {
		goto ap
	}
	Fn8601(m, cs)
	a = m.M
m:
	gA = gv + -1
	if gA != 0 {
		cr = cr + 8
		gv = gA
		goto ao
	}
an:
	j2 = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	if j2 == 0 {
		goto aq
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(cq)))
	Fn12725(m, j3)
	a = m.M
aq:
	if cp == 1 {
		dA = cp
		goto x
	}
	if dw == 1 {
		dA = cp
		goto x
	}
	dA = 2
x:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(b)))
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if j4 != 0 {
		goto ar
	}
	dB = 0
	if ct != 0 {
		goto as
	}
	cu = dB
n:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+52))
	gD = *(*int32)(unsafe.Add(a, uint32(b)+48))
	gE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if gE != 0 {
		goto at
	}
	dC = 0
	if cv == dC {
		goto y
	}
	gF = cv << 4
	if gF+cv == -25 {
		goto y
	}
	Fn12726(m, gD-gF+-16)
	a = m.M
	dD = dC
	dE = dx
z:
	j6 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if j6 == 0 {
		goto au
	}
	by = u
e:
	dL = *(*int64)(unsafe.Add(a, uint32(b)+100))
	gI = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if gr == 0 {
		goto av
	}
	gO = gI
	g7 = dL
aw:
	ka = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if ka == 0 {
		goto ax
	}
	bA = t
f:
	kc = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = kc
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = lQ
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ct
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cu
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = gt
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dw
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gs
	*(*int32)(unsafe.Add(a, uint32(l0))) = dA
	lR = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = lV
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = gE
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = dE
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = cv
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = dD
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = bA
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = by
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = g7
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = gO
	lW = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = lZ
o:
	m.G0 = b + 384
	return
g:
	ck = b + 120
	fV = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	if fV == dl {
		goto ay
	}
	cl = dl
	fW = int32(uint32(fV-dl) >> 3)
az:
	cm = *(*int32)(unsafe.Add(a, uint32(cl+4)))
	dm = *(*int32)(unsafe.Add(a, uint32(cl)))
	fX = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < fX {
		goto A
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = fY
	if fY != 0 {
		goto A
	}
	Fn2144(m, dm)
	a = m.M
A:
	jM = 0
	jN = *(*int32)(unsafe.Add(a, _consts[51]))
	if jM < jN {
		goto aA
	}
	Fn8601(m, cm)
	a = m.M
p:
	f1 = fW + -1
	if f1 != 0 {
		cl = cl + 8
		fW = f1
		goto az
	}
ay:
	jO = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	if jO == 0 {
		goto aB
	}
	jP = *(*int32)(unsafe.Add(a, uint32(ck)))
	Fn12725(m, jP)
	a = m.M
aB:
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if f3 == 0 {
		goto aC
	}
	dn = f2
	f4 = f3
aD:
	cn = *(*int32)(unsafe.Add(a, uint32(dn)))
	jQ = 0
	jR = *(*int32)(unsafe.Add(a, _consts[51]))
	if jQ < jR {
		goto aE
	}
	Fn8601(m, cn)
	a = m.M
q:
	f7 = f4 + -1
	if f7 != 0 {
		dn = dn + 4
		f4 = f7
		goto aD
	}
aC:
	jS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if jS != 0 {
		Fn12726(m, f2)
		a = m.M
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < f8 {
		goto B
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = f9
	if f9 != 0 {
		goto B
	}
	Fn2144(m, t)
	a = m.M
B:
	if Q == 0 {
		goto aF
	}
	do = R
	ga = Q
aG:
	co = *(*int32)(unsafe.Add(a, uint32(do)))
	jT = 0
	jU = *(*int32)(unsafe.Add(a, _consts[51]))
	if jT < jU {
		goto aH
	}
	Fn8601(m, co)
	a = m.M
r:
	gd = ga + -1
	if gd != 0 {
		do = do + 8
		ga = gd
		goto aG
	}
aF:
	jV = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if jV != 0 {
		Fn12726(m, R)
		a = m.M
	}
	ge = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ge {
		goto C
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gf
	if gf != 0 {
		goto C
	}
	Fn2144(m, u)
	a = m.M
C:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dp == 0 {
		goto aI
	}
	gg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if gg == 0 {
		goto aJ
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	lF = *(*int64)(unsafe.Add(a, uint32(dq)))
	dr = dq + 8
	ds = dq
	gh = gg
	dK = (lF ^ -1) & -9187201950435737472
aK:
	if dK != 0 {
		gl = dr
		du = ds
		cF = dK
		goto aL
	}
	dt = dr
	gi = ds
aM:
	gj = dt + 8
	gk = gi + -128
	lG = *(*int64)(unsafe.Add(a, uint32(dt)))
	g5 = -9187201950435737472
	g6 = lG & g5
	if g6 == g5 {
		dt = gj
		gi = gk
		goto aM
	}
	gl = gj
	du = gk
	cF = g6 ^ -9187201950435737472
aL:
	gm = du - base.I32_wrap_i64(base.I64_ctz(cF))<<1&240
	jW = *(*int32)(unsafe.Add(a, uint32(gm+-16)))
	if jW != 0 {
		jX = *(*int32)(unsafe.Add(a, uint32(gm+-12)))
		Fn12726(m, jX)
		a = m.M
	}
	gn = gh + -1
	if gn != 0 {
		dr = gl
		ds = du
		gh = gn
		dK = (cF + -1) & cF
		goto aK
	}
aJ:
	gp = dp << 4
	if gp+dp != -25 {
		jY = *(*int32)(unsafe.Add(a, uint32(b)+48))
		Fn12726(m, jY-gp+-16)
		a = m.M
	}
aI:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dv == 0 {
		goto o
	}
	gq = dv << 4
	if gq+dv == -25 {
		goto o
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn12726(m, jZ-gq+-16)
	a = m.M
	goto o
b:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+140))
	fT = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < fT {
		goto g
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = fU
	if fU != 0 {
		goto g
	}
	Fn2144(m, dk)
	a = m.M
	goto g
ag:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	dR = Fn4220(m, 20190240)
	a = m.M
	if dR != 0 {
		ap = dR
		goto ae
	}
	Fn1777(m, 20193444)
	a = m.M
	u = 0
	goto af
ak:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	d0 = Fn4220(m, 20190240)
	a = m.M
	if d0 != 0 {
		aq = d0
		goto ai
	}
	Fn1777(m, 20193444)
	a = m.M
	t = 0
	goto aj
al:
	r = b + 336
	cK = 0
	bJ = d9
	Q = cK
	cL = cK
	cM = cK
	R = 4
	bK = P
	cN = P
	cO = P
	aZ = P
	a0 = P
	a1 = P
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bJ + 8
	hw = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	hx = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hx
	A = *(*int32)(unsafe.Add(a, uint32(b)+116))
	hy = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if A != hy {
		goto D
	}
	bL = b + 108
	hz = m.G0
	a2 = hz - 16
	m.G0 = a2
	cP = 4
	eb = *(*int32)(unsafe.Add(a, uint32(bL)))
	hA = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	ec = eb << 1
	if uint32(cP) < uint32(ec) {
		goto aO
	}
	cQ = cP
aP:
	ed = 4
	Fn11412(m, a2+cP, eb, hA, cQ, ed, ed)
	a = m.M
	hB = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if hB != 1 {
		goto aQ
	}
	hC = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	hD = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	Fn8633(m, hC, hD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	hF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(hF+A<<2))) = hw
	ee = 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = A + ee
	hG = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn10073(m, b+288, hG, ee)
	a = m.M
	hH = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if hH != -1 {
		goto aR
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+292)))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bh = base.I64_extend_i32_u(A)
	if 1024 < uint64(bh) {
		goto aS
	}
	B = base.I32_wrap_i64(bh)<<4 + 20252432
h:
	if B == 0 {
		goto aT
	}
	cU = *(*int32)(unsafe.Add(a, uint32(t+4)))
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(cU+87))))
	if hM&32 != 0 {
		goto aU
	}
	if cU == 20193232 {
		goto aV
	}
	hN = Fn2627(m, cU, 20193232)
	a = m.M
	if hN == 0 {
		goto aW
	}
aV:
	hO = *(*int32)(unsafe.Add(a, _consts[37]))
	Fn4116(m, hO, 16792923)
	a = m.M
	bm = -1
E:
	hQ = base.B2i32(-1 < bm)
	if -1 < bm {
		es = bK
		goto aX
	}
	hR = 0
	hS = *(*int32)(unsafe.Add(a, _consts[0]))
	ek = hS + 88
	bQ = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = hR
	if bQ == 0 {
		goto aY
	}
	el = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	hT = *(*int32)(unsafe.Add(a, _consts[52]))
	if hT == 2 {
		goto aZ
	}
	hU = 0
	hV = m.G0
	a5 = hV - 16
	m.G0 = a5
	em = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = hU
	en = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = en
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = em
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = b + 383
	hW = *(*int32)(unsafe.Add(a, _consts[52]))
	if hW != 2 {
		goto a0
	}
	Fn4273(m, en)
	a = m.M
	hX = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = em
	hY = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if hY == hX {
		goto F
	}
	Fn8563(m)
	a = m.M
F:
	m.G0 = a5 + 16
aZ:
	hZ = *(*int32)(unsafe.Add(a, _consts[54]))
	if el == hZ {
		goto a1
	}
	eo = 0
	h0 = m.G0
	ep = 48
	v = h0 - ep
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = bQ
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+8)) = uint8(eo)
	*(*uint8)(unsafe.Add(a, uint32(v)+36)) = uint8(eo)
	h1 = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+47)) = uint8(h1)
	Fn11411(m, v+36, v+47)
	a = m.M
	kj = *(*int64)(unsafe.Add(a, uint32(v)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = km
	m.G0 = v + ep
	kn = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = kq
	er = el
a2:
	kr = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ku
	es = er
aX:
	et = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < et {
		goto G
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eu
	if eu != 0 {
		goto G
	}
	Fn2144(m, B)
	a = m.M
G:
	if -1 < bm {
		goto a3
	}
	kv = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ky
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto b
aO:
	cQ = ec
	goto aP
aQ:
	hE = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	*(*int32)(unsafe.Add(a, uint32(bL))) = cQ
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = hE
	m.G0 = a2 + 16
	goto D
H:
	s = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ez = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if ez == 20189268 {
		goto a4
	}
	if ez == 20225472 {
		goto a5
	}
	bn = *(*int32)(unsafe.Add(a, _consts[55]))
	if 1073741823 < bn {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = bn + 1
	if bn == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = bn
	if bn != 0 {
		goto s
	}
	Fn2144(m, 20225472)
	a = m.M
s:
	C = Fn12723(m, 72)
	a = m.M
	if C == 0 {
		goto a6
	}
	eA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eA {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = eA + 1
a7:
	h2 = 0
	kz = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(r))) = kz
	kA = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = kA
	kB = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = kB
	kC = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = kC
	kD = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = kD
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = s
	eB = -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eB
	kE = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(C)+32)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(C)+40)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(C)+48)) = kJ
	*(*int32)(unsafe.Add(a, uint32(C)+56)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 4294967296
	Fn9637(m, b+144)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bi = base.I64_extend_i32_u(A)
	if 1024 < uint64(bi) {
		goto a8
	}
	D = base.I32_wrap_i64(bi)<<4 + 20252432
i:
	if D != 0 {
		goto a9
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	Fn9637(m, b+288)
	a = m.M
	cV = cL
	cW = cM
	cX = bK
	cY = cN
	cZ = cO
	goto H
a1:
	Fn8570(m, bQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	if 1073741823 < uint64(bh) {
		goto ba
	}
	hI = 0
	bN = *(*int32)(unsafe.Add(a, _consts[3]))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[32])))
	if bO == hI {
		goto bb
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[32]))) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[33]))) = hK + -1
	Fn2197(m, bO)
	a = m.M
	bP = bO
bc:
	*(*int32)(unsafe.Add(a, uint32(bP+12))) = base.I32_wrap_i64(bh)
	eg = 8
	*(*int32)(unsafe.Add(a, uint32(bP+eg))) = eg
	B = bP
	goto h
ba:
	if uint64(bh) < 1152921504606846976 {
		goto bd
	}
	eh = 3
be:
	cS = Fn1646(m, eh)
	a = m.M
	if cS != 0 {
		goto bf
	}
	B = 0
	goto h
bb:
	bl = Fn2372(m, 16)
	a = m.M
	if bl == 0 {
		hL = Fn4137(m)
		a = m.M
		B = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(bl+4))) = 20189268
	ef = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < ef {
		goto bg
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = ef + 1
bg:
	Fn2197(m, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl+8))) = 1
	bP = bl
	goto bc
bf:
	dG = bh
	cT = cS + 12
bh:
	*(*int32)(unsafe.Add(a, uint32(cT))) = base.I32_wrap_i64(dG) & 1073741823
	gZ = int64(uint64(dG) >> 30)
	if gZ != 0 {
		dG = gZ
		cT = cT + 4
		goto bh
	}
	B = cS
	goto h
bd:
	eh = 2
	goto be
aU:
	ei = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < ei {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = ei + 1
bi:
	ej = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ej {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ej + 1
bj:
	hP = Fn1792(m, t, cR, B)
	a = m.M
	bm = hP
	goto E
aW:
	Fn4147(m, 16960634, 2799)
	a = m.M
	bm = -1
	goto E
aY:
	a6 = b + 144
	bR = Fn12722(m, 8)
	a = m.M
	if bR != 0 {
		goto bk
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	Fn11406(m, a5+4)
	a = m.M
	goto F
bl:
	er = bK
	goto a2
bk:
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(bR))) = 19765396
	eq = 0
	*(*uint8)(unsafe.Add(a, uint32(a6)+28)) = uint8(eq)
	*(*int32)(unsafe.Add(a, uint32(a6)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(a6)+20)) = bR
	*(*int32)(unsafe.Add(a, uint32(a6)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(a6)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(eq)
	goto bl
a3:
	if bM != 0 {
		goto bm
	}
	ev = cM
bn:
	if bM != 0 {
		goto bo
	}
	ew = cN
bp:
	if bM != 0 {
		goto bq
	}
	ex = 1
br:
	if bM != 0 {
		goto bs
	}
	ey = A
bt:
	cV = ex
	cW = ev
	cX = es
	cY = ew
	cZ = ey
	goto H
bm:
	ev = 1
	goto bn
bo:
	ew = A
	goto bp
bq:
	ex = cL
	goto br
bs:
	ey = cO
	goto bt
j:
	fS = *(*int32)(unsafe.Add(a, uint32(b)+124))
	jL = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if fS == jL {
		gr = bw
		dw = cV
		cp = cW
		dx = cX
		gs = cY
		gt = cZ
		goto am
	}
	bJ = fS
	Q = bw
	cL = cV
	cM = cW
	R = cg
	bK = cX
	cN = cY
	cO = cZ
	aZ = ch
	a0 = ci
	a1 = cj
	goto aN
a:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+140))
	fQ = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < fQ {
		bw = as
		cg = at
		ch = au
		ci = av
		cj = aw
		goto j
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = fR
	if fR != 0 {
		bw = as
		cg = at
		ch = au
		ci = av
		cj = aw
		goto j
	}
	Fn2144(m, dj)
	a = m.M
	bw = as
	cg = at
	ch = au
	ci = av
	cj = aw
	goto j
bu:
	Fn8570(m, ce)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	Fn8570(m, b4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	Fn8570(m, b2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
by:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	Fn8571(m, 1, ar)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn10078(m, b, cE, A)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bk = base.I64_extend_i32_u(A)
	if 1024 < uint64(bk) {
		goto bB
	}
	F = base.I32_wrap_i64(bk)<<4 + 20252432
k:
	if F == 0 {
		goto bv
	}
	di = *(*int32)(unsafe.Add(a, uint32(t+4)))
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(di+87))))
	if ju&32 != 0 {
		goto bC
	}
	if di == 20193232 {
		goto bD
	}
	jv = Fn2627(m, di, 20193232)
	a = m.M
	if jv == 0 {
		goto bE
	}
bD:
	jw = *(*int32)(unsafe.Add(a, _consts[37]))
	Fn4116(m, jw, 16792923)
	a = m.M
	bv = -1
J:
	jy = base.B2i32(-1 < bv)
	if -1 < bv {
		goto bF
	}
	jz = 0
	jA = *(*int32)(unsafe.Add(a, _consts[0]))
	fI = jA + 88
	ce = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = jz
	if ce == 0 {
		goto bG
	}
	jB = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	jC = *(*int32)(unsafe.Add(a, _consts[52]))
	if jC == 2 {
		goto bH
	}
	jD = 0
	jE = m.G0
	bf = jE - 16
	m.G0 = bf
	fJ = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = jD
	fK = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = fK
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = fJ
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = b + 383
	jF = *(*int32)(unsafe.Add(a, _consts[52]))
	if jF != 2 {
		goto bI
	}
	Fn4273(m, fK)
	a = m.M
	jG = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = fJ
	jH = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if jH == jG {
		goto K
	}
	Fn8563(m)
	a = m.M
K:
	m.G0 = bf + 16
bH:
	jI = *(*int32)(unsafe.Add(a, _consts[54]))
	if jB == jI {
		goto bu
	}
	fL = 0
	jJ = m.G0
	fM = 48
	z = jJ - fM
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = ce
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+8)) = uint8(fL)
	*(*uint8)(unsafe.Add(a, uint32(z)+36)) = uint8(fL)
	jK = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+47)) = uint8(jK)
	Fn11411(m, z+36, z+47)
	a = m.M
	lp = *(*int64)(unsafe.Add(a, uint32(z)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = ls
	m.G0 = z + fM
	lt = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = lw
bJ:
	lx = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = lA
bF:
	fO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fO {
		goto L
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fP
	if fP != 0 {
		goto L
	}
	Fn2144(m, F)
	a = m.M
L:
	if -1 < bv {
		as = Q
		at = R
		au = aZ
		av = a0
		aw = a1
		goto a
	}
	lB = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lE
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto b
bK:
	fu = 0
	je = m.G0
	fv = 48
	y = je - fv
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = bV
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+8)) = uint8(fu)
	*(*uint8)(unsafe.Add(a, uint32(y)+36)) = uint8(fu)
	jf = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+47)) = uint8(jf)
	Fn11411(m, y+36, y+47)
	a = m.M
	ld = *(*int64)(unsafe.Add(a, uint32(y)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = lg
	m.G0 = y + fv
	jg = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if jg == 0 {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+360))
	de = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if de == 0 {
		goto bL
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bd)))
	if fw == 0 {
		goto bM
	}
	m.T0[fw].(func(*base.Module, int32))(m, de)
	a = m.M
bM:
	jh = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if jh != 0 {
		Fn12726(m, de)
		a = m.M
	}
c:
	bs = b + 328
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	jk = m.G0
	be = jk - 48
	m.G0 = be
	bt = Fn1650(m, base.I64_extend_i32_u(A))
	a = m.M
	if bt == 0 {
		goto bN
	}
	jl = Fn1807(m, u, b8, bt)
	a = m.M
	if -1 < jl {
		g3 = 0
		goto bO
	}
	b9 = Fn4125(m)
	a = m.M
	if b9 == 0 {
		goto bP
	}
	jm = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	jn = *(*int32)(unsafe.Add(a, _consts[52]))
	if jn == 2 {
		goto bQ
	}
	Fn8564(m, be+47)
	a = m.M
bQ:
	jo = *(*int32)(unsafe.Add(a, _consts[54]))
	if jm == jo {
		goto bR
	}
	Fn8565(m, be+8, b9)
	a = m.M
bS:
	ca = be + 8
	lh = *(*int64)(unsafe.Add(a, uint32(ca)+24))
	*(*int64)(unsafe.Add(a, uint32(bs)+32)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(ca)+16))
	*(*int64)(unsafe.Add(a, uint32(bs)+24)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(ca)+8))
	*(*int64)(unsafe.Add(a, uint32(bs)+16)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(ca)))
	*(*int64)(unsafe.Add(a, uint32(bs)+8)) = lk
	g3 = 1
bO:
	*(*int64)(unsafe.Add(a, uint32(bs))) = g3
	fz = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fz {
		goto M
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fA
	if fA != 0 {
		goto M
	}
	Fn2144(m, bt)
	a = m.M
M:
	fB = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < fB {
		goto N
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = fC
	if fC != 0 {
		goto N
	}
	Fn2144(m, b8)
	a = m.M
N:
	m.G0 = be + 48
	jp = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if jp == 0 {
		bw = Q
		cg = R
		ch = aZ
		ci = a0
		cj = a1
		goto j
	}
	ll = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lo
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto g
a9:
	c9 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(c9+87))))
	if iJ&32 != 0 {
		goto bT
	}
	if c9 == 20193232 {
		goto bU
	}
	iK = Fn2627(m, c9, 20193232)
	a = m.M
	if iK == 0 {
		goto bV
	}
bU:
	iL = *(*int32)(unsafe.Add(a, _consts[37]))
	Fn4116(m, iL, 16792923)
	a = m.M
	br = -1
O:
	iN = base.B2i32(-1 < br)
	if -1 < br {
		b6 = aZ
		bc = a0
		S = a1
		goto bW
	}
	iO = 0
	iP = *(*int32)(unsafe.Add(a, _consts[0]))
	fc = iP + 88
	b4 = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = iO
	if b4 == 0 {
		goto bX
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	iR = *(*int32)(unsafe.Add(a, _consts[52]))
	if iR == 2 {
		goto bY
	}
	iS = 0
	iT = m.G0
	ba = iT - 16
	m.G0 = ba
	fd = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = iS
	fe = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = fe
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = fd
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = b + 383
	iU = *(*int32)(unsafe.Add(a, _consts[52]))
	if iU != 2 {
		goto bZ
	}
	Fn4273(m, fe)
	a = m.M
	iV = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = fd
	iW = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if iW == iV {
		goto P
	}
	Fn8563(m)
	a = m.M
P:
	m.G0 = ba + 16
bY:
	iX = *(*int32)(unsafe.Add(a, _consts[54]))
	if iQ == iX {
		goto bw
	}
	ff = 0
	iY = m.G0
	fg = 48
	x = iY - fg
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = b4
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+8)) = uint8(ff)
	*(*uint8)(unsafe.Add(a, uint32(x)+36)) = uint8(ff)
	iZ = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+47)) = uint8(iZ)
	Fn11411(m, x+36, x+47)
	a = m.M
	k5 = *(*int64)(unsafe.Add(a, uint32(x)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = k8
	m.G0 = x + fg
	k9 = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = lc
b0:
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+304))
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	b6 = i0
	bc = i1
	S = i2
bW:
	fi = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fi {
		goto Q
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fj
	if fj != 0 {
		goto Q
	}
	Fn2144(m, D)
	a = m.M
Q:
	if -1 < br {
		as = Q
		at = R
		au = b6
		av = bc
		aw = S
		goto a
	}
	if b6 == 0 {
		goto d
	}
	if bc == 0 {
		goto b1
	}
	fk = *(*int32)(unsafe.Add(a, uint32(S)))
	if fk == 0 {
		goto b2
	}
	m.T0[fk].(func(*base.Module, int32))(m, bc)
	a = m.M
b2:
	i3 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if i3 != 0 {
		Fn12726(m, bc)
		a = m.M
	}
d:
	da = *(*int32)(unsafe.Add(a, uint32(b)+140))
	fn = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < fn {
		fo = da
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = fn + 1
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	fo = i6
b3:
	db = *(*int32)(unsafe.Add(a, uint32(b)+104))
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if db != i7 {
		goto R
	}
	b7 = b + 96
	i8 = m.G0
	a4 = i8 - 16
	m.G0 = a4
	dc = 4
	fp = *(*int32)(unsafe.Add(a, uint32(b7)))
	i9 = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	fq = fp << 1
	if uint32(dc) < uint32(fq) {
		goto b4
	}
	dd = dc
b5:
	Fn8635(m, a4+dc, fp, i9, dd, 4, 8)
	a = m.M
	ja = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if ja != 1 {
		goto b6
	}
	jb = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	jc = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	Fn8633(m, jb, jc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	e8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e8 {
		goto b
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e9
	if e9 != 0 {
		goto b
	}
	Fn2144(m, s)
	a = m.M
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ar
	Fn10075(m, b+48, b+328, A)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bj = base.I64_extend_i32_u(A)
	if 1024 < uint64(bj) {
		goto b7
	}
	E = base.I32_wrap_i64(bj)<<4 + 20252432
l:
	if E == 0 {
		goto by
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(t+4)))
	it = int32(*(*uint8)(unsafe.Add(a, uint32(c8+87))))
	if it&32 != 0 {
		goto b8
	}
	if c8 == 20193232 {
		goto b9
	}
	iu = Fn2627(m, c8, 20193232)
	a = m.M
	if iu == 0 {
		goto ca
	}
b9:
	iv = *(*int32)(unsafe.Add(a, _consts[37]))
	Fn4116(m, iv, 16792923)
	a = m.M
	b1 = -1
T:
	if -1 < b1 {
		goto cb
	}
	ix = 0
	iy = *(*int32)(unsafe.Add(a, _consts[0]))
	eY = iy + 88
	b2 = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = ix
	if b2 == 0 {
		goto cc
	}
	iz = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	iA = *(*int32)(unsafe.Add(a, _consts[52]))
	if iA == 2 {
		goto cd
	}
	iB = 0
	iC = m.G0
	a8 = iC - 16
	m.G0 = a8
	eZ = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = iB
	e0 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = e0
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = eZ
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = b + 383
	iD = *(*int32)(unsafe.Add(a, _consts[52]))
	if iD != 2 {
		goto ce
	}
	Fn4273(m, e0)
	a = m.M
	iE = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = eZ
	iF = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if iF == iE {
		goto U
	}
	Fn8563(m)
	a = m.M
U:
	m.G0 = a8 + 16
cd:
	iG = *(*int32)(unsafe.Add(a, _consts[54]))
	if iz == iG {
		goto bx
	}
	e1 = 0
	iH = m.G0
	e2 = 48
	w = iH - e2
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = b2
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+8)) = uint8(e1)
	*(*uint8)(unsafe.Add(a, uint32(w)+36)) = uint8(e1)
	iI = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+47)) = uint8(iI)
	Fn11411(m, w+36, w+47)
	a = m.M
	kP = *(*int64)(unsafe.Add(a, uint32(w)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = kS
	m.G0 = w + e2
	kT = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = kW
cf:
	kX = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k0
cb:
	e4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < e4 {
		goto V
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = e5
	if e5 != 0 {
		goto V
	}
	Fn2144(m, E)
	a = m.M
V:
	if b1 < 0 {
		goto cg
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e6 {
		as = Q
		at = R
		au = aZ
		av = a0
		aw = a1
		goto a
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e7
	if e7 != 0 {
		as = Q
		at = R
		au = aZ
		av = a0
		aw = a1
		goto a
	}
	Fn2144(m, s)
	a = m.M
	as = Q
	at = R
	au = aZ
	av = a0
	aw = a1
	goto a
ch:
	bX = Fn12723(m, ar)
	a = m.M
	if bX == 0 {
		goto bz
	}
	if ar == 0 {
		c4 = bX
		goto t
	}
	base.MemoryCopy(m, bX, eG, ar)
	c4 = bX
	goto t
ci:
	in = *(*int32)(unsafe.Add(a, uint32(b)+340))
	kL = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = kN
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = in
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = base.I64_extend_i32_u(int32(4889))<<32 | base.I64_extend_i32_u(b+140)
	Fn8591(m, b+328, 16778347, b+184)
	a = m.M
	bW = Fn12723(m, 12)
	a = m.M
	if bW == 0 {
		goto bA
	}
	io = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = io
	kO = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(bW))) = kO
	Fn9637(m, b+288)
	a = m.M
	eS = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(eS)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578024
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bW
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = eS
	goto S
a4:
	h7 = m.G0
	bp = h7 - 16
	m.G0 = bp
	if s != 0 {
		goto cj
	}
	Fn4147(m, 16960771, 1591)
	a = m.M
	cE = -1
W:
	m.G0 = bp + 16
	if cE != -1 {
		goto I
	}
	ic = 0
	id = *(*int32)(unsafe.Add(a, _consts[0]))
	eP = id + 88
	bV = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = ic
	if bV == 0 {
		goto I
	}
	ie = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	ig = *(*int32)(unsafe.Add(a, _consts[52]))
	if ig == 2 {
		goto ck
	}
	ih = 0
	ii = m.G0
	a7 = ii - 16
	m.G0 = a7
	eQ = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = ih
	eR = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = eR
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = eQ
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = b + 383
	ij = *(*int32)(unsafe.Add(a, _consts[52]))
	if ij != 2 {
		goto cl
	}
	Fn4273(m, eR)
	a = m.M
	ik = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = eQ
	il = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if il == ik {
		goto X
	}
	Fn8563(m)
	a = m.M
X:
	m.G0 = a7 + 16
ck:
	im = *(*int32)(unsafe.Add(a, _consts[54]))
	if ie != im {
		goto bK
	}
	Fn8570(m, bV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	eF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eF {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = eF + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = -4294967297
	Fn9641(m, b+328, s)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(b)+336))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+332))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if eH != -1 {
		goto ci
	}
	if ar != 0 {
		goto ch
	}
	c4 = 1
	goto t
a8:
	if 1073741823 < uint64(bi) {
		goto cn
	}
	h3 = 0
	bS = *(*int32)(unsafe.Add(a, _consts[3]))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[32])))
	if bT == h3 {
		goto co
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[32]))) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[33]))) = h5 + -1
	Fn2197(m, bT)
	a = m.M
	bU = bT
cp:
	*(*int32)(unsafe.Add(a, uint32(bU+12))) = base.I32_wrap_i64(bi)
	eD = 8
	*(*int32)(unsafe.Add(a, uint32(bU+eD))) = eD
	D = bU
	goto i
cn:
	if uint64(bi) < 1152921504606846976 {
		goto cq
	}
	eE = 3
cr:
	c1 = Fn1646(m, eE)
	a = m.M
	if c1 != 0 {
		goto cs
	}
	D = 0
	goto i
co:
	bo = Fn2372(m, 16)
	a = m.M
	if bo == 0 {
		h6 = Fn4137(m)
		a = m.M
		D = 0
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(bo+4))) = 20189268
	eC = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < eC {
		goto ct
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = eC + 1
ct:
	Fn2197(m, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bo+8))) = 1
	bU = bo
	goto cp
cs:
	dH = bi
	c2 = c1 + 12
cu:
	*(*int32)(unsafe.Add(a, uint32(c2))) = base.I32_wrap_i64(dH) & 1073741823
	g0 = int64(uint64(dH) >> 30)
	if g0 != 0 {
		dH = g0
		c2 = c2 + 4
		goto cu
	}
	D = c1
	goto i
cq:
	eE = 2
	goto cr
cj:
	h8 = *(*int32)(unsafe.Add(a, uint32(s+4)))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8+84)))
	eI = h9 & 16777216
	if eI != 0 {
		a3 = s
		goto Y
	}
	eJ = Fn507(m, s)
	a = m.M
	if eJ != 0 {
		a3 = eJ
		goto Y
	}
	cE = -1
	goto W
Y:
	eK = *(*int32)(unsafe.Add(a, uint32(a3+8)))
	if 15 < uint32(eK) {
		goto cv
	}
	ia = *(*int32)(unsafe.Add(a, uint32(a3+12)))
	*(*int64)(unsafe.Add(a, uint32(bp)+8)) = base.I64_extend_i32_s(ia * (1 - eK&3))
	eM = 0
cw:
	if eI != 0 {
		goto u
	}
	eN = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eN {
		goto u
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eO
	if eO != 0 {
		goto u
	}
	Fn2144(m, a3)
	a = m.M
u:
	kK = *(*int64)(unsafe.Add(a, uint32(bp)+8))
	if eM != 0 {
		goto cx
	}
	g1 = kK
cy:
	cE = g1
	goto W
cv:
	eL = 8
	c3 = 1
	ib = Fn1664(m, a3, bp+eL, eL, c3, c3, c3)
	a = m.M
	eM = int32(uint32(ib) >> 31)
	goto cw
cx:
	g1 = -1
	goto cy
cl:
	Fn11406(m, a7+4)
	a = m.M
	goto X
b7:
	if 1073741823 < uint64(bj) {
		goto cz
	}
	ip = 0
	bY = *(*int32)(unsafe.Add(a, _consts[3]))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[32])))
	if bZ == ip {
		goto cA
	}
	iq = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[32]))) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[33]))) = ir + -1
	Fn2197(m, bZ)
	a = m.M
	b0 = bZ
cB:
	*(*int32)(unsafe.Add(a, uint32(b0+12))) = base.I32_wrap_i64(bj)
	eU = 8
	*(*int32)(unsafe.Add(a, uint32(b0+eU))) = eU
	E = b0
	goto l
cz:
	if uint64(bj) < 1152921504606846976 {
		goto cC
	}
	eV = 3
cD:
	c6 = Fn1646(m, eV)
	a = m.M
	if c6 != 0 {
		goto cE
	}
	E = 0
	goto l
cA:
	bq = Fn2372(m, 16)
	a = m.M
	if bq == 0 {
		is = Fn4137(m)
		a = m.M
		E = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(bq+4))) = 20189268
	eT = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < eT {
		goto cF
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = eT + 1
cF:
	Fn2197(m, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bq+8))) = 1
	b0 = bq
	goto cB
cE:
	dI = bj
	c7 = c6 + 12
cG:
	*(*int32)(unsafe.Add(a, uint32(c7))) = base.I32_wrap_i64(dI) & 1073741823
	g2 = int64(uint64(dI) >> 30)
	if g2 != 0 {
		dI = g2
		c7 = c7 + 4
		goto cG
	}
	E = c6
	goto l
cC:
	eV = 2
	goto cD
b8:
	eW = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < eW {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = eW + 1
cH:
	eX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eX {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = eX + 1
cI:
	iw = Fn1792(m, t, c5, E)
	a = m.M
	b1 = iw
	goto T
ca:
	Fn4147(m, 16960634, 2799)
	a = m.M
	b1 = -1
	goto T
cc:
	a9 = b + 288
	b3 = Fn12722(m, 8)
	a = m.M
	if b3 != 0 {
		goto cJ
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	Fn11406(m, a8+4)
	a = m.M
	goto U
cJ:
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(b3))) = 19765396
	e3 = 0
	*(*uint8)(unsafe.Add(a, uint32(a9)+28)) = uint8(e3)
	*(*int32)(unsafe.Add(a, uint32(a9)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(a9)+20)) = b3
	*(*int32)(unsafe.Add(a, uint32(a9)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(a9)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(e3)
	goto cf
cg:
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k4
	goto S
bT:
	fa = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < fa {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = fa + 1
cK:
	fb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fb {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = fb + 1
cL:
	iM = Fn1792(m, u, c0, D)
	a = m.M
	br = iM
	goto O
bV:
	Fn4147(m, 16960634, 2799)
	a = m.M
	br = -1
	goto O
bX:
	bb = b + 288
	b5 = Fn12722(m, 8)
	a = m.M
	if b5 != 0 {
		goto cM
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	Fn11406(m, ba+4)
	a = m.M
	goto P
cM:
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(b5))) = 19765396
	fh = 0
	*(*uint8)(unsafe.Add(a, uint32(bb)+28)) = uint8(fh)
	*(*int32)(unsafe.Add(a, uint32(bb)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(bb)+20)) = b5
	*(*int32)(unsafe.Add(a, uint32(bb)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(bb)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(fh)
	goto b0
b1:
	i4 = 0
	i5 = *(*int32)(unsafe.Add(a, _consts[51]))
	if !(i4 < i5) {
		Fn8601(m, S)
		a = m.M
		goto d
	}
	fl = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fl {
		goto d
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fm
	if fm != 0 {
		goto d
	}
	Fn2144(m, S)
	a = m.M
	goto d
R:
	fr = *(*int32)(unsafe.Add(a, uint32(b)+100))
	fs = fr + db<<3
	*(*int32)(unsafe.Add(a, uint32(fs)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(fs))) = fo
	ft = db + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ft
	as = ft
	at = fr
	au = b6
	av = bc
	aw = S
	goto a
b4:
	dd = fq
	goto b5
b6:
	jd = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	*(*int32)(unsafe.Add(a, uint32(b7))) = dd
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = jd
	m.G0 = a4 + 16
	goto R
bL:
	ji = 0
	jj = *(*int32)(unsafe.Add(a, _consts[51]))
	if !(ji < jj) {
		Fn8601(m, bd)
		a = m.M
		goto c
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fx {
		goto c
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fy
	if fy != 0 {
		goto c
	}
	Fn2144(m, bd)
	a = m.M
	goto c
bR:
	Fn8570(m, b9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	Fn8566(m, be+8)
	a = m.M
	goto bS
bB:
	if 1073741823 < uint64(bk) {
		goto cN
	}
	jq = 0
	cb = *(*int32)(unsafe.Add(a, _consts[3]))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[32])))
	if cc == jq {
		goto cO
	}
	jr = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[32]))) = jr
	js = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[33]))) = js + -1
	Fn2197(m, cc)
	a = m.M
	cd = cc
cP:
	*(*int32)(unsafe.Add(a, uint32(cd+12))) = base.I32_wrap_i64(bk)
	fE = 8
	*(*int32)(unsafe.Add(a, uint32(cd+fE))) = fE
	F = cd
	goto k
cN:
	if uint64(bk) < 1152921504606846976 {
		goto cQ
	}
	fF = 3
cR:
	dg = Fn1646(m, fF)
	a = m.M
	if dg != 0 {
		goto cS
	}
	F = 0
	goto k
cO:
	bu = Fn2372(m, 16)
	a = m.M
	if bu == 0 {
		jt = Fn4137(m)
		a = m.M
		F = 0
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(bu+4))) = 20189268
	fD = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < fD {
		goto cT
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = fD + 1
cT:
	Fn2197(m, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bu+8))) = 1
	cd = bu
	goto cP
cS:
	dJ = bk
	dh = dg + 12
cU:
	*(*int32)(unsafe.Add(a, uint32(dh))) = base.I32_wrap_i64(dJ) & 1073741823
	g4 = int64(uint64(dJ) >> 30)
	if g4 != 0 {
		dJ = g4
		dh = dh + 4
		goto cU
	}
	F = dg
	goto k
cQ:
	fF = 2
	goto cR
bC:
	fG = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < fG {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = fG + 1
cV:
	fH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fH {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = fH + 1
cW:
	jx = Fn1792(m, t, df, F)
	a = m.M
	bv = jx
	goto J
bE:
	Fn4147(m, 16960634, 2799)
	a = m.M
	bv = -1
	goto J
bG:
	bg = b + 288
	cf = Fn12722(m, 8)
	a = m.M
	if cf != 0 {
		goto cX
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	Fn11406(m, bf+4)
	a = m.M
	goto K
cX:
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(cf))) = 19765396
	fN = 0
	*(*uint8)(unsafe.Add(a, uint32(bg)+28)) = uint8(fN)
	*(*int32)(unsafe.Add(a, uint32(bg)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(bg)+20)) = cf
	*(*int32)(unsafe.Add(a, uint32(bg)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(bg)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(fN)
	goto bJ
aA:
	fZ = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < fZ {
		goto p
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = f0
	if f0 != 0 {
		goto p
	}
	Fn2144(m, cm)
	a = m.M
	goto p
aE:
	f5 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < f5 {
		goto q
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = f6
	if f6 != 0 {
		goto q
	}
	Fn2144(m, cn)
	a = m.M
	goto q
aH:
	gb = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < gb {
		goto r
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = gc
	if gc != 0 {
		goto r
	}
	Fn2144(m, co)
	a = m.M
	goto r
ap:
	gy = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < gy {
		goto m
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = gz
	if gz != 0 {
		goto m
	}
	Fn2144(m, cs)
	a = m.M
	goto m
ar:
	lH = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lL
	cu = gB
	goto n
as:
	gC = ct << 4
	if gC+ct == -25 {
		cu = dB
		goto n
	}
	Fn12726(m, gB-gC+-16)
	a = m.M
	cu = dB
	goto n
y:
	dD = dC
	dE = dx
	goto z
at:
	cw = b + 64
	lM = *(*int64)(unsafe.Add(a, uint32(cw)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(cw)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(cw)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(cw)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = lP
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dD = gD
	dE = j5
	goto z
au:
	bx = 0
	j7 = *(*int32)(unsafe.Add(a, _consts[51]))
	if !(bx < j7) {
		Fn8601(m, u)
		a = m.M
		by = bx
		goto e
	}
	gG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gG {
		by = bx
		goto e
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gH
	if gH != 0 {
		by = bx
		goto e
	}
	Fn2144(m, u)
	a = m.M
	by = bx
	goto e
av:
	gJ = base.I32_wrap_i64(dL)
	dM = int64(uint64(dL) >> 32)
	if dM == 0 {
		goto cY
	}
	dF = gJ
	gK = base.I32_wrap_i64(dM)
cZ:
	cx = *(*int32)(unsafe.Add(a, uint32(dF)))
	j8 = 0
	j9 = *(*int32)(unsafe.Add(a, _consts[51]))
	if j8 < j9 {
		goto c0
	}
	Fn8601(m, cx)
	a = m.M
v:
	gN = gK + -1
	if gN != 0 {
		dF = dF + 8
		gK = gN
		goto cZ
	}
cY:
	if gI != 0 {
		Fn12726(m, gJ)
		a = m.M
	}
	gO = -1
	g7 = dM
	goto aw
c0:
	gL = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < gL {
		goto v
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = gM
	if gM != 0 {
		goto v
	}
	Fn2144(m, cx)
	a = m.M
	goto v
ax:
	bz = 0
	kb = *(*int32)(unsafe.Add(a, _consts[51]))
	if !(bz < kb) {
		Fn8601(m, t)
		a = m.M
		bA = bz
		goto f
	}
	gP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gP {
		bA = bz
		goto f
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gQ
	if gQ != 0 {
		bA = bz
		goto f
	}
	Fn2144(m, t)
	a = m.M
	bA = bz
	goto f
}
func Fn11257(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) {
	a := m.M
	var mt, b, k, ae, h, i, cw, aG, mu, eN, cx, eO, l, r, Q, cy int32
	var cz, aH, aI, aJ, eP, cA, eQ, aK, cB, cC, R, cD, mv, cE, cF, cG int32
	var cH, cI, eR, aL, mw, eS, aM, s, t, j, n, o, cJ, aN, aO, cK int32
	var aP, aQ, cL, aR, aS, aT, aU, aV, aW, aX, af, u, S, T, eT, aY int32
	var aZ, cM, a0, mx, cN, cO, cP, cQ, cR, U, v, V, c, eU, eV, eW int32
	var eX, cS, eY, eZ, w, e0, e1, e2, e3, e4, e5, a1, e6, e7, cT, my int32
	var e8, ag, e9, fa, fb, a2, fc, cU, cV, cW, ah, ai, mz, p, aj, a3 int32
	var a4, a5, fd, fe, mA, ff, ak, a6, cX, a7, mB, fg, cY, fh, fi, fj int32
	var fk, fl, x, fm, fn, fo, fp, fq, fr, fs, ft, a8, fu, cZ, mC, fv int32
	var fw, fx, c0, a9, fy, ba, bb, c1, mD, fz, c2, fA, fB, fC, fD, fE int32
	var y, fF, fG, fH, fI, fJ, fK, fL, fM, bc, fN, c3, mE, fO, fP, fQ int32
	var bd, c4, fR, be, bf, c5, mF, fS, fT, fU, fV, fW, al, z, fX, fY int32
	var fZ, f0, f1, f2, f3, f4, bg, f5, c6, mG, f6, am, f7, f8, f9, bh int32
	var c7, ga, c8, c9, an, ao, ap, bi, bj, bk, da, gb, gc, mH, gd, ge int32
	var q, gf, W, db, gg, gh, gi, dc, gj, A, gk, gl, gm, gn, gp, gq int32
	var gr, bl, gs, gt, dd, mI, gu, aq, gv, gw, gx, gy, bm, de, df, dg int32
	var ar, as, bn, bo, bp, bq, d, B, X, br, gz, gA, gB, gC, gD, gE int32
	var gF, dh, C, gG, gH, gI, gJ, gK, gL, gM, bs, gN, gO, di, mJ, gP int32
	var at, gQ, gR, gS, gT, bt, dj, dk, dl, au, av, gU, gV, dm, gW, D int32
	var gX, gY, gZ, g0, g1, g2, g3, bu, g4, g5, dn, mK, g6, aw, g7, g8 int32
	var g9, ha, bv, do, dp, dq, ax, ay, bw, az, bx, by, hb, hc, mL, hd int32
	var E, bz, dr, bA, mM, he, ds, hf, hg, hh, hi, hj, hk, bB, dt, bC int32
	var mN, hl, du, hm, hn, ho, hp, hq, F, hr, hs, ht, hu, hv, hw, hx int32
	var hy, bD, hz, dv, mO, hA, hB, hC, dw, bE, hD, bF, bG, dx, mP, hE int32
	var dy, hF, hG, hH, hI, hJ, G, hK, hL, hM, hN, hO, hP, hQ, hR, bH int32
	var hS, dz, mQ, hT, hU, hV, dA, bI, hW, bJ, bK, dB, mR, H, hX, hY int32
	var hZ, h0, h1, h2, h3, h4, bL, h5, dC, mS, h6, h7, h8, dD, bM, h9 int32
	var bN, bO, dE, mT, ia, dF, ib, ic, id, ie, ig, I, ih, ii, ij, ik int32
	var il, im, in, io, bP, ip, dG, mU, iq, ir, is, bQ, dH, it, bR, bS int32
	var dI, mV, Y, e, f, dJ, dK, dL, mW, mX, g, Z, iu, iv, iw, ix int32
	var iy, iz, mY, iA, iB, iC, mZ, iD, aA, iE, J, K, aa, iF, iG, iH int32
	var iI, iJ, L, iK, iL, iM, iN, iO, iP, iQ, iR, bT, iS, iT, iU, iV int32
	var bU, iW, iX, dM, iY, dN, iZ, i0, m0, m1, ab, i1, i2, i3, i4, i5 int32
	var N, i6, i7, i8, i9, ja, jb, jc, jd, bV, je, jf, jg, jh, bW, ji int32
	var jj, dO, jk, dP, jl, jm, m2, m3, m4, O, ac, jn, jo, jp, jq, jr int32
	var P, js, jt, ju, jv, jw, jx, jy, jz, bX, jA, jB, jC, jD, bY, jE int32
	var jF, dQ, jG, dR, jH, jI, m5, m6, bZ, dS, dT, dU, jJ, dV, jK, jL int32
	var jM, ad, jN, jO, jP, jQ, jR, jS, b0, m7, jT, dW, m8, dX, dY, dZ int32
	var jU, jV, b1, m9, jW, d0, d1, jX, jY, d2, jZ, j0, d3, d4, j1, j2 int32
	var d5, j3, j4, b2, b3, j5, b4, b5, d6, j6, d7, d8, aB, j7, b6, na int32
	var j8, j9, ka, kb, kc, b7, aC, b8, b9, kd, ke, nb, kf int32
	var kg, d9, kh, ea, ki, kj, eb, ca, kk, ec, kl, km, ed, ee, kn, ef int64
	var ko, nc, kp, kq, eg, kr, ks, kt, eh, ku, kv, aD, kw, nd, kx, ne int64
	var cb, ky, nf, kz, ng, kA, ei, kB, kC, nh, kD, kE, ej, kF, ni, kG int64
	var nj, cc, kH, nk, cd, kI, nl, kJ, nm, kK, ek, kL, kM, nn, kN, kO int64
	var el, kP, no, ce, kQ, np, cf, kR, nq, kS, nr, kT, em, kU, kV, ns int64
	var kW, kX, en, kY, nt, cg, kZ, nu, ch, k0, nv, k1, nw, k2, eo, k3 int64
	var k4, nx, k5, k6, ep, aE, k7, ny, k8, nz, ci, k9, nA, la, nB, lb int64
	var eq, lc, ld, nC, le, lf, er, lg, nD, cj, lh, nE, ck, li, nF, lj int64
	var nG, lk, es, ll, lm, nH, ln, lo, et, aF, lp, nI, lq, nJ, cl, lr int64
	var nK, ls, nL, lt, eu, lu, lv, nM, lw, lx, ev, nN, ly, nO, cm, lz int64
	var nP, cn, lA, nQ, lB, nR, lC, ew, lD, lE, nS, lF, lG, ex, nT, lH int64
	var nU, co, lI, nV, cp, lJ, nW, lK, nX, lL, ey, lM, lN, nY, lO, lP int64
	var ez, lQ, nZ, cq, lR, n0, cr, lS, n1, lT, n2, lU, eA, lV, lW, n3 int64
	var lX, lY, eB, lZ, n4, cs, l4, n5, ct, l5, n6, l6, n7, l7, eC, l8 int64
	var l9, n8, ma, mb, eD, eE, mc, eF, md, cu, eG, me, mf, mg, eH, mh int64
	var eI, eJ, cv, mi, mj, mk, ml, mm, mn, eK, mo, mp, mq, eL, eM, mr int64
	var ms int64
	_, _, _ = mY, m9, na
	mt = m.G0
	b = mt - 1520
	m.G0 = b
	kg = *(*int64)(unsafe.Add(a, uint32(l1)))
	d9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if uint64(d9) < 10000 {
		eb = kg
		ca = d9
		goto Q
	}
	kh = kg
	ea = d9
R:
	ki = kh + 4
	kj = base.I64_div_u_s(ea, int64(10000))
	if 99999999 < uint64(ea) {
		kh = ki
		ea = kj
		goto R
	}
	eb = ki
	ca = kj
Q:
	if uint64(ca) < 100 {
		ed = eb
		ee = ca
		goto S
	}
	kk = eb
	ec = ca
T:
	kl = kk + 2
	km = base.I64_div_u_s(ec, int64(100))
	if 9999 < uint64(ec) {
		kk = kl
		ec = km
		goto T
	}
	ed = kl
	ee = km
S:
	if uint64(ee) < 10 {
		kp = ed
		goto U
	}
	kn = ed
	ef = ee
V:
	ko = kn + 1
	nc = base.I64_div_u_s(ef, int64(10))
	if 99 < uint64(ef) {
		kn = ko
		ef = nc
		goto V
	}
	kp = ko
U:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cw = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+1516)) = uint16(cw)
	if k == cw {
		cx = cw
		goto A
	}
	aG = 0
W:
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(ae+aG))))
	if mu != 48 {
		cx = aG
		goto A
	}
	eN = aG + 1
	if k != eN {
		aG = eN
		goto W
	}
	cx = k
A:
	eO = 0
	l = eO
	r = cx
	Q = eO
h:
	if 4294967287 < uint32(Q+-770) {
		goto i
	}
	if uint32(k-r) < 8 {
		goto i
	}
	kq = *(*int64)(unsafe.Add(a, uint32(ae+r)))
	eg = kq + -3472328296227680304
	if (kq+5063812098665367110|eg)&-9187201950435737472 != 0 {
		goto i
	}
	kr = eg*10 + int64(uint64(eg)>>8)
	ks = 1095216660735
	cy = 8
	cz = base.I32_wrap_i64(int64(uint64(int64(uint64(kr)>>16)&ks*42949672960001+kr&ks*4294967296000100) >> 32))
	aH = r + cy
	aI = cy
	aJ = Q + cy
X:
	if uint32(aJ) <= 768 {
		goto Y
	}
	d = cz
	B = aH
	X = aJ
	br = aI
B:
	if X != 769 {
		goto Z
	}
	if br == 0 {
		E = l
		goto j
	}
	gz = l & 65535
	if gz != 0 {
		goto aa
	}
	gA = 0
	if d == gA {
		E = gA
		goto j
	}
	hb = d
	hc = 0
ab:
	*(*int32)(unsafe.Add(a, uint32(b+1016+hc<<2))) = hb
	mL = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	hd = mL + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+1516)) = uint16(hd)
	E = hd
j:
	bz = 0 - B
	dr = ae + B
ac:
	if uint32(k+bz) <= 7 {
		goto ad
	}
	nN = *(*int64)(unsafe.Add(a, uint32(dr)))
	if nN != 3472328296227680304 {
		goto ae
	}
	bz = bz + -8
	dr = dr + 8
	goto ac
af:
	Fn8672(m, 19631636, 43, 20091244)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cz = 0
	aH = r
	aI = 0
	aJ = Q
	goto X
C:
	*(*int32)(unsafe.Add(a, uint32(b+1016+ke<<2))) = kd
	nb = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	kf = nb + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+1516)) = uint16(kf)
	l = kf
	r = B
	Q = X
	goto h
e:
	if b8 == 0 {
		l = aC
		r = B
		Q = X
		goto h
	}
	if 124 < uint32(aC&65535) {
		goto af
	}
	kd = b7
	ke = b9
	goto C
a:
	base.MemoryCopy(m, b+8, b+1016, int32(504))
	Z = base.I32_wrap_i64(kp) - g + 1
	if -1 < Z {
		goto ag
	}
	base.MemoryCopy(m, b+512, b+8, int32(504))
	if -11 < l3 {
		goto ah
	}
	iu = 1 - l3
	iv = 64
	if iu < iv {
		goto ai
	}
	iw = iv
aj:
	if l3 < -62 {
		goto ak
	}
	eE = int64(uint64(l2) >> (uint(base.I64_extend_i32_u(iw)) % 64))
al:
	eF = eE
	iz = base.B2i32(4503599627370495 < uint64(eE))
am:
	md = eF << 1 & 9007199254740990
	cu = base.I64_extend_i32_u(iz)<<52 | eF&9218868437227405312
	mY = base.B2i32(cu == 0)
	if cu == 0 {
		goto an
	}
	eG = md | 9007199254740992
ao:
	iA = 1
	*(*int32)(unsafe.Add(a, uint32(b)+1016)) = base.I32_wrap_i64(eG) | iA
	me = int64(uint64(eG) >> 32)
	*(*uint32)(unsafe.Add(a, uint32(b)+1020)) = uint32(me)
	if me == 0 {
		goto ap
	}
	iB = 2
aq:
	*(*uint16)(unsafe.Add(a, uint32(b)+1516)) = uint16(iB)
	iC = 0
	mZ = Fn12205(m, b+1016, iC-Z)
	a = m.M
	if mZ == iC {
		goto ar
	}
	if cu == 0 {
		goto as
	}
	iD = base.I32_wrap_i64(int64(uint64(cu)>>52)) + -1075
at:
	aA = iD + (Z ^ -1)
	if 0 < aA {
		goto au
	}
	if 0 <= aA {
		goto c
	}
	iE = 0 - aA
	J = iE & 31
	if J != 0 {
		goto av
	}
D:
	d3 = int32(uint32(iE) >> 5)
	if d3 == 0 {
		goto c
	}
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1012)))
	j1 = d3 + d4
	if 125 < uint32(j1) {
		goto E
	}
	if d4 == 0 {
		goto c
	}
	j2 = 2
	d5 = d3 << (uint(j2) % 32)
	j3 = d4 << (uint(j2) % 32)
	if j3 == 0 {
		goto aw
	}
	j4 = b + 512
	base.MemoryCopy(m, j4+d5, j4, j3)
aw:
	if d5 == 0 {
		goto ax
	}
	base.MemoryFill(m, b+512, int32(0), d5)
ax:
	*(*uint16)(unsafe.Add(a, uint32(b)+1012)) = uint16(j1)
c:
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1012)))
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	if b2 == b3 {
		goto ay
	}
	aB = base.B2i32(uint32(b3) < uint32(b2)) - base.B2i32(uint32(b2) < uint32(b3))
k:
	if l3 < -10 {
		goto az
	}
	mn = int64(uint64(l2) >> 11)
	switch aB & 255 {
	case 0:
		goto aA
	case 1:
		goto aB
	default:
	}
	eK = 0
F:
	mo = eK + mn
	if uint64(mo) < 9007199254740992 {
		goto aC
	}
	j7 = 12
aD:
	b6 = j7 + l3
	na = base.B2i32(2046 < b6)
	if 2046 < b6 {
		goto aE
	}
	mp = mo & 4503599627370495
aF:
	if 2046 < b6 {
		goto aG
	}
	j8 = b6
aH:
	ms = mp
	kc = j8
aI:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = kc
	*(*int64)(unsafe.Add(a, uint32(l0))) = ms
aJ:
	m.G0 = b + 1520
	return
l:
	*(*int32)(unsafe.Add(a, uint32(b+1016+dL<<2))) = dJ
	mW = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	mX = mW + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+1516)) = uint16(mX)
	g = dK
	goto a
b:
	dJ = 1
	dK = e
	dL = f
	goto l
aK:
	Fn8672(m, 19631636, 43, 20091276)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = 770
	f = Y
	goto b
Y:
	eP = k - aH
	if uint32(k) < uint32(eP) {
		goto aL
	}
	cA = eP
aM:
	eQ = cA + aI
	aK = cz
	cB = aH
	cC = aI
	R = aJ
	cD = cA
aN:
	if cD == 0 {
		goto aO
	}
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(ae+cB))))
	cE = aK*10 + (mv+-48)&255
	cF = 1
	cG = R + cF
	cH = cC + cF
	cI = cB + cF
	if 7 < uint32(cC) {
		d = cE
		B = cI
		X = cG
		br = cH
		goto B
	}
	if base.B2i32(uint32(R) < 768) == 0 {
		d = cE
		B = cI
		X = cG
		br = cH
		goto B
	}
	aK = cE
	cB = cI
	cC = cH
	R = cG
	cD = cD + -1
	goto aN
aL:
	cA = 0
	goto aM
aO:
	if i == 0 {
		q = aK
		gf = l
		W = R
		db = eQ
		goto aP
	}
	eR = 0
	if h == eR {
		aM = eR
		goto m
	}
	if R != 0 {
		aM = 0
		goto m
	}
	aL = 0
aQ:
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(i+aL))))
	if mw != 48 {
		aM = aL
		goto m
	}
	eS = aL + 1
	if h != eS {
		aL = eS
		goto aQ
	}
	aM = h
m:
	s = aK
	t = l
	j = aM
	n = R
	o = eQ
n:
	if 4294967287 < uint32(o+-10) {
		aU = s
		aV = j
		aW = n
		aX = o
		goto f
	}
	if 4294967287 < uint32(n+-770) {
		aU = s
		aV = j
		aW = n
		aX = o
		goto f
	}
	if uint32(h-j) < 8 {
		aU = s
		aV = j
		aW = n
		aX = o
		goto f
	}
	cJ = s
	aN = j
	aO = n
	cK = h + -8 - j
	aP = o
aR:
	kt = *(*int64)(unsafe.Add(a, uint32(i+aN)))
	eh = kt + -3472328296227680304
	if (kt+5063812098665367110|eh)&-9187201950435737472 != 0 {
		aU = cJ
		aV = aN
		aW = aO
		aX = aP
		goto f
	}
	ku = eh*10 + int64(uint64(eh)>>8)
	kv = 1095216660735
	aQ = cJ*100000000 + base.I32_wrap_i64(int64(uint64(int64(uint64(ku)>>16)&kv*42949672960001+ku&kv*4294967296000100)>>32))
	cL = 8
	aR = aO + cL
	aS = aP + cL
	aT = aN + cL
	if 4294967287 < uint32(aP+-2) {
		af = aQ
		u = aT
		S = aS
		T = aR
		goto o
	}
	if 4294967287 < uint32(aO+-762) {
		af = aQ
		u = aT
		S = aS
		T = aR
		goto o
	}
	if 7 < uint32(cK) {
		cJ = aQ
		aN = aT
		aO = aR
		cK = cK + -8
		aP = aS
		goto aR
	}
	af = aQ
	u = aT
	S = aS
	T = aR
o:
	if 8 < uint32(S) {
		goto G
	}
	if 768 < uint32(T) {
		goto G
	}
	if uint32(h) < uint32(u) {
		goto aS
	}
	eT = h
aT:
	aY = u
	aZ = S
	cM = af
	a0 = T
aU:
	if eT != aY {
		goto aV
	}
	q = cM
	gf = t
	W = a0
	db = aZ
aP:
	if db == 0 {
		g = W
		goto a
	}
	gg = gf & 65535
	if gg != 0 {
		goto aW
	}
	if q == 0 {
		g = W
		goto a
	}
	dJ = q
	dK = W
	dL = 0
	goto l
aX:
	Fn8672(m, 19631636, 43, 20091308)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	af = aU
	u = aV
	S = aX
	T = aW
	goto o
p:
	if V != 769 {
		goto aY
	}
	if U == 0 {
		ak = t
		goto q
	}
	if 20 <= uint32(U) {
		goto aZ
	}
	eU = t & 65535
	if eU != 0 {
		goto a0
	}
	eV = 0
	if c == eV {
		ak = eV
		goto q
	}
	fd = 0
	fe = c
a1:
	*(*int32)(unsafe.Add(a, uint32(b+1016+fd<<2))) = fe
	mA = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	ff = mA + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+1516)) = uint16(ff)
	ak = ff
q:
	a6 = 0 - v
	cX = i + v
a2:
	if uint32(h+a6) <= 7 {
		goto a3
	}
	ni = *(*int64)(unsafe.Add(a, uint32(cX)))
	if ni != 3472328296227680304 {
		goto a4
	}
	a6 = a6 + -8
	cX = cX + 8
	goto a2
G:
	U = S
	v = u
	V = T
	c = af
	goto p
aS:
	eT = u
	goto aT
aV:
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(i+aY))))
	cN = cM*10 + (mx+-48)&255
	cO = 1
	cP = a0 + cO
	cQ = aZ + cO
	cR = aY + cO
	if 7 < uint32(aZ) {
		U = cQ
		v = cR
		V = cP
		c = cN
		goto p
	}
	if uint32(a0) < 768 {
		aY = cR
		aZ = cQ
		cM = cN
		a0 = cP
		goto aU
	}
	U = cQ
	v = cR
	V = cP
	c = cN
	goto p
aY:
	fS = t & 65535
	if fS == 0 {
		goto a5
	}
	fT = (fS + -1) & 1073741823
	fU = fT + 1
	fV = 3
	fW = fU & fV
	if uint32(fV) <= uint32(fT) {
		goto a6
	}
	k3 = 0
	f3 = b + 1016
a7:
	f4 = fW
	k4 = k3
	bg = f3
a8:
	nx = int64(*(*uint32)(unsafe.Add(a, uint32(bg))))
	k5 = nx*1000000000 + k4
	*(*uint32)(unsafe.Add(a, uint32(bg))) = uint32(k5)
	k6 = int64(uint64(k5) >> 32)
	f5 = f4 + -1
	if f5 != 0 {
		f4 = f5
		k4 = k6
		bg = bg + 4
		goto a8
	}
	ep = k6
a9:
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	if ep == 0 {
		am = c6
		goto ba
	}
	if 124 < uint32(c6) {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b+1016+c6<<2))) = base.I32_wrap_i64(ep)
	mG = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	f6 = mG + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+1516)) = uint16(f6)
	am = f6
ba:
	f7 = am & 65535
	f8 = 0
	f9 = base.B2i32(c != f8)
	if c == f8 {
		ap = am
		bi = c
		bj = f9
		bk = f7
		goto r
	}
	if am&65535 == 0 {
		ap = am
		bi = c
		bj = f9
		bk = f7
		goto r
	}
	bh = b + 1016
	c7 = 1
	ga = c
bc:
	c8 = *(*int32)(unsafe.Add(a, uint32(bh)))
	c9 = c8 + ga
	*(*int32)(unsafe.Add(a, uint32(bh))) = c9
	an = base.B2i32(uint32(c9) < uint32(c8))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	if uint32(c9) < uint32(c8) {
		goto bd
	}
	ap = ao
	bi = an
	bj = an
	bk = ao
r:
	da = 0
	if bj == da {
		s = da
		t = ap
		j = v
		n = V
		o = da
		goto n
	}
	if 124 < uint32(ap&65535) {
		goto be
	}
	gb = bk
	gc = bi
bf:
	*(*int32)(unsafe.Add(a, uint32(b+1016+gb<<2))) = gc
	mH = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	gd = mH + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+1516)) = uint16(gd)
	ge = 0
	s = ge
	t = gd
	j = v
	n = V
	o = ge
	goto n
bg:
	Fn8672(m, 19631636, 43, 20091324)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if a3 == 0 {
		ak = aj
		goto q
	}
	if 124 < uint32(aj&65535) {
		goto bg
	}
	fd = a4
	fe = a5
	goto a1
aZ:
	mz = m.G0
	p = mz - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 20
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = U
	kF = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = kF | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = kF | base.I64_extend_i32_u(p+12)
	Fn8594(m, 16778292, p+16, 20091912)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	eW = (eU + -1) & 1073741823
	eX = eW + 1
	cS = 3
	eY = eX & cS
	aD = int64(*(*uint32)(unsafe.Add(a, uint32(U<<(uint(cS)%32))+uint32(_consts[61]))))
	if uint32(cS) <= uint32(eW) {
		goto bh
	}
	kB = 0
	e5 = b + 1016
bi:
	kC = kB
	a1 = e5
	e6 = eY
bj:
	nh = int64(*(*uint32)(unsafe.Add(a, uint32(a1))))
	kD = aD*nh + kC
	*(*uint32)(unsafe.Add(a, uint32(a1))) = uint32(kD)
	kE = int64(uint64(kD) >> 32)
	e7 = e6 + -1
	if e7 != 0 {
		kC = kE
		a1 = a1 + 4
		e6 = e7
		goto bj
	}
	ej = kE
bk:
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	if ej == 0 {
		ag = cT
		goto bl
	}
	if 124 < uint32(cT) {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b+1016+cT<<2))) = base.I32_wrap_i64(ej)
	my = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	e8 = my + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+1516)) = uint16(e8)
	ag = e8
bl:
	e9 = ag & 65535
	fa = 0
	fb = base.B2i32(c != fa)
	if c == fa {
		aj = ag
		a3 = fb
		a4 = e9
		a5 = c
		goto g
	}
	if ag&65535 == 0 {
		aj = ag
		a3 = fb
		a4 = e9
		a5 = c
		goto g
	}
	a2 = b + 1016
	fc = c
	cU = 1
bn:
	cV = *(*int32)(unsafe.Add(a, uint32(a2)))
	cW = cV + fc
	*(*int32)(unsafe.Add(a, uint32(a2))) = cW
	ah = base.B2i32(uint32(cW) < uint32(cV))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	if uint32(cW) < uint32(cV) {
		goto bo
	}
	aj = ai
	a3 = ah
	a4 = ai
	a5 = ah
	goto g
bh:
	eZ = eX & 2147483644
	kw = 0
	w = b + 1016
bp:
	nd = int64(*(*uint32)(unsafe.Add(a, uint32(w))))
	kx = aD*nd + kw
	*(*uint32)(unsafe.Add(a, uint32(w))) = uint32(kx)
	e0 = w + 4
	ne = int64(*(*uint32)(unsafe.Add(a, uint32(e0))))
	cb = 32
	ky = aD*ne + int64(uint64(kx)>>(uint(cb)%64))
	*(*uint32)(unsafe.Add(a, uint32(e0))) = uint32(ky)
	e1 = w + 8
	nf = int64(*(*uint32)(unsafe.Add(a, uint32(e1))))
	kz = aD*nf + int64(uint64(ky)>>(uint(cb)%64))
	*(*uint32)(unsafe.Add(a, uint32(e1))) = uint32(kz)
	e2 = w + 12
	ng = int64(*(*uint32)(unsafe.Add(a, uint32(e2))))
	kA = aD*ng + int64(uint64(kz)>>(uint(cb)%64))
	*(*uint32)(unsafe.Add(a, uint32(e2))) = uint32(kA)
	ei = int64(uint64(kA) >> (uint(cb) % 64))
	e3 = w + 16
	e4 = eZ + -4
	if e4 != 0 {
		eZ = e4
		kw = ei
		w = e3
		goto bp
	}
	if eY == 0 {
		ej = ei
		goto bk
	}
	kB = ei
	e5 = e3
	goto bi
bm:
	Fn8672(m, 19631636, 43, 20091324)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	if uint32(cU) < uint32(ai) {
		a2 = a2 + 4
		fc = ah
		cU = cU + 1
		goto bn
	}
	aj = ai
	a3 = ah
	a4 = ai
	a5 = ah
	goto g
H:
	if mD == 0 {
		goto bq
	}
	g = 770
	goto a
a4:
	fz = 770
	c2 = 0
	fA = ak & 65535
	if fA == c2 {
		e = fz
		f = c2
		goto b
	}
	fB = (fA + -1) & 1073741823
	fC = fB + 1
	fD = 3
	fE = fC & fD
	if uint32(fD) <= uint32(fB) {
		goto br
	}
	kU = 0
	fL = b + 1016
bs:
	fM = fE
	kV = kU
	bc = fL
bt:
	ns = int64(*(*uint32)(unsafe.Add(a, uint32(bc))))
	kW = ns*10 + kV
	*(*uint32)(unsafe.Add(a, uint32(bc))) = uint32(kW)
	kX = int64(uint64(kW) >> 32)
	fN = fM + -1
	if fN != 0 {
		fM = fN
		kV = kX
		bc = bc + 4
		goto bt
	}
	en = kX
bu:
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	if en == 0 {
		fP = c3
		goto bv
	}
	if 124 < uint32(c3) {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b+1016+c3<<2))) = base.I32_wrap_i64(en)
	mE = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	fO = mE + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+1516)) = uint16(fO)
	fP = fO
bv:
	if fP&65535 == 0 {
		e = fz
		f = c2
		goto b
	}
	fQ = 1
	bd = b + 1016
	c4 = fQ
	fR = fQ
bx:
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = be + fR
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	mF = base.B2i32(uint32(be) <= uint32(bf))
	if uint32(be) <= uint32(bf) {
		goto by
	}
	if uint32(c4) < uint32(c5) {
		bd = bd + 4
		c4 = c4 + 1
		fR = base.B2i32(uint32(bf) < uint32(be))
		goto bx
	}
by:
	if mF == 0 {
		goto bz
	}
	g = 770
	goto a
a3:
	a7 = 0 - a6
bA:
	if uint32(a7) < uint32(h) {
		goto bB
	}
	g = 769
	goto a
bC:
	fg = 770
	cY = 0
	fh = ak & 65535
	if fh == cY {
		e = fg
		f = cY
		goto b
	}
	fi = (fh + -1) & 1073741823
	fj = fi + 1
	fk = 3
	fl = fj & fk
	if uint32(fk) <= uint32(fi) {
		goto bD
	}
	kL = 0
	fs = b + 1016
bE:
	ft = fl
	kM = kL
	a8 = fs
bF:
	nn = int64(*(*uint32)(unsafe.Add(a, uint32(a8))))
	kN = nn*10 + kM
	*(*uint32)(unsafe.Add(a, uint32(a8))) = uint32(kN)
	kO = int64(uint64(kN) >> 32)
	fu = ft + -1
	if fu != 0 {
		ft = fu
		kM = kO
		a8 = a8 + 4
		goto bF
	}
	el = kO
bG:
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	if el == 0 {
		fw = cZ
		goto bH
	}
	if 124 < uint32(cZ) {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(b+1016+cZ<<2))) = base.I32_wrap_i64(el)
	mC = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	fv = mC + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+1516)) = uint16(fv)
	fw = fv
bH:
	if fw&65535 == 0 {
		e = fg
		f = cY
		goto b
	}
	fx = 1
	c0 = fx
	a9 = b + 1016
	fy = fx
bJ:
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = ba + fy
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	mD = base.B2i32(uint32(ba) <= uint32(bb))
	if uint32(ba) <= uint32(bb) {
		goto H
	}
	if uint32(c0) < uint32(c1) {
		c0 = c0 + 1
		a9 = a9 + 4
		fy = base.B2i32(uint32(bb) < uint32(ba))
		goto bJ
	}
	goto H
bB:
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(i+a7))))
	if mB == 48 {
		a7 = a7 + 1
		goto bA
	}
	goto bC
bD:
	kG = 0
	x = b + 1016
	fm = fj & 2147483644
bK:
	nj = int64(*(*uint32)(unsafe.Add(a, uint32(x))))
	cc = 10
	kH = nj*cc + kG
	*(*uint32)(unsafe.Add(a, uint32(x))) = uint32(kH)
	fn = x + 4
	nk = int64(*(*uint32)(unsafe.Add(a, uint32(fn))))
	cd = 32
	kI = nk*cc + int64(uint64(kH)>>(uint(cd)%64))
	*(*uint32)(unsafe.Add(a, uint32(fn))) = uint32(kI)
	fo = x + 8
	nl = int64(*(*uint32)(unsafe.Add(a, uint32(fo))))
	kJ = nl*cc + int64(uint64(kI)>>(uint(cd)%64))
	*(*uint32)(unsafe.Add(a, uint32(fo))) = uint32(kJ)
	fp = x + 12
	nm = int64(*(*uint32)(unsafe.Add(a, uint32(fp))))
	kK = nm*cc + int64(uint64(kJ)>>(uint(cd)%64))
	*(*uint32)(unsafe.Add(a, uint32(fp))) = uint32(kK)
	ek = int64(uint64(kK) >> (uint(cd) % 64))
	fq = x + 16
	fr = fm + -4
	if fr != 0 {
		kG = ek
		x = fq
		fm = fr
		goto bK
	}
	if fl == 0 {
		el = ek
		goto bG
	}
	kL = ek
	fs = fq
	goto bE
bI:
	Fn8672(m, 19631636, 43, 20091340)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	kP = 0
	y = b + 1016
	fF = fC & 2147483644
bL:
	no = int64(*(*uint32)(unsafe.Add(a, uint32(y))))
	ce = 10
	kQ = no*ce + kP
	*(*uint32)(unsafe.Add(a, uint32(y))) = uint32(kQ)
	fG = y + 4
	np = int64(*(*uint32)(unsafe.Add(a, uint32(fG))))
	cf = 32
	kR = np*ce + int64(uint64(kQ)>>(uint(cf)%64))
	*(*uint32)(unsafe.Add(a, uint32(fG))) = uint32(kR)
	fH = y + 8
	nq = int64(*(*uint32)(unsafe.Add(a, uint32(fH))))
	kS = nq*ce + int64(uint64(kR)>>(uint(cf)%64))
	*(*uint32)(unsafe.Add(a, uint32(fH))) = uint32(kS)
	fI = y + 12
	nr = int64(*(*uint32)(unsafe.Add(a, uint32(fI))))
	kT = nr*ce + int64(uint64(kS)>>(uint(cf)%64))
	*(*uint32)(unsafe.Add(a, uint32(fI))) = uint32(kT)
	em = int64(uint64(kT) >> (uint(cf) % 64))
	fJ = y + 16
	fK = fF + -4
	if fK != 0 {
		kP = em
		y = fJ
		fF = fK
		goto bL
	}
	if fE == 0 {
		en = em
		goto bu
	}
	kU = em
	fL = fJ
	goto bs
bw:
	Fn8672(m, 19631636, 43, 20091340)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	if uint32(c5) < 125 {
		Y = c5
		goto d
	}
	Fn8672(m, 19631636, 43, 20091340)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	if uint32(c1) < 125 {
		Y = c1
		goto d
	}
	Fn8672(m, 19631636, 43, 20091340)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	goto aX
a6:
	kY = 0
	z = b + 1016
	fX = fU & 2147483644
bM:
	nt = int64(*(*uint32)(unsafe.Add(a, uint32(z))))
	cg = 1000000000
	kZ = nt*cg + kY
	*(*uint32)(unsafe.Add(a, uint32(z))) = uint32(kZ)
	fY = z + 4
	nu = int64(*(*uint32)(unsafe.Add(a, uint32(fY))))
	ch = 32
	k0 = nu*cg + int64(uint64(kZ)>>(uint(ch)%64))
	*(*uint32)(unsafe.Add(a, uint32(fY))) = uint32(k0)
	fZ = z + 8
	nv = int64(*(*uint32)(unsafe.Add(a, uint32(fZ))))
	k1 = nv*cg + int64(uint64(k0)>>(uint(ch)%64))
	*(*uint32)(unsafe.Add(a, uint32(fZ))) = uint32(k1)
	f0 = z + 12
	nw = int64(*(*uint32)(unsafe.Add(a, uint32(f0))))
	k2 = nw*cg + int64(uint64(k1)>>(uint(ch)%64))
	*(*uint32)(unsafe.Add(a, uint32(f0))) = uint32(k2)
	eo = int64(uint64(k2) >> (uint(ch) % 64))
	f1 = z + 16
	f2 = fX + -4
	if f2 != 0 {
		kY = eo
		z = f1
		fX = f2
		goto bM
	}
	if fW == 0 {
		ep = eo
		goto a9
	}
	k3 = eo
	f3 = f1
	goto a7
a5:
	al = 0
	if c == al {
		s = al
		t = al
		j = v
		n = V
		o = al
		goto n
	}
	gb = al
	gc = c
	goto bf
bb:
	Fn8672(m, 19631636, 43, 20091308)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	if uint32(c7) < uint32(ao) {
		bh = bh + 4
		c7 = c7 + 1
		ga = an
		goto bc
	}
	ap = ao
	bi = an
	bj = an
	bk = ao
	goto r
aW:
	gh = (gg + -1) & 1073741823
	gi = gh + 1
	dc = 3
	gj = gi & dc
	aE = int64(*(*uint32)(unsafe.Add(a, uint32(db<<(uint(dc)%32))+uint32(_consts[61]))))
	if uint32(dc) <= uint32(gh) {
		goto bN
	}
	lc = 0
	gr = b + 1016
bO:
	ld = lc
	bl = gr
	gs = gj
bP:
	nC = int64(*(*uint32)(unsafe.Add(a, uint32(bl))))
	le = aE*nC + ld
	*(*uint32)(unsafe.Add(a, uint32(bl))) = uint32(le)
	lf = int64(uint64(le) >> 32)
	gt = gs + -1
	if gt != 0 {
		ld = lf
		bl = bl + 4
		gs = gt
		goto bP
	}
	er = lf
bQ:
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	if er == 0 {
		aq = dd
		goto bR
	}
	if 124 < uint32(dd) {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b+1016+dd<<2))) = base.I32_wrap_i64(er)
	mI = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	gu = mI + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+1516)) = uint16(gu)
	aq = gu
bR:
	gv = aq & 65535
	gw = 0
	gx = base.B2i32(q != gw)
	if q == gw {
		bn = q
		bo = aq
		bp = gx
		bq = gv
		goto s
	}
	if aq&65535 == 0 {
		bn = q
		bo = aq
		bp = gx
		bq = gv
		goto s
	}
	gy = q
	bm = b + 1016
	de = 1
bT:
	df = *(*int32)(unsafe.Add(a, uint32(bm)))
	dg = df + gy
	*(*int32)(unsafe.Add(a, uint32(bm))) = dg
	ar = base.B2i32(uint32(dg) < uint32(df))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	if uint32(dg) < uint32(df) {
		goto bU
	}
	bn = ar
	bo = as
	bp = ar
	bq = as
s:
	if bp == 0 {
		g = W
		goto a
	}
	if uint32(bo&65535) < 125 {
		dJ = bn
		dK = W
		dL = bq
		goto l
	}
	Fn8672(m, 19631636, 43, 20091356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	k7 = 0
	A = b + 1016
	gk = gi & 2147483644
bV:
	ny = int64(*(*uint32)(unsafe.Add(a, uint32(A))))
	k8 = aE*ny + k7
	*(*uint32)(unsafe.Add(a, uint32(A))) = uint32(k8)
	gl = A + 4
	nz = int64(*(*uint32)(unsafe.Add(a, uint32(gl))))
	ci = 32
	k9 = aE*nz + int64(uint64(k8)>>(uint(ci)%64))
	*(*uint32)(unsafe.Add(a, uint32(gl))) = uint32(k9)
	gm = A + 8
	nA = int64(*(*uint32)(unsafe.Add(a, uint32(gm))))
	la = aE*nA + int64(uint64(k9)>>(uint(ci)%64))
	*(*uint32)(unsafe.Add(a, uint32(gm))) = uint32(la)
	gn = A + 12
	nB = int64(*(*uint32)(unsafe.Add(a, uint32(gn))))
	lb = aE*nB + int64(uint64(la)>>(uint(ci)%64))
	*(*uint32)(unsafe.Add(a, uint32(gn))) = uint32(lb)
	eq = int64(uint64(lb) >> (uint(ci) % 64))
	gp = A + 16
	gq = gk + -4
	if gq != 0 {
		k7 = eq
		A = gp
		gk = gq
		goto bV
	}
	if gj == 0 {
		er = eq
		goto bQ
	}
	lc = eq
	gr = gp
	goto bO
bS:
	Fn8672(m, 19631636, 43, 20091356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	if uint32(de) < uint32(as) {
		gy = ar
		bm = bm + 4
		de = de + 1
		goto bT
	}
	bn = ar
	bo = as
	bp = ar
	bq = as
	goto s
bW:
	Fn8672(m, 19631636, 43, 20091260)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	gU = (gz + -1) & 1073741823
	gV = gU + 1
	dm = 3
	gW = gV & dm
	aF = int64(*(*uint32)(unsafe.Add(a, uint32(br<<(uint(dm)%32))+uint32(_consts[61]))))
	if uint32(dm) <= uint32(gU) {
		goto bX
	}
	lu = 0
	g3 = b + 1016
bY:
	lv = lu
	bu = g3
	g4 = gW
bZ:
	nM = int64(*(*uint32)(unsafe.Add(a, uint32(bu))))
	lw = aF*nM + lv
	*(*uint32)(unsafe.Add(a, uint32(bu))) = uint32(lw)
	lx = int64(uint64(lw) >> 32)
	g5 = g4 + -1
	if g5 != 0 {
		lv = lx
		bu = bu + 4
		g4 = g5
		goto bZ
	}
	ev = lx
b0:
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	if ev == 0 {
		aw = dn
		goto b1
	}
	if 124 < uint32(dn) {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b+1016+dn<<2))) = base.I32_wrap_i64(ev)
	mK = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	g6 = mK + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+1516)) = uint16(g6)
	aw = g6
b1:
	g7 = aw & 65535
	g8 = 0
	g9 = base.B2i32(d != g8)
	if d == g8 {
		bw = d
		az = aw
		bx = g9
		by = g7
		goto t
	}
	if aw&65535 == 0 {
		bw = d
		az = aw
		bx = g9
		by = g7
		goto t
	}
	ha = d
	bv = b + 1016
	do = 1
b3:
	dp = *(*int32)(unsafe.Add(a, uint32(bv)))
	dq = dp + ha
	*(*int32)(unsafe.Add(a, uint32(bv))) = dq
	ax = base.B2i32(uint32(dq) < uint32(dp))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	if uint32(dq) < uint32(dp) {
		goto b4
	}
	bw = ax
	az = ay
	bx = ax
	by = ay
t:
	if bx == 0 {
		E = az
		goto j
	}
	if 124 < uint32(az&65535) {
		goto bW
	}
	hb = bw
	hc = by
	goto ab
Z:
	gB = l & 65535
	if gB == 0 {
		goto b5
	}
	gC = (gB + -1) & 1073741823
	gD = gC + 1
	gE = 3
	gF = gD & gE
	if uint32(gE) <= uint32(gC) {
		goto b6
	}
	ll = 0
	gM = b + 1016
b7:
	lm = ll
	bs = gM
	gN = gF
b8:
	nH = int64(*(*uint32)(unsafe.Add(a, uint32(bs))))
	ln = nH*1000000000 + lm
	*(*uint32)(unsafe.Add(a, uint32(bs))) = uint32(ln)
	lo = int64(uint64(ln) >> 32)
	gO = gN + -1
	if gO != 0 {
		lm = lo
		bs = bs + 4
		gN = gO
		goto b8
	}
	et = lo
b9:
	di = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	if et == 0 {
		at = di
		goto ca
	}
	if 124 < uint32(di) {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b+1016+di<<2))) = base.I32_wrap_i64(et)
	mJ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	gP = mJ + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+1516)) = uint16(gP)
	at = gP
ca:
	gQ = at & 65535
	gR = 0
	gS = base.B2i32(d != gR)
	if d == gR {
		b7 = d
		aC = at
		b8 = gS
		b9 = gQ
		goto e
	}
	if at&65535 == 0 {
		b7 = d
		aC = at
		b8 = gS
		b9 = gQ
		goto e
	}
	gT = d
	bt = b + 1016
	dj = 1
cc:
	dk = *(*int32)(unsafe.Add(a, uint32(bt)))
	dl = dk + gT
	*(*int32)(unsafe.Add(a, uint32(bt))) = dl
	au = base.B2i32(uint32(dl) < uint32(dk))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	if uint32(dl) < uint32(dk) {
		goto cd
	}
	b7 = au
	aC = av
	b8 = au
	b9 = av
	goto e
b6:
	lg = 0
	C = b + 1016
	gG = gD & 2147483644
ce:
	nD = int64(*(*uint32)(unsafe.Add(a, uint32(C))))
	cj = 1000000000
	lh = nD*cj + lg
	*(*uint32)(unsafe.Add(a, uint32(C))) = uint32(lh)
	gH = C + 4
	nE = int64(*(*uint32)(unsafe.Add(a, uint32(gH))))
	ck = 32
	li = nE*cj + int64(uint64(lh)>>(uint(ck)%64))
	*(*uint32)(unsafe.Add(a, uint32(gH))) = uint32(li)
	gI = C + 8
	nF = int64(*(*uint32)(unsafe.Add(a, uint32(gI))))
	lj = nF*cj + int64(uint64(li)>>(uint(ck)%64))
	*(*uint32)(unsafe.Add(a, uint32(gI))) = uint32(lj)
	gJ = C + 12
	nG = int64(*(*uint32)(unsafe.Add(a, uint32(gJ))))
	lk = nG*cj + int64(uint64(lj)>>(uint(ck)%64))
	*(*uint32)(unsafe.Add(a, uint32(gJ))) = uint32(lk)
	es = int64(uint64(lk) >> (uint(ck) % 64))
	gK = C + 16
	gL = gG + -4
	if gL != 0 {
		lg = es
		C = gK
		gG = gL
		goto ce
	}
	if gF == 0 {
		et = es
		goto b9
	}
	ll = es
	gM = gK
	goto b7
b5:
	dh = 0
	if d == dh {
		l = dh
		r = B
		Q = X
		goto h
	}
	kd = d
	ke = dh
	goto C
cb:
	Fn8672(m, 19631636, 43, 20091244)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	if uint32(dj) < uint32(av) {
		gT = au
		bt = bt + 4
		dj = dj + 1
		goto cc
	}
	b7 = au
	aC = av
	b8 = au
	b9 = av
	goto e
bX:
	lp = 0
	D = b + 1016
	gX = gV & 2147483644
cf:
	nI = int64(*(*uint32)(unsafe.Add(a, uint32(D))))
	lq = aF*nI + lp
	*(*uint32)(unsafe.Add(a, uint32(D))) = uint32(lq)
	gY = D + 4
	nJ = int64(*(*uint32)(unsafe.Add(a, uint32(gY))))
	cl = 32
	lr = aF*nJ + int64(uint64(lq)>>(uint(cl)%64))
	*(*uint32)(unsafe.Add(a, uint32(gY))) = uint32(lr)
	gZ = D + 8
	nK = int64(*(*uint32)(unsafe.Add(a, uint32(gZ))))
	ls = aF*nK + int64(uint64(lr)>>(uint(cl)%64))
	*(*uint32)(unsafe.Add(a, uint32(gZ))) = uint32(ls)
	g0 = D + 12
	nL = int64(*(*uint32)(unsafe.Add(a, uint32(g0))))
	lt = aF*nL + int64(uint64(ls)>>(uint(cl)%64))
	*(*uint32)(unsafe.Add(a, uint32(g0))) = uint32(lt)
	eu = int64(uint64(lt) >> (uint(cl) % 64))
	g1 = D + 16
	g2 = gX + -4
	if g2 != 0 {
		lp = eu
		D = g1
		gX = g2
		goto cf
	}
	if gW == 0 {
		ev = eu
		goto b0
	}
	lu = eu
	g3 = g1
	goto bY
b2:
	Fn8672(m, 19631636, 43, 20091260)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	if uint32(do) < uint32(ay) {
		ha = ax
		bv = bv + 4
		do = do + 1
		goto b3
	}
	bw = ax
	az = ay
	bx = ax
	by = ay
	goto t
I:
	if mP == 0 {
		goto cg
	}
	g = 770
	goto a
J:
	if mR == 0 {
		goto ch
	}
	g = 770
	goto a
K:
	if mT == 0 {
		goto ci
	}
	g = 770
	goto a
ae:
	ia = 770
	dF = 0
	ib = E & 65535
	if ib == dF {
		e = ia
		f = dF
		goto b
	}
	ic = (ib + -1) & 1073741823
	id = ic + 1
	ie = 3
	ig = id & ie
	if uint32(ie) <= uint32(ic) {
		goto cj
	}
	l8 = 0
	in = b + 1016
ck:
	io = ig
	l9 = l8
	bP = in
cl:
	n8 = int64(*(*uint32)(unsafe.Add(a, uint32(bP))))
	ma = n8*10 + l9
	*(*uint32)(unsafe.Add(a, uint32(bP))) = uint32(ma)
	mb = int64(uint64(ma) >> 32)
	ip = io + -1
	if ip != 0 {
		io = ip
		l9 = mb
		bP = bP + 4
		goto cl
	}
	eD = mb
cm:
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	if eD == 0 {
		ir = dG
		goto cn
	}
	if 124 < uint32(dG) {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(b+1016+dG<<2))) = base.I32_wrap_i64(eD)
	mU = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	iq = mU + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+1516)) = uint16(iq)
	ir = iq
cn:
	if ir&65535 == 0 {
		e = ia
		f = dF
		goto b
	}
	is = 1
	bQ = b + 1016
	dH = is
	it = is
cp:
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = bR + it
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	mV = base.B2i32(uint32(bR) <= uint32(bS))
	if uint32(bR) <= uint32(bS) {
		goto cq
	}
	if uint32(dH) < uint32(dI) {
		bQ = bQ + 4
		dH = dH + 1
		it = base.B2i32(uint32(bS) < uint32(bR))
		goto cp
	}
cq:
	if mV == 0 {
		goto cr
	}
	g = 770
	goto a
ad:
	bA = 0 - bz
cs:
	if uint32(k) <= uint32(bA) {
		goto ct
	}
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(ae+bA))))
	if mM == 48 {
		bA = bA + 1
		goto cs
	}
	he = 770
	ds = 0
	hf = E & 65535
	if hf == ds {
		e = he
		f = ds
		goto b
	}
	hg = (hf + -1) & 1073741823
	hh = hg + 1
	hi = 3
	hj = hh & hi
	if uint32(hi) <= uint32(hg) {
		goto cu
	}
	lV = 0
	h3 = b + 1016
cv:
	h4 = hj
	lW = lV
	bL = h3
cw:
	n3 = int64(*(*uint32)(unsafe.Add(a, uint32(bL))))
	lX = n3*10 + lW
	*(*uint32)(unsafe.Add(a, uint32(bL))) = uint32(lX)
	lY = int64(uint64(lX) >> 32)
	h5 = h4 + -1
	if h5 != 0 {
		h4 = h5
		lW = lY
		bL = bL + 4
		goto cw
	}
	eB = lY
cx:
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	if eB == 0 {
		h7 = dC
		goto cy
	}
	if 124 < uint32(dC) {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(b+1016+dC<<2))) = base.I32_wrap_i64(eB)
	mS = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	h6 = mS + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+1516)) = uint16(h6)
	h7 = h6
cy:
	if h7&65535 == 0 {
		e = he
		f = ds
		goto b
	}
	h8 = 1
	dD = h8
	bM = b + 1016
	h9 = h8
cA:
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = bN + h9
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	mT = base.B2i32(uint32(bN) <= uint32(bO))
	if uint32(bN) <= uint32(bO) {
		goto K
	}
	if uint32(dD) < uint32(dE) {
		dD = dD + 1
		bM = bM + 4
		h9 = base.B2i32(uint32(bO) < uint32(bN))
		goto cA
	}
	goto K
cu:
	lQ = 0
	H = b + 1016
	hX = hh & 2147483644
cB:
	nZ = int64(*(*uint32)(unsafe.Add(a, uint32(H))))
	cq = 10
	lR = nZ*cq + lQ
	*(*uint32)(unsafe.Add(a, uint32(H))) = uint32(lR)
	hY = H + 4
	n0 = int64(*(*uint32)(unsafe.Add(a, uint32(hY))))
	cr = 32
	lS = n0*cq + int64(uint64(lR)>>(uint(cr)%64))
	*(*uint32)(unsafe.Add(a, uint32(hY))) = uint32(lS)
	hZ = H + 8
	n1 = int64(*(*uint32)(unsafe.Add(a, uint32(hZ))))
	lT = n1*cq + int64(uint64(lS)>>(uint(cr)%64))
	*(*uint32)(unsafe.Add(a, uint32(hZ))) = uint32(lT)
	h0 = H + 12
	n2 = int64(*(*uint32)(unsafe.Add(a, uint32(h0))))
	lU = n2*cq + int64(uint64(lT)>>(uint(cr)%64))
	*(*uint32)(unsafe.Add(a, uint32(h0))) = uint32(lU)
	eA = int64(uint64(lU) >> (uint(cr) % 64))
	h1 = H + 16
	h2 = hX + -4
	if h2 != 0 {
		lQ = eA
		H = h1
		hX = h2
		goto cB
	}
	if hj == 0 {
		eB = eA
		goto cx
	}
	lV = eA
	h3 = h1
	goto cv
ct:
	hk = 769
	if i == 0 {
		g = hk
		goto a
	}
	bB = 0
	dt = i
cC:
	if 7 < uint32(h+bB) {
		goto cD
	}
	bC = 0 - bB
cE:
	if uint32(h) <= uint32(bC) {
		g = hk
		goto a
	}
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(i+bC))))
	if mN == 48 {
		bC = bC + 1
		goto cE
	}
	hl = 770
	du = 0
	hm = E & 65535
	if hm == du {
		e = hl
		f = du
		goto b
	}
	hn = (hm + -1) & 1073741823
	ho = hn + 1
	hp = 3
	hq = ho & hp
	if uint32(hp) <= uint32(hn) {
		goto cF
	}
	lD = 0
	hx = b + 1016
cG:
	hy = hq
	lE = lD
	bD = hx
cH:
	nS = int64(*(*uint32)(unsafe.Add(a, uint32(bD))))
	lF = nS*10 + lE
	*(*uint32)(unsafe.Add(a, uint32(bD))) = uint32(lF)
	lG = int64(uint64(lF) >> 32)
	hz = hy + -1
	if hz != 0 {
		hy = hz
		lE = lG
		bD = bD + 4
		goto cH
	}
	ex = lG
cI:
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	if ex == 0 {
		hB = dv
		goto cJ
	}
	if 124 < uint32(dv) {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(b+1016+dv<<2))) = base.I32_wrap_i64(ex)
	mO = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	hA = mO + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+1516)) = uint16(hA)
	hB = hA
cJ:
	if hB&65535 == 0 {
		e = hl
		f = du
		goto b
	}
	hC = 1
	dw = hC
	bE = b + 1016
	hD = hC
cL:
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = bF + hD
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	mP = base.B2i32(uint32(bF) <= uint32(bG))
	if uint32(bF) <= uint32(bG) {
		goto I
	}
	if uint32(dw) < uint32(dx) {
		dw = dw + 1
		bE = bE + 4
		hD = base.B2i32(uint32(bG) < uint32(bF))
		goto cL
	}
	goto I
cM:
	hE = 770
	dy = 0
	hF = E & 65535
	if hF == dy {
		e = hE
		f = dy
		goto b
	}
	hG = (hF + -1) & 1073741823
	hH = hG + 1
	hI = 3
	hJ = hH & hI
	if uint32(hI) <= uint32(hG) {
		goto cN
	}
	lM = 0
	hQ = b + 1016
cO:
	hR = hJ
	lN = lM
	bH = hQ
cP:
	nY = int64(*(*uint32)(unsafe.Add(a, uint32(bH))))
	lO = nY*10 + lN
	*(*uint32)(unsafe.Add(a, uint32(bH))) = uint32(lO)
	lP = int64(uint64(lO) >> 32)
	hS = hR + -1
	if hS != 0 {
		hR = hS
		lN = lP
		bH = bH + 4
		goto cP
	}
	ez = lP
cQ:
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	if ez == 0 {
		hU = dz
		goto cR
	}
	if 124 < uint32(dz) {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(b+1016+dz<<2))) = base.I32_wrap_i64(ez)
	mQ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	hT = mQ + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+1516)) = uint16(hT)
	hU = hT
cR:
	if hU&65535 == 0 {
		e = hE
		f = dy
		goto b
	}
	hV = 1
	dA = hV
	bI = b + 1016
	hW = hV
cT:
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = bJ + hW
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	mR = base.B2i32(uint32(bJ) <= uint32(bK))
	if uint32(bJ) <= uint32(bK) {
		goto J
	}
	if uint32(dA) < uint32(dB) {
		dA = dA + 1
		bI = bI + 4
		hW = base.B2i32(uint32(bK) < uint32(bJ))
		goto cT
	}
	goto J
cD:
	nT = *(*int64)(unsafe.Add(a, uint32(dt)))
	if nT == 3472328296227680304 {
		bB = bB + -8
		dt = dt + 8
		goto cC
	}
	goto cM
cF:
	ly = 0
	F = b + 1016
	hr = ho & 2147483644
cU:
	nO = int64(*(*uint32)(unsafe.Add(a, uint32(F))))
	cm = 10
	lz = nO*cm + ly
	*(*uint32)(unsafe.Add(a, uint32(F))) = uint32(lz)
	hs = F + 4
	nP = int64(*(*uint32)(unsafe.Add(a, uint32(hs))))
	cn = 32
	lA = nP*cm + int64(uint64(lz)>>(uint(cn)%64))
	*(*uint32)(unsafe.Add(a, uint32(hs))) = uint32(lA)
	ht = F + 8
	nQ = int64(*(*uint32)(unsafe.Add(a, uint32(ht))))
	lB = nQ*cm + int64(uint64(lA)>>(uint(cn)%64))
	*(*uint32)(unsafe.Add(a, uint32(ht))) = uint32(lB)
	hu = F + 12
	nR = int64(*(*uint32)(unsafe.Add(a, uint32(hu))))
	lC = nR*cm + int64(uint64(lB)>>(uint(cn)%64))
	*(*uint32)(unsafe.Add(a, uint32(hu))) = uint32(lC)
	ew = int64(uint64(lC) >> (uint(cn) % 64))
	hv = F + 16
	hw = hr + -4
	if hw != 0 {
		ly = ew
		F = hv
		hr = hw
		goto cU
	}
	if hq == 0 {
		ex = ew
		goto cI
	}
	lD = ew
	hx = hv
	goto cG
cK:
	Fn8672(m, 19631636, 43, 20091276)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	lH = 0
	G = b + 1016
	hK = hH & 2147483644
cV:
	nU = int64(*(*uint32)(unsafe.Add(a, uint32(G))))
	co = 10
	lI = nU*co + lH
	*(*uint32)(unsafe.Add(a, uint32(G))) = uint32(lI)
	hL = G + 4
	nV = int64(*(*uint32)(unsafe.Add(a, uint32(hL))))
	cp = 32
	lJ = nV*co + int64(uint64(lI)>>(uint(cp)%64))
	*(*uint32)(unsafe.Add(a, uint32(hL))) = uint32(lJ)
	hM = G + 8
	nW = int64(*(*uint32)(unsafe.Add(a, uint32(hM))))
	lK = nW*co + int64(uint64(lJ)>>(uint(cp)%64))
	*(*uint32)(unsafe.Add(a, uint32(hM))) = uint32(lK)
	hN = G + 12
	nX = int64(*(*uint32)(unsafe.Add(a, uint32(hN))))
	lL = nX*co + int64(uint64(lK)>>(uint(cp)%64))
	*(*uint32)(unsafe.Add(a, uint32(hN))) = uint32(lL)
	ey = int64(uint64(lL) >> (uint(cp) % 64))
	hO = G + 16
	hP = hK + -4
	if hP != 0 {
		lH = ey
		G = hO
		hK = hP
		goto cV
	}
	if hJ == 0 {
		ez = ey
		goto cQ
	}
	lM = ey
	hQ = hO
	goto cO
cS:
	Fn8672(m, 19631636, 43, 20091276)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	Fn8672(m, 19631636, 43, 20091292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	lZ = 0
	I = b + 1016
	ih = id & 2147483644
cW:
	n4 = int64(*(*uint32)(unsafe.Add(a, uint32(I))))
	cs = 10
	l4 = n4*cs + lZ
	*(*uint32)(unsafe.Add(a, uint32(I))) = uint32(l4)
	ii = I + 4
	n5 = int64(*(*uint32)(unsafe.Add(a, uint32(ii))))
	ct = 32
	l5 = n5*cs + int64(uint64(l4)>>(uint(ct)%64))
	*(*uint32)(unsafe.Add(a, uint32(ii))) = uint32(l5)
	ij = I + 8
	n6 = int64(*(*uint32)(unsafe.Add(a, uint32(ij))))
	l6 = n6*cs + int64(uint64(l5)>>(uint(ct)%64))
	*(*uint32)(unsafe.Add(a, uint32(ij))) = uint32(l6)
	ik = I + 12
	n7 = int64(*(*uint32)(unsafe.Add(a, uint32(ik))))
	l7 = n7*cs + int64(uint64(l6)>>(uint(ct)%64))
	*(*uint32)(unsafe.Add(a, uint32(ik))) = uint32(l7)
	eC = int64(uint64(l7) >> (uint(ct) % 64))
	il = I + 16
	im = ih + -4
	if im != 0 {
		lZ = eC
		I = il
		ih = im
		goto cW
	}
	if ig == 0 {
		eD = eC
		goto cm
	}
	l8 = eC
	in = il
	goto ck
co:
	Fn8672(m, 19631636, 43, 20091292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	if uint32(dI) < 125 {
		Y = dI
		goto d
	}
	Fn8672(m, 19631636, 43, 20091292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	if uint32(dE) < 125 {
		Y = dE
		goto d
	}
	Fn8672(m, 19631636, 43, 20091292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	if uint32(dB) < 125 {
		Y = dB
		goto d
	}
	Fn8672(m, 19631636, 43, 20091276)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	if 125 <= uint32(dx) {
		goto aK
	}
	Y = dx
	goto d
ay:
	j5 = 2
	b4 = b3 << (uint(j5) % 32)
	b5 = b2 << (uint(j5) % 32)
cX:
	d6 = 0
	if b5 == d6 {
		aB = d6
		goto k
	}
	if b4 == 0 {
		aB = d6
		goto k
	}
	j6 = -4
	d7 = *(*int32)(unsafe.Add(a, uint32(b+508+b5)))
	d8 = *(*int32)(unsafe.Add(a, uint32(b+1012+b4)))
	if d7 == d8 {
		b4 = b4 + j6
		b5 = b5 + j6
		goto cX
	}
	aB = base.B2i32(uint32(d8) < uint32(d7)) - base.B2i32(uint32(d7) < uint32(d8))
	goto k
E:
	Fn8672(m, 19631636, 43, 20091388)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn8672(m, 19631636, 43, 20091404)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	d0 = int32(uint32(aA) >> 5)
	if d0 == 0 {
		goto c
	}
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	jX = d0 + d1
	if 125 < uint32(jX) {
		goto L
	}
	if d1 == 0 {
		goto c
	}
	jY = 2
	d2 = d0 << (uint(jY) % 32)
	jZ = d1 << (uint(jY) % 32)
	if jZ == 0 {
		goto cY
	}
	j0 = b + 1016
	base.MemoryCopy(m, j0+d2, j0, jZ)
cY:
	if d2 == 0 {
		goto cZ
	}
	base.MemoryFill(m, b+1016, int32(0), d2)
cZ:
	*(*uint16)(unsafe.Add(a, uint32(b)+1516)) = uint16(jX)
	goto c
v:
	mi = int64(uint64(cv) >> 11)
	mj = cv & 2047
	mk = 1024
	jU = base.B2i32(mj == mk)
	ml = mi + base.I64_extend_i32_u(base.B2i32(uint64(mk) < uint64(mj))|jU&dZ|jU&base.I32_wrap_i64(mi))
	if uint64(ml) < 9007199254740992 {
		goto c0
	}
	jV = 1023
c1:
	b1 = jV + (dY - dX)
	m9 = base.B2i32(2046 < uint32(b1))
	if 2046 < uint32(b1) {
		goto c2
	}
	jW = b1
c3:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = jW
	if 2046 < uint32(b1) {
		goto c4
	}
	mm = ml & 4503599627370495
c5:
	*(*int64)(unsafe.Add(a, uint32(l0))) = mm
	goto aJ
w:
	m8 = *(*int32)(unsafe.Add(a, uint32(b+8+ad<<2+-4)))
	dX = base.I32_clz(m8)
	cv = eJ
	dY = ad << 5
	dZ = dW
	goto v
x:
	eJ = eI
	dW = 0
	goto w
c6:
	mh = *(*int64)(unsafe.Add(a, uint32(b)+8))
	eI = mh << (uint(base.I64_clz(mh)) % 64)
	goto x
c7:
	jT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eI = base.I64_extend_i32_u(jT) << (uint(base.I64_extend_i32_u(base.I32_clz(jT)^32)) % 64)
	goto x
y:
	Fn8672(m, 19631636, 43, 20091420)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+508)))
	dS = int32(uint32(Z) >> 5)
	if dS != 0 {
		goto c8
	}
	jM = bZ
c9:
	ad = jM & 65535
	switch ad {
	case 0:
		dX = ad
		cv = 0
		dY = ad
		dZ = 0
		goto v
	case 1:
		goto c7
	case 2:
		goto c6
	default:
	}
	jN = ad << 2
	jO = b + 8 + jN
	jP = *(*int32)(unsafe.Add(a, uint32(jO+-4)))
	jQ = base.I32_clz(jP)
	jR = 32
	mf = base.I64_extend_i32_u(jQ ^ jR)
	mg = *(*int64)(unsafe.Add(a, uint32(jO+-12)))
	eH = base.I64_extend_i32_u(jP)<<(uint(mf)%64) | int64(uint64(mg)>>(uint(base.I64_extend_i32_u(jR-jQ))%64))
	jS = 1
	if mg<<(uint(mf)%64) != 0 {
		eJ = eH
		dW = jS
		goto w
	}
	b0 = jN
da:
	if b0 == 12 {
		eI = eH
		goto x
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(b+-8+b0)))
	if m7 == 0 {
		b0 = b0 + -4
		goto da
	}
	eJ = eH
	dW = jS
	goto w
ar:
	Fn8672(m, 19631636, 43, 20091372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m4 = Fn12205(m, b+8, Z)
	a = m.M
	if m4 == 0 {
		goto y
	}
	O = Z & 31
	if O == 0 {
		goto z
	}
	ac = 32 - O
	jn = int32(*(*uint16)(unsafe.Add(a, uint32(b)+508)))
	if jn != 0 {
		goto db
	}
	dR = 0
M:
	jH = int32(uint32(dR) >> (uint(ac) % 32))
	if jH == 0 {
		goto z
	}
	jI = int32(*(*uint16)(unsafe.Add(a, uint32(b)+508)))
	if 124 < uint32(jI) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b+8+jI<<2))) = jH
	m5 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+508)))
	m6 = m5 + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+508)) = uint16(m6)
	goto z
ah:
	if 2035 < l3 {
		goto dc
	}
	mc = int64(uint64(l2)>>11) & 4503599627370495
dd:
	ix = 2036
	if l3 < ix {
		goto de
	}
	iy = ix
df:
	eF = mc
	iz = iy + 11
	goto am
ai:
	iw = iu
	goto aj
ak:
	eE = 0
	goto al
dc:
	mc = 0
	goto dd
de:
	iy = l3
	goto df
an:
	eG = md
	goto ao
ap:
	iB = iA
	goto aq
av:
	ab = 32 - J
	i1 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1012)))
	if i1 != 0 {
		goto dg
	}
	dP = 0
N:
	jl = int32(uint32(dP) >> (uint(ab) % 32))
	if jl == 0 {
		goto D
	}
	jm = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1012)))
	if 124 < uint32(jm) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b+512+jm<<2))) = jl
	m2 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1012)))
	m3 = m2 + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+1012)) = uint16(m3)
	goto D
au:
	K = aA & 31
	if K == 0 {
		goto u
	}
	aa = 32 - K
	iF = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	if iF != 0 {
		goto dh
	}
	dN = 0
O:
	iZ = int32(uint32(dN) >> (uint(aa) % 32))
	if iZ == 0 {
		goto u
	}
	i0 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	if 124 < uint32(i0) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b+1016+i0<<2))) = iZ
	m0 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	m1 = m0 + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+1516)) = uint16(m1)
	goto u
as:
	iD = -1074
	goto at
dh:
	iG = (iF + -1) & 1073741823
	iH = iG + 1
	iI = 3
	iJ = iH & iI
	if uint32(iI) <= uint32(iG) {
		goto di
	}
	iU = b + 1016
	iV = 0
dj:
	bU = iU
	iW = iV
	iX = iJ
dk:
	dM = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = int32(int64(int32(uint32(iW)>>(uint(aa)%32))) | int64(dM<<(uint(K)%32)))
	iY = iX + -1
	if iY != 0 {
		bU = bU + 4
		iW = dM
		iX = iY
		goto dk
	}
	dN = dM
	goto O
di:
	L = b + 1016
	iK = 0
	iL = iH & 2147483644
dl:
	iM = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = int32(int64(iM<<(uint(K)%32)) | int64(int32(uint32(iK)>>(uint(aa)%32))))
	iN = L + 4
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = int32(int64(iO<<(uint(K)%32)) | int64(int32(uint32(iM)>>(uint(aa)%32))))
	iP = L + 8
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = int32(int64(iQ<<(uint(K)%32)) | int64(int32(uint32(iO)>>(uint(aa)%32))))
	iR = L + 12
	bT = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = int32(int64(bT<<(uint(K)%32)) | int64(int32(uint32(iQ)>>(uint(aa)%32))))
	iS = L + 16
	iT = iL + -4
	if iT != 0 {
		L = iS
		iK = bT
		iL = iT
		goto dl
	}
	if iJ == 0 {
		dN = bT
		goto O
	}
	iU = iS
	iV = bT
	goto dj
dg:
	i2 = (i1 + -1) & 1073741823
	i3 = i2 + 1
	i4 = 3
	i5 = i3 & i4
	if uint32(i4) <= uint32(i2) {
		goto dm
	}
	jg = b + 512
	jh = 0
dn:
	bW = jg
	ji = jh
	jj = i5
do:
	dO = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = int32(int64(int32(uint32(ji)>>(uint(ab)%32))) | int64(dO<<(uint(J)%32)))
	jk = jj + -1
	if jk != 0 {
		bW = bW + 4
		ji = dO
		jj = jk
		goto do
	}
	dP = dO
	goto N
dm:
	N = b + 512
	i6 = 0
	i7 = i3 & 2147483644
dp:
	i8 = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = int32(int64(i8<<(uint(J)%32)) | int64(int32(uint32(i6)>>(uint(ab)%32))))
	i9 = N + 4
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = int32(int64(ja<<(uint(J)%32)) | int64(int32(uint32(i8)>>(uint(ab)%32))))
	jb = N + 8
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = int32(int64(jc<<(uint(J)%32)) | int64(int32(uint32(ja)>>(uint(ab)%32))))
	jd = N + 12
	bV = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = int32(int64(bV<<(uint(J)%32)) | int64(int32(uint32(jc)>>(uint(ab)%32))))
	je = N + 16
	jf = i7 + -4
	if jf != 0 {
		N = je
		i6 = bV
		i7 = jf
		goto dp
	}
	if i5 == 0 {
		dP = bV
		goto N
	}
	jg = je
	jh = bV
	goto dn
db:
	jo = (jn + -1) & 1073741823
	jp = jo + 1
	jq = 3
	jr = jp & jq
	if uint32(jq) <= uint32(jo) {
		goto dq
	}
	jC = b + 8
	jD = 0
dr:
	bY = jC
	jE = jD
	jF = jr
ds:
	dQ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = int32(int64(int32(uint32(jE)>>(uint(ac)%32))) | int64(dQ<<(uint(O)%32)))
	jG = jF + -1
	if jG != 0 {
		bY = bY + 4
		jE = dQ
		jF = jG
		goto ds
	}
	dR = dQ
	goto M
dq:
	P = b + 8
	js = 0
	jt = jp & 2147483644
dt:
	ju = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = int32(int64(ju<<(uint(O)%32)) | int64(int32(uint32(js)>>(uint(ac)%32))))
	jv = P + 4
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = int32(int64(jw<<(uint(O)%32)) | int64(int32(uint32(ju)>>(uint(ac)%32))))
	jx = P + 8
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = int32(int64(jy<<(uint(O)%32)) | int64(int32(uint32(jw)>>(uint(ac)%32))))
	jz = P + 12
	bX = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = int32(int64(bX<<(uint(O)%32)) | int64(int32(uint32(jy)>>(uint(ac)%32))))
	jA = P + 16
	jB = jt + -4
	if jB != 0 {
		P = jA
		js = bX
		jt = jB
		goto dt
	}
	if jr == 0 {
		dR = bX
		goto M
	}
	jC = jA
	jD = bX
	goto dr
c8:
	dT = dS + bZ
	if 125 < uint32(dT) {
		goto y
	}
	if bZ == 0 {
		dU = 0
		dX = dU
		cv = 0
		dY = dU
		dZ = dU
		goto v
	}
	jJ = 2
	dV = dS << (uint(jJ) % 32)
	jK = bZ << (uint(jJ) % 32)
	if jK == 0 {
		goto du
	}
	jL = b + 8
	base.MemoryCopy(m, jL+dV, jL, jK)
du:
	if dV == 0 {
		goto dv
	}
	base.MemoryFill(m, b+8, int32(0), dV)
dv:
	*(*uint16)(unsafe.Add(a, uint32(b)+508)) = uint16(dT)
	jM = dT
	goto c9
c0:
	jV = 1022
	goto c1
c2:
	jW = 2047
	goto c3
c4:
	mm = 0
	goto c5
az:
	mq = 0
	j9 = 1 - l3
	ka = 64
	if j9 < ka {
		goto dw
	}
	kb = ka
dx:
	if l3 < -62 {
		goto dy
	}
	eL = int64(uint64(l2) >> (uint(base.I64_extend_i32_u(kb)) % 64))
dz:
	switch aB & 255 {
	case 0:
		goto dA
	case 1:
		goto dB
	default:
		eM = mq
	}
P:
	mr = eM + eL
	ms = mr
	kc = base.B2i32(4503599627370495 < uint64(mr))
	goto aI
aB:
	eK = 1
	goto F
aA:
	eK = mn & 1
	goto F
aC:
	j7 = 11
	goto aD
aE:
	mp = 0
	goto aF
aG:
	j8 = 2047
	goto aH
dw:
	kb = j9
	goto dx
dy:
	eL = mq
	goto dz
dB:
	eM = 1
	goto P
dA:
	eM = eL & 1
	goto P
}
