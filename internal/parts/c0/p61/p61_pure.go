//go:build !arm64 && !amd64

package p61

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p60"
	"unsafe"
)

func Fn639(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, h, e, i, f, j, g, k, c int32
	d = 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != h {
		c = d
		goto a
	}
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = l1 + 16
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i != j {
		c = d
		goto a
	}
	g = 1
	if b == g {
		goto b
	}
	k = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if k != 0 {
		c = g
		goto a
	}
b:
	c = 0
a:
	return c
}
func Fn897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cf, gc, b, cg, aG, ch, ba, ci, bb, cj, bc, ck, bd, gd, ge, be int32
	var cl, bf, cm, bg, cn, aH, gf, gg, gh, bh, gi, gj, co, cp, bi, bj int32
	var gk, bk, bl, K, L, gl, gm, gn, gp, cq, i, c, cr, cs, bm, ct int32
	var gq, gr, N, bn, cu, cv, cw, gs, gt, gu, gv, gw, gx, gy, gz, cx int32
	var cy, gA, I, x, d, cz, cA, gB, gC, cB, bo, ab, aI, bp, cC, cD int32
	var cE, aJ, gD, gE, cF, gF, bq, br, cG, cH, cI, D, gG, j, O, P int32
	var gH, gI, Q, cJ, cK, cL, cM, k, cN, cO, aK, cP, cQ, gJ, gK, cR int32
	var gL, gM, gN, l, cS, R, bs, cT, y, cU, cV, cW, cX, cY, aL, cZ int32
	var c0, bt, gO, gP, c1, c2, gQ, gR, gS, S, aM, c3, c4, c5, c6, c7 int32
	var c8, gT, bu, gU, ac, c9, da, gV, gW, gX, bv, gY, bw, db, gZ, g0 int32
	var aN, dc, g1, bx, g2, ad, dd, de, g3, g4, g5, df, A, T, dg, g6 int32
	var g7, g8, ae, dh, di, dj, g9, ha, by, bz, dk, dl, dm, dn, af, U int32
	var do, dp, dq, dr, ds, dt, du, dv, dw, aO, ag, dx, dy, dz, dA, bA int32
	var F, bB, V, hb, hc, hd, ah, dB, dC, he, hf, aP, bC, dD, dE, dF int32
	var dG, ai, W, dH, dI, aQ, dJ, dK, dL, dM, dN, dO, dP, bD, dQ, dR int32
	var dS, z, dT, dU, hg, bE, hh, aj, dV, dW, hi, hj, hk, dX, E, hl int32
	var hm, aR, bF, dY, dZ, d0, d1, ak, d2, d3, d4, G, aS, d5, d6, bG int32
	var d7, d8, d9, hn, bH, ho, al, ea, eb, hp, hq, hr, bI, H, hs, ht int32
	var aT, bJ, ec, ed, ee, ef, am, eg, X, eh, an, ei, ej, ek, el, bK int32
	var em, en, hu, bL, hv, ao, eo, ep, hw, hx, hy, eq, B, er, es, ap int32
	var hz, hA, aU, bM, et, eu, ev, ew, aq, ex, ey, ez, bN, aV, eA, eB int32
	var eC, eD, eE, eF, eG, eH, bO, eI, bP, aW, aX, bQ, bR, bS, eJ, hB int32
	var bT, hC, ar, eK, aY, eL, hD, hE, hF, eM, C, bU, eN, as, hG, hH int32
	var bV, bW, eO, eP, eQ, eR, eS, Y, at, eT, hI, hJ, eU, eV, eW, eX int32
	var eY, eZ, e0, e1, bX, bY, bZ, e2, e3, e4, e5, e6, e7, b0, e8, au int32
	var e9, fa, fb, fc, av, fd, fe, ff, J, aZ, fg, fh, fi, fj, b1, b2 int32
	var b3, b4, b5, b6, fk, Z, b7, b8, b9, ca, cb, cc, cd, ce, fl, fm int32
	var fn, fo, fp, fq, fr, fs, ft, aa, e, f, n, o, g, p, q, h int32
	var r, s, t, u, v, w, a0, fu, fv, fw, fx, fy, fz, fA, fB, fC int32
	var fD, fE, aw, a1, a2, ax, ay, az, aA, aB, aC, aD, fF, fG, fH, fI int32
	var fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, a3, fX int32
	var fY, a4, fZ, f0, a5, f1, f2, aE, a6, hK, hL, hM, a7, f3, f4, a8 int32
	var f5, f6, a9, f7, f8, f9, aF int32
	var hN, hO, hP, hQ, ga, gb int64
	var hR float64
	_, _ = gh, hM
	cf = 0
	gc = m.G0
	b = gc - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	cg = m.G1
	hN = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hO
	if l3 == cf {
		goto J
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aG < 0 {
		goto e
	}
	if aG == 0 {
		goto J
	}
	ch = l1 + l2<<2
	switch l2 {
	case 0:
		goto aO
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto aP
	default:
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aH + 91880
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aH + 24710
	gf = m.G10
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_Format(m, gg, aH+98279, b)
	a = m.M
f:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a8 == 0 {
		goto j
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < f5 {
		goto j
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = f6
	if f6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
j:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a9 == 0 {
		goto k
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < f7 {
		goto k
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = f8
	if f8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
k:
	f9 = m.G1
	Fn393(m, f9+91869, 5855, f9+1936)
	a = m.M
	aF = 0
g:
	m.G0 = b + 96
	return aF
e:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a7 == 0 {
		goto f
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < f3 {
		goto f
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = f4
	if f4 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a6 + 91880
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a6 + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a6 + 24710
	hK = m.G10
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = m.Env.PyErr_Format(m, hL, a6+98279, b+32)
	a = m.M
	goto e
aR:
	aE = L + 2
	goto b
aS:
	aE = L + 3
	goto b
aT:
	aE = l2 + bj
	goto b
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)+88))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cr {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cr + 1
aU:
	cs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cs {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cs + 1
aV:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ct = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gq = m.G36
	gr = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[2])))
	if ct != gq {
		goto aW
	}
	bn = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bn&1 == 0 {
		goto aX
	}
	cu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cu {
		d = N
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cu + 1
	d = N
M:
	cz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cz {
		goto N
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cA
	if cA != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	gB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gC = m.G17
	if gB != gC {
		goto aY
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cB {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cB + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	ab = c
a0:
	aI = 0
	bp = 5868
	cC = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if cC == -1 {
		bq = aI
		br = bp
		goto l
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cD {
		goto O
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cE
	if cE != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
O:
	aJ = m.Env.PyLong_FromSsize_t(m, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aJ
	if aJ == 0 {
		bq = aI
		br = bp
		goto l
	}
	gD = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	gE = m.G36
	if gD == gE {
		j = aJ
		goto P
	}
	cF = 0
	gF = Fn712(m, b+92)
	a = m.M
	if cF <= gF {
		goto a1
	}
	cG = cF
	cH = 0
	cI = bp
a2:
	D = 0
	e = D
	f = D
	n = c
	o = d
	g = cG
	p = D
	q = D
	h = cH
	r = cI
	s = D
	t = D
	u = D
	v = D
	w = D
a:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a0 == 0 {
		goto m
	}
	fu = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fu {
		goto m
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fv
	if fv != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
m:
	if f == 0 {
		goto n
	}
	fw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fw {
		goto n
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fx
	if fx != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if e == 0 {
		goto o
	}
	fy = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fy {
		goto o
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fz
	if fz != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if g == 0 {
		goto p
	}
	fA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fA {
		goto p
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fB
	if fB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if h == 0 {
		goto q
	}
	fC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fC {
		goto q
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fD
	if fD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	fE = m.G1
	Fn393(m, fE+91869, r, fE+1936)
	a = m.M
	aw = 0
	a1 = n
	a2 = o
	ax = p
	ay = q
	az = s
	aA = t
	aB = u
	aC = v
	aD = w
a3:
	if ax == 0 {
		goto r
	}
	fF = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fF {
		goto r
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fG
	if fG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
r:
	if aD == 0 {
		goto s
	}
	fH = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fH {
		goto s
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fI
	if fI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
s:
	if aC == 0 {
		goto t
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fJ {
		goto t
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fK
	if fK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
t:
	if aB == 0 {
		goto u
	}
	fL = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fL {
		goto u
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fM
	if fM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
u:
	if ay == 0 {
		goto v
	}
	fN = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fN {
		goto v
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fO
	if fO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
v:
	if aA == 0 {
		goto w
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fP {
		goto w
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fQ
	if fQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
w:
	if az == 0 {
		goto x
	}
	fR = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fR {
		goto x
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fS
	if fS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
x:
	fT = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fT {
		goto Q
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fU
	if fU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
Q:
	fV = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fV {
		goto R
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fW
	if fW != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
R:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a3 == 0 {
		goto y
	}
	fX = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fX {
		goto y
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fY
	if fY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
y:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a4 == 0 {
		goto z
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fZ {
		goto z
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = f0
	if f0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
z:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a5 == 0 {
		aF = aw
		goto g
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < f1 {
		aF = aw
		goto g
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = f2
	if f2 != 0 {
		aF = aw
		goto g
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	aF = aw
	goto g
S:
	co = 3
	cp = l2 & co
	if cp == co {
		bl = l2
		goto a4
	}
	bi = b + 80 + l2<<2
	bj = 0
a5:
	gk = *(*int32)(unsafe.Add(a, uint32(bi)))
	if gk == 0 {
		goto aT
	}
	bk = bj + 1
	if cp^bk != 3 {
		bi = bi + 4
		bj = bk
		goto a5
	}
	bl = l2 + bk
a4:
	if uint32(l2) < 3 {
		goto h
	}
	K = b + 80 + bl<<2
	L = bl
a6:
	gl = *(*int32)(unsafe.Add(a, uint32(K)))
	if gl == 0 {
		aE = L
		goto b
	}
	gm = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if gm != 0 {
		goto a7
	}
	aE = L + 1
	goto b
aO:
	bh = 0
	gi = m.G1
	gj = Fn529(m, l3, ch, b+64, bh, b+80, l2, aG, gi+91880, bh)
	a = m.M
	if gj < bh {
		goto e
	}
	goto S
J:
	if l2 != 3 {
		goto aQ
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cl {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cl + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cm {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cm + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cn {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cn + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bg
	goto h
K:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	ck = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ck {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = ck + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bc
	bd = 0
	gd = m.G1
	ge = Fn529(m, l3, ch, b+64, bd, b+80, l2, aG, gd+91880, bd)
	a = m.M
	if ge < bd {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto S
L:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cj {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cj + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bb
	goto K
aP:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ci {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ci + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	goto L
a7:
	gn = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if gn == 0 {
		goto aR
	}
	gp = *(*int32)(unsafe.Add(a, uint32(K+12)))
	if gp == 0 {
		goto aS
	}
	cq = L + 4
	if cq != 3 {
		K = K + 16
		L = cq
		goto a6
	}
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I
	if I != 0 {
		d = I
		goto M
	}
	x = 0
	e = x
	f = x
	n = c
	o = i
	g = x
	p = x
	q = x
	h = x
	r = 5862
	s = x
	t = x
	u = x
	v = x
	w = x
	goto a
be:
	cx = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if cv != 0 {
		goto bf
	}
	cy = cx
bg:
	gA = m.Env.PyLong_FromLong(m, cy+2)
	a = m.M
	I = gA
	goto c
aW:
	gx = m.G35
	if ct != gx {
		goto bh
	}
	hR = *(*float64)(unsafe.Add(a, uint32(i)+8))
	gy = m.Env.PyFloat_FromDouble(m, base.F64_add(hR, float64(2)))
	a = m.M
	I = gy
	goto c
aX:
	cv = bn & 2
	cw = int32(uint32(bn) >> 3)
	if cw == 1 {
		goto be
	}
	if cw != 2 {
		goto bi
	}
	hP = int64(*(*uint32)(unsafe.Add(a, uint32(i)+16)))
	hQ = int64(*(*uint32)(unsafe.Add(a, uint32(i)+12)))
	ga = hP<<30 | hQ
	if cv != 0 {
		goto bj
	}
	gb = ga
bk:
	gs = m.Env.PyLong_FromLongLong(m, gb+2)
	a = m.M
	I = gs
	goto c
bi:
	gt = m.G36
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+48))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.T0[gv].(func(*base.Module, int32, int32) int32)(m, i, N)
	a = m.M
	I = gw
	goto c
bj:
	gb = 0 - ga
	goto bk
bh:
	gz = m.Env.PyNumber_InPlaceAdd(m, i, N)
	a = m.M
	I = gz
	goto c
bf:
	cy = 0 - cx
	goto bg
P:
	O = Fn630(m, bm, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O
	if O == 0 {
		goto T
	}
	P = Fn630(m, bm, j)
	a = m.M
	if P == 0 {
		goto T
	}
	gH = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[3])))
	Q = Fn594(m, P, gI)
	a = m.M
	if Q != 0 {
		goto bl
	}
	cJ = 0
	fq = cJ
	fr = P
	fs = cJ
	ft = aI
bm:
	aa = 0
	e = fq
	f = fr
	n = c
	o = d
	g = fs
	p = j
	q = aa
	h = ft
	r = 5869
	s = aa
	t = aa
	u = aa
	v = aa
	w = aa
	goto a
a1:
	gG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	j = gG
	goto P
l:
	cG = 0
	cH = bq
	cI = br
	goto a2
aY:
	bo = m.Env.PyObject_Str(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bo
	if bo != 0 {
		ab = bo
		goto a0
	}
	bq = 0
	br = 5868
	goto l
U:
	fq = fn
	fr = 0
	fs = fo
	ft = fp
	goto bm
T:
	fm = 0
	fn = fm
	fo = fm
	fp = aI
	goto U
bl:
	cK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cK {
		goto V
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cL
	if cL != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
V:
	cM = 0
	k = Fn399(m, O, Q, cM)
	a = m.M
	if k == 0 {
		fn = Q
		fo = 0
		fp = cM
		goto U
	}
	cN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cN {
		goto W
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cO
	if cO != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
W:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK
	cP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cP {
		goto X
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cQ
	if cQ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
X:
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[4])))
	cR = Fn407(m, d, gK)
	a = m.M
	if 0 <= cR {
		goto bn
	}
	fk = 5871
bo:
	Z = 0
	b7 = Z
	b8 = Z
	b9 = Z
	ca = Z
	cb = aK
	cc = fk
	cd = Z
	ce = Z
Y:
	fl = 0
	e = b7
	f = b8
	n = c
	o = d
	g = b9
	p = j
	q = ca
	h = cb
	r = cc
	s = cd
	t = ce
	u = fl
	v = fl
	w = k
	goto a
bn:
	if cR == 0 {
		goto bp
	}
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[5])))
	gN = m.G5
	l = m.Env.PyNumber_Power(m, gM, d, gN)
	a = m.M
	if l != 0 {
		goto bq
	}
	fk = 5872
	goto bo
A:
	b6 = 0
	e = b1
	f = b2
	n = c
	o = d
	g = b3
	p = j
	q = b6
	h = b4
	r = b5
	s = b6
	t = b6
	u = y
	v = l
	w = k
	goto a
Z:
	b1 = 0
	b2 = bt
	b3 = fh
	b4 = fi
	b5 = fj
	goto A
i:
	fg = 0
	fh = fg
	fi = fg
	fj = aZ
	goto Z
aa:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	e = J
	f = J
	n = fd
	o = d
	g = J
	p = j
	q = fe
	h = J
	r = ff
	s = J
	t = J
	u = y
	v = l
	w = k
	goto a
ab:
	av = 0
	e = av
	f = av
	n = z
	o = d
	g = fa
	p = j
	q = av
	h = fb
	r = fc
	s = av
	t = av
	u = y
	v = l
	w = k
	goto a
ac:
	e9 = 0
	fa = e9
	fb = e9
	fc = 5879
	goto ab
ad:
	au = 0
	e = au
	f = au
	n = z
	o = d
	g = e8
	p = j
	q = G
	h = au
	r = 5880
	s = au
	t = au
	u = y
	v = l
	w = k
	goto a
ae:
	b0 = 0
	e = b0
	f = b0
	n = z
	o = d
	g = e5
	p = j
	q = G
	h = e6
	r = e7
	s = b0
	t = an
	u = y
	v = l
	w = k
	goto a
af:
	e5 = 0
	e6 = e3
	e7 = e4
	goto ae
ag:
	e3 = 0
	e4 = 5881
	goto af
B:
	e2 = 0
	e = e2
	f = e2
	n = bP
	o = d
	g = bX
	p = j
	q = aW
	h = bY
	r = bZ
	s = aX
	t = bQ
	u = bR
	v = bS
	w = k
	goto a
ah:
	bX = 0
	bY = aK
	bZ = 5887
	goto B
C:
	bU = 0
	eN = 5887
	as = Fn595(m, aX, aW, bU)
	a = m.M
	if as == bU {
		bX = C
		bY = bU
		bZ = eN
		goto B
	}
	hG = *(*int32)(unsafe.Add(a, uint32(C)+4))
	hH = m.G43
	if hG == hH {
		goto br
	}
	eS = b + 68
	Y = 0
	at = C
	eT = -2147483646
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hJ
	eU = Fn404(m, at, eS, eT)
	a = m.M
	if Y == 0 {
		goto D
	}
	eV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eV {
		goto D
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eW
	if eW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
D:
	eX = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eX {
		goto ai
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eY
	if eY != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ai:
	eZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eZ {
		goto aj
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = e0
	if e0 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aj:
	if eU != 0 {
		aw = eU
		a1 = bP
		a2 = d
		ax = j
		ay = aW
		az = aX
		aA = bQ
		aB = bR
		aC = bS
		aD = k
		goto a3
	}
	e1 = 0
	bX = e1
	bY = e1
	bZ = eN
	goto B
bt:
	eL = m.Env.PyErr_Occurred(m)
	a = m.M
	if eL == 0 {
		goto bu
	}
	hD = m.G11
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = m.Env.PyErr_GivenExceptionMatches(m, eL, hE)
	a = m.M
	if hF == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	eM = Fn415(m, bT)
	a = m.M
	if eM == 0 {
		goto ah
	}
	C = eM
	goto C
bv:
	aY = 0
	e = aY
	f = aY
	n = z
	o = d
	g = bO
	p = j
	q = bN
	h = aY
	r = 5882
	s = aY
	t = an
	u = y
	v = l
	w = k
	goto a
ak:
	eJ = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[7])))
	bT = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[8])))
	hC = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, hB, bT, hC)
	a = m.M
	if ar == 0 {
		goto bt
	}
	eK = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eK {
		C = ar
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = eK + 1
	C = ar
	goto C
d:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dT
	dU = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[7])))
	bE = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[9])))
	hh = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, hg, bE, hh)
	a = m.M
	if aj == dT {
		goto bw
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dV {
		E = aj
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dV + 1
	E = aj
al:
	hl = *(*int32)(unsafe.Add(a, uint32(E)+4))
	hm = m.G43
	if hl == hm {
		goto bx
	}
	ak = E
	d2 = b + 68
	d3 = 0
	d4 = -2147483646
by:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d3
	G = Fn404(m, ak, d2, d4)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aS == 0 {
		goto E
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < d5 {
		goto E
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = d6
	if d6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
E:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bG
	d7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < d7 {
		goto am
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = d8
	if d8 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
am:
	if G != 0 {
		goto bz
	}
	fa = bG
	fb = 0
	fc = 5879
	goto ab
an:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = dS
	goto d
ao:
	bB = 5877
	V = m.Env.PyNumber_Negative(m, y)
	a = m.M
	if V == 0 {
		aZ = bB
		goto i
	}
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[5])))
	hd = m.G5
	ah = m.Env.PyNumber_Power(m, hc, V, hd)
	a = m.M
	if ah != 0 {
		goto bA
	}
	fh = V
	fi = 0
	fj = bB
	goto Z
bp:
	gY = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[4])))
	db = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < db {
		aN = bw
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = db + 1
	gZ = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[4])))
	aN = g0
bB:
	dc = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[7])))
	bx = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[8])))
	g2 = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, g1, bx, g2)
	a = m.M
	if ad == 0 {
		goto bC
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dd {
		A = ad
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dd + 1
	A = ad
ap:
	T = m.Env.PyNumber_Negative(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = T
	dg = 5885
	if T == 0 {
		goto aq
	}
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[5])))
	g8 = m.G5
	ae = m.Env.PyNumber_Power(m, g7, T, g8)
	a = m.M
	if ae == 0 {
		goto aq
	}
	dh = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dh {
		goto ar
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = di
	if di != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ar:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dj
	g9 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ha = m.G43
	if g9 == ha {
		goto bD
	}
	af = A
	U = dj
	do = b + 68
	dp = -2147483646
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	dq = Fn404(m, af, do, dp)
	a = m.M
	if U == 0 {
		goto F
	}
	dr = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dr {
		goto F
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ds
	if ds != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
F:
	dt = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dt {
		goto as
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = du
	if du != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
as:
	dv = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dv {
		goto at
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dw
	if dw != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
at:
	aO = 0
	if dq != 0 {
		bP = c
		aW = aN
		aX = dq
		bQ = aO
		bR = aO
		bS = aO
		goto ak
	}
	ag = 0
	b7 = ag
	b8 = ag
	b9 = ag
	ca = aN
	cb = ag
	cc = dg
	cd = ag
	ce = aO
	goto Y
bq:
	cS = 0
	R = Fn595(m, bm, d, cS)
	a = m.M
	if R != 0 {
		goto bF
	}
	bs = 0
	cV = bs
	cW = bs
	cX = cS
	cY = bs
bG:
	aL = 0
	e = cV
	f = cW
	n = c
	o = d
	g = cX
	p = j
	q = aL
	h = cY
	r = 5873
	s = aL
	t = aL
	u = aL
	v = l
	w = k
	goto a
bH:
	cZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cZ {
		goto au
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c0
	if c0 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
au:
	bt = 0
	gO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[4])))
	c1 = Fn600(m, y, gP)
	a = m.M
	if bt <= c1 {
		goto bI
	}
	aZ = 5874
	goto i
bF:
	cT = 0
	y = Fn399(m, R, k, cT)
	a = m.M
	if y != 0 {
		goto bH
	}
	cU = 0
	cV = cU
	cW = R
	cX = cT
	cY = cU
	goto bG
bI:
	if c1 == 0 {
		goto bJ
	}
	c2 = 5875
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[5])))
	gS = m.G5
	S = m.Env.PyNumber_Power(m, gR, y, gS)
	a = m.M
	if S == 0 {
		aZ = c2
		goto i
	}
	aM = Fn577(m, c, S, 1)
	a = m.M
	if aM != 0 {
		goto bK
	}
	c3 = 0
	b1 = S
	b2 = bt
	b3 = c3
	b4 = c3
	b5 = c2
	goto A
bJ:
	c8 = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[7])))
	bu = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[8])))
	gU = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, gT, bu, gU)
	a = m.M
	if ac == 0 {
		goto bL
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c9 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = c9 + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ac
	F = ac
	goto ao
bK:
	c4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c4 {
		goto av
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c5
	if c5 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
av:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c6 {
		z = aM
		goto d
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c7
	if c7 == 0 {
		dS = aM
		goto an
	}
	z = aM
	goto d
bL:
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da == 0 {
		goto aw
	}
	gV = m.G11
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_GivenExceptionMatches(m, da, gW)
	a = m.M
	if gX != 0 {
		goto bN
	}
	fd = c
	fe = 0
	ff = 5877
	goto aa
aw:
	bv = Fn415(m, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bv
	if bv != 0 {
		F = bv
		goto ao
	}
	aZ = 5877
	goto i
bN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aw
ax:
	bA = 0
	b7 = dy
	b8 = bA
	b9 = dz
	ca = aN
	cb = aK
	cc = dA
	cd = bA
	ce = bA
	goto Y
ay:
	dx = 0
	dy = dx
	dz = dx
	dA = 5885
	goto ax
bC:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto bO
	}
	g3 = m.G11
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = m.Env.PyErr_GivenExceptionMatches(m, de, g4)
	a = m.M
	if g5 == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bO:
	df = Fn415(m, bx)
	a = m.M
	if df == 0 {
		goto ay
	}
	A = df
	goto ap
aq:
	dy = A
	dz = 0
	dA = dg
	goto ax
bD:
	by = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dk {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = dk + 1
bP:
	dl = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dl {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dl + 1
bQ:
	dm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dm {
		goto az
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dn
	if dn != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
az:
	af = by
	U = bz
	do = b + 64
	dp = 3
	goto bE
bA:
	dB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dB {
		goto aA
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dC
	if dC != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aA:
	he = *(*int32)(unsafe.Add(a, uint32(F)+4))
	hf = m.G43
	if he == hf {
		goto bR
	}
	ai = F
	W = 0
	dH = b + 68
	dI = -2147483646
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	aQ = Fn404(m, ai, dH, dI)
	a = m.M
	if W == 0 {
		goto G
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dJ {
		goto G
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dK
	if dK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
G:
	dL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dL {
		goto aB
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dM
	if dM != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aB:
	dN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dN {
		goto aC
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dO
	if dO != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aC:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dP
	if aQ != 0 {
		goto bT
	}
	bD = 0
	b1 = bD
	b2 = bD
	b3 = dP
	b4 = bD
	b5 = bB
	goto A
bR:
	aP = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(F)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < dD {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = dD + 1
bU:
	dE = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dE {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = dE + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aP
	dF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dF {
		goto aD
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dG
	if dG != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aD:
	ai = aP
	W = bC
	dH = b + 64
	dI = 3
	goto bS
bT:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dQ {
		z = aQ
		goto d
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dR
	if dR != 0 {
		z = aQ
		goto d
	}
	dS = aQ
	goto an
bw:
	dW = m.Env.PyErr_Occurred(m)
	a = m.M
	if dW == 0 {
		goto bW
	}
	hi = m.G11
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = m.Env.PyErr_GivenExceptionMatches(m, dW, hj)
	a = m.M
	if hk == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	dX = Fn415(m, bE)
	a = m.M
	if dX == 0 {
		goto ac
	}
	E = dX
	goto al
bx:
	aR = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aR
	bF = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dY {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = dY + 1
bX:
	dZ = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dZ {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = dZ + 1
bY:
	d0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d0 {
		goto aE
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d1
	if d1 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aE:
	ak = bF
	d2 = b + 64
	d3 = aR
	d4 = 3
	goto by
bz:
	d9 = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[7])))
	bH = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[10])))
	ho = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, hn, bH, ho)
	a = m.M
	if al == 0 {
		goto bZ
	}
	ea = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ea {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ea + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	H = al
b1:
	hs = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ht = m.G43
	if hs == ht {
		goto b2
	}
	am = H
	eg = b + 68
	X = 0
	eh = -2147483647
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	an = Fn404(m, am, eg, eh)
	a = m.M
	if X == 0 {
		goto H
	}
	ei = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ei {
		goto H
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ej
	if ej != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
H:
	ek = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ek {
		goto aF
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = el
	if el != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aF:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bK
	if an == bK {
		e8 = bK
		goto ad
	}
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = em
	en = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[7])))
	bL = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[8])))
	hv = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, hu, bL, hv)
	a = m.M
	if ao == em {
		goto b4
	}
	eo = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eo {
		B = ao
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = eo + 1
	B = ao
aG:
	er = 0
	es = 5881
	ap = Fn577(m, G, l, er)
	a = m.M
	if ap != 0 {
		goto b5
	}
	e5 = er
	e6 = B
	e7 = es
	goto ae
bZ:
	eb = m.Env.PyErr_Occurred(m)
	a = m.M
	if eb == 0 {
		goto aH
	}
	hp = m.G11
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = m.Env.PyErr_GivenExceptionMatches(m, eb, hq)
	a = m.M
	if hr != 0 {
		goto b6
	}
	fd = z
	fe = G
	ff = 5880
	goto aa
aH:
	bI = Fn415(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bI
	if bI == 0 {
		e8 = bG
		goto ad
	}
	H = bI
	goto b1
b6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aH
b2:
	aT = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ec {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ec + 1
b7:
	ed = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ed {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = ed + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aT
	ee = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ee {
		goto aI
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ef
	if ef != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aI:
	am = aT
	eg = b + 64
	X = bJ
	eh = 2
	goto b3
b4:
	ep = m.Env.PyErr_Occurred(m)
	a = m.M
	if ep == 0 {
		goto b9
	}
	hw = m.G11
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_GivenExceptionMatches(m, ep, hx)
	a = m.M
	if hy == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	eq = Fn415(m, bL)
	a = m.M
	if eq == 0 {
		goto ag
	}
	B = eq
	goto aG
b5:
	hz = *(*int32)(unsafe.Add(a, uint32(B)+4))
	hA = m.G43
	if hz == hA {
		goto ca
	}
	aq = B
	ex = 0
	ey = b + 68
	ez = -2147483646
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ex
	bN = Fn404(m, aq, ey, ez)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aV == 0 {
		goto I
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eA {
		goto I
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eB
	if eB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	eC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eC {
		goto aJ
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eD
	if eD != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aJ:
	eE = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eE {
		goto aK
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eF
	if eF != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aK:
	if bN != 0 {
		goto cc
	}
	e3 = 0
	e4 = es
	goto af
ca:
	aU = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aU
	bM = *(*int32)(unsafe.Add(a, uint32(B)+8))
	et = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < et {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = et + 1
cd:
	eu = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eu {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = eu + 1
ce:
	ev = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ev {
		goto aL
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ew
	if ew != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aL:
	aq = bM
	ex = aU
	ey = b + 64
	ez = 3
	goto cb
cc:
	eG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eG {
		goto aM
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eH
	if eH != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aM:
	bO = 0
	eI = Fn577(m, k, l, bO)
	a = m.M
	if eI == bO {
		goto bv
	}
	bP = z
	aW = bN
	aX = eI
	bQ = an
	bR = y
	bS = l
	goto ak
br:
	bV = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(C)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < eO {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = eO + 1
cf:
	eP = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < eP {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = eP + 1
cg:
	eQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eQ {
		goto aN
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eR
	if eR != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aN:
	eS = b + 64
	Y = bW
	at = bV
	eT = 3
	goto bs
}
func Fn1563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g0, b, di, g1, bv, dj, b2, dk, b3, dl, b4, g2, g3, b5, dm, b6 int32
	var dn, bw, g4, g5, g6, b7, g7, g8, do, b8, b9, dp, g9, dq, dr, ca int32
	var av, aw, ha, hb, hc, hd, ds, d, c, dt, he, du, hf, dv, hg, hh int32
	var o, p, hi, aO, hj, hk, cb, hl, hm, hn, dw, J, dx, ho, hp, hq int32
	var hr, hs, cc, dy, dz, dA, ht, aP, dB, dC, cd, hu, hv, hw, hx, e int32
	var ce, f, cf, dD, hy, hz, dE, dF, dG, bx, dH, hA, dI, dJ, hB, hC int32
	var dK, i, dL, dM, dN, hD, hE, dO, dP, by, dQ, hF, dR, cg, dS, dT int32
	var aQ, hG, hH, hI, hJ, ch, dU, dV, dW, hK, hL, hM, bz, dX, ci, dY int32
	var dZ, d0, cj, aR, aS, d1, d2, q, d3, d4, d5, hN, ck, T, aT, d6 int32
	var hO, hP, ax, d7, d8, d9, ea, eb, U, V, ec, cl, ed, P, ee, ef int32
	var eg, hQ, eh, ei, hR, hS, hT, W, j, cm, bA, cn, Q, g, h, l int32
	var hU, hV, ej, hW, co, ek, cp, el, em, cq, cr, en, eo, hX, hY, hZ int32
	var ep, eq, er, h0, cs, h1, aU, es, et, h2, h3, h4, eu, K, h5, ev int32
	var h6, ew, h7, h8, L, ex, ey, ez, h9, ia, ct, cu, eA, eB, eC, eD int32
	var eE, aV, ay, eF, bB, eG, eH, eI, eJ, eK, eL, cv, t, eM, eN, eO int32
	var ib, ic, k, eP, eQ, az, bC, eR, id, ie, eS, eT, bD, eU, ig, eV int32
	var cw, eW, eX, aW, ih, ii, ij, ik, cx, eY, eZ, il, im, in, bE, e0 int32
	var cy, e1, cz, e2, e3, aX, aY, e4, e5, r, e6, e7, e8, io, cA, X int32
	var aZ, e9, ip, iq, fa, fb, fc, fd, fe, N, u, ff, fg, fh, fi, ir int32
	var fj, is, it, bF, fk, fl, fm, fn, fo, bG, fp, iu, iv, fq, fr, fs int32
	var ft, fu, fv, n, v, s, w, x, y, iw, ix, iy, iz, R, iA, fw int32
	var iB, fx, iC, iD, Y, fy, fz, fA, bH, fB, fC, bI, a0, iE, iF, fD int32
	var fE, fF, fG, iG, cB, iH, a1, fH, fI, iI, iJ, iK, fJ, O, iL, fK int32
	var iM, fL, iN, iO, I, cC, cD, fM, fN, fO, cE, iP, iQ, a2, fP, fQ int32
	var cF, iR, iS, cG, cH, fR, fS, fT, fU, fV, aA, a3, fW, a4, fX, fY int32
	var fZ, f0, f1, f2, iT, iU, f3, f4, f5, f6, f7, aB, f8, f9, ga, gb int32
	var gc, iV, gd, ge, iW, iX, iY, gf, gg, gh, a5, a6, a7, a8, cI, gi int32
	var gj, gk, gl, gm, gn, gp, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, gq, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, c0, c1, c2, c3, c4, c5, bJ, c6, c7, c8, c9, da, db, dc int32
	var dd, de, df, gr, gs, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var bk, gt, gu, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, S int32
	var gv, gw, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, gx, gy int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, gz, gA, gB, gC, gD int32
	var dg, dh, bW, z, A, B, C, D, E, F, G, H, gE, au, bl, bm int32
	var bn, bo, bp, bq, br, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP int32
	var gQ, bX, gR, gS, bY, gT, gU, bs, bZ, iZ, i0, i1, b0, gV, gW, b1 int32
	var gX, gY, gZ, bt, bu int32
	var i2 int64
	_, _, _, _, _, _, _, _ = g6, hJ, hM, hT, ik, in, iY, i1
	g0 = m.G0
	b = g0 - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	di = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = g1
	i2 = *(*int64)(unsafe.Add(a, uint32(di)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i2
	if l3 == 0 {
		goto L
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bv < 0 {
		goto h
	}
	if bv == 0 {
		goto L
	}
	dj = l1 + l2<<2
	switch l2 {
	case 0:
		goto aP
	case 1:
		goto M
	case 2:
		goto aQ
	default:
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	bw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bw + 88204
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bw + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bw + 24710
	g4 = m.G10
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = m.Env.PyErr_Format(m, g5, bw+98279, b+96)
	a = m.M
i:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if b1 == 0 {
		goto s
	}
	gX = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < gX {
		goto s
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = gY
	if gY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
s:
	gZ = m.G1
	Fn1375(m, gZ+88143, 488, gZ+2201)
	a = m.M
	bt = b
	bu = 0
j:
	m.G0 = bt + 176
	return bu
h:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if b0 == 0 {
		goto i
	}
	gV = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gV {
		goto i
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = gW
	if gW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	goto i
c:
	*(*int32)(unsafe.Add(a, uint32(b+144))) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 2
	bZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bZ + 88204
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bZ + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bZ + 24710
	iZ = m.G10
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i1 = m.Env.PyErr_Format(m, i0, bZ+98279, b+128)
	a = m.M
	goto h
aS:
	bs = av + 2
	goto c
aT:
	bs = av + 3
	goto c
k:
	d = *(*int32)(unsafe.Add(a, uint32(b)+152))
	c = *(*int32)(unsafe.Add(a, uint32(b)+156))
	dt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dt {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dt + 1
aU:
	he = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[13])))
	hf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(hf)+72))
	if dv == 0 {
		goto aV
	}
	hg = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, d, du)
	a = m.M
	o = hg
aW:
	p = 0
	if o != 0 {
		goto aX
	}
	gD = 491
aY:
	dg = gD
	dh = 0
N:
	bW = 0
	z = b
	A = bW
	B = c
	C = p
	D = dg
	E = bW
	F = dh
	G = bW
	H = bW
a:
	gE = m.G1
	Fn1375(m, gE+88143, D, gE+2201)
	a = m.M
	au = z
	bl = A
	bm = B
	bn = C
	bo = E
	bp = F
	bq = G
	br = H
aZ:
	if bo == 0 {
		goto t
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gF {
		goto t
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gG
	if gG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
t:
	if bl == 0 {
		goto u
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gH {
		goto u
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gI
	if gI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
u:
	if br == 0 {
		goto v
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gJ {
		goto v
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gK
	if gK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
v:
	if bq == 0 {
		goto w
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gL {
		goto w
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gM
	if gM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
w:
	if bp == 0 {
		goto x
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gN {
		goto x
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gO
	if gO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
x:
	if bm == 0 {
		goto y
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gP {
		goto y
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gQ
	if gQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
y:
	bX = *(*int32)(unsafe.Add(a, uint32(au)+152))
	if bX == 0 {
		goto z
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < gR {
		goto z
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = gS
	if gS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
z:
	bY = *(*int32)(unsafe.Add(a, uint32(au)+156))
	if bY == 0 {
		bt = au
		bu = bn
		goto j
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < gT {
		bt = au
		bu = bn
		goto j
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = gU
	if gU != 0 {
		bt = au
		bu = bn
		goto j
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	bt = au
	bu = bn
	goto j
O:
	do = (2 - l2) & 3
	if do == 0 {
		ca = l2
		goto a0
	}
	b8 = l2
	b9 = b + 152 + l2<<2
	dp = do
a1:
	g9 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if g9 == 0 {
		bs = b8
		goto c
	}
	dq = b8 + 1
	dr = dp + -1
	if dr != 0 {
		b8 = dq
		b9 = b9 + 4
		dp = dr
		goto a1
	}
	ca = dq
a0:
	if uint32(l2+1) < 3 {
		goto k
	}
	av = ca
	aw = b + 152 + ca<<2
a2:
	ha = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ha == 0 {
		bs = av
		goto c
	}
	hb = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	if hb != 0 {
		goto a3
	}
	bs = av + 1
	goto c
aP:
	b7 = 0
	g7 = m.G1
	g8 = Fn1500(m, l3, dj, b+160, b7, b+152, l2, bv, g7+88204, b7)
	a = m.M
	if g8 < b7 {
		goto h
	}
	goto O
L:
	if l2 != 2 {
		goto aR
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dm = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < dm {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = dm + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < dn {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = dn + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b6
	goto k
M:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dl = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < dl {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = dl + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b3
	b4 = 0
	g2 = m.G1
	g3 = Fn1500(m, l3, dj, b+160, b4, b+152, l2, bv, g2+88204, b4)
	a = m.M
	if g3 < b4 {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto O
aQ:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < dk {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = dk + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b2
	goto M
a3:
	hc = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	if hc == 0 {
		goto aS
	}
	hd = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	if hd == 0 {
		goto aT
	}
	ds = av + 4
	if ds != 2 {
		av = ds
		aw = aw + 16
		goto a2
	}
	goto k
aV:
	hh = m.Env.PyObject_GetAttr(m, d, du)
	a = m.M
	o = hh
	goto aW
aX:
	hi = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[14])))
	hj = m.G5
	if aO != hj {
		goto a8
	}
	hk = m.G5
	if o != hk {
		goto l
	}
	aP = 1
m:
	dB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dB {
		goto P
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dC
	if dC != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	if aP == 0 {
		goto a9
	}
	cd = 0
	hu = m.G54
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	Fn1408(m, hv, cd, cd)
	a = m.M
	dg = 492
	dh = cd
	goto N
n:
	if at == 0 {
		goto A
	}
	gz = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gz {
		goto A
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gA
	if gA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
A:
	if ak == 0 {
		z = aj
		A = al
		B = am
		C = an
		D = ao
		E = ap
		F = aq
		G = ar
		H = as
		goto a
	}
	gB = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gB {
		z = aj
		A = al
		B = am
		C = an
		D = ao
		E = ap
		F = aq
		G = ar
		H = as
		goto a
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gC
	if gC != 0 {
		z = aj
		A = al
		B = am
		C = an
		D = ao
		E = ap
		F = aq
		G = ar
		H = as
		goto a
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	z = aj
	A = al
	B = am
	C = an
	D = ao
	E = ap
	F = aq
	G = ar
	H = as
	goto a
Q:
	gx = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gx {
		aj = bL
		ak = bM
		al = bN
		am = bO
		an = bP
		ao = bQ
		ap = bR
		aq = bS
		ar = bT
		as = bU
		at = bV
		goto n
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gy
	if gy != 0 {
		aj = bL
		ak = bM
		al = bN
		am = bO
		an = bP
		ao = bQ
		ap = bR
		aq = bS
		ar = bT
		as = bU
		at = bV
		goto n
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	aj = bL
	ak = bM
	al = bN
	am = bO
	an = bP
	ao = bQ
	ap = bR
	aq = bS
	ar = bT
	as = bU
	at = bV
	goto n
d:
	if S == 0 {
		goto B
	}
	gv = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gv {
		goto B
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gw
	if gw != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
B:
	if aC == 0 {
		aj = aD
		ak = aE
		al = aF
		am = aG
		an = aH
		ao = aI
		ap = aJ
		aq = aK
		ar = aL
		as = aM
		at = aN
		goto n
	}
	bK = aC
	bL = aD
	bM = aE
	bN = aF
	bO = aG
	bP = aH
	bQ = aI
	bR = aJ
	bS = aK
	bT = aL
	bU = aM
	bV = aN
	goto Q
C:
	gt = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gt {
		aC = a9
		aD = b
		aE = bb
		aF = bc
		aG = bd
		aH = p
		aI = be
		aJ = bf
		aK = bg
		aL = bh
		aM = bi
		aN = bj
		S = bk
		goto d
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gu
	if gu != 0 {
		aC = a9
		aD = b
		aE = bb
		aF = bc
		aG = bd
		aH = p
		aI = be
		aJ = bf
		aK = bg
		aL = bh
		aM = bi
		aN = bj
		S = bk
		goto d
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	aC = a9
	aD = b
	aE = bb
	aF = bc
	aG = bd
	aH = p
	aI = be
	aJ = bf
	aK = bg
	aL = bh
	aM = bi
	aN = bj
	S = bk
	goto d
R:
	gr = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gr {
		goto S
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gs
	if gs != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
S:
	if c5 == 0 {
		aC = c4
		aD = b
		aE = c6
		aF = c7
		aG = c8
		aH = p
		aI = c9
		aJ = da
		aK = db
		aL = dc
		aM = dd
		aN = de
		S = df
		goto d
	}
	a9 = c4
	ba = c5
	bb = c6
	bc = c7
	bd = c8
	be = c9
	bf = da
	bg = db
	bh = dc
	bi = dd
	bj = de
	bk = df
	goto C
D:
	c4 = cS
	c5 = cT
	bJ = cU
	c6 = 0
	c7 = cV
	c8 = cW
	c9 = cX
	da = cY
	db = cZ
	dc = c0
	dd = c1
	de = c2
	df = c3
	goto R
b:
	gq = 0
	cS = gq
	cT = Z
	cU = aa
	cV = ab
	cW = ac
	cX = ad
	cY = ae
	cZ = af
	c0 = ag
	c1 = ah
	c2 = gq
	c3 = ai
	goto D
E:
	Z = cJ
	aa = cK
	ab = cL
	ac = cM
	ad = cN
	ae = cO
	af = cP
	ag = cQ
	ah = cR
	ai = 0
	goto b
T:
	cJ = 0
	cK = gi
	cL = gj
	cM = c
	cN = gk
	cO = gl
	cP = gm
	cQ = gn
	cR = gp
	goto E
e:
	cI = 0
	gi = a5
	gj = a6
	gk = a7
	gl = a8
	gm = cI
	gn = cI
	gp = cI
	goto T
U:
	a5 = gf
	a6 = 0
	a7 = gg
	a8 = gh
	goto e
ba:
	ht = m.Env.PyUnicode_Equal(m, o, aO)
	a = m.M
	aP = base.B2i32(ht != 0)
	goto m
l:
	dw = 491
	J = m.Env.PyObject_RichCompare(m, o, aO, int32(2))
	a = m.M
	if J != 0 {
		goto bb
	}
	dx = 0
	a5 = o
	a6 = dx
	a7 = dw
	a8 = dx
	goto e
a8:
	cb = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hl = m.G35
	if cb == hl {
		goto l
	}
	hm = m.G36
	if cb != hm {
		goto bc
	}
	if o != aO {
		goto l
	}
	aP = 1
	goto m
bc:
	hn = m.G17
	if cb != hn {
		goto l
	}
	if o != aO {
		goto ba
	}
	aP = 1
	goto m
bb:
	ho = m.G31
	if J == ho {
		goto V
	}
	hp = m.G30
	if J == hp {
		goto V
	}
	hq = m.G5
	if J != hq {
		goto bd
	}
V:
	hr = m.G31
	cc = base.B2i32(J == hr)
be:
	dy = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dy {
		goto W
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dz
	if dz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
W:
	dA = 0
	if dA <= cc {
		aP = cc
		goto m
	}
	gf = o
	gg = dw
	gh = dA
	goto U
bd:
	hs = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	cc = hs
	goto be
a9:
	hw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(hw)+87)))
	if hx&4 == 0 {
		goto bf
	}
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto bg
	}
	gD = 494
	goto aY
X:
	gb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gb {
		goto Y
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gc
	if gc != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Y:
	iV = Fn1525(m)
	a = m.M
	if iV != 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ga
	gd = m.G1
	if X != 0 {
		goto bi
	}
	ge = 24710
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gd + ge
	iW = m.G25
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_Format(m, iX, gd+49421, b+80)
	a = m.M
bh:
	Z = 0
	aa = j
	ab = f
	ac = c
	ad = az
	ae = e
	af = g
	ag = h
	ah = t
	ai = X
	goto b
Z:
	Z = 0
	aa = j
	ab = f
	ac = c
	ad = f9
	ae = e
	af = N
	ag = u
	ah = t
	ai = bC
	goto b
f:
	iw = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[15])))
	if ix == 0 {
		goto aa
	}
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[16])))
	R = Fn1362(m, iz)
	a = m.M
	if R != 0 {
		goto bk
	}
	aB = 504
g:
	z = b
	A = v
	B = n
	C = p
	D = aB
	E = s
	F = w
	G = x
	H = y
	goto a
ab:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = fq
	v = fr
	s = fs
	w = ft
	x = fu
	y = fv
	goto f
F:
	cn = 0
	Q = cm
	g = cn
	h = cn
	l = cn
ac:
	if bA != 0 {
		goto bl
	}
	hU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hV = m.G20
	ej = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if hU != hV {
		goto bm
	}
	if ej <= Q {
		goto o
	}
	hW = *(*int32)(unsafe.Add(a, uint32(j)+12))
	co = *(*int32)(unsafe.Add(a, uint32(hW+Q<<2)))
	ek = *(*int32)(unsafe.Add(a, uint32(co)))
	if ek < 1073741824 {
		em = ek
		cq = co
		goto ad
	}
	cr = co
ae:
	cv = Q + 1
	t = cr
bn:
	if l == 0 {
		goto G
	}
	eM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eM {
		goto G
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eN
	if eN != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	eO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eO {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eO + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = t
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	k = m.Env.PyObject_VectorcallMethod(m, ic, b+160, int32(-2147483646), int32(0))
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eP {
		goto af
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eQ
	if eQ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
af:
	az = 497
	bC = 0
	if k != 0 {
		goto bp
	}
	Z = 0
	aa = j
	ab = f
	ac = c
	ad = az
	ae = e
	af = g
	ag = h
	ah = t
	ai = bC
	goto b
bf:
	dJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dJ {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dJ + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c
	hB = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	dK = 0
	i = m.Env.PyObject_VectorcallMethod(m, hC, b+160, int32(-2147483646), dK)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dL {
		goto ag
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dM
	if dM != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ag:
	if i != 0 {
		goto br
	}
	dg = 503
	dh = dK
	goto N
bg:
	ce = 0
	f = m.Env.PyList_New(m, ce)
	a = m.M
	if f == 0 {
		cf = 0
		z = b
		A = cf
		B = c
		C = p
		D = 495
		E = e
		F = ce
		G = cf
		H = cf
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hy = m.G20
	if dD == hy {
		goto bs
	}
	hz = m.G21
	if dD != hz {
		goto bt
	}
bs:
	dE = 0
	dF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dF {
		j = c
		cm = dE
		bA = dE
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dF + 1
	dG = 0
	j = c
	cm = dG
	bA = dG
	goto F
bt:
	bx = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if bx == 0 {
		dH = 0
		z = b
		A = f
		B = c
		C = p
		D = 496
		E = e
		F = ce
		G = dH
		H = dH
		goto a
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(hA)+112))
	if dI != 0 {
		j = bx
		cm = -1
		bA = dI
		goto F
	}
	a5 = bx
	a6 = f
	a7 = 496
	a8 = e
	goto e
br:
	dN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hD = m.G21
	if dN == hD {
		goto bu
	}
	hE = m.G20
	if dN != hE {
		goto bv
	}
	dO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dO != 2 {
		aQ = dO
		goto ah
	}
	dP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	by = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dQ {
		dR = dP
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dQ + 1
	hF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dR = hF
bw:
	cg = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(cg)))
	if dS <= 1073741823 {
		dZ = dS
		d0 = by
		cj = cg
		goto ai
	}
	aR = by
	aS = cg
aj:
	d1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d1 {
		U = aR
		V = aS
		goto p
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d2
	if d2 == 0 {
		d9 = i
		ea = aR
		eb = aS
		goto ak
	}
	U = aR
	V = aS
p:
	ec = *(*int32)(unsafe.Add(a, uint32(c)))
	if ec <= 1073741823 {
		goto bx
	}
	cl = 0
	n = U
	v = cl
	s = V
	w = 0
	x = cl
	y = cl
	goto f
al:
	ef = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ef {
		goto am
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eg
	if eg != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
am:
	hQ = Fn1525(m)
	a = m.M
	if hQ != 0 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ee
	eh = m.G1
	if T != 0 {
		goto bz
	}
	ei = 24710
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eh + ei
	hR = m.G25
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	hT = m.Env.PyErr_Format(m, hS, eh+49421, b+32)
	a = m.M
by:
	W = 0
	aC = W
	aD = b
	aE = 0
	aF = W
	aG = c
	aH = p
	aI = 503
	aJ = W
	aK = W
	aL = W
	aM = W
	aN = W
	S = T
	goto d
ak:
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
	U = ea
	V = eb
	goto p
bB:
	d4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d4 {
		goto an
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d5
	if d5 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
an:
	hN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(hN)+112))
	T = m.T0[ck].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if T != 0 {
		goto bC
	}
	ee = 0
	goto al
ao:
	d3 = 0
	a5 = i
	a6 = d3
	a7 = 503
	a8 = d3
	goto e
bv:
	q = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if q != 0 {
		goto bB
	}
	goto ao
ai:
	*(*int32)(unsafe.Add(a, uint32(cj))) = dZ + 1
	aR = d0
	aS = cj
	goto aj
bD:
	bz = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dX = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dX {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = dX + 1
bE:
	ci = *(*int32)(unsafe.Add(a, uint32(i)+20))
	dY = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741824 <= dY {
		aR = bz
		aS = ci
		goto aj
	}
	dZ = dY
	d0 = bz
	cj = ci
	goto ai
ah:
	if aQ < 3 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	hG = m.G1
	hH = m.G25
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.Env.PyErr_Format(m, hI, hG+98363, b)
	a = m.M
	goto ao
bu:
	dT = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dT == 2 {
		goto bD
	}
	aQ = dT
	goto ah
bF:
	ch = 0
	dU = 503
	if aQ < ch {
		gf = i
		gg = dU
		gh = ch
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aQ
	dV = m.G1
	if aQ == 1 {
		goto bG
	}
	dW = 24710
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dV + dW
	hK = m.G25
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = m.Env.PyErr_Format(m, hL, dV+49421, b+16)
	a = m.M
	a5 = i
	a6 = 0
	a7 = dU
	a8 = ch
	goto e
bG:
	dW = 98896
	goto bH
bC:
	aT = m.T0[ck].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if aT == 0 {
		ee = 1
		goto al
	}
	d6 = 0
	hO = m.T0[ck].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	hP = Fn1531(m, hO)
	a = m.M
	if !(d6 <= hP) {
		ax = 0
		a9 = q
		ba = aT
		bb = d6
		bc = ax
		bd = c
		be = 503
		bf = ax
		bg = ax
		bh = ax
		bi = ax
		bj = ax
		bk = T
		goto C
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d7 {
		U = T
		V = aT
		goto p
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d8
	if d8 != 0 {
		U = T
		V = aT
		goto p
	}
	d9 = q
	ea = T
	eb = aT
	goto ak
bx:
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ed
	P = 0
	if ed != 0 {
		n = U
		v = P
		s = V
		w = P
		x = P
		y = P
		goto f
	}
	fq = U
	fr = P
	fs = V
	ft = P
	fu = P
	fv = P
	goto ab
bz:
	ei = 98896
	goto bA
bI:
	f9 = 500
	goto Z
o:
	ep = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ep {
		goto ap
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eq
	if eq != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ap:
	er = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[18])))
	cs = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[16])))
	h1 = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, h0, cs, h1)
	a = m.M
	if aU == 0 {
		goto bJ
	}
	es = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < es {
		K = aU
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = es + 1
	K = aU
aq:
	h5 = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[19])))
	h6 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(h6)+72))
	if ew == 0 {
		goto bK
	}
	h7 = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, K, ev)
	a = m.M
	L = h7
bL:
	if L != 0 {
		goto bM
	}
	ex = 0
	bK = K
	bL = b
	bM = ex
	bN = f
	bO = c
	bP = p
	bQ = 501
	bR = e
	bS = g
	bT = h
	bU = l
	bV = ex
	goto Q
bl:
	en = m.T0[bA].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if en != 0 {
		cv = Q
		t = en
		goto bn
	}
	eo = m.Env.PyErr_Occurred(m)
	a = m.M
	if eo == 0 {
		goto o
	}
	hX = m.G22
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = Fn1397(m, eo, hY)
	a = m.M
	if hZ != 0 {
		goto bN
	}
	gi = j
	gj = f
	gk = 496
	gl = e
	gm = g
	gn = h
	gp = l
	goto T
ad:
	*(*int32)(unsafe.Add(a, uint32(cq))) = em + 1
	cr = cq
	goto ae
bm:
	if ej <= Q {
		goto o
	}
	cp = *(*int32)(unsafe.Add(a, uint32(j+16+Q<<2)))
	el = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < el {
		cr = cp
		goto ae
	}
	em = el
	cq = cp
	goto ad
bN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
bJ:
	et = m.Env.PyErr_Occurred(m)
	a = m.M
	if et == 0 {
		goto ar
	}
	h2 = m.G11
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = m.Env.PyErr_GivenExceptionMatches(m, et, h3)
	a = m.M
	if h4 != 0 {
		goto bO
	}
	z = b
	A = f
	B = c
	C = p
	D = 501
	E = e
	F = g
	G = h
	H = l
	goto a
ar:
	eu = Fn1378(m, cs)
	a = m.M
	if eu != 0 {
		K = eu
		goto aq
	}
	z = b
	A = f
	B = c
	C = p
	D = 501
	E = e
	F = g
	G = h
	H = l
	goto a
bO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
bK:
	h8 = m.Env.PyObject_GetAttr(m, K, ev)
	a = m.M
	L = h8
	goto bL
bM:
	ey = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ey {
		goto as
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ez
	if ez != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
as:
	h9 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ia = m.G43
	if h9 == ia {
		goto bP
	}
	eE = -2147483647
	aV = L
	ay = 0
	eF = b + 164
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ay
	bB = Fn1367(m, aV, eF, eE)
	a = m.M
	if ay == 0 {
		goto H
	}
	eG = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eG {
		goto H
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eH
	if eH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
H:
	eI = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eI {
		goto at
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eJ
	if eJ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
at:
	if bB != 0 {
		goto bR
	}
	z = b
	A = f
	B = c
	C = p
	D = 501
	E = e
	F = g
	G = h
	H = l
	goto a
bP:
	ct = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(L)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < eA {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = eA + 1
bS:
	eB = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < eB {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = eB + 1
bT:
	eC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eC {
		goto au
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eD
	if eD != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
au:
	eE = 2
	aV = ct
	ay = cu
	eF = b + 160
	goto bQ
bR:
	eK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eK {
		n = bB
		v = f
		s = e
		w = g
		x = h
		y = l
		goto f
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eL
	if eL == 0 {
		fq = bB
		fr = f
		fs = e
		ft = g
		fu = h
		fv = l
		goto ab
	}
	n = bB
	v = f
	s = e
	w = g
	x = h
	y = l
	goto f
bp:
	eR = *(*int32)(unsafe.Add(a, uint32(k)+4))
	id = m.G21
	if eR == id {
		goto bU
	}
	ie = m.G20
	if eR != ie {
		goto bV
	}
	eS = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if eS != 2 {
		aW = eS
		goto av
	}
	eT = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(eT)))
	eU = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < eU {
		eV = eT
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = eU + 1
	ig = *(*int32)(unsafe.Add(a, uint32(k)+12))
	eV = ig
bW:
	cw = *(*int32)(unsafe.Add(a, uint32(eV)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(cw)))
	if eW <= 1073741823 {
		cz = cw
		e2 = bD
		e3 = eW
		goto aw
	}
	aX = cw
	aY = bD
ax:
	e4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e4 {
		N = aX
		u = aY
		goto q
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e5
	if e5 == 0 {
		fc = aX
		fd = k
		fe = aY
		goto ay
	}
	N = aX
	u = aY
q:
	if h == 0 {
		goto I
	}
	ff = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ff {
		goto I
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fg
	if fg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	if g == 0 {
		goto J
	}
	fh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fh {
		goto J
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fi
	if fi != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	ir = m.G5
	if N == ir {
		goto r
	}
	fj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fj {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fj + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = N
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e
	bF = m.Env.PyObject_VectorcallMethod(m, it, b+160, int32(-2147483646), int32(0))
	a = m.M
	fk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fk {
		goto az
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fl
	if fl != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
az:
	if bF != 0 {
		goto bY
	}
	f9 = 499
	goto Z
ay:
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
	N = fc
	u = fe
	goto q
bZ:
	e7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e7 {
		goto aA
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e8
	if e8 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aA:
	io = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(io)+112))
	X = m.T0[cA].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if X != 0 {
		goto b0
	}
	ga = 0
	goto X
aB:
	Z = k
	aa = j
	ab = f
	ac = c
	ad = az
	ae = e
	af = g
	ag = h
	ah = t
	ai = e6
	goto b
bV:
	r = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if r != 0 {
		goto bZ
	}
	e6 = bC
	goto aB
aw:
	*(*int32)(unsafe.Add(a, uint32(cz))) = e3 + 1
	aX = cz
	aY = e2
	goto ax
b1:
	bE = *(*int32)(unsafe.Add(a, uint32(k)+16))
	e0 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < e0 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = e0 + 1
b2:
	cy = *(*int32)(unsafe.Add(a, uint32(k)+20))
	e1 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741824 <= e1 {
		aX = cy
		aY = bE
		goto ax
	}
	cz = cy
	e2 = bE
	e3 = e1
	goto aw
av:
	if aW < 3 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	ih = m.G1
	ii = m.G25
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = m.Env.PyErr_Format(m, ij, ih+98363, b+48)
	a = m.M
	Z = k
	aa = j
	ab = f
	ac = c
	ad = az
	ae = e
	af = g
	ag = h
	ah = t
	ai = bC
	goto b
bU:
	eX = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if eX == 2 {
		goto b1
	}
	aW = eX
	goto av
b3:
	cx = 0
	if aW < cx {
		e6 = cx
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	eY = m.G1
	if aW == 1 {
		goto b4
	}
	eZ = 24710
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eY + eZ
	il = m.G25
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = m.Env.PyErr_Format(m, im, eY+49421, b+64)
	a = m.M
	Z = k
	aa = j
	ab = f
	ac = c
	ad = az
	ae = e
	af = g
	ag = h
	ah = t
	ai = cx
	goto b
b4:
	eZ = 98896
	goto b5
b0:
	aZ = m.T0[cA].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if aZ == 0 {
		ga = 1
		goto X
	}
	e9 = 0
	ip = m.T0[cA].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	iq = Fn1531(m, ip)
	a = m.M
	if !(e9 <= iq) {
		cS = aZ
		cT = e9
		cU = j
		cV = f
		cW = c
		cX = az
		cY = e
		cZ = g
		c0 = h
		c1 = t
		c2 = r
		c3 = X
		goto D
	}
	fa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fa {
		N = aZ
		u = X
		goto q
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fb
	if fb != 0 {
		N = aZ
		u = X
		goto q
	}
	fc = aZ
	fd = r
	fe = X
	goto ay
r:
	fo = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fo <= bG {
		goto aC
	}
	if bG <= fo>>1 {
		goto aC
	}
	fp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fp {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = fp + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bG + 1
	iu = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(iu+bG<<2))) = u
	Q = cv
	g = N
	h = u
	l = t
	goto ac
bY:
	fm = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < fm {
		goto r
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = fn
	if fn != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	goto r
aC:
	iv = m.Env.PyList_Append(m, f, u)
	a = m.M
	if iv != -1 {
		Q = cv
		g = N
		h = u
		l = t
		goto ac
	}
	goto bI
aD:
	cJ = 0
	cK = d
	cL = v
	cM = n
	cN = f8
	cO = s
	cP = w
	cQ = x
	cR = y
	goto E
aE:
	f8 = 505
	goto aD
aa:
	fF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fF {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fF + 1
b7:
	fG = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[18])))
	cB = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[16])))
	iH = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, iG, cB, iH)
	a = m.M
	if a1 == 0 {
		goto b8
	}
	fH = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fH {
		O = a1
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = fH + 1
	O = a1
aF:
	iL = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[21])))
	iM = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(iM)+72))
	if fL == 0 {
		goto b9
	}
	iN = m.T0[fL].(func(*base.Module, int32, int32) int32)(m, O, fK)
	a = m.M
	I = iN
ca:
	cC = 505
	if I != 0 {
		goto cb
	}
	cD = 0
	cS = cD
	cT = cD
	cU = d
	cV = v
	cW = n
	cX = cC
	cY = s
	cZ = w
	c0 = x
	c1 = y
	c2 = O
	c3 = cD
	goto D
bk:
	iA = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[22])))
	iB = *(*int32)(unsafe.Add(a, uint32(R)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(iB)+72))
	if fx == 0 {
		goto cc
	}
	iC = m.T0[fx].(func(*base.Module, int32, int32) int32)(m, R, fw)
	a = m.M
	Y = iC
cd:
	if Y != 0 {
		goto ce
	}
	cJ = 0
	cK = R
	cL = v
	cM = n
	cN = 504
	cO = s
	cP = w
	cQ = x
	cR = y
	goto E
cc:
	iD = m.Env.PyObject_GetAttr(m, R, fw)
	a = m.M
	Y = iD
	goto cd
ce:
	fy = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fy {
		goto aG
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fz
	if fz != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aG:
	fA = m.Env.PyObject_IsInstance(m, n, Y)
	a = m.M
	if fA == -1 {
		bH = 0
		a9 = bH
		ba = Y
		bb = bH
		bc = v
		bd = n
		be = 504
		bf = s
		bg = w
		bh = x
		bi = y
		bj = bH
		bk = bH
		goto C
	}
	fB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fB {
		goto aH
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fC
	if fC != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aH:
	if fA != 0 {
		goto aa
	}
	bI = 504
	a0 = m.Env.PyObject_Repr(m, n)
	a = m.M
	if a0 == 0 {
		aB = bI
		goto g
	}
	iE = m.G23
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	Fn1408(m, iF, a0, 0)
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fD {
		aB = bI
		goto g
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fE
	if fE != 0 {
		aB = bI
		goto g
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	aB = bI
	goto g
b8:
	fI = m.Env.PyErr_Occurred(m)
	a = m.M
	if fI == 0 {
		goto cf
	}
	iI = m.G11
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = m.Env.PyErr_GivenExceptionMatches(m, fI, iJ)
	a = m.M
	if iK == 0 {
		goto aE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cf:
	fJ = Fn1378(m, cB)
	a = m.M
	if fJ == 0 {
		goto aE
	}
	O = fJ
	goto aF
b9:
	iO = m.Env.PyObject_GetAttr(m, O, fK)
	a = m.M
	I = iO
	goto ca
cb:
	fM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fM {
		goto aI
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fN
	if fN != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aI:
	fO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fO {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fO + 1
cg:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cE
	iP = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	a2 = m.Env.PyObject_VectorcallMethod(m, iQ, b+160, int32(-2147483647), cE)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fP {
		goto aJ
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fQ
	if fQ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aJ:
	if a2 == 0 {
		cF = 0
		c4 = cF
		c5 = cE
		bJ = d
		c6 = I
		c7 = v
		c8 = n
		c9 = cC
		da = s
		db = w
		dc = x
		dd = y
		de = cF
		df = cF
		goto R
	}
	iR = *(*int32)(unsafe.Add(a, uint32(I)+4))
	iS = m.G43
	if iR == iS {
		goto ch
	}
	fV = b + 164
	aA = 0
	a3 = I
	fW = -2147483646
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aA
	a4 = Fn1367(m, a3, fV, fW)
	a = m.M
	if aA == 0 {
		goto K
	}
	fX = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fX {
		goto K
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fY
	if fY != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
K:
	fZ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fZ {
		goto aK
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = f0
	if f0 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aK:
	f1 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < f1 {
		goto aL
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = f2
	if f2 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aL:
	if a4 == 0 {
		f8 = cC
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a4
	iT = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	f3 = m.Env.PyObject_VectorcallMethod(m, iU, b+160, int32(-2147483645), int32(0))
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f4 {
		goto aM
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f5
	if f5 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aM:
	f6 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < f6 {
		goto aN
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = f7
	if f7 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aN:
	if f3 == 0 {
		goto cj
	}
	au = b
	bl = v
	bm = n
	bn = f3
	bo = s
	bp = w
	bq = x
	br = y
	goto aZ
ch:
	cG = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(I)+12))
	fR = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < fR {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = fR + 1
ck:
	fS = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < fS {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = fS + 1
cl:
	fT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fT {
		goto aO
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fU
	if fU != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aO:
	fV = b + 160
	aA = cH
	a3 = cG
	fW = 3
	goto ci
cj:
	aB = 505
	goto g
bi:
	ge = 98896
	goto bj
}
func Fn2916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bL, eB, b, eC, a2, a3, bM, eD, eE, N, ar, eF, eG, eH, as, bN int32
	var e, at, eI, eJ, au, eK, eL, I, av, eM, eN, eO, bO, bP, eP, eQ int32
	var a4, a5, bQ, bR, bS, bT, a6, Y, bU, bV, eR, bW, bX, O, bY, eS int32
	var eT, eU, eV, bZ, b0, eW, b1, aw, b2, b3, a7, eX, eY, Z, eZ, e0 int32
	var e1, e2, g, aa, e3, e4, e5, e6, h, J, ax, e7, b4, e8, e9, fa int32
	var fb, fc, a8, S, fd, b5, fe, b6, ff, fg, E, fh, fi, fj, fk, fl int32
	var b7, b8, fm, fn, ay, b9, ca, cb, fo, cc, fp, cd, fq, fr, T, fs int32
	var P, ft, ce, fu, cf, fv, fw, fx, cg, a9, U, fy, ch, fz, ci, fA int32
	var fB, F, fC, fD, fE, fF, fG, cj, ck, fH, fI, az, cl, cm, cn, fJ int32
	var fK, co, fL, cp, fM, fN, V, fO, Q, fP, cq, fQ, cr, cs, fR, d int32
	var c, fS, fT, fU, fV, ct, cu, cv, K, cw, fW, fX, fY, fZ, cx, cy int32
	var f0, aA, cz, cA, cB, cC, ba, f1, cD, f2, f3, f4, f5, f6, f7, f8 int32
	var f9, ga, gb, gc, aB, cE, gd, cF, ge, gf, gg, gh, gi, bb, w, gj int32
	var cG, gk, cH, gl, gm, y, gn, gp, gq, gr, gs, cI, cJ, gt, cK, cL int32
	var cM, gu, gv, gw, cN, bc, aC, gx, cO, gy, cP, gz, gA, ab, gB, aD int32
	var gC, cQ, gD, cR, gE, cS, gF, cT, gG, gH, z, gI, gJ, gK, gL, gM int32
	var cU, cV, gN, cW, cX, cY, gO, gP, cZ, gQ, c0, gR, gS, ac, gT, aE int32
	var gU, c1, gV, c2, c3, gW, u, gX, c4, gY, c5, gZ, g0, B, c6, g1 int32
	var g2, g3, bd, c7, c8, c9, da, be, bf, db, bg, dc, dd, de, g4, bh int32
	var df, g5, g6, bi, dg, dh, W, di, dj, aF, f, g7, bj, dk, g8, g9 int32
	var G, ha, hb, dl, hc, dm, hd, he, v, dn, do, dp, bk, hf, dq, hg int32
	var hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, aG, dr, hr, ds, hs, dt int32
	var ht, hu, x, hv, du, dv, dw, bl, hw, dx, hx, hy, hz, hA, hB, hC int32
	var hD, hE, hF, hG, hH, aH, hI, dy, A, bm, hJ, dz, hK, hL, hM, hN int32
	var hO, hP, hQ, hR, hS, hT, hU, aI, hV, C, bn, hW, dA, hX, hY, hZ int32
	var h0, h1, h2, h3, h4, h5, h6, h7, ad, h8, aJ, dB, h9, ia, dC, dD int32
	var dE, ib, ic, id, ie, bo, bp, bq, br, dF, dG, dH, dI, dJ, bs, dK int32
	var dL, D, bt, ig, dM, ih, ii, ij, ik, il, im, in, io, ip, iq, ir int32
	var aK, bu, is, dN, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, aL int32
	var H, bv, dO, iE, iF, dP, iG, iH, iI, bw, bx, by, bz, dQ, dR, aM int32
	var dS, dT, bA, dU, dV, dW, dX, R, aN, dY, bB, bC, bD, bE, bF, bG int32
	var dZ, d0, d1, d2, d3, d4, d5, bH, iJ, iK, d6, bI, d7, d8, ae, aO int32
	var aP, af, d9, ea, eb, bJ, bK, ec, ed, ee, ef, ag, eg, eh, aQ, aR int32
	var aS, L, i, j, k, q, l, r, n, s, o, p, t, iL, ei, ah int32
	var aT, aU, aV, aW, aX, aY, aZ, X, a0, ej, ek, ai, aj, ak, al, am int32
	var an, ao, ap, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex int32
	var ey, a1, ez, eA, aq int32
	var iM int64
	_, _ = eH, eO
	bL = 0
	eB = m.G0
	b = eB - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bL
	eC = m.G1
	iM = *(*int64)(unsafe.Add(a, uint32(eC)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iM
	if l3 == bL {
		goto w
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a2 < 0 {
		goto d
	}
	if a2 == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 64512
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av + 98896
	eM = m.G10
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_Format(m, eN, av+98279, b)
	a = m.M
d:
	eg = m.G1
	Fn2867(m, eg+64493, 57, eg+1585)
	a = m.M
	aq = 0
e:
	m.G0 = b + 96
	return aq
y:
	if ap == 0 {
		goto i
	}
	el = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < el {
		goto i
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = em
	if em != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
i:
	if ak == 0 {
		goto j
	}
	en = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < en {
		goto j
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eo
	if eo != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
j:
	if aj == 0 {
		goto k
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ep {
		goto k
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eq
	if eq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
k:
	if ao == 0 {
		goto l
	}
	er = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < er {
		goto l
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = es
	if es != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
l:
	if al == 0 {
		goto m
	}
	et = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < et {
		goto m
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eu
	if eu != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
m:
	if an == 0 {
		goto n
	}
	ev = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ev {
		goto n
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ew
	if ew != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
n:
	if ai == 0 {
		goto o
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ex {
		goto o
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ey
	if ey != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
o:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a1 == 0 {
		aq = am
		goto e
	}
	ez = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ez {
		aq = am
		goto e
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eA
	if eA != 0 {
		aq = am
		goto e
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	aq = am
	goto e
f:
	ej = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ej {
		goto z
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ek
	if ek != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
z:
	ai = aT
	aj = aU
	ak = aV
	al = aW
	am = aZ
	an = aX
	ao = aY
	ap = a0
	goto y
a:
	iL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn2856(m, iL)
	a = m.M
	Fn2856(m, t)
	a = m.M
	Fn2856(m, q)
	a = m.M
	Fn2856(m, s)
	a = m.M
	ei = m.G1
	Fn2867(m, ei+64493, r, ei+1585)
	a = m.M
	ah = 0
	if o == ah {
		ai = ah
		aj = i
		ak = j
		al = k
		am = ah
		an = l
		ao = n
		ap = p
		goto y
	}
	aT = ah
	aU = i
	aV = j
	aW = k
	aX = l
	aY = n
	aZ = ah
	X = o
	a0 = p
	goto f
g:
	L = 0
	i = L
	j = L
	k = L
	q = aQ
	l = L
	r = aR
	n = L
	s = aS
	o = L
	p = L
	t = L
	goto a
A:
	aQ = at
	aR = eh
	aS = 0
	goto g
B:
	Z = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[27])))
	e0 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[28])))
	e1 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[29])))
	e2 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[30])))
	g = Fn2864(m, Z+658128, eZ, e0, e1, e2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	if g != 0 {
		goto az
	}
	eh = 60
	goto A
aA:
	eP = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eQ = m.G43
	if eP == eQ {
		goto aB
	}
	a6 = 0
	Y = I
	bU = b + 68
	bV = -2147483647
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	eR = Fn2865(m, Y, bU, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eR
	Fn2856(m, a6)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bW {
		goto C
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bX
	if bX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
C:
	O = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if O != 0 {
		goto aD
	}
	bY = 0
	aQ = bY
	aR = au
	aS = bY
	goto g
aE:
	if N == 0 {
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bO {
		goto d
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bP
	if bP != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto d
p:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = at
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[26])))
	if eJ == at {
		goto B
	}
	au = 58
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[35])))
	I = Fn2866(m, eL)
	a = m.M
	if I != 0 {
		goto aA
	}
	eh = au
	goto A
w:
	if l2 != 1 {
		goto ay
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	bN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bN {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bN + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	e = as
	goto p
x:
	eD = m.G1
	eE = Fn2908(m, l3, l1+l2<<2, b+64, b+60, l2, a2, eD+64512)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if eE < 0 {
		goto aE
	}
	if l2 != 0 {
		e = N
		goto p
	}
	if N != 0 {
		e = N
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 64512
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + 98896
	eF = m.G10
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_Format(m, eG, ar+98279, b+32)
	a = m.M
	goto d
ax:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bM {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bM + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a3
	goto x
aB:
	a4 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bQ {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bQ + 1
aH:
	bR = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bR {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bR + 1
aI:
	bS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bS {
		goto D
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bT
	if bT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
D:
	a6 = a5
	Y = a4
	bU = b + 64
	bV = 2
	goto aC
aD:
	eS = m.G31
	if O == eS {
		goto E
	}
	eT = m.G30
	if O == eT {
		goto E
	}
	eU = m.G5
	if O != eU {
		goto aJ
	}
E:
	eV = m.G31
	b1 = base.B2i32(O != eV)
	aw = O
aK:
	b2 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < b2 {
		goto F
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = b3
	if b3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
F:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a7
	if b1 == a7 {
		goto B
	}
	eX = m.G23
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	Fn2917(m, eY)
	a = m.M
	aQ = 0
	aR = au
	aS = a7
	goto g
aJ:
	bZ = 0
	b0 = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if !(bZ <= b0) {
		aQ = 0
		aR = au
		aS = bZ
		goto g
	}
	eW = *(*int32)(unsafe.Add(a, uint32(b)+92))
	b1 = base.B2i32(b0 == 0)
	aw = eW
	goto aK
az:
	aa = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[31])))
	e4 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[28])))
	e5 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[29])))
	e6 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[32])))
	h = Fn2864(m, aa+658144, e3, e4, e5, e6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	if h == 0 {
		J = 0
		i = J
		j = J
		k = J
		q = at
		l = J
		r = 74
		n = J
		s = J
		o = g
		p = J
		t = J
		goto a
	}
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax
	e7 = m.G5
	b4 = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < b4 {
		goto aL
	}
	e8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e8))) = b4 + 1
aL:
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[33])))
	fb = m.Env.PyObject_HasAttrWithError(m, e, fa)
	a = m.M
	fc = m.G5
	a8 = 84
	S = 0
	switch fb + 1 {
	case 0:
		i = S
		j = fc
		k = S
		q = S
		l = S
		r = a8
		n = S
		s = ax
		o = g
		p = h
		t = S
		goto a
	case 1:
		goto G
	default:
	}
	fd = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[33])))
	fe = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(fe)+72))
	if b6 == 0 {
		goto aM
	}
	ff = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, e, b5)
	a = m.M
	E = ff
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	fh = m.G5
	if E == 0 {
		bJ = fh
		bK = a8
		goto q
	}
	fi = m.G31
	if E == fi {
		goto H
	}
	fj = m.G30
	if E == fj {
		goto H
	}
	fk = m.G5
	if E != fk {
		goto aO
	}
H:
	fl = m.G31
	ay = E
	b9 = base.B2i32(E != fl)
aP:
	ca = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ca {
		goto I
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cb
	if cb != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if b9 != 0 {
		goto G
	}
	fo = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[33])))
	fp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(fp)+72))
	if cd == 0 {
		goto aQ
	}
	fq = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, e, cc)
	a = m.M
	T = fq
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = T
	fs = m.G5
	if T != 0 {
		goto aS
	}
	P = 0
	i = P
	j = fs
	k = P
	q = P
	l = P
	r = 85
	n = P
	s = P
	o = g
	p = h
	t = P
	goto a
J:
	ag = 0
	i = ag
	j = ec
	k = ag
	q = ed
	l = ag
	r = ee
	n = ag
	s = ef
	o = g
	p = h
	t = ag
	goto a
q:
	ec = bJ
	ed = 0
	ee = bK
	ef = ax
	goto J
K:
	ec = d9
	ed = ea
	ee = eb
	ef = 0
	goto J
b:
	c = Fn2918(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	if c != 0 {
		goto aT
	}
	bJ = d
	bK = 89
	goto q
L:
	fR = m.G5
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
	d = cs
	goto b
G:
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[34])))
	fx = m.Env.PyObject_HasAttrWithError(m, e, fw)
	a = m.M
	cg = m.G5
	a9 = 86
	U = 0
	switch fx + 1 {
	case 0:
		i = U
		j = cg
		k = U
		q = U
		l = U
		r = a9
		n = U
		s = ax
		o = g
		p = h
		t = U
		goto a
	case 1:
		d = cg
		goto b
	default:
	}
	fy = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[34])))
	fz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(fz)+72))
	if ci == 0 {
		goto aU
	}
	fA = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, e, ch)
	a = m.M
	F = fA
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = F
	fC = m.G5
	if F == 0 {
		bJ = fC
		bK = a9
		goto q
	}
	fD = m.G31
	if F == fD {
		goto M
	}
	fE = m.G30
	if F == fE {
		goto M
	}
	fF = m.G5
	if F != fF {
		goto aW
	}
M:
	fG = m.G31
	az = F
	cl = base.B2i32(F != fG)
aX:
	cm = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cm {
		goto N
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cn
	if cn != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	fJ = m.G5
	if cl != 0 {
		d = fJ
		goto b
	}
	fK = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[34])))
	fL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(fL)+72))
	if cp == 0 {
		goto aY
	}
	fM = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, e, co)
	a = m.M
	V = fM
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V
	fO = m.G5
	if V != 0 {
		goto a0
	}
	Q = 0
	i = Q
	j = fO
	k = Q
	q = Q
	l = Q
	r = 87
	n = Q
	s = Q
	o = g
	p = h
	t = Q
	goto a
aM:
	fg = m.Env.PyObject_GetAttr(m, e, b5)
	a = m.M
	E = fg
	goto aN
aO:
	b7 = 0
	b8 = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	fm = m.G5
	if b8 < b7 {
		d9 = fm
		ea = b7
		eb = a8
		goto K
	}
	fn = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ay = fn
	b9 = base.B2i32(b8 == 0)
	goto aP
aQ:
	fr = m.Env.PyObject_GetAttr(m, e, cc)
	a = m.M
	T = fr
	goto aR
aS:
	ft = m.G5
	ce = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < ce {
		d = T
		goto b
	}
	fu = m.G5
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = cf
	if cf == 0 {
		cs = T
		goto L
	}
	d = T
	goto b
aU:
	fB = m.Env.PyObject_GetAttr(m, e, ch)
	a = m.M
	F = fB
	goto aV
aW:
	cj = 0
	ck = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	fH = m.G5
	if ck < cj {
		d9 = fH
		ea = cj
		eb = a9
		goto K
	}
	fI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	az = fI
	cl = base.B2i32(ck == 0)
	goto aX
aY:
	fN = m.Env.PyObject_GetAttr(m, e, co)
	a = m.M
	V = fN
	goto aZ
a0:
	fP = m.G5
	cq = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < cq {
		d = V
		goto b
	}
	fQ = m.G5
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = cr
	if cr != 0 {
		d = V
		goto b
	}
	cs = V
	goto L
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	fS = m.G31
	if d == fS {
		goto O
	}
	fT = m.G30
	if d == fT {
		goto O
	}
	fU = m.G5
	if d != fU {
		goto a1
	}
O:
	fV = m.G31
	cv = base.B2i32(d == fV)
a2:
	if cv != 0 {
		goto a3
	}
	K = Fn2919(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K
	cw = 93
	if K != 0 {
		goto a4
	}
	aO = cw
	aP = 0
r:
	af = 0
	i = c
	j = d
	k = af
	q = af
	l = af
	r = aO
	n = af
	s = aP
	o = g
	p = h
	t = af
	goto a
a1:
	ct = 0
	cu = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ct <= cu {
		cv = cu
		goto a2
	}
	aO = 91
	aP = ct
	goto r
P:
	aO = 94
	aP = 0
	goto r
Q:
	iJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[36])))
	d6 = Fn2909(m, b+92, iK)
	a = m.M
	if d6 == 0 {
		goto P
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	d7 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < d7 {
		goto R
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = d8
	if d8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
R:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	aT = ae
	aU = c
	aV = d
	aW = ae
	aX = ae
	aY = ae
	aZ = d6
	X = g
	a0 = h
	goto f
S:
	bH = 0
	aT = bH
	aU = c
	aV = d
	aW = bH
	aX = bH
	aY = cC
	aZ = c
	X = g
	a0 = h
	goto f
a3:
	gd = m.G5
	cF = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < cF {
		goto a5
	}
	ge = m.G5
	*(*int32)(unsafe.Add(a, uint32(ge))) = cF + 1
a5:
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[37])))
	gh = m.Env.PyObject_HasAttrWithError(m, e, gg)
	a = m.M
	gi = m.G5
	bb = 99
	w = 0
	switch gh + 1 {
	case 0:
		i = c
		j = d
		k = w
		q = w
		l = w
		r = bb
		n = gi
		s = w
		o = g
		p = h
		t = w
		goto a
	case 1:
		goto a6
	default:
	}
	gj = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[37])))
	gk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(gk)+72))
	if cH == 0 {
		goto a7
	}
	gl = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, e, cG)
	a = m.M
	y = gl
a8:
	gn = m.G5
	if y == 0 {
		bF = bb
		bG = gn
		goto s
	}
	gp = m.G31
	if y == gp {
		goto T
	}
	gq = m.G30
	if y == gq {
		goto T
	}
	gr = m.G5
	if y != gr {
		goto a9
	}
T:
	gs = m.G31
	cK = base.B2i32(y == gs)
ba:
	cL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cL {
		goto U
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cM
	if cM != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
U:
	if cK != 0 {
		goto bb
	}
a6:
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[38])))
	gw = m.Env.PyObject_HasAttrWithError(m, e, gv)
	a = m.M
	cN = m.G5
	bc = 101
	aC = 0
	switch gw + 1 {
	case 0:
		i = c
		j = d
		k = aC
		q = aC
		l = aC
		r = bc
		n = cN
		s = aC
		o = g
		p = h
		t = w
		goto a
	case 1:
		u = cN
		goto c
	default:
	}
	gE = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[38])))
	gF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(gF)+72))
	if cT == 0 {
		goto bc
	}
	gG = m.T0[cT].(func(*base.Module, int32, int32) int32)(m, e, cS)
	a = m.M
	z = gG
bd:
	gI = m.G5
	if z == 0 {
		bF = bc
		bG = gI
		goto s
	}
	gJ = m.G31
	if z == gJ {
		goto V
	}
	gK = m.G30
	if z == gK {
		goto V
	}
	gL = m.G5
	if z != gL {
		goto be
	}
V:
	gM = m.G31
	cW = base.B2i32(z == gM)
bf:
	cX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cX {
		goto W
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cY
	if cY != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
W:
	gO = m.G5
	if cW == 0 {
		u = gO
		goto c
	}
	gP = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[38])))
	gQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(gQ)+72))
	if c0 == 0 {
		goto bg
	}
	gR = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, e, cZ)
	a = m.M
	ac = gR
bh:
	gT = m.G5
	if ac != 0 {
		goto bi
	}
	aE = 0
	i = c
	j = d
	k = aE
	q = aE
	l = aE
	r = 102
	n = gT
	s = aE
	o = g
	p = h
	t = w
	goto a
a4:
	fW = m.G31
	if K == fW {
		goto X
	}
	fX = m.G30
	if K == fX {
		goto X
	}
	fY = m.G5
	if K != fY {
		goto bj
	}
X:
	fZ = m.G31
	aA = K
	cz = base.B2i32(K != fZ)
bk:
	cA = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cA {
		goto Y
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cB
	if cB != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
Y:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cC
	if cz != 0 {
		goto bl
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f1 = m.G17
	if ba != f1 {
		goto bm
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cD {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cD + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	goto Q
bj:
	cx = 0
	cy = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if cy < cx {
		aO = cw
		aP = cx
		goto r
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aA = f0
	cz = base.B2i32(cy == 0)
	goto bk
bl:
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cE {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cE + 1
	goto S
bm:
	f2 = m.G36
	if ba != f2 {
		goto bo
	}
	f3 = m.G36
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+44))
	f5 = m.T0[f4].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aB = f5
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	if aB != 0 {
		goto Q
	}
	goto P
bo:
	f6 = m.G35
	if ba == f6 {
		f7 = m.G35
		f8 = *(*int32)(unsafe.Add(a, uint32(f7)+44))
		f9 = m.T0[f8].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		aB = f9
		goto Z
	}
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[39])))
	gc = m.Env.PyObject_Format(m, c, gb)
	a = m.M
	aB = gc
	goto Z
aa:
	d5 = 0
	i = c
	j = d
	k = d5
	q = d0
	l = d5
	r = d1
	n = d2
	s = d3
	o = g
	p = h
	t = d4
	goto a
s:
	dZ = 0
	d0 = dZ
	d1 = bF
	d2 = bG
	d3 = dZ
	d4 = w
	goto aa
t:
	d0 = bB
	d1 = bC
	d2 = bD
	d3 = bE
	d4 = 0
	goto aa
c:
	gX = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[40])))
	gY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(gY)+72))
	if c5 == 0 {
		goto bp
	}
	gZ = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, d, c4)
	a = m.M
	B = gZ
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = B
	c6 = 106
	if B == 0 {
		bF = c6
		bG = u
		goto s
	}
	g1 = m.G31
	if B == g1 {
		goto ab
	}
	g2 = m.G30
	if B == g2 {
		goto ab
	}
	g3 = m.G5
	if B != g3 {
		goto br
	}
ab:
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	c7 = base.B2i32(bd < 1073741824)
	c8 = m.G31
	if B != c8 {
		bg = B
		dc = c7
		dd = bd
		goto ac
	}
	bi = c8
	dg = c7
	dh = bd
bs:
	if dg == 0 {
		aF = bi
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = dh + 1
	W = *(*int32)(unsafe.Add(a, uint32(b)+92))
	di = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < di {
		aF = W
		goto u
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dj
	if dj != 0 {
		aF = W
		goto u
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	aF = W
u:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	f = aF
ad:
	g7 = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[41])))
	dk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dk {
		G = bj
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dk + 1
	g8 = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[41])))
	G = g9
bt:
	ha = m.G5
	if u == ha {
		goto bu
	}
	hb = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[42])))
	hc = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(hc)+72))
	if dm == 0 {
		goto bv
	}
	hd = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, u, dl)
	a = m.M
	v = hd
