//go:build !arm64 && !amd64

package p41

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p40"
	"unsafe"
)

func Fn325(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var as, kV, b, ed, ee, kW, ef, eg, kX, c1, kY, aY, eh, ei, kZ, k0 int32
	var k1, ej, c2, at, k2, ek, k3, el, k4, k5, G, em, en, eo, k6, k7 int32
	var bW, c3, ep, eq, er, es, et, aZ, eu, ev, k8, k9, la, lb, ew, lc int32
	var bX, ex, ey, ez, eA, eB, bY, eC, eD, ld, le, lf, lg, H, c4, lh int32
	var li, bZ, c5, eE, eF, eG, eH, a0, c6, eI, eJ, lj, lk, aI, eK, eL int32
	var c7, b0, eM, eN, ll, lm, b1, eO, eP, eQ, eR, eS, ln, c8, lo, a1 int32
	var eT, eU, lp, lq, lr, ls, lt, eV, j, eW, lu, c9, lv, a2, eX, eY int32
	var lw, lx, ly, eZ, lz, da, lA, e0, e1, au, e2, lB, lC, e3, lD, lE int32
	var lF, ai, lG, e4, a3, e5, e6, e7, lH, db, lI, a4, e8, e9, lJ, lK int32
	var lL, fa, lM, dc, lN, fb, lO, lP, b2, dd, fc, fd, fe, ff, fg, a5 int32
	var fh, fi, fj, lQ, b3, fk, fl, fm, fn, de, fo, fp, df, fq, fr, fs int32
	var lR, lS, a6, o, lT, ft, lU, fu, lV, d, lW, lX, lY, lZ, fv, fw int32
	var fx, fy, fz, av, a7, l8, fA, dg, fB, y, fC, z, D, A, l9, fD int32
	var a8, fE, a9, e, B, C, f, aw, fF, ma, k, fG, fH, h, fI, fJ int32
	var dh, fK, mb, di, mc, ba, fL, fM, md, me, mf, fN, I, mg, mh, b4 int32
	var dj, fO, fP, fQ, fR, fS, bb, fT, fU, fV, mi, b5, fW, fX, fY, fZ int32
	var aJ, f0, J, mj, mk, ml, mm, f1, f2, f3, f4, l, f5, f6, mn, mo int32
	var mp, f7, mq, mr, ms, mt, mu, mv, mw, f8, f9, ga, mx, b6, gb, gc int32
	var gd, my, b7, ge, gf, gg, mz, mA, mB, mC, gh, gi, gj, b8, mD, mE int32
	var K, b9, mF, mG, aK, mH, mI, aL, aM, gk, gl, dk, dl, gm, gn, bc int32
	var ca, ax, cb, gp, aN, gq, gr, gs, gt, gu, gv, gw, mJ, mK, mL, gx int32
	var gy, dm, mM, mN, L, gz, mO, mP, aO, bd, gA, gB, dn, do, gC, gD int32
	var ay, be, cc, cd, gE, az, gF, gG, dp, dq, mQ, mR, N, mS, mT, ce int32
	var cf, gH, gI, gJ, gK, gL, bf, dr, gM, mU, aj, gN, c, gO, gP, gQ int32
	var gR, gS, gT, mV, mW, gU, gV, cg, gW, mX, ds, ch, gX, mY, gY, ci int32
	var gZ, g0, bg, mZ, m0, m1, m2, dt, g1, g2, m3, m4, m5, bh, g3, bi int32
	var g4, bj, g5, bk, bl, bm, g6, g7, n, g8, g9, m6, cj, bn, m7, bo int32
	var m8, bp, m9, ha, na, nb, hb, hc, hd, he, hf, hg, i, ak, g, bq int32
	var nc, nd, ne, nf, ck, hh, hi, hj, ng, nh, ni, nj, nk, nl, nm, hk int32
	var cl, nn, hl, no, np, du, dv, hm, hn, dw, dx, ho, hp, cm, cn, hq int32
	var co, cp, hr, hs, ht, hu, hv, hw, cq, cr, dy, dz, dA, dB, dC, hx int32
	var hy, hz, nq, nr, ns, nt, nu, hA, al, am, dD, aP, aQ, br, bs, bt int32
	var cs, hB, hC, hD, bu, hE, hF, hG, hH, nv, dE, nw, bv, hI, hJ, nx int32
	var ny, nz, hK, dF, aA, nA, hL, nB, hM, nC, nD, O, ct, hN, hO, dG int32
	var nE, hP, nF, nG, nH, nI, nJ, nK, nL, nM, nN, nO, nP, bw, aB, hQ int32
	var nQ, nR, nS, hR, aR, hS, hT, nT, nU, nV, aS, bx, hU, hV, dH, dI int32
	var hW, hX, an, aC, cu, cv, nW, nX, hY, by, hZ, h0, h1, h2, h3, h4 int32
	var dJ, h5, h6, nY, nZ, aD, n0, dK, aE, n1, h7, dL, h8, dM, h9, n2 int32
	var P, aT, Q, ia, n3, n4, ib, ic, cw, id, n5, ie, dN, ig, ih, bz int32
	var dO, n6, n7, n8, n9, dP, ii, ij, oa, ob, oc, bA, ik, dQ, il, p int32
	var od, dR, aF, im, oe, of, in, io, E, ip, iq, ir, is, it, iu, iv int32
	var iw, ix, iy, iz, iA, iB, iC, dS, og, oh, iD, iE, cx, iF, iG, oi int32
	var iH, iI, iJ, iK, oj, iL, iM, iN, ok, iO, cy, cz, iP, ol, iQ, om int32
	var bB, iR, iS, bC, iT, iU, iV, iW, on, iX, iY, oo, op, oq, ao, ap int32
	var cA, iZ, i0, R, aU, i1, cB, i2, i3, i4, cC, i5, i6, i7, i8, i9 int32
	var ja, jb, or, cD, aG, aq, os, jc, ot, ou, ov, ow, ox, dT, jd, dU int32
	var je, oy, jf, dV, jg, oz, oA, dW, jh, aV, ji, jj, jk, oB, dX, oC int32
	var bD, jl, jm, oD, oE, oF, jn, S, oG, oH, aW, bE, jo, jp, dY, dZ int32
	var jq, jr, aH, cE, cF, cG, oI, oJ, js, bF, cH, jt, ju, jv, jw, jx int32
	var jy, jz, bG, jA, cI, jB, jC, jD, T, d0, oK, jE, jF, jG, d1, jH int32
	var bH, jI, d2, jJ, jK, bI, bJ, jL, jM, jN, cJ, jO, jP, jQ, jR, jS int32
	var jT, aX, cK, cL, oL, oM, cM, jU, jV, jW, jX, jY, jZ, d3, ar, j0 int32
	var cN, j1, j2, j3, j4, bK, j5, j6, q, r, j7, j8, j9, cO, d4, d5 int32
	var d6, d7, d8, d9, ea, eb, ec, ka, kb, s, t, u, v, kc, kd, ke int32
	var kf, kg, cP, cQ, cR, cS, cT, cU, F, U, V, w, x, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, cV, kh, ki, cW, kj, kk, cX int32
	var kl, km, kn, ko, kp, kq, cY, kr, ks, kt, cZ, c0, ku, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, bV, kv, kw, kx, ky, kz, kA, kB, kC int32
	var kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS int32
	var kT, kU int32
	_, _, _, _, _, _, _ = m2, m5, nu, n9, oc, oq, oM
	as = 0
	kV = m.G0
	b = kV - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = as
	ed = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ed {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ed + 1
bC:
	ee = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < ee {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = ee + 1
bD:
	kW = m.G5
	if l6 == kW {
		goto bE
	}
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ef
	eg = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[0])))
	c1 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[1])))
	kY = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, kX, c1, kY)
	a = m.M
	if aY == ef {
		goto bF
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eh {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = eh + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aY
	at = aY
bH:
	k2 = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[2])))
	k3 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	el = *(*int32)(unsafe.Add(a, uint32(k3)+72))
	if el == 0 {
		goto bI
	}
	k4 = m.T0[el].(func(*base.Module, int32, int32) int32)(m, at, ek)
	a = m.M
	G = k4
