//go:build !arm64 && !amd64

package p65

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p64"
	"unsafe"
)

func Fn855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fT, b, cb, fU, aH, cc, a9, cd, ba, ce, fV, fW, bb, cf, bc, cg int32
	var aI, fX, fY, fZ, f0, f1, ch, bd, be, ci, f2, cj, ck, bf, T, U int32
	var f3, f4, f5, f6, cl, bg, c, cm, cn, aJ, co, f7, cp, cq, al, f8 int32
	var f9, cr, cs, ct, cu, cv, cw, d, cx, cy, cz, ga, bh, gb, am, cA int32
	var cB, gc, gd, ge, cC, bi, cD, t, gf, aK, gg, gh, gi, gj, gk, cE int32
	var cF, cG, cH, an, bj, cI, gl, gm, gn, gp, gq, cJ, cK, cL, bk, cM int32
	var bl, V, cN, gr, cO, cP, cQ, bm, gs, gt, z, bn, gu, cR, gv, cS int32
	var gw, gx, u, cT, cU, bo, gy, gz, gA, gB, cV, bp, cW, cX, bq, cY int32
	var cZ, c0, c1, gC, aL, gD, gE, br, bs, c2, c3, c4, c5, ao, bt, c6 int32
	var c7, gF, gG, gH, gI, bu, c8, c9, bv, da, db, aM, dc, dd, bw, de int32
	var df, j, dg, gJ, gK, gL, bx, gM, dh, aN, di, by, gN, gO, W, bz int32
	var dj, dk, dl, dm, ap, i, dn, gP, gQ, do, dp, dq, gR, aO, bA, dr int32
	var aP, ds, gS, gT, X, dt, du, dv, k, dw, gU, dx, gV, gW, gX, gY int32
	var gZ, g0, A, dy, dz, dA, bB, bC, Y, Z, aa, g1, g2, g3, e, dB int32
	var aQ, g4, g5, g6, g7, dC, dD, dE, dF, dG, dH, g8, g9, B, ha, dI int32
	var hb, dJ, hc, hd, v, dK, dL, he, hf, aR, bD, dM, dN, dO, dP, aq int32
	var dQ, dR, dS, hg, hh, hi, hj, dT, dU, aS, dV, dW, hk, hl, hm, hn int32
	var C, ho, dX, hp, dY, hq, hr, w, dZ, d0, d1, hs, ht, ar, as, d2 int32
	var d3, bE, bF, d4, d5, aT, N, at, aU, hu, hv, hw, d6, d7, d8, hx int32
	var au, d9, ea, eb, hy, hz, D, hA, hB, bG, bH, ec, ed, ee, ef, eg int32
	var av, bI, eh, l, ei, ej, hC, hD, hE, hF, ek, el, em, en, eo, hG int32
	var hH, ep, eq, bJ, hI, bK, er, es, et, E, hJ, hK, F, hL, hM, bL int32
	var bM, eu, ev, ew, ex, aw, bN, ey, ez, hN, bO, eA, eB, hO, bP, eC int32
	var eD, eE, eF, bQ, bR, eG, hP, hQ, n, hR, hS, hT, hU, eH, eI, eJ int32
	var eK, eL, bS, eM, hV, hW, G, hX, hY, bT, bU, eN, eO, eP, eQ, eR int32
	var ax, bV, eS, aV, eT, eU, eV, eW, eX, hZ, h0, H, bW, h1, eY, h2 int32
	var eZ, h3, h4, x, e0, e1, e2, h5, h6, bX, bY, e3, e4, e5, e6, e7 int32
	var ay, bZ, e8, h7, h8, h9, aW, e9, fa, b0, fb, fc, b1, ia, ib, I int32
	var ic, id, b2, b3, fd, fe, ff, fg, az, fh, b4, fi, o, fj, fk, b5 int32
	var ie, ig, ih, ii, fl, fm, fn, fo, fp, ij, ik, fq, fr, fs, ft, fu int32
	var aA, aB, O, P, Q, ab, b6, f, g, h, p, q, r, s, fv, fw int32
	var fx, fy, fz, fA, ac, ad, aC, ae, aD, aE, af, R, il, im, fB, in int32
	var aX, b7, aY, aZ, a0, a1, b8, fC, ag, ah, ai, J, K, fD, fE, fF int32
	var fG, aj, S, ak, io, a2, b9, ca, a3, fH, L, y, fI, fJ, a4, fK int32
	var fL, a5, fM, fN, aF, a6, ip, iq, ir, a7, fO, fP, a8, fQ, fR, fS int32
	var aG int32
	var is int64
	_, _, _, _ = fZ, f8, gX, ir
	fT = m.G0
	b = fT - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	cb = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fU
	is = *(*int64)(unsafe.Add(a, uint32(cb)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = is
	if l3 == 0 {
		goto B
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aH < 0 {
		goto i
	}
	if aH == 0 {
		goto B
	}
	cc = l1 + l2<<2
	switch l2 {
	case 0:
		goto aF
	case 1:
		goto C
	case 2:
		goto aG
	default:
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aI + 58867
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aI + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aI + 27538
	fX = m.G15
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = m.Env.PyErr_Format(m, fY, aI+124398, b+16)
	a = m.M
j:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a8 == 0 {
		goto p
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fQ {
		goto p
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fR
	if fR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
p:
	fS = m.G1
	Fn761(m, fS+58842, 41, fS+3916)
	a = m.M
	aG = 0
k:
	m.G0 = b + 128
	return aG
i:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a7 == 0 {
		goto j
	}
	fO = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fO {
		goto j
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fP
	if fP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a6 + 58867
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a6 + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a6 + 27538
	ip = m.G15
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = m.Env.PyErr_Format(m, iq, a6+124398, b+48)
	a = m.M
	goto i
aI:
	aF = T + 2
	goto e
aJ:
	aF = T + 3
	goto e
l:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cm
	cn = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[2])))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[3])))
	if co < 1 {
		goto D
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	if f7 != 12 {
		goto D
	}
	cp = m.G1
	cq = co + -1
	*(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[3]))) = cq
	al = *(*int32)(unsafe.Add(a, uint32(cp+953172+cq<<2)+808))
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(al))) = 0
	f8 = m.Env.PyObject_Init(m, al, aJ)
	a = m.M
	m.Env.PyObject_GC_Track(m, al)
	a = m.M
	d = al
aK:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bg
	cx = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cx {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cx + 1
aL:
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cy {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cy + 1
aM:
	cz = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[4])))
	bh = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[5])))
	gb = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, ga, bh, gb)
	a = m.M
	if am == 0 {
		goto aN
	}
	cA = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cA {
		t = am
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cA + 1
	t = am
E:
	gf = m.Env.PyObject_IsInstance(m, c, t)
	a = m.M
	if gf != 0 {
		goto q
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gg = m.G47
	if aK == gg {
		goto q
	}
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+87)))
	if gh&1 != 0 {
		goto q
	}
	gi = m.G10
	if aK != gi {
		goto aO
	}
	cE = 0
aP:
	cF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cF {
		goto F
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cG
	if cG != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cH
	if cE == cH {
		goto G
	}
	an = d + 8
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(bj)+84))
	if cI&268435456 != 0 {
		goto r
	}
	gl = m.G32
	if bj == gl {
		goto r
	}
	if cI&134217728 != 0 {
		goto r
	}
	gm = m.G32
	gn = m.Env.PyType_IsSubtype(m, bj, gm)
	a = m.M
	if gn == 0 {
		goto aQ
	}
r:
	gp = *(*int32)(unsafe.Add(a, uint32(an)))
	gq = m.G5
	if gp != gq {
		goto aR
	}
	j = c
H:
	dg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gJ = m.G32
	if dg == gJ {
		goto aS
	}
	gK = m.G32
	gL = m.Env.PyType_IsSubtype(m, dg, gK)
	a = m.M
	if gL == 0 {
		goto aT
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bx
	gM = m.G31
	dh = Fn754(m, gM, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bx
	if dh != 0 {
		by = dh
		goto s
	}
	aN = 0
	ac = d
	ad = j
	aC = bx
	ae = aN
	aD = 65
	aE = aN
	af = aN
	R = aN
m:
	il = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn742(m, il)
	a = m.M
	Fn742(m, aE)
	a = m.M
	im = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn742(m, im)
	a = m.M
	Fn742(m, aC)
	a = m.M
	fB = m.G1
	Fn761(m, fB+58842, aD, fB+3916)
	a = m.M
	if R != 0 {
		goto aU
	}
	ag = ac
	ah = ad
	ai = 0
	J = ae
	K = af
n:
	if K == 0 {
		goto t
	}
	fD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fD {
		goto t
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fE
	if fE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
t:
	if J == 0 {
		goto u
	}
	fF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fF {
		goto u
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fG
	if fG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
u:
	if ah == 0 {
		L = ag
		y = ai
		goto f
	}
	aj = ag
	S = ah
	ak = ai
g:
	io = *(*int32)(unsafe.Add(a, uint32(S)))
	a2 = aj
	b9 = io
	ca = S
	a3 = ak
aV:
	if 1073741823 < b9 {
		L = a2
		y = a3
		goto f
	}
	fH = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = fH
	if fH != 0 {
		L = a2
		y = a3
		goto f
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	L = a2
	y = a3
f:
	fI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fI {
		goto I
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fJ
	if fJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a4 == 0 {
		goto v
	}
	fK = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fK {
		goto v
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fL
	if fL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
v:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a5 == 0 {
		aG = y
		goto k
	}
	fM = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fM {
		aG = y
		goto k
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fN
	if fN != 0 {
		aG = y
		goto k
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	aG = y
	goto k
J:
	ch = (2 - l2) & 3
	if ch == 0 {
		bf = l2
		goto aW
	}
	bd = l2
	be = b + 72 + l2<<2
	ci = ch
aX:
	f2 = *(*int32)(unsafe.Add(a, uint32(be)))
	if f2 == 0 {
		aF = bd
		goto e
	}
	cj = bd + 1
	ck = ci + -1
	if ck != 0 {
		bd = cj
		be = be + 4
		ci = ck
		goto aX
	}
	bf = cj
aW:
	if uint32(l2+1) < 3 {
		goto l
	}
	T = bf
	U = b + 72 + bf<<2
aY:
	f3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if f3 == 0 {
		aF = T
		goto e
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(U+4)))
	if f4 != 0 {
		goto aZ
	}
	aF = T + 1
	goto e
aF:
	f0 = m.G1
	f1 = Fn848(m, l3, cc, b+80, b+72, l2, aH, f0+58867)
	a = m.M
	if f1 < 0 {
		goto i
	}
	goto J
B:
	if l2 != 2 {
		goto aH
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	cf = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cf {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cf + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cg {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cg + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bc
	goto l
C:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	ce = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ce {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ce + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ba
	fV = m.G1
	fW = Fn848(m, l3, cc, b+80, b+72, l2, aH, fV+58867)
	a = m.M
	if fW < 0 {
		goto i
	}
	if 1 < uint32(l2) {
		goto l
	}
	goto J
aG:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cd {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cd + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a9
	goto C
aZ:
	f5 = *(*int32)(unsafe.Add(a, uint32(U+8)))
	if f5 == 0 {
		goto aI
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(U+12)))
	if f6 == 0 {
		goto aJ
	}
	cl = T + 4
	if cl != 2 {
		T = cl
		U = U + 16
		goto aY
	}
	goto l
K:
	if 1073741823 < b7 {
		ag = aX
		ah = aY
		ai = aZ
		J = a0
		K = a1
		goto n
	}
	fC = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = fC
	if fC != 0 {
		ag = aX
		ah = aY
		ai = aZ
		J = a0
		K = a1
		goto n
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
	ag = aX
	ah = aY
	ai = aZ
	J = a0
	K = a1
	goto n
L:
	fA = 0
	ac = fv
	ad = c
	aC = fw
	ae = fx
	aD = fy
	aE = fz
	af = fA
	R = fA
	goto m
b:
	fv = p
	fw = q
	fx = 0
	fy = r
	fz = s
	goto L
a:
	p = f
	q = g
	r = h
	s = 0
	goto b
D:
	f9 = *(*int32)(unsafe.Add(a, uint32(aJ)+152))
	cr = m.T0[f9].(func(*base.Module, int32, int32) int32)(m, aJ, 0)
	a = m.M
	if cr != 0 {
		d = cr
		goto aK
	}
	cs = 0
	ct = 41
	cu = m.G5
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < cv {
		f = cu
		g = cs
		h = ct
		goto a
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = cv + 1
	p = cw
	q = cs
	r = ct
	s = 0
	goto b
aN:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto M
	}
	gc = m.G22
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_GivenExceptionMatches(m, cB, gd)
	a = m.M
	if ge != 0 {
		goto a4
	}
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cC
	cD = cC
a5:
	p = d
	q = cD
	r = 55
	s = 0
	goto b
M:
	bi = Fn764(m, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bi
	if bi != 0 {
		t = bi
		goto E
	}
	cD = 0
	goto a5
a4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(c))) = b6
	a2 = d
	b9 = b6
	ca = c
	a3 = c
	goto aV
aQ:
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[6])))
	W = Fn753(m, gO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = W
	bz = 0
	dj = 66
	if W == bz {
		f = d
		g = bz
		h = dj
		goto a
	}
	dk = m.Env.PyObject_IsInstance(m, c, W)
	a = m.M
	if dk == -1 {
		f = d
		g = bz
		h = dj
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dl {
		goto O
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dm
	if dm != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
O:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ap
	if dk == ap {
		goto a6
	}
	i = Fn858(m, d, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	dn = 67
	if i == 0 {
		ab = dn
		goto d
	}
	gP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gQ = m.G13
	if gP != gQ {
		goto a7
	}
	do = *(*int32)(unsafe.Add(a, uint32(i)))
	if do <= 1073741823 {
		goto a8
	}
	aP = i
w:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	aj = d
	S = c
	ak = aP
	goto g
aR:
	bk = m.Env.PyObject_Size(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bk
	cM = 0
	bl = 58
	if bk == -1 {
		f = d
		g = cM
		h = bl
		goto a
	}
	V = m.Env.PyLong_FromSsize_t(m, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = V
	if V == 0 {
		f = d
		g = cM
		h = bl
		goto a
	}
	cN = 0
	gr = *(*int32)(unsafe.Add(a, uint32(an)))
	cO = Fn856(m, V, gr)
	a = m.M
	if cO < cN {
		f = d
		g = cN
		h = bl
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cP {
		goto P
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cQ
	if cQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
P:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bm
	if cO != 0 {
		goto a9
	}
	j = c
	goto H
G:
	cL = *(*int32)(unsafe.Add(a, uint32(c)))
	if cL <= 1073741823 {
		goto ba
	}
	L = d
	y = c
	goto f
q:
	cJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cJ {
		goto Q
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cK
	if cK != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	goto G
aO:
	gj = m.G10
	gk = m.Env.PyType_IsSubtype(m, aK, gj)
	a = m.M
	cE = base.B2i32(gk == 0)
	goto aP
ba:
	b6 = cL + 1
	goto N
a9:
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[7])))
	z = Fn753(m, gt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = z
	bn = 59
	if z == 0 {
		f = d
		g = bm
		h = bn
		goto a
	}
	gu = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[8])))
	gv = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(gv)+72))
	if cS == 0 {
		goto bb
	}
	gw = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, z, cR)
	a = m.M
	u = gw
bc:
	if u == 0 {
		f = d
		g = bm
		h = bn
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cT {
		goto R
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cU
	if cU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
R:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(bo)+84))
	gz = m.G32
	if bo == gz {
		goto S
	}
	if gy&134217728 != 0 {
		goto S
	}
	gA = m.G32
	gB = m.Env.PyType_IsSubtype(m, bo, gA)
	a = m.M
	if gB == 0 {
		goto bd
	}
S:
	cV = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[9])))
	cW = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741824 <= cW {
		aL = bp
		goto T
	}
	cZ = bp
	c0 = cW
	c1 = cV + 953388
be:
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c0 + 1
	gC = *(*int32)(unsafe.Add(a, uint32(c1)))
	aL = gC
T:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL
	gD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gE = m.G12
	if gD == gE {
		goto bf
	}
	ao = u
	bt = 0
	c6 = b + 80 | 4
	c7 = -2147483645
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bt
	gF = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gH
	gI = Fn754(m, ao, c6, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gI
	Fn742(m, bt)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c8 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < c8 {
		goto U
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = c9
	if c9 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
U:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bv
	da = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < da {
		goto V
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = db
	if db != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
V:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aM == 0 {
		f = d
		g = bv
		h = bn
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dc {
		goto W
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dd
	if dd != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
W:
	bw = Fn857(m, c, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bw
	if bw != 0 {
		goto bh
	}
	p = d
	q = bv
	r = 64
	s = 0
	goto b
bb:
	gx = m.Env.PyObject_GetAttr(m, z, cR)
	a = m.M
	u = gx
	goto bc
bd:
	cX = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[11])))
	cY = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cY {
		aL = bq
		goto T
	}
	cZ = bq
	c0 = cY
	c1 = cX + 953552
	goto be
bf:
	br = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(u)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < c2 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = c2 + 1
bi:
	c3 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < c3 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = c3 + 1
bj:
	c4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c4 {
		goto X
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c5
	if c5 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	ao = br
	bt = bs
	c6 = b + 80
	c7 = 4
	goto bg
bh:
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < de {
		goto Y
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = df
	if df != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	j = bw
	goto H
s:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	aj = d
	S = j
	ak = by
	goto g
aT:
	di = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < di {
		by = j
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = di + 1
	by = j
	goto s
d:
	p = d
	q = 0
	r = ab
	s = ap
	goto b
a6:
	ds = 68
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[12])))
	X = Fn753(m, gT)
	a = m.M
	if X == 0 {
		ab = ds
		goto d
	}
	dt = m.Env.PyObject_IsInstance(m, c, X)
	a = m.M
	if dt == -1 {
		p = d
		q = X
		r = ds
		s = ap
		goto b
	}
	du = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < du {
		goto Z
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dv
	if dv != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Z:
	if dt == 0 {
		goto bk
	}
	k = m.Env.PyDict_New(m)
	a = m.M
	if k != 0 {
		goto bl
	}
	p = d
	q = 0
	r = 69
	s = ap
	goto b
aa:
	if 1073741823 < bA {
		aP = aO
		goto w
	}
	dr = bA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dr
	if dr != 0 {
		aP = aO
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aP = aO
	goto w
a7:
	dq = m.Env.PySequence_Tuple(m, i)
	a = m.M
	if dq == 0 {
		ab = dn
		goto d
	}
	gR = *(*int32)(unsafe.Add(a, uint32(i)))
	aO = dq
	bA = gR
	goto aa
a8:
	dp = do + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = dp
	aO = i
	bA = dp
	goto aa
c:
	ac = d
	ad = c
	aC = A
	ae = aQ
	aD = P
	aE = Q
	af = O
	R = k
	goto m
h:
	O = aA
	P = aB
	Q = 0
	goto c
ab:
	O = e
	P = 79
	Q = Y
	goto c
x:
	aA = e
	aB = 84
	goto h
bk:
	eG = 90
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[13])))
	n = Fn753(m, hQ)
	a = m.M
	if n == 0 {
		ab = eG
		goto d
	}
	hR = m.G18
	if n == hR {
		goto ac
	}
	hS = m.G17
	if n == hS {
		goto ac
	}
	hT = m.G5
	if n != hT {
		goto bm
	}
ac:
	hU = m.G18
	eJ = base.B2i32(n == hU)
bn:
	eK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eK {
		goto ad
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eL
	if eL != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ad:
	if eJ == 0 {
		goto o
	}
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bS
	eM = 91
	hV = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[14])))
	G = Fn753(m, hW)
	a = m.M
	if G == bS {
		f = d
		g = bS
		h = eM
		goto a
	}
	hX = *(*int32)(unsafe.Add(a, uint32(G)+4))
	hY = m.G12
	if hX == hY {
		goto bo
	}
	eR = b + 84
	ax = G
	bV = 0
	eS = -2147483647
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bV
	aV = Fn754(m, ax, eR, eS)
	a = m.M
	Fn742(m, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	eT = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eT {
		goto ae
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eU
	if eU != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ae:
	if aV != 0 {
		goto bq
	}
	eV = 0
	p = d
	q = eV
	r = eM
	s = eV
	goto b
bl:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dw
	gU = m.G5
	if c != gU {
		goto br
	}
	dx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = dx + 20011
	gV = m.G4
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_Format(m, gW, dx+124562, b)
	a = m.M
	gY = m.G5
	dz = gY
	dA = 70
bs:
	bB = 0
	ac = d
	ad = dz
	aC = bB
	ae = bB
	aD = dA
	aE = dw
	af = bB
	R = k
	goto m
bt:
	bC = b + 84
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Y
	Z = Y
	aa = Y
af:
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	g3 = Fn860(m, A, g1, b+120, b+124, b+116, g2)
	a = m.M
	switch g3 + 1 {
	case 0:
		ac = d
		ad = c
		aC = A
		ae = Z
		aD = dy
		aE = Y
		af = aa
		R = k
		goto m
	case 1:
		goto bu
	default:
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn742(m, aa)
	a = m.M
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dB
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn742(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dB
	g4 = m.G18
	if e == g4 {
		goto ag
	}
	g5 = m.G17
	if e == g5 {
		goto ag
	}
	g6 = m.G5
	if e != g6 {
		goto bv
	}
ag:
	g7 = m.G18
	dH = base.B2i32(e == g7)
bw:
	if dH != 0 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	g8 = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[7])))
	B = Fn753(m, g9)
	a = m.M
	if B != 0 {
		goto by
	}
	aA = e
	aB = 72
	goto h
br:
	gZ = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[15])))
	A = Fn859(m, c, g0, b+112, b+108)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = A
	dy = 70
	if A != 0 {
		goto bt
	}
	dz = c
	dA = dy
	goto bs
bu:
	dD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dD {
		goto ah
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dE
	if dE != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ah:
	dF = *(*int32)(unsafe.Add(a, uint32(k)))
	if dF <= 1073741823 {
		goto bz
	}
	ag = d
	ah = c
	ai = k
	J = Z
	K = aa
	goto n
bv:
	dC = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= dC {
		dH = dC
		goto bw
	}
	aA = e
	aB = 71
	goto h
bz:
	dG = dF + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = dG
	aX = d
	b7 = dG
	aY = c
	aZ = k
	a0 = Z
	a1 = aa
	b8 = k
	goto K
y:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	Z = aQ
	aa = bR
	goto af
z:
	bR = bQ
	goto y
ai:
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
	bQ = eE
	goto z
bx:
	hk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(hk)+87)))
	if hl&16 != 0 {
		E = e
		goto aj
	}
	hm = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[7])))
	C = Fn753(m, hn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	if C == 0 {
		goto ab
	}
	ho = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[8])))
	hp = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(hp)+72))
	if dY == 0 {
		goto bA
	}
	hq = m.T0[dY].(func(*base.Module, int32, int32) int32)(m, C, dX)
	a = m.M
	w = hq
bB:
	if w == 0 {
		goto ab
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dZ {
		goto ak
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d0
	if d0 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ak:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d1
	hs = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ht = m.G12
	if hs == ht {
		goto bC
	}
	aT = -2147483645
	N = w
	at = d1
	aU = b + 80 | 4
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = at
	hu = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hv
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	hw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hw
	d6 = Fn754(m, N, aU, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d6
	Fn742(m, at)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d7 {
		au = d6
		goto bD
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d8
	if d8 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bE:
	hx = *(*int32)(unsafe.Add(a, uint32(b)+116))
	au = hx
bD:
	if au != 0 {
		goto bF
	}
	O = e
	P = 79
	Q = 0
	goto c
by:
	ha = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[8])))
	hb = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(hb)+72))
	if dJ == 0 {
		goto bG
	}
	hc = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, B, dI)
	a = m.M
	v = hc
bH:
	if v != 0 {
		goto bI
	}
	O = e
	P = 72
	Q = B
	goto c
bG:
	hd = m.Env.PyObject_GetAttr(m, B, dI)
	a = m.M
	v = hd
	goto bH