bw:
	if v != 0 {
		goto bx
	}
	dn = 0
	i = c
	j = d
	k = f
	q = dn
	l = G
	r = 111
	n = u
	s = dn
	o = g
	p = h
	t = w
	goto a
ae:
	gW = m.G5
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
	u = c3
	goto c
bb:
	gx = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[37])))
	gy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(gy)+72))
	if cP == 0 {
		goto by
	}
	gz = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, e, cO)
	a = m.M
	ab = gz
bz:
	gB = m.G5
	if ab != 0 {
		goto bA
	}
	aD = 0
	i = c
	j = d
	k = aD
	q = aD
	l = aD
	r = 100
	n = gB
	s = aD
	o = g
	p = h
	t = w
	goto a
a7:
	gm = m.Env.PyObject_GetAttr(m, e, cG)
	a = m.M
	y = gm
	goto a8
a9:
	cI = 0
	cJ = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	gt = m.G5
	if cJ < cI {
		bB = y
		bC = bb
		bD = gt
		bE = cI
		goto t
	}
	cK = cJ
	goto ba
by:
	gA = m.Env.PyObject_GetAttr(m, e, cO)
	a = m.M
	ab = gA
	goto bz
bA:
	gC = m.G5
	cQ = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < cQ {
		u = ab
		goto c
	}
	gD = m.G5
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = cR
	if cR == 0 {
		c3 = ab
		goto ae
	}
	u = ab
	goto c