bJ:
	em = 1002
	if G == 0 {
		kb = em
		goto at
	}
	en = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < en {
		goto au
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eo
	if eo != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	k6 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	k7 = m.G28
	if k6 == k7 {
		goto bK
	}
	et = 0
	aZ = G
	eu = b + 100
	ev = -2147483646
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = et
	k8 = m.G21
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k9
	la = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lb
	ew = 0
	lc = Fn345(m, aZ, eu, ev, ew)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = lc
	bX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bX == ew {
		goto o
	}
	ex = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ex {
		goto o
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = ey
	if ey != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
o:
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eA {
		goto av
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eB
	if eB != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
av:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bY == 0 {
		s = l2
		t = l5
		u = ez
		v = em
		goto b
	}
	eC = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < eC {
		goto aw
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = eD
	if eD != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
bE:
	ld = m.G5
	if l2 == ld {
		goto bM
	}
	le = m.G5
	if l1 == le {
		goto bN
	}
	lf = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[4])))
	H = Fn344(m, lg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = H
	c4 = 1006
	if H == 0 {
		kb = c4
		goto at
	}
	lh = *(*int32)(unsafe.Add(a, uint32(H)+4))
	li = m.G28
	if lh == li {
		goto bO
	}
	a0 = H
	c6 = 0
	eI = b + 100
	eJ = -2147483647
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c6
	lj = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lk
	aI = Fn345(m, a0, eI, eJ, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aI
	Fn325(m, c6)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eK {
		goto ax
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eL
	if eL != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ax:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c7
	if aI == c7 {
		s = l2
		t = l5
		u = c7
		v = c4
		goto b
	}
	b0 = 0
	Fn394(m, aI, b0, b0, b0)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eM {
		goto ay
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eN
	if eN != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	s = l2
	t = l5
	u = b0
	v = c4
b:
	kc = s
	kd = t
	ke = u
	kf = 0
	kg = v
bQ:
	cP = kc
	cQ = kd
	cR = ke
	cS = kf
	cT = kg
	cU = 0
p:
	F = 0
	U = cP
	V = cQ
	w = cR
	x = cS
	W = F
	X = cT
	Y = F
	Z = F
	aa = F
	ab = F
	ac = cU
	ad = F
	ae = F
	af = F
	ag = F
	ah = F
c:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cV == 0 {
		goto q
	}
	kh = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < kh {
		goto q
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = ki
	if ki != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
q:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cW == 0 {
		goto r
	}
	kj = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < kj {
		goto r
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = kk
	if kk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
r:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cX == 0 {
		goto s
	}
	kl = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < kl {
		goto s
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = km
	if km != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
s:
	if x == 0 {
		goto t
	}
	kn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < kn {
		goto t
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ko
	if ko != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
t:
	if w == 0 {
		goto u
	}
	kp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < kp {
		goto u
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = kq
	if kq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if cY == 0 {
		goto v
	}
	kr = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < kr {
		goto v
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = ks
	if ks != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
v:
	kt = m.G1
	Fn359(m, kt+42880, X, kt+2146)
	a = m.M
	cZ = U
	c0 = V
	ku = 0
	bL = W
	bM = Y
	bN = Z
	bO = aa
	bP = ab
	bQ = ac
	bR = ad
	bS = ae
	bT = af
	bU = ag
	bV = ah
bR:
	if bV == 0 {
		goto w
	}
	kv = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < kv {
		goto w
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = kw
	if kw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
w:
	if bU == 0 {
		goto x
	}
	kx = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < kx {
		goto x
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = ky
	if ky != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
x:
	if bO == 0 {
		goto y
	}
	kz = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < kz {
		goto y
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = kA
	if kA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
y:
	if bN == 0 {
		goto z
	}
	kB = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < kB {
		goto z
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = kC
	if kC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
z:
	if bM == 0 {
		goto A
	}
	kD = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < kD {
		goto A
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = kE
	if kE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
A:
	if bP == 0 {
		goto B
	}
	kF = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < kF {
		goto B
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = kG
	if kG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
B:
	if bL == 0 {
		goto C
	}
	kH = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < kH {
		goto C
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = kI
	if kI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
C:
	if bT == 0 {
		goto D
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < kJ {
		goto D
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = kK
	if kK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
D:
	if bS == 0 {
		goto E
	}
	kL = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < kL {
		goto E
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = kM
	if kM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
E:
	if bR == 0 {
		goto F
	}
	kN = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < kN {
		goto F
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = kO
	if kO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
F:
	if bQ == 0 {
		goto G
	}
	kP = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < kP {
		goto G
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = kQ
	if kQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
G:
	kR = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < kR {
		goto az
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = kS
	if kS != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
az:
	kT = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < kT {
		goto aA
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = kU
	if kU != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
aA:
	m.G0 = b + 160
	return ku
at:
	s = l2
	t = l5
	u = 0
	v = kb
	goto b
bF:
	ei = m.Env.PyErr_Occurred(m)
	a = m.M
	if ei == 0 {
		goto aB
	}
	kZ = m.G17
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k1 = m.Env.PyErr_GivenExceptionMatches(m, ei, k0)
	a = m.M
	if k1 != 0 {
		goto bS
	}
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ej
	s = l2
	t = l5
	u = ej
	v = 1002
	goto b
aB:
	c2 = Fn362(m, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c2
	if c2 != 0 {
		at = c2
		goto bH
	}
	s = l2
	t = l5
	u = 0
	v = 1002
	goto b
bS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aB
bI:
	k5 = m.Env.PyObject_GetAttr(m, at, ek)
	a = m.M
	G = k5
	goto bJ
bK:
	bW = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bW
	c3 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < ep {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = ep + 1
bT:
	eq = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < eq {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = eq + 1
bU:
	er = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < er {
		goto aC
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = es
	if es != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aC:
	et = bW
	aZ = c3
	eu = b + 96
	ev = 3
	goto bL
aD:
	s = ka
	t = l5
	u = 0
	v = 1010
	goto b
g:
	lW = m.G23
	if l5 == lW {
		goto aE
	}
	lX = m.G24
	if l5 == lX {
		goto aE
	}
	lY = m.G5
	if l5 != lY {
		goto bV
	}
aE:
	lZ = m.G23
	fx = base.B2i32(l5 == lZ)
bW:
	if fx == 0 {
		goto bX
	}
	fy = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < fy {
		y = l5
		goto bY
	}
	fz = fy + 1
	*(*int32)(unsafe.Add(a, uint32(l5))) = fz
	fA = l5
	dg = fz
bZ:
	if 1073741823 < dg {
		goto aF
	}
	fB = dg + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = fB
	if fB != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
aF:
	y = fA
bY:
	fC = 0
	z = m.Env.PyDict_New(m)
	a = m.M
	if z != 0 {
		goto b0
	}
	s = d
	t = y
	u = fC
	v = 1014
	goto b
bM:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eR
	eS = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[0])))
	c8 = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[6])))
	lo = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, ln, c8, lo)
	a = m.M
	if a1 == eR {
		goto b1
	}
	eT = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eT {
		j = a1
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = eT + 1
	j = a1
aG:
	eW = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[0])))
	c9 = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[7])))
	lv = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, lu, c9, lv)
	a = m.M
	if a2 == 0 {
		goto b2
	}
	eX = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eX {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = eX + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a2
	au = a2
b4:
	e2 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	lB = m.G9
	lC = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[8])))
	if e2 == lB {
		goto b5
	}
	lD = m.G33
	if e2 != lD {
		goto b6
	}
b5:
	lE = Fn504(m, au, e3)
	a = m.M
	ai = lE
b7:
	lG = m.G5
	e4 = 0
	a3 = 1010
	if ai != 0 {
		goto b8
	}
	cP = lG
	cQ = l5
	cR = 0
	cS = j
	cT = a3
	cU = e4
	goto p
bN:
	ll = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(ll)+87)))
	if lm&4 != 0 {
		d = l2
		goto g
	}
	b1 = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b1
	if b1 != 0 {
		goto b9
	}
	s = l2
	t = l5
	u = 0
	v = 1008
	goto b
bO:
	bZ = *(*int32)(unsafe.Add(a, uint32(H)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	eE = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < eE {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = eE + 1
ca:
	eF = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < eF {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = eF + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bZ
	eG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eG {
		goto aH
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eH
	if eH != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aH:
	a0 = bZ
	c6 = c5
	eI = b + 96
	eJ = 2
	goto bP
b9:
	eO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < eO {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = eO + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b1)+16)) = l2
	eP = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < eP {
		goto aI
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = eQ
	if eQ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	d = b1
	goto g
b1:
	eU = m.Env.PyErr_Occurred(m)
	a = m.M
	if eU == 0 {
		goto cd
	}
	lp = m.G17
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	lr = m.G5
	ls = m.Env.PyErr_GivenExceptionMatches(m, eU, lq)
	a = m.M
	if ls == 0 {
		ka = lr
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cd:
	lt = m.G5
	eV = Fn362(m, c8)
	a = m.M
	if eV == 0 {
		ka = lt
		goto aD
	}
	j = eV
	goto aG
b2:
	eY = m.Env.PyErr_Occurred(m)
	a = m.M
	if eY == 0 {
		goto aJ
	}
	lw = m.G17
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	ly = m.Env.PyErr_GivenExceptionMatches(m, eY, lx)
	a = m.M
	if ly != 0 {
		goto ce
	}
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eZ
	lz = m.G5
	e0 = lz
	e1 = eZ
cf:
	kc = e0
	kd = l5
	ke = e1
	kf = j
	kg = 1010
	goto bQ
aJ:
	da = Fn362(m, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = da
	lA = m.G5
	if da != 0 {
		au = da
		goto b4
	}
	e0 = lA
	e1 = 0
	goto cf
ce:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aJ
b6:
	lF = m.Env.PyObject_GetItem(m, au, e3)
	a = m.M
	ai = lF
	goto b7
b8:
	e5 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < e5 {
		goto aK
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = e6
	if e6 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aK:
	e7 = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[0])))
	db = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[9])))
	lI = *(*int32)(unsafe.Add(a, uint32(db)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, lH, db, lI)
	a = m.M
	if a4 == 0 {
		goto cg
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < e8 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = e8 + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a4
	fb = a4
ci:
	lO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	lP = m.G28
	if lO == lP {
		goto cj
	}
	fg = 0
	a5 = j
	fh = b + 100
	fi = -2147483646
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fb
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fg
	fj = 0
	lQ = Fn345(m, a5, fh, fi, fj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = lQ
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if b3 == fj {
		goto H
	}
	fk = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < fk {
		goto H
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = fl
	if fl != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	fm = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fm {
		goto aL
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fn
	if fn != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aL:
	de = *(*int32)(unsafe.Add(a, uint32(b)+148))
	fo = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < fo {
		goto aM
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = fp
	if fp != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
aM:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = df
	fq = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fq {
		goto aN
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fr
	if fr != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aN:
	fs = *(*int32)(unsafe.Add(a, uint32(b)+156))
	lR = m.G5
	if fs == 0 {
		s = lR
		t = l5
		u = df
		v = a3
		goto b
	}
	lS = m.G5
	a6 = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if a6 != 0 {
		goto cl
	}
	o = 0
	U = lS
	V = l5
	w = df
	x = o
	W = o
	X = a3
	Y = o
	Z = o
	aa = o
	ab = o
	ac = o
	ad = o
	ae = o
	af = o
	ag = o
	ah = o
	goto c
cg:
	e9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e9 == 0 {
		goto aO
	}
	lJ = m.G17
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	lL = m.Env.PyErr_GivenExceptionMatches(m, e9, lK)
	a = m.M
	if lL != 0 {
		goto cm
	}
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fa
	lM = m.G5
	cP = lM
	cQ = l5
	cR = ai
	cS = j
	cT = a3
	cU = fa
	goto p
aO:
	dc = Fn362(m, db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dc
	lN = m.G5
	if dc != 0 {
		fb = dc
		goto ci
	}
	cP = lN
	cQ = l5
	cR = ai
	cS = j
	cT = a3
	cU = e4
	goto p
cm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aO
cj:
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b2
	dd = *(*int32)(unsafe.Add(a, uint32(j)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fc {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = fc + 1
cn:
	fd = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < fd {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = fd + 1
co:
	fe = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fe {
		goto aP
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ff
	if ff != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aP:
	fg = b2
	a5 = dd
	fh = b + 96
	fi = 3
	goto ck
cl:
	*(*int32)(unsafe.Add(a, uint32(a6)+16)) = fs
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	lT = m.G5
	ft = *(*int32)(unsafe.Add(a, uint32(lT)))
	if 1073741823 < ft {
		d = a6
		goto g
	}
	lU = m.G5
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(lU))) = fu
	if fu != 0 {
		d = a6
		goto g
	}
	lV = m.G5
	m.Env.X_Py_Dealloc(m, lV)
	a = m.M
	d = a6
	goto g
bV:
	fv = 0
	fw = m.Env.PyObject_IsTrue(m, l5)
	a = m.M
	if fv <= fw {
		fx = fw
		goto bW
	}
	s = d
	t = l5
	u = fv
	v = 1012
	goto b
bX:
	av = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = av
	if av == 0 {
		s = d
		t = l5
		u = 0
		v = 1012
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a7 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a7 + 1
	if a7 == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a7
	if a7 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	l8 = *(*int32)(unsafe.Add(a, uint32(l5)))
	fA = av
	dg = l8
	goto bZ
b0:
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		A = 0
		U = d
		V = y
		w = fC
		x = A
		W = A
		X = 1015
		Y = A
		Z = A
		aa = A
		ab = A
		ac = A
		ad = A
		ae = A
		af = A
		ag = A
		ah = z
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	l9 = m.Env.PyDict_Size(m, l7)
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 1073741823 < fD {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = fD + 1
cp:
	a8 = b + 100
	fE = b + 96 | 4
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a9
	e = a9
	B = a9
	C = a9
	f = a9
cq:
	aw = 0
	fF = 1
	ma = Fn502(m, l7, l9, b+144, b+156, b+148, fF)
	a = m.M
	switch ma + fF {
	case 0:
		U = d
		V = y
		w = aw
		x = l7
		W = aw
		X = 1017
		Y = e
		Z = B
		aa = C
		ab = f
		ac = aw
		ad = aw
		ae = aw
		af = aw
		ag = D
		ah = z
		goto c
	case 1:
		goto cr
	default:
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if C == 0 {
		goto J
	}
	fG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fG {
		goto J
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fH
	if fH != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
J:
	h = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if B == 0 {
		goto K
	}
	fI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fI {
		goto K
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fJ
	if fJ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
K:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dh
	fK = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[0])))
	di = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[10])))
	mc = *(*int32)(unsafe.Add(a, uint32(di)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, mb, di, mc)
	a = m.M
	if ba == dh {
		goto cs
	}
	fL = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fL {
		I = ba
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = fL + 1
	I = ba
aQ:
	mg = *(*int32)(unsafe.Add(a, uint32(I)+4))
	mh = m.G28
	if mg == mh {
		goto ct
	}
	fS = 0
	bb = I
	fT = -2147483647
	fU = a8
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fS
	fV = 0
	mi = Fn345(m, bb, fU, fT, fV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = mi
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if b5 == fV {
		goto L
	}
	fW = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < fW {
		goto L
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = fX
	if fX != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	fY = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fY {
		goto aR
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fZ
	if fZ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aR:
	aJ = 0
	f0 = 1018
	J = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if J == aJ {
		q = aJ
		r = f0
		goto a
	}
	mj = m.G23
	if J == mj {
		goto aS
	}
	mk = m.G24
	if J == mk {
		goto aS
	}
	ml = m.G5
	if J != ml {
		goto cv
	}
aS:
	mm = m.G23
	hE = base.B2i32(J == mm)
cw:
	hF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hF {
		goto aT
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hG
	if hG != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	if hE != 0 {
		goto cx
	}
	hH = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[0])))
	dE = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[1])))
	nw = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	bv = m.Env.X_PyDict_GetItem_KnownHash(m, nv, dE, nw)
	a = m.M
	if bv == 0 {
		goto cy
	}
	hI = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hI {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = hI + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bv
	aA = bv
cA:
	nA = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[2])))
	nB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	hM = *(*int32)(unsafe.Add(a, uint32(nB)+72))
	if hM == 0 {
		goto cB
	}
	nC = m.T0[hM].(func(*base.Module, int32, int32) int32)(m, aA, hL)
	a = m.M
	O = nC
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = O
	ct = 1019
	if O == 0 {
		q = aJ
		r = ct
		goto a
	}
	hN = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hN {
		goto aU
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hO
	if hO != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aU:
	dG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	nE = m.G11
	if dG != nE {
		goto cD
	}
	hP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hP {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = hP + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = k
	aB = k
cF:
	hQ = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = nQ
	nR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = nR
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aB
	nS = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	hR = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	aR = Fn512(m, b+132, 3, nS+52, hR<<25>>31+int32(uint32(hR)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aR
	if aR == 0 {
		q = aJ
		r = ct
		goto a
	}
	hS = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hS {
		goto aV
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hT
	if hT != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	nT = *(*int32)(unsafe.Add(a, uint32(O)+4))
	nU = m.G28
	if nT == nU {
		goto cG
	}
	nV = *(*int32)(unsafe.Add(a, uint32(b)+152))
	an = 0
	aC = nV
	cu = -2147483646
	cv = a8
M:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = an
	nW = m.G21
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = nX
	hY = 0
	by = Fn345(m, aC, cv, cu, hY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = by
	if an == hY {
		goto N
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hZ {
		goto N
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = h0
	if h0 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
N:
	h1 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < h1 {
		goto aW
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = h2
	if h2 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	h3 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < h3 {
		goto aX
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = h4
	if h4 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aX:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dJ
	if by == dJ {
		q = dJ
		r = ct
		goto a
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < h5 {
		goto aY
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = h6
	if h6 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
cx:
	nY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(nY)+87)))
	if nZ&4 == 0 {
		goto cH
	}
	aD = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	n0 = *(*int32)(unsafe.Add(a, uint32(aD)+92))
	dK = n0
cI:
	aE = *(*int32)(unsafe.Add(a, uint32(dK)))
	if aE == 0 {
		goto cJ
	}
	n1 = m.G5
	if aE != n1 {
		goto cK
	}
cJ:
	h7 = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	if h7 != 0 {
		dK = h7
		goto cI
	}
	dL = 0
	P = dL
	aT = dL
	Q = dL
cL:
	ia = *(*int32)(unsafe.Add(a, uint32(h)+4))
	n3 = m.G29
	if ia == n3 {
		goto cM
	}
	n4 = m.G12
	if ia != n4 {
		goto cN
	}
	ib = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ib != 2 {
		bz = ib
		goto aZ
	}
	ic = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(ic)))
	id = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < id {
		ie = ic
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = id + 1
	n5 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ie = n5
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cw
	dN = *(*int32)(unsafe.Add(a, uint32(ie)+4))
	ig = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < ig {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = ig + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dN
	E = cw
O:
	if e == 0 {
		goto P
	}
	ip = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ip {
		goto P
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = iq
	if iq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if f == ir {
		goto Q
	}
	it = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < it {
		goto Q
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = iu
	if iu != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	iv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = iv
	if P == iv {
		goto R
	}
	iw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iw {
		goto R
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ix
	if ix != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
R:
	if aT == 0 {
		goto S
	}
	iy = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < iy {
		goto S
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = iz
	if iz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
S:
	if Q == 0 {
		goto T
	}
	iA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < iA {
		goto T
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = iB
	if iB != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
T:
	iC = m.G23
	dS = base.B2i32(E == iC)
	if E == iC {
		cx = dS
		goto U
	}
	og = m.G24
	if E == og {
		cx = dS
		goto U
	}
	oh = m.G5
	if E == oh {
		cx = dS
		goto U
	}
	iD = 0
	iE = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if iE < iD {
		goto cQ
	}
	cx = iE
U:
	iO = cx
	cy = E
	cz = is
cR:
	if iO == 0 {
		goto a0
	}
	iP = 0
	ol = m.Env.PyDict_SetItem(m, D, k, cy)
	a = m.M
	if iP <= ol {
		goto a0
	}
	iR = iP
	iS = 1033
cS:
	bC = 0
	d4 = iR
	d5 = bC
	d6 = iS
	d7 = cy
	d8 = cz
	d9 = bC
	ea = bC
	eb = bC
	ec = bC
a1:
	U = d
	V = y
	w = d4
	x = l7
	W = d5
	X = d6
	Y = d7
	Z = h
	aa = k
	ab = d8
	ac = d9
	ad = ea
	ae = eb
	af = ec
	ag = D
	ah = z
	goto c
a2:
	cO = 0
	d4 = j7
	d5 = cO
	d6 = j8
	d7 = e
	d8 = f
	d9 = j9
	ea = cO
	eb = cO
	ec = cO
	goto a1
a:
	j7 = q
	j8 = r
	j9 = 0
	goto a2
a3:
	q = aw
	r = 1018
	goto a
e:
	i1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i1
	cB = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cB == i1 {
		goto V
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < i2 {
		goto V
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = i3
	if i3 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
V:
	i4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = i4
	cC = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cC == i4 {
		goto W
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < i5 {
		goto W
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = i6
	if i6 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
W:
	i7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = i7
	if R == i7 {
		goto X
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < i8 {
		goto X
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = i9
	if i9 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
X:
	ja = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(aD)+88))
	or = m.G35
	cD = 1022
	if jb == ja {
		ar = cD
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(jb)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(or)))
	if aG == aq {
		goto Y
	}
	os = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	jc = *(*int32)(unsafe.Add(a, uint32(os)+84))
	if jc&67108864 == 0 {
		goto cT
	}
	ot = Fn541(m, aG, aq)
	a = m.M
	dW = ot
a4:
	if dW == 0 {
		ar = cD
		goto j
	}
Y:
	jh = m.G1
	Fn359(m, jh+42880, 1022, jh+2146)
	a = m.M
	Fn531(m, aD, b+152, b+148, b+128)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ji = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ji {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = ji + 1
cU:
	jj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = jj
	jk = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[0])))
	dX = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[4])))
	oC = *(*int32)(unsafe.Add(a, uint32(dX)+12))
	bD = m.Env.X_PyDict_GetItem_KnownHash(m, oB, dX, oC)
	a = m.M
	if bD == jj {
		goto cV
	}
	jl = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < jl {
		S = bD
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = jl + 1
	S = bD
a5:
	oG = *(*int32)(unsafe.Add(a, uint32(S)+4))
	oH = m.G28
	if oG == oH {
		goto cW
	}
	aH = S
	cE = -2147483647
	cF = 0
	cG = a8
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cF
	oI = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = oJ
	js = 0
	bF = Fn345(m, aH, cG, cE, js)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cH == js {
		goto aa
	}
	jt = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < jt {
		goto aa
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = ju
	if ju != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	jv = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < jv {
		goto a6
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = jw
	if jw != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a6:
	if bF == 0 {
		goto h
	}
	jx = 0
	Fn394(m, bF, jx, jx, aV)
	a = m.M
	jy = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < jy {
		goto h
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = jz
	if jz != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
h:
	bG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = jA
	cI = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cI == jA {
		goto ab
	}
	jB = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < jB {
		goto ab
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = jC
	if jC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
ab:
	jD = *(*int32)(unsafe.Add(a, uint32(bG)+92))
	T = *(*int32)(unsafe.Add(a, uint32(jD)))
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(jD))) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d0
	if T == d0 {
		goto cX
	}
	oK = m.G5
	if T != oK {
		goto cY
	}
cX:
	jE = 0
	if T == jE {
		goto ac
	}
	jF = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jF {
		goto ac
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jG
	if jG != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ac:
	jJ = 0
	jK = jE
	bI = jJ
	bJ = jJ
cZ:
	Fn531(m, bG, b+124, b+120, b+116)
	a = m.M
	jL = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < jL {
		goto a7
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = jM
	if jM != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
a7:
	jN = *(*int32)(unsafe.Add(a, uint32(bG)+92))
	cJ = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jK
	if cJ == 0 {
		goto ad
	}
	jO = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < jO {
		goto ad
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = jP
	if jP != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
ad:
	if bI == 0 {
		goto ae
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < jQ {
		goto ae
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = jR
	if jR != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
ae:
	if bJ == 0 {
		goto af
	}
	jS = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < jS {
		goto af
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = jT
	if jT != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
af:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cL == 0 {
		goto a8
	}
	oL = *(*int32)(unsafe.Add(a, uint32(cL)+20))
	if oL == aX {
		goto a8
	}
	oM = m.Env.PyException_SetTraceback(m, cL, aX)
	a = m.M
a8:
	cM = *(*int32)(unsafe.Add(a, uint32(bG)+88))
	*(*int32)(unsafe.Add(a, uint32(bG)+88)) = cL
	if cM == 0 {
		goto ag
	}
	jU = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < jU {
		goto ag
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = jV
	if jV != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
ag:
	if cK == 0 {
		goto ah
	}
	jW = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < jW {
		goto ah
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = jX
	if jX != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
ah:
	if aX == 0 {
		goto ai
	}
	jY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < jY {
		goto ai
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = jZ
	if jZ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ai:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d3
	ar = 1024
j:
	j0 = *(*int32)(unsafe.Add(a, uint32(aU)))
	cN = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = aT
	if cN == 0 {
		goto aj
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < j1 {
		goto aj
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = j2
	if j2 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
aj:
	if P == 0 {
		goto ak
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < j3 {
		goto ak
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = j4
	if j4 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ak:
	bK = 0
	if Q == bK {
		q = bK
		r = ar
		goto a
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < j5 {
		q = bK
		r = ar
		goto a
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = j6
	if j6 != 0 {
		q = bK
		r = ar
		goto a
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	q = bK
	r = ar
	goto a
i:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if cA == 0 {
		R = ao
		aU = ap
		goto e
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < iZ {
		R = ao
		aU = ap
		goto e
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = i0
	if i0 != 0 {
		R = ao
		aU = ap
		goto e
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
	R = ao
	aU = ap
	goto e
a9:
	iU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iU {
		goto ba
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = iV
	if iV != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ba:
	iW = aD + 92
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	on = Fn513(m)
	a = m.M
	if on != 0 {
		R = aF
		aU = iW
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iT
	iX = m.G1
	if aF != 0 {
		goto c0
	}
	iY = 21592
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iX + iY
	oo = m.G35
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	oq = m.Env.PyErr_Format(m, op, iX+44210, b+32)
	a = m.M
	ao = aF
	ap = iW
	goto i
cQ:
	bB = 0
	d4 = iD
	d5 = bB
	d6 = 1032
	d7 = E
	d8 = is
	d9 = bB
	ea = bB
	eb = bB
	ec = bB
	goto a1
c2:
	iR = iQ
	iS = 1034
	goto cS
cr:
	f3 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 1073741823 < f3 {
		goto bb
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(l7))) = f4
	if f4 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, l7)
	a = m.M
bb:
	l = m.Env.PyDict_New(m)
	a = m.M
	if l != 0 {
		goto c3
	}
	f5 = 0
	hC = f5
	hD = f5
c4:
	bu = 0
	U = d
	V = y
	w = hC
	x = hD
	W = bu
	X = 1036
	Y = e
	Z = B
	aa = C
	ab = f
	ac = bu
	ad = bu
	ae = bu
	af = bu
	ag = D
	ah = z
	goto c
cs:
	fM = m.Env.PyErr_Occurred(m)
	a = m.M
	if fM == 0 {
		goto c5
	}
	md = m.G17
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	mf = m.Env.PyErr_GivenExceptionMatches(m, fM, me)
	a = m.M
	if mf == 0 {
		goto a3
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c5:
	fN = Fn362(m, di)
	a = m.M
	if fN == 0 {
		goto a3
	}
	I = fN
	goto aQ
ct:
	b4 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b4
	dj = *(*int32)(unsafe.Add(a, uint32(I)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < fO {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = fO + 1
c6:
	fP = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < fP {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = fP + 1
c7:
	fQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fQ {
		goto bc
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fR
	if fR != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bc:
	fS = b4
	bb = dj
	fT = 2
	fU = b + 96
	goto cu
cv:
	f1 = 0
	f2 = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	if f1 <= f2 {
		hE = f2
		goto cw
	}
	j7 = 0
	j8 = f0
	j9 = f1
	goto a2
c3:
	f6 = 0
	mn = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[14])))
	mp = m.Env.PyDict_SetItem(m, l, mo, D)
	a = m.M
	if mp < f6 {
		hB = f6
		goto bd
	}
	f7 = 0
	mq = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[15])))
	ms = m.Env.PyDict_SetItem(m, l, mr, l3)
	a = m.M
	if ms < f7 {
		hB = f7
		goto bd
	}
	mt = m.G23
	if l4 == mt {
		goto be
	}
	mu = m.G24
	if l4 == mu {
		goto be
	}
	mv = m.G5
	if l4 != mv {
		goto c8
	}
be:
	mw = m.G23
	ga = base.B2i32(l4 == mw)
c9:
	if ga == 0 {
		goto k
	}
	mx = m.G1
	b6 = Fn517(m, mx+861068, l, l4)
	a = m.M
	if b6 != 0 {
		goto da
	}
	gb = 0
	br = gb
	bs = gb
	bt = 1038
l:
	cs = 0
	U = d
	V = y
	w = br
	x = bs
	W = l
	X = bt
	Y = e
	Z = B
	aa = C
	ab = f
	ac = cs
	ad = cs
	ae = cs
	af = cs
	ag = D
	ah = z
	goto c
bd:
	hC = hB
	hD = l
	goto c4
c8:
	f8 = 0
	f9 = m.Env.PyObject_IsTrue(m, l4)
	a = m.M
	if f8 <= f9 {
		ga = f9
		goto c9
	}
	br = f8
	bs = 0
	bt = 1037
	goto l
k:
	my = m.G1
	b7 = Fn517(m, my+861068, l, z)
	a = m.M
	if b7 != 0 {
		goto db
	}
	ge = 0
	br = ge
	bs = ge
	bt = 1039
	goto l
da:
	gc = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < gc {
		goto k
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = gd
	if gd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	goto k
db:
	gf = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < gf {
		goto bf
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = gg
	if gg != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
bf:
	mz = m.G23
	if l1 == mz {
		goto bg
	}
	mA = m.G24
	if l1 == mA {
		goto bg
	}
	mB = m.G5
	if l1 != mB {
		goto dc
	}
bg:
	mC = m.G23
	gj = base.B2i32(l1 == mC)
dd:
	if gj == 0 {
		goto al
	}
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b8
	mD = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[16])))
	K = Fn344(m, mE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = K
	b9 = 1041
	if K == b8 {
		aP = b8
		aQ = b9
		goto f
	}
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[17])))
	aK = Fn344(m, mG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aK
	if aK == 0 {
		aP = b8
		aQ = b9
		goto f
	}
	mH = *(*int32)(unsafe.Add(a, uint32(K)+4))
	mI = m.G28
	if mH == mI {
		goto de
	}
	bc = 0
	ca = -2147483646
	ax = K
	cb = a8
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	gp = 0
	aN = Fn345(m, ax, cb, ca, gp)
	a = m.M
	Fn325(m, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gq {
		goto bh
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gr
	if gr != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bh:
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gt {
		goto bi
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gu
	if gu != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bi:
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gv
	if aN == gv {
		aP = gs
		aQ = b9
		goto f
	}
	gw = 0
	mJ = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[18])))
	mL = m.Env.PyDict_SetItem(m, l, mK, aN)
	a = m.M
	if mL < gw {
		br = gw
		bs = aN
		bt = b9
		goto l
	}
	gx = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gx {
		goto al
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gy
	if gy != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
al:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dm
	mM = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[19])))
	L = Fn344(m, mN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = L
	gz = 1042
	if L == dm {
		aP = dm
		aQ = gz
		goto f
	}
	mO = *(*int32)(unsafe.Add(a, uint32(L)+4))
	mP = m.G28
	if mO == mP {
		goto df
	}
	ay = L
	be = 0
	cc = -2147483647
	cd = a8
an:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = be
	gE = 0
	az = Fn345(m, ay, cd, cc, gE)
	a = m.M
	Fn325(m, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gF {
		goto bj
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gG
	if gG != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bj:
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dp
	if az == dp {
		aP = dp
		aQ = gz
		goto f
	}
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dq
	mQ = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[20])))
	N = Fn344(m, mR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = N
	if N == dq {
		hA = dq
		goto bk
	}
	mS = *(*int32)(unsafe.Add(a, uint32(N)+4))
	mT = m.G28
	if mS == mT {
		goto dg
	}
	gL = -2147483646
	bf = N
	dr = 0
	gM = fE
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dr
	mU = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aj
	if aj == 0 {
		goto di
	}
	gN = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gN {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = gN + 1
dj:
	c = m.Env.PyObject_Vectorcall(m, bf, gM, gL, aj)
	a = m.M
	Fn325(m, dr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	gO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gO {
		goto bl
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gP
	if gP != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	gQ = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gQ {
		goto bm
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gR
	if gR != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	if c != 0 {
		goto dk
	}
di:
	gS = 0
	al = gS
	am = gS
d:
	dD = 0
	U = d
	V = y
	w = al
	x = am
	W = l
	X = 1043
	Y = e
	Z = B
	aa = C
	ab = f
	ac = dD
	ad = dD
	ae = dD
	af = az
	ag = D
	ah = z
	goto c
f:
	br = aP
	bs = 0
	bt = aQ
	goto l
dc:
	gh = 0
	gi = m.Env.PyObject_IsTrue(m, l1)
	a = m.M
	if gh <= gi {
		gj = gi
		goto dd
	}
	aP = gh
	aQ = 1040
	goto f
de:
	aL = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(K)+8))
	gk = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gk {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = gk + 1
dl:
	gl = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gl {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = gl + 1
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aM
	dk = 3
	dl = b + 96
	gm = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gm {
		bc = aL
		ca = dk
		ax = aM
		cb = dl
		goto am
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gn
	if gn != 0 {
		bc = aL
		ca = dk
		ax = aM
		cb = dl
		goto am
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	bc = aL
	ca = dk
	ax = aM
	cb = dl
	goto am
df:
	aO = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(L)+12))
	gA = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gA {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = gA + 1
dn:
	gB = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gB {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = gB + 1
do:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aO
	dn = 2
	do = b + 96
	gC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gC {
		ay = aO
		be = bd
		cc = dn
		cd = do
		goto an
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gD
	if gD != 0 {
		ay = aO
		be = bd
		cc = dn
		cd = do
		goto an
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	ay = aO
	be = bd
	cc = dn
	cd = do
	goto an
bk:
	al = hA
	am = 0
	goto d
dg:
	ce = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(N)+8))
	gH = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < gH {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = gH + 1
dp:
	gI = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < gI {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = gI + 1
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cf
	gJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gJ {
		goto bn
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gK
	if gK != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bn:
	gL = 3
	bf = cf
	dr = ce
	gM = b + 96
	goto dh
dk:
	gT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mV = m.G29
	if gT == mV {
		goto dr
	}
	mW = m.G12
	if gT != mW {
		goto ds
	}
	gU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gU != 3 {
		bg = gU
		goto bo
	}
	gV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(gV)))
	gW = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < gW {
		ds = gV
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = gW + 1
	mX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ds = mX
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < gX {
		gY = ds
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = gX + 1
	mY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gY = mY
du:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(gY)+8))
	gZ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < gZ {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = gZ + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ci
	bk = ci
	bl = ch
	bm = cg
bp:
	g6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g6 {
		i = bk
		ak = bl
		g = bm
		goto m
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g7
	if g7 == 0 {
		hd = c
		he = bk
		hf = bl
		hg = bm
		goto bq
	}
	i = bk
	ak = bl
	g = bm
m:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bq
	if az == d {
		goto br
	}
	nc = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[22])))
	ne = m.Env.PyObject_SetItem(m, ak, nd, d)
	a = m.M
	if 0 <= ne {
		goto br
	}
	dy = bq
	dz = 1045
	dA = i
bs:
	U = d
	V = y
	w = dy
	x = 0
	W = l
	X = dz
	Y = e
	Z = B
	aa = C
	ab = f
	ac = dA
	ad = ak
	ae = g
	af = az
	ag = D
	ah = z
	goto c
ao:
	hx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hx {
		goto bt
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hy
	if hy != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bt:
	hz = 0
	nq = Fn513(m)
	a = m.M
	if nq != 0 {
		hA = hz
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dC
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dB
	nr = m.G1
	ns = m.G35
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	nu = m.Env.PyErr_Format(m, nt, nr+44210, b+80)
	a = m.M
	al = hz
	am = 0
	goto d
bq:
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
	i = he
	ak = hf
	g = hg
	goto m
ds:
	n = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if n != 0 {
		goto dw
	}
	al = 0
	am = c
	goto d
dx:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bh
	g3 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < g3 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = g3 + 1
dy:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bi
	g4 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < g4 {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = g4 + 1
dz:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bj
	g5 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < g5 {
		bk = bj
		bl = bi
		bm = bh
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = g5 + 1
	bk = bj
	bl = bi
	bm = bh
	goto bp
bo:
	if bg < 4 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 3
	mZ = m.G1
	m0 = m.G35
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	m2 = m.Env.PyErr_Format(m, m1, mZ+102482, b+48)
	a = m.M
	al = 0
	am = c
	goto d
dr:
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g0 == 3 {
		goto dx
	}
	bg = g0
	goto bo
dA:
	dt = 0
	if bg < dt {
		al = dt
		am = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bg
	g1 = m.G1
	if bg == 1 {
		goto dB
	}
	g2 = 21592
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g1 + g2
	m3 = m.G35
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	m5 = m.Env.PyErr_Format(m, m4, g1+44210, b+64)
	a = m.M
	al = dt
	am = c
	goto d
dB:
	g2 = 102944
	goto dC
dw:
	g8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g8 {
		goto bu
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g9
	if g9 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bu:
	m6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(m6)+112))
	bn = m.T0[cj].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bn
	m7 = m.G1
	if bn == 0 {
		dB = m7 + 21592
		dC = 0
		goto ao
	}
	bo = m.T0[cj].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bo
	m8 = m.G1
	if bo == 0 {
		dB = m8 + 102944
		dC = 1
		goto ao
	}
	bp = m.T0[cj].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bp
	m9 = m.G1
	if bp == 0 {
		dB = m9 + 21592
		dC = 2
		goto ao
	}
	ha = 0
	na = m.T0[cj].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	nb = Fn514(m, na, 3)
	a = m.M
	if nb < ha {
		al = n
		am = ha
		goto d
	}
	hb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hb {
		i = bp
		ak = bo
		g = bn
		goto m
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hc
	if hc != 0 {
		i = bp
		ak = bo
		g = bn
		goto m
	}
	hd = n
	he = bp
	hf = bo
	hg = bn
	goto bq
br:
	nf = m.G1
	ck = Fn517(m, nf+861068, l, ak)
	a = m.M
	if ck == 0 {
		dy = bq
		dz = 1046
		dA = i
		goto bs
	}
	hh = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < hh {
		goto bv
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = hi
	if hi != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	hj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hj {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = hj + 1
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g
	ng = m.G5
	if i != ng {
		goto dE
	}
	nh = m.G1
	ni = m.G15
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	m.Env.PyErr_SetString(m, nj, nh+55479)
	a = m.M
	nk = m.G5
	cq = 0
	cr = nk
ap:
	dy = cq
	dz = 1047
	dA = cr
	goto bs
dE:
	nl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	nm = m.G9
	if nl != nm {
		goto dF
	}
	hk = m.Env.PyDict_Copy(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = hk
	if hk == 0 {
		cq = 0
		cr = i
		goto ap
	}
dG:
	no = *(*int32)(unsafe.Add(a, uint32(g)+4))
	np = m.G28
	if no != np {
		cm = -2147483645
		cn = fE
		goto aq
	}
	du = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(g)+8))
	hm = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < hm {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = hm + 1
dH:
	hn = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < hn {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = hn + 1
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dv
	dw = 4
	dx = b + 96
	ho = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ho {
		cm = dw
		cn = dx
		goto aq
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hp
	if hp != 0 {
		cm = dw
		cn = dx
		goto aq
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	cm = dw
	cn = dx
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l0
	hq = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hq
	co = *(*int32)(unsafe.Add(a, uint32(b)+148))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+128))
	hr = Fn345(m, co, cn, cm, cp)
	a = m.M
	Fn325(m, hq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	hs = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < hs {
		goto bw
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = ht
	if ht != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	hu = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < hu {
		goto bx
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = hv
	if hv != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
bx:
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hw
	if hr != 0 {
		cZ = d
		c0 = y
		ku = hr
		bL = l
		bM = e
		bN = B
		bO = C
		bP = f
		bQ = i
		bR = ak
		bS = g
		bT = az
		bU = D
		bV = z
		goto bR
	}
	cq = hw
	cr = i
	goto ap
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cl
	nn = m.G9
	hl = Fn345(m, nn, b+100, -2147483647, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = hl
	if hl == cl {
		cq = cl
		cr = i
		goto ap
	}
	goto dG
cy:
	hJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hJ == 0 {
		goto by
	}
	nx = m.G17
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	nz = m.Env.PyErr_GivenExceptionMatches(m, hJ, ny)
	a = m.M
	if nz != 0 {
		goto dJ
	}
	hK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hK
	q = hK
	r = 1019
	goto a
by:
	dF = Fn362(m, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dF
	if dF != 0 {
		aA = dF
		goto cA
	}
	q = aJ
	r = 1019
	goto a
dJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto by
cB:
	nD = m.Env.PyObject_GetAttr(m, aA, hL)
	a = m.M
	O = nD
	goto cC
cD:
	nF = m.G25
	if dG != nF {
		goto dK
	}
	nG = m.G25
	nH = *(*int32)(unsafe.Add(a, uint32(nG)+44))
	nI = m.T0[nH].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	bw = nI
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bw
	if bw == 0 {
		q = aJ
		r = ct
		goto a
	}
	aB = bw
	goto cF
dK:
	nJ = m.G22
	if dG == nJ {
		nK = m.G22
		nL = *(*int32)(unsafe.Add(a, uint32(nK)+44))
		nM = m.T0[nL].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		bw = nM
		goto bz
	}
	nN = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[23])))
	nP = m.Env.PyObject_Format(m, k, nO)
	a = m.M
	bw = nP
	goto bz
cG:
	aS = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(O)+12))
	hU = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hU {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = hU + 1
dL:
	hV = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hV {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = hV + 1
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aS
	dH = 3
	dI = b + 96
	hW = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hW {
		an = bx
		aC = aS
		cu = dH
		cv = dI
		goto M
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hX
	if hX != 0 {
		an = bx
		aC = aS
		cu = dH
		cv = dI
		goto M
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	an = bx
	aC = aS
	cu = dH
	cv = dI
	goto M
cH:
	iF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	if 1073741823 < iG {
		goto dN
	}
	oi = m.G5
	*(*int32)(unsafe.Add(a, uint32(oi))) = iG + 1
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = h
	iH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iH {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = iH + 1
dO:
	if e == 0 {
		goto ar
	}
	iI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iI {
		goto ar
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = iJ
	if iJ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ar:
	iK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = iK
	oj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if f == iK {
		goto as
	}
	iL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < iL {
		goto as
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = iM
	if iM != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
as:
	iN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = iN
	ok = m.G5
	iO = iN
	cy = ok
	cz = oj
	goto cR
cK:
	h8 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < h8 {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = h8 + 1
dP:
	dM = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < h9 {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = h9 + 1
dQ:
	n2 = m.Env.PyException_GetTraceback(m, aE)
	a = m.M
	P = dM
	aT = aE
	Q = n2
	goto cL
dR:
	R = 0
	aU = aD + 92
	goto e
dS:
	ao = aF
	ap = aD + 92
	goto i
cN:
	p = m.Env.PyObject_GetIter(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = p
	if p == 0 {
		goto dR
	}
	od = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(od)+112))
	aF = m.T0[dR].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aF
	if aF != 0 {
		goto dT
	}
	iT = 0
	goto a9
dU:
	bA = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bA
	ik = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ik {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = ik + 1
dV:
	dQ = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dQ
	il = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < il {
		E = bA
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = il + 1
	E = bA
	goto O
aZ:
	dO = aD + 92
	if bz < 3 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	n6 = m.G1
	n7 = m.G35
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	n9 = m.Env.PyErr_Format(m, n8, n6+102482, b)
	a = m.M
	ao = 0
	ap = dO
	goto i
cM:
	ih = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ih == 2 {
		goto dU
	}
	bz = ih
	goto aZ
dW:
	dP = 0
	if bz < dP {
		ao = dP
		ap = dO
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bz
	ii = m.G1
	if bz == 1 {
		goto dX
	}
	ij = 21592
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ii + ij
	oa = m.G35
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	oc = m.Env.PyErr_Format(m, ob, ii+44210, b+16)
	a = m.M
	ao = dP
	ap = dO
	goto i
dX:
	ij = 102944
	goto dY
dT:
	im = m.T0[dR].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = im
	if im == 0 {
		iT = 1
		goto a9
	}
	oe = m.T0[dR].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	of = Fn514(m, oe, 2)
	a = m.M
	if of < 0 {
		goto dS
	}
	in = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < in {
		goto bA
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = io
	if io != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	E = aF
	goto O
a0:
	iQ = 0
	om = m.Env.PyDict_SetItem(m, z, k, cz)
	a = m.M
	if iQ <= om {
		e = cy
		B = h
		C = k
		f = cz
		goto cq
	}
	goto c2
c0:
	iY = 102944
	goto c1
cT:
	ou = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	ov = *(*int32)(unsafe.Add(a, uint32(ou)+84))
	if -1 < ov {
		goto n
	}
	if -1 < jc {
		goto n
	}
	ow = *(*int32)(unsafe.Add(a, uint32(aG)+84))
	if ow&1073741824 == 0 {
		goto n
	}
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+87)))
	if ox&64 == 0 {
		goto n
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aG)+172))
	if dT == 0 {
		goto dZ
	}
	jd = *(*int32)(unsafe.Add(a, uint32(dT)+8))
	if jd < 1 {
		ar = cD
		goto j
	}
	dU = dT + 16
	je = jd
d0:
	oy = *(*int32)(unsafe.Add(a, uint32(dU)))
	if oy == aq {
		goto Y
	}
	jf = je + -1
	if jf == 0 {
		ar = cD
		goto j
	}
	dU = dU + 4
	je = jf
	goto d0
n:
	oA = m.Env.PyErr_GivenExceptionMatches(m, aG, aq)
	a = m.M
	dW = oA
	goto a4
dZ:
	dV = aG
d1:
	if dV == 0 {
		goto d2
	}
	jg = *(*int32)(unsafe.Add(a, uint32(dV)+128))
	if jg != aq {
		dV = jg
		goto d1
	}
	goto Y
d2:
	oz = m.G20
	dW = base.B2i32(aq == oz)
	goto a4
cV:
	jm = m.Env.PyErr_Occurred(m)
	a = m.M
	if jm == 0 {
		goto d3
	}
	oD = m.G17
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	oF = m.Env.PyErr_GivenExceptionMatches(m, jm, oE)
	a = m.M
	if oF == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d3:
	jn = Fn362(m, dX)
	a = m.M
	if jn == 0 {
		goto h
	}
	S = jn
	goto a5
cW:
	aW = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aW
	bE = *(*int32)(unsafe.Add(a, uint32(S)+8))
	jo = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < jo {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = jo + 1
d4:
	jp = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < jp {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = jp + 1
d5:
	dY = 2
	dZ = b + 96
	jq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jq {
		aH = bE
		cE = dY
		cF = aW
		cG = dZ
		goto Z
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = jr
	if jr != 0 {
		aH = bE
		cE = dY
		cF = aW
		cG = dZ
		goto Z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	aH = bE
	cE = dY
	cF = aW
	cG = dZ
	goto Z
cY:
	d1 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	jH = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < jH {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = jH + 1
d6:
	bH = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if bH != 0 {
		goto d7
	}
	d2 = 0
bB:
	jK = T
	bI = d1
	bJ = d2
	goto cZ
d7:
	jI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < jI {
		d2 = bH
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = jI + 1
	d2 = bH
	goto bB
}
func Fn2075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eI, mi, b, eJ, b2, eK, c6, eL, c7, eM, c8, eN, c9, mj, mk, da int32
	var eO, db, eP, dc, eQ, b3, ml, mm, mn, dd, mo, mp, eR, eS, de, df int32
	var mq, dg, dh, aU, aV, mr, ms, mt, mu, eT, aW, b4, mv, di, b5, mw int32
	var mx, my, eU, mz, aX, r, bh, bi, dj, mA, mB, mC, eV, aC, aD, aE int32
	var mD, Z, bj, mE, dk, dl, dm, eW, dn, eX, eY, eZ, e0, mF, b6, b7 int32
	var b8, b9, e1, f, e, c, e2, e3, e4, e5, mG, e6, mH, aY, e7, e8 int32
	var e9, fa, fb, fc, mI, mJ, aF, do, mK, fd, dp, ca, fe, h, ff, fg int32
	var fh, fi, mL, mM, dq, bk, fj, fk, dr, ds, fl, fm, au, cb, cc, cd int32
	var fn, av, fo, fp, fq, fr, ce, mN, fs, mO, ft, mP, mQ, P, dt, fu int32
	var fv, fw, cf, mR, mS, g, fx, du, fy, fz, fA, fB, i, N, mT, fC int32
	var mU, fD, fE, mV, dv, mW, bl, fF, fG, mX, mY, mZ, m0, m1, fH, ap int32
	var m2, m3, aZ, bm, fI, fJ, dw, dx, fK, fL, cg, aG, ch, ci, m4, m5 int32
	var m6, fM, m7, cj, fN, fO, ck, fP, fQ, aq, m8, cl, fR, m9, na, fS int32
	var fT, nb, cm, nc, fU, nd, cn, aa, dy, fV, fW, fX, ne, d, co, t int32
	var nf, ng, fY, a0, nh, dz, fZ, dA, f0, dB, f1, ni, cp, dC, dD, f2 int32
	var nj, nk, nl, bn, f3, f4, nm, nn, no, f5, np, f6, f7, f8, a1, nq int32
	var f9, nr, ga, ns, nt, Q, gb, nu, gc, nv, nw, nx, ny, nz, aw, gd int32
	var ge, ab, a2, nA, nB, nC, gf, gg, R, gh, gi, gj, dE, a3, dF, dG int32
	var ac, ai, aj, ax, nD, nE, nF, O, gk, gl, gm, K, gn, gp, nG, gq int32
	var nH, gr, nI, nJ, s, a4, gs, gt, dH, gu, cq, gv, gw, gx, gy, nK int32
	var dI, nL, bo, gz, gA, nM, nN, nO, gB, ar, nP, nQ, cr, dJ, gC, gD int32
	var gE, gF, bp, gG, gH, gI, gJ, nR, cs, gK, gL, gM, gN, ct, as, nS int32
	var nT, nU, nV, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, nW, dK, nX int32
	var bq, gY, gZ, nY, nZ, n0, g0, dL, g1, g2, ay, n1, n2, cu, dM, g3 int32
	var g4, g5, g6, br, g7, a5, g8, g9, ak, ha, hb, hc, hd, dN, n3, n4 int32
	var n5, n6, he, hf, hg, hh, hi, hj, hk, dO, hl, hm, ad, a6, n7, hn int32
	var n8, ho, n9, oa, ae, ob, oc, od, oe, hp, hq, hr, hs, ht, af, of int32
	var hu, og, hv, oh, oi, aH, hw, oj, ok, ol, dP, hx, hy, hz, hA, hB int32
	var hC, hD, om, hE, on, hF, oo, op, al, dQ, ag, hG, oq, hH, or, hI int32
	var os, ot, aI, hJ, ou, ov, ow, hK, hL, hM, hN, ox, oy, oz, oA, oB int32
	var hO, dR, oC, oD, oE, oF, oG, oH, hP, hQ, oI, oJ, dS, bs, hR, hS int32
	var dT, dU, hT, hU, aJ, cv, cw, oK, oL, cx, hV, hW, hX, hY, hZ, h0 int32
	var h1, h2, h3, h4, oM, h5, cy, dV, h6, h7, S, T, U, V, W, cz int32
	var oN, h8, oO, h9, oP, oQ, aK, ia, dW, oR, ib, oS, ic, oT, oU, aL int32
	var id, ie, ig, ih, dX, oV, ii, ij, ik, il, oW, im, oX, in, oY, oZ int32
	var cA, io, dY, aM, o0, dZ, ip, o1, o2, iq, ir, o3, is, o4, it, o5 int32
	var o6, cB, iu, cC, bt, o7, d0, iv, o8, o9, iw, am, d1, ix, az, iy int32
	var iz, pa, pb, iA, iB, a7, cD, bu, pc, iC, d2, X, aN, pd, pe, iD int32
	var bv, pf, d3, iE, d4, iF, d5, iG, d6, iH, iI, pg, ph, pi, d7, iJ int32
	var iK, iL, cE, pj, iM, iN, iO, iP, pk, d8, iQ, pl, pm, pn, iR, po int32
	var iS, pp, pq, cF, bw, cG, iT, an, iU, pr, ps, bx, iV, iW, d9, iX int32
	var iY, pt, aO, iZ, pu, pv, pw, i0, i1, i2, i3, i4, i5, cH, i6, px int32
	var ea, i7, i8, i9, ja, by, jb, jc, jd, cI, je, jf, a8, ao, jg, jh int32
	var py, ji, pz, jj, pA, pB, cJ, jk, pC, jl, pD, jm, pE, pF, cK, at int32
	var jn, bz, pG, eb, pH, ec, jo, jp, cL, jq, jr, bA, bB, js, jt, a9 int32
	var ju, ba, jv, jw, jx, jy, jz, pI, pJ, bC, bD, jA, jB, ed, ee, jC int32
	var jD, bb, cM, aA, cN, pK, pL, aP, jE, pM, jF, jG, jH, jI, jJ, jK int32
	var jL, ef, jM, jN, jO, eg, bc, bd, be, bf, bg, jP, eh, ei, ej, cO int32
	var cP, cQ, bE, ek, el, em, en, eo, ep, eq, jQ, cR, cS, cT, cU, cV int32
	var jR, jS, jT, jU, jV, jW, jX, er, es, et, eu, ev, bF, bG, bH, jY int32
	var jZ, j0, j1, j2, j3, j4, ew, ex, ey, ez, eA, eB, eC, eD, j5, j6 int32
	var j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km int32
	var kn, ko, kp, kq, kr, bI, ks, kt, ku, kv, kw, kx, ky, aQ, j, kz int32
	var kA, kB, pN, kC, pO, kD, pP, pQ, aR, eE, pR, kE, pS, kF, pT, pU int32
	var aS, kG, kH, kI, kJ, kK, kL, kM, pV, kN, pW, kO, pX, pY, aT, kP int32
	var pZ, kQ, kR, kS, kT, kU, ah, kV, eF, eG, eH, bJ, kW, kX, kY, kZ int32
	var k0, k1, k2, k3, aB, k4, cW, k5, k6, k7, k8, k9, Y, la, lb, lc int32
	var ld, le, lf, L, u, k, l, n, v, w, x, o, p, q, y, z int32
	var A, B, C, D, E, F, G, H, I, J, cX, lg, lh, li, lj, lk int32
	var ll, lm, ln, cY, lo, lp, lq, lr, ls, lt, lu, lv, lw, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, lx, ly, lz int32
	var lA, lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP int32
	var lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l4, cZ, l5, l6, c0, l7 int32
	var l8, c1, l9, ma, b0, c2, p0, p1, p2, c3, mb, mc, c4, md, me, c5 int32
	var mf, mg, mh, b1 int32
	var p3, p4 int64
	_, _, _ = mn, nx, p2
	eI = 0
	mi = m.G0
	b = mi - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	eJ = m.G1
	p3 = *(*int64)(unsafe.Add(a, uint32(eJ)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(eJ)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p4
	if l3 == eI {
		goto as
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b2 < 0 {
		goto e
	}
	if b2 == 0 {
		goto as
	}
	eK = l1 + l2<<2
	switch l2 {
	case 0:
		goto bz
	case 1:
		goto at
	case 2:
		goto au
	case 3:
		goto bA
	default:
	}
bB:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3
	b3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b3 + 54265
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b3 + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b3 + 21592
	ml = m.G15
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	mn = m.Env.PyErr_Format(m, mm, b3+102398, b+16)
	a = m.M
f:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if c4 == 0 {
		goto p
	}
	md = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < md {
		goto p
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = me
	if me != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
p:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if c5 == 0 {
		goto q
	}
	mf = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < mf {
		goto q
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = mg
	if mg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
q:
	mh = m.G1
	Fn1902(m, mh+54247, 236, mh+1577)
	a = m.M
	b1 = 0
g:
	m.G0 = b + 144
	return b1
e:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if c3 == 0 {
		goto f
	}
	mb = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < mb {
		goto f
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = mc
	if mc != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	c2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c2 + 54265
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c2 + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c2 + 21592
	p0 = m.G15
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	p2 = m.Env.PyErr_Format(m, p1, c2+102398, b+48)
	a = m.M
	goto e
bC:
	b0 = aV + 2
	goto c
bD:
	b0 = aV + 3
	goto c
bE:
	b0 = l2 + df
	goto c
h:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+88))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	mv = *(*int32)(unsafe.Add(a, uint32(b)+80))
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = di
	b5 = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mw
	mx = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mx
	my = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = my
	eU = 242
	mz = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[29])))
	aX = Fn1890(m, mz, b+96, 3)
	a = m.M
	if aX != 0 {
		goto bF
	}
	r = 0
	u = r
	k = r
	l = r
	n = di
	v = r
	w = r
	x = eU
	o = r
	p = r
	q = r
	y = r
	z = r
	A = r
	B = r
	C = r
	D = r
	E = r
	F = r
	G = r
	H = r
	I = r
	J = r
a:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cX == 0 {
		goto r
	}
	lg = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < lg {
		goto r
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = lh
	if lh != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
r:
	if l == 0 {
		goto s
	}
	li = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < li {
		goto s
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = lj
	if lj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	if q == 0 {
		goto t
	}
	lk = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < lk {
		goto t
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ll
	if ll != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if k == 0 {
		goto u
	}
	lm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < lm {
		goto u
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ln
	if ln != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cY == 0 {
		goto v
	}
	lo = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < lo {
		goto v
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = lp
	if lp != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
v:
	if p == 0 {
		goto w
	}
	lq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < lq {
		goto w
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = lr
	if lr != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	if o == 0 {
		goto x
	}
	ls = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ls {
		goto x
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = lt
	if lt != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	if n == 0 {
		goto y
	}
	lu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < lu {
		goto y
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = lv
	if lv != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	lw = m.G1
	Fn1902(m, lw+54247, x, lw+1577)
	a = m.M
	bK = 0
	bL = u
	bM = v
	bN = w
	bO = y
	bP = z
	bQ = A
	bR = B
	bS = C
	bT = D
	bU = E
	bV = F
	bW = G
	bX = H
	bY = I
	bZ = J
bG:
	if bZ == 0 {
		goto z
	}
	lx = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < lx {
		goto z
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ly
	if ly != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
z:
	if bN == 0 {
		goto A
	}
	lz = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < lz {
		goto A
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = lA
	if lA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
A:
	if bM == 0 {
		goto B
	}
	lB = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < lB {
		goto B
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = lC
	if lC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
B:
	if bY == 0 {
		goto C
	}
	lD = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < lD {
		goto C
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = lE
	if lE != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
C:
	if bX == 0 {
		goto D
	}
	lF = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < lF {
		goto D
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = lG
	if lG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
D:
	if bW == 0 {
		goto E
	}
	lH = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < lH {
		goto E
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = lI
	if lI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
E:
	if bV == 0 {
		goto F
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < lJ {
		goto F
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = lK
	if lK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
F:
	if bL == 0 {
		goto G
	}
	lL = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < lL {
		goto G
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = lM
	if lM != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
G:
	if bU == 0 {
		goto H
	}
	lN = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < lN {
		goto H
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = lO
	if lO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
H:
	if bT == 0 {
		goto I
	}
	lP = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < lP {
		goto I
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = lQ
	if lQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
I:
	if bS == 0 {
		goto J
	}
	lR = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < lR {
		goto J
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = lS
	if lS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
J:
	if bR == 0 {
		goto K
	}
	lT = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < lT {
		goto K
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = lU
	if lU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
K:
	if bQ == 0 {
		goto L
	}
	lV = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < lV {
		goto L
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = lW
	if lW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
L:
	if bP == 0 {
		goto M
	}
	lX = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < lX {
		goto M
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = lY
	if lY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
M:
	if bO == 0 {
		goto N
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < lZ {
		goto N
	}
	l4 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = l4
	if l4 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
N:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cZ == 0 {
		goto O
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < l5 {
		goto O
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = l6
	if l6 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
O:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if c0 == 0 {
		goto P
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < l7 {
		goto P
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = l8
	if l8 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
P:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if c1 == 0 {
		b1 = bK
		goto g
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < l9 {
		b1 = bK
		goto g
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = ma
	if ma != 0 {
		b1 = bK
		goto g
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
	b1 = bK
	goto g
av:
	eR = 3
	eS = l2 & eR
	if eS == eR {
		dh = l2
		goto bH
	}
	de = b + 80 + l2<<2
	df = 0
bI:
	mq = *(*int32)(unsafe.Add(a, uint32(de)))
	if mq == 0 {
		goto bE
	}
	dg = df + 1
	if eS^dg != 3 {
		de = de + 4
		df = dg
		goto bI
	}
	dh = l2 + dg
bH:
	if uint32(l2) < 3 {
		goto h
	}
	aU = b + 80 + dh<<2
	aV = dh
bJ:
	mr = *(*int32)(unsafe.Add(a, uint32(aU)))
	if mr == 0 {
		b0 = aV
		goto c
	}
	ms = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	if ms != 0 {
		goto bK
	}
	b0 = aV + 1
	goto c
bz:
	dd = 0
	mo = m.G1
	mp = Fn2040(m, l3, eK, b+96, dd, b+80, l2, b2, mo+54265, dd)
	a = m.M
	if mp < dd {
		goto e
	}
	goto av
as:
	if l2 != 3 {
		goto bB
	}
	da = *(*int32)(unsafe.Add(a, uint32(l1)))
	eO = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < eO {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = eO + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = da
	db = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < eP {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = eP + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < eQ {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = eQ + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dc
	goto h
at:
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	eN = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < eN {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = eN + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c8
	c9 = 0
	mj = m.G1
	mk = Fn2040(m, l3, eK, b+96, c9, b+80, l2, b2, mj+54265, c9)
	a = m.M
	if mk < c9 {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto av
au:
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < eM {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = eM + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c7
	goto at
bA:
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < eL {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = eL + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c6
	goto au
bK:
	mt = *(*int32)(unsafe.Add(a, uint32(aU+8)))
	if mt == 0 {
		goto bC
	}
	mu = *(*int32)(unsafe.Add(a, uint32(aU+12)))
	if mu == 0 {
		goto bD
	}
	eT = aV + 4
	if eT != 3 {
		aU = aU + 16
		aV = eT
		goto bJ
	}
	goto h
bF:
	bh = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aX
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bi
	dj = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mA
	mB = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mB
	mC = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = mC
	eV = bi
	aC = bi
	aD = bi
	aE = bi
bR:
	mD = *(*int32)(unsafe.Add(a, uint32(b+96+eV<<2)))
	Z = Fn1891(m, aX, mD)
	a = m.M
	if Z == 0 {
		goto bS
	}
	bj = *(*int32)(unsafe.Add(a, uint32(Z)))
	mE = *(*int32)(unsafe.Add(a, uint32(b)+136))
	switch mE {
	case 0:
		goto bT
	case 1:
		goto bU
	case 2:
		goto bV
	default:
		dn = bj
		eX = aC
		eY = aD
		eZ = aE
	}
bW:
	if 1073741823 < dn {
		goto aw
	}
	e0 = dn + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = e0
	if e0 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aw:
	mF = *(*int32)(unsafe.Add(a, uint32(b)+136))
	b6 = mF
	b7 = eX
	b8 = eY
	b9 = eZ
ax:
	e1 = b6 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e1
	if b6 < 2 {
		eV = e1
		aC = b7
		aD = b8
		aE = b9
		goto bR
	}
	f = b7
	e = b8
	c = b9
bX:
	e2 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < e2 {
		goto ay
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = e3
	if e3 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ay:
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e4
	e5 = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mG
	e6 = 244
	mH = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[31])))
	aY = Fn1890(m, mH, b+96, 1)
	a = m.M
	if aY != 0 {
		goto bY
	}
	e7 = e4
	e8 = f
	e9 = e
	fa = e6
	fb = c
bZ:
	la = e7
	lb = e8
	lc = e9
	ld = fa
	le = 0
	lf = fb
b0:
	L = 0
	u = L
	k = L
	l = L
	n = la
	v = lb
	w = lc
	x = ld
	o = le
	p = L
	q = L
	y = L
	z = L
	A = L
	B = L
	C = L
	D = L
	E = L
	F = L
	G = L
	H = L
	I = L
	J = lf
	goto a
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aY
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fc
	mI = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[30])))
	aF = Fn1891(m, aY, mJ)
	a = m.M
	if aF != 0 {
		goto b1
	}
	la = 0
	lb = f
	lc = e
	ld = e6
	le = fc
	lf = c
	goto b0
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 3
	f = Z
	e = aD
	c = aE
	goto bX
bS:
	e7 = 0
	e8 = aC
	e9 = aD
	fa = eU
	fb = aE
	goto bZ
Q:
	eW = bj + 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eW
	dn = eW
	eX = dk
	eY = dl
	eZ = dm
	goto bW
bV:
	if 1073741824 <= bj {
		goto b2
	}
	dk = Z
	dl = aD
	dm = aE
	goto Q
bU:
	if 1073741824 <= bj {
		goto b3
	}
	dk = aC
	dl = Z
	dm = aE
	goto Q
bT:
	if !(1073741824 <= bj) {
		dk = aC
		dl = aD
		dm = Z
		goto Q
	}
	b6 = 0
	b7 = aC
	b8 = aD
	b9 = Z
	goto ax
b3:
	b6 = 1
	b7 = aC
	b8 = Z
	b9 = aE
	goto ax
b1:
	do = *(*int32)(unsafe.Add(a, uint32(aF)))
	mK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if mK != 0 {
		dp = do
		ca = 0
		goto az
	}
	if do <= 1073741823 {
		goto b4
	}
	h = aF
R:
	ff = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ff {
		goto aA
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fg
	if fg != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aA:
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fi {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fi + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	mL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mM = m.G28
	if mL != mM {
		au = fh
		cb = -2147483647
		cc = bh
		goto S
	}
	dq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fj {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = fj + 1
b6:
	fk = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < fk {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = fk + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dq
	dr = 2
	ds = b + 96
	fl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fl {
		au = bk
		cb = dr
		cc = ds
		goto S
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fm
	if fm != 0 {
		au = bk
		cb = dr
		cc = ds
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	au = bk
	cb = dr
	cc = ds
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mv
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = au
	cd = *(*int32)(unsafe.Add(a, uint32(b)+132))
	fn = 0
	av = Fn1895(m, cd, cc, cb, fn)
	a = m.M
	if au == fn {
		goto T
	}
	fo = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fo {
		goto T
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fp
	if fp != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
T:
	fq = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < fq {
		goto aB
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = fr
	if fr != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aB:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ce
	if av == ce {
		k4 = ce
		goto aC
	}
	mN = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[32])))
	mO = *(*int32)(unsafe.Add(a, uint32(av)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(mO)+72))
	if ft == 0 {
		goto b8
	}
	mP = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, av, fs)
	a = m.M
	P = mP
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = P
	if P != 0 {
		goto ca
	}
	dt = 0
	k5 = dt
	k6 = ce
	k7 = dt
	k8 = dt
	k9 = av
cb:
	Y = 0
	u = Y
	k = k5
	l = Y
	n = k6
	v = f
	w = e
	x = 246
	o = k7
	p = k8
	q = k9
	y = Y
	z = Y
	A = Y
	B = Y
	C = Y
	D = Y
	E = Y
	F = Y
	G = Y
	H = Y
	I = h
	J = c
	goto a
az:
	if 1073741823 < dp {
		h = ca
		goto R
	}
	fe = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fe
	if fe != 0 {
		h = ca
		goto R
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	h = ca
	goto R
b4:
	fd = do + 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fd
	dp = fd
	ca = aF
	goto az
aC:
	cW = 0
	k5 = cW
	k6 = k4
	k7 = cW
	k8 = cW
	k9 = cW
	goto cb
b8:
	mQ = m.Env.PyObject_GetAttr(m, av, fs)
	a = m.M
	P = mQ
	goto b9
ca:
	fu = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fu {
		goto aD
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fv
	if fv != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aD:
	fw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fw {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = fw + 1
cc:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cf
	mR = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	g = m.Env.PyObject_VectorcallMethod(m, mS, b+96, int32(-2147483647), cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g
	fx = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fx {
		goto U
	}
	du = fx + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = du
	if du != 0 {
		fz = du
		goto cd
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fy {
		goto U
	}
	fz = fy
cd:
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fA
	if fA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
U:
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fB
	if g == fB {
		k4 = cf
		goto aC
	}
	i = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i
	if i == 0 {
		N = 0
		u = N
		k = N
		l = N
		n = cf
		v = f
		w = e
		x = 247
		o = N
		p = N
		q = N
		y = N
		z = N
		A = N
		B = N
		C = N
		D = N
		E = N
		F = N
		G = N
		H = g
		I = h
		J = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	mT = m.G5
	fC = *(*int32)(unsafe.Add(a, uint32(mT)))
	if 1073741823 < fC {
		goto ce
	}
	mU = m.G5
	*(*int32)(unsafe.Add(a, uint32(mU))) = fC + 1
ce:
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fD
	fE = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[34])))
	dv = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[35])))
	mW = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, mV, dv, mW)
	a = m.M
	if bl == fD {
		goto cf
	}
	fF = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fF {
		ap = bl
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = fF + 1
	ap = bl
aE:
	m2 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	m3 = m.G28
	if m2 == m3 {
		goto cg
	}
	cg = 0
	aG = ap
	ch = -2147483645
	ci = b + 96 | 4
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cg
	m4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = m4
	m5 = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = m6
	fM = 0
	m7 = Fn1895(m, aG, ci, ch, fM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = m7
	cj = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cj == fM {
		goto W
	}
	fN = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < fN {
		goto W
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = fO
	if fO != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
W:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ck
	fP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fP {
		goto aF
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fQ
	if fQ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aF:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	m8 = m.G5
	cl = 251
	if aq == 0 {
		eF = ck
		eG = cl
		eH = m8
		goto X
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	m9 = m.G12
	if fR == m9 {
		goto ch
	}
	na = m.G29
	if fR != na {
		goto ci
	}
ch:
	fS = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fS {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = fS + 1
cj:
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fT
	aa = aq
	dy = fT
ck:
	fV = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fV {
		goto aG
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fW
	if fW != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aG:
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fX
	ne = m.G5
	d = ne
	co = fX
Y:
	t = co
cl:
	if dy != 0 {
		goto cm
	}
	nf = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ng = m.G12
	fY = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if nf != ng {
		goto cn
	}
	if fY <= a0 {
		goto i
	}
	nh = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(nh+a0<<2)))
	fZ = *(*int32)(unsafe.Add(a, uint32(dz)))
	if fZ < 1073741824 {
		dB = dz
		f1 = fZ
		goto aH
	}
	cp = dz
	dC = a0
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dC + 1
	j = cp
co:
	if t == 0 {
		goto Z
	}
	kz = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < kz {
		goto Z
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = kA
	if kA != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Z:
	kB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = kB
	pN = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[37])))
	pO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	kD = *(*int32)(unsafe.Add(a, uint32(pO)+72))
	if kD == kB {
		goto cp
	}
	pP = m.T0[kD].(func(*base.Module, int32, int32) int32)(m, j, kC)
	a = m.M
	aR = pP
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aR
	eE = 0
	if aR == eE {
		goto aJ
	}
	pR = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[38])))
	pS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	kF = *(*int32)(unsafe.Add(a, uint32(pS)+72))
	if kF == 0 {
		goto cr
	}
	pT = m.T0[kF].(func(*base.Module, int32, int32) int32)(m, j, kE)
	a = m.M
	aS = pT
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aS
	if aS == 0 {
		goto aJ
	}
	kG = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < kG {
		goto aK
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = kH
	if kH != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	kI = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < kI {
		goto aL
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = kJ
	if kJ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if aR != aS {
		goto ct
	}
	kK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < kK {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = kK + 1
cu:
	kL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kL {
		d = j
		co = j
		goto Y
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = kM
	if kM != 0 {
		d = j
		co = j
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	d = j
	co = j
	goto Y
aM:
	aB = 0
	u = aB
	k = kW
	l = kX
	n = kY
	v = f
	w = e
	x = kZ
	o = k0
	p = k1
	q = k2
	y = aB
	z = aB
	A = aB
	B = aB
	C = aB
	D = aB
	E = aB
	F = k3
	G = i
	H = g
	I = h
	J = c
	goto a
X:
	bJ = 0
	kW = bJ
	kX = bJ
	kY = eF
	kZ = eG
	k0 = bJ
	k1 = bJ
	k2 = bJ
	k3 = eH
	goto aM
aN:
	eF = 0
	eG = 251
	eH = kV
	goto X
cf:
	fG = m.Env.PyErr_Occurred(m)
	a = m.M
	if fG == 0 {
		goto cv
	}
	mX = m.G17
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	mZ = m.G5
	m0 = m.Env.PyErr_GivenExceptionMatches(m, fG, mY)
	a = m.M
	if m0 == 0 {
		kV = mZ
		goto aN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	m1 = m.G5
	fH = Fn1905(m, dv)
	a = m.M
	if fH == 0 {
		kV = m1
		goto aN
	}
	ap = fH
	goto aE
cg:
	aZ = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aZ
	bm = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	fI = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fI {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fI + 1
cw:
	fJ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fJ {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = fJ + 1
cx:
	dw = 4
	dx = b + 96
	fK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fK {
		cg = aZ
		aG = bm
		ch = dw
		ci = dx
		goto V
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fL
	if fL != 0 {
		cg = aZ
		aG = bm
		ch = dw
		ci = dx
		goto V
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	cg = aZ
	aG = bm
	ch = dw
	ci = dx
	goto V
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = -1
	nb = m.G5
	cm = m.Env.PyObject_GetIter(m, aq)
	a = m.M
	if cm == 0 {
		eF = ck
		eG = cl
		eH = nb
		goto X
	}
	nc = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(nc)+112))
	nd = m.G5
	if fU != 0 {
		aa = cm
		dy = fU
		goto ck
	}
	cn = 0
	kW = cn
	kX = cm
	kY = ck
	kZ = cl
	k0 = cn
	k1 = cn
	k2 = cn
	k3 = nd
	goto aM
aO:
	ah = 0
	u = j
	k = ah
	l = aa
	n = kT
	v = f
	w = e
	x = kU
	o = ah
	p = ah
	q = ah
	y = ah
	z = ah
	A = ah
	B = ah
	C = ah
	D = ah
	E = ah
	F = d
	G = i
	H = g
	I = h
	J = c
	goto a
aJ:
	kT = eE
	kU = 252
	goto aO
cy:
	kT = kS
	kU = 255
	goto aO
aP:
	aQ = 0
	u = t
	k = ks
	l = kt
	n = ku
	v = f
	w = e
	x = kv
	o = kw
	p = kx
	q = ky
	y = aQ
	z = aQ
	A = aQ
	B = aQ
	C = aQ
	D = aQ
	E = aQ
	F = d
	G = i
	H = g
	I = h
	J = c
	goto a
i:
	f3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f3 {
		goto aQ
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = f4
	if f4 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aQ:
	nm = m.G5
	nn = m.G24
	no = m.G23
	f5 = base.B2i32(d == no) | (base.B2i32(d == nn) | base.B2i32(d == nm))
	if f5 != 1 {
		goto cz
	}
	np = m.G23
	f8 = base.B2i32(d == np)
cA:
	if f8 != 0 {
		goto cB
	}
	a1 = 0
	S = a1
	T = a1
	U = a1
	V = a1
	W = a1
	cz = a1
aa:
	oN = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[39])))
	oO = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(oO)+72))
	if h9 == 0 {
		goto cC
	}
	oP = m.T0[h9].(func(*base.Module, int32, int32) int32)(m, aW, h8)
	a = m.M
	aK = oP
cD:
	ia = 276
	dW = 0
	if aK == dW {
		cP = dW
		cQ = ia
		goto j
	}
	oR = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[40])))
	oS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(oS)+72))
	if ic == 0 {
		goto cE
	}
	oT = m.T0[ic].(func(*base.Module, int32, int32) int32)(m, h, ib)
	a = m.M
	aL = oT
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aL
	if aL == 0 {
		eh = aK
		ei = dW
		ej = ia
		goto ab
	}
	id = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < id {
		goto aR
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ie
	if ie != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aR:
	ig = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ig {
		goto aS
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ih
	if ih != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aS:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dX
	if f5 == dX {
		goto cG
	}
	oV = m.G23
	ij = base.B2i32(d == oV)
cH:
	ik = 0
	if ij != 0 {
		goto cI
	}
	bA = ik
	bB = 0
aT:
	js = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < js {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = js + 1
cJ:
	jt = 298
	a9 = Fn2078(m, i)
	a = m.M
	if a9 != 0 {
		goto cK
	}
	ju = 0
	jv = ju
	jw = ju
cL:
	jx = 0
	u = t
	k = jx
	l = jx
	n = 0
	v = f
	w = e
	x = jt
	o = jv
	p = jw
	q = e
	y = bA
	z = bB
	A = S
	B = T
	C = U
	D = V
	E = W
	F = d
	G = i
	H = g
	I = h
	J = c
	goto a
cm:
	dD = m.T0[dy].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dD
	if dD != 0 {
		j = dD
		goto co
	}
	f2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f2 == 0 {
		goto i
	}
	nj = m.G30
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	nl = Fn1927(m, f2, nk)
	a = m.M
	if nl != 0 {
		goto cM
	}
	bn = 0
	ks = bn
	kt = aa
	ku = bn
	kv = cl
	kw = bn
	kx = bn
	ky = bn
	goto aP
aH:
	*(*int32)(unsafe.Add(a, uint32(dB))) = f1 + 1
	ni = *(*int32)(unsafe.Add(a, uint32(b)+136))
	cp = dB
	dC = ni
	goto aI
cn:
	if fY <= a0 {
		goto i
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aa+16+a0<<2)))
	f0 = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < f0 {
		cp = dA
		dC = a0
		goto aI
	}
	dB = dA
	f1 = f0
	goto aH
cM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
aU:
	bI = 0
	ks = bI
	kt = bI
	ku = kq
	kv = kr
	kw = bI
	kx = bI
	ky = bI
	goto aP
cz:
	f6 = 0
	f7 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if f6 <= f7 {
		f8 = f7
		goto cA
	}
	kq = f6
	kr = 257
	goto aU
aV:
	u = t
	k = kg
	l = aw
	n = kh
	v = f
	w = e
	x = ki
	o = kj
	p = kk
	q = kl
	y = km
	z = kn
	A = ko
	B = kp
	C = K
	D = O
	E = Q
	F = d
	G = i
	H = g
	I = h
	J = c
	goto a
aW:
	kg = j7
	kh = j8
	ki = j9
	kj = ka
	kk = kb
	kl = kc
	km = kd
	kn = ke
	ko = kf
	kp = j6
	goto aV
ac:
	j5 = 0
	j6 = ew
	j7 = ex
	j8 = ey
	j9 = ez
	ka = eA
	kb = eB
	kc = eC
	kd = j5
	ke = j5
	kf = eD
	goto aW
aX:
	j4 = 0
	ew = jZ
	ex = j4
	ey = j0
	ez = j1
	eA = j2
	eB = j3
	eC = j4
	eD = R
	goto ac
d:
	jY = 0
	jZ = bF
	j0 = bG
	j1 = bH
	j2 = jY
	j3 = jY
	goto aX
ad:
	bF = s
	bG = ev
	bH = 263
	goto d
ae:
	bF = s
	bG = eu
	bH = 264
	goto d
af:
	jZ = er
	j0 = es
	j1 = et
	j2 = 0
	j3 = ct
	goto aX
k:
	er = ad
	es = 0
	et = 271
	goto af
aY:
	jX = 0
	j6 = ad
	j7 = jR
	j8 = jS
	j9 = jT
	ka = jU
	kb = jV
	kc = jW
	kd = jX
	ke = jX
	kf = af
	goto aW
l:
	jR = cR
	jS = cS
	jT = cT
	jU = cU
	jV = cV
	jW = c
	goto aY
cB:
	nq = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[41])))
	nr = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(nr)+72))
	if ga == 0 {
		goto cN
	}
	ns = m.T0[ga].(func(*base.Module, int32, int32) int32)(m, aW, f9)
	a = m.M
	Q = ns
cO:
	if Q != 0 {
		goto cP
	}
	kq = 0
	kr = 258
	goto aU
cN:
	nt = m.Env.PyObject_GetAttr(m, aW, f9)
	a = m.M
	Q = nt
	goto cO
cP:
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gb
	nu = m.G5
	if b4 != nu {
		goto cQ
	}
	gc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = gc + 16104
	nv = m.G4
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	nx = m.Env.PyErr_Format(m, nw, gc+102649, b)
	a = m.M
	ge = 259
cR:
	ab = 0
	u = t
	k = ab
	l = ab
	n = gb
	v = f
	w = e
	x = ge
	o = ab
	p = ab
	q = ab
	y = ab
	z = ab
	A = ab
	B = ab
	C = ab
	D = ab
	E = Q
	F = d
	G = i
	H = g
	I = h
	J = c
	goto a
cS:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a2
	nA = m.G5
	nB = m.G24
	nC = m.G23
	gf = base.B2i32(Q == nC)
	gg = a2
	R = a2
	gh = a2
	gi = a2
	gj = a2
cT:
	dE = gg
	a3 = gh
	dF = gi
	dG = gj
aZ:
	ac = dE
	ai = dF
	aj = dG
a0:
	ax = 0
	nD = *(*int32)(unsafe.Add(a, uint32(b)+128))
	nE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	nF = Fn2065(m, aw, nD, b+136, b+132, b+140, nE)
	a = m.M
	switch nF + 1 {
	case 0:
		u = t
		k = ax
		l = aw
		n = ax
		v = f
		w = e
		x = gd
		o = ax
		p = ax
		q = ax
		y = ax
		z = ax
		A = R
		B = ac
		C = ai
		D = aj
		E = Q
		F = d
		G = i
		H = g
		I = h
		J = c
		goto a
	case 1:
		goto cU
	default:
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aj == 0 {
		goto ag
	}
	gk = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gk {
		goto ag
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gl
	if gl != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ag:
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gm
	K = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ai == gm {
		goto ah
	}
	gn = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gn {
		goto ah
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gp
	if gp != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ah:
	nG = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[42])))
	nH = *(*int32)(unsafe.Add(a, uint32(K)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(nH)+72))
	if gr == 0 {
		goto cV
	}
	nI = m.T0[gr].(func(*base.Module, int32, int32) int32)(m, K, gq)
	a = m.M
	s = nI
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = s
	if s != 0 {
		goto cX
	}
	a4 = 0
	kg = a4
	kh = ax
	ki = 260
	kj = a4
	kk = a4
	kl = a4
	km = a4
	kn = a4
	ko = R
	kp = ac
	goto aV
cQ:
	ny = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[43])))
	aw = Fn2066(m, b4, 0, nz, b+128, b+124)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aw
	gd = 259
	if aw != 0 {
		goto cS
	}
	ge = gd
	goto cR
m:
	n7 = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[44])))
	n8 = *(*int32)(unsafe.Add(a, uint32(a6)))
	ho = *(*int32)(unsafe.Add(a, uint32(n8)+72))
	if ho == 0 {
		goto cY
	}
	n9 = m.T0[ho].(func(*base.Module, int32, int32) int32)(m, K, hn)
	a = m.M
	ae = n9
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ae
	if ae == 0 {
		goto k
	}
	ob = m.G23
	if ae == ob {
		goto a1
	}
	oc = m.G24
	if ae == oc {
		goto a1
	}
	od = m.G5
	if ae != od {
		goto c0
	}
a1:
	oe = m.G23
	hr = base.B2i32(ae == oe)
c1:
	hs = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hs {
		goto a2
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ht
	if ht != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a2:
	af = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = af
	if hr != 0 {
		goto c2
	}
	if af == 0 {
		goto k
	}
	of = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[45])))
	og = *(*int32)(unsafe.Add(a, uint32(a6)))
	hv = *(*int32)(unsafe.Add(a, uint32(og)+72))
	if hv == 0 {
		goto c3
	}
	oh = m.T0[hv].(func(*base.Module, int32, int32) int32)(m, K, hu)
	a = m.M
	aH = oh
c4:
	if aH == 0 {
		goto k
	}
	hw = 0
	oj = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[45])))
	ol = m.Env.PyDict_SetItem(m, af, ok, aH)
	a = m.M
	if hw <= ol {
		goto c5
	}
	dP = 0
	ew = ad
	ex = dP
	ey = hw
	ez = 271
	eA = dP
	eB = dP
	eC = aH
	eD = R
	goto ac
c6:
	hk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hk {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = hk + 1
c7:
	dO = K + 4
	hl = *(*int32)(unsafe.Add(a, uint32(s)))
	if hl <= 1073741823 {
		goto c8
	}
	ad = O
	a6 = dO
	goto m
a3:
	n1 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	n2 = m.G28
	if n1 == n2 {
		goto c9
	}
	br = ay
	g7 = bh
	a5 = 0
	g8 = -2147483647
da:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a5
	g9 = 0
	ak = Fn1895(m, br, g7, g8, g9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ak
	if a5 == g9 {
		goto ai
	}
	ha = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ha {
		goto ai
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = hb
	if hb != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
ai:
	hc = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hc {
		goto a4
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hd
	if hd != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
a4:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dN
	if ak == dN {
		eu = dN
		goto ae
	}
	n3 = m.G23
	if ak == n3 {
		goto a5
	}
	n4 = m.G24
	if ak == n4 {
		goto a5
	}
	n5 = m.G5
	if ak != n5 {
		goto db
	}
a5:
	n6 = m.G23
	hg = base.B2i32(ak == n6)
dc:
	hh = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hh {
		goto a6
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hi
	if hi != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
a6:
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hj
	if hg == hj {
		dE = s
		a3 = gW
		dF = K
		dG = O
		goto aZ
	}
	goto c6
cU:
	g1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < g1 {
		S = R
		T = ac
		U = ai
		V = aj
		W = Q
		cz = a3
		goto aa
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = g2
	if g2 != 0 {
		S = R
		T = ac
		U = ai
		V = aj
		W = Q
		cz = a3
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	S = R
	T = ac
	U = ai
	V = aj
	W = Q
	cz = a3
	goto aa
dd:
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gx
	gy = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[34])))
	dI = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[46])))
	nL = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, nK, dI, nL)
	a = m.M
	if bo == gx {
		goto de
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gz {
		ar = bo
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = gz + 1
	ar = bo
a7:
	nP = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	nQ = m.G28
	if nP == nQ {
		goto df
	}
	bp = ar
	gG = 0
	gH = bh
	gI = -2147483647
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gG
	gJ = 0
	nR = Fn1895(m, bp, gH, gI, gJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = nR
	cs = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cs == gJ {
		goto aj
	}
	gK = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < gK {
		goto aj
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = gL
	if gL != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	gM = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gM {
		goto a8
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gN
	if gN != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
a8:
	ct = 0
	as = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if as != 0 {
		goto dh
	}
	er = s
	es = 0
	et = 263
	goto af
cV:
	nJ = m.Env.PyObject_GetAttr(m, K, gq)
	a = m.M
	s = nJ
	goto cW
cX:
	if ac == 0 {
		goto ak
	}
	gs = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gs {
		goto ak
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gt
	if gt != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ak:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dH
	gu = m.Env.PyDict_Contains(m, i, O)
	a = m.M
	if gu < dH {
		gw = dH
		goto di
	}
	if gu == 1 {
		ac = s
		ai = K
		aj = O
		goto a0
	}
	cq = 0
	gv = m.Env.PyDict_Contains(m, i, s)
	a = m.M
	if cq <= gv {
		goto dj
	}
	gw = cq
di:
	bF = s
	bG = gw
	bH = 261
	goto d
dj:
	if gv == 1 {
		ac = s
		ai = K
		aj = O
		goto a0
	}
	goto dd
de:
	gA = m.Env.PyErr_Occurred(m)
	a = m.M
	if gA == 0 {
		goto dk
	}
	nM = m.G17
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	nO = m.Env.PyErr_GivenExceptionMatches(m, gA, nN)
	a = m.M
	if nO == 0 {
		ev = cq
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dk:
	gB = Fn1905(m, dI)
	a = m.M
	if gB == 0 {
		ev = cq
		goto ad
	}
	ar = gB
	goto a7
df:
	cr = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cr
	dJ = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	gC = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < gC {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = gC + 1
dl:
	gD = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < gD {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = gD + 1
dm:
	gE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gE {
		goto a9
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gF
	if gF != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a9:
	bp = dJ
	gG = cr
	gH = b + 96
	gI = 2
	goto dg
dh:
	nS = m.G23
	if as == nS {
		goto ba
	}
	nT = m.G24
	if as == nT {
		goto ba
	}
	nU = m.G5
	if as != nU {
		goto dn
	}
ba:
	nV = m.G23
	gQ = base.B2i32(as == nV)
do:
	gR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gR {
		goto bb
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gS
	if gS != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	if gQ != 0 {
		goto dp
	}
	if gf|(base.B2i32(Q == nB)|base.B2i32(Q == nA)) != 0 {
		gV = gf
		goto dq
	}
	gT = 0
	gU = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if gU < gT {
		eu = gT
		goto ae
	}
	gV = gU
dq:
	gW = 1
	if gV == 0 {
		dE = s
		a3 = gW
		dF = K
		dG = O
		goto aZ
	}
	gX = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[34])))
	dK = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[46])))
	nX = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	bq = m.Env.X_PyDict_GetItem_KnownHash(m, nW, dK, nX)
	a = m.M
	if bq == 0 {
		goto dr
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gY {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = gY + 1
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bq
	ay = bq
	goto a3
dn:
	gO = 0
	gP = m.Env.PyObject_IsTrue(m, as)
	a = m.M
	if gP < gO {
		ev = gO
		goto ad
	}
	gQ = gP
	goto do
dp:
	ad = s
	a6 = K + 4
	goto m
dr:
	gZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gZ == 0 {
		goto bc
	}
	nY = m.G17
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	n0 = m.Env.PyErr_GivenExceptionMatches(m, gZ, nZ)
	a = m.M
	if n0 != 0 {
		goto dt
	}
	g0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g0
	bF = s
	bG = g0
	bH = 264
	goto d
bc:
	dL = Fn1905(m, dK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dL
	if dL != 0 {
		ay = dL
		goto a3
	}
	er = s
	es = 0
	et = 264
	goto af
dt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bc
c9:
	cu = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	g3 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < g3 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = g3 + 1
du:
	g4 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < g4 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = g4 + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cu
	g5 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < g5 {
		goto bd
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = g6
	if g6 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bd:
	br = cu
	g7 = b + 96
	a5 = dM
	g8 = 2
	goto da
db:
	he = 0
	hf = m.Env.PyObject_IsTrue(m, ak)
	a = m.M
	if hf < he {
		eu = he
		goto ae
	}
	hg = hf
	goto dc
c8:
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hm
	if hm != 0 {
		ad = O
		a6 = dO
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	ad = O
	a6 = dO
	goto m
cY:
	oa = m.Env.PyObject_GetAttr(m, K, hn)
	a = m.M
	ae = oa
	goto cZ
c0:
	hp = 0
	hq = m.Env.PyObject_IsTrue(m, ae)
	a = m.M
	if hp <= hq {
		hr = hq
		goto c1
	}
	bF = ad
	bG = hp
	bH = 271
	goto d
n:
	hz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hz
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = af
	if R == hz {
		goto al
	}
	hA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hA {
		goto al
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hB
	if hB != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
al:
	hC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hC
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hD {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hD + 1
dw:
	om = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[47])))
	on = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(on)+72))
	if hF == 0 {
		goto dx
	}
	oo = m.T0[hF].(func(*base.Module, int32, int32) int32)(m, c, hE)
	a = m.M
	al = oo
dy:
	if al != 0 {
		goto dz
	}
	dQ = 0
	cR = dQ
	cS = dQ
	cT = 273
	cU = dQ
	cV = ct
	goto l
c2:
	if af == 0 {
		goto k
	}
	goto n
c3:
	oi = m.Env.PyObject_GetAttr(m, K, hu)
	a = m.M
	aH = oi
	goto c4
c5:
	hx = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hx {
		goto n
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hy
	if hy != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto n
dx:
	op = m.Env.PyObject_GetAttr(m, c, hE)
	a = m.M
	al = op
	goto dy
dz:
	ag = m.Env.PyDict_New(m)
	a = m.M
	if ag == 0 {
		hG = 0
		cR = al
		cS = hG
		cT = 273
		cU = hG
		cV = ct
		goto l
	}
	oq = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[48])))
	or = *(*int32)(unsafe.Add(a, uint32(a6)))
	hI = *(*int32)(unsafe.Add(a, uint32(or)+72))
	if hI == 0 {
		goto dA
	}
	os = m.T0[hI].(func(*base.Module, int32, int32) int32)(m, K, hH)
	a = m.M
	aI = os
dB:
	if aI != 0 {
		goto dC
	}
	hK = 0
	hL = ct
dD:
	cR = al
	cS = hK
	cT = 273
	cU = ag
	cV = hL
	goto l
dA:
	ot = m.Env.PyObject_GetAttr(m, K, hH)
	a = m.M
	aI = ot
	goto dB
dE:
	hM = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hM {
		goto be
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hN
	if hN != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
be:
	ox = m.G5
	if af != ox {
		goto dF
	}
	oy = m.G1
	oz = m.G15
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	m.Env.PyErr_SetString(m, oA, oy+55479)
	a = m.M
	oB = m.G5
	hO = 0
	ew = ad
	ex = al
	ey = hO
	ez = 273
	eA = hO
	eB = ag
	eC = c
	eD = oB
	goto ac
dC:
	hJ = 0
	ou = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[48])))
	ow = m.Env.PyDict_SetItem(m, ag, ov, aI)
	a = m.M
	if hJ <= ow {
		goto dE
	}
	hK = aI
	hL = hJ
	goto dD
dF:
	dR = *(*int32)(unsafe.Add(a, uint32(af)+4))
	oC = *(*int32)(unsafe.Add(a, uint32(dR)+84))
	oD = m.G33
	if dR == oD {
		goto bf
	}
	if oC&536870912 != 0 {
		goto bf
	}
	oE = m.G33
	oF = m.Env.PyType_IsSubtype(m, dR, oE)
	a = m.M
	if oF == 0 {
		goto dG
	}
bf:
	oG = Fn2076(m, ag, af)
	a = m.M
	hP = oG
dH:
	hQ = 0
	if hQ <= hP {
		goto dI
	}
	cR = al
	cS = hQ
	cT = 273
	cU = 0
	cV = ag
	goto l
dG:
	oH = Fn2077(m, ag, af)
	a = m.M
	hP = oH
	goto dH
dI:
	oI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oJ = m.G28
	if oI != oJ {
		aJ = c
		cv = -2147483646
		cw = bh
		goto am
	}
	dS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dS
	bs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hR = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < hR {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = hR + 1
dJ:
	hS = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hS {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = hS + 1
dK:
	dT = 3
	dU = b + 96
	hT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hT {
		aJ = bs
		cv = dT
		cw = dU
		goto am
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hU
	if hU != 0 {
		aJ = bs
		cv = dT
		cw = dU
		goto am
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aJ = bs
	cv = dT
	cw = dU
am:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	oK = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = oK
	oL = m.Env.PyObject_VectorcallDict(m, aJ, cw, cv, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = oL
	cx = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cx == 0 {
		goto an
	}
	hV = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < hV {
		goto an
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = hW
	if hW != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	hX = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hX {
		goto bg
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hY
	if hY != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bg:
	hZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hZ {
		goto bh
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = h0
	if h0 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bh:
	h1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < h1 {
		goto bi
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = h2
	if h2 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bi:
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if h3 != 0 {
		goto dL
	}
	h5 = 0
dM:
	cy = 0
	jR = cy
	jS = h5
	jT = 272
	jU = cy
	jV = cy
	jW = cy
	goto aY
dN:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+140))
	h6 = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < h6 {
		goto bj
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = h7
	if h7 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	gg = ad
	R = af
	gh = a3
	gi = K
	gj = O
	goto cT
dL:
	h4 = 0
	oM = m.Env.PyDict_SetItem(m, i, ad, h3)
	a = m.M
	if h4 <= oM {
		goto dN
	}
	h5 = h4
	goto dM
cC:
	oQ = m.Env.PyObject_GetAttr(m, aW, h8)
	a = m.M
	aK = oQ
	goto cD
ao:
	jQ = 0
	u = t
	k = ek
	l = el
	n = em
	v = f
	w = e
	x = en
	o = eo
	p = ep
	q = eq
	y = jQ
	z = jQ
	A = S
	B = T
	C = U
	D = V
	E = W
	F = d
	G = i
	H = g
	I = h
	J = c
	goto a
j:
	bE = 0
	ek = bE
	el = bE
	em = cP
	en = cQ
	eo = bE
	ep = bE
	eq = bE
	goto ao
cE:
	oU = m.Env.PyObject_GetAttr(m, h, ib)
	a = m.M
	aL = oU
	goto cF
ab:
	cO = 0
	ek = cO
	el = eh
	em = ei
	en = ej
	eo = cO
	ep = cO
	eq = cO
	goto ao
cG:
	ii = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= ii {
		ij = ii
		goto cH
	}
	cP = dX
	cQ = 279
	goto j
b:
	Fn1872(m, bg)
	a = m.M
	jP = 0
	u = t
	k = bc
	l = bd
	n = az
	v = f
	w = e
	x = 286
	o = jP
	p = be
	q = bf
	y = jP
	z = am
	A = S
	B = T
	C = U
	D = V
	E = W
	F = d
	G = i
	H = g
	I = h
	J = c
	goto a
cI:
	il = 0
	if base.B2i32(aK != aL)&base.B2i32(cz == il) != 0 {
		bA = ik
		bB = il
		goto aT
	}
	oW = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[49])))
	oX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	in = *(*int32)(unsafe.Add(a, uint32(oX)+72))
	if in == 0 {
		goto dO
	}
	oY = m.T0[in].(func(*base.Module, int32, int32) int32)(m, c, im)
	a = m.M
	cA = oY
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cA
	io = 283
	dY = 0
	if cA == dY {
		cP = dY
		cQ = io
		goto j
	}
	aM = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aM == 0 {
		cP = dY
		cQ = io
		goto j
	}
	o0 = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[50])))
	ip = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < ip {
		iq = dZ
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = ip + 1
	o1 = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[50])))
	iq = o2
dQ:
	*(*int32)(unsafe.Add(a, uint32(aM)+20)) = cA
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = iq
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ir
	o3 = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[38])))
	o4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	it = *(*int32)(unsafe.Add(a, uint32(o4)+72))
	if it == ir {
		goto dR
	}
	o5 = m.T0[it].(func(*base.Module, int32, int32) int32)(m, c, is)
	a = m.M
	cB = o5
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cB
	iu = 284
	cC = 0
	if cB == cC {
		eh = aM
		ei = cC
		ej = iu
		goto ab
	}
	bt = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bt == 0 {
		eh = aM
		ei = cC
		ej = iu
		goto ab
	}
	o7 = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[51])))
	iv = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < iv {
		iw = d0
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = iv + 1
	o8 = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[51])))
	iw = o9
dT:
	*(*int32)(unsafe.Add(a, uint32(bt)+20)) = cB
	*(*int32)(unsafe.Add(a, uint32(bt)+16)) = iw
	am = m.Env.PyList_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = am
	if am != 0 {
		goto dU
	}
	d1 = 0
	ek = d1
	el = aM
	em = cC
	en = 282
	eo = d1
	ep = d1
	eq = bt
	goto ao
dO:
	oZ = m.Env.PyObject_GetAttr(m, c, im)
	a = m.M
	cA = oZ
	goto dP
dR:
	o6 = m.Env.PyObject_GetAttr(m, c, is)
	a = m.M
	cB = o6
	goto dS
dU:
	ix = *(*int32)(unsafe.Add(a, uint32(am)+12))
	*(*int32)(unsafe.Add(a, uint32(ix)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(ix))) = aM
	az = 0
	iy = m.Env.PyList_New(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = iy
	if iy == az {
		bc = az
		bd = az
		be = az
		bf = az
		bg = az
		goto b
	}
	iz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	pa = m.G12
	if iz == pa {
		goto dV
	}
	pb = m.G29
	if iz != pb {
		goto dW
	}
dV:
	iA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < iA {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = iA + 1
dX:
	iB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = iB
	d2 = iB
	X = g
dY:
	aN = 0
dZ:
	if d2 != 0 {
		goto d0
	}
	pd = *(*int32)(unsafe.Add(a, uint32(X)+4))
	pe = m.G12
	iD = *(*int32)(unsafe.Add(a, uint32(X)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if pd != pe {
		goto d1
	}
	if iD <= bv {
		goto o
	}
	pf = *(*int32)(unsafe.Add(a, uint32(X)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(pf+bv<<2)))
	iE = *(*int32)(unsafe.Add(a, uint32(d3)))
	if iE < 1073741824 {
		d5 = d3
		iG = iE
		goto bk
	}
	d6 = d3
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bv + 1
	ao = d6
d2:
	if aN == 0 {
		goto ap
	}
	jg = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jg {
		goto ap
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jh
	if jh != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ap:
	py = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[52])))
	pz = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	jj = *(*int32)(unsafe.Add(a, uint32(pz)+72))
	if jj == 0 {
		goto d3
	}
	pA = m.T0[jj].(func(*base.Module, int32, int32) int32)(m, ao, ji)
	a = m.M
	cJ = pA
d4:
	if cJ != 0 {
		goto d5
	}
	jk = 0
	jq = jk
	jr = jk
d6:
	bc = jq
	bd = 0
	be = jr
	bf = X
	bg = ao
	goto b
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = -1
	a7 = 0
	cD = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if cD == a7 {
		bc = a7
		bd = a7
		be = a7
		bf = a7
		bg = a7
		goto b
	}
	bu = 0
	pc = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	iC = *(*int32)(unsafe.Add(a, uint32(pc)+112))
	if iC == bu {
		bc = bu
		bd = bu
		be = bu
		bf = cD
		bg = bu
		goto b
	}
	d2 = iC
	X = cD
	goto dY
d7:
	jq = at
	jr = 0
	goto d6
o:
	iJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < iJ {
		goto bm
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = iK
	if iK != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bm:
	Fn1872(m, aN)
	a = m.M
	iL = 0
	cE = *(*int32)(unsafe.Add(a, uint32(b)+140))
	pj = m.Env.PyObject_RichCompare(m, cE, am, int32(2))
	a = m.M
	iM = Fn2057(m, pj)
	a = m.M
	if iL <= iM {
		goto d8
	}
	je = iL
	jf = 286
d9:
	a8 = 0
	u = t
	k = a8
	l = a8
	n = je
	v = f
	w = e
	x = jf
	o = a8
	p = a8
	q = a8
	y = a8
	z = am
	A = S
	B = T
	C = U
	D = V
	E = W
	F = d
	G = i
	H = g
	I = h
	J = c
	goto a
d0:
	iH = m.T0[d2].(func(*base.Module, int32) int32)(m, X)
	a = m.M
	if iH != 0 {
		ao = iH
		goto d2
	}
	iI = m.Env.PyErr_Occurred(m)
	a = m.M
	if iI == 0 {
		goto o
	}
	pg = m.G30
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	pi = Fn1927(m, iI, ph)
	a = m.M
	if pi != 0 {
		goto ea
	}
	d7 = 0
	bc = d7
	bd = d7
	be = d7
	bf = X
	bg = aN
	goto b
bk:
	*(*int32)(unsafe.Add(a, uint32(d5))) = iG + 1
	d6 = d5
	goto bl
d1:
	if iD <= bv {
		goto o
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(X+16+bv<<2)))
	iF = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < iF {
		d6 = d4
		goto bl
	}
	d5 = d4
	iG = iF
	goto bk
ea:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
d8:
	iN = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < iN {
		goto bn
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = iO
	if iO != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
bn:
	iP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = iP
	if iM == iP {
		goto eb
	}
	pk = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[53])))
	iQ = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < iQ {
		bw = d8
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = iQ + 1
	pl = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[53])))
	bw = pm
bo:
	cG = 0
	iT = m.Env.PySequence_Contains(m, b4, bw)
	a = m.M
	if cG <= iT {
		goto ec
	}
	jb = bw
	jc = cG
	jd = 0
ed:
	cI = 0
	u = t
	k = cI
	l = cI
	n = jc
	v = f
	w = e
	x = 294
	o = jd
	p = cI
	q = cI
	y = jb
	z = am
	A = S
	B = T
	C = U
	D = V
	E = W
	F = d
	G = i
	H = g
	I = h
	J = c
	goto a
eb:
	pn = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[52])))
	po = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iS = *(*int32)(unsafe.Add(a, uint32(po)+72))
	if iS == 0 {
		goto ee
	}
	pp = m.T0[iS].(func(*base.Module, int32, int32) int32)(m, d, iR)
	a = m.M
	cF = pp
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cF
	if cF != 0 {
		goto eg
	}
	je = 0
	jf = 291
	goto d9
ee:
	pq = m.Env.PyObject_GetAttr(m, d, iR)
	a = m.M
	cF = pq
	goto ef
eg:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	bw = cF
	goto bo
ec:
	an = bw
	iU = iT
eh:
	if iU != 1 {
		goto ei
	}
	pr = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[54])))
	bx = m.Env.PyNumber_InPlaceAdd(m, an, ps)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bx
	if bx != 0 {
		goto ej
	}
	i9 = cG
	ja = 295
ek:
	by = 0
	u = t
	k = by
	l = by
	n = i9
	v = f
	w = e
	x = ja
	o = by
	p = by
	q = by
	y = an
	z = am
	A = S
	B = T
	C = U
	D = V
	E = W
	F = d
	G = i
	H = g
	I = h
	J = c
	goto a
ei:
	iY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iY {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iY + 1
el:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	pt = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[55])))
	if aO == 0 {
		i5 = d
		goto em
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < iZ {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = iZ + 1
en:
	pu = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[56])))
	pw = m.Env.PyObject_VectorcallMethod(m, pv, b+96, int32(-2147483647), aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = pw
	i0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i0 {
		goto bp
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i1
	if i1 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bp:
	i2 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < i2 {
		goto bq
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = i3
	if i3 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bq:
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if i4 != 0 {
		goto eo
	}
	i5 = 0
em:
	cH = 0
	u = t
	k = cH
	l = cH
	n = cG
	v = f
	w = e
	x = 296
	o = cH
	p = cH
	q = i5
	y = an
	z = am
	A = S
	B = T
	C = U
	D = V
	E = W
	F = d
	G = i
	H = g
	I = h
	J = c
	goto a
ep:
	jb = bx
	jc = 0
	jd = d9
	goto ed
ej:
	iV = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < iV {
		goto br
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = iW
	if iW != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
br:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d9
	iX = m.Env.PySequence_Contains(m, b4, bx)
	a = m.M
	if d9 <= iX {
		an = bx
		iU = iX
		goto eh
	}
	goto ep
eo:
	i6 = 0
	px = m.Env.PyDict_SetItem(m, i, an, i4)
	a = m.M
	if !(i6 <= px) {
		i9 = i6
		ja = 296
		goto ek
	}
	ea = *(*int32)(unsafe.Add(a, uint32(b)+140))
	i7 = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < i7 {
		goto bs
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = i8
	if i8 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	bA = an
	bB = am
	goto aT
d3:
	pB = m.Env.PyObject_GetAttr(m, ao, ji)
	a = m.M
	cJ = pB
	goto d4
d5:
	pC = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[37])))
	pD = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	jm = *(*int32)(unsafe.Add(a, uint32(pD)+72))
	if jm == 0 {
		goto eq
	}
	pE = m.T0[jm].(func(*base.Module, int32, int32) int32)(m, ao, jl)
	a = m.M
	cK = pE
er:
	if cK != 0 {
		goto es
	}
	jn = 0
et:
	bc = 0
	bd = cJ
	be = jn
	bf = X
	bg = ao
	goto b
eq:
	pF = m.Env.PyObject_GetAttr(m, ao, jl)
	a = m.M
	cK = pF
	goto er
eu:
	*(*int32)(unsafe.Add(a, uint32(at)+20)) = cK
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = cJ
	bz = *(*int32)(unsafe.Add(a, uint32(b)+140))
	pG = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	eb = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	if pG <= eb {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = eb + 1
	pH = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	*(*int32)(unsafe.Add(a, uint32(pH+eb<<2))) = at
	cL = 0
aq:
	if cL == 0 {
		aN = ao
		goto dZ
	}
	goto d7
es:
	at = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if at != 0 {
		goto eu
	}
	jn = cK
	goto et
ev:
	ec = m.Env.PyList_Append(m, bz, at)
	a = m.M
	jo = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jo {
		cL = ec
		goto aq
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jp
	if jp != 0 {
		cL = ec
		goto aq
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	cL = ec
	goto aq
ew:
	jy = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < jy {
		goto bt
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = jz
	if jz != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bt:
	pI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	pJ = m.G28
	if pI == pJ {
		goto ex
	}
	bb = 0
	cM = -2147483648
	aA = e
	cN = bh
ar:
	pK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = pK
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bb
	pL = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[57])))
	if aP == 0 {
		jM = bb
		jN = ba
		jO = aA
		goto ey
	}
	jE = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jE {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = jE + 1
ez:
	pM = m.Env.PyObject_Vectorcall(m, aA, cN, cM, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = pM
	Fn1872(m, bb)
	a = m.M
	jF = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < jF {
		goto bu
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = jG
	if jG != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bu:
	jH = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jH {
		goto bv
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = jI
	if jI != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bv:
	jJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < jJ {
		goto bw
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = jK
	if jK != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bw:
	jL = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if jL != 0 {
		goto eA
	}
	ef = 0
	jM = ef
	jN = ef
	jO = ef
ey:
	eg = 0
	u = t
	k = jM
	l = jN
	n = eg
	v = f
	w = e
	x = jt
	o = eg
	p = eg
	q = jO
	y = bA
	z = bB
	A = S
	B = T
	C = U
	D = V
	E = W
	F = d
	G = i
	H = g
	I = h
	J = c
	goto a
cK:
	ba = m.Env.PySequence_List(m, a9)
	a = m.M
	if ba != 0 {
		goto ew
	}
	jv = 0
	jw = a9
	goto cL
ex:
	bC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	jA = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < jA {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = jA + 1
eB:
	jB = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < jB {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = jB + 1
eC:
	ed = 1
	ee = b + 96
	jC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < jC {
		bb = bD
		cM = ed
		aA = bC
		cN = ee
		goto ar
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = jD
	if jD != 0 {
		bb = bD
		cM = ed
		aA = bC
		cN = ee
		goto ar
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	bb = bD
	cM = ed
	aA = bC
	cN = ee
	goto ar
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	bK = jL
	bL = t
	bM = f
	bN = e
	bO = bA
	bP = bB
	bQ = S
	bR = T
	bS = U
	bT = V
	bU = W
	bV = d
	bW = i
	bX = g
	bY = h
	bZ = c
	goto bG
cp:
	pQ = m.Env.PyObject_GetAttr(m, j, kC)
	a = m.M
	aR = pQ
	goto cq
cr:
	pU = m.Env.PyObject_GetAttr(m, j, kE)
	a = m.M
	aS = pU
	goto cs
ct:
	pV = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[52])))
	pW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	kO = *(*int32)(unsafe.Add(a, uint32(pW)+72))
	if kO == 0 {
		goto eD
	}
	pX = m.T0[kO].(func(*base.Module, int32, int32) int32)(m, j, kN)
	a = m.M
	aT = pX
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aT
	if aT == 0 {
		kS = eE
		goto bx
	}
	kP = 0
	pZ = m.Env.PyDict_SetItem(m, i, aT, j)
	a = m.M
	if pZ < kP {
		kS = kP
		goto bx
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < kQ {
		goto by
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = kR
	if kR != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	t = j
	goto cl
eD:
	pY = m.Env.PyObject_GetAttr(m, j, kN)
	a = m.M
	aT = pY
	goto eE
bx:
	goto cy
}
func Fn4585(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var iV, b, dd, iW, bj, de, b8, df, b9, dg, iX, dh, iY, ca, di, cb int32
	var dj, bk, iZ, i0, i1, i2, dk, i3, dl, cc, cd, dm, i4, dn, do, ce int32
	var am, an, i5, i6, i7, i8, dp, o, p, q, bl, dq, bm, i9, cf, V int32
	var ja, dr, cg, ds, ch, dt, jb, ao, v, w, du, dv, jc, jd, W, dw int32
	var dx, dy, dz, je, jf, r, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ int32
	var dK, jg, ci, jh, aQ, dL, dM, ji, jj, jk, dN, cj, E, jl, jm, ap int32
	var aq, dO, dP, ck, cl, dQ, dR, F, bn, X, bo, dS, x, dT, dU, dV int32
	var dW, dX, dY, dZ, d0, d1, jn, cm, d2, jo, jp, d3, c, h, ar, jq int32
	var cn, Y, jr, d4, co, d5, cp, d6, js, Z, i, j, d7, d8, jt, cq int32
	var ju, aR, d9, ea, jv, jw, jx, cr, aa, jy, eb, jz, ec, jA, jB, s int32
	var ed, ee, jC, jD, bp, bq, ef, eg, eh, ei, aS, ab, ej, ek, jE, G int32
	var el, em, en, eo, ep, eq, er, es, jF, aT, et, eu, ev, br, ew, ex int32
	var f, ey, ez, jG, cs, eA, jH, jI, jJ, jK, eB, eC, bs, eD, eE, eF int32
	var bt, eG, eH, aU, eI, eJ, jL, bu, ac, H, jM, eK, jN, jO, jP, jQ int32
	var jR, ct, eL, cu, eM, jS, eN, cv, eO, jT, jU, cw, eP, g, eQ, jV int32
	var eR, jW, eS, jX, jY, I, eT, jZ, eU, j0, eV, j1, j2, eW, cx, eX int32
	var eY, j3, eZ, j4, e0, j5, j6, J, e1, j7, e2, j8, e3, j9, ka, e4 int32
	var as, e5, e6, kb, e7, kc, e8, kd, ke, ad, aV, e9, kf, cy, kg, aW int32
	var fa, fb, kh, ki, kj, fc, y, kk, fd, kl, fe, km, kn, ae, ff, fg int32
	var fh, fi, fj, fk, fl, fm, cz, ko, kp, fn, fo, kq, kr, ks, fp, kt int32
	var fq, cA, fr, fs, ku, cB, kv, aX, ft, fu, kw, kx, ky, fv, z, kz int32
	var fw, kA, fx, kB, kC, n, fy, at, fz, fA, fB, kD, cC, kE, aY, fC int32
	var fD, kF, kG, kH, fE, A, kI, fF, kJ, fG, kK, kL, au, fH, fI, kM int32
	var kN, av, aZ, fJ, fK, cD, cE, fL, fM, af, bv, bw, bx, kO, kP, fN int32
	var t, by, fO, fP, fQ, fR, fS, fT, cF, kQ, fU, fV, kR, kS, kT, fW int32
	var kU, fX, bz, fY, fZ, a0, kV, kW, K, kX, kY, a1, a2, f0, f1, cG int32
	var cH, f2, f3, ag, a3, bA, bB, a4, f4, f5, f6, aw, f7, f8, bC, d int32
	var e, f9, ga, gb, L, a5, N, O, a6, ah, gc, gd, ge, gf, gg, gh int32
	var bD, gi, gj, gk, B, kZ, cI, k0, gl, gm, cJ, gn, a7, gp, cK, gq int32
	var cL, ax, ay, gr, gs, gt, bE, gu, gv, gw, gx, gy, gz, az, bF, bG int32
	var k1, k2, bH, gA, gB, gC, gD, gE, gF, aA, cM, k3, k4, cN, aB, gG int32
	var k5, k6, k7, k8, gH, aC, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR int32
	var cO, gS, bI, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, k9, cP, la int32
	var a8, g3, g4, lb, lc, ld, cQ, g5, P, le, lf, aD, a9, g6, g7, cR int32
	var cS, g8, g9, Q, bJ, ai, bK, cT, aE, ha, hb, hc, hd, he, hf, cU int32
	var hg, hh, hi, hj, k, u, l, hk, bL, hl, hm, hn, ho, hp, hq, aF int32
	var cV, hr, lg, aj, R, lh, hs, li, lj, lk, ll, lm, cW, ht, cX, hu int32
	var ln, hv, cY, hw, lo, lp, cZ, hx, aG, hy, hz, lq, c0, lr, ba, hA int32
	var hB, ls, lt, lu, hC, C, lv, lw, bb, bc, hD, hE, c1, c2, hF, hG int32
	var ak, S, bM, bN, hH, lx, hI, hJ, hK, hL, bd, c3, hM, hN, be, hO int32
	var D, bO, ly, hP, hQ, c4, hR, bf, hS, c5, hT, aH, aI, c6, hU, hV int32
	var hW, bP, hX, hY, hZ, h0, h1, h2, aJ, bQ, bR, lz, lA, bS, h3, h4 int32
	var h5, h6, h7, h8, aK, al, h9, bT, ia, ib, ic, id, ie, ig, ih, T int32
	var ii, ij, ik, il, im, in, c7, c8, c9, da, db, dc, bU, bV, bW, bX int32
	var bY, bZ, io, ip, iq, ir, is, it, iu, b0, iv, iw, b1, ix, iy, b2 int32
	var iz, iA, iB, aL, aM, aN, U, aO, aP, iC, iD, iE, iF, iG, iH, iI int32
	var iJ, iK, iL, b3, iM, iN, b4, iO, iP, bg, b5, lB, lC, lD, b6, iQ int32
	var iR, b7, iS, iT, iU, bh, bi int32
	var lE int64
	var lF, lG, lH, lI float64
	_, _, _, _ = i1, k2, lA, lD
	iV = m.G0
	b = iV - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	dd = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iW
	lE = *(*int64)(unsafe.Add(a, uint32(dd)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = lE
	if l3 == 0 {
		goto ax
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bj < 0 {
		goto e
	}
	if bj == 0 {
		goto ax
	}
	de = l1 + l2<<2
	switch l2 {
	case 0:
		goto bo
	case 1:
		goto ay
	case 2:
		goto bp
	default:
	}
bq:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	bk = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bk + 60491
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bk + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bk + 21592
	iZ = m.G15
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i1 = m.Env.PyErr_Format(m, i0, bk+102398, b)
	a = m.M
f:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if b7 == 0 {
		goto p
	}
	iS = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < iS {
		goto p
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = iT
	if iT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
p:
	iU = m.G1
	Fn4423(m, iU+60484, 137, iU+2220)
	a = m.M
	bh = b
	bi = 0
g:
	m.G0 = bh + 128
	return bi
e:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if b6 == 0 {
		goto f
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < iQ {
		goto f
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = iR
	if iR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	b5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b5 + 60491
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b5 + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b5 + 21592
	lB = m.G15
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	lD = m.Env.PyErr_Format(m, lC, b5+102398, b+32)
	a = m.M
	goto e
br:
	bg = am + 2
	goto c
bs:
	bg = am + 3
	goto c
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	bl = b + 68
	dq = b + 64 | 4
	bm = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	i9 = *(*int32)(unsafe.Add(a, uint32(bm)+92))
	cf = i9
bt:
	V = *(*int32)(unsafe.Add(a, uint32(cf)))
	if V == 0 {
		goto bu
	}
	ja = m.G5
	if V != ja {
		goto bv
	}
bu:
	dr = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	if dr != 0 {
		cf = dr
		goto bt
	}
	cg = 0
	ao = cg
	v = cg
	w = cg
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	du = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < du {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = du + 1
bx:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dv
	jc = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	W = m.Env.PyObject_VectorcallMethod(m, jd, b+64, int32(-2147483647), dv)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dw {
		goto az
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dx
	if dx != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
az:
	if W != 0 {
		goto by
	}
	aF = 145
bz:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cV
	hr = *(*int32)(unsafe.Add(a, uint32(bm)+88))
	lg = m.G17
	if hr == cV {
		al = aF
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(hr)+4))
	R = *(*int32)(unsafe.Add(a, uint32(lg)))
	if aj == R {
		goto q
	}
	lh = *(*int32)(unsafe.Add(a, uint32(R)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(lh)+84))
	if hs&67108864 == 0 {
		goto bA
	}
	li = Fn4445(m, aj, R)
	a = m.M
	cZ = li
aA:
	if cZ == 0 {
		al = aF
		goto i
	}
q:
	hx = m.G1
	Fn4423(m, hx+60484, aF, hx+2220)
	a = m.M
	Fn4424(m, bm, b+124, b+120, b+116)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	hy = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hy {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = hy + 1
bB:
	hz = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[61])))
	c0 = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[62])))
	lr = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, lq, c0, lr)
	a = m.M
	if ba == 0 {
		goto bC
	}
	hA = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hA {
		C = ba
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = hA + 1
	C = ba
aB:
	lv = *(*int32)(unsafe.Add(a, uint32(C)+4))
	lw = m.G28
	if lv == lw {
		goto bD
	}
	ak = C
	S = 0
	bM = bl
	bN = -2147483647
r:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	hH = 0
	lx = Fn4448(m, ak, bM, bN, hH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = lx
	if S == hH {
		goto s
	}
	hI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hI {
		goto s
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hJ
	if hJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
s:
	hK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hK {
		goto aC
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hL
	if hL != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aC:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bd == 0 {
		goto d
	}
	c3 = 0
	Fn4477(m, bd, c3, c3, c3)
	a = m.M
	hM = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hM {
		goto d
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hN
	if hN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
d:
	be = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hO = *(*int32)(unsafe.Add(a, uint32(be)+92))
	D = *(*int32)(unsafe.Add(a, uint32(hO)))
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(hO))) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bO
	if D == bO {
		goto bE
	}
	ly = m.G5
	if D != ly {
		goto bF
	}
bE:
	if D == 0 {
		goto t
	}
	hP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hP {
		goto t
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hQ
	if hQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
t:
	hT = 0
	aH = hT
	aI = hT
	c6 = bO
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aH
	Fn4424(m, be, b+108, b+104, b+100)
	a = m.M
	hU = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hU {
		goto aD
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hV
	if hV != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aD:
	hW = *(*int32)(unsafe.Add(a, uint32(be)+92))
	bP = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = c6
	if bP == 0 {
		goto u
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hX {
		goto u
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hY
	if hY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
u:
	if aI == 0 {
		goto v
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hZ {
		goto v
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = h0
	if h0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
v:
	if aH == 0 {
		goto w
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < h1 {
		goto w
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = h2
	if h2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bR == 0 {
		goto aE
	}
	lz = *(*int32)(unsafe.Add(a, uint32(bR)+20))
	if lz == aJ {
		goto aE
	}
	lA = m.Env.PyException_SetTraceback(m, bR, aJ)
	a = m.M
aE:
	bS = *(*int32)(unsafe.Add(a, uint32(be)+88))
	*(*int32)(unsafe.Add(a, uint32(be)+88)) = bR
	if bS == 0 {
		goto x
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < h3 {
		goto x
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = h4
	if h4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
x:
	if bQ == 0 {
		goto y
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < h5 {
		goto y
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = h6
	if h6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
y:
	if aJ == 0 {
		goto z
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < h7 {
		goto z
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = h8
	if h8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
z:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aK
	al = 148
i:
	h9 = *(*int32)(unsafe.Add(a, uint32(bm)+92))
	bT = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ao
	if bT == 0 {
		goto A
	}
	ia = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ia {
		goto A
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = ib
	if ib != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
A:
	if v == 0 {
		goto B
	}
	ic = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ic {
		goto B
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = id
	if id != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	ie = 0
	if w == ie {
		goto aF
	}
	ig = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ig {
		goto aF
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ih
	T = 0
	if ih != 0 {
		bU = T
		bV = T
		bW = T
		bX = al
		bY = T
		goto C
	}
	ii = T
	ij = T
	ik = w
	il = al
	im = T
	in = T
bH:
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
	c7 = ii
	c8 = ij
	c9 = il
	da = im
	db = in
aG:
	bU = db
	bV = c8
	bW = c7
	bX = c9
	bY = da
C:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bZ == 0 {
		goto D
	}
	io = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < io {
		goto D
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ip
	if ip != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
D:
	iq = bU
	ir = bW
	is = bV
	it = bX
	iu = bY
bI:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if b0 == 0 {
		goto E
	}
	iv = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < iv {
		goto E
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = iw
	if iw != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
E:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if b1 == 0 {
		goto F
	}
	ix = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ix {
		goto F
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = iy
	if iy != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
F:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b2 == 0 {
		goto G
	}
	iz = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < iz {
		goto G
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = iA
	if iA != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
G:
	iB = m.G1
	Fn4423(m, iB+60484, it, iB+2220)
	a = m.M
	aL = iq
	aM = ir
	aN = is
	U = b
	aO = 0
	aP = iu
aH:
	if W == 0 {
		goto H
	}
	iC = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < iC {
		goto H
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = iD
	if iD != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
H:
	if aP == 0 {
		goto I
	}
	iE = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < iE {
		goto I
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = iF
	if iF != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
I:
	if aL == 0 {
		goto J
	}
	iG = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < iG {
		goto J
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = iH
	if iH != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
J:
	if aM == 0 {
		goto K
	}
	iI = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < iI {
		goto K
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = iJ
	if iJ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
K:
	if aN == 0 {
		goto L
	}
	iK = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < iK {
		goto L
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = iL
	if iL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
L:
	b3 = *(*int32)(unsafe.Add(a, uint32(U)+56))
	if b3 == 0 {
		goto M
	}
	iM = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < iM {
		goto M
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = iN
	if iN != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
M:
	b4 = *(*int32)(unsafe.Add(a, uint32(U)+60))
	if b4 == 0 {
		bh = U
		bi = aO
		goto g
	}
	iO = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < iO {
		bh = U
		bi = aO
		goto g
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = iP
	if iP != 0 {
		bh = U
		bi = aO
		goto g
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	bh = U
	bi = aO
	goto g
aI:
	dl = (2 - l2) & 3
	if dl == 0 {
		ce = l2
		goto bJ
	}
	cc = l2
	cd = b + 56 + l2<<2
	dm = dl
bK:
	i4 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if i4 == 0 {
		bg = cc
		goto c
	}
	dn = cc + 1
	do = dm + -1
	if do != 0 {
		cc = dn
		cd = cd + 4
		dm = do
		goto bK
	}
	ce = dn
bJ:
	if uint32(l2+1) < 3 {
		goto h
	}
	am = ce
	an = b + 56 + ce<<2
bL:
	i5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if i5 == 0 {
		bg = am
		goto c
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(an+4)))
	if i6 != 0 {
		goto bM
	}
	bg = am + 1
	goto c
bo:
	i2 = m.G1
	dk = 0
	i3 = Fn4566(m, l3, de, b+64, b+56, l2, bj, i2+60491, dk)
	a = m.M
	if i3 < dk {
		goto e
	}
	goto aI
ax:
	if l2 != 2 {
		goto bq
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l1)))
	di = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < di {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = di + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < dj {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = dj + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cb
	goto h
ay:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dg = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < dg {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = dg + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b9
	iX = m.G1
	dh = 0
	iY = Fn4566(m, l3, de, b+64, b+56, l2, bj, iX+60491, dh)
	a = m.M
	if iY < dh {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto aI
bp:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	df = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < df {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = df + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b8
	goto ay
bM:
	i7 = *(*int32)(unsafe.Add(a, uint32(an+8)))
	if i7 == 0 {
		goto br
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(an+12)))
	if i8 == 0 {
		goto bs
	}
	dp = am + 4
	if dp != 2 {
		am = dp
		an = an + 16
		goto bL
	}
	goto h
bv:
	ds = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ds {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ds + 1
bR:
	ch = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < dt {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = dt + 1
bS:
	jb = m.Env.PyException_GetTraceback(m, V)
	a = m.M
	ao = V
	v = ch
	w = jb
	goto bw
aF:
	dc = 0
	bU = dc
	bV = dc
	bW = dc
	bX = al
	bY = ie
	goto C
by:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = o
	dy = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dy {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dy + 1
bT:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dz
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	r = m.Env.PyObject_VectorcallMethod(m, jf, b+64, int32(-2147483647), dz)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dA {
		goto aJ
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dB
	if dB != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aJ:
	if r == 0 {
		aF = 146
		goto bz
	}
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dC
	if v == dC {
		goto N
	}
	dD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dD {
		goto N
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dE
	if dE != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	if ao == 0 {
		goto O
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dF {
		goto O
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dG
	if dG != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
O:
	if w == 0 {
		goto P
	}
	dH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dH {
		goto P
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dI
	if dI != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
P:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dJ
	dK = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[61])))
	ci = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[63])))
	jh = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, jg, ci, jh)
	a = m.M
	if aQ == dJ {
		goto bU
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dL {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dL + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aQ
	E = aQ
bW:
	jl = *(*int32)(unsafe.Add(a, uint32(E)+4))
	jm = m.G28
	if jl == jm {
		goto bX
	}
	F = 0
	bn = bl
	X = E
	bo = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	dS = 0
	x = Fn4448(m, X, bn, bo, dS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = x
	if F == dS {
		goto R
	}
	dT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dT {
		goto R
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dU
	if dU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
R:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dW {
		goto aK
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dX
	if dX != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if x != 0 {
		goto bY
	}
	dY = dV
bZ:
	dZ = dY
	d0 = 150
b0:
	d1 = 0
	iq = dZ
	ir = d1
	is = d1
	it = d0
	iu = r
	goto bI
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	jn = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[64])))
	d2 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < d2 {
		d3 = cm
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = d2 + 1
	jo = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[64])))
	d3 = jp
b1:
	c = d3
	h = 0
j:
	ar = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jq = *(*int32)(unsafe.Add(a, uint32(ar)+92))
	cn = jq
b2:
	Y = *(*int32)(unsafe.Add(a, uint32(cn)))
	if Y == 0 {
		goto b3
	}
	jr = m.G5
	if Y != jr {
		goto b4
	}
b3:
	d4 = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	if d4 != 0 {
		cn = d4
		goto b2
	}
	co = 0
	Z = co
	i = co
	j = co
b5:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d7
	d8 = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[61])))
	cq = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[65])))
	ju = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, jt, cq, ju)
	a = m.M
	if aR == d7 {
		goto b6
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < d9 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = d9 + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aR
	aa = aR
b8:
	jy = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[66])))
	jz = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(jz)+72))
	if ec == 0 {
		goto b9
	}
	jA = m.T0[ec].(func(*base.Module, int32, int32) int32)(m, aa, eb)
	a = m.M
	s = jA
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	if s == 0 {
		goto k
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ed {
		goto aL
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ee
	if ee != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aL:
	jC = *(*int32)(unsafe.Add(a, uint32(s)+4))
	jD = m.G28
	if jC == jD {
		goto cb
	}
	aS = s
	ab = 0
	ej = -2147483645
	ek = dq
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	jE = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	if G == 0 {
		aT = ab
		goto cd
	}
	el = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < el {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = el + 1
ce:
	em = m.Env.PyObject_Vectorcall(m, aS, ek, ej, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = em
	if ab == 0 {
		goto S
	}
	en = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < en {
		goto S
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eo
	if eo != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ep = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ep {
		goto aM
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eq
	if eq != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	er = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < er {
		goto aN
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = es
	if es != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	if em != 0 {
		goto cf
	}
	jF = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aT = jF
cd:
	if aT == 0 {
		goto k
	}
	et = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < et {
		goto k
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eu
	if eu != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
k:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ev
	br = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if br == ev {
		goto l
	}
	ew = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ew {
		goto l
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = ex
	if ex != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
l:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eC
	bs = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bs == eC {
		goto T
	}
	eD = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < eD {
		goto T
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = eE
	if eE != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
T:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eF
	bt = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bt == eF {
		goto U
	}
	eG = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < eG {
		goto U
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = eH
	if eH != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
U:
	aU = ar + 92
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(ar)+88))
	jL = m.G55
	bu = 154
	if eJ == eI {
		k = h
		u = aU
		l = bu
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	H = *(*int32)(unsafe.Add(a, uint32(jL)))
	if ac == H {
		goto V
	}
	jM = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(jM)+84))
	if eK&67108864 == 0 {
		goto cg
	}
	jN = Fn4445(m, ac, H)
	a = m.M
	cw = jN
aO:
	if cw == 0 {
		k = h
		u = aU
		l = bu
		goto b
	}
V:
	eP = m.G1
	Fn4423(m, eP+60484, 154, eP+2220)
	a = m.M
	Fn4424(m, ar, b+116, b+120, b+112)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eQ {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eQ + 1
ch:
	jV = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[68])))
	jW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(jW)+72))
	if eS == 0 {
		goto ci
	}
	jX = m.T0[eS].(func(*base.Module, int32, int32) int32)(m, p, eR)
	a = m.M
	I = jX
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
	eT = 157
	if I == 0 {
		f6 = eT
		goto aP
	}
	jZ = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[69])))
	j0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(j0)+76))
	if eV == 0 {
		goto ck
	}
	j1 = m.T0[eV].(func(*base.Module, int32, int32, int32) int32)(m, g, eU, I)
	a = m.M
	eW = j1
cl:
	cx = 0
	if eW < cx {
		d = eT
		e = cx
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eX {
		goto aQ
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eY
	if eY != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aQ:
	j3 = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[68])))
	j4 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(j4)+72))
	if e0 == 0 {
		goto cm
	}
	j5 = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, o, eZ)
	a = m.M
	J = j5
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	e1 = 158
	if J == 0 {
		d = e1
		e = cx
		goto a
	}
	j7 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[70])))
	j8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(j8)+76))
	if e3 == 0 {
		goto co
	}
	j9 = m.T0[e3].(func(*base.Module, int32, int32, int32) int32)(m, g, e2, J)
	a = m.M
	e4 = j9
cp:
	as = 0
	if e4 < as {
		d = e1
		e = as
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e5 {
		goto aR
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e6
	if e6 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aR:
	kb = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[71])))
	kc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(kc)+72))
	if e8 == 0 {
		goto cq
	}
	kd = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, g, e7)
	a = m.M
	ad = kd
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ad
	aV = 160
	if ad == 0 {
		d = aV
		e = as
		goto a
	}
	e9 = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[61])))
	cy = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[71])))
	kg = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, kf, cy, kg)
	a = m.M
	if aW == 0 {
		goto cs
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fa {
		y = aW
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = fa + 1
	y = aW
aS:
	kk = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[72])))
	kl = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(kl)+72))
	if fe == 0 {
		goto ct
	}
	km = m.T0[fe].(func(*base.Module, int32, int32) int32)(m, y, fd)
	a = m.M
	ae = km
cu:
	if ae == 0 {
		f9 = y
		ga = aV
		gb = as
		goto aT
	}
	ff = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ff {
		goto aU
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fg
	if fg != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aU:
	fh = 0
	fi = Fn4567(m, ad, ae)
	a = m.M
	if fh <= fi {
		goto cv
	}
	L = 0
	a5 = aV
	N = ae
	O = fh
m:
	a6 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	if N == ah {
		goto W
	}
	gc = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gc {
		goto W
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gd
	if gd != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
W:
	if L == 0 {
		goto X
	}
	ge = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ge {
		goto X
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gf
	if gf != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
X:
	if O == 0 {
		goto Y
	}
	gg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gg {
		goto Y
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gh
	if gh != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Y:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bD == 0 {
		goto Z
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gi {
		goto Z
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gj
	if gj != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
Z:
	gk = *(*int32)(unsafe.Add(a, uint32(a6)+92))
	B = *(*int32)(unsafe.Add(a, uint32(gk)))
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(gk))) = kZ
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cI
	if B == cI {
		goto cw
	}
	k0 = m.G5
	if B != k0 {
		goto cx
	}
cw:
	if B == 0 {
		goto aa
	}
	gl = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gl {
		goto aa
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gm
	if gm != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aa:
	gq = 0
	cL = cI
	ax = gq
	ay = gq
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	Fn4424(m, a6, b+88, b+92, b+96)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gr {
		goto aV
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gs
	if gs != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aV:
	gt = *(*int32)(unsafe.Add(a, uint32(a6)+92))
	bE = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = cL
	if bE == 0 {
		goto ab
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gu {
		goto ab
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gv
	if gv != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
ab:
	if ay == 0 {
		goto ac
	}
	gw = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gw {
		goto ac
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gx
	if gx != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ac:
	if ax == 0 {
		goto ad
	}
	gy = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gy {
		goto ad
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gz
	if gz != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ad:
	az = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bG == 0 {
		goto aW
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(bG)+20))
	if k1 == az {
		goto aW
	}
	k2 = m.Env.PyException_SetTraceback(m, bG, az)
	a = m.M
aW:
	bH = *(*int32)(unsafe.Add(a, uint32(a6)+88))
	*(*int32)(unsafe.Add(a, uint32(a6)+88)) = bG
	if bH == 0 {
		goto ae
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gA {
		goto ae
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gB
	if gB != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
ae:
	if bF == 0 {
		goto af
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gC {
		goto af
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gD
	if gD != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
af:
	if az == 0 {
		goto ag
	}
	gE = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gE {
		goto ag
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gF
	if gF != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ag:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	k = h
	u = aU
	l = a5
b:
	hk = *(*int32)(unsafe.Add(a, uint32(u)))
	bL = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = Z
	if bL == 0 {
		goto ah
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hl {
		goto ah
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hm
	if hm != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ah:
	if j == 0 {
		goto ai
	}
	hn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hn {
		goto ai
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ho
	if ho != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ai:
	if i == 0 {
		c7 = c
		c8 = k
		c9 = l
		da = r
		db = x
		goto aG
	}
	hp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hp {
		c7 = c
		c8 = k
		c9 = l
		da = r
		db = x
		goto aG
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hq
	if hq != 0 {
		bU = x
		bV = k
		bW = c
		bX = l
		bY = r
		goto C
	}
	ii = c
	ij = k
	ik = i
	il = l
	im = r
	in = x
	goto bH
bU:
	dM = m.Env.PyErr_Occurred(m)
	a = m.M
	if dM == 0 {
		goto aX
	}
	ji = m.G17
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = m.Env.PyErr_GivenExceptionMatches(m, dM, jj)
	a = m.M
	if jk != 0 {
		goto cz
	}
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dN
	dY = dN
	goto bZ
aX:
	cj = Fn4447(m, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cj
	if cj != 0 {
		E = cj
		goto bW
	}
	dZ = 0
	d0 = 150
	goto b0
cz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aX
bX:
	ap = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dO {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dO + 1
cA:
	dP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dP {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dP + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aq
	ck = 2
	cl = b + 64
	dQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dQ {
		F = ap
		bn = cl
		X = aq
		bo = ck
		goto Q
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dR
	if dR != 0 {
		F = ap
		bn = cl
		X = aq
		bo = ck
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	F = ap
	bn = cl
	X = aq
	bo = ck
	goto Q
aY:
	k = f
	u = hi
	l = hj
	goto b
aZ:
	le = *(*int32)(unsafe.Add(a, uint32(P)+4))
	lf = m.G28
	if le == lf {
		goto cC
	}
	Q = 0
	bJ = bl
	ai = P
	bK = -2147483648
aj:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	aE = Fn4448(m, ai, bJ, bK, cT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aE
	if Q == cT {
		goto ak
	}
	ha = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ha {
		goto ak
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hb
	if hb != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	hc = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hc {
		goto a0
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hd
	if hd != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a0:
	he = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = he
	hf = 174
	if aE == he {
		hi = aB
		hj = hf
		goto aY
	}
	cU = 0
	Fn4477(m, aE, cU, cU, cU)
	a = m.M
	hg = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hg {
		goto a1
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = hh
	if hh != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	k = f
	u = aB
	l = hf
	goto b
cD:
	g5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(g5))) = g0 + 1
	aL = x
	aM = c
	aN = f
	U = b
	aO = g5
	aP = r
	goto aH
a2:
	g1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g1
	g2 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[61])))
	cP = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[62])))
	la = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, k9, cP, la)
	a = m.M
	if a8 == g1 {
		goto cE
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < g3 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = g3 + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a8
	P = a8
	goto aZ
cG:
	if cO != 0 {
		goto a2
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aB)))
	bI = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = Z
	if bI == 0 {
		goto al
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gT {
		goto al
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = gU
	if gU != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
al:
	if j == 0 {
		goto am
	}
	gV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gV {
		goto am
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gW
	if gW != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
am:
	if i == 0 {
		goto an
	}
	gX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gX {
		goto an
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gY
	if gY != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
an:
	gZ = m.G5
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if g0 <= 1073741823 {
		goto cD
	}
	aL = x
	aM = c
	aN = f
	U = b
	aO = gZ
	aP = r
	goto aH
b4:
	d5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < d5 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = d5 + 1
cH:
	cp = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < d6 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = d6 + 1
cI:
	js = m.Env.PyException_GetTraceback(m, Y)
	a = m.M
	Z = Y
	i = js
	j = cp
	goto b5
ao:
	goto cG
cJ:
	gJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gJ {
		goto a3
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gK
	if gK != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a3:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gL
	if j == gL {
		goto ap
	}
	gM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gM {
		goto ap
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gN
	if gN != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ap:
	if Z == 0 {
		goto aq
	}
	gO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gO {
		goto aq
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gP
	if gP != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aq:
	if i == 0 {
		c = aC
		h = f
		goto j
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gQ {
		c = aC
		h = f
		goto j
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gR
	if gR != 0 {
		c = aC
		h = f
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	c = aC
	h = f
	goto j
a4:
	hi = ar + 92
	hj = gI
	goto aY
cK:
	aC = Fn4586(m, c, f, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aC
	if aC != 0 {
		goto cJ
	}
	gI = 176
	goto a4
a5:
	aB = ar + 92
	if c == cN {
		goto a2
	}
	gG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k5 = m.G25
	if gG != k5 {
		goto cL
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cO = k6 & 1
	goto ao
ar:
	if cM == 0 {
		goto cK
	}
	k3 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[64])))
	cN = k4
	goto a5
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	goto l
b6:
	ea = m.Env.PyErr_Occurred(m)
	a = m.M
	if ea == 0 {
		goto cM
	}
	jv = m.G17
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	jx = m.Env.PyErr_GivenExceptionMatches(m, ea, jw)
	a = m.M
	if jx == 0 {
		goto a6
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cM:
	cr = Fn4447(m, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cr
	if cr == 0 {
		goto a6
	}
	aa = cr
	goto b8
b9:
	jB = m.Env.PyObject_GetAttr(m, aa, eb)
	a = m.M
	s = jB
	goto ca
cf:
	f = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if h == 0 {
		goto as
	}
	ey = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ey {
		goto as
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ez
	if ez != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	jG = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[64])))
	if f == cs {
		cN = cs
		goto a5
	}
	eA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jH = m.G25
	if eA != jH {
		goto cN
	}
	jI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cM = jI & 1
	goto ar
cb:
	bp = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ef {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = ef + 1
cO:
	eg = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < eg {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = eg + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bq
	eh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eh {
		goto a7
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ei
	if ei != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a7:
	aS = bq
	ab = bp
	ej = 4
	ek = b + 64
	goto cc
cN:
	jJ = m.G22
	if eA == jJ {
		lF = *(*float64)(unsafe.Add(a, uint32(f)+8))
		cM = base.F64_eq(lF, float64(0))
		goto ar
	}
	jK = m.Env.PyObject_RichCompare(m, f, cs, int32(2))
	a = m.M
	eB = Fn4564(m, jK)
	a = m.M
	if 0 <= eB {
		cM = eB
		goto ar
	}
	gI = 169
	goto a4
cg:
	jO = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+84))
	if -1 < jP {
		goto n
	}
	if -1 < eK {
		goto n
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	if jQ&1073741824 == 0 {
		goto n
	}
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(H)+87)))
	if jR&64 == 0 {
		goto n
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ac)+172))
	if ct == 0 {
		goto cQ
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	if eL < 1 {
		k = h
		u = aU
		l = bu
		goto b
	}
	cu = ct + 16
	eM = eL
cR:
	jS = *(*int32)(unsafe.Add(a, uint32(cu)))
	if jS == H {
		goto V
	}
	eN = eM + -1
	if eN == 0 {
		k = h
		u = aU
		l = bu
		goto b
	}
	cu = cu + 4
	eM = eN
	goto cR
n:
	jU = m.Env.PyErr_GivenExceptionMatches(m, ac, H)
	a = m.M
	cw = jU
	goto aO
cQ:
	cv = ac
cS:
	if cv == 0 {
		goto cT
	}
	eO = *(*int32)(unsafe.Add(a, uint32(cv)+128))
	if eO != H {
		cv = eO
		goto cS
	}
	goto V
cT:
	jT = m.G20
	cw = base.B2i32(H == jT)
	goto aO
ci:
	jY = m.Env.PyObject_GetAttr(m, p, eR)
	a = m.M
	I = jY
	goto cj
aT:
	L = f9
	a5 = ga
	N = 0
	O = gb
	goto m
a:
	f9 = 0
	ga = d
	gb = e
	goto aT
a8:
	bC = 0
	Fn4477(m, g, bC, bC, bC)
	a = m.M
	d = 167
	e = bC
	goto a
a9:
	d = 164
	e = 0
	goto a
cU:
	aw = 0
	Fn4477(m, a4, aw, aw, aw)
	a = m.M
	f7 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < f7 {
		d = a0
		e = aw
		goto a
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = f8
	if f8 != 0 {
		d = a0
		e = aw
		goto a
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	d = a0
	e = aw
	goto a
aP:
	d = f6
	e = 0
	goto a
ck:
	j2 = m.Env.PyObject_SetAttr(m, g, eU, I)
	a = m.M
	eW = j2
	goto cl
cm:
	j6 = m.Env.PyObject_GetAttr(m, o, eZ)
	a = m.M
	J = j6
	goto cn
co:
	ka = m.Env.PyObject_SetAttr(m, g, e2, J)
	a = m.M
	e4 = ka
	goto cp
cq:
	ke = m.Env.PyObject_GetAttr(m, g, e7)
	a = m.M
	ad = ke
	goto cr
cs:
	fb = m.Env.PyErr_Occurred(m)
	a = m.M
	if fb == 0 {
		goto cV
	}
	kh = m.G17
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = m.Env.PyErr_GivenExceptionMatches(m, fb, ki)
	a = m.M
	if kj == 0 {
		d = aV
		e = as
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cV:
	fc = Fn4447(m, cy)
	a = m.M
	if fc == 0 {
		d = aV
		e = as
		goto a
	}
	y = fc
	goto aS
ct:
	kn = m.Env.PyObject_GetAttr(m, y, fd)
	a = m.M
	ae = kn
	goto cu
cv:
	fj = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fj {
		goto ba
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fk
	if fk != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fl = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fl {
		goto bb
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fm
	if fm != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bb:
	if fi != 0 {
		cz = 0
		ko = m.G5
		Fn4477(m, g, cz, cz, ko)
		a = m.M
		d = 161
		e = cz
		goto a
	}
	kp = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[64])))
	if c == fn {
		goto cW
	}
	fo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kq = m.G25
	if fo != kq {
		goto cX
	}
	kr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cA = kr & 1
bc:
	if cA == 0 {
		goto a8
	}
cW:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fr
	fs = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[61])))
	cB = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[65])))
	kv = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	aX = m.Env.X_PyDict_GetItem_KnownHash(m, ku, cB, kv)
	a = m.M
	if aX == fr {
		goto cY
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ft {
		z = aX
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = ft + 1
	z = aX
bd:
	kz = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[73])))
	kA = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(kA)+72))
	if fx == 0 {
		goto cZ
	}
	kB = m.T0[fx].(func(*base.Module, int32, int32) int32)(m, z, fw)
	a = m.M
	n = kB
c0:
	fy = 0
	at = 164
	if n != 0 {
		goto c1
	}
	L = z
	a5 = at
	N = fy
	O = 0
	goto m
cX:
	ks = m.G22
	if fo == ks {
		lG = *(*float64)(unsafe.Add(a, uint32(c)+8))
		cA = base.F64_eq(lG, float64(0))
		goto bc
	}
	fp = 0
	kt = m.Env.PyObject_RichCompare(m, c, fn, int32(2))
	a = m.M
	fq = Fn4564(m, kt)
	a = m.M
	if fp <= fq {
		cA = fq
		goto bc
	}
	d = 164
	e = fp
	goto a
cY:
	fu = m.Env.PyErr_Occurred(m)
	a = m.M
	if fu == 0 {
		goto c2
	}
	kw = m.G17
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	ky = m.Env.PyErr_GivenExceptionMatches(m, fu, kx)
	a = m.M
	if ky == 0 {
		goto a9
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c2:
	fv = Fn4447(m, cB)
	a = m.M
	if fv == 0 {
		goto a9
	}
	z = fv
	goto bd
cZ:
	kC = m.Env.PyObject_GetAttr(m, z, fw)
	a = m.M
	n = kC
	goto c0
c1:
	fz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fz {
		goto be
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fA
	if fA != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
be:
	fB = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[61])))
	cC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[65])))
	kE = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, kD, cC, kE)
	a = m.M
	if aY == 0 {
		goto c3
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fC {
		A = aY
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = fC + 1
	A = aY
bf:
	kI = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[74])))
	kJ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(kJ)+72))
	if fG == 0 {
		goto c4
	}
	kK = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, A, fF)
	a = m.M
	au = kK
c5:
	if au == 0 {
		L = A
		a5 = at
		N = fy
		O = n
		goto m
	}
	fH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fH {
		goto bg
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fI
	if fI != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bg:
	kM = *(*int32)(unsafe.Add(a, uint32(n)+4))
	kN = m.G28
	if kM == kN {
		goto c6
	}
	af = n
	bv = -2147483645
	bw = dq
	bx = 0
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	kO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kP
	fN = 0
	t = Fn4448(m, af, bw, bv, fN)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if by == fN {
		goto au
	}
	fO = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fO {
		goto au
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fP
	if fP != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fQ {
		goto bh
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fR
	if fR != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bh:
	fS = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fS {
		goto bi
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fT
	if fT != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bi:
	cF = 0
	if t == cF {
		d = at
		e = cF
		goto a
	}
	kQ = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[64])))
	if t != fU {
		goto c7
	}
	bz = 1
av:
	fY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fY {
		goto bj
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fZ
	if fZ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bj:
	if bz == 0 {
		goto a8
	}
	a0 = 165
	kV = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[62])))
	K = Fn4427(m, kW)
	a = m.M
	if K == 0 {
		d = a0
		e = cF
		goto a
	}
	kX = *(*int32)(unsafe.Add(a, uint32(K)+4))
	kY = m.G28
	if kX == kY {
		goto c8
	}
	ag = K
	a3 = 0
	bA = bl
	bB = -2147483647
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3
	a4 = Fn4448(m, ag, bA, bB, 0)
	a = m.M
	Fn4405(m, a3)
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < f4 {
		goto bk
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = f5
	if f5 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bk:
	if a4 != 0 {
		goto cU
	}
	f6 = a0
	goto aP
c3:
	fD = m.Env.PyErr_Occurred(m)
	a = m.M
	if fD == 0 {
		goto c9
	}
	kF = m.G17
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = m.Env.PyErr_GivenExceptionMatches(m, fD, kG)
	a = m.M
	if kH == 0 {
		d = at
		e = n
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c9:
	fE = Fn4447(m, cC)
	a = m.M
	if fE == 0 {
		d = at
		e = n
		goto a
	}
	A = fE
	goto bf
c4:
	kL = m.Env.PyObject_GetAttr(m, A, fF)
	a = m.M
	au = kL
	goto c5
c6:
	av = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = av
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fJ {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = fJ + 1
da:
	fK = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fK {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fK + 1
db:
	cD = 4
	cE = b + 64
	fL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fL {
		af = aZ
		bv = cD
		bw = cE
		bx = av
		goto at
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fM
	if fM != 0 {
		af = aZ
		bv = cD
		bw = cE
		bx = av
		goto at
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	af = aZ
	bv = cD
	bw = cE
	bx = av
	goto at
c7:
	fV = *(*int32)(unsafe.Add(a, uint32(t)+4))
	kR = m.G25
	if fV == kR {
		kS = *(*int32)(unsafe.Add(a, uint32(t)+8))
		bz = kS & 1
		goto av
	}
	kT = m.G22
	if fV == kT {
		lH = *(*float64)(unsafe.Add(a, uint32(t)+8))
		bz = base.F64_eq(lH, float64(0))
		goto av
	}
	fW = 0
	kU = m.Env.PyObject_RichCompare(m, t, fU, int32(2))
	a = m.M
	fX = Fn4564(m, kU)
	a = m.M
	if fW <= fX {
		bz = fX
		goto av
	}
	L = fW
	a5 = at
	N = t
	O = 0
	goto m
c8:
	a1 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	f0 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < f0 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = f0 + 1
dc:
	f1 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < f1 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = f1 + 1
dd:
	cG = 2
	cH = b + 64
	f2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < f2 {
		ag = a1
		a3 = a2
		bA = cH
		bB = cG
		goto aw
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = f3
	if f3 != 0 {
		ag = a1
		a3 = a2
		bA = cH
		bB = cG
		goto aw
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	ag = a1
	a3 = a2
	bA = cH
	bB = cG
	goto aw
cx:
	cJ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < gn {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = gn + 1
de:
	a7 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if a7 != 0 {
		goto df
	}
	cK = 0
bl:
	cL = B
	ax = cK
	ay = cJ
	goto cy
df:
	gp = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gp {
		cK = a7
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = gp + 1
	cK = a7
	goto bl
cL:
	k7 = m.G22
	if gG == k7 {
		lI = *(*float64)(unsafe.Add(a, uint32(c)+8))
		cO = base.F64_eq(lI, float64(0))
		goto ao
	}
	k8 = m.Env.PyObject_RichCompare(m, c, cN, int32(2))
	a = m.M
	gH = Fn4564(m, k8)
	a = m.M
	if 0 <= gH {
		cO = gH
		goto ao
	}
	k = f
	u = aB
	l = 173
	goto b
cE:
	g4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g4 == 0 {
		goto bm
	}
	lb = m.G17
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	ld = m.Env.PyErr_GivenExceptionMatches(m, g4, lc)
	a = m.M
	if ld != 0 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	k = f
	u = aB
	l = 174
	goto b
bm:
	cQ = Fn4447(m, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cQ
	if cQ != 0 {
		P = cQ
		goto aZ
	}
	k = f
	u = aB
	l = 174
	goto b
dg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bm
cC:
	aD = *(*int32)(unsafe.Add(a, uint32(P)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	g6 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < g6 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = g6 + 1
dh:
	g7 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < g7 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = g7 + 1
di:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	cR = 1
	cS = b + 64
	g8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < g8 {
		Q = a9
		bJ = cS
		ai = aD
		bK = cR
		goto aj
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = g9
	if g9 != 0 {
		Q = a9
		bJ = cS
		ai = aD
		bK = cR
		goto aj
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	Q = a9
	bJ = cS
	ai = aD
	bK = cR
	goto aj
bA:
	lj = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	lk = *(*int32)(unsafe.Add(a, uint32(lj)+84))
	if -1 < lk {
		goto o
	}
	if -1 < hs {
		goto o
	}
	ll = *(*int32)(unsafe.Add(a, uint32(aj)+84))
	if ll&1073741824 == 0 {
		goto o
	}
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(R)+87)))
	if lm&64 == 0 {
		goto o
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aj)+172))
	if cW == 0 {
		goto dj
	}
	ht = *(*int32)(unsafe.Add(a, uint32(cW)+8))
	if ht < 1 {
		al = aF
		goto i
	}
	cX = cW + 16
	hu = ht
dk:
	ln = *(*int32)(unsafe.Add(a, uint32(cX)))
	if ln == R {
		goto q
	}
	hv = hu + -1
	if hv == 0 {
		al = aF
		goto i
	}
	cX = cX + 4
	hu = hv
	goto dk
o:
	lp = m.Env.PyErr_GivenExceptionMatches(m, aj, R)
	a = m.M
	cZ = lp
	goto aA
dj:
	cY = aj
dl:
	if cY == 0 {
		goto dm
	}
	hw = *(*int32)(unsafe.Add(a, uint32(cY)+128))
	if hw != R {
		cY = hw
		goto dl
	}
	goto q
dm:
	lo = m.G20
	cZ = base.B2i32(R == lo)
	goto aA
bC:
	hB = m.Env.PyErr_Occurred(m)
	a = m.M
	if hB == 0 {
		goto dn
	}
	ls = m.G17
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	lu = m.Env.PyErr_GivenExceptionMatches(m, hB, lt)
	a = m.M
	if lu == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dn:
	hC = Fn4447(m, c0)
	a = m.M
	if hC == 0 {
		goto d
	}
	C = hC
	goto aB
bD:
	bb = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(C)+12))
	hD = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hD {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = hD + 1
do:
	hE = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hE {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = hE + 1
dp:
	c1 = 2
	c2 = b + 64
	hF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hF {
		ak = bb
		S = bc
		bM = c2
		bN = c1
		goto r
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hG
	if hG != 0 {
		ak = bb
		S = bc
		bM = c2
		bN = c1
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	ak = bb
	S = bc
	bM = c2
	bN = c1
	goto r
bF:
	c4 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < hR {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = hR + 1
dq:
	bf = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if bf != 0 {
		goto dr
	}
	c5 = 0
bn:
	aH = c5
	aI = c4
	c6 = D
	goto bG
dr:
	hS = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hS {
		c5 = bf
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = hS + 1
	c5 = bf
	goto bn
}
func Fn9516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b7, j7, b, i, db, j8, S, bo, T, b8, dc, dd, b9, de, j9, df int32
	var ka, kb, bp, ca, dg, kc, dh, di, dj, cb, dk, kd, dl, ke, aK, dm int32
	var kf, kg, kh, ki, kj, kk, kl, dn, do, cc, km, bq, kn, dp, dq, dr int32
	var cd, ds, ko, dt, ce, du, kp, aL, dv, kq, kr, ks, kt, ku, kv, kw int32
	var dw, dx, dy, dz, dA, f, dB, kx, ky, kz, a5, kA, dC, kB, kC, cf int32
	var kD, dD, U, kE, kF, kG, kH, kI, br, dE, dF, kJ, dG, kK, bs, cg int32
	var dH, dI, dJ, dK, a6, dL, ch, ci, cj, kL, kM, dM, dN, kN, ck, kO int32
	var dO, V, kP, kQ, kR, kS, kT, bt, dP, dQ, kU, kV, kW, kX, kY, dR int32
	var kZ, k0, k1, k2, k3, dS, k4, k5, k6, k7, W, k8, k9, la, lb, lc int32
	var bu, dT, dU, cl, cm, al, dV, ld, le, am, aM, dW, lf, lg, lh, li int32
	var lj, lk, ll, dX, dY, dZ, d0, d1, d2, lm, d3, ln, lo, lp, an, d4 int32
	var lq, lr, ls, d5, d6, d7, d8, d9, cn, lt, a7, ea, a8, eb, ec, lu int32
	var aN, ed, ee, ef, lv, lw, lx, ly, lz, co, lA, c, eg, eh, lB, ei int32
	var lC, cp, lD, a9, ej, ek, lE, lF, lG, el, cq, X, lH, lI, lJ, lK int32
	var em, en, eo, ep, eq, er, lL, es, lM, et, eu, lN, lO, ev, lP, ew int32
	var lQ, ex, lR, lS, bv, d, e, ey, w, lT, cr, ay, lU, ez, cs, eA int32
	var ct, eB, lV, Y, g, h, eC, eD, lW, lX, lY, eE, eF, eG, eH, eI int32
	var lZ, cu, l5, ba, eJ, eK, l6, l7, l8, cv, ao, eL, l9, cw, ma, bb int32
	var eM, eN, mb, mc, md, eO, Z, me, eP, mf, eQ, mg, mh, C, eR, eS int32
	var eT, eU, mi, mj, eV, bc, eW, cx, eX, eY, eZ, bw, mk, ml, bx, by int32
	var e0, e1, e2, e3, aO, bd, e4, e5, be, e6, e7, e8, e9, fa, fb, fc int32
	var fd, fe, ff, mm, cy, mn, bf, fg, fh, mo, mp, mq, fi, aa, mr, ms int32
	var bz, cz, fj, fk, fl, fm, bg, fn, fo, fp, mt, bA, fq, fr, fs, ft int32
	var fu, bB, fv, fw, ap, mu, cA, az, mv, fx, cB, fy, cC, fz, mw, aq int32
	var q, o, fA, mx, cD, my, bh, fB, fC, mz, mA, mB, cE, ar, mC, fD int32
	var mD, fE, mE, mF, L, fF, fG, mG, mH, bC, cF, fH, fI, fJ, fK, bi int32
	var N, fL, fM, mI, as, fN, fO, fP, fQ, fR, fS, fT, fU, fV, cG, fW int32
	var fX, fY, fZ, f0, f1, f2, f3, f4, f5, bD, f6, f7, f8, f9, ga, bE int32
	var gb, gc, p, bF, gd, ge, gf, gg, mJ, bj, aA, at, mK, gh, mL, mM int32
	var mN, mO, mP, cH, gi, cI, gj, mQ, gk, cJ, gl, mR, mS, cK, gm, D int32
	var gn, mT, mU, mV, gp, gq, mW, gr, mX, mY, mZ, gs, gt, m0, m1, m2 int32
	var aP, m3, m4, aB, gu, m5, m6, bG, gv, gw, gx, gy, gz, gA, gB, gC int32
	var gD, gE, gF, bH, gG, gH, gI, bI, gJ, gK, gL, bJ, bK, gM, gN, m7 int32
	var gO, aC, au, m8, gP, m9, na, nb, nc, nd, cL, gQ, cM, gR, ne, gS int32
	var cN, gT, nf, ng, cO, bL, nh, cP, ni, bk, gU, gV, nj, nk, nl, gW int32
	var ab, nm, gX, nn, gY, no, np, E, cQ, gZ, g0, g1, nq, nr, bM, O int32
	var g2, cR, g3, g4, g5, ns, nt, nu, nv, g6, g7, g8, g9, ha, hb, bN int32
	var nw, nx, av, ny, hc, nz, hd, nA, nB, F, he, hf, hg, nC, nD, aQ int32
	var P, hh, cS, hi, hj, hk, nE, nF, nG, nH, hl, hm, hn, ho, hp, hq int32
	var aR, hr, nI, nJ, nK, nL, nM, nN, nO, hs, ht, hu, hv, Q, hw, nP int32
	var nQ, nR, hx, hy, nS, hz, nT, nU, nV, hA, hB, nW, nX, nY, aS, nZ int32
	var n0, aD, hC, n1, n2, bO, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM int32
	var hN, n3, hO, n4, n5, bl, hP, hQ, bP, hR, hS, hT, hU, hV, hW, hX int32
	var hY, hZ, h0, h1, h2, h3, n6, h4, n7, cT, h5, h6, cU, h7, h8, cV int32
	var h9, ia, ib, ic, bQ, id, ie, ig, ih, n8, ii, n9, ij, oa, ob, oc int32
	var od, oe, aT, ik, il, im, aU, aV, in, j, k, l, n, aW, aX, aY int32
	var aZ, a0, io, bR, ip, iq, ir, is, it, iu, bS, bT, iv, iw, ix, iy int32
	var ac, ad, ae, af, ag, bU, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI int32
	var iJ, R, bV, iK, iL, iM, bW, iN, iO, iP, cW, of, aE, aw, og, iQ int32
	var oh, oi, oj, ok, ol, cX, iR, cY, iS, om, iT, cZ, iU, on, oo, c0 int32
	var iV, op, c1, oq, aF, ax, or, iW, os, ot, ou, ov, ow, c2, iX, c3 int32
	var iY, ox, iZ, c4, i0, oy, oz, c5, i1, a1, i2, oA, oB, oC, oD, oE int32
	var oF, oG, i3, i4, oH, i5, oI, c6, i6, i7, c7, i8, i9, c8, ja, jb int32
	var jc, bX, jd, je, jf, jg, jh, oJ, ji, oK, jj, oL, jk, jl, jm, jn int32
	var oM, jo, a2, bY, bZ, oN, oO, b0, jp, jq, jr, js, jt, ju, c9, G int32
	var jv, b1, jw, jx, jy, jz, jA, jB, oP, da, jC, b2, jD, jE, jF, b3 int32
	var jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, x, y, z, A, jQ, jR int32
	var jS, jT, ah, ai, H, B, I, J, K, b4, jU, jV, aG, aj, aH, aI int32
	var aJ, b5, jW, jX, b6, jY, jZ, j0, r, s, t, u, v, j1, j2, j3 int32
	var j4, a3, ak, a4, j5, j6 int32
	var oQ, oR, bm, bn float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kh, ks, kz, lh, lp, ls, lz, lY, mV, mZ, m2, nK, nR, nV, nY, oC
	_ = oO
	b7 = 0
	j7 = m.G0
	b = j7 - 304
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = b7
	i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	db = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < db {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = db + 1
bT:
	j8 = m.G67
	S = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(j8)))
	if S == bo {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(S)+172))
	if T != 0 {
		goto bU
	}
	b8 = S
bV:
	if b8 == 0 {
		goto bW
	}
	dc = *(*int32)(unsafe.Add(a, uint32(b8)+128))
	if dc != bo {
		b8 = dc
		goto bV
	}
e:
	aK = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if aK != 0 {
		goto bX
	}
	dm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = dm + 65624
	kf = m.G18
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	kh = m.Env.PyErr_Format(m, kg, dm+55644, b)
	a = m.M
t:
	ah = 0
	ai = 978
f:
	H = l4
	B = b
	I = 0
	J = ah
	K = ai
j:
	b4 = *(*int32)(unsafe.Add(a, uint32(B)+300))
	if b4 == 0 {
		aG = H
		aj = B
		aH = I
		aI = J
		aJ = K
		goto m
	}
	jU = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < jU {
		aG = H
		aj = B
		aH = I
		aI = J
		aJ = K
		goto m
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = jV
	if jV != 0 {
		aG = H
		aj = B
		aH = I
		aI = J
		aJ = K
		goto m
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	aG = H
	aj = B
	aH = I
	aI = J
	aJ = K
m:
	b5 = *(*int32)(unsafe.Add(a, uint32(aj)+296))
	if b5 == 0 {
		goto B
	}
	jW = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jW {
		goto B
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = jX
	if jX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
B:
	b6 = *(*int32)(unsafe.Add(a, uint32(aj)+292))
	if b6 == 0 {
		goto C
	}
	jY = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < jY {
		goto C
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jZ
	if jZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
C:
	j0 = m.G1
	Fn9284(m, j0+66953, aJ, j0+2460)
	a = m.M
	r = 0
	s = aG
	t = aj
	u = aH
	v = aI
d:
	if u == 0 {
		goto D
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < j1 {
		goto D
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = j2
	if j2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
D:
	if v == 0 {
		a3 = r
		ak = s
		a4 = t
		goto q
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < j3 {
		a3 = r
		ak = s
		a4 = t
		goto q
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = j4
	if j4 != 0 {
		a3 = r
		ak = s
		a4 = t
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	a3 = r
	ak = s
	a4 = t
q:
	if ak == 0 {
		goto E
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < j5 {
		goto E
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = j6
	if j6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
E:
	m.G0 = a4 + 304
	return a3
aB:
	ah = jT
	ai = 978
	goto f
u:
	ah = 0
	ai = 984
	goto f
c:
	jQ = m.G5
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	if 1073741823 < jR {
		r = jQ
		s = x
		t = y
		u = z
		v = A
		goto d
	}
	jS = m.G5
	*(*int32)(unsafe.Add(a, uint32(jS))) = jR + 1
	r = jS
	s = x
	t = y
	u = z
	v = A
	goto d
aC:
	if dA == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if f != 0 {
		goto bY
	}
	dB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dB + 57833
	kx = m.G18
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	kz = m.Env.PyErr_Format(m, ky, dB+55644, b+208)
	a = m.M
	goto t
F:
	dz = 0
	x = l4
	y = b
	z = dz
	A = dz
	goto c
G:
	aL = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aL != 0 {
		goto bZ
	}
	dv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dv + 14312
	kq = m.G18
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = m.Env.PyErr_Format(m, kr, dv+55644, b+240)
	a = m.M
	ah = 0
	ai = 1032
	goto f
b0:
	ce = S
b1:
	if ce == 0 {
		goto b2
	}
	du = *(*int32)(unsafe.Add(a, uint32(ce)+128))
	if du != bq {
		ce = du
		goto b1
	}
	x = l4
	y = b
	z = 0
	A = cc
	goto c
aD:
	dr = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if dr < 1 {
		goto G
	}
	cd = T + 16
	ds = dr
b3:
	ko = *(*int32)(unsafe.Add(a, uint32(cd)))
	if ko == dq {
		goto F
	}
	dt = ds + -1
	if dt == 0 {
		goto G
	}
	cd = cd + 4
	ds = dt
	goto b3
b4:
	if T == 0 {
		goto b0
	}
	dq = bq
	goto aD
b5:
	kn = m.G63
	dp = *(*int32)(unsafe.Add(a, uint32(kn)))
	if S != dp {
		dq = dp
		goto aD
	}
	goto F
aE:
	cc = 0
	km = m.G63
	bq = *(*int32)(unsafe.Add(a, uint32(km)))
	if S != bq {
		goto b4
	}
	x = l4
	y = b
	z = 0
	A = cc
	goto c
b6:
	ke = m.G20
	if bp != ke {
		goto aE
	}
	goto e
aF:
	dj = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if dj < 1 {
		goto b5
	}
	cb = T + 16
	dk = dj
b7:
	kd = *(*int32)(unsafe.Add(a, uint32(cb)))
	if kd == di {
		goto e
	}
	dl = dk + -1
	if dl == 0 {
		goto aE
	}
	cb = cb + 4
	dk = dl
	goto b7
b8:
	kc = m.G62
	dh = *(*int32)(unsafe.Add(a, uint32(kc)))
	if S == dh {
		goto e
	}
	di = dh
	goto aF
aG:
	kb = m.G62
	bp = *(*int32)(unsafe.Add(a, uint32(kb)))
	if S == bp {
		goto e
	}
	if T != 0 {
		di = bp
		goto aF
	}
	ca = S
b9:
	if ca == 0 {
		goto b6
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ca)+128))
	if dg != bp {
		ca = dg
		goto b9
	}
	goto e
bW:
	ka = m.G20
	if bo == ka {
		goto e
	}
	goto aG
bU:
	dd = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if dd < 1 {
		goto b8
	}
	b9 = T + 16
	de = dd
ca:
	j9 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if j9 == bo {
		goto e
	}
	df = de + -1
	if df == 0 {
		goto aG
	}
	b9 = b9 + 4
	de = df
	goto ca
bX:
	ki = m.G23
	if aK == ki {
		goto aH
	}
	kj = m.G24
	if aK == kj {
		goto aH
	}
	kk = m.G5
	if aK != kk {
		goto cb
	}
aH:
	kl = m.G23
	dA = base.B2i32(aK == kl)
	goto aC
cb:
	dn = 0
	do = m.Env.PyObject_IsTrue(m, aK)
	a = m.M
	if dn <= do {
		dA = do
		goto aC
	}
	jT = dn
	goto aB
b2:
	kp = m.G20
	if bq != kp {
		goto G
	}
	x = l4
	y = b
	z = 0
	A = cc
	goto c
bZ:
	kt = m.G23
	if aL == kt {
		goto aI
	}
	ku = m.G24
	if aL == ku {
		goto aI
	}
	kv = m.G5
	if aL != kv {
		goto cc
	}
aI:
	kw = m.G23
	dy = base.B2i32(aL == kw)
cd:
	if dy != 0 {
		goto F
	}
	Fn9517(m)
	a = m.M
	ah = 0
	ai = 1033
	goto f
cc:
	dw = 0
	dx = m.Env.PyObject_IsTrue(m, aL)
	a = m.M
	if dw <= dx {
		dy = dx
		goto cd
	}
	ah = dw
	ai = 1032
	goto f
a:
	lm = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if lm != 0 {
		goto ce
	}
	d3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d3 + 56817
	ln = m.G18
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	lp = m.Env.PyErr_Format(m, lo, d3+55644, b+16)
	a = m.M
	goto u
bY:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	kA = m.G22
	if a5 != kA {
		goto cf
	}
	dC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kB = m.G22
	if dC != kB {
		goto cg
	}
	oQ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	oR = *(*float64)(unsafe.Add(a, uint32(f)+8))
	if base.F64_ne(oQ, oR) != 0 {
		goto a
	}
g:
	aM = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aM != 0 {
		goto ch
	}
	dW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dW + 14312
	lf = m.G18
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	lh = m.Env.PyErr_Format(m, lg, dW+55644, b+224)
	a = m.M
	ah = 0
	ai = 979
	goto f
h:
	if am == 0 {
		goto a
	}
	goto g
ci:
	ld = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	le = *(*int32)(unsafe.Add(a, uint32(f)+12))
	am = base.B2i32(ld-le == 0)
	goto h
k:
	dV = 0
	if al < dV {
		jT = dV
		goto aB
	}
	am = al
	goto h
H:
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
	al = cm
	goto k
n:
	W = m.Env.PyObject_RichCompare(m, l1, f, int32(2))
	a = m.M
	if W == 0 {
		goto t
	}
	k8 = m.G23
	if W == k8 {
		goto aJ
	}
	k9 = m.G24
	if W == k9 {
		goto aJ
	}
	la = m.G5
	if W != la {
		goto cj
	}
aJ:
	lb = m.G23
	bu = base.B2i32(W == lb)
ck:
	dT = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dT {
		al = bu
		goto k
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dU
	if dU != 0 {
		al = bu
		goto k
	}
	cl = W
	cm = bu
	goto H
cf:
	kJ = m.G25
	if a5 != kJ {
		goto cl
	}
	if l1 == f {
		goto g
	}
	dG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kK = m.G25
	if dG != kK {
		goto cm
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bs != cg {
		goto cn
	}
	a6 = int32(uint32(bs) >> 3)
co:
	if a6 == 0 {
		goto g
	}
	if a6 == 1 {
		goto ci
	}
	dL = a6<<2 + 8
	ch = f + dL
	ci = a6
	cj = l1 + dL
cp:
	kL = *(*int32)(unsafe.Add(a, uint32(cj)))
	kM = *(*int32)(unsafe.Add(a, uint32(ch)))
	dM = kL - kM
	if uint32(ci) < 2 {
		goto cq
	}
	dN = -4
	if dM == 0 {
		ch = ch + dN
		ci = ci + -1
		cj = cj + dN
		goto cp
	}
cq:
	am = base.B2i32(dM == 0)
	goto h
cg:
	kC = m.G25
	if dC != kC {
		goto n
	}
	bm = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(cf) {
		goto cr
	}
	kD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if base.F64_ne(bm, base.F64_convert_i32_s(kD*(1-cf&3))) != 0 {
		goto a
	}
	goto g
cr:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(bm)<<1) {
		goto a
	}
	dD = cf & 3
	if base.F64_ge(bm, float64(0)) == 0 {
		goto cs
	}
	if 1 < uint32(dD) {
		goto a
	}
	if base.F64_lt(bm, float64(1.073741824e+09)) != 0 {
		goto a
	}
ct:
	U = m.Env.PyObject_RichCompare(m, l1, f, int32(2))
	a = m.M
	if U == 0 {
		goto t
	}
	kE = m.G23
	if U == kE {
		goto aK
	}
	kF = m.G24
	if U == kF {
		goto aK
	}
	kG = m.G5
	if U != kG {
		goto cu
	}
aK:
	kH = m.G23
	br = base.B2i32(U == kH)
cv:
	dE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dE {
		al = br
		goto k
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dF
	if dF == 0 {
		cl = U
		cm = br
		goto H
	}
	al = br
	goto k
cs:
	if dD == 0 {
		goto a
	}
	if base.F64_gt(bm, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto ct
cu:
	kI = m.Env.PyObject_IsTrue(m, U)
	a = m.M
	br = kI
	goto cv
cl:
	kU = m.G11
	if a5 != kU {
		goto cw
	}
	if l1 == f {
		goto g
	}
	kV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kW = m.G11
	if kV != kW {
		goto n
	}
	kX = m.Env.PyUnicode_Equal(m, l1, f)
	a = m.M
	am = base.B2i32(kX != 0)
	goto h
cm:
	kN = m.G22
	if dG != kN {
		goto n
	}
	bn = *(*float64)(unsafe.Add(a, uint32(f)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(ck) {
		goto cx
	}
	kO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_eq(bn, base.F64_convert_i32_s(kO*(1-ck&3))) != 0 {
		goto g
	}
	goto a
cn:
	dH = 3
	dI = bs & dH
	if dI != cg&dH {
		goto a
	}
	dJ = 3
	dK = int32(uint32(bs) >> (uint(dJ) % 32))
	if base.B2i32(dK-int32(uint32(cg)>>(uint(dJ)%32)) != 0)&base.B2i32(dI != 1) != 0 {
		goto a
	}
	a6 = dK
	goto co
cx:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(bn)<<1) {
		goto a
	}
	dO = ck & 3
	if base.F64_ge(bn, float64(0)) == 0 {
		goto cy
	}
	if 1 < uint32(dO) {
		goto a
	}
	if base.F64_lt(bn, float64(1.073741824e+09)) != 0 {
		goto a
	}
cz:
	V = m.Env.PyObject_RichCompare(m, l1, f, int32(2))
	a = m.M
	if V == 0 {
		goto t
	}
	kP = m.G23
	if V == kP {
		goto aL
	}
	kQ = m.G24
	if V == kQ {
		goto aL
	}
	kR = m.G5
	if V != kR {
		goto cA
	}
aL:
	kS = m.G23
	bt = base.B2i32(V == kS)
cB:
	dP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dP {
		al = bt
		goto k
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dQ
	if dQ == 0 {
		cl = V
		cm = bt
		goto H
	}
	al = bt
	goto k
cy:
	if dO == 0 {
		goto a
	}
	if base.F64_gt(bn, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto cz
cA:
	kT = m.Env.PyObject_IsTrue(m, V)
	a = m.M
	bt = kT
	goto cB
cw:
	kY = m.G10
	if a5 != kY {
		goto cC
	}
	if l1 == f {
		goto g
	}
	dR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kZ = m.G10
	if dR != kZ {
		goto cD
	}
	k0 = Fn9518(m, l1, f)
	a = m.M
	am = k0
	goto h
cC:
	k3 = m.G26
	if a5 != k3 {
		goto n
	}
	if l1 == f {
		goto g
	}
	dS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k4 = m.G26
	if dS != k4 {
		goto cE
	}
	k5 = Fn9520(m, l1, f)
	a = m.M
	am = k5
	goto h
cD:
	k1 = m.G26
	if dR != k1 {
		goto n
	}
	k2 = Fn9519(m, l1, f)
	a = m.M
	am = k2
	goto h
cE:
	k6 = m.G10
	if dS != k6 {
		goto n
	}
	k7 = Fn9521(m, l1, f)
	a = m.M
	am = k7
	goto h
cj:
	lc = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	bu = lc
	goto ck
ch:
	li = m.G23
	if aM == li {
		goto aM
	}
	lj = m.G24
	if aM == lj {
		goto aM
	}
	lk = m.G5
	if aM != lk {
		goto cF
	}
aM:
	ll = m.G23
	dZ = base.B2i32(aM == ll)
cG:
	if dZ == 0 {
		goto cH
	}
	d0 = m.G5
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < d1 {
		a3 = d0
		ak = l4
		a4 = b
		goto q
	}
	d2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d2))) = d1 + 1
	a3 = d2
	ak = l4
	a4 = b
	goto q
cF:
	dX = 0
	dY = m.Env.PyObject_IsTrue(m, aM)
	a = m.M
	if dX <= dY {
		dZ = dY
		goto cG
	}
	ah = dX
	ai = 979
	goto f
cH:
	Fn9517(m)
	a = m.M
	ah = 0
	ai = 981
	goto f
ce:
	an = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if an == 0 {
		d4 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = d4 + 57833
		lq = m.G18
		lr = *(*int32)(unsafe.Add(a, uint32(lq)))
		ls = m.Env.PyErr_Format(m, lr, d4+55644, b+32)
		a = m.M
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = an
	d5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < d5 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = d5 + 1
cI:
	d6 = m.Env.PyObject_Size(m, an)
	a = m.M
	if d6 == -1 {
		goto u
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < d7 {
		goto aN
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = d8
	if d8 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aN:
	d9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(d9)+56))
	if cn == 0 {
		goto aO
	}
	lt = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	if lt == 0 {
		goto aO
	}
	a7 = m.Env.PyLong_FromSsize_t(m, d6)
	a = m.M
	if a7 == 0 {
		goto I
	}
	ea = m.G5
	a8 = m.Env.PySlice_New(m, a7, ea, ea)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eb {
		goto aP
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ec
	if ec != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aP:
	if a8 == 0 {
		goto I
	}
	lu = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	aN = m.T0[lu].(func(*base.Module, int32, int32) int32)(m, l1, a8)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ed {
		goto aQ
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ee
	if ee != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aN
	if aN == 0 {
		ef = 0
		aG = l4
		aj = b
		aH = ef
		aI = ef
		aJ = 984
		goto m
	}
	lA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c = Fn9433(m, lA, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c
	if c == 0 {
		goto u
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eg {
		goto aR
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eh
	if eh != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	lB = m.G5
	if l4 == lB {
		goto cJ
	}
	ei = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[75])))
	cp = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[76])))
	lD = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	a9 = m.Env.X_PyDict_GetItem_KnownHash(m, lC, cp, lD)
	a = m.M
	if a9 == 0 {
		goto cK
	}
	ej = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ej {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = ej + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = a9
	X = a9
cM:
	lH = m.G23
	if X == lH {
		goto aS
	}
	lI = m.G24
	if X == lI {
		goto aS
	}
	lJ = m.G5
	if X != lJ {
		goto cN
	}
aS:
	lK = m.G23
	eo = base.B2i32(X == lK)
cO:
	ep = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ep {
		goto aT
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eq
	if eq != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	if eo != 0 {
		goto cP
	}
cJ:
	er = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < er {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = er + 1
cQ:
	lL = m.G5
	es = *(*int32)(unsafe.Add(a, uint32(lL)))
	if 1073741823 < es {
		goto cR
	}
	lM = m.G5
	*(*int32)(unsafe.Add(a, uint32(lM))) = es + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	et = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < et {
		goto aU
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = eu
	if eu != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, l4)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	lN = m.G5
	d = lN
	e = l1
J:
	ey = b + 260
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lT = *(*int32)(unsafe.Add(a, uint32(w)+92))
	cr = lT
cS:
	ay = *(*int32)(unsafe.Add(a, uint32(cr)))
	if ay == 0 {
		goto cT
	}
	lU = m.G5
	if ay != lU {
		goto cU
	}
cT:
	ez = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	if ez != 0 {
		cr = ez
		goto cS
	}
	cs = 0
	Y = cs
	g = cs
	h = cs
cV:
	eC = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if eC != 0 {
		goto cW
	}
	eD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eD + 57833
	lW = m.G18
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	lY = m.Env.PyErr_Format(m, lX, eD+55644, b+80)
	a = m.M
	eG = 0
cX:
	bS = 995
	bT = eG
K:
	iv = 0
	iw = bS
	ix = bT
cY:
	iy = 0
	ac = iv
	ad = iw
	ae = ix
	af = iy
	ag = iy
r:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if bU == 0 {
		goto L
	}
	iz = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < iz {
		goto L
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = iA
	if iA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
L:
	iB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iB
	if ag == iB {
		goto M
	}
	iC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < iC {
		goto M
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = iD
	if iD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
M:
	if af == 0 {
		goto N
	}
	iE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iE {
		goto N
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = iF
	if iF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
N:
	if ac == 0 {
		goto O
	}
	iG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iG {
		goto O
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iH
	if iH != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
O:
	if ae == 0 {
		R = ad
		goto v
	}
	iI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < iI {
		R = ad
		goto v
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = iJ
	if iJ != 0 {
		R = ad
		goto v
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	R = ad
v:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if bV == 0 {
		goto P
	}
	iK = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iK {
		goto P
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = iL
	if iL != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
P:
	iM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = iM
	bW = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if bW == iM {
		goto Q
	}
	iN = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < iN {
		goto Q
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = iO
	if iO != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
Q:
	iP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = iP
	cW = *(*int32)(unsafe.Add(a, uint32(w)+88))
	of = m.G63
	if cW == iP {
		G = R
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(of)))
	if aE != aw {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = 0
	b2 = cW
c0:
	jD = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < jD {
		goto R
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = jE
	if jE != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
R:
	jF = *(*int32)(unsafe.Add(a, uint32(w)+92))
	b3 = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = Y
	if b3 == 0 {
		goto S
	}
	jG = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < jG {
		goto S
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = jH
	if jH != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
S:
	if g == 0 {
		goto T
	}
	jI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < jI {
		goto T
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = jJ
	if jJ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
T:
	if h == 0 {
		x = d
		y = b
		z = c
		A = e
		goto c
	}
	jK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jK {
		x = d
		y = b
		z = c
		A = e
		goto c
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = jL
	if jL != 0 {
		x = d
		y = b
		z = c
		A = e
		goto c
	}
	jM = d
	jN = b
	jO = c
	jP = e
c1:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	x = jM
	y = jN
	z = jO
	A = jP
	goto c
I:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = co
	aG = l4
	aj = b
	aH = co
	aI = co
	aJ = 984
	goto m
aO:
	lv = *(*int32)(unsafe.Add(a, uint32(d9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lv
	lw = m.G1
	lx = m.G15
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	lz = m.Env.PyErr_Format(m, ly, lw+60018, b+48)
	a = m.M
	goto I
cP:
	lO = m.G5
	if l3 != lO {
		goto c2
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ev <= 1073741823 {
		goto c3
	}
	d = l4
	e = l1
	goto J
cK:
	ek = m.Env.PyErr_Occurred(m)
	a = m.M
	if ek == 0 {
		goto aV
	}
	lE = m.G17
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	lG = m.Env.PyErr_GivenExceptionMatches(m, ek, lF)
	a = m.M
	if lG != 0 {
		goto c4
	}
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = el
	H = l4
	B = b
	I = c
	J = el
	K = 987
	goto j
aV:
	cq = Fn9297(m, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cq
	if cq != 0 {
		X = cq
		goto cM
	}
	H = l4
	B = b
	I = c
	J = 0
	K = 987
	goto j
c4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aV
cN:
	em = 0
	en = m.Env.PyObject_IsTrue(m, X)
	a = m.M
	if em <= en {
		eo = en
		goto cO
	}
	H = l4
	B = b
	I = c
	J = em
	K = 987
	goto j
c2:
	lP = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[77])))
	lQ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(lQ)+72))
	if ex == 0 {
		goto c5
	}
	lR = m.T0[ex].(func(*base.Module, int32, int32) int32)(m, l3, ew)
	a = m.M
	bv = lR
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bv
	if bv != 0 {
		goto c7
	}
	aG = l4
	aj = b
	aH = c
	aI = 0
	aJ = 992
	goto m
c3:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ev + 1
	d = l4
	e = l1
	goto J
c5:
	lS = m.Env.PyObject_GetAttr(m, l3, ew)
	a = m.M
	bv = lS
	goto c6
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	d = l4
	e = bv
	goto J
cU:
	eA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eA {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = eA + 1
c8:
	ct = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < eB {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = eB + 1
c9:
	lV = m.Env.PyException_GetTraceback(m, ay)
	a = m.M
	Y = ay
	g = ct
	h = lV
	goto cV
aW:
	jC = 0
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = jC
	if da == jC {
		goto R
	}
	b2 = da
	goto c0
aX:
	oP = *(*int32)(unsafe.Add(a, uint32(w)+88))
	da = oP
	goto aW
i:
	jv = *(*int32)(unsafe.Add(a, uint32(w)+92))
	b1 = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = Y
	if b1 == 0 {
		goto U
	}
	jw = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < jw {
		goto U
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = jx
	if jx != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
U:
	if g == 0 {
		goto V
	}
	jy = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < jy {
		goto V
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = jz
	if jz != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
V:
	if h == 0 {
		H = d
		B = b
		I = c
		J = e
		K = G
		goto j
	}
	jA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jA {
		H = d
		B = b
		I = c
		J = e
		K = G
		goto j
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = jB
	if jB != 0 {
		H = d
		B = b
		I = c
		J = e
		K = G
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	H = d
	B = b
	I = c
	J = e
	K = G
	goto j
da:
	jo = m.Env.PyThreadState_Get(m)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+300))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if bZ == 0 {
		goto aY
	}
	oN = *(*int32)(unsafe.Add(a, uint32(bZ)+20))
	if oN == a2 {
		goto aY
	}
	oO = m.Env.PyException_SetTraceback(m, bZ, a2)
	a = m.M
aY:
	b0 = *(*int32)(unsafe.Add(a, uint32(jo)+88))
	*(*int32)(unsafe.Add(a, uint32(jo)+88)) = bZ
	if b0 == 0 {
		goto W
	}
	jp = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < jp {
		goto W
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = jq
	if jq != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
W:
	if bY == 0 {
		goto X
	}
	jr = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < jr {
		goto X
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = js
	if js != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
X:
	if a2 == 0 {
		goto Y
	}
	jt = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < jt {
		goto Y
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ju
	if ju != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
Y:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = c9
	G = 1028
	goto i
aZ:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	oM = m.G5
	r = oM
	s = jk
	t = jl
	u = jm
	v = jn
	goto d
db:
	if eF == 0 {
		goto a0
	}
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eH
	eI = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[75])))
	cu = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[78])))
	l5 = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, lZ, cu, l5)
	a = m.M
	if ba == eH {
		goto dc
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eJ {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = eJ + 1
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ba
	ao = ba
de:
	eL = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[75])))
	cw = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[79])))
	ma = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	bb = m.Env.X_PyDict_GetItem_KnownHash(m, l9, cw, ma)
	a = m.M
	if bb == 0 {
		goto df
	}
	eM = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eM {
		Z = bb
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = eM + 1
	Z = bb
a1:
	me = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[80])))
	mf = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(mf)+72))
	if eQ == 0 {
		goto dg
	}
	mg = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, Z, eP)
	a = m.M
	C = mg
dh:
	eR = 998
	if C != 0 {
		goto di
	}
	iv = Z
	iw = eR
	ix = 0
	goto cY
cW:
	eE = 0
	eF = Fn9418(m, l1, eC)
	a = m.M
	if eE <= eF {
		goto db
	}
	eG = eE
	goto cX
a2:
	bS = 998
	bT = 0
	goto K
a3:
	bS = 999
	bT = 0
	goto K
Z:
	io = *(*int32)(unsafe.Add(a, uint32(ap)+92))
	bR = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(io))) = aq
	if bR == 0 {
		goto aa
	}
	ip = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ip {
		goto aa
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = iq
	if iq != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aa:
	if o == 0 {
		goto ab
	}
	ir = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ir {
		goto ab
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = is
	if is != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ab:
	if q == 0 {
		ac = aW
		ad = aX
		ae = aY
		af = aZ
		ag = a0
		goto r
	}
	it = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < it {
		ac = aW
		ad = aX
		ae = aY
		af = aZ
		ag = a0
		goto r
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = iu
	if iu != 0 {
		ac = aW
		ad = aX
		ae = aY
		af = aZ
		ag = a0
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	ac = aW
	ad = aX
	ae = aY
	af = aZ
	ag = a0
	goto r
b:
	aW = j
	aX = k
	aY = l
	aZ = n
	a0 = 0
	goto Z
o:
	in = 0
	j = aU
	k = aV
	l = in
	n = in
	goto b
a4:
	im = 0
	j = p
	k = 1015
	l = im
	n = im
	goto b
a5:
	il = 0
	j = il
	k = ik
	l = bM
	n = il
	goto b
a6:
	if h3 == 0 {
		goto dj
	}
	n6 = m.G5
	h4 = *(*int32)(unsafe.Add(a, uint32(n6)))
	if 1073741823 < h4 {
		goto dk
	}
	n7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(n7))) = h4 + 1
dk:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+300))
	h5 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < h5 {
		goto a7
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = h6
	if h6 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	cU = *(*int32)(unsafe.Add(a, uint32(b)+296))
	h7 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < h7 {
		goto a8
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = h8
	if h8 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	cV = *(*int32)(unsafe.Add(a, uint32(b)+292))
	h9 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < h9 {
		goto a9
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = ia
	if ia != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
a9:
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ib
	Fn9286(m, ap, o, aq, q)
	a = m.M
	ic = *(*int32)(unsafe.Add(a, uint32(w)+92))
	bQ = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = Y
	if bQ == ib {
		goto ac
	}
	id = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < id {
		goto ac
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ie
	if ie != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
ac:
	if g == 0 {
		goto ad
	}
	ig = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ig {
		goto ad
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ih
	if ih != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ad:
	n8 = m.G5
	if h == 0 {
		r = n8
		s = d
		t = b
		u = c
		v = e
		goto d
	}
	ii = *(*int32)(unsafe.Add(a, uint32(h)))
	n9 = m.G5
	if 1073741823 < ii {
		r = n9
		s = d
		t = b
		u = c
		v = e
		goto d
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ij
	oa = m.G5
	if ij == 0 {
		jk = d
		jl = b
		jm = c
		jn = e
		goto aZ
	}
	r = oa
	s = d
	t = b
	u = c
	v = e
	goto d
l:
	if g == 0 {
		goto ae
	}
	hX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hX {
		goto ae
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hY
	if hY != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ae:
	if Y == 0 {
		goto af
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hZ {
		goto af
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = h0
	if h0 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
af:
	if h == 0 {
		x = d
		y = b
		z = c
		A = e
		goto c
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < h1 {
		x = d
		y = b
		z = c
		A = e
		goto c
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = h2
	if h2 != 0 {
		x = d
		y = b
		z = c
		A = e
		goto c
	}
	jM = d
	jN = b
	jO = c
	jP = e
	goto c1
ba:
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto l
s:
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(bl))) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(ap)+92))
	bP = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = aq
	if bP == hP {
		goto ag
	}
	hR = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hR {
		goto ag
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hS
	if hS != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
ag:
	if o == 0 {
		goto ah
	}
	hT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hT {
		goto ah
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hU
	if hU != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ah:
	if q == 0 {
		goto l
	}
	hV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hV {
		goto l
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hW
	if hW != 0 {
		goto l
	}
	goto ba
bb:
	ha = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ha {
		goto bc
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hb
	if hb != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bc:
	if g9 == 0 {
		goto bd
	}
	bN = 1016
	nw = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[79])))
	av = Fn9276(m, nx)
	a = m.M
	if av == 0 {
		ik = bN
		goto a5
	}
	ny = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[80])))
	nz = *(*int32)(unsafe.Add(a, uint32(av)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(nz)+72))
	if hd == 0 {
		goto dl
	}
	nA = m.T0[hd].(func(*base.Module, int32, int32) int32)(m, av, hc)
	a = m.M
	F = nA
dm:
	if F != 0 {
		goto dn
	}
	j = av
	k = bN
	l = bM
	n = 0
	goto b
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	R = 998
	goto v
a0:
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fe
	ff = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[75])))
	cy = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[81])))
	mn = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	bf = m.Env.X_PyDict_GetItem_KnownHash(m, mm, cy, mn)
	a = m.M
	if bf == fe {
		goto do
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fg {
		aa = bf
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = fg + 1
	aa = bf
be:
	mr = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ms = m.G28
	if mr == ms {
		goto dp
	}
	bg = aa
	fn = -2147483645
	fo = 0
	fp = b + 256 | 4
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fo
	mt = Fn9278(m, bg, fp, fn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = mt
	bA = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if bA == 0 {
		goto aj
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fq {
		goto aj
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fr
	if fr != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aj:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ft {
		goto bf
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fu
	if fu != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bf:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if bB != 0 {
		goto dr
	}
	bS = 999
	bT = fs
	goto K
dc:
	eK = m.Env.PyErr_Occurred(m)
	a = m.M
	if eK == 0 {
		goto ds
	}
	l6 = m.G17
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	l8 = m.Env.PyErr_GivenExceptionMatches(m, eK, l7)
	a = m.M
	if l8 == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ds:
	cv = Fn9297(m, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cv
	if cv == 0 {
		goto ai
	}
	ao = cv
	goto de
df:
	eN = m.Env.PyErr_Occurred(m)
	a = m.M
	if eN == 0 {
		goto dt
	}
	mb = m.G17
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	md = m.Env.PyErr_GivenExceptionMatches(m, eN, mc)
	a = m.M
	if md == 0 {
		goto a2
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dt:
	eO = Fn9297(m, cw)
	a = m.M
	if eO == 0 {
		goto a2
	}
	Z = eO
	goto a1
dg:
	mh = m.Env.PyObject_GetAttr(m, Z, eP)
	a = m.M
	C = mh
	goto dh
di:
	eS = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eS {
		goto bg
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eT
	if eT != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bg:
	eU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eU {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = eU + 1
du:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = c
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = C
	eV = 0
	bc = m.Env.PyObject_VectorcallMethod(m, mj, b+256, int32(-2147483646), eV)
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eW {
		goto ak
	}
	cx = eW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cx
	if cx != 0 {
		eY = cx
		goto dv
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eX {
		goto ak
	}
	eY = eX
dv:
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eZ
	if eZ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ak:
	bw = 0
	if bc == bw {
		ac = bw
		ad = eR
		ae = eV
		af = bw
		ag = bw
		goto r
	}
	mk = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ml = m.G28
	if mk == ml {
		goto dw
	}
	aO = 0
	bd = ao
	e4 = -2147483646
	e5 = ey
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aO
	be = Fn9278(m, bd, e5, e4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = be
	if aO == 0 {
		goto al
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < e6 {
		goto al
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = e7
	if e7 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < e8 {
		goto bh
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = e9
	if e9 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bh:
	fa = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fa {
		goto bi
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fb
	if fb != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bi:
	if be == 0 {
		goto ai
	}
	fc = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fc {
		goto bj
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fd
	if fd != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	goto a0
dw:
	bx = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < e0 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = e0 + 1
dy:
	e1 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < e1 {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = e1 + 1
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = by
	e2 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < e2 {
		goto bk
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = e3
	if e3 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bk:
	aO = bx
	bd = by
	e4 = 3
	e5 = b + 256
	goto dx
do:
	fh = m.Env.PyErr_Occurred(m)
	a = m.M
	if fh == 0 {
		goto dA
	}
	mo = m.G17
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	mq = m.Env.PyErr_GivenExceptionMatches(m, fh, mp)
	a = m.M
	if mq == 0 {
		goto a3
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dA:
	fi = Fn9297(m, cy)
	a = m.M
	if fi == 0 {
		goto a3
	}
	aa = fi
	goto be
dp:
	bz = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bz
	cz = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < fj {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = fj + 1
dB:
	fk = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fk {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fk + 1
dC:
	fl = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fl {
		goto bl
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fm
	if fm != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bl:
	bg = cz
	fn = 4
	fo = bz
	fp = b + 256
	goto dq
dr:
	fv = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fv {
		goto bm
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = fw
	if fw != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	ap = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mu = *(*int32)(unsafe.Add(a, uint32(ap)+92))
	cA = mu
dD:
	az = *(*int32)(unsafe.Add(a, uint32(cA)))
	if az == 0 {
		goto dE
	}
	mv = m.G5
	if az != mv {
		goto dF
	}
dE:
	fx = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	if fx != 0 {
		cA = fx
		goto dD
	}
	cB = 0
	aq = cB
	q = cB
	o = cB
dG:
	fA = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[75])))
	cD = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[79])))
	my = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, mx, cD, my)
	a = m.M
	if bh == 0 {
		goto dH
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fB {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = fB + 1
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bh
	ar = bh
dJ:
	mC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[83])))
	mD = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(mD)+72))
	if fE == 0 {
		goto dK
	}
	mE = m.T0[fE].(func(*base.Module, int32, int32) int32)(m, ar, fD)
	a = m.M
	L = mE
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = L
	if L == 0 {
		bD = ar
		goto bn
	}
	fF = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fF {
		goto bo
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fG
	if fG != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bo:
	mG = *(*int32)(unsafe.Add(a, uint32(L)+4))
	mH = m.G28
	if mG == mH {
		goto dM
	}
	bi = L
	N = 0
	fL = ey
	fM = -2147483647
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = N
	mI = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = as
	if as == 0 {
		goto dO
	}
	fN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fN {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = fN + 1
dP:
	fO = m.Env.PyObject_Vectorcall(m, bi, fL, fM, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = fO
	if N == 0 {
		goto am
	}
	fP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fP {
		goto am
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fQ
	if fQ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
am:
	fR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fR {
		goto bp
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fS
	if fS != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	fT = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fT {
		goto bq
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fU
	if fU != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bq:
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fV
	if fO == fV {
		goto dQ
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+300))
	fW = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < fW {
		goto br
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = fX
	if fX != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
br:
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = fY
	if o == fY {
		goto an
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fZ {
		goto an
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = f0
	if f0 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
an:
	if aq == 0 {
		goto ao
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < f1 {
		goto ao
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = f2
	if f2 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ao:
	if q == 0 {
		goto l
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < f3 {
		goto l
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = f4
	if f4 == 0 {
		goto ba
	}
	goto l
dF:
	fy = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fy {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = fy + 1
dR:
	cC = *(*int32)(unsafe.Add(a, uint32(az)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fz {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = fz + 1
dS:
	mw = m.Env.PyException_GetTraceback(m, az)
	a = m.M
	aq = az
	q = mw
	o = cC
	goto dG
p:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if bE == 0 {
		goto ap
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gb {
		goto ap
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gc
	if gc != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
ap:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = p
	bF = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if bF == p {
		goto aq
	}
	gd = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gd {
		goto aq
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = ge
	if ge != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aq:
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(ap)+88))
	mJ = m.G62
	bj = 1002
	if gg == gf {
		aU = p
		aV = bj
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, uint32(gg)+4))
	at = *(*int32)(unsafe.Add(a, uint32(mJ)))
	if aA == at {
		goto ar
	}
	mK = *(*int32)(unsafe.Add(a, uint32(at)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(mK)+84))
	if gh&67108864 == 0 {
		goto dT
	}
	mL = Fn9302(m, aA, at)
	a = m.M
	cK = mL
bs:
	if cK == 0 {
		goto as
	}
ar:
	gm = m.G1
	Fn9284(m, gm+66953, 1002, gm+2460)
	a = m.M
	Fn9285(m, ap, b+300, b+296, b+292)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if D != 0 {
		goto dU
	}
	gn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gn + 16871
	mT = m.G18
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	mV = m.Env.PyErr_Format(m, mU, gn+55644, b+96)
	a = m.M
	gp = 0
	j = p
	k = 1004
	l = gp
	n = gp
	goto b
dO:
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f8
	if N == f8 {
		goto p
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < f9 {
		goto p
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ga
	if ga != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto p
w:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	goto p
bn:
	f6 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < f6 {
		goto w
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = f7
	if f7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	goto w
dQ:
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if f5 == 0 {
		goto w
	}
	bD = f5
	goto bn
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	goto p
dH:
	fC = m.Env.PyErr_Occurred(m)
	a = m.M
	if fC == 0 {
		goto dV
	}
	mz = m.G17
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	mB = m.Env.PyErr_GivenExceptionMatches(m, fC, mA)
	a = m.M
	if mB == 0 {
		goto bt
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dV:
	cE = Fn9297(m, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cE
	if cE == 0 {
		goto bt
	}
	ar = cE
	goto dJ
dK:
	mF = m.Env.PyObject_GetAttr(m, ar, fD)
	a = m.M
	L = mF
	goto dL
dM:
	bC = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(L)+12))
	fH = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < fH {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = fH + 1
dW:
	fI = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fI {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = fI + 1
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bC
	fJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fJ {
		goto bu
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fK
	if fK != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bu:
	bi = bC
	N = cF
	fL = b + 256
	fM = 2
	goto dN
as:
	m7 = m.G67
	gO = *(*int32)(unsafe.Add(a, uint32(ap)+88))
	if gO == 0 {
		aU = p
		aV = bj
		goto o
	}
	aC = *(*int32)(unsafe.Add(a, uint32(gO)+4))
	au = *(*int32)(unsafe.Add(a, uint32(m7)))
	if aC == au {
		goto at
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(m8)+84))
	if gP&67108864 == 0 {
		goto dY
	}
	m9 = Fn9302(m, aC, au)
	a = m.M
	cO = m9
bv:
	if cO == 0 {
		aU = p
		aV = bj
		goto o
	}
at:
	bL = m.G1
	Fn9284(m, bL+66953, 1002, bL+2460)
	a = m.M
	Fn9285(m, ap, b+292, b+296, b+300)
	a = m.M
	nh = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[75])))
	cP = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[79])))
	ni = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	bk = m.Env.X_PyDict_GetItem_KnownHash(m, nh, cP, ni)
	a = m.M
	if bk == 0 {
		goto dZ
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gU {
		ab = bk
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = gU + 1
	ab = bk
bw:
	nm = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[80])))
	nn = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(nn)+72))
	if gY == 0 {
		goto d0
	}
	no = m.T0[gY].(func(*base.Module, int32, int32) int32)(m, ab, gX)
	a = m.M
	E = no
d1:
	cQ = 1015
	if E != 0 {
		goto d2
	}
	j = p
	k = cQ
	l = 0
	n = ab
	goto b
dT:
	mM = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+84))
	if -1 < mN {
		goto x
	}
	if -1 < gh {
		goto x
	}
	mO = *(*int32)(unsafe.Add(a, uint32(aA)+84))
	if mO&1073741824 == 0 {
		goto x
	}
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(at)+87)))
	if mP&64 == 0 {
		goto x
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aA)+172))
	if cH == 0 {
		goto d3
	}
	gi = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	if gi < 1 {
		goto as
	}
	cI = cH + 16
	gj = gi
d4:
	mQ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if mQ == at {
		goto ar
	}
	gk = gj + -1
	if gk == 0 {
		goto as
	}
	cI = cI + 4
	gj = gk
	goto d4
x:
	mS = m.Env.PyErr_GivenExceptionMatches(m, aA, at)
	a = m.M
	cK = mS
	goto bs
d3:
	cJ = aA
d5:
	if cJ == 0 {
		goto d6
	}
	gl = *(*int32)(unsafe.Add(a, uint32(cJ)+128))
	if gl != at {
		cJ = gl
		goto d5
	}
	goto ar
d6:
	mR = m.G20
	cK = base.B2i32(at == mR)
	goto bs
dU:
	gq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gq {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = gq + 1
d7:
	mW = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if mW == 0 {
		gr = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = gr + 14312
		mX = m.G18
		mY = *(*int32)(unsafe.Add(a, uint32(mX)))
		mZ = m.Env.PyErr_Format(m, mY, gr+55644, b+112)
		a = m.M
		j = p
		k = 1004
		l = D
		n = 0
		goto b
	}
	gs = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if gs == 0 {
		gt = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+128)) = gt + 57833
		m0 = m.G18
		m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
		m2 = m.Env.PyErr_Format(m, m1, gt+55644, b+128)
		a = m.M
		j = p
		k = 1005
		l = D
		n = 0
		goto b
	}
	aP = Fn9522(m, l1, gs)
	a = m.M
	if aP == 0 {
		j = p
		k = 1005
		l = D
		n = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aP
	m3 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = m3
	m4 = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[85])))
	if aB == 0 {
		gC = D
		gD = aP
		goto d8
	}
	gu = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gu {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = gu + 1
d9:
	m5 = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[86])))
	bG = m.Env.PyObject_VectorcallMethod(m, m6, b+256, int32(-2147483646), aB)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gv {
		goto bx
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gw
	if gw != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bx:
	gx = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gx {
		goto by
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gy
	if gy != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
by:
	gz = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gz {
		goto bz
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gA
	if gA != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bz:
	if bG != 0 {
		goto ea
	}
	gB = 0
	gC = gB
	gD = gB
d8:
	j = p
	k = 1004
	l = gC
	n = gD
	goto b
ea:
	gE = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gE {
		goto bA
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gF
	if gF != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bA:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if bH == 0 {
		goto au
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gG {
		goto au
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gH
	if gH != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
au:
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = gI
	bI = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if bI == gI {
		goto av
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gJ {
		goto av
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = gK
	if gK != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
av:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gL
	bJ = b + 292
	bK = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if bK == gL {
		bl = bJ
		goto s
	}
	gM = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gM {
		bl = bJ
		goto s
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gN
	if gN != 0 {
		bl = bJ
		goto s
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	bl = bJ
	goto s
dY:
	na = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	nb = *(*int32)(unsafe.Add(a, uint32(na)+84))
	if -1 < nb {
		goto y
	}
	if -1 < gP {
		goto y
	}
	nc = *(*int32)(unsafe.Add(a, uint32(aC)+84))
	if nc&1073741824 == 0 {
		goto y
	}
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(au)+87)))
	if nd&64 == 0 {
		goto y
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aC)+172))
	if cL == 0 {
		goto eb
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	if gQ < 1 {
		aU = p
		aV = bj
		goto o
	}
	cM = cL + 16
	gR = gQ
ec:
	ne = *(*int32)(unsafe.Add(a, uint32(cM)))
	if ne == au {
		goto at
	}
	gS = gR + -1
	if gS == 0 {
		aU = p
		aV = bj
		goto o
	}
	cM = cM + 4
	gR = gS
	goto ec
y:
	ng = m.Env.PyErr_GivenExceptionMatches(m, aC, au)
	a = m.M
	cO = ng
	goto bv
eb:
	cN = aC
ed:
	if cN == 0 {
		goto ee
	}
	gT = *(*int32)(unsafe.Add(a, uint32(cN)+128))
	if gT != au {
		cN = gT
		goto ed
	}
	goto at
ee:
	nf = m.G20
	cO = base.B2i32(au == nf)
	goto bv
dZ:
	gV = m.Env.PyErr_Occurred(m)
	a = m.M
	if gV == 0 {
		goto ef
	}
	nj = m.G17
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	nl = m.Env.PyErr_GivenExceptionMatches(m, gV, nk)
	a = m.M
	if nl == 0 {
		goto a4
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ef:
	gW = Fn9297(m, cP)
	a = m.M
	if gW == 0 {
		goto a4
	}
	ab = gW
	goto bw
d0:
	np = m.Env.PyObject_GetAttr(m, ab, gX)
	a = m.M
	E = np
	goto d1
d2:
	gZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gZ {
		goto bB
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = g0
	if g0 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bB:
	g1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < g1 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = g1 + 1
eg:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = c
	nq = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = E
	bM = 0
	O = m.Env.PyObject_VectorcallMethod(m, nr, b+256, int32(-2147483646), bM)
	a = m.M
	g2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < g2 {
		goto aw
	}
	cR = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cR
	if cR != 0 {
		g4 = cR
		goto eh
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	g3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < g3 {
		goto aw
	}
	g4 = g3
eh:
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = g5
	if g5 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aw:
	if O == 0 {
		ik = cQ
		goto a5
	}
	ns = m.G23
	if O == ns {
		goto bC
	}
	nt = m.G24
	if O == nt {
		goto bC
	}
	nu = m.G5
	if O != nu {
		goto ei
	}
bC:
	nv = m.G23
	g9 = base.B2i32(O == nv)
	goto bb
ei:
	g6 = 0
	g7 = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if g6 <= g7 {
		g9 = g7
		goto bb
	}
	g8 = 0
	aW = g6
	aX = cQ
	aY = g8
	aZ = g8
	a0 = O
	goto Z
ej:
	Q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if Q != 0 {
		goto ek
	}
	hw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hw + 16871
	nP = m.G18
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	nR = m.Env.PyErr_Format(m, nQ, hw+55644, b+160)
	a = m.M
	hx = 0
	j = aQ
	k = 1020
	l = hx
	n = hx
	goto b
bd:
	aR = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aR != 0 {
		goto el
	}
	hr = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = hr + 14312
	nI = m.G18
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	nK = m.Env.PyErr_Format(m, nJ, hr+55644, b+144)
	a = m.M
	hu = bM
em:
	hv = 0
	j = hv
	k = 1017
	l = hu
	n = hv
	goto b
dl:
	nB = m.Env.PyObject_GetAttr(m, av, hc)
	a = m.M
	F = nB
	goto dm
dn:
	he = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < he {
		goto bD
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hf
	if hf != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bD:
	hg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hg {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = hg + 1
en:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = c
	nC = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = F
	aQ = 0
	P = m.Env.PyObject_VectorcallMethod(m, nD, b+256, int32(-2147483646), aQ)
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hh {
		goto ax
	}
	cS = hh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cS
	if cS != 0 {
		hj = cS
		goto eo
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	hi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hi {
		goto ax
	}
	hj = hi
eo:
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hk
	if hk != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ax:
	if P == 0 {
		aU = aQ
		aV = bN
		goto o
	}
	nE = m.G23
	if P == nE {
		goto bE
	}
	nF = m.G24
	if P == nF {
		goto bE
	}
	nG = m.G5
	if P != nG {
		goto ep
	}
bE:
	nH = m.G23
	ho = base.B2i32(P == nH)
eq:
	hp = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hp {
		goto bF
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hq
	if hq != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bF:
	if ho == 0 {
		goto ej
	}
	goto bd
ep:
	hl = 0
	hm = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	if hl <= hm {
		ho = hm
		goto eq
	}
	hn = 0
	aW = hn
	aX = bN
	aY = hn
	aZ = hl
	a0 = P
	goto Z
el:
	nL = m.G23
	if aR == nL {
		goto bG
	}
	nM = m.G24
	if aR == nM {
		goto bG
	}
	nN = m.G5
	if aR != nN {
		goto er
	}
bG:
	nO = m.G23
	h3 = base.B2i32(aR == nO)
	goto a6
er:
	hs = 0
	ht = m.Env.PyObject_IsTrue(m, aR)
	a = m.M
	if hs <= ht {
		h3 = ht
		goto a6
	}
	hu = hs
	goto em
ek:
	hy = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hy {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = hy + 1
es:
	nS = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if nS == 0 {
		hz = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+176)) = hz + 14312
		nT = m.G18
		nU = *(*int32)(unsafe.Add(a, uint32(nT)))
		nV = m.Env.PyErr_Format(m, nU, hz+55644, b+176)
		a = m.M
		j = aQ
		k = 1020
		l = 0
		n = Q
		goto b
	}
	hA = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if hA != 0 {
		goto et
	}
	hB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = hB + 57833
	nW = m.G18
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	nY = m.Env.PyErr_Format(m, nX, hB+55644, b+192)
	a = m.M
eu:
	j = aQ
	k = 1021
	l = 0
	n = Q
	goto b
ev:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aS
	nZ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = nZ
	n0 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[85])))
	if aD == 0 {
		hK = aS
		hL = Q
		goto ew
	}
	hC = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hC {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = hC + 1
ex:
	n1 = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[86])))
	bO = m.Env.PyObject_VectorcallMethod(m, n2, b+256, int32(-2147483646), aD)
	a = m.M
	hD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hD {
		goto bH
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hE
	if hE != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bH:
	hF = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hF {
		goto bI
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hG
	if hG != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bI:
	hH = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hH {
		goto bJ
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hI
	if hI != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bJ:
	if bO != 0 {
		goto ey
	}
	hJ = 0
	hK = hJ
	hL = hJ
ew:
	j = aQ
	k = 1020
	l = hK
	n = hL
	goto b
et:
	aS = Fn9522(m, l1, hA)
	a = m.M
	if aS != 0 {
		goto ev
	}
	goto eu
ey:
	hM = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hM {
		goto bK
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hN
	if hN != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
bK:
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Fn9259(m, n3)
	a = m.M
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hO
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn9259(m, n4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hO
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Fn9259(m, n5)
	a = m.M
	bl = b + 300
	goto s
dj:
	ob = m.Env.PyThreadState_Get(m)
	a = m.M
	oc = *(*int32)(unsafe.Add(a, uint32(b)+292))
	od = *(*int32)(unsafe.Add(a, uint32(b)+296))
	oe = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Fn9319(m, ob, oc, od, oe)
	a = m.M
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aT
	j = aT
	k = 1019
	l = aT
	n = aT
	goto b
cZ:
	og = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	iQ = *(*int32)(unsafe.Add(a, uint32(og)+84))
	if iQ&67108864 == 0 {
		goto ez
	}
	oh = Fn9302(m, aE, aw)
	a = m.M
	c0 = oh
bL:
	iV = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if c0 == 0 {
		c1 = iV
		goto bM
	}
	da = iV
	goto aW
bM:
	oq = m.G55
	if c1 == 0 {
		G = R
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(oq)))
	if aF == ax {
		goto ay
	}
	or = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	iW = *(*int32)(unsafe.Add(a, uint32(or)+84))
	if iW&67108864 == 0 {
		goto eA
	}
	os = Fn9302(m, aF, ax)
	a = m.M
	c5 = os
bN:
	if c5 == 0 {
		G = R
		goto i
	}
ay:
	i1 = m.G1
	Fn9284(m, i1+66953, R, i1+2460)
	a = m.M
	Fn9285(m, w, b+300, b+296, b+292)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if a1 != 0 {
		goto eB
	}
	i2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i2 + 14312
	oA = m.G18
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	oC = m.Env.PyErr_Format(m, oB, i2+55644, b+64)
	a = m.M
	G = 1026
	goto i
bO:
	op = *(*int32)(unsafe.Add(a, uint32(w)+88))
	c1 = op
	goto bM
ez:
	oi = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	oj = *(*int32)(unsafe.Add(a, uint32(oi)+84))
	if -1 < oj {
		goto z
	}
	if -1 < iQ {
		goto z
	}
	ok = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	if ok&1073741824 == 0 {
		goto z
	}
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+87)))
	if ol&64 == 0 {
		goto z
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aE)+172))
	if cX == 0 {
		goto eC
	}
	iR = *(*int32)(unsafe.Add(a, uint32(cX)+8))
	if iR < 1 {
		goto bO
	}
	cY = cX + 16
	iS = iR
eD:
	om = *(*int32)(unsafe.Add(a, uint32(cY)))
	if om == aw {
		goto aX
	}
	iT = iS + -1
	if iT == 0 {
		goto bO
	}
	cY = cY + 4
	iS = iT
	goto eD
eE:
	oo = m.G20
	c0 = base.B2i32(aw == oo)
	goto bL
z:
	on = m.Env.PyErr_GivenExceptionMatches(m, aE, aw)
	a = m.M
	c0 = on
	goto bL
eC:
	cZ = aE
eF:
	if cZ == 0 {
		goto eE
	}
	iU = *(*int32)(unsafe.Add(a, uint32(cZ)+128))
	if iU == aw {
		goto aX
	}
	cZ = iU
	goto eF
eA:
	ot = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	ou = *(*int32)(unsafe.Add(a, uint32(ot)+84))
	if -1 < ou {
		goto A
	}
	if -1 < iW {
		goto A
	}
	ov = *(*int32)(unsafe.Add(a, uint32(aF)+84))
	if ov&1073741824 == 0 {
		goto A
	}
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+87)))
	if ow&64 == 0 {
		goto A
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aF)+172))
	if c2 == 0 {
		goto eG
	}
	iX = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	if iX < 1 {
		G = R
		goto i
	}
	c3 = c2 + 16
	iY = iX
eH:
	ox = *(*int32)(unsafe.Add(a, uint32(c3)))
	if ox == ax {
		goto ay
	}
	iZ = iY + -1
	if iZ == 0 {
		G = R
		goto i
	}
	c3 = c3 + 4
	iY = iZ
	goto eH
A:
	oz = m.Env.PyErr_GivenExceptionMatches(m, aF, ax)
	a = m.M
	c5 = oz
	goto bN
eG:
	c4 = aF
eI:
	if c4 == 0 {
		goto eJ
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(c4)+128))
	if i0 != ax {
		c4 = i0
		goto eI
	}
	goto ay
eJ:
	oy = m.G20
	c5 = base.B2i32(ax == oy)
	goto bN
eB:
	oD = m.G23
	if a1 == oD {
		goto bP
	}
	oE = m.G24
	if a1 == oE {
		goto bP
	}
	oF = m.G5
	if a1 != oF {
		goto eK
	}
bP:
	oG = m.G23
	i4 = base.B2i32(a1 == oG)
eL:
	if i4 == 0 {
		goto da
	}
	oH = m.G5
	i5 = *(*int32)(unsafe.Add(a, uint32(oH)))
	if 1073741823 < i5 {
		goto eM
	}
	oI = m.G5
	*(*int32)(unsafe.Add(a, uint32(oI))) = i5 + 1
eM:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	i6 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < i6 {
		goto bQ
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = i7
	if i7 != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	i8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < i8 {
		goto bR
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = i9
	if i9 != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	ja = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < ja {
		goto bS
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = jb
	if jb != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
bS:
	jc = *(*int32)(unsafe.Add(a, uint32(w)+92))
	bX = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = Y
	jd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = jd
	if bX == jd {
		goto az
	}
	je = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < je {
		goto az
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = jf
	if jf != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
az:
	if g == 0 {
		goto aA
	}
	jg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < jg {
		goto aA
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = jh
	if jh != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aA:
	oJ = m.G5
	if h == 0 {
		r = oJ
		s = d
		t = b
		u = c
		v = e
		goto d
	}
	ji = *(*int32)(unsafe.Add(a, uint32(h)))
	oK = m.G5
	if 1073741823 < ji {
		r = oK
		s = d
		t = b
		u = c
		v = e
		goto d
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = jj
	oL = m.G5
	if jj != 0 {
		r = oL
		s = d
		t = b
		u = c
		v = e
		goto d
	}
	jk = d
	jl = b
	jm = c
	jn = e
	goto aZ
eK:
	i3 = m.Env.PyObject_IsTrue(m, a1)
	a = m.M
	if 0 <= i3 {
		i4 = i3
		goto eL
	}
	G = 1026
	goto i
}
func Fn11574(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bT, l6, b, l7, dq, l8, dr, l9, ma, A, ds, mb, mc, md, me, dt int32
	var du, dv, dw, dx, dy, dz, dA, aQ, mf, mg, mh, dB, dC, dD, bU, cy int32
	var mi, mj, mk, dE, dF, ml, mm, B, dG, dH, dI, dJ, P, mn, mo, bV int32
	var dK, cz, dL, dM, dN, dO, dP, mp, dQ, mq, dR, mr, ms, C, dS, mt int32
	var mu, mv, mw, dT, dU, dV, dW, dX, mx, bW, my, dY, mz, mA, D, dZ int32
	var d0, a4, mB, mC, r, d1, cA, d2, d3, d4, mD, d5, mE, d6, mF, mG int32
	var aA, bX, d7, a5, aR, d8, d9, ea, eb, mH, ec, mI, ed, mJ, mK, ee int32
	var ef, eg, eh, mL, ei, mM, ej, mN, mO, E, ek, el, mP, mQ, bY, bZ int32
	var em, cB, en, eo, ep, eq, er, mR, es, mS, et, mT, mU, Q, cC, mV int32
	var eu, mW, ev, mX, mY, R, mZ, ew, m0, ex, m1, m2, ey, ez, aB, eA int32
	var eB, eC, eD, m3, eE, m4, m5, S, cD, m6, eF, m7, eG, m8, m9, T int32
	var eH, eI, eJ, eK, a6, na, eL, nb, eM, nc, nd, eN, eO, a7, eP, eQ int32
	var eR, eS, eT, eU, eV, c, ne, eW, nf, eX, ng, nh, U, cE, ni, eY int32
	var nj, eZ, nk, nl, V, nm, e0, nn, e1, no, np, e2, e3, e4, e5, e6 int32
	var e7, nq, e8, nr, e9, ns, nt, W, cF, cG, nu, fa, nv, fb, nw, nx int32
	var X, ny, fc, nz, fd, nA, nB, fe, ff, fg, fh, fi, fj, nC, fk, nD int32
	var fl, nE, nF, F, fm, L, nG, nH, nI, nJ, fn, fo, fp, fq, fr, nK int32
	var fs, nL, ft, nM, nN, aC, cH, nO, nP, a8, fu, fv, fw, fx, fy, fz int32
	var cI, nQ, nR, b0, nS, nT, bC, a9, fA, fB, nU, fC, nV, fD, nW, nX int32
	var aD, cJ, cK, nY, nZ, ba, fE, fF, fG, fH, fI, fJ, cL, n0, n1, b1 int32
	var n2, n3, bD, bb, fK, fL, n4, fM, n5, fN, n6, n7, Y, bE, n8, fO int32
	var n9, fP, oa, ob, aE, fQ, fR, oc, od, bc, fS, N, aF, fT, fU, fV int32
	var fW, oe, of, og, oh, fX, fY, aS, fZ, f0, f1, oi, b2, oj, f2, ok int32
	var ol, G, f3, om, on, oo, op, f4, f5, f6, f7, f8, f9, ga, gb, gc int32
	var gd, ge, gf, gg, gh, gi, gj, cM, oq, gk, Z, or, gl, os, ot, w int32
	var cN, gm, ou, ov, aG, gn, ow, gp, ox, gq, oy, oz, x, gr, gs, gt int32
	var gu, oA, oB, aH, gv, oC, gw, oD, gx, oE, oF, aa, oG, gy, oH, gz int32
	var oI, oJ, aT, gA, gB, oK, gC, oL, gD, oM, oN, ab, gE, oO, gF, oP int32
	var gG, oQ, oR, aI, gH, gI, gJ, gK, oS, gL, oT, gM, oU, oV, ac, gN int32
	var oW, gO, oX, gP, oY, oZ, bd, gQ, gR, o0, o1, cO, cP, gS, gT, gU int32
	var gV, cQ, gW, bF, gX, bG, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7 int32
	var aJ, o2, o3, b3, g8, g9, ha, hb, cR, hc, hd, o4, he, o5, hf, o6 int32
	var o7, H, cS, hg, b4, o8, o9, aU, hh, cT, hi, hj, hk, pa, hl, pb int32
	var hm, pc, pd, ad, pe, hn, pf, ho, pg, ph, hp, hq, hr, hs, aV, ht int32
	var hu, hv, hw, pi, hx, pj, pk, I, b5, hy, b6, pl, pm, aK, hz, cU int32
	var hA, hB, hC, pn, hD, po, hE, pp, pq, ae, pr, hF, ps, hG, pt, pu int32
	var hH, hI, hJ, hK, hL, hM, pv, hN, pw, hO, px, py, o, b7, b8, hP int32
	var pz, hQ, pA, hR, pB, pC, af, be, pD, hS, pE, hT, pF, pG, bf, bH int32
	var hU, hV, pH, pI, b9, hW, hX, hY, hZ, h0, h1, bI, h2, h3, pJ, h4 int32
	var pK, h5, pL, pM, p, ca, h6, pN, h7, pO, h8, pP, pQ, y, h9, pR int32
	var ia, pS, ib, pT, pU, bg, cb, pV, pW, bJ, ic, id, ie, ig, ih, ii int32
	var pX, pY, cc, ij, ik, il, im, in, io, bK, ip, iq, pZ, ir, p0, is int32
	var p1, p2, q, cd, it, p3, iu, p4, iv, p5, p6, ag, p7, iw, p8, ix int32
	var p9, qa, bh, bL, iy, iz, qb, qc, ce, iA, iB, iC, iD, iE, iF, iG int32
	var iH, iI, iJ, iK, s, qd, iL, qe, iM, qf, qg, ah, cf, qh, iN, qi int32
	var iO, qj, qk, aL, iP, iQ, ql, iR, qm, iS, qn, qo, aW, qp, iT, iU int32
	var iV, iW, qq, iX, qr, iY, qs, qt, O, bM, qu, iZ, qv, i0, qw, qx int32
	var ai, qy, i1, qz, i2, qA, qB, aM, i3, i4, qC, i5, qD, i6, qE, qF int32
	var aj, qG, i7, qH, i8, qI, qJ, aX, i9, bi, ja, jb, jc, qK, bj, jd int32
	var je, jf, jg, jh, ji, qL, jj, qM, jk, qN, qO, ak, qP, jl, qQ, jm int32
	var qR, qS, qT, qU, jn, jo, jp, jq, jr, js, jt, ju, cV, cW, cX, aY int32
	var jv, bk, cY, cZ, al, c0, c1, c2, c3, c4, c5, jw, jx, jy, jz, c6 int32
	var jA, jB, jC, jD, jE, jF, jG, jH, c7, c8, jI, jJ, jK, aN, jL, jM int32
	var aZ, bN, aO, jN, jO, jP, cg, ch, ci, cj, bl, c9, da, db, J, K int32
	var jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5 int32
	var j6, j7, j8, j9, ka, bO, kb, kc, kd, ke, kf, kg, a0, dc, dd, de int32
	var df, dg, bm, kh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, a1 int32
	var a2, a3, bn, bo, bp, bq, kt, ku, kv, kw, kx, bP, ky, kz, kA, kB int32
	var kC, kD, kE, kF, kG, kH, am, an, ao, ap, aq, ar, as, at, au, av int32
	var aw, kI, br, bs, kJ, kK, kL, aP, kM, kN, kO, kP, kQ, kR, kS, kT int32
	var kU, kV, kW, kX, d, e, t, u, v, f, g, h, i, j, k, l int32
	var n, bt, ck, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7, k8, k9, la int32
	var lb, lc, ld, le, lf, lg, lh, li, ax, dh, qV, lj, lk, di, ll, bQ int32
	var lm, dj, ln, ay, az, dk, qW, lo, qX, lp, qY, qZ, z, q0, lq, q1 int32
	var lr, q2, q3, q4, q5, ls, lt, lu, lv, cl, lw, lx, ly, lz, lA, lB int32
	var bu, cm, cn, q6, q7, co, lC, lD, lE, lF, lG, lH, dl, lI, cp, lJ int32
	var lK, lL, lM, lN, lO, cq, lP, lQ, lR, cr, lS, lT, lU, cs, ct, lV int32
	var lW, bR, bS, dm, dn, do, dp, cu, cv, cw, cx, lX, lY, bv, bw, bx int32
	var lZ, by, bz, bA, l2, l3, l4, l5, bB int32
	_ = q7
	bT = 0
	l6 = m.G0
	b = l6 - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bT
	l7 = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[89])))
	l8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(l8)+72))
	if dr == bT {
		goto bG
	}
	l9 = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, l1, dq)
	a = m.M
	A = l9
bH:
	if A != 0 {
		goto bI
	}
	ds = 0
	bv = 1371
	bw = ds
	bx = ds
f:
	lZ = m.G1
	Fn11252(m, lZ+52913, bv, lZ+2891)
	a = m.M
	by = 0
	bz = bw
	bA = bx
V:
	if bz == 0 {
		goto n
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < l2 {
		goto n
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = l3
	if l3 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
n:
	if bA == 0 {
		bB = by
		goto g
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < l4 {
		bB = by
		goto g
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = l5
	if l5 != 0 {
		bB = by
		goto g
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	bB = by
g:
	m.G0 = b + 48
	return bB
bG:
	ma = m.Env.PyObject_GetAttr(m, l1, dq)
	a = m.M
	A = ma
	goto bH
bI:
	mb = m.G23
	if A == mb {
		goto W
	}
	mc = m.G24
	if A == mc {
		goto W
	}
	md = m.G5
	if A != md {
		goto bJ
	}
W:
	me = m.G23
	dv = base.B2i32(A == me)
bK:
	dw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dw {
		goto X
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dx
	if dx != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
X:
	if dv == 0 {
		goto bL
	}
	dy = m.G5
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < dz {
		bB = dy
		goto g
	}
	dA = m.G5
	*(*int32)(unsafe.Add(a, uint32(dA))) = dz + 1
	bB = dA
	goto g
Y:
	lX = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < lX {
		bv = cv
		bw = cw
		bx = cx
		goto f
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = lY
	if lY != 0 {
		bv = cv
		bw = cw
		bx = cx
		goto f
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	bv = cv
	bw = cw
	bx = cx
	goto f
Z:
	if dm == 0 {
		bv = dn
		bw = do
		bx = dp
		goto f
	}
	cu = dm
	cv = dn
	cw = do
	cx = dp
	goto Y
bJ:
	dt = 0
	du = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if dt <= du {
		dv = du
		goto bK
	}
	dm = A
	dn = 1371
	do = 0
	dp = dt
	goto Z
bL:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aQ != 0 {
		goto bM
	}
	mf = m.G1
	mg = m.G6
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	m.Env.PyErr_SetString(m, mh, mf+42410)
	a = m.M
	br = 0
	bs = 1374
h:
	kJ = br
	kK = bs
	kL = 0
bN:
	aP = 0
	kM = kJ
	kN = aP
	kO = kK
	kP = aP
	kQ = kL
	kR = aP
	kS = aP
	kT = aP
	kU = aP
	kV = aP
	kW = aP
bO:
	kX = 0
	d = kM
	e = kN
	t = kO
	u = kX
	v = kX
	f = kP
	g = kQ
	h = kR
	i = kS
	j = kT
	k = kU
	l = kV
	n = kW
a:
	bt = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ck
	if e == ck {
		goto o
	}
	kY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < kY {
		goto o
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = kZ
	if kZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if g == 0 {
		goto p
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < k0 {
		goto p
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = k1
	if k1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if i == 0 {
		goto q
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < k2 {
		goto q
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = k3
	if k3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if j == 0 {
		goto r
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < k4 {
		goto r
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = k5
	if k5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	if k == 0 {
		goto s
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < k6 {
		goto s
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = k7
	if k7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	if l == 0 {
		goto t
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < k8 {
		goto t
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = k9
	if k9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	if n == 0 {
		goto u
	}
	la = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < la {
		goto u
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = lb
	if lb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if h == 0 {
		goto v
	}
	lc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < lc {
		goto v
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ld
	if ld != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if f == 0 {
		goto w
	}
	le = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < le {
		goto w
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = lf
	if lf != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	if d == 0 {
		goto x
	}
	lg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < lg {
		goto x
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = lh
	if lh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	li = *(*int32)(unsafe.Add(a, uint32(bt)+92))
	ax = *(*int32)(unsafe.Add(a, uint32(li)))
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(li))) = dh
	if ax == dh {
		goto bP
	}
	qV = m.G5
	if ax != qV {
		goto bQ
	}
bP:
	if ax == 0 {
		goto y
	}
	lj = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < lj {
		goto y
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = lk
	if lk != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
y:
	ln = 0
	ay = ln
	az = ln
	dk = dh
bR:
	Fn11253(m, bt, b+44, b+40, b+36)
	a = m.M
	qW = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[92])))
	qX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	lp = *(*int32)(unsafe.Add(a, uint32(qX)+72))
	if lp == 0 {
		goto bS
	}
	qY = m.T0[lp].(func(*base.Module, int32, int32) int32)(m, l1, lo)
	a = m.M
	z = qY
bT:
	if z == 0 {
		goto aa
	}
	q0 = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[93])))
	q1 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	lr = *(*int32)(unsafe.Add(a, uint32(q1)+76))
	if lr == 0 {
		goto bU
	}
	q2 = m.G24
	q3 = m.T0[lr].(func(*base.Module, int32, int32, int32) int32)(m, z, lq, q2)
	a = m.M
	ls = q3
bV:
	if ls < 0 {
		goto aa
	}
	lt = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < lt {
		goto ab
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = lu
	if lu != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ab:
	lv = *(*int32)(unsafe.Add(a, uint32(bt)+92))
	cl = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = dk
	if cl == 0 {
		goto z
	}
	lw = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < lw {
		goto z
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = lx
	if lx != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
z:
	if ay == 0 {
		goto A
	}
	ly = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ly {
		goto A
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = lz
	if lz != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
A:
	if az == 0 {
		goto B
	}
	lA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < lA {
		goto B
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = lB
	if lB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
B:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cn == 0 {
		goto ac
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(cn)+20))
	if q6 == bu {
		goto ac
	}
	q7 = m.Env.PyException_SetTraceback(m, cn, bu)
	a = m.M
ac:
	co = *(*int32)(unsafe.Add(a, uint32(bt)+88))
	*(*int32)(unsafe.Add(a, uint32(bt)+88)) = cn
	if co == 0 {
		goto C
	}
	lC = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < lC {
		goto C
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = lD
	if lD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
C:
	if cm == 0 {
		goto D
	}
	lE = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < lE {
		goto D
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = lF
	if lF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
D:
	if bu == 0 {
		goto E
	}
	lG = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < lG {
		goto E
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = lH
	if lH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
E:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dl
	bR = dl
	bS = t
l:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	dm = bR
	dn = bS
	do = u
	dp = v
	goto Z
bM:
	dB = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dB {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dB + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	dC = b + 4
	dD = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[90])))
	cy = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	mi = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[91])))
	if cy != mi {
		goto bX
	}
	dE = 24
bY:
	dF = *(*int32)(unsafe.Add(a, uint32(bU+dE)))
	if dF == 0 {
		goto ad
	}
	ml = m.T0[dF].(func(*base.Module, int32, int32, int32, int32) int32)(m, bU, dC, -2147483646, 0)
	a = m.M
	B = ml
bZ:
	dG = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dG {
		goto ae
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dH
	if dH != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ae:
	dI = 1374
	if B != 0 {
		goto b0
	}
	br = 0
	bs = dI
	goto h
ad:
	mm = m.Env.PyObject_VectorcallDict(m, bU, dC, int32(-2147483646), int32(0))
	a = m.M
	B = mm
	goto bZ
bX:
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+85)))
	if mj&8 == 0 {
		goto ad
	}
	mk = *(*int32)(unsafe.Add(a, uint32(cy)+28))
	dE = mk
	goto bY
b0:
	dJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dJ {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = dJ + 1
b1:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	mn = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	bV = m.Env.PyObject_VectorcallMethod(m, mo, b, int32(-2147483647), P)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dK {
		goto F
	}
	cz = dK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cz
	if cz != 0 {
		dM = cz
		goto b2
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dL {
		goto F
	}
	dM = dL
b2:
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dN
	if dN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
F:
	if bV == 0 {
		br = P
		bs = dI
		goto h
	}
	dO = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < dO {
		goto af
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = dP
	if dP != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
af:
	mp = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[95])))
	mq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(mq)+72))
	if dR == 0 {
		goto b3
	}
	mr = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, l1, dQ)
	a = m.M
	C = mr
b4:
	dS = 1376
	if C == 0 {
		br = P
		bs = dS
		goto h
	}
	mt = m.G23
	if C == mt {
		goto ag
	}
	mu = m.G24
	if C == mu {
		goto ag
	}
	mv = m.G5
	if C != mv {
		goto b5
	}
ag:
	mw = m.G23
	dV = base.B2i32(C == mw)
b6:
	dW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dW {
		goto ah
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dX
	if dX != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ah:
	mx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(mx)+72))
	if dV == 0 {
		goto b7
	}
	my = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[95])))
	if bW == 0 {
		goto b8
	}
	mz = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, l1, dY)
	a = m.M
	D = mz
b9:
	dZ = 1377
	if D == 0 {
		br = P
		bs = dZ
		goto h
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d0 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = d0 + 1
ca:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a4
	mB = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	r = m.Env.PyObject_VectorcallMethod(m, mC, b, int32(-2147483647), a4)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d1 {
		goto G
	}
	cA = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cA
	if cA != 0 {
		d3 = cA
		goto cb
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d2 {
		goto G
	}
	d3 = d2
cb:
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d4
	if d4 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	if r != 0 {
		goto cc
	}
	kJ = 0
	kK = dZ
	kL = a4
	goto bN
b3:
	ms = m.Env.PyObject_GetAttr(m, l1, dQ)
	a = m.M
	C = ms
	goto b4
c:
	kI = 0
	d = am
	e = kI
	t = an
	u = ao
	v = kI
	f = ap
	g = aq
	h = ar
	i = as
	j = at
	k = au
	l = av
	n = aw
	goto a
ai:
	am = ky
	an = kz
	ao = kA
	ap = kB
	aq = kC
	ar = 0
	as = kD
	at = kE
	au = kF
	av = kG
	aw = kH
	goto c
aj:
	bP = 0
	ky = kt
	kz = ku
	kA = kv
	kB = bP
	kC = kw
	kD = kx
	kE = bP
	kF = bP
	kG = bP
	kH = bP
	goto ai
e:
	kt = bn
	ku = bo
	kv = bp
	kw = bq
	kx = 0
	goto aj
d:
	bn = 0
	bo = a1
	bp = a2
	bq = a3
	goto e
ak:
	ks = 0
	d = kh
	e = ki
	t = kj
	u = kk
	v = ks
	f = kl
	g = km
	h = ks
	i = kn
	j = ko
	k = kp
	l = kq
	n = kr
	goto a
H:
	bm = 0
	kh = dc
	ki = dd
	kj = de
	kk = df
	kl = bm
	km = dg
	kn = bm
	ko = bm
	kp = bm
	kq = bm
	kr = bm
	goto ak
al:
	dc = 0
	dd = aA
	de = bX
	df = r
	dg = a4
	goto H
am:
	a0 = 0
	d = kb
	e = kc
	t = kd
	u = ke
	v = a0
	f = a0
	g = kf
	h = kg
	i = a0
	j = a0
	k = a0
	l = a0
	n = a0
	goto a
an:
	bO = 0
	ky = j6
	kz = j7
	kA = j8
	kB = j9
	kC = ka
	kD = bO
	kE = bO
	kF = bO
	kG = bO
	kH = bO
	goto ai
ao:
	j6 = 0
	j7 = j3
	j8 = r
	j9 = j4
	ka = j5
	goto an
ap:
	j2 = 0
	bn = j2
	bo = j0
	bp = j1
	bq = j2
	goto e
aq:
	kM = jQ
	kN = jR
	kO = jS
	kP = jT
	kQ = jU
	kR = 0
	kS = jV
	kT = jW
	kU = jX
	kV = jY
	kW = jZ
	goto bO
i:
	ne = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[97])))
	nf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(nf)+72))
	if eX == 0 {
		goto cd
	}
	ng = m.T0[eX].(func(*base.Module, int32, int32) int32)(m, l1, eW)
	a = m.M
	U = ng
ce:
	cE = 1383
	if U == 0 {
		J = P
		K = cE
		goto b
	}
	ni = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[98])))
	nj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(nj)+72))
	if eZ == 0 {
		goto cf
	}
	nk = m.T0[eZ].(func(*base.Module, int32, int32) int32)(m, l1, eY)
	a = m.M
	V = nk
cg:
	if V == 0 {
		c9 = P
		da = cE
		db = U
		goto I
	}
	nm = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[99])))
	nn = *(*int32)(unsafe.Add(a, uint32(V)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(nn)+76))
	if e1 == 0 {
		goto ch
	}
	no = m.T0[e1].(func(*base.Module, int32, int32, int32) int32)(m, V, e0, U)
	a = m.M
	e2 = no
ci:
	e3 = 0
	if e2 < e3 {
		cg = e3
		ch = V
		ci = cE
		cj = U
		goto m
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e4 {
		goto ar
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e5
	if e5 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ar:
	e6 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < e6 {
		goto as
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = e7
	if e7 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
as:
	nq = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[100])))
	nr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(nr)+72))
	if e9 == 0 {
		goto cj
	}
	ns = m.T0[e9].(func(*base.Module, int32, int32) int32)(m, l1, e8)
	a = m.M
	W = ns
ck:
	cF = 1384
	cG = 0
	if W == cG {
		J = cG
		K = cF
		goto b
	}
	nu = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[98])))
	nv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(nv)+72))
	if fb == 0 {
		goto cl
	}
	nw = m.T0[fb].(func(*base.Module, int32, int32) int32)(m, l1, fa)
	a = m.M
	X = nw
cm:
	if X == 0 {
		jN = cG
		jO = W
		jP = cF
		goto at
	}
	ny = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[101])))
	nz = *(*int32)(unsafe.Add(a, uint32(X)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(nz)+76))
	if fd == 0 {
		goto cn
	}
	nA = m.T0[fd].(func(*base.Module, int32, int32, int32) int32)(m, X, fc, W)
	a = m.M
	fe = nA
co:
	ff = 0
	if fe < ff {
		cg = ff
		ch = W
		ci = cF
		cj = X
		goto m
	}
	fg = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fg {
		goto au
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fh
	if fh != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
au:
	fi = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fi {
		goto av
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fj
	if fj != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
av:
	nC = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[102])))
	nD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(nD)+72))
	if fl == 0 {
		goto cp
	}
	nE = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, l1, fk)
	a = m.M
	F = nE
cq:
	fm = 1386
	L = 0
	if F == L {
		bN = fm
		goto j
	}
	nG = m.G23
	if F == nG {
		goto aw
	}
	nH = m.G24
	if F == nH {
		goto aw
	}
	nI = m.G5
	if F != nI {
		goto cr
	}
aw:
	nJ = m.G23
	fp = base.B2i32(F == nJ)
cs:
	fq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fq {
		goto ax
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fr
	if fr != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ax:
	if fp != 0 {
		goto ay
	}
	nK = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[100])))
	nL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(nL)+72))
	if ft == 0 {
		goto ct
	}
	nM = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, l1, fs)
	a = m.M
	aC = nM
cu:
	cH = 1387
	if aC == 0 {
		bN = cH
		goto j
	}
	nO = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[103])))
	a8 = Fn11250(m, nP)
	a = m.M
	if a8 == 0 {
		jL = cH
		jM = aC
		goto az
	}
	fu = 0
	fv = Fn11462(m, aC, a8)
	a = m.M
	if fv < fu {
		cg = fu
		ch = a8
		ci = cH
		cj = aC
		goto m
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fw {
		goto aA
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fx
	if fx != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aA:
	fy = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fy {
		goto aB
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fz
	if fz != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aB:
	if fv == 0 {
		goto cv
	}
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = cI
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = nR
	b0 = 1388
	nS = m.G6
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	bC = Fn11261(m, nT, b+4, -2147483647)
	a = m.M
	if bC == cI {
		J = cI
		K = b0
		goto b
	}
	a9 = 0
	Fn11302(m, bC, a9, a9, a9)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fA {
		J = a9
		K = b0
		goto b
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = fB
	if fB != 0 {
		J = a9
		K = b0
		goto b
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	bn = a9
	bo = b0
	bp = c
	bq = 0
	goto e
aC:
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
	c = eU
	goto i
cw:
	na = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[105])))
	nb = *(*int32)(unsafe.Add(a, uint32(T)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(nb)+76))
	if eM == 0 {
		goto cx
	}
	nc = m.T0[eM].(func(*base.Module, int32, int32, int32) int32)(m, T, eL, S)
	a = m.M
	eN = nc
cy:
	eO = 0
	if eO <= eN {
		goto cz
	}
	a7 = 0
	jQ = a7
	jR = S
	jS = cD
	jT = T
	jU = eO
	jV = a7
	jW = a7
	jX = a7
	jY = a7
	jZ = a7
	goto aq
aD:
	a6 = 0
	jQ = eH
	jR = eI
	jS = eJ
	jT = a6
	jU = eK
	jV = a6
	jW = a6
	jX = a6
	jY = a6
	jZ = a6
	goto aq
b5:
	dT = 0
	dU = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if dT <= dU {
		dV = dU
		goto b6
	}
	eH = 0
	eI = C
	eJ = dS
	eK = dT
	goto aD
b7:
	m3 = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[100])))
	if bW == 0 {
		goto cA
	}
	m4 = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, l1, eE)
	a = m.M
	S = m4
cB:
	cD = 1382
	if S == 0 {
		br = P
		bs = cD
		goto h
	}
	m6 = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[98])))
	m7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(m7)+72))
	if eG == 0 {
		goto cC
	}
	m8 = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, l1, eF)
	a = m.M
	T = m8
cD:
	if T != 0 {
		goto cw
	}
	eH = P
	eI = S
	eJ = cD
	eK = 0
	goto aD
b8:
	mA = m.Env.PyObject_GetAttr(m, l1, dY)
	a = m.M
	D = mA
	goto b9
cc:
	mD = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[106])))
	mE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(mE)+72))
	if d6 == 0 {
		goto cE
	}
	mF = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, l1, d5)
	a = m.M
	aA = mF
cF:
	bX = 1378
	if aA == 0 {
		a1 = bX
		a2 = r
		a3 = a4
		goto d
	}
	d7 = m.Env.PyObject_Size(m, r)
	a = m.M
	if d7 == -1 {
		goto al
	}
	a5 = m.Env.PyLong_FromSsize_t(m, d7)
	a = m.M
	if a5 == 0 {
		goto al
	}
	aR = Fn11572(m, aA, a5)
	a = m.M
	if aR != 0 {
		goto cG
	}
	kb = 0
	kc = aA
	kd = bX
	ke = r
	kf = a4
	kg = a5
	goto am
cE:
	mG = m.Env.PyObject_GetAttr(m, l1, d5)
	a = m.M
	aA = mG
	goto cF
cG:
	d8 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d8 {
		goto aE
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = d9
	if d9 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aE:
	ea = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ea {
		goto aF
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eb
	if eb != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aF:
	mH = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[106])))
	mI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(mI)+76))
	if ed == 0 {
		goto cH
	}
	mJ = m.T0[ed].(func(*base.Module, int32, int32, int32) int32)(m, l1, ec, aR)
	a = m.M
	ee = mJ
cI:
	ef = 0
	if ee < ef {
		j3 = bX
		j4 = aR
		j5 = ef
		goto ao
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eg {
		goto aG
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eh
	if eh != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aG:
	mL = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[107])))
	mM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(mM)+72))
	if ej == 0 {
		goto cJ
	}
	mN = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, l1, ei)
	a = m.M
	E = mN
cK:
	ek = 1379
	if E == 0 {
		j0 = ek
		j1 = r
		goto ap
	}
	el = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < el {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = el + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	mP = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	bY = 0
	bZ = m.Env.PyObject_VectorcallMethod(m, mQ, b, int32(-2147483646), bY)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < em {
		goto J
	}
	cB = em + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cB
	if cB != 0 {
		eo = cB
		goto cM
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < en {
		goto J
	}
	eo = en
cM:
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ep
	if ep != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	if bZ == 0 {
		a1 = ek
		a2 = r
		a3 = bY
		goto d
	}
	eq = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < eq {
		goto aH
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = er
	if er != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
aH:
	mR = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[106])))
	mS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	et = *(*int32)(unsafe.Add(a, uint32(mS)+72))
	if et == 0 {
		goto cN
	}
	mT = m.T0[et].(func(*base.Module, int32, int32) int32)(m, l1, es)
	a = m.M
	Q = mT
cO:
	cC = 1380
	if Q == 0 {
		a1 = cC
		a2 = r
		a3 = bY
		goto d
	}
	mV = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[98])))
	mW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(mW)+72))
	if ev == 0 {
		goto cP
	}
	mX = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, l1, eu)
	a = m.M
	R = mX
cQ:
	if R == 0 {
		j3 = cC
		j4 = Q
		j5 = bY
		goto ao
	}
	mZ = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[105])))
	m0 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(m0)+76))
	if ex == 0 {
		goto cR
	}
	m1 = m.T0[ex].(func(*base.Module, int32, int32, int32) int32)(m, R, ew, Q)
	a = m.M
	ey = m1
cS:
	ez = 0
	if ez <= ey {
		goto cT
	}
	aB = 0
	d = aB
	e = R
	t = cC
	u = r
	v = aB
	f = Q
	g = ez
	h = aB
	i = aB
	j = aB
	k = aB
	l = aB
	n = aB
	goto a
cH:
	mK = m.Env.PyObject_SetAttr(m, l1, ec, aR)
	a = m.M
	ee = mK
	goto cI
cJ:
	mO = m.Env.PyObject_GetAttr(m, l1, ei)
	a = m.M
	E = mO
	goto cK
cN:
	mU = m.Env.PyObject_GetAttr(m, l1, es)
	a = m.M
	Q = mU
	goto cO
cP:
	mY = m.Env.PyObject_GetAttr(m, l1, eu)
	a = m.M
	R = mY
	goto cQ
cR:
	m2 = m.Env.PyObject_SetAttr(m, R, ew, Q)
	a = m.M
	ey = m2
	goto cS
cT:
	eA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eA {
		goto aI
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eB
	if eB != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aI:
	eC = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eC {
		c = r
		goto i
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eD
	if eD == 0 {
		eU = r
		eV = R
		goto aC
	}
	c = r
	goto i
cA:
	m5 = m.Env.PyObject_GetAttr(m, l1, eE)
	a = m.M
	S = m5
	goto cB
cC:
	m9 = m.Env.PyObject_GetAttr(m, l1, eF)
	a = m.M
	T = m9
	goto cD
cx:
	nd = m.Env.PyObject_SetAttr(m, T, eL, S)
	a = m.M
	eN = nd
	goto cy
cz:
	eP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eP {
		goto aJ
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eQ
	if eQ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aJ:
	eR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eR {
		c = 0
		goto i
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eS
	eT = 0
	if eS != 0 {
		c = eT
		goto i
	}
	eU = eT
	eV = T
	goto aC
cd:
	nh = m.Env.PyObject_GetAttr(m, l1, eW)
	a = m.M
	U = nh
	goto ce
b:
	bn = J
	bo = K
	bp = c
	bq = 0
	goto e
cf:
	nl = m.Env.PyObject_GetAttr(m, l1, eY)
	a = m.M
	V = nl
	goto cg
I:
	j6 = c9
	j7 = da
	j8 = c
	j9 = db
	ka = 0
	goto an
ch:
	np = m.Env.PyObject_SetAttr(m, V, e0, U)
	a = m.M
	e2 = np
	goto ci
m:
	bl = 0
	kh = cg
	ki = ch
	kj = ci
	kk = c
	kl = cj
	km = bl
	kn = bl
	ko = bl
	kp = bl
	kq = bl
	kr = bl
	goto ak
cj:
	nt = m.Env.PyObject_GetAttr(m, l1, e8)
	a = m.M
	W = nt
	goto ck
cl:
	nx = m.Env.PyObject_GetAttr(m, l1, fa)
	a = m.M
	X = nx
	goto cm
at:
	dc = jN
	dd = jO
	de = jP
	df = c
	dg = 0
	goto H
cn:
	nB = m.Env.PyObject_SetAttr(m, X, fc, W)
	a = m.M
	fe = nB
	goto co
cp:
	nF = m.Env.PyObject_GetAttr(m, l1, fk)
	a = m.M
	F = nF
	goto cq
j:
	aO = 0
	am = aO
	an = bN
	ao = c
	ap = aO
	aq = aO
	ar = L
	as = aO
	at = aO
	au = aO
	av = aO
	aw = aO
	goto c
cr:
	fn = 0
	fo = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if fo < fn {
		c9 = fn
		da = fm
		db = F
		goto I
	}
	fp = fo
	goto cs
az:
	aZ = 0
	am = aZ
	an = jL
	ao = c
	ap = jM
	aq = aZ
	ar = L
	as = aZ
	at = aZ
	au = aZ
	av = aZ
	aw = aZ
	goto c
ay:
	n4 = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[98])))
	n5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(n5)+72))
	if fN == 0 {
		goto cU
	}
	n6 = m.T0[fN].(func(*base.Module, int32, int32) int32)(m, l1, fM)
	a = m.M
	Y = n6
cV:
	bE = 1393
	if Y == 0 {
		bN = bE
		goto j
	}
	n8 = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[109])))
	n9 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(n9)+72))
	if fP == 0 {
		goto cW
	}
	oa = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, Y, fO)
	a = m.M
	aE = oa
cX:
	if aE == 0 {
		jL = bE
		jM = Y
		goto az
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fQ {
		goto aK
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fR
	if fR != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aK:
	oc = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[110])))
	bc = Fn11250(m, od)
	a = m.M
	if bc != 0 {
		goto cY
	}
	fS = 0
	kb = fS
	kc = aE
	kd = bE
	ke = c
	kf = fS
	kg = L
	goto am
ct:
	nN = m.Env.PyObject_GetAttr(m, l1, fs)
	a = m.M
	aC = nN
	goto cu
cv:
	nU = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[106])))
	nV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(nV)+72))
	if fD == 0 {
		goto cZ
	}
	nW = m.T0[fD].(func(*base.Module, int32, int32) int32)(m, l1, fC)
	a = m.M
	aD = nW
c0:
	cJ = 1389
	cK = 0
	if aD == cK {
		J = cK
		K = cJ
		goto b
	}
	nY = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[103])))
	ba = Fn11250(m, nZ)
	a = m.M
	if ba == 0 {
		jN = cK
		jO = aD
		jP = cJ
		goto at
	}
	fE = 0
	fF = Fn11462(m, aD, ba)
	a = m.M
	if fF < fE {
		cg = fE
		ch = aD
		ci = cJ
		cj = ba
		goto m
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fG {
		goto aL
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fH
	if fH != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aL:
	fI = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fI {
		goto aM
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fJ
	if fJ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aM:
	if fF == 0 {
		goto ay
	}
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = cL
	n0 = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n1
	b1 = 1390
	n2 = m.G6
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	bD = Fn11261(m, n3, b+4, -2147483647)
	a = m.M
	if bD == cL {
		J = cL
		K = b1
		goto b
	}
	bb = 0
	Fn11302(m, bD, bb, bb, bb)
	a = m.M
	fK = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fK {
		J = bb
		K = b1
		goto b
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = fL
	if fL != 0 {
		J = bb
		K = b1
		goto b
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	bn = bb
	bo = b1
	bp = c
	bq = 0
	goto e
cZ:
	nX = m.Env.PyObject_GetAttr(m, l1, fC)
	a = m.M
	aD = nX
	goto c0
cU:
	n7 = m.Env.PyObject_GetAttr(m, l1, fM)
	a = m.M
	Y = n7
	goto cV
cW:
	ob = m.Env.PyObject_GetAttr(m, Y, fO)
	a = m.M
	aE = ob
	goto cX
cY:
	N = Fn11495(m, aE, bc)
	a = m.M
	if N == 0 {
		aF = 0
		d = aF
		e = aE
		t = bE
		u = c
		v = aF
		f = bc
		g = aF
		h = L
		i = aF
		j = aF
		k = aF
		l = aF
		n = aF
		goto a
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fT {
		goto aN
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fU
	if fU != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aN:
	fV = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fV {
		goto aO
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fW
	if fW != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aO:
	oe = m.G23
	if N == oe {
		goto aP
	}
	of = m.G24
	if N == of {
		goto aP
	}
	og = m.G5
	if N != og {
		goto c1
	}
aP:
	oh = m.G23
	fZ = base.B2i32(N == oh)
c2:
	f0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < f0 {
		goto aQ
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = f1
	if f1 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aQ:
	oi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(oi)+72))
	if fZ == 0 {
		goto c3
	}
	oj = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[102])))
	if b2 == 0 {
		goto c4
	}
	ok = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, l1, f2)
	a = m.M
	G = ok
c5:
	f3 = 1395
	if G == 0 {
		bN = f3
		goto j
	}
	om = m.G23
	if G == om {
		goto aR
	}
	on = m.G24
	if G == on {
		goto aR
	}
	oo = m.G5
	if G != oo {
		goto c6
	}
aR:
	op = m.G23
	f6 = base.B2i32(G == op)
c7:
	f7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < f7 {
		goto aS
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = f8
	if f8 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aS:
	if f6 == 0 {
		goto c8
	}
	f9 = m.G1
	ga = f9 + 961880
	gb = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[112])))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	if gc < 1073741824 {
		gh = ga
		gi = gb
		gj = gc
		goto aT
	}
	cM = ga
aU:
	oq = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[107])))
	Z = *(*int32)(unsafe.Add(a, uint32(cM)))
	or = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(or)+72))
	if gl == 0 {
		goto c9
	}
	os = m.T0[gl].(func(*base.Module, int32, int32) int32)(m, l1, gk)
	a = m.M
	w = os
da:
	cN = 1396
	if w == 0 {
		c7 = cN
		c8 = Z
		goto K
	}
	gm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gm {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = gm + 1
db:
	ou = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[113])))
	aG = Fn11250(m, ov)
	a = m.M
	if aG != 0 {
		goto dc
	}
	gn = 0
	gr = gn
	gs = gn
dd:
	c3 = gr
	c4 = gs
	c5 = 0
aV:
	jw = c3
	jx = c4
	jy = c5
	jz = 0
de:
	c6 = 0
	jA = jw
	jB = jx
	jC = L
	jD = jy
	jE = jz
	jF = c6
	jG = c6
	jH = c6
df:
	d = jA
	e = w
	t = cN
	u = c
	v = Z
	f = w
	g = jB
	h = jC
	i = jD
	j = jE
	k = jF
	l = jG
	n = jH
	goto a
c1:
	fX = 0
	fY = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	if fX <= fY {
		fZ = fY
		goto c2
	}
	aS = 0
	am = fX
	an = bE
	ao = c
	ap = aS
	aq = aS
	ar = N
	as = aS
	at = aS
	au = aS
	av = aS
	aw = aS
	goto c
aW:
	aN = 0
	d = jI
	e = aN
	t = jJ
	u = c
	v = jK
	f = aN
	g = aN
	h = L
	i = aN
	j = aN
	k = aN
	l = aN
	n = aN
	goto a
K:
	jI = 0
	jJ = c7
	jK = c8
	goto aW
L:
	d = c0
	e = w
	t = 1397
	u = c
	v = Z
	f = w
	g = aH
	h = L
	i = x
	j = c1
	k = aT
	l = c2
	n = 0
	goto a
M:
	al = 0
	d = cY
	e = al
	t = cZ
	u = c
	v = Z
	f = al
	g = al
	h = al
	i = al
	j = al
	k = al
	l = al
	n = al
	goto a
aX:
	bk = 0
	am = jv
	an = ca
	ao = c
	ap = bk
	aq = bk
	ar = p
	as = p
	at = bk
	au = bk
	av = bk
	aw = bk
	goto c
k:
	qd = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[92])))
	qe = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(qe)+72))
	if iM == 0 {
		goto dg
	}
	qf = m.T0[iM].(func(*base.Module, int32, int32) int32)(m, l1, iL)
	a = m.M
	ah = qf
dh:
	cf = 1410
	if ah == 0 {
		c7 = cf
		c8 = s
		goto K
	}
	qh = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[114])))
	qi = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	iO = *(*int32)(unsafe.Add(a, uint32(qi)+72))
	if iO == 0 {
		goto di
	}
	qj = m.T0[iO].(func(*base.Module, int32, int32) int32)(m, ah, iN)
	a = m.M
	aL = qj
dj:
	if aL == 0 {
		jt = ah
		ju = cf
		goto aY
	}
	iP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < iP {
		goto aZ
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = iQ
	if iQ != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aZ:
	ql = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[98])))
	qm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	iS = *(*int32)(unsafe.Add(a, uint32(qm)+72))
	if iS == 0 {
		goto dk
	}
	qn = m.T0[iS].(func(*base.Module, int32, int32) int32)(m, l1, iR)
	a = m.M
	aW = qn
dl:
	if aW == 0 {
		jI = aL
		jJ = cf
		jK = s
		goto aW
	}
	qp = Fn11477(m, aL, aW)
	a = m.M
	if qp == -1 {
		cV = aL
		cW = aW
		cX = cf
		goto N
	}
	iT = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < iT {
		goto a0
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = iU
	if iU != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a0:
	iV = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < iV {
		goto a1
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = iW
	if iW != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
a1:
	qq = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[98])))
	qr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(qr)+72))
	if iY == 0 {
		goto dm
	}
	qs = m.T0[iY].(func(*base.Module, int32, int32) int32)(m, l1, iX)
	a = m.M
	O = qs
dn:
	bM = 1411
	if O == 0 {
		c7 = bM
		c8 = s
		goto K
	}
	qu = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[92])))
	qv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i0 = *(*int32)(unsafe.Add(a, uint32(qv)+72))
	if i0 == 0 {
		goto do
	}
	qw = m.T0[i0].(func(*base.Module, int32, int32) int32)(m, l1, iZ)
	a = m.M
	ai = qw
dp:
	if ai == 0 {
		jt = O
		ju = bM
		goto aY
	}
	qy = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[115])))
	qz = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	i2 = *(*int32)(unsafe.Add(a, uint32(qz)+72))
	if i2 == 0 {
		goto dq
	}
	qA = m.T0[i2].(func(*base.Module, int32, int32) int32)(m, ai, i1)
	a = m.M
	aM = qA
dr:
	if aM == 0 {
		cV = ai
		cW = O
		cX = bM
		goto N
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < i3 {
		goto a2
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = i4
	if i4 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a2:
	qC = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[98])))
	qD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i6 = *(*int32)(unsafe.Add(a, uint32(qD)+72))
	if i6 == 0 {
		goto ds
	}
	qE = m.T0[i6].(func(*base.Module, int32, int32) int32)(m, l1, i5)
	a = m.M
	aj = qE
dt:
	if aj != 0 {
		goto du
	}
	i9 = 0
dv:
	bi = 0
	d = i9
	e = O
	t = bM
	u = c
	v = s
	f = bi
	g = bi
	h = L
	i = bi
	j = bi
	k = bi
	l = bi
	n = aM
	goto a
a3:
	m.Env.X_Py_Dealloc(m, iJ)
	a = m.M
	s = iK
	goto k
c3:
	pi = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[107])))
	if b2 == 0 {
		goto dw
	}
	pj = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, l1, hx)
	a = m.M
	I = pj
dx:
	b5 = 1404
	if I == 0 {
		bN = b5
		goto j
	}
	hy = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hy {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = hy + 1
dy:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b6
	pl = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	aK = m.Env.PyObject_VectorcallMethod(m, pm, b, int32(-2147483647), b6)
	a = m.M
	hz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hz {
		goto O
	}
	cU = hz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cU
	if cU != 0 {
		hB = cU
		goto dz
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hA {
		goto O
	}
	hB = hA
dz:
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hC
	if hC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
O:
	if aK == 0 {
		a1 = b5
		a2 = c
		a3 = b6
		goto d
	}
	pn = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[92])))
	po = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(po)+72))
	if hE == 0 {
		goto dA
	}
	pp = m.T0[hE].(func(*base.Module, int32, int32) int32)(m, l1, hD)
	a = m.M
	ae = pp
dB:
	if ae == 0 {
		bn = aK
		bo = b5
		bp = c
		bq = b6
		goto e
	}
	pr = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[117])))
	ps = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(ps)+76))
	if hG == 0 {
		goto dC
	}
	pt = m.T0[hG].(func(*base.Module, int32, int32, int32) int32)(m, ae, hF, aK)
	a = m.M
	hH = pt
dD:
	hI = 0
	if hH < hI {
		dc = aK
		dd = ae
		de = b5
		df = c
		dg = hI
		goto H
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hJ {
		goto a4
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hK
	if hK != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
a4:
	hL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hL {
		goto a5
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hM
	if hM != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a5:
	pv = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[107])))
	pw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(pw)+72))
	if hO == 0 {
		goto dE
	}
	px = m.T0[hO].(func(*base.Module, int32, int32) int32)(m, l1, hN)
	a = m.M
	o = px
dF:
	b7 = 1405
	b8 = 0
	if o == b8 {
		a1 = b7
		a2 = c
		a3 = b8
		goto d
	}
	hP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hP {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = hP + 1
dG:
	pz = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[98])))
	pA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(pA)+72))
	if hR == 0 {
		goto dH
	}
	pB = m.T0[hR].(func(*base.Module, int32, int32) int32)(m, l1, hQ)
	a = m.M
	af = pB
dI:
	if af != 0 {
		goto dJ
	}
	be = 0
	am = o
	an = b7
	ao = c
	ap = be
	aq = b8
	ar = o
	as = be
	at = be
	au = be
	av = be
	aw = be
	goto c
c4:
	ol = m.Env.PyObject_GetAttr(m, l1, f2)
	a = m.M
	G = ol
	goto c5
c6:
	f4 = 0
	f5 = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if f5 < f4 {
		c9 = f4
		da = f3
		db = G
		goto I
	}
	f6 = f5
	goto c7
aT:
	*(*int32)(unsafe.Add(a, uint32(gi))) = gj + 1
	cM = gh
	goto aU
c8:
	gd = m.G1
	ge = gd + 961876
	gf = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[118])))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < gg {
		cM = ge
		goto aU
	}
	gh = ge
	gi = gf
	gj = gg
	goto aT
c9:
	ot = m.Env.PyObject_GetAttr(m, l1, gk)
	a = m.M
	w = ot
	goto da
dK:
	gt = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gt {
		goto a6
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gu
	if gu != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
a6:
	oA = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[119])))
	aH = Fn11250(m, oB)
	a = m.M
	if aH != 0 {
		goto dL
	}
	gv = 0
	c3 = gv
	c4 = gv
	c5 = x
	goto aV
dc:
	ow = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[120])))
	ox = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(ox)+72))
	if gq == 0 {
		goto dM
	}
	oy = m.T0[gq].(func(*base.Module, int32, int32) int32)(m, aG, gp)
	a = m.M
	x = oy
dN:
	if x != 0 {
		goto dK
	}
	gr = 0
	gs = aG
	goto dd
dM:
	oz = m.Env.PyObject_GetAttr(m, aG, gp)
	a = m.M
	x = oz
	goto dN
dL:
	oC = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[98])))
	oD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(oD)+72))
	if gx == 0 {
		goto dO
	}
	oE = m.T0[gx].(func(*base.Module, int32, int32) int32)(m, l1, gw)
	a = m.M
	aa = oE
dP:
	if aa != 0 {
		goto dQ
	}
	c3 = 0
	c4 = aH
	c5 = x
	goto aV
dO:
	oF = m.Env.PyObject_GetAttr(m, l1, gw)
	a = m.M
	aa = oF
	goto dP
dQ:
	oG = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[99])))
	oH = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(oH)+72))
	if gz == 0 {
		goto dR
	}
	oI = m.T0[gz].(func(*base.Module, int32, int32) int32)(m, aa, gy)
	a = m.M
	aT = oI
dS:
	if aT != 0 {
		goto dT
	}
	jw = 0
	jx = aH
	jy = x
	jz = aa
	goto de
dR:
	oJ = m.Env.PyObject_GetAttr(m, aa, gy)
	a = m.M
	aT = oJ
	goto dS
dT:
	gA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gA {
		goto a7
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gB
	if gB != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
a7:
	oK = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[98])))
	oL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(oL)+72))
	if gD == 0 {
		goto dU
	}
	oM = m.T0[gD].(func(*base.Module, int32, int32) int32)(m, l1, gC)
	a = m.M
	ab = oM