bI:
	dK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dK {
		goto al
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dL
	if dL != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
al:
	he = *(*int32)(unsafe.Add(a, uint32(v)+4))
	hf = m.G12
	if he == hf {
		goto bJ
	}
	aq = v
	dQ = 0
	dR = -2147483646
	dS = bC
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dQ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	hg = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hh
	hi = Fn754(m, aq, dS, dR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn742(m, hj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dT {
		goto am
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dU
	if dU != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
am:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aS != 0 {
		goto bL
	}
	O = e
	P = 72
	Q = 0
	goto c
bJ:
	aR = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aR
	bD = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dM {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = dM + 1
bM:
	dN = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dN {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dN + 1
bN:
	dO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dO {
		goto an
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dP
	if dP != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
an:
	aq = bD
	dQ = aR
	dR = 3
	dS = b + 80
	goto bK
bL:
	dV = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dV {
		bQ = e
		goto z
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dW
	if dW == 0 {
		eE = e
		eF = aS
		goto ai
	}
	bR = e
	goto y
aj:
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[18])))
	F = Fn753(m, hK)
	a = m.M
	if F != 0 {
		goto bO
	}
	O = E
	P = 88
	Q = Y
	goto c
bA:
	hr = m.Env.PyObject_GetAttr(m, C, dX)
	a = m.M
	w = hr
	goto bB
bC:
	ar = *(*int32)(unsafe.Add(a, uint32(w)+8))
	as = *(*int32)(unsafe.Add(a, uint32(w)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < d2 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = d2 + 1
bP:
	d3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < d3 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = d3 + 1
bQ:
	bE = 4
	bF = b + 80
	d4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d4 {
		aT = bE
		N = ar
		at = as
		aU = bF
		goto A
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d5
	if d5 != 0 {
		aT = bE
		N = ar
		at = as
		aU = bF
		goto A
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	aT = bE
	N = ar
	at = as
	aU = bF
	goto A
bF:
	d9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < d9 {
		goto ao
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ea
	if ea != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ao:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eb
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[19])))
	D = Fn753(m, hz)
	a = m.M
	if D == eb {
		goto x
	}
	hA = *(*int32)(unsafe.Add(a, uint32(D)+4))
	hB = m.G12
	if hA == hB {
		goto bR
	}
	eg = -2147483647
	av = D
	bI = 0
	eh = bC
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bI
	l = Fn754(m, av, eh, eg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	Fn742(m, bI)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ei {
		goto ap
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ej
	if ej != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ap:
	if l == 0 {
		goto x
	}
	hC = m.G18
	if l == hC {
		goto aq
	}
	hD = m.G17
	if l == hD {
		goto aq
	}
	hE = m.G5
	if l != hE {
		goto bT
	}
aq:
	hF = m.G18
	el = base.B2i32(l == hF)
bU:
	em = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < em {
		goto ar
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = en
	if en != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ar:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eo
	if el == eo {
		Z = aQ
		aa = e
		goto af
	}
	hG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hH = m.G27
	if hG != hH {
		goto bV
	}
	ep = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ep {
		et = e
		goto bW
	}
	eq = ep + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = eq
	bK = eq
	er = e
bX:
	if 1073741823 < bK {
		goto as
	}
	es = bK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = es
	if es != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
as:
	et = er
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	E = et
	goto aj
bR:
	bG = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ec {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = ec + 1
bY:
	ed = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ed {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = ed + 1
bZ:
	ee = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ee {
		goto at
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ef
	if ef != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
at:
	eg = 2
	av = bG
	bI = bH
	eh = b + 80
	goto bS
bT:
	ek = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if ek < 0 {
		goto x
	}
	el = ek
	goto bU
bV:
	bJ = m.Env.PyObject_Str(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bJ
	if bJ == 0 {
		aA = e
		aB = 85
		goto h
	}
	hI = *(*int32)(unsafe.Add(a, uint32(e)))
	bK = hI
	er = bJ
	goto bX
bO:
	hL = *(*int32)(unsafe.Add(a, uint32(F)+4))
	hM = m.G12
	if hL == hM {
		goto b0
	}
	aw = F
	bN = 0
	ey = -2147483646
	ez = bC
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bN
	hN = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hN
	bO = Fn754(m, aw, ez, ey)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bO
	Fn742(m, bN)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eA {
		goto au
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eB
	if eB != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
au:
	if bO != 0 {
		goto b2
	}
	O = E
	P = 88
	Q = 0
	goto c
b0:
	bL = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(F)+12))
	eu = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eu {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = eu + 1
b3:
	ev = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ev {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = ev + 1
b4:
	ew = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ew {
		goto av
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ex
	if ex != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
av:
	aw = bL
	bN = bM
	ey = 3
	ez = b + 80
	goto b1
b2:
	hO = m.Env.PyDict_SetItem(m, k, E, bO)
	a = m.M
	if !(0 <= hO) {
		aA = E
		aB = 88
		goto h
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+116))
	eC = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < eC {
		bQ = E
		goto z
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = eD
	if eD != 0 {
		bR = E
		goto y
	}
	eE = E
	eF = bP
	goto ai
bm:
	eH = 0
	eI = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if eH <= eI {
		eJ = eI
		goto bn
	}
	fv = d
	fw = n
	fx = eH
	fy = eG
	fz = 0
	goto L
o:
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[7])))
	H = Fn753(m, h0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	bW = 92
	if H == 0 {
		ab = bW
		goto d
	}
	h1 = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[8])))
	h2 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(h2)+72))
	if eZ == 0 {
		goto b5
	}
	h3 = m.T0[eZ].(func(*base.Module, int32, int32) int32)(m, H, eY)
	a = m.M
	x = h3
b6:
	if x == 0 {
		ab = bW
		goto d
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e0 {
		goto aw
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = e1
	if e1 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aw:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e2
	h5 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	h6 = m.G12
	if h5 == h6 {
		goto b7
	}
	e7 = b + 84
	ay = x
	bZ = e2
	e8 = -2147483646
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bZ
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h7
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h9
	aW = Fn754(m, ay, e7, e8)
	a = m.M
	Fn742(m, bZ)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < e9 {
		goto ax
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fa
	if fa != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ax:
	b0 = 0
	if aW == b0 {
		f = d
		g = b0
		h = bW
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fb {
		goto ay
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fc
	if fc != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ay:
	b1 = 97
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[19])))
	I = Fn753(m, ib)
	a = m.M
	if I == 0 {
		f = d
		g = b0
		h = b1
		goto a
	}
	ic = *(*int32)(unsafe.Add(a, uint32(I)+4))
	id = m.G12
	if ic == id {
		goto b9
	}
	az = I
	fh = b + 84
	b4 = 0
	fi = -2147483647
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b4
	o = Fn754(m, az, fh, fi)
	a = m.M
	Fn742(m, b4)
	a = m.M
	fj = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fj {
		goto az
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fk
	if fk != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
az:
	b5 = 0
	if o == b5 {
		f = d
		g = b5
		h = b1
		goto a
	}
	ie = m.G18
	if o == ie {
		goto aA
	}
	ig = m.G17
	if o == ig {
		goto aA
	}
	ih = m.G5
	if o != ih {
		goto cb
	}
aA:
	ii = m.G18
	fn = base.B2i32(o == ii)
cc:
	fo = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fo {
		goto aB
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fp
	if fp != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aB:
	if fn == 0 {
		goto cd
	}
	ij = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ik = m.G27
	if ij != ik {
		goto ce
	}
	fq = *(*int32)(unsafe.Add(a, uint32(c)))
	if fq <= 1073741823 {
		goto cf
	}
	L = d
	y = c
	goto f
bo:
	bT = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(G)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < eN {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = eN + 1
cg:
	eO = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < eO {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = eO + 1
ch:
	eP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eP {
		goto aC
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eQ
	if eQ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aC:
	eR = b + 80
	ax = bT
	bV = bU
	eS = 2
	goto bp
bq:
	eW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eW {
		goto o
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eX
	if eX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	goto o
b5:
	h4 = m.Env.PyObject_GetAttr(m, H, eY)
	a = m.M
	x = h4
	goto b6
b7:
	bX = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(x)+12))
	e3 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < e3 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = e3 + 1
ci:
	e4 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < e4 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = e4 + 1
cj:
	e5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e5 {
		goto aD
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e6
	if e6 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aD:
	e7 = b + 80
	ay = bX
	bZ = bY
	e8 = 3
	goto b8
b9:
	b2 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	fd = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < fd {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = fd + 1
ck:
	fe = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fe {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = fe + 1
cl:
	ff = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ff {
		goto aE
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fg
	if fg != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aE:
	az = b2
	fh = b + 80
	b4 = b3
	fi = 2
	goto ca
cb:
	fl = 0
	fm = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if fl <= fm {
		fn = fm
		goto cc
	}
	p = d
	q = o
	r = b1
	s = fl
	goto b
cd:
	fs = m.G5
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < ft {
		aj = d
		S = c
		ak = fs
		goto g
	}
	fu = m.G5
	*(*int32)(unsafe.Add(a, uint32(fu))) = ft + 1
	aj = d
	S = c
	ak = fu
	goto g
ce:
	fr = m.Env.PyObject_Str(m, c)
	a = m.M
	if fr != 0 {
		aj = d
		S = c
		ak = fr
		goto g
	}
	p = d
	q = b5
	r = 98
	s = 0
	goto b
cf:
	b6 = fq + 1
	goto N
aU:
	in = *(*int32)(unsafe.Add(a, uint32(R)))
	aX = ac
	b7 = in
	aY = ad
	aZ = 0
	a0 = ae
	a1 = af
	b8 = R
	goto K
}
func Fn1552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e5, b, aw, e6, aZ, a0, bT, a1, bU, a2, bV, a3, bW, a4, bX, a5 int32
	var bY, e7, bZ, e8, b0, e9, b1, fa, b2, t, fb, a6, fc, a7, fd, a8 int32
	var fe, a9, ff, ax, b3, ba, bb, b4, bc, b5, bd, b6, be, b7, bf, b8 int32
	var fg, b9, fh, ca, Y, fi, cb, cc, fj, fk, fl, c, bg, bh, bi, h int32
	var u, cd, ce, fm, fn, i, cf, cg, bj, ch, ci, cj, fo, fp, Z, ck int32
	var bk, cl, cm, cn, v, fq, co, fr, cp, fs, ft, ay, l, bl, cq, fu int32
	var bm, cr, fv, cs, fw, fx, f, az, ct, cu, fy, aA, fz, fA, fB, cv int32
	var fC, fD, cw, fE, cx, fF, fG, k, bn, fH, fI, fJ, cy, cz, w, fK int32
	var cA, cB, fL, fM, fN, fO, cC, g, fP, cD, cE, x, cF, cG, cH, aB int32
	var fQ, y, cI, fR, aC, bo, cJ, cK, cL, cM, aa, J, cN, cO, bp, ab int32
	var cP, cQ, cR, cS, cT, cU, cV, cW, cX, aD, fS, bq, z, fT, cY, br int32
	var cZ, bs, c0, fU, A, B, C, fV, c1, fW, c2, fX, fY, D, fZ, f0 int32
	var c3, bt, bu, f1, f2, c4, c5, f3, f4, ac, c6, f5, c7, f6, c8, f7 int32
	var f8, aE, f9, aF, ga, gb, n, gc, gd, c9, bv, da, ge, gf, gg, gh int32
	var gi, ad, gj, gk, db, dc, gl, gm, gn, gp, gq, d, gr, gs, dd, de int32
	var gt, df, gu, dg, gv, ae, gw, dh, gx, gy, gz, bw, gA, gB, gC, di int32
	var dj, dk, gD, dl, gE, aG, bx, gF, dm, dn, gG, do, dp, af, dq, by int32
	var bz, bA, gH, gI, bB, dr, gJ, bC, gK, gL, gM, ds, dt, du, gN, gO int32
	var gP, gQ, gR, gS, dv, gT, dw, gU, gV, gW, gX, gY, dx, gZ, g0, g1 int32
	var g2, g3, g4, p, g5, g6, dy, g7, g8, g9, dz, ha, hb, dA, dB, dC int32
	var hc, hd, dD, he, hf, dE, hg, hh, hi, hj, dF, dG, ag, bD, hk, hl int32
	var bE, hm, hn, bF, ho, hp, E, dH, e, hq, dI, dJ, dK, dL, dM, dN int32
	var K, L, dO, dP, dQ, dR, dS, dT, dU, hr, dV, hs, dW, ht, hu, hv int32
	var dX, hw, hx, hy, hz, N, dY, dZ, d0, d1, q, r, F, G, hA, hB int32
	var d2, bG, bH, bI, ah, o, d3, d4, d5, d6, hC, hD, hE, hF, hG, bJ int32
	var d7, d8, hH, bK, hI, hJ, O, P, Q, d9, ea, hK, bL, hL, ai, eb int32
	var ec, hM, hN, hO, bM, s, hP, hQ, aH, aI, ed, ee, ef, eg, aj, R int32
	var eh, ei, hR, H, ej, ek, el, em, en, eo, ep, eq, hS, S, ak, T int32
	var U, I, V, W, X, aJ, er, es, bN, bO, bP, al, bQ, bR, aK, et int32
	var eu, aL, ev, ew, ex, am, an, ao, j, ap, aq, ey, ez, eA, eB, eC int32
	var eD, eE, eF, aM, eG, eH, aN, eI, eJ, aO, eK, eL, aP, eM, eN, aQ int32
	var eO, eP, aR, eQ, eR, ar, aS, hT, hU, hV, aT, eS, eT, aU, eU, eV int32
	var aV, eW, eX, aW, eY, eZ, aX, e0, e1, aY, e2, e3, e4, as, at int32
	var bS, hW, hX, hY int64
	var hZ, h0, au, av float64
	_, _, _ = fi, fl, hV
	e5 = m.G0
	b = e5 - 160
	m.G0 = b
	bS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bS
	aw = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e6
	hW = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hY
	if l3 == 0 {
		goto P
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aZ < 0 {
		goto o
	}
	if aZ == 0 {
		goto P
	}
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto T
	case 4:
		goto U
	case 5:
		goto V
	case 6:
		goto aB
	default:
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 8074
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y + 27538
	fi = base.B2i32(l2 < 5)
	if l2 < 5 {
		goto aD
	}
	cb = Y + 6718
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cb
	if l2 < 5 {
		goto aF
	}
	cc = 6
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cc
	fj = m.G15
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_Format(m, fk, Y+124398, b)
	a = m.M
k:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aU == 0 {
		goto p
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eU {
		goto p
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eV
	if eV != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
p:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aV == 0 {
		goto q
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eW {
		goto q
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eX
	if eX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
q:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aW == 0 {
		goto r
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eY {
		goto r
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eZ
	if eZ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
r:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aX == 0 {
		goto s
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < e0 {
		goto s
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = e1
	if e1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
s:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aY == 0 {
		goto t
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e2 {
		goto t
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = e3
	if e3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
t:
	e4 = m.G1
	Fn1486(m, e4+8036, 232, e4+4243)
	a = m.M
	as = b
	at = 0
l:
	m.G0 = as + 160
	return at
o:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aT == 0 {
		goto k
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eS {
		goto k
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eT
	if eT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto k
f:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aS + 8074
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aS + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS + 27538
	hT = m.G15
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_Format(m, hU, aS+124398, b+48)
	a = m.M
	goto o
c:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+120))
	h = *(*int32)(unsafe.Add(a, uint32(b)+112))
	u = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = u
	cd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cd {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cd + 1
aH:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ce
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	i = m.Env.PyObject_VectorcallMethod(m, fn, b+80, int32(-2147483647), ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = i
	cf = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cf {
		goto W
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cg
	if cg != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
W:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bj
	ch = 252
	if i == bj {
		ag = bj
		goto g
	}
	ci = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ci {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ci + 1
aI:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cj
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	Z = m.Env.PyObject_VectorcallMethod(m, fp, b+80, int32(-2147483647), cj)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(i)))
	if ck < 1073741824 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
u:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = v
	if Z == v {
		ag = v
		goto g
	}
	fq = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[27])))
	fr = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(fr)+72))
	if cp == 0 {
		goto aK
	}
	fs = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, bi, co)
	a = m.M
	ay = fs
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ay
	if ay == 0 {
		goto X
	}
	l = m.Env.PyList_New(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l
	if l == 0 {
		goto X
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(bl))) = Z
	cq = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cq {
		bm = bl
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cq + 1
	fu = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bm = fu
aM:
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = bh
	cr = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cr {
		cs = bm
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cr + 1
	fv = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cs = fv
aN:
	*(*int32)(unsafe.Add(a, uint32(cs)+12)) = bg
	fw = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[28])))
	f = m.Env.PyUnicode_Join(m, fx, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = f
	az = 0
	if f == az {
		T = az
		U = az
		I = b
		V = az
		W = v
		X = ch
		goto h
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ct {
		goto Y
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cu
	if cu != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	fy = m.G17
	aA = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < aA {
		goto Z
	}
	fz = m.G17
	*(*int32)(unsafe.Add(a, uint32(fz))) = aA + 1
	if aA == 1073741823 {
		goto Z
	}
	fA = m.G17
	*(*int32)(unsafe.Add(a, uint32(fA))) = aA + 2
Z:
	fB = m.G5
	cv = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < cv {
		goto aO
	}
	fC = m.G5
	*(*int32)(unsafe.Add(a, uint32(fC))) = cv + 1
aO:
	fD = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[29])))
	fE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(fE)+72))
	if cx == 0 {
		goto aP
	}
	fF = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, h, cw)
	a = m.M
	k = fF
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = k
	bn = 258
	fH = m.G5
	fI = m.G17
	if k == 0 {
		S = fI
		ak = fH
		goto i
	}
	fJ = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[30])))
	w = m.Env.X_PyType_Lookup(m, cy, cz)
	a = m.M
	if w == 0 {
		goto aR
	}
	fK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(fK)+136))
	if cA != 0 {
		goto aS
	}
	cB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cB {
		g = w
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cB + 1
	g = w
aa:
	fP = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[31])))
	x = m.Env.X_PyType_Lookup(m, cD, cE)
	a = m.M
	if x == 0 {
		goto aT
	}
	cF = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+136))
	if cG != 0 {
		goto aU
	}
	cH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cH {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cH + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = x
	y = x
	cI = cF
aW:
	fR = m.G12
	if cI == fR {
		goto aX
	}
	aa = y
	J = 0
	cN = b + 84
	cO = -2147483648
aY:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	ab = Fn1478(m, aa, cN, cO, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ab
	if J == bp {
		goto v
	}
	cP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cP {
		goto v
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cQ
	if cQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
v:
	cR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cR {
		goto ab
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cS
	if cS != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ab:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cT
	if ab == cT {
		goto w
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cU {
		goto ac
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cV
	if cV != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	cW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cW {
		goto ad
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cX
	if cX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ad:
	aD = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fS = *(*int32)(unsafe.Add(a, uint32(aD)+92))
	bq = fS
aZ:
	z = *(*int32)(unsafe.Add(a, uint32(bq)))
	if z == 0 {
		goto a0
	}
	fT = m.G5
	if z != fT {
		goto a1
	}
a0:
	cY = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	if cY != 0 {
		bq = cY
		goto aZ
	}
	br = 0
	A = br
	B = br
	C = br
a2:
	fV = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[32])))
	fW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if c2 == 0 {
		goto a3
	}
	fX = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, h, c1)
	a = m.M
	D = fX
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = D
	fZ = m.G17
	f0 = m.G5
	c3 = 260
	bt = 0
	if D == bt {
		q = fZ
		r = f0
		F = bt
		G = c3
		goto d
	}
	bu = m.Env.PySequence_Contains(m, D, f)
	a = m.M
	f1 = m.G17
	f2 = m.G5
	if bu < 0 {
		q = f1
		r = f2
		F = bt
		G = c3
		goto d
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c4 {
		goto ae
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c5
	if c5 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ae:
	f3 = m.G17
	f4 = m.G18
	if bu == 1 {
		goto a5
	}
	ac = f3
a6:
	c6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c6 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = c6 + 1
a7:
	f5 = m.G17
	c7 = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < c7 {
		goto af
	}
	f6 = m.G17
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(f6))) = c8
	if c8 != 0 {
		goto af
	}
	f7 = m.G17
	m.Env.X_Py_Dealloc(m, f7)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	f8 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[32])))
	f9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(f9)+72))
	if bu != 1 {
		goto a8
	}
	if aF == 0 {
		goto a9
	}
	ga = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, h, aE)
	a = m.M
	n = ga
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = n
	gc = m.G18
	gd = m.G5
	c9 = 262
	bv = 0
	if n == bv {
		q = gc
		r = gd
		F = bv
		G = c9
		goto d
	}
	da = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ge = m.G16
	if da == ge {
		goto bb
	}
	gf = m.G35
	if da != gf {
		goto bc
	}
bb:
	gg = m.Env.PyDict_GetItemRef(m, n, f, b+80)
	a = m.M
	if gg != 0 {
		goto j
	}
	gh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(gh)+87)))
	if gi&4 == 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	ad = m.Env.PyTuple_Pack(m, int32(1), b+32)
	a = m.M
	if ad == 0 {
		goto j
	}
	gj = m.G36
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	m.Env.PyErr_SetObject(m, gk, ad)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < db {
		goto j
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dc
	if dc != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	gl = *(*int32)(unsafe.Add(a, uint32(b)+80))
	d = gl
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	gr = m.G18
	gs = m.G5
	if d == 0 {
		q = gr
		r = gs
		F = bv
		G = c9
		goto d
	}
	dd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dd {
		goto ah
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = de
	if de != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	gt = m.G5
	df = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < df {
		goto ai
	}
	gu = m.G5
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(gu))) = dg
	if dg != 0 {
		goto ai
	}
	gv = m.G5
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
ai:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gw = m.G10
	if ae != gw {
		goto be
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gx = m.G10
	if dh != gx {
		goto bf
	}
	hZ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	h0 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	gy = m.G18
	if base.F64_eq(h0, hZ) != 0 {
		goto e
	}
	e = gy
a:
	hq = m.G17
	dI = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < dI {
		K = e
		L = d
		goto m
	}
	dJ = m.G17
	dK = dI + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dK
	if dK != 0 {
		K = e
		L = d
		goto m
	}
	dL = e
	dM = d
	dN = dJ
bg:
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
	K = dL
	L = dM
m:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dO
	if B == dO {
		goto x
	}
	dP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dP {
		goto x
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dQ
	if dQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	if A == 0 {
		goto y
	}
	dR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dR {
		goto y
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dS
	if dS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
y:
	if C == 0 {
		goto z
	}
	dT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dT {
		goto z
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dU
	if dU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
z:
	hr = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[33])))
	hs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(hs)+64))
	if dW != 0 {
		goto bh
	}
	ht = m.Env.PyObject_Call(m, g, dV, int32(0))
	a = m.M
	N = ht
aj:
	dY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dY {
		goto ak
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dZ
	if dZ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ak:
	if N != 0 {
		goto bi
	}
	T = ac
	U = L
	I = b
	V = K
	W = f
	X = bn
h:
	aJ = *(*int32)(unsafe.Add(a, uint32(I)+156))
	if aJ == 0 {
		goto A
	}
	er = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < er {
		goto A
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = es
	if es != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
A:
	bN = T
	bO = U
	bP = W
	al = I
	bQ = V
	bR = X
al:
	aK = *(*int32)(unsafe.Add(a, uint32(al)+152))
	if aK == 0 {
		goto B
	}
	et = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < et {
		goto B
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eu
	if eu != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
B:
	aL = *(*int32)(unsafe.Add(a, uint32(al)+148))
	if aL == 0 {
		goto C
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ev {
		goto C
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ew
	if ew != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
C:
	ex = m.G1
	Fn1486(m, ex+8036, bR, ex+4243)
	a = m.M
	am = bN
	an = bO
	ao = bP
	j = al
	ap = 0
	aq = bQ
bj:
	if ao == 0 {
		goto D
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ey {
		goto D
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ez
	if ez != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
D:
	if am == 0 {
		goto E
	}
	eA = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eA {
		goto E
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eB
	if eB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
E:
	if aq == 0 {
		goto F
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eC {
		goto F
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eD
	if eD != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
F:
	if an == 0 {
		goto G
	}
	eE = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eE {
		goto G
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eF
	if eF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
G:
	aM = *(*int32)(unsafe.Add(a, uint32(j)+112))
	if aM == 0 {
		goto H
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eG {
		goto H
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eH
	if eH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
H:
	aN = *(*int32)(unsafe.Add(a, uint32(j)+116))
	if aN == 0 {
		goto I
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eI {
		goto I
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eJ
	if eJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
I:
	aO = *(*int32)(unsafe.Add(a, uint32(j)+120))
	if aO == 0 {
		goto J
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eK {
		goto J
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eL
	if eL != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
J:
	aP = *(*int32)(unsafe.Add(a, uint32(j)+124))
	if aP == 0 {
		goto K
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eM {
		goto K
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eN
	if eN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if aQ == 0 {
		goto L
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eO {
		goto L
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eP
	if eP != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
L:
	aR = *(*int32)(unsafe.Add(a, uint32(j)+132))
	if aR == 0 {
		as = j
		at = ap
		goto l
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eQ {
		as = j
		at = ap
		goto l
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eR
	if eR != 0 {
		as = j
		at = ap
		goto l
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	as = j
	at = ap
	goto l
P:
	switch l2 + -5 {
	case 0:
		ba = 0
		goto am
	case 1:
		goto bk
	default:
		goto aC
	}
Q:
	e7 = m.G1
	bZ = 0
	e8 = Fn1535(m, l3, l1+l2<<2, b+80, b+112, l2, aZ, e7+8074, bZ)
	a = m.M
	if e8 < bZ {
		goto o
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if b0 != 0 {
		t = b0
		goto bl
	}
	e9 = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < b1 {
		goto bm
	}
	fa = m.G5
	*(*int32)(unsafe.Add(a, uint32(fa))) = b1 + 1
bm:
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b2
	t = b2
bl:
	if 4 < uint32(l2) {
		c = t
		goto c
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if fb != 0 {
		goto bn
	}
	ar = l2
	goto f
R:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bY {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bY + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a5
	goto Q
S:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bX {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bX + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a4
	goto R
T:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bW {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bW + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a3
	goto S
U:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bV {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bV + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a2
	goto T
V:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bU {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bU + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a1
	goto U
aB:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bT {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bT + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a0
	goto V
bn:
	a6 = l2 + 1
	if a6 == 5 {
		c = t
		goto c
	}
	fc = *(*int32)(unsafe.Add(a, uint32(b+112+a6<<2)))
	if fc == 0 {
		ar = a6
		goto f
	}
	a7 = l2 + 2
	if a7 == 5 {
		c = t
		goto c
	}
	fd = *(*int32)(unsafe.Add(a, uint32(b+112+a7<<2)))
	if fd == 0 {
		ar = a7
		goto f
	}
	a8 = l2 + 3
	if a8 == 5 {
		c = t
		goto c
	}
	fe = *(*int32)(unsafe.Add(a, uint32(b+112+a8<<2)))
	if fe == 0 {
		ar = a8
		goto f
	}
	a9 = l2 + 4
	if a9 == 5 {
		c = t
		goto c
	}
	ff = *(*int32)(unsafe.Add(a, uint32(b+112+a9<<2)))
	if ff == 0 {
		ar = a9
		goto f
	}
	c = t
	goto c
am:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < b4 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = b4 + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < b5 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = b5 + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < b6 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = b6 + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < b7 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = b7 + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	b8 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < b8 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = b8 + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bf
	if ba != 0 {
		c = ba
		goto c
	}
	fg = m.G5
	b9 = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < b9 {
		goto bz
	}
	fh = m.G5
	*(*int32)(unsafe.Add(a, uint32(fh))) = b9 + 1
bz:
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ca
	c = ca
	goto c
bk:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < b3 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = b3 + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ax
	ba = ax
	goto am
aD:
	cb = Y + 7192
	goto aE
aF:
	cc = 5
	goto aG
i:
	T = S
	U = ak
	I = b
	V = S
	W = f
	X = bn
	goto h
an:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d9
	ea = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[34])))
	bL = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[35])))
	hL = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, hK, bL, hL)
	a = m.M
	if ai == d9 {
		goto bB
	}
	eb = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eb {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = eb + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ai
	s = ai
bD:
	hP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hQ = m.G12
	if hP == hQ {
		goto bE
	}
	aj = s
	R = 0
	eh = -2147483648
	ei = b + 80 | 4
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R
	hR = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[36])))
	if H == 0 {
		goto bG
	}
	ej = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ej {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ej + 1
bH:
	ek = m.Env.PyObject_Vectorcall(m, aj, ei, eh, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ek
	if R == 0 {
		goto M
	}
	el = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < el {
		goto M
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = em
	if em != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	en = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < en {
		goto ao
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eo
	if eo != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ao:
	ep = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ep {
		goto ap
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eq
	if eq != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if ek != 0 {
		goto bI
	}
bG:
	T = O
	U = P
	I = b
	V = Q
	W = f
	X = 267
	goto h
d:
	Fn1467(m, F)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn1467(m, hA)
	a = m.M
	hB = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn1467(m, hB)
	a = m.M
	d2 = m.G1
	Fn1486(m, d2+8036, G, d2+4243)
	a = m.M
	Fn1541(m, aD, b+156, b+152, b+148)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bI
	ah = m.Env.PyTuple_FromArray(m, b+80, int32(3))
	a = m.M
	if ah == 0 {
		goto N
	}
	o = Fn1531(m, g, ah, 0)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d3 {
		goto aq
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d4
	if d4 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aq:
	d5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < d5 {
		goto ar
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = d6
	if d6 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ar:
	if o == 0 {
		goto N
	}
	hC = m.G18
	if o == hC {
		goto as
	}
	hD = m.G17
	if o == hD {
		goto as
	}
	hE = m.G5
	if o != hE {
		goto bJ
	}
as:
	hF = m.G18
	bJ = base.B2i32(o == hF)
bK:
	d7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d7 {
		goto at
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d8
	if d8 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
at:
	if bJ < 0 {
		goto N
	}
	if bJ != 0 {
		goto bL
	}
	hH = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn1542(m, hH, bG, bH, bI)
	a = m.M
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bK
N:
	Fn1543(m, aD, B, A, C)
	a = m.M
	hI = m.G17
	T = q
	U = r
	I = b
	V = hI
	W = f
	X = bn
	goto h
n:
	dH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dH {
		e = E
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = dH + 1
	e = E
	goto a
au:
	hp = m.G17
	E = hp
	goto n
O:
	ho = m.G18
	if bF != 0 {
		E = ho
		goto n
	}
	goto au
e:
	hn = m.G17
	e = hn
	goto a
b:
	bE = m.Env.PyObject_RichCompare(m, d, c, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bE
	hm = m.G18
	if bE != 0 {
		e = bE
		goto a
	}
	q = hm
	r = d
	F = 0
	G = 263
	goto d
bM:
	hk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	hl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bF = hk - hl
	goto O
g:
	bD = 0
	T = bD
	U = bD
	I = b
	V = bD
	W = ag
	X = ch
	goto h
aJ:
	bk = ck + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bk
	if bk == 0 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	cm = bk
bO:
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cn
	if cn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto u
bN:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	cl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cl {
		goto u
	}
	cm = cl
	goto bO
aK:
	ft = m.Env.PyObject_GetAttr(m, bi, co)
	a = m.M
	ay = ft
	goto aL
X:
	dF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dF {
		ag = v
		goto g
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dG
	if dG != 0 {
		ag = v
		goto g
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	ag = v
	goto g
aP:
	fG = m.Env.PyObject_GetAttr(m, h, cw)
	a = m.M
	k = fG
	goto aQ
av:
	hi = m.G5
	hj = m.G17
	S = hj
	ak = hi
	goto i
aS:
	fN = m.G5
	fO = m.G17
	cC = m.T0[cA].(func(*base.Module, int32, int32, int32) int32)(m, w, k, cy)
	a = m.M
	if cC == 0 {
		S = fO
		ak = fN
		goto i
	}
	g = cC
	goto aa
aR:
	fL = m.G4
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	m.Env.PyErr_SetObject(m, fM, cz)
	a = m.M
	goto av
w:
	dD = *(*int32)(unsafe.Add(a, uint32(g)))
	he = m.G5
	hf = m.G17
	if 1073741823 < dD {
		S = hf
		ak = he
		goto i
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dE
	hg = m.G5
	hh = m.G17
	if dE != 0 {
		S = hh
		ak = hg
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto av
aT:
	hc = m.G4
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	m.Env.PyErr_SetObject(m, hd, cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	goto w
aU:
	aB = m.T0[cG].(func(*base.Module, int32, int32, int32) int32)(m, x, k, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aB
	if aB == 0 {
		goto w
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	y = aB
	cI = fQ
	goto aW
aX:
	aC = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cJ {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cJ + 1
bP:
	cK = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cK {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cK + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aC
	cL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cL {
		goto aw
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cM
	if cM != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aw:
	aa = aC
	J = bo
	cN = b + 80
	cO = 1
	goto aY
a1:
	cZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cZ {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cZ + 1
bR:
	bs = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < c0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = c0 + 1
bS:
	fU = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	A = z
	B = bs
	C = fU
	goto a2
a3:
	fY = m.Env.PyObject_GetAttr(m, h, c1)
	a = m.M
	D = fY
	goto a4
a5:
	ac = f4
	goto a6
a8:
	if aF == 0 {
		goto bT
	}
	g3 = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, h, aE)
	a = m.M
	p = g3
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = p
	g5 = m.G17
	g6 = m.G5
	dy = 265
	if p != 0 {
		goto bV
	}
	q = g5
	r = g6
	F = 0
	G = dy
	goto d
a9:
	gb = m.Env.PyObject_GetAttr(m, h, aE)
	a = m.M
	n = gb
	goto ba
bc:
	gq = m.Env.PyObject_GetItem(m, n, f)
	a = m.M
	d = gq
	goto ag
j:
	gp = *(*int32)(unsafe.Add(a, uint32(b)+80))
	d = gp
	goto ag
bd:
	gm = m.G36
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	m.Env.PyErr_SetObject(m, gn, f)
	a = m.M
	goto j
be:
	gD = m.G26
	if ae != gD {
		goto bW
	}
	if d == c {
		goto e
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gE = m.G26
	if dl != gE {
		goto bX
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aG != bx {
		goto bY
	}
	af = int32(uint32(aG) >> 3)
bZ:
	if af == 0 {
		goto au
	}
	if af == 1 {
		goto bM
	}
	dq = af<<2 + 8
	by = af
	bz = d + dq
	bA = c + dq
b0:
	gH = *(*int32)(unsafe.Add(a, uint32(bz)))
	gI = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = gH - gI
	if uint32(by) < 2 {
		bF = bB
		goto O
	}
	dr = -4
	if bB == 0 {
		by = by + -1
		bz = bz + dr
		bA = bA + dr
		goto b0
	}
	bF = bB
	goto O
bf:
	gz = m.G26
	if dh != gz {
		goto b
	}
	au = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(bw) {
		goto b1
	}
	gA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gB = m.G18
	if base.F64_eq(au, base.F64_convert_i32_s(gA*(1-bw&3))) != 0 {
		goto e
	}
	e = gB
	goto a
b1:
	gC = m.G18
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(au)<<1) {
		e = gC
		goto a
	}
	di = bw & 3
	if base.F64_ge(au, float64(0)) == 0 {
		goto b2
	}
	dj = m.G18
	if 1 < uint32(di) {
		e = dj
		goto a
	}
	if base.F64_lt(au, float64(1.073741824e+09)) == 0 {
		goto b
	}
	e = dj
	goto a
b2:
	dk = m.G18
	if di == 0 {
		e = dk
		goto a
	}
	if base.F64_gt(au, float64(-1.073741824e+09)) == 0 {
		goto b
	}
	e = dk
	goto a
bW:
	gN = m.G27
	if ae != gN {
		goto b3
	}
	if d == c {
		goto e
	}
	gO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gP = m.G27
	if gO != gP {
		goto b
	}
	gQ = m.G18
	gR = m.G17
	gS = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	if gS != 0 {
		goto b4
	}
	dv = gQ
b5:
	e = dv
	goto a
bX:
	gJ = m.G10
	if dl != gJ {
		goto b
	}
	av = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bC) {
		goto b6
	}
	gK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gL = m.G18
	if base.F64_ne(av, base.F64_convert_i32_s(gK*(1-bC&3))) != 0 {
		e = gL
		goto a
	}
	goto e
bY:
	gF = m.G18
	dm = 3
	dn = aG & dm
	if dn != bx&dm {
		E = gF
		goto n
	}
	gG = m.G18
	do = 3
	dp = int32(uint32(aG) >> (uint(do) % 32))
	if base.B2i32(dp-int32(uint32(bx)>>(uint(do)%32)) != 0)&base.B2i32(dn != 1) != 0 {
		E = gG
		goto n
	}
	af = dp
	goto bZ
b6:
	gM = m.G18
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(av)<<1) {
		e = gM
		goto a
	}
	ds = bC & 3
	if base.F64_ge(av, float64(0)) == 0 {
		goto b7
	}
	dt = m.G18
	if 1 < uint32(ds) {
		e = dt
		goto a
	}
	if base.F64_lt(av, float64(1.073741824e+09)) != 0 {
		e = dt
		goto a
	}
	goto b
b7:
	du = m.G18
	if ds == 0 {
		e = du
		goto a
	}
	if base.F64_gt(av, float64(-1.073741824e+09)) == 0 {
		goto b
	}
	e = du
	goto a
b3:
	gT = m.G31
	if ae != gT {
		goto b8
	}
	if d == c {
		goto e
	}
	dw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gU = m.G31
	if dw != gU {
		goto b9
	}
	gV = Fn1553(m, d, c)
	a = m.M
	e = gV
	goto a
b4:
	dv = gR
	goto b5
b8:
	gY = m.G32
	if ae != gY {
		goto b
	}
	if d == c {
		goto e
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gZ = m.G32
	if dx != gZ {
		goto ca
	}
	g0 = Fn1555(m, d, c)
	a = m.M
	e = g0
	goto a
b9:
	gW = m.G32
	if dw != gW {
		goto b
	}
	gX = Fn1554(m, d, c)
	a = m.M
	e = gX
	goto a
ca:
	g1 = m.G31
	if dx != g1 {
		goto b
	}
	g2 = Fn1556(m, d, c)
	a = m.M
	e = g2
	goto a
bT:
	g4 = m.Env.PyObject_GetAttr(m, h, aE)
	a = m.M
	p = g4
	goto bU
bV:
	g7 = m.Env.PyObject_SetItem(m, p, f, c)
	a = m.M
	g8 = m.G17
	g9 = m.G5
	if g7 < 0 {
		q = g8
		r = g9
		F = p
		G = dy
		goto d
	}
	dz = *(*int32)(unsafe.Add(a, uint32(p)))
	ha = m.G17
	hb = m.G5
	if 1073741823 < dz {
		K = ha
		L = hb
		goto m
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dA
	dB = m.G17
	dC = m.G5
	if dA != 0 {
		K = dB
		L = dC
		goto m
	}
	dL = dB
	dM = dC
	dN = p
	goto bg
bh:
	hu = m.G1
	hv = m.Env.Py_EnterRecursiveCall(m, hu+12755)
	a = m.M
	if hv != 0 {
		goto ax
	}
	dX = m.T0[dW].(func(*base.Module, int32, int32, int32) int32)(m, g, dV, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dX != 0 {
		N = dX
		goto aj
	}
	hw = m.Env.PyErr_Occurred(m)
	a = m.M
	if hw != 0 {
		goto ax
	}
	hx = m.G1
	hy = m.G20
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	m.Env.PyErr_SetString(m, hz, hx+51292)
	a = m.M
ax:
	N = 0
	goto aj
bi:
	d0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d0 {
		goto ay
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d1
	if d1 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ay:
	O = ac
	P = L
	Q = K
	goto an
bL:
	Fn1467(m, bG)
	a = m.M
	Fn1467(m, bH)
	a = m.M
	Fn1467(m, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	Fn1543(m, aD, B, A, C)
	a = m.M
	hJ = m.G17
	O = q
	P = r
	Q = hJ
	goto an
bJ:
	hG = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	bJ = hG
	goto bK
bB:
	ec = m.Env.PyErr_Occurred(m)
	a = m.M
	if ec == 0 {
		goto az
	}
	hM = m.G22
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = m.Env.PyErr_GivenExceptionMatches(m, ec, hN)
	a = m.M
	if hO != 0 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	bN = O
	bO = P
	bP = f
	al = b
	bQ = Q
	bR = 267
	goto al
az:
	bM = Fn1488(m, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bM
	if bM == 0 {
		bN = O
		bO = P
		bP = f
		al = b
		bQ = Q
		bR = 267
		goto al
	}
	s = bM
	goto bD
cb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto az
bE:
	aH = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ed {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = ed + 1
cc:
	ee = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ee {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = ee + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aI
	ef = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ef {
		goto aA
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eg
	if eg != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aA:
	aj = aI
	R = aH
	eh = 1
	ei = b + 80
	goto bF
bI:
	hS = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	am = O
	an = P
	ao = f
	j = b
	ap = hS
	aq = Q
	goto bj
}
func Fn3135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fZ, b, b5, f0, aK, bk, b6, bl, b7, f1, f2, bm, b8, bn, bo, bp int32
	var bq, b9, br, ca, bs, f3, cb, cc, cd, bt, ce, f4, bu, cf, cg, f5 int32
	var ch, bv, bw, ci, f6, cj, ck, bx, aa, ab, f7, f8, f9, ga, cl, by int32
	var cm, bz, cn, aL, gb, gc, gd, co, d, ge, gf, gg, ac, cp, gh, gi int32
	var c, aM, am, cq, cr, ad, y, gj, bA, F, gk, cs, bB, ct, bC, cu int32
	var gl, bD, ae, af, cv, gm, bE, gn, an, cw, cx, gp, gq, gr, cy, i int32
	var cz, gs, bF, gt, ao, cA, cB, gu, gv, gw, cC, t, gx, cD, gy, cE int32
	var gz, gA, f, cF, cG, bG, gB, cH, gC, gD, gE, gF, gG, gH, gI, gJ int32
	var gK, gL, gM, aN, G, gN, gO, ap, cI, cJ, gP, gQ, bH, bI, cK, cL int32
	var cM, cN, cO, ag, aq, cP, ar, cQ, cR, cS, cT, cU, cV, gR, gS, bJ int32
	var bK, cW, cX, cY, cZ, ah, as, c0, c1, gT, p, c2, c3, c4, c5, c6 int32
	var c7, c8, gU, bL, gV, at, c9, da, gW, gX, gY, db, aO, dc, dd, de int32
	var df, dg, dh, bM, di, j, dj, gZ, bN, g0, au, dk, dl, g1, g2, g3 int32
	var dm, u, dn, bO, g4, do, g5, g6, g7, g8, g9, ha, hb, hc, hd, he int32
	var hf, aP, dp, H, hg, hh, I, dq, dr, hi, hj, ai, J, ds, dt, du int32
	var dv, hk, dw, bP, hl, dx, av, K, dy, dz, aw, dA, L, dB, dC, dD int32
	var dE, dF, dG, dH, dI, N, aQ, dJ, dK, dL, q, dM, dN, dO, dP, hm int32
	var hn, z, dQ, bQ, dR, dS, dT, dU, ho, hp, ax, ay, dV, dW, bR, bS int32
	var dX, dY, A, O, aR, aS, dZ, az, d0, d1, d2, d3, hq, hr, bT, bU int32
	var d4, d5, d6, d7, d8, aA, aj, d9, ea, eb, ec, ed, ee, ef, eg, eh int32
	var ei, ej, ek, bV, bW, el, em, hs, ht, hu, hv, hw, aT, aU, aV, en int32
	var ak, P, Q, R, eo, ep, eq, er, es, et, eu, ev, n, ew, ex, S int32
	var ey, ez, eA, eB, eC, g, r, eD, hx, aB, T, B, hy, eE, hz, hA int32
	var hB, hC, hD, bX, eF, bY, eG, hE, eH, bZ, eI, hF, hG, b0, eJ, h int32
	var eK, eL, hH, eM, k, eN, o, eO, eP, eQ, eR, aC, eS, eT, eU, eV int32
	var v, l, e, eW, eX, eY, hI, b1, hJ, aD, eZ, e0, hK, hL, hM, e1 int32
	var w, hN, e2, hO, e3, hP, hQ, x, e4, e5, e6, hR, hS, b2, b3, e7 int32
	var e8, e9, fa, aE, al, fb, fc, hT, hU, aW, fd, fe, ff, fg, fh, fi int32
	var fj, hV, hW, aX, fk, fl, fm, fn, aY, aF, fo, fp, C, D, fq, fr int32
	var fs, ft, fu, aZ, a0, a1, a2, a3, fv, a4, fw, fx, fy, fz, fA, fB int32
	var a5, a6, a7, a8, a9, ba, fC, fD, U, V, bb, aG, W, fE, fF, fG int32
	var fH, fI, fJ, fK, b4, bc, bd, be, fL, fM, X, Y, Z, fN, fO, E int32
	var s, bf, fP, fQ, bg, fR, fS, aH, bh, hX, hY, hZ, fT, h0, h1, h2 int32
	var bi, fU, fV, bj, fW, fX, fY, aI, aJ int32
	var h3 int64
	_, _, _, _, _ = gd, hw, hW, hZ, h2
	fZ = m.G0
	b = fZ - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	b5 = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f0
	h3 = *(*int64)(unsafe.Add(a, uint32(b5)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h3
	if l3 == 0 {
		goto O
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aK < 0 {
		goto e
	}
	if aK == 0 {
		goto O
	}
	switch l2 {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		goto aM
	default:
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL + 44290
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aL + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aL + 27538
	gb = m.G15
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = m.Env.PyErr_Format(m, gc, aL+124398, b+16)
	a = m.M
h:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bj == 0 {
		goto o
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fW {
		goto o
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fX
	if fX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
o:
	fY = m.G1
	Fn3097(m, fY+44260, 17, fY+1847)
	a = m.M
	aI = 0
	aJ = b
i:
	m.G0 = aJ + 128
	return aI
e:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bi == 0 {
		goto h
	}
	fU = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fU {
		goto h
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fV
	if fV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	goto h
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bq
	fT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fT + 44290
	h0 = m.G15
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = m.Env.PyErr_Format(m, h1, fT+124813, b+80)
	a = m.M
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bh + 44290
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bh + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bh + 27538
	hX = m.G15
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = m.Env.PyErr_Format(m, hY, bh+124398, b+48)
	a = m.M
	goto e
aP:
	aH = aa + 2
	goto f
aQ:
	aH = aa + 3
	goto f
j:
	co = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ge = *(*int32)(unsafe.Add(a, uint32(b)+96))
	gf = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[40])))
	ac = Fn3091(m, gg, b+112, 1)
	a = m.M
	if ac != 0 {
		goto aR
	}
	cp = m.G1
	Fn3097(m, cp+44260, 19, cp+1847)
	a = m.M
	E = 0
	s = b
k:
	bf = *(*int32)(unsafe.Add(a, uint32(s)+96))
	if bf == 0 {
		goto p
	}
	fP = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fP {
		goto p
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fQ
	if fQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
p:
	bg = *(*int32)(unsafe.Add(a, uint32(s)+100))
	if bg == 0 {
		aI = E
		aJ = s
		goto i
	}
	fR = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fR {
		aI = E
		aJ = s
		goto i
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fS
	if fS != 0 {
		aI = E
		aJ = s
		goto i
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	aI = E
	aJ = s
	goto i
aS:
	if cd != -1 {
		goto aO
	}
	goto e
O:
	if l2 != 2 {
		goto aN
	}
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	cm = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cm {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cm + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cn {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cn + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bz
	goto j
P:
	f1 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(f1)+87)))
	if f2&4 == 0 {
		goto aV
	}
	bm = l2 << 2
	b8 = l1 + bm
	bn = b + 112 + bm
	bo = 0
aW:
	bp = bo << 2
	bq = *(*int32)(unsafe.Add(a, uint32(l3+16+bp)))
	b9 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if b9 == 0 {
		goto aX
	}
	br = bn + 4
	ca = b9
	bs = b + 96 + bm
aY:
	f3 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if f3 == bq {
		goto aZ
	}
	cb = 4
	cc = *(*int32)(unsafe.Add(a, uint32(br)))
	if cc != 0 {
		br = br + cb
		ca = cc
		bs = bs + cb
		goto aY
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	cd = Fn3136(m, bq, b+112, bn, b+108)
	a = m.M
	if cd != 1 {
		goto aS
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b8+bp)))
	ce = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ce {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = ce + 1
a0:
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b+96+f4<<2))) = bt
a1:
	cg = bo + 1
	if cg != aK {
		bo = cg
		goto aW
	}
a2:
	if 1 < l2 {
		goto j
	}
	ch = (2 - l2) & 3
	if ch == 0 {
		bx = l2
		goto a3
	}
	bv = l2
	bw = b + 96 + l2<<2
	ci = ch
a4:
	f6 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if f6 == 0 {
		aH = bv
		goto f
	}
	cj = bv + 1
	ck = ci + -1
	if ck != 0 {
		bv = cj
		bw = bw + 4
		ci = ck
		goto a4
	}
	bx = cj
a3:
	if uint32(l2+1) < 3 {
		goto j
	}
	aa = bx
	ab = b + 96 + bx<<2
a5:
	f7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if f7 == 0 {
		aH = aa
		goto f
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if f8 != 0 {
		goto a6
	}
	aH = aa + 1
	goto f
Q:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	b7 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < b7 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = b7 + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bl
	goto P
aM:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < b6 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = b6 + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bk
	goto Q
aV:
	f5 = Fn3137(m, l3, b+112, b+96, l2, aK)
	a = m.M
	if f5 < 0 {
		goto e
	}
	goto a2
aZ:
	bu = *(*int32)(unsafe.Add(a, uint32(b8+bp)))
	cf = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cf {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cf + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu
	goto a1
a6:
	f9 = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if f9 == 0 {
		goto aP
	}
	ga = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	if ga == 0 {
		goto aQ
	}
	cl = aa + 4
	if cl != 2 {
		aa = cl
		ab = ab + 16
		goto a5
	}
	goto j
aR:
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[39])))
	c = Fn3092(m, ac, gi)
	a = m.M
	if c != 0 {
		goto ba
	}
	aM = 0
	a5 = aM
	a6 = aM
	a7 = ac
	a8 = 19
	a9 = aM
	ba = aM
bb:
	fC = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fC {
		U = a5
		V = a6
		bb = a8
		aG = a9
		W = ba
		goto q
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fD
	if fD != 0 {
		U = a5
		V = a6
		bb = a8
		aG = a9
		W = ba
		goto q
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	U = a5
	V = a6
	bb = a8
	aG = a9
	W = ba
q:
	if U == 0 {
		goto r
	}
	fE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fE {
		goto r
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fF
	if fF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
r:
	if V == 0 {
		goto s
	}
	fG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fG {
		goto s
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fH
	if fH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
s:
	if W == 0 {
		goto t
	}
	fI = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fI {
		goto t
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fJ
	if fJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
t:
	fK = m.G1
	Fn3097(m, fK+44260, bb, fK+1847)
	a = m.M
	b4 = 0
	if c == b4 {
		X = b4
		Y = b
		Z = aG
		goto u
	}
	bc = b4
	bd = b
	be = aG
bc:
	fL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fL {
		X = bc
		Y = bd
		Z = be
		goto u
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fM
	if fM != 0 {
		X = bc
		Y = bd
		Z = be
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	X = bc
	Y = bd
	Z = be
u:
	if Z == 0 {
		E = X
		s = Y
		goto k
	}
	fN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fN {
		E = X
		s = Y
		goto k
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fO
	if fO != 0 {
		E = X
		s = Y
		goto k
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	E = X
	s = Y
	goto k
ba:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = am + 1
	if am == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	cq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cq {
		goto R
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cr
	if cr != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
R:
	ad = b + 116
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gj = *(*int32)(unsafe.Add(a, uint32(y)+92))
	bA = gj
bd:
	F = *(*int32)(unsafe.Add(a, uint32(bA)))
	if F == 0 {
		goto be
	}
	gk = m.G5
	if F != gk {
		goto bf
	}
be:
	cs = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if cs != 0 {
		bA = cs
		goto bd
	}
	bB = 0
	bD = bB
	ae = bB
	af = bB
bg:
	cv = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[41])))
	bE = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[42])))
	gn = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, gm, bE, gn)
	a = m.M
	if an == 0 {
		goto bh
	}
	cw = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cw {
		i = an
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cw + 1
	i = an
S:
	cz = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[41])))
	bF = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[43])))
	gt = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, gs, bF, gt)
	a = m.M
	if ao == 0 {
		goto bi
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cA {
		t = ao
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cA + 1
	t = ao
T:
	gx = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[44])))
	gy = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(gy)+72))
	if cE == 0 {
		goto bj
	}
	gz = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, t, cD)
	a = m.M
	f = gz
bk:
	if f == 0 {
		aO = t
		goto U
	}
	cF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cF {
		goto V
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cG
	if cG != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
V:
	bG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gB = m.G27
	if bG != gB {
		goto bl
	}
	cH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cH {
		G = d
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cH + 1
	G = d
W:
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[45])))
	ap = m.Env.PyUnicode_Concat(m, gO, G)
	a = m.M
	if ap == 0 {
		aO = G
		goto U
	}
	cI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cI {
		goto X
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cJ
	if cJ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
X:
	gP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gQ = m.G12
	if gP == gQ {
		goto bm
	}
	cO = -2147483646
	ag = 0
	aq = f
	cP = ad
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ge
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ag
	ar = Fn3095(m, aq, cP, cO)
	a = m.M
	if ag == 0 {
		goto w
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cQ {
		goto w
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cR
	if cR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
w:
	cS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cS {
		goto Y
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cT
	if cT != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
Y:
	cU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cU {
		goto Z
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cV
	if cV != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
Z:
	if ar == 0 {
		goto c
	}
	gR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gS = m.G12
	if gR == gS {
		goto bo
	}
	ah = 0
	as = i
	c0 = -2147483646
	c1 = ad
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ar
	gT = m.G27
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gT
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ah
	p = Fn3095(m, as, c1, c0)
	a = m.M
	if ah == 0 {
		goto x
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c2 {
		goto x
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c3
	if c3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
x:
	c4 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c4 {
		goto aa
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c5
	if c5 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aa:
	c6 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c6 {
		goto ab
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c7
	if c7 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ab:
	if p == 0 {
		goto y
	}
	c8 = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[41])))
	bL = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[42])))
	gV = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, gU, bL, gV)
	a = m.M
	if at == 0 {
		goto bq
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c9 {
		j = at
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = c9 + 1
	j = at
ac:
	dj = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[41])))
	bN = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[46])))
	g0 = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, gZ, bN, g0)
	a = m.M
	if au == 0 {
		goto br
	}
	dk = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dk {
		u = au
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dk + 1
	u = au
ad:
	dn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dn {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dn + 1
bs:
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g4 = m.G27
	if bO != g4 {
		goto bt
	}
	do = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < do {
		H = d
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = do + 1
	H = d
ae:
	hg = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[47])))
	I = m.Env.PyUnicode_Concat(m, hh, H)
	a = m.M
	if I != 0 {
		goto bu
	}
	ak = c
	P = H
	Q = 34
	R = 0
z:
	eo = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eo {
		goto af
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ep
	if ep != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
af:
	if P == 0 {
		goto A
	}
	eq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eq {
		goto A
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = er
	if er != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
A:
	if R == 0 {
		n = Q
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < es {
		n = Q
		goto a
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = et
	if et != 0 {
		n = Q
		goto a
	}
	eu = Q
	ev = R
bv:
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
	n = eu
a:
	ew = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ew {
		S = n
		goto l
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ex
	if ex != 0 {
		S = n
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	S = n
l:
	ey = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ey {
		g = S
		r = p
		goto b
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ez
	if ez != 0 {
		g = S
		r = p
		goto b
	}
	eA = j
	eB = S
	eC = p
bw:
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
	g = eB
	r = eC
b:
	eD = *(*int32)(unsafe.Add(a, uint32(y)+88))
	hx = m.G22
	aB = 0
	if eD == aB {
		C = aB
		D = g
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	B = *(*int32)(unsafe.Add(a, uint32(hx)))
	if T == B {
		goto B
	}
	hy = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(hy)+84))
	if eE&67108864 == 0 {
		goto bx
	}
	hz = Fn3140(m, T, B)
	a = m.M
	b0 = hz
ag:
	if b0 == 0 {
		C = aB
		D = g
		goto d
	}
B:
	eJ = m.G1
	Fn3097(m, eJ+44260, g, eJ+1847)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(y)+88))
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = eK
	if h != 0 {
		goto by
	}
	eL = *(*int32)(unsafe.Add(a, uint32(y)+92))
	hH = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(eL))) = eM
	v = hH
	l = eK
	e = eM
g:
	if v == 0 {
		goto C
	}
	eW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eW {
		goto C
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eX
	if eX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	eY = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[41])))
	b1 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[48])))
	hJ = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, hI, b1, hJ)
	a = m.M
	if aD == 0 {
		goto bz
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eZ {
		w = aD
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = eZ + 1
	w = aD
ah:
	hN = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[49])))
	hO = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(hO)+72))
	if e3 == 0 {
		goto bA
	}
	hP = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, w, e2)
	a = m.M
	x = hP
bB:
	e4 = 41
	if x == 0 {
		aZ = h
		a0 = w
		a1 = l
		a2 = e4
		a3 = e
		goto ai
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < e5 {
		goto aj
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e6
	if e6 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aj:
	hR = *(*int32)(unsafe.Add(a, uint32(x)+4))
	hS = m.G12
	if hR == hS {
		goto bC
	}
	aE = x
	al = 0
	fb = -2147483646
	fc = ad
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	hT = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hU
	aW = Fn3095(m, aE, fc, fb)
	a = m.M
	if al == 0 {
		goto D
	}
	fd = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fd {
		goto D
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fe
	if fe != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
D:
	ff = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ff {
		goto ak
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fg
	if fg != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ak:
	if aW == 0 {
		fr = h
		fs = l
		ft = e4
		fu = e
		goto bE
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fh {
		goto al
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fi
	if fi != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
al:
	fj = m.Env.PyThreadState_Get(m)
	a = m.M
	if h == 0 {
		goto am
	}
	hV = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if hV == e {
		goto am
	}
	hW = m.Env.PyException_SetTraceback(m, h, e)
	a = m.M
am:
	aX = *(*int32)(unsafe.Add(a, uint32(fj)+88))
	*(*int32)(unsafe.Add(a, uint32(fj)+88)) = h
	if aX == 0 {
		goto E
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fk {
		goto E
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fl
	if fl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
E:
	if l == 0 {
		goto F
	}
	fm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fm {
		goto F
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fn
	if fn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	aY = 42
	aF = 0
	if e == aF {
		C = aF
		D = aY
		goto d
	}
	fo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fo {
		C = aF
		D = aY
		goto d
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fp
	if fp != 0 {
		C = aF
		D = aY
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	C = aF
	D = aY
d:
	fq = 0
	fr = fq
	fs = C
	ft = D
	fu = fq
bE:
	aZ = fr
	a0 = 0
	a1 = fs
	a2 = ft
	a3 = fu
ai:
	fv = *(*int32)(unsafe.Add(a, uint32(y)+92))
	a4 = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = bD
	if a4 == 0 {
		goto G
	}
	fw = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fw {
		goto G
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fx
	if fx != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
G:
	if ae == 0 {
		goto H
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fy {
		goto H
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fz
	if fz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
H:
	if af == 0 {
		goto I
	}
	fA = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fA {
		goto I
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fB
	if fB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
I:
	if a1 == 0 {
		U = aZ
		V = a0
		bb = a2
		aG = r
		W = a3
		goto q
	}
	a5 = aZ
	a6 = a0
	a7 = a1
	a8 = a2
	a9 = r
	ba = a3
	goto bb
bf:
	ct = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ct {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ct + 1
bF:
	bC = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cu {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cu + 1
bG:
	gl = m.Env.PyException_GetTraceback(m, F)
	a = m.M
	bD = F
	ae = bC
	af = gl
	goto bg
y:
	g = 24
	r = 0
	goto b
bh:
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto bH
	}
	gp = m.G22
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_GivenExceptionMatches(m, cx, gq)
	a = m.M
	if gr == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bH:
	cy = Fn3098(m, bE)
	a = m.M
	if cy == 0 {
		goto y
	}
	i = cy
	goto S
c:
	dg = *(*int32)(unsafe.Add(a, uint32(i)))
	if dg <= 1073741823 {
		goto bI
	}
	g = 26
	r = 0
	goto b
bi:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto bJ
	}
	gu = m.G22
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.Env.PyErr_GivenExceptionMatches(m, cB, gv)
	a = m.M
	if gw == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bJ:
	cC = Fn3098(m, bF)
	a = m.M
	if cC == 0 {
		goto c
	}
	t = cC
	goto T
bj:
	gA = m.Env.PyObject_GetAttr(m, t, cD)
	a = m.M
	f = gA
	goto bk
an:
	de = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < de {
		goto c
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = df
	if df != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto c
U:
	dc = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dc {
		goto ao
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dd
	if dd != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ao:
	if f == 0 {
		goto c
	}
	goto an
bl:
	gC = m.G26
	if bG != gC {
		goto bK
	}
	gD = m.G26
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+44))
	gF = m.T0[gE].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	aN = gF
ap:
	if aN == 0 {
		goto an
	}
	G = aN
	goto W
bK:
	gG = m.G10
	if bG == gG {
		gH = m.G10
		gI = *(*int32)(unsafe.Add(a, uint32(gH)+44))
		gJ = m.T0[gI].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		aN = gJ
		goto ap
	}
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[51])))
	gM = m.Env.PyObject_Format(m, d, gL)
	a = m.M
	aN = gM
	goto ap
bm:
	bH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cK {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cK + 1
bL:
	cL = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cL {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cL + 1
bM:
	cM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cM {
		goto aq
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cN
	if cN != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aq:
	cO = 3
	ag = bI
	aq = bH
	cP = b + 112
	goto bn
bo:
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cW {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = cW + 1
bN:
	cX = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cX {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cX + 1
bO:
	cY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cY {
		goto ar
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cZ
	if cZ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ar:
	ah = bK
	as = bJ
	c0 = 3
	c1 = b + 112
	goto bp
bq:
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da == 0 {
		goto as
	}
	gW = m.G22
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_GivenExceptionMatches(m, da, gX)
	a = m.M
	if gY != 0 {
		goto bP
	}
	g = 29
	r = p
	goto b
as:
	db = Fn3098(m, bL)
	a = m.M
	if db != 0 {
		j = db
		goto ac
	}
	g = 29
	r = p
	goto b
bP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
bI:
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dh
	bM = 0
	di = 26
	if dh == bM {
		eA = i
		eB = di
		eC = bM
		goto bw
	}
	g = di
	r = bM
	goto b
br:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto at
	}
	g1 = m.G22
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_GivenExceptionMatches(m, dl, g2)
	a = m.M
	if g3 != 0 {
		goto bQ
	}
	S = 30
	goto l
at:
	dm = Fn3098(m, bN)
	a = m.M
	if dm != 0 {
		u = dm
		goto ad
	}
	S = 30
	goto l
bQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
bt:
	g5 = m.G26
	if bO != g5 {
		goto bR
	}
	g6 = m.G26
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+44))
	g8 = m.T0[g7].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	aP = g8
au:
	if aP != 0 {
		H = aP
		goto ae
	}
	dp = 0
	ak = c
	P = dp
	Q = 34
	R = dp
	goto z
bR:
	g9 = m.G10
	if bO == g9 {
		ha = m.G10
		hb = *(*int32)(unsafe.Add(a, uint32(ha)+44))
		hc = m.T0[hb].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		aP = hc
		goto au
	}
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[51])))
	hf = m.Env.PyObject_Format(m, d, he)
	a = m.M
	aP = hf
	goto au
bu:
	dq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dq {
		goto av
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dr
	if dr != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
av:
	hi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hj = m.G12
	if hi != hj {
		goto bS
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ds {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ds + 1
bT:
	dt = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dt {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dt + 1
bU:
	du = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < du {
		goto aw
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dv
	if dv != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
	hk = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[52])))
	if dw == 0 {
		goto bV
	}
	av = ai
	K = dw
	dy = 1
	dz = b + 112
	aw = J
bW:
	dA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dA {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = dA + 1
bX:
	L = m.Env.PyObject_Vectorcall(m, av, dz, dy, K)
	a = m.M
	if aw == 0 {
		goto J
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dB {
		goto J
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dC
	if dC != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
J:
	dD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dD {
		goto ax
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dE
	if dE != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ax:
	dF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dF {
		goto ay
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dG
	if dG != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ay:
	dH = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dH {
		goto az
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dI
	if dI != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
az:
	if L != 0 {
		goto bY
	}
	n = 33
	goto a
aA:
	en = 0
	ak = N
	P = en
	Q = 31
	R = en
	goto z
m:
	ak = aT
	P = aU
	Q = aV
	R = I
	goto z
bZ:
	Fn3139(m, y, ae, bD, af)
	a = m.M
	bc = ea
	bd = b
	be = p
	goto bc
b0:
	hs = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = hs
	ht = m.G1
	hu = m.G15
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = m.Env.PyErr_Format(m, hv, ht+36289, b)
	a = m.M
	goto aA
b1:
	aT = c
	aU = 0
	aV = 33
	goto m
bV:
	bV = 33
	bW = 0
	el = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < el {
		aT = ai
		aU = bW
		aV = bV
		goto m
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = em
	if em != 0 {
		aT = ai
		aU = bW
		aV = bV
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	aT = ai
	aU = bW
	aV = bV
	goto m
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = I
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bP
	hl = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[52])))
	if dx == bP {
		goto b1
	}
	av = c
	K = dx
	dy = -2147483648
	dz = ad
	aw = bP
	goto bW
bY:
	N = m.Env.PyObject_GetIter(m, L)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if N == 0 {
		goto b2
	}
	if 1073741823 < aQ {
		goto aB
	}
	dJ = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dJ
	if dJ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aB:
	dK = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+112))
	if dL == 0 {
		goto b0
	}
	q = m.T0[dL].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	if q != 0 {
		goto b3
	}
	Fn3138(m)
	a = m.M
	goto aA
b2:
	if aQ <= 1073741823 {
		goto b4
	}
	n = 32
	goto a
b3:
	dM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dM {
		goto aC
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dN
	if dN != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aC:
	dO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dO {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = dO + 1
b5:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dP
	hm = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	z = m.Env.PyObject_VectorcallMethod(m, hn, b+112, int32(-2147483647), dP)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dQ {
		goto K
	}
	bQ = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bQ
	if bQ != 0 {
		dS = bQ
		goto b6
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dR {
		goto K
	}
	dS = dR
b6:
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dT
	if dT != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
K:
	dU = 38
	if z == 0 {
		n = dU
		goto a
	}
	ho = *(*int32)(unsafe.Add(a, uint32(z)+4))
	hp = m.G12
	if ho == hp {
		goto b7
	}
	A = 0
	O = z
	aR = -2147483648
	aS = ad
L:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	az = Fn3095(m, O, aS, aR)
	a = m.M
	if A == dZ {
		goto M
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d0 {
		goto M
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d1
	if d1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
M:
	d2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d2 {
		goto aD
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = d3
	if d3 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aD:
	if az == 0 {
		n = dU
		goto a
	}
	hq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hr = m.G12
	if hq == hr {
		goto b8
	}
	d8 = -2147483646
	aA = j
	aj = 0
	d9 = ad
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aj
	ea = Fn3095(m, aA, d9, d8)
	a = m.M
	if aj == 0 {
		goto N
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eb {
		goto N
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ec
	if ec != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
N:
	ed = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ed {
		goto aE
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ee
	if ee != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aE:
	ef = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ef {
		goto aF
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eg
	if eg != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aF:
	eh = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eh {
		goto aG
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ei
	if ei != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aG:
	if ea != 0 {
		goto bZ
	}
	g = 29
	r = p
	goto b
b7:
	ax = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dV {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dV + 1
ca:
	dW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dW {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dW + 1
cb:
	bR = 1
	bS = b + 112
	dX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dX {
		A = ay
		O = ax
		aR = bR
		aS = bS
		goto L
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dY
	if dY != 0 {
		A = ay
		O = ax
		aR = bR
		aS = bS
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	A = ay
	O = ax
	aR = bR
	aS = bS
	goto L
b8:
	bT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(j)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < d4 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = d4 + 1
cc:
	d5 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < d5 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = d5 + 1
cd:
	d6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d6 {
		goto aH
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d7
	if d7 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aH:
	d8 = 3
	aA = bT
	aj = bU
	d9 = b + 112
	goto b9
b4:
	ej = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ej
	ek = 32
	if ej == 0 {
		eu = ek
		ev = L
		goto bv
	}
	n = ek
	goto a
aI:
	aZ = h
	a0 = 0
	a1 = l
	a2 = 41
	a3 = e
	goto ai
bx:
	hA = *(*int32)(unsafe.Add(a, uint32(T)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+84))
	if -1 < hB {
		goto n
	}
	if -1 < eE {
		goto n
	}
	hC = *(*int32)(unsafe.Add(a, uint32(T)+84))
	if hC&1073741824 == 0 {
		goto n
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(B)+87)))
	if hD&64 == 0 {
		goto n
	}
	bX = *(*int32)(unsafe.Add(a, uint32(T)+172))
	if bX == 0 {
		goto ce
	}
	eF = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	if eF < 1 {
		C = aB
		D = g
		goto d
	}
	bY = bX + 16
	eG = eF
cf:
	hE = *(*int32)(unsafe.Add(a, uint32(bY)))
	if hE == B {
		goto B
	}
	eH = eG + -1
	if eH == 0 {
		C = aB
		D = g
		goto d
	}
	bY = bY + 4
	eG = eH
	goto cf
n:
	hG = m.Env.PyErr_GivenExceptionMatches(m, T, B)
	a = m.M
	b0 = hG
	goto ag
ce:
	bZ = T
cg:
	if bZ == 0 {
		goto ch
	}
	eI = *(*int32)(unsafe.Add(a, uint32(bZ)+128))
	if eI != B {
		bZ = eI
		goto cg
	}
	goto B
ch:
	hF = m.G24
	b0 = base.B2i32(B == hF)
	goto ag
by:
	k = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eN {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = eN + 1
ci:
	o = m.Env.PyException_GetTraceback(m, h)
	a = m.M
	if o == 0 {
		goto aJ
	}
	eO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eO {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = eO + 1
aJ:
	eP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eP {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = eP + 1
cj:
	eQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eQ {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eQ + 1
ck:
	eR = *(*int32)(unsafe.Add(a, uint32(y)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = h
	eS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eS {
		goto aK
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eT
	if eT != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	if o == 0 {
		v = aC
		l = k
		e = 0
		goto g
	}
cl:
	eU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eU {
		v = aC
		l = k
		e = o
		goto g
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eV
	if eV != 0 {
		v = aC
		l = k
		e = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	v = aC
	l = k
	e = o
	goto g
aK:
	if o != 0 {
		goto cl
	}
	v = aC
	l = k
	e = 0
	goto g
bz:
	e0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e0 == 0 {
		goto cm
	}
	hK = m.G22
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = m.Env.PyErr_GivenExceptionMatches(m, e0, hL)
	a = m.M
	if hM == 0 {
		goto aI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cm:
	e1 = Fn3098(m, b1)
	a = m.M
	if e1 == 0 {
		goto aI
	}
	w = e1
	goto ah
bA:
	hQ = m.Env.PyObject_GetAttr(m, w, e2)
	a = m.M
	x = hQ
	goto bB
bC:
	b2 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	e7 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < e7 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = e7 + 1
cn:
	e8 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < e8 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = e8 + 1
co:
	e9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e9 {
		goto aL
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fa
	if fa != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aL:
	aE = b2
	al = b3
	fb = 3
	fc = b + 112
	goto bD
}
func Fn4296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fb, b, bu, fc, aC, bv, aZ, bw, a0, bx, fd, fe, a1, by, a2, bz int32
	var aD, ff, fg, fh, fi, fj, bA, a3, a4, bB, fk, bC, bD, a5, Q, R int32
	var fl, fm, fn, fo, bE, v, c, a6, fp, bF, fq, bG, fr, fs, E, bH int32
	var ft, fu, bI, bJ, bK, a7, fv, fw, w, bL, fx, fy, aE, a8, bM, bN int32
	var bO, bP, bQ, bR, ah, a9, fz, fA, S, bS, bT, ai, aF, bU, bV, bW int32
	var z, fB, fC, x, bX, bY, bZ, o, fD, b0, b1, F, fE, b2, b3, fF int32
	var fG, b4, g, fH, b5, b6, G, b7, b8, b9, aG, fI, H, ca, fJ, aH int32
	var ba, cb, cc, cd, ce, aj, T, cf, cg, ch, e, ci, cj, ck, cl, cm int32
	var cn, co, aI, fK, bb, I, fL, cp, bc, cq, bd, cr, fM, J, h, i int32
	var fN, cs, fO, ct, fP, fQ, j, be, fR, fS, fT, fU, cu, fV, fW, cv int32
	var cw, cx, cy, cz, bf, fX, fY, A, fZ, f0, U, V, cA, cB, bg, bh int32
	var cC, cD, K, ak, aJ, aK, f1, f2, W, cE, cF, bi, bj, cG, cH, cI int32
	var bk, f3, cJ, f4, cK, f5, f6, X, cL, cM, f7, cN, f8, f9, cO, p int32
	var cP, cQ, ga, gb, gc, gd, cR, cS, cT, cU, cV, cW, cX, cY, ge, gf int32
	var k, cZ, c0, gg, c1, gh, c2, gi, gj, l, gk, gl, gm, gn, c3, c4 int32
	var c5, gp, bl, gq, al, c6, c7, gr, gs, gt, bm, am, gu, gv, an, c8 int32
	var c9, da, db, bn, dc, dd, gw, de, gx, df, gy, gz, n, gA, gB, gC int32
	var gD, dg, dh, di, dj, dk, bo, dl, dm, gE, bp, gF, ao, dn, do, gG int32
	var gH, gI, bq, ap, gJ, gK, aq, dp, dq, dr, ds, dt, du, dv, dw, dx int32
	var dy, dz, br, dA, dB, dC, dD, dE, dF, dG, aL, gL, gM, ar, dH, dI int32
	var dJ, dK, gN, gO, as, dL, dM, dN, dO, dP, dQ, gP, gQ, at, dR, dS int32
	var dT, dU, dV, dW, au, av, dX, dY, dZ, d0, d1, d2, gR, d3, gS, d4 int32
	var gT, gU, gV, d5, gW, gX, gY, gZ, Y, d6, d7, d8, d9, Z, aa, ab int32
	var ea, eb, aM, aN, aO, f, d, ec, y, ac, ad, ae, g0, ed, g1, g2 int32
	var g3, ee, g4, g5, g6, g7, q, ef, eg, eh, ei, g8, g9, ha, hb, hc int32
	var bs, ej, ek, hd, aP, L, el, aQ, em, en, eo, ep, eq, er, es, et int32
	var eu, ev, ew, ex, ey, ez, eA, aR, eB, eC, eD, eE, eF, eG, eH, eI int32
	var eJ, N, eK, eL, eM, B, C, eN, r, s, t, u, aS, eO, eP, eQ int32
	var eR, eS, af, ag, D, aw, aT, eT, eU, eV, eW, eX, bt, ax, ay, az int32
	var eY, eZ, O, P, e0, e1, aU, e2, e3, aV, e4, e5, aA, aW, he, hf int32
	var hg, aX, e6, e7, aY, e8, e9, fa, aB int32
	var hh int64
	_, _ = fh, hg
	fb = m.G0
	b = fb - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bu = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fc
	hh = *(*int64)(unsafe.Add(a, uint32(bu)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hh
	if l3 == 0 {
		goto I
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aC < 0 {
		goto h
	}
	if aC == 0 {
		goto I
	}
	bv = l1 + l2<<2
	switch l2 {
	case 0:
		goto aJ
	case 1:
		goto J
	case 2:
		goto aK
	default:
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aD + 43395
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD + 27538
	ff = m.G15
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_Format(m, fg, aD+124398, b)
	a = m.M
i:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aY == 0 {
		goto o
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e8 {
		goto o
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = e9
	if e9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
o:
	fa = m.G1
	Fn4106(m, fa+43379, 908, fa+3479)
	a = m.M
	aB = 0
j:
	m.G0 = b + 96
	return aB
h:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aX == 0 {
		goto i
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < e6 {
		goto i
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = e7
	if e7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	goto i
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aW + 43395
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aW + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aW + 27538
	he = m.G15
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = m.Env.PyErr_Format(m, hf, aW+124398, b+32)
	a = m.M
	goto h
aM:
	aA = Q + 2
	goto e
aN:
	aA = Q + 3
	goto e
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a6
	fp = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[56])))
	fq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(fq)+72))
	if bG == a6 {
		goto aO
	}
	fr = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, c, bF)
	a = m.M
	E = fr
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	if E != 0 {
		goto aQ
	}
	eQ = 0
	eR = 909
aR:
	eS = 0
	af = eS
	ag = eS
	D = eQ
	aw = eR
l:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aT == 0 {
		goto p
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eT {
		goto p
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eU
	if eU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
p:
	if D == 0 {
		goto q
	}
	eV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eV {
		goto q
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eW
	if eW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
q:
	eX = m.G1
	Fn4106(m, eX+43379, aw, eX+3479)
	a = m.M
	bt = 0
	if ag == bt {
		O = bt
		P = af
		goto r
	}
	ax = bt
	ay = af
	az = ag
K:
	eY = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eY {
		O = ax
		P = ay
		goto r
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eZ
	if eZ != 0 {
		O = ax
		P = ay
		goto r
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	O = ax
	P = ay
r:
	if P == 0 {
		goto s
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < e0 {
		goto s
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e1
	if e1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
s:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aU == 0 {
		goto t
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < e2 {
		goto t
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = e3
	if e3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
t:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aV == 0 {
		aB = O
		goto j
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < e4 {
		aB = O
		goto j
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = e5
	if e5 != 0 {
		aB = O
		goto j
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	aB = O
	goto j
L:
	bA = (2 - l2) & 3
	if bA == 0 {
		a5 = l2
		goto aS
	}
	a3 = l2
	a4 = b + 64 + l2<<2
	bB = bA
aT:
	fk = *(*int32)(unsafe.Add(a, uint32(a4)))
	if fk == 0 {
		aA = a3
		goto e
	}
	bC = a3 + 1
	bD = bB + -1
	if bD != 0 {
		a3 = bC
		a4 = a4 + 4
		bB = bD
		goto aT
	}
	a5 = bC
aS:
	if uint32(l2+1) < 3 {
		goto k
	}
	Q = a5
	R = b + 64 + a5<<2
aU:
	fl = *(*int32)(unsafe.Add(a, uint32(R)))
	if fl == 0 {
		aA = Q
		goto e
	}
	fm = *(*int32)(unsafe.Add(a, uint32(R+4)))
	if fm != 0 {
		goto aV
	}
	aA = Q + 1
	goto e
aJ:
	fi = m.G1
	fj = Fn4198(m, l3, bv, b+72, b+64, l2, aC, fi+43395)
	a = m.M
	if fj < 0 {
		goto h
	}
	goto L
I:
	if l2 != 2 {
		goto aL
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < by {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = by + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bz {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bz + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a2
	goto k
J:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bx {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bx + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a0
	fd = m.G1
	fe = Fn4198(m, l3, bv, b+72, b+64, l2, aC, fd+43395)
	a = m.M
	if fe < 0 {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto L
aK:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bw {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bw + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aZ
	goto J
aV:
	fn = *(*int32)(unsafe.Add(a, uint32(R+8)))
	if fn == 0 {
		goto aM
	}
	fo = *(*int32)(unsafe.Add(a, uint32(R+12)))
	if fo == 0 {
		goto aN
	}
	bE = Q + 4
	if bE != 2 {
		Q = bE
		R = R + 16
		goto aU
	}
	goto k
aO:
	fs = m.Env.PyObject_GetAttr(m, c, bF)
	a = m.M
	E = fs
	goto aP
aQ:
	bH = 0
	ft = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[57])))
	bI = Fn4223(m, E, fu)
	a = m.M
	if bH <= bI {
		goto a0
	}
	B = bH
	C = 909
b:
	eN = 0
	r = eN
	s = eN
	t = B
	u = C
c:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aS == 0 {
		af = r
		ag = s
		D = t
		aw = u
		goto l
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eO {
		af = r
		ag = s
		D = t
		aw = u
		goto l
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eP
	if eP != 0 {
		af = r
		ag = s
		D = t
		aw = u
		goto l
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	af = r
	ag = s
	D = t
	aw = u
	goto l
a0:
	bJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bJ {
		goto M
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bK
	if bK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
M:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a7
	if bI == a7 {
		goto a1
	}
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[58])))
	w = Fn4103(m, fw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	bL = 910
	if w == 0 {
		B = a7
		C = bL
		goto b
	}
	fx = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fy = m.G12
	if fx == fy {
		goto a2
	}
	bQ = b + 76
	bR = -2147483647
	ah = w
	a9 = 0
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	fz = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fA
	S = Fn4115(m, ah, bQ, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	Fn4091(m, a9)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bS {
		goto N
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bT
	if bT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
N:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	if S == ai {
		r = ai
		s = ai
		t = ai
		u = bL
		goto c
	}
	aF = 0
	Fn4154(m, S, aF, aF, aF)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bU {
		goto O
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bV
	if bV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	eQ = aF
	eR = 910
	goto aR
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	bW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bW {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bW + 1
a4:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	x = m.Env.PyObject_VectorcallMethod(m, fC, b+72, int32(-2147483647), z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	bX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bX {
		goto P
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bY
	if bY != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
P:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bZ
	o = 912
	if x == bZ {
		B = z
		C = o
		goto b
	}
	fD = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[61])))
	F = m.Env.X_PyType_Lookup(m, b0, b1)
	a = m.M
	if F == 0 {
		goto a5
	}
	fE = *(*int32)(unsafe.Add(a, uint32(F)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(fE)+136))
	if b2 != 0 {
		goto a6
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b3 {
		g = F
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = b3 + 1
	g = F
Q:
	fH = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[62])))
	G = m.Env.X_PyType_Lookup(m, b5, b6)
	a = m.M
	if G == 0 {
		goto a7
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+136))
	if b8 != 0 {
		goto a8
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b9 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = b9 + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	H = G
	ca = b7
ba:
	fJ = m.G12
	if ca == fJ {
		goto bb
	}
	aj = H
	T = 0
	cf = b + 76
	cg = -2147483648
bc:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	e = Fn4115(m, aj, cf, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	if T == ch {
		goto u
	}
	ci = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ci {
		goto u
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cj
	if cj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
u:
	ck = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ck {
		goto R
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cl
	if cl != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
R:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cm
	if e == cm {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	cn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cn {
		goto S
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = co
	if co != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aI = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fK = *(*int32)(unsafe.Add(a, uint32(aI)+92))
	bb = fK
bd:
	I = *(*int32)(unsafe.Add(a, uint32(bb)))
	if I == 0 {
		goto be
	}
	fL = m.G5
	if I != fL {
		goto bf
	}
be:
	cp = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if cp != 0 {
		bb = cp
		goto bd
	}
	bc = 0
	J = bc
	h = bc
	i = bc
bg:
	fN = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[63])))
	fO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(fO)+72))
	if ct == 0 {
		goto bh
	}
	fP = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, e, cs)
	a = m.M
	j = fP
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	be = 0
	if j != 0 {
		goto bj
	}
	f = 913
	d = be
a:
	ec = m.G1
	Fn4106(m, ec+43379, f, ec+3479)
	a = m.M
	Fn4107(m, aI, b+84, b+88, b+92)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	ac = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = m.Env.PyTuple_FromArray(m, b+72, int32(3))
	a = m.M
	if ae == 0 {
		L = y
		goto w
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(g0)+64))
	if ed != 0 {
		goto bk
	}
	g1 = m.Env.PyObject_Call(m, g, ae, int32(0))
	a = m.M
	q = g1
T:
	ef = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ef {
		goto U
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eg
	if eg != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
U:
	eh = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eh {
		goto V
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ei
	if ei != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
V:
	if q == 0 {
		L = y
		goto w
	}
	g8 = m.G18
	if q == g8 {
		goto W
	}
	g9 = m.G17
	if q == g9 {
		goto W
	}
	ha = m.G5
	if q != ha {
		goto bl
	}
W:
	hb = m.G18
	bs = base.B2i32(q == hb)
bm:
	ej = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ej {
		goto X
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ek
	if ek != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
X:
	if bs < 0 {
		L = y
		goto w
	}
	if bs != 0 {
		goto bn
	}
	hd = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn4145(m, hd, y, ac, ad)
	a = m.M
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aP
	L = aP
w:
	el = *(*int32)(unsafe.Add(a, uint32(aI)+92))
	aQ = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(el))) = J
	if aQ == 0 {
		goto x
	}
	em = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < em {
		goto x
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = en
	if en != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
x:
	if i == 0 {
		goto y
	}
	eo = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eo {
		goto y
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ep
	if ep != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	if h == 0 {
		r = d
		s = e
		t = L
		u = o
		goto c
	}
	eq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eq {
		r = d
		s = e
		t = L
		u = o
		goto c
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = er
	if er != 0 {
		r = d
		s = e
		t = L
		u = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	r = d
	s = e
	t = L
	u = o
	goto c
a2:
	aE = *(*int32)(unsafe.Add(a, uint32(w)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bM {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bM + 1
bo:
	bN = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bN {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bN + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aE
	bO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bO {
		goto Y
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bP
	if bP != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Y:
	bQ = b + 72
	bR = 2
	ah = aE
	a9 = a8
	goto a3
a6:
	b4 = m.T0[b2].(func(*base.Module, int32, int32, int32) int32)(m, F, x, b0)
	a = m.M
	if b4 == 0 {
		B = z
		C = o
		goto b
	}
	g = b4
	goto Q
a5:
	fF = m.G4
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	m.Env.PyErr_SetObject(m, fG, b1)
	a = m.M
	B = z
	C = o
	goto b
d:
	eK = m.G5
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < eL {
		ax = eK
		ay = N
		az = e
		goto K
	}
	eM = m.G5
	*(*int32)(unsafe.Add(a, uint32(eM))) = eL + 1
	ax = eM
	ay = N
	az = e
	goto K
Z:
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
	N = eI
	goto d
m:
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	f = aM
	d = aN
	goto a
n:
	ea = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ea {
		f = Z
		d = aa
		goto a
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eb
	if eb != 0 {
		f = Z
		d = aa
		goto a
	}
	aM = Z
	aN = aa
	aO = ab
	goto m
aa:
	cy = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cy {
		goto ab
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cz
	if cz != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ab:
	if cx != 0 {
		goto bq
	}
	bf = 914
	fX = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[58])))
	A = Fn4103(m, fY)
	a = m.M
	if A == 0 {
		f = bf
		d = be
		goto a
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	f0 = m.G12
	if fZ == f0 {
		goto br
	}
	K = A
	ak = 0
	aJ = -2147483647
	aK = b + 76
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	f1 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f2
	W = Fn4115(m, K, aK, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W
	Fn4091(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cE {
		goto ac
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cF
	if cF != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ac:
	bi = 0
	if W == bi {
		f = bf
		d = bi
		goto a
	}
	bj = 0
	Fn4154(m, W, bj, bj, bj)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cG {
		f = bf
		d = bi
		goto a
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cH
	cI = 914
	bk = 0
	if cH == bk {
		aM = cI
		aN = bk
		aO = W
		goto m
	}
	f = cI
	d = bk
	goto a
v:
	cv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cv {
		B = z
		C = o
		goto b
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cw
	if cw != 0 {
		B = z
		C = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	B = z
	C = o
	goto b
a7:
	fV = m.G4
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	m.Env.PyErr_SetObject(m, fW, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto v
a8:
	aG = m.T0[b8].(func(*base.Module, int32, int32, int32) int32)(m, G, x, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aG
	if aG == 0 {
		goto v
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	H = aG
	ca = fI
	goto ba
bb:
	aH = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(H)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cb {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cb + 1
bs:
	cc = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cc {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cc + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aH
	cd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cd {
		goto ad
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ce
	if ce != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ad:
	aj = aH
	T = ba
	cf = b + 72
	cg = 1
	goto bc
bf:
	cq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cq {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = cq + 1
bu:
	bd = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cr {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cr + 1
bv:
	fM = m.Env.PyException_GetTraceback(m, I)
	a = m.M
	J = I
	h = fM
	i = bd
	goto bg
bh:
	fQ = m.Env.PyObject_GetAttr(m, e, cs)
	a = m.M
	j = fQ
	goto bi
bj:
	fR = m.G18
	if j == fR {
		goto ae
	}
	fS = m.G17
	if j == fS {
		goto ae
	}
	fT = m.G5
	if j != fT {
		goto bw
	}
ae:
	fU = m.G18
	cx = base.B2i32(j == fU)
	goto aa
bw:
	cu = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= cu {
		cx = cu
		goto aa
	}
	Z = 913
	aa = 0
	ab = j
	goto n
bq:
	f3 = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[65])))
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(f4)+72))
	if cK == 0 {
		goto bx
	}
	f5 = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, c, cJ)
	a = m.M
	X = f5
by:
	if X != 0 {
		goto bz
	}
	f = 917
	d = be
	goto a
br:
	U = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	V = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cA {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cA + 1
bA:
	cB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cB {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cB + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	bg = 2
	bh = b + 72
	cC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cC {
		K = V
		ak = U
		aJ = bg
		aK = bh
		goto z
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cD
	if cD != 0 {
		K = V
		ak = U
		aJ = bg
		aK = bh
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	K = V
	ak = U
	aJ = bg
	aK = bh
	goto z
bx:
	f6 = m.Env.PyObject_GetAttr(m, c, cJ)
	a = m.M
	X = f6
	goto by
bz:
	cL = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cL {
		goto af
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cM
	if cM != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
af:
	f7 = m.G5
	if X == f7 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cN {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cN + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	cO = 0
	p = m.Env.PyObject_VectorcallMethod(m, f9, b+72, int32(-2147483646), cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cP {
		goto ah
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cQ
	if cQ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if p != 0 {
		goto bD
	}
	f = 918
	d = cO
	goto a
ai:
	if i == 0 {
		goto A
	}
	dX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dX {
		goto A
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dY
	if dY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	if J == 0 {
		goto B
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dZ {
		goto B
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = d0
	if d0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
B:
	if h == 0 {
		goto C
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d1 {
		goto C
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d2
	if d2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	gR = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[66])))
	gS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(gS)+64))
	if d4 != 0 {
		goto bE
	}
	gT = m.Env.PyObject_Call(m, g, d3, int32(0))
	a = m.M
	Y = gT
aj:
	d6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d6 {
		goto ak
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d7
	if d7 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ak:
	if Y != 0 {
		goto bF
	}
	r = av
	s = e
	t = 0
	u = o
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	av = au
	goto ai
al:
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
	au = dW
	goto f
am:
	dF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dF {
		goto an
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dG
	if dG != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if dE == 0 {
		goto bG
	}
	if 1073741823 < aL {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aL + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ar = m.Env.PyObject_VectorcallMethod(m, gM, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	dH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dH {
		goto ao
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dI
	if dI != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if ar != 0 {
		goto bI
	}
	f = 924
	d = k
	goto a
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	c4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c4 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c4 + 1
bK:
	c5 = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[68])))
	bl = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[69])))
	gq = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, gp, bl, gq)
	a = m.M
	if al == 0 {
		goto bL
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c6 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = c6 + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	am = al
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	an = m.Env.PyObject_VectorcallMethod(m, gv, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	c8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c8 {
		goto ap
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c9
	if c9 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	da = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < da {
		goto aq
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = db
	if db != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aq:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bn
	if an != 0 {
		goto bO
	}
	f = 930
	d = bn
	goto a
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	cX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cX {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cX + 1
bP:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cY
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	k = m.Env.PyObject_VectorcallMethod(m, gf, b+72, int32(-2147483647), cY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	cZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cZ {
		goto ar
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c0
	if c0 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if k != 0 {
		goto bQ
	}
	f = 922
	d = 0
	goto a
bD:
	ga = m.G18
	if p == ga {
		goto as
	}
	gb = m.G17
	if p == gb {
		goto as
	}
	gc = m.G5
	if p != gc {
		goto bR
	}
as:
	gd = m.G18
	cT = base.B2i32(p == gd)
bS:
	cU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cU {
		goto at
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cV
	if cV != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
at:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cW
	if cT == cW {
		goto bJ
	}
	goto ag
bR:
	cR = 0
	cS = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if cR <= cS {
		cT = cS
		goto bS
	}
	Z = 918
	aa = cR
	ab = p
	goto n
bQ:
	gg = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[72])))
	gh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(gh)+72))
	if c2 == 0 {
		goto bT
	}
	gi = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, e, c1)
	a = m.M
	l = gi
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	if l != 0 {
		goto bV
	}
	f = 923
	d = k
	goto a
bT:
	gj = m.Env.PyObject_GetAttr(m, e, c1)
	a = m.M
	l = gj
	goto bU
bV:
	gk = m.G18
	if l == gk {
		goto au
	}
	gl = m.G17
	if l == gl {
		goto au
	}
	gm = m.G5
	if l != gm {
		goto bW
	}
au:
	gn = m.G18
	dE = base.B2i32(l == gn)
	goto am
bW:
	c3 = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= c3 {
		dE = c3
		goto am
	}
	Z = 923
	aa = k
	ab = l
	goto n
av:
	dA = *(*int32)(unsafe.Add(a, uint32(c)))
	if dA <= 1073741823 {
		goto bX
	}
	f = 930
	d = 0
	goto a
bL:
	c7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c7 == 0 {
		goto aw
	}
	gr = m.G22
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = m.Env.PyErr_GivenExceptionMatches(m, c7, gs)
	a = m.M
	if gt != 0 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto av
aw:
	bm = Fn4119(m, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bm
	if bm == 0 {
		goto av
	}
	am = bm
	goto bN
bY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aw
bO:
	dc = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dc {
		goto ax
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dd
	if dd != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ax:
	gw = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[72])))
	gx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	df = *(*int32)(unsafe.Add(a, uint32(gx)+72))
	if df == 0 {
		goto bZ
	}
	gy = m.T0[df].(func(*base.Module, int32, int32) int32)(m, e, de)
	a = m.M
	n = gy
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	if n != 0 {
		goto b1
	}
	f = 931
	d = bn
	goto a
bZ:
	gz = m.Env.PyObject_GetAttr(m, e, de)
	a = m.M
	n = gz
	goto b0
b1:
	gA = m.G18
	if n == gA {
		goto ay
	}
	gB = m.G17
	if n == gB {
		goto ay
	}
	gC = m.G5
	if n != gC {
		goto b2
	}
ay:
	gD = m.G18
	di = base.B2i32(n == gD)
b3:
	dj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dj {
		goto az
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dk
	if dk != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
az:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bo
	if di == bo {
		av = bo
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	dl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dl {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dl + 1
b4:
	dm = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[68])))
	bp = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[73])))
	gF = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, gE, bp, gF)
	a = m.M
	if ao == 0 {
		goto b5
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dn {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dn + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	ap = ao
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ap
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	aq = m.Env.PyObject_VectorcallMethod(m, gK, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	dp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dp {
		goto aA
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dq
	if dq != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	dr = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dr {
		goto aB
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ds
	if ds != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aB:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dt
	if aq != 0 {
		goto b8
	}
	f = 932
	d = dt
	goto a
b2:
	dg = 0
	dh = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if dg <= dh {
		di = dh
		goto b3
	}
	Z = 931
	aa = dg
	ab = n
	goto n
aC:
	dx = *(*int32)(unsafe.Add(a, uint32(c)))
	if dx <= 1073741823 {
		goto b9
	}
	f = 932
	d = 0
	goto a
b5:
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do == 0 {
		goto aD
	}
	gG = m.G22
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = m.Env.PyErr_GivenExceptionMatches(m, do, gH)
	a = m.M
	if gI != 0 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	goto aC
aD:
	bq = Fn4119(m, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bq
	if bq == 0 {
		goto aC
	}
	ap = bq
	goto b7
ca:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
b8:
	du = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < du {
		au = 0
		goto f
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dv
	dw = 0
	if dv != 0 {
		au = dw
		goto f
	}
	dV = aq
	dW = dw
	goto al
b9:
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dy
	dz = 932
	br = 0
	if dy == br {
		aM = dz
		aN = br
		aO = c
		goto m
	}
	f = dz
	d = br
	goto a
bX:
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dB
	dC = 930
	dD = 0
	if dB != 0 {
		f = dC
		d = dD
		goto a
	}
	aM = dC
	aN = dD
	aO = c
	goto m
g:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	dQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dQ {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dQ + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	gP = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	at = m.Env.PyObject_VectorcallMethod(m, gQ, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	dR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dR {
		goto aE
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dS
	if dS != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if at != 0 {
		goto cc
	}
	f = 927
	d = k
	goto a
aF:
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
	goto g
bG:
	if 1073741823 < aL {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aL + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	as = m.Env.PyObject_VectorcallMethod(m, gO, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	dL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dL {
		goto aG
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dM
	if dM != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aG:
	if as != 0 {
		goto ce
	}
	f = 926
	d = k
	goto a
bI:
	dJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dJ {
		goto g
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dK
	if dK == 0 {
		dP = ar
		goto aF
	}
	goto g
ce:
	dN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dN {
		goto g
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dO
	if dO != 0 {
		goto g
	}
	dP = as
	goto aF
cc:
	dT = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dT {
		au = k
		goto f
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dU
	if dU != 0 {
		au = k
		goto f
	}
	dV = at
	dW = k
	goto al
bE:
	gU = m.G1
	gV = m.Env.Py_EnterRecursiveCall(m, gU+12755)
	a = m.M
	if gV != 0 {
		goto aH
	}
	d5 = m.T0[d4].(func(*base.Module, int32, int32, int32) int32)(m, g, d3, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if d5 != 0 {
		Y = d5
		goto aj
	}
	gW = m.Env.PyErr_Occurred(m)
	a = m.M
	if gW != 0 {
		goto aH
	}
	gX = m.G1
	gY = m.G20
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	m.Env.PyErr_SetString(m, gZ, gX+51292)
	a = m.M
aH:
	Y = 0
	goto aj
bF:
	d8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < d8 {
		N = av
		goto d
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = d9
	if d9 != 0 {
		N = av
		goto d
	}
	eI = av
	eJ = Y
	goto Z
bn:
	if y == 0 {
		goto D
	}
	es = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < es {
		goto D
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = et
	if et != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
D:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eu
	if ac == eu {
		goto E
	}
	ev = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ev {
		goto E
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ew
	if ew != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
E:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ex
	if ad == ex {
		goto F
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ey {
		goto F
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ez
	if ez != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
F:
	eA = *(*int32)(unsafe.Add(a, uint32(aI)+92))
	aR = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = J
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eB
	if aR == eB {
		goto G
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eC {
		goto G
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eD
	if eD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
G:
	if i == 0 {
		goto H
	}
	eE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eE {
		goto H
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eF
	if eF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	if h == 0 {
		N = d
		goto d
	}
	eG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eG {
		N = d
		goto d
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eH
	if eH != 0 {
		N = d
		goto d
	}
	eI = d
	eJ = h
	goto Z
bk:
	g2 = m.G1
	g3 = m.Env.Py_EnterRecursiveCall(m, g2+12755)
	a = m.M
	if g3 != 0 {
		goto aI
	}
	ee = m.T0[ed].(func(*base.Module, int32, int32, int32) int32)(m, g, ae, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ee != 0 {
		q = ee
		goto T
	}
	g4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g4 != 0 {
		goto aI
	}
	g5 = m.G1
	g6 = m.G20
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	m.Env.PyErr_SetString(m, g7, g5+51292)
	a = m.M
aI:
	q = 0
	goto T
bl:
	hc = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	bs = hc
	goto bm
}
func Fn4416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bH, fA, b, fB, bc, bd, bI, fC, fD, U, be, bJ, bf, bK, V, fE int32
	var bL, bM, fF, fG, fH, bN, bO, bg, bP, aK, bh, an, p, aL, bQ, fI int32
	var fJ, bR, l, aM, fK, fL, g, bS, bT, fM, z, bU, fN, fO, c, bV int32
	var bW, bX, bY, bZ, b0, W, b1, aN, fP, fQ, fR, E, b2, fS, fT, ao int32
	var b3, b4, b5, b6, b7, b8, b9, fU, fV, bi, r, ca, cb, cc, cd, ap int32
	var ce, cf, fW, cg, fX, ch, fY, fZ, n, ci, cj, f0, f1, ck, cl, cm int32
	var aO, f2, cn, f3, bj, aP, aQ, aR, co, aS, h, aq, ar, bk, s, t int32
	var i, d, f4, f5, cp, f6, bl, cq, bm, cr, bn, cs, aT, bo, ct, f7 int32
	var f8, f9, cu, cv, cw, cx, cy, cz, cA, e, aU, cB, cC, ga, cD, gb int32
	var gc, gd, ge, as, bp, cE, cF, gf, cG, gg, gh, gi, gj, gk, cH, gl int32
	var cI, gm, at, cJ, gn, cK, cL, cM, gp, bq, gq, au, cN, cO, gr, gs int32
	var gt, cP, br, A, cQ, gu, bs, gv, av, cR, cS, gw, gx, gy, cT, u int32
	var gz, cU, gA, cV, gB, gC, v, cW, cX, gD, cY, gE, cZ, gF, gG, X int32
	var c0, c1, gH, gI, aV, aW, c2, c3, c4, c5, c6, Y, aw, c7, bt, c8 int32
	var c9, da, db, dc, dd, de, df, dg, bu, gJ, aX, bv, gK, gL, gM, dh int32
	var di, gN, gO, q, ax, gP, dj, dk, F, gQ, dl, dm, gR, gS, dn, f int32
	var gT, do, dp, G, dq, dr, ds, aY, gU, H, dt, gV, aZ, bw, du, dv int32
	var dw, dx, ay, Z, dy, dz, dA, B, dB, dC, dD, dE, dF, dG, dH, a0 int32
	var gW, bx, I, gX, dI, by, dJ, bz, dK, gY, J, j, k, dL, dM, bA int32
	var dN, gZ, bB, g0, az, dO, dP, g1, g2, g3, bC, C, g4, g5, a1, a2 int32
	var dQ, dR, dS, dT, dU, aA, dV, aa, a3, dW, dX, dY, dZ, d0, d1, d2 int32
	var d3, d4, d5, d6, d7, d8, d9, g6, ea, g7, eb, g8, a4, ec, ed, a5 int32
	var ee, ef, eg, ab, ac, ad, ae, g9, eh, ha, hb, hc, ei, hd, he, hf int32
	var hg, o, ej, ek, el, em, hh, hi, hj, hk, hl, bD, en, eo, hm, bE int32
	var ep, a6, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, a7 int32
	var eD, eE, eF, eG, eH, eI, eJ, eK, eL, hn, ho, eM, hp, hq, hr, hs int32
	var af, eN, eO, eP, eQ, eR, ht, hu, eS, eT, D, K, eU, eV, hv, hw int32
	var hx, bF, hy, hz, aB, eW, eX, eY, eZ, e0, L, N, O, P, Q, R int32
	var S, e1, e2, e3, bG, e4, e5, T, ag, w, ah, ai, aj, x, ak, y int32
	var al, am, a8, e6, e7, e8, e9, a9, fa, fb, ba, fc, fd, fe, ff, fg int32
	var fh, fi, aC, aD, aE, aF, aG, aH, aI, fj, fk, fl, fm, fn, fo, fp int32
	var fq, fr, fs, ft, fu, fv, fw, bb, fx, fy, fz, aJ int32
	var hA int64
	_, _ = fH, hx
	bH = 0
	fA = m.G0
	b = fA - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bH
	fB = m.G1
	hA = *(*int64)(unsafe.Add(a, uint32(fB)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hA
	if l3 == bH {
		goto Z
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bc <= -1 {
		goto d
	}
	if bc == 0 {
		goto Z
	}
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto aP
	default:
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = V + 49170
	fE = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fE
	if -1 < l2 {
		goto aR
	}
	bL = V + 7192
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bL
	if -1 < l2 {
		goto aT
	}
	bM = V + 27538
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bM
	fF = m.G15
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_Format(m, fG, V+124398, b)
	a = m.M
d:
	fz = m.G1
	Fn4106(m, fz+49163, 1935, fz+3479)
	a = m.M
	aJ = 0
f:
	m.G0 = b + 80
	return aJ
ab:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	bQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bQ {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bQ + 1
aV:
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[77])))
	bR = 0
	l = Fn4099(m, fJ, bR, bR)
	a = m.M
	if l != 0 {
		goto aW
	}
	e4 = aL
	e5 = 1936
aX:
	T = 0
	ag = p
	w = e4
	ah = T
	ai = T
	aj = e5
	x = T
	ak = T
	y = T
	al = T
	am = T
e:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a8 == 0 {
		goto n
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < e6 {
		goto n
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = e7
	if e7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
n:
	if x == 0 {
		goto o
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e8 {
		goto o
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e9
	if e9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a9 == 0 {
		goto p
	}
	fa = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fa {
		goto p
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fb
	if fb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
p:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ba == 0 {
		goto q
	}
	fc = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fc {
		goto q
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fd
	if fd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
q:
	if y == 0 {
		goto r
	}
	fe = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fe {
		goto r
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ff
	if ff != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	if w == 0 {
		goto s
	}
	fg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fg {
		goto s
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fh
	if fh != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	fi = m.G1
	Fn4106(m, fi+49163, aj, fi+3479)
	a = m.M
	aC = ag
	aD = 0
	aE = ah
	aF = ai
	aG = ak
	aH = al
	aI = am
aY:
	if l == 0 {
		goto t
	}
	fj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fj {
		goto t
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fk
	if fk != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	if aE == 0 {
		goto u
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fl {
		goto u
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fm
	if fm != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
u:
	if aG == 0 {
		goto v
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fn {
		goto v
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fo
	if fo != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
v:
	if aF == 0 {
		goto w
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fp {
		goto w
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fq
	if fq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
w:
	if aI == 0 {
		goto x
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fr {
		goto x
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fs
	if fs != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
x:
	if aH == 0 {
		goto y
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ft {
		goto y
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fu
	if fu != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
y:
	if aC == 0 {
		goto z
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fv {
		goto z
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fw
	if fw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
z:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bb == 0 {
		aJ = aD
		goto f
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fx {
		aJ = aD
		goto f
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fy
	if fy != 0 {
		aJ = aD
		goto f
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	aJ = aD
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an
	p = an
	goto ab
A:
	*(*int32)(unsafe.Add(a, uint32(aK))) = bh + 1
	an = aK
	goto g
aZ:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	bP = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741824 <= bP {
		an = bg
		goto g
	}
	aK = bg
	bh = bP
	goto A
a0:
	if U == 0 {
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bN {
		goto d
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bO
	if bO != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto d
Z:
	switch l2 {
	case 0:
		goto a1
	case 1:
		goto aZ
	default:
		goto aQ
	}
aa:
	fC = m.G1
	fD = Fn4198(m, l3, l1+l2<<2, b+48, b+44, l2, bc, fC+49170)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if fD < 0 {
		goto a0
	}
	if U != 0 {
		p = U
		goto ab
	}
	be = m.G5
	bJ = *(*int32)(unsafe.Add(a, uint32(be)))
	if bJ < 1073741824 {
		aK = be
		bh = bJ
		goto A
	}
	an = be
	goto g
aP:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < bI {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = bI + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bd
	goto aa
a1:
	bf = m.G5
	bK = *(*int32)(unsafe.Add(a, uint32(bf)))
	if bK < 1073741824 {
		aK = bf
		bh = bK
		goto A
	}
	an = bf
	goto g
aR:
	bL = V + 6718
	goto aS
aT:
	bM = V + 124857
	goto aU
aW:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aM
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[78])))
	g = Fn4099(m, fL, aM, aM)
	a = m.M
	if g == 0 {
		e4 = aM
		e5 = 1937
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bS {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bS + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	bT = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fM
	z = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	if z == 0 {
		b0 = l
		goto a4
	}
	bU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bU {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bU + 1
a5:
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[81])))
	c = m.Env.PyObject_VectorcallMethod(m, fO, b+48, int32(-2147483647), z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	bV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bV {
		goto ac
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bW
	if bW != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ac:
	bX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bX {
		goto ad
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bY
	if bY != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ad:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bZ
	if c != 0 {
		goto a6
	}
	b0 = bZ
a4:
	W = 0
	ag = p
	w = W
	ah = g
	ai = W
	aj = 1938
	x = b0
	ak = W
	y = W
	al = W
	am = W
	goto e
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b1 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b1 + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	aN = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fR
	E = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[85])))
	if E == 0 {
		goto a8
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b2 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = b2 + 1
a9:
	fS = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[86])))
	ao = m.Env.PyObject_VectorcallMethod(m, fT, b+48, int32(-2147483646), E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b3 {
		goto ae
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b4
	if b4 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b5 {
		goto af
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b6
	if b6 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
af:
	if ao != 0 {
		goto ba
	}
a8:
	cc = 0
	cd = 1941
bb:
	ap = 0
	ag = p
	w = cc
	ah = g
	ai = ap
	aj = cd
	x = ap
	ak = c
	y = ap
	al = ap
	am = ap
	goto e
bc:
	ce = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ce {
		goto ag
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cf
	if cf != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ag:
	fW = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[82])))
	fX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(fX)+72))
	if ch == 0 {
		goto bd
	}
	fY = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, r, cg)
	a = m.M
	n = fY
be:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	ci = 1945
	if n == 0 {
		goto ah
	}
	cj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f0 = m.G14
	if cj == f0 {
		goto bf
	}
	f1 = m.G13
	if cj != f1 {
		goto bg
	}
bf:
	ck = *(*int32)(unsafe.Add(a, uint32(n)))
	if ck <= 1073741823 {
		goto bh
	}
	aS = 0
	h = n
	aq = 0
B:
	ar = b + 52
	bk = 0
	s = bk
	t = aS
	i = bk
	d = bk
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if aq != 0 {
		goto bi
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f5 = m.G14
	cp = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if f4 != f5 {
		goto bj
	}
	if cp <= t {
		goto h
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(f6+t<<2)))
	cq = *(*int32)(unsafe.Add(a, uint32(bl)))
	if cq < 1073741824 {
		bn = bl
		cs = cq
		goto ai
	}
	aT = bl
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aT
	e = aT
	aU = t + 1
bk:
	if s == 0 {
		goto D
	}
	cB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cB {
		goto D
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cC
	if cC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	ga = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[87])))
	if e == cD {
		goto ak
	}
	gb = m.G5
	if e == gb {
		goto i
	}
	gc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gd = m.G27
	if gc != gd {
		goto bl
	}
	ge = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ge != 1 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bp = as & 32
	cE = int32(uint32(as)>>2) & 7
	if cE == 1 {
		goto bm
	}
	if cE != 2 {
		goto bn
	}
	if bp == 0 {
		goto bo
	}
	if as&64 != 0 {
		goto bp
	}
	cF = 28
bq:
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(e+cF))))
	at = gf
j:
	if at != 45 {
		goto i
	}
ak:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cL
	cM = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[68])))
	bq = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[88])))
	gq = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, gp, bq, gq)
	a = m.M
	if au == cL {
		goto br
	}
	cN = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cN {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cN + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	A = au
bt:
	cQ = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[68])))
	bs = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[89])))
	gv = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, gu, bs, gv)
	a = m.M
	if av == 0 {
		goto bu
	}
	cR = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cR {
		u = av
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = cR + 1
	u = av
al:
	gz = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[90])))
	gA = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(gA)+72))
	if cV == 0 {
		goto bv
	}
	gB = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, u, cU)
	a = m.M
	v = gB
bw:
	if v != 0 {
		goto bx
	}
	O = 0
	P = 1947
	Q = u
	R = i
	S = d
b:
	ag = r
	w = O
	ah = g
	ai = e
	aj = P
	x = h
	ak = c
	y = Q
	al = R
	am = S
	goto e
ba:
	b7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < b7 {
		goto am
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = b8
	if b8 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
am:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b9 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b9 + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	bi = 0
	r = m.Env.PyObject_VectorcallMethod(m, fV, b+48, int32(-2147483646), bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ca {
		goto an
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cb
	if cb != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
an:
	if r != 0 {
		goto bc
	}
	cc = bi
	cd = 1944
	goto bb
bd:
	fZ = m.Env.PyObject_GetAttr(m, r, cg)
	a = m.M
	n = fZ
	goto be
ao:
	bG = 0
	ag = r
	w = bi
	ah = g
	ai = bG
	aj = ci
	x = e2
	ak = c
	y = e3
	al = bG
	am = bG
	goto e
ah:
	e1 = 0
	e2 = e1
	e3 = e1
	goto ao
ap:
	if 1073741823 < bj {
		aS = aP
		h = aQ
		aq = aR
		goto B
	}
	co = bj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = co
	if co != 0 {
		aS = aP
		h = aQ
		aq = aR
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aS = aP
	h = aQ
	aq = aR
	goto B
bg:
	aO = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if aO == 0 {
		goto ah
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(f2)+112))
	if cn != 0 {
		goto bz
	}
	e2 = aO
	e3 = 0
	goto ao
bh:
	cl = ck + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = cl
	cm = 0
	bj = cl
	aP = cm
	aQ = n
	aR = cm
	goto ap
bz:
	f3 = *(*int32)(unsafe.Add(a, uint32(n)))
	bj = f3
	aP = -1
	aQ = aO
	aR = cn
	goto ap
bA:
	O = L
	P = N
	Q = 0
	R = i
	S = d
	goto b
h:
	cv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cv {
		goto aq
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cw
	if cw != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aq:
	cx = m.G5
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < cy {
		cA = cx
		goto bB
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = cy + 1
	cA = cz
bB:
	aC = r
	aD = cA
	aE = g
	aF = s
	aG = c
	aH = i
	aI = d
	goto aY
bi:
	bo = m.T0[aq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bo
	if bo != 0 {
		e = bo
		aU = t
		goto bk
	}
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto h
	}
	f7 = m.G25
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = Fn4144(m, ct, f8)
	a = m.M
	if f9 != 0 {
		goto bC
	}
	cu = 0
	ag = r
	w = cu
	ah = g
	ai = s
	aj = ci
	x = h
	ak = c
	y = cu
	al = i
	am = d
	goto e
ai:
	*(*int32)(unsafe.Add(a, uint32(bn))) = cs + 1
	aT = bn
	goto aj
bj:
	if cp <= t {
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(h+16+t<<2)))
	cr = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cr {
		aT = bm
		goto aj
	}
	bn = bm
	cs = cr
	goto ai
bC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
a:
	goto bA
E:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	eU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eU {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eU + 1
bD:
	if D != 0 {
		goto bE
	}
	eV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eV + 52928
	hv = m.G41
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = m.Env.PyErr_Format(m, hw, eV+9011, b+32)
	a = m.M
	bF = 0
	O = bF
	P = 1951
	Q = bF
	R = K
	S = bF
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	bu = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gJ
	aX = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[93])))
	bv = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	gK = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[94])))
	if bv != gK {
		goto bF
	}
	dh = 24
bG:
	di = *(*int32)(unsafe.Add(a, uint32(aX+dh)))
	if di == 0 {
		goto ar
	}
	gN = m.T0[di].(func(*base.Module, int32, int32, int32, int32) int32)(m, aX, ar, -2147483646, 0)
	a = m.M
	q = gN
bH:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	if q == ax {
		goto k
	}
	gP = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[61])))
	F = m.Env.X_PyType_Lookup(m, dj, dk)
	a = m.M
	if F == 0 {
		goto bI
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(gQ)+136))
	if dl != 0 {
		goto bJ
	}
	dm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dm {
		f = F
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = dm + 1
	f = F
as:
	gT = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[62])))
	G = m.Env.X_PyType_Lookup(m, do, dp)
	a = m.M
	if G == 0 {
		goto bK
	}
	dq = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+136))
	if dr != 0 {
		goto bL
	}
	ds = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ds {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ds + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = G
	dt = dq
bN:
	gV = m.G12
	if dt == gV {
		goto bO
	}
	ay = H
	Z = 0
	dy = -2147483648
	dz = ar
bP:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	B = Fn4115(m, ay, dz, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	if Z == dA {
		goto F
	}
	dB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dB {
		goto F
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dC
	if dC != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
F:
	dD = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dD {
		goto at
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dE
	if dE != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
at:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dF
	if B == dF {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	dG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dG {
		goto au
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dH
	if dH != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	a0 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gW = *(*int32)(unsafe.Add(a, uint32(a0)+92))
	bx = gW
bQ:
	I = *(*int32)(unsafe.Add(a, uint32(bx)))
	if I == 0 {
		goto bR
	}
	gX = m.G5
	if I != gX {
		goto bS
	}
bR:
	dI = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if dI != 0 {
		bx = dI
		goto bQ
	}
	by = 0
	J = by
	j = by
	k = by
bT:
	if i == 0 {
		goto H
	}
	dL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dL {
		goto H
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dM
	if dM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bA
	dN = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[68])))
	bB = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[88])))
	g0 = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, gZ, bB, g0)
	a = m.M
	if az == bA {
		goto bU
	}
	dO = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dO {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = dO + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	C = az
bW:
	g4 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	g5 = m.G12
	if g4 == g5 {
		goto bX
	}
	dU = -2147483647
	aA = C
	dV = ar
	aa = 0
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa
	a3 = Fn4115(m, aA, dV, dU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	if aa == 0 {
		goto I
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dW {
		goto I
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dX
	if dX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	dY = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dY {
		goto av
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dZ
	if dZ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
av:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d0
	if a3 == d0 {
		goto bZ
	}
	if d == 0 {
		goto J
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d1 {
		goto J
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d2
	if d2 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d3
	if j == d3 {
		goto K
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d4 {
		goto K
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d5
	if d5 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	if J == 0 {
		goto L
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d6 {
		goto L
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = d7
	if d7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
L:
	if k == 0 {
		goto M
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d8 {
		goto M
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d9
	if d9 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	g6 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[66])))
	g7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(g7)+64))
	if eb != 0 {
		goto b0
	}
	g8 = m.Env.PyObject_Call(m, f, ea, int32(0))
	a = m.M
	af = g8
aw:
	eN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eN {
		goto ax
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eO
	if eO != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ax:
	if af != 0 {
		goto b1
	}
	eP = 0
	O = eP
	P = 1949
	Q = eP
	R = B
	S = a3
	goto b
bl:
	cJ = 0
	gn = m.Env.PyObject_RichCompare(m, e, cD, int32(2))
	a = m.M
	cK = Fn4208(m, gn)
	a = m.M
	if cJ <= cK {
		goto b2
	}
	L = cJ
	N = 1946
	goto a
bn:
	if bp == 0 {
		goto b3
	}
	if as&64 != 0 {
		goto b4
	}
	cH = 28
b5:
	cI = e + cH
b6:
	gm = *(*int32)(unsafe.Add(a, uint32(cI)))
	at = gm
	goto j
bo:
	gj = *(*int32)(unsafe.Add(a, uint32(e)+28))
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(gj))))
	at = gk
	goto j
bm:
	if bp == 0 {
		goto b7
	}
	if as&64 != 0 {
		goto b8
	}
	cG = 28
b9:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(e+cG))))
	at = gg
	goto j
bp:
	cF = 20
	goto bq
b7:
	gh = *(*int32)(unsafe.Add(a, uint32(e)+28))
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(gh))))
	at = gi
	goto j
b8:
	cG = 20
	goto b9
b3:
	gl = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cI = gl
	goto b6
b4:
	cH = 20
	goto b5
b2:
	if cK == 0 {
		goto i
	}
	goto ak
N:
	L = 0
	N = 1947
	goto a
br:
	cO = m.Env.PyErr_Occurred(m)
	a = m.M
	if cO == 0 {
		goto ay
	}
	gr = m.G22
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = m.Env.PyErr_GivenExceptionMatches(m, cO, gs)
	a = m.M
	if gt != 0 {
		goto ca
	}
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cP
	L = cP
	N = 1947
	goto a
ay:
	br = Fn4119(m, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = br
	if br == 0 {
		goto N
	}
	A = br
	goto bt
ca:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
bu:
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == 0 {
		goto cb
	}
	gw = m.G22
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = m.Env.PyErr_GivenExceptionMatches(m, cS, gx)
	a = m.M
	if gy == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cb:
	cT = Fn4119(m, bs)
	a = m.M
	if cT == 0 {
		goto N
	}
	u = cT
	goto al
bv:
	gC = m.Env.PyObject_GetAttr(m, u, cU)
	a = m.M
	v = gC
	goto bw
bx:
	cW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cW {
		goto az
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cX
	if cX != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
az:
	gD = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[95])))
	gE = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(gE)+72))
	if cZ == 0 {
		goto cc
	}
	gF = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, v, cY)
	a = m.M
	X = gF
cd:
	if X != 0 {
		goto ce
	}
	O = v
	P = 1947
	Q = 0
	R = i
	S = d
	goto b
cc:
	gG = m.Env.PyObject_GetAttr(m, v, cY)
	a = m.M
	X = gG
	goto cd
ce:
	c0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c0 {
		goto aA
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c1
	if c1 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aA:
	gH = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gI = m.G12
	if gH == gI {
		goto cf
	}
	c6 = -2147483647
	Y = 0
	aw = A
	c7 = ar
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y
	bt = Fn4115(m, aw, c7, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bt
	if Y == 0 {
		goto O
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c8 {
		goto O
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c9
	if c9 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	da = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < da {
		goto aB
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = db
	if db != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aB:
	dc = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dc {
		goto aC
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dd
	if dd != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aC:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = de
	if bt != 0 {
		goto ch
	}
	L = de
	N = 1947
	goto a
cf:
	aV = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(A)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < c2 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = c2 + 1
ci:
	c3 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < c3 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = c3 + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	c4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c4 {
		goto aD
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c5
	if c5 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aD:
	c6 = 2
	Y = aV
	aw = aW
	c7 = b + 48
	goto cg
ch:
	if d == 0 {
		goto P
	}
	df = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < df {
		goto P
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dg
	if dg != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	D = bt
	K = i
	goto E
ar:
	gO = m.Env.PyObject_VectorcallDict(m, aX, ar, int32(-2147483646), int32(0))
	a = m.M
	q = gO
	goto bH
bF:
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+85)))
	if gL&8 == 0 {
		goto ar
	}
	gM = *(*int32)(unsafe.Add(a, uint32(bv)+28))
	dh = gM
	goto bG
k:
	L = ax
	N = 1949
	goto a
bJ:
	dn = m.T0[dl].(func(*base.Module, int32, int32, int32) int32)(m, F, q, dj)
	a = m.M
	if dn == 0 {
		goto k
	}
	f = dn
	goto as
bI:
	gR = m.G4
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	m.Env.PyErr_SetObject(m, gS, dk)
	a = m.M
	L = ax
	N = 1949
	goto a
l:
	O = 0
	P = 1949
	Q = 0
	R = B
	S = d
	goto b
m:
	D = d
	K = B
	goto E
G:
	eS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eS {
		goto k
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eT
	if eT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	L = ax
	N = 1949
	goto a
bK:
	ht = m.G4
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	m.Env.PyErr_SetObject(m, hu, dp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	goto G
bL:
	aY = m.T0[dr].(func(*base.Module, int32, int32, int32) int32)(m, G, q, do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	if aY == 0 {
		goto G
	}
	gU = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	H = aY
	dt = gU
	goto bN
bO:
	aZ = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(H)+12))
	du = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < du {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = du + 1
ck:
	dv = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dv {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dv + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aZ
	dw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dw {
		goto aE
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dx
	if dx != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aE:
	ay = aZ
	Z = bw
	dy = 1
	dz = b + 48
	goto bP
bS:
	dJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dJ {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dJ + 1
cm:
	bz = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dK {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = dK + 1
cn:
	gY = m.Env.PyException_GetTraceback(m, I)
	a = m.M
	J = I
	j = bz
	k = gY
	goto bT
b0:
	hn = m.G1
	ho = m.Env.Py_EnterRecursiveCall(m, hn+12755)
	a = m.M
	if ho != 0 {
		goto aF
	}
	eM = m.T0[eb].(func(*base.Module, int32, int32, int32) int32)(m, f, ea, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eM != 0 {
		af = eM
		goto aw
	}
	hp = m.Env.PyErr_Occurred(m)
	a = m.M
	if hp != 0 {
		goto aF
	}
	hq = m.G1
	hr = m.G20
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	m.Env.PyErr_SetString(m, hs, hq+51292)
	a = m.M
aF:
	af = 0
	goto aw
c:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a5 == 0 {
		goto Q
	}
	ee = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ee {
		goto Q
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ef
	if ef != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
Q:
	eg = m.G1
	Fn4106(m, eg+49163, 1950, eg+3479)
	a = m.M
	Fn4107(m, a0, b+72, b+68, b+76)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if ae == 0 {
		goto R
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(g9)+64))
	if eh != 0 {
		goto co
	}
	ha = m.Env.PyObject_Call(m, f, ae, int32(0))
	a = m.M
	o = ha
aG:
	ej = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ej {
		goto aH
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ek
	if ek != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aH:
	el = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < el {
		goto aI
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = em
	if em != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aI:
	if o == 0 {
		goto R
	}
	hh = m.G18
	if o == hh {
		goto aJ
	}
	hi = m.G17
	if o == hi {
		goto aJ
	}
	hj = m.G5
	if o != hj {
		goto cp
	}
aJ:
	hk = m.G18
	bD = base.B2i32(o == hk)
cq:
	en = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < en {
		goto aK
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eo
	if eo != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aK:
	if bD < 0 {
		goto R
	}
	if bD != 0 {
		goto cr
	}
	hm = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn4145(m, hm, ab, ac, ad)
	a = m.M
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bE
R:
	ep = *(*int32)(unsafe.Add(a, uint32(a0)+92))
	a6 = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = J
	if a6 == 0 {
		goto S
	}
	eq = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eq {
		goto S
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = er
	if er != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
S:
	if j == 0 {
		goto T
	}
	es = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < es {
		goto T
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = et
	if et != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	if k != 0 {
		goto cs
	}
	goto l
bU:
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto ct
	}
	g1 = m.G22
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_GivenExceptionMatches(m, dP, g2)
	a = m.M
	if g3 == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ct:
	bC = Fn4119(m, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bC
	if bC == 0 {
		goto c
	}
	C = bC
	goto bW
bX:
	a1 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dQ {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dQ + 1
cu:
	dR = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dR {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = dR + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a2
	dS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dS {
		goto aL
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dT
	if dT != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aL:
	dU = 2
	aA = a2
	dV = b + 48
	aa = a1
	goto bY
bZ:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a4 == 0 {
		goto c
	}
	ec = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ec {
		goto c
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ed
	if ed != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	goto c
cs:
	eK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eK {
		goto l
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eL
	if eL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto l
cr:
	if ab == 0 {
		goto U
	}
	eu = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eu {
		goto U
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ev
	if ev != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
U:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ew
	if ac == ew {
		goto V
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ex {
		goto V
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ey
	if ey != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
V:
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ez
	if ad == ez {
		goto W
	}
	eA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eA {
		goto W
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eB
	if eB != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
W:
	eC = *(*int32)(unsafe.Add(a, uint32(a0)+92))
	a7 = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = J
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eD
	if a7 == eD {
		goto X
	}
	eE = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eE {
		goto X
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eF
	if eF != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
X:
	if j == 0 {
		goto Y
	}
	eG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eG {
		goto Y
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eH
	if eH != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Y:
	if k == 0 {
		goto m
	}
	eI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eI {
		goto m
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eJ
	if eJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto m
co:
	hb = m.G1
	hc = m.Env.Py_EnterRecursiveCall(m, hb+12755)
	a = m.M
	if hc != 0 {
		goto aM
	}
	ei = m.T0[eh].(func(*base.Module, int32, int32, int32) int32)(m, f, ae, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ei != 0 {
		o = ei
		goto aG
	}
	hd = m.Env.PyErr_Occurred(m)
	a = m.M
	if hd != 0 {
		goto aM
	}
	he = m.G1
	hf = m.G20
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	m.Env.PyErr_SetString(m, hg, he+51292)
	a = m.M
aM:
	o = 0
	goto aG
cp:
	hl = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	bD = hl
	goto cq
b1:
	eQ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eQ {
		goto aN
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eR
	if eR != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aN:
	D = a3
	K = B
	goto E
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	aB = m.Env.PyObject_VectorcallMethod(m, hz, b+48, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aB
	eW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eW {
		goto aO
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eX
	if eX != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aO:
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eY
	if aB == 0 {
		O = eY
		P = 1951
		Q = 0
		R = K
		S = D
		goto b
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eZ {
		s = e
		t = aU
		i = K
		d = D
		goto C
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = e0
	if e0 != 0 {
		s = e
		t = aU
		i = K
		d = D
		goto C
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	s = e
	t = aU
	i = K
	d = D
	goto C
}
func Fn6064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gO, b, cx, gP, a9, cy, bA, cz, bB, cA, gQ, gR, bC, cB, bD, cC int32
	var ba, gS, gT, gU, gV, gW, cD, bE, bF, cE, gX, cF, cG, bG, aq, ar int32
	var gY, gZ, g0, g1, cH, bH, cI, as, g2, g3, cJ, g4, at, cK, g5, g6 int32
	var j, bb, aK, cL, cM, cN, g7, g8, cO, N, cP, cQ, cR, g9, bI, ha int32
	var aL, cS, cT, hb, hc, hd, cU, o, he, cV, hf, cW, hg, hh, p, cX int32
	var cY, cZ, hi, hj, bJ, bK, c0, c1, c2, c3, au, aM, c4, c5, c, c6 int32
	var c7, c8, c9, da, db, hk, bL, hl, aN, dc, dd, hm, hn, ho, de, q int32
	var hp, hq, bM, bN, df, dg, dh, di, av, aO, dj, dk, d, dl, dm, dn int32
	var do, dp, dq, hr, bO, hs, aP, dr, ds, ht, hu, hv, dt, r, hw, du int32
	var hx, dv, hy, hz, h, aQ, dw, dx, dy, hA, bP, hB, aR, dz, dA, hC int32
	var hD, hE, dB, s, hF, dC, hG, dD, hH, hI, O, dE, bQ, dF, dG, hJ int32
	var hK, bR, bS, dH, dI, dJ, dK, aw, dL, k, dM, dN, hL, P, dO, e int32
	var dP, dQ, dR, dS, dT, dU, dV, dW, bT, dX, hM, bU, hN, aS, dY, dZ int32
	var hO, hP, hQ, d0, t, hR, d1, hS, d2, hT, hU, u, bc, d3, d4, hV int32
	var hW, bV, bW, d5, d6, d7, d8, d9, ax, aT, ea, l, eb, ec, ed, ee int32
	var hX, hY, hZ, h0, ef, eg, eh, ei, ej, ek, el, em, bX, h1, en, h2 int32
	var eo, h3, ay, h4, h5, f, aU, ep, eq, h6, h7, A, h8, er, h9, es int32
	var ia, ib, g, et, eu, ev, bY, ic, id, B, ew, ie, ex, ig, ey, ih int32
	var ii, v, ez, eA, ij, ik, bZ, b0, eB, eC, eD, eE, eF, b1, aV, eG int32
	var b2, eH, eI, b3, az, eJ, eK, il, im, b4, b5, eL, eM, eN, eO, b6 int32
	var aW, eP, eQ, eR, eS, eT, eU, eV, eW, eX, i, n, eY, in, b7, io int32
	var aX, eZ, e0, ip, iq, ir, e1, w, is, e2, it, e3, iu, iv, x, e4 int32
	var e5, iw, ix, b8, b9, e6, e7, e8, e9, Q, aA, fa, fb, iy, iz, R int32
	var fc, S, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, iA, ca, iB, aY int32
	var fn, fo, iC, iD, iE, fp, y, iF, fq, iG, fr, iH, iI, z, fs, ft int32
	var iJ, iK, cb, cc, fu, fv, fw, fx, aB, fy, T, fz, iL, U, fA, fB int32
	var fC, fD, fE, fF, fG, fH, fI, fJ, fK, bd, be, bf, fL, fM, fN, fO int32
	var fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, fZ, f0, bg, bh, bi, bj, bk, bl, bm, cd, ce, cf, cg, ch int32
	var ci, cj, ck, cl, C, D, E, F, G, H, I, J, K, f1, f2, V int32
	var W, X, Y, Z, aa, ab, ac, f3, f4, f5, f6, f7, f8, f9, ga, gb int32
	var gc, gd, ad, ae, af, ag, ah, ai, ge, gf, cm, cn, co, bn, bo, bp int32
	var bq, gg, aj, ak, al, am, an, ao, gh, gi, gj, gk, gl, gm, aZ, br int32
	var cp, bs, bt, bu, gn, gp, gq, ap, cq, cr, cs, ct, cu, cv, cw, gr int32
	var gs, a0, a1, a2, a3, a4, a5, a6, gt, gu, gv, gw, gx, gy, gz, gA int32
	var gB, gC, gD, gE, L, bv, gF, gG, bw, gH, gI, a7, bx, iM, iN, iO int32
	var by, gJ, gK, bz, gL, gM, gN, a8 int32
	var iP int64
	_, _ = gU, iO
	gO = m.G0
	b = gO - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	cx = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gP
	iP = *(*int64)(unsafe.Add(a, uint32(cx)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iP
	if l3 == 0 {
		goto F
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a9 < 0 {
		goto e
	}
	if a9 == 0 {
		goto F
	}
	cy = l1 + l2<<2
	switch l2 {
	case 0:
		goto aL
	case 1:
		goto G
	case 2:
		goto aM
	default:
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ba = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ba + 83901
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ba + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ba + 27538
	gS = m.G15
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, ba+124398, b)
	a = m.M
f:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bz == 0 {
		goto j
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gL {
		goto j
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gM
	if gM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
j:
	gN = m.G1
	Fn5680(m, gN+83850, 1898, gN+3791)
	a = m.M
	a8 = 0
g:
	m.G0 = b + 80
	return a8
e:
	by = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if by == 0 {
		goto f
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gJ {
		goto f
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gK
	if gK != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bx + 83901
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bx + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bx + 27538
	iM = m.G15
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	iO = m.Env.PyErr_Format(m, iN, bx+124398, b+32)
	a = m.M
	goto e
aO:
	a7 = aq + 2
	goto c
aP:
	a7 = aq + 3
	goto c
h:
	bH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	as = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g2 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[99])))
	cJ = 1
	g4 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[100])))
	at = Fn5659(m, g3, b+64, cJ, g4, cJ)
	a = m.M
	if at != 0 {
		goto aQ
	}
	cK = m.G1
	Fn5680(m, cK+83850, 1900, cK+3791)
	a = m.M
	L = 0
i:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bv == 0 {
		goto k
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gF {
		goto k
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gG
	if gG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
k:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bw == 0 {
		a8 = L
		goto g
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gH {
		a8 = L
		goto g
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gI
	if gI != 0 {
		a8 = L
		goto g
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	a8 = L
	goto g
H:
	cD = (2 - l2) & 3
	if cD == 0 {
		bG = l2
		goto aR
	}
	bE = l2
	bF = b + 56 + l2<<2
	cE = cD
aS:
	gX = *(*int32)(unsafe.Add(a, uint32(bF)))
	if gX == 0 {
		a7 = bE
		goto c
	}
	cF = bE + 1
	cG = cE + -1
	if cG != 0 {
		bE = cF
		bF = bF + 4
		cE = cG
		goto aS
	}
	bG = cF
aR:
	if uint32(l2+1) < 3 {
		goto h
	}
	aq = bG
	ar = b + 56 + bG<<2
aT:
	gY = *(*int32)(unsafe.Add(a, uint32(ar)))
	if gY == 0 {
		a7 = aq
		goto c
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	if gZ != 0 {
		goto aU
	}
	a7 = aq + 1
	goto c
aL:
	gV = m.G1
	gW = Fn5882(m, l3, cy, b+64, b+56, l2, a9, gV+83901)
	a = m.M
	if gW < 0 {
		goto e
	}
	goto H
F:
	if l2 != 2 {
		goto aN
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	cB = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cB {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cB + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cC {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cC + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bD
	goto h
G:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	cA = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cA {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cA + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bB
	gQ = m.G1
	gR = Fn5882(m, l3, cy, b+64, b+56, l2, a9, gQ+83901)
	a = m.M
	if gR < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto H
aM:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cz {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cz + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bA
	goto G
aU:
	g0 = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	if g0 == 0 {
		goto aO
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	if g1 == 0 {
		goto aP
	}
	cH = aq + 4
	if cH != 2 {
		aq = cH
		ar = ar + 16
		goto aT
	}
	goto h
aQ:
	g5 = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[98])))
	j = Fn5660(m, at, g6)
	a = m.M
	if j != 0 {
		goto aZ
	}
	bb = 0
	aZ = at
	br = bb
	cp = 1900
	bs = bb
	bt = bb
	bu = bb
I:
	gn = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gn {
		goto J
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gp
	if gp != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
J:
	gq = m.G1
	Fn5680(m, gq+83850, cp, gq+3791)
	a = m.M
	ap = 0
	if j == ap {
		a0 = ap
		a1 = br
		a2 = ap
		a3 = bs
		a4 = bt
		a5 = bu
		a6 = ap
		goto a0
	}
	cq = br
	cr = bs
	cs = bt
	ct = bu
	cu = ap
	cv = ap
	cw = ap
K:
	gr = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gr {
		goto L
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gs
	if gs != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	a0 = cv
	a1 = cq
	a2 = cw
	a3 = cr
	a4 = cs
	a5 = ct
	a6 = cu
a0:
	if a1 == 0 {
		goto l
	}
	gt = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gt {
		goto l
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gu
	if gu != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
l:
	if a3 == 0 {
		goto m
	}
	gv = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gv {
		goto m
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gw
	if gw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
m:
	if a4 == 0 {
		goto n
	}
	gx = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gx {
		goto n
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gy
	if gy != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
n:
	if a5 == 0 {
		goto o
	}
	gz = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gz {
		goto o
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gA
	if gA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
o:
	if a6 == 0 {
		goto p
	}
	gB = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gB {
		goto p
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gC
	if gC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
p:
	if a0 == 0 {
		L = a2
		goto i
	}
	gD = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gD {
		L = a2
		goto i
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gE
	if gE != 0 {
		L = a2
		goto i
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	L = a2
	goto i
aZ:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aK + 1
	if aK == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	cL = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cL {
		goto M
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cM
	if cM != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
M:
	cN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cN {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cN + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cI
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	cO = 0
	N = m.Env.PyObject_VectorcallMethod(m, g8, b+64, int32(-2147483646), cO)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cP {
		goto N
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cQ
	if cQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
N:
	if N != 0 {
		goto a2
	}
	gf = 1902
a3:
	cm = gf
	cn = cO
	co = 0
O:
	bn = cm
	bo = cn
	bp = co
	bq = 0
r:
	gg = 0
	aj = bn
	ak = bo
	al = bp
	am = bq
	an = gg
	ao = gg
a:
	gh = m.G1
	Fn5680(m, gh+83850, aj, gh+3791)
	a = m.M
	gi = ak
	gj = al
	gk = am
	gl = an
	gm = ao
a4:
	cq = N
	cr = gi
	cs = gj
	ct = gk
	cu = gl
	cv = gm
	cw = 0
	goto K
a2:
	cR = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[102])))
	bI = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[103])))
	ha = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, g9, bI, ha)
	a = m.M
	if aL == 0 {
		goto a5
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cS {
		o = aL
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cS + 1
	o = aL
P:
	he = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[104])))
	hf = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(hf)+72))
	if cW == 0 {
		goto a6
	}
	hg = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, o, cV)
	a = m.M
	p = hg
a7:
	if p != 0 {
		goto a8
	}
	cX = 0
	fN = o
	fO = cX
	fP = cX
	fQ = 1903
a9:
	fR = 0
	fS = fN
	fT = fO
	fU = fP
	fV = fR
	fW = fR
	fX = fQ
ba:
	fY = 0
	aC = fS
	aD = fY
	aE = fT
	aF = fU
	aG = fV
	aH = fW
	aI = fX
	aJ = fY
s:
	fZ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fZ {
		bg = aD
		bh = aE
		bi = aF
		bj = aG
		bk = aH
		bl = aI
		bm = aJ
		goto t
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = f0
	if f0 != 0 {
		bg = aD
		bh = aE
		bi = aF
		bj = aG
		bk = aH
		bl = aI
		bm = aJ
		goto t
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	bg = aD
	bh = aE
	bi = aF
	bj = aG
	bk = aH
	bl = aI
	bm = aJ
t:
	cd = bg
	ce = bh
	cf = bi
	cg = bj
	ch = bk
	ci = bl
	cj = bm
	ck = 0
bb:
	cl = 0
	if cd == cl {
		V = cl
		W = ce
		X = cf
		Y = cg
		Z = ch
		aa = ci
		ab = cj
		ac = ck
		goto u
	}
	C = cl
	D = cd
	E = ce
	F = cf
	G = cg
	H = ch
	I = ci
	J = cj
	K = ck
d:
	f1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < f1 {
		V = C
		W = E
		X = F
		Y = G
		Z = H
		aa = I
		ab = J
		ac = K
		goto u
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = f2
	if f2 != 0 {
		V = C
		W = E
		X = F
		Y = G
		Z = H
		aa = I
		ab = J
		ac = K
		goto u
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	V = C
	W = E
	X = F
	Y = G
	Z = H
	aa = I
	ab = J
	ac = K
u:
	if ab == 0 {
		goto v
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < f3 {
		goto v
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = f4
	if f4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
v:
	if V == 0 {
		ad = W
		ae = X
		af = Y
		ag = Z
		ah = aa
		ai = ac
		goto b
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < f5 {
		ad = W
		ae = X
		af = Y
		ag = Z
		ah = aa
		ai = ac
		goto b
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = f6
	if f6 != 0 {
		ad = W
		ae = X
		af = Y
		ag = Z
		ah = aa
		ai = ac
		goto b
	}
	f7 = V
	f8 = W
	f9 = X
	ga = Y
	gb = Z
	gc = aa
	gd = ac
bc:
	m.Env.X_Py_Dealloc(m, f7)
	a = m.M
	ad = f8
	ae = f9
	af = ga
	ag = gb
	ah = gc
	ai = gd
b:
	ge = m.G1
	Fn5680(m, ge+83850, ah, ge+3791)
	a = m.M
	gi = ad
	gj = ae
	gk = af
	gl = ag
	gm = ai
	goto a4
Q:
	gf = 1903
	goto a3
a5:
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT == 0 {
		goto bd
	}
	hb = m.G22
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_GivenExceptionMatches(m, cT, hc)
	a = m.M
	if hd == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bd:
	cU = Fn5683(m, bI)
	a = m.M
	if cU == 0 {
		goto Q
	}
	o = cU
	goto P
a6:
	hh = m.Env.PyObject_GetAttr(m, o, cV)
	a = m.M
	p = hh
	goto a7
R:
	cm = 1905
	cn = c
	co = da
	goto O
S:
	bn = 1906
	bo = c
	bp = d
	bq = dp
	goto r
a8:
	cY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cY {
		goto T
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cZ
	if cZ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	hi = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hj = m.G12
	if hi == hj {
		goto be
	}
	au = 0
	aM = p
	c4 = b + 68
	c5 = -2147483647
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	c = Fn5667(m, aM, c4, c5)
	a = m.M
	if au == 0 {
		goto w
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c6 {
		goto w
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c7
	if c7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
w:
	c8 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < c8 {
		goto U
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = c9
	if c9 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
U:
	da = 0
	if c != 0 {
		goto bg
	}
	cm = 1903
	cn = 0
	co = da
	goto O
be:
	bJ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < c0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = c0 + 1
bh:
	c1 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < c1 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = c1 + 1
bi:
	c2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c2 {
		goto V
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c3
	if c3 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
V:
	au = bK
	aM = bJ
	c4 = b + 64
	c5 = 2
	goto bf
bg:
	db = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[102])))
	bL = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[105])))
	hl = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, hk, bL, hl)
	a = m.M
	if aN == 0 {
		goto bj
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dc {
		q = aN
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = dc + 1
	q = aN
W:
	hp = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hq = m.G12
	if hp == hq {
		goto bk
	}
	av = 0
	aO = q
	dj = b + 68
	dk = -2147483647
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	d = Fn5667(m, aO, dj, dk)
	a = m.M
	if av == 0 {
		goto x
	}
	dl = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dl {
		goto x
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dm
	if dm != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
x:
	dn = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dn {
		goto X
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = do
	if do != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
X:
	dp = 0
	if d != 0 {
		goto bm
	}
	bn = 1905
	bo = c
	bp = 0
	bq = dp
	goto r
bj:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto bn
	}
	hm = m.G22
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = m.Env.PyErr_GivenExceptionMatches(m, dd, hn)
	a = m.M
	if ho == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	de = Fn5683(m, bL)
	a = m.M
	if de == 0 {
		goto R
	}
	q = de
	goto W
bk:
	bM = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(q)+12))
	df = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < df {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = df + 1
bo:
	dg = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < dg {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = dg + 1
bp:
	dh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dh {
		goto Y
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = di
	if di != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Y:
	av = bN
	aO = bM
	dj = b + 64
	dk = 2
	goto bl
bm:
	dq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[102])))
	bO = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[103])))
	hs = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, hr, bO, hs)
	a = m.M
	if aP == 0 {
		goto bq
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dr {
		r = aP
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = dr + 1
	r = aP
Z:
	hw = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[106])))
	hx = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(hx)+72))
	if dv == 0 {
		goto br
	}
	hy = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, r, du)
	a = m.M
	h = hy
bs:
	if h != 0 {
		goto bt
	}
	aQ = 0
	C = aQ
	D = r
	E = c
	F = d
	G = aQ
	H = aQ
	I = 1906
	J = aQ
	K = aQ
	goto d
bq:
	ds = m.Env.PyErr_Occurred(m)
	a = m.M
	if ds == 0 {
		goto bu
	}
	ht = m.G22
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_GivenExceptionMatches(m, ds, hu)
	a = m.M
	if hv == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	dt = Fn5683(m, bO)
	a = m.M
	if dt == 0 {
		goto S
	}
	r = dt
	goto Z
br:
	hz = m.Env.PyObject_GetAttr(m, r, du)
	a = m.M
	h = hz
	goto bs
bt:
	dw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dw {
		goto aa
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dx
	if dx != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aa:
	dy = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[102])))
	bP = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[107])))
	hB = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, hA, bP, hB)
	a = m.M
	if aR == 0 {
		goto bv
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dz {
		s = aR
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = dz + 1
	s = aR
ab:
	hF = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[108])))
	hG = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(hG)+72))
	if dD == 0 {
		goto bw
	}
	hH = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, s, dC)
	a = m.M
	O = hH
bx:
	dE = 1906
	if O != 0 {
		goto by
	}
	bQ = 0
	aC = h
	aD = s
	aE = c
	aF = d
	aG = bQ
	aH = bQ
	aI = dE
	aJ = bQ
	goto s
ac:
	fN = h
	fO = c
	fP = d
	fQ = 1906
	goto a9
bv:
	dA = m.Env.PyErr_Occurred(m)
	a = m.M
	if dA == 0 {
		goto bz
	}
	hC = m.G22
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = m.Env.PyErr_GivenExceptionMatches(m, dA, hD)
	a = m.M
	if hE == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bz:
	dB = Fn5683(m, bP)
	a = m.M
	if dB == 0 {
		goto ac
	}
	s = dB
	goto ab
bw:
	hI = m.Env.PyObject_GetAttr(m, s, dC)
	a = m.M
	O = hI
	goto bx
by:
	dF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dF {
		goto ad
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dG
	if dG != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ad:
	hJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hK = m.G12
	if hJ == hK {
		goto bA
	}
	aw = h
	dL = b + 68
	k = 0
	dM = -2147483647
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	dN = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hL
	P = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[109])))
	if P == 0 {
		goto bC
	}
	dO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dO {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = dO + 1
bD:
	e = m.Env.PyObject_Vectorcall(m, aw, dL, dM, P)
	a = m.M
	if k == 0 {
		goto y
	}
	dP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dP {
		goto y
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dQ
	if dQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	dR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dR {
		goto ae
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dS
	if dS != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ae:
	dT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dT {
		goto af
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dU
	if dU != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
af:
	dV = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dV {
		goto ag
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dW
	if dW != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ag:
	if e != 0 {
		goto bE
	}
	bT = 0
	ad = c
	ae = d
	af = bT
	ag = bT
	ah = 1906
	ai = bT
	goto b
bA:
	bR = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < dH {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = dH + 1
bF:
	dI = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < dI {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = dI + 1
bG:
	dJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dJ {
		goto ah
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dK
	if dK != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ah:
	aw = bR
	dL = b + 64
	k = bS
	dM = 2
	goto bB
z:
	bn = 1907
	bo = c
	bp = d
	bq = e
	goto r
ai:
	el = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < el {
		goto aj
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = em
	if em != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aj:
	if ek != 0 {
		i = e
		n = 0
		goto ak
	}
	bX = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h1
	en = 0
	h2 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[111])))
	eo = 1
	h3 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[112])))
	ay = Fn5659(m, h2, b+64, eo, h3, eo)
	a = m.M
	if ay != 0 {
		goto bH
	}
	aj = 1908
	ak = c
	al = d
	am = e
	an = 0
	ao = en
	goto a
bC:
	eg = 0
	if k == eg {
		goto A
	}
	eh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eh {
		goto A
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ei
	if ei != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	ej = 0
	aC = aw
	aD = ej
	aE = c
	aF = d
	aG = eg
	aH = ej
	aI = dE
	aJ = O
	goto s
bE:
	dX = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[102])))
	bU = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[113])))
	hN = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, hM, bU, hN)
	a = m.M
	if aS == 0 {
		goto bI
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dY {
		t = aS
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = dY + 1
	t = aS
al:
	hR = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[114])))
	hS = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(hS)+72))
	if d2 == 0 {
		goto bJ
	}
	hT = m.T0[d2].(func(*base.Module, int32, int32) int32)(m, t, d1)
	a = m.M
	u = hT
bK:
	if u != 0 {
		goto bL
	}
	bc = 0
	C = bc
	D = t
	E = c
	F = d
	G = e
	H = bc
	I = 1907
	J = bc
	K = bc
	goto d
bI:
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ == 0 {
		goto bM
	}
	hO = m.G22
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = m.Env.PyErr_GivenExceptionMatches(m, dZ, hP)
	a = m.M
	if hQ == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bM:
	d0 = Fn5683(m, bU)
	a = m.M
	if d0 == 0 {
		goto z
	}
	t = d0
	goto al
bJ:
	hU = m.Env.PyObject_GetAttr(m, t, d1)
	a = m.M
	u = hU
	goto bK
bL:
	d3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d3 {
		goto am
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d4
	if d4 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
am:
	hV = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hW = m.G12
	if hV == hW {
		goto bN
	}
	d9 = b + 68
	ax = 0
	aT = u
	ea = -2147483647
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	l = Fn5667(m, aT, d9, ea)
	a = m.M
	if ax == 0 {
		goto B
	}
	eb = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eb {
		goto B
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ec
	if ec != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
B:
	ed = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ed {
		goto an
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ee
	if ee != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
an:
	if l == 0 {
		goto z
	}
	hX = m.G18
	if l == hX {
		goto ao
	}
	hY = m.G17
	if l == hY {
		goto ao
	}
	hZ = m.G5
	if l != hZ {
		goto bP
	}
ao:
	h0 = m.G18
	ek = base.B2i32(l == h0)
	goto ai
bN:
	bV = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(u)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < d5 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = d5 + 1
bQ:
	d6 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < d6 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = d6 + 1
bR:
	d7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d7 {
		goto ap
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d8
	if d8 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ap:
	d9 = b + 64
	ax = bW
	aT = bV
	ea = 2
	goto bO
bP:
	ef = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= ef {
		ek = ef
		goto ai
	}
	aZ = l
	br = N
	cp = 1907
	bs = c
	bt = d
	bu = e
	goto I
ak:
	eY = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[102])))
	b7 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[103])))
	io = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	aX = m.Env.X_PyDict_GetItem_KnownHash(m, in, b7, io)
	a = m.M
	if aX == 0 {
		goto bS
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eZ {
		w = aX
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = eZ + 1
	w = aX
aq:
	is = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[115])))
	it = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(it)+72))
	if e3 == 0 {
		goto bT
	}
	iu = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, w, e2)
	a = m.M
	x = iu
bU:
	if x != 0 {
		goto bV
	}
	bd = w
	be = 1914
	bf = 0
bW:
	fL = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fL {
		ad = c
		ae = d
		af = i
		ag = n
		ah = be
		ai = bf
		goto b
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fM
	if fM == 0 {
		f7 = bd
		f8 = c
		f9 = d
		ga = i
		gb = n
		gc = be
		gd = bf
		goto bc
	}
	ad = c
	ae = d
	af = i
	ag = n
	ah = be
	ai = bf
	goto b
bH:
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[110])))
	f = Fn5660(m, ay, h5)
	a = m.M
	if f == 0 {
		aZ = ay
		br = N
		cp = 1908
		bs = c
		bt = d
		bu = e
		goto I
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aU + 1
	if aU == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	ep = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ep {
		goto ar
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eq
	if eq != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ar:
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[103])))
	A = Fn5661(m, h7)
	a = m.M
	if A == 0 {
		aj = 1910
		ak = c
		al = d
		am = e
		an = f
		ao = en
		goto a
	}
	h8 = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[116])))
	h9 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	es = *(*int32)(unsafe.Add(a, uint32(h9)+72))
	if es == 0 {
		goto bX
	}
	ia = m.T0[es].(func(*base.Module, int32, int32) int32)(m, A, er)
	a = m.M
	g = ia
bY:
	if g != 0 {
		goto bZ
	}
	fS = A
	fT = c
	fU = d
	fV = e
	fW = f
	fX = 1910
	goto ba
bX:
	ib = m.Env.PyObject_GetAttr(m, A, er)
	a = m.M
	g = ib
	goto bY
bZ:
	et = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < et {
		goto as
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eu
	if eu != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
as:
	ev = 0
	bY = 1911
	ic = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[103])))
	B = Fn5661(m, id)
	a = m.M
	if B == 0 {
		ew = 0
		C = ew
		D = g
		E = c
		F = d
		G = e
		H = f
		I = bY
		J = ev
		K = ew
		goto d
	}
	ie = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[117])))
	ig = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(ig)+72))
	if ey == 0 {
		goto b0
	}
	ih = m.T0[ey].(func(*base.Module, int32, int32) int32)(m, B, ex)
	a = m.M
	v = ih
b1:
	if v != 0 {
		goto b2
	}
	C = B
	D = g
	E = c
	F = d
	G = e
	H = f
	I = bY
	J = ev
	K = 0
	goto d
b0:
	ii = m.Env.PyObject_GetAttr(m, B, ex)
	a = m.M
	v = ii
	goto b1
b2:
	ez = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ez {
		goto at
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eA
	if eA != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
at:
	ij = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ik = m.G12
	if ij == ik {
		goto b3
	}
	eF = b + 68
	b1 = 0
	aV = v
	eG = -2147483646
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b1
	b2 = Fn5667(m, aV, eF, eG)
	a = m.M
	Fn5630(m, b1)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eH {
		goto au
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eI
	if eI != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
au:
	if b2 != 0 {
		goto b5
	}
	b3 = 0
	C = b3
	D = g
	E = c
	F = d
	G = e
	H = f
	I = bY
	J = b3
	K = b3
	goto d
b3:
	bZ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	eB = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < eB {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = eB + 1
b6:
	eC = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < eC {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = eC + 1
b7:
	eD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eD {
		goto av
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eE
	if eE != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
av:
	eF = b + 64
	b1 = b0
	aV = bZ
	eG = 3
	goto b4
b5:
	az = m.Env.PyList_New(m, int32(2))
	a = m.M
	if az == 0 {
		aC = b2
		aD = g
		aE = c
		aF = d
		aG = e
		aH = f
		aI = 1911
		aJ = 0
		goto s
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eJ {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eJ + 1
b8:
	eK = *(*int32)(unsafe.Add(a, uint32(az)+12))
	*(*int32)(unsafe.Add(a, uint32(eK)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(eK))) = e
	il = *(*int32)(unsafe.Add(a, uint32(g)+4))
	im = m.G12
	if il == im {
		goto b9
	}
	b6 = 0
	aW = g
	eP = b + 68
	eQ = -2147483647
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	eR = Fn5667(m, aW, eP, eQ)
	a = m.M
	Fn5630(m, b6)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eS {
		goto aw
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eT
	if eT != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aw:
	eU = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eU {
		goto ax
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eV
	if eV != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ax:
	if eR != 0 {
		goto cb
	}
	aj = 1910
	ak = c
	al = d
	am = e
	an = f
	ao = 0
	goto a
b9:
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	eL = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < eL {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = eL + 1
cc:
	eM = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < eM {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = eM + 1
cd:
	eN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eN {
		goto ay
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eO
	if eO != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ay:
	b6 = b5
	aW = b4
	eP = b + 64
	eQ = 2
	goto ca
cb:
	eW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eW {
		goto az
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eX
	if eX != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
az:
	i = eR
	n = f
	goto ak
aA:
	aj = 1914
	ak = c
	al = d
	am = i
	an = n
	ao = 0
	goto a
bS:
	e0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e0 == 0 {
		goto ce
	}
	ip = m.G22
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = m.Env.PyErr_GivenExceptionMatches(m, e0, iq)
	a = m.M
	if ir == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ce:
	e1 = Fn5683(m, b7)
	a = m.M
	if e1 == 0 {
		goto aA
	}
	w = e1
	goto aq
bT:
	iv = m.Env.PyObject_GetAttr(m, w, e2)
	a = m.M
	x = iv
	goto bU
bV:
	e4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < e4 {
		goto aB
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e5
	if e5 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aB:
	iw = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ix = m.G12
	if iw == ix {
		goto cf
	}
	Q = 0
	aA = x
	fa = b + 64 | 4
	fb = -2147483647
cg:
	iy = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = iy
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	iz = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[118])))
	if R == 0 {
		fk = Q
		fl = aA
		goto ch
	}
	fc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fc {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = fc + 1
ci:
	S = m.Env.PyObject_Vectorcall(m, aA, fa, fb, R)
	a = m.M
	if Q == 0 {
		goto D
	}
	fd = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fd {
		goto D
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fe
	if fe != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
D:
	ff = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ff {
		goto aC
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fg
	if fg != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aC:
	fh = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fh {
		goto aD
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fi
	if fi != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aD:
	if S != 0 {
		goto cj
	}
	fj = 0
	fk = fj
	fl = fj
ch:
	bg = fk
	bh = c
	bi = d
	bj = i
	bk = n
	bl = 1914
	bm = fl
	goto t
cf:
	b8 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < e6 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = e6 + 1
ck:
	e7 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < e7 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = e7 + 1
cl:
	e8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e8 {
		goto aE
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e9
	if e9 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aE:
	Q = b9
	aA = b8
	fa = b + 64
	fb = 2
	goto cg
cj:
	fm = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[102])))
	ca = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[103])))
	iB = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, iA, ca, iB)
	a = m.M
	if aY == 0 {
		goto cm
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fn {
		y = aY
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = fn + 1
	y = aY
aF:
	iF = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[119])))
	iG = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(iG)+72))
	if fr == 0 {
		goto cn
	}
	iH = m.T0[fr].(func(*base.Module, int32, int32) int32)(m, y, fq)
	a = m.M
	z = iH
co:
	if z != 0 {
		goto cp
	}
	bd = y
	be = 1917
	bf = S
	goto bW
cm:
	fo = m.Env.PyErr_Occurred(m)
	a = m.M
	if fo == 0 {
		goto aG
	}
	iC = m.G22
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = m.Env.PyErr_GivenExceptionMatches(m, fo, iD)
	a = m.M
	if iE != 0 {
		goto cq
	}
	aj = 1917
	ak = c
	al = d
	am = i
	an = n
	ao = S
	goto a
aG:
	fp = Fn5683(m, ca)
	a = m.M
	if fp != 0 {
		y = fp
		goto aF
	}
	aj = 1917
	ak = c
	al = d
	am = i
	an = n
	ao = S
	goto a
cq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aG
cn:
	iI = m.Env.PyObject_GetAttr(m, y, fq)
	a = m.M
	z = iI
	goto co
cp:
	fs = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fs {
		goto aH
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ft
	if ft != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aH:
	iJ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	iK = m.G12
	if iJ == iK {
		goto cr
	}
	aB = z
	fy = -2147483648
	T = 0
	fz = b + 64 | 4
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	iL = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[120])))
	if U == 0 {
		fJ = aB
		fK = T
		goto ct
	}
	fA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fA {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = fA + 1
cu:
	fB = m.Env.PyObject_Vectorcall(m, aB, fz, fy, U)
	a = m.M
	if T == 0 {
		goto E
	}
	fC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fC {
		goto E
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fD
	if fD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
E:
	fE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fE {
		goto aI
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fF
	if fF != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aI:
	fG = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fG {
		goto aJ
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fH
	if fH != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aJ:
	if fB != 0 {
		cq = N
		cr = c
		cs = d
		ct = i
		cu = n
		cv = S
		cw = fB
		goto K
	}
	fI = 0
	fJ = fI
	fK = fI
ct:
	cd = fJ
	ce = c
	cf = d
	cg = i
	ch = n
	ci = 1917
	cj = fK
	ck = S
	goto bb
cr:
	cb = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < fu {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = fu + 1
cv:
	fv = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < fv {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = fv + 1
cw:
	fw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fw {
		goto aK
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fx
	if fx != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aK:
	aB = cb
	fy = 1
	T = cc
	fz = b + 64
	goto cs
}
func Fn7303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, bs, b, bt, U, V, am, bu, bv, l, G, bw, bx, by, H, an int32
	var j, ao, bz, W, bA, x, ap, I, bB, bC, bD, aq, ar, as, bE, bF int32
	var bG, at, g, au, av, bH, bI, r, aw, bJ, ax, bK, ay, bL, bM, s int32
	var bN, bO, X, Y, az, aA, aB, aC, aD, y, t, aE, Z, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, bP, bQ, aa, aN, bR, bS, J, bT, aO, bU, aP int32
	var bV, c, ab, bW, aQ, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var K, aR, aS, h, b8, aT, b9, aU, ca, cb, d, aV, aW, ac, cc, aX int32
	var aY, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, L, co, ad, N int32
	var aZ, f, cp, cq, ae, e, af, cr, a0, a1, cs, ct, cu, cv, cw, cx int32
	var cy, cz, cA, cB, cC, O, cD, P, ag, a2, i, a3, cE, cF, a4, cG int32
	var cH, cI, Q, a5, ah, ai, aj, a6, R, a7, a8, a9, ba, bb, bc, u int32
	var v, w, bd, be, bf, z, A, B, C, D, bg, bh, E, n, S, o int32
	var bi, bj, bk, bl, bm, ak, p, q, bn, bo, k, T, bp, bq, br, F int32
	var cJ int64
	_, _ = by, bD
	al = 0
	bs = m.G0
	b = bs - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	bt = m.G1
	cJ = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cJ
	if l3 == al {
		goto r
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto a
	}
	if U == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 57490
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 124857
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, I+124398, b)
	a = m.M
a:
	br = m.G1
	Fn7238(m, br+57460, 105, br+2193)
	a = m.M
	F = 0
d:
	m.G0 = b + 96
	return F
b:
	T = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if T == 0 {
		F = k
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bp {
		F = k
		goto d
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bq
	if bq != 0 {
		F = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	F = k
	goto d
c:
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bn {
		k = q
		goto b
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bo
	if bo != 0 {
		k = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	k = q
	goto b
e:
	if n == 0 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		goto g
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bj
	if bj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	if o == 0 {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bk {
		goto h
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bl
	if bl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	bm = m.G1
	Fn7238(m, bm+57460, S, bm+2193)
	a = m.M
	ak = 0
	if E == ak {
		k = ak
		goto b
	}
	p = E
	q = ak
	goto c
i:
	bg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bg {
		E = z
		n = A
		S = C
		o = D
		goto e
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bh
	if bh != 0 {
		E = z
		n = A
		S = C
		o = D
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	E = z
	n = A
	S = C
	o = D
	goto e
j:
	b8 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[125])))
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if aU == 0 {
		goto H
	}
	ca = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, j, aT)
	a = m.M
	d = ca
I:
	aV = 0
	if d != 0 {
		goto J
	}
	aW = 0
	u = aW
	v = aW
	w = aV
f:
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bd {
		goto t
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = be
	if be != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	bf = 112
	if v == 0 {
		E = c
		n = u
		S = bf
		o = w
		goto e
	}
	z = c
	A = u
	B = v
	C = bf
	D = w
	goto i
k:
	aS = m.G1
	Fn7238(m, aS+57460, 108, aS+2193)
	a = m.M
	k = 0
	goto b
l:
	au = 108
	av = 0
	bH = m.G5
	bI = m.G27
	r = m.Env.PyNumber_Or(m, bI, bH)
	a = m.M
	if r != 0 {
		goto K
	}
	aw = 0
	z = aw
	A = aw
	B = g
	C = au
	D = av
	goto i
L:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto M
	}
	bE = m.G22
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_GivenExceptionMatches(m, as, bF)
	a = m.M
	if bG == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	at = Fn7240(m, W)
	a = m.M
	if at == 0 {
		goto k
	}
	g = at
	goto l
N:
	if l == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	if ar != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
m:
	ao = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[122])))
	W = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[123])))
	bA = *(*int32)(unsafe.Add(a, uint32(W)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bz, W, bA)
	a = m.M
	if x == 0 {
		goto L
	}
	ap = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ap {
		g = x
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ap + 1
	g = x
	goto l
r:
	if l2 != 1 {
		goto G
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < an {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = an + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	j = H
	goto m
s:
	bu = m.G1
	bv = Fn7284(m, l3, l1+l2<<2, b+64, b+60, l2, U, bu+57490)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bv < 0 {
		goto N
	}
	if l2 != 0 {
		j = l
		goto m
	}
	if l != 0 {
		j = l
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 57490
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 124857
	bw = m.G15
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, G+124398, b+32)
	a = m.M
	goto a
F:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < am {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = am + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	goto s
K:
	bJ = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[124])))
	bK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if ay == 0 {
		goto Q
	}
	bL = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, j, ax)
	a = m.M
	s = bL
R:
	if s != 0 {
		goto S
	}
	z = 0
	A = r
	B = g
	C = au
	D = av
	goto i
Q:
	bM = m.Env.PyObject_GetAttr(m, j, ax)
	a = m.M
	s = bM
	goto R
S:
	bN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bO = m.G12
	if bN == bO {
		goto T
	}
	aD = b + 68
	y = g
	t = 0
	aE = -2147483646
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	Z = Fn7235(m, y, aD, aE)
	a = m.M
	if t == 0 {
		goto n
	}
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		goto n
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		goto u
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aI
	if aI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aJ {
		goto v
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aK
	if aK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		goto w
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	if Z == 0 {
		goto k
	}
	bP = m.G5
	if Z != bP {
		c = Z
		goto o
	}
	bQ = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[126])))
	aN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aN {
		J = aa
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aN + 1
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[126])))
	J = bS
V:
	bT = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < aO {
		c = J
		goto o
	}
	bU = m.G5
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = aP
	if aP != 0 {
		c = J
		goto o
	}
	bV = m.G5
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	c = J
o:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = m.G27
	if ab != bW {
		goto W
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		h = c
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ + 1
	h = c
	goto j
T:
	X = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	az = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = az + 1
X:
	aA = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aA {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aA + 1
Y:
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto x
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	aD = b + 64
	y = X
	t = Y
	aE = 3
	goto U
W:
	bX = m.G26
	if ab != bX {
		goto Z
	}
	bY = m.G26
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+44))
	b0 = m.T0[bZ].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	K = b0
y:
	if K != 0 {
		h = K
		goto j
	}
	aR = m.G1
	Fn7238(m, aR+57460, 112, aR+2193)
	a = m.M
	p = c
	q = 0
	goto c
Z:
	b1 = m.G10
	if ab == b1 {
		b2 = m.G10
		b3 = *(*int32)(unsafe.Add(a, uint32(b2)+44))
		b4 = m.T0[b3].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		K = b4
		goto y
	}
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[127])))
	b7 = m.Env.PyObject_Format(m, c, b6)
	a = m.M
	K = b7
	goto y
H:
	cb = m.Env.PyObject_GetAttr(m, j, aT)
	a = m.M
	d = cb
	goto I
J:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cc = m.G27
	if ac != cc {
		goto aa
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if aX <= 1073741823 {
		goto ab
	}
	f = d
p:
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	e = Fn7235(m, cq, b+68, -2147483647)
	a = m.M
	if e != 0 {
		goto ac
	}
	u = 0
	v = ae
	w = f
	goto f
z:
	if 1073741823 < ad {
		f = N
		goto p
	}
	aZ = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		f = N
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = N
	goto p
aa:
	cd = m.G26
	if ac != cd {
		goto ad
	}
	ce = m.G26
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+44))
	cg = m.T0[cf].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	L = cg
A:
	if L != 0 {
		goto ae
	}
	u = 0
	v = d
	w = aV
	goto f
ab:
	aY = aX + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	ad = aY
	N = d
	goto z
ad:
	ch = m.G10
	if ac == ch {
		ci = m.G10
		cj = *(*int32)(unsafe.Add(a, uint32(ci)+44))
		ck = m.T0[cj].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		L = ck
		goto A
	}
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[127])))
	cn = m.Env.PyObject_Format(m, d, cm)
	a = m.M
	L = cn
	goto A
ae:
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = co
	N = L
	goto z
ac:
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cr = m.G27
	if af != cr {
		goto af
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a0 <= 1073741823 {
		goto ag
	}
	i = e
q:
	a3 = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	cG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Q = 2
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ah = 25
	ai = 31
	aj = 7
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	R = Fn7286(m, b+64, 5, cG+cH+cI+Q, a5<<(uint(ah)%32)>>(uint(ai)%32)+int32(uint32(a5)>>(uint(Q)%32))&aj|(a4<<(uint(ah)%32)>>(uint(ai)%32)+int32(uint32(a4)>>(uint(Q)%32))&aj)|(a6<<(uint(ah)%32)>>(uint(ai)%32)+int32(uint32(a6)>>(uint(Q)%32))&aj))
	a = m.M
	if R != 0 {
		goto ah
	}
	u = i
	v = ae
	w = f
	goto f
B:
	if 1073741823 < ag {
		i = P
		goto q
	}
	a2 = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	if a2 != 0 {
		i = P
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = P
	goto q
af:
	cs = m.G26
	if af != cs {
		goto ai
	}
	ct = m.G26
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+44))
	cv = m.T0[cu].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	O = cv
C:
	if O != 0 {
		goto aj
	}
	u = 0
	v = e
	w = f
	goto f
ag:
	a1 = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	P = e
	ag = a1
	goto B
ai:
	cw = m.G10
	if af == cw {
		cx = m.G10
		cy = *(*int32)(unsafe.Add(a, uint32(cx)+44))
		cz = m.T0[cy].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		O = cz
		goto C
	}
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[127])))
	cC = m.Env.PyObject_Format(m, e, cB)
	a = m.M
	O = cC
	goto C
aj:
	cD = *(*int32)(unsafe.Add(a, uint32(e)))
	P = O
	ag = cD
	goto B
ah:
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a7 {
		goto D
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a8
	if a8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a9 {
		goto E
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ba
	if ba != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	bb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bb {
		p = c
		q = R
		goto c
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bc
	if bc != 0 {
		p = c
		q = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	p = c
	q = R
	goto c
}
func Fn8999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cG, gt, b, cH, a3, cI, bN, cJ, bO, cK, bP, cL, gu, gv, bQ, cM int32
	var bR, cN, bS, cO, a4, gw, gx, gy, gz, gA, cP, cQ, bT, bU, gB, bV int32
	var bW, ab, ac, gC, gD, gE, gF, cR, ad, c, h, ae, gG, cS, gH, cT int32
	var gI, gJ, cU, gK, gL, gM, af, gN, cV, gO, gP, cW, cX, cY, gQ, gR int32
	var cZ, gS, a5, gT, gU, bX, gV, c0, gW, gX, ag, gY, gZ, g0, c1, c2 int32
	var g1, aH, c3, g2, g3, c4, g4, g5, g6, G, g7, g8, c5, c6, c7, c8 int32
	var g9, ha, c9, hb, hc, hd, H, he, hf, bY, aI, da, db, hg, hh, dc int32
	var dd, de, hi, hj, df, hk, hl, hm, I, hn, ho, bZ, a6, b0, b1, dg int32
	var dh, di, hp, hq, dj, hr, hs, ht, l, hu, dk, hv, hw, dl, dm, dn int32
	var hx, do, dp, a7, b2, b3, b4, b5, a8, hy, hz, dq, b6, hA, b7, a9 int32
	var ba, bb, dr, bc, e, aJ, ah, aK, j, aL, p, q, bd, be, w, J int32
	var hB, hC, ds, hD, b8, dt, b9, du, ca, dv, cb, dw, dx, hE, hF, hG int32
	var hH, dy, hI, dz, dA, i, ai, dB, dC, hJ, hK, hL, hM, hN, dD, k int32
	var dE, dF, hO, hP, dG, hQ, hR, dH, dI, dJ, hS, bf, hT, hU, dK, hV int32
	var cc, cd, ce, f, bg, cf, K, r, aj, ak, L, hW, hX, dL, hY, cg int32
	var dM, ch, dN, dO, ci, bh, cj, dP, hZ, h0, h1, h2, dQ, dR, dS, h3 int32
	var dT, h4, dU, h5, dV, x, dW, dX, aM, h6, ck, N, h7, dY, cl, dZ int32
	var cm, d0, h8, O, n, o, d1, h9, ia, B, d2, d3, d4, ib, d5, d6 int32
	var d7, d8, d9, ea, eb, ec, ed, ee, ic, ef, id, eg, C, D, P, E int32
	var ie, eh, ig, ih, ii, ij, ik, cn, il, ei, co, ej, im, ek, cp, el int32
	var in, io, cq, ip, g, em, en, iq, ir, eo, ep, al, eq, is, it, bi int32
	var er, es, et, eu, iu, ev, ew, aN, iv, ex, ey, ez, eA, bj, eB, eC int32
	var eD, eE, eF, bk, eG, eH, eI, bl, eJ, eK, eL, eM, eN, eO, eP, cr int32
	var cs, eQ, eR, y, aO, eS, z, ct, iw, eT, eU, cu, eV, aP, eW, cv int32
	var eX, eY, aQ, aR, eZ, e0, e1, bm, e2, e3, e4, e5, e6, e7, am, bn int32
	var bo, ix, iy, bp, e8, e9, fa, fb, fc, fd, cw, iz, aS, aT, fe, bq int32
	var ff, fg, fh, fi, fj, fk, fl, fm, fn, d, s, t, fo, an, iA, fp int32
	var fq, iB, iC, A, fr, fs, ft, fu, iD, fv, fw, fx, iE, iF, iG, fy int32
	var fz, fA, br, bs, bt, bu, fB, fC, fD, fE, fF, fG, fH, u, Q, R int32
	var S, T, U, fI, fJ, fK, fL, fM, fN, cx, cy, cz, cA, cB, ao, ap int32
	var aq, ar, as, at, au, av, V, fO, fP, aw, ax, ay, az, aA, aB, aC int32
	var aD, fQ, fR, bv, bw, cC, fS, aE, aF, aG, cD, aU, F, aV, aW, aX int32
	var aY, aZ, bx, fT, fU, by, fV, fW, bz, fX, fY, iH, fZ, f0, f1, f2 int32
	var f3, f4, f5, iI, cE, bA, bB, bC, cF, bD, bE, bF, f6, W, X, v int32
	var Y, Z, aa, f7, f8, f9, ga, gb, gc, gd, ge, bG, gf, gg, bH, gh int32
	var gi, bI, gj, gk, a0, bJ, iJ, iK, iL, bK, gl, gm, bL, gn, gp, bM int32
	var gq, gr, gs, a1, a2 int32
	var iM, iN int64
	_, _, _ = gy, iy, iL
	cG = 0
	gt = m.G0
	b = gt - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	cH = m.G1
	iM = *(*int64)(unsafe.Add(a, uint32(cH)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(cH)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iN
	if l3 == cG {
		goto ad
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a3 < 0 {
		goto f
	}
	if a3 == 0 {
		goto ad
	}
	cI = l1 + l2<<2
	switch l2 {
	case 0:
		goto aQ
	case 1:
		goto ae
	case 2:
		goto af
	case 3:
		goto aR
	default:
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a4 + 36850
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a4 + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a4 + 27538
	gw = m.G15
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = m.Env.PyErr_Format(m, gx, a4+124398, b)
	a = m.M
g:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bL == 0 {
		goto u
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gn {
		goto u
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gp
	if gp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
u:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bM == 0 {
		goto v
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gq {
		goto v
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = gr
	if gr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
v:
	gs = m.G1
	Fn8736(m, gs+36810, 1510, gs+3760)
	a = m.M
	a1 = 0
	a2 = b
h:
	m.G0 = a2 + 128
	return a1
f:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bK == 0 {
		goto g
	}
	gl = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gl {
		goto g
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gm
	if gm != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	bJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bJ + 36850
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bJ + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bJ + 27538
	iJ = m.G15
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = m.Env.PyErr_Format(m, iK, bJ+124398, b+32)
	a = m.M
	goto f
aT:
	a0 = ac + 2
	goto c
aU:
	a0 = ac + 3
	goto c
aV:
	a0 = l2 + bU
	goto c
i:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+96))
	c = *(*int32)(unsafe.Add(a, uint32(b)+92))
	h = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	gG = m.G5
	cS = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < cS {
		goto aW
	}
	gH = m.G5
	*(*int32)(unsafe.Add(a, uint32(gH))) = cS + 1
aW:
	cT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gI = m.G16
	gJ = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[133])))
	if cT == gI {
		goto aX
	}
	gK = m.G35
	if cT != gK {
		goto aY
	}
aX:
	gL = Fn8894(m, c, cU)
	a = m.M
	af = gL
aZ:
	gN = m.G1
	cV = 0
	if af != 0 {
		goto a0
	}
	aE = cV
	aF = gN + 3760
	aG = 1517
d:
	cD = 0
	aU = cD
	F = b
	aV = cD
	aW = cD
	aX = aE
	aY = aF
	aZ = aG
j:
	bx = *(*int32)(unsafe.Add(a, uint32(F)+124))
	if bx == 0 {
		goto w
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fT {
		goto w
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fU
	if fU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
w:
	by = *(*int32)(unsafe.Add(a, uint32(F)+120))
	if by == 0 {
		goto x
	}
	fV = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fV {
		goto x
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fW
	if fW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
x:
	bz = *(*int32)(unsafe.Add(a, uint32(F)+116))
	if bz == 0 {
		goto y
	}
	fX = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < fX {
		goto y
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = fY
	if fY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
y:
	iH = m.G1
	Fn8736(m, iH+36810, aZ, aY)
	a = m.M
	fZ = 0
	f0 = aU
	f1 = F
	f2 = aV
	f3 = aW
	f4 = aX
a1:
	f5 = m.G5
	iI = *(*int32)(unsafe.Add(a, uint32(f5)))
	cE = iI
	bA = fZ
	bB = f0
	bC = f1
	cF = f5
	bD = f2
	bE = f3
	bF = f4
a2:
	if 1073741823 < cE {
		W = bA
		X = bB
		v = bC
		Y = bD
		Z = bE
		aa = bF
		goto z
	}
	f6 = cE + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = f6
	if f6 != 0 {
		W = bA
		X = bB
		v = bC
		Y = bD
		Z = bE
		aa = bF
		goto z
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
	W = bA
	X = bB
	v = bC
	Y = bD
	Z = bE
	aa = bF
z:
	if X == 0 {
		goto A
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < f7 {
		goto A
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = f8
	if f8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
A:
	if Y == 0 {
		goto B
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < f9 {
		goto B
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ga
	if ga != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
B:
	if Z == 0 {
		goto C
	}
	gb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gb {
		goto C
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gc
	if gc != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
C:
	if aa == 0 {
		goto D
	}
	gd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gd {
		goto D
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ge
	if ge != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
D:
	bG = *(*int32)(unsafe.Add(a, uint32(v)+88))
	if bG == 0 {
		goto E
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gf {
		goto E
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gg
	if gg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
E:
	bH = *(*int32)(unsafe.Add(a, uint32(v)+92))
	if bH == 0 {
		goto F
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gh {
		goto F
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gi
	if gi != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
F:
	bI = *(*int32)(unsafe.Add(a, uint32(v)+96))
	if bI == 0 {
		a1 = W
		a2 = v
		goto h
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gj {
		a1 = W
		a2 = v
		goto h
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = gk
	if gk != 0 {
		a1 = W
		a2 = v
		goto h
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	a1 = W
	a2 = v
	goto h
ag:
	cP = 3
	cQ = l2 & cP
	if cQ == cP {
		bW = l2
		goto a3
	}
	bT = b + 88 + l2<<2
	bU = 0
a4:
	gB = *(*int32)(unsafe.Add(a, uint32(bT)))
	if gB == 0 {
		goto aV
	}
	bV = bU + 1
	if cQ^bV != 3 {
		bT = bT + 4
		bU = bV
		goto a4
	}
	bW = l2 + bV
a3:
	if uint32(l2) < 3 {
		goto i
	}
	ab = b + 88 + bW<<2
	ac = bW
a5:
	gC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if gC == 0 {
		a0 = ac
		goto c
	}
	gD = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if gD != 0 {
		goto a6
	}
	a0 = ac + 1
	goto c
aQ:
	gz = m.G1
	gA = Fn8873(m, l3, cI, b+64, b+88, l2, a3, gz+36850)
	a = m.M
	if gA < 0 {
		goto f
	}
	goto ag
ad:
	if l2 != 3 {
		goto aS
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	cM = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < cM {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cM + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < cN {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = cN + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < cO {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = cO + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bS
	goto i
ae:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)))
	cL = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < cL {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = cL + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bP
	gu = m.G1
	gv = Fn8873(m, l3, cI, b+64, b+88, l2, a3, gu+36850)
	a = m.M
	if gv < 0 {
		goto f
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto ag
af:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < cK {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = cK + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bO
	goto ae
aR:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cJ {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cJ + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bN
	goto af
a6:
	gE = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if gE == 0 {
		goto aT
	}
	gF = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	if gF == 0 {
		goto aU
	}
	cR = ac + 4
	if cR != 3 {
		ab = ab + 16
		ac = cR
		goto a5
	}
	goto i
aY:
	gM = m.Env.PyObject_GetItem(m, c, cU)
	a = m.M
	af = gM
	goto aZ
a0:
	gO = *(*int32)(unsafe.Add(a, uint32(af)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+84))
	cW = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cW {
		goto ah
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cX
	if cX != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ah:
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gQ = m.G35
	gR = m.G16
	cZ = base.B2i32(cY == gR) | base.B2i32(cY == gQ)
	gS = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[133])))
	if gP&268435456 == 0 {
		goto bd
	}
	if cZ == 0 {
		goto be
	}
	gT = Fn8894(m, c, a5)
	a = m.M
	bX = gT
bf:
	gV = m.G1
	c0 = 0
	if bX != 0 {
		bv = bX
		bw = c0
		goto k
	}
	aE = c0
	aF = gV + 3760
	aG = 1518
	goto d
ai:
	aE = 0
	aF = fS
	aG = 1522
	goto d
k:
	cC = 0
	fZ = bv
	f0 = cC
	f1 = b
	f2 = cC
	f3 = cC
	f4 = bw
	goto a1
bd:
	if cZ == 0 {
		goto bg
	}
	gW = Fn8894(m, c, a5)
	a = m.M
	ag = gW
bh:
	gY = m.G1
	if ag != 0 {
		goto bi
	}
	aE = cV
	aF = gY + 3760
	aG = 1520
	goto d
be:
	gU = m.Env.PyObject_GetItem(m, c, a5)
	a = m.M
	bX = gU
	goto bf
bg:
	gX = m.Env.PyObject_GetItem(m, c, a5)
	a = m.M
	ag = gX
	goto bh
bi:
	gZ = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+84))
	c1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c1 {
		goto aj
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c2
	if c2 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aj:
	g1 = m.G5
	aH = 0
	if g0&33554432 == aH {
		u = g1
		Q = aH
		R = b
		S = aH
		T = aH
		U = aH
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g2 = m.G16
	g3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[133])))
	if c3 == g2 {
		goto bj
	}
	g4 = m.G35
	if c3 != g4 {
		goto bk
	}
bj:
	g5 = Fn8894(m, c, c4)
	a = m.M
	G = g5
bl:
	g7 = m.G1
	if G != 0 {
		goto bm
	}
	fS = g7 + 3760
	goto ai
l:
	fQ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fQ {
		aU = aw
		F = ax
		aV = az
		aW = aA
		aX = aB
		aY = aC
		aZ = aD
		goto j
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fR
	if fR != 0 {
		aU = aw
		F = ax
		aV = az
		aW = aA
		aX = aB
		aY = aC
		aZ = aD
		goto j
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	aU = aw
	F = ax
	aV = az
	aW = aA
	aX = aB
	aY = aC
	aZ = aD
	goto j
e:
	fO = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fO {
		goto ak
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fP
	if fP != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ak:
	if aq == 0 {
		aU = ao
		F = ap
		aV = ar
		aW = as
		aX = at
		aY = au
		aZ = av
		goto j
	}
	aw = ao
	ax = ap
	ay = aq
	az = ar
	aA = as
	aB = at
	aC = au
	aD = av
	goto l
G:
	ao = i
	ap = b
	aq = e
	ar = k
	as = cx
	at = cy
	au = cz
	av = cA
	V = cB
	goto e
al:
	cx = fK
	cy = fL
	cz = fM
	cA = 1537
	cB = fN
	goto G
a:
	fI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fI {
		W = u
		X = Q
		v = R
		Y = S
		Z = T
		aa = U
		goto z
	}
	fJ = fI + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = fJ
	cE = fJ
	bA = u
	bB = Q
	bC = R
	cF = u
	bD = S
	bE = T
	bF = U
	goto a2
bk:
	g6 = m.Env.PyObject_GetItem(m, c, c4)
	a = m.M
	G = g6
	goto bl
bm:
	g8 = m.G1
	c5 = m.Env.PyObject_Size(m, G)
	a = m.M
	if c5 != -1 {
		goto bn
	}
	b2 = 0
	b3 = g8 + 3760
	b4 = 1522
	b5 = G
am:
	a8 = 0
	ao = b2
	ap = b
	aq = a8
	ar = a8
	as = a8
	at = a8
	au = b3
	av = b4
	V = b5
	goto e
m:
	ah = 0
	aK = ah
	j = ah
	aL = bc
	p = ah
	q = ah
	bd = ah
	be = ah
n:
	w = aK
	J = aL
bo:
	if aJ != 0 {
		goto bp
	}
	hB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hC = m.G14
	ds = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if hB != hC {
		goto bq
	}
	if ds <= J {
		goto o
	}
	hD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(hD+J<<2)))
	dt = *(*int32)(unsafe.Add(a, uint32(b8)))
	if dt < 1073741824 {
		ca = b8
		dv = dt
		goto an
	}
	cb = b8
ao:
	i = cb
	ai = J + 1
br:
	if w == 0 {
		goto H
	}
	dB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dB {
		goto H
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dC
	if dC != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	hJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(hJ)+87)))
	hL = m.G5
	if hK&2 == 0 {
		br = hL
		bs = j
		bt = p
		bu = q
		goto ap
	}
	hM = m.Env.PyObject_Size(m, i)
	a = m.M
	switch hM + 1 {
	case 0:
		goto bs
	default:
		w = i
		J = ai
		goto bo
	case 2:
		goto bt
	}
aq:
	if 1073741823 < b7 {
		bc = a9
		e = ba
		aJ = bb
		goto m
	}
	dr = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dr
	if dr != 0 {
		bc = a9
		e = ba
		aJ = bb
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bc = a9
	e = ba
	aJ = bb
	goto m
bu:
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(hz)+112))
	if dq != 0 {
		goto bv
	}
	b6 = 0
	ao = dp
	ap = b
	aq = a7
	ar = b6
	as = b6
	at = b6
	au = hy + 3760
	av = do
	V = l
	goto e
bn:
	c6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c6 {
		goto ar
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c7
	if c7 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ar:
	if c5 != 1 {
		goto as
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g9 = m.G16
	ha = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[133])))
	if c8 == g9 {
		goto bw
	}
	hb = m.G35
	if c8 != hb {
		goto bx
	}
bw:
	hc = Fn8894(m, c, c9)
	a = m.M
	H = hc
by:
	he = m.G1
	if H != 0 {
		goto bz
	}
	fS = he + 3760
	goto ai
as:
	di = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hp = m.G16
	hq = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[133])))
	if di == hp {
		goto bA
	}
	hr = m.G35
	if di != hr {
		goto bB
	}
bA:
	hs = Fn8894(m, c, dj)
	a = m.M
	l = hs
bC:
	hu = m.G1
	if l != 0 {
		goto bD
	}
	aE = 0
	aF = hu + 3760
	aG = 1528
	goto d
bx:
	hd = m.Env.PyObject_GetItem(m, c, c9)
	a = m.M
	H = hd
	goto by
bz:
	hf = m.G1
	bY = 0
	aI = Fn8867(m, H, bY, bY)
	a = m.M
	if aI == 0 {
		b2 = bY
		b3 = hf + 3760
		b4 = 1522
		b5 = H
		goto am
	}
	da = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < da {
		goto at
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = db
	if db != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
at:
	hg = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+84))
	dc = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dc {
		goto au
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dd
	if dd != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
au:
	if hh&268435456 == 0 {
		goto as
	}
	de = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hi = m.G16
	hj = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[133])))
	if de == hi {
		goto bE
	}
	hk = m.G35
	if de != hk {
		goto bF
	}
bE:
	hl = Fn8894(m, c, df)
	a = m.M
	I = hl
bG:
	hn = m.G1
	if I != 0 {
		goto bH
	}
	aE = 0
	aF = hn + 3760
	aG = 1523
	goto d
bF:
	hm = m.Env.PyObject_GetItem(m, c, df)
	a = m.M
	I = hm
	goto bG
bH:
	ho = m.G1
	bZ = 0
	a6 = Fn8867(m, I, bZ, bZ)
	a = m.M
	if a6 == 0 {
		b0 = 0
		aw = b0
		ax = b
		ay = I
		az = b0
		aA = b0
		aB = bZ
		aC = ho + 3760
		aD = 1523
		goto l
	}
	b1 = 0
	dg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dg {
		bv = a6
		bw = b1
		goto k
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dh
	if dh != 0 {
		bv = a6
		bw = b1
		goto k
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	bv = a6
	bw = b1
	goto k
bB:
	ht = m.Env.PyObject_GetItem(m, c, dj)
	a = m.M
	l = ht
	goto bC
bD:
	dk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hv = m.G14
	if dk == hv {
		goto bI
	}
	hw = m.G13
	if dk != hw {
		goto bJ
	}
bI:
	dl = *(*int32)(unsafe.Add(a, uint32(l)))
	if dl <= 1073741823 {
		goto bK
	}
	bc = 0
	e = l
	aJ = 0
	goto m
bJ:
	hx = m.G1
	do = 1528
	dp = 0
	a7 = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if a7 != 0 {
		goto bu
	}
	b2 = dp
	b3 = hx + 3760
	b4 = do
	b5 = l
	goto am
bK:
	dm = dl + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = dm
	dn = 0
	b7 = dm
	a9 = dn
	ba = l
	bb = dn
	goto aq
bv:
	hA = *(*int32)(unsafe.Add(a, uint32(l)))
	b7 = hA
	a9 = -1
	ba = a7
	bb = dq
	goto aq
av:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	u = fD
	Q = fE
	R = b
	S = fF
	T = fG
	U = fH
	goto a
bL:
	fB = *(*int32)(unsafe.Add(a, uint32(e)))
	if fB <= 1073741823 {
		goto bM
	}
	u = br
	Q = i
	R = b
	S = bs
	T = bt
	U = bu
	goto a
ap:
	goto bL
I:
	K = p
	r = q
	aj = bd
	ak = be
	L = cf
bN:
	if bg != 0 {
		goto bO
	}
	hW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hX = m.G14
	dL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if hW != hX {
		goto bP
	}
	if dL <= L {
		goto p
	}
	hY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(hY+L<<2)))
	dM = *(*int32)(unsafe.Add(a, uint32(cg)))
	if dM < 1073741824 {
		dO = dM
		ci = cg
		goto aw
	}
	bh = cg
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bh
	dV = L + 1
	x = bh
bQ:
	if K == 0 {
		goto J
	}
	dW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dW {
		goto J
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dX
	if dX != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
J:
	aM = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h6 = *(*int32)(unsafe.Add(a, uint32(aM)+92))
	ck = h6
bR:
	N = *(*int32)(unsafe.Add(a, uint32(ck)))
	if N == 0 {
		goto bS
	}
	h7 = m.G5
	if N != h7 {
		goto bT
	}
bS:
	dY = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	if dY != 0 {
		ck = dY
		goto bR
	}
	cl = 0
	O = cl
	n = cl
	o = cl
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	d1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d1 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = d1 + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	h9 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	B = m.Env.PyObject_VectorcallMethod(m, ia, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	d2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d2 {
		goto ay
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d3
	if d3 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ay:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d4
	ib = m.G1
	if B == d4 {
		goto bW
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d5 {
		goto az
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d6
	if d6 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
az:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d7
	if n == d7 {
		goto K
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d8 {
		goto K
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d9
	if d9 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	if O == 0 {
		goto L
	}
	ea = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ea {
		goto L
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eb
	if eb != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
L:
	if o == 0 {
		d = B
		s = aj
		t = ak
		goto b
	}
	ec = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ec {
		d = B
		s = aj
		t = ak
		goto b
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ed
	if ed != 0 {
		d = B
		s = aj
		t = ak
		goto b
	}
	fl = B
	fm = aj
	fn = ak
bX:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	d = fl
	s = fm
	t = fn
b:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	fo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fo {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fo + 1
bY:
	an = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = an
	iA = m.G1
	fp = 1546
	if an != 0 {
		goto bZ
	}
	cx = d
	cy = r
	cz = iA + 3760
	cA = fp
	cB = f
	goto G
M:
	aw = i
	ax = b
	ay = e
	az = cc
	aA = p
	aB = q
	aC = cd
	aD = ce
	goto l
bs:
	hV = m.G1
	cc = j
	cd = hV + 3760
	ce = 1531
	goto M
bt:
	hN = m.G1
	dD = 0
	k = Fn8867(m, i, dD, dD)
	a = m.M
	if k != 0 {
		goto b0
	}
	cc = j
	cd = hN + 3760
	ce = 1533
	goto M
o:
	dy = *(*int32)(unsafe.Add(a, uint32(e)))
	hI = m.G5
	if 1073741823 < dy {
		u = hI
		Q = w
		R = b
		S = j
		T = p
		U = q
		goto a
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dz
	dA = m.G5
	if dz == 0 {
		fD = dA
		fE = w
		fF = j
		fG = p
		fH = q
		goto av
	}
	u = dA
	Q = w
	R = b
	S = j
	T = p
	U = q
	goto a
bp:
	dw = m.T0[aJ].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if dw != 0 {
		i = dw
		ai = J
		goto br
	}
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		goto o
	}
	hE = m.G1
	hF = m.G25
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = Fn8760(m, dx, hG)
	a = m.M
	if hH != 0 {
		goto b1
	}
	aw = w
	ax = b
	ay = e
	az = j
	aA = p
	aB = q
	aC = hE + 3760
	aD = 1528
	goto l
an:
	*(*int32)(unsafe.Add(a, uint32(ca))) = dv + 1
	cb = ca
	goto ao
bq:
	if ds <= J {
		goto o
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e+16+J<<2)))
	du = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < du {
		cb = b9
		goto ao
	}
	ca = b9
	dv = du
	goto an
b1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
b0:
	if j == 0 {
		goto N
	}
	dE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dE {
		goto N
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dF
	if dF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	hO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(hO)+87)))
	if hP&16 == 0 {
		aK = i
		j = k
		aL = ai
		goto n
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	hQ = m.G14
	if dG == hQ {
		goto b2
	}
	hR = m.G13
	if dG != hR {
		goto b3
	}
b2:
	dH = 0
	dI = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dI {
		f = ad
		bg = dH
		cf = dH
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dI + 1
	dJ = 0
	f = ad
	bg = dJ
	cf = dJ
	goto I
b3:
	hS = m.G1
	bf = m.Env.PyObject_GetIter(m, ad)
	a = m.M
	if bf == 0 {
		cc = k
		cd = hS + 3760
		ce = 1537
		goto M
	}
	hT = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(hU)+112))
	if dK != 0 {
		f = bf
		bg = dK
		cf = -1
		goto I
	}
	fK = p
	fL = q
	fM = hT + 3760
	fN = bf
	goto al
b4:
	fz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fz {
		aK = i
		j = k
		aL = ai
		p = d
		q = A
		bd = s
		be = t
		goto n
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fA
	if fA != 0 {
		aK = i
		j = k
		aL = ai
		p = d
		q = A
		bd = s
		be = t
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aK = i
	j = k
	aL = ai
	p = d
	q = A
	bd = s
	be = t
	goto n
p:
	dQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dQ {
		goto aA
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dR
	if dR != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aA:
	dS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dS {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dS + 1
b5:
	h3 = m.G5
	dT = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < dT {
		goto aB
	}
	h4 = m.G5
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(h4))) = dU
	if dU != 0 {
		goto aB
	}
	h5 = m.G5
	m.Env.X_Py_Dealloc(m, h5)
	a = m.M
aB:
	br = k
	bs = k
	bt = K
	bu = r
	goto ap
bO:
	cj = m.T0[bg].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cj
	if cj != 0 {
		dV = L
		x = cj
		goto bQ
	}
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto p
	}
	hZ = m.G1
	h0 = m.G25
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = Fn8760(m, dP, h1)
	a = m.M
	if h2 != 0 {
		goto b6
	}
	fK = K
	fL = r
	fM = hZ + 3760
	fN = f
	goto al
aw:
	*(*int32)(unsafe.Add(a, uint32(ci))) = dO + 1
	bh = ci
	goto ax
bP:
	if dL <= L {
		goto p
	}
	ch = *(*int32)(unsafe.Add(a, uint32(f+16+L<<2)))
	dN = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < dN {
		bh = ch
		goto ax
	}
	dO = dN
	ci = ch
	goto aw
b6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
bT:
	dZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dZ {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = dZ + 1
b7:
	cm = *(*int32)(unsafe.Add(a, uint32(N)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < d0 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = d0 + 1
b8:
	h8 = m.Env.PyException_GetTraceback(m, N)
	a = m.M
	O = N
	n = cm
	o = h8
	goto bU
bW:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ee
	ic = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(aM)+88))
	id = m.G6
	eg = 1539
	if ef != 0 {
		goto b9
	}
	aS = ic + 3760
	aT = eg
q:
	fe = *(*int32)(unsafe.Add(a, uint32(aM)+92))
	bq = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = O
	if bq == 0 {
		goto O
	}
	ff = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ff {
		goto O
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fg
	if fg != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
O:
	if n == 0 {
		goto P
	}
	fh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fh {
		goto P
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fi
	if fi != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	if o == 0 {
		goto Q
	}
	fj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fj {
		goto Q
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fk
	if fk != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Q:
	ao = i
	ap = b
	aq = e
	ar = k
	as = x
	at = r
	au = aS
	av = aT
	V = f
	goto e
b9:
	if B != 0 {
		goto ca
	}
	C = 1539
cb:
	if B != 0 {
		goto cc
	}
	D = ib + 3760
cd:
	P = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	E = *(*int32)(unsafe.Add(a, uint32(id)))
	if P == E {
		goto r
	}
	ie = *(*int32)(unsafe.Add(a, uint32(E)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(ie)+84))
	if eh&67108864 == 0 {
		goto ce
	}
	ig = Fn8912(m, P, E)
	a = m.M
	cq = ig
aC:
	if cq != 0 {
		goto r
	}
	aS = D
	aT = C
	goto q
ca:
	C = ak
	goto cb
cc:
	D = aj
	goto cd
r:
	ip = m.G1
	Fn8736(m, ip+36810, C, D)
	a = m.M
	Fn8888(m, aM, b+124, b+120, b+116)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+120))
	em = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < em {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = em + 1
cf:
	en = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < en {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = en + 1
cg:
	iq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ir = m.G27
	if iq != ir {
		goto ch
	}
	eo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eo {
		al = g
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eo + 1
	al = g
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	eq = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = is
	it = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	bi = m.Env.PyObject_VectorcallMethod(m, it, b+64, int32(-2147483645), int32(0))
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < er {
		goto aE
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = es
	if es != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aE:
	et = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < et {
		goto aF
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eu
	if eu != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aF:
	if bi != 0 {
		goto ci
	}
	iu = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	y = iu
	aO = 1544
s:
	eS = *(*int32)(unsafe.Add(a, uint32(y)+92))
	z = *(*int32)(unsafe.Add(a, uint32(eS)))
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(eS))) = ct
	if z == ct {
		goto cj
	}
	iw = m.G5
	if z != iw {
		goto ck
	}
cj:
	if z == 0 {
		goto R
	}
	eT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eT {
		goto R
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eU
	if eU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
R:
	eX = 0
	eY = ct
	aQ = eX
	aR = eX
cl:
	Fn8888(m, y, b+112, b+108, b+104)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eZ {
		goto aG
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = e0
	if e0 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aG:
	e1 = *(*int32)(unsafe.Add(a, uint32(y)+92))
	bm = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = eY
	if bm == 0 {
		goto S
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < e2 {
		goto S
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = e3
	if e3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
S:
	if aQ == 0 {
		goto T
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < e4 {
		goto T
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e5
	if e5 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
T:
	if aR == 0 {
		goto U
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < e6 {
		goto U
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = e7
	if e7 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
U:
	am = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bo == 0 {
		goto aH
	}
	ix = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	if ix == am {
		goto aH
	}
	iy = m.Env.PyException_SetTraceback(m, bo, am)
	a = m.M
aH:
	bp = *(*int32)(unsafe.Add(a, uint32(y)+88))
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = bo
	if bp == 0 {
		goto V
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < e8 {
		goto V
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = e9
	if e9 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
V:
	if bn == 0 {
		goto W
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fa {
		goto W
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fb
	if fb != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
W:
	if am == 0 {
		goto X
	}
	fc = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fc {
		goto X
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fd
	if fd != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
X:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cw
	iz = m.G1
	aS = iz + 3760
	aT = aO
	goto q
ce:
	ih = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+84))
	if -1 < ii {
		goto t
	}
	if -1 < eh {
		goto t
	}
	ij = *(*int32)(unsafe.Add(a, uint32(P)+84))
	if ij&1073741824 == 0 {
		goto t
	}
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(E)+87)))
	if ik&64 == 0 {
		goto t
	}
	cn = *(*int32)(unsafe.Add(a, uint32(P)+172))
	if cn == 0 {
		goto cm
	}
	il = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	if 1 <= ei {
		goto cn
	}
	aS = il + 3760
	aT = eg
	goto q
t:
	io = m.Env.PyErr_GivenExceptionMatches(m, P, E)
	a = m.M
	cq = io
	goto aC
cm:
	cp = P
co:
	if cp == 0 {
		goto cp
	}
	el = *(*int32)(unsafe.Add(a, uint32(cp)+128))
	if el == E {
		goto r
	}
	cp = el
	goto co
cn:
	co = cn + 16
	ej = ei
cq:
	im = *(*int32)(unsafe.Add(a, uint32(co)))
	if im == E {
		goto r
	}
	ek = ej + -1
	if ek != 0 {
		co = co + 4
		ej = ek
		goto cq
	}
	aS = D
	aT = C
	goto q
cp:
	in = m.G24
	cq = base.B2i32(E == in)
	goto aC
cr:
	cr = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cs = 1544
	eQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eQ {
		y = cr
		aO = cs
		goto s
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eR
	if eR != 0 {
		y = cr
		aO = cs
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	y = cr
	aO = cs
	goto s
ch:
	ep = m.Env.PyObject_Str(m, g)
	a = m.M
	if ep == 0 {
		goto cr
	}
	al = ep
	goto aD
ci:
	ev = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ev {
		goto aI
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = ew
	if ew != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aI:
	aN = m.Env.PyDict_New(m)
	a = m.M
	if aN == 0 {
		iv = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		y = iv
		aO = 1545
		goto s
	}
	ex = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ex {
		goto aJ
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ey
	if ey != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aJ:
	ez = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ez {
		goto aK
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eA
	if eA != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aK:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bj == 0 {
		goto Y
	}
	eB = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eB {
		goto Y
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = eC
	if eC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	eD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eD {
		goto aL
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eE
	if eE != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aL:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eF
	bk = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bk == eF {
		goto Z
	}
	eG = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eG {
		goto Z
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = eH
	if eH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
Z:
	eI = *(*int32)(unsafe.Add(a, uint32(aM)+92))
	bl = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = O
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eJ
	if bl == eJ {
		goto aa
	}
	eK = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eK {
		goto aa
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = eL
	if eL != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aa:
	if n == 0 {
		goto ab
	}
	eM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eM {
		goto ab
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eN
	if eN != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ab:
	if o == 0 {
		d = aN
		s = D
		t = C
		goto b
	}
	eO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eO {
		d = aN
		s = D
		t = C
		goto b
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eP
	if eP == 0 {
		fl = aN
		fm = D
		fn = C
		goto bX
	}
	d = aN
	s = D
	t = C
	goto b
ck:
	cu = *(*int32)(unsafe.Add(a, uint32(z)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < eV {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = eV + 1
cs:
	aP = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if aP != 0 {
		goto ct
	}
	cv = 0
aM:
	eY = z
	aQ = cu
	aR = cv
	goto cl
ct:
	eW = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eW {
		cv = aP
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = eW + 1
	cv = aP
	goto aM
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	fq = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	A = m.Env.PyObject_VectorcallMethod(m, iC, b+64, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = A
	fr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fr {
		goto aN
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fs
	if fs != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	ft = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ft {
		goto aO
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fu
	if fu != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	iD = m.G1
	if A == 0 {
		cx = d
		cy = r
		cz = iD + 3760
		cA = fp
		cB = f
		goto G
	}
	if r == 0 {
		goto ac
	}
	fv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fv {
		goto ac
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fw
	if fw != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ac:
	fx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fx
	iE = *(*int32)(unsafe.Add(a, uint32(A)+4))
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(iE)+87)))
	if iF&32 == fx {
		goto aP
	}
	iG = m.G1
	fy = m.Env.PySequence_Contains(m, A, k)
	a = m.M
	if 0 <= fy {
		goto cu
	}
	ao = i
	ap = b
	aq = e
	ar = k
	as = d
	at = A
	au = iG + 3760
	av = 1547
	V = f
	goto e
aP:
	goto b4
cu:
	if fy != 0 {
		K = d
		r = A
		aj = s
		ak = t
		L = dV
		goto bN
	}
	goto aP
bM:
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fC
	if fC != 0 {
		u = br
		Q = i
		R = b
		S = bs
		T = bt
		U = bu
		goto a
	}
	fD = br
	fE = i
	fF = bs
	fG = bt
	fH = bu
	goto av
}
func Fn9022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f5, b, cb, f6, aE, cc, a4, cd, a5, ce, f7, f8, a6, cf, a7, cg int32
	var aF, f9, ga, gb, gc, gd, ch, a8, a9, ci, ge, cj, ck, ba, am, an int32
	var gf, gg, gh, gi, cl, j, cm, t, ap, cn, gj, gk, O, co, cp, cq int32
	var cr, cs, ct, cu, gl, gm, bb, f, cv, bc, cw, cx, cy, cz, gn, gp int32
	var cA, gq, gr, gs, d, aq, cB, c, aG, cC, gt, gu, cD, cE, cF, cG int32
	var cH, aH, gv, cI, cJ, cK, y, cL, bd, z, aI, B, P, gw, gx, cM int32
	var gy, be, cN, bf, cO, bg, cP, bh, cQ, cR, gz, gA, gB, cS, cT, cU int32
	var cV, cW, e, bi, cX, cY, gC, gD, cZ, c0, c1, c2, c3, aJ, gE, c4 int32
	var A, bj, aK, C, Q, gF, gG, c5, gH, bk, c6, bl, c7, bm, c8, bn int32
	var c9, da, gI, gJ, gK, db, dc, dd, de, df, g, dg, dh, di, gL, gM int32
	var dj, dk, dl, dm, dn, aL, gN, do, D, bo, aM, E, R, gO, gP, dp int32
	var gQ, bp, dq, bq, dr, br, ds, bs, dt, du, gR, gS, gT, dv, dw, dx int32
	var dy, dz, dA, gU, gV, dB, i, dC, dD, bt, dE, dF, gW, gX, h, dG int32
	var dH, gY, gZ, g0, dI, g1, dJ, dK, g2, g3, g4, g5, g6, dL, dM, dN int32
	var ar, g7, g8, dO, dP, dQ, dR, dS, g9, ha, hb, hc, hd, dT, dU, dV int32
	var as, he, hf, dW, dX, dY, dZ, d0, hg, d1, d2, hh, hi, hj, hk, hl int32
	var d3, d4, d5, at, hm, hn, d6, d7, d8, d9, ea, bu, ho, hp, W, hq int32
	var hr, bv, bw, eb, ec, ed, ee, ef, au, eg, bx, hs, ht, av, eh, ei int32
	var by, ej, ek, el, em, v, aN, en, eo, ep, eq, hu, hv, G, er, es int32
	var bz, hw, aw, hx, hy, bA, hz, hA, hB, S, hC, hD, hE, hF, hG, bB int32
	var et, eu, hH, ax, ev, ew, hI, bC, ex, hJ, hK, Z, aa, ey, ez, eA int32
	var eB, eC, eD, eE, u, aO, eF, eG, eH, eI, hL, hM, x, eJ, eK, bD int32
	var hN, ay, hO, hP, bE, hQ, hR, hS, hT, T, hU, hV, hW, hX, hY, bF int32
	var eL, eM, eN, hZ, eO, eP, eQ, eR, eS, h0, bG, eT, h1, h2, X, Y int32
	var eU, eV, eW, bH, eX, eY, eZ, aP, w, e0, e1, e2, e3, h3, h4, H int32
	var e4, e5, bI, h5, az, h6, h7, bJ, h8, h9, ia, U, ib, ic, id, ie int32
	var ig, bK, e6, e7, ih, aA, e8, e9, ii, bL, fa, ij, ik, ab, ac, fb int32
	var fc, fd, fe, aQ, bM, bN, bO, bP, bQ, bR, bS, ff, fg, fh, fi, fj int32
	var fk, fl, fm, fn, I, F, J, K, L, N, fo, fp, ad, fq, fr, fs int32
	var ft, fu, fv, aR, fw, fx, fy, bT, bU, bV, bW, bX, bY, bZ, aS, aT int32
	var aU, aV, aW, aX, aY, fz, fA, fB, fC, fD, fE, fF, fG, b0, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, b9, ca, ao, k, l, n, o, p, q, r int32
	var s, fH, ae, af, ag, V, ah, ai, aj, ak, al, fI, fJ, fK, fL, fM int32
	var fN, fO, fP, fQ, fR, fS, fT, fU, fV, aZ, fW, fX, a0, fY, fZ, aB int32
	var a1, il, im, in, a2, f0, f1, a3, f2, f3, f4, aC, aD int32
	var io int64
	_, _ = gb, in
	f5 = m.G0
	b = f5 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	cb = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f6
	io = *(*int64)(unsafe.Add(a, uint32(cb)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = io
	if l3 == 0 {
		goto T
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aE < 0 {
		goto g
	}
	if aE == 0 {
		goto T
	}
	cc = l1 + l2<<2
	switch l2 {
	case 0:
		goto aW
	case 1:
		goto U
	case 2:
		goto aX
	default:
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aF + 76810
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aF + 27538
	f9 = m.G15
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_Format(m, ga, aF+124398, b)
	a = m.M
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a3 == 0 {
		goto s
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < f2 {
		goto s
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = f3
	if f3 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
s:
	f4 = m.G1
	Fn8736(m, f4+76770, 2042, f4+3760)
	a = m.M
	aC = b
	aD = 0
i:
	m.G0 = aC + 80
	return aD
g:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a2 == 0 {
		goto h
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < f0 {
		goto h
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = f1
	if f1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a1 + 76810
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a1 + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a1 + 27538
	il = m.G15
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = m.Env.PyErr_Format(m, im, a1+124398, b+32)
	a = m.M
	goto g
aZ:
	aB = am + 2
	goto d
a0:
	aB = am + 3
	goto d
j:
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cm {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cm + 1
a1:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ap = m.Env.PyDict_New(m)
	a = m.M
	if ap == 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	cn = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	O = m.Env.PyObject_VectorcallMethod(m, gk, b+64, int32(-2147483645), int32(0))
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < co {
		goto V
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cp
	if cp != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	cq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cq {
		goto W
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cr
	if cr != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
W:
	cs = 2051
	if O != 0 {
		goto a3
	}
	b9 = 0
	ca = cs
X:
	ao = 0
	k = b9
	l = ao
	n = ao
	o = ao
	p = ao
	q = ca
	r = ao
	s = ao
a:
	fH = m.G1
	Fn8736(m, fH+76770, q, fH+3760)
	a = m.M
	ae = k
	af = l
	ag = n
	V = b
	ah = 0
	ai = o
	aj = p
	ak = r
	al = s
t:
	if ak == 0 {
		goto u
	}
	fI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fI {
		goto u
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fJ
	if fJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
u:
	if al == 0 {
		goto v
	}
	fK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fK {
		goto v
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fL
	if fL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
v:
	if ai == 0 {
		goto w
	}
	fM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fM {
		goto w
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fN
	if fN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
w:
	if af == 0 {
		goto x
	}
	fO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fO {
		goto x
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fP
	if fP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
x:
	if aj == 0 {
		goto y
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fQ {
		goto y
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fR
	if fR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
y:
	if ag == 0 {
		goto z
	}
	fS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fS {
		goto z
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fT
	if fT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
z:
	if ae == 0 {
		goto A
	}
	fU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fU {
		goto A
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fV
	if fV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
A:
	aZ = *(*int32)(unsafe.Add(a, uint32(V)+56))
	if aZ == 0 {
		goto B
	}
	fW = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fW {
		goto B
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fX
	if fX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(V)+60))
	if a0 == 0 {
		aC = V
		aD = ah
		goto i
	}
	fY = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fY {
		aC = V
		aD = ah
		goto i
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fZ
	if fZ != 0 {
		aC = V
		aD = ah
		goto i
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	aC = V
	aD = ah
	goto i
Y:
	ch = (2 - l2) & 3
	if ch == 0 {
		ba = l2
		goto a4
	}
	a8 = l2
	a9 = b + 56 + l2<<2
	ci = ch
a5:
	ge = *(*int32)(unsafe.Add(a, uint32(a9)))
	if ge == 0 {
		aB = a8
		goto d
	}
	cj = a8 + 1
	ck = ci + -1
	if ck != 0 {
		a8 = cj
		a9 = a9 + 4
		ci = ck
		goto a5
	}
	ba = cj
a4:
	if uint32(l2+1) < 3 {
		goto j
	}
	am = ba
	an = b + 56 + ba<<2
a6:
	gf = *(*int32)(unsafe.Add(a, uint32(an)))
	if gf == 0 {
		aB = am
		goto d
	}
	gg = *(*int32)(unsafe.Add(a, uint32(an+4)))
	if gg != 0 {
		goto a7
	}
	aB = am + 1
	goto d
aW:
	gc = m.G1
	gd = Fn8873(m, l3, cc, b+64, b+56, l2, aE, gc+76810)
	a = m.M
	if gd < 0 {
		goto g
	}
	goto Y
T:
	if l2 != 2 {
		goto aY
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cf = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cf {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cf + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cg {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cg + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a7
	goto j
U:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ce = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ce {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = ce + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a5
	f7 = m.G1
	f8 = Fn8873(m, l3, cc, b+64, b+56, l2, aE, f7+76810)
	a = m.M
	if f8 < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto Y
aX:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cd {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = cd + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a4
	goto U
a7:
	gh = *(*int32)(unsafe.Add(a, uint32(an+8)))
	if gh == 0 {
		goto aZ
	}
	gi = *(*int32)(unsafe.Add(a, uint32(an+12)))
	if gi == 0 {
		goto a0
	}
	cl = am + 4
	if cl != 2 {
		am = cl
		an = an + 16
		goto a6
	}
	goto j
C:
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
	k = b0
	l = b1
	n = b2
	o = b4
	p = b5
	q = b6
	r = b7
	s = b8
	goto a
bc:
	fG = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fG
	if fG != 0 {
		k = aS
		l = aY
		n = aT
		o = aW
		p = aV
		q = aX
		r = f
		s = d
		goto a
	}
	b0 = aS
	b1 = aY
	b2 = aT
	b3 = aU
	b4 = aW
	b5 = aV
	b6 = aX
	b7 = f
	b8 = d
	goto C
Z:
	k = fA
	l = fF
	n = fB
	o = fD
	p = fC
	q = fE
	r = f
	s = d
	goto a
aa:
	fz = *(*int32)(unsafe.Add(a, uint32(aU)))
	if fz <= 1073741823 {
		goto bc
	}
	fA = aS
	fB = aT
	fC = aV
	fD = aW
	fE = aX
	fF = aY
	goto Z
ab:
	if bV == 0 {
		fA = bT
		fB = bU
		fC = bW
		fD = bX
		fE = bY
		fF = bZ
		goto Z
	}
	aS = bT
	aT = bU
	aU = bV
	aV = bW
	aW = bX
	aX = bY
	aY = bZ
	goto aa
ac:
	fx = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fx {
		goto ad
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fy
	if fy != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ad:
	bT = fq
	bU = ft
	bV = fr
	bW = fw
	bX = fs
	bY = fu
	bZ = fv
	goto ab
b:
	fo = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fo {
		goto ae
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fp
	if fp != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ae:
	ad = 0
	if N == ad {
		bT = ad
		bU = ad
		bV = I
		bW = ad
		bX = J
		bY = K
		bZ = L
		goto ab
	}
	fq = ad
	fr = I
	fs = J
	ft = ad
	fu = K
	fv = L
	aR = N
	fw = ad
	goto ac
af:
	fn = 0
	I = fn
	F = fj
	J = fk
	K = fl
	L = fm
	N = fn
	goto b
ag:
	fi = 0
	I = ff
	F = c
	J = fg
	K = fh
	L = fi
	N = fi
	goto b
D:
	B = 0
	P = bd
E:
	if aI != 0 {
		goto bd
	}
	gw = *(*int32)(unsafe.Add(a, uint32(z)+4))
	gx = m.G14
	cM = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if gw != gx {
		goto be
	}
	if cM <= P {
		goto k
	}
	gy = *(*int32)(unsafe.Add(a, uint32(z)+12))
	be = *(*int32)(unsafe.Add(a, uint32(gy+P<<2)))
	cN = *(*int32)(unsafe.Add(a, uint32(be)))
	if cN < 1073741824 {
		bg = be
		cP = cN
		goto ah
	}
	bh = be
ai:
	aP = P + 1
	w = bh
bf:
	if B == 0 {
		goto F
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < e0 {
		goto F
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = e1
	if e1 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
F:
	e2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < e2 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = e2 + 1
bg:
	e3 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	H = m.Env.PyObject_VectorcallMethod(m, h4, b+64, int32(-2147483646), int32(0))
	a = m.M
	e4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < e4 {
		goto aj
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e5
	if e5 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aj:
	bI = 0
	if H == bI {
		ab = w
		ac = bI
		goto e
	}
	h5 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[143])))
	h6 = m.G5
	if az != h6 {
		goto bh
	}
	h7 = m.G5
	if H != h7 {
		goto l
	}
	aA = 1
m:
	e8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e8 {
		goto ak
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = e9
	if e9 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ak:
	if aA == 0 {
		B = w
		P = aP
		goto E
	}
	ii = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ii <= bL {
		goto bi
	}
	fa = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fa {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = fa + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bL + 1
	ij = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ij+bL<<2))) = w
	B = w
	P = aP
	goto E
a2:
	cJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if cJ <= 1073741823 {
		goto bk
	}
	b9 = 0
	ca = 2051
	goto X
a3:
	ct = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ct {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ct + 1
bl:
	cu = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	bb = 0
	f = m.Env.PyObject_VectorcallMethod(m, gm, b+64, int32(-2147483646), bb)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cv {
		goto G
	}
	bc = cv + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bc
	if bc != 0 {
		cx = bc
		goto bm
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cw {
		goto G
	}
	cx = cw
bm:
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cy
	if cy != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
G:
	if f == 0 {
		b9 = bb
		ca = cs
		goto X
	}
	cz = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gn = m.G16
	gp = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[145])))
	if cz == gn {
		goto bn
	}
	gq = m.G35
	if cz != gq {
		goto bo
	}
bn:
	gr = Fn8894(m, j, cA)
	a = m.M
	d = gr
bp:
	if d != 0 {
		goto bq
	}
	aq = 0
	k = bb
	l = aq
	n = aq
	o = aq
	p = aq
	q = 2053
	r = f
	s = aq
	goto a
bo:
	gs = m.Env.PyObject_GetItem(m, j, cA)
	a = m.M
	d = gs
	goto bp
bq:
	cB = 0
	c = m.Env.PyList_New(m, cB)
	a = m.M
	if c == 0 {
		aG = 0
		k = cB
		l = aG
		n = aG
		o = aG
		p = aG
		q = 2054
		r = f
		s = d
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gt = m.G14
	if cC == gt {
		goto br
	}
	gu = m.G13
	if cC != gu {
		goto bs
	}
br:
	cD = 0
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cE {
		bd = cD
		z = d
		aI = cD
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cE + 1
	cF = 0
	bd = cF
	z = d
	aI = cF
	goto D
bs:
	cG = 2054
	cH = 0
	aH = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if aH == 0 {
		fj = c
		fk = cH
		fl = cG
		fm = 0
		goto af
	}
	gv = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(gv)+112))
	if cI != 0 {
		bd = -1
		z = aH
		aI = cI
		goto D
	}
	ff = aH
	fg = cH
	fh = cG
	goto ag
bk:
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cK
	y = 0
	cL = 2051
	if cK != 0 {
		k = y
		l = y
		n = y
		o = y
		p = y
		q = cL
		r = y
		s = y
		goto a
	}
	b0 = y
	b1 = y
	b2 = y
	b3 = j
	b4 = y
	b5 = y
	b6 = cL
	b7 = y
	b8 = y
	goto C
H:
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	I = bN
	F = bO
	J = bP
	K = bQ
	L = bR
	N = bS
	goto b
e:
	fb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if fb <= 1073741823 {
		goto bt
	}
	fc = 0
	I = z
	F = c
	J = fc
	K = 2054
	L = fc
	N = ac
	goto b
bu:
	ab = w
	ac = bI
	goto e
bv:
	cY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gC = m.G14
	if cY == gC {
		goto bw
	}
	gD = m.G13
	if cY != gD {
		goto bx
	}
bw:
	cZ = 0
	c0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c0 {
		A = d
		bj = cZ
		aK = cZ
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c0 + 1
	c1 = 0
	A = d
	bj = c1
	aK = c1
al:
	C = 0
	Q = bj
I:
	if aK != 0 {
		goto by
	}
	gF = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gG = m.G14
	c5 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if gF != gG {
		goto bz
	}
	if c5 <= Q {
		goto n
	}
	gH = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(gH+Q<<2)))
	c6 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if c6 < 1073741824 {
		bm = bk
		c8 = c6
		goto am
	}
	bn = bk
an:
	u = bn
	aO = Q + 1
bA:
	if C == 0 {
		goto J
	}
	eF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eF {
		goto J
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eG
	if eG != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
J:
	eH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eH {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = eH + 1
bB:
	eI = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	x = m.Env.PyObject_VectorcallMethod(m, hM, b+64, int32(-2147483646), int32(0))
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eJ {
		goto ao
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eK
	if eK != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ao:
	bD = 0
	if x == bD {
		X = u
		Y = bD
		goto c
	}
	hN = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[146])))
	hO = m.G5
	if ay != hO {
		goto bC
	}
	hP = m.G5
	if x != hP {
		goto o
	}
K:
	eR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eR {
		goto L
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eS
	if eS != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
L:
	h0 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h0 <= bG {
		goto bD
	}
	eT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eT {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = eT + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bG + 1
	h1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(h1+bG<<2))) = u
	C = u
	Q = aO
	goto I
bF:
	cX = 0
	if B == cX {
		goto bG
	}
	ab = B
	ac = 0
	goto e
k:
	cS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cS {
		goto ap
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cT
	if cT != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ap:
	if B == 0 {
		goto M
	}
	cU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cU {
		goto M
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cV
	if cV != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
M:
	cW = 0
	e = m.Env.PyList_New(m, cW)
	a = m.M
	if e != 0 {
		goto bv
	}
	bi = 0
	k = cW
	l = bi
	n = bi
	o = c
	p = bi
	q = 2055
	r = f
	s = d
	goto a
bd:
	cQ = m.T0[aI].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if cQ != 0 {
		aP = P
		w = cQ
		goto bf
	}
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto k
	}
	gz = m.G25
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = Fn8760(m, cR, gA)
	a = m.M
	if gB == 0 {
		goto bF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
ah:
	*(*int32)(unsafe.Add(a, uint32(bg))) = cP + 1
	bh = bg
	goto ai
be:
	if cM <= P {
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, uint32(z+16+P<<2)))
	cO = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cO {
		bh = bf
		goto ai
	}
	bg = bf
	cP = cO
	goto ah
bG:
	ff = z
	fg = cX
	fh = 2054
	goto ag
aq:
	I = eX
	F = e
	J = c
	K = eY
	L = eZ
	N = 0
	goto b
bx:
	c2 = 2055
	c3 = 0
	aJ = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if aJ == 0 {
		fj = e
		fk = c
		fl = c2
		fm = c3
		goto af
	}
	gE = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(gE)+112))
	if c4 == 0 {
		eX = aJ
		eY = c2
		eZ = c3
		goto aq
	}
	A = aJ
	bj = -1
	aK = c4
	goto al
c:
	eU = *(*int32)(unsafe.Add(a, uint32(X)))
	if eU <= 1073741823 {
		goto bH
	}
	I = A
	F = e
	J = c
	K = 2055
	L = 0
	N = Y
	goto b
bI:
	X = u
	Y = bD
	goto c
bJ:
	di = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gL = m.G14
	if di == gL {
		goto bK
	}
	gM = m.G13
	if di != gM {
		goto bL
	}
bK:
	dj = 0
	dk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dk {
		D = d
		bo = dj
		aM = dj
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dk + 1
	dl = 0
	D = d
	bo = dl
	aM = dl
ar:
	E = 0
	R = bo
N:
	if aM != 0 {
		goto bM
	}
	gO = *(*int32)(unsafe.Add(a, uint32(D)+4))
	gP = m.G14
	dp = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if gO != gP {
		goto bN
	}
	if dp <= R {
		goto p
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(gQ+R<<2)))
	dq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if dq < 1073741824 {
		br = bp
		ds = dq
		goto as
	}
	bs = bp
at:
	v = bs
	aN = R + 1
bO:
	if E == 0 {
		goto O
	}
	en = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < en {
		goto O
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eo
	if eo != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
O:
	ep = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ep {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ep + 1
bP:
	eq = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	G = m.Env.PyObject_VectorcallMethod(m, hv, b+64, int32(-2147483646), int32(0))
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < er {
		goto au
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = es
	if es != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
au:
	bz = 0
	if G == bz {
		Z = v
		aa = bz
		goto f
	}
	hw = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[147])))
	hx = m.G5
	if aw != hx {
		goto bQ
	}
	hy = m.G5
	if G != hy {
		goto q
	}
	ax = 1
r:
	ev = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ev {
		goto av
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ew
	if ew != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
av:
	if ax == 0 {
		E = v
		R = aN
		goto N
	}
	hI = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if hI <= bC {
		goto bR
	}
	ex = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ex {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ex + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bC + 1
	hJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(hJ+bC<<2))) = v
	E = v
	R = aN
	goto N
bT:
	dh = 0
	if C == dh {
		goto bU
	}
	X = C
	Y = 0
	goto c
n:
	db = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < db {
		goto aw
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dc
	if dc != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aw:
	if C == 0 {
		goto P
	}
	dd = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dd {
		goto P
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = de
	if de != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
P:
	df = 0
	g = m.Env.PyList_New(m, df)
	a = m.M
	if g != 0 {
		goto bJ
	}
	dg = 0
	k = df
	l = e
	n = dg
	o = c
	p = dg
	q = 2056
	r = f
	s = d
	goto a
by:
	c9 = m.T0[aK].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if c9 != 0 {
		u = c9
		aO = Q
		goto bA
	}
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da == 0 {
		goto n
	}
	gI = m.G25
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = Fn8760(m, da, gJ)
	a = m.M
	if gK == 0 {
		goto bT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
am:
	*(*int32)(unsafe.Add(a, uint32(bm))) = c8 + 1
	bn = bm
	goto an
bz:
	if c5 <= Q {
		goto n
	}
	bl = *(*int32)(unsafe.Add(a, uint32(A+16+Q<<2)))
	c7 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < c7 {
		bn = bl
		goto an
	}
	bm = bl
	c8 = c7
	goto am
bU:
	eX = A
	eY = 2055
	eZ = dh
	goto aq
ax:
	I = eC
	F = g
	J = c
	K = eD
	L = e
	N = eE
	goto b
bL:
	dm = 2056
	dn = 0
	aL = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if aL == 0 {
		I = 0
		F = g
		J = c
		K = dm
		L = e
		N = dn
		goto b
	}
	gN = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	do = *(*int32)(unsafe.Add(a, uint32(gN)+112))
	if do == 0 {
		eC = aL
		eD = dm
		eE = dn
		goto ax
	}
	D = aL
	bo = -1
	aM = do
	goto ar
bV:
	eA = ey + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eA
	eB = 2056
	if eA == 0 {
		bM = Z
		bN = D
		bO = g
		bP = c
		bQ = eB
		bR = e
		bS = aa
		goto H
	}
	I = D
	F = g
	J = c
	K = eB
	L = e
	N = aa
	goto b
ay:
	eC = D
	eD = 2056
	eE = ez
	goto ax
f:
	ey = *(*int32)(unsafe.Add(a, uint32(Z)))
	if ey <= 1073741823 {
		goto bV
	}
	ez = aa
	goto ay
bW:
	Z = v
	aa = bz
	goto f
bX:
	dE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dE {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dE + 1
bY:
	dF = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	h = m.Env.PyObject_VectorcallMethod(m, gX, b+64, int32(-2147483646), int32(0))
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dG {
		goto az
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dH
	if dH != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
az:
	if h != 0 {
		goto bZ
	}
	k = 0
	l = e
	n = i
	o = c
	p = g
	q = 2058
	r = f
	s = d
	goto a
b0:
	bt = 0
	if E == bt {
		ez = bt
		goto ay
	}
	Z = E
	aa = bt
	goto f
p:
	dv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dv {
		goto aA
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dw
	if dw != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aA:
	if E == 0 {
		goto Q
	}
	dx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dx {
		goto Q
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dy
	if dy != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Q:
	dz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dz {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dz + 1
b1:
	dA = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	dB = 0
	i = m.Env.PyObject_VectorcallMethod(m, gV, b+64, int32(-2147483646), dB)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dC {
		goto aB
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dD
	if dD != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aB:
	if i != 0 {
		goto bX
	}
	k = dB
	l = e
	n = 0
	o = c
	p = g
	q = 2057
	r = f
	s = d
	goto a
bM:
	dt = m.T0[aM].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if dt != 0 {
		v = dt
		aN = R
		goto bO
	}
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto p
	}
	gR = m.G25
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = Fn8760(m, du, gS)
	a = m.M
	if gT == 0 {
		goto b0
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
as:
	*(*int32)(unsafe.Add(a, uint32(br))) = ds + 1
	bs = br
	goto at
bN:
	if dp <= R {
		goto p
	}
	bq = *(*int32)(unsafe.Add(a, uint32(D+16+R<<2)))
	dr = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dr {
		bs = bq
		goto at
	}
	br = bq
	ds = dr
	goto as
bZ:
	gY = m.G5
	gZ = m.G17
	g0 = m.G18
	dI = base.B2i32(f == g0) | (base.B2i32(f == gZ) | base.B2i32(f == gY))
	if dI != 1 {
		goto b2
	}
	g1 = m.G18
	dK = base.B2i32(f == g1)
b3:
	if dK == 0 {
		goto R
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g2 != 0 {
		goto R
	}
	g3 = m.G18
	if h == g3 {
		goto aC
	}
	g4 = m.G17
	if h == g4 {
		goto aC
	}
	g5 = m.G5
	if h != g5 {
		goto b4
	}
aC:
	g6 = m.G18
	dM = base.B2i32(h == g6)
b5:
	if dM != 0 {
		goto R
	}
	dN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dN {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = dN + 1
b6:
	ar = m.Env.PyNumber_Add(m, g, e)
	a = m.M
	if ar != 0 {
		goto b7
	}
	em = 2063
b8:
	aS = h
	aT = i
	aU = t
	aV = g
	aW = c
	aX = em
	aY = e
	goto aa
b2:
	dJ = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= dJ {
		dK = dJ
		goto b3
	}
	k = h
	l = e
	n = i
	o = c
	p = g
	q = 2060
	r = f
	s = d
	goto a
R:
	g9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if g9 != 0 {
		goto aD
	}
	ha = m.G18
	if i == ha {
		goto aE
	}
	hb = m.G17
	if i == hb {
		goto aE
	}
	hc = m.G5
	if i != hc {
		goto b9
	}
aE:
	hd = m.G18
	dU = base.B2i32(i == hd)
ca:
	if dU != 0 {
		goto aD
	}
	dV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dV {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = dV + 1
cb:
	as = m.Env.PyNumber_Add(m, e, c)
	a = m.M
	if as != 0 {
		goto cc
	}
	fq = h
	fr = 0
	fs = c
	ft = i
	fu = 2067
	fv = e
	aR = t
	fw = g
	goto ac
b4:
	dL = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= dL {
		dM = dL
		goto b5
	}
	k = h
	l = e
	n = i
	o = c
	p = g
	q = 2061
	r = f
	s = d
	goto a
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	dO = m.Env.PyObject_VectorcallMethod(m, g8, b+64, int32(-2147483645), int32(0))
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dP {
		goto aF
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dQ
	if dQ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aF:
	dR = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dR {
		goto aG
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dS
	if dS != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aG:
	if dO != 0 {
		ae = h
		af = e
		ag = i
		V = b
		ah = dO
		ai = c
		aj = g
		ak = f
		al = d
		goto t
	}
	k = h
	l = e
	n = i
	o = c
	p = g
	q = 2063
	r = f
	s = d
	goto a
aD:
	if dI == 0 {
		goto cd
	}
	hg = m.G18
	d2 = base.B2i32(f == hg)
ce:
	if d2 != 0 {
		goto S
	}
	hh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hh != 0 {
		goto S
	}
	hi = m.G18
	if h == hi {
		goto aH
	}
	hj = m.G17
	if h == hj {
		goto aH
	}
	hk = m.G5
	if h != hk {
		goto cf
	}
aH:
	hl = m.G18
	d4 = base.B2i32(h == hl)
cg:
	if d4 != 0 {
		goto S
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d5 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = d5 + 1
ch:
	at = m.Env.PyNumber_Add(m, g, e)
	a = m.M
	if at != 0 {
		goto ci
	}
	em = 2072
	goto b8
b9:
	dT = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= dT {
		dU = dT
		goto ca
	}
	k = h
	l = e
	n = i
	o = c
	p = g
	q = 2065
	r = f
	s = d
	goto a
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	dW = m.Env.PyObject_VectorcallMethod(m, hf, b+64, int32(-2147483645), int32(0))
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dX {
		goto aI
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dY
	if dY != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aI:
	dZ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dZ {
		goto aJ
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = d0
	if d0 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aJ:
	if dW != 0 {
		ae = h
		af = e
		ag = i
		V = b
		ah = dW
		ai = c
		aj = g
		ak = f
		al = d
		goto t
	}
	k = h
	l = e
	n = i
	o = c
	p = g
	q = 2067
	r = f
	s = d
	goto a
cd:
	d1 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= d1 {
		d2 = d1
		goto ce
	}
	k = h
	l = e
	n = i
	o = c
	p = g
	q = 2069
	r = f
	s = d
	goto a
S:
	bu = 2074
	ho = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[152])))
	W = Fn8723(m, hp)
	a = m.M
	if W == 0 {
		k = h
		l = e
		n = i
		o = c
		p = g
		q = bu
		r = f
		s = d
		goto a
	}
	hq = *(*int32)(unsafe.Add(a, uint32(W)+4))
	hr = m.G12
	if hq == hr {
		goto cj
	}
	ef = -2147483647
	au = W
	eg = b + 68
	bx = 0
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bx
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ht
	av = Fn8729(m, au, eg, ef)
	a = m.M
	Fn8704(m, bx)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eh {
		goto aK
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ei
	if ei != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aK:
	if av == 0 {
		k = h
		l = e
		n = i
		o = c
		p = g
		q = bu
		r = f
		s = d
		goto a
	}
	by = 0
	Fn8771(m, av, by, by, by)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ej {
		k = h
		l = e
		n = i
		o = c
		p = g
		q = bu
		r = f
		s = d
		goto a
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ek
	el = 2074
	if ek == 0 {
		b0 = h
		b1 = e
		b2 = i
		b3 = av
		b4 = c
		b5 = g
		b6 = el
		b7 = f
		b8 = d
		goto C
	}
	k = h
	l = e
	n = i
	o = c
	p = g
	q = el
	r = f
	s = d
	goto a
cf:
	d3 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= d3 {
		d4 = d3
		goto cg
	}
	k = h
	l = e
	n = i
	o = c
	p = g
	q = 2070
	r = f
	s = d
	goto a
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	hm = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	d6 = m.Env.PyObject_VectorcallMethod(m, hn, b+64, int32(-2147483645), int32(0))
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d7 {
		goto aL
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d8
	if d8 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aL:
	d9 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d9 {
		goto aM
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ea
	if ea != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aM:
	if d6 != 0 {
		ae = h
		af = e
		ag = i
		V = b
		ah = d6
		ai = c
		aj = g
		ak = f
		al = d
		goto t
	}
	k = h
	l = e
	n = i
	o = c
	p = g
	q = 2072
	r = f
	s = d
	goto a
cj:
	bv = *(*int32)(unsafe.Add(a, uint32(W)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(W)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < eb {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = eb + 1
cl:
	ec = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ec {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = ec + 1
cm:
	ed = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ed {
		goto aN
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ee
	if ee != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aN:
	ef = 2
	au = bv
	eg = b + 64
	bx = bw
	goto ck
cn:
	hH = m.Env.PyUnicode_Equal(m, G, aw)
	a = m.M
	ax = base.B2i32(hH != 0)
	goto r
q:
	S = m.Env.PyObject_RichCompare(m, G, aw, int32(2))
	a = m.M
	if S != 0 {
		goto co
	}
	Z = v
	aa = G
	goto f
bQ:
	bA = *(*int32)(unsafe.Add(a, uint32(G)+4))
	hz = m.G10
	if bA == hz {
		goto q
	}
	hA = m.G26
	if bA != hA {
		goto cp
	}
	if G != aw {
		goto q
	}
	ax = 1
	goto r
cp:
	hB = m.G27
	if bA != hB {
		goto q
	}
	if G != aw {
		goto cn
	}
	ax = 1
	goto r
co:
	hC = m.G18
	if S == hC {
		goto aO
	}
	hD = m.G17
	if S == hD {
		goto aO
	}
	hE = m.G5
	if S != hE {
		goto cq
	}
aO:
	hF = m.G18
	bB = base.B2i32(S == hF)
cr:
	et = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < et {
		goto aP
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eu
	if eu != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aP:
	if 0 <= bB {
		ax = bB
		goto r
	}
	Z = v
	aa = G
	goto f
cq:
	hG = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	bB = hG
	goto cr
bR:
	hK = m.Env.PyList_Append(m, g, v)
	a = m.M
	if hK == 0 {
		E = v
		R = aN
		goto N
	}
	goto bW
aQ:
	if eN != 0 {
		goto K
	}
	hZ = m.G5
	eO = Fn8874(m, x, hZ)
	a = m.M
	if 0 <= eO {
		goto cs
	}
	X = u
	Y = x
	goto c
o:
	T = m.Env.PyObject_RichCompare(m, x, ay, int32(2))
	a = m.M
	if T != 0 {
		goto ct
	}
	X = u
	Y = x
	goto c
bC:
	bE = *(*int32)(unsafe.Add(a, uint32(x)+4))
	hQ = m.G10
	if bE == hQ {
		goto o
	}
	hR = m.G26
	if bE != hR {
		goto cu
	}
	if x == ay {
		goto K
	}
	goto o
cu:
	hS = m.G27
	if bE != hS {
		goto o
	}
	if x == ay {
		goto K
	}
	hT = m.Env.PyUnicode_Equal(m, x, ay)
	a = m.M
	eN = base.B2i32(hT != 0)
	goto aQ
ct:
	hU = m.G18
	if T == hU {
		goto aR
	}
	hV = m.G17
	if T == hV {
		goto aR
	}
	hW = m.G5
	if T != hW {
		goto cv
	}
aR:
	hX = m.G18
	bF = base.B2i32(T == hX)
cw:
	eL = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eL {
		goto aS
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eM
	if eM != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aS:
	if 0 <= bF {
		eN = bF
		goto aQ
	}
	X = u
	Y = x
	goto c
cv:
	hY = m.Env.PyObject_IsTrue(m, T)
	a = m.M
	bF = hY
	goto cw
cs:
	eP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eP {
		goto aT
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eQ
	if eQ != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aT:
	if eO == 0 {
		C = u
		Q = aO
		goto I
	}
	goto L
bD:
	h2 = m.Env.PyList_Append(m, e, u)
	a = m.M
	if h2 == 0 {
		C = u
		Q = aO
		goto I
	}
	goto bI
bH:
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eV
	eW = 2055
	bH = 0
	if eV == bH {
		bM = X
		bN = A
		bO = e
		bP = c
		bQ = eW
		bR = bH
		bS = Y
		goto H
	}
	I = A
	F = e
	J = c
	K = eW
	L = bH
	N = Y
	goto b
cx:
	ih = m.Env.PyUnicode_Equal(m, H, az)
	a = m.M
	aA = base.B2i32(ih != 0)
	goto m
l:
	U = m.Env.PyObject_RichCompare(m, H, az, int32(2))
	a = m.M
	if U != 0 {
		goto cy
	}
	ab = w
	ac = H
	goto e
bh:
	bJ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	h8 = m.G10
	if bJ == h8 {
		goto l
	}
	h9 = m.G26
	if bJ != h9 {
		goto cz
	}
	if H != az {
		goto l
	}
	aA = 1
	goto m
cz:
	ia = m.G27
	if bJ != ia {
		goto l
	}
	if H != az {
		goto cx
	}
	aA = 1
	goto m
cy:
	ib = m.G18
	if U == ib {
		goto aU
	}
	ic = m.G17
	if U == ic {
		goto aU
	}
	id = m.G5
	if U != id {
		goto cA
	}
aU:
	ie = m.G18
	bK = base.B2i32(U == ie)
cB:
	e6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e6 {
		goto aV
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e7
	if e7 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aV:
	if 0 <= bK {
		aA = bK
		goto m
	}
	ab = w
	ac = H
	goto e
cA:
	ig = m.Env.PyObject_IsTrue(m, U)
	a = m.M
	bK = ig
	goto cB
bi:
	ik = m.Env.PyList_Append(m, c, w)
	a = m.M
	if ik == 0 {
		B = w
		P = aP
		goto E
	}
	goto bu
bt:
	fd = fb + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fd
	fe = 2054
	aQ = 0
	if fd != 0 {
		I = z
		F = c
		J = aQ
		K = fe
		L = aQ
		N = ac
		goto b
	}
	bM = ab
	bN = z
	bO = c
	bP = aQ
	bQ = fe
	bR = aQ
	bS = ac
	goto H
}