bc:
	gH = m.Env.PyObject_GetAttr(m, e, cS)
	a = m.M
	z = gH
	goto bd
be:
	cU = 0
	cV = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	gN = m.G5
	if cV < cU {
		bB = z
		bC = bc
		bD = gN
		bE = cU
		goto t
	}
	cW = cV
	goto bf
bg:
	gS = m.Env.PyObject_GetAttr(m, e, cZ)
	a = m.M
	ac = gS
	goto bh
bi:
	gU = m.G5
	c1 = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < c1 {
		u = ac
		goto c
	}
	gV = m.G5
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = c2
	if c2 != 0 {
		u = ac
		goto c
	}
	c3 = ac
	goto ae
bp:
	g0 = m.Env.PyObject_GetAttr(m, d, c4)
	a = m.M
	B = g0
	goto bq
ac:
	if dc == 0 {
		goto af
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = de
	if de != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	g4 = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[43])))
	df = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < df {
		f = bh
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = df + 1
	g5 = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[43])))
	f = g6
	goto ad
br:
	c9 = 0
	da = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if !(c9 <= da) {
		bB = 0
		bC = c6
		bD = u
		bE = c9
		goto t
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	db = base.B2i32(bf < 1073741824)
	if da != 0 {
		bi = be
		dg = db
		dh = bf
		goto bs
	}
	bg = be
	dc = db
	dd = bf
	goto ac
ag:
	i = c
	j = d
	k = f
	q = D
	l = v
	r = 112
	n = u
	s = 0
	o = g
	p = h
	t = w
	goto a
h:
	dY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dY {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = dY + 1
bB:
	aT = R
	aU = c
	aV = d
	aW = f
	aX = aN
	aY = u
	aZ = R
	X = g
	a0 = h
	goto f
v:
	bt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ig = m.G17
	if bt != ig {
		goto bC
	}
	dM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dM {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dM + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
bE:
	bu = *(*int32)(unsafe.Add(a, uint32(v)+4))
	is = m.G17
	if bu != is {
		goto bF
	}
	dN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dN {
		H = v
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = dN + 1
	H = v
ah:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bv
	dO = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = iF
	dP = *(*int32)(unsafe.Add(a, uint32(bv)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	iG = *(*int32)(unsafe.Add(a, uint32(D)+8))
	iH = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	iI = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bw = 25
	bx = 31
	by = 2
	bz = 7
	dQ = *(*int32)(unsafe.Add(a, uint32(D)+16))
	dR = *(*int32)(unsafe.Add(a, uint32(H)+16))
	aM = Fn2920(m, b+64, 5, iG+iH+iI+13, dP<<(uint(bw)%32)>>(uint(bx)%32)+int32(uint32(dP)>>(uint(by)%32))&bz|(dQ<<(uint(bw)%32)>>(uint(bx)%32)+int32(uint32(dQ)>>(uint(by)%32))&bz)|(dR<<(uint(bw)%32)>>(uint(bx)%32)+int32(uint32(dR)>>(uint(by)%32))&bz))
	a = m.M
	if aM != 0 {
		goto bG
	}
	i = c
	j = d
	k = f
	q = D
	l = v
	r = 112
	n = u
	s = 0
	o = g
	p = h
	t = H
	goto a
bu:
	hr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[46])))
	hs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(hs)+72))
	if dt == 0 {
		goto bH
	}
	ht = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, d, ds)
	a = m.M
	x = ht
bI:
	hv = m.G5
	if x != 0 {
		goto bJ
	}
	du = 0
	i = c
	j = d
	k = f
	q = du
	l = G
	r = 115
	n = hv
	s = du
	o = g
	p = h
	t = w
	goto a
bv:
	he = m.Env.PyObject_GetAttr(m, u, dl)
	a = m.M
	v = he
	goto bw
bx:
	do = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < do {
		goto ai
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dp
	if dp != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ai:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hf = m.G17
	if bk != hf {
		goto bK
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dq {
		D = c
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dq + 1
	D = c
	goto v
bK:
	hg = m.G36
	if bk != hg {
		goto bL
	}
	hh = m.G36
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+44))
	hj = m.T0[hi].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aG = hj
aj:
	if aG != 0 {
		D = aG
		goto v
	}
	dr = 0
	i = c
	j = d
	k = f
	q = dr
	l = v
	r = 112
	n = u
	s = dr
	o = g
	p = h
	t = w
	goto a
bL:
	hk = m.G35
	if bk == hk {
		hl = m.G35
		hm = *(*int32)(unsafe.Add(a, uint32(hl)+44))
		hn = m.T0[hm].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		aG = hn
		goto aj
	}
	ho = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[39])))
	hq = m.Env.PyObject_Format(m, c, hp)
	a = m.M
	aG = hq
	goto aj
bH:
	hu = m.Env.PyObject_GetAttr(m, d, ds)
	a = m.M
	x = hu
	goto bI
bJ:
	dv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dv {
		goto ak
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dw
	if dw != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ak:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hw = m.G17
	if bl != hw {
		goto bM
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dx {
		A = c
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dx + 1
	A = c
al:
	bm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hJ = m.G17
	if bm != hJ {
		goto bN
	}
	dz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dz {
		C = f
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dz + 1
	C = f
am:
	bn = *(*int32)(unsafe.Add(a, uint32(x)+4))
	hW = m.G17
	if bn != hW {
		goto bO
	}
	dA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dA {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = dA + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	aJ = x
bQ:
	dB = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ia
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	dC = *(*int32)(unsafe.Add(a, uint32(A)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	dD = *(*int32)(unsafe.Add(a, uint32(C)+16))
	dE = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	ib = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ic = *(*int32)(unsafe.Add(a, uint32(A)+8))
	id = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	ie = m.G5
	bo = 25
	bp = 31
	bq = 2
	br = 7
	dF = Fn2920(m, b+64, 5, id+(ic+ib)+19, dD<<(uint(bo)%32)>>(uint(bp)%32)+int32(uint32(dD)>>(uint(bq)%32))&br|(dC<<(uint(bo)%32)>>(uint(bp)%32)+int32(uint32(dC)>>(uint(bq)%32))&br)|(dE<<(uint(bo)%32)>>(uint(bp)%32)+int32(uint32(dE)>>(uint(bq)%32))&br))
	a = m.M
	if dF != 0 {
		goto bR
	}
	i = c
	j = d
	k = f
	q = 0
	l = x
	r = 116
	n = ie
	s = A
	o = g
	p = h
	t = C
	goto a
bM:
	hx = m.G36
	if bl != hx {
		goto bS
	}
	hy = m.G36
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+44))
	hA = m.T0[hz].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aH = hA
an:
	hI = m.G5
	if aH != 0 {
		A = aH
		goto al
	}
	dy = 0
	i = c
	j = d
	k = f
	q = dy
	l = x
	r = 116
	n = hI
	s = dy
	o = g
	p = h
	t = w
	goto a
bS:
	hB = m.G35
	if bl == hB {
		hC = m.G35
		hD = *(*int32)(unsafe.Add(a, uint32(hC)+44))
		hE = m.T0[hD].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		aH = hE
		goto an
	}
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[39])))
	hH = m.Env.PyObject_Format(m, c, hG)
	a = m.M
	aH = hH
	goto an
bN:
	hK = m.G36
	if bm != hK {
		goto bT
	}
	hL = m.G36
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+44))
	hN = m.T0[hM].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	aI = hN
ao:
	hV = m.G5
	if aI != 0 {
		C = aI
		goto am
	}
	i = c
	j = d
	k = f
	q = 0
	l = x
	r = 116
	n = hV
	s = A
	o = g
	p = h
	t = w
	goto a
bT:
	hO = m.G35
	if bm == hO {
		hP = m.G35
		hQ = *(*int32)(unsafe.Add(a, uint32(hP)+44))
		hR = m.T0[hQ].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		aI = hR
		goto ao
	}
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[39])))
	hU = m.Env.PyObject_Format(m, f, hT)
	a = m.M
	aI = hU
	goto ao
bO:
	hX = m.G36
	if bn != hX {
		goto bU
	}
	hY = m.G36
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+44))
	h0 = m.T0[hZ].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	ad = h0
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	h8 = m.G5
	if ad != 0 {
		aJ = ad
		goto bQ
	}
	i = c
	j = d
	k = f
	q = 0
	l = x
	r = 116
	n = h8
	s = A
	o = g
	p = h
	t = C
	goto a
bU:
	h1 = m.G35
	if bn == h1 {
		h2 = m.G35
		h3 = *(*int32)(unsafe.Add(a, uint32(h2)+44))
		h4 = m.T0[h3].(func(*base.Module, int32) int32)(m, x)
		a = m.M
		ad = h4
		goto ap
	}
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[39])))
	h7 = m.Env.PyObject_Format(m, x, h6)
	a = m.M
	ad = h7
	goto ap
bR:
	dG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dG {
		goto aq
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dH
	if dH != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aq:
	dI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dI {
		goto ar
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dJ
	if dJ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ar:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dK = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dK {
		goto as
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = dL
	if dL != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	R = dF
	aN = x
	goto h
bC:
	ih = m.G36
	if bt != ih {
		goto bV
	}
	ii = m.G36
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+44))
	ik = m.T0[ij].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	aK = ik
at:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK
	if aK == 0 {
		goto ag
	}
	goto bE
bV:
	il = m.G35
	if bt == il {
		im = m.G35
		in = *(*int32)(unsafe.Add(a, uint32(im)+44))
		io = m.T0[in].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		aK = io
		goto at
	}
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[39])))
	ir = m.Env.PyObject_Format(m, f, iq)
	a = m.M
	aK = ir
	goto at
bF:
	it = m.G36
	if bu != it {
		goto bW
	}
	iu = m.G36
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+44))
	iw = m.T0[iv].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	aL = iw
au:
	if aL == 0 {
		goto ag
	}
	H = aL
	goto ah
bW:
	ix = m.G35
	if bu == ix {
		iy = m.G35
		iz = *(*int32)(unsafe.Add(a, uint32(iy)+44))
		iA = m.T0[iz].(func(*base.Module, int32) int32)(m, v)
		a = m.M
		aL = iA
		goto au
	}
	iB = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[39])))
	iD = m.Env.PyObject_Format(m, v, iC)
	a = m.M
	aL = iD
	goto au