dV:
	if ab != 0 {
		goto dW
	}
	gE = 0
	gH = gE
	gI = gE
dX:
	c0 = gH
	c1 = gI
	c2 = 0
	goto L
dU:
	oN = m.Env.PyObject_GetAttr(m, l1, gC)
	a = m.M
	ab = oN
	goto dV
dY:
	gJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gJ {
		goto a8
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gK
	if gK != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a8:
	oS = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[98])))
	oT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(oT)+72))
	if gM == 0 {
		goto dZ
	}
	oU = m.T0[gM].(func(*base.Module, int32, int32) int32)(m, l1, gL)
	a = m.M
	ac = oU
d0:
	if ac != 0 {
		goto d1
	}
	gN = 0
	c0 = gN
	c1 = gN
	c2 = aI
	goto L
dW:
	oO = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[105])))
	oP = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(oP)+72))
	if gG == 0 {
		goto d2
	}
	oQ = m.T0[gG].(func(*base.Module, int32, int32) int32)(m, ab, gF)
	a = m.M
	aI = oQ
d3:
	if aI != 0 {
		goto dY
	}
	gH = 0
	gI = ab
	goto dX
d2:
	oR = m.Env.PyObject_GetAttr(m, ab, gF)
	a = m.M
	aI = oR
	goto d3
dZ:
	oV = m.Env.PyObject_GetAttr(m, l1, gL)
	a = m.M
	ac = oV
	goto d0
d1:
	oW = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[101])))
	oX = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(oX)+72))
	if gP == 0 {
		goto d4
	}
	oY = m.T0[gP].(func(*base.Module, int32, int32) int32)(m, ac, gO)
	a = m.M
	bd = oY
d5:
	if bd != 0 {
		goto d6
	}
	c0 = 0
	c1 = ac
	c2 = aI
	goto L
d4:
	oZ = m.Env.PyObject_GetAttr(m, ac, gO)
	a = m.M
	bd = oZ
	goto d5
d6:
	gQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gQ {
		goto a9
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gR
	if gR != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a9:
	o0 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	o1 = m.G28
	if o0 == o1 {
		goto d7
	}
	cQ = 0
	gW = b | 4
	bF = x
	gX = -2147483643
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(b))) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aH
	bG = Fn11261(m, bF, gW, gX)
	a = m.M
	Fn11230(m, cQ)
	a = m.M
	gY = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gY {
		goto ba
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gZ
	if gZ != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ba:
	g0 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < g0 {
		goto bb
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = g1
	if g1 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bb:
	g2 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < g2 {
		goto bc
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = g3
	if g3 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bc:
	g4 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < g4 {
		goto bd
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = g5
	if g5 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bd:
	g6 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < g6 {
		goto be
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = g7
	if g7 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
be:
	if bG != 0 {
		goto d9
	}
	aJ = 0
	jA = aJ
	jB = aJ
	jC = aJ
	jD = aJ
	jE = aJ
	jF = aJ
	jG = aJ
	jH = aJ
	goto df
d7:
	cO = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(x)+12))
	gS = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < gS {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = gS + 1
ea:
	gT = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < gT {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = gT + 1
eb:
	gU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gU {
		goto bf
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gV
	if gV != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bf:
	cQ = cP
	gW = b
	bF = cO
	gX = 6
	goto d8
d9:
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	o2 = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bG
	b3 = m.Env.PyObject_VectorcallMethod(m, o3, b, int32(-2147483646), int32(0))
	a = m.M
	Fn11230(m, w)
	a = m.M
	g8 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < g8 {
		goto bg
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = g9
	if g9 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bg:
	ha = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ha {
		goto bh
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hb
	if hb != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bh:
	cR = 0
	if b3 == cR {
		cY = cR
		cZ = cN
		goto M
	}
	hc = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < hc {
		goto bi
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = hd
	if hd != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
bi:
	o4 = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[107])))
	o5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(o5)+72))
	if hf == 0 {
		goto ec
	}
	o6 = m.T0[hf].(func(*base.Module, int32, int32) int32)(m, l1, he)
	a = m.M
	H = o6
ed:
	cS = 1398
	if H == 0 {
		cY = cR
		cZ = cS
		goto M
	}
	hg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hg {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = hg + 1
ee:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b4
	o8 = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	aU = m.Env.PyObject_VectorcallMethod(m, o9, b, int32(-2147483647), b4)
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hh {
		goto P
	}
	cT = hh + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cT
	if cT != 0 {
		hj = cT
		goto ef
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	hi = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hi {
		goto P
	}
	hj = hi
ef:
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hk
	if hk != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
P:
	if aU == 0 {
		cY = b4
		cZ = cS
		goto M
	}
	pa = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[92])))
	pb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hm = *(*int32)(unsafe.Add(a, uint32(pb)+72))
	if hm == 0 {
		goto eg
	}
	pc = m.T0[hm].(func(*base.Module, int32, int32) int32)(m, l1, hl)
	a = m.M
	ad = pc
eh:
	if ad != 0 {
		goto ei
	}
	hr = b4
	hs = 0
ej:
	aV = 0
	d = hr
	e = aV
	t = cS
	u = c
	v = Z
	f = aV
	g = hs
	h = aU
	i = aV
	j = aV
	k = aV
	l = aV
	n = aV
	goto a
ec:
	o7 = m.Env.PyObject_GetAttr(m, l1, he)
	a = m.M
	H = o7
	goto ed
eg:
	pd = m.Env.PyObject_GetAttr(m, l1, hl)
	a = m.M
	ad = pd
	goto eh
ek:
	ht = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ht {
		goto bj
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hu
	if hu != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bj:
	hv = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hv {
		s = Z
		goto k
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hw
	if hw == 0 {
		iJ = ad
		iK = Z
		goto a3
	}
	s = Z
	goto k
ei:
	pe = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[117])))
	pf = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(pf)+76))
	if ho == 0 {
		goto el
	}
	pg = m.T0[ho].(func(*base.Module, int32, int32, int32) int32)(m, ad, hn, aU)
	a = m.M
	hp = pg