bG:
	dS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dS {
		goto av
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dT
	if dT != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
av:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dU = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dU {
		goto aw
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = dV
	if dV != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	dW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dW {
		R = aM
		aN = v
		goto h
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dX
	if dX != 0 {
		R = aM
		aN = v
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	R = aM
	aN = v
	goto h
}
func Fn4036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fF, b, bj, fG, ay, b6, bk, b7, bl, b8, bm, b9, bn, ca, fH, fI int32
	var bo, cb, bp, cc, bq, cd, br, ce, az, fJ, fK, fL, fM, fN, cf, cg int32
	var bs, ch, bt, fO, ci, cj, bu, P, Q, fP, fQ, fR, fS, ck, cl, v int32
	var l, c, h, aA, bv, fT, fU, g, cm, cn, co, aB, fV, fW, fX, fY int32
	var aC, cp, cq, cr, cs, ct, cu, cv, cw, p, fZ, bw, w, f0, cx, ac int32
	var cy, aD, cz, f1, ad, ae, R, cA, cB, f2, bx, f3, af, cC, cD, f4 int32
	var f5, f6, cE, r, f7, cF, f8, cG, f9, ga, x, cH, cI, cJ, cK, cL int32
	var gb, by, gc, ag, cM, cN, gd, ge, gf, cO, s, gg, cP, gh, cQ, gi int32
	var gj, H, cR, cS, gk, gl, d, cT, cU, cV, cW, cX, cY, ah, gm, cZ int32
	var c0, gn, gp, gq, c1, gr, c2, c3, c4, c5, c6, c7, c8, bz, c9, gs int32
	var gt, gu, ai, da, db, bA, gv, dc, gw, gx, gy, gz, gA, gB, gC, gD int32
	var gE, gF, gG, aE, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, I int32
	var gH, gI, S, do, dp, bB, gJ, gK, aj, dq, dr, ds, dt, aF, du, dv int32
	var dw, aG, dx, dy, dz, aH, aI, aJ, dA, y, z, A, B, C, dB, aK int32
	var dC, dD, D, q, E, J, F, dE, dF, dG, dH, dI, dJ, dK, dL, ak int32
	var gL, e, gM, K, gN, n, gO, gP, gQ, al, bC, bD, dM, dN, bE, bF int32
	var dO, bG, gR, bH, dP, gS, dQ, bI, dR, bJ, bK, dS, dT, bL, dU, gT int32
	var i, aL, gU, gV, gW, gX, aM, dV, L, dW, dX, dY, gY, f, gZ, N int32
	var g0, o, g1, g2, g3, am, bM, bN, dZ, d0, bO, bP, d1, bQ, g4, bR int32
	var d2, g5, d3, bS, d4, bT, bU, d5, d6, bV, d7, g6, j, aN, g7, g8 int32
	var d8, d9, ea, T, aO, aP, g9, ha, aQ, eb, ec, ed, ee, aR, aS, aT int32
	var aU, ef, eg, hb, hc, hd, eh, k, ei, ej, he, hf, aV, ek, el, em int32
	var en, eo, ep, hg, eq, er, es, hh, et, aW, hi, aX, aY, eu, ev, ew int32
	var ex, ey, ez, aZ, eA, eB, hj, hk, hl, hm, hn, ho, bW, an, ao, ap int32
	var aq, bX, bY, bZ, eC, a0, hp, a1, a2, eD, eE, eF, eG, eH, eI, ar int32
	var O, a3, eJ, eK, eL, a4, eM, eN, eO, a5, eP, eQ, eR, t, b0, hq int32
	var eS, eT, eU, b1, eV, as, eW, b2, eX, U, V, b3, hr, eY, hs, eZ int32
	var e0, e1, a6, e2, e3, e4, e5, e6, e7, W, a7, a8, ht, hu, a9, e8 int32
	var e9, fa, fb, fc, fd, X, hv, at, au, av, fe, Y, hw, ff, hx, fg int32
	var fh, b4, fi, b5, Z, aa, ab, fj, fk, u, G, fl, fm, ba, fn, fo int32
	var bb, fp, fq, bc, fr, fs, bd, ft, fu, aw, be, hy, hz, hA, bf, fv int32
	var fw, bg, fx, fy, bh, fz, fA, bi, fB, fC, fD, ax int32
	var fE, hB, hC int64
	var hD float64
	_, _, _, _ = fL, ha, hu, hA
	fF = m.G0
	b = fF - 160
	m.G0 = b
	fE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fE
	bj = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fG
	hB = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hC
	if l3 == 0 {
		goto ab
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ay < 0 {
		goto j
	}
	if ay == 0 {
		goto ab
	}
	b6 = l1 + l2<<2
	switch l2 {
	case 0:
		goto aO
	case 1:
		goto ac
	case 2:
		goto ad
	case 3:
		goto ae
	case 4:
		goto aP
	default:
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = az + 75563
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = az + 24710
	fJ = m.G10
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_Format(m, fK, az+98279, b)
	a = m.M
k:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bg == 0 {
		goto p
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fx {
		goto p
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fy
	if fy != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
p:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bh == 0 {
		goto q
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fz {
		goto q
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fA
	if fA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
q:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bi == 0 {
		goto r
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fB {
		goto r
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fC
	if fC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
r:
	fD = m.G1
	Fn3792(m, fD+75517, 678, fD+969)
	a = m.M
	ax = 0
l:
	m.G0 = b + 160
	return ax
j:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bf == 0 {
		goto k
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fv {
		goto k
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fw
	if fw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	goto k
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = be + 75563
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = be + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = be + 24710
	hy = m.G10
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	hA = m.Env.PyErr_Format(m, hz, be+98279, b+32)
	a = m.M
	goto j
aR:
	aw = Q + 2
	goto c
aS:
	aw = Q + 3
	goto c
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	l = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c = *(*int32)(unsafe.Add(a, uint32(b)+100))
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA < 1073741824 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
af:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bv
	fT = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	g = m.Env.PyObject_VectorcallMethod(m, fU, b+64, int32(-2147483647), bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = g
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cm {
		goto ag
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cn
	if cn != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = co
	aB = 679
	if g == co {
		at = bv
		au = c
		av = aB
		goto d
	}
	fV = m.G31
	if g == fV {
		goto ah
	}
	fW = m.G30
	if g == fW {
		goto ah
	}
	fX = m.G5
	if g != fX {
		goto aU
	}
ah:
	fY = m.G31
	cq = base.B2i32(g == fY)
aV:
	cr = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cr {
		goto ai
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cs
	if cs != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ai:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ct
	if cq == ct {
		goto aW
	}
	cu = m.G5
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < cv {
		u = cu
		G = c
		goto e
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = cv + 1
	u = cw
	G = c
e:
	fl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fl {
		goto aj
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fm
	if fm != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aj:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ba == 0 {
		goto s
	}
	fn = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fn {
		goto s
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fo
	if fo != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
s:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bb == 0 {
		goto t
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fp {
		goto t
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fq
	if fq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
t:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bc == 0 {
		goto u
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fr {
		goto u
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fs
	if fs != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
u:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bd == 0 {
		ax = u
		goto l
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ft {
		ax = u
		goto l
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fu
	if fu != 0 {
		ax = u
		goto l
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	ax = u
	goto l
ak:
	cf = 0
	cg = (cf - l2) & 3
	if cg == cf {
		bu = l2
		goto aX
	}
	bs = b + 96 + l2<<2
	ch = cg
	bt = l2
aY:
	fO = *(*int32)(unsafe.Add(a, uint32(bs)))
	if fO == 0 {
		aw = bt
		goto c
	}
	ci = bt + 1
	cj = ch + -1
	if cj != 0 {
		bs = bs + 4
		ch = cj
		bt = ci
		goto aY
	}
	bu = ci
aX:
	if uint32(l2+-1) < 3 {
		goto m
	}
	P = b + 96 + bu<<2
	Q = bu
aZ:
	fP = *(*int32)(unsafe.Add(a, uint32(P)))
	if fP == 0 {
		aw = Q
		goto c
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if fQ != 0 {
		goto a0
	}
	aw = Q + 1
	goto c
aO:
	fM = m.G1
	fN = Fn3958(m, l3, b6, b+64, b+96, l2, ay, fM+75563)
	a = m.M
	if fN < 0 {
		goto j
	}
	goto ak
ab:
	if l2 != 4 {
		goto aQ
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	cb = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cb {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cb + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cc {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cc + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cd {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cd + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ce {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ce + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = br
	goto m
ac:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	ca = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ca {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = ca + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bn
	fH = m.G1
	fI = Fn3958(m, l3, b6, b+64, b+96, l2, ay, fH+75563)
	a = m.M
	if fI < 0 {
		goto j
	}
	if 3 < uint32(l2) {
		goto m
	}
	goto ak
ad:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < b9 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = b9 + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bm
	goto ac
ae:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < b8 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = b8 + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bl
	goto ad
aP:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < b7 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = b7 + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bk
	goto ae
a0:
	fR = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if fR == 0 {
		goto aR
	}
	fS = *(*int32)(unsafe.Add(a, uint32(P+12)))
	if fS == 0 {
		goto aS
	}
	ck = 4
	cl = Q + ck
	if cl != ck {
		P = P + 16
		Q = cl
		goto aZ
	}
	goto m
aT:
	*(*int32)(unsafe.Add(a, uint32(c))) = aA + 1
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	if aA == 1073741823 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aA + 2
	goto af
v:
	if aa == 0 {
		u = Z
		G = ab
		goto e
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fj {
		u = Z
		G = ab
		goto e
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fk
	if fk != 0 {
		u = Z
		G = ab
		goto e
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	u = Z
	G = ab
	goto e
f:
	hw = m.G5
	ff = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < ff {
		goto a9
	}
	hx = m.G5
	*(*int32)(unsafe.Add(a, uint32(hx))) = ff + 1
a9:
	fg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fg {
		goto al
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fh
	if fh != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	b4 = m.G5
	fi = *(*int32)(unsafe.Add(a, uint32(b4)))
	if fi <= 1073741823 {
		goto ba
	}
	Z = b4
	aa = Y
	ab = b4
	goto v
d:
	fe = m.G1
	Fn3792(m, fe+75517, av, fe+969)
	a = m.M
	Z = 0
	aa = at
	ab = au
	goto v
w:
	eC = *(*int32)(unsafe.Add(a, uint32(p)+92))
	a0 = *(*int32)(unsafe.Add(a, uint32(eC)))
	hp = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(eC))) = hp
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if a0 == 0 {
		goto x
	}
	eD = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eD {
		goto x
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eE
	if eE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
x:
	if a2 == 0 {
		goto y
	}
	eF = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eF {
		goto y
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eG
	if eG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
y:
	if a1 == 0 {
		goto z
	}
	eH = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eH {
		goto z
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eI
	if eI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
z:
	ar = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = O
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if a3 == O {
		goto A
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eJ {
		goto A
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eK
	if eK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
A:
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eL
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a4 == eL {
		goto B
	}
	eM = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eM {
		goto B
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eN
	if eN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
B:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eO
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if a5 == eO {
		goto C
	}
	eP = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eP {
		goto C
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eQ
	if eQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
C:
	eR = *(*int32)(unsafe.Add(a, uint32(ar)+92))
	t = *(*int32)(unsafe.Add(a, uint32(eR)))
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(eR))) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b0
	if t == b0 {
		goto bb
	}
	hq = m.G5
	if t != hq {
		goto bc
	}
bb:
	eS = 0
	if t == eS {
		goto D
	}
	eT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eT {
		goto D
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eU
	if eU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	eX = 0
	U = eX
	V = eX
	b3 = eS
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = U
	Fn3793(m, ar, b+140, b+144, b+148)
	a = m.M
	hr = m.G5
	eY = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < eY {
		goto be
	}
	hs = m.G5
	*(*int32)(unsafe.Add(a, uint32(hs))) = eY + 1
be:
	eZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eZ {
		goto am
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e0
	if e0 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
am:
	e1 = *(*int32)(unsafe.Add(a, uint32(ar)+92))
	a6 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = b3
	if a6 == 0 {
		goto E
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < e2 {
		goto E
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = e3
	if e3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
E:
	if V == 0 {
		goto F
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < e4 {
		goto F
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = e5
	if e5 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
F:
	if U == 0 {
		goto G
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e6 {
		goto G
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e7
	if e7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
G:
	W = *(*int32)(unsafe.Add(a, uint32(b)+148))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if a8 == 0 {
		goto an
	}
	ht = *(*int32)(unsafe.Add(a, uint32(a8)+20))
	if ht == W {
		goto an
	}
	hu = m.Env.PyException_SetTraceback(m, a8, W)
	a = m.M
an:
	a9 = *(*int32)(unsafe.Add(a, uint32(ar)+88))
	*(*int32)(unsafe.Add(a, uint32(ar)+88)) = a8
	if a9 == 0 {
		goto H
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < e8 {
		goto H
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = e9
	if e9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
H:
	if a7 == 0 {
		goto I
	}
	fa = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fa {
		goto I
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fb
	if fb != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
I:
	if W == 0 {
		goto J
	}
	fc = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fc {
		goto J
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fd
	if fd != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
J:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = X
	hv = m.G5
	at = bY
	au = hv
	av = bZ
	goto d
g:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dE
	if E == dE {
		goto K
	}
	dF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dF {
		goto K
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dG
	if dG != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
K:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dH
	if D == dH {
		goto L
	}
	dI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dI {
		goto L
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dJ
	if dJ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
L:
	if F == 0 {
		goto M
	}
	dK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dK {
		goto M
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dL
	if dL != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
M:
	ak = *(*int32)(unsafe.Add(a, uint32(p)+88))
	if ak != 0 {
		goto bf
	}
	e = 0
bg:
	gM = m.G77
	K = *(*int32)(unsafe.Add(a, uint32(gM)))
	gN = m.G76
	if e == K {
		L = ak
		goto N
	}
	n = *(*int32)(unsafe.Add(a, uint32(gN)))
	if e == n {
		L = ak
		goto N
	}
	gO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+84))
	if -1 < gP {
		goto ao
	}
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if gQ&64 == 0 {
		goto ao
	}
	if K == 0 {
		goto bh
	}
	al = 1
	if e == K {
		i = al
		goto a
	}
	if e == n {
		i = al
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if bC != 0 {
		goto bi
	}
	bD = e
bj:
	if bD == 0 {
		goto bk
	}
	dM = *(*int32)(unsafe.Add(a, uint32(bD)+128))
	if dM != K {
		bD = dM
		goto bj
	}
	i = al
a:
	aL = i
O:
	aM = ak
	dV = aL
bl:
	if dV == 0 {
		goto bm
	}
	L = aM
N:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = dW
	if L == dW {
		goto n
	}
	dX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dX {
		goto n
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dY
	if dY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
n:
	et = *(*int32)(unsafe.Add(a, uint32(p)+92))
	aW = *(*int32)(unsafe.Add(a, uint32(et)))
	hi = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(et))) = hi
	aX = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aW == 0 {
		goto P
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eu {
		goto P
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ev
	if ev != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
P:
	if aY == 0 {
		goto Q
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ew {
		goto Q
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ex
	if ex != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
Q:
	if aX == 0 {
		Y = q
		goto f
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ey {
		Y = q
		goto f
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ez
	if ez != 0 {
		Y = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	Y = q
	goto f
h:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dB
	aK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aK == dB {
		D = y
		q = z
		E = A
		J = B
		F = C
		goto g
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dC {
		D = y
		q = z
		E = A
		J = B
		F = C
		goto g
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dD
	if dD != 0 {
		D = y
		q = z
		E = A
		J = B
		F = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	D = y
	q = z
	E = A
	J = B
	F = C
	goto g
o:
	dA = 0
	y = dA
	z = aH
	A = aI
	B = aJ
	C = dA
	goto h
ap:
	aH = 0
	aI = l
	aJ = 683
	goto o
aq:
	dz = 0
	y = dz
	z = dz
	A = l
	B = cH
	C = x
	goto h
R:
	gH = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[52])))
	S = m.Env.PyUnicode_Concat(m, gI, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = S
	if S == 0 {
		goto bn
	}
	do = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < do {
		goto ar
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dp
	if dp != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	gJ = m.G63
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	aj = Fn3797(m, gK, b+68, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bB
	dq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dq {
		goto as
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dr
	if dr != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	ds = 686
	if aj != 0 {
		goto bo
	}
	dt = 0
	y = dt
	z = d
	A = dt
	B = ds
	C = bB
	goto h
bp:
	dd = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dd {
		goto at
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = de
	if de != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
at:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = df
	if ae == df {
		goto S
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dg {
		goto S
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dh
	if dh != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
S:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = di
	if ad == di {
		goto T
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dj {
		goto T
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dk
	if dk != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
T:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dl
	if R == dl {
		goto U
	}
	dm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dm {
		goto U
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dn
	if dn != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	Y = d
	goto f
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	bA = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gv = m.G17
	if bA != gv {
		goto br
	}
	dc = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dc {
		I = v
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = dc + 1
	I = v
	goto R
au:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	c9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c9 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c9 + 1
bs:
	gs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gs
	gt = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ai = m.Env.PyObject_VectorcallMethod(m, gu, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ai
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < da {
		goto av
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = db
	if db != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if ai != 0 {
		goto bp
	}
	bY = d
	bZ = 695
	goto w
V:
	if bz != 0 {
		goto bq
	}
	goto au
bt:
	c7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c7 {
		at = aC
		au = c
		av = aB
		goto d
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c8
	if c8 != 0 {
		at = aC
		au = c
		av = aB
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	at = aC
	au = c
	av = aB
	goto d
aU:
	aC = 0
	cp = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if cp < aC {
		goto bt
	}
	cq = cp
	goto aV
aW:
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(p)+92))
	bw = fZ
bu:
	w = *(*int32)(unsafe.Add(a, uint32(bw)))
	if w == 0 {
		goto bv
	}
	f0 = m.G5
	if w != f0 {
		goto bw
	}
bv:
	cx = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if cx != 0 {
		bw = cx
		goto bu
	}
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ac
	ad = ac
	ae = ac
	R = ac
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l
	cA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cA {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cA + 1
by:
	cB = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[54])))
	bx = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[55])))
	f3 = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, f2, bx, f3)
	a = m.M
	if af == 0 {
		goto bz
	}
	cC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cC {
		r = af
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cC + 1
	r = af
aw:
	f7 = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[56])))
	f8 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(f8)+72))
	if cG == 0 {
		goto bA
	}
	f9 = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, r, cF)
	a = m.M
	x = f9
bB:
	cH = 683
	if x != 0 {
		goto bC
	}
	cI = 0
	y = r
	z = cI
	A = l
	B = cH
	C = cI
	goto h
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = w
	cy = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cy {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cy + 1
bD:
	aD = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aD
	cz = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cz {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cz + 1
bE:
	f1 = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	ad = w
	ae = aD
	R = f1
	goto bx
bz:
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		goto bF
	}
	f4 = m.G11
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_GivenExceptionMatches(m, cD, f5)
	a = m.M
	if f6 == 0 {
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	cE = Fn3813(m, bx)
	a = m.M
	if cE == 0 {
		goto ap
	}
	r = cE
	goto aw
bA:
	ga = m.Env.PyObject_GetAttr(m, r, cF)
	a = m.M
	x = ga
	goto bB
bC:
	cJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cJ {
		goto ax
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cK
	if cK != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ax:
	cL = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[54])))
	by = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[55])))
	gc = *(*int32)(unsafe.Add(a, uint32(by)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, gb, by, gc)
	a = m.M
	if ag == 0 {
		goto bG
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cM {
		s = ag
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cM + 1
	s = ag
ay:
	gg = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[57])))
	gh = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(gh)+72))
	if cQ == 0 {
		goto bH
	}
	gi = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, s, cP)
	a = m.M
	H = gi
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = H
	if H == 0 {
		c3 = s
		c4 = l
		c5 = x
		goto az
	}
	cR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cR {
		goto aA
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cS
	if cS != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	d = m.Env.PyObject_VectorcallMethod(m, gl, b+64, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	cT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cT {
		goto aB
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cU
	if cU != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	cV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cV {
		goto aC
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cW
	if cW != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aC:
	cX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cX {
		goto aD
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cY
	if cY != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aD:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ah
	if d == ah {
		c3 = ah
		c4 = ah
		c5 = ah
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	gm = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[59])))
	if d == cZ {
		goto au
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gn = m.G36
	if c0 != gn {
		goto bJ
	}
	gp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bz = (gp ^ -1) & 1
	goto V
bG:
	cN = m.Env.PyErr_Occurred(m)
	a = m.M
	if cN == 0 {
		goto bK
	}
	gd = m.G11
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = m.Env.PyErr_GivenExceptionMatches(m, cN, ge)
	a = m.M
	if gf == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bK:
	cO = Fn3813(m, by)
	a = m.M
	if cO == 0 {
		goto aq
	}
	s = cO
	goto ay
bH:
	gj = m.Env.PyObject_GetAttr(m, s, cP)
	a = m.M
	H = gj
	goto bI
az:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c6
	D = c3
	q = c6
	E = c4
	J = 683
	F = c5
	goto g
bJ:
	gq = m.G35
	if c0 == gq {
		hD = *(*float64)(unsafe.Add(a, uint32(d)+8))
		bz = base.F64_ne(hD, float64(0))
		goto V
	}
	c1 = 0
	gr = m.Env.PyObject_RichCompare(m, d, cZ, int32(3))
	a = m.M
	c2 = Fn3988(m, gr)
	a = m.M
	if c1 <= c2 {
		bz = c2
		goto V
	}
	aH = d
	aI = c1
	aJ = 684
	goto o
br:
	gw = m.G36
	if bA != gw {
		goto bL
	}
	gx = m.G36
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+44))
	gz = m.T0[gy].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	aE = gz
aE:
	if aE != 0 {
		I = aE
		goto R
	}
	aH = d
	aI = 0
	aJ = 686
	goto o
bL:
	gA = m.G35
	if bA == gA {
		gB = m.G35
		gC = *(*int32)(unsafe.Add(a, uint32(gB)+44))
		gD = m.T0[gC].(func(*base.Module, int32) int32)(m, v)
		a = m.M
		aE = gD
		goto aE
	}
	gE = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[60])))
	gG = m.Env.PyObject_Format(m, v, gF)
	a = m.M
	aE = gG
	goto aE
bn:
	dw = 0
	aG = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aG == dw {
		goto W
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dx {
		goto W
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dy
	if dy != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
W:
	y = 0
	z = d
	A = dw
	B = 686
	C = I
	goto h
bo:
	aF = 0
	Fn3842(m, aj, aF, aF, aF)
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < du {
		goto aF
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dv
	if dv != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	aH = d
	aI = aF
	aJ = ds
	goto o
bf:
	gL = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	e = gL
	goto bg
i:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(ao))) = bX
	*(*int32)(unsafe.Add(a, uint32(aq))) = bX
	*(*int32)(unsafe.Add(a, uint32(an))) = bX
	bY = q
	bZ = ap
	goto w
bM:
	aZ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	Fn3987(m, aZ, b+120, b+116, b+112)
	a = m.M
	Fn3793(m, aZ, b+132, b+128, b+124)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eA {
		goto aG
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eB
	if eB != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aG:
	hj = *(*int32)(unsafe.Add(a, uint32(b)+120))
	hk = *(*int32)(unsafe.Add(a, uint32(b)+116))
	hl = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn3794(m, aZ, hj, hk, hl)
	a = m.M
	hm = *(*int32)(unsafe.Add(a, uint32(b)+132))
	hn = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ho = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn3838(m, aZ, hm, hn, ho)
	a = m.M
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bW
	an = b + 112
	ao = b + 116
	ap = 693
	aq = b + 120
	goto i
bm:
	if aM != 0 {
		goto bN
	}
	f = 0
bO:
	gZ = m.G64
	N = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g0 = m.G65
	if f == N {
		goto X
	}
	o = *(*int32)(unsafe.Add(a, uint32(g0)))
	if f == o {
		goto X
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+84))
	if -1 < g2 {
		goto aH
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g3&64 == 0 {
		goto aH
	}
	if N == 0 {
		goto bP
	}
	am = 1
	if f == N {
		j = am
		goto b
	}
	if f == o {
		j = am
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if bM != 0 {
		goto bQ
	}
	bN = f
bR:
	if bN == 0 {
		goto bS
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(bN)+128))
	if dZ != N {
		bN = dZ
		goto bR
	}
	j = am
b:
	aN = j
Y:
	d8 = aN
bT:
	if d8 == 0 {
		goto bU
	}
X:
	d9 = m.G1
	Fn3792(m, d9+75517, J, d9+969)
	a = m.M
	Fn3793(m, p, b+156, b+152, b+136)
	a = m.M
	ea = m.Env.PyThreadState_Get(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+156))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aP == 0 {
		goto aI
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(aP)+20))
	if g9 == T {
		goto aI
	}
	ha = m.Env.PyException_SetTraceback(m, aP, T)
	a = m.M
aI:
	aQ = *(*int32)(unsafe.Add(a, uint32(ea)+88))
	*(*int32)(unsafe.Add(a, uint32(ea)+88)) = aP
	if aQ == 0 {
		goto Z
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eb {
		goto Z
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ec
	if ec != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
Z:
	if aO == 0 {
		goto aa
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ed {
		goto aa
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ee
	if ee != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aa:
	aR = 691
	aS = b + 136
	aT = b + 152
	aU = b + 156
	if T == 0 {
		an = aS
		ao = aT
		ap = aR
		aq = aU
		goto i
	}
	ef = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ef {
		an = aS
		ao = aT
		ap = aR
		aq = aU
		goto i
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eg
	if eg != 0 {
		an = aS
		ao = aT
		ap = aR
		aq = aU
		goto i
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	an = aS
	ao = aT
	ap = aR
	aq = aU
	goto i
ao:
	gU = m.Env.PyErr_GivenExceptionMatches(m, e, K)
	a = m.M
	if gU == 0 {
		goto bV
	}
	gV = *(*int32)(unsafe.Add(a, uint32(p)+88))
	L = gV
	goto N
bh:
	dQ = 1
	if e == n {
		i = dQ
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if bI == 0 {
		goto bW
	}
	dR = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	if 1 <= dR {
		goto bX
	}
	aL = 0
	goto O
bk:
	gR = m.G14
	if K == gR {
		i = al
		goto a
	}
	bH = e
bY:
	if bH == 0 {
		goto bZ
	}
	dP = *(*int32)(unsafe.Add(a, uint32(bH)+128))
	if dP != n {
		bH = dP
		goto bY
	}
	i = al
	goto a
bi:
	dN = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	if !(1 <= dN) {
		aL = 0
		goto O
	}
	bE = bC + 16
	bF = dN + -1
b0:
	dO = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = base.B2i32(dO == K) | base.B2i32(dO == n)
	if bG != 0 {
		i = bG
		goto a
	}
	if bF != 0 {
		bE = bE + 4
		bF = bF + -1
		goto b0
	}
	i = bG
	goto a
bZ:
	gS = m.G14
	aL = base.B2i32(n == gS)
	goto O
bW:
	bL = e
b1:
	if bL == 0 {
		goto b2
	}
	dU = *(*int32)(unsafe.Add(a, uint32(bL)+128))
	if dU != n {
		bL = dU
		goto b1
	}
	i = dQ
	goto a
bX:
	bJ = bI + 16
	bK = dR + -1
b3:
	dS = *(*int32)(unsafe.Add(a, uint32(bJ)))
	dT = base.B2i32(dS == n)
	if dS == n {
		i = dT
		goto a
	}
	if bK != 0 {
		bJ = bJ + 4
		bK = bK + -1
		goto b3
	}
	i = dT
	goto a
b2:
	gT = m.G14
	i = base.B2i32(n == gT)
	goto a
bV:
	gW = m.Env.PyErr_GivenExceptionMatches(m, e, n)
	a = m.M
	gX = *(*int32)(unsafe.Add(a, uint32(p)+88))
	aM = gX
	dV = gW
	goto bl
bN:
	gY = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	f = gY
	goto bO
bU:
	hb = m.G71
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = Fn3791(m, p, hc)
	a = m.M
	if hd == 0 {
		bY = q
		bZ = J
		goto w
	}
	eh = m.G1
	Fn3792(m, eh+75517, J, eh+969)
	a = m.M
	Fn3793(m, p, b+136, b+152, b+156)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ei = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ei {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ei + 1
b4:
	ej = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ej {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ej + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aV = m.Env.PyObject_VectorcallMethod(m, hf, b+64, int32(-2147483646), int32(0))
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ek {
		goto aJ
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = el
	if el != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aJ:
	if aV == 0 {
		goto bM
	}
	em = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < em {
		goto aK
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = en
	if en != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aK:
	eo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eo {
		goto aL
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ep
	if ep != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aL:
	hg = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn3770(m, hg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	eq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eq {
		goto aM
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = er
	if er != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aM:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = es
	hh = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn3770(m, hh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = es
	goto n
aH:
	g7 = m.Env.PyErr_GivenExceptionMatches(m, f, N)
	a = m.M
	if g7 != 0 {
		goto X
	}
	g8 = m.Env.PyErr_GivenExceptionMatches(m, f, o)
	a = m.M
	d8 = g8
	goto bT
bP:
	d3 = 1
	if f == o {
		j = d3
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if bS == 0 {
		goto b6
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	if 1 <= d4 {
		goto b7
	}
	aN = 0
	goto Y
bS:
	g4 = m.G14
	if N == g4 {
		j = am
		goto b
	}
	bR = f
b8:
	if bR == 0 {
		goto b9
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(bR)+128))
	if d2 != o {
		bR = d2
		goto b8
	}
	j = am
	goto b
bQ:
	d0 = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	if !(1 <= d0) {
		aN = 0
		goto Y
	}
	bO = bM + 16
	bP = d0 + -1
ca:
	d1 = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = base.B2i32(d1 == N) | base.B2i32(d1 == o)
	if bQ != 0 {
		j = bQ
		goto b
	}
	if bP != 0 {
		bO = bO + 4
		bP = bP + -1
		goto ca
	}
	j = bQ
	goto b
b9:
	g5 = m.G14
	aN = base.B2i32(o == g5)
	goto Y
b6:
	bV = f
cb:
	if bV == 0 {
		goto cc
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(bV)+128))
	if d7 != o {
		bV = d7
		goto cb
	}
	j = d3
	goto b
b7:
	bT = bS + 16
	bU = d4 + -1
cd:
	d5 = *(*int32)(unsafe.Add(a, uint32(bT)))
	d6 = base.B2i32(d5 == o)
	if d5 == o {
		j = d6
		goto b
	}
	if bU != 0 {
		bT = bT + 4
		bU = bU + -1
		goto cd
	}
	j = d6
	goto b
cc:
	g6 = m.G14
	j = base.B2i32(o == g6)
	goto b
bc:
	b1 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < eV {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = eV + 1
ce:
	as = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if as != 0 {
		goto cf
	}
	b2 = 0
aN:
	U = b2
	V = b1
	b3 = t
	goto bd
cf:
	eW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eW {
		b2 = as
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = eW + 1
	b2 = as
	goto aN
ba:
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b5))) = fi + 1
	Z = b5
	aa = Y
	ab = b5
	goto v
}
func Fn4045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b1, fz, b, fA, bp, bq, b2, fB, fC, J, aM, fD, fE, fF, aN, b3 int32
	var d, fG, b4, fH, b5, fI, aO, fJ, fK, fL, b6, b7, fM, t, b8, fN int32
	var b9, fO, ca, fP, fQ, aP, cb, cc, cd, c, fR, fS, ce, fT, cf, fU int32
	var fV, ac, cg, ch, fW, ci, aQ, fX, aR, cj, fY, fZ, f0, ck, f1, cl int32
	var f2, f3, l, f4, f5, f6, f7, cm, cn, co, cp, cq, cr, aS, f8, aT int32
	var cs, f9, ga, gb, ct, gc, cu, gd, ge, h, br, gf, cv, cw, gg, gh int32
	var gi, gj, gk, gl, gm, gn, gp, gq, gr, aU, gs, aV, bs, cx, B, gt int32
	var gu, u, cy, cz, cA, aW, cB, gv, gw, cC, cD, gx, cE, gy, cF, gz int32
	var gA, ad, bt, cG, cH, gB, gC, cI, gD, cJ, gE, gF, n, cK, bu, gG int32
	var gH, p, cL, bv, cM, cN, cO, bw, gI, gJ, gK, gL, cP, cQ, cR, cS int32
	var cT, cU, gM, bx, gN, at, cV, cW, gO, gP, gQ, cX, i, gR, cY, gS int32
	var cZ, gT, gU, v, aX, gV, c0, gW, c1, gX, gY, q, c2, c3, gZ, c4 int32
	var g0, c5, g1, g2, w, aY, c6, g3, by, g4, au, c7, c8, g5, g6, g7 int32
	var c9, x, g8, da, g9, db, ha, hb, ae, dc, dd, hc, hd, bz, bA, de int32
	var df, dg, dh, af, av, di, dj, e, dk, dl, dm, dn, do, dp, dq, dr int32
	var ds, dt, aZ, he, hf, hg, hh, du, dv, dw, dx, a0, dy, hi, a1, dz int32
	var hj, hk, a2, dA, hl, bB, dB, bC, hm, dC, hn, bD, ho, aw, dD, dE int32
	var hp, hq, hr, dF, f, hs, dG, ht, dH, hu, hv, y, dI, hw, dJ, hx int32
	var dK, hy, hz, o, dL, dM, dN, hA, dO, hB, dP, hC, hD, r, dQ, hE int32
	var bE, hF, ax, dR, dS, hG, hH, hI, dT, s, hJ, dU, hK, dV, hL, hM int32
	var ag, a3, dW, hN, hO, bF, bG, dX, dY, dZ, d0, ay, ah, d1, d2, j int32
	var d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, hP, hQ, hR, hS int32
	var ef, eg, bH, bI, eh, ei, ej, bJ, ek, el, bK, em, en, eo, ep, hT int32
	var k, eq, bL, hU, hV, g, er, es, bM, hW, et, hX, hY, hZ, h0, h1 int32
	var h2, h3, h4, h5, h6, h7, a4, z, bN, h8, h9, ia, eu, ib, ic, ev int32
	var ew, ex, ey, ez, A, eA, eB, eC, a5, eD, id, ie, eE, eF, eG, bO int32
	var C, D, E, ig, K, eH, ih, ii, az, ij, ik, aA, eI, eJ, eK, eL int32
	var eM, il, eN, eO, im, in, io, ip, eP, eQ, eR, eS, eT, eU, eV, eW int32
	var eX, F, eY, L, N, O, aB, aC, aD, aE, eZ, e0, a6, a7, a8, a9 int32
	var e1, ba, bb, bc, bd, be, bf, e2, e3, e4, e5, bP, G, P, Q, R int32
	var S, e6, e7, aF, ai, aj, H, ak, al, am, e8, e9, bQ, bR, bS, bT int32
	var bU, bg, bh, bi, bj, bk, fa, fb, bl, bm, bn, T, fc, fd, fe, bV int32
	var bW, bX, bY, bZ, aG, aH, aI, aJ, aK, ff, fg, fh, fi, fj, fk, fl int32
	var fm, U, V, W, X, an, fn, b0, ao, ap, aq, ar, as, fo, fp, Y int32
	var Z, aa, ab, fq, fr, fs, ft, fu, fv, I, bo, fw, fx, fy, aL int32
	var iq int64
	_, _, _ = fF, fL, ip
	b1 = 0
	fz = m.G0
	b = fz - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b1
	fA = m.G1
	iq = *(*int64)(unsafe.Add(a, uint32(fA)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iq
	if l3 == b1 {
		goto y
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bp < 0 {
		goto b
	}
	if bp == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto aJ
	default:
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aO + 85637
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aO + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aO + 98896
	fJ = m.G10
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_Format(m, fK, aO+98279, b+16)
	a = m.M
b:
	fy = m.G1
	Fn3792(m, fy+84297, 807, fy+969)
	a = m.M
	aL = 0
g:
	m.G0 = b + 112
	return aL
A:
	if t != 0 {
		goto aL
	}
	b8 = m.G1
	Fn3792(m, b8+84297, 808, b8+969)
	a = m.M
	I = 0
h:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bo == 0 {
		aL = I
		goto g
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fw {
		aL = I
		goto g
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fx
	if fx != 0 {
		aL = I
		goto g
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	aL = I
	goto g
aM:
	fM = m.Env.PyObject_GetAttr(m, d, b4)
	a = m.M
	t = fM
	goto A
aN:
	if J == 0 {
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b6 {
		goto b
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b7
	if b7 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto b
m:
	fG = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[63])))
	fH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(fH)+72))
	if b5 == 0 {
		goto aM
	}
	fI = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, d, b4)
	a = m.M
	t = fI
	goto A
y:
	if l2 != 1 {
		goto aK
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < b3 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = b3 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	d = aN
	goto m
z:
	fB = m.G1
	fC = Fn3958(m, l3, l1+l2<<2, b+80, b+68, l2, bp, fB+85637)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if fC < 0 {
		goto aN
	}
	if l2 != 0 {
		d = J
		goto m
	}
	if J != 0 {
		d = J
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aM + 85637
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aM + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM + 98896
	fD = m.G10
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = m.Env.PyErr_Format(m, fE, aM+98279, b+48)
	a = m.M
	goto b
aJ:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < b2 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = b2 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bq
	goto z
aL:
	fN = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[64])))
	fO = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(fO)+72))
	if ca == 0 {
		goto aQ
	}
	fP = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, t, b9)
	a = m.M
	aP = fP
aR:
	if aP != 0 {
		goto aS
	}
	cb = 0
	a6 = cb
	a7 = t
	a8 = cb
	a9 = 808
n:
	e1 = 0
	ba = a6
	bb = a7
	bc = e1
	bd = a8
	be = e1
	bf = a9
aT:
	e2 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < e2 {
		U = ba
		V = bc
		W = bd
		X = be
		an = bf
		goto f
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = e3
	if e3 == 0 {
		fh = ba
		fi = bb
		fj = bc
		fk = bd
		fl = be
		fm = bf
		goto B
	}
	U = ba
	V = bc
	W = bd
	X = be
	an = bf
f:
	fn = m.G1
	Fn3792(m, fn+84297, an, fn+969)
	a = m.M
	b0 = 0
	if U == b0 {
		Y = V
		Z = W
		aa = X
		ab = b0
		goto o
	}
	ao = U
	ap = V
	aq = W
	ar = X
	as = b0
p:
	fo = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fo {
		Y = ap
		Z = aq
		aa = ar
		ab = as
		goto o
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fp
	if fp != 0 {
		Y = ap
		Z = aq
		aa = ar
		ab = as
		goto o
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	Y = ap
	Z = aq
	aa = ar
	ab = as
o:
	if Z == 0 {
		goto q
	}
	fq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fq {
		goto q
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fr
	if fr != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
q:
	if Y == 0 {
		goto r
	}
	fs = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fs {
		goto r
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ft
	if ft != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
r:
	if aa == 0 {
		I = ab
		goto h
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fu {
		I = ab
		goto h
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fv
	if fv != 0 {
		I = ab
		goto h
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	I = ab
	goto h
aQ:
	fQ = m.Env.PyObject_GetAttr(m, t, b9)
	a = m.M
	aP = fQ
	goto aR
B:
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
	U = fh
	V = fj
	W = fk
	X = fl
	an = fm
	goto f
s:
	ff = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ff {
		U = c
		V = aH
		W = aI
		X = aJ
		an = aK
		goto f
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fg
	if fg != 0 {
		U = c
		V = aH
		W = aI
		X = aJ
		an = aK
		goto f
	}
	fh = c
	fi = aG
	fj = aH
	fk = aI
	fl = aJ
	fm = aK
	goto B
C:
	if bV == 0 {
		U = c
		V = bW
		W = bX
		X = bY
		an = bZ
		goto f
	}
	aG = bV
	aH = bW
	aI = bX
	aJ = bY
	aK = bZ
	goto s
i:
	fc = 0
	if T == fc {
		goto t
	}
	fd = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fd {
		goto t
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fe
	if fe != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
t:
	bV = bm
	bW = 0
	bX = bl
	bY = fc
	bZ = bn
	goto C
D:
	fa = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fa {
		bl = bg
		bm = bh
		bn = bi
		T = bk
		goto i
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fb
	if fb != 0 {
		bl = bg
		bm = bh
		bn = bi
		T = bk
		goto i
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	bl = bg
	bm = bh
	bn = bi
	T = bk
	goto i
E:
	if bT == 0 {
		bl = bQ
		bm = bR
		bn = bS
		T = bU
		goto i
	}
	bg = bQ
	bh = bR
	bi = bS
	bj = bT
	bk = bU
	goto D
c:
	e8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e8 {
		goto F
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = e9
	if e9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
F:
	bQ = aj
	bR = ai
	bS = ak
	bT = al
	bU = am
	goto E
d:
	e6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < e6 {
		goto G
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e7
	if e7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
G:
	aF = 0
	if P == aF {
		bQ = aF
		bR = aF
		bS = Q
		bT = R
		bU = S
		goto E
	}
	ai = aF
	aj = aF
	H = P
	ak = Q
	al = R
	am = S
	goto c
H:
	bP = 0
	G = e4
	P = bP
	Q = e5
	R = bP
	S = bP
	goto d
aS:
	cc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cc {
		goto I
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cd
	if cd != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	c = m.Env.PyList_New(m, int32(1))
	a = m.M
	if c == 0 {
		e4 = aP
		e5 = 808
		goto H
	}
	fR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(fR))) = aP
	fS = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[65])))
	fT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(fT)+72))
	if cf == 0 {
		goto aU
	}
	fU = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, d, ce)
	a = m.M
	ac = fU
aV:
	if ac != 0 {
		goto aW
	}
	F = 809
a:
	eY = 0
	L = eY
	N = eY
	O = F
e:
	aB = L
	aC = N
	aD = 0
	aE = O
j:
	eZ = m.G1
	Fn3792(m, eZ+84297, aE, eZ+969)
	a = m.M
	ao = c
	ap = aB
	aq = aC
	ar = aD
	as = 0
	goto p
aU:
	fV = m.Env.PyObject_GetAttr(m, d, ce)
	a = m.M
	ac = fV
	goto aV
J:
	a6 = c
	a7 = e0
	a8 = 0
	a9 = 813
	goto n
aW:
	cg = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cg {
		goto K
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ch
	if ch != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
K:
	fW = m.G5
	if ac != fW {
		goto aX
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fX = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[69])))
	if ci <= aQ {
		goto L
	}
	if aQ <= ci>>1 {
		goto L
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cj {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cj + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aQ + 1
	fY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(fY+aQ<<2))) = aR
k:
	gb = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[67])))
	gc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if cu == 0 {
		goto aZ
	}
	gd = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, d, ct)
	a = m.M
	h = gd
a0:
	if h != 0 {
		goto a1
	}
	F = 813
	goto a
aX:
	f0 = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[66])))
	f1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(f1)+72))
	if cl == 0 {
		goto a2
	}
	f2 = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, d, ck)
	a = m.M
	l = f2
a3:
	if l != 0 {
		goto a4
	}
	F = 811
	goto a
L:
	fZ = m.Env.PyList_Append(m, c, aR)
	a = m.M
	if fZ != -1 {
		goto k
	}
	F = 810
	goto a
a2:
	f3 = m.Env.PyObject_GetAttr(m, d, ck)
	a = m.M
	l = f3
	goto a3
a4:
	f4 = m.G31
	if l == f4 {
		goto M
	}
	f5 = m.G30
	if l == f5 {
		goto M
	}
	f6 = m.G5
	if l != f6 {
		goto a5
	}
M:
	f7 = m.G31
	co = base.B2i32(l == f7)
a6:
	cp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cp {
		goto N
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cq
	if cq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	if co == 0 {
		goto k
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f8 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[70])))
	if cr <= aS {
		goto O
	}
	if aS <= cr>>1 {
		goto O
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cs {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cs + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aS + 1
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(f9+aS<<2))) = aT
	goto k
a5:
	cm = 0
	cn = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if cm <= cn {
		co = cn
		goto a6
	}
	a6 = c
	a7 = l
	a8 = cm
	a9 = 811
	goto n
O:
	ga = m.Env.PyList_Append(m, c, aT)
	a = m.M
	if ga != -1 {
		goto k
	}
	F = 812
	goto a
aZ:
	ge = m.Env.PyObject_GetAttr(m, d, ct)
	a = m.M
	h = ge
	goto a0
a1:
	br = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gf = m.G17
	if br != gf {
		goto a8
	}
	cv = *(*int32)(unsafe.Add(a, uint32(h)))
	if cv <= 1073741823 {
		goto a9
	}
	B = h
u:
	gt = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[68])))
	u = m.Env.PyUnicode_Concat(m, gu, B)
	a = m.M
	if u != 0 {
		goto ba
	}
	e4 = B
	e5 = 813
	goto H
P:
	if 1073741823 < bs {
		B = aV
		goto u
	}
	cx = bs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cx
	if cx != 0 {
		B = aV
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	B = aV
	goto u
a8:
	gg = m.G36
	if br != gg {
		goto bb
	}
	gh = m.G36
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+44))
	gj = m.T0[gi].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	aU = gj
Q:
	if aU == 0 {
		e0 = h
		goto J
	}
	gs = *(*int32)(unsafe.Add(a, uint32(h)))
	aV = aU
	bs = gs
	goto P
a9:
	cw = cv + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cw
	aV = h
	bs = cw
	goto P
bb:
	gk = m.G35
	if br == gk {
		gl = m.G35
		gm = *(*int32)(unsafe.Add(a, uint32(gl)+44))
		gn = m.T0[gm].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		aU = gn
		goto Q
	}
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[60])))
	gr = m.Env.PyObject_Format(m, h, gq)
	a = m.M
	aU = gr
	goto Q
ba:
	cy = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cy {
		goto R
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cz
	if cz != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
R:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cA <= aW {
		goto S
	}
	if aW <= cA>>1 {
		goto S
	}
	cB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cB {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cB + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aW + 1
	gv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gv+aW<<2))) = u
bd:
	cC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cC {
		goto T
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cD
	if cD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	gx = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[71])))
	gy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(gy)+72))
	if cF == 0 {
		goto be
	}
	gz = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, d, cE)
	a = m.M
	ad = gz
bf:
	bt = 815
	if ad == 0 {
		F = bt
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cG {
		goto U
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cH
	if cH != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
U:
	gB = m.G5
	if ad == gB {
		goto V
	}
	gC = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[71])))
	gD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(gD)+72))
	if cJ == 0 {
		goto bg
	}
	gE = m.T0[cJ].(func(*base.Module, int32, int32) int32)(m, d, cI)
	a = m.M
	n = gE
bh:
	if n == 0 {
		F = bt
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cK {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cK + 1
bi:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bu
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	p = m.Env.PyObject_VectorcallMethod(m, gH, b+80, int32(-2147483647), bu)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cL {
		goto v
	}
	bv = cL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bv
	if bv != 0 {
		cN = bv
		goto bj
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cM {
		goto v
	}
	cN = cM
bj:
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cO
	if cO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	bw = 0
	if p == bw {
		aB = bw
		aC = bu
		aD = bw
		aE = bt
		goto j
	}
	gI = m.G31
	if p == gI {
		goto W
	}
	gJ = m.G30
	if p == gJ {
		goto W
	}
	gK = m.G5
	if p != gK {
		goto bk
	}
W:
	gL = m.G31
	cR = base.B2i32(p == gL)
bl:
	cS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cS {
		goto X
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cT
	if cT != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
X:
	if cR != 0 {
		goto V
	}
	cU = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[54])))
	bx = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[73])))
	gN = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, gM, bx, gN)
	a = m.M
	if at == 0 {
		goto bm
	}
	cV = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cV {
		i = at
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cV + 1
	i = at
Y:
	gR = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[71])))
	gS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(gS)+72))
	if cZ == 0 {
		goto bn
	}
	gT = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, d, cY)
	a = m.M
	v = gT
bo:
	aX = 0
	if v != 0 {
		goto bp
	}
	eG = 0
bq:
	G = i
	P = eG
	Q = 816
	R = 0
	S = aX
	goto d
S:
	gw = m.Env.PyList_Append(m, c, u)
	a = m.M
	if gw == -1 {
		e0 = u
		goto J
	}
	goto bd
be:
	gA = m.Env.PyObject_GetAttr(m, d, cE)
	a = m.M
	ad = gA
	goto bf
Z:
	ba = c
	bb = eT
	bc = eU
	bd = eX
	be = eW
	bf = eV
	goto aT
aa:
	aB = eP
	aC = eS
	aD = eR
	aE = eQ
	goto j
l:
	ig = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[74])))
	eH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eH {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = eH + 1
br:
	ih = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[75])))
	az = m.Env.PyUnicode_Join(m, ii, c)
	a = m.M
	if az != 0 {
		goto bs
	}
	eT = K
	eU = C
	eV = 833
	eW = D
	eX = E
	goto Z
V:
	bO = 0
	C = bO
	D = bO
	E = bO
	goto l
bg:
	gF = m.Env.PyObject_GetAttr(m, d, cI)
	a = m.M
	n = gF
	goto bh
bk:
	cP = 0
	cQ = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if cP <= cQ {
		cR = cQ
		goto bl
	}
	a6 = c
	a7 = p
	a8 = cP
	a9 = 815
	goto n
ab:
	F = 816
	goto a
bm:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto bt
	}
	gO = m.G11
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_GivenExceptionMatches(m, cW, gP)
	a = m.M
	if gQ == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bt:
	cX = Fn3813(m, bx)
	a = m.M
	if cX == 0 {
		goto ab
	}
	i = cX
	goto Y
bn:
	gU = m.Env.PyObject_GetAttr(m, d, cY)
	a = m.M
	v = gU
	goto bo
bp:
	gV = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[76])))
	gW = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if c1 == 0 {
		goto bu
	}
	gX = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, v, c0)
	a = m.M
	q = gX
bv:
	if q == 0 {
		eG = v
		goto bq
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c2 {
		goto ac
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c3
	if c3 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ac:
	gZ = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[67])))
	g0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(g0)+72))
	if c5 == 0 {
		goto bw
	}
	g1 = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, d, c4)
	a = m.M
	w = g1
bx:
	aY = 817
	if w != 0 {
		goto by
	}
	G = i
	P = 0
	Q = aY
	R = q
	S = aX
	goto d
bu:
	gY = m.Env.PyObject_GetAttr(m, v, c0)
	a = m.M
	q = gY
	goto bv
bw:
	g2 = m.Env.PyObject_GetAttr(m, d, c4)
	a = m.M
	w = g2
	goto bx
by:
	c6 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[54])))
	by = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[77])))
	g4 = *(*int32)(unsafe.Add(a, uint32(by)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, g3, by, g4)
	a = m.M
	if au == 0 {
		goto bz
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c7 {
		x = au
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = c7 + 1
	x = au
ad:
	g8 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[78])))
	g9 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	db = *(*int32)(unsafe.Add(a, uint32(g9)+72))
	if db == 0 {
		goto bA
	}
	ha = m.T0[db].(func(*base.Module, int32, int32) int32)(m, x, da)
	a = m.M
	ae = ha
bB:
	if ae != 0 {
		goto bC
	}
	G = i
	P = w
	Q = aY
	R = q
	S = x
	goto d
bz:
	c8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c8 == 0 {
		goto bD
	}
	g5 = m.G11
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_GivenExceptionMatches(m, c8, g6)
	a = m.M
	if g7 == 0 {
		G = i
		P = w
		Q = aY
		R = q
		S = aX
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bD:
	c9 = Fn3813(m, by)
	a = m.M
	if c9 == 0 {
		G = i
		P = w
		Q = aY
		R = q
		S = aX
		goto d
	}
	x = c9
	goto ad
bA:
	hb = m.Env.PyObject_GetAttr(m, x, da)
	a = m.M
	ae = hb
	goto bB
bC:
	dc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dc {
		goto ae
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dd
	if dd != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ae:
	hc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hd = m.G43
	if hc == hd {
		goto bE
	}
	af = 0
	av = i
	di = b + 80 | 4
	dj = -2147483645
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af
	e = Fn3797(m, av, di, dj)
	a = m.M
	if af == 0 {
		goto w
	}
	dk = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dk {
		goto w
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dl
	if dl != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
w:
	dm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dm {
		goto af
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dn
	if dn != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
af:
	do = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < do {
		goto ag
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dp
	if dp != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ag:
	dq = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dq {
		goto ah
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dr
	if dr != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ah:
	ds = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ds {
		goto ai
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dt
	if dt != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ai:
	aZ = 0
	if e != 0 {
		goto bG
	}
	L = aZ
	N = 0
	O = 816
	goto e
bE:
	bz = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	de = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < de {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = de + 1
bH:
	df = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < df {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = df + 1
bI:
	dg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dg {
		goto aj
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dh
	if dh != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aj:
	af = bA
	av = bz
	di = b + 80
	dj = 4
	goto bF
bG:
	he = m.G31
	if e == he {
		goto ak
	}
	hf = m.G30
	if e == hf {
		goto ak
	}
	hg = m.G5
	if e != hg {
		goto bJ
	}
ak:
	hh = m.G31
	dw = base.B2i32(e == hh)
bK:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dy = base.B2i32(a0 < dx) & base.B2i32(dx>>1 < a0)
	if dw == 0 {
		goto bL
	}
	hi = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[79])))
	if dy == 0 {
		goto bM
	}
	dz = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741824 <= dz {
		bC = a1
		goto al
	}
	bB = a1
	dB = dz
bN:
	*(*int32)(unsafe.Add(a, uint32(bB))) = dB + 1
	bC = bB
al:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a0 + 1
	hm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(hm+a0<<2))) = bC
am:
	dC = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[54])))
	bD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[73])))
	ho = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, hn, bD, ho)
	a = m.M
	if aw == 0 {
		goto bO
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dD {
		f = aw
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dD + 1
	f = aw
an:
	hs = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[71])))
	ht = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(ht)+72))
	if dH == 0 {
		goto bP
	}
	hu = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, d, dG)
	a = m.M
	y = hu
bQ:
	if y != 0 {
		goto bR
	}
	dI = 0
	aG = f
	aH = dI
	aI = e
	aJ = dI
	aK = 823
	goto s
bJ:
	du = 0
	dv = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if du <= dv {
		dw = dv
		goto bK
	}
	aB = 0
	aC = e
	aD = du
	aE = 818
	goto j
bL:
	hk = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[80])))
	if dy == 0 {
		goto bS
	}
	dA = *(*int32)(unsafe.Add(a, uint32(a2)))
	if dA < 1073741824 {
		bB = a2
		dB = dA
		goto bN
	}
	bC = a2
	goto al
bM:
	hj = m.Env.PyList_Append(m, c, a1)
	a = m.M
	if hj != -1 {
		goto am
	}
	L = aZ
	N = e
	O = 819
	goto e
bS:
	hl = m.Env.PyList_Append(m, c, a2)
	a = m.M
	if hl != -1 {
		goto am
	}
	L = aZ
	N = e
	O = 821
	goto e
ao:
	L = aZ
	N = e
	O = 823
	goto e
bO:
	dE = m.Env.PyErr_Occurred(m)
	a = m.M
	if dE == 0 {
		goto bT
	}
	hp = m.G11
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = m.Env.PyErr_GivenExceptionMatches(m, dE, hq)
	a = m.M
	if hr == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bT:
	dF = Fn3813(m, bD)
	a = m.M
	if dF == 0 {
		goto ao
	}
	f = dF
	goto an
bP:
	hv = m.Env.PyObject_GetAttr(m, d, dG)
	a = m.M
	y = hv
	goto bQ
bR:
	hw = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[76])))
	hx = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(hx)+72))
	if dK == 0 {
		goto bU
	}
	hy = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, y, dJ)
	a = m.M
	o = hy
bV:
	if o != 0 {
		goto bW
	}
	dL = 0
	ai = f
	aj = e
	H = y
	ak = 823
	al = dL
	am = dL
	goto c
bU:
	hz = m.Env.PyObject_GetAttr(m, y, dJ)
	a = m.M
	o = hz
	goto bV
bW:
	dM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dM {
		goto ap
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dN
	if dN != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ap:
	hA = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[67])))
	hB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(hB)+72))
	if dP == 0 {
		goto bX
	}
	hC = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, d, dO)
	a = m.M
	r = hC