em:
	hq = 0
	if hq <= hp {
		goto ek
	}
	hr = ad
	hs = hq
	goto ej
el:
	ph = m.Env.PyObject_SetAttr(m, ad, hn, aU)
	a = m.M
	hp = ph
	goto em
dw:
	pk = m.Env.PyObject_GetAttr(m, l1, hx)
	a = m.M
	I = pk
	goto dx
dA:
	pq = m.Env.PyObject_GetAttr(m, l1, hD)
	a = m.M
	ae = pq
	goto dB
dC:
	pu = m.Env.PyObject_SetAttr(m, ae, hF, aK)
	a = m.M
	hH = pu
	goto dD
dE:
	py = m.Env.PyObject_GetAttr(m, l1, hN)
	a = m.M
	o = py
	goto dF
dH:
	pC = m.Env.PyObject_GetAttr(m, l1, hQ)
	a = m.M
	af = pC
	goto dI
dJ:
	pD = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[121])))
	pE = *(*int32)(unsafe.Add(a, uint32(af)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(pE)+72))
	if hT == 0 {
		goto en
	}
	pF = m.T0[hT].(func(*base.Module, int32, int32) int32)(m, af, hS)
	a = m.M
	bf = pF
eo:
	if bf != 0 {
		goto ep
	}
	bH = 0
	am = o
	an = b7
	ao = c
	ap = af
	aq = b8
	ar = o
	as = bH
	at = bH
	au = bH
	av = bH
	aw = bH
	goto c
en:
	pG = m.Env.PyObject_GetAttr(m, af, hS)
	a = m.M
	bf = pG
	goto eo
ep:
	hU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hU {
		goto bk
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hV
	if hV != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf
	pH = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	b9 = m.Env.PyObject_VectorcallMethod(m, pI, b, int32(-2147483646), int32(0))
	a = m.M
	hW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hW {
		goto bl
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hX
	if hX != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bl:
	hY = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hY {
		goto bm
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hZ
	if hZ != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bm:
	h0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < h0 {
		goto bn
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = h1
	if h1 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bn:
	bI = 0
	if b9 == bI {
		J = bI
		K = b7
		goto b
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < h2 {
		goto bo
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = h3
	if h3 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
bo:
	pJ = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[107])))
	pK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(pK)+72))
	if h5 == 0 {
		goto eq
	}
	pL = m.T0[h5].(func(*base.Module, int32, int32) int32)(m, l1, h4)
	a = m.M
	p = pL
er:
	ca = 1406
	if p == 0 {
		J = bI
		K = ca
		goto b
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < h6 {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = h6 + 1
es:
	pN = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[98])))
	pO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(pO)+72))
	if h8 == 0 {
		goto et
	}
	pP = m.T0[h8].(func(*base.Module, int32, int32) int32)(m, l1, h7)
	a = m.M
	y = pP