bY:
	if r != 0 {
		goto bZ
	}
	bg = e
	bh = f
	bi = 824
	bj = o
	bk = 0
	goto D
bX:
	hD = m.Env.PyObject_GetAttr(m, d, dO)
	a = m.M
	r = hD
	goto bY
bZ:
	dQ = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[54])))
	bE = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[77])))
	hF = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, hE, bE, hF)
	a = m.M
	if ax == 0 {
		goto b0
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dR {
		s = ax
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dR + 1
	s = ax
aq:
	hJ = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[81])))
	hK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(hK)+72))
	if dV == 0 {
		goto b1
	}
	hL = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, s, dU)
	a = m.M
	ag = hL
b2:
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if ag == 0 {
		goto b3
	}
	if 1073741823 < a3 {
		goto ar
	}
	dW = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dW
	if dW != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ar:
	hN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hO = m.G43
	if hN == hO {
		goto b4
	}
	ay = f
	ah = 0
	d1 = -2147483645
	d2 = b + 80 | 4
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	j = Fn3797(m, ay, d2, d1)
	a = m.M
	if ah == 0 {
		goto x
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < d3 {
		goto x
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = d4
	if d4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
x:
	d5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d5 {
		goto as
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d6
	if d6 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
as:
	d7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d7 {
		goto at
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d8
	if d8 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
at:
	d9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < d9 {
		goto au
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ea
	if ea != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
au:
	eb = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eb {
		goto av
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ec
	if ec != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
av:
	if j != 0 {
		goto b6
	}
	L = 0
	N = e
	O = 823
	goto e
aw:
	ai = f
	aj = e
	H = r
	ak = 825
	al = o
	am = 0
	goto c
b0:
	dS = m.Env.PyErr_Occurred(m)
	a = m.M
	if dS == 0 {
		goto b7
	}
	hG = m.G11
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = m.Env.PyErr_GivenExceptionMatches(m, dS, hH)
	a = m.M
	if hI == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b7:
	dT = Fn3813(m, bE)
	a = m.M
	if dT == 0 {
		goto aw
	}
	s = dT
	goto aq
b1:
	hM = m.Env.PyObject_GetAttr(m, s, dU)
	a = m.M
	ag = hM
	goto b2
ax:
	if ei == 0 {
		goto b8
	}
	ej = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[82])))
	ek = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741824 <= ek {
		k = bJ
		goto ay
	}
	en = ek
	eo = bJ
	ep = ej + 804560
b9:
	*(*int32)(unsafe.Add(a, uint32(eo))) = en + 1
	hT = *(*int32)(unsafe.Add(a, uint32(ep)))
	k = hT
ay:
	eq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eq {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eq + 1
ca:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bL
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	g = m.Env.PyObject_VectorcallMethod(m, hV, b+80, int32(-2147483647), bL)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < er {
		goto az
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = es
	if es != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
az:
	if g != 0 {
		goto cb
	}
	aB = k
	aC = j
	aD = bL
	aE = 831
	goto j
b3:
	bH = 825
	bI = 0
	if 1073741823 < a3 {
		ai = f
		aj = e
		H = r
		ak = bH
		al = o
		am = bI
		goto c
	}
	eh = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eh
	if eh != 0 {
		ai = f
		aj = e
		H = r
		ak = bH
		al = o
		am = bI
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	ai = f
	aj = e
	H = r
	ak = bH
	al = o
	am = bI
	goto c
b4:
	bF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dX {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dX + 1
cc:
	dY = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dY {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = dY + 1
cd:
	dZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dZ {
		goto aA
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d0
	if d0 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aA:
	ay = bF
	ah = bG
	d1 = 4
	d2 = b + 80
	goto b5
b6:
	ed = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ed {
		goto aB
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ee
	if ee != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aB:
	hP = m.G31
	if j == hP {
		goto aC
	}
	hQ = m.G30
	if j == hQ {
		goto aC
	}
	hR = m.G5
	if j != hR {
		goto ce
	}
aC:
	hS = m.G31
	ei = base.B2i32(j == hS)
	goto ax
ce:
	ef = 0
	eg = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if ef <= eg {
		ei = eg
		goto ax
	}
	L = ef
	N = j
	O = 826
	goto e
b8:
	el = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[84])))
	em = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < em {
		k = bK
		goto ay
	}
	en = em
	eo = bK
	ep = el + 804448
	goto b9
cb:
	bM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hW = m.G17
	if bM != hW {
		goto cf
	}
	et = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < et {
		z = g
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = et + 1
	z = g
aD:
	bN = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ia
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	eu = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	ib = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ic = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ew = 25
	ex = 31
	ey = 2
	ez = 7
	A = Fn3997(m, b+80, 5, ib+ic+18, ev<<(uint(ew)%32)>>(uint(ex)%32)+int32(uint32(ev)>>(uint(ey)%32))&ez|(eu<<(uint(ew)%32)>>(uint(ex)%32)+int32(uint32(eu)>>(uint(ey)%32))&ez))
	a = m.M
	if A != 0 {
		goto cg
	}
	eT = z
	eU = k
	eV = 832
	eW = g
	eX = j
	goto Z
cf:
	hX = m.G36
	if bM != hX {
		goto ch
	}
	hY = m.G36
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+44))
	h0 = m.T0[hZ].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	a4 = h0
aE:
	if a4 != 0 {
		z = a4
		goto aD
	}
	eP = k
	eQ = 832
	eR = g
	eS = j
	goto aa
ch:
	h1 = m.G35
	if bM == h1 {
		h2 = m.G35
		h3 = *(*int32)(unsafe.Add(a, uint32(h2)+44))
		h4 = m.T0[h3].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		a4 = h4
		goto aE
	}
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[60])))
	h7 = m.Env.PyObject_Format(m, g, h6)
	a = m.M
	a4 = h7
	goto aE
cg:
	eA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eA {
		goto aF
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eB
	if eB != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aF:
	eC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eC <= a5 {
		goto aG
	}
	if a5 <= eC>>1 {
		goto aG
	}
	eD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eD {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = eD + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a5 + 1
	id = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(id+a5<<2))) = A
cj:
	eE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eE {
		C = k
		D = g
		E = j
		goto l
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eF
	if eF != 0 {
		C = k
		D = g
		E = j
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	C = k
	D = g
	E = j
	goto l
aG:
	ie = m.Env.PyList_Append(m, c, A)
	a = m.M
	if ie != -1 {
		goto cj
	}
	aG = A
	aH = k
	aI = j
	aJ = g
	aK = 832
	goto s
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = az
	ij = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	aA = m.Env.PyObject_VectorcallMethod(m, ik, b+72, int32(-2147483646), int32(0))
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eI {
		goto aH
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eJ
	if eJ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aH:
	eK = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eK {
		goto aI
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eL
	if eL != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aI:
	if aA == 0 {
		eP = C
		eQ = 833
		eR = D
		eS = E
		goto aa
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	il = m.G17
	if eM == il {
		ao = c
		ap = C
		aq = E
		ar = D
		as = aA
		goto p
	}
	eN = m.G5
	if aA == eN {
		ao = c
		ap = C
		aq = E
		ar = D
		as = eN
		goto p
	}
	eO = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(eM)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = eO + 24846
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = im
	in = m.G10
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = m.Env.PyErr_Format(m, io, eO+24481, b)
	a = m.M
	bV = aA
	bW = C
	bX = E
	bY = D
	bZ = 833
	goto C
}
func Fn4936(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, fW, b, c, fX, fY, b5, fZ, f0, f1, f2, f3, ak, f4, f5, f6 int32
	var f7, b6, b7, f8, f9, ga, gb, b8, U, b9, ca, gc, gd, cb, cc, cd int32
	var ge, ce, gf, cf, gg, z, cg, ch, gh, bf, gi, al, ci, cj, gj, gk int32
	var gl, ck, V, gm, gn, gp, gq, cl, cm, cn, co, cp, bg, cq, cr, cs int32
	var gr, ct, cu, cv, gs, bh, gt, am, cw, cx, gu, gv, gw, cy, n, gx int32
	var gy, bi, bj, cz, cA, cB, cC, W, an, cD, cE, bk, cF, cG, cH, cI int32
	var cJ, ao, gz, gA, gB, gC, cK, ap, cL, gD, gE, cM, cN, ay, gF, cO int32
	var i, cP, bl, o, gG, gH, cQ, gI, bm, cR, bn, cS, cT, bo, bp, cU int32
	var cV, gJ, gK, gL, cW, cX, gM, cY, bq, cZ, c0, az, c1, c2, c3, aA int32
	var aB, c4, c5, X, c6, gN, gO, gP, aC, c7, c8, br, c9, da, db, gQ int32
	var bs, gR, aq, dc, dd, gS, gT, gU, de, p, gV, df, gW, dg, gX, gY int32
	var q, dh, di, dj, gZ, g0, bt, bu, dk, dl, dm, dn, ar, Y, do, dp int32
	var g1, g2, dq, aD, dr, ds, dt, du, dv, dw, A, dx, as, g3, dy, bv int32
	var g4, g5, aE, dz, dA, Z, dB, g6, g7, dC, dD, bw, dE, aF, g8, dF int32
	var h, bx, aG, r, g9, ha, dG, hb, by, dH, bz, dI, bA, dJ, bB, dK int32
	var dL, hc, hd, he, dM, dN, hf, hg, hh, hi, hj, hk, dO, aH, hl, aI int32
	var dP, hm, bC, hn, ho, aJ, dQ, dR, bD, hp, hq, x, hr, dS, hs, dT int32
	var ht, hu, s, dU, dV, hv, hw, bE, bF, dW, dX, dY, dZ, at, d0, bG int32
	var d1, hx, hy, aK, d2, d3, d4, d5, d6, d7, B, C, D, hz, hA, hB int32
	var hC, E, hD, hE, F, hF, d8, d9, hG, hH, aL, ea, eb, ec, ed, au int32
	var ee, hI, hJ, ef, eg, aM, hK, eh, j, ei, bH, t, hL, hM, ej, hN int32
	var bI, ek, bJ, el, em, bK, bL, en, eo, hO, hP, hQ, ep, eq, er, bM int32
	var es, av, et, hR, hS, eu, ev, aN, hT, ew, bN, ex, k, y, hU, hV int32
	var ey, hW, bO, ez, bP, eA, bQ, eB, bR, eC, eD, hX, hY, hZ, eE, eF int32
	var aO, bS, eG, h0, eH, bT, eI, h1, eJ, aP, eK, eL, eM, bU, aQ, eN int32
	var eO, aa, eP, eQ, h2, h3, l, eR, eS, h4, h5, h6, h7, eT, eU, eV int32
	var eW, eX, eY, eZ, h8, h9, ia, ib, e0, bV, e1, e2, aR, aS, e3, e4 int32
	var ab, e5, ic, id, ie, aT, e6, e7, bW, e8, e9, fa, ig, bX, ih, aw int32
	var fb, fc, ii, ij, ik, fd, u, il, fe, im, ff, in, io, v, fg, fh int32
	var fi, fj, ip, iq, bY, bZ, fk, fl, fm, fn, ac, ax, fo, fp, ir, is int32
	var fq, aU, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, G, H, I, J int32
	var K, fB, aV, aW, aX, aY, aZ, a0, a1, fC, fD, fE, fF, fG, fH, b0 int32
	var a2, a3, a4, a5, a6, a7, a8, fI, fJ, ad, ae, af, ag, ah, ai, b1 int32
	var b2, b3, fK, a9, ba, bb, bc, bd, be, fL, fM, L, N, O, P, Q int32
	var R, S, fN, fO, fP, fQ, fR, fS, d, f, e, g, it, fT, T, aj int32
	var b4, iu, fU, fV int32
	w = 0
	fW = m.G0
	b = fW - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	fX = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch fX {
	case 0:
		goto aK
	case 1:
		goto aL
	default:
		fU = b
		fV = w
	}
aM:
	m.G0 = fU + 48
	return fV
B:
	iu = *(*int32)(unsafe.Add(a, uint32(b4)+44))
	fU = b4
	fV = iu
	goto aM
c:
	*(*int32)(unsafe.Add(a, uint32(T)+56)) = -1
	Fn4723(m, T)
	a = m.M
	b4 = aj
	goto B
a:
	it = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if it == 0 {
		T = d
		aj = e
		goto c
	}
	fT = m.G1
	Fn4925(m)
	a = m.M
	Fn4709(m, fT+13394, g, fT+1425)
	a = m.M
	T = d
	aj = e
	goto c
f:
	if O == 0 {
		goto n
	}
	fN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fN {
		goto n
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fO
	if fO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
n:
	if R == 0 {
		goto o
	}
	fP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fP {
		goto o
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fQ
	if fQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
o:
	if S == 0 {
		d = L
		f = N
		e = P
		g = Q
		goto a
	}
	fR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fR {
		d = L
		f = N
		e = P
		g = Q
		goto a
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fS
	if fS != 0 {
		d = L
		f = N
		e = P
		g = Q
		goto a
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	d = L
	f = N
	e = P
	g = Q
	goto a
C:
	fL = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fL {
		L = l0
		N = a9
		O = ba
		P = b
		Q = bb
		R = bc
		S = be
		goto f
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fM
	if fM != 0 {
		L = l0
		N = a9
		O = ba
		P = b
		Q = bb
		R = bc
		S = be
		goto f
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	L = l0
	N = a9
	O = ba
	P = b
	Q = bb
	R = bc
	S = be
	goto f
p:
	fK = 0
	a9 = l1
	ba = fK
	bb = b1
	bc = fK
	bd = b2
	be = b3
	goto C
D:
	b1 = 506
	b2 = z
	b3 = 0
	goto p
e:
	if ah == 0 {
		L = l0
		N = ad
		O = ae
		P = b
		Q = af
		R = ag
		S = ai
		goto f
	}
	a9 = ad
	ba = ae
	bb = af
	bc = ag
	bd = ah
	be = ai
	goto C
E:
	fI = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fI {
		ad = a2
		ae = a3
		af = a5
		ag = a6
		ah = a7
		ai = a8
		goto e
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fJ
	if fJ != 0 {
		ad = a2
		ae = a3
		af = a5
		ag = a6
		ah = a7
		ai = a8
		goto e
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	ad = a2
	ae = a3
	af = a5
	ag = a6
	ah = a7
	ai = a8
	goto e
F:
	b0 = 0
	a2 = l1
	a3 = b0
	a4 = fF
	a5 = fG
	a6 = b0
	a7 = fH
	a8 = b0
	goto E
G:
	fF = fD
	fG = fE
	fH = 0
	goto F
H:
	fD = fC
	fE = 523
	goto G
q:
	if aX == 0 {
		ad = aV
		ae = aW
		af = aY
		ag = aZ
		ah = a0
		ai = a1
		goto e
	}
	a2 = aV
	a3 = aW
	a4 = aX
	a5 = aY
	a6 = aZ
	a7 = a0
	a8 = a1
	goto E
b:
	fB = 0
	aV = G
	aW = fB
	aX = H
	aY = I
	aZ = J
	a0 = fB
	a1 = K
	goto q
I:
	fA = 0
	G = l1
	H = fy
	I = fz
	J = fA
	K = fA
	goto b
J:
	F = *(*int32)(unsafe.Add(a, uint32(c)+48))
	hF = m.G5
	if F == hF {
		goto g
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d8 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = d8 + 1
aN:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d9
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	aL = m.Env.PyObject_VectorcallMethod(m, hH, b, int32(-2147483647), d9)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ea {
		goto K
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eb
	if eb != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
K:
	if aL != 0 {
		goto aO
	}
	d = l0
	f = l1
	e = b
	g = 531
	goto a
L:
	G = l1
	H = i
	I = 525
	J = 0
	K = br
	goto b
M:
	A = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dx
	Fn4672(m, dx)
	a = m.M
	Fn4912(m, A, b+28, b+24, b+20)
	a = m.M
	Fn4888(m, A, b+40, b+36, b+32)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(c)+48))
	g3 = m.G5
	if as == g3 {
		goto h
	}
	dy = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dy {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dy + 1
aP:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	g4 = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[89])))
	aE = m.Env.PyObject_VectorcallMethod(m, g5, b, int32(-2147483647), bv)
	a = m.M
	Fn4672(m, as)
	a = m.M
	if aE != 0 {
		goto aQ
	}
	d6 = 531
	d7 = bv
aR:
	B = 0
	C = d6
	D = d7
d:
	hz = *(*int32)(unsafe.Add(a, uint32(b)+28))
	hA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	hB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn4707(m, A, hz, hA, hB)
	a = m.M
	hC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn4672(m, hC)
	a = m.M
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	hD = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn4672(m, hD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
	hE = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn4672(m, hE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	G = A
	H = B
	I = C
	J = E
	K = D
	goto b
N:
	U = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b9 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = b9 + 1
aS:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ca
	gc = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	cb = m.Env.PyObject_VectorcallMethod(m, gd, b, int32(-2147483647), ca)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cc {
		goto O
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cd
	if cd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
O:
	if cb != 0 {
		goto aT
	}
	d = l0
	f = l1
	e = b
	g = 503
	goto a
P:
	if b7 != 0 {
		goto N
	}
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[91])))
	ga = m.G23
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	b8 = 0
	Fn4743(m, gb, f9, b8, b8)
	a = m.M
	d = l0
	f = l1
	e = b
	g = 502
	goto a
aL:
	if l2 != 0 {
		goto J
	}
	goto M
aK:
	fY = m.G5
	if l2 == fY {
		goto aU
	}
	b5 = 497
	if l2 == 0 {
		d = l0
		f = l1
		e = b
		g = b5
		goto a
	}
	fZ = m.G1
	f0 = m.G10
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	m.Env.PyErr_SetString(m, f1, fZ+64609)
	a = m.M
	d = l0
	f = l1
	e = b
	g = b5
	goto a
aU:
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[92])))
	if f3 == 0 {
		goto N
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f4 = m.G31
	if ak == f4 {
		goto Q
	}
	f5 = m.G30
	if ak == f5 {
		goto Q
	}
	f6 = m.G5
	if ak != f6 {
		goto aV
	}
Q:
	f7 = m.G31
	b7 = base.B2i32(ak == f7)
	goto P
aV:
	b6 = m.Env.PyObject_IsTrue(m, ak)
	a = m.M
	if 0 <= b6 {
		b7 = b6
		goto P
	}
	d = l0
	f = l1
	e = b
	g = 502
	goto a
aT:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cb
	ge = m.G5
	ce = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < ce {
		goto aW
	}
	gf = m.G5
	*(*int32)(unsafe.Add(a, uint32(gf))) = ce + 1
aW:
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cf
	gg = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if cf == gg {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cg {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cg + 1
aX:
	ch = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[93])))
	bf = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[94])))
	gi = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, gh, bf, gi)
	a = m.M
	if al == 0 {
		goto aY
	}
	ci = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ci {
		V = al
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ci + 1
	V = al
R:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	gm = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gn
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	cl = m.Env.PyObject_VectorcallMethod(m, gq, b, int32(-2147483644), int32(0))
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cm {
		goto S
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cn
	if cn != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
S:
	co = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < co {
		goto T
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cp
	if cp != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
T:
	if cl != 0 {
		goto aZ
	}
	d = l0
	f = l1
	e = b
	g = 506
	goto a
i:
	cs = 507
	gr = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ct = m.Env.PyObject_Size(m, gr)
	a = m.M
	if ct == -1 {
		d = l0
		f = l1
		e = b
		g = cs
		goto a
	}
	cu = m.Env.PyLong_FromSsize_t(m, ct)
	a = m.M
	if cu == 0 {
		d = l0
		f = l1
		e = b
		g = cs
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cu
	cv = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[93])))
	bh = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[96])))
	gt = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, gs, bh, gt)
	a = m.M
	if am == 0 {
		goto a0
	}
	cw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cw {
		n = am
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cw + 1
	n = am
U:
	gx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gy = m.G43
	if gx == gy {
		goto a1
	}
	W = 0
	an = n
	cD = b + 4
	cE = -2147483648
a2:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	cF = Fn4697(m, an, cD, cE, bk)
	a = m.M
	if W == bk {
		goto r
	}
	cG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cG {
		goto r
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cH
	if cH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
r:
	cI = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cI {
		goto V
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cJ
	if cJ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
V:
	if cF != 0 {
		goto a3
	}
	d = l0
	f = l1
	e = b
	g = 508
	goto a
aY:
	cj = m.Env.PyErr_Occurred(m)
	a = m.M
	if cj == 0 {
		goto a4
	}
	gj = m.G11
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = m.Env.PyErr_GivenExceptionMatches(m, cj, gk)
	a = m.M
	if gl == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a4:
	ck = Fn4712(m, bf)
	a = m.M
	if ck == 0 {
		goto D
	}
	V = ck
	goto R
aZ:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cl
	cq = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cq {
		goto i
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = cr
	if cr != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	goto i
a0:
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto W
	}
	gu = m.G11
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.Env.PyErr_GivenExceptionMatches(m, cx, gv)
	a = m.M
	if gw != 0 {
		goto a5
	}
	d = l0
	f = l1
	e = b
	g = 508
	goto a
W:
	cy = Fn4712(m, bh)
	a = m.M
	if cy != 0 {
		n = cy
		goto U
	}
	d = l0
	f = l1
	e = b
	g = 508
	goto a
a5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
a1:
	bi = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cz {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cz + 1
a6:
	cA = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cA {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cA + 1
a7:
	cB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cB {
		goto X
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cC
	if cC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
X:
	W = bj
	an = bi
	cD = b
	cE = 1
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cF
	ao = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[97])))
	gA = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[98])))
	gB = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[93])))
	gC = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[99])))
	cK = Fn4698(m, ao+692964, 0, gz, c, gA, gB, gC)
	a = m.M
	if cK == 0 {
		d = l0
		f = l1
		e = b
		g = 510
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cK
	ap = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cL = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	gD = m.G20
	if cL == gD {
		goto a8
	}
	gE = m.G21
	if cL != gE {
		goto a9
	}
a8:
	cM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cM {
		cN = 0
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cM + 1
	cN = 0
ba:
	i = ap
	cP = 0
	bl = cN
bb:
	o = cP
s:
	if bl != 0 {
		goto bc
	}
	gG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gH = m.G20
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if gG != gH {
		goto bd
	}
	if cQ <= o {
		goto j
	}
	gI = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(gI+o<<2)))
	cR = *(*int32)(unsafe.Add(a, uint32(bm)))
	if cR < 1073741824 {
		cT = cR
		bo = bm
		goto Y
	}
	bp = bm
Z:
	c3 = bp
	aA = o + 1
be:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c3
	if aB == 0 {
		goto t
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c4 {
		goto t
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c5
	if c5 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
t:
	X = *(*int32)(unsafe.Add(a, uint32(c)+24))
	c6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c6 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = c6 + 1
bf:
	gN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gN
	gO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	aC = m.Env.PyObject_VectorcallMethod(m, gP, b, int32(-2147483646), int32(0))
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c7 {
		goto aa
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = c8
	if c8 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aa:
	br = 0
	if aC != 0 {
		goto bg
	}
	G = l1
	H = i
	I = 524
	J = 0
	K = br
	goto b
a9:
	ay = m.Env.PyObject_GetIter(m, ap)
	a = m.M
	if ay == 0 {
		d = l0
		f = l1
		e = b
		g = 523
		goto a
	}
	gF = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(gF)+112))
	if cO == 0 {
		fC = ay
		goto H
	}
	i = ay
	cP = -1
	bl = cO
	goto bb
j:
	cW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cW {
		goto ab
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cX
	if cX != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ab:
	gM = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cY = Fn4924(m, l0, gM, b+44)
	a = m.M
	if cY == 1 {
		goto bh
	}
	if cY != 0 {
		goto M
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cZ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cZ {
		goto ac
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = c0
	if c0 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto J
bc:
	cU = m.T0[bl].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if cU != 0 {
		c3 = cU
		aA = o
		goto be
	}
	cV = m.Env.PyErr_Occurred(m)
	a = m.M
	if cV == 0 {
		goto j
	}
	gJ = m.G22
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = Fn4744(m, cV, gK)
	a = m.M
	if gL == 0 {
		fC = i
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
Y:
	*(*int32)(unsafe.Add(a, uint32(bo))) = cT + 1
	bp = bo
	goto Z
bd:
	if cQ <= o {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(i+16+o<<2)))
	cS = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cS {
		bp = bn
		goto Z
	}
	cT = cS
	bo = bn
	goto Y
bh:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if az == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c1 {
		goto u
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = c2
	if c2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	b4 = b
	goto B
bg:
	c9 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < c9 {
		goto ad
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = da
	if da != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ad:
	db = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[93])))
	bs = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[101])))
	gR = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, gQ, bs, gR)
	a = m.M
	if aq == 0 {
		goto bi
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dc {
		p = aq
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dc + 1
	p = aq
ae:
	gV = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[102])))
	gW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if dg == 0 {
		goto bj
	}
	gX = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, p, df)
	a = m.M
	q = gX
bk:
	dh = 525
	if q == 0 {
		G = l1
		H = i
		I = dh
		J = p
		K = br
		goto b
	}
	di = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < di {
		goto af
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dj
	if dj != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
af:
	gZ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	g0 = m.G43
	if gZ == g0 {
		goto bl
	}
	ar = q
	Y = 0
	do = -2147483646
	dp = b + 4
bm:
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g2
	dq = 0
	aD = Fn4697(m, ar, dp, do, dq)
	a = m.M
	if Y == dq {
		goto v
	}
	dr = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dr {
		goto v
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ds
	if ds != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
v:
	dt = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dt {
		goto ag
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = du
	if du != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ag:
	if aD == 0 {
		fy = i
		fz = dh
		goto I
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dv {
		o = aA
		goto s
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dw
	if dw != 0 {
		o = aA
		goto s
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	o = aA
	goto s
bi:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto bn
	}
	gS = m.G11
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_GivenExceptionMatches(m, dd, gT)
	a = m.M
	if gU == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	de = Fn4712(m, bs)
	a = m.M
	if de == 0 {
		goto L
	}
	p = de
	goto ae
bj:
	gY = m.Env.PyObject_GetAttr(m, p, df)
	a = m.M
	q = gY
	goto bk
bl:
	bt = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dk {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dk + 1
bo:
	dl = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dl {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = dl + 1
bp:
	dm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dm {
		goto ah
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dn
	if dn != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ah:
	ar = bt
	Y = bu
	do = 3
	dp = b
	goto bm
h:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dB = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	g6 = m.G20
	if dB == g6 {
		goto bq
	}
	g7 = m.G21
	if dB != g7 {
		goto br
	}
bq:
	dC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if dC <= 1073741823 {
		goto bs
	}
	h = Z
	bx = 0
	aG = 0
ai:
	r = bx
w:
	if aG != 0 {
		goto bt
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ha = m.G20
	dG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if g9 != ha {
		goto bu
	}
	if dG <= r {
		goto k
	}
	hb = *(*int32)(unsafe.Add(a, uint32(h)+12))
	by = *(*int32)(unsafe.Add(a, uint32(hb+r<<2)))
	dH = *(*int32)(unsafe.Add(a, uint32(by)))
	if dH < 1073741824 {
		bA = by
		dJ = dH
		goto aj
	}
	bB = by
ak:
	dO = bB
	aH = r + 1
bv:
	hl = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dO
	Fn4672(m, hl)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dP = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dP {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = dP + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	hm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hm
	bC = 0
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[103])))
	aJ = m.Env.PyObject_VectorcallMethod(m, ho, b, int32(-2147483646), bC)
	a = m.M
	Fn4672(m, aI)
	a = m.M
	if aJ != 0 {
		goto bx
	}
	B = h
	C = 533
	D = bC
	goto d
aQ:
	dz = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dz {
		goto h
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dA
	if dA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto h
br:
	bw = 0
	dE = 532
	aF = m.Env.PyObject_GetIter(m, Z)
	a = m.M
	if aF == bw {
		d6 = dE
		d7 = bw
		goto aR
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(g8)+112))
	if dF == 0 {
		B = aF
		C = dE
		D = bw
		goto d
	}
	h = aF
	bx = -1
	aG = dF
	goto ai
bs:
	*(*int32)(unsafe.Add(a, uint32(Z))) = dC + 1
	dD = 0
	h = Z
	bx = dD
	aG = dD
	goto ai
k:
	dM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dM {
		goto al
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dN
	if dN != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
al:
	hf = *(*int32)(unsafe.Add(a, uint32(b)+28))
	hg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	hh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn4707(m, A, hf, hg, hh)
	a = m.M
	hi = *(*int32)(unsafe.Add(a, uint32(b)+40))
	hj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	hk = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn4719(m, A, hi, hj, hk)
	a = m.M
	d = l0
	f = A
	e = b
	g = 528
	goto a
bt:
	dK = m.T0[aG].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if dK != 0 {
		dO = dK
		aH = r
		goto bv
	}
	dL = m.Env.PyErr_Occurred(m)
	a = m.M
	if dL == 0 {
		goto k
	}
	hc = m.G22
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = Fn4744(m, dL, hd)
	a = m.M
	if he != 0 {
		goto by
	}
	B = h
	C = 532
	D = 0
	goto d
aj:
	*(*int32)(unsafe.Add(a, uint32(bA))) = dJ + 1
	bB = bA
	goto ak
bu:
	if dG <= r {
		goto k
	}
	bz = *(*int32)(unsafe.Add(a, uint32(h+16+r<<2)))
	dI = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dI {
		bB = bz
		goto ak
	}
	bA = bz
	dJ = dI
	goto aj
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
bx:
	dQ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dQ {
		goto am
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dR
	if dR != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
am:
	bD = 534
	hp = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[101])))
	x = Fn4696(m, hq)
	a = m.M
	if x == 0 {
		B = h
		C = bD
		D = bC
		goto d
	}
	hr = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[104])))
	hs = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(hs)+72))
	if dT == 0 {
		goto bz
	}
	ht = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, x, dS)
	a = m.M
	s = ht
bA:
	if s != 0 {
		goto bB
	}
	B = h
	C = bD
	D = x
	goto d
bz:
	hu = m.Env.PyObject_GetAttr(m, x, dS)
	a = m.M
	s = hu
	goto bA