eu:
	if y == 0 {
		jv = bI
		goto aX
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < h9 {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = h9 + 1
ev:
	pR = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[102])))
	pS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ib = *(*int32)(unsafe.Add(a, uint32(pS)+72))
	if ib == 0 {
		goto ew
	}
	pT = m.T0[ib].(func(*base.Module, int32, int32) int32)(m, l1, ia)
	a = m.M
	bg = pT
ex:
	if bg != 0 {
		goto ey
	}
	cb = 0
	am = bI
	an = ca
	ao = c
	ap = y
	aq = cb
	ar = p
	as = p
	at = cb
	au = cb
	av = cb
	aw = y
	goto c
eq:
	pM = m.Env.PyObject_GetAttr(m, l1, h4)
	a = m.M
	p = pM
	goto er
et:
	pQ = m.Env.PyObject_GetAttr(m, l1, h7)
	a = m.M
	y = pQ
	goto eu
ew:
	pU = m.Env.PyObject_GetAttr(m, l1, ia)
	a = m.M
	bg = pU
	goto ex
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bg
	pV = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	bJ = m.Env.PyObject_VectorcallMethod(m, pW, b, int32(-2147483646), int32(0))
	a = m.M
	ic = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ic {
		goto bp
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = id
	if id != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bp:
	ie = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ie {
		goto bq
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = ig
	if ig != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bq:
	ih = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ih {
		goto br
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ii
	if ii != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
br:
	if bJ == 0 {
		jv = 0
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bJ
	pX = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	cc = m.Env.PyObject_VectorcallMethod(m, pY, b, int32(-2147483646), int32(0))
	a = m.M
	ij = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ij {
		goto bs
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ik
	if ik != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bs:
	il = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < il {
		goto bt
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = im
	if im != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
bt:
	in = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < in {
		goto bu
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = io
	if io != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bu:
	bK = 0
	if cc == bK {
		a1 = ca
		a2 = c
		a3 = bK
		goto d
	}
	ip = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ip {
		goto bv
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = iq
	if iq != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
bv:
	pZ = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[107])))
	p0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	is = *(*int32)(unsafe.Add(a, uint32(p0)+72))
	if is == 0 {
		goto ez
	}
	p1 = m.T0[is].(func(*base.Module, int32, int32) int32)(m, l1, ir)
	a = m.M
	q = p1
eA:
	cd = 1407
	if q == 0 {
		a1 = cd
		a2 = c
		a3 = bK
		goto d
	}
	it = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < it {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = it + 1
eB:
	p3 = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[92])))
	p4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(p4)+72))
	if iv == 0 {
		goto eC
	}
	p5 = m.T0[iv].(func(*base.Module, int32, int32) int32)(m, l1, iu)
	a = m.M
	ag = p5
eD:
	if ag != 0 {
		goto eE
	}
	kt = q
	ku = cd
	kv = c
	kw = bK
	kx = q
	goto aj
ez:
	p2 = m.Env.PyObject_GetAttr(m, l1, ir)
	a = m.M
	q = p2
	goto eA
eC:
	p6 = m.Env.PyObject_GetAttr(m, l1, iu)
	a = m.M
	ag = p6
	goto eD
eE:
	p7 = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[117])))
	p8 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(p8)+72))
	if ix == 0 {
		goto eF
	}
	p9 = m.T0[ix].(func(*base.Module, int32, int32) int32)(m, ag, iw)
	a = m.M
	bh = p9