bB:
	dU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dU {
		goto an
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dV
	if dV != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
an:
	hv = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hw = m.G43
	if hv == hw {
		goto bC
	}
	at = s
	d0 = -2147483646
	bG = 0
	d1 = b + 4
bD:
	*(*int32)(unsafe.Add(a, uint32(b))) = bG
	hx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hy
	aK = Fn4697(m, at, d1, d0, 0)
	a = m.M
	Fn4672(m, bG)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d2 {
		goto ao
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d3
	if d3 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ao:
	if aK != 0 {
		goto bE
	}
	B = h
	C = bD
	D = 0
	goto d
bC:
	bE = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dW {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = dW + 1
bF:
	dX = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dX {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dX + 1
bG:
	dY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dY {
		goto ap
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dZ
	if dZ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ap:
	at = bE
	d0 = 3
	bG = bF
	d1 = b
	goto bD
bE:
	d4 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d4 {
		r = aH
		goto w
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = d5
	if d5 != 0 {
		r = aH
		goto w
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	r = aH
	goto w
g:
	au = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ee = *(*int32)(unsafe.Add(a, uint32(au)+4))
	hI = m.G20
	if ee == hI {
		goto bH
	}
	hJ = m.G21
	if ee != hJ {
		goto bI
	}
bH:
	ef = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ef {
		eg = 0
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = ef + 1
	eg = 0
bJ:
	j = au
	ei = 0
	bH = eg
bK:
	t = ei
x:
	if bH != 0 {
		goto bL
	}
	hL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hM = m.G20
	ej = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if hL != hM {
		goto bM
	}
	if ej <= t {
		goto l
	}
	hN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(hN+t<<2)))
	ek = *(*int32)(unsafe.Add(a, uint32(bI)))
	if ek < 1073741824 {
		em = ek
		bK = bI
		goto aq
	}
	bL = bI
ar:
	e2 = bL
	aR = t + 1
bN:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e2
	if aS == 0 {
		goto y
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < e3 {
		goto y
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = e4
	if e4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
y:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+24))
	e5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < e5 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = e5 + 1
bO:
	ic = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ic
	id = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	aT = m.Env.PyObject_VectorcallMethod(m, ie, b, int32(-2147483646), int32(0))
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < e6 {
		goto as
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = e7
	if e7 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
as:
	bW = 0
	if aT != 0 {
		goto bP
	}
	G = l1
	H = j
	I = 533
	J = 0
	K = bW
	goto b
aO:
	ec = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ec {
		goto g
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ed
	if ed != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto g
at:
	fD = fx
	fE = 532
	goto G
bI:
	aM = m.Env.PyObject_GetIter(m, au)
	a = m.M
	if aM == 0 {
		d = l0
		f = l1
		e = b
		g = 532
		goto a
	}
	hK = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(hK)+112))
	if eh == 0 {
		fx = aM
		goto at
	}
	j = aM
	ei = -1
	bH = eh
	goto bK
bQ:
	G = l1
	H = j
	I = 534
	J = 0
	K = bW
	goto b
l:
	ep = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ep {
		goto au
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eq
	if eq != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
au:
	er = 0
	bM = m.Env.PySet_New(m, er)
	a = m.M
	if bM != 0 {
		goto bR
	}
	d = l0
	f = l1
	e = b
	g = 536
	goto a
bL:
	en = m.T0[bH].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if en != 0 {
		e2 = en
		aR = t
		goto bN
	}
	eo = m.Env.PyErr_Occurred(m)
	a = m.M
	if eo == 0 {
		goto l
	}
	hO = m.G22
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = Fn4744(m, eo, hP)
	a = m.M
	if hQ == 0 {
		fx = j
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
aq:
	*(*int32)(unsafe.Add(a, uint32(bK))) = em + 1
	bL = bK
	goto ar
bM:
	if ej <= t {
		goto l
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(j+16+t<<2)))
	el = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < el {
		bL = bJ
		goto ar
	}
	em = el
	bK = bJ
	goto aq
bR:
	es = m.Env.PySet_New(m, int32(0))
	a = m.M
	if es == 0 {
		fF = bM
		fG = 536
		fH = er
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = es
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bM
	av = *(*int32)(unsafe.Add(a, uint32(c)+28))
	et = *(*int32)(unsafe.Add(a, uint32(av)+4))
	hR = m.G20
	if et == hR {
		goto bS
	}
	hS = m.G21
	if et != hS {
		goto bT
	}
bS:
	eu = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eu {
		ev = 0
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = eu + 1
	ev = 0
bU:
	bN = ev
	ex = 0
	k = av
bV:
	y = ex
av:
	if bN != 0 {
		goto bW
	}
	hU = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hV = m.G20
	ey = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if hU != hV {
		goto bX
	}
	if ey <= y {
		goto m
	}
	hW = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(hW+y<<2)))
	ez = *(*int32)(unsafe.Add(a, uint32(bO)))
	if ez < 1073741824 {
		bQ = bO
		eB = ez
		goto aw
	}
	bR = bO
ax:
	eM = bR
	bU = y + 1
bY:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eM
	if aQ == 0 {
		goto z
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eN {
		goto z
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eO
	if eO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
z:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eP {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = eP + 1
bZ:
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eQ
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	l = m.Env.PyObject_VectorcallMethod(m, h3, b, int32(-2147483647), eQ)
	a = m.M
	eR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eR {
		goto ay
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eS
	if eS != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ay:
	if l != 0 {
		goto b0
	}
	b1 = 538
	b2 = k
	b3 = 0
	goto p
az:
	b1 = 537
	b2 = e1
	b3 = 0
	goto p
bT:
	aN = m.Env.PyObject_GetIter(m, av)
	a = m.M
	if aN == 0 {
		d = l0
		f = l1
		e = b
		g = 537
		goto a
	}
	hT = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(hT)+112))
	if ew == 0 {
		e1 = aN
		goto az
	}
	bN = ew
	ex = -1
	k = aN
	goto bV
aA:
	bV = 0
	ad = l1
	ae = bV
	af = e0
	ag = bV
	ah = k
	ai = bV
	goto e
b1:
	e0 = 541
	goto aA
m:
	eE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eE {
		goto aB
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eF
	if eF != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aB:
	aO = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aO != 0 {
		goto b2
	}
	d = l0
	f = l1
	e = b
	g = 542
	goto a
bW:
	eC = m.T0[bN].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if eC != 0 {
		eM = eC
		bU = y
		goto bY
	}
	eD = m.Env.PyErr_Occurred(m)
	a = m.M
	if eD == 0 {
		goto m
	}
	hX = m.G22
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = Fn4744(m, eD, hY)
	a = m.M
	if hZ == 0 {
		e1 = k
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
aw:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = eB + 1
	bR = bQ
	goto ax
bX:
	if ey <= y {
		goto m
	}
	bP = *(*int32)(unsafe.Add(a, uint32(k+16+y<<2)))
	eA = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < eA {
		bR = bP
		goto ax
	}
	bQ = bP
	eB = eA
	goto aw
b2:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eG = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < eG {
		eH = bS
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = eG + 1
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eH = h0
b3:
	*(*int32)(unsafe.Add(a, uint32(aO)+16)) = eH
	bT = *(*int32)(unsafe.Add(a, uint32(c)+36))
	eI = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < eI {
		eJ = bT
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = eI + 1
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	eJ = h1
b4:
	*(*int32)(unsafe.Add(a, uint32(aO)+20)) = eJ
	aP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aO
	if aP == 0 {
		T = l0
		aj = b
		goto c
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eK {
		T = l0
		aj = b
		goto c
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eL
	if eL != 0 {
		T = l0
		aj = b
		goto c
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	T = l0
	aj = b
	goto c
b0:
	h4 = m.G31
	if l == h4 {
		goto aC
	}
	h5 = m.G30
	if l == h5 {
		goto aC
	}
	h6 = m.G5
	if l != h6 {
		goto b5
	}
aC:
	h7 = m.G31
	eW = base.B2i32(l == h7)
b6:
	eX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eX {
		goto aD
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eY
	if eY != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aD:
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if eW == 0 {
		goto b7
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	h9 = m.Env.PySet_Add(m, h8, eZ)
	a = m.M
	if h9 != -1 {
		y = bU
		goto av
	}
	e0 = 539
	goto aA
b5:
	eT = 0
	eU = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if eT <= eU {
		eW = eU
		goto b6
	}
	eV = 0
	aV = l1
	aW = eV
	aX = l
	aY = 538
	aZ = eV
	a0 = k
	a1 = eT
	goto q
b7:
	ia = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ib = m.Env.PySet_Add(m, ia, eZ)
	a = m.M
	if ib != -1 {
		y = bU
		goto av
	}
	goto b1
bP:
	e8 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < e8 {
		goto aE
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = e9
	if e9 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aE:
	fa = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[93])))
	bX = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[101])))
	ih = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, ig, bX, ih)
	a = m.M
	if aw == 0 {
		goto b8
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fb {
		u = aw
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = fb + 1
	u = aw
aF:
	il = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[104])))
	im = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(im)+72))
	if ff == 0 {
		goto b9
	}
	in = m.T0[ff].(func(*base.Module, int32, int32) int32)(m, u, fe)
	a = m.M
	v = in
ca:
	fg = 534
	if v != 0 {
		goto cb
	}
	fh = 0
	aV = l1
	aW = u
	aX = j
	aY = fg
	aZ = fh
	a0 = fh
	a1 = bW
	goto q
aG:
	goto bQ
b8:
	fc = m.Env.PyErr_Occurred(m)
	a = m.M
	if fc == 0 {
		goto cc
	}
	ii = m.G11
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = m.Env.PyErr_GivenExceptionMatches(m, fc, ij)
	a = m.M
	if ik == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cc:
	fd = Fn4712(m, bX)
	a = m.M
	if fd == 0 {
		goto aG
	}
	u = fd
	goto aF
b9:
	io = m.Env.PyObject_GetAttr(m, u, fe)
	a = m.M
	v = io
	goto ca
cb:
	fi = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fi {
		goto aH
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fj
	if fj != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aH:
	ip = *(*int32)(unsafe.Add(a, uint32(v)+4))
	iq = m.G43
	if ip == iq {
		goto cd
	}
	ac = 0
	ax = v
	fo = -2147483646
	fp = b + 4
ce:
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	ir = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = is
	fq = 0
	aU = Fn4697(m, ax, fp, fo, fq)
	a = m.M
	if ac == fq {
		goto A
	}
	fr = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fr {
		goto A
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fs
	if fs != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
A:
	ft = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ft {
		goto aI
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fu
	if fu != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aI:
	if aU == 0 {
		fy = j
		fz = fg
		goto I
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fv {
		t = aR
		goto x
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fw
	if fw != 0 {
		t = aR
		goto x
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	t = aR
	goto x
cd:
	bY = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < fk {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = fk + 1
cf:
	fl = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < fl {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = fl + 1
cg:
	fm = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fm {
		goto aJ
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fn
	if fn != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aJ:
	ac = bZ
	ax = bY
	fo = 3
	fp = b
	goto ce
}
func Fn5406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cx, gG, b, gH, bF, bG, cy, bH, gI, gJ, ac, a6, gK, gL, gM, a7 int32
	var cz, c, gN, cA, gO, cB, gP, a8, gQ, gR, gS, cC, cD, gT, ad, bI int32
	var cE, aA, o, bJ, cF, cG, bK, gU, cH, cI, gV, gW, gX, gY, gZ, g0 int32
	var g1, g2, g3, g4, g5, a9, av, g6, ba, bL, cJ, l, g7, cK, g8, cL int32
	var g9, ha, ae, bM, hb, bb, hc, hd, he, cM, r, cN, cO, hf, cP, hg int32
	var cQ, hh, hi, af, cR, cS, cT, cU, cV, cW, cX, cY, cZ, bN, hj, bc int32
	var hk, hl, hm, c0, v, c1, c2, hn, c3, ho, c4, hp, hq, n, bd, bO int32
	var hr, c5, c6, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, be, bP int32
	var hD, bQ, bf, c7, w, bg, hE, hF, hG, hH, c8, hI, hJ, hK, hL, bh int32
	var bi, bj, bk, c9, da, db, f, bR, dc, dd, de, df, dg, dh, di, dj int32
	var dk, bS, hM, hN, u, dl, dm, hO, dn, do, hP, hQ, hR, dp, hS, dq int32
	var bl, hT, aB, dr, ds, dt, C, hU, bT, ag, hV, du, bU, dv, bV, dw int32
	var hW, s, ah, p, dx, dy, hX, hY, d, dz, dA, hZ, h0, h1, h2, dB int32
	var dC, bW, h3, dD, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, bm int32
	var x, ig, ih, dE, ii, ij, dF, dG, dH, dI, dJ, dK, bn, dL, dM, dN int32
	var aC, dO, dP, dQ, dR, dS, dT, bX, dU, aw, I, dV, aD, dW, aE, dX int32
	var y, g, dY, ik, bY, il, aF, dZ, d0, im, in, io, d1, D, ip, d2 int32
	var iq, d3, ir, is, j, d4, d5, it, iu, iv, iw, d6, ix, d7, bZ, d8 int32
	var d9, b0, ea, iy, eb, b1, ec, iz, aG, ed, b2, b3, ee, iA, ef, b4 int32
	var ax, iB, iC, iD, bo, b5, eg, b6, eh, iE, ei, b7, ej, iF, ek, aH int32
	var b8, iG, bp, el, em, iH, iI, bq, en, eo, ep, eq, er, es, br, bs int32
	var et, eu, ev, ew, bt, ex, ey, ez, eA, eB, eC, eD, h, E, iJ, b9 int32
	var ai, iK, eE, ca, eF, cb, eG, iL, aj, q, t, eH, eI, iM, iN, e int32
	var eJ, eK, iO, iP, iQ, iR, eL, eM, cc, iS, eN, iT, iU, iV, iW, iX int32
	var iY, iZ, i0, i1, i2, i3, bu, z, i4, i5, eO, i6, i7, eP, eQ, eR int32
	var eS, eT, eU, bv, eV, eW, eX, aI, eY, eZ, e0, e1, e2, e3, cd, e4 int32
	var ay, J, e5, aJ, e6, aK, e7, i, A, e8, i8, ce, i9, aL, e9, fa int32
	var ja, jb, jc, fb, F, jd, fc, je, fd, jf, jg, k, fe, ff, jh, ji int32
	var jj, jk, fg, jl, fh, cf, fi, fj, cg, fk, jm, fl, ch, fm, jn, aM int32
	var fn, ci, cj, fo, jo, fp, ck, az, jp, jq, jr, bw, cl, fq, cm, fr int32
	var js, fs, cn, ft, jt, fu, aN, co, ju, bx, fv, fw, jv, jw, by, fx int32
	var fy, fz, fA, fB, fC, bz, bA, fD, fE, fF, fG, bB, fH, fI, fJ, fK int32
	var fL, fM, fN, B, G, H, jx, jy, fO, fP, cp, cq, cr, cs, ct, fQ int32
	var bC, fR, fS, fT, fU, fV, fW, cu, fX, aO, aP, aQ, aR, aS, fY, bD int32
	var fZ, f0, f1, f2, cv, f3, f4, f5, f6, cw, f7, f8, f9, ga, gb, K int32
	var L, N, O, P, Q, R, S, T, gc, gd, ge, gf, gg, gh, gi, gj int32
	var gk, gl, gm, U, V, W, X, Y, Z, aa, ab, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, gn, gp, ak, al, am, an, ao, ap, aq, gq, gr, gs, gt int32
	var gu, gv, ar, as, at, au, gw, a1, a2, a3, a4, gx, gy, gz, gA, gB int32
	var gC, bE, gD, gE, gF, a5 int32
	var jz int64
	var jA float64
	_, _, _, _ = gM, gS, iI, jw
	cx = 0
	gG = m.G0
	b = gG - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cx
	gH = m.G1
	jz = *(*int64)(unsafe.Add(a, uint32(gH)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jz
	if l3 == cx {
		goto aa
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bF < 0 {
		goto c
	}
	if bF == 0 {
		goto aa
	}
	switch l2 {
	case 0:
		goto ab
	case 1:
		goto a2
	default:
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	a8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a8 + 85637
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a8 + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a8 + 98896
	gQ = m.G10
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = m.Env.PyErr_Format(m, gR, a8+98279, b)
	a = m.M
c:
	gF = m.G1
	Fn5357(m, gF+84514, 30, gF+1957)
	a = m.M
	a5 = 0
o:
	m.G0 = b + 112
	return a5
ac:
	if ad != 0 {
		goto a4
	}
	bI = 0
	ar = 32
	as = bI
	at = bI
	au = bI
d:
	gw = m.G1
	Fn5357(m, gw+84514, ar, gw+1957)
	a = m.M
	a1 = 0
	a2 = as
	a3 = at
	a4 = au
a5:
	if a2 == 0 {
		goto s
	}
	gx = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gx {
		goto s
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gy
	if gy != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
s:
	if a3 == 0 {
		goto t
	}
	gz = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gz {
		goto t
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gA
	if gA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
t:
	if a4 == 0 {
		goto u
	}
	gB = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gB {
		goto u
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gC
	if gC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
u:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bE == 0 {
		a5 = a1
		goto o
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gD {
		a5 = a1
		goto o
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gE
	if gE != 0 {
		a5 = a1
		goto o
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	a5 = a1
	goto o
a6:
	gT = m.Env.PyObject_GetAttr(m, c, cA)
	a = m.M
	ad = gT
	goto ac
a7:
	if ac == 0 {
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cC {
		goto c
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cD
	if cD != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto c
v:
	gN = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[107])))
	gO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(gO)+72))
	if cB == 0 {
		goto a6
	}
	gP = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, c, cA)
	a = m.M
	ad = gP
	goto ac
aa:
	if l2 != 1 {
		goto a3
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cz = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cz {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cz + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a7
	c = a7
	goto v
ab:
	bH = 0
	gI = m.G1
	gJ = Fn5397(m, l3, l1+l2<<2, b+80, bH, b+56, l2, bF, gI+85637, bH)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if gJ < bH {
		goto a7
	}
	if l2 != 0 {
		c = ac
		goto v
	}
	if ac != 0 {
		c = ac
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a6 + 85637
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a6 + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a6 + 98896
	gK = m.G10
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_Format(m, gL, a6+98279, b+32)
	a = m.M
	goto c
a2:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)))
	cy = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cy {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cy + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bG
	goto ab
a4:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	cE = 32
	aA = 0
	o = Fn5355(m, ad, b+80|4, -2147483648)
	a = m.M
	if o != 0 {
		goto ba
	}
	bJ = 0
	cV = ad
	cW = bJ
	cX = cE
	cY = bJ
	cZ = bJ
bb:
	bN = 0
	K = cV
	L = bN
	N = bN
	O = cW
	P = cX
	Q = cY
	R = aA
	S = cZ
	T = bN
f:
	gc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gc {
		U = L
		V = N
		W = O
		X = P
		Y = Q
		Z = R
		aa = S
		ab = T
		goto e
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gd
	if gd != 0 {
		U = L
		V = N
		W = O
		X = P
		Y = Q
		Z = R
		aa = S
		ab = T
		goto e
	}
	ge = K
	gf = L
	gg = N
	gh = O
	gi = P
	gj = Q
	gk = R
	gl = S
	gm = T
bc:
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
	U = gf
	V = gg
	W = gh
	X = gi
	Y = gj
	Z = gk
	aa = gl
	ab = gm
e:
	if U == 0 {
		ak = V
		al = W
		am = X
		an = Y
		ao = Z
		ap = aa
		aq = ab
		goto w
	}
	aT = U
	aU = V
	aV = W
	aW = X
	aX = Y
	aY = Z
	aZ = aa
	a0 = ab
ad:
	gn = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gn {
		ak = aU
		al = aV
		am = aW
		an = aX
		ao = aY
		ap = aZ
		aq = a0
		goto w
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gp
	if gp != 0 {
		ak = aU
		al = aV
		am = aW
		an = aX
		ao = aY
		ap = aZ
		aq = a0
		goto w
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	ak = aU
	al = aV
	am = aW
	an = aX
	ao = aY
	ap = aZ
	aq = a0
w:
	if al == 0 {
		goto x
	}
	gq = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gq {
		goto x
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gr
	if gr != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
x:
	if ak == 0 {
		goto y
	}
	gs = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gs {
		goto y
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gt
	if gt != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
y:
	if aq == 0 {
		ar = am
		as = an
		at = ao
		au = ap
		goto d
	}
	gu = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gu {
		ar = am
		as = an
		at = ao
		au = ap
		goto d
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gv
	if gv != 0 {
		ar = am
		as = an
		at = ao
		au = ap
		goto d
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	ar = am
	as = an
	at = ao
	au = ap
	goto d
ae:
	gb = 0
	K = l
	L = f7
	N = gb
	O = f8
	P = 33
	Q = f9
	R = aA
	S = ga
	T = gb
	goto f
af:
	cw = 0
	f7 = ae
	f8 = cw
	f9 = cw
	ga = cw
	goto ae
bd:
	hj = m.G1
	bc = m.Env.PyObject_Str(m, af)
	a = m.M
	if bc == 0 {
		goto ag
	}
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[108])))
	hl = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	hm = m.G17
	if hl == hm {
		v = bc
		goto be
	}
	c0 = Fn5407(m, bc, hk)
	a = m.M
	if c0 == 0 {
		goto ag
	}
	v = c0
be:
	c1 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < c1 {
		goto ah
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = c2
	if c2 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ah:
	hn = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[109])))
	ho = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(ho)+72))
	if c4 == 0 {
		goto bf
	}
	hp = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, c, c3)
	a = m.M
	n = hp
bg:
	if n != 0 {
		goto bh
	}
	bd = 0
	K = l
	L = bd
	N = v
	O = r
	P = 34
	Q = bd
	R = aA
	S = bd
	T = bd
	goto f
ba:
	cF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cF {
		goto ai
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cG
	if cG != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ai:
	bK = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gU = m.G17
	if bK != gU {
		goto bi
	}
	cH = *(*int32)(unsafe.Add(a, uint32(o)))
	if cH <= 1073741823 {
		goto bj
	}
	l = o
z:
	g7 = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[110])))
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(g8)+72))
	if cL == 0 {
		goto bk
	}
	g9 = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, c, cK)
	a = m.M
	ae = g9
bl:
	if ae != 0 {
		goto bm
	}
	bM = 0
	cS = bM
	cT = bM
	cU = bM
bn:
	cV = l
	cW = cS
	cX = 33
	cY = cT
	cZ = cU
	goto bb
aj:
	if 1073741823 < bL {
		l = ba
		goto z
	}
	cJ = bL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cJ
	if cJ != 0 {
		l = ba
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	l = ba
	goto z
bi:
	gV = m.G36
	if bK != gV {
		goto bo
	}
	gW = m.G36
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+44))
	gY = m.T0[gX].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	a9 = gY
ak:
	if a9 != 0 {
		goto bp
	}
	av = 0
	aT = o
	aU = av
	aV = av
	aW = 32
	aX = av
	aY = av
	aZ = av
	a0 = av
	goto ad
bj:
	cI = cH + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = cI
	ba = o
	bL = cI
	goto aj
bo:
	gZ = m.G35
	if bK == gZ {
		g0 = m.G35
		g1 = *(*int32)(unsafe.Add(a, uint32(g0)+44))
		g2 = m.T0[g1].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		a9 = g2
		goto ak
	}
	g3 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[108])))
	g5 = m.Env.PyObject_Format(m, o, g4)
	a = m.M
	a9 = g5
	goto ak
bp:
	g6 = *(*int32)(unsafe.Add(a, uint32(o)))
	ba = a9
	bL = g6
	goto aj
bk:
	ha = m.Env.PyObject_GetAttr(m, c, cK)
	a = m.M
	ae = ha
	goto bl
bm:
	hb = m.G1
	bb = m.Env.PyObject_Str(m, ae)
	a = m.M
	if bb == 0 {
		goto af
	}
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[108])))
	hd = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	he = m.G17
	if hd == he {
		r = bb
		goto bq
	}
	cM = Fn5407(m, bb, hc)
	a = m.M
	if cM == 0 {
		goto af
	}
	r = cM
bq:
	cN = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cN {
		goto al
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cO
	if cO != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
al:
	hf = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[111])))
	hg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(hg)+72))
	if cQ == 0 {
		goto br
	}
	hh = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, c, cP)
	a = m.M
	af = hh
bs:
	if af != 0 {
		goto bd
	}
	cR = 0
	cS = r
	cT = cR
	cU = cR
	goto bn
br:
	hi = m.Env.PyObject_GetAttr(m, c, cP)
	a = m.M
	af = hi
	goto bs
ag:
	f6 = 0
	f7 = af
	f8 = r
	f9 = f6
	ga = f6
	goto ae
bf:
	hq = m.Env.PyObject_GetAttr(m, c, c3)
	a = m.M
	n = hq
	goto bg
bh:
	bO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hr = m.G17
	if bO != hr {
		goto bt
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if c5 <= 1073741823 {
		goto bu
	}
	w = n
A:
	bg = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hH
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	c8 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	hI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	hJ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	hK = *(*int32)(unsafe.Add(a, uint32(v)+8))
	hL = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bh = 25
	bi = 31
	bj = 2
	bk = 7
	c9 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	da = *(*int32)(unsafe.Add(a, uint32(v)+16))
	db = *(*int32)(unsafe.Add(a, uint32(w)+16))
	f = Fn5408(m, b+80, 8, hI+hJ+hK+hL+52, c8<<(uint(bh)%32)>>(uint(bi)%32)+int32(uint32(c8)>>(uint(bj)%32))&bk|(c9<<(uint(bh)%32)>>(uint(bi)%32)+int32(uint32(c9)>>(uint(bj)%32))&bk)|(da<<(uint(bh)%32)>>(uint(bi)%32)+int32(uint32(da)>>(uint(bj)%32))&bk)|(db<<(uint(bh)%32)>>(uint(bi)%32)+int32(uint32(db)>>(uint(bj)%32))&bk))
	a = m.M
	if f != 0 {
		goto bv
	}
	bR = 0
	K = l
	L = bR
	N = v
	O = r
	P = cE
	Q = bR
	R = aA
	S = bR
	T = w
	goto f
am:
	if 1073741823 < bQ {
		w = bf
		goto A
	}
	c7 = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c7
	if c7 != 0 {
		w = bf
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	w = bf
	goto A
bt:
	hs = m.G36
	if bO != hs {
		goto bw
	}
	ht = m.G36
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+44))
	hv = m.T0[hu].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	be = hv
an:
	if be != 0 {
		goto bx
	}
	bP = 0
	K = l
	L = n
	N = v
	O = r
	P = 34
	Q = bP
	R = aA
	S = bP
	T = bP
	goto f
bu:
	c6 = c5 + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = c6
	bQ = c6
	bf = n
	goto am
bw:
	hw = m.G35
	if bO == hw {
		hx = m.G35
		hy = *(*int32)(unsafe.Add(a, uint32(hx)+44))
		hz = m.T0[hy].(func(*base.Module, int32) int32)(m, n)
		a = m.M
		be = hz
		goto an
	}
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[108])))
	hC = m.Env.PyObject_Format(m, n, hB)
	a = m.M
	be = hC
	goto an
bx:
	hD = *(*int32)(unsafe.Add(a, uint32(n)))
	bQ = hD
	bf = be
	goto am
bv:
	dc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dc {
		goto ao
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dd
	if dd != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ao:
	de = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < de {
		goto ap
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = df
	if df != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ap:
	dg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dg {
		goto aq
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dh
	if dh != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aq:
	di = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < di {
		goto ar
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dj
	if dj != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ar:
	dk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dk {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dk + 1
by:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bS
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	u = m.Env.PyObject_VectorcallMethod(m, hN, b+68, int32(-2147483647), bS)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dl {
		goto as
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dm
	if dm != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
as:
	if u == 0 {
		ar = 37
		as = f
		at = bS
		au = 0
		goto d
	}
	hO = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[116])))
	if u != dn {
		goto bz
	}
	aB = 0
p:
	dr = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dr {
		goto at
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ds
	if ds != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
at:
	if aB != 0 {
		goto bA
	}
	dt = 0
	B = f
	G = dt
	H = dt
a:
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[117])))
	fO = m.Env.PyUnicode_Concat(m, B, jy)
	a = m.M
	if fO == 0 {
		goto bB
	}
	a1 = fO
	a2 = B
	a3 = G
	a4 = H
	goto a5
bz:
	do = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hP = m.G36
	if do != hP {
		goto bC
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if hQ&-6 != 10 {
		aB = 1
		goto p
	}
	hT = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aB = base.B2i32(hT != 1)
	goto p
bC:
	hR = m.G35
	if do == hR {
		jA = *(*float64)(unsafe.Add(a, uint32(u)+8))
		aB = base.F64_ne(jA, float64(-1))
		goto p
	}
	dp = 0
	hS = m.Env.PyObject_RichCompare(m, u, dn, int32(3))
	a = m.M
	dq = Fn5409(m, hS)
	a = m.M
	if dp <= dq {
		aB = dq
		goto p
	}
	bl = 0
	aT = u
	aU = dp
	aV = bl
	aW = 37
	aX = f
	aY = bl
	aZ = bl
	a0 = bl
	goto ad
au:
	fY = *(*int32)(unsafe.Add(a, uint32(C)+92))
	bD = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = ah
	if bD == 0 {
		goto B
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fZ {
		goto B
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = f0
	if f0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
B:
	if p == 0 {
		goto C
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f1 {
		goto C
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f2
	if f2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	cv = 0
	if s == cv {
		U = aO
		V = aP
		W = aQ
		X = aR
		Y = f
		Z = d
		aa = cv
		ab = aS
		goto e
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < f3 {
		U = aO
		V = aP
		W = aQ
		X = aR
		Y = f
		Z = d
		aa = cv
		ab = aS
		goto e
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = f4
	f5 = 0
	if f4 != 0 {
		U = aO
		V = aP
		W = aQ
		X = aR
		Y = f
		Z = d
		aa = f5
		ab = aS
		goto e
	}
	ge = s
	gf = aO
	gg = aP
	gh = aQ
	gi = aR
	gj = f
	gk = d
	gl = f5
	gm = aS
	goto bc
av:
	aO = I
	aP = y
	aQ = fX
	aR = 42
	aS = g
	goto au
aw:
	fX = 0
	goto av
ax:
	fQ = *(*int32)(unsafe.Add(a, uint32(E)+92))
	bC = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = aj
	if bC == 0 {
		goto D
	}
	fR = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fR {
		goto D
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = fS
	if fS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
D:
	if q == 0 {
		goto E
	}
	fT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fT {
		goto E
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fU
	if fU != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
E:
	if t == 0 {
		goto F
	}
	fV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fV {
		goto F
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fW
	if fW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	cu = 0
	if cp == cu {
		U = cq
		V = cr
		W = cu
		X = cs
		Y = h
		Z = d
		aa = e
		ab = ct
		goto e
	}
	K = cp
	L = cq
	N = cr
	O = cu
	P = cs
	Q = h
	R = d
	S = e
	T = ct
	goto f
ay:
	cp = fP
	cq = i
	cr = J
	cs = 48
	ct = A
	goto ax
az:
	fP = 0
	goto ay
bA:
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hU = *(*int32)(unsafe.Add(a, uint32(C)+92))
	bT = hU
bD:
	ag = *(*int32)(unsafe.Add(a, uint32(bT)))
	if ag == 0 {
		goto bE
	}
	hV = m.G5
	if ag != hV {
		goto bF
	}
bE:
	du = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	if du != 0 {
		bT = du
		goto bD
	}
	bU = 0
	s = bU
	ah = bU
	p = bU
bG:
	dx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dx {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dx + 1
bH:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dy
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	d = m.Env.PyObject_VectorcallMethod(m, hY, b+68, int32(-2147483647), dy)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dz {
		goto aA
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dA
	if dA != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aA:
	if d != 0 {
		goto bI
	}
	aw = 39
g:
	I = *(*int32)(unsafe.Add(a, uint32(C)+88))
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = 0
	if I != 0 {
		goto bJ
	}
	dV = 0
	y = dV
	g = dV
G:
	dY = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[119])))
	bY = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[120])))
	il = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, ik, bY, il)
	a = m.M
	if aF == 0 {
		goto bK
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dZ {
		D = aF
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dZ + 1
	D = aF
aB:
	ip = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[121])))
	iq = *(*int32)(unsafe.Add(a, uint32(D)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(iq)+72))
	if d3 == 0 {
		goto bL
	}
	ir = m.T0[d3].(func(*base.Module, int32, int32) int32)(m, D, d2)
	a = m.M
	j = ir
bM:
	if j == 0 {
		fX = D
		goto av
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d4 {
		goto aC
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d5
	if d5 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aC:
	if g == j {
		bp = 1
		goto q
	}
	it = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iu = *(*int32)(unsafe.Add(a, uint32(it)+84))
	if -1 < iu {
		goto H
	}
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if iv&64 == 0 {
		goto H
	}
	iw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(iw)+84))
	if -1 < d6 {
		goto aD
	}
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if ix&64 == 0 {
		goto aD
	}
	d7 = 1
	if g == j {
		aG = d7
		goto h
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if bZ == 0 {
		goto bN
	}
	d8 = 0
	d9 = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	if d9 < 1 {
		aG = d8
		goto h
	}
	b0 = bZ + 16
	ea = d9
bO:
	iy = *(*int32)(unsafe.Add(a, uint32(b0)))
	if iy == j {
		goto bP
	}
	eb = ea + -1
	if eb == 0 {
		aG = d8
		goto h
	}
	b0 = b0 + 4
	ea = eb
	goto bO
bF:
	dv = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dv {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dv + 1
bQ:
	bV = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < dw {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = dw + 1
bR:
	hW = m.Env.PyException_GetTraceback(m, ag)
	a = m.M
	s = hW
	ah = ag
	p = bV
	goto bG
b:
	E = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iJ = *(*int32)(unsafe.Add(a, uint32(E)+92))
	b9 = iJ
bS:
	ai = *(*int32)(unsafe.Add(a, uint32(b9)))
	if ai == 0 {
		goto bT
	}
	iK = m.G5
	if ai != iK {
		goto bU
	}
bT:
	eE = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	if eE != 0 {
		b9 = eE
		goto bS
	}
	ca = 0
	aj = ca
	q = ca
	t = ca
bV:
	eH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eH {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eH + 1
bW:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eI
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	e = m.Env.PyObject_VectorcallMethod(m, iN, b+60, int32(-2147483647), eI)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eJ {
		goto aE
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eK
	if eK != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aE:
	if e != 0 {
		goto bX
	}
	ay = 45
i:
	J = *(*int32)(unsafe.Add(a, uint32(E)+88))
	*(*int32)(unsafe.Add(a, uint32(E)+88)) = 0
	if J != 0 {
		goto bY
	}
	e5 = 0
	i = e5
	A = e5
I:
	e8 = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[119])))
	ce = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[120])))
	i9 = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, i8, ce, i9)
	a = m.M
	if aL == 0 {
		goto bZ
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < e9 {
		F = aL
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = e9 + 1
	F = aL
aF:
	jd = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[121])))
	je = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(je)+72))
	if fd == 0 {
		goto b0
	}
	jf = m.T0[fd].(func(*base.Module, int32, int32) int32)(m, F, fc)
	a = m.M
	k = jf
b1:
	if k == 0 {
		fP = F
		goto ay
	}
	fe = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fe {
		goto aG
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ff
	if ff != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aG:
	if i == k {
		bx = 1
		goto r
	}
	jh = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+84))
	if -1 < ji {
		goto J
	}
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if jj&64 == 0 {
		goto J
	}
	jk = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(jk)+84))
	if -1 < fg {
		goto aH
	}
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if jl&64 == 0 {
		goto aH
	}
	fh = 1
	if i == k {
		aM = fh
		goto j
	}
	cf = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if cf == 0 {
		goto b2
	}
	fi = 0
	fj = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	if fj < 1 {
		aM = fi
		goto j
	}
	cg = cf + 16
	fk = fj
b3:
	jm = *(*int32)(unsafe.Add(a, uint32(cg)))
	if jm == k {
		goto b4
	}
	fl = fk + -1
	if fl == 0 {
		aM = fi
		goto j
	}
	cg = cg + 4
	fk = fl
	goto b3
aI:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	h = eD
	goto b
bI:
	hZ = m.G31
	if d == hZ {
		goto aJ
	}
	h0 = m.G30
	if d == h0 {
		goto aJ
	}
	h1 = m.G5
	if d != h1 {
		goto b5
	}
aJ:
	h2 = m.G31
	dC = base.B2i32(d == h2)
b6:
	if dC == 0 {
		aC = f
		goto b7
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h3 = m.G17
	if bW != h3 {
		goto b8
	}
	dD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dD {
		x = d
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dD + 1
	x = d
aK:
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ih
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	dE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	ii = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ij = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dG = 25
	dH = 31
	dI = 2
	dJ = 7
	dK = Fn5408(m, b+68, 3, ii+ij+8, dF<<(uint(dG)%32)>>(uint(dH)%32)+int32(uint32(dF)>>(uint(dI)%32))&dJ|(dE<<(uint(dG)%32)>>(uint(dH)%32)+int32(uint32(dE)>>(uint(dI)%32))&dJ))
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(x)))
	if dK == 0 {
		goto b9
	}
	if 1073741823 < bn {
		goto aL
	}
	dL = bn + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dL
	if dL != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aL:
	dM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dM {
		goto aM
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dN
	if dN != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aM:
	aC = dK
b7:
	if p == 0 {
		goto K
	}
	dO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dO {
		goto K
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dP
	if dP != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
K:
	if ah == 0 {
		goto L
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dQ {
		goto L
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dR
	if dR != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
L:
	if s == 0 {
		h = aC
		goto b
	}
	dS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dS {
		h = aC
		goto b
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dT
	if dT == 0 {
		eD = aC
		goto aI
	}
	h = aC
	goto b
b5:
	dB = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= dB {
		dC = dB
		goto b6
	}
	aw = 40
	goto g
b9:
	bX = 41
	if 1073741823 < bn {
		aw = bX
		goto g
	}
	dU = bn + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dU
	if dU != 0 {
		aw = bX
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	aw = bX
	goto g
b8:
	h4 = m.G36
	if bW != h4 {
		goto ca
	}
	h5 = m.G36
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+44))
	h7 = m.T0[h6].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bm = h7
aN:
	if bm != 0 {
		x = bm
		goto aK
	}
	aw = 41
	goto g
ca:
	h8 = m.G35
	if bW == h8 {
		h9 = m.G35
		ia = *(*int32)(unsafe.Add(a, uint32(h9)+44))
		ib = m.T0[ia].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		bm = ib
		goto aN
	}
	ic = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[108])))
	ie = m.Env.PyObject_Format(m, d, id)
	a = m.M
	bm = ie
	goto aN
bJ:
	aD = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dW {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dW + 1
cb:
	aE = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if aE == 0 {
		y = 0
		g = aD
		goto G
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dX {
		y = aE
		g = aD
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = dX + 1
	y = aE
	g = aD
	goto G
bK:
	d0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d0 == 0 {
		goto cc
	}
	im = m.G11
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = m.Env.PyErr_GivenExceptionMatches(m, d0, in)
	a = m.M
	if io == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cc:
	d1 = Fn5365(m, bY)
	a = m.M
	if d1 == 0 {
		goto aw
	}
	D = d1
	goto aB
bL:
	is = m.Env.PyObject_GetAttr(m, D, d2)
	a = m.M
	j = is
	goto bM
q:
	el = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < el {
		goto aO
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = em
	if em != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aO:
	if I == 0 {
		goto aP
	}
	iH = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if iH == y {
		goto aP
	}
	iI = m.Env.PyException_SetTraceback(m, I, y)
	a = m.M
aP:
	bq = *(*int32)(unsafe.Add(a, uint32(C)+88))
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = I
	if bq == 0 {
		goto M
	}
	en = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < en {
		goto M
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = eo
	if eo != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
M:
	if g == 0 {
		goto N
	}
	ep = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ep {
		goto N
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eq
	if eq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	if y == 0 {
		goto O
	}
	er = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < er {
		goto O
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = es
	if es != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	if bp != 0 {
		goto cd
	}
	br = 0
	aO = br
	aP = br
	aQ = br
	aR = aw
	aS = br
	goto au
H:
	iG = m.Env.PyErr_GivenExceptionMatches(m, g, j)
	a = m.M
	bp = iG
	goto q
aD:
	if d6&67108864 == 0 {
		goto H
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= b2 {
		goto ce
	}
	b8 = 0
aQ:
	bp = b8
	goto q
aR:
	bp = ed
	goto q
h:
	ed = aG
	goto aR
bN:
	b1 = g
cf:
	if b1 == 0 {
		goto cg
	}
	ec = *(*int32)(unsafe.Add(a, uint32(b1)+128))
	if ec != j {
		b1 = ec
		goto cf
	}
	aG = d7
	goto h
bP:
	ed = 1
	goto aR
cg:
	iz = m.G14
	aG = base.B2i32(j == iz)
	goto h
ce:
	b3 = j + 16
	ee = b2
ch:
	iA = *(*int32)(unsafe.Add(a, uint32(b3)))
	if g == iA {
		goto ci
	}
	ef = ee + -1
	if ef != 0 {
		b3 = b3 + 4
		ee = ef
		goto ch
	}
	b4 = 0
cj:
	ax = *(*int32)(unsafe.Add(a, uint32(j+16+b4<<2)))
	iB = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+84))
	if -1 < iC {
		goto k
	}
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+87)))
	if iD&64 == 0 {
		goto k
	}
	bo = 1
	if g == ax {
		aH = bo
		goto l
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if b5 == 0 {
		goto ck
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	if eg < 1 {
		goto k
	}
	b6 = b5 + 16
	eh = eg
cl:
	iE = *(*int32)(unsafe.Add(a, uint32(b6)))
	if iE == ax {
		aH = bo
		goto l
	}
	ei = eh + -1
	if ei == 0 {
		goto k
	}
	b6 = b6 + 4
	eh = ei
	goto cl
ci:
	b8 = 1
	goto aQ
l:
	b8 = aH
	goto aQ
cm:
	aH = 0
	goto l
k:
	ek = b4 + 1
	if ek != b2 {
		b4 = ek
		goto cj
	}
	goto cm
ck:
	b7 = g
cn:
	if b7 == 0 {
		goto co
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b7)+128))
	if ej != ax {
		b7 = ej
		goto cn
	}
	aH = bo
	goto l
co:
	iF = m.G14
	if ax == iF {
		aH = bo
		goto l
	}
	goto k
cd:
	bs = *(*int32)(unsafe.Add(a, uint32(C)+88))
	et = 0
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = et
	if bs == et {
		goto P
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < eu {
		goto P
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = ev
	if ev != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
P:
	ew = *(*int32)(unsafe.Add(a, uint32(C)+92))
	bt = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ah
	if bt == 0 {
		goto Q
	}
	ex = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ex {
		goto Q
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ey
	if ey != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
Q:
	if p == 0 {
		goto R
	}
	ez = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ez {
		goto R
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eA
	if eA != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
R:
	if s == 0 {
		h = f
		goto b
	}
	eB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eB {
		h = f
		goto b
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eC
	if eC != 0 {
		h = f
		goto b
	}
	eD = f
	goto aI
bU:
	eF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eF {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = eF + 1
cp:
	cb = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < eG {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = eG + 1
cq:
	iL = m.Env.PyException_GetTraceback(m, ai)
	a = m.M
	aj = ai
	q = cb
	t = iL
	goto bV
aS:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	B = fN
	G = d
	H = e
	goto a
bX:
	iO = m.G31
	if e == iO {
		goto aT
	}
	iP = m.G30
	if e == iP {
		goto aT
	}
	iQ = m.G5
	if e != iQ {
		goto cr
	}
aT:
	iR = m.G31
	eM = base.B2i32(e == iR)
cs:
	if eM == 0 {
		aI = h
		goto ct
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iS = m.G17
	if cc != iS {
		goto cu
	}
	eN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eN {
		z = e
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eN + 1
	z = e
aU:
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	eO = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	i6 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i7 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(z)+16))
	eQ = 25
	eR = 31
	eS = 2
	eT = 7
	eU = Fn5408(m, b+68, 3, i6+i7+8, eP<<(uint(eQ)%32)>>(uint(eR)%32)+int32(uint32(eP)>>(uint(eS)%32))&eT|(eO<<(uint(eQ)%32)>>(uint(eR)%32)+int32(uint32(eO)>>(uint(eS)%32))&eT))
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(z)))
	if eU == 0 {
		goto cv
	}
	if 1073741823 < bv {
		goto aV
	}
	eV = bv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eV
	if eV != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aV:
	eW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eW {
		goto aW
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eX
	if eX != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aW:
	aI = eU
ct:
	if q == 0 {
		goto S
	}
	eY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eY {
		goto S
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eZ
	if eZ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
S:
	if aj == 0 {
		goto T
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < e0 {
		goto T
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = e1
	if e1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
T:
	if t == 0 {
		B = aI
		G = d
		H = e
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < e2 {
		B = aI
		G = d
		H = e
		goto a
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = e3
	if e3 == 0 {
		fN = aI
		goto aS
	}
	B = aI
	G = d
	H = e
	goto a
cr:
	eL = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= eL {
		eM = eL
		goto cs
	}
	ay = 46
	goto i
cv:
	cd = 47
	if 1073741823 < bv {
		ay = cd
		goto i
	}
	e4 = bv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = e4
	if e4 != 0 {
		ay = cd
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	ay = cd
	goto i
cu:
	iT = m.G36
	if cc != iT {
		goto cw
	}
	iU = m.G36
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+44))
	iW = m.T0[iV].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bu = iW
aX:
	if bu != 0 {
		z = bu
		goto aU
	}
	ay = 47
	goto i
cw:
	iX = m.G35
	if cc == iX {
		iY = m.G35
		iZ = *(*int32)(unsafe.Add(a, uint32(iY)+44))
		i0 = m.T0[iZ].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		bu = i0
		goto aX
	}
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[108])))
	i3 = m.Env.PyObject_Format(m, e, i2)
	a = m.M
	bu = i3
	goto aX
bY:
	aJ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e6 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e6 + 1
cx:
	aK = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if aK == 0 {
		i = aJ
		A = 0
		goto I
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < e7 {
		i = aJ
		A = aK
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = e7 + 1
	i = aJ
	A = aK
	goto I
bZ:
	fa = m.Env.PyErr_Occurred(m)
	a = m.M
	if fa == 0 {
		goto cy
	}
	ja = m.G11
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	jc = m.Env.PyErr_GivenExceptionMatches(m, fa, jb)
	a = m.M
	if jc == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cy:
	fb = Fn5365(m, ce)
	a = m.M
	if fb == 0 {
		goto az
	}
	F = fb
	goto aF
b0:
	jg = m.Env.PyObject_GetAttr(m, F, fc)
	a = m.M
	k = jg
	goto b1
r:
	fv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fv {
		goto aY
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fw
	if fw != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aY:
	if J == 0 {
		goto aZ
	}
	jv = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if jv == A {
		goto aZ
	}
	jw = m.Env.PyException_SetTraceback(m, J, A)
	a = m.M
aZ:
	by = *(*int32)(unsafe.Add(a, uint32(E)+88))
	*(*int32)(unsafe.Add(a, uint32(E)+88)) = J
	if by == 0 {
		goto U
	}
	fx = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fx {
		goto U
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fy
	if fy != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
U:
	if i == 0 {
		goto V
	}
	fz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fz {
		goto V
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fA
	if fA != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
V:
	if A == 0 {
		goto W
	}
	fB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fB {
		goto W
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fC
	if fC != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
W:
	if bx != 0 {
		goto cz
	}
	bz = 0
	cp = bz
	cq = bz
	cr = bz
	cs = ay
	ct = bz
	goto ax
J:
	ju = m.Env.PyErr_GivenExceptionMatches(m, i, k)
	a = m.M
	bx = ju
	goto r
aH:
	if fg&67108864 == 0 {
		goto J
	}
	ci = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 1 <= ci {
		goto cA
	}
	co = 0
a0:
	bx = co
	goto r
a1:
	bx = fn
	goto r
j:
	fn = aM
	goto a1
b2:
	ch = i
cB:
	if ch == 0 {
		goto cC
	}
	fm = *(*int32)(unsafe.Add(a, uint32(ch)+128))
	if fm != k {
		ch = fm
		goto cB
	}
	aM = fh
	goto j
b4:
	fn = 1
	goto a1
cC:
	jn = m.G14
	aM = base.B2i32(k == jn)
	goto j
cA:
	cj = k + 16
	fo = ci
cD:
	jo = *(*int32)(unsafe.Add(a, uint32(cj)))
	if i == jo {
		goto cE
	}
	fp = fo + -1
	if fp != 0 {
		cj = cj + 4
		fo = fp
		goto cD
	}
	ck = 0
cF:
	az = *(*int32)(unsafe.Add(a, uint32(k+16+ck<<2)))
	jp = *(*int32)(unsafe.Add(a, uint32(az)+4))
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+84))
	if -1 < jq {
		goto m
	}
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(az)+87)))
	if jr&64 == 0 {
		goto m
	}
	bw = 1
	if i == az {
		aN = bw
		goto n
	}
	cl = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if cl == 0 {
		goto cG
	}
	fq = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	if fq < 1 {
		goto m
	}
	cm = cl + 16
	fr = fq
cH:
	js = *(*int32)(unsafe.Add(a, uint32(cm)))
	if js == az {
		aN = bw
		goto n
	}
	fs = fr + -1
	if fs == 0 {
		goto m
	}
	cm = cm + 4
	fr = fs
	goto cH
cE:
	co = 1
	goto a0
n:
	co = aN
	goto a0
cI:
	aN = 0
	goto n
m:
	fu = ck + 1
	if fu != ci {
		ck = fu
		goto cF
	}
	goto cI
cG:
	cn = i
cJ:
	if cn == 0 {
		goto cK
	}
	ft = *(*int32)(unsafe.Add(a, uint32(cn)+128))
	if ft != az {
		cn = ft
		goto cJ
	}
	aN = bw
	goto n
cK:
	jt = m.G14
	if az == jt {
		aN = bw
		goto n
	}
	goto m
cz:
	bA = *(*int32)(unsafe.Add(a, uint32(E)+88))
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(E)+88)) = fD
	if bA == fD {
		goto X
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fE {
		goto X
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fF
	if fF != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
X:
	fG = *(*int32)(unsafe.Add(a, uint32(E)+92))
	bB = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = aj
	if bB == 0 {
		goto Y
	}
	fH = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fH {
		goto Y
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = fI
	if fI != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
Y:
	if q == 0 {
		goto Z
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fJ {
		goto Z
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fK
	if fK != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Z:
	if t == 0 {
		B = h
		G = d
		H = e
		goto a
	}
	fL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fL {
		B = h
		G = d
		H = e
		goto a
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fM
	if fM != 0 {
		B = h
		G = d
		H = e
		goto a
	}
	fN = h
	goto aS
bB:
	ar = 51
	as = B
	at = G
	au = H
	goto d
}
func Fn5911(m *base.Module, l0 int32) int32 {
	a := m.M
	var eV, b, eW, bN, eX, eY, eZ, bO, bP, az, a0, bQ, bR, bS, bT, bU int32
	var bV, a1, e0, e1, e2, e3, a2, bW, a3, bX, e4, bY, a4, e5, bZ, e6 int32
	var b0, b1, b2, b3, b4, b5, b6, a5, i, ac, b7, b8, a6, e7, e8, Q int32
	var aA, F, e9, fa, b9, ca, fb, cb, cc, a7, ad, fc, fd, a8, aB, a9 int32
	var ba, aC, aD, bb, aE, bc, bd, fe, ff, cd, ce, aF, fg, aG, cf, cg int32
	var fh, ch, ci, fi, G, cj, fj, ck, fk, cl, fl, cm, fm, cn, fn, co int32
	var fo, cp, cq, cr, be, ae, fp, fq, fr, cs, R, fs, ct, ft, cu, fu int32
	var cv, fv, cw, fw, fx, cx, af, cy, cz, cA, cB, fy, fz, cC, fA, fB int32
	var fC, fD, bf, fE, fF, fG, fH, bg, fI, fJ, cD, fK, fL, fM, fN, fO int32
	var fP, cE, cF, fQ, fR, S, fS, fT, T, cG, cH, fU, fV, fW, cI, cJ int32
	var fX, fY, U, cK, cL, fZ, f0, f1, cM, cN, aH, ag, j, f2, f3, v int32
	var f4, cO, f5, cP, f6, f7, k, cQ, cR, cS, f8, f9, cT, cU, cV, aI int32
	var cW, ga, cX, gb, bh, aJ, aK, aL, cY, aM, h, ah, H, gc, gd, cZ int32
	var ge, bi, c0, bj, c1, c2, bk, bl, c3, c4, gf, gg, gh, c5, c6, c7 int32
	var bm, gi, c8, c9, da, db, gj, gk, gl, dc, dd, bn, gm, gn, gp, V int32
	var de, df, gq, gr, gs, dg, dh, bo, gt, gu, gv, gw, bp, gx, gy, gz int32
	var gA, bq, gB, gC, gD, gE, ai, gF, gG, gH, gI, I, gJ, di, dj, gK int32
	var gL, gM, dk, dl, w, dm, dn, gN, gO, gP, aj, gQ, gR, gS, gT, l int32
	var gU, gV, br, do, ak, dp, dq, gW, gX, gY, dr, ds, al, gZ, g0, g1 int32
	var g2, x, g3, g4, bs, dt, bt, du, g5, g6, g7, dv, dw, bu, g8, g9 int32
	var ha, f, am, hb, hc, hd, he, y, hf, hg, hh, hi, dx, hj, hk, dy int32
	var dz, dA, dB, an, hl, hm, hn, ho, n, hp, hq, bv, dC, hr, hs, ht int32
	var dD, hu, hv, dE, dF, dG, dH, dI, hw, hx, J, hy, dJ, dK, hz, hA int32
	var hB, dL, dM, dN, dO, bw, hC, hD, hE, g, ao, hF, hG, hH, hI, z int32
	var hJ, hK, hL, hM, dP, hN, hO, dQ, dR, dS, dT, ap, hP, hQ, hR, hS int32
	var o, hT, hU, bx, dU, hV, hW, hX, dV, hY, hZ, dW, dX, dY, dZ, d0 int32
	var h0, h1, K, h2, d1, d2, h3, h4, h5, d3, d4, d5, d6, W, d7, d8 int32
	var h6, h7, h8, d9, ea, p, q, r, eb, ec, ed, ee, by, ef, eg, eh int32
	var h9, bz, ia, aq, ei, ej, ib, ic, id, ek, s, ie, t, el, ig, ih int32
	var ii, em, ij, ik, A, en, eo, ep, eq, il, bA, im, bB, er, es, aN int32
	var et, bC, bD, bE, eu, ev, ew, X, Y, Z, aa, ab, ex, bF, in, ey int32
	var ez, ar, as, at, B, C, D, E, eA, aO, aP, aQ, aR, aS, aT, eB int32
	var eC, au, av, aw, ax, ay, aU, aV, aW, aX, aY, eD, eE, L, N, O int32
	var P, eF, eG, eH, eI, eJ, eK, eL, bG, bH, eM, eN, io, ip, iq, bI int32
	var bJ, eO, eP, d, c, e, ir, eQ, is, it, bK, eR, aZ, iu, eS, eT int32
	var iv, iw, ix, iy, u, iz, iA, eU, bL, bM int32
	_, _, _, _, _, _, _, _, _, _ = e4, gJ, gU, g3, hf, hp, hy, hJ, hT, h2
	eV = m.G0
	b = eV - 256
	m.G0 = b
	eW = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[125])))
	if bN == 0 {
		goto ab
	}
	if bN != l0 {
		goto ac
	}
	bL = 0
	bM = b
r:
	m.G0 = bM + 256
	return bL
ab:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bO {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bO + 1
ad:
	bP = m.G1
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[125]))) = l0
	az = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[126]))) = az
	a0 = 0
	if az != 0 {
		goto ae
	}
	d = a0
	c = b
	e = 1
a:
	ir = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[125])))
	if eQ == 0 {
		goto af
	}
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[126])))
	if d^1|base.B2i32(it == 0) != 0 {
		aZ = eQ
		goto ag
	}
	bK = m.G1
	Fn5925(m, bK+37750, e, bK+1863)
	a = m.M
	eR = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[125])))
	if eR == 0 {
		u = c
		goto c
	}
	aZ = eR
ag:
	iu = m.G1
	*(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[125]))) = 0
	eS = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eS {
		u = c
		goto c
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eT
	if eT != 0 {
		u = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	u = c
c:
	iz = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[125])))
	if iA != 0 {
		goto ah
	}
	eU = -1
ai:
	bL = eU
	bM = u
	goto r
ac:
	eX = m.G1
	eY = m.G6
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	m.Env.PyErr_SetString(m, eZ, eX+96522)
	a = m.M
	bL = -1
	bM = b
	goto r
ae:
	bQ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bQ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bQ + 1
aj:
	bR = m.G1
	bS = m.Env.PyImport_AddModuleRef(m, bR+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[127]))) = bS
	if bS == 0 {
		d = a0
		c = b
		e = 1
		goto a
	}
	bT = m.G1
	bU = m.Env.PyImport_AddModuleRef(m, bT+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[128]))) = bU
	if bU == 0 {
		d = a0
		c = b
		e = 1
		goto a
	}
	bV = 0
	a1 = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[125])))
	e1 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[127])))
	e2 = m.Env.PyObject_SetAttrString(m, e0, a1+83040, e1)
	a = m.M
	if !(bV <= e2) {
		d = bV
		c = b
		e = 1
		goto a
	}
	e3 = m.G7
	a2 = *(*int32)(unsafe.Add(a, uint32(e3)))
	if a2&-65536 == 51314688 {
		goto ak
	}
	bW = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(a2) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(a2)>>(uint(bW)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	a3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a3 + 37755
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a3 + 50801
	bX = b + 48
	e4 = m.Env.PyOS_snprintf(m, bX, int32(200), a3+74492, b+bW)
	a = m.M
	bY = 1
	a4 = 0
	e5 = m.Env.PyErr_WarnEx(m, a4, bX, bY)
	a = m.M
	if e5 < a4 {
		d = a4
		c = b
		e = bY
		goto a
	}
ak:
	bZ = 0
	e6 = m.G1
	b0 = m.Env.PyTuple_New(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[129]))) = b0
	if b0 == 0 {
		d = bZ
		c = b
		e = 1
		goto a
	}
	b1 = 0
	b2 = m.G1
	b3 = m.Env.PyBytes_FromStringAndSize(m, b2+98896, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[130]))) = b3
	if b3 == 0 {
		d = b1
		c = b
		e = 1
		goto a
	}
	b4 = 0
	b5 = m.G1
	b6 = m.Env.PyUnicode_FromStringAndSize(m, b5+98896, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[131]))) = b6
	if b6 == 0 {
		d = b4
		c = b
		e = 1
		goto a
	}
	a5 = 0
	i = m.Env.PyBytes_FromStringAndSize(m, a5, int32(1620))
	a = m.M
	if i == a5 {
		d = a5
		c = b
		e = 1
		goto a
	}
	ac = i + 16
	b7 = 0
	b8 = b7
	a6 = b7
al:
	e7 = m.G1
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(e7+416448+a6))))
	Q = b8
	aA = e8 | 65280
	F = a6 + 1
am:
	if aA&1 == 0 {
		goto an
	}
	e9 = m.G1
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(e9+416448+F))))
	*(*uint8)(unsafe.Add(a, uint32(ac+Q))) = uint8(fa)
	b9 = 1
	aC = Q + b9
	aD = F + b9
ao:
	if 1620 <= uint32(aC) {
		goto ap
	}
	if aA&512 == 0 {
		b8 = aC
		a6 = aD
		goto al
	}
	Q = aC
	aA = int32(uint32(aA) >> 1)
	F = aD
	goto am
ap:
	if aD != 1221 {
		goto aq
	}
	bb = 0
	aE = bb
	bc = bb
	bd = bb
ar:
	fe = m.G1
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(fe+416160+aE))))
	cd = ff & 511
	ce = 0
	aF = m.Env.PyUnicode_DecodeUTF8(m, ac+bc, cd, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aF
	if aF == ce {
		aG = aF
		goto s
	}
	if uint32(bd) < 7 {
		aG = aF
		goto s
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aG = fg
s:
	if aG != 0 {
		goto as
	}
	cf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cf {
		goto t
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cg
	if cg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	d = 0
	c = b
	e = 1
	goto a
an:
	ca = F + 2
	fb = m.G1
	cb = fb + 416448 + F
	cc = int32(*(*int8)(unsafe.Add(a, uint32(cb))))
	a7 = cc & 255
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(cb+1))))
	if cc <= -1 {
		goto at
	}
	a8 = ca
	aB = ad
	a9 = a7
u:
	ba = aB + 3
	if ba == 0 {
		goto au
	}
	base.MemoryCopy(m, ac+Q, ac+(Q-(a9+aB))+-3, ba)
au:
	aC = ba + Q
	aD = a8
	goto ao
at:
	if !(base.I32_extend8_s(ad) < 0) {
		a8 = ca
		aB = ad & 31
		a9 = ad<<2&384 + a7
		goto u
	}
	fc = m.G1
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(fc+416448+F+2))))
	a8 = F + 3
	aB = fd
	a9 = ad<<7&16256 + a7
	goto u
aq:
	io = m.G1
	ip = m.G6
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	m.Env.PyErr_SetString(m, iq, io+73750)
	a = m.M
	bI = 1
	bJ = 0
	eO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eO {
		d = bJ
		c = b
		e = bI
		goto a
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eP
	if eP != 0 {
		d = bJ
		c = b
		e = bI
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = bJ
	c = b
	e = bI
	goto a
av:
	fi = m.G1
	G = ac + ch
	cj = m.Env.PyBytes_FromStringAndSize(m, G, int32(159))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[132]))) = cj
	if cj == 0 {
		goto e
	}
	fj = m.G1
	ck = m.Env.PyBytes_FromStringAndSize(m, G+159, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[133]))) = ck
	if ck == 0 {
		goto e
	}
	fk = m.G1
	cl = m.Env.PyBytes_FromStringAndSize(m, G+173, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[134]))) = cl
	if cl == 0 {
		goto e
	}
	fl = m.G1
	cm = m.Env.PyBytes_FromStringAndSize(m, G+184, int32(30))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[135]))) = cm
	if cm == 0 {
		goto e
	}
	fm = m.G1
	cn = m.Env.PyBytes_FromStringAndSize(m, G+214, int32(38))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[136]))) = cn
	if cn == 0 {
		goto e
	}
	fn = m.G1
	co = m.Env.PyBytes_FromStringAndSize(m, G+252, int32(37))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[137]))) = co
	if co == 0 {
		goto e
	}
	fo = m.G1
	cp = m.Env.PyBytes_FromStringAndSize(m, G+289, int32(109))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[138]))) = cp
	if cp == 0 {
		goto e
	}
	cq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cq {
		goto v
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cr
	if cr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	be = 160
aw:
	ae = 1
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp+819828+be)))
	fr = m.Env.PyObject_Hash(m, fq)
	a = m.M
	if fr == -1 {
		goto ax
	}
	cs = be + 4
	if cs == 472 {
		goto ay
	}
	be = cs
	goto aw
as:
	fh = m.G1
	*(*int32)(unsafe.Add(a, uint32(fh+819828+aE+160))) = aG
	ch = bc + cd
	ci = bd + 1
	if ci != 71 {
		aE = aE + 4
		bc = ch
		bd = ci
		goto ar
	}
	goto av
e:
	bG = 1
	bH = 0
	eM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eM {
		d = bH
		c = b
		e = bG
		goto a
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eN
	if eN != 0 {
		d = bH
		c = b
		e = bG
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = bH
	c = b
	e = bG
	goto a
ay:
	R = 0
	fs = m.G1
	ct = m.Env.PyLong_FromLong(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[139]))) = ct
	if ct == R {
		d = R
		c = b
		e = ae
		goto a
	}
	ft = m.G1
	cu = m.Env.PyLong_FromLong(m, int32(512))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[140]))) = cu
	if cu == 0 {
		d = R
		c = b
		e = ae
		goto a
	}
	fu = m.G1
	cv = m.Env.PyLong_FromLong(m, int32(1024))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[141]))) = cv
	if cv == 0 {
		d = R
		c = b
		e = ae
		goto a
	}
	fv = m.G1
	cw = m.Env.PyLong_FromLong(m, int32(16384))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[142]))) = cw
	if cw == 0 {
		d = R
		c = b
		e = ae
		goto a
	}
	fw = m.Env.PyErr_Occurred(m)
	a = m.M
	if fw != 0 {
		goto b
	}
	fx = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = fx
	cx = 1
	af = m.Env.PyTuple_Pack(m, cx, b)
	a = m.M
	if af == 0 {
		goto az
	}
	cy = m.G1
	cz = Fn5912(m, 0, cy+706848, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[143]))) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cA {
		cC = cz
		goto aA
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cB
	if cB != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aB:
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[143])))
	cC = fz
aA:
	if cC != 0 {
		goto w
	}
az:
	fA = m.Env.PyErr_Occurred(m)
	a = m.M
	if fA == 0 {
		goto w
	}
	d = cx
	c = b
	e = 1
	goto a
ax:
	d = 0
	c = b
	e = ae
	goto a
b:
	eL = 1
	d = eL
	c = b
	e = eL
	goto a
w:
	fB = m.Env.PyErr_Occurred(m)
	a = m.M
	if fB != 0 {
		goto b
	}
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[144])))
	if fD == 0 {
		goto aC
	}
	bf = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[125])))
	fF = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[145])))
	fG = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[146])))
	fH = m.Env.PyObject_SetAttr(m, fE, fF, fG)
	a = m.M
	if fH < 0 {
		goto b
	}
aC:
	bg = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bg == 0 {
		goto b
	}
	fI = m.G1
	fJ = m.Env.PyDict_GetItemString(m, bg, fI+37755)
	a = m.M
	if fJ != 0 {
		goto aD
	}
	cD = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[125])))
	fL = m.Env.PyDict_SetItemString(m, bg, cD+37755, fK)
	a = m.M
	if fL < 0 {
		goto b
	}
aD:
	fM = Fn5913(m)
	a = m.M
	if fM < 0 {
		goto b
	}
	fN = Fn5914(m)
	a = m.M
	if fN < 0 {
		goto b
	}
	fO = Fn5915(m)
	a = m.M
	if fO < 0 {
		goto b
	}
	fP = m.G1
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[147]))) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < cF {
		goto aE
	}
	fQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(fQ))) = cF + 1
aE:
	fR = Fn5916(m)
	a = m.M
	if fR < 0 {
		goto b
	}
	S = 1
	fS = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[148])))
	T = Fn5917(m, fT)
	a = m.M
	if T == 0 {
		d = S
		c = b
		e = 35
		goto a
	}
	cG = 0
	cH = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[126])))
	fV = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[148])))
	fW = m.Env.PyDict_SetItem(m, fU, fV, T)
	a = m.M
	if cG <= fW {
		goto aF
	}
	ar = 35
	as = T
	at = cG
g:
	B = ar
	C = 0
	D = as
	E = at
f:
	eA = 0
	aO = B
	aP = C
	aQ = D
	aR = eA
	aS = E
	aT = eA
aG:
	eB = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eB {
		au = aO
		av = aP
		aw = aR
		ax = aS
		ay = aT
		goto j
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eC
	if eC != 0 {
		au = aO
		av = aP
		aw = aR
		ax = aS
		ay = aT
		goto j
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	au = aO
	av = aP
	aw = aR
	ax = aS
	ay = aT
j:
	if ax == 0 {
		L = au
		N = av
		O = aw
		P = ay
		goto k
	}
	aU = au
	aV = av
	aW = aw
	aX = ax
	aY = ay
aH:
	eD = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eD {
		L = aU
		N = aV
		O = aW
		P = aY
		goto k
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eE
	if eE != 0 {
		L = aU
		N = aV
		O = aW
		P = aY
		goto k
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	L = aU
	N = aV
	O = aW
	P = aY
k:
	if N == 0 {
		goto l
	}
	eF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eF {
		goto l
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eG
	if eG != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
l:
	if P == 0 {
		goto m
	}
	eH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eH {
		goto m
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eI
	if eI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
m:
	if O == 0 {
		d = S
		c = b
		e = L
		goto a
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eJ {
		d = S
		c = b
		e = L
		goto a
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eK
	if eK != 0 {
		d = S
		c = b
		e = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	d = S
	c = b
	e = L
	goto a
aF:
	cI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cI {
		goto x
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cJ
	if cJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
x:
	fX = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[149])))
	U = Fn5917(m, fY)
	a = m.M
	if U == 0 {
		d = S
		c = b
		e = 36
		goto a
	}
	cK = 0
	cL = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[126])))
	f0 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[149])))
	f1 = m.Env.PyDict_SetItem(m, fZ, f0, U)
	a = m.M
	if !(cK <= f1) {
		ar = 36
		as = U
		at = cK
		goto g
	}
	cM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cM {
		goto y
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cN
	if cN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
y:
	aH = 38
	ag = 0
	j = m.Env.PyList_New(m, ag)
	a = m.M
	if j != 0 {
		goto aI
	}
	eu = aH
	ev = 0
aJ:
	ew = 0
	X = eu
	Y = ew
	Z = ev
	aa = ew
	ab = ag
h:
	ex = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[147])))
	in = m.G5
	*(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[147]))) = in
	ey = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ey {
		goto z
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = ez
	if ez != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
z:
	if j == 0 {
		au = X
		av = Y
		aw = Z
		ax = aa
		ay = ab
		goto j
	}
	aO = X
	aP = Y
	aQ = j
	aR = Z
	aS = aa
	aT = ab
	goto aG
aI:
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[148])))
	v = Fn5918(m, f3)
	a = m.M
	if v == 0 {
		eu = 39
		ev = 0
		goto aJ
	}
	f4 = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[150])))
	f5 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(f5)+72))
	if cP == 0 {
		goto aK
	}
	f6 = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, v, cO)
	a = m.M
	k = f6
aL:
	if k == 0 {
		et = v
		goto A
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cQ {
		goto B
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cR
	if cR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	cS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f8 = m.G20
	if cS == f8 {
		goto aM
	}
	f9 = m.G21
	if cS != f9 {
		goto aN
	}
aM:
	cT = *(*int32)(unsafe.Add(a, uint32(k)))
	if cT <= 1073741823 {
		goto aO
	}
	aM = 0
	h = k
	ah = 0
n:
	H = aM
aP:
	if ah != 0 {
		goto aQ
	}
	gc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gd = m.G20
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gc != gd {
		goto aR
	}
	if cZ <= H {
		goto i
	}
	ge = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(ge+H<<2)))
	c0 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if c0 < 1073741824 {
		c2 = c0
		bk = bi
		goto C
	}
	bl = bi
D:
	ec = bl
	ed = H + 1
aS:
	ee = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[147]))) = ec
	ef = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ef {
		goto E
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = eg
	if eg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
E:
	eh = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[126])))
	bz = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[148])))
	ia = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, h9, bz, ia)
	a = m.M
	if aq == 0 {
		goto aT
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ei {
		s = aq
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = ei + 1
	s = aq
F:
	ie = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[147])))
	el = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < el {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = el + 1
aU:
	ig = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(ig)+87)))
	if ih&16 == 0 {
		goto G
	}
	ii = *(*int32)(unsafe.Add(a, uint32(s)+4))
	em = *(*int32)(unsafe.Add(a, uint32(ii)+72))
	if em == 0 {
		goto G
	}
	ij = m.T0[em].(func(*base.Module, int32, int32) int32)(m, s, t)
	a = m.M
	A = ij
aV:
	if A != 0 {
		goto aW
	}
	X = aH
	Y = s
	Z = 0
	aa = h
	ab = t
	goto h
aK:
	f7 = m.Env.PyObject_GetAttr(m, v, cO)
	a = m.M
	k = f7
	goto aL
o:
	X = bC
	Y = 0
	Z = bD
	aa = bE
	ab = ag
	goto h
A:
	bC = 39
	bD = 0
	bE = et
	goto o
H:
	if 1073741823 < bh {
		aM = aJ
		h = aK
		ah = aL
		goto n
	}
	cY = bh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cY
	if cY != 0 {
		aM = aJ
		h = aK
		ah = aL
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	aM = aJ
	h = aK
	ah = aL
	goto n
aN:
	aI = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if aI != 0 {
		goto aX
	}
	cW = 0
	X = 39
	Y = k
	Z = cW
	aa = cW
	ab = ag
	goto h
aO:
	cU = cT + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = cU
	cV = 0
	bh = cU
	aJ = cV
	aK = k
	aL = cV
	goto H
aX:
	ga = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(ga)+112))
	if cX == 0 {
		X = 39
		Y = k
		Z = 0
		aa = aI
		ab = ag
		goto h
	}
	gb = *(*int32)(unsafe.Add(a, uint32(k)))
	bh = gb
	aJ = -1
	aK = aI
	aL = cX
	goto H
aY:
	bC = aH
	bD = 0
	bE = h
	goto o
i:
	c5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c5 {
		goto I
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c6
	if c6 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	c7 = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[147])))
	gi = m.G5
	*(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[147]))) = gi
	c8 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < c8 {
		goto J
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = c9
	if c9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
J:
	da = 0
	db = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[126])))
	gk = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[151])))
	gl = m.Env.PyDict_SetItem(m, gj, gk, j)
	a = m.M
	if da <= gl {
		goto aZ
	}
	ar = 38
	as = j
	at = da
	goto g
aQ:
	c3 = m.T0[ah].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if c3 != 0 {
		ec = c3
		ed = H
		goto aS
	}
	c4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c4 == 0 {
		goto i
	}
	gf = m.G22
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = Fn5919(m, c4, gg)
	a = m.M
	if gh == 0 {
		et = h
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
C:
	*(*int32)(unsafe.Add(a, uint32(bk))) = c2 + 1
	bl = bk
	goto D
aR:
	if cZ <= H {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(h+16+H<<2)))
	c1 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < c1 {
		bl = bj
		goto D
	}
	c2 = c1
	bk = bj
	goto C
aZ:
	dc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dc {
		goto K
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dd
	if dd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	bn = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gp
	V = Fn5920(m, b+48)
	a = m.M
	if V == 0 {
		d = 1
		c = b
		e = 41
		goto a
	}
	de = 0
	df = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[126])))
	gr = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[155])))
	gs = m.Env.PyDict_SetItem(m, gq, gr, V)
	a = m.M
	if !(de <= gs) {
		ar = 41
		as = V
		at = de
		goto g
	}
	dg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dg {
		goto L
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dh
	if dh != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
L:
	bo = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[126])))
	gu = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[156])))
	gv = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[140])))
	gw = m.Env.PyDict_SetItem(m, gt, gu, gv)
	a = m.M
	if !(0 <= gw) {
		d = 1
		c = b
		e = 46
		goto a
	}
	bp = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[126])))
	gy = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[157])))
	gz = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[141])))
	gA = m.Env.PyDict_SetItem(m, gx, gy, gz)
	a = m.M
	if !(0 <= gA) {
		d = 1
		c = b
		e = 47
		goto a
	}
	bq = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[126])))
	gC = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[158])))
	gD = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[142])))
	gE = m.Env.PyDict_SetItem(m, gB, gC, gD)
	a = m.M
	if !(0 <= gE) {
		d = 1
		c = b
		e = 48
		goto a
	}
	ai = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[159])))
	gG = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[160])))
	gH = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[126])))
	gI = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[161])))
	I = Fn5921(m, ai+706736, gF, gG, gH, gI)
	a = m.M
	if I == 0 {
		d = 1
		c = b
		e = 50
		goto a
	}
	gJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	di = 0
	dj = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[126])))
	gL = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[159])))
	gM = m.Env.PyDict_SetItem(m, gK, gL, I)
	a = m.M
	if !(di <= gM) {
		ar = 50
		as = I
		at = di
		goto g
	}
	dk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dk {
		goto M
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dl
	if dl != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
M:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		d = 1
		c = b
		e = 77
		goto a
	}
	dm = 0
	dn = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[162])))
	gO = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[139])))
	gP = m.Env.PyDict_SetItem(m, w, gN, gO)
	a = m.M
	if gP < dm {
		goto N
	}
	aj = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[163])))
	gR = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[160])))
	gS = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[126])))
	gT = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[164])))
	l = Fn5921(m, aj+706752, gQ, gR, gS, gT)
	a = m.M
	if l == 0 {
		goto N
	}
	gU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, l)
	a = m.M
	gV = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = br
	do = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < do {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = do + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(l)+68)) = w
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ak {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ak + 1
	if ak == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	dp = 0
	dq = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[126])))
	gX = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[163])))
	gY = m.Env.PyDict_SetItem(m, gW, gX, l)
	a = m.M
	if dp <= gY {
		goto a1
	}
	p = 77
	q = dp
	r = l
d:
	eb = 0
	aU = p
	aV = eb
	aW = q
	aX = r
	aY = eb
	goto aH
N:
	B = 77
	C = dm
	D = w
	E = 0
	goto f
a1:
	dr = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dr {
		goto O
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ds
	if ds != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	al = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[152])))
	g0 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[160])))
	g1 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[126])))
	g2 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[166])))
	x = Fn5921(m, al+706768, gZ, g0, g1, g2)
	a = m.M
	if x == 0 {
		d = 1
		c = b
		e = 83
		goto a
	}
	g3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	g4 = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(x)+64)) = bs
	dt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dt {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = dt + 1
a2:
	bt = 0
	du = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[126])))
	g6 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[152])))
	g7 = m.Env.PyDict_SetItem(m, g5, g6, x)
	a = m.M
	if !(bt <= g7) {
		p = 83
		q = bt
		r = x
		goto d
	}
	dv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dv {
		goto P
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dw
	if dw != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
P:
	bu = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[153])))
	g9 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[160])))
	ha = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[168])))
	f = Fn5922(m, g8, g9, ha)
	a = m.M
	if f == 0 {
		d = 1
		c = b
		e = 104
		goto a
	}
	am = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[169])))
	hc = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[160])))
	hd = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[126])))
	he = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[170])))
	y = Fn5921(m, am+706784, hb, hc, hd, he)
	a = m.M
	if y == 0 {
		p = 109
		q = bt
		r = f
		goto d
	}
	hf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y)
	a = m.M
	hg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hh = m.G9
	hi = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[171])))
	if hg != hh {
		goto a3
	}
	hj = m.Env.PyDict_SetItem(m, f, dx, y)
	a = m.M
	dy = hj
a4:
	dz = 0
	if dz <= dy {
		goto a5
	}
	B = 109
	C = dz
	D = y
	E = f
	goto f
a3:
	hk = m.Env.PyObject_SetItem(m, f, dx, y)
	a = m.M
	dy = hk
	goto a4
a5:
	dA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dA {
		goto Q
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dB
	if dB != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Q:
	an = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[172])))
	hm = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[160])))
	hn = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[126])))
	ho = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[173])))
	n = Fn5921(m, an+706800, hl, hm, hn, ho)
	a = m.M
	if n == 0 {
		p = 112
		q = 0
		r = f
		goto d
	}
	hp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, n)
	a = m.M
	hq = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = bv
	dC = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dC {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = dC + 1
a6:
	hr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hs = m.G9
	ht = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[175])))
	if hr != hs {
		goto a7
	}
	hu = m.Env.PyDict_SetItem(m, f, dD, n)
	a = m.M
	dE = hu
a8:
	dF = 0
	if dF <= dE {
		goto a9
	}
	B = 112
	C = dF
	D = n
	E = f
	goto f
a7:
	hv = m.Env.PyObject_SetItem(m, f, dD, n)
	a = m.M
	dE = hv
	goto a8