eG:
	if bh != 0 {
		goto eH
	}
	bL = 0
	am = q
	an = cd
	ao = c
	ap = bL
	aq = bK
	ar = ag
	as = q
	at = bL
	au = bL
	av = bL
	aw = bL
	goto c
eF:
	qa = m.Env.PyObject_GetAttr(m, ag, iw)
	a = m.M
	bh = qa
	goto eG
eH:
	iy = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < iy {
		goto bw
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = iz
	if iz != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh
	qb = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	ce = m.Env.PyObject_VectorcallMethod(m, qc, b, int32(-2147483646), int32(0))
	a = m.M
	iA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iA {
		goto bx
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = iB
	if iB != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bx:
	iC = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < iC {
		goto by
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = iD
	if iD != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
by:
	iE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iE {
		goto bz
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = iF
	if iF != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bz:
	if ce == 0 {
		j0 = cd
		j1 = c
		goto ap
	}
	iG = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < iG {
		s = 0
		goto k
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = iH
	iI = 0
	if iH != 0 {
		s = iI
		goto k
	}
	iJ = ce
	iK = iI
	goto a3
dg:
	qg = m.Env.PyObject_GetAttr(m, l1, iL)
	a = m.M
	ah = qg
	goto dh
di:
	qk = m.Env.PyObject_GetAttr(m, ah, iN)
	a = m.M
	aL = qk
	goto dj
N:
	aY = 0
	d = cV
	e = cW
	t = cX
	u = c
	v = s
	f = aY
	g = aY
	h = L
	i = aY
	j = aY
	k = aY
	l = aY
	n = aY
	goto a
aY:
	cV = 0
	cW = jt
	cX = ju
	goto N
dk:
	qo = m.Env.PyObject_GetAttr(m, l1, iR)
	a = m.M
	aW = qo
	goto dl
dm:
	qt = m.Env.PyObject_GetAttr(m, l1, iX)
	a = m.M
	O = qt
	goto dn
do:
	qx = m.Env.PyObject_GetAttr(m, l1, iZ)
	a = m.M
	ai = qx
	goto dp
dq:
	qB = m.Env.PyObject_GetAttr(m, ai, i1)
	a = m.M
	aM = qB
	goto dr
ds:
	qF = m.Env.PyObject_GetAttr(m, l1, i5)
	a = m.M
	aj = qF
	goto dt
eI:
	ja = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ja {
		goto bA
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = jb
	if jb != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bA:
	jc = 0
	qK = m.Env.PyObject_SetItem(m, aM, aX, O)
	a = m.M
	if jc <= qK {
		goto eJ
	}
	bj = 0
	d = jc
	e = O
	t = bM
	u = c
	v = s
	f = bj
	g = bj
	h = bj
	i = aX
	j = bj
	k = bj
	l = bj
	n = aM
	goto a
du:
	qG = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[124])))
	qH = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(qH)+72))
	if i8 == 0 {
		goto eK
	}
	qI = m.T0[i8].(func(*base.Module, int32, int32) int32)(m, aj, i7)
	a = m.M
	aX = qI
eL:
	if aX != 0 {
		goto eI
	}
	i9 = aj
	goto dv
eK:
	qJ = m.Env.PyObject_GetAttr(m, aj, i7)
	a = m.M
	aX = qJ
	goto eL
eJ:
	jd = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jd {
		goto bB
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = je
	if je != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bB:
	jf = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < jf {
		goto bC
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = jg
	if jg != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bC:
	jh = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < jh {
		goto bD
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ji
	if ji != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bD:
	qL = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[92])))
	qM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jk = *(*int32)(unsafe.Add(a, uint32(qM)+72))
	if jk == 0 {
		goto eM
	}
	qN = m.T0[jk].(func(*base.Module, int32, int32) int32)(m, l1, jj)
	a = m.M
	ak = qN
eN:
	if ak != 0 {
		goto eO
	}
	bv = 1413
	bw = c
	bx = s
	goto f
eM:
	qO = m.Env.PyObject_GetAttr(m, l1, jj)
	a = m.M
	ak = qO
	goto eN
eO:
	qP = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[93])))
	qQ = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	jm = *(*int32)(unsafe.Add(a, uint32(qQ)+76))
	if jm == 0 {
		goto eP
	}
	qR = m.G24
	qS = m.T0[jm].(func(*base.Module, int32, int32, int32) int32)(m, ak, jl, qR)
	a = m.M
	jn = qS
eQ:
	if 0 <= jn {
		goto eR
	}
	cu = ak
	cv = 1413
	cw = c
	cx = s
	goto Y
eP:
	qT = m.G24
	qU = m.Env.PyObject_SetAttr(m, ak, jl, qT)
	a = m.M
	jn = qU
	goto eQ
eR:
	jo = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < jo {
		goto bE
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = jp
	if jp != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bE:
	jq = m.G5
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	if 1073741823 < jr {
		by = jq
		bz = c
		bA = s
		goto V
	}
	js = m.G5
	*(*int32)(unsafe.Add(a, uint32(js))) = jr + 1
	by = js
	bz = c
	bA = s
	goto V
bQ:
	di = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	ll = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < ll {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = ll + 1
eS:
	bQ = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	if bQ != 0 {
		goto eT
	}
	dj = 0
bF:
	ay = di
	az = dj
	dk = ax
	goto bR
eT:
	lm = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < lm {
		dj = bQ
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = lm + 1
	dj = bQ
	goto bF
bS:
	qZ = m.Env.PyObject_GetAttr(m, l1, lo)
	a = m.M
	z = qZ
	goto bT
aa:
	lI = *(*int32)(unsafe.Add(a, uint32(bt)+92))
	cp = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lI))) = dk
	if cp == 0 {
		goto Q
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < lJ {
		goto Q
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = lK
	if lK != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
Q:
	if ay == 0 {
		goto R
	}
	lL = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < lL {
		goto R
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = lM
	if lM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
R:
	if az == 0 {
		goto S
	}
	lN = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < lN {
		goto S
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = lO
	if lO != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
S:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cq == 0 {
		goto T
	}
	lP = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < lP {
		goto T
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = lQ
	if lQ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
T:
	lR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lR
	cr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cr == lR {
		goto U
	}
	lS = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < lS {
		goto U
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = lT
	if lT != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
U:
	lU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lU
	cs = 1413
	ct = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ct == lU {
		bR = z
		bS = cs
		goto l
	}
	lV = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < lV {
		bR = z
		bS = cs
		goto l
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = lW
	if lW != 0 {
		bR = z
		bS = cs
		goto l
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
	bR = z
	bS = cs
	goto l
bU:
	q4 = m.G24
	q5 = m.Env.PyObject_SetAttr(m, z, lq, q4)
	a = m.M
	ls = q5
	goto bV
}