a9:
	dG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dG {
		goto R
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dH
	if dH != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	dI = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[153])))
	hx = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[129])))
	J = Fn5923(m, hw, hx, f)
	a = m.M
	if J == 0 {
		p = 104
		q = 0
		r = f
		goto d
	}
	hy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	dJ = 0
	dK = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[126])))
	hA = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[153])))
	hB = m.Env.PyDict_SetItem(m, hz, hA, J)
	a = m.M
	if !(dJ <= hB) {
		B = 104
		C = dJ
		D = J
		E = f
		goto f
	}
	dL = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dL {
		goto S
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dM
	if dM != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
S:
	dN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dN {
		goto T
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dO
	if dO != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
T:
	bw = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[154])))
	hD = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[160])))
	hE = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[176])))
	g = Fn5922(m, hC, hD, hE)
	a = m.M
	if g == 0 {
		d = 1
		c = b
		e = 125
		goto a
	}
	ao = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[177])))
	hG = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[160])))
	hH = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[126])))
	hI = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[178])))
	z = Fn5921(m, ao+706816, hF, hG, hH, hI)
	a = m.M
	if z == 0 {
		p = 132
		q = 0
		r = g
		goto d
	}
	hJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	hK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hL = m.G9
	hM = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[171])))
	if hK != hL {
		goto ba
	}
	hN = m.Env.PyDict_SetItem(m, g, dP, z)
	a = m.M
	dQ = hN
bb:
	dR = 0
	if dR <= dQ {
		goto bc
	}
	B = 132
	C = dR
	D = z
	E = g
	goto f
ba:
	hO = m.Env.PyObject_SetItem(m, g, dP, z)
	a = m.M
	dQ = hO
	goto bb
bc:
	dS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dS {
		goto U
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dT
	if dT != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
U:
	ap = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[179])))
	hQ = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[160])))
	hR = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[126])))
	hS = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[180])))
	o = Fn5921(m, ap+706832, hP, hQ, hR, hS)
	a = m.M
	if o == 0 {
		p = 135
		q = 0
		r = g
		goto d
	}
	hT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, o)
	a = m.M
	hU = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(o)+64)) = bx
	dU = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dU {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dU + 1
bd:
	hV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hW = m.G9
	hX = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[175])))
	if hV != hW {
		goto be
	}
	hY = m.Env.PyDict_SetItem(m, g, dV, o)
	a = m.M
	dW = hY
bf:
	dX = 0
	if dX <= dW {
		goto bg
	}
	B = 135
	C = dX
	D = o
	E = g
	goto f
be:
	hZ = m.Env.PyObject_SetItem(m, g, dV, o)
	a = m.M
	dW = hZ
	goto bf
bg:
	dY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dY {
		goto V
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dZ
	if dZ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	d0 = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[154])))
	h1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[129])))
	K = Fn5923(m, h0, h1, g)
	a = m.M
	if K == 0 {
		p = 125
		q = 0
		r = g
		goto d
	}
	h2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	d1 = 0
	d2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[126])))
	h4 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[154])))
	h5 = m.Env.PyDict_SetItem(m, h3, h4, K)
	a = m.M
	if !(d1 <= h5) {
		B = 125
		C = d1
		D = K
		E = g
		goto f
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d3 {
		goto W
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = d4
	if d4 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
W:
	d5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d5 {
		goto X
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d6
	if d6 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
X:
	W = m.Env.PyDict_New(m)
	a = m.M
	if W == 0 {
		goto b
	}
	d7 = 0
	d8 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[126])))
	h7 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[182])))
	h8 = m.Env.PyDict_SetItem(m, h6, h7, W)
	a = m.M
	if !(d7 <= h8) {
		p = 1
		q = d7
		r = W
		goto d
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d9 {
		u = b
		goto c
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ea
	if ea != 0 {
		u = b
		goto c
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	u = b
	goto c
Y:
	goto aY
aT:
	ej = m.Env.PyErr_Occurred(m)
	a = m.M
	if ej == 0 {
		goto bh
	}
	ib = m.G11
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	id = m.Env.PyErr_GivenExceptionMatches(m, ej, ic)
	a = m.M
	if id == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	ek = Fn5924(m, bz)
	a = m.M
	if ek == 0 {
		goto Y
	}
	s = ek
	goto F
G:
	ik = m.Env.PyObject_GetAttr(m, s, t)
	a = m.M
	A = ik
	goto aV
aW:
	en = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < en {
		goto Z
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eo
	if eo != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Z:
	ep = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ep {
		goto aa
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eq
	if eq != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aa:
	il = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if il <= bA {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bA + 1
	im = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(im+bA<<2))) = A
	aN = 0
q:
	if aN == 0 {
		H = ed
		goto aP
	}
	bC = aH
	bD = A
	bE = h
	goto o
bi:
	bB = m.Env.PyList_Append(m, j, A)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < er {
		aN = bB
		goto q
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = es
	if es != 0 {
		aN = bB
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	aN = bB
	goto q
af:
	iv = m.Env.PyErr_Occurred(m)
	a = m.M
	if iv != 0 {
		u = c
		goto c
	}
	iw = m.G1
	ix = m.G3
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	m.Env.PyErr_SetString(m, iy, iw+37750)
	a = m.M
	u = c
	goto c
ah:
	eU = 0
	goto ai
}
func Fn8277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ce, fR, b, fS, bx, by, cf, bz, fT, fU, D, aX, fV, fW, fX, aY int32
	var cg, h, ch, ci, fY, bA, fZ, ag, cj, aZ, f0, f1, f2, ck, cl, cm int32
	var f3, f4, f5, cn, p, f6, f7, bB, bC, co, cp, cq, cr, N, ah, cs int32
	var ct, cu, c, cv, cw, cx, cy, f8, f9, ga, gb, cz, cA, cB, cC, E int32
	var cD, gc, bD, gd, ai, cE, cF, ge, gf, gg, cG, F, cH, cI, cJ, cK int32
	var cL, cM, cN, d, g, gh, gi, gj, gk, cO, cP, bE, G, cQ, gl, bF int32
	var gm, aj, cR, cS, gn, gp, gq, cT, H, cU, cV, cW, cX, cY, cZ, c0 int32
	var gr, bG, gs, ak, c1, c2, gt, gu, gv, c3, q, gw, gx, bH, bI, c4 int32
	var c5, c6, c7, al, c8, O, c9, i, da, db, dc, dd, de, gy, gz, df int32
	var dg, a0, dh, gA, di, bJ, dj, dk, am, gB, gC, gD, gE, bK, dl, dm int32
	var dn, gF, gG, gH, a1, do, bL, dp, bM, dq, dr, an, ao, ds, dt, k int32
	var du, dv, gI, bN, I, ap, dw, gJ, gK, dx, dy, dz, dA, dB, e, f int32
	var dC, dD, dE, dF, gL, gM, dG, a2, dH, gN, gO, gP, gQ, a3, dI, dJ int32
	var gR, gS, gT, gU, dK, P, dL, gV, bO, gW, aq, dM, dN, gX, gY, gZ int32
	var dO, Q, dP, dQ, dR, dS, g0, g1, y, g2, dT, g3, dU, g4, g5, l int32
	var bP, dV, dW, g6, J, dX, bQ, g7, g8, ar, dY, g9, ha, z, dZ, d0 int32
	var d1, d2, d3, d4, hb, hc, d5, hd, he, hf, hg, hh, hi, bR, bS, d6 int32
	var d7, d8, d9, bT, ea, as, eb, at, ec, ed, ee, ef, a4, eg, eh, ei int32
	var a5, ej, ek, el, em, j, en, hj, eo, hk, hl, hm, hn, au, bU, ep int32
	var eq, ho, er, hp, hq, hr, hs, ht, es, hu, et, hv, av, eu, hw, ev int32
	var a6, ew, ex, ey, hx, bV, hy, aw, ez, eA, hz, hA, hB, eB, n, hC int32
	var hD, eC, a7, eD, hE, eE, hF, hG, hH, bW, a8, eF, eG, eH, eI, eJ int32
	var eK, eL, hI, hJ, hK, hL, hM, hN, hO, a9, eM, eN, eO, eP, eQ, eR int32
	var hP, eS, eT, hQ, hR, hS, ba, bb, bc, r, eU, eV, hT, bX, hU, ax int32
	var eW, eX, hV, hW, hX, eY, s, hY, eZ, hZ, e0, h0, h1, o, bd, e1 int32
	var e2, h2, R, e3, h3, h4, e4, A, e5, e6, e7, h5, h6, e8, h7, h8 int32
	var h9, ia, e9, fa, fb, fc, fd, fe, ff, ib, ic, bY, bZ, fg, fh, fi int32
	var fj, S, ay, fk, fl, az, fm, fn, fo, fp, fq, fr, be, fs, ft, fu int32
	var B, fv, fw, b0, bf, bg, bh, bi, bj, bk, b1, b2, b3, b4, aA, b5 int32
	var b6, fx, fy, b7, b8, b9, ca, cb, cc, cd, aB, aC, aD, aE, aF, aG int32
	var aH, fz, fA, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, fB int32
	var fC, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, fD, fE, bl int32
	var bm, bn, bo, bp, K, fF, fG, t, u, v, w, x, fH, bq, br, bs int32
	var aU, af, fI, fJ, fK, fL, bt, bu, bv, fM, fN, L, C, bw, fO, fP int32
	var fQ, aV, aW int32
	var id int64
	_, _, _, _, _, _, _, _ = fX, f2, gE, gH, hg, hM, hS, ia
	ce = 0
	fR = m.G0
	b = fR - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ce
	fS = m.G1
	id = *(*int64)(unsafe.Add(a, uint32(fS)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = id
	if l3 == ce {
		goto G
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bx < 0 {
		goto d
	}
	if bx == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto aR
	default:
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aZ + 5034
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aZ + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aZ + 98896
	f0 = m.G10
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = m.Env.PyErr_Format(m, f1, aZ+98279, b+96)
	a = m.M
d:
	fQ = m.G1
	Fn7966(m, fQ+5007, 1369, fQ+1698)
	a = m.M
	aV = 0
	aW = b
g:
	m.G0 = aW + 160
	return aV
h:
	bw = *(*int32)(unsafe.Add(a, uint32(C)+148))
	if bw == 0 {
		aV = L
		aW = C
		goto g
	}
	fO = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fO {
		aV = L
		aW = C
		goto g
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fP
	if fP != 0 {
		aV = L
		aW = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	aV = L
	aW = C
	goto g
I:
	fM = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fM {
		L = bu
		C = bv
		goto h
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fN
	if fN != 0 {
		L = bu
		C = bv
		goto h
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	L = bu
	C = bv
	goto h
r:
	fI = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fI {
		goto J
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fJ
	if fJ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
J:
	if af == 0 {
		goto s
	}
	fK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fK {
		goto s
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fL
	if fL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
s:
	if bq == 0 {
		L = br
		C = bs
		goto h
	}
	bt = bq
	bu = br
	bv = bs
	goto I
a:
	fH = m.G1
	Fn7966(m, fH+5007, x, fH+1698)
	a = m.M
	bq = t
	br = 0
	bs = u
	aU = v
	af = w
	goto r
i:
	if K == 0 {
		goto t
	}
	fF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fF {
		goto t
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fG
	if fG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
t:
	t = bl
	u = bm
	v = bn
	w = bo
	x = bp
	goto a
j:
	fD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fD {
		bl = Y
		bm = aa
		bn = ab
		bo = ac
		bp = ad
		K = ae
		goto i
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fE
	if fE != 0 {
		bl = Y
		bm = aa
		bn = ab
		bo = ac
		bp = ad
		K = ae
		goto i
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	bl = Y
	bm = aa
	bn = ab
	bo = ac
	bp = ad
	K = ae
	goto i
e:
	if U == 0 {
		bl = T
		bm = b
		bn = c
		bo = V
		bp = W
		K = X
		goto i
	}
	Y = T
	Z = U
	aa = b
	ab = c
	ac = V
	ad = W
	ae = X
	goto j
u:
	fB = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fB {
		T = aO
		U = aP
		V = aQ
		W = aS
		X = aT
		goto e
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fC
	if fC != 0 {
		T = aO
		U = aP
		V = aQ
		W = aS
		X = aT
		goto e
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	T = aO
	U = aP
	V = aQ
	W = aS
	X = aT
	goto e
k:
	if aL == 0 {
		T = aI
		U = aJ
		V = aK
		W = aM
		X = aN
		goto e
	}
	aO = aI
	aP = aJ
	aQ = aK
	aR = aL
	aS = aM
	aT = aN
	goto u
v:
	fz = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fz {
		aI = aB
		aJ = aC
		aK = aE
		aL = aF
		aM = aG
		aN = aH
		goto k
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fA
	if fA != 0 {
		aI = aB
		aJ = aC
		aK = aE
		aL = aF
		aM = aG
		aN = aH
		goto k
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	aI = aB
	aJ = aC
	aK = aE
	aL = aF
	aM = aG
	aN = aH
	goto k
K:
	if b9 == 0 {
		aI = b7
		aJ = b8
		aK = ca
		aL = cb
		aM = cc
		aN = cd
		goto k
	}
	aB = b7
	aC = b8
	aD = b9
	aE = ca
	aF = cb
	aG = cc
	aH = cd
	goto v
w:
	fx = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fx {
		goto L
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fy
	if fy != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
L:
	b7 = b1
	b8 = 0
	b9 = b2
	ca = b3
	cb = b4
	cc = b5
	cd = b6
	goto K
l:
	b1 = bf
	b2 = bg
	b3 = bh
	b4 = bi
	aA = bj
	b5 = bk
	b6 = 0
	goto w
M:
	b0 = 0
	bf = h
	bg = b0
	bh = b0
	bi = b0
	bj = E
	bk = 1374
	goto l
c:
	fv = m.G1
	Fn7966(m, fv+5007, B, fv+1698)
	a = m.M
	fw = 0
	bq = h
	br = fw
	bs = b
	aU = c
	af = fw
	goto r
N:
	if cB == 0 {
		goto O
	}
	cC = 0
	E = Fn8133(m, h, cC, cC)
	a = m.M
	if E != 0 {
		goto aT
	}
	B = 1374
	goto c
x:
	cA = m.G1
	Fn7966(m, cA+5007, 1373, cA+1698)
	a = m.M
	bt = h
	bu = 0
	bv = b
	goto I
y:
	f6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f7 = m.G43
	if f6 == f7 {
		goto aU
	}
	N = 0
	ah = p
	cs = b + 156
	ct = -2147483648
aV:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = N
	c = Fn7958(m, ah, cs, ct)
	a = m.M
	if N == cu {
		goto z
	}
	cv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cv {
		goto z
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cw
	if cw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
z:
	cx = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cx {
		goto P
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cy
	if cy != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
P:
	if c == 0 {
		goto x
	}
	f8 = m.G31
	if h == f8 {
		goto Q
	}
	f9 = m.G30
	if h == f9 {
		goto Q
	}
	ga = m.G5
	if h != ga {
		goto aW
	}
Q:
	gb = m.G31
	cB = base.B2i32(h == gb)
	goto N
aX:
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		goto aY
	}
	f3 = m.G11
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = m.Env.PyErr_GivenExceptionMatches(m, cm, f4)
	a = m.M
	if f5 == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	cn = Fn7969(m, bA)
	a = m.M
	if cn == 0 {
		goto x
	}
	p = cn
	goto y
aZ:
	if D == 0 {
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ck {
		goto d
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cl
	if cl != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto d
A:
	ch = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ch {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ch + 1
a0:
	ci = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[184])))
	bA = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[185])))
	fZ = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, fY, bA, fZ)
	a = m.M
	if ag == 0 {
		goto aX
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cj {
		p = ag
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cj + 1
	p = ag
	goto y
G:
	if l2 != 1 {
		goto aS
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	cg = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cg {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cg + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aY
	h = aY
	goto A
H:
	bz = 0
	fT = m.G1
	fU = Fn8112(m, l3, l1+l2<<2, b+152, bz, b+148, l2, bx, fT+5034, bz)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if fU < bz {
		goto aZ
	}
	if l2 != 0 {
		h = D
		goto A
	}
	if D != 0 {
		h = D
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aX + 5034
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aX + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aX + 98896
	fV = m.G10
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_Format(m, fW, aX+98279, b+128)
	a = m.M
	goto d
aR:
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	cf = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cf {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cf + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = by
	goto H
aU:
	bB = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(p)+12))
	co = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < co {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = co + 1
a3:
	cp = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cp {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cp + 1
a4:
	cq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cq {
		goto R
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cr
	if cr != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
R:
	N = bC
	ah = bB
	cs = b + 152
	ct = 1
	goto aV
aW:
	cz = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= cz {
		cB = cz
		goto N
	}
	B = 1374
	goto c
S:
	ib = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ic = m.G43
	if ib == ic {
		goto a5
	}
	S = 0
	ay = o
	fk = b + 156
	fl = -2147483647
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = S
	az = Fn7958(m, ay, fk, fl)
	a = m.M
	if S == 0 {
		goto B
	}
	fm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fm {
		goto B
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fn
	if fn != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
B:
	fo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fo {
		goto T
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fp
	if fp != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
T:
	fq = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fq {
		goto U
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fr
	if fr != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
U:
	be = 1375
	if az == 0 {
		B = be
		goto c
	}
	fs = 0
	Fn8001(m, az, fs, fs)
	a = m.M
	ft = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ft {
		B = be
		goto c
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fu
	if fu != 0 {
		B = be
		goto c
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	B = be
	goto c
V:
	b7 = fa
	b8 = fb
	b9 = fc
	ca = fd
	cb = fe
	cc = ff
	cd = 0
	goto K
O:
	eV = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[184])))
	bX = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[186])))
	hU = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, hT, bX, hU)
	a = m.M
	if ax == 0 {
		goto a7
	}
	eW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eW {
		s = ax
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = eW + 1
	s = ax
W:
	hY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[187])))
	hZ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(hZ)+72))
	if e0 == 0 {
		goto a8
	}
	h0 = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, s, eZ)
	a = m.M
	o = h0
a9:
	if o != 0 {
		goto ba
	}
	bd = 0
	aB = h
	aC = bd
	aD = s
	aE = bd
	aF = bd
	aG = 1375
	aH = bd
	goto v
aT:
	cD = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[184])))
	bD = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[188])))
	gd = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, gc, bD, gd)
	a = m.M
	if ai == 0 {
		goto bb
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cE {
		F = ai
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cE + 1
	F = ai
X:
	cH = 0
	cI = m.Env.PySequence_Contains(m, F, E)
	a = m.M
	if cH <= cI {
		goto bc
	}
	bf = h
	bg = 0
	bh = cH
	bi = F
	bj = E
	bk = 1374
	goto l
bb:
	cF = m.Env.PyErr_Occurred(m)
	a = m.M
	if cF == 0 {
		goto bd
	}
	ge = m.G11
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = m.Env.PyErr_GivenExceptionMatches(m, cF, gf)
	a = m.M
	if gg == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bd:
	cG = Fn7969(m, bD)
	a = m.M
	if cG == 0 {
		goto M
	}
	F = cG
	goto X
bc:
	cJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cJ {
		goto Y
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cK
	if cK != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Y:
	cL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cL {
		goto Z
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cM
	if cM != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Z:
	if cI == 1 {
		goto O
	}
	cN = b + 156
	d = h
	g = 0
f:
	gh = m.G31
	if d == gh {
		goto aa
	}
	gi = m.G30
	if d == gi {
		goto aa
	}
	gj = m.G5
	if d != gj {
		goto be
	}
aa:
	gk = m.G31
	cP = base.B2i32(d == gk)
bf:
	if cP == 0 {
		goto ab
	}
	bE = 0
	G = Fn8133(m, d, bE, bE)
	a = m.M
	if G == bE {
		goto ac
	}
	cQ = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[184])))
	bF = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[188])))
	gm = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, gl, bF, gm)
	a = m.M
	if aj == 0 {
		goto bg
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cR {
		H = aj
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cR + 1
	H = aj
ad:
	cU = 0
	cV = m.Env.PySequence_Contains(m, H, G)
	a = m.M
	if cU <= cV {
		goto bh
	}
	aO = d
	aP = H
	aQ = g
	aR = G
	aS = 1377
	aT = cU
	goto u
ae:
	eU = 0
	aO = d
	aP = eU
	aQ = g
	aR = G
	aS = 1377
	aT = eU
	goto u
b:
	t = d
	u = b
	v = c
	w = g
	x = r
	goto a
C:
	r = 1378
	goto b
m:
	Y = d
	Z = ba
	aa = b
	ab = c
	ac = g
	ad = bb
	ae = bc
	goto j
af:
	eQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eQ {
		goto ag
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eR
	if eR != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ag:
	hP = Fn8220(m)
	a = m.M
	if hP != 0 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eP
	eS = m.G1
	if I != 0 {
		goto bj
	}
	eT = 24710
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eS + eT
	hQ = m.G25
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = m.Env.PyErr_Format(m, hR, eS+49421, b+80)
	a = m.M
bi:
	fa = d
	fb = 0
	fc = I
	fd = g
	fe = 0
	ff = 1378
	goto V
ah:
	Y = e
	Z = n
	aa = b
	ab = c
	ac = f
	ad = 1381
	ae = eO
	goto j
bl:
	t = e
	u = b
	v = c
	w = f
	x = 1382
	goto a
ai:
	if el == 0 {
		d = e
		g = f
		goto f
	}
	em = 0
	j = Fn8133(m, e, em, em)
	a = m.M
	if j != 0 {
		goto bm
	}
	t = e
	u = b
	v = c
	w = f
	x = 1380
	goto a
ab:
	P = Fn8133(m, c, -1, 1)
	a = m.M
	if P != 0 {
		goto bn
	}
	r = 1383
	goto b
bg:
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == 0 {
		goto bo
	}
	gn = m.G11
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = m.Env.PyErr_GivenExceptionMatches(m, cS, gp)
	a = m.M
	if gq == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	cT = Fn7969(m, bF)
	a = m.M
	if cT == 0 {
		goto ae
	}
	H = cT
	goto ad
ac:
	r = 1377
	goto b
be:
	cO = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if cO < 0 {
		goto ac
	}
	cP = cO
	goto bf
bh:
	cW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cW {
		goto aj
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cX
	if cX != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aj:
	cY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cY {
		goto ak
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cZ
	if cZ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ak:
	if cV != 0 {
		goto ab
	}
	c0 = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[184])))
	bG = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[189])))
	gs = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, gr, bG, gs)
	a = m.M
	if ak == 0 {
		goto bp
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c1 {
		q = ak
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = c1 + 1
	q = ak
al:
	gw = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gx = m.G43
	if gw == gx {
		goto bq
	}
	al = q
	c8 = -2147483647
	O = 0
	c9 = cN
br:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = O
	i = Fn7958(m, al, c9, c8)
	a = m.M
	if O == 0 {
		goto D
	}
	da = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < da {
		goto D
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = db
	if db != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
D:
	dc = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dc {
		goto am
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dd
	if dd != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
am:
	if i == 0 {
		goto C
	}
	de = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gy = m.G21
	if de == gy {
		goto bs
	}
	gz = m.G20
	if de != gz {
		goto bt
	}
	df = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if df != 2 {
		am = df
		goto an
	}
	dg = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dh {
		di = dg
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dh + 1
	gA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	di = gA
bu:
	bJ = *(*int32)(unsafe.Add(a, uint32(di)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if dj <= 1073741823 {
		bM = bJ
		dq = a0
		dr = dj
		goto ao
	}
	an = bJ
	ao = a0
ap:
	ds = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ds {
		e = an
		f = ao
		goto n
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dt
	if dt == 0 {
		dz = an
		dA = i
		dB = ao
		goto aq
	}
	e = an
	f = ao
n:
	if g == 0 {
		goto E
	}
	dC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dC {
		goto E
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dD
	if dD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	dE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dE {
		goto ar
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dF
	if dF != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ar:
	gL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gM = m.G20
	if gL != gM {
		goto bv
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dG <= a2 {
		goto as
	}
	if a2 <= dG>>1 {
		goto as
	}
	dH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dH {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dH + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a2 + 1
	gN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gN+a2<<2))) = f
o:
	gR = m.G31
	if e == gR {
		goto at
	}
	gS = m.G30
	if e == gS {
		goto at
	}
	gT = m.G5
	if e != gT {
		goto bx
	}
at:
	gU = m.G31
	el = base.B2i32(e == gU)
	goto ai
bp:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto by
	}
	gt = m.G11
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = m.Env.PyErr_GivenExceptionMatches(m, c2, gu)
	a = m.M
	if gv == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	c3 = Fn7969(m, bG)
	a = m.M
	if c3 == 0 {
		goto C
	}
	q = c3
	goto al
bq:
	bH = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(q)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < c4 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = c4 + 1
bz:
	c5 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < c5 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = c5 + 1
bA:
	c6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c6 {
		goto au
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c7
	if c7 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
au:
	al = bH
	c8 = 2
	O = bI
	c9 = b + 152
	goto br
aq:
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
	e = dz
	f = dB
	goto n
bB:
	du = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < du {
		goto av
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dv
	if dv != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
av:
	gI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(gI)+112))
	I = m.T0[bN].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if I != 0 {
		goto bC
	}
	eP = 0
	goto af
aw:
	ba = i
	bb = 1378
	bc = 0
	goto m
bt:
	k = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if k != 0 {
		goto bB
	}
	goto aw
ao:
	*(*int32)(unsafe.Add(a, uint32(bM))) = dr + 1
	an = bM
	ao = dq
	goto ap
bD:
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	do = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < do {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = do + 1
bE:
	bL = *(*int32)(unsafe.Add(a, uint32(i)+20))
	dp = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741824 <= dp {
		an = bL
		ao = a1
		goto ap
	}
	bM = bL
	dq = a1
	dr = dp
	goto ao
an:
	if am < 3 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	gB = m.G1
	gC = m.G25
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_Format(m, gD, gB+98363, b+48)
	a = m.M
	goto aw
bs:
	dk = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dk == 2 {
		goto bD
	}
	am = dk
	goto an
bF:
	bK = 0
	dl = 1378
	if am < bK {
		ba = i
		bb = dl
		bc = bK
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	dm = m.G1
	if am == 1 {
		goto bG
	}
	dn = 24710
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dm + dn
	gF = m.G25
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = m.Env.PyErr_Format(m, gG, dm+49421, b+64)
	a = m.M
	ba = i
	bb = dl
	bc = bK
	goto m
bG:
	dn = 98896
	goto bH
bC:
	ap = m.T0[bN].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if ap == 0 {
		eP = 1
		goto af
	}
	dw = 0
	gJ = m.T0[bN].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	gK = Fn8223(m, gJ, 2)
	a = m.M
	if !(dw <= gK) {
		b1 = d
		b2 = I
		b3 = g
		b4 = ap
		aA = k
		b5 = 1378
		b6 = dw
		goto w
	}
	dx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dx {
		e = ap
		f = I
		goto n
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dy
	if dy != 0 {
		e = ap
		f = I
		goto n
	}
	dz = ap
	dA = k
	dB = I
	goto aq
bv:
	gP = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	a3 = m.Env.PyObject_VectorcallMethod(m, gQ, b+152, int32(-2147483646), int32(0))
	a = m.M
	if a3 != 0 {
		goto bI
	}
	t = e
	u = b
	v = c
	w = f
	x = 1379
	goto a
as:
	gO = m.Env.PyList_Append(m, c, f)
	a = m.M
	if 0 <= gO {
		goto o
	}
	t = e
	u = b
	v = c
	w = f
	x = 1379
	goto a
bI:
	dI = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dI {
		goto o
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = dJ
	if dJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	goto o
bx:
	dK = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= dK {
		el = dK
		goto ai
	}
	t = e
	u = b
	v = c
	w = f
	x = 1380
	goto a
bn:
	dL = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[184])))
	bO = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[191])))
	gW = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, gV, bO, gW)
	a = m.M
	if aq == 0 {
		goto bJ
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dM {
		Q = aq
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dM + 1
	Q = aq
ax:
	dP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dP {
		goto ay
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dQ
	if dQ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ay:
	dR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dR {
		goto az
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dS
	if dS != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
az:
	if P != Q {
		goto bK
	}
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[186])))
	y = Fn7955(m, g1)
	a = m.M
	if y != 0 {
		goto bL
	}
	r = 1384
	goto b
aA:
	ba = P
	bb = 1383
	bc = 0
	goto m
bJ:
	dN = m.Env.PyErr_Occurred(m)
	a = m.M
	if dN == 0 {
		goto bM
	}
	gX = m.G11
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_GivenExceptionMatches(m, dN, gY)
	a = m.M
	if gZ == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bM:
	dO = Fn7969(m, bO)
	a = m.M
	if dO == 0 {
		goto aA
	}
	Q = dO
	goto ax
bK:
	a5 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if a5 != 0 {
		goto bN
	}
	r = 1386
	goto b
bL:
	g2 = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[187])))
	g3 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(g3)+72))
	if dU == 0 {
		goto bO
	}
	g4 = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, y, dT)
	a = m.M
	l = g4
bP:
	if l != 0 {
		goto bQ
	}
	bP = 0
	aB = d
	aC = bP
	aD = y
	aE = g
	aF = bP
	aG = 1384
	aH = bP
	goto v
bO:
	g5 = m.Env.PyObject_GetAttr(m, y, dT)
	a = m.M
	l = g5
	goto bP
bQ:
	dV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dV {
		goto aB
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dW
	if dW != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aB:
	g6 = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[192])))
	dX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dX {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = dX + 1
bR:
	bQ = 1385
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[193])))
	ar = m.Env.PyNumber_Add(m, g8, d)
	a = m.M
	if ar == 0 {
		dY = 0
		b1 = d
		b2 = dY
		b3 = g
		b4 = dY
		aA = l
		b5 = bQ
		b6 = J
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ar
	g9 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = J
	z = m.Env.PyObject_VectorcallMethod(m, ha, b+152, int32(-2147483646), int32(0))
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dZ {
		goto aC
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = d0
	if d0 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aC:
	d1 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < d1 {
		goto aD
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = d2
	if d2 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aD:
	d3 = 0
	if z == 0 {
		bf = d
		bg = 0
		bh = g
		bi = d3
		bj = l
		bk = bQ
		goto l
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	hb = m.G17
	if d4 == hb {
		goto bS
	}
	hc = m.G5
	if z != hc {
		d5 = m.G1
		hd = *(*int32)(unsafe.Add(a, uint32(d4)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = d5 + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = hd
		he = m.G10
		hf = *(*int32)(unsafe.Add(a, uint32(he)))
		hg = m.Env.PyErr_Format(m, hf, d5+24481, b+16)
		a = m.M
		bf = d
		bg = z
		bh = g
		bi = d3
		bj = l
		bk = bQ
		goto l
	}
bS:
	hh = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hi = m.G43
	if hh == hi {
		goto bT
	}
	bT = 0
	ea = -2147483647
	as = l
	eb = cN
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = z
	at = Fn7958(m, as, eb, ea)
	a = m.M
	Fn7932(m, bT)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ec {
		goto aE
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ed
	if ed != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aE:
	ee = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ee {
		goto aF
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ef
	if ef != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aF:
	a4 = 1384
	if at == 0 {
		r = a4
		goto b
	}
	eg = 0
	Fn8001(m, at, eg, eg)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eh {
		r = a4
		goto b
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ei
	if ei != 0 {
		r = a4
		goto b
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	r = a4
	goto b
bT:
	bR = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(l)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < d6 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = d6 + 1
bV:
	d7 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < d7 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = d7 + 1
bW:
	d8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d8 {
		goto aG
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d9
	if d9 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aG:
	bT = bS
	ea = 2
	as = bR
	eb = b + 152
	goto bU
bN:
	ej = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ej {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ej + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(a5)+16)) = c
	ek = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ek {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ek + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(a5)+20)) = d
	bq = d
	br = a5
	bs = b
	aU = c
	af = g
	goto r
bm:
	en = 1
	hj = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[193])))
	if j == eo {
		a6 = en
		goto F
	}
	hk = m.G5
	if j == hk {
		goto aH
	}
	hl = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hm = m.G17
	if hl != hm {
		goto bZ
	}
	hn = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if hn != 1 {
		goto aH
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bU = au & 32
	ep = int32(uint32(au)>>2) & 7
	if ep == 1 {
		goto b0
	}
	if ep != 2 {
		goto b1
	}
	if bU == 0 {
		goto b2
	}
	if au&64 != 0 {
		goto b3
	}
	eq = 28
b4:
	ho = int32(*(*uint16)(unsafe.Add(a, uint32(j+eq))))
	av = ho
p:
	if av == 46 {
		a6 = en
		goto F
	}
aH:
	a6 = 0
F:
	ew = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ew {
		goto aI
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ex
	if ex != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aI:
	if a6 == 0 {
		d = e
		g = f
		goto f
	}
	ey = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[184])))
	bV = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[191])))
	hy = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, hx, bV, hy)
	a = m.M
	if aw == 0 {
		goto b5
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ez {
		n = aw
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ez + 1
	n = aw
aJ:
	hC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hD = m.G20
	if hC != hD {
		goto b6
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eC <= a7 {
		goto aK
	}
	if a7 <= eC>>1 {
		goto aK
	}
	eD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eD {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = eD + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a7 + 1
	hE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(hE+a7<<2))) = n
q:
	eH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eH {
		goto aL
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eI
	if eI != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aL:
	eJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+56))
	if eK == 0 {
		goto b8
	}
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	if eL != 0 {
		goto b9
	}
b8:
	hI = *(*int32)(unsafe.Add(a, uint32(eJ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hI
	hJ = m.G1
	hK = m.G10
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = m.Env.PyErr_Format(m, hL, hJ+67404, b+32)
	a = m.M
ca:
	goto bl
bZ:
	eu = 0
	hw = m.Env.PyObject_RichCompare(m, j, eo, int32(2))
	a = m.M
	ev = Fn8148(m, hw)
	a = m.M
	if eu <= ev {
		a6 = ev
		goto F
	}
	T = e
	U = j
	V = f
	W = 1380
	X = eu
	goto e
b1:
	if bU == 0 {
		goto cb
	}
	if au&64 != 0 {
		goto cc
	}
	es = 28
cd:
	et = j + es
ce:
	hv = *(*int32)(unsafe.Add(a, uint32(et)))
	av = hv
	goto p
b2:
	hs = *(*int32)(unsafe.Add(a, uint32(j)+28))
	ht = int32(*(*uint16)(unsafe.Add(a, uint32(hs))))
	av = ht
	goto p
b0:
	if bU == 0 {
		goto cf
	}
	if au&64 != 0 {
		goto cg
	}
	er = 28
ch:
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(j+er))))
	av = hp
	goto p
b3:
	eq = 20
	goto b4
cf:
	hq = *(*int32)(unsafe.Add(a, uint32(j)+28))
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(hq))))
	av = hr
	goto p
cg:
	er = 20
	goto ch
cb:
	hu = *(*int32)(unsafe.Add(a, uint32(j)+28))
	et = hu
	goto ce
cc:
	es = 20
	goto cd
b5:
	eA = m.Env.PyErr_Occurred(m)
	a = m.M
	if eA == 0 {
		goto aM
	}
	hz = m.G11
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = m.Env.PyErr_GivenExceptionMatches(m, eA, hA)
	a = m.M
	if hB != 0 {
		goto ci
	}
	t = e
	u = b
	v = c
	w = f
	x = 1381
	goto a
aM:
	eB = Fn7969(m, bV)
	a = m.M
	if eB != 0 {
		n = eB
		goto aJ
	}
	t = e
	u = b
	v = c
	w = f
	x = 1381
	goto a
ci:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aM
b6:
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	bW = 0
	a8 = m.Env.PyObject_VectorcallMethod(m, hH, b+152, int32(-2147483646), bW)
	a = m.M
	if a8 == bW {
		eO = bW
		goto ah
	}
	eF = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eF {
		goto q
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eG
	if eG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	goto q
aK:
	eE = 0
	hF = m.Env.PyList_Append(m, c, n)
	a = m.M
	if eE <= hF {
		goto q
	}
	eO = eE
	goto ah
b9:
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[195])))
	a9 = m.T0[eL].(func(*base.Module, int32, int32) int32)(m, e, hO)
	a = m.M
	if a9 == 0 {
		goto ca
	}
	eM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eM {
		d = a9
		g = f
		goto f
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eN
	if eN != 0 {
		d = a9
		g = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = a9
	g = f
	goto f
bj:
	eT = 98896
	goto bk
a7:
	eX = m.Env.PyErr_Occurred(m)
	a = m.M
	if eX == 0 {
		goto aN
	}
	hV = m.G11
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = m.Env.PyErr_GivenExceptionMatches(m, eX, hW)
	a = m.M
	if hX != 0 {
		goto cj
	}
	B = 1375
	goto c
aN:
	eY = Fn7969(m, bX)
	a = m.M
	if eY != 0 {
		s = eY
		goto W
	}
	B = 1375
	goto c
cj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aN
a8:
	h1 = m.Env.PyObject_GetAttr(m, s, eZ)
	a = m.M
	o = h1
	goto a9
ba:
	e1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e1 {
		goto aO
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e2
	if e2 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aO:
	h2 = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[196])))
	e3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < e3 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = e3 + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = h
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = R
	e4 = 0
	A = m.Env.PyObject_VectorcallMethod(m, h4, b+152, int32(-2147483646), e4)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < e5 {
		goto aP
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = e6
	if e6 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aP:
	if A == 0 {
		Y = h
		Z = o
		aa = b
		ab = c
		ac = 0
		ad = 1376
		ae = e4
		goto j
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	h5 = m.G17
	if e7 == h5 {
		goto S
	}
	h6 = m.G5
	if A == h6 {
		goto S
	}
	e8 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(e7)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = e8 + 24846
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h7
	h8 = m.G10
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = m.Env.PyErr_Format(m, h9, e8+24481, b)
	a = m.M
	e9 = 0
	fa = h
	fb = o
	fc = A
	fd = e9
	fe = e9
	ff = 1376
	goto V
a5:
	bY = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	fg = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < fg {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = fg + 1
cl:
	fh = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < fh {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = fh + 1
cm:
	fi = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fi {
		goto aQ
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fj
	if fj != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aQ:
	S = bZ
	ay = bY
	fk = b + 152
	fl = 2
	goto a6
}
