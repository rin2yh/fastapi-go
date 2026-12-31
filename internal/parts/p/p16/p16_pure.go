//go:build !arm64 && !amd64

package p16

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p15"
	"unsafe"
)

func Fn1649(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, gB, b, cD, gC, gD, gE, dS, gF, gG, u, dT, dU, br, dV, bP int32
	var bQ, dW, dX, dY, cE, cF, dZ, d0, d1, d2, cG, bs, d3, d4, gH, bR int32
	var d5, d6, gI, a8, cH, d7, cI, d8, gJ, d9, cJ, cK, gK, gL, gM, gN int32
	var gO, cL, ea, cM, eb, ec, gP, gQ, D, E, a9, gR, gS, cN, ed, cO int32
	var ee, ef, eg, gT, gU, gV, cP, cQ, gW, cR, eh, cS, ei, ej, ek, gX int32
	var gY, el, em, bS, en, gZ, cT, g0, g1, g2, eo, g3, ba, cU, g4, g5 int32
	var ep, g6, cV, g7, g8, g9, eq, ha, bb, er, hb, hc, F, cW, B, es int32
	var et, eu, r, bT, ev, bt, cX, R, cY, cZ, S, ew, c0, c1, c2, c3 int32
	var c4, c5, bl, bm, bn, bo, bc, bd, be, aq, ar, as, at, hd, bu, bU int32
	var C, he, bV, hf, bf, c6, ex, hg, ey, c7, ez, hh, hi, hj, hk, hl int32
	var eA, hm, hn, bW, ho, bv, c8, hp, bX, hq, hr, hs, ht, hu, eB, hv int32
	var eC, w, hw, hx, hy, hz, hA, c9, da, db, dc, eD, eE, eF, eG, eH int32
	var eI, hB, dd, de, eJ, eK, eL, eM, df, dg, v, eN, hC, hD, hE, bw int32
	var hF, hG, hH, G, eO, bx, eP, hI, by, hJ, eQ, au, eR, eS, bY, hK int32
	var hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, bZ, dh, hW, bz, eT int32
	var b0, hX, hY, hZ, h0, h1, eU, h2, eV, x, h3, h4, h5, h6, h7, bA int32
	var bB, bC, bD, eW, eX, eY, eZ, b1, b2, b3, b4, e0, e1, di, h8, b5 int32
	var h9, ia, ib, ic, id, e2, ie, e3, y, ig, ih, ii, ij, T, b6, bp int32
	var e4, e5, e6, ik, il, im, e7, e8, dj, e9, in, fa, dk, io, b7, ip int32
	var bg, dl, fb, iq, fc, dm, ir, is, it, iu, fd, fe, ff, fg, iv, fh int32
	var z, iw, ix, bq, dn, fi, iy, iz, iA, fj, fk, iB, iC, iD, iE, iF int32
	var iG, iH, bE, do, iI, b8, iJ, iK, iL, iM, iN, fl, iO, fm, A, iP int32
	var iQ, iR, iS, iT, dp, dq, dr, ds, fn, fo, iU, iV, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, dt, fp, fq, bF, b9, ca, cb int32
	var cc, cd, bG, ce, cf, cg, ch, ci, cj, fr, fs, ft, iW, iX, bh, bi int32
	var bj, bk, du, fu, fv, ck, cl, cm, cn, fw, fx, fy, fz, dv, fA, iY int32
	var co, iZ, fB, fC, fD, i0, fE, fF, dw, fG, i1, cp, i2, fH, fI, fJ int32
	var i3, fK, fL, dx, fM, dy, dz, dA, fN, dB, fO, fP, fQ, fR, dC, fS int32
	var i4, i5, fT, fU, i6, dD, fV, i7, fW, dE, cq, fX, fY, dF, fZ, f0 int32
	var dG, cr, f1, i8, dH, f2, cs, ct, f3, f4, dI, f5, cu, i9, dJ, dK int32
	var ja, bH, jb, jc, f6, f7, bI, f8, f9, dL, ga, jd, cv, je, gb, gc int32
	var gd, ge, jf, bJ, jg, jh, gf, gg, bK, ji, s, dM, jj, H, gh, dN int32
	var gi, dO, gj, gk, gl, gm, gn int32
	var jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz int64
	var jA, jB, jC, jD, jE, jF, jG, jH, bL, bM, c, d, e, f, g, h int64
	var i, U, aI, V, cw, gp, W, aJ, gq, X, aK, I, Y, cx, aL, cy int64
	var gr, Z, aM, gs, aa, aN, J, aO, ab, aP, ac, aQ, K, aR, ad, aS int64
	var ae, aT, L, aU, jI, jJ, bN, bO, j, k, l, n, o, p, q, af int64
	var aV, ag, cz, gt, ah, aW, gu, ai, aX, N, aj, cA, aY, cB, gv, ak int64
	var aZ, gw, al, a0, O, a1, am, a2, an, a3, P, a4, ao, a5, ap, a6 int64
	var Q, a7, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX int64
	var jY, jZ, j0, j1, j2, j3, j4, j5, j6, gx, j7, j8, j9, ka, kb, kc int64
	var kd, ke, kf, kg, kh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks int64
	var kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI int64
	var kJ, kK, kL, kM, kN, kO, dP, kP, gy, gz, cC, kQ, kR, kS, kT, kU int64
	var kV, kW, kX, kY, kZ, k0, dQ, dR, gA, k1, k2, k3, k4, k5, k6, k7 int64
	var k8, k9, la, lb, lc, ld, le, lf, lg int64
	_, _, _ = hp, h8, iI
	t = 0
	gB = m.G0
	b = gB - 448
	m.G0 = b
	cD = m.G1
	jk = *(*int64)(unsafe.Add(a, uint32(cD)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = jk
	gC = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 447
	if gC != 2 {
		goto R
	}
	dS = cD + 508308
S:
	gF = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn1090(m, b+392, gF, dS)
	a = m.M
	gG = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if gG != 1 {
		goto T
	}
	jl = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jo
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 448
	return
R:
	gD = m.G1
	gE = Fn272(m, gD+508304, b+144)
	a = m.M
	dS = gE
	goto S
T:
	u = *(*int32)(unsafe.Add(a, uint32(b)+396))
	dT = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if dT == 0 {
		goto U
	}
	dU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741824 <= dU {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dU + 1
V:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dT
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b + 392
	dV = Fn1729(m, b+96)
	a = m.M
	if dV == br {
		goto W
	}
	bP = m.Env.Malloc(m, int32(16))
	a = m.M
	if bP != 0 {
		goto X
	}
	Fn194(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	gm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gm {
		goto a
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gn
	if gn != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto a
r:
	fZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fZ {
		goto s
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = f0
	if f0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	if cq == 1 {
		dG = cq
		goto t
	}
	if dE == 1 {
		dG = cq
		goto t
	}
	dG = 2
t:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+100))
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if i8 != 0 {
		goto Y
	}
	dH = 0
	if cr != 0 {
		goto Z
	}
	cs = dH
l:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+148))
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if f4 != 0 {
		goto aa
	}
	dI = 0
	if ct == dI {
		goto u
	}
	f5 = ct << 4
	if f5+ct == -25 {
		goto u
	}
	m.Env.Free(m, f3-f5+-16)
	a = m.M
	dJ = dI
	dK = dF
v:
	ja = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if ja == 0 {
		goto ab
	}
	bI = F
g:
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+200))
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if fW == 0 {
		goto ac
	}
	ge = f8
	gA = dQ
ad:
	jf = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if jf == 0 {
		goto ae
	}
	bK = B
h:
	ji = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ji
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k6
	s = m.Env.Malloc(m, int32(144))
	a = m.M
	if s == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = cr
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = cs
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = fY
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = dE
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = fX
	*(*int32)(unsafe.Add(a, uint32(s))) = dG
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = k8
	*(*int32)(unsafe.Add(a, uint32(s)+76)) = f4
	*(*int32)(unsafe.Add(a, uint32(s)+72)) = dK
	*(*int32)(unsafe.Add(a, uint32(s)+68)) = ct
	*(*int32)(unsafe.Add(a, uint32(s)+64)) = dJ
	dM = b + 72
	k9 = *(*int64)(unsafe.Add(a, uint32(dM)))
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(dM)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+48)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(dM)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+56)) = lb
	*(*int32)(unsafe.Add(a, uint32(s)+124)) = ge
	*(*int64)(unsafe.Add(a, uint32(s)+128)) = gA
	*(*int32)(unsafe.Add(a, uint32(s)+136)) = bI
	*(*int32)(unsafe.Add(a, uint32(s)+140)) = bK
	lc = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(s)+104)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(s)+96)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(s)+88)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(s)+80)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+112)) = lg
	jj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(s)+120)) = jj
	H = m.Env.Malloc(m, int32(112))
	a = m.M
	if H == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(H)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = gY
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = el
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = em
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = gV
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = cP
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = cQ
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 35
	*(*int64)(unsafe.Add(a, uint32(H))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = gh
	if D == gh {
		goto ah
	}
	dN = E
	gi = D
ai:
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	gj = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < gj {
		goto w
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = gk
	if gk != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
w:
	gl = gi + -1
	if gl != 0 {
		dN = dN + 4
		gi = gl
		goto ai
	}
ah:
	if a9 == 0 {
		goto a
	}
	m.Env.Free(m, E)
	a = m.M
	goto a
i:
	fw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fw {
		goto x
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fx
	if fx != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	fy = *(*int32)(unsafe.Add(a, uint32(b)+212))
	fz = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if fz == 0 {
		goto aj
	}
	dv = fy
	fA = fz
ak:
	iY = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(dv)))
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[2])))
	if 0 < iZ {
		goto al
	}
	Fn224(m, co)
	a = m.M
m:
	fD = fA + -1
	if fD != 0 {
		dv = dv + 4
		fA = fD
		goto ak
	}
aj:
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if i0 == 0 {
		goto am
	}
	m.Env.Free(m, fy)
	a = m.M
am:
	fE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fE {
		goto y
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fF
	if fF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	if R == 0 {
		goto an
	}
	dw = S
	fG = R
ao:
	i1 = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(dw)))
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[2])))
	if 0 < i2 {
		goto ap
	}
	Fn224(m, cp)
	a = m.M
n:
	fJ = fG + -1
	if fJ != 0 {
		dw = dw + 8
		fG = fJ
		goto ao
	}
an:
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if i3 == 0 {
		goto aq
	}
	m.Env.Free(m, S)
	a = m.M
aq:
	fK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fK {
		goto z
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fL
	if fL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
z:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dx == 0 {
		goto A
	}
	fM = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if fM == 0 {
		goto ar
	}
	dy = *(*int32)(unsafe.Add(a, uint32(b)+144))
	kO = *(*int64)(unsafe.Add(a, uint32(dy)))
	dz = dy + 8
	dA = dy
	fN = fM
	dP = (kO ^ -1) & -9187201950435737472
as:
	if dP != 0 {
		fR = dz
		dC = dA
		cC = dP
		goto at
	}
	dB = dz
	fO = dA
au:
	fP = dB + 8
	fQ = fO + -128
	kP = *(*int64)(unsafe.Add(a, uint32(dB)))
	gy = -9187201950435737472
	gz = kP & gy
	if gz == gy {
		dB = fP
		fO = fQ
		goto au
	}
	fR = fP
	dC = fQ
	cC = gz ^ -9187201950435737472
at:
	fS = dC - base.I32_wrap_i64(base.I64_ctz(cC))<<1&240
	i4 = *(*int32)(unsafe.Add(a, uint32(fS+-16)))
	if i4 == 0 {
		goto av
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(fS+-12)))
	m.Env.Free(m, i5)
	a = m.M
av:
	fT = fN + -1
	if fT != 0 {
		dz = fR
		dA = dC
		fN = fT
		dP = (cC + -1) & cC
		goto as
	}
ar:
	fU = dx << 4
	if fU+dx == -25 {
		goto A
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	m.Env.Free(m, i6-fU+-16)
	a = m.M
A:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dD == 0 {
		goto B
	}
	fV = dD << 4
	if fV+dD == -25 {
		goto B
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	m.Env.Free(m, i7-fV+-16)
	a = m.M
B:
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = kR
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cn
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cm
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cl
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ck
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if em == 0 {
		goto aw
	}
	m.Env.Free(m, el)
	a = m.M
aw:
	if cQ == 0 {
		goto ax
	}
	m.Env.Free(m, cP)
	a = m.M
ax:
	Fn1732(m, b+4)
	a = m.M
	goto a
e:
	du = *(*int32)(unsafe.Add(a, uint32(b)+220))
	fu = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < fu {
		ck = bh
		cl = bi
		cm = bj
		cn = bk
		goto i
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = fv
	if fv != 0 {
		ck = bh
		cl = bi
		cm = bj
		cn = bk
		goto i
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
	ck = bh
	cl = bi
	cm = bj
	cn = bk
	goto i
ay:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	jr = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if jr != 1 {
		goto az
	}
	js = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ju
	gR = *(*int32)(unsafe.Add(a, uint32(b)+404))
	gS = *(*int32)(unsafe.Add(a, uint32(b)+400))
	if D == 0 {
		goto aA
	}
	cN = E
	ed = D
aB:
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	ee = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ee {
		goto C
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = ef
	if ef != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
C:
	eg = ed + -1
	if eg != 0 {
		cN = cN + 4
		ed = eg
		goto aB
	}
aA:
	if a9 == 0 {
		goto aC
	}
	m.Env.Free(m, E)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = gR
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = gS
	jv = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = jx
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto f
X:
	*(*int32)(unsafe.Add(a, uint32(bP))) = dV
	d1 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bP
	d2 = 4
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = d2
	jp = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = jq
	cG = d2
	bs = d1
	d3 = bP
aD:
	d4 = Fn1729(m, b+144)
	a = m.M
	if d4 == 0 {
		goto aE
	}
	gH = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if bs != gH {
		cL = d3
		goto D
	}
	bR = b + 352
	d5 = 1
	d6 = 4
	gI = m.G0
	a8 = gI - 16
	m.G0 = a8
	cH = d5 + bs
	if uint32(d5) <= uint32(cH) {
		goto aF
	}
	d7 = 0
	Fn257(m, d7, d7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	cE = 4
	cF = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dZ = *(*int32)(unsafe.Add(a, uint32(cF)))
	if dZ <= 1073741823 {
		goto aG
	}
	D = br
	E = cE
	a9 = 0
	goto j
U:
	bQ = m.Env.Malloc(m, int32(8))
	a = m.M
	if bQ == 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = 33
	dW = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(dW)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bQ
	dX = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = dX
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(dW)
	*(*int32)(unsafe.Add(a, uint32(l0))) = dX
	dY = m.G1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dY + 60488
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = dY + 493408
	goto f
aG:
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = d0
	if d0 != 0 {
		D = br
		E = cE
		a9 = 0
		goto j
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
	D = br
	E = cE
	a9 = 0
	goto j
aE:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eb = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < eb {
		goto E
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = ec
	if ec != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
E:
	gP = *(*int32)(unsafe.Add(a, uint32(b)+352))
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+356))
	D = bs
	E = gQ
	a9 = gP
	goto j
D:
	*(*int32)(unsafe.Add(a, uint32(cL+cG))) = d4
	ea = bs + 1
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ea
	cG = cG + 4
	bs = ea
	d3 = cL
	goto aD
aH:
	gO = *(*int32)(unsafe.Add(a, uint32(b)+356))
	cL = gO
	goto D
aF:
	cI = 4
	d8 = *(*int32)(unsafe.Add(a, uint32(bR)))
	gJ = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	d9 = d8 << 1
	if uint32(cH) < uint32(d9) {
		goto aI
	}
	cJ = cH
aJ:
	if uint32(cJ) < uint32(cI) {
		goto aK
	}
	cK = cJ
aL:
	Fn259(m, a8+cI, d8, gJ, cK, d6, d6)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if gK != 1 {
		goto aM
	}
	gL = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	gM = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	Fn257(m, gL, gM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	cJ = d9
	goto aJ
aK:
	cK = cI
	goto aL
aM:
	gN = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	*(*int32)(unsafe.Add(a, uint32(bR))) = cK
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = gN
	m.G0 = a8 + 16
	goto aH
az:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a9
	Fn1730(m, b+392, E, D)
	a = m.M
	gT = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if gT != 1 {
		goto aN
	}
	jy = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jB
F:
	if D == 0 {
		goto aO
	}
	cR = E
	eh = D
aP:
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	ei = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < ei {
		goto G
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = ej
	if ej != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
G:
	ek = eh + -1
	if ek != 0 {
		cR = cR + 4
		eh = ek
		goto aP
	}
aO:
	if a9 == 0 {
		goto f
	}
	m.Env.Free(m, E)
	a = m.M
	goto f
aQ:
	gX = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(b)+404))
	el = *(*int32)(unsafe.Add(a, uint32(b)+400))
	em = *(*int32)(unsafe.Add(a, uint32(b)+396))
	bS = *(*int32)(unsafe.Add(a, uint32(u)+8))
	en = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[3])))
	if en != 0 {
		cT = en
		goto aR
	}
	gZ = Fn267(m)
	a = m.M
	cT = gZ
aR:
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(cT)))
	eo = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[4])))
	if eo != 0 {
		ba = eo
		goto aS
	}
	g3 = Fn268(m)
	a = m.M
	ba = g3
aS:
	cU = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(g1)+12))
	g5 = m.T0[g4].(func(*base.Module, int32) int32)(m, g2)
	a = m.M
	jG = *(*int64)(unsafe.Add(a, uint32(cU)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(cU)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jH
	bL = *(*int64)(unsafe.Add(a, uint32(ba+8)))
	bM = bL ^ base.I64_extend_i32_u(g5)
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	i = 8
	U = -6364136223846793006
	aI = (bM<<(uint(c)%64) | bM&d<<(uint(e)%64) | (bM&f<<(uint(g)%64) | bM&h<<(uint(i)%64)) | (int64(uint64(bL)>>(uint(i)%64))&h | int64(uint64(bL)>>(uint(g)%64))&f | (int64(uint64(bL)>>(uint(e)%64))&d | int64(uint64(bL)>>(uint(c)%64))))) * U
	V = 3278503208170049880
	cw = aI<<(uint(c)%64) | aI&d<<(uint(e)%64) | (aI&f<<(uint(g)%64) | aI&h<<(uint(i)%64)) | (int64(uint64(aI)>>(uint(i)%64))&h | int64(uint64(aI)>>(uint(g)%64))&f | (int64(uint64(aI)>>(uint(e)%64))&d | int64(uint64(aI)>>(uint(c)%64)))) ^ bM*V
	gp = *(*int64)(unsafe.Add(a, uint32(ba)+56))
	W = cw ^ gp
	aJ = (W<<(uint(c)%64) | W&d<<(uint(e)%64) | (W&f<<(uint(g)%64) | W&h<<(uint(i)%64)) | (int64(uint64(W)>>(uint(i)%64))&h | int64(uint64(W)>>(uint(g)%64))&f | (int64(uint64(W)>>(uint(e)%64))&d | int64(uint64(W)>>(uint(c)%64))))) * U
	gq = *(*int64)(unsafe.Add(a, uint32(ba)+32))
	X = W*V ^ (aJ<<(uint(c)%64) | aJ&d<<(uint(e)%64) | (aJ&f<<(uint(g)%64) | aJ&h<<(uint(i)%64)) | (int64(uint64(aJ)>>(uint(i)%64))&h | int64(uint64(aJ)>>(uint(g)%64))&f | (int64(uint64(aJ)>>(uint(e)%64))&d | int64(uint64(aJ)>>(uint(c)%64))))) ^ gq
	aK = (X<<(uint(c)%64) | X&d<<(uint(e)%64) | (X&f<<(uint(g)%64) | X&h<<(uint(i)%64)) | (int64(uint64(X)>>(uint(i)%64))&h | int64(uint64(X)>>(uint(g)%64))&f | (int64(uint64(X)>>(uint(e)%64))&d | int64(uint64(X)>>(uint(c)%64))))) * U
	I = aK<<(uint(c)%64) | aK&d<<(uint(e)%64) | (aK&f<<(uint(g)%64) | aK&h<<(uint(i)%64)) | (int64(uint64(aK)>>(uint(i)%64))&h | int64(uint64(aK)>>(uint(g)%64))&f | (int64(uint64(aK)>>(uint(e)%64))&d | int64(uint64(aK)>>(uint(c)%64)))) ^ X*V
	Y = *(*int64)(unsafe.Add(a, uint32(ba)))
	cx = Y ^ -1
	aL = (I<<(uint(c)%64) | I&d<<(uint(e)%64) | (I&f<<(uint(g)%64) | I&h<<(uint(i)%64)) | (int64(uint64(I)>>(uint(i)%64))&h | int64(uint64(I)>>(uint(g)%64))&f | (int64(uint64(I)>>(uint(e)%64))&d | int64(uint64(I)>>(uint(c)%64))))) * cx
	cy = Y<<(uint(c)%64) | Y&d<<(uint(e)%64) | (Y&f<<(uint(g)%64) | Y&h<<(uint(i)%64)) | (int64(uint64(Y)>>(uint(i)%64))&h | int64(uint64(Y)>>(uint(g)%64))&f | (int64(uint64(Y)>>(uint(e)%64))&d | int64(uint64(Y)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_rotl(aL<<(uint(c)%64)|aL&d<<(uint(e)%64)|(aL&f<<(uint(g)%64)|aL&h<<(uint(i)%64))|(int64(uint64(aL)>>(uint(i)%64))&h|int64(uint64(aL)>>(uint(g)%64))&f|(int64(uint64(aL)>>(uint(e)%64))&d|int64(uint64(aL)>>(uint(c)%64))))^I*cy, I)
	gr = *(*int64)(unsafe.Add(a, uint32(ba)+48))
	Z = cw ^ gr
	aM = (Z<<(uint(c)%64) | Z&d<<(uint(e)%64) | (Z&f<<(uint(g)%64) | Z&h<<(uint(i)%64)) | (int64(uint64(Z)>>(uint(i)%64))&h | int64(uint64(Z)>>(uint(g)%64))&f | (int64(uint64(Z)>>(uint(e)%64))&d | int64(uint64(Z)>>(uint(c)%64))))) * U
	gs = *(*int64)(unsafe.Add(a, uint32(ba)+40))
	aa = Z*V ^ (aM<<(uint(c)%64) | aM&d<<(uint(e)%64) | (aM&f<<(uint(g)%64) | aM&h<<(uint(i)%64)) | (int64(uint64(aM)>>(uint(i)%64))&h | int64(uint64(aM)>>(uint(g)%64))&f | (int64(uint64(aM)>>(uint(e)%64))&d | int64(uint64(aM)>>(uint(c)%64))))) ^ gs
	aN = (aa<<(uint(c)%64) | aa&d<<(uint(e)%64) | (aa&f<<(uint(g)%64) | aa&h<<(uint(i)%64)) | (int64(uint64(aa)>>(uint(i)%64))&h | int64(uint64(aa)>>(uint(g)%64))&f | (int64(uint64(aa)>>(uint(e)%64))&d | int64(uint64(aa)>>(uint(c)%64))))) * U
	J = aN<<(uint(c)%64) | aN&d<<(uint(e)%64) | (aN&f<<(uint(g)%64) | aN&h<<(uint(i)%64)) | (int64(uint64(aN)>>(uint(i)%64))&h | int64(uint64(aN)>>(uint(g)%64))&f | (int64(uint64(aN)>>(uint(e)%64))&d | int64(uint64(aN)>>(uint(c)%64)))) ^ aa*V
	aO = (J<<(uint(c)%64) | J&d<<(uint(e)%64) | (J&f<<(uint(g)%64) | J&h<<(uint(i)%64)) | (int64(uint64(J)>>(uint(i)%64))&h | int64(uint64(J)>>(uint(g)%64))&f | (int64(uint64(J)>>(uint(e)%64))&d | int64(uint64(J)>>(uint(c)%64))))) * cx
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = base.I64_rotl(aO<<(uint(c)%64)|aO&d<<(uint(e)%64)|(aO&f<<(uint(g)%64)|aO&h<<(uint(i)%64))|(int64(uint64(aO)>>(uint(i)%64))&h|int64(uint64(aO)>>(uint(g)%64))&f|(int64(uint64(aO)>>(uint(e)%64))&d|int64(uint64(aO)>>(uint(c)%64))))^J*cy, J)
	ab = cw ^ gs
	aP = (ab<<(uint(c)%64) | ab&d<<(uint(e)%64) | (ab&f<<(uint(g)%64) | ab&h<<(uint(i)%64)) | (int64(uint64(ab)>>(uint(i)%64))&h | int64(uint64(ab)>>(uint(g)%64))&f | (int64(uint64(ab)>>(uint(e)%64))&d | int64(uint64(ab)>>(uint(c)%64))))) * U
	ac = gp ^ (ab*V ^ (aP<<(uint(c)%64) | aP&d<<(uint(e)%64) | (aP&f<<(uint(g)%64) | aP&h<<(uint(i)%64)) | (int64(uint64(aP)>>(uint(i)%64))&h | int64(uint64(aP)>>(uint(g)%64))&f | (int64(uint64(aP)>>(uint(e)%64))&d | int64(uint64(aP)>>(uint(c)%64))))))
	aQ = (ac<<(uint(c)%64) | ac&d<<(uint(e)%64) | (ac&f<<(uint(g)%64) | ac&h<<(uint(i)%64)) | (int64(uint64(ac)>>(uint(i)%64))&h | int64(uint64(ac)>>(uint(g)%64))&f | (int64(uint64(ac)>>(uint(e)%64))&d | int64(uint64(ac)>>(uint(c)%64))))) * U
	K = aQ<<(uint(c)%64) | aQ&d<<(uint(e)%64) | (aQ&f<<(uint(g)%64) | aQ&h<<(uint(i)%64)) | (int64(uint64(aQ)>>(uint(i)%64))&h | int64(uint64(aQ)>>(uint(g)%64))&f | (int64(uint64(aQ)>>(uint(e)%64))&d | int64(uint64(aQ)>>(uint(c)%64)))) ^ ac*V
	aR = (K<<(uint(c)%64) | K&d<<(uint(e)%64) | (K&f<<(uint(g)%64) | K&h<<(uint(i)%64)) | (int64(uint64(K)>>(uint(i)%64))&h | int64(uint64(K)>>(uint(g)%64))&f | (int64(uint64(K)>>(uint(e)%64))&d | int64(uint64(K)>>(uint(c)%64))))) * cx
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = base.I64_rotl(aR<<(uint(c)%64)|aR&d<<(uint(e)%64)|(aR&f<<(uint(g)%64)|aR&h<<(uint(i)%64))|(int64(uint64(aR)>>(uint(i)%64))&h|int64(uint64(aR)>>(uint(g)%64))&f|(int64(uint64(aR)>>(uint(e)%64))&d|int64(uint64(aR)>>(uint(c)%64))))^K*cy, K)
	ad = cw ^ gq
	aS = (ad<<(uint(c)%64) | ad&d<<(uint(e)%64) | (ad&f<<(uint(g)%64) | ad&h<<(uint(i)%64)) | (int64(uint64(ad)>>(uint(i)%64))&h | int64(uint64(ad)>>(uint(g)%64))&f | (int64(uint64(ad)>>(uint(e)%64))&d | int64(uint64(ad)>>(uint(c)%64))))) * U
	ae = gr ^ (ad*V ^ (aS<<(uint(c)%64) | aS&d<<(uint(e)%64) | (aS&f<<(uint(g)%64) | aS&h<<(uint(i)%64)) | (int64(uint64(aS)>>(uint(i)%64))&h | int64(uint64(aS)>>(uint(g)%64))&f | (int64(uint64(aS)>>(uint(e)%64))&d | int64(uint64(aS)>>(uint(c)%64))))))
	aT = (ae<<(uint(c)%64) | ae&d<<(uint(e)%64) | (ae&f<<(uint(g)%64) | ae&h<<(uint(i)%64)) | (int64(uint64(ae)>>(uint(i)%64))&h | int64(uint64(ae)>>(uint(g)%64))&f | (int64(uint64(ae)>>(uint(e)%64))&d | int64(uint64(ae)>>(uint(c)%64))))) * U
	L = aT<<(uint(c)%64) | aT&d<<(uint(e)%64) | (aT&f<<(uint(g)%64) | aT&h<<(uint(i)%64)) | (int64(uint64(aT)>>(uint(i)%64))&h | int64(uint64(aT)>>(uint(g)%64))&f | (int64(uint64(aT)>>(uint(e)%64))&d | int64(uint64(aT)>>(uint(c)%64)))) ^ ae*V
	aU = (L<<(uint(c)%64) | L&d<<(uint(e)%64) | (L&f<<(uint(g)%64) | L&h<<(uint(i)%64)) | (int64(uint64(L)>>(uint(i)%64))&h | int64(uint64(L)>>(uint(g)%64))&f | (int64(uint64(L)>>(uint(e)%64))&d | int64(uint64(L)>>(uint(c)%64))))) * cx
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = base.I64_rotl(aU<<(uint(c)%64)|aU&d<<(uint(e)%64)|(aU&f<<(uint(g)%64)|aU&h<<(uint(i)%64))|(int64(uint64(aU)>>(uint(i)%64))&h|int64(uint64(aU)>>(uint(g)%64))&f|(int64(uint64(aU)>>(uint(e)%64))&d|int64(uint64(aU)>>(uint(c)%64))))^L*cy, L)
	ep = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[3])))
	if ep != 0 {
		cV = ep
		goto aT
	}
	g6 = Fn267(m)
	a = m.M
	cV = g6
aT:
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	g9 = *(*int32)(unsafe.Add(a, uint32(cV)))
	eq = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[4])))
	if eq != 0 {
		bb = eq
		goto aU
	}
	ha = Fn268(m)
	a = m.M
	bb = ha
aU:
	er = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(g8)+12))
	hc = m.T0[hb].(func(*base.Module, int32) int32)(m, g9)
	a = m.M
	jI = *(*int64)(unsafe.Add(a, uint32(er)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(er)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jJ
	bN = *(*int64)(unsafe.Add(a, uint32(bb+8)))
	bO = bN ^ base.I64_extend_i32_u(hc)
	j = 56
	k = 65280
	l = 40
	n = 16711680
	o = 24
	p = 4278190080
	q = 8
	af = -6364136223846793006
	aV = (bO<<(uint(j)%64) | bO&k<<(uint(l)%64) | (bO&n<<(uint(o)%64) | bO&p<<(uint(q)%64)) | (int64(uint64(bN)>>(uint(q)%64))&p | int64(uint64(bN)>>(uint(o)%64))&n | (int64(uint64(bN)>>(uint(l)%64))&k | int64(uint64(bN)>>(uint(j)%64))))) * af
	ag = 3278503208170049880
	cz = aV<<(uint(j)%64) | aV&k<<(uint(l)%64) | (aV&n<<(uint(o)%64) | aV&p<<(uint(q)%64)) | (int64(uint64(aV)>>(uint(q)%64))&p | int64(uint64(aV)>>(uint(o)%64))&n | (int64(uint64(aV)>>(uint(l)%64))&k | int64(uint64(aV)>>(uint(j)%64)))) ^ bO*ag
	gt = *(*int64)(unsafe.Add(a, uint32(bb)+56))
	ah = cz ^ gt
	aW = (ah<<(uint(j)%64) | ah&k<<(uint(l)%64) | (ah&n<<(uint(o)%64) | ah&p<<(uint(q)%64)) | (int64(uint64(ah)>>(uint(q)%64))&p | int64(uint64(ah)>>(uint(o)%64))&n | (int64(uint64(ah)>>(uint(l)%64))&k | int64(uint64(ah)>>(uint(j)%64))))) * af
	gu = *(*int64)(unsafe.Add(a, uint32(bb)+32))
	ai = ah*ag ^ (aW<<(uint(j)%64) | aW&k<<(uint(l)%64) | (aW&n<<(uint(o)%64) | aW&p<<(uint(q)%64)) | (int64(uint64(aW)>>(uint(q)%64))&p | int64(uint64(aW)>>(uint(o)%64))&n | (int64(uint64(aW)>>(uint(l)%64))&k | int64(uint64(aW)>>(uint(j)%64))))) ^ gu
	aX = (ai<<(uint(j)%64) | ai&k<<(uint(l)%64) | (ai&n<<(uint(o)%64) | ai&p<<(uint(q)%64)) | (int64(uint64(ai)>>(uint(q)%64))&p | int64(uint64(ai)>>(uint(o)%64))&n | (int64(uint64(ai)>>(uint(l)%64))&k | int64(uint64(ai)>>(uint(j)%64))))) * af
	N = aX<<(uint(j)%64) | aX&k<<(uint(l)%64) | (aX&n<<(uint(o)%64) | aX&p<<(uint(q)%64)) | (int64(uint64(aX)>>(uint(q)%64))&p | int64(uint64(aX)>>(uint(o)%64))&n | (int64(uint64(aX)>>(uint(l)%64))&k | int64(uint64(aX)>>(uint(j)%64)))) ^ ai*ag
	aj = *(*int64)(unsafe.Add(a, uint32(bb)))
	cA = aj ^ -1
	aY = (N<<(uint(j)%64) | N&k<<(uint(l)%64) | (N&n<<(uint(o)%64) | N&p<<(uint(q)%64)) | (int64(uint64(N)>>(uint(q)%64))&p | int64(uint64(N)>>(uint(o)%64))&n | (int64(uint64(N)>>(uint(l)%64))&k | int64(uint64(N)>>(uint(j)%64))))) * cA
	cB = aj<<(uint(j)%64) | aj&k<<(uint(l)%64) | (aj&n<<(uint(o)%64) | aj&p<<(uint(q)%64)) | (int64(uint64(aj)>>(uint(q)%64))&p | int64(uint64(aj)>>(uint(o)%64))&n | (int64(uint64(aj)>>(uint(l)%64))&k | int64(uint64(aj)>>(uint(j)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = base.I64_rotl(aY<<(uint(j)%64)|aY&k<<(uint(l)%64)|(aY&n<<(uint(o)%64)|aY&p<<(uint(q)%64))|(int64(uint64(aY)>>(uint(q)%64))&p|int64(uint64(aY)>>(uint(o)%64))&n|(int64(uint64(aY)>>(uint(l)%64))&k|int64(uint64(aY)>>(uint(j)%64))))^N*cB, N)
	gv = *(*int64)(unsafe.Add(a, uint32(bb)+48))
	ak = cz ^ gv
	aZ = (ak<<(uint(j)%64) | ak&k<<(uint(l)%64) | (ak&n<<(uint(o)%64) | ak&p<<(uint(q)%64)) | (int64(uint64(ak)>>(uint(q)%64))&p | int64(uint64(ak)>>(uint(o)%64))&n | (int64(uint64(ak)>>(uint(l)%64))&k | int64(uint64(ak)>>(uint(j)%64))))) * af
	gw = *(*int64)(unsafe.Add(a, uint32(bb)+40))
	al = ak*ag ^ (aZ<<(uint(j)%64) | aZ&k<<(uint(l)%64) | (aZ&n<<(uint(o)%64) | aZ&p<<(uint(q)%64)) | (int64(uint64(aZ)>>(uint(q)%64))&p | int64(uint64(aZ)>>(uint(o)%64))&n | (int64(uint64(aZ)>>(uint(l)%64))&k | int64(uint64(aZ)>>(uint(j)%64))))) ^ gw
	a0 = (al<<(uint(j)%64) | al&k<<(uint(l)%64) | (al&n<<(uint(o)%64) | al&p<<(uint(q)%64)) | (int64(uint64(al)>>(uint(q)%64))&p | int64(uint64(al)>>(uint(o)%64))&n | (int64(uint64(al)>>(uint(l)%64))&k | int64(uint64(al)>>(uint(j)%64))))) * af
	O = a0<<(uint(j)%64) | a0&k<<(uint(l)%64) | (a0&n<<(uint(o)%64) | a0&p<<(uint(q)%64)) | (int64(uint64(a0)>>(uint(q)%64))&p | int64(uint64(a0)>>(uint(o)%64))&n | (int64(uint64(a0)>>(uint(l)%64))&k | int64(uint64(a0)>>(uint(j)%64)))) ^ al*ag
	a1 = (O<<(uint(j)%64) | O&k<<(uint(l)%64) | (O&n<<(uint(o)%64) | O&p<<(uint(q)%64)) | (int64(uint64(O)>>(uint(q)%64))&p | int64(uint64(O)>>(uint(o)%64))&n | (int64(uint64(O)>>(uint(l)%64))&k | int64(uint64(O)>>(uint(j)%64))))) * cA
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = base.I64_rotl(a1<<(uint(j)%64)|a1&k<<(uint(l)%64)|(a1&n<<(uint(o)%64)|a1&p<<(uint(q)%64))|(int64(uint64(a1)>>(uint(q)%64))&p|int64(uint64(a1)>>(uint(o)%64))&n|(int64(uint64(a1)>>(uint(l)%64))&k|int64(uint64(a1)>>(uint(j)%64))))^O*cB, O)
	am = cz ^ gw
	a2 = (am<<(uint(j)%64) | am&k<<(uint(l)%64) | (am&n<<(uint(o)%64) | am&p<<(uint(q)%64)) | (int64(uint64(am)>>(uint(q)%64))&p | int64(uint64(am)>>(uint(o)%64))&n | (int64(uint64(am)>>(uint(l)%64))&k | int64(uint64(am)>>(uint(j)%64))))) * af
	an = gt ^ (am*ag ^ (a2<<(uint(j)%64) | a2&k<<(uint(l)%64) | (a2&n<<(uint(o)%64) | a2&p<<(uint(q)%64)) | (int64(uint64(a2)>>(uint(q)%64))&p | int64(uint64(a2)>>(uint(o)%64))&n | (int64(uint64(a2)>>(uint(l)%64))&k | int64(uint64(a2)>>(uint(j)%64))))))
	a3 = (an<<(uint(j)%64) | an&k<<(uint(l)%64) | (an&n<<(uint(o)%64) | an&p<<(uint(q)%64)) | (int64(uint64(an)>>(uint(q)%64))&p | int64(uint64(an)>>(uint(o)%64))&n | (int64(uint64(an)>>(uint(l)%64))&k | int64(uint64(an)>>(uint(j)%64))))) * af
	P = a3<<(uint(j)%64) | a3&k<<(uint(l)%64) | (a3&n<<(uint(o)%64) | a3&p<<(uint(q)%64)) | (int64(uint64(a3)>>(uint(q)%64))&p | int64(uint64(a3)>>(uint(o)%64))&n | (int64(uint64(a3)>>(uint(l)%64))&k | int64(uint64(a3)>>(uint(j)%64)))) ^ an*ag
	a4 = (P<<(uint(j)%64) | P&k<<(uint(l)%64) | (P&n<<(uint(o)%64) | P&p<<(uint(q)%64)) | (int64(uint64(P)>>(uint(q)%64))&p | int64(uint64(P)>>(uint(o)%64))&n | (int64(uint64(P)>>(uint(l)%64))&k | int64(uint64(P)>>(uint(j)%64))))) * cA
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = base.I64_rotl(a4<<(uint(j)%64)|a4&k<<(uint(l)%64)|(a4&n<<(uint(o)%64)|a4&p<<(uint(q)%64))|(int64(uint64(a4)>>(uint(q)%64))&p|int64(uint64(a4)>>(uint(o)%64))&n|(int64(uint64(a4)>>(uint(l)%64))&k|int64(uint64(a4)>>(uint(j)%64))))^P*cB, P)
	ao = cz ^ gu
	a5 = (ao<<(uint(j)%64) | ao&k<<(uint(l)%64) | (ao&n<<(uint(o)%64) | ao&p<<(uint(q)%64)) | (int64(uint64(ao)>>(uint(q)%64))&p | int64(uint64(ao)>>(uint(o)%64))&n | (int64(uint64(ao)>>(uint(l)%64))&k | int64(uint64(ao)>>(uint(j)%64))))) * af
	ap = gv ^ (ao*ag ^ (a5<<(uint(j)%64) | a5&k<<(uint(l)%64) | (a5&n<<(uint(o)%64) | a5&p<<(uint(q)%64)) | (int64(uint64(a5)>>(uint(q)%64))&p | int64(uint64(a5)>>(uint(o)%64))&n | (int64(uint64(a5)>>(uint(l)%64))&k | int64(uint64(a5)>>(uint(j)%64))))))
	a6 = (ap<<(uint(j)%64) | ap&k<<(uint(l)%64) | (ap&n<<(uint(o)%64) | ap&p<<(uint(q)%64)) | (int64(uint64(ap)>>(uint(q)%64))&p | int64(uint64(ap)>>(uint(o)%64))&n | (int64(uint64(ap)>>(uint(l)%64))&k | int64(uint64(ap)>>(uint(j)%64))))) * af
	Q = a6<<(uint(j)%64) | a6&k<<(uint(l)%64) | (a6&n<<(uint(o)%64) | a6&p<<(uint(q)%64)) | (int64(uint64(a6)>>(uint(q)%64))&p | int64(uint64(a6)>>(uint(o)%64))&n | (int64(uint64(a6)>>(uint(l)%64))&k | int64(uint64(a6)>>(uint(j)%64)))) ^ ap*ag
	a7 = (Q<<(uint(j)%64) | Q&k<<(uint(l)%64) | (Q&n<<(uint(o)%64) | Q&p<<(uint(q)%64)) | (int64(uint64(Q)>>(uint(q)%64))&p | int64(uint64(Q)>>(uint(o)%64))&n | (int64(uint64(Q)>>(uint(l)%64))&k | int64(uint64(Q)>>(uint(j)%64))))) * cA
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = base.I64_rotl(a7<<(uint(j)%64)|a7&k<<(uint(l)%64)|(a7&n<<(uint(o)%64)|a7&p<<(uint(q)%64))|(int64(uint64(a7)>>(uint(q)%64))&p|int64(uint64(a7)>>(uint(o)%64))&n|(int64(uint64(a7)>>(uint(l)%64))&k|int64(uint64(a7)>>(uint(j)%64))))^Q*cB, Q)
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		goto aV
	}
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = 17179869184
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == cW {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 17179869184
	es = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(bS) < uint32(es) {
		goto aX
	}
	et = es
aY:
	if et != 0 {
		goto aZ
	}
	eu = 0
	fW = cW
	dE = eu
	cq = eu
	fX = t
	fY = t
	dF = t
	goto r
aN:
	gU = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(b)+404))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+400))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+396))
	Fn1731(m, b+392, E, D, gU+208816, 7)
	a = m.M
	gW = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if gW != 1 {
		goto aQ
	}
	jC = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jF
	if cQ == 0 {
		goto F
	}
	m.Env.Free(m, cP)
	a = m.M
	goto F
aV:
	iX = m.G1
	Fn167(m, iX+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	iW = m.G1
	Fn167(m, iW+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	r = b + 400
	bT = b + 368
	ev = b + 240
	bt = 0
	cX = bt
	R = bt
	cY = bt
	cZ = bt
	S = 4
	ew = bt
	c0 = t
	c1 = t
	c2 = t
	c3 = t
	c4 = t
	c5 = t
	bl = t
	bm = t
	bn = t
	bo = t
	bc = t
	bd = t
	be = t
	aq = t
	ar = t
	as = t
	at = t
a0:
	hd = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(hd+cX)))
	bU = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < bU {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = bU + 1
	if bU == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = bU + 2
H:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bu
	C = *(*int32)(unsafe.Add(a, uint32(b)+216))
	he = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if C != he {
		goto I
	}
	bV = b + 208
	hf = m.G0
	bf = hf - 16
	m.G0 = bf
	c6 = 4
	ex = *(*int32)(unsafe.Add(a, uint32(bV)))
	hg = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	ey = ex << 1
	if uint32(c6) < uint32(ey) {
		goto a1
	}
	c7 = c6
a2:
	ez = 4
	Fn3040(m, bf+c6, ex, hg, c7, ez, ez)
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if hh != 1 {
		goto a3
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	hj = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	Fn257(m, hi, hj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	et = bS
	goto aY
I:
	hl = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(hl+C<<2))) = bu
	eA = 1
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = C + eA
	hm = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn1695(m, b+352, hm, eA)
	a = m.M
	hn = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if hn != -1 {
		goto a4
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+356)))
	ho = *(*int32)(unsafe.Add(a, uint32(b)+220))
	bv = m.Env.PyLong_FromUnsignedLongLong(m, base.I64_extend_i32_u(C))
	a = m.M
	if bv == 0 {
		goto a5
	}
	c8 = m.Env.PyDict_SetItem(m, B, ho, bv)
	a = m.M
	hp = base.B2i32(-1 < c8)
	if -1 < c8 {
		c9 = c0
		da = c1
		db = c2
		dc = c3
		goto a6
	}
	bX = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if bX == 0 {
		goto a7
	}
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[7])))
	if hs == 2 {
		goto a8
	}
	Fn187(m, b+447)
	a = m.M
a8:
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[8])))
	if hr == hu {
		goto a9
	}
	eB = 0
	hv = m.G0
	eC = 48
	w = hv - eC
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = bX
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+8)) = uint8(eB)
	*(*uint8)(unsafe.Add(a, uint32(w)+36)) = uint8(eB)
	hw = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+47)) = uint8(hw)
	Fn3039(m, w+36, w+47)
	a = m.M
	jK = *(*int64)(unsafe.Add(a, uint32(w)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = jN
	m.G0 = w + eC
	jO = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = jR
ba:
	jS = *(*int64)(unsafe.Add(a, uint32(ev)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(ev)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = jT
	hx = *(*int32)(unsafe.Add(a, uint32(b)+224))
	hy = *(*int32)(unsafe.Add(a, uint32(b)+228))
	hz = *(*int32)(unsafe.Add(a, uint32(b)+232))
	hA = *(*int32)(unsafe.Add(a, uint32(b)+236))
	c9 = hx
	da = hy
	db = hz
	dc = hA
a6:
	eD = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < eD {
		goto J
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = eE
	if eE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
J:
	if -1 < c8 {
		goto bb
	}
	jU = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jV
	bh = c9
	bi = da
	bj = db
	bk = dc
	goto e
a1:
	c7 = ey
	goto a2
a3:
	hk = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	*(*int32)(unsafe.Add(a, uint32(bV))) = c7
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = hk
	m.G0 = bf + 16
	goto I
K:
	v = *(*int32)(unsafe.Add(a, uint32(b)+220))
	eN = *(*int32)(unsafe.Add(a, uint32(v)+4))
	hC = m.G30
	if eN == hC {
		goto bc
	}
	hD = m.G6
	if eN == hD {
		goto bd
	}
	hE = m.G6
	bw = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < bw {
		goto o
	}
	hF = m.G6
	*(*int32)(unsafe.Add(a, uint32(hF))) = bw + 1
	if bw == 1073741823 {
		goto o
	}
	hG = m.G6
	*(*int32)(unsafe.Add(a, uint32(hG))) = bw
	if bw != 0 {
		goto o
	}
	hH = m.G6
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
o:
	G = m.Env.Malloc(m, int32(72))
	a = m.M
	if G == 0 {
		goto be
	}
	eO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eO {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = eO + 1
bf:
	bx = m.G1
	jW = *(*int64)(unsafe.Add(a, uint32(bx)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(r))) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(bx)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(bx)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(bx)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(bx)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = j0
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = v
	eP = -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eP
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(G)+32)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(G)+40)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(G)+48)) = j6
	*(*int32)(unsafe.Add(a, uint32(G)+56)) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 4294967296
	Fn1259(m, b+224)
	a = m.M
	hI = *(*int32)(unsafe.Add(a, uint32(b)+220))
	by = m.Env.PyLong_FromUnsignedLongLong(m, base.I64_extend_i32_u(C))
	a = m.M
	if by != 0 {
		goto bg
	}
	hJ = m.G1
	Fn167(m, hJ+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	Fn1259(m, b+352)
	a = m.M
	dd = cY
	de = cZ
	eJ = c0
	eK = c1
	eL = c2
	eM = c3
	df = c4
	dg = c5
	goto K
a9:
	Fn193(m, bX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	hB = m.G1
	Fn167(m, hB+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	Fn189(m, b+224)
	a = m.M
	goto ba
bb:
	if bW != 0 {
		goto bh
	}
	eF = cZ
bi:
	if bW != 0 {
		goto bj
	}
	eG = c4
bk:
	if bW != 0 {
		goto bl
	}
	eH = 1
bm:
	if bW != 0 {
		goto bn
	}
	eI = C
bo:
	dd = eH
	de = eF
	eJ = c9
	eK = da
	eL = db
	eM = dc
	df = eG
	dg = eI
	goto K
bh:
	eF = 1
	goto bi
bj:
	eG = C
	goto bk
bl:
	eH = cY
	goto bm
bn:
	eI = c5
	goto bo
k:
	fr = ew + 1
	fs = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(bS) < uint32(fs) {
		goto bp
	}
	ft = fs
bq:
	if uint32(ft) <= uint32(fr) {
		fW = bF
		dE = dd
		cq = de
		fX = df
		fY = dg
		dF = bG
		goto r
	}
	cX = cX + 4
	R = bF
	cY = dd
	cZ = de
	S = b9
	ew = fr
	c0 = eJ
	c1 = eK
	c2 = eL
	c3 = eM
	c4 = df
	c5 = dg
	bl = ca
	bm = cb
	bn = cc
	bo = cd
	bc = bG
	bd = ce
	be = cf
	aq = cg
	ar = ch
	as = ci
	at = cj
	goto a0
b:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+220))
	fp = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < fp {
		bF = av
		b9 = aw
		ca = ax
		cb = ay
		cc = az
		cd = aA
		bG = aB
		ce = aC
		cf = aD
		cg = aE
		ch = aF
		ci = aG
		cj = aH
		goto k
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = fq
	if fq != 0 {
		bF = av
		b9 = aw
		ca = ax
		cb = ay
		cc = az
		cd = aA
		bG = aB
		ce = aC
		cf = aD
		cg = aE
		ch = aF
		ci = aG
		cj = aH
		goto k
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
	bF = av
	b9 = aw
	ca = ax
	cb = ay
	cc = az
	cd = aA
	bG = aB
	ce = aC
	cf = aD
	cg = aE
	ch = aF
	ci = aG
	cj = aH
	goto k
br:
	Fn193(m, b8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	iV = m.G1
	Fn167(m, iV+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	Fn193(m, b5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	Fn193(m, b0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	iU = m.G1
	Fn167(m, iU+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	Fn194(m, 1, au)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn1700(m, b+96, gx, C)
	a = m.M
	iH = *(*int32)(unsafe.Add(a, uint32(b)+220))
	bE = m.Env.PyLong_FromUnsignedLongLong(m, base.I64_extend_i32_u(C))
	a = m.M
	if bE == 0 {
		goto bs
	}
	do = m.Env.PyDict_SetItem(m, B, iH, bE)
	a = m.M
	iI = base.B2i32(-1 < do)
	if -1 < do {
		dp = aq
		dq = ar
		dr = as
		ds = at
		goto bx
	}
	b8 = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if b8 == 0 {
		goto by
	}
	iJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	iL = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[7])))
	if iL == 2 {
		goto bz
	}
	Fn187(m, b+447)
	a = m.M
bz:
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[8])))
	if iK == iN {
		goto br
	}
	fl = 0
	iO = m.G0
	fm = 48
	A = iO - fm
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = b8
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+8)) = uint8(fl)
	*(*uint8)(unsafe.Add(a, uint32(A)+36)) = uint8(fl)
	iP = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+47)) = uint8(iP)
	Fn3039(m, A+36, A+47)
	a = m.M
	kC = *(*int64)(unsafe.Add(a, uint32(A)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = kF
	m.G0 = A + fm
	kG = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = kJ
bA:
	kK = *(*int64)(unsafe.Add(a, uint32(bT)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(bT)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = kL
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+352))
	iR = *(*int32)(unsafe.Add(a, uint32(b)+356))
	iS = *(*int32)(unsafe.Add(a, uint32(b)+360))
	iT = *(*int32)(unsafe.Add(a, uint32(b)+364))
	dp = iQ
	dq = iR
	dr = iS
	ds = iT
bx:
	fn = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < fn {
		goto M
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = fo
	if fo != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
M:
	if -1 < do {
		av = R
		aw = S
		ax = bl
		ay = bm
		az = bn
		aA = bo
		aB = bc
		aC = bd
		aD = be
		aE = dp
		aF = dq
		aG = dr
		aH = ds
		goto b
	}
	kM = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = kN
	bh = dp
	bi = dq
	bj = dr
	bk = ds
	goto e
bB:
	fg = 0
	iv = m.G0
	fh = 48
	z = iv - fh
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = bY
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+8)) = uint8(fg)
	*(*uint8)(unsafe.Add(a, uint32(z)+36)) = uint8(fg)
	iw = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+47)) = uint8(iw)
	Fn3039(m, z+36, z+47)
	a = m.M
	kw = *(*int64)(unsafe.Add(a, uint32(z)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = kz
	m.G0 = z + fh
	ix = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if ix == 0 {
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+424))
	dn = *(*int32)(unsafe.Add(a, uint32(b)+420))
	if dn == 0 {
		goto bC
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bq)))
	if fi == 0 {
		goto bD
	}
	m.T0[fi].(func(*base.Module, int32))(m, dn)
	a = m.M
bD:
	iy = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	if iy == 0 {
		goto c
	}
	m.Env.Free(m, dn)
	a = m.M
c:
	iB = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn1699(m, b+392, F, iB, C)
	a = m.M
	iC = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if iC == 0 {
		bF = R
		b9 = S
		ca = bl
		cb = bm
		cc = bn
		cd = bo
		bG = bc
		ce = bd
		cf = be
		cg = aq
		ch = ar
		ci = as
		cj = at
		goto k
	}
	kA = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kB
	iD = *(*int32)(unsafe.Add(a, uint32(b)+412))
	iE = *(*int32)(unsafe.Add(a, uint32(b)+408))
	iF = *(*int32)(unsafe.Add(a, uint32(b)+404))
	iG = *(*int32)(unsafe.Add(a, uint32(b)+400))
	ck = iG
	cl = iF
	cm = iE
	cn = iD
	goto i
bg:
	di = m.Env.PyDict_SetItem(m, F, hI, by)
	a = m.M
	h8 = base.B2i32(-1 < di)
	if -1 < di {
		T = bc
		b6 = bd
		bp = be
		goto bE
	}
	b5 = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if b5 == 0 {
		goto bF
	}
	h9 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	ib = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[7])))
	if ib == 2 {
		goto bG
	}
	Fn187(m, b+447)
	a = m.M
bG:
	ic = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[8])))
	if ia == id {
		goto bt
	}
	e2 = 0
	ie = m.G0
	e3 = 48
	y = ie - e3
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = b5
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+8)) = uint8(e2)
	*(*uint8)(unsafe.Add(a, uint32(y)+36)) = uint8(e2)
	ig = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+47)) = uint8(ig)
	Fn3039(m, y+36, y+47)
	a = m.M
	ko = *(*int64)(unsafe.Add(a, uint32(y)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = kr
	m.G0 = y + e3
	ks = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = kv
bH:
	ih = *(*int32)(unsafe.Add(a, uint32(b)+368))
	ii = *(*int32)(unsafe.Add(a, uint32(b)+372))
	ij = *(*int32)(unsafe.Add(a, uint32(b)+376))
	T = ij
	b6 = ih
	bp = ii
bE:
	e4 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < e4 {
		goto N
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = e5
	if e5 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
N:
	if -1 < di {
		av = R
		aw = S
		ax = bl
		ay = bm
		az = bn
		aA = bo
		aB = T
		aC = b6
		aD = bp
		aE = aq
		aF = ar
		aG = as
		aH = at
		goto b
	}
	if b6 == 0 {
		goto d
	}
	if bp == 0 {
		goto bI
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if e6 == 0 {
		goto bJ
	}
	m.T0[e6].(func(*base.Module, int32))(m, bp)
	a = m.M
bJ:
	ik = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if ik == 0 {
		goto d
	}
	m.Env.Free(m, bp)
	a = m.M
d:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+220))
	e9 = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < e9 {
		fa = dj
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = e9 + 1
	in = *(*int32)(unsafe.Add(a, uint32(b)+220))
	fa = in
bK:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+204))
	io = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if dk != io {
		goto O
	}
	b7 = b + 196
	ip = m.G0
	bg = ip - 16
	m.G0 = bg
	dl = 4
	fb = *(*int32)(unsafe.Add(a, uint32(b7)))
	iq = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	fc = fb << 1
	if uint32(dl) < uint32(fc) {
		goto bL
	}
	dm = dl
bM:
	Fn259(m, bg+dl, fb, iq, dm, 4, 8)
	a = m.M
	ir = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if ir != 1 {
		goto bN
	}
	is = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	it = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	Fn257(m, is, it)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	e0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e0 {
		bh = b1
		bi = b2
		bj = b3
		bk = b4
		goto e
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e1
	if e1 != 0 {
		bh = b1
		bi = b2
		bj = b3
		bk = b4
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	bh = b1
	bi = b2
	bj = b3
	bk = b4
	goto e
p:
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = au
	Fn1697(m, b+144, b+392, C)
	a = m.M
	hW = *(*int32)(unsafe.Add(a, uint32(b)+220))
	bz = m.Env.PyLong_FromUnsignedLongLong(m, base.I64_extend_i32_u(C))
	a = m.M
	if bz == 0 {
		goto bv
	}
	eT = m.Env.PyDict_SetItem(m, B, hW, bz)
	a = m.M
	if -1 < eT {
		bA = bl
		bB = bm
		bC = bn
		bD = bo
		goto bO
	}
	b0 = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if b0 == 0 {
		goto bP
	}
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	hZ = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[7])))
	if hZ == 2 {
		goto bQ
	}
	Fn187(m, b+447)
	a = m.M
bQ:
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[8])))
	if hY == h1 {
		goto bu
	}
	eU = 0
	h2 = m.G0
	eV = 48
	x = h2 - eV
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = b0
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+8)) = uint8(eU)
	*(*uint8)(unsafe.Add(a, uint32(x)+36)) = uint8(eU)
	h3 = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+47)) = uint8(h3)
	Fn3039(m, x+36, x+47)
	a = m.M
	kc = *(*int64)(unsafe.Add(a, uint32(x)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = kf
	m.G0 = x + eV
	kg = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = kj
bR:
	kk = *(*int64)(unsafe.Add(a, uint32(bT)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(bT)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = kl
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+352))
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+356))
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+360))
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+364))
	bA = h4
	bB = h5
	bC = h6
	bD = h7
bO:
	eW = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < eW {
		goto Q
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = eX
	if eX != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
Q:
	if eT < 0 {
		goto bS
	}
	eY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eY {
		av = R
		aw = S
		ax = bA
		ay = bB
		az = bC
		aA = bD
		aB = bc
		aC = bd
		aD = be
		aE = aq
		aF = ar
		aG = as
		aH = at
		goto b
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eZ
	if eZ != 0 {
		av = R
		aw = S
		ax = bA
		ay = bB
		az = bC
		aA = bD
		aB = bc
		aC = bd
		aD = be
		aE = aq
		aF = ar
		aG = as
		aH = at
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	av = R
	aw = S
	ax = bA
	ay = bB
	az = bC
	aA = bD
	aB = bc
	aC = bd
	aD = be
	aE = aq
	aF = ar
	aG = as
	aH = at
	goto b
bT:
	bZ = m.Env.Malloc(m, au)
	a = m.M
	if bZ == 0 {
		goto bw
	}
	if au == 0 {
		dh = bZ
		goto p
	}
	base.MemoryCopy(m, bZ, eR, au)
	dh = bZ
	goto p
bU:
	hP = *(*int32)(unsafe.Add(a, uint32(b)+404))
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = j9
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = hP
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = eS
	hQ = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = base.I64_extend_i32_u(hQ+290)<<32 | base.I64_extend_i32_u(b+220)
	hR = m.G1
	Fn973(m, b+392, hR+1430, b+264)
	a = m.M
	Fn1259(m, b+352)
	a = m.M
	ka = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kb
	hS = *(*int32)(unsafe.Add(a, uint32(b)+392))
	hT = *(*int32)(unsafe.Add(a, uint32(b)+396))
	hU = *(*int32)(unsafe.Add(a, uint32(b)+400))
	hV = *(*int32)(unsafe.Add(a, uint32(b)+404))
	b1 = hS
	b2 = hT
	b3 = hU
	b4 = hV
	goto P
bc:
	gx = m.Env.PyLong_AsLongLong(m, v)
	a = m.M
	if gx != -1 {
		goto L
	}
	bY = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if bY == 0 {
		goto L
	}
	hK = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	hM = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[7])))
	if hM == 2 {
		goto bV
	}
	Fn187(m, b+447)
	a = m.M
bV:
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[8])))
	if hL != hO {
		goto bB
	}
	Fn193(m, bY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	eQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eQ {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = eQ + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -4294967297
	Fn1263(m, b+392, v)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(b)+400))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+396))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if eS != -1 {
		goto bU
	}
	if au != 0 {
		goto bT
	}
	dh = 1
	goto p
bP:
	Fn189(m, b+352)
	a = m.M
	goto bR
bS:
	km = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = kn
	b1 = bA
	b2 = bB
	b3 = bC
	b4 = bD
	goto P
bF:
	Fn189(m, b+352)
	a = m.M
	goto bH
bI:
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[2])))
	if !(0 < im) {
		Fn224(m, T)
		a = m.M
		goto d
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < e7 {
		goto d
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = e8
	if e8 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto d
O:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+200))
	fe = fd + dk<<3
	*(*int32)(unsafe.Add(a, uint32(fe)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(fe))) = fa
	ff = dk + 1
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ff
	av = ff
	aw = fd
	ax = bl
	ay = bm
	az = bn
	aA = bo
	aB = T
	aC = b6
	aD = bp
	aE = aq
	aF = ar
	aG = as
	aH = at
	goto b
bL:
	dm = fc
	goto bM
bN:
	iu = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	*(*int32)(unsafe.Add(a, uint32(b7))) = dm
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = iu
	m.G0 = bg + 16
	goto O
bC:
	iz = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[2])))
	if !(0 < iA) {
		Fn224(m, bq)
		a = m.M
		goto c
	}
	fj = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fj {
		goto c
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fk
	if fk != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	goto c
by:
	Fn189(m, b+352)
	a = m.M
	goto bA
bp:
	ft = bS
	goto bq
al:
	fB = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < fB {
		goto m
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = fC
	if fC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
	goto m
ap:
	fH = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < fH {
		goto n
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = fI
	if fI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	goto n
Y:
	kS = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = kW
	cs = f1
	goto l
Z:
	f2 = cr << 4
	if f2+cr == -25 {
		cs = dH
		goto l
	}
	m.Env.Free(m, f1-f2+-16)
	a = m.M
	cs = dH
	goto l
u:
	dJ = dI
	dK = dF
	goto v
aa:
	cu = b + 160
	kX = *(*int64)(unsafe.Add(a, uint32(cu)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(cu)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(cu)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(cu)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k0
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	dJ = f3
	dK = i9
	goto v
ab:
	bH = 0
	jb = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[2])))
	if !(bH < jc) {
		Fn224(m, F)
		a = m.M
		bI = bH
		goto g
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < f6 {
		bI = bH
		goto g
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = f7
	if f7 != 0 {
		bI = bH
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	bI = bH
	goto g
ac:
	f9 = base.I32_wrap_i64(dQ)
	dR = int64(uint64(dQ) >> 32)
	if dR == 0 {
		goto bX
	}
	dL = f9
	ga = base.I32_wrap_i64(dR)
bY:
	jd = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(dL)))
	je = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[2])))
	if 0 < je {
		goto bZ
	}
	Fn224(m, cv)
	a = m.M
q:
	gd = ga + -1
	if gd != 0 {
		dL = dL + 8
		ga = gd
		goto bY
	}
bX:
	if f8 == 0 {
		goto b0
	}
	m.Env.Free(m, f9)
	a = m.M
b0:
	ge = -1
	gA = dR
	goto ad
bZ:
	gb = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < gb {
		goto q
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = gc
	if gc != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
	goto q
ae:
	bJ = 0
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[2])))
	if !(bJ < jh) {
		Fn224(m, B)
		a = m.M
		bK = bJ
		goto h
	}
	gf = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gf {
		bK = bJ
		goto h
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gg
	if gg != 0 {
		bK = bJ
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	bK = bJ
	goto h
ag:
	Fn2746(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	Fn2746(m, 144, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1807(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ae, b, F, y, af, ag, ah, ai, aj, p, ak, c, h, i, q, G int32
	var al, am, an, ao, ap, aq, ar, as, j, at, au, av, aw, ax, ay, az int32
	var k, aA, aB, aC, H, I, aD, aE, l, z, aF, J, aG, n, aH, aI int32
	var K, r, aJ, aK, aL, aM, aN, s, L, aO, N, d, aP, t, aQ, O int32
	var aR, o, u, aS, aT, aU, aV, aW, v, P, aX, Q, e, aY, w, R int32
	var S, aZ, T, x, U, a0, a1, a2, g, A, V, a3, a4, a5, W, X int32
	var a6, a7, a8, a9, ba, bb, B, C, D, E, f, Y int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, Z, aa, ab, ac, bm, bn int64
	var bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int64
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT int64
	var bU, bV, bW, ad int64
	ae = m.G0
	b = ae - 272
	m.G0 = b
	F = 7
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = F
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y + 202844
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y + 202851
	af = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 271
	if af != 2 {
		goto i
	}
	ag = m.G1
	p = ag + 604220
j:
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < i {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = i + 1
	if i == 1073741823 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if h == ak {
		goto k
	}
	if l2 != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if G&268435456 != 0 {
		goto l
	}
	al = m.G18
	if q == al {
		goto f
	}
	if G&16777216 == 0 {
		goto f
	}
l:
	Fn1808(m, b+104, l1, l1)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if am == -1 {
		goto m
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bg
a:
	m.G0 = b + 272
	return
b:
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	K = m.Env.PyObject_IsInstance(m, c, aI)
	a = m.M
	if -1 < K {
		goto n
	}
	r = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if r == 0 {
		goto o
	}
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[7])))
	if aL == 2 {
		goto p
	}
	Fn187(m, b+271)
	a = m.M
p:
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[8])))
	if aK == aN {
		goto q
	}
	s = b + 152
	L = 0
	aO = m.G0
	N = 48
	d = aO - N
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(L)
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(aP)
	Fn3039(m, d+36, d+47)
	a = m.M
	by = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(s))) = bB
	m.G0 = d + N
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	t = b + 152
	bC = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bJ
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aQ
	goto a
s:
	Fn1809(m, b+104)
	a = m.M
	goto b
t:
	n = b + 192
	Fn239(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bq = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bx
	aH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aH
	goto a
u:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = ac
	bm = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = ab
	bn = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = aa
	bo = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = Z
	bp = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bp
	aG = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aG
	goto a
i:
	ah = m.G1
	Fn446(m, b+104, ah+604216, b+8)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ai != 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	p = aj
	goto j
k:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= l {
		goto v
	}
	z = l + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if l != 1073741823 {
		goto w
	}
v:
	aF = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aF)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
m:
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aD)
	aE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
f:
	an = m.G20
	if q == an {
		goto g
	}
	ao = m.G20
	ap = m.Env.PyType_IsSubtype(m, q, ao)
	a = m.M
	if ap != 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = m.G16
	if aq == ar {
		goto x
	}
	as = m.G16
	j = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741824 <= j {
		goto b
	}
	at = m.G16
	*(*int32)(unsafe.Add(a, uint32(at))) = j + 1
	if j == 1073741823 {
		goto b
	}
	au = m.G16
	*(*int32)(unsafe.Add(a, uint32(au))) = j
	if j != 0 {
		goto b
	}
	av = m.G16
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	goto b
g:
	k = m.Env.PyObject_Str(m, c)
	a = m.M
	if k == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	Fn1808(m, b+104, b+8, l1)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aA == -1 {
		goto y
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bl
z:
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	if I != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
x:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aw != 3 {
		goto b
	}
	Fn1808(m, b+104, l1, l1)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ax != -1 {
		goto s
	}
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ay)
	az = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
y:
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aB)
	aC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto z
w:
	J = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l + J
	if 1073741821 < l {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
e:
	f = m.Env.Malloc(m, int32(72))
	a = m.M
	if f == 0 {
		goto A
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
B:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(f)+36)) = ad
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	*(*int64)(unsafe.Add(a, uint32(f)+44)) = ad
	*(*int64)(unsafe.Add(a, uint32(f)+52)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
c:
	B = x
	C = -2147483564
	D = 7
	E = T
	goto e
C:
	m.Env.Free(m, A)
	a = m.M
	goto c
D:
	Fn194(m, 1, 7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn193(m, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn193(m, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if K == 1 {
		goto F
	}
	if l2 != 0 {
		goto G
	}
	O = 0
	B = l1
	C = -2147483544
	D = O
	E = O
	goto e
o:
	Fn189(m, b+152)
	a = m.M
	goto r
F:
	Fn1808(m, b+104, l1, l1)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a9 == -1 {
		goto H
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bW
	goto a
G:
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	o = m.Env.PyType_GetQualName(m, aR)
	a = m.M
	if o != 0 {
		goto I
	}
	u = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if u == 0 {
		goto J
	}
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[7])))
	if aU == 2 {
		goto K
	}
	Fn187(m, b+271)
	a = m.M
K:
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[8])))
	if aT == aW {
		goto E
	}
	v = b + 232
	P = 0
	aX = m.G0
	Q = 48
	e = aX - Q
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(P)
	aY = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(aY)
	Fn3039(m, e+36, e+47)
	a = m.M
	bK = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(v))) = bN
	m.G0 = e + Q
L:
	w = b + 232
	bO = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bR
M:
	T = 7
	x = m.Env.Malloc(m, T)
	a = m.M
	if x == 0 {
		goto D
	}
	U = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(x)+3)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(x))) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a2 == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto N
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if V == 0 {
		goto O
	}
	m.T0[V].(func(*base.Module, int32))(m, A)
	a = m.M
O:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if a3 != 0 {
		goto C
	}
	goto c
P:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	B = a7
	C = -2147483564
	D = a6
	E = a8
	goto e
I:
	Fn431(m, b+48, o)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	if S != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aZ != 1 {
		goto P
	}
	goto M
J:
	Fn189(m, b+232)
	a = m.M
	goto L
N:
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[2])))
	if !(0 < a5) {
		Fn224(m, g)
		a = m.M
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto c
H:
	ba = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ba)
	bb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
A:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aT, il, l, dU, dV, ce, dW, dX, aU, dY, im, in, cf, cg, bh, aV int32
	var bi, dZ, d0, d1, d2, aN, io, ch, d3, ip, ci, iq, ir, is, d4, it int32
	var ao, iu, iv, d5, iw, d6, cj, ix, d7, ck, d8, bj, cl, d9, ea, cm int32
	var eb, iy, ec, ed, ee, bk, ef, eg, eh, n, iz, ei, z, c, cn, bl int32
	var iA, iB, X, ej, o, iC, ek, iD, iE, r, aO, q, aW, el, em, iF int32
	var en, bm, aX, iG, co, eo, ep, eq, er, iH, es, et, eu, cp, bn, bo int32
	var cq, ev, ew, iI, ap, ex, ey, cr, cs, ct, iJ, iK, iL, ez, eA, eB int32
	var eC, cu, Y, aP, eD, eE, iM, iN, eF, iO, iP, eG, cv, cw, iQ, iR int32
	var iS, eH, eI, eJ, iT, eK, iU, iV, bp, eL, Z, aY, eM, iW, iX, cx int32
	var eN, iY, iZ, i0, i1, eO, eP, eQ, eR, eS, aq, ar, cy, eT, i2, eU int32
	var eV, i3, i4, i5, i6, i7, i8, i9, as, eW, eX, eY, bq, ja, jb, jc int32
	var jd, je, eZ, jf, e0, s, jg, e1, e2, jh, cz, ji, br, jj, at, cA int32
	var e3, jk, e4, cB, e5, jl, jm, jn, jo, jp, jq, jr, aZ, e6, bs, a0 int32
	var cC, js, bt, jt, au, cD, e7, ju, e8, cE, jv, jw, jx, jy, jz, A int32
	var e9, a1, fa, jA, jB, fb, fc, fd, bu, fe, bv, jC, jD, jE, jF, jG int32
	var ff, jH, fg, t, jI, fh, fi, jJ, jK, fj, a2, jL, bw, bx, jM, av int32
	var cF, fk, cG, fl, jN, fm, cH, cI, jO, jP, jQ, jR, jS, jT, jU, fn int32
	var cJ, fo, cK, cL, fp, fq, fr, by, fs, ft, jV, jW, fu, fv, fw, jX int32
	var jY, cM, fx, jZ, j0, fy, aQ, a3, cN, j1, bz, j2, aw, cO, fz, j3 int32
	var fA, cP, j4, j5, j6, j7, j8, B, fB, j9, cQ, ka, bA, kb, ax, cR int32
	var fC, kc, fD, cS, fE, kd, ke, kf, kg, kh, ki, fF, a4, kj, bB, bC int32
	var kk, ay, cT, fG, cU, fH, kl, fI, cV, cW, km, kn, ko, kp, kq, kr int32
	var ks, fJ, cX, fK, cY, cZ, fL, fM, fN, c0, kt, az, c1, fO, ku, fP int32
	var c2, kv, kw, kx, ky, kz, fQ, bD, fR, bE, fS, fT, fU, fV, kA, kB int32
	var kC, kD, fW, fX, kE, c3, kF, bF, kG, aA, c4, fY, kH, fZ, c5, kI int32
	var kJ, kK, kL, kM, f0, bG, f1, f2, f3, kN, f4, bH, f5, f6, d, aB int32
	var aR, b, aC, c6, bI, aD, u, f7, f8, bJ, a5, c7, a6, c8, c9, f9 int32
	var kO, kP, da, kQ, bK, kR, aE, db, ga, kS, gb, dc, gc, kT, kU, kV int32
	var kW, kX, kY, gd, a7, kZ, bL, bM, k0, aF, dd, ge, de, gf, k1, gg int32
	var df, dg, k2, k3, k4, k5, k6, k7, k8, dh, gh, gi, di, dj, gj, gk int32
	var gl, dk, k9, aG, dl, gm, la, gn, dm, lb, lc, ld, le, lf, gp, bN int32
	var gq, bO, gr, gs, gt, gu, x, aa, dn, gv, lg, gw, gx, do, gy, bP int32
	var gz, C, a8, bQ, lh, bR, li, aH, dp, gA, lj, gB, dq, lk, ll, lm int32
	var ln, gC, gD, D, gE, gF, bS, dr, ds, dt, gG, gH, bT, a9, lo, bU int32
	var lp, aI, du, gI, lq, gJ, dv, lr, ls, lt, lu, lv, dw, E, gK, dx int32
	var gL, p, gM, gN, lw, bV, ba, lx, bb, gO, dy, dz, ly, lz, gP, lA int32
	var lB, bc, lC, lD, lE, gQ, gR, gS, bd, bW, bX, lF, lG, lH, lI, gT int32
	var lJ, lK, gU, lL, gV, bY, lM, gW, gX, w, gY, gZ, lN, dA, lO, bZ int32
	var lP, aJ, dB, g0, lQ, g1, dC, lR, lS, lT, lU, dD, lV, g2, dE, g3 int32
	var lW, lX, lY, g4, g5, lZ, b0, g6, l4, l5, l6, g7, be, g8, g9, ha int32
	var l7, l8, dF, l9, b1, ma, aK, dG, hb, mb, hc, dH, mc, md, me, mf int32
	var mg, hd, he, mh, hf, mi, mj, mk, b2, ml, mm, mn, hg, mo, mp, dI int32
	var mq, F, hh, hi, mr, ms, b3, mt, mu, mv, mw, mx, b4, hj, my, hk int32
	var v, mz, b5, mA, mB, hl, aS, mC, b6, b7, mD, aL, dJ, hm, dK, hn int32
	var mE, ho, dL, dM, mF, mG, mH, mI, mJ, b8, hp, mK, dN, mL, mM, hq int32
	var hr, dO, hs, mN, ht, hu, hv, hw, dP, hx, mO, b9, mP, hy, hz, hA int32
	var mQ, mR, mS, mT, hB, hC, mU, mV, hD, hE, mW, mX, mY, hF, hG, mZ int32
	var m0, m1, hH, hI, m2, m3, hJ, hK, dQ, hL, m4, hM, hN, dR, dS, y int32
	var hO, hP, dT, hQ, m5, ca, m6, hR, hS, hT, m7, G int32
	var m8, m9, na, nb, nc, bf, bg, e, f, g, h, i, j, k, L, ab int64
	var N, cb, hU, O, ac, hV, P, ad, H, Q, cc, ae, cd, hW, R, af int64
	var hX, S, ag, I, ah, T, ai, U, aj, J, ak, V, al, W, am, K int64
	var an, nd, ne, nf, ng, nh, ni, aM, nj, nk, nl, nm, nn, no, np, nq int64
	var nr, ns, nt, nu, nv, nw, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG int64
	var nH, nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, nS, nT, nU, nV, nW int64
	var nX, nY, nZ, n0, n1, n2, n3, n4, n5, n6, n7, n8, n9, oa, ob, oc int64
	var od, oe, of, og, oh, oi, oj, ok, ol, om, on, oo, op, oq, or, os int64
	var ot, ou, ov, ow, ox, oy, oz, oA, oB, oC, oD, oE, oF, oG, oH, oI int64
	var oJ, oK, oL, oM, oN, oO, hY, oP, oQ, oR, oS, oT, oU, oV, oW, oX int64
	var oY, oZ, o0, o1, o2, o3, o4, o5, o6, o7, o8, o9, pa, pb, pc, pd int64
	var pe, pf, pg, ph, pi, pj, pk, pl, pm, hZ, h0, h1, h2, pn, po, pp int64
	var pq, pr, ps, pt, pu, pv, pw, px, py, pz, pA, pB, pC, pD, h3, h4 int64
	var h5, h6, pE, pF, pG, pH, h7, h8, h9, ia, pI, pJ, pK, pL, ib, pM int64
	var pN, pO, pP, pQ, pR, pS, pT, pU, pV, pW, pX, pY, pZ, p0, p1, p2 int64
	var p3, ic, id, ie, ig, p4, p5, p6, p7, ih, ii, ij, ik, p8, p9, qa int64
	var qb int64
	_ = l6
	aT = 0
	il = m.G0
	l = il - 448
	m.G0 = l
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(aT)
	dU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if dU < aT {
		goto at
	}
	dV = 3
au:
	switch dV + -6 {
	case 0:
		goto av
	case 1:
		goto aw
	default:
	}
	ce = m.Env.Malloc(m, int32(72))
	a = m.M
	if ce != 0 {
		goto ax
	}
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = G + 448
	return
u:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if 1073741823 < uint32(aV) {
		goto v
	}
	bi = aV << 2
	if 2147483645 <= uint32(bi) {
		goto v
	}
	if bi != 0 {
		goto ay
	}
	d0 = 0
	d1 = 4
az:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(l)+188)) = d2
	*(*int32)(unsafe.Add(a, uint32(l)+184)) = d1
	*(*int32)(unsafe.Add(a, uint32(l)+180)) = d0
	aN = m.Env.PyDict_New(m)
	a = m.M
	if aN == d2 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = 34359738368
	io = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[3])))
	if d3 != 0 {
		ci = d3
		goto aB
	}
	ip = Fn267(m)
	a = m.M
	ci = ip
aB:
	iq = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	is = *(*int32)(unsafe.Add(a, uint32(ci)))
	d4 = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[4])))
	if d4 != 0 {
		ao = d4
		goto aC
	}
	it = Fn268(m)
	a = m.M
	ao = it
aC:
	iu = *(*int32)(unsafe.Add(a, uint32(ir)+12))
	iv = m.T0[iu].(func(*base.Module, int32) int32)(m, is)
	a = m.M
	d5 = 8
	bf = *(*int64)(unsafe.Add(a, uint32(ao+d5)))
	bg = bf ^ base.I64_extend_i32_u(iv)
	e = 56
	f = 65280
	g = 40
	h = 16711680
	i = 24
	j = 4278190080
	k = 8
	L = -6364136223846793006
	ab = (bg<<(uint(e)%64) | bg&f<<(uint(g)%64) | (bg&h<<(uint(i)%64) | bg&j<<(uint(k)%64)) | (int64(uint64(bf)>>(uint(k)%64))&j | int64(uint64(bf)>>(uint(i)%64))&h | (int64(uint64(bf)>>(uint(g)%64))&f | int64(uint64(bf)>>(uint(e)%64))))) * L
	N = 3278503208170049880
	cb = ab<<(uint(e)%64) | ab&f<<(uint(g)%64) | (ab&h<<(uint(i)%64) | ab&j<<(uint(k)%64)) | (int64(uint64(ab)>>(uint(k)%64))&j | int64(uint64(ab)>>(uint(i)%64))&h | (int64(uint64(ab)>>(uint(g)%64))&f | int64(uint64(ab)>>(uint(e)%64)))) ^ bg*N
	hU = *(*int64)(unsafe.Add(a, uint32(ao)+56))
	O = cb ^ hU
	ac = (O<<(uint(e)%64) | O&f<<(uint(g)%64) | (O&h<<(uint(i)%64) | O&j<<(uint(k)%64)) | (int64(uint64(O)>>(uint(k)%64))&j | int64(uint64(O)>>(uint(i)%64))&h | (int64(uint64(O)>>(uint(g)%64))&f | int64(uint64(O)>>(uint(e)%64))))) * L
	hV = *(*int64)(unsafe.Add(a, uint32(ao)+32))
	P = O*N ^ (ac<<(uint(e)%64) | ac&f<<(uint(g)%64) | (ac&h<<(uint(i)%64) | ac&j<<(uint(k)%64)) | (int64(uint64(ac)>>(uint(k)%64))&j | int64(uint64(ac)>>(uint(i)%64))&h | (int64(uint64(ac)>>(uint(g)%64))&f | int64(uint64(ac)>>(uint(e)%64))))) ^ hV
	ad = (P<<(uint(e)%64) | P&f<<(uint(g)%64) | (P&h<<(uint(i)%64) | P&j<<(uint(k)%64)) | (int64(uint64(P)>>(uint(k)%64))&j | int64(uint64(P)>>(uint(i)%64))&h | (int64(uint64(P)>>(uint(g)%64))&f | int64(uint64(P)>>(uint(e)%64))))) * L
	H = ad<<(uint(e)%64) | ad&f<<(uint(g)%64) | (ad&h<<(uint(i)%64) | ad&j<<(uint(k)%64)) | (int64(uint64(ad)>>(uint(k)%64))&j | int64(uint64(ad)>>(uint(i)%64))&h | (int64(uint64(ad)>>(uint(g)%64))&f | int64(uint64(ad)>>(uint(e)%64)))) ^ P*N
	Q = *(*int64)(unsafe.Add(a, uint32(ao)))
	cc = Q ^ -1
	ae = (H<<(uint(e)%64) | H&f<<(uint(g)%64) | (H&h<<(uint(i)%64) | H&j<<(uint(k)%64)) | (int64(uint64(H)>>(uint(k)%64))&j | int64(uint64(H)>>(uint(i)%64))&h | (int64(uint64(H)>>(uint(g)%64))&f | int64(uint64(H)>>(uint(e)%64))))) * cc
	cd = Q<<(uint(e)%64) | Q&f<<(uint(g)%64) | (Q&h<<(uint(i)%64) | Q&j<<(uint(k)%64)) | (int64(uint64(Q)>>(uint(k)%64))&j | int64(uint64(Q)>>(uint(i)%64))&h | (int64(uint64(Q)>>(uint(g)%64))&f | int64(uint64(Q)>>(uint(e)%64))))
	*(*int64)(unsafe.Add(a, uint32(l)+368)) = base.I64_rotl(ae<<(uint(e)%64)|ae&f<<(uint(g)%64)|(ae&h<<(uint(i)%64)|ae&j<<(uint(k)%64))|(int64(uint64(ae)>>(uint(k)%64))&j|int64(uint64(ae)>>(uint(i)%64))&h|(int64(uint64(ae)>>(uint(g)%64))&f|int64(uint64(ae)>>(uint(e)%64))))^H*cd, H)
	hW = *(*int64)(unsafe.Add(a, uint32(ao)+48))
	R = cb ^ hW
	af = (R<<(uint(e)%64) | R&f<<(uint(g)%64) | (R&h<<(uint(i)%64) | R&j<<(uint(k)%64)) | (int64(uint64(R)>>(uint(k)%64))&j | int64(uint64(R)>>(uint(i)%64))&h | (int64(uint64(R)>>(uint(g)%64))&f | int64(uint64(R)>>(uint(e)%64))))) * L
	hX = *(*int64)(unsafe.Add(a, uint32(ao)+40))
	S = R*N ^ (af<<(uint(e)%64) | af&f<<(uint(g)%64) | (af&h<<(uint(i)%64) | af&j<<(uint(k)%64)) | (int64(uint64(af)>>(uint(k)%64))&j | int64(uint64(af)>>(uint(i)%64))&h | (int64(uint64(af)>>(uint(g)%64))&f | int64(uint64(af)>>(uint(e)%64))))) ^ hX
	ag = (S<<(uint(e)%64) | S&f<<(uint(g)%64) | (S&h<<(uint(i)%64) | S&j<<(uint(k)%64)) | (int64(uint64(S)>>(uint(k)%64))&j | int64(uint64(S)>>(uint(i)%64))&h | (int64(uint64(S)>>(uint(g)%64))&f | int64(uint64(S)>>(uint(e)%64))))) * L
	I = ag<<(uint(e)%64) | ag&f<<(uint(g)%64) | (ag&h<<(uint(i)%64) | ag&j<<(uint(k)%64)) | (int64(uint64(ag)>>(uint(k)%64))&j | int64(uint64(ag)>>(uint(i)%64))&h | (int64(uint64(ag)>>(uint(g)%64))&f | int64(uint64(ag)>>(uint(e)%64)))) ^ S*N
	ah = (I<<(uint(e)%64) | I&f<<(uint(g)%64) | (I&h<<(uint(i)%64) | I&j<<(uint(k)%64)) | (int64(uint64(I)>>(uint(k)%64))&j | int64(uint64(I)>>(uint(i)%64))&h | (int64(uint64(I)>>(uint(g)%64))&f | int64(uint64(I)>>(uint(e)%64))))) * cc
	*(*int64)(unsafe.Add(a, uint32(l)+360)) = base.I64_rotl(ah<<(uint(e)%64)|ah&f<<(uint(g)%64)|(ah&h<<(uint(i)%64)|ah&j<<(uint(k)%64))|(int64(uint64(ah)>>(uint(k)%64))&j|int64(uint64(ah)>>(uint(i)%64))&h|(int64(uint64(ah)>>(uint(g)%64))&f|int64(uint64(ah)>>(uint(e)%64))))^I*cd, I)
	T = cb ^ hX
	ai = (T<<(uint(e)%64) | T&f<<(uint(g)%64) | (T&h<<(uint(i)%64) | T&j<<(uint(k)%64)) | (int64(uint64(T)>>(uint(k)%64))&j | int64(uint64(T)>>(uint(i)%64))&h | (int64(uint64(T)>>(uint(g)%64))&f | int64(uint64(T)>>(uint(e)%64))))) * L
	U = hU ^ (T*N ^ (ai<<(uint(e)%64) | ai&f<<(uint(g)%64) | (ai&h<<(uint(i)%64) | ai&j<<(uint(k)%64)) | (int64(uint64(ai)>>(uint(k)%64))&j | int64(uint64(ai)>>(uint(i)%64))&h | (int64(uint64(ai)>>(uint(g)%64))&f | int64(uint64(ai)>>(uint(e)%64))))))
	aj = (U<<(uint(e)%64) | U&f<<(uint(g)%64) | (U&h<<(uint(i)%64) | U&j<<(uint(k)%64)) | (int64(uint64(U)>>(uint(k)%64))&j | int64(uint64(U)>>(uint(i)%64))&h | (int64(uint64(U)>>(uint(g)%64))&f | int64(uint64(U)>>(uint(e)%64))))) * L
	J = aj<<(uint(e)%64) | aj&f<<(uint(g)%64) | (aj&h<<(uint(i)%64) | aj&j<<(uint(k)%64)) | (int64(uint64(aj)>>(uint(k)%64))&j | int64(uint64(aj)>>(uint(i)%64))&h | (int64(uint64(aj)>>(uint(g)%64))&f | int64(uint64(aj)>>(uint(e)%64)))) ^ U*N
	ak = (J<<(uint(e)%64) | J&f<<(uint(g)%64) | (J&h<<(uint(i)%64) | J&j<<(uint(k)%64)) | (int64(uint64(J)>>(uint(k)%64))&j | int64(uint64(J)>>(uint(i)%64))&h | (int64(uint64(J)>>(uint(g)%64))&f | int64(uint64(J)>>(uint(e)%64))))) * cc
	*(*int64)(unsafe.Add(a, uint32(l)+352)) = base.I64_rotl(ak<<(uint(e)%64)|ak&f<<(uint(g)%64)|(ak&h<<(uint(i)%64)|ak&j<<(uint(k)%64))|(int64(uint64(ak)>>(uint(k)%64))&j|int64(uint64(ak)>>(uint(i)%64))&h|(int64(uint64(ak)>>(uint(g)%64))&f|int64(uint64(ak)>>(uint(e)%64))))^J*cd, J)
	V = cb ^ hV
	al = (V<<(uint(e)%64) | V&f<<(uint(g)%64) | (V&h<<(uint(i)%64) | V&j<<(uint(k)%64)) | (int64(uint64(V)>>(uint(k)%64))&j | int64(uint64(V)>>(uint(i)%64))&h | (int64(uint64(V)>>(uint(g)%64))&f | int64(uint64(V)>>(uint(e)%64))))) * L
	W = hW ^ (V*N ^ (al<<(uint(e)%64) | al&f<<(uint(g)%64) | (al&h<<(uint(i)%64) | al&j<<(uint(k)%64)) | (int64(uint64(al)>>(uint(k)%64))&j | int64(uint64(al)>>(uint(i)%64))&h | (int64(uint64(al)>>(uint(g)%64))&f | int64(uint64(al)>>(uint(e)%64))))))
	am = (W<<(uint(e)%64) | W&f<<(uint(g)%64) | (W&h<<(uint(i)%64) | W&j<<(uint(k)%64)) | (int64(uint64(W)>>(uint(k)%64))&j | int64(uint64(W)>>(uint(i)%64))&h | (int64(uint64(W)>>(uint(g)%64))&f | int64(uint64(W)>>(uint(e)%64))))) * L
	K = am<<(uint(e)%64) | am&f<<(uint(g)%64) | (am&h<<(uint(i)%64) | am&j<<(uint(k)%64)) | (int64(uint64(am)>>(uint(k)%64))&j | int64(uint64(am)>>(uint(i)%64))&h | (int64(uint64(am)>>(uint(g)%64))&f | int64(uint64(am)>>(uint(e)%64)))) ^ W*N
	an = (K<<(uint(e)%64) | K&f<<(uint(g)%64) | (K&h<<(uint(i)%64) | K&j<<(uint(k)%64)) | (int64(uint64(K)>>(uint(k)%64))&j | int64(uint64(K)>>(uint(i)%64))&h | (int64(uint64(K)>>(uint(g)%64))&f | int64(uint64(K)>>(uint(e)%64))))) * cc
	*(*int64)(unsafe.Add(a, uint32(l)+344)) = base.I64_rotl(an<<(uint(e)%64)|an&f<<(uint(g)%64)|(an&h<<(uint(i)%64)|an&j<<(uint(k)%64))|(int64(uint64(an)>>(uint(k)%64))&j|int64(uint64(an)>>(uint(i)%64))&h|(int64(uint64(an)>>(uint(g)%64))&f|int64(uint64(an)>>(uint(e)%64))))^K*cd, K)
	Fn293(m, l+328, d5, ch)
	a = m.M
	nd = *(*int64)(unsafe.Add(a, uint32(l)+368))
	*(*int64)(unsafe.Add(a, uint32(l)+64)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(l)+360))
	*(*int64)(unsafe.Add(a, uint32(l)+56)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(l)+352))
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(l)+344))
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(l)+336))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(l)+328))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = ni
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+18)))
	if d6 == 2 {
		goto aD
	}
	cj = d6
aE:
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+17)))
	if d7 == 2 {
		goto aF
	}
	ck = d7
aG:
	if ck&3 == 2 {
		goto w
	}
	d8 = 1
	if ck&d8 != 0 {
		goto w
	}
	if cj&1 != 0 {
		bk = d8
		goto x
	}
	bj = m.Env.Malloc(m, int32(8))
	a = m.M
	if bj == 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = 73
	cl = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(cl)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bj
	d9 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d9
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(cl)
	*(*int32)(unsafe.Add(a, uint32(l0))) = d9
	ea = m.G1
	*(*int32)(unsafe.Add(a, uint32(bj))) = ea + 52914
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ea + 493488
	cm = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if cm == cl {
		goto y
	}
	eb = cm << 3
	if eb+cm == -17 {
		goto y
	}
	iy = *(*int32)(unsafe.Add(a, uint32(l)+24))
	m.Env.Free(m, iy-eb+-8)
	a = m.M
y:
	Fn1266(m, l+12)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ec {
		y = l
		goto e
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ed
	if ed == 0 {
		dR = l
		dS = aN
		goto m
	}
	y = l
e:
	hO = *(*int32)(unsafe.Add(a, uint32(y)+184))
	hP = *(*int32)(unsafe.Add(a, uint32(y)+188))
	if hP == 0 {
		goto aI
	}
	dT = hO
	hQ = hP
aJ:
	m5 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(dT)))
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[2])))
	if 0 < m6 {
		goto aK
	}
	Fn224(m, ca)
	a = m.M
n:
	hT = hQ + -1
	if hT != 0 {
		dT = dT + 4
		hQ = hT
		goto aJ
	}
aI:
	m7 = *(*int32)(unsafe.Add(a, uint32(y)+180))
	if m7 == 0 {
		G = y
		goto a
	}
	m.Env.Free(m, hO)
	a = m.M
	G = y
	goto a
av:
	dY = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	im = *(*int32)(unsafe.Add(a, uint32(dY)+16))
	in = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	cf = in
	cg = 0
	bh = im
	goto u
ax:
	dW = l + 256
	Fn2181(m, dW, l2)
	a = m.M
	dX = l + 328
	Fn2182(m, dX, dW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+384)) = -1
	aU = m.G1
	m8 = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(l)+344)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(l)+352)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(l)+360)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(l)+368)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(l)+376)) = nc
	base.MemoryCopy(m, ce, dX, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ce
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	G = l
	goto a
aw:
	cf = aT
	cg = l2 + 4
	bh = aT
	goto u
at:
	dV = dU ^ -2147483648
	goto au
aL:
	Fn193(m, b3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
	y = dR
	goto e
f:
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	if c6 == 0 {
		goto g
	}
	gM = *(*int32)(unsafe.Add(a, uint32(c6)))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+16))
	lw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(gN) <= uint32(lw) {
		goto g
	}
	bV = gN << 5
	ba = *(*int32)(unsafe.Add(a, uint32(gM)+12))
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+24)))
	if lx&1 == 0 {
		goto aN
	}
	bb = ba + 16
	gO = bV
aO:
	dy = *(*int32)(unsafe.Add(a, uint32(bb+-12)))
	dz = *(*int32)(unsafe.Add(a, uint32(bb+-8)))
	ly = Fn1966(m, b+24, dy, dz)
	a = m.M
	if ly != 0 {
		goto z
	}
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+16)))
	if lz == 0 {
		goto aP
	}
	gP = m.Env.PyUnicode_FromStringAndSize(m, dy, dz)
	a = m.M
	if gP != 0 {
		bc = gP
		goto A
	}
	lA = m.G1
	Fn167(m, lA+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	if aD == 0 {
		do = aC
		goto aR
	}
	do = aC + aD<<4
aR:
	gy = b + 256
	Fn2181(m, gy, do)
	a = m.M
	Fn2182(m, b+120, gy)
	a = m.M
	bP = m.Env.Malloc(m, int32(48))
	a = m.M
	if bP == 0 {
		goto B
	}
	gz = aC + bI<<4
	*(*int32)(unsafe.Add(a, uint32(bP))) = 2
	*(*int64)(unsafe.Add(a, uint32(bP)+8)) = base.I64_extend_i32_u(aD)
	C = b + 344
	a8 = m.G1
	oU = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(C))) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = oX
	oY = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(C)+32)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = oZ
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = o0
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	lh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bQ != lh {
		goto C
	}
	bR = b + 12
	li = m.G0
	aH = li - 16
	m.G0 = aH
	dp = 4
	gA = *(*int32)(unsafe.Add(a, uint32(bR)))
	lj = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	gB = gA << 1
	if uint32(dp) < uint32(gB) {
		goto aS
	}
	dq = dp
aT:
	Fn259(m, aH+dp, gA, lj, dq, 8, 72)
	a = m.M
	lk = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if lk != 1 {
		goto aU
	}
	ll = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	lm = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	Fn257(m, ll, lm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dn = *(*int32)(unsafe.Add(a, uint32(x)+28))
	if dn == 0 {
		goto D
	}
	gv = dn << 3
	if gv+dn == -17 {
		goto D
	}
	lg = *(*int32)(unsafe.Add(a, uint32(x)+24))
	m.Env.Free(m, lg-gv+-8)
	a = m.M
D:
	Fn1266(m, x+12)
	a = m.M
	gw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gw {
		y = x
		goto e
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gx
	if gx == 0 {
		dR = x
		dS = aa
		goto m
	}
	y = x
	goto e
E:
	if aC == 0 {
		goto f
	}
	if uint32(bI) <= uint32(aD) {
		goto f
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	if f7 == 0 {
		goto aQ
	}
	f8 = aC + bI<<4
	bJ = b + 384
	a5 = aC
	c7 = 0
	a6 = aD
aV:
	if a6 != 0 {
		goto aW
	}
	if a5 == f8 {
		goto f
	}
	c8 = a5
	c9 = c7
aX:
	Fn1871(m, b+120, f7+8, c8, aR)
	a = m.M
	f9 = 1
	kO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	switch kO + f9 {
	case 0:
		goto aY
	case 1:
		goto aZ
	default:
	}
	oP = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(d))) = oT
	x = b
	aa = u
	goto h
i:
	bH = *(*int32)(unsafe.Add(a, uint32(z)+24))
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = eV
	if bH == 0 {
		x = c
		aa = X
		goto h
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < f5 {
		x = c
		aa = X
		goto h
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = f6
	if f6 != 0 {
		x = c
		aa = X
		goto h
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	x = c
	aa = X
	goto h
v:
	f4 = m.G1
	Fn217(m, f4+201954, 35, f4+521316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	Fn194(m, 4, bi)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	dZ = m.Env.Malloc(m, bi)
	a = m.M
	if dZ == 0 {
		goto a0
	}
	d0 = aV
	d1 = dZ
	goto az
aA:
	kN = m.G1
	Fn167(m, kN+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	cj = iw
	goto aE
aH:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if ch == 0 {
		d = l0
		aB = l1
		aR = l3
		b = l
		aC = cf
		c6 = cg
		bI = bh
		aD = aV
		u = aN
		goto E
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eg = 1
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	n = l0
	iz = l1
	ei = l2
	z = l3
	c = l
	cn = cf
	bl = cg
	iA = bh
	iB = aV
	X = aN
	aM = 0
	nj = base.I64_extend_i32_u(bh)
	ej = bk
	o = ef
	iC = ef + ch*80
	ek = bk & eg
	iD = eh
	iE = base.B2i32(uint32(eg) < uint32(bk)) & eh
	r = l + 344
	aO = l + 384
	q = l + 336
	aW = aT
a1:
	el = 0
	if cn == el {
		bm = el
		goto F
	}
	em = 0
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(o)+76)))
	if iF == em {
		bm = em
		goto F
	}
	if uint64(aM) < uint64(nj) {
		goto a2
	}
	en = 0
a3:
	bm = en
F:
	aX = 0
	if bl == aX {
		aq = aX
		ar = aW
		goto j
	}
	iG = *(*int32)(unsafe.Add(a, uint32(o)))
	if iG == 2 {
		aq = aX
		ar = aW
		goto j
	}
	co = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if uint32(co) < 2 {
		goto a4
	}
	eo = o + 32
	ep = 0
	eq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	er = base.B2i32(ek == ep) & base.B2i32(eq != ep)
	if uint32(ej) < 2 {
		Z = eo
		aY = er
		goto k
	}
	iH = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cp = eq
	bn = eo
	bo = er
	cq = iH
a5:
	if cp == 0 {
		Z = bn
		aY = bo
		goto k
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bl)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+16))
	if ew == 0 {
		Z = bn
		aY = bo
		goto k
	}
	iI = *(*int32)(unsafe.Add(a, uint32(ev)+12))
	ap = cq
a6:
	ex = ap + 24
	ey = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	cs = ew << 5
a7:
	ct = iI + cs
	iJ = *(*int32)(unsafe.Add(a, uint32(ct+-24)))
	if iJ != cr {
		goto a8
	}
	iK = *(*int32)(unsafe.Add(a, uint32(ct+-28)))
	iL = m.Env.Memcmp(m, iK, ey, cr)
	a = m.M
	if iL == 0 {
		goto a9
	}
a8:
	ez = cs + -32
	if ez != 0 {
		cs = ez
		goto a7
	}
d:
	if ex != cq+cp*24 {
		ap = ex
		goto a6
	}
	Z = bn
	aY = bo
k:
	if aY != 0 {
		aq = aX
		ar = aW
		goto j
	}
	eM = *(*int32)(unsafe.Add(a, uint32(bl)))
	iW = *(*int32)(unsafe.Add(a, uint32(eM+12)))
	iX = *(*int32)(unsafe.Add(a, uint32(eM+16)))
	Fn2183(m, c+328, Z, iW, iX)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(c)+332))
	eN = *(*int32)(unsafe.Add(a, uint32(c)+328))
	if eN != -1 {
		goto ba
	}
	if cx == 0 {
		aq = aX
		ar = aW
		goto j
	}
	iY = *(*int32)(unsafe.Add(a, uint32(Z+20)))
	iZ = *(*int32)(unsafe.Add(a, uint32(Z+16)))
	eP = iY
	eQ = Z
	eR = iZ
	eS = cx
bb:
	Fn1958(m, c+24, eR, eP)
	a = m.M
	aq = eQ
	ar = eS
j:
	cy = *(*int32)(unsafe.Add(a, uint32(o)+56))
	eT = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741824 <= eT {
		eU = cy
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = eT + 1
	i2 = *(*int32)(unsafe.Add(a, uint32(o)+56))
	eU = i2
bc:
	eV = *(*int32)(unsafe.Add(a, uint32(z)+24))
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = eU
	if bm == 0 {
		goto bd
	}
	if aq != 0 {
		goto be
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(o)+68))
	Fn1871(m, c+120, i3+8, bm, z)
	a = m.M
	i4 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	switch i4 + 1 {
	case 0:
		goto bf
	case 1:
		goto bg
	default:
	}
	oE = *(*int64)(unsafe.Add(a, uint32(c)+152))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(c)+144))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(c)+136))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(c)+128))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(n))) = oI
	goto i
w:
	if cj&1 != 0 {
		goto bh
	}
	ee = 2
bi:
	bk = ee
	goto x
aF:
	ck = ix
	goto aG
bh:
	ee = 3
	goto bi
a2:
	en = cn + base.I32_wrap_i64(aM)<<4
	goto a3
G:
	eP = cr
	eQ = ap
	eR = ey
	eS = eO
	goto bb
a4:
	es = o + 32
	et = 0
	eu = base.B2i32(ek == et) & base.B2i32(co != et)
	if uint32(ej) < 2 {
		Z = es
		aY = eu
		goto k
	}
	cp = co
	bn = es
	bo = eu
	cq = o + 4
	goto a5
a9:
	eA = ct + -16
	eB = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if eB == 0 {
		eO = eA
		goto G
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	cu = eA
	Y = eC
bj:
	aP = *(*int32)(unsafe.Add(a, uint32(cu+4)))
	eD = *(*int32)(unsafe.Add(a, uint32(cu)))
	if eD < 0 {
		goto bk
	}
	eE = 3
bl:
	switch eE + -6 {
	case 0:
		goto bm
	case 1:
		goto bn
	default:
		goto d
	}
o:
	eL = Y + 16
	if eL == eC+eB<<4 {
		eO = bp
		goto G
	}
	cu = bp
	Y = eL
	goto bj
bo:
	eK = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	iU = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	if uint32(iU) <= uint32(eK) {
		goto d
	}
	iV = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	bp = iV + eK<<4
	goto o
bp:
	eI = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	if uint32(eJ) <= uint32(eI+-1) {
		goto d
	}
	iT = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	bp = iT + (eJ-eI)<<4
	goto o
bn:
	iN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if iN != 0 {
		goto d
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	if eF == 0 {
		goto d
	}
	iO = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	iP = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	cv = eF << 5
bq:
	cw = iO + cv
	iQ = *(*int32)(unsafe.Add(a, uint32(cw+-24)))
	if iQ != eG {
		goto br
	}
	iR = *(*int32)(unsafe.Add(a, uint32(cw+-28)))
	iS = m.Env.Memcmp(m, iR, iP, eG)
	a = m.M
	if iS == 0 {
		goto bs
	}
br:
	eH = cv + -32
	if eH != 0 {
		cv = eH
		goto bq
	}
	goto d
bm:
	iM = *(*int32)(unsafe.Add(a, uint32(Y)))
	switch iM {
	default:
		goto d
	case 1:
		goto bo
	case 2:
		goto bp
	}
bk:
	eE = eD ^ -2147483648
	goto bl
bs:
	bp = cw + -16
	goto o
ba:
	nk = *(*int64)(unsafe.Add(a, uint32(c)+340))
	*(*int64)(unsafe.Add(a, uint32(n)+12)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(c)+348))
	*(*int64)(unsafe.Add(a, uint32(n)+20)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(c)+356))
	*(*int64)(unsafe.Add(a, uint32(n)+28)) = nm
	i0 = *(*int32)(unsafe.Add(a, uint32(c)+364))
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(c)+336))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = i1
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = cx
	*(*int32)(unsafe.Add(a, uint32(n))) = eN
	x = c
	aa = X
	goto h
b:
	bG = *(*int32)(unsafe.Add(a, uint32(z)+24))
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = eV
	if bG == 0 {
		goto p
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < f1 {
		goto p
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = f2
	if f2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
p:
	f3 = o + 80
	if f3 != iC {
		aM = aM + 1
		o = f3
		aW = ar
		goto a1
	}
	d = n
	aB = iz
	aR = z
	b = c
	aC = cn
	c6 = bl
	bI = iA
	aD = iB
	u = X
	goto E
H:
	Fn1964(m, c+120, fW)
	a = m.M
	fX = c + 256
	Fn2181(m, fX, ei)
	a = m.M
	Fn2182(m, c+328, fX)
	a = m.M
	oJ = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(r))) = oN
	oO = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(aO))) = oO
	kE = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = kE
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	kF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if c3 != kF {
		goto I
	}
	bF = c + 12
	kG = m.G0
	aA = kG - 16
	m.G0 = aA
	c4 = 4
	fY = *(*int32)(unsafe.Add(a, uint32(bF)))
	kH = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	fZ = fY << 1
	if uint32(c4) < uint32(fZ) {
		goto bt
	}
	c5 = c4
bu:
	Fn259(m, aA+c4, fY, kH, c5, 8, 72)
	a = m.M
	kI = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if kI != 1 {
		goto bv
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	kK = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	Fn257(m, kJ, kK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	fW = o + 32
	goto H
bw:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
by:
	kC = m.G1
	kD = m.G1
	Fn217(m, kD+206009, 145, kC+518420)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	oz = *(*int64)(unsafe.Add(a, uint32(c)+152))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(c)+144))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(c)+136))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(c)+128))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(n))) = oD
	goto i
bA:
	kA = m.G1
	kB = m.G1
	Fn296(m, kB+76155, 43, kA+493984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	Fn193(m, bv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	Fn193(m, bq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	ki = *(*int32)(unsafe.Add(a, uint32(c)+124))
	fF = *(*int32)(unsafe.Add(a, uint32(c)+128))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+132))
	kj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(a4) <= uint32(kj-bB) {
		goto bE
	}
	bC = c + 12
	kk = m.G0
	ay = kk - 16
	m.G0 = ay
	cT = a4 + bB
	if uint32(a4) <= uint32(cT) {
		goto bF
	}
	fG = 0
	Fn257(m, fG, fG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	j9 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+188))
	ka = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if cQ != ka {
		goto K
	}
	bA = c + 180
	kb = m.G0
	ax = kb - 16
	m.G0 = ax
	cR = 4
	fC = *(*int32)(unsafe.Add(a, uint32(bA)))
	kc = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	fD = fC << 1
	if uint32(cR) < uint32(fD) {
		goto bG
	}
	cS = cR
bH:
	fE = 4
	Fn3040(m, ax+cR, fC, kc, cS, fE, fE)
	a = m.M
	kd = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if kd != 1 {
		goto bI
	}
	ke = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	kf = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	Fn257(m, ke, kf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	jX = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[2])))
	if jY <= 0 {
		goto by
	}
	cM = *(*int32)(unsafe.Add(a, uint32(o)+56))
	fx = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < fx {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = fx + 1
bJ:
	jZ = *(*int32)(unsafe.Add(a, uint32(o)+64))
	j0 = *(*int32)(unsafe.Add(a, uint32(o)+60))
	fy = c + 256
	Fn2181(m, fy, ar)
	a = m.M
	Fn2182(m, c+120, fy)
	a = m.M
	aQ = m.Env.Malloc(m, int32(48))
	a = m.M
	if aQ == 0 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = jZ
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = j0
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = cM
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 1
	a3 = m.G1
	ol = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(r))) = ol
	om = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = om
	on = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = oo
	op = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = op
	oq = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = oq
	or = *(*int64)(unsafe.Add(a, uint32(c)+128))
	*(*int64)(unsafe.Add(a, uint32(c)+336)) = or
	cN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	j1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cN != j1 {
		goto L
	}
	bz = c + 12
	j2 = m.G0
	aw = j2 - 16
	m.G0 = aw
	cO = 4
	fz = *(*int32)(unsafe.Add(a, uint32(bz)))
	j3 = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	fA = fz << 1
	if uint32(cO) < uint32(fA) {
		goto bK
	}
	cP = cO
bL:
	Fn259(m, aw+cO, fz, j3, cP, 8, 72)
	a = m.M
	j4 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if j4 != 1 {
		goto bM
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	j6 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	Fn257(m, j5, j6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	if aq == 0 {
		goto bN
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(o)+68))
	Fn1871(m, c+120, i5+8, ar, z)
	a = m.M
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	switch i6 + 1 {
	case 0:
		goto bO
	case 1:
	default:
		goto bz
	}
	jK = *(*int32)(unsafe.Add(a, uint32(c)+124))
	fj = *(*int32)(unsafe.Add(a, uint32(c)+128))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+132))
	jL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(a2) <= uint32(jL-bw) {
		goto bP
	}
	bx = c + 12
	jM = m.G0
	av = jM - 16
	m.G0 = av
	cF = a2 + bw
	if uint32(a2) <= uint32(cF) {
		goto bQ
	}
	fk = 0
	Fn257(m, fk, fk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	fd = *(*int32)(unsafe.Add(a, uint32(o)+72))
	if fd == 0 {
		goto bA
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+124))
	fe = m.Env.PyDict_SetItem(m, X, fd, bu)
	a = m.M
	if -1 < fe {
		goto M
	}
	bv = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if bv == 0 {
		goto bR
	}
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	jE = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[7])))
	if jE == 2 {
		goto bS
	}
	Fn187(m, c+447)
	a = m.M
bS:
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[8])))
	if jD == jG {
		goto bB
	}
	ff = 0
	jH = m.G0
	fg = 48
	t = jH - fg
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = bv
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+8)) = uint8(ff)
	*(*uint8)(unsafe.Add(a, uint32(t)+36)) = uint8(ff)
	jI = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+47)) = uint8(jI)
	Fn3039(m, t+36, t+47)
	a = m.M
	n5 = *(*int64)(unsafe.Add(a, uint32(t)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(q))) = n8
	m.G0 = t + fg
	n9 = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = oc
M:
	fh = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fh {
		goto N
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fi
	if fi != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
N:
	if 0 <= fe {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	od = *(*int64)(unsafe.Add(a, uint32(c)+224))
	*(*int64)(unsafe.Add(a, uint32(c)+332)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(c)+328))
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(c)+232))
	*(*int64)(unsafe.Add(a, uint32(c)+340)) = of
	og = *(*int64)(unsafe.Add(a, uint32(c)+336))
	*(*int64)(unsafe.Add(a, uint32(n)+12)) = og
	oh = *(*int64)(unsafe.Add(a, uint32(c)+240))
	*(*int64)(unsafe.Add(a, uint32(c)+348)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(c)+344))
	*(*int64)(unsafe.Add(a, uint32(n)+20)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(c)+248))
	*(*int64)(unsafe.Add(a, uint32(c)+356)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(c)+352))
	*(*int64)(unsafe.Add(a, uint32(n)+28)) = ok
	jJ = *(*int32)(unsafe.Add(a, uint32(c)+360))
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = jJ
	goto i
bN:
	i7 = *(*int32)(unsafe.Add(a, uint32(o)+68))
	i8 = *(*int32)(unsafe.Add(a, uint32(o)+60))
	i9 = *(*int32)(unsafe.Add(a, uint32(o)+64))
	Fn1963(m, c+328, i7+8, i8, i9, z)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(c)+332))
	eW = *(*int32)(unsafe.Add(a, uint32(c)+328))
	if eW != -1 {
		nn = *(*int64)(unsafe.Add(a, uint32(c)+360))
		*(*int64)(unsafe.Add(a, uint32(n)+32)) = nn
		no = *(*int64)(unsafe.Add(a, uint32(c)+352))
		*(*int64)(unsafe.Add(a, uint32(n)+24)) = no
		np = *(*int64)(unsafe.Add(a, uint32(c)+344))
		*(*int64)(unsafe.Add(a, uint32(n)+16)) = np
		nq = *(*int64)(unsafe.Add(a, uint32(c)+336))
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = nq
		*(*int32)(unsafe.Add(a, uint32(n)+4)) = as
		*(*int32)(unsafe.Add(a, uint32(n))) = eW
		goto i
	}
	if as == 0 {
		goto bT
	}
	eX = *(*int32)(unsafe.Add(a, uint32(o)+72))
	if eX == 0 {
		goto bU
	}
	eY = m.Env.PyDict_SetItem(m, X, eX, as)
	a = m.M
	if -1 < eY {
		goto O
	}
	bq = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if bq == 0 {
		goto bV
	}
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	jc = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[7])))
	if jc == 2 {
		goto bW
	}
	Fn187(m, c+447)
	a = m.M
bW:
	jd = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[8])))
	if jb == je {
		goto bD
	}
	eZ = 0
	jf = m.G0
	e0 = 48
	s = jf - e0
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = bq
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+8)) = uint8(eZ)
	*(*uint8)(unsafe.Add(a, uint32(s)+36)) = uint8(eZ)
	jg = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+47)) = uint8(jg)
	Fn3039(m, s+36, s+47)
	a = m.M
	nr = *(*int64)(unsafe.Add(a, uint32(s)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(q))) = nu
	m.G0 = s + e0
	nv = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = ny
O:
	e1 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < e1 {
		goto P
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = e2
	if e2 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
P:
	if 0 <= eY {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	nz = *(*int64)(unsafe.Add(a, uint32(c)+192))
	*(*int64)(unsafe.Add(a, uint32(c)+332)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(c)+328))
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(c)+200))
	*(*int64)(unsafe.Add(a, uint32(c)+340)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(c)+336))
	*(*int64)(unsafe.Add(a, uint32(n)+12)) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(c)+208))
	*(*int64)(unsafe.Add(a, uint32(c)+348)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(c)+344))
	*(*int64)(unsafe.Add(a, uint32(n)+20)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(c)+216))
	*(*int64)(unsafe.Add(a, uint32(c)+356)) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(c)+352))
	*(*int64)(unsafe.Add(a, uint32(n)+28)) = nG
	jh = *(*int32)(unsafe.Add(a, uint32(c)+360))
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = jh
	goto i
bT:
	jq = *(*int32)(unsafe.Add(a, uint32(o)))
	if jq == 2 {
		goto bX
	}
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(o)+76)))
	if jr != 0 {
		goto bY
	}
	aZ = m.G1
	nH = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = nL
bZ:
	if iE == 0 {
		goto J
	}
	fa = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if uint32(fa) < 2 {
		goto b0
	}
	jA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jB = *(*int32)(unsafe.Add(a, uint32(o)+8))
	fb = jB
	fc = jA
b1:
	if fc == 0 {
		goto J
	}
	fW = fb
	goto H
bU:
	cz = *(*int32)(unsafe.Add(a, uint32(c)+188))
	ji = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if cz != ji {
		goto Q
	}
	br = c + 180
	jj = m.G0
	at = jj - 16
	m.G0 = at
	cA = 4
	e3 = *(*int32)(unsafe.Add(a, uint32(br)))
	jk = *(*int32)(unsafe.Add(a, uint32(br)+4))
	e4 = e3 << 1
	if uint32(cA) < uint32(e4) {
		goto b2
	}
	cB = cA
b3:
	e5 = 4
	Fn3040(m, at+cA, e3, jk, cB, e5, e5)
	a = m.M
	jl = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if jl != 1 {
		goto b4
	}
	jm = *(*int32)(unsafe.Add(a, uint32(at)+8))
	jn = *(*int32)(unsafe.Add(a, uint32(at)+12))
	Fn257(m, jm, jn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	Fn189(m, c+192)
	a = m.M
	goto O
Q:
	jp = *(*int32)(unsafe.Add(a, uint32(c)+184))
	*(*int32)(unsafe.Add(a, uint32(jp+cz<<2))) = as
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = cz + 1
	goto b
b2:
	cB = e4
	goto b3
b4:
	jo = *(*int32)(unsafe.Add(a, uint32(at)+8))
	*(*int32)(unsafe.Add(a, uint32(br))) = cB
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = jo
	m.G0 = at + 16
	goto Q
bY:
	a1 = m.G1
	n0 = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = n4
	goto bZ
bX:
	e6 = c + 256
	Fn2181(m, e6, ei)
	a = m.M
	Fn2182(m, c+120, e6)
	a = m.M
	bs = m.Env.Malloc(m, int32(48))
	a = m.M
	if bs == 0 {
		goto bC
	}
	*(*int64)(unsafe.Add(a, uint32(bs)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(bs))) = 2
	a0 = m.G1
	nM = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(r))) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(c)+128))
	*(*int64)(unsafe.Add(a, uint32(c)+336)) = nS
	cC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	js = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cC != js {
		goto R
	}
	bt = c + 12
	jt = m.G0
	au = jt - 16
	m.G0 = au
	cD = 4
	e7 = *(*int32)(unsafe.Add(a, uint32(bt)))
	ju = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	e8 = e7 << 1
	if uint32(cD) < uint32(e8) {
		goto b5
	}
	cE = cD
b6:
	Fn259(m, au+cD, e7, ju, cE, 8, 72)
	a = m.M
	jv = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if jv != 1 {
		goto b7
	}
	jw = *(*int32)(unsafe.Add(a, uint32(au)+8))
	jx = *(*int32)(unsafe.Add(a, uint32(au)+12))
	Fn257(m, jw, jx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	jz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A = jz + cC*72
	nT = *(*int64)(unsafe.Add(a, uint32(c)+336))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(c)+344))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(c)+352))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(c)+360))
	*(*int64)(unsafe.Add(a, uint32(A)+32)) = nW
	nX = *(*int64)(unsafe.Add(a, uint32(c)+368))
	*(*int64)(unsafe.Add(a, uint32(A)+40)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(c)+376))
	*(*int64)(unsafe.Add(a, uint32(A)+48)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(c)+328))
	*(*int64)(unsafe.Add(a, uint32(A))) = nZ
	e9 = 1
	*(*int32)(unsafe.Add(a, uint32(A)+64)) = e9
	*(*int32)(unsafe.Add(a, uint32(A)+60)) = bs
	*(*int32)(unsafe.Add(a, uint32(A)+56)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cC + e9
	goto b
b5:
	cE = e8
	goto b6
b7:
	jy = *(*int32)(unsafe.Add(a, uint32(au)+8))
	*(*int32)(unsafe.Add(a, uint32(bt))) = cE
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = jy
	m.G0 = au + 16
	goto R
b0:
	fb = o + 4
	fc = fa
	goto b1
bR:
	Fn189(m, c+224)
	a = m.M
	goto M
S:
	if jK == 0 {
		goto b8
	}
	m.Env.Free(m, fj)
	a = m.M
b8:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fw
	goto b
T:
	fo = 72
	cK = fn + cJ*fo
	cL = fj
	fp = cJ
	fq = a2 * fo
b9:
	fr = c + 328
	by = 72
	base.MemoryCopy(m, fr, cL, by)
	fs = c + 256
	ft = 1
	jV = *(*int32)(unsafe.Add(a, uint32(o)+60))
	jW = *(*int32)(unsafe.Add(a, uint32(o)+64))
	Fn1961(m, fs, aq, fr, iD&ft, jV, jW)
	a = m.M
	base.MemoryCopy(m, cK, fs, by)
	fu = fp + ft
	fv = fq + -72
	if fv != 0 {
		cK = cK + by
		cL = cL + by
		fp = fu
		fq = fv
		goto b9
	}
	fw = fu
	goto S
bP:
	if a2 == 0 {
		fw = bw
		goto S
	}
	jU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fn = jU
	cJ = bw
	goto T
ca:
	jS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fn = jS
	cJ = jT
	goto T
bQ:
	cG = 4
	fl = *(*int32)(unsafe.Add(a, uint32(bx)))
	jN = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	fm = fl << 1
	if uint32(cF) < uint32(fm) {
		goto cb
	}
	cH = cF
cc:
	if uint32(cH) < uint32(cG) {
		goto cd
	}
	cI = cH
ce:
	Fn259(m, av+cG, fl, jN, cI, 8, 72)
	a = m.M
	jO = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if jO != 1 {
		goto cf
	}
	jP = *(*int32)(unsafe.Add(a, uint32(av)+8))
	jQ = *(*int32)(unsafe.Add(a, uint32(av)+12))
	Fn257(m, jP, jQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	cH = fm
	goto cc
cd:
	cI = cG
	goto ce
cf:
	jR = *(*int32)(unsafe.Add(a, uint32(av)+8))
	*(*int32)(unsafe.Add(a, uint32(bx))) = cI
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = jR
	m.G0 = av + 16
	goto ca
L:
	j8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B = j8 + cN*72
	os = *(*int64)(unsafe.Add(a, uint32(c)+336))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = os
	ot = *(*int64)(unsafe.Add(a, uint32(c)+344))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(c)+352))
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(c)+360))
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(c)+368))
	*(*int64)(unsafe.Add(a, uint32(B)+40)) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(c)+376))
	*(*int64)(unsafe.Add(a, uint32(B)+48)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(c)+328))
	*(*int64)(unsafe.Add(a, uint32(B))) = oy
	fB = 1
	*(*int32)(unsafe.Add(a, uint32(B)+64)) = fB
	*(*int32)(unsafe.Add(a, uint32(B)+60)) = aQ
	*(*int32)(unsafe.Add(a, uint32(B)+56)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cN + fB
	goto b
bK:
	cP = fA
	goto bL
bM:
	j7 = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	*(*int32)(unsafe.Add(a, uint32(bz))) = cP
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = j7
	m.G0 = aw + 16
	goto L
K:
	kh = *(*int32)(unsafe.Add(a, uint32(c)+184))
	*(*int32)(unsafe.Add(a, uint32(kh+cQ<<2))) = j9
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = cQ + 1
	goto b
bG:
	cS = fD
	goto bH
bI:
	kg = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	*(*int32)(unsafe.Add(a, uint32(bA))) = cS
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = kg
	m.G0 = ax + 16
	goto K
U:
	if ki == 0 {
		goto cg
	}
	m.Env.Free(m, fF)
	a = m.M
cg:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fV
	goto b
V:
	fK = 72
	cY = fF
	cZ = fJ + cX*fK
	fL = cX
	fM = a4 * fK
ch:
	base.MemoryCopy(m, c+328, cY, int32(72))
	fN = *(*int32)(unsafe.Add(a, uint32(c)+384))
	if fN == -1 {
		goto ci
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+392))
	if c0 != fN {
		goto W
	}
	kt = m.G0
	az = kt - 16
	m.G0 = az
	c1 = 4
	fO = *(*int32)(unsafe.Add(a, uint32(aO)))
	ku = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	fP = fO << 1
	if uint32(c1) < uint32(fP) {
		goto cj
	}
	c2 = c1
ck:
	Fn259(m, az+c1, fO, ku, c2, 8, 16)
	a = m.M
	kv = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if kv != 1 {
		goto cl
	}
	kw = *(*int32)(unsafe.Add(a, uint32(az)+8))
	kx = *(*int32)(unsafe.Add(a, uint32(az)+12))
	Fn257(m, kw, kx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	if a4 == 0 {
		fV = bB
		goto U
	}
	ks = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fJ = ks
	cX = bB
	goto V
cm:
	kq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fJ = kq
	cX = kr
	goto V
bF:
	cU = 4
	fH = *(*int32)(unsafe.Add(a, uint32(bC)))
	kl = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	fI = fH << 1
	if uint32(cT) < uint32(fI) {
		goto cn
	}
	cV = cT
co:
	if uint32(cV) < uint32(cU) {
		goto cp
	}
	cW = cV
cq:
	Fn259(m, ay+cU, fH, kl, cW, 8, 72)
	a = m.M
	km = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if km != 1 {
		goto cr
	}
	kn = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	ko = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	Fn257(m, kn, ko)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	cV = fI
	goto co
cp:
	cW = cU
	goto cq
cr:
	kp = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	*(*int32)(unsafe.Add(a, uint32(bC))) = cW
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = kp
	m.G0 = ay + 16
	goto cm
cs:
	fV = fT
	goto U
X:
	bE = 72
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = fR
	fS = c + 256
	base.MemoryCopy(m, fS, c+328, bE)
	base.MemoryCopy(m, cZ, fS, bE)
	fT = fL + 1
	fU = fM + -72
	if fU != 0 {
		cY = cY + bE
		cZ = cZ + bE
		fL = fT
		fM = fU
		goto ch
	}
	goto cs
ci:
	bD = m.Env.Malloc(m, int32(48))
	a = m.M
	if bD == 0 {
		goto bw
	}
	*(*int64)(unsafe.Add(a, uint32(bD)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(bD))) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = bD
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = 3
	fR = 1
	goto X
W:
	kz = *(*int32)(unsafe.Add(a, uint32(c)+388))
	fQ = kz + c0<<4
	*(*int64)(unsafe.Add(a, uint32(fQ)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(fQ))) = 2
	fR = c0 + 1
	goto X
cj:
	c2 = fP
	goto ck
cl:
	ky = *(*int32)(unsafe.Add(a, uint32(az)+8))
	*(*int32)(unsafe.Add(a, uint32(aO))) = c2
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = ky
	m.G0 = az + 16
	goto W
I:
	kM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f0 = 72
	base.MemoryCopy(m, kM+c3*f0, c+328, f0)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c3 + 1
	goto b
bt:
	c5 = fZ
	goto bu
bv:
	kL = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	*(*int32)(unsafe.Add(a, uint32(bF))) = c5
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = kL
	m.G0 = aA + 16
	goto I
aW:
	if uint32(int32(uint32(f8-a5)>>4)) <= uint32(a6) {
		goto f
	}
	c8 = a5 + a6<<4
	c9 = a6 + c7
	goto aX
Y:
	a5 = c8 + 16
	c7 = c9 + f9
	a6 = 0
	goto aV
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gu
	goto Y
ct:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	kY = *(*int32)(unsafe.Add(a, uint32(b)+124))
	gd = *(*int32)(unsafe.Add(a, uint32(b)+128))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(a7) <= uint32(kZ-bL) {
		goto cu
	}
	bM = b + 12
	k0 = m.G0
	aF = k0 - 16
	m.G0 = aF
	dd = a7 + bL
	if uint32(a7) <= uint32(dd) {
		goto cv
	}
	ge = 0
	Fn257(m, ge, ge)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	kP = *(*int32)(unsafe.Add(a, uint32(b)+124))
	da = *(*int32)(unsafe.Add(a, uint32(b)+188))
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if da != kQ {
		goto aa
	}
	bK = b + 180
	kR = m.G0
	aE = kR - 16
	m.G0 = aE
	db = 4
	ga = *(*int32)(unsafe.Add(a, uint32(bK)))
	kS = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	gb = ga << 1
	if uint32(db) < uint32(gb) {
		goto cw
	}
	dc = db
cx:
	gc = 4
	Fn3040(m, aE+db, ga, kS, dc, gc, gc)
	a = m.M
	kT = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if kT != 1 {
		goto cy
	}
	kU = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	kV = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	Fn257(m, kU, kV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	kX = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(kX+da<<2))) = kP
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = da + 1
	goto Y
cw:
	dc = gb
	goto cx
cy:
	kW = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	*(*int32)(unsafe.Add(a, uint32(bK))) = dc
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = kW
	m.G0 = aE + 16
	goto aa
ab:
	if kY == 0 {
		goto Z
	}
	m.Env.Free(m, gd)
	a = m.M
	goto Z
ac:
	gi = 72
	hY = base.I64_extend_i32_u(c9)
	di = gd
	dj = gh + dh*gi
	gj = dh
	gk = a7 * gi
cz:
	base.MemoryCopy(m, b+328, di, int32(72))
	gl = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if gl == -1 {
		goto cA
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if dk != gl {
		goto ad
	}
	k9 = m.G0
	aG = k9 - 16
	m.G0 = aG
	dl = 4
	gm = *(*int32)(unsafe.Add(a, uint32(bJ)))
	la = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	gn = gm << 1
	if uint32(dl) < uint32(gn) {
		goto cB
	}
	dm = dl
cC:
	Fn259(m, aG+dl, gm, la, dm, 8, 16)
	a = m.M
	lb = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if lb != 1 {
		goto cD
	}
	lc = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	ld = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	Fn257(m, lc, ld)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	if a7 == 0 {
		gu = bL
		goto ab
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dh = bL
	gh = k8
	goto ac
cE:
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dh = k7
	gh = k6
	goto ac
cv:
	de = 4
	gf = *(*int32)(unsafe.Add(a, uint32(bM)))
	k1 = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	gg = gf << 1
	if uint32(dd) < uint32(gg) {
		goto cF
	}
	df = dd
cG:
	if uint32(df) < uint32(de) {
		goto cH
	}
	dg = df
cI:
	Fn259(m, aF+de, gf, k1, dg, 8, 72)
	a = m.M
	k2 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if k2 != 1 {
		goto cJ
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	k4 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	Fn257(m, k3, k4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	df = gg
	goto cG
cH:
	dg = de
	goto cI
cJ:
	k5 = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	*(*int32)(unsafe.Add(a, uint32(bM))) = dg
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = k5
	m.G0 = aF + 16
	goto cE
cK:
	gu = gs
	goto ab
ae:
	bO = 72
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = gq
	gr = b + 256
	base.MemoryCopy(m, gr, b+328, bO)
	base.MemoryCopy(m, dj, gr, bO)
	gs = gj + 1
	gt = gk + -72
	if gt != 0 {
		di = di + bO
		dj = dj + bO
		gj = gs
		gk = gt
		goto cz
	}
	goto cK
cA:
	bN = m.Env.Malloc(m, int32(48))
	a = m.M
	if bN == 0 {
		goto ct
	}
	*(*int64)(unsafe.Add(a, uint32(bN)+8)) = hY
	*(*int32)(unsafe.Add(a, uint32(bN))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 3
	gq = 1
	goto ae
ad:
	lf = *(*int32)(unsafe.Add(a, uint32(b)+388))
	gp = lf + dk<<4
	*(*int64)(unsafe.Add(a, uint32(gp)+8)) = hY
	*(*int32)(unsafe.Add(a, uint32(gp))) = 2
	gq = dk + 1
	goto ae
cB:
	dm = gn
	goto cC
cD:
	le = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dm
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = le
	m.G0 = aG + 16
	goto ad
B:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	gC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gD = bQ * 72
	D = gC + gD
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = o1
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = o3
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(D)+32)) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(D)+40)) = o5
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(D)+48)) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(D))) = o7
	gE = 1
	*(*int32)(unsafe.Add(a, uint32(D)+64)) = gE
	*(*int32)(unsafe.Add(a, uint32(D)+60)) = bP
	*(*int32)(unsafe.Add(a, uint32(D)+56)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bQ + gE
	gF = do + 16
	if gF == gz {
		goto f
	}
	bS = bQ + 2
	dr = gF
	ds = aD + 1
	dt = gD
	gG = gC
cL:
	gH = b + 256
	Fn2181(m, gH, dr)
	a = m.M
	Fn2182(m, b+120, gH)
	a = m.M
	bT = m.Env.Malloc(m, int32(48))
	a = m.M
	if bT == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = 2
	*(*int64)(unsafe.Add(a, uint32(bT)+8)) = base.I64_extend_i32_u(ds)
	a9 = m.G1
	o8 = *(*int64)(unsafe.Add(a, uint32(a9)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(C))) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(a9)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = o9
	pa = *(*int64)(unsafe.Add(a, uint32(a9)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = pa
	pb = *(*int64)(unsafe.Add(a, uint32(a9)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = pb
	pc = *(*int64)(unsafe.Add(a, uint32(a9)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(C)+32)) = pc
	pd = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = pd
	pe = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = pe
	lo = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bS+-1 != lo {
		dw = gG
		goto af
	}
	bU = b + 12
	lp = m.G0
	aI = lp - 16
	m.G0 = aI
	du = 4
	gI = *(*int32)(unsafe.Add(a, uint32(bU)))
	lq = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	gJ = gI << 1
	if uint32(du) < uint32(gJ) {
		goto cM
	}
	dv = du
cN:
	Fn259(m, aI+du, gI, lq, dv, 8, 72)
	a = m.M
	lr = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if lr != 1 {
		goto cO
	}
	ls = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	lt = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	Fn257(m, ls, lt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cP:
	goto C
aS:
	dq = gB
	goto aT
aU:
	ln = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	*(*int32)(unsafe.Add(a, uint32(bR))) = dq
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = ln
	m.G0 = aH + 16
	goto cP
af:
	E = dw + dt
	gK = 72
	pf = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(E+gK))) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(b)+336))
	ph = *(*int64)(unsafe.Add(a, uint32(b)+344))
	pi = *(*int64)(unsafe.Add(a, uint32(b)+352))
	pj = *(*int64)(unsafe.Add(a, uint32(b)+360))
	pk = *(*int64)(unsafe.Add(a, uint32(b)+368))
	pl = *(*int64)(unsafe.Add(a, uint32(b)+376))
	dx = 1
	*(*int32)(unsafe.Add(a, uint32(E+136))) = dx
	*(*int32)(unsafe.Add(a, uint32(E+132))) = bT
	*(*int32)(unsafe.Add(a, uint32(E+128))) = 3
	*(*int64)(unsafe.Add(a, uint32(E+120))) = pl
	*(*int64)(unsafe.Add(a, uint32(E+112))) = pk
	*(*int64)(unsafe.Add(a, uint32(E+104))) = pj
	*(*int64)(unsafe.Add(a, uint32(E+96))) = pi
	*(*int64)(unsafe.Add(a, uint32(E+88))) = ph
	*(*int64)(unsafe.Add(a, uint32(E+80))) = pg
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bS
	gL = dr + 16
	if gL == gz {
		goto f
	}
	bS = bS + dx
	dr = gL
	ds = ds + dx
	dt = dt + gK
	gG = dw
	goto cL
cQ:
	lv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dw = lv
	goto af
cM:
	dv = gJ
	goto cN
cO:
	lu = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	*(*int32)(unsafe.Add(a, uint32(bU))) = dv
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = lu
	m.G0 = aI + 16
	goto cQ
c:
	hJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hJ {
		goto ag
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hK
	if hK != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ag:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if dQ == 0 {
		goto ah
	}
	hL = dQ << 3
	if hL+dQ == -17 {
		goto ah
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.Env.Free(m, m4-hL+-8)
	a = m.M
ah:
	Fn1266(m, b+12)
	a = m.M
	hM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hM {
		y = b
		goto e
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hN
	if hN != 0 {
		y = b
		goto e
	}
	dR = b
	dS = u
	goto m
g:
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+24)))
	if mh == 0 {
		goto l
	}
	hf = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	if hf == 0 {
		goto cR
	}
	Fn1889(m, b+328, hf+8, b+116, aR)
	a = m.M
	mi = *(*int32)(unsafe.Add(a, uint32(b)+328))
	switch mi + 1 {
	case 0:
		goto cS
	case 1:
		goto cT
	default:
	}
	pY = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = pY
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = pZ
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(d))) = p2
	goto c
cU:
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+26)))
	if lZ&255 == 1 {
		goto cV
	}
	b0 = ba + 4
	g6 = bV
cW:
	l4 = *(*int32)(unsafe.Add(a, uint32(b0)))
	l5 = *(*int32)(unsafe.Add(a, uint32(b0+4)))
	l6 = Fn1966(m, b+24, l4, l5)
	a = m.M
	g7 = g6 + -32
	if g7 != 0 {
		b0 = b0 + 32
		g6 = g7
		goto cW
	}
	goto g
cX:
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ia
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+332)) = ia
	pI = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = pI
	*(*int64)(unsafe.Add(a, uint32(b)+340)) = h9
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = pJ
	*(*int64)(unsafe.Add(a, uint32(b)+348)) = h8
	pK = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = pK
	*(*int64)(unsafe.Add(a, uint32(b)+356)) = h7
	pL = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = pL
	lY = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = lY
	g4 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < g4 {
		goto c
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = g5
	if g5 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	goto c
cY:
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h6
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+332)) = h6
	pE = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = pE
	*(*int64)(unsafe.Add(a, uint32(b)+340)) = h5
	pF = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = pF
	*(*int64)(unsafe.Add(a, uint32(b)+348)) = h4
	pG = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = pG
	*(*int64)(unsafe.Add(a, uint32(b)+356)) = h3
	pH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = pH
	lX = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = lX
	goto c
aM:
	lW = m.G1
	Fn167(m, lW+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	gR = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	if gR == 0 {
		goto cU
	}
	gS = b + 316
	bd = ba
cZ:
	bW = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	lF = Fn1966(m, b+24, bW, bX)
	a = m.M
	if lF != 0 {
		goto q
	}
	Fn1871(m, b+120, gR+8, bd+16, aR)
	a = m.M
	lG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	switch lG + 1 {
	case 0:
		goto c0
	case 1:
		goto c1
	default:
	}
	pz = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = pA
	pB = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(d))) = pD
	goto c
z:
	gQ = gO + -32
	if gQ == 0 {
		goto g
	}
	bb = bb + 32
	gO = gQ
	goto aO
A:
	Fn2185(m, b+328, bb)
	a = m.M
	lC = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if lC != 0 {
		goto cX
	}
	lD = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn544(m, b+256, p, bc, lD)
	a = m.M
	lE = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if lE != 0 {
		goto cY
	}
	goto z
aP:
	lB = Fn1968(m, dy, dz)
	a = m.M
	bc = lB
	goto A
q:
	g3 = bd + 32
	if g3 == ba+bV {
		goto g
	}
	bd = g3
	goto cZ
r:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dE
	Fn1885(m, b+164)
	a = m.M
	goto q
c2:
	dE = w + 72
	goto r
c1:
	gV = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+128))
	lM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = lM
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bY
	gW = gV * 72
	gX = bY + gW
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = gX
	if gV == 0 {
		dE = bY
		goto r
	}
	w = bY
	gY = gW
c3:
	gZ = *(*int32)(unsafe.Add(a, uint32(w+56)))
	if gZ == -2 {
		goto c2
	}
	pr = *(*int64)(unsafe.Add(a, uint32(w+60)))
	*(*int64)(unsafe.Add(a, uint32(gS))) = pr
	lN = *(*int32)(unsafe.Add(a, uint32(w+68)))
	*(*int32)(unsafe.Add(a, uint32(gS)+8)) = lN
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = gZ
	ps = *(*int64)(unsafe.Add(a, uint32(w)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(w)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(w)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = pw
	px = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = px
	py = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = py
	Fn2184(m, b+328, b+256, bW, bX)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	lO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if dA != lO {
		goto ai
	}
	bZ = b + 12
	lP = m.G0
	aJ = lP - 16
	m.G0 = aJ
	dB = 4
	g0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	lQ = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	g1 = g0 << 1
	if uint32(dB) < uint32(g1) {
		goto c4
	}
	dC = dB
c5:
	Fn259(m, aJ+dB, g0, lQ, dC, 8, 72)
	a = m.M
	lR = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if lR != 1 {
		goto c6
	}
	lS = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	lT = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	Fn257(m, lS, lT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c0:
	lH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+16)))
	if lI == 0 {
		goto c7
	}
	gT = m.Env.PyUnicode_FromStringAndSize(m, bW, bX)
	a = m.M
	if gT != 0 {
		gU = gT
		goto aj
	}
	lJ = m.G1
	Fn167(m, lJ+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn544(m, b+328, u, gU, lH)
	a = m.M
	pm = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if pm != 1 {
		goto q
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h2
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+332)) = h2
	pn = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = pn
	*(*int64)(unsafe.Add(a, uint32(b)+340)) = h1
	po = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = po
	*(*int64)(unsafe.Add(a, uint32(b)+348)) = h0
	pp = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = pp
	*(*int64)(unsafe.Add(a, uint32(b)+356)) = hZ
	pq = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = pq
	lL = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = lL
	goto c
c7:
	lK = Fn1968(m, bW, bX)
	a = m.M
	gU = lK
	goto aj
c8:
	dE = gX
	goto r
ai:
	dD = 72
	lV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, lV+dA*dD, b+328, dD)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dA + 1
	g2 = gY + -72
	if g2 != 0 {
		w = w + dD
		gY = g2
		goto c3
	}
	goto c8
c4:
	dC = g1
	goto c5
c6:
	lU = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = dC
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = lU
	m.G0 = aJ + 16
	goto ai
cV:
	be = ba + 16
	g8 = bV
c9:
	g9 = *(*int32)(unsafe.Add(a, uint32(be+-12)))
	ha = *(*int32)(unsafe.Add(a, uint32(be+-8)))
	l7 = Fn1966(m, b+24, g9, ha)
	a = m.M
	if l7 != 0 {
		goto ak
	}
	l8 = m.G1
	Fn2186(m, b+328, l8+39584, be, g9, ha)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	l9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if dF != l9 {
		goto al
	}
	b1 = b + 12
	ma = m.G0
	aK = ma - 16
	m.G0 = aK
	dG = 4
	hb = *(*int32)(unsafe.Add(a, uint32(b1)))
	mb = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	hc = hb << 1
	if uint32(dG) < uint32(hc) {
		goto da
	}
	dH = dG
db:
	Fn259(m, aK+dG, hb, mb, dH, 8, 72)
	a = m.M
	mc = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if mc != 1 {
		goto dc
	}
	md = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	me = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	Fn257(m, md, me)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dd:
	goto g
ak:
	he = g8 + -32
	if he != 0 {
		be = be + 32
		g8 = he
		goto c9
	}
	goto dd
al:
	mg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	hd = 72
	base.MemoryCopy(m, mg+dF*hd, b+328, hd)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dF + 1
	goto ak
da:
	dH = hc
	goto db
dc:
	mf = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	*(*int32)(unsafe.Add(a, uint32(b1))) = dH
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = mf
	m.G0 = aK + 16
	goto al
l:
	mL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if mL == 0 {
		goto de
	}
	mM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = mM
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = p3
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	hq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hq {
		goto am
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hr
	if hr != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
am:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if dO == 0 {
		goto an
	}
	hs = dO << 3
	if hs+dO == -17 {
		goto an
	}
	mN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.Env.Free(m, mN-hs+-8)
	a = m.M
an:
	ht = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ht {
		goto ao
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hu
	if hu != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ao:
	hv = *(*int32)(unsafe.Add(a, uint32(b)+184))
	hw = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if hw == 0 {
		goto df
	}
	dP = hv
	hx = hw
dg:
	mO = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(dP)))
	mP = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[2])))
	if 0 < mP {
		goto dh
	}
	Fn224(m, b9)
	a = m.M
s:
	hA = hx + -1
	if hA != 0 {
		dP = dP + 4
		hx = hA
		goto dg
	}
df:
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if mQ == 0 {
		G = b
		goto a
	}
	m.Env.Free(m, hv)
	a = m.M
	G = b
	goto a
di:
	Fn398(m, b+120)
	a = m.M
	goto l
cT:
	mB = *(*int32)(unsafe.Add(a, uint32(b)+332))
	hl = *(*int32)(unsafe.Add(a, uint32(b)+336))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+340))
	mC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(aS) <= uint32(mC-b6) {
		goto dj
	}
	b7 = b + 12
	mD = m.G0
	aL = mD - 16
	m.G0 = aL
	dJ = aS + b6
	if uint32(aS) <= uint32(dJ) {
		goto dk
	}
	hm = 0
	Fn257(m, hm, hm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cS:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b2
	ml = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(ml)+87)))
	if mm&32 != 0 {
		goto dl
	}
	mn = m.G14
	hg = *(*int32)(unsafe.Add(a, uint32(mn)))
	if 1073741823 < hg {
		goto dm
	}
	mo = m.G14
	*(*int32)(unsafe.Add(a, uint32(mo))) = hg + 1
dm:
	mp = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = mp
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b2
	dI = m.G1
	mq = m.G0
	F = mq - 32
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(F))) = dI + 475794
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = dI + 492816
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = b + 256
	hh = m.G2
	ib = 32
	hi = 8
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = base.I64_extend_i32_u(hh+28)<<(uint(ib)%64) | base.I64_extend_i32_u(F+hi)
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = base.I64_extend_i32_u(hh+hi)<<(uint(ib)%64) | base.I64_extend_i32_u(F)
	mr = m.G1
	Fn217(m, mr+3518, F+16, dI+494016)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cR:
	mj = m.G1
	mk = m.G1
	Fn296(m, mk+76155, 43, mj+494000)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dl:
	ms = m.Env.PyDict_Update(m, u, b2)
	a = m.M
	if -1 < ms {
		goto di
	}
	b3 = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if b3 == 0 {
		goto dn
	}
	mt = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	mv = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[7])))
	if mv == 2 {
		goto do
	}
	Fn187(m, b+447)
	a = m.M
do:
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[8])))
	if mu == mx {
		goto aL
	}
	b4 = b + 408
	hj = 0
	my = m.G0
	hk = 48
	v = my - hk
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = b3
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+8)) = uint8(hj)
	*(*uint8)(unsafe.Add(a, uint32(v)+36)) = uint8(hj)
	mz = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+47)) = uint8(mz)
	Fn3039(m, v+36, v+47)
	a = m.M
	pM = *(*int64)(unsafe.Add(a, uint32(v)+32))
	*(*int64)(unsafe.Add(a, uint32(b4)+24)) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(b4)+16)) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(b4)+8)) = pO
	pP = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(b4))) = pP
	m.G0 = v + hk
dp:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	b5 = b + 408
	pQ = *(*int64)(unsafe.Add(a, uint32(b5)))
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = pR
	pS = *(*int64)(unsafe.Add(a, uint32(b5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(b5)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = pU
	pV = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(b5)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = pW
	pX = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = pX
	mA = *(*int32)(unsafe.Add(a, uint32(b)+288))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = mA
	Fn398(m, b+120)
	a = m.M
	goto c
dn:
	Fn189(m, b+408)
	a = m.M
	goto dp
t:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dN + aS
	if mB == 0 {
		goto l
	}
	m.Env.Free(m, hl)
	a = m.M
	goto l
ap:
	hp = aS * 72
	if hp == 0 {
		dN = b8
		goto t
	}
	mK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, mK+b8*72, hl, hp)
	dN = b8
	goto t
dj:
	if aS == 0 {
		dN = b6
		goto t
	}
	b8 = b6
	goto ap
dq:
	mJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b8 = mJ
	goto ap
dk:
	dK = 4
	hn = *(*int32)(unsafe.Add(a, uint32(b7)))
	mE = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	ho = hn << 1
	if uint32(dJ) < uint32(ho) {
		goto dr
	}
	dL = dJ
ds:
	if uint32(dL) < uint32(dK) {
		goto dt
	}
	dM = dL
du:
	Fn259(m, aL+dK, hn, mE, dM, 8, 72)
	a = m.M
	mF = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if mF != 1 {
		goto dv
	}
	mG = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	mH = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	Fn257(m, mG, mH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dr:
	dL = ho
	goto ds
dt:
	dM = dK
	goto du
dv:
	mI = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	*(*int32)(unsafe.Add(a, uint32(b7))) = dM
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = mI
	m.G0 = aL + 16
	goto dq
de:
	mR = m.G1
	Fn412(m, b+328, b+180, mR+494032)
	a = m.M
	mS = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if mS != 1 {
		goto dw
	}
	ic = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ig
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+332)) = ig
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = p4
	*(*int64)(unsafe.Add(a, uint32(b)+340)) = ie
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = p5
	*(*int64)(unsafe.Add(a, uint32(b)+348)) = id
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = p6
	*(*int64)(unsafe.Add(a, uint32(b)+356)) = ic
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = p7
	mT = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = mT
	hB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hB {
		goto aq
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hC
	if hC != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aq:
	mU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	mV = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn2070(m, mU, mV)
	a = m.M
	Fn1266(m, b+12)
	a = m.M
	hD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hD {
		G = b
		goto a
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hE
	if hE != 0 {
		G = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	G = b
	goto a
dh:
	hy = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < hy {
		goto s
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = hz
	if hz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
	goto s
dw:
	mW = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn1989(m, b+256, mW, u)
	a = m.M
	mX = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if mX != 1 {
		goto dx
	}
	ih = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ik
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+332)) = ik
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = p8
	*(*int64)(unsafe.Add(a, uint32(b)+340)) = ij
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = p9
	*(*int64)(unsafe.Add(a, uint32(b)+348)) = ii
	qa = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = qa
	*(*int64)(unsafe.Add(a, uint32(b)+356)) = ih
	qb = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = qb
	mY = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = mY
	hF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hF {
		goto ar
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hG
	if hG != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ar:
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn2070(m, mZ, m0)
	a = m.M
	Fn1266(m, b+12)
	a = m.M
	G = b
	goto a
dx:
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = m1
	hH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hH {
		goto as
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hI
	if hI != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
as:
	m2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn2070(m, m2, m3)
	a = m.M
	Fn1266(m, b+12)
	a = m.M
	G = b
	goto a
aK:
	hR = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < hR {
		goto n
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = hS
	if hS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	goto n
}
func Fn3162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, ll, b, f, c, br, lm, ln, aQ, lo, lp, c9, e5, lq, lr, ls int32
	var b9, lt, da, e6, lu, lv, lw, ca, lx, ly, cb, e7, e8, lz, lA, lB int32
	var cc, lC, bs, e9, fa, lD, lE, lF, cd, lG, fb, lH, db, ce, fc, dc int32
	var lI, lJ, fd, L, lK, lL, lM, fe, lN, lO, ff, lP, fg, lQ, fh, B int32
	var r, fi, lR, aH, fj, dd, lS, v, fk, fl, fm, de, fn, lT, lU, lV int32
	var lW, cf, lX, lY, fo, lZ, bt, df, dg, dh, l4, l5, fp, l6, cg, fq int32
	var di, bu, fr, l7, l8, fs, N, l9, ma, mb, ft, mc, md, bv, me, mf int32
	var dj, dk, fu, bw, dl, mg, fv, aR, w, ch, dm, aI, ci, mh, mi, cj int32
	var fw, mj, mk, ck, fx, ml, mm, cl, mn, mo, cm, dn, mp, fy, mq, aS int32
	var mr, fz, ms, mt, mu, fA, O, mv, mw, fB, mx, do, fC, my, fD, mz int32
	var mA, fE, fF, mB, mC, mD, fG, P, mE, mF, bx, by, Q, mG, fH, mH int32
	var mI, R, fI, mJ, dp, fJ, mK, fK, fL, mL, mM, fM, fN, mN, mO, mP int32
	var mQ, s, j, mR, mS, dq, fO, mT, mU, mV, mW, fP, S, mX, mY, mZ int32
	var fQ, m0, aT, m1, fR, m2, m3, m4, fS, dr, fT, bz, fU, m5, fV, m6 int32
	var ds, fW, m7, m8, m9, na, fX, nb, fY, nc, aU, nd, fZ, ne, nf, T int32
	var ng, nh, dt, f0, f1, ni, aV, nj, f2, nk, f3, du, nl, x, f4, f5 int32
	var f6, dv, f7, nm, nn, no, np, cn, nq, nr, f8, ns, aW, nt, f9, nu int32
	var ga, nv, U, nw, gb, nx, aX, ny, gc, nz, gd, nA, dw, dx, bA, dy int32
	var nB, nC, co, ge, dz, bB, gf, nD, nE, gg, V, nF, nG, nH, gh, nI int32
	var nJ, nK, dA, nL, gi, dB, nM, gj, cp, cq, aY, aZ, a0, gk, nN, W int32
	var nO, gl, dC, gm, nP, gn, nQ, nR, nS, gp, gq, nT, nU, gr, gs, gt int32
	var nV, X, gu, nW, dD, gv, nX, gw, gx, nY, nZ, gy, gz, n0, n1, dE int32
	var gA, gB, gC, n2, n3, n4, gD, dF, gE, bC, gF, n5, gG, n6, dG, gH int32
	var n7, n8, n9, oa, gI, ob, oc, dH, gJ, gK, gL, od, dI, oe, gM, gN int32
	var of, a1, og, gO, oh, oi, gP, oj, gQ, ok, dJ, cr, gR, dK, ol, om int32
	var gS, Y, on, oo, op, gT, oq, or, gU, os, gV, ot, gW, C, o, gX int32
	var ou, aJ, gY, dL, ov, y, gZ, g0, g1, dM, g2, ow, ox, oy, oz, cs int32
	var oA, oB, g3, oC, bD, dN, dO, dP, oD, oE, g4, oF, ct, g5, dQ, bE int32
	var g6, oG, oH, g7, Z, oI, oJ, oK, g8, oL, oM, bF, oN, oO, dR, dS int32
	var g9, a2, oP, ha, t, aK, aL, D, E, hb, bG, aM, dT, cu, oQ, oR int32
	var cv, hc, oS, oT, cw, hd, oU, oV, cx, oW, oX, cy, dU, oY, he, oZ int32
	var a3, o0, hf, o1, o2, o3, hg, aa, o4, o5, hh, o6, dV, hi, o7, hj int32
	var o8, o9, hk, hl, pa, pb, pc, hm, ab, pd, pe, bH, bI, ac, pf, hn int32
	var pg, dW, ho, ph, pi, hp, hq, pj, hr, pk, a4, pl, hs, pm, pn, po int32
	var ht, ad, pp, pq, n, g, hu, pr, ae, ps, cz, hv, pt, dX, hw, pu int32
	var hx, p, hy, pv, hz, pw, px, hA, af, py, pz, a5, pA, cA, pB, cB int32
	var pC, d, pD, pE, pF, pG, pH, pI, pJ, pK, pL, hB, ag, pM, pN, pO int32
	var pP, dY, hC, pQ, pR, pS, pT, hD, ah, pU, pV, pW, hE, pX, a6, pY int32
	var hF, pZ, p0, aN, F, G, ai, H, I, hG, p1, dZ, p2, hH, hI, p3 int32
	var a7, p4, hJ, p5, hK, cC, hL, d0, p6, d1, p7, h, p8, p9, qa, qb int32
	var qc, qd, hM, qe, a8, qf, hN, qg, hO, hP, hQ, qh, aj, qi, hR, qj int32
	var d2, hS, d3, qk, ql, hT, ak, qm, qn, qo, hU, qp, qq, cD, hV, qr int32
	var d4, qs, hW, a9, cE, cF, cG, hX, qt, al, qu, hY, d5, hZ, qv, h0 int32
	var qw, qx, qy, h1, h2, qz, qA, h3, h4, qB, am, h5, qC, d6, h6, qD int32
	var h7, h8, qE, qF, h9, ia, qG, qH, d7, qI, qJ, d8, ib, ic, id, ie int32
	var qK, qL, qM, ig, d9, ih, bJ, ii, qN, ij, qO, ea, ik, qP, qQ, qR int32
	var qS, il, eb, ec, ed, qT, ee, qU, im, in, qV, ba, qW, io, qX, qY int32
	var ip, qZ, iq, q0, bK, ef, eg, q1, q2, ir, q3, cH, is, eh, bL, it int32
	var q4, q5, iu, an, q6, q7, q8, iv, q9, ra, cI, rb, rc, ei, ej, iw int32
	var rd, bb, bM, cJ, z, bc, ix, bN, aO, ek, cK, re, rf, cL, iy, rg int32
	var rh, cM, iz, ri, rj, cN, rk, rl, cO, el, rm, iA, rn, bd, ro, iB int32
	var rp, rq, rr, iC, ao, rs, rt, iD, ru, em, iE, rv, iF, rw, rx, iG int32
	var iH, cP, ry, rz, rA, iI, ap, rB, rC, bO, bP, aq, rD, iJ, rE, en int32
	var iK, rF, rG, iL, iM, rH, iN, rI, be, rJ, iO, rK, rL, rM, iP, ar int32
	var rN, rO, J, k, rP, rQ, eo, iQ, rR, rS, rT, rU, iR, as, rV, rW int32
	var rX, iS, rY, bf, rZ, iT, r0, r1, r2, r3, iU, ep, iV, bQ, iW, r4 int32
	var iX, r5, eq, iY, r6, r7, r8, r9, iZ, sa, i0, sb, bg, sc, i1, sd int32
	var i2, se, at, sf, i3, sg, bh, sh, i4, si, er, sj, i5, es, sk, i6 int32
	var et, cQ, i7, bR, bS, sl, eu, ev, i8, sm, i9, sn, so, ew, ja, sp int32
	var sq, cR, sr, ex, jb, ss, jc, st, su, cS, jd, sv, sw, je, jf, jg int32
	var sx, sy, sz, jh, ey, ji, bT, jj, sA, jk, sB, ez, jl, sC, sD, sE int32
	var sF, jm, sG, sH, jn, au, sI, sJ, sK, sL, jo, av, sM, sN, jp, jq int32
	var jr, js, jt, sO, eA, sP, ju, jv, sQ, bi, sR, jw, sS, eB, sT, jx int32
	var sU, bU, eC, eD, sV, sW, jy, sX, cT, jz, eE, bV, jA, sY, sZ, jB int32
	var aw, s0, s1, s2, jC, s3, s4, cU, s5, s6, eF, eG, jD, s7, bj, s8 int32
	var bW, cV, A, bk, bX, bY, bZ, jE, b0, aP, eH, cW, s9, ta, cX, jF int32
	var tb, tc, cY, jG, td, te, cZ, tf, tg, c0, eI, th, jH, ti, bl, tj int32
	var jI, tk, tl, tm, jJ, ax, tn, to, jK, tp, eJ, jL, tq, jM, tr, ts int32
	var jN, jO, c1, tt, tu, tv, jP, ay, tw, tx, b1, b2, az, ty, jQ, tz int32
	var eK, jR, tA, tB, jS, jT, tC, jU, tD, bm, tE, jV, tF, tG, tH, jW int32
	var aA, tI, tJ, u, l, jX, tK, aB, tL, jY, jZ, tM, eL, j0, tN, j1 int32
	var q, j2, tO, bn, tP, c2, tQ, c3, tR, e, tS, tT, tU, tV, tW, tX int32
	var tY, tZ, t0, j3, aC, t1, t2, t3, t4, eM, j4, t5, t6, t7, t8, j5 int32
	var aD, t9, ua, ub, j6, uc, bo, ud, j7, ue, j8, uf, ug, j9, aE, uh int32
	var ui, ka, eN, uj, eO, uk, i, ul, um, un, uo, up, uq, kb, ur, bp int32
	var us, kc, ut, eP, uu, kd, eQ, ke, kf, b3, b4, b5, b6, c4, kg, b7 int32
	var eR, eS, c5, eT, uv, kh, eU, ki, uw, kj, ux, uy, eV, kk, uz, uA int32
	var eW, uB, eX, kl, uC, km, uD, uE, c6, kn, uF, uG, ko, kp, kq, uH int32
	var uI, uJ, kr, eY, ks, b8, kt, uK, ku, uL, eZ, kv, uM, uN, uO, uP int32
	var kw, e0, e1, e2, uQ, e3, uR, kx, ky, uS, bq, uT, kz, uU, uV, uW int32
	var kA, aF, uX, uY, uZ, u0, kB, aG, u1, u2, e4, u3 int32
	var u4, u5, u6, u7, u8, u9, va, vb, vc, vd, ve, vf, vg, vh, vi, vj int64
	var vk, vl, vm, kC, kD, vn, vo, vp, vq, vr, vs, vt, kE, kF, kG, kH int64
	var kI, vu, vv, vw, vx, vy, vz, vA, kJ, vB, vC, vD, vE, vF, vG, kK int64
	var kL, vH, vI, vJ, vK, vL, vM, vN, kM, kN, kO, kP, kQ, c7, kR, kS int64
	var kT, kU, vO, vP, vQ, vR, kV, kW, kX, kY, vS, vT, vU, kZ, vV, vW int64
	var vX, vY, vZ, v0, k0, k1, k2, k3, k4, k5, k6, v1, v2, v3, v4, k7 int64
	var k8, k9, la, c8, lb, lc, ld, le, lf, lg, lh, li, lj, lk, v5 int64
	K = 0
	ll = m.G0
	b = ll - 320
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(c) < uint32(f) {
		goto ar
	}
	br = *(*int32)(unsafe.Add(a, uint32(l3)))
	if br != 0 {
		goto as
	}
	lm = m.G1
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+60)))
	if ln == 255 {
		goto at
	}
	aQ = l1 + 48
au:
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+12)))
	if lo != 2 {
		goto av
	}
as:
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	if lp != 0 {
		goto aw
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	if f == 0 {
		goto ax
	}
	e5 = f + -1
	lq = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if uint32(e5) < uint32(lq) {
		goto ay
	}
ax:
	lr = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bU = lr
	eC = 2
az:
	eD = eC & 255
	switch br {
	default:
		bV = eD
	case 1:
		goto aA
	case 2:
		goto aB
	}
A:
	jA = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	if uint32(bV) < uint32(jA) {
		goto aC
	}
	sY = m.G1
	sZ = m.G0
	jB = 32
	aw = sZ - jB
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = jA
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = bV
	s0 = m.G2
	k7 = base.I64_extend_i32_u(s0+jB) << 32
	*(*int64)(unsafe.Add(a, uint32(aw)+24)) = k7 | base.I64_extend_i32_u(aw+8)
	*(*int64)(unsafe.Add(a, uint32(aw)+16)) = k7 | base.I64_extend_i32_u(aw+12)
	s1 = m.G1
	Fn217(m, s1+1375, aw+16, sY+530440)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 320
	return
k:
	v5 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = v5
	u3 = Fn3171(m, f, b+272)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u3
	goto a
B:
	sU = int32(*(*uint8)(unsafe.Add(a, uint32(l1+b9)+96)))
	bU = lt
	eC = sU
	goto az
aD:
	jx = l1 + 608 + int32(uint32(b9)>>3)&16
	v2 = *(*int64)(unsafe.Add(a, uint32(jx)))
	v3 = *(*int64)(unsafe.Add(a, uint32(jx+8)))
	m.Env.X__lshrti3(m, b+80, v2, v3, b9&127)
	a = m.M
	v4 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if v4&1 == 0 {
		goto B
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+260)) = uint8(b9)
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 4
	goto k
l:
	v1 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = v1
	sT = Fn3171(m, f, b+272)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = sT
	goto a
C:
	eg = ef & 255
	switch br {
	default:
		bL = eg
	case 1:
		goto aE
	case 2:
		goto aF
	}
D:
	it = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	if uint32(bL) < uint32(it) {
		goto aG
	}
	q4 = m.G1
	q5 = m.G0
	iu = 32
	an = q5 - iu
	m.G0 = an
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = it
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = bL
	q6 = m.G2
	k0 = base.I64_extend_i32_u(q6+iu) << 32
	*(*int64)(unsafe.Add(a, uint32(an)+24)) = k0 | base.I64_extend_i32_u(an+8)
	*(*int64)(unsafe.Add(a, uint32(an)+16)) = k0 | base.I64_extend_i32_u(an+12)
	q7 = m.G1
	Fn217(m, q7+1375, an+16, q4+530440)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	q0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ca)+96)))
	bK = lx
	ef = q0
	goto C
aH:
	iq = l1 + 608 + int32(uint32(ca)>>3)&16
	vY = *(*int64)(unsafe.Add(a, uint32(iq)))
	vZ = *(*int64)(unsafe.Add(a, uint32(iq+8)))
	m.Env.X__lshrti3(m, b+32, vY, vZ, ca&127)
	a = m.M
	v0 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if v0&1 == 0 {
		goto E
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+260)) = uint8(ca)
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 4
	goto l
F:
	vX = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = vX
	qZ = Fn3171(m, f, b+272)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = qZ
	goto a
G:
	gR = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	dK = dJ & 255
	if uint32(dK) < uint32(gR) {
		goto aI
	}
	ol = m.G1
	om = m.G0
	gS = 32
	Y = om - gS
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = gR
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = dK
	on = m.G2
	kK = base.I64_extend_i32_u(on+gS) << 32
	*(*int64)(unsafe.Add(a, uint32(Y)+24)) = kK | base.I64_extend_i32_u(Y+8)
	*(*int64)(unsafe.Add(a, uint32(Y)+16)) = kK | base.I64_extend_i32_u(Y+12)
	oo = m.G1
	Fn217(m, oo+1375, Y+16, ol+530440)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(l1+cc)+96)))
	dJ = ok
	cr = lC
	goto G
aJ:
	gQ = l1 + 608 + int32(uint32(cc)>>3)&16
	vE = *(*int64)(unsafe.Add(a, uint32(gQ)))
	vF = *(*int64)(unsafe.Add(a, uint32(gQ+8)))
	m.Env.X__lshrti3(m, b+240, vE, vF, cc&127)
	a = m.M
	vG = *(*int64)(unsafe.Add(a, uint32(b)+240))
	if vG&1 == 0 {
		goto H
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+260)) = uint8(cc)
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 4
	goto F
I:
	vD = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = vD
	oj = Fn3171(m, f, b+272)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = oj
	goto a
J:
	fc = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	dc = db & 255
	if uint32(dc) < uint32(fc) {
		goto aK
	}
	lI = m.G1
	lJ = m.G0
	fd = 32
	L = lJ - fd
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = fc
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = dc
	lK = m.G2
	kC = base.I64_extend_i32_u(lK+fd) << 32
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = kC | base.I64_extend_i32_u(L+8)
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = kC | base.I64_extend_i32_u(L+12)
	lL = m.G1
	Fn217(m, lL+1375, L+16, lI+530440)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(l1+cd)+96)))
	db = lH
	ce = lG
	goto J
aL:
	fb = l1 + 608 + int32(uint32(cd)>>3)&16
	vk = *(*int64)(unsafe.Add(a, uint32(fb)))
	vl = *(*int64)(unsafe.Add(a, uint32(fb+8)))
	m.Env.X__lshrti3(m, b+160, vk, vl, cd&127)
	a = m.M
	vm = *(*int64)(unsafe.Add(a, uint32(b)+160))
	if vm&1 == 0 {
		goto K
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+260)) = uint8(cd)
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 4
	goto I
ar:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
av:
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	if ly != 0 {
		goto aM
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	e7 = *(*int32)(unsafe.Add(a, uint32(cb)+316))
	if f == 0 {
		goto aN
	}
	e8 = f + -1
	lz = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if uint32(e8) < uint32(lz) {
		goto aO
	}
aN:
	lA = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	dJ = 2
	cr = lA
	goto G
at:
	aQ = lm + 207252
	goto au
aw:
	da = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	if f == 0 {
		goto aP
	}
	e6 = f + -1
	lu = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if uint32(e6) < uint32(lu) {
		goto aQ
	}
aP:
	lv = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bK = lv
	ef = 2
	goto C
ay:
	ls = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(ls+e5))))
	lt = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	u4 = *(*int64)(unsafe.Add(a, uint32(l1)+608))
	u5 = *(*int64)(unsafe.Add(a, uint32(l1+616)))
	u6 = *(*int64)(unsafe.Add(a, uint32(l1+624)))
	u7 = *(*int64)(unsafe.Add(a, uint32(l1+632)))
	if base.B2i32(u4|u5|(u6|u7) == 0) == 0 {
		goto aD
	}
	goto B
aQ:
	lw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(lw+e6))))
	lx = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	u8 = *(*int64)(unsafe.Add(a, uint32(l1)+608))
	u9 = *(*int64)(unsafe.Add(a, uint32(l1+616)))
	va = *(*int64)(unsafe.Add(a, uint32(l1+624)))
	vb = *(*int64)(unsafe.Add(a, uint32(l1+632)))
	if base.B2i32(u8|u9|(va|vb) == 0) == 0 {
		goto aH
	}
	goto E
aM:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	e9 = *(*int32)(unsafe.Add(a, uint32(bs)+316))
	if f == 0 {
		goto aR
	}
	fa = f + -1
	lD = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if uint32(fa) < uint32(lD) {
		goto aS
	}
aR:
	lE = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	db = 2
	ce = lE
	goto J
aO:
	lB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(lB+e8))))
	lC = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	vc = *(*int64)(unsafe.Add(a, uint32(l1)+608))
	vd = *(*int64)(unsafe.Add(a, uint32(l1+616)))
	ve = *(*int64)(unsafe.Add(a, uint32(l1+624)))
	vf = *(*int64)(unsafe.Add(a, uint32(l1+632)))
	if base.B2i32(vc|vd|(ve|vf) == 0) == 0 {
		goto aJ
	}
	goto H
aS:
	lF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(lF+fa))))
	lG = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	vg = *(*int64)(unsafe.Add(a, uint32(l1)+608))
	vh = *(*int64)(unsafe.Add(a, uint32(l1+616)))
	vi = *(*int64)(unsafe.Add(a, uint32(l1+624)))
	vj = *(*int64)(unsafe.Add(a, uint32(l1+632)))
	if base.B2i32(vg|vh|(vi|vj) == 0) == 0 {
		goto aL
	}
	goto K
aK:
	lM = *(*int32)(unsafe.Add(a, uint32(l2)+132))
	fe = *(*int32)(unsafe.Add(a, uint32(lM+dc<<2)))
	if -1 < fe {
		ff = fe
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l1
	Fn3163(m, b+256, b+272, 0, ce, db)
	a = m.M
	lN = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if lN != -1 {
		goto I
	}
	lO = *(*int32)(unsafe.Add(a, uint32(b)+260))
	ff = lO
aT:
	lP = *(*int32)(unsafe.Add(a, uint32(aQ)))
	fg = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	lQ = *(*int32)(unsafe.Add(a, uint32(fg)+8))
	fh = lP + (lQ+-1)&-8 + 8
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(fg)+20))
	m.T0[fi].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, b+256, fh, B, r, f, c)
	a = m.M
	lR = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if lR != 1 {
		gP = 0
		goto L
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if e9 == 0 {
		bv = ff
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = B
	fj = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+296)) = uint8(fj)
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	dd = b + 272
	lS = m.G0
	v = lS - 32
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aH
	fk = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	if uint32(c+fj) < uint32(aH) {
		goto aU
	}
	if uint32(c) <= uint32(fk) {
		goto aV
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = fk
	fl = m.G2
	kD = 32
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = base.I64_extend_i32_u(fl+32)<<(uint(kD)%64) | base.I64_extend_i32_u(v+12)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = base.I64_extend_i32_u(fl+358)<<(uint(kD)%64) | base.I64_extend_i32_u(v+4)
	fm = m.G1
	Fn217(m, fm+1606, v+16, fm+526604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*(*int32)(unsafe.Add(a, uint32(l0))) = gP
	goto a
m:
	vC = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = vC
	oi = Fn3171(m, de, b+312)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = oi
	gP = 2
	goto L
c:
	me = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if me&1 == 0 {
		goto aW
	}
	mf = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	dj = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	dk = *(*int32)(unsafe.Add(a, uint32(l2)+184))
	if uint32(dk) < uint32(dj) {
		goto aX
	}
	fu = dk - dj
aY:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = mf + fu
aW:
	*(*int32)(unsafe.Add(a, uint32(l2)+184)) = aH
	*(*int32)(unsafe.Add(a, uint32(l2)+180)) = aH
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 1
	if uint32(c) <= uint32(aH) {
		a0 = bv
		goto aZ
	}
	bw = l1 + 352
	dl = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+89)))
	fv = l1 + 608
	aR = bv
	w = aH
a0:
	if 134217727 < uint32(aR) {
		goto a1
	}
	if uint32(c) <= uint32(w) {
		cp = aR
		cq = w
		goto n
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	dm = aR
	aI = w
a2:
	ci = B + aI
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(bw+mh))))
	cj = *(*int32)(unsafe.Add(a, uint32(ch+(dm+mi)<<2)))
	fw = aI + 3
	if uint32(c) <= uint32(fw) {
		goto M
	}
	if 134217728 <= uint32(cj) {
		goto M
	}
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(ci+1))))
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(bw+mj))))
	ck = *(*int32)(unsafe.Add(a, uint32(ch+(cj+mk)<<2)))
	if 134217727 < uint32(ck) {
		goto a3
	}
	fx = 2
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(ci+fx))))
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(bw+ml))))
	cl = *(*int32)(unsafe.Add(a, uint32(ch+(ck+mm)<<(uint(fx)%32))))
	if 134217727 < uint32(cl) {
		goto a4
	}
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(ci+3))))
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(bw+mn))))
	cm = *(*int32)(unsafe.Add(a, uint32(ch+(cl+mo)<<2)))
	if 134217727 < uint32(cm) {
		goto a5
	}
	dn = aI + 4
	if uint32(dn) < uint32(c) {
		dm = cm
		aI = dn
		goto a2
	}
	cp = cm
	cq = dn
n:
	aY = cp
	aZ = cq + 1
d:
	if uint32(aZ) < uint32(c) {
		aR = aY
		w = aZ
		goto a0
	}
	a0 = aY
aZ:
	if uint32(c) < uint32(r) {
		goto a6
	}
	gk = b + 104
	nN = m.G0
	W = nN - 16
	m.G0 = W
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+607)))
	gl = nO + 1
	dC = gl + a0&134217727
	gm = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(gm) <= uint32(dC) {
		goto a7
	}
	nP = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	gn = *(*int32)(unsafe.Add(a, uint32(nP+dC<<2)))
	if gn <= -1 {
		goto a8
	}
	gp = 0
	gq = gn
a9:
	*(*int32)(unsafe.Add(a, uint32(gk))) = gp
	*(*int32)(unsafe.Add(a, uint32(gk)+4)) = gq
	m.G0 = W + 16
	nT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if nT&1 == 0 {
		goto ba
	}
	nU = Fn3167(m, r)
	a = m.M
	dH = nU
N:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dH
	goto a
bb:
	de = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if de == 0 {
		goto bc
	}
	fn = de + -1
	lT = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if uint32(fn) < uint32(lT) {
		goto bd
	}
bc:
	lU = *(*int32)(unsafe.Add(a, uint32(b)+276))
	lV = *(*int32)(unsafe.Add(a, uint32(b)+272))
	bt = lU
	df = lV
	dg = 2
be:
	dh = dg & 255
	switch df {
	default:
		bu = dh
	case 1:
		goto bf
	case 2:
		goto bg
	}
O:
	fr = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	if uint32(bu) < uint32(fr) {
		goto bh
	}
	l7 = m.G1
	l8 = m.G0
	fs = 32
	N = l8 - fs
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = fr
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = bu
	l9 = m.G2
	kE = base.I64_extend_i32_u(l9+fs) << 32
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = kE | base.I64_extend_i32_u(N+8)
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = kE | base.I64_extend_i32_u(N+12)
	ma = m.G1
	Fn217(m, ma+1375, N+16, l7+530440)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(dd)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(dd)+16)) = aH
	m.G0 = v + 32
	goto bb
bd:
	lW = *(*int32)(unsafe.Add(a, uint32(b)+280))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(lW+fn))))
	lX = *(*int32)(unsafe.Add(a, uint32(b)+276))
	lY = *(*int32)(unsafe.Add(a, uint32(b)+272))
	vn = *(*int64)(unsafe.Add(a, uint32(l1)+608))
	vo = *(*int64)(unsafe.Add(a, uint32(l1+616)))
	vp = *(*int64)(unsafe.Add(a, uint32(l1+624)))
	vq = *(*int64)(unsafe.Add(a, uint32(l1+632)))
	if vn|vo|(vp|vq) == 0 {
		goto bi
	}
	fo = l1 + 608 + int32(uint32(cf)>>3)&16
	vr = *(*int64)(unsafe.Add(a, uint32(fo)))
	vs = *(*int64)(unsafe.Add(a, uint32(fo+8)))
	m.Env.X__lshrti3(m, b+144, vr, vs, cf&127)
	a = m.M
	vt = *(*int64)(unsafe.Add(a, uint32(b)+144))
	if vt&1 != 0 {
		*(*uint8)(unsafe.Add(a, uint32(b)+308)) = uint8(cf)
		*(*int32)(unsafe.Add(a, uint32(b)+304)) = 4
		goto m
	}
bi:
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+cf)+96)))
	bt = lX
	df = lY
	dg = lZ
	goto be
bg:
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+89)))
	if l4 == 1 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 2
	goto m
bf:
	bu = dh + 6
	goto O
bj:
	l5 = *(*int32)(unsafe.Add(a, uint32(bs)+348))
	if !(uint32(l5) <= uint32(bt)) {
		bu = bt*6 + dh + 12
		goto O
	}
	fp = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	l6 = m.G0
	cg = l6 - 16
	m.G0 = cg
	fq = int32(1) << (uint(fp) % 32)
	if !(26 < uint32(fp&31)) {
		m.G0 = cg + 16
		bv = int32(int64(fq) | int64(int32(1073741824)))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(cg)+8)) = base.I64_extend_i32_u(fq)
	di = m.G1
	Fn223(m, di+475794, 43, cg+8, di+530088, di+530456)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	mb = *(*int32)(unsafe.Add(a, uint32(l2)+132))
	ft = *(*int32)(unsafe.Add(a, uint32(mb+bu<<2)))
	if -1 < ft {
		bv = ft
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = l1
	Fn3163(m, b+304, b+312, df, bt, dg)
	a = m.M
	mc = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if mc != -1 {
		goto m
	}
	md = *(*int32)(unsafe.Add(a, uint32(b)+308))
	bv = md
	goto c
aX:
	fu = dj - dk
	goto aY
bk:
	dB = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	nM = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	if uint32(j) < uint32(dB) {
		goto bl
	}
	gj = j - dB
bm:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = nM + gj
	goto a
bn:
	dA = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fX
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	nL = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	if uint32(j) < uint32(dA) {
		goto bo
	}
	gi = j - dA
bp:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = nL + gi
	goto a
o:
	vB = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = vB
	nK = Fn3171(m, dv, b+312)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = nK
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto a
P:
	dy = dx & 255
	switch dw {
	default:
		bB = dy
	case 1:
		goto bq
	case 2:
		goto br
	}
Q:
	gf = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	if uint32(bB) < uint32(gf) {
		goto bs
	}
	nD = m.G1
	nE = m.G0
	gg = 32
	V = nE - gg
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = gf
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = bB
	nF = m.G2
	kJ = base.I64_extend_i32_u(nF+gg) << 32
	*(*int64)(unsafe.Add(a, uint32(V)+24)) = kJ | base.I64_extend_i32_u(V+8)
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = kJ | base.I64_extend_i32_u(V+12)
	nG = m.G1
	Fn217(m, nG+1375, V+16, nD+530440)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(l1+96+cn))))
	dw = nr
	dx = nA
	bA = nq
	goto P
bt:
	gd = fv + int32(uint32(cn)>>3)&16
	vy = *(*int64)(unsafe.Add(a, uint32(gd)))
	vz = *(*int64)(unsafe.Add(a, uint32(gd+8)))
	m.Env.X__lshrti3(m, b+112, vy, vz, cn&127)
	a = m.M
	vA = *(*int64)(unsafe.Add(a, uint32(b)+112))
	if vA&1 == 0 {
		goto R
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+308)) = uint8(cn)
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 4
	goto o
bu:
	gb = m.G1
	nx = m.G0
	aX = nx - 16
	m.G0 = aX
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(aX))) = gb + 208405
	ny = m.G2
	gc = 8
	*(*int64)(unsafe.Add(a, uint32(aX)+8)) = base.I64_extend_i32_u(ny+gc)<<32 | base.I64_extend_i32_u(aX)
	nz = m.G1
	Fn217(m, nz+3861, aX+gc, gb+532592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	ga = m.G1
	nv = m.G0
	U = nv - 32
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = 137
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = ga + 208467
	nw = 1
	*(*uint16)(unsafe.Add(a, uint32(U)+28)) = uint16(nw)
	*(*int32)(unsafe.Add(a, uint32(U)+24)) = ga + 532640
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = U + 12
	Fn2771(m, U+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	f8 = m.G1
	ns = m.G0
	aW = ns - 16
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(aW))) = f8 + 208436
	nt = m.G2
	f9 = 8
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = base.I64_extend_i32_u(nt+f9)<<32 | base.I64_extend_i32_u(aW)
	nu = m.G1
	Fn217(m, nu+3861, aW+f9, f8+532608)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if 134217727 < uint32(s) {
		goto bx
	}
	cp = s
	cq = j
	goto n
e:
	if by <= -1 {
		goto by
	}
	s = by
	j = Q
	goto p
M:
	bx = dm
	by = cj
	Q = aI
	goto e
a4:
	bx = ck
	by = cl
	Q = aI + 2
	goto e
a3:
	bx = cj
	by = ck
	Q = aI + 1
	goto e
a5:
	bx = cl
	by = cm
	Q = fw
	goto e
a1:
	mp = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if mp != 0 {
		goto bz
	}
	fy = m.G1
	mq = m.G0
	aS = mq - 16
	m.G0 = aS
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(aS))) = fy + 208436
	mr = m.G2
	fz = 8
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = base.I64_extend_i32_u(mr+fz)<<32 | base.I64_extend_i32_u(aS)
	ms = m.G1
	Fn217(m, ms+3861, aS+fz, fy+532608)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	*(*int32)(unsafe.Add(a, uint32(l2)+184)) = w
	if uint32(w) < uint32(r) {
		goto bA
	}
	mt = m.G1
	mu = m.G0
	fA = 32
	O = mu - fA
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = w
	mv = m.G2
	kF = base.I64_extend_i32_u(mv+fA) << 32
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = kF | base.I64_extend_i32_u(O+8)
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = kF | base.I64_extend_i32_u(O+12)
	mw = m.G1
	Fn217(m, mw+1375, O+16, mt+532624)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(B+w))))
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(bw+fB))))
	do = aR&134217727 + mx
	fC = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(fC) <= uint32(do) {
		goto bB
	}
	my = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	fD = *(*int32)(unsafe.Add(a, uint32(my+do<<2)))
	if fD <= -1 {
		goto bC
	}
	fE = 0
	fF = fD
bD:
	if fE&1 == 0 {
		goto bE
	}
	mB = Fn3167(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = mB
	goto a
bB:
	mC = m.G1
	mD = m.G0
	fG = 32
	P = mD - fG
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = fC
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = do
	mE = m.G2
	kG = base.I64_extend_i32_u(mE+fG) << 32
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = kG | base.I64_extend_i32_u(P+8)
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = kG | base.I64_extend_i32_u(P+12)
	mF = m.G1
	Fn217(m, mF+1375, P+16, mC+528600)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l1
	Fn3166(m, b+128, b+272, aR, fB<<8)
	a = m.M
	mz = *(*int32)(unsafe.Add(a, uint32(b)+132))
	mA = *(*int32)(unsafe.Add(a, uint32(b)+128))
	fE = mA
	fF = mz
	goto bD
bE:
	s = fF
	j = w
	goto p
by:
	mG = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if mG != 1 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+184)) = Q
	fH = b + 136
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(B+Q))))
	mI = m.G0
	R = mI - 16
	m.G0 = R
	fI = mH & 255
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+fI)+352)))
	dp = bx&134217727 + mJ
	fJ = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(fJ) <= uint32(dp) {
		goto bF
	}
	mK = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	fK = *(*int32)(unsafe.Add(a, uint32(mK+dp<<2)))
	if fK <= -1 {
		goto bG
	}
	fM = 0
	fN = fK
bH:
	*(*int32)(unsafe.Add(a, uint32(fH))) = fM
	*(*int32)(unsafe.Add(a, uint32(fH)+4)) = fN
	m.G0 = R + 16
	mO = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if mO&1 == 0 {
		goto bI
	}
	mP = Fn3167(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = mP
	goto a
bF:
	mN = m.G1
	Fn234(m, dp, fJ, mN+528600)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = l1
	fL = 8
	Fn3166(m, R, R+fL, bx, fI<<(uint(fL)%32))
	a = m.M
	mL = *(*int32)(unsafe.Add(a, uint32(R)+4))
	mM = *(*int32)(unsafe.Add(a, uint32(R)))
	fM = mM
	fN = mL
	goto bH
bI:
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	s = mQ
	j = Q
	goto p
bx:
	if s&268435456 != 0 {
		goto bJ
	}
	if s&134217728 != 0 {
		goto bK
	}
	if s&1073741824 != 0 {
		goto bL
	}
	if s&536870912 == 0 {
		goto bv
	}
	mR = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 0
	if mR != 1 {
		goto bu
	}
	mS = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	dq = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	if uint32(j) < uint32(dq) {
		goto bM
	}
	fO = j - dq
bN:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = mS + fO
	if uint32(r) <= uint32(j) {
		goto bO
	}
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(B+j))))
	mU = Fn3169(m, mT, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = mU
	goto a
bJ:
	m.T0[fi].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, b+256, fh, B, r, j, c)
	a = m.M
	nf = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if nf != 1 {
		goto bP
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if uint32(j) < uint32(T) {
		goto bQ
	}
	cp = s
	cq = j
	goto n
bK:
	m3 = *(*int32)(unsafe.Add(a, uint32(bs+348)))
	m4 = *(*int32)(unsafe.Add(a, uint32(l2)+144))
	fS = *(*int32)(unsafe.Add(a, uint32(l2)+148))
	if m3 == 1 {
		goto bR
	}
	dr = int32(uint32(s&134217727) >> (uint(dl) % 32))
	if uint32(fS) <= uint32(dr) {
		goto bS
	}
	fT = m4 + dr<<3
	bz = *(*int32)(unsafe.Add(a, uint32(fT)+4))
	if bz == 0 {
		goto bT
	}
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(fU+8))))
	if m5&2 != 0 {
		goto bU
	}
bR:
	fX = 0
bV:
	nb = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 0
	if nb&1 != 0 {
		goto bn
	}
	fY = m.G1
	nc = m.G0
	aU = nc - 16
	m.G0 = aU
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(aU))) = fY + 208405
	nd = m.G2
	fZ = 8
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = base.I64_extend_i32_u(nd+fZ)<<32 | base.I64_extend_i32_u(aU)
	ne = m.G1
	Fn217(m, ne+3861, aU+fZ, fY+532592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	mZ = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 0
	if mZ&1 != 0 {
		goto bk
	}
	fQ = m.G1
	m0 = m.G0
	aT = m0 - 16
	m.G0 = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(aT))) = fQ + 208405
	m1 = m.G2
	fR = 8
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = base.I64_extend_i32_u(m1+fR)<<32 | base.I64_extend_i32_u(aT)
	m2 = m.G1
	Fn217(m, m2+3861, aT+fR, fQ+532592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	fO = dq - j
	goto bN
bO:
	mV = m.G1
	mW = m.G0
	fP = 32
	S = mW - fP
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = j
	mX = m.G2
	kH = base.I64_extend_i32_u(mX+fP) << 32
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = kH | base.I64_extend_i32_u(S+8)
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = kH | base.I64_extend_i32_u(S+12)
	mY = m.G1
	Fn217(m, mY+1375, S+16, mV+532656)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	na = m.G1
	Fn241(m, 0, 4, fW, na+532576)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	m9 = m.G1
	Fn234(m, dr, fS, m9+528616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	ds = 13
	if uint32(bz) < uint32(ds) {
		goto bX
	}
	fW = bz - ds
	if uint32(fW) <= 3 {
		goto bW
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(fU+21)))
	fX = m7
	goto bV
bT:
	fV = 0
	m6 = m.G1
	Fn234(m, fV, fV, m6+527196)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	m8 = m.G1
	Fn241(m, ds, bz, bz, m8+530840)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	if e9 == 0 {
		aY = s
		aZ = T
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = B
	f3 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+296)) = uint8(f3)
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	du = b + 272
	nl = m.G0
	x = nl - 32
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = T
	f4 = *(*int32)(unsafe.Add(a, uint32(du)+12))
	if uint32(c+f3) < uint32(T) {
		goto bY
	}
	if uint32(c) <= uint32(f4) {
		goto bZ
	}
bY:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = f4
	f5 = m.G2
	kI = 32
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = base.I64_extend_i32_u(f5+32)<<(uint(kI)%64) | base.I64_extend_i32_u(x+12)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = base.I64_extend_i32_u(f5+358)<<(uint(kI)%64) | base.I64_extend_i32_u(x+4)
	f6 = m.G1
	Fn217(m, f6+1606, x+16, f6+526604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	ng = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 0
	if ng != 1 {
		goto b0
	}
	nh = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	dt = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	if uint32(c) < uint32(dt) {
		goto b1
	}
	f0 = c - dt
b2:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = nh + f0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
b0:
	f1 = m.G1
	ni = m.G0
	aV = ni - 16
	m.G0 = aV
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(aV))) = f1 + 208405
	nj = m.G2
	f2 = 8
	*(*int64)(unsafe.Add(a, uint32(aV)+8)) = base.I64_extend_i32_u(nj+f2)<<32 | base.I64_extend_i32_u(aV)
	nk = m.G1
	Fn217(m, nk+3861, aV+f2, f1+532592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	f0 = dt - c
	goto b2
b3:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if dv == 0 {
		goto b4
	}
	f7 = dv + -1
	nm = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if uint32(f7) < uint32(nm) {
		goto b5
	}
b4:
	nn = *(*int32)(unsafe.Add(a, uint32(b)+276))
	no = *(*int32)(unsafe.Add(a, uint32(b)+272))
	dw = no
	dx = 2
	bA = nn
	goto P
bZ:
	*(*int32)(unsafe.Add(a, uint32(du)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(du)+16)) = T
	m.G0 = x + 32
	goto b3
b5:
	np = *(*int32)(unsafe.Add(a, uint32(b)+280))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(np+f7))))
	nq = *(*int32)(unsafe.Add(a, uint32(b)+276))
	nr = *(*int32)(unsafe.Add(a, uint32(b)+272))
	vu = *(*int64)(unsafe.Add(a, uint32(fv)))
	vv = *(*int64)(unsafe.Add(a, uint32(l1+616)))
	vw = *(*int64)(unsafe.Add(a, uint32(l1+624)))
	vx = *(*int64)(unsafe.Add(a, uint32(l1+632)))
	if base.B2i32(vu|vv|(vw|vx) == 0) == 0 {
		goto bt
	}
	goto R
br:
	if mg&255 == 1 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 2
	goto o
bq:
	bB = dy + 6
	goto Q
b6:
	nB = *(*int32)(unsafe.Add(a, uint32(bs+348)))
	if !(uint32(nB) <= uint32(bA)) {
		bB = bA*6 + dy + 12
		goto Q
	}
	nC = m.G0
	co = nC - 16
	m.G0 = co
	ge = int32(1) << (uint(dl) % 32)
	if !(26 < uint32(dl&31)) {
		m.G0 = co + 16
		aY = int32(int64(ge) | int64(int32(1073741824)))
		aZ = T
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(co)+8)) = base.I64_extend_i32_u(ge)
	dz = m.G1
	Fn223(m, dz+475794, 43, co+8, dz+530088, dz+530456)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	nH = *(*int32)(unsafe.Add(a, uint32(l2)+132))
	gh = *(*int32)(unsafe.Add(a, uint32(nH+bB<<2)))
	if -1 < gh {
		aY = gh
		aZ = T
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = l1
	Fn3163(m, b+304, b+312, dw, bA, dx)
	a = m.M
	nI = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if nI != -1 {
		goto o
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+308))
	aY = nJ
	aZ = T
	goto d
bo:
	gi = dA - j
	goto bp
bl:
	gj = dB - j
	goto bm
S:
	od = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 0
	if od != 1 {
		goto b7
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = gL
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gJ
	*(*int32)(unsafe.Add(a, uint32(l0))) = gK
	oe = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	if uint32(c) < uint32(dI) {
		goto b8
	}
	gM = c - dI
b9:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = oe + gM
	goto a
T:
	gJ = a0
	gK = 0
	gL = r
	goto S
ca:
	oc = Fn3167(m, c)
	a = m.M
	dH = oc
	goto N
cb:
	if dE&536870912 == 0 {
		goto T
	}
	ob = Fn3169(m, gt, c)
	a = m.M
	dH = ob
	goto N
U:
	gC = 1
	n2 = *(*int32)(unsafe.Add(a, uint32(bs+348)))
	n3 = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	n4 = *(*int32)(unsafe.Add(a, uint32(l2)+144))
	gD = *(*int32)(unsafe.Add(a, uint32(l2)+148))
	if n2 == gC {
		goto cc
	}
	dF = int32(uint32(gA&134217727) >> (uint(n3) % 32))
	if uint32(gD) <= uint32(dF) {
		goto cd
	}
	gE = n4 + dF<<3
	bC = *(*int32)(unsafe.Add(a, uint32(gE)+4))
	if bC == 0 {
		goto ce
	}
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(gF+8))))
	if n5&2 != 0 {
		goto cf
	}
cc:
	gI = 0
cg:
	gJ = gI
	gK = gC
	gL = gB
	goto S
a6:
	gs = b + 96
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(B+c))))
	nV = m.G0
	X = nV - 16
	m.G0 = X
	gu = gt & 255
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(l1+gu)+352)))
	dD = a0&134217727 + nW
	gv = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(gv) <= uint32(dD) {
		goto ch
	}
	nX = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	gw = *(*int32)(unsafe.Add(a, uint32(nX+dD<<2)))
	if gw <= -1 {
		goto ci
	}
	gy = 0
	gz = gw
cj:
	*(*int32)(unsafe.Add(a, uint32(gs))) = gy
	*(*int32)(unsafe.Add(a, uint32(gs)+4)) = gz
	m.G0 = X + 16
	n1 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if n1&1 != 0 {
		goto ca
	}
	dE = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dE&134217728 == 0 {
		goto cb
	}
	gA = dE
	gB = c
	goto U
a7:
	nS = m.G1
	Fn234(m, dC, gm, nS+528632)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = l1
	Fn3166(m, W, W+8, a0, gl<<16|1)
	a = m.M
	nQ = *(*int32)(unsafe.Add(a, uint32(W)+4))
	nR = *(*int32)(unsafe.Add(a, uint32(W)))
	gp = nR
	gq = nQ
	goto a9
ba:
	gr = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if gr&134217728 != 0 {
		gA = gr
		gB = r
		goto U
	}
	goto T
ch:
	n0 = m.G1
	Fn234(m, dD, gv, n0+528600)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = l1
	gx = 8
	Fn3166(m, X, X+gx, a0, gu<<(uint(gx)%32))
	a = m.M
	nY = *(*int32)(unsafe.Add(a, uint32(X)+4))
	nZ = *(*int32)(unsafe.Add(a, uint32(X)))
	gy = nZ
	gz = nY
	goto cj
ck:
	oa = m.G1
	Fn241(m, 0, 4, gH, oa+532576)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	n9 = m.G1
	Fn234(m, dF, gD, n9+528616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	dG = 13
	if uint32(bC) < uint32(dG) {
		goto cl
	}
	gH = bC - dG
	if uint32(gH) <= 3 {
		goto ck
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(gF+21)))
	gI = n7
	goto cg
ce:
	gG = 0
	n6 = m.G1
	Fn234(m, gG, gG, n6+527196)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	n8 = m.G1
	Fn241(m, dG, bC, bC, n8+530840)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	gN = m.G1
	of = m.G0
	a1 = of - 16
	m.G0 = a1
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(a1))) = gN + 208405
	og = m.G2
	gO = 8
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = base.I64_extend_i32_u(og+gO)<<32 | base.I64_extend_i32_u(a1)
	oh = m.G1
	Fn217(m, oh+3861, a1+gO, gN+532592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	gM = dI - c
	goto b9
aI:
	op = *(*int32)(unsafe.Add(a, uint32(l2)+132))
	gT = *(*int32)(unsafe.Add(a, uint32(op+dK<<2)))
	if -1 < gT {
		gU = gT
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l1
	Fn3163(m, b+256, b+272, 0, cr, dJ)
	a = m.M
	oq = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if oq != -1 {
		goto F
	}
	or = *(*int32)(unsafe.Add(a, uint32(b)+260))
	gU = or
cm:
	os = *(*int32)(unsafe.Add(a, uint32(aQ)))
	gV = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	ot = *(*int32)(unsafe.Add(a, uint32(gV)+8))
	gW = os + (ot+-1)&-8 + 8
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	gX = *(*int32)(unsafe.Add(a, uint32(gV)+20))
	m.T0[gX].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, b+256, gW, C, o, f, c)
	a = m.M
	ou = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if ou != 1 {
		ip = 0
		goto V
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if e7 == 0 {
		bF = gU
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = C
	gY = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+296)) = uint8(gY)
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = gY
	dL = b + 272
	ov = m.G0
	y = ov - 32
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aJ
	gZ = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	if uint32(c+1) < uint32(aJ) {
		goto cn
	}
	if uint32(c) <= uint32(gZ) {
		goto co
	}
cn:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = gZ
	g0 = m.G2
	kL = 32
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = base.I64_extend_i32_u(g0+32)<<(uint(kL)%64) | base.I64_extend_i32_u(y+12)
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = base.I64_extend_i32_u(g0+358)<<(uint(kL)%64) | base.I64_extend_i32_u(y+4)
	g1 = m.G1
	Fn217(m, g1+1606, y+16, g1+526604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ip
	goto a
q:
	vW = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = vW
	qY = Fn3171(m, dM, b+312)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = qY
	ip = 2
	goto V
f:
	oN = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if oN&1 == 0 {
		goto cp
	}
	oO = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	dR = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	dS = *(*int32)(unsafe.Add(a, uint32(l2)+184))
	if uint32(dS) < uint32(dR) {
		goto cq
	}
	g9 = dS - dR
cr:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = oO + g9
cp:
	*(*int32)(unsafe.Add(a, uint32(l2)+184)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l2)+180)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 1
	if uint32(aJ) < uint32(c) {
		goto cs
	}
	a9 = bF
	cE = 0
	cF = K
	cG = K
W:
	if uint32(c) < uint32(o) {
		goto ct
	}
	hX = b + 184
	qt = m.G0
	al = qt - 16
	m.G0 = al
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+607)))
	hY = qu + 1
	d5 = hY + a9&134217727
	hZ = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(hZ) <= uint32(d5) {
		goto cu
	}
	qv = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	h0 = *(*int32)(unsafe.Add(a, uint32(qv+d5<<2)))
	if h0 <= -1 {
		goto cv
	}
	h1 = 0
	h2 = h0
cw:
	*(*int32)(unsafe.Add(a, uint32(hX))) = h1
	*(*int32)(unsafe.Add(a, uint32(hX)+4)) = h2
	m.G0 = al + 16
	qz = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if qz&1 == 0 {
		goto cx
	}
	qA = Fn3167(m, o)
	a = m.M
	d8 = qA
X:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d8
	goto a
cy:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if dM == 0 {
		goto cz
	}
	g2 = dM + -1
	ow = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if uint32(g2) < uint32(ow) {
		goto cA
	}
cz:
	ox = *(*int32)(unsafe.Add(a, uint32(b)+276))
	oy = *(*int32)(unsafe.Add(a, uint32(b)+272))
	bD = ox
	dN = oy
	dO = 2
cB:
	dP = dO & 255
	switch dN {
	default:
		bE = dP
	case 1:
		goto cC
	case 2:
		goto cD
	}
Y:
	g6 = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	if uint32(bE) < uint32(g6) {
		goto cE
	}
	oG = m.G1
	oH = m.G0
	g7 = 32
	Z = oH - g7
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = g6
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = bE
	oI = m.G2
	kM = base.I64_extend_i32_u(oI+g7) << 32
	*(*int64)(unsafe.Add(a, uint32(Z)+24)) = kM | base.I64_extend_i32_u(Z+8)
	*(*int64)(unsafe.Add(a, uint32(Z)+16)) = kM | base.I64_extend_i32_u(Z+12)
	oJ = m.G1
	Fn217(m, oJ+1375, Z+16, oG+530440)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
co:
	*(*int32)(unsafe.Add(a, uint32(dL)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(dL)+16)) = aJ
	m.G0 = y + 32
	goto cy
cA:
	oz = *(*int32)(unsafe.Add(a, uint32(b)+280))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(oz+g2))))
	oA = *(*int32)(unsafe.Add(a, uint32(b)+276))
	oB = *(*int32)(unsafe.Add(a, uint32(b)+272))
	vH = *(*int64)(unsafe.Add(a, uint32(l1)+608))
	vI = *(*int64)(unsafe.Add(a, uint32(l1+616)))
	vJ = *(*int64)(unsafe.Add(a, uint32(l1+624)))
	vK = *(*int64)(unsafe.Add(a, uint32(l1+632)))
	if vH|vI|(vJ|vK) == 0 {
		goto cF
	}
	g3 = l1 + 608 + int32(uint32(cs)>>3)&16
	vL = *(*int64)(unsafe.Add(a, uint32(g3)))
	vM = *(*int64)(unsafe.Add(a, uint32(g3+8)))
	m.Env.X__lshrti3(m, b+224, vL, vM, cs&127)
	a = m.M
	vN = *(*int64)(unsafe.Add(a, uint32(b)+224))
	if vN&1 != 0 {
		*(*uint8)(unsafe.Add(a, uint32(b)+308)) = uint8(cs)
		*(*int32)(unsafe.Add(a, uint32(b)+304)) = 4
		goto q
	}
cF:
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(l1+cs)+96)))
	bD = oA
	dN = oB
	dO = oC
	goto cB
cD:
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+89)))
	if oD == 1 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 2
	goto q
cC:
	bE = dP + 6
	goto Y
cG:
	oE = *(*int32)(unsafe.Add(a, uint32(cb)+348))
	if !(uint32(oE) <= uint32(bD)) {
		bE = bD*6 + dP + 12
		goto Y
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	oF = m.G0
	ct = oF - 16
	m.G0 = ct
	g5 = int32(1) << (uint(g4) % 32)
	if !(26 < uint32(g4&31)) {
		m.G0 = ct + 16
		bF = int32(int64(g5) | int64(int32(1073741824)))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(ct)+8)) = base.I64_extend_i32_u(g5)
	dQ = m.G1
	Fn223(m, dQ+475794, 43, ct+8, dQ+530088, dQ+530456)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cE:
	oK = *(*int32)(unsafe.Add(a, uint32(l2)+132))
	g8 = *(*int32)(unsafe.Add(a, uint32(oK+bE<<2)))
	if -1 < g8 {
		bF = g8
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = l1
	Fn3163(m, b+304, b+312, dN, bD, dO)
	a = m.M
	oL = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if oL != -1 {
		goto q
	}
	oM = *(*int32)(unsafe.Add(a, uint32(b)+308))
	bF = oM
	goto f
cq:
	g9 = dR - dS
	goto cr
cs:
	a2 = l1 + 352
	oP = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	ha = l1 + 608
	t = aJ
	aK = bF
	aL = 0
	D = K
	E = K
Z:
	if 134217727 < uint32(aK) {
		goto cH
	}
	if uint32(t) < uint32(c) {
		goto cI
	}
	F = aK
	G = aL
	ai = t
	H = D
	I = E
b:
	hG = ai + 1
	if uint32(c) <= uint32(hG) {
		a9 = F
		cE = G
		cF = H
		cG = I
		goto W
	}
	t = hG
	aK = F
	aL = G
	D = H
	E = I
	goto Z
cJ:
	d4 = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(l0))) = aL
	qs = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	if uint32(g) < uint32(d4) {
		goto cK
	}
	hW = g - d4
cL:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = qs + hW
	goto a
aa:
	vV = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = vV
	qr = Fn3171(m, aN, b+272)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = qr
	goto a
r:
	hV = 0
	if uint32(c) <= uint32(aN) {
		a9 = cD
		cE = hV
		cF = D
		cG = E
		goto W
	}
	t = aN
	aK = cD
	aL = hV
	goto Z
ab:
	hS = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	d3 = d2 & 255
	if uint32(d3) < uint32(hS) {
		goto cM
	}
	qk = m.G1
	ql = m.G0
	hT = 32
	ak = ql - hT
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = hS
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = d3
	qm = m.G2
	kZ = base.I64_extend_i32_u(qm+hT) << 32
	*(*int64)(unsafe.Add(a, uint32(ak)+24)) = kZ | base.I64_extend_i32_u(ak+8)
	*(*int64)(unsafe.Add(a, uint32(ak)+16)) = kZ | base.I64_extend_i32_u(ak+12)
	qn = m.G1
	Fn217(m, qn+1375, ak+16, qk+530440)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(l1+96+cC))))
	d2 = qj
	goto ab
cN:
	hR = ha + int32(uint32(cC)>>3)&16
	vS = *(*int64)(unsafe.Add(a, uint32(hR)))
	vT = *(*int64)(unsafe.Add(a, uint32(hR+8)))
	m.Env.X__lshrti3(m, b+192, vS, vT, cC&127)
	a = m.M
	vU = *(*int64)(unsafe.Add(a, uint32(b)+192))
	if vU&1 == 0 {
		goto ac
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+316)) = uint8(cC)
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 4
	goto aa
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = o
	hO = m.G2
	hP = 32
	kY = 32
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = base.I64_extend_i32_u(hO+hP)<<(uint(kY)%64) | base.I64_extend_i32_u(b+304)
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = base.I64_extend_i32_u(hO+358)<<(uint(kY)%64) | base.I64_extend_i32_u(b+312)
	hQ = m.G1
	qh = m.G0
	aj = qh - hP
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = b + 272
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = hQ + 1606
	qi = 1
	*(*uint16)(unsafe.Add(a, uint32(aj)+28)) = uint16(qi)
	*(*int32)(unsafe.Add(a, uint32(aj)+24)) = hQ + 526604
	*(*int32)(unsafe.Add(a, uint32(aj)+20)) = aj + 12
	Fn2771(m, aj+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cO:
	hM = m.G1
	qe = m.G0
	a8 = qe - 16
	m.G0 = a8
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(a8))) = hM + 208405
	qf = m.G2
	hN = 8
	*(*int64)(unsafe.Add(a, uint32(a8)+8)) = base.I64_extend_i32_u(qf+hN)<<32 | base.I64_extend_i32_u(a8)
	qg = m.G1
	Fn217(m, qg+3861, a8+hN, hM+532592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cP:
	hL = 0
	d0 = 4
	p6 = m.G1
	d1 = p6 + 532576
	p7 = m.G0
	h = p7 - 32
	m.G0 = h
	if uint32(a5) < uint32(hL) {
		goto cQ
	}
	if uint32(a5) < uint32(d0) {
		goto cR
	}
	p8 = m.G2
	kV = base.I64_extend_i32_u(p8+32) << 32
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = a5
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = kV | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = kV | base.I64_extend_i32_u(h+8)
	qd = m.G1
	Fn217(m, qd+1881, h+16, d1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cS:
	if e7 == 0 {
		cD = n
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aN
	if uint32(c+1) < uint32(aN) {
		goto ad
	}
	if uint32(o) < uint32(c) {
		goto ad
	}
	hK = aN + -1
	if uint32(hK) < uint32(o) {
		goto cT
	}
	d2 = 2
	goto ab
cU:
	p1 = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 0
	if p1 != 1 {
		goto cV
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	p2 = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	if uint32(c) < uint32(dZ) {
		goto cW
	}
	hH = c - dZ
cX:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = p2 + hH
	goto a
s:
	if uint32(n) <= 134217727 {
		F = n
		G = aL
		ai = g
		H = D
		I = E
		goto b
	}
	if n&268435456 != 0 {
		goto cY
	}
	if n&134217728 != 0 {
		goto cZ
	}
	if n&1073741824 != 0 {
		goto c0
	}
	if n&536870912 != 0 {
		goto c1
	}
	hu = m.G1
	pr = m.G0
	ae = pr - 32
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = 137
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = hu + 208467
	ps = 1
	*(*uint16)(unsafe.Add(a, uint32(ae)+28)) = uint16(ps)
	*(*int32)(unsafe.Add(a, uint32(ae)+24)) = hu + 532640
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = ae + 12
	Fn2771(m, ae+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if bI <= -1 {
		goto c2
	}
	n = bI
	g = ac
	goto s
ae:
	bH = dT
	bI = cv
	ac = aM
	goto g
c3:
	bH = cw
	bI = cx
	ac = aM + 2
	goto g
c4:
	bH = cv
	bI = cw
	ac = aM + 1
	goto g
c5:
	bH = cx
	bI = cy
	ac = hc
	goto g
cH:
	oY = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if oY != 0 {
		goto c6
	}
	he = m.G1
	oZ = m.G0
	a3 = oZ - 16
	m.G0 = a3
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(a3))) = he + 208436
	o0 = m.G2
	hf = 8
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = base.I64_extend_i32_u(o0+hf)<<32 | base.I64_extend_i32_u(a3)
	o1 = m.G1
	Fn217(m, o1+3861, a3+hf, he+532608)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	hb = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	bG = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	aM = t
	dT = aK
c7:
	cu = C + aM
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(a2+oQ))))
	cv = *(*int32)(unsafe.Add(a, uint32(bG+(dT+oR)<<2)))
	hc = aM + 3
	if uint32(c) <= uint32(hc) {
		goto ae
	}
	if 134217728 <= uint32(cv) {
		goto ae
	}
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(cu+1))))
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(a2+oS))))
	cw = *(*int32)(unsafe.Add(a, uint32(bG+(cv+oT)<<2)))
	if 134217727 < uint32(cw) {
		goto c4
	}
	hd = 2
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(cu+hd))))
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(a2+oU))))
	cx = *(*int32)(unsafe.Add(a, uint32(bG+(cw+oV)<<(uint(hd)%32))))
	if 134217727 < uint32(cx) {
		goto c3
	}
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(cu+3))))
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(a2+oW))))
	cy = *(*int32)(unsafe.Add(a, uint32(bG+(cx+oX)<<2)))
	if 134217727 < uint32(cy) {
		goto c5
	}
	dU = aM + 4
	if uint32(dU) < uint32(c) {
		aM = dU
		dT = cy
		goto c7
	}
	F = cy
	G = aL
	ai = dU
	H = D
	I = E
	goto b
c6:
	*(*int32)(unsafe.Add(a, uint32(l2)+184)) = t
	if uint32(t) < uint32(o) {
		goto c8
	}
	o2 = m.G1
	o3 = m.G0
	hg = 32
	aa = o3 - hg
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = t
	o4 = m.G2
	kN = base.I64_extend_i32_u(o4+hg) << 32
	*(*int64)(unsafe.Add(a, uint32(aa)+24)) = kN | base.I64_extend_i32_u(aa+8)
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = kN | base.I64_extend_i32_u(aa+12)
	o5 = m.G1
	Fn217(m, o5+1375, aa+16, o2+532624)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c8:
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(C+t))))
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(a2+hh))))
	dV = aK&134217727 + o6
	hi = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(hi) <= uint32(dV) {
		goto c9
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	hj = *(*int32)(unsafe.Add(a, uint32(o7+dV<<2)))
	if hj <= -1 {
		goto da
	}
	hk = 0
	hl = hj
db:
	if hk&1 == 0 {
		goto dc
	}
	pa = Fn3167(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = pa
	goto a
c9:
	pb = m.G1
	pc = m.G0
	hm = 32
	ab = pc - hm
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = hi
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = dV
	pd = m.G2
	kO = base.I64_extend_i32_u(pd+hm) << 32
	*(*int64)(unsafe.Add(a, uint32(ab)+24)) = kO | base.I64_extend_i32_u(ab+8)
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = kO | base.I64_extend_i32_u(ab+12)
	pe = m.G1
	Fn217(m, pe+1375, ab+16, pb+528600)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
da:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l1
	Fn3166(m, b+208, b+272, aK, hh<<8)
	a = m.M
	o8 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	o9 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	hk = o9
	hl = o8
	goto db
dc:
	n = hl
	g = t
	goto s
c2:
	pf = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if pf != 1 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+184)) = ac
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(C+ac))))
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(a2+hn))))
	dW = bH + pg
	if uint32(hb) <= uint32(dW) {
		goto de
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bG+dW<<2)))
	if ho <= -1 {
		goto df
	}
	hp = 0
	hq = ho
dg:
	if hp != 1 {
		n = hq
		g = ac
		goto s
	}
	pj = Fn3167(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = pj
	goto a
de:
	pn = m.G1
	po = m.G0
	ht = 32
	ad = po - ht
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = hb
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = dW
	pp = m.G2
	kP = base.I64_extend_i32_u(pp+ht) << 32
	*(*int64)(unsafe.Add(a, uint32(ad)+24)) = kP | base.I64_extend_i32_u(ad+8)
	*(*int64)(unsafe.Add(a, uint32(ad)+16)) = kP | base.I64_extend_i32_u(ad+12)
	pq = m.G1
	Fn217(m, pq+1375, ad+16, pn+528600)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dd:
	hr = m.G1
	pk = m.G0
	a4 = pk - 16
	m.G0 = a4
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(a4))) = hr + 208436
	pl = m.G2
	hs = 8
	*(*int64)(unsafe.Add(a, uint32(a4)+8)) = base.I64_extend_i32_u(pl+hs)<<32 | base.I64_extend_i32_u(a4)
	pm = m.G1
	Fn217(m, pm+3861, a4+hs, hr+532608)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
df:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l1
	Fn3166(m, b+216, b+272, bH, hn<<8)
	a = m.M
	ph = *(*int32)(unsafe.Add(a, uint32(b)+220))
	pi = *(*int32)(unsafe.Add(a, uint32(b)+216))
	hp = pi
	hq = ph
	goto dg
dh:
	m.T0[gX].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, b+256, gW, C, o, g, c)
	a = m.M
	p0 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if p0 != 1 {
		goto cU
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if uint32(g) < uint32(aN) {
		goto cS
	}
	F = n
	G = 0
	ai = g
	H = D
	I = E
	goto b
c0:
	pW = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 0
	if pW&1 != 0 {
		goto cJ
	}
	hE = m.G1
	pX = m.G0
	a6 = pX - 16
	m.G0 = a6
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(a6))) = hE + 208405
	pY = m.G2
	hF = 8
	*(*int64)(unsafe.Add(a, uint32(a6)+8)) = base.I64_extend_i32_u(pY+hF)<<32 | base.I64_extend_i32_u(a6)
	pZ = m.G1
	Fn217(m, pZ+3861, a6+hF, hE+532592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	pO = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 0
	if pO != 1 {
		goto cO
	}
	pP = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	dY = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	if uint32(g) < uint32(dY) {
		goto di
	}
	hC = g - dY
dj:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = pP + hC
	if uint32(o) <= uint32(g) {
		goto dk
	}
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(C+g))))
	pR = Fn3169(m, pQ, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = pR
	goto a
cZ:
	cz = 1
	hv = 0
	pt = *(*int32)(unsafe.Add(a, uint32(cb)+348))
	if pt != cz {
		goto dl
	}
	F = n
	G = cz
	ai = g
	H = hv
	I = g
	goto b
cY:
	if aL == 0 {
		goto dh
	}
	F = n
	G = 1
	ai = g
	H = D
	I = E
	goto b
dl:
	dX = int32(uint32(n&134217727) >> (uint(oP&31) % 32))
	hw = *(*int32)(unsafe.Add(a, uint32(l2)+148))
	if uint32(hw) <= uint32(dX) {
		goto dm
	}
	pu = *(*int32)(unsafe.Add(a, uint32(l2)+144))
	hx = pu + dX<<3
	p = *(*int32)(unsafe.Add(a, uint32(hx)+4))
	if p == 0 {
		goto dn
	}
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	pv = int32(*(*uint8)(unsafe.Add(a, uint32(hy)+8)))
	if pv&2 != 0 {
		goto do
	}
	F = n
	G = cz
	ai = g
	H = hv
	I = g
	goto b
dm:
	pK = m.G1
	pL = m.G0
	hB = 32
	ag = pL - hB
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = hw
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = dX
	pM = m.G2
	kT = base.I64_extend_i32_u(pM+hB) << 32
	*(*int64)(unsafe.Add(a, uint32(ag)+24)) = kT | base.I64_extend_i32_u(ag+8)
	*(*int64)(unsafe.Add(a, uint32(ag)+16)) = kT | base.I64_extend_i32_u(ag+12)
	pN = m.G1
	Fn217(m, pN+1375, ag+16, pK+528616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
do:
	if uint32(p) < 13 {
		goto dp
	}
	a5 = p + -13
	if uint32(a5) <= 3 {
		goto cP
	}
	pA = *(*int32)(unsafe.Add(a, uint32(hy)+21))
	F = n
	G = cz
	ai = g
	H = pA
	I = g
	goto b
dn:
	hz = 0
	pw = m.G1
	px = m.G0
	hA = 32
	af = px - hA
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = hz
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = hz
	py = m.G2
	kQ = base.I64_extend_i32_u(py+hA) << 32
	*(*int64)(unsafe.Add(a, uint32(af)+24)) = kQ | base.I64_extend_i32_u(af+8)
	*(*int64)(unsafe.Add(a, uint32(af)+16)) = kQ | base.I64_extend_i32_u(af+12)
	pz = m.G1
	Fn217(m, pz+1375, af+16, pw+527196)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dp:
	cA = 13
	pB = m.G1
	cB = pB + 530840
	pC = m.G0
	d = pC - 32
	m.G0 = d
	if uint32(p) < uint32(cA) {
		goto dq
	}
	if uint32(p) < uint32(p) {
		goto dr
	}
	pD = m.G2
	c7 = base.I64_extend_i32_u(pD+32) << 32
	if uint32(cA) <= uint32(p) {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cA
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = c7 | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = c7 | base.I64_extend_i32_u(d+8)
	pE = m.G1
	Fn217(m, pE+1206, d+16, cB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ds:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = c7 | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = c7 | base.I64_extend_i32_u(d+8)
	pJ = m.G1
	Fn217(m, pJ+1881, d+16, cB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dr:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	pH = m.G2
	kS = base.I64_extend_i32_u(pH+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = kS | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = kS | base.I64_extend_i32_u(d+8)
	pI = m.G1
	Fn217(m, pI+1881, d+16, cB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dq:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cA
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	pF = m.G2
	kR = base.I64_extend_i32_u(pF+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = kR | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = kR | base.I64_extend_i32_u(d+8)
	pG = m.G1
	Fn217(m, pG+1824, d+16, cB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
di:
	hC = dY - g
	goto dj
dk:
	pS = m.G1
	pT = m.G0
	hD = 32
	ah = pT - hD
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = g
	pU = m.G2
	kU = base.I64_extend_i32_u(pU+hD) << 32
	*(*int64)(unsafe.Add(a, uint32(ah)+24)) = kU | base.I64_extend_i32_u(ah+8)
	*(*int64)(unsafe.Add(a, uint32(ah)+16)) = kU | base.I64_extend_i32_u(ah+12)
	pV = m.G1
	Fn217(m, pV+1375, ah+16, pS+532656)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cV:
	hI = m.G1
	p3 = m.G0
	a7 = p3 - 16
	m.G0 = a7
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(a7))) = hI + 208405
	p4 = m.G2
	hJ = 8
	*(*int64)(unsafe.Add(a, uint32(a7)+8)) = base.I64_extend_i32_u(p4+hJ)<<32 | base.I64_extend_i32_u(a7)
	p5 = m.G1
	Fn217(m, p5+3861, a7+hJ, hI+532592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cW:
	hH = dZ - c
	goto cX
cT:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(C+hK))))
	vO = *(*int64)(unsafe.Add(a, uint32(ha)))
	vP = *(*int64)(unsafe.Add(a, uint32(l1+616)))
	vQ = *(*int64)(unsafe.Add(a, uint32(l1+624)))
	vR = *(*int64)(unsafe.Add(a, uint32(l1+632)))
	if base.B2i32(vO|vP|(vQ|vR) == 0) == 0 {
		goto cN
	}
	goto ac
cR:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = a5
	qb = m.G2
	kX = base.I64_extend_i32_u(qb+32) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = kX | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = kX | base.I64_extend_i32_u(h+8)
	qc = m.G1
	Fn217(m, qc+1881, h+16, d1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cQ:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = hL
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = a5
	p9 = m.G2
	kW = base.I64_extend_i32_u(p9+32) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = kW | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = kW | base.I64_extend_i32_u(h+8)
	qa = m.G1
	Fn217(m, qa+1824, h+16, d1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	qo = *(*int32)(unsafe.Add(a, uint32(l2)+132))
	hU = *(*int32)(unsafe.Add(a, uint32(qo+d3<<2)))
	if -1 < hU {
		cD = hU
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l1
	Fn3163(m, b+312, b+272, 0, cr, d2)
	a = m.M
	qp = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if qp != -1 {
		goto aa
	}
	qq = *(*int32)(unsafe.Add(a, uint32(b)+316))
	cD = qq
	goto r
cK:
	hW = d4 - g
	goto cL
t:
	qT = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 0
	if qT != 1 {
		goto dt
	}
	ee = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ed
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ec
	*(*int32)(unsafe.Add(a, uint32(l0))) = eb
	qU = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	if uint32(c) < uint32(ee) {
		goto du
	}
	im = c - ee
dv:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = qU + im
	goto a
af:
	ie = 1
	qK = *(*int32)(unsafe.Add(a, uint32(cb+348)))
	qL = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	qM = *(*int32)(unsafe.Add(a, uint32(l2)+144))
	ig = *(*int32)(unsafe.Add(a, uint32(l2)+148))
	if qK == ie {
		goto dw
	}
	d9 = int32(uint32(ic&134217727) >> (uint(qL) % 32))
	if uint32(ig) <= uint32(d9) {
		goto dx
	}
	ih = qM + d9<<3
	bJ = *(*int32)(unsafe.Add(a, uint32(ih)+4))
	if bJ == 0 {
		goto dy
	}
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	qN = int32(*(*uint8)(unsafe.Add(a, uint32(ii+8))))
	if qN&2 != 0 {
		goto dz
	}
dw:
	il = 0
dA:
	eb = ie
	ec = il
	ed = id
	goto t
cx:
	ib = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if ib&134217728 == 0 {
		eb = cE
		ec = cF
		ed = cG
		goto t
	}
	ic = ib
	id = o
	goto af
ct:
	h3 = b + 176
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(C+c))))
	qB = m.G0
	am = qB - 16
	m.G0 = am
	h5 = h4 & 255
	qC = int32(*(*uint8)(unsafe.Add(a, uint32(l1+h5)+352)))
	d6 = a9&134217727 + qC
	h6 = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(h6) <= uint32(d6) {
		goto dB
	}
	qD = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	h7 = *(*int32)(unsafe.Add(a, uint32(qD+d6<<2)))
	if h7 <= -1 {
		goto dC
	}
	h9 = 0
	ia = h7
dD:
	*(*int32)(unsafe.Add(a, uint32(h3))) = h9
	*(*int32)(unsafe.Add(a, uint32(h3)+4)) = ia
	m.G0 = am + 16
	qH = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if qH&1 != 0 {
		goto dE
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if d7&134217728 == 0 {
		goto dF
	}
	ic = d7
	id = c
	goto af
cu:
	qy = m.G1
	Fn234(m, d5, hZ, qy+528632)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = l1
	Fn3166(m, al, al+8, a9, hY<<16|1)
	a = m.M
	qw = *(*int32)(unsafe.Add(a, uint32(al)+4))
	qx = *(*int32)(unsafe.Add(a, uint32(al)))
	h1 = qx
	h2 = qw
	goto cw
dB:
	qG = m.G1
	Fn234(m, d6, h6, qG+528600)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dC:
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = l1
	h8 = 8
	Fn3166(m, am, am+h8, a9, h5<<(uint(h8)%32))
	a = m.M
	qE = *(*int32)(unsafe.Add(a, uint32(am)+4))
	qF = *(*int32)(unsafe.Add(a, uint32(am)))
	h9 = qF
	ia = qE
	goto dD
dE:
	qJ = Fn3167(m, c)
	a = m.M
	d8 = qJ
	goto X
dF:
	if d7&536870912 == 0 {
		eb = cE
		ec = cF
		ed = cG
		goto t
	}
	qI = Fn3169(m, h4, c)
	a = m.M
	d8 = qI
	goto X
dG:
	qS = m.G1
	Fn241(m, 0, 4, ik, qS+532576)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dx:
	qR = m.G1
	Fn234(m, d9, ig, qR+528616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dz:
	ea = 13
	if uint32(bJ) < uint32(ea) {
		goto dH
	}
	ik = bJ - ea
	if uint32(ik) <= 3 {
		goto dG
	}
	qP = *(*int32)(unsafe.Add(a, uint32(ii+21)))
	il = qP
	goto dA
dy:
	ij = 0
	qO = m.G1
	Fn234(m, ij, ij, qO+527196)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dH:
	qQ = m.G1
	Fn241(m, ea, bJ, bJ, qQ+530840)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dt:
	in = m.G1
	qV = m.G0
	ba = qV - 16
	m.G0 = ba
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(ba))) = in + 208405
	qW = m.G2
	io = 8
	*(*int64)(unsafe.Add(a, uint32(ba)+8)) = base.I64_extend_i32_u(qW+io)<<32 | base.I64_extend_i32_u(ba)
	qX = m.G1
	Fn217(m, qX+3861, ba+io, in+532592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
du:
	im = ee - c
	goto dv
u:
	rb = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if rb != 1 {
		goto dI
	}
	rc = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	ei = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	ej = *(*int32)(unsafe.Add(a, uint32(l2)+184))
	if uint32(ej) < uint32(ei) {
		goto dJ
	}
	iw = ej - ei
dK:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = rc + iw
dI:
	*(*int32)(unsafe.Add(a, uint32(l2)+184)) = f
	*(*int32)(unsafe.Add(a, uint32(l2)+180)) = f
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 1
	if uint32(f) < uint32(c) {
		goto dL
	}
	rd = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	bR = cI
	bS = rd
dM:
	if uint32(c) < uint32(bS) {
		goto dN
	}
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+607)))
	eu = sl + 1
	ev = eu + bR&134217727
	i8 = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(i8) <= uint32(ev) {
		goto dO
	}
	sm = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	i9 = *(*int32)(unsafe.Add(a, uint32(sm+ev<<2)))
	if i9 <= -1 {
		goto dP
	}
	ew = i9
	ja = 0
dQ:
	if ja&1 == 0 {
		goto dR
	}
	sp = Fn3167(m, bS)
	a = m.M
	eB = sp
ag:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eB
	goto a
aF:
	q1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+89)))
	if q1 == 1 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 2
	goto l
aE:
	bL = eg + 6
	goto D
dS:
	q2 = *(*int32)(unsafe.Add(a, uint32(da)+348))
	if !(uint32(q2) <= uint32(bK)) {
		bL = bK*6 + eg + 12
		goto D
	}
	ir = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	q3 = m.G0
	cH = q3 - 16
	m.G0 = cH
	is = int32(1) << (uint(ir) % 32)
	if !(26 < uint32(ir&31)) {
		m.G0 = cH + 16
		cI = int32(int64(is) | int64(int32(1073741824)))
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(cH)+8)) = base.I64_extend_i32_u(is)
	eh = m.G1
	Fn223(m, eh+475794, 43, cH+8, eh+530088, eh+530456)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	q8 = *(*int32)(unsafe.Add(a, uint32(l2)+132))
	iv = *(*int32)(unsafe.Add(a, uint32(q8+bL<<2)))
	if -1 < iv {
		cI = iv
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l1
	Fn3163(m, b+256, b+272, br, bK, ef)
	a = m.M
	q9 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if q9 != -1 {
		goto l
	}
	ra = *(*int32)(unsafe.Add(a, uint32(b)+260))
	cI = ra
	goto u
dJ:
	iw = ei - ej
	goto dK
dL:
	bb = l1 + 352
	bM = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	z = f
	bc = cI
dT:
	if 134217727 < uint32(bc) {
		goto dU
	}
	if uint32(c) <= uint32(z) {
		et = z
		cQ = bc
		goto ah
	}
	ix = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	bN = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	aO = z
	ek = bc
dV:
	cK = cJ + aO
	re = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(bb+re))))
	cL = *(*int32)(unsafe.Add(a, uint32(bN+(ek+rf)<<2)))
	iy = aO + 3
	if uint32(c) <= uint32(iy) {
		goto ai
	}
	if 134217728 <= uint32(cL) {
		goto ai
	}
	rg = int32(*(*uint8)(unsafe.Add(a, uint32(cK+1))))
	rh = int32(*(*uint8)(unsafe.Add(a, uint32(bb+rg))))
	cM = *(*int32)(unsafe.Add(a, uint32(bN+(cL+rh)<<2)))
	if 134217727 < uint32(cM) {
		goto dW
	}
	iz = 2
	ri = int32(*(*uint8)(unsafe.Add(a, uint32(cK+iz))))
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(bb+ri))))
	cN = *(*int32)(unsafe.Add(a, uint32(bN+(cM+rj)<<(uint(iz)%32))))
	if 134217727 < uint32(cN) {
		goto dX
	}
	rk = int32(*(*uint8)(unsafe.Add(a, uint32(cK+3))))
	rl = int32(*(*uint8)(unsafe.Add(a, uint32(bb+rk))))
	cO = *(*int32)(unsafe.Add(a, uint32(bN+(cN+rl)<<2)))
	if 134217727 < uint32(cO) {
		goto dY
	}
	el = aO + 4
	if uint32(el) < uint32(c) {
		aO = el
		ek = cO
		goto dV
	}
	et = el
	cQ = cO
ah:
	i7 = et + 1
	if uint32(i7) < uint32(c) {
		z = i7
		bc = cQ
		goto dT
	}
	bR = cQ
	bS = bM
	goto dM
v:
	if uint32(J) < 134217728 {
		goto aj
	}
	if J&268435456 != 0 {
		goto aj
	}
	if J&134217728 != 0 {
		goto dZ
	}
	if J&1073741824 != 0 {
		goto d0
	}
	if J&536870912 == 0 {
		goto d1
	}
	rP = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 0
	if rP != 1 {
		goto d2
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	eo = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	if uint32(k) < uint32(eo) {
		goto d3
	}
	iQ = k - eo
d4:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = rQ + iQ
	if uint32(bM) <= uint32(k) {
		goto d5
	}
	rR = int32(*(*uint8)(unsafe.Add(a, uint32(cJ+k))))
	rS = Fn3169(m, rR, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = rS
	goto a
h:
	if -1 < bP {
		J = bP
		k = aq
		goto v
	}
	rD = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if rD == 0 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+184)) = aq
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(cJ+aq))))
	rE = int32(*(*uint8)(unsafe.Add(a, uint32(bb+iJ))))
	en = bO + rE
	if uint32(ix) <= uint32(en) {
		goto d7
	}
	iK = *(*int32)(unsafe.Add(a, uint32(bN+en<<2)))
	if iK <= -1 {
		goto d8
	}
	iL = 0
	iM = iK
d9:
	if iL != 1 {
		J = iM
		k = aq
		goto v
	}
	rH = Fn3167(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = rH
	goto a
ai:
	bO = ek
	bP = cL
	aq = aO
	goto h
dX:
	bO = cM
	bP = cN
	aq = aO + 2
	goto h
dW:
	bO = cL
	bP = cM
	aq = aO + 1
	goto h
dY:
	bO = cN
	bP = cO
	aq = iy
	goto h
dU:
	rm = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if rm != 0 {
		goto ea
	}
	iA = m.G1
	rn = m.G0
	bd = rn - 16
	m.G0 = bd
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(bd))) = iA + 208436
	ro = m.G2
	iB = 8
	*(*int64)(unsafe.Add(a, uint32(bd)+8)) = base.I64_extend_i32_u(ro+iB)<<32 | base.I64_extend_i32_u(bd)
	rp = m.G1
	Fn217(m, rp+3861, bd+iB, iA+532608)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ea:
	*(*int32)(unsafe.Add(a, uint32(l2)+184)) = z
	if uint32(z) < uint32(bM) {
		goto eb
	}
	rq = m.G1
	rr = m.G0
	iC = 32
	ao = rr - iC
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bM
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = z
	rs = m.G2
	k1 = base.I64_extend_i32_u(rs+iC) << 32
	*(*int64)(unsafe.Add(a, uint32(ao)+24)) = k1 | base.I64_extend_i32_u(ao+8)
	*(*int64)(unsafe.Add(a, uint32(ao)+16)) = k1 | base.I64_extend_i32_u(ao+12)
	rt = m.G1
	Fn217(m, rt+1375, ao+16, rq+532624)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eb:
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(cJ+z))))
	ru = int32(*(*uint8)(unsafe.Add(a, uint32(bb+iD))))
	em = bc&134217727 + ru
	iE = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(iE) <= uint32(em) {
		goto ec
	}
	rv = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	iF = *(*int32)(unsafe.Add(a, uint32(rv+em<<2)))
	if iF <= -1 {
		goto ed
	}
	iG = 0
	iH = iF
ee:
	if iG&1 != 0 {
		goto ef
	}
	J = iH
	k = z
	goto v
eg:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ec:
	rz = m.G1
	rA = m.G0
	iI = 32
	ap = rA - iI
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = iE
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = em
	rB = m.G2
	k2 = base.I64_extend_i32_u(rB+iI) << 32
	*(*int64)(unsafe.Add(a, uint32(ap)+24)) = k2 | base.I64_extend_i32_u(ap+8)
	*(*int64)(unsafe.Add(a, uint32(ap)+16)) = k2 | base.I64_extend_i32_u(ap+12)
	rC = m.G1
	Fn217(m, rC+1375, ap+16, rz+528600)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l1
	Fn3166(m, b+16, b+272, bc, iD<<8)
	a = m.M
	rw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	rx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	iG = rx
	iH = rw
	goto ee
ef:
	cP = m.Env.Malloc(m, int32(12))
	a = m.M
	if cP == 0 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = z
	ry = 1
	*(*uint8)(unsafe.Add(a, uint32(cP))) = uint8(ry)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cP
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto a
d7:
	rL = m.G1
	rM = m.G0
	iP = 32
	ar = rM - iP
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = ix
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = en
	rN = m.G2
	k3 = base.I64_extend_i32_u(rN+iP) << 32
	*(*int64)(unsafe.Add(a, uint32(ar)+24)) = k3 | base.I64_extend_i32_u(ar+8)
	*(*int64)(unsafe.Add(a, uint32(ar)+16)) = k3 | base.I64_extend_i32_u(ar+12)
	rO = m.G1
	Fn217(m, rO+1375, ar+16, rL+528600)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d6:
	iN = m.G1
	rI = m.G0
	be = rI - 16
	m.G0 = be
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(be))) = iN + 208436
	rJ = m.G2
	iO = 8
	*(*int64)(unsafe.Add(a, uint32(be)+8)) = base.I64_extend_i32_u(rJ+iO)<<32 | base.I64_extend_i32_u(be)
	rK = m.G1
	Fn217(m, rK+3861, be+iO, iN+532608)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l1
	Fn3166(m, b+24, b+272, bO, iJ<<8)
	a = m.M
	rF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	rG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	iL = rG
	iM = rF
	goto d9
aj:
	et = k
	cQ = J
	goto ah
eh:
	es = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	sk = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	if uint32(k) < uint32(es) {
		goto ei
	}
	i6 = k - es
ej:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = sk + i6
	goto a
ek:
	er = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = iZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	sj = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	if uint32(k) < uint32(er) {
		goto el
	}
	i5 = k - er
em:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = sj + i5
	goto a
d2:
	i3 = m.G1
	sg = m.G0
	bh = sg - 16
	m.G0 = bh
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(bh))) = i3 + 208405
	sh = m.G2
	i4 = 8
	*(*int64)(unsafe.Add(a, uint32(bh)+8)) = base.I64_extend_i32_u(sh+i4)<<32 | base.I64_extend_i32_u(bh)
	si = m.G1
	Fn217(m, si+3861, bh+i4, i3+532592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d1:
	i2 = m.G1
	se = m.G0
	at = se - 32
	m.G0 = at
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = 137
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = i2 + 208467
	sf = 1
	*(*uint16)(unsafe.Add(a, uint32(at)+28)) = uint16(sf)
	*(*int32)(unsafe.Add(a, uint32(at)+24)) = i2 + 532640
	*(*int32)(unsafe.Add(a, uint32(at)+20)) = at + 12
	Fn2771(m, at+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dZ:
	r1 = *(*int32)(unsafe.Add(a, uint32(da+348)))
	r2 = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	r3 = *(*int32)(unsafe.Add(a, uint32(l2)+144))
	iU = *(*int32)(unsafe.Add(a, uint32(l2)+148))
	if r1 == 1 {
		goto en
	}
	ep = int32(uint32(J&134217727) >> (uint(r2) % 32))
	if uint32(iU) <= uint32(ep) {
		goto eo
	}
	iV = r3 + ep<<3
	bQ = *(*int32)(unsafe.Add(a, uint32(iV)+4))
	if bQ == 0 {
		goto ep
	}
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(iW+8))))
	if r4&2 != 0 {
		goto eq
	}
en:
	iZ = 0
er:
	sa = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 0
	if sa&1 != 0 {
		goto ek
	}
	i0 = m.G1
	sb = m.G0
	bg = sb - 16
	m.G0 = bg
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(bg))) = i0 + 208405
	sc = m.G2
	i1 = 8
	*(*int64)(unsafe.Add(a, uint32(bg)+8)) = base.I64_extend_i32_u(sc+i1)<<32 | base.I64_extend_i32_u(bg)
	sd = m.G1
	Fn217(m, sd+3861, bg+i1, i0+532592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d0:
	rX = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 0
	if rX&1 != 0 {
		goto eh
	}
	iS = m.G1
	rY = m.G0
	bf = rY - 16
	m.G0 = bf
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(bf))) = iS + 208405
	rZ = m.G2
	iT = 8
	*(*int64)(unsafe.Add(a, uint32(bf)+8)) = base.I64_extend_i32_u(rZ+iT)<<32 | base.I64_extend_i32_u(bf)
	r0 = m.G1
	Fn217(m, r0+3861, bf+iT, iS+532592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d3:
	iQ = eo - k
	goto d4
d5:
	rT = m.G1
	rU = m.G0
	iR = 32
	as = rU - iR
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = bM
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = k
	rV = m.G2
	k4 = base.I64_extend_i32_u(rV+iR) << 32
	*(*int64)(unsafe.Add(a, uint32(as)+24)) = k4 | base.I64_extend_i32_u(as+8)
	*(*int64)(unsafe.Add(a, uint32(as)+16)) = k4 | base.I64_extend_i32_u(as+12)
	rW = m.G1
	Fn217(m, rW+1375, as+16, rT+532656)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
es:
	r9 = m.G1
	Fn241(m, 0, 4, iY, r9+532576)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eo:
	r8 = m.G1
	Fn234(m, ep, iU, r8+528616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eq:
	eq = 13
	if uint32(bQ) < uint32(eq) {
		goto et
	}
	iY = bQ - eq
	if uint32(iY) <= 3 {
		goto es
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(iW+21)))
	iZ = r6
	goto er
ep:
	iX = 0
	r5 = m.G1
	Fn234(m, iX, iX, r5+527196)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
et:
	r7 = m.G1
	Fn241(m, eq, bQ, bQ, r7+530840)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
el:
	i5 = er - k
	goto em
ei:
	i6 = es - k
	goto ej
ak:
	sO = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 0
	if sO != 1 {
		goto eu
	}
	eA = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = jt
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = jr
	*(*int32)(unsafe.Add(a, uint32(l0))) = js
	sP = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	if uint32(c) < uint32(eA) {
		goto ev
	}
	ju = c - eA
ew:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = sP + ju
	goto a
al:
	jr = jp
	js = 0
	jt = jq
	goto ak
ex:
	sK = m.G1
	sL = m.G0
	jo = 32
	av = sL - jo
	m.G0 = av
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = jb
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = ex
	sM = m.G2
	k6 = base.I64_extend_i32_u(sM+jo) << 32
	*(*int64)(unsafe.Add(a, uint32(av)+24)) = k6 | base.I64_extend_i32_u(av+8)
	*(*int64)(unsafe.Add(a, uint32(av)+16)) = k6 | base.I64_extend_i32_u(av+12)
	sN = m.G1
	Fn217(m, sN+1375, av+16, sK+528600)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dO:
	sG = m.G1
	sH = m.G0
	jn = 32
	au = sH - jn
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = i8
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = ev
	sI = m.G2
	k5 = base.I64_extend_i32_u(sI+jn) << 32
	*(*int64)(unsafe.Add(a, uint32(au)+24)) = k5 | base.I64_extend_i32_u(au+8)
	*(*int64)(unsafe.Add(a, uint32(au)+16)) = k5 | base.I64_extend_i32_u(au+12)
	sJ = m.G1
	Fn217(m, sJ+1375, au+16, sG+528632)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	jg = 1
	sx = *(*int32)(unsafe.Add(a, uint32(da+348)))
	sy = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	sz = *(*int32)(unsafe.Add(a, uint32(l2)+144))
	jh = *(*int32)(unsafe.Add(a, uint32(l2)+148))
	if sx == jg {
		goto ey
	}
	ey = int32(uint32(je&134217727) >> (uint(sy) % 32))
	if uint32(jh) <= uint32(ey) {
		goto ez
	}
	ji = sz + ey<<3
	bT = *(*int32)(unsafe.Add(a, uint32(ji)+4))
	if bT == 0 {
		goto eA
	}
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	sA = int32(*(*uint8)(unsafe.Add(a, uint32(jj+8))))
	if sA&2 != 0 {
		goto eB
	}
ey:
	jm = 0
eC:
	jr = jm
	js = jg
	jt = jf
	goto ak
eD:
	if cS&134217728 != 0 {
		je = cS
		jf = c
		goto am
	}
	if cS&536870912 == 0 {
		jp = cR
		jq = c
		goto al
	}
	sw = Fn3169(m, cR, c)
	a = m.M
	eB = sw
	goto ag
dR:
	if ew&134217728 != 0 {
		je = ew
		jf = bS
		goto am
	}
	jp = eu
	jq = bS
	goto al
dN:
	sq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(sq+c))))
	sr = int32(*(*uint8)(unsafe.Add(a, uint32(l1+cR)+352)))
	ex = bR&134217727 + sr
	jb = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(jb) <= uint32(ex) {
		goto ex
	}
	ss = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	jc = *(*int32)(unsafe.Add(a, uint32(ss+ex<<2)))
	if jc <= -1 {
		goto eE
	}
	cS = jc
	jd = 0
eF:
	if jd&1 == 0 {
		goto eD
	}
	sv = Fn3167(m, c)
	a = m.M
	eB = sv
	goto ag
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l1
	Fn3166(m, b+8, b+272, bR, eu<<16|1)
	a = m.M
	sn = *(*int32)(unsafe.Add(a, uint32(b)+12))
	so = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ew = sn
	ja = so
	goto dQ
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l1
	Fn3166(m, b, b+272, bR, cR<<8)
	a = m.M
	st = *(*int32)(unsafe.Add(a, uint32(b)+4))
	su = *(*int32)(unsafe.Add(a, uint32(b)))
	cS = st
	jd = su
	goto eF
eG:
	sF = m.G1
	Fn241(m, 0, 4, jl, sF+532576)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ez:
	sE = m.G1
	Fn234(m, ey, jh, sE+528616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eB:
	ez = 13
	if uint32(bT) < uint32(ez) {
		goto eH
	}
	jl = bT - ez
	if uint32(jl) <= 3 {
		goto eG
	}
	sC = *(*int32)(unsafe.Add(a, uint32(jj+21)))
	jm = sC
	goto eC
eA:
	jk = 0
	sB = m.G1
	Fn234(m, jk, jk, sB+527196)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eH:
	sD = m.G1
	Fn241(m, ez, bT, bT, sD+530840)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eu:
	jv = m.G1
	sQ = m.G0
	bi = sQ - 16
	m.G0 = bi
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(bi))) = jv + 208405
	sR = m.G2
	jw = 8
	*(*int64)(unsafe.Add(a, uint32(bi)+8)) = base.I64_extend_i32_u(sR+jw)<<32 | base.I64_extend_i32_u(bi)
	sS = m.G1
	Fn217(m, sS+3861, bi+jw, jv+532592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ev:
	ju = eA - c
	goto ew
w:
	s5 = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if s5 != 1 {
		goto eI
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	eF = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	eG = *(*int32)(unsafe.Add(a, uint32(l2)+184))
	if uint32(eG) < uint32(eF) {
		goto eJ
	}
	jD = eG - eF
eK:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = s6 + jD
eI:
	*(*int32)(unsafe.Add(a, uint32(l2)+184)) = f
	*(*int32)(unsafe.Add(a, uint32(l2)+180)) = f
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 1
	if uint32(f) < uint32(c) {
		goto eL
	}
	s7 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	b7 = cU
	eR = K
	eS = K
	c5 = s7
	eT = 0
eM:
	if uint32(c) < uint32(c5) {
		goto eN
	}
	uv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+607)))
	kh = uv + 1
	eU = kh + b7&134217727
	ki = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(ki) <= uint32(eU) {
		goto eO
	}
	uw = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	kj = *(*int32)(unsafe.Add(a, uint32(uw+eU<<2)))
	if kj <= -1 {
		goto eP
	}
	eV = kj
	kk = 0
eQ:
	if kk&1 == 0 {
		goto eR
	}
	uz = Fn3167(m, c5)
	a = m.M
	e4 = uz
an:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e4
	goto a
aB:
	sV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+89)))
	if sV == 1 {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 2
	goto k
aA:
	bV = eD + 6
	goto A
eS:
	sW = *(*int32)(unsafe.Add(a, uint32(c9)+348))
	if !(uint32(sW) <= uint32(bU)) {
		bV = bU*6 + eD + 12
		goto A
	}
	jy = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	sX = m.G0
	cT = sX - 16
	m.G0 = cT
	jz = int32(1) << (uint(jy) % 32)
	if !(26 < uint32(jy&31)) {
		m.G0 = cT + 16
		cU = int32(int64(jz) | int64(int32(1073741824)))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(cT)+8)) = base.I64_extend_i32_u(jz)
	eE = m.G1
	Fn223(m, eE+475794, 43, cT+8, eE+530088, eE+530456)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	s2 = *(*int32)(unsafe.Add(a, uint32(l2)+132))
	jC = *(*int32)(unsafe.Add(a, uint32(s2+bV<<2)))
	if -1 < jC {
		cU = jC
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l1
	Fn3163(m, b+256, b+272, br, bU, eC)
	a = m.M
	s3 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if s3 != -1 {
		goto k
	}
	s4 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	cU = s4
	goto w
eJ:
	jD = eF - eG
	goto eK
eL:
	bj = l1 + 352
	s8 = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	bW = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	A = f
	bk = cU
	bX = K
	bY = K
	bZ = 0
eT:
	if 134217727 < uint32(bk) {
		goto eU
	}
	if uint32(c) <= uint32(A) {
		ke = A
		kf = bk
		goto ao
	}
	jE = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	aP = A
	eH = bk
eV:
	cW = cV + aP
	s9 = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	ta = int32(*(*uint8)(unsafe.Add(a, uint32(bj+s9))))
	cX = *(*int32)(unsafe.Add(a, uint32(b0+(eH+ta)<<2)))
	jF = aP + 3
	if uint32(c) <= uint32(jF) {
		goto ap
	}
	if 134217728 <= uint32(cX) {
		goto ap
	}
	tb = int32(*(*uint8)(unsafe.Add(a, uint32(cW+1))))
	tc = int32(*(*uint8)(unsafe.Add(a, uint32(bj+tb))))
	cY = *(*int32)(unsafe.Add(a, uint32(b0+(cX+tc)<<2)))
	if 134217727 < uint32(cY) {
		goto eW
	}
	jG = 2
	td = int32(*(*uint8)(unsafe.Add(a, uint32(cW+jG))))
	te = int32(*(*uint8)(unsafe.Add(a, uint32(bj+td))))
	cZ = *(*int32)(unsafe.Add(a, uint32(b0+(cY+te)<<(uint(jG)%32))))
	if 134217727 < uint32(cZ) {
		goto eX
	}
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(cW+3))))
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(bj+tf))))
	c0 = *(*int32)(unsafe.Add(a, uint32(b0+(cZ+tg)<<2)))
	if 134217727 < uint32(c0) {
		goto eY
	}
	eI = aP + 4
	if uint32(c) <= uint32(eI) {
		ke = eI
		kf = c0
		goto ao
	}
	aP = eI
	eH = c0
	goto eV
eZ:
	b7 = b3
	eR = b4
	eS = b5
	c5 = bW
	eT = b6
	goto eM
i:
	kg = c4 + 1
	if uint32(kg) < uint32(c) {
		A = kg
		bk = b3
		bX = b4
		bY = b5
		bZ = b6
		goto eT
	}
	goto eZ
ao:
	b3 = kf
	b4 = bX
	b5 = bY
	b6 = bZ
	c4 = ke
	goto i
x:
	if 134217728 <= uint32(u) {
		goto e0
	}
	b3 = u
	b4 = bX
	b5 = bY
	b6 = bZ
	c4 = l
	goto i
j:
	if -1 < b2 {
		u = b2
		l = az
		goto x
	}
	ty = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if ty == 0 {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+184)) = az
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(cV+az))))
	tz = int32(*(*uint8)(unsafe.Add(a, uint32(bj+jQ))))
	eK = b1 + tz
	if uint32(jE) <= uint32(eK) {
		goto e2
	}
	jR = *(*int32)(unsafe.Add(a, uint32(b0+eK<<2)))
	if jR <= -1 {
		goto e3
	}
	jS = 0
	jT = jR
e4:
	if jS != 1 {
		u = jT
		l = az
		goto x
	}
	tC = Fn3167(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = tC
	goto a
ap:
	b1 = eH
	b2 = cX
	az = aP
	goto j
eX:
	b1 = cY
	b2 = cZ
	az = aP + 2
	goto j
eW:
	b1 = cX
	b2 = cY
	az = aP + 1
	goto j
eY:
	b1 = cZ
	b2 = c0
	az = jF
	goto j
eU:
	th = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if th != 0 {
		goto e5
	}
	jH = m.G1
	ti = m.G0
	bl = ti - 16
	m.G0 = bl
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(bl))) = jH + 208436
	tj = m.G2
	jI = 8
	*(*int64)(unsafe.Add(a, uint32(bl)+8)) = base.I64_extend_i32_u(tj+jI)<<32 | base.I64_extend_i32_u(bl)
	tk = m.G1
	Fn217(m, tk+3861, bl+jI, jH+532608)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e5:
	*(*int32)(unsafe.Add(a, uint32(l2)+184)) = A
	if uint32(A) < uint32(bW) {
		goto e6
	}
	tl = m.G1
	tm = m.G0
	jJ = 32
	ax = tm - jJ
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bW
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = A
	tn = m.G2
	k8 = base.I64_extend_i32_u(tn+jJ) << 32
	*(*int64)(unsafe.Add(a, uint32(ax)+24)) = k8 | base.I64_extend_i32_u(ax+8)
	*(*int64)(unsafe.Add(a, uint32(ax)+16)) = k8 | base.I64_extend_i32_u(ax+12)
	to = m.G1
	Fn217(m, to+1375, ax+16, tl+532624)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e6:
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(cV+A))))
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(bj+jK))))
	eJ = bk&134217727 + tp
	jL = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(jL) <= uint32(eJ) {
		goto e7
	}
	tq = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	jM = *(*int32)(unsafe.Add(a, uint32(tq+eJ<<2)))
	if jM <= -1 {
		goto e8
	}
	jN = 0
	jO = jM
e9:
	if jN&1 != 0 {
		goto fa
	}
	u = jO
	l = A
	goto x
fb:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e7:
	tu = m.G1
	tv = m.G0
	jP = 32
	ay = tv - jP
	m.G0 = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = jL
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = eJ
	tw = m.G2
	k9 = base.I64_extend_i32_u(tw+jP) << 32
	*(*int64)(unsafe.Add(a, uint32(ay)+24)) = k9 | base.I64_extend_i32_u(ay+8)
	*(*int64)(unsafe.Add(a, uint32(ay)+16)) = k9 | base.I64_extend_i32_u(ay+12)
	tx = m.G1
	Fn217(m, tx+1375, ay+16, tu+528600)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e8:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l1
	Fn3166(m, b+64, b+272, bk, jK<<8)
	a = m.M
	tr = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ts = *(*int32)(unsafe.Add(a, uint32(b)+64))
	jN = ts
	jO = tr
	goto e9
fa:
	c1 = m.Env.Malloc(m, int32(12))
	a = m.M
	if c1 == 0 {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = A
	tt = 1
	*(*uint8)(unsafe.Add(a, uint32(c1))) = uint8(tt)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c1
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto a
e2:
	tG = m.G1
	tH = m.G0
	jW = 32
	aA = tH - jW
	m.G0 = aA
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = jE
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = eK
	tI = m.G2
	la = base.I64_extend_i32_u(tI+jW) << 32
	*(*int64)(unsafe.Add(a, uint32(aA)+24)) = la | base.I64_extend_i32_u(aA+8)
	*(*int64)(unsafe.Add(a, uint32(aA)+16)) = la | base.I64_extend_i32_u(aA+12)
	tJ = m.G1
	Fn217(m, tJ+1375, aA+16, tG+528600)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e1:
	jU = m.G1
	tD = m.G0
	bm = tD - 16
	m.G0 = bm
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(bm))) = jU + 208436
	tE = m.G2
	jV = 8
	*(*int64)(unsafe.Add(a, uint32(bm)+8)) = base.I64_extend_i32_u(tE+jV)<<32 | base.I64_extend_i32_u(bm)
	tF = m.G1
	Fn217(m, tF+3861, bm+jV, jU+532608)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l1
	Fn3166(m, b+72, b+272, b1, jQ<<8)
	a = m.M
	tA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	tB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	jS = tB
	jT = tA
	goto e4
e0:
	if u&268435456 != 0 {
		b3 = u
		b4 = bX
		b5 = bY
		b6 = bZ
		c4 = l
		goto i
	}
	if u&134217728 != 0 {
		goto fc
	}
	if u&1073741824 != 0 {
		goto fd
	}
	if u&536870912 != 0 {
		goto fe
	}
	jX = m.G1
	tK = m.G0
	aB = tK - 32
	m.G0 = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = 137
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = jX + 208467
	tL = 1
	*(*uint16)(unsafe.Add(a, uint32(aB)+28)) = uint16(tL)
	*(*int32)(unsafe.Add(a, uint32(aB)+24)) = jX + 532640
	*(*int32)(unsafe.Add(a, uint32(aB)+20)) = aB + 12
	Fn2771(m, aB+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	b3 = u
	b4 = eQ
	b5 = l
	b6 = jY
	c4 = l
	goto i
ff:
	eP = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bY
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(l0))) = bZ
	uu = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	if uint32(l) < uint32(eP) {
		goto fg
	}
	kd = l - eP
fh:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = uu + kd
	goto a
fi:
	kb = m.G1
	ur = m.G0
	bp = ur - 16
	m.G0 = bp
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(bp))) = kb + 208405
	us = m.G2
	kc = 8
	*(*int64)(unsafe.Add(a, uint32(bp)+8)) = base.I64_extend_i32_u(us+kc)<<32 | base.I64_extend_i32_u(bp)
	ut = m.G1
	Fn217(m, ut+3861, bp+kc, kb+532592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fj:
	ka = 0
	eN = 4
	uj = m.G1
	eO = uj + 532576
	uk = m.G0
	i = uk - 32
	m.G0 = i
	if uint32(bn) < uint32(ka) {
		goto fk
	}
	if uint32(bn) < uint32(eN) {
		goto fl
	}
	ul = m.G2
	lg = base.I64_extend_i32_u(ul+32) << 32
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = eN
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bn
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = lg | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = lg | base.I64_extend_i32_u(i+8)
	uq = m.G1
	Fn217(m, uq+1881, i+16, eO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fm:
	j8 = 0
	uf = m.G1
	ug = m.G0
	j9 = 32
	aE = ug - j9
	m.G0 = aE
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = j8
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = j8
	uh = m.G2
	lf = base.I64_extend_i32_u(uh+j9) << 32
	*(*int64)(unsafe.Add(a, uint32(aE)+24)) = lf | base.I64_extend_i32_u(aE+8)
	*(*int64)(unsafe.Add(a, uint32(aE)+16)) = lf | base.I64_extend_i32_u(aE+12)
	ui = m.G1
	Fn217(m, ui+1375, aE+16, uf+527196)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fd:
	ub = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 0
	if ub&1 != 0 {
		goto ff
	}
	j6 = m.G1
	uc = m.G0
	bo = uc - 16
	m.G0 = bo
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(bo))) = j6 + 208405
	ud = m.G2
	j7 = 8
	*(*int64)(unsafe.Add(a, uint32(bo)+8)) = base.I64_extend_i32_u(ud+j7)<<32 | base.I64_extend_i32_u(bo)
	ue = m.G1
	Fn217(m, ue+3861, bo+j7, j6+532592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fe:
	t3 = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 0
	if t3 != 1 {
		goto fi
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	eM = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	if uint32(l) < uint32(eM) {
		goto fn
	}
	j4 = l - eM
fo:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = t4 + j4
	if uint32(bW) <= uint32(l) {
		goto fp
	}
	t5 = int32(*(*uint8)(unsafe.Add(a, uint32(cV+l))))
	t6 = Fn3169(m, t5, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t6
	goto a
fc:
	jY = 1
	jZ = 0
	tM = *(*int32)(unsafe.Add(a, uint32(c9)+348))
	if tM == jY {
		eQ = jZ
		goto y
	}
	eL = int32(uint32(u&134217727) >> (uint(s8&31) % 32))
	j0 = *(*int32)(unsafe.Add(a, uint32(l2)+148))
	if uint32(j0) <= uint32(eL) {
		goto fq
	}
	tN = *(*int32)(unsafe.Add(a, uint32(l2)+144))
	j1 = tN + eL<<3
	q = *(*int32)(unsafe.Add(a, uint32(j1)+4))
	if q == 0 {
		goto fm
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	tO = int32(*(*uint8)(unsafe.Add(a, uint32(j2)+8)))
	if tO&2 == 0 {
		eQ = jZ
		goto y
	}
	if uint32(q) < 13 {
		goto fr
	}
	bn = q + -13
	if uint32(bn) <= 3 {
		goto fj
	}
	tP = *(*int32)(unsafe.Add(a, uint32(j2)+21))
	eQ = tP
	goto y
fq:
	tZ = m.G1
	t0 = m.G0
	j3 = 32
	aC = t0 - j3
	m.G0 = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = j0
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = eL
	t1 = m.G2
	ld = base.I64_extend_i32_u(t1+j3) << 32
	*(*int64)(unsafe.Add(a, uint32(aC)+24)) = ld | base.I64_extend_i32_u(aC+8)
	*(*int64)(unsafe.Add(a, uint32(aC)+16)) = ld | base.I64_extend_i32_u(aC+12)
	t2 = m.G1
	Fn217(m, t2+1375, aC+16, tZ+528616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fr:
	c2 = 13
	tQ = m.G1
	c3 = tQ + 530840
	tR = m.G0
	e = tR - 32
	m.G0 = e
	if uint32(q) < uint32(c2) {
		goto fs
	}
	if uint32(q) < uint32(q) {
		goto ft
	}
	tS = m.G2
	c8 = base.I64_extend_i32_u(tS+32) << 32
	if uint32(c2) <= uint32(q) {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c2
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = c8 | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = c8 | base.I64_extend_i32_u(e+8)
	tT = m.G1
	Fn217(m, tT+1206, e+16, c3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fu:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = c8 | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = c8 | base.I64_extend_i32_u(e+8)
	tY = m.G1
	Fn217(m, tY+1881, e+16, c3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ft:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	tW = m.G2
	lc = base.I64_extend_i32_u(tW+32) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = lc | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = lc | base.I64_extend_i32_u(e+8)
	tX = m.G1
	Fn217(m, tX+1881, e+16, c3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fs:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c2
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	tU = m.G2
	lb = base.I64_extend_i32_u(tU+32) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = lb | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = lb | base.I64_extend_i32_u(e+8)
	tV = m.G1
	Fn217(m, tV+1824, e+16, c3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fn:
	j4 = eM - l
	goto fo
fp:
	t7 = m.G1
	t8 = m.G0
	j5 = 32
	aD = t8 - j5
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = bW
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = l
	t9 = m.G2
	le = base.I64_extend_i32_u(t9+j5) << 32
	*(*int64)(unsafe.Add(a, uint32(aD)+24)) = le | base.I64_extend_i32_u(aD+8)
	*(*int64)(unsafe.Add(a, uint32(aD)+16)) = le | base.I64_extend_i32_u(aD+12)
	ua = m.G1
	Fn217(m, ua+1375, aD+16, t7+532656)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fl:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = eN
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bn
	uo = m.G2
	li = base.I64_extend_i32_u(uo+32) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = li | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = li | base.I64_extend_i32_u(i+8)
	up = m.G1
	Fn217(m, up+1881, i+16, eO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fk:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ka
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bn
	um = m.G2
	lh = base.I64_extend_i32_u(um+32) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = lh | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = lh | base.I64_extend_i32_u(i+8)
	un = m.G1
	Fn217(m, un+1824, i+16, eO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fg:
	kd = eP - l
	goto fh
fv:
	uZ = m.G1
	u0 = m.G0
	kB = 32
	aG = u0 - kB
	m.G0 = aG
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = kl
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = eX
	u1 = m.G2
	lk = base.I64_extend_i32_u(u1+kB) << 32
	*(*int64)(unsafe.Add(a, uint32(aG)+24)) = lk | base.I64_extend_i32_u(aG+8)
	*(*int64)(unsafe.Add(a, uint32(aG)+16)) = lk | base.I64_extend_i32_u(aG+12)
	u2 = m.G1
	Fn217(m, u2+1375, aG+16, uZ+528600)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eO:
	uV = m.G1
	uW = m.G0
	kA = 32
	aF = uW - kA
	m.G0 = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = ki
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = eU
	uX = m.G2
	lj = base.I64_extend_i32_u(uX+kA) << 32
	*(*int64)(unsafe.Add(a, uint32(aF)+24)) = lj | base.I64_extend_i32_u(aF+8)
	*(*int64)(unsafe.Add(a, uint32(aF)+16)) = lj | base.I64_extend_i32_u(aF+12)
	uY = m.G1
	Fn217(m, uY+1375, aF+16, uV+528632)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	uQ = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 0
	if uQ != 1 {
		goto fw
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e0
	*(*int32)(unsafe.Add(a, uint32(l0))) = e2
	uR = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	if uint32(c) < uint32(e3) {
		goto fx
	}
	kx = c - e3
fy:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = uR + kx
	goto a
aq:
	kq = 1
	uH = *(*int32)(unsafe.Add(a, uint32(c9+348)))
	uI = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	uJ = *(*int32)(unsafe.Add(a, uint32(l2)+144))
	kr = *(*int32)(unsafe.Add(a, uint32(l2)+148))
	if uH == kq {
		goto fz
	}
	eY = int32(uint32(ko&134217727) >> (uint(uI) % 32))
	if uint32(kr) <= uint32(eY) {
		goto fA
	}
	ks = uJ + eY<<3
	b8 = *(*int32)(unsafe.Add(a, uint32(ks)+4))
	if b8 == 0 {
		goto fB
	}
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	uK = int32(*(*uint8)(unsafe.Add(a, uint32(kt+8))))
	if uK&2 != 0 {
		goto fC
	}
fz:
	kw = 0
fD:
	e0 = kw
	e1 = kp
	e2 = kq
	goto z
eR:
	if eV&134217728 == 0 {
		e0 = eR
		e1 = eS
		e2 = eT
		goto z
	}
	ko = eV
	kp = c5
	goto aq
eN:
	uA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(uA+c))))
	uB = int32(*(*uint8)(unsafe.Add(a, uint32(l1+eW)+352)))
	eX = b7&134217727 + uB
	kl = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(kl) <= uint32(eX) {
		goto fv
	}
	uC = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	km = *(*int32)(unsafe.Add(a, uint32(uC+eX<<2)))
	if km <= -1 {
		goto fE
	}
	c6 = km
	kn = 0
fF:
	if kn&1 == 0 {
		goto fG
	}
	uF = Fn3167(m, c)
	a = m.M
	e4 = uF
	goto an
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l1
	Fn3166(m, b+56, b+272, b7, kh<<16|1)
	a = m.M
	ux = *(*int32)(unsafe.Add(a, uint32(b)+60))
	uy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eV = ux
	kk = uy
	goto eQ
fE:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l1
	Fn3166(m, b+48, b+272, b7, eW<<8)
	a = m.M
	uD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	uE = *(*int32)(unsafe.Add(a, uint32(b)+48))
	c6 = uD
	kn = uE
	goto fF
fG:
	if c6&134217728 != 0 {
		ko = c6
		kp = c
		goto aq
	}
	if c6&536870912 == 0 {
		e0 = eR
		e1 = eS
		e2 = eT
		goto z
	}
	uG = Fn3169(m, eW, c)
	a = m.M
	e4 = uG
	goto an
fH:
	uP = m.G1
	Fn241(m, 0, 4, kv, uP+532576)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fA:
	uO = m.G1
	Fn234(m, eY, kr, uO+528616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fC:
	eZ = 13
	if uint32(b8) < uint32(eZ) {
		goto fI
	}
	kv = b8 - eZ
	if uint32(kv) <= 3 {
		goto fH
	}
	uM = *(*int32)(unsafe.Add(a, uint32(kt+21)))
	kw = uM
	goto fD
fB:
	ku = 0
	uL = m.G1
	Fn234(m, ku, ku, uL+527196)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fI:
	uN = m.G1
	Fn241(m, eZ, b8, b8, uN+530840)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fw:
	ky = m.G1
	uS = m.G0
	bq = uS - 16
	m.G0 = bq
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(bq))) = ky + 208405
	uT = m.G2
	kz = 8
	*(*int64)(unsafe.Add(a, uint32(bq)+8)) = base.I64_extend_i32_u(uT+kz)<<32 | base.I64_extend_i32_u(bq)
	uU = m.G1
	Fn217(m, uU+3861, bq+kz, ky+532592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fx:
	kx = e3 - c
	goto fy
}
func Fn3223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var eu, jn, b, x, ev, ew, H, jo, cO, jp, bc, bd, jq, ar, ex, jr int32
	var ey, cP, js, jt, ju, jv, jw, ez, eA, jx, i, eB, eC, eD, eE, eF int32
	var eG, eH, jy, aL, eI, cQ, p, J, K, L, N, O, P, jz, Q, A int32
	var B, C, D, E, F, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT int32
	var eU, eV, y, eW, eX, jA, cR, jB, be, bf, jC, as, eY, jD, eZ, cS int32
	var jE, jF, jG, jH, jI, e0, e1, jJ, jK, jL, bg, jM, jN, jO, jP, bh int32
	var jQ, jR, e2, jS, I, jT, cT, jU, bi, bj, jV, at, e3, jW, e4, cU int32
	var jX, jY, jZ, j0, j1, bk, j2, e5, j3, j4, j5, bl, j6, j7, n, j8 int32
	var bm, au, aX, e6, e7, e8, j9, bn, bo, e9, fa, fb, ka, R, kb, fc int32
	var kc, S, kd, fd, ke, T, kf, fe, kg, U, kh, ff, ki, V, kj, fg int32
	var kk, W, kl, km, kn, ko, kp, bp, kq, av, cV, fh, kr, fi, cW, ks int32
	var kt, ku, kv, kw, cX, kx, bq, fj, fk, ky, fl, fm, kz, kA, kB, br int32
	var kC, kD, fn, cY, cZ, fo, aM, fp, fq, aN, fr, fs, kE, ft, fu, kF int32
	var fv, fw, fx, kG, fy, kH, fz, kI, c0, kJ, bs, bt, kK, aw, fA, kL int32
	var fB, c1, kM, kN, kO, kP, kQ, bu, kR, fC, kS, kT, kU, bv, kV, kW int32
	var g, kX, ax, fD, aY, bw, c2, fE, fF, fG, kY, bx, by, fH, fI, fJ int32
	var kZ, X, k0, fK, k1, Y, k2, fL, k3, Z, k4, fM, k5, aa, k6, fN int32
	var k7, ab, k8, fO, k9, ac, la, lb, lc, ld, fP, le, lf, bz, lg, lh int32
	var fQ, fR, li, bA, c3, lj, lk, ll, bB, lm, ay, c4, fS, ln, fT, c5 int32
	var lo, lp, lq, lr, ls, c6, lt, bC, fU, lu, lv, lw, bD, lx, ly, lz int32
	var fV, lA, ad, lB, fW, c7, c8, fX, aO, fY, fZ, aP, f0, f1, lC, f2 int32
	var f3, lD, f4, f5, f6, lE, f7, lF, f8, lG, c9, lH, bE, bF, lI, az int32
	var f9, lJ, ga, da, lK, lL, lM, lN, lO, bG, lP, gb, lQ, lR, lS, bH int32
	var lT, lU, e, lV, gc, lW, lX, bI, lY, lZ, gd, ge, l4, bJ, aZ, l5 int32
	var l6, gf, gg, l7, gh, l8, ae, l9, ma, mb, gi, mc, md, bK, me, mf int32
	var gj, gk, mg, bL, db, mh, mi, gl, mj, mk, ml, mm, gm, gn, gp, dc int32
	var af, mn, bM, mo, mp, mq, mr, ms, mt, mu, mv, bN, bO, bP, aQ, q int32
	var gq, mw, mx, gr, gs, gt, gu, gv, my, mz, mA, mB, mC, mD, mE, mF int32
	var mG, mH, o, mI, gw, gx, gy, gz, gA, gB, gC, gD, gE, mJ, dd, mK int32
	var bQ, bR, mL, aA, gF, mM, gG, de, mN, mO, mP, mQ, mR, aB, gH, mS int32
	var mT, gI, mU, ag, mV, mW, mX, bS, mY, mZ, h, m0, gJ, m1, m2, bT int32
	var m3, m4, gK, gL, m5, bU, a0, m6, m7, gM, gN, m8, gO, m9, ah, na int32
	var nb, nc, gP, nd, ne, bV, nf, ng, gQ, gR, nh, bW, df, ni, nj, aR int32
	var gS, dg, dh, a1, gT, gU, gV, nk, nl, gW, nm, ai, nn, aj, ak, al int32
	var no, np, G, di, gX, nq, nr, ns, dj, gY, gZ, g0, dk, bX, bY, z int32
	var g1, dl, nt, nu, nv, nw, nx, ny, g2, g3, g4, g5, nz, dm, nA, bZ int32
	var b0, nB, aC, g6, nC, g7, dn, nD, nE, nF, nG, nH, a2, nI, g8, nJ int32
	var nK, nL, b1, nM, nN, c, g9, nO, ha, nP, nQ, b2, nR, nS, nT, hb int32
	var nU, nV, b3, nW, nX, hc, hd, nY, b4, do, nZ, n0, he, hf, n1, b5 int32
	var dp, n2, n3, hg, n4, n5, n6, hh, dq, b6, hi, n7, hj, n8, n9, hk int32
	var oa, ob, dr, oc, b7, b8, od, aD, hl, oe, hm, ds, of, og, oh, oi int32
	var oj, b9, ok, hn, ol, om, ho, on, am, oo, op, oq, hp, an, or, os int32
	var ot, ou, ca, ov, ow, hq, ox, oy, t, oz, dt, cb, du, aE, dv, hr int32
	var cc, hs, dw, cd, ht, dx, hu, oA, oB, oC, oD, dy, hv, hw, hx, hy int32
	var a3, hz, dz, hA, dA, hB, oE, oF, oG, oH, hC, hD, hE, hF, hG, hH int32
	var oI, oJ, oK, hI, oL, ao, oM, oN, hJ, hK, hL, oO, aS, ap, oP, dB int32
	var oQ, dC, oR, ce, cf, oS, aF, hM, oT, hN, dD, oU, oV, oW, oX, oY int32
	var cg, oZ, hO, o0, o1, o2, ch, o3, o4, hP, o5, o6, k, hQ, hR, o7 int32
	var a4, o8, dE, o9, pa, ci, pb, hS, pc, pd, hT, pe, a5, pf, dF, pg int32
	var ph, cj, pi, hU, pj, pk, hV, u, ck, aT, dG, hW, hX, hY, hZ, dH int32
	var h0, dI, h1, cl, cm, cn, co, cp, cq, cr, h2, cs, h3, j, d, h4 int32
	var pl, pm, dJ, pn, ct, cu, po, aG, h5, pp, h6, dK, pq, pr, ps, pt int32
	var pu, dL, h7, pv, pw, px, cv, py, pz, v, pA, r, aU, pB, cw, pC int32
	var pD, aV, pE, dM, h8, aW, pF, pG, dN, dO, h9, ia, dP, pH, pI, dQ int32
	var dR, ib, ic, id, a6, ie, ig, cx, pJ, pK, ih, cy, pL, dS, ii, pM int32
	var pN, dT, dU, pO, ij, ik, dV, pP, il, im, pQ, dW, pR, cz, cA, pS int32
	var aH, in, pT, io, dX, pU, pV, pW, pX, pY, a7, pZ, ip, p0, p1, p2 int32
	var cB, p3, p4, f, p5, p6, p7, a8, p8, p9, qa, qb, qc, qd, qe, qf int32
	var iq, qg, qh, ir, is, qi, cC, qj, dY, dZ, qk, cD, cE, ql, aI, it int32
	var qm, iu, d0, qn, qo, qp, qq, qr, d1, iv, iw, d2, a9, qs, qt, aJ int32
	var ix, qu, iy, iz, d3, qv, qw, qx, qy, qz, qA, l, qB, qC, qD, w int32
	var d4, iA, qE, d5, iB, qF, d6, iC, qG, d7, iD, qH, d8, iE, qI, d9 int32
	var iF, qJ, ea, iG, qK, eb, iH, qL, ec, iI, qM, ed, iJ, qN, ee, iK int32
	var qO, iL, qP, cF, qQ, iM, s, qR, ef, cG, eg, aK, eh, iN, cH, iO int32
	var ei, cI, iP, ej, iQ, qS, qT, qU, qV, ek, iR, iS, iT, iU, ba, iV int32
	var el, iW, em, iX, qW, qX, qY, qZ, iY, iZ, i0, i1, i2, i3, q0, q1 int32
	var cJ, q2, i4, q3, i5, cK, en, i6, q4, i7, q5, q6, i8, q7, i9, eo int32
	var cL, q8, ep, q9, ra, cM, rb, ja, rc, rd, re, rf, cN, rg, rh, jb int32
	var ri, rj, jc, aq, rk, rl int32
	var eq, jd, er, je, rm, rn, ro, rp, rq, rr, rs, rt, ru, rv, rw, rx int64
	var ry, rz, rA, rB, rC, rD, rE, rF, rG, rH, jf, rI, rJ, rK, rL, rM int64
	var rN, rO, rP, rQ, rR, rS, rT, rU, rV, rW, rX, rY, rZ, r0, r1, r2 int64
	var r3, r4, r5, r6, r7, r8, r9, sa, sb, sc, sd, se, sf, sg, sh, si int64
	var sj, sk, sl, sm, sn, so, sp, sq, sr, ss, st, su, sv, sw, sx, sy int64
	var sz, sA, sB, sC, sD, sE, sF, sG, sH, sI, sJ, sK, sL, sM, sN, sO int64
	var sP, sQ, sR, sS, es, jg, sT, sU, sV, sW, sX, sY, sZ, s0, s1, s2 int64
	var s3, s4, s5, s6, s7, s8, s9, ta, tb, tc, td, te, jh, tf, tg, th int64
	var ti, tj, tk, tl, tm, tn, to, tp, tq, tr, ts, tt, tu, tv, tw, tx int64
	var ty, tz, tA, tB, tC, tD, tE, tF, tG, tH, tI, tJ, tK, tL, tM, tN int64
	var tO, tP, tQ, tR, tS, tT, et, tU, tV, tW, ji, tX, tY, tZ, t0, t1 int64
	var t2, jj, t3, t4, t5, t6, t7, t8, t9, ua, jk, ub, uc, jl, ud, ue int64
	var uf, ug, uh, ui, uj, uk, bb, ul, um, un, uo, up, uq, ur, us, ut int64
	var uu, jm int64
	eu = 0
	jn = m.G0
	b = jn - 352
	m.G0 = b
	switch l2 {
	default:
	case 1:
		goto ag
	case 2:
		goto ah
	case 3:
		goto ai
	case 4:
		goto aj
	case 5:
		goto ak
	case 6:
		goto al
	case 7:
		goto am
	case 8:
		goto an
	case 9:
		goto ao
	case 10:
		goto ap
	case 11:
		goto aq
	}
	x = m.Env.Malloc(m, int32(52))
	a = m.M
	if x == 0 {
		goto ar
	}
	eq = 0
	*(*int64)(unsafe.Add(a, uint32(x)+20)) = eq
	ev = 1
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = ev
	jd = 1
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = jd
	*(*int64)(unsafe.Add(a, uint32(x))) = jd
	*(*int64)(unsafe.Add(a, uint32(x)+28)) = eq
	*(*int64)(unsafe.Add(a, uint32(x)+36)) = eq
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(x)+44)) = ew
	*(*uint8)(unsafe.Add(a, uint32(x)+50)) = uint8(ew)
	*(*uint16)(unsafe.Add(a, uint32(x)+48)) = uint16(ev)
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	jo = *(*int32)(unsafe.Add(a, uint32(H)))
	if jo != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = -1
	cO = *(*int32)(unsafe.Add(a, uint32(H)+12))
	jp = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if cO != jp {
		goto p
	}
	bc = 4
	bd = H + bc
	jq = m.G0
	ar = jq - 16
	m.G0 = ar
	ex = *(*int32)(unsafe.Add(a, uint32(bd)))
	jr = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	ey = ex << 1
	if uint32(bc) < uint32(ey) {
		goto at
	}
	cP = bc
au:
	Fn3691(m, ar+bc, ex, jr, cP, 4, 28)
	a = m.M
	js = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if js != 1 {
		goto av
	}
	jt = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	ju = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	Fn257(m, jt, ju)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 352
	return
aw:
	ri = m.G1
	rj = m.G0
	jc = 32
	aq = rj - jc
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = i6
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = cK
	rk = m.G2
	jm = base.I64_extend_i32_u(rk+jc) << 32
	*(*int64)(unsafe.Add(a, uint32(aq)+24)) = jm | base.I64_extend_i32_u(aq+8)
	*(*int64)(unsafe.Add(a, uint32(aq)+16)) = jm | base.I64_extend_i32_u(aq+12)
	rl = m.G1
	Fn217(m, rl+1375, aq+16, ri+534524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	Fn2746(m, 2, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	jb = 1
	Fn2746(m, jb, jb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	re = m.G1
	rf = m.G0
	cN = rf - 16
	m.G0 = cN
	rg = m.G2
	*(*int64)(unsafe.Add(a, uint32(cN))) = base.I64_extend_i32_u(rg+68)<<32 | base.I64_extend_i32_u(cN+15)
	rh = m.G1
	Fn217(m, rh+3861, cN, re+571540)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
ah:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	if p5 == 0 {
		goto aB
	}
	p6 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(p6)
	p7 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p7
g:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+44))
	if base.I32_wrap_i64(bb)&1 == 0 {
		goto aC
	}
	qh = *(*int32)(unsafe.Add(a, uint32(f)))
	if qh != 0 {
		goto aA
	}
	ir = base.I32_wrap_i64(int64(uint64(bb) >> 8))
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	is = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if is == 0 {
		goto aD
	}
	qi = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cC = qi + is*28
	qj = *(*int32)(unsafe.Add(a, uint32(cC+-28)))
	if qj == 8 {
		goto aE
	}
aD:
	dY = m.Env.Malloc(m, int32(1))
	a = m.M
	if dY == 0 {
		goto az
	}
	*(*uint8)(unsafe.Add(a, uint32(dY))) = uint8(ir)
	dZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	qk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if dZ != qk {
		goto q
	}
	cD = 4
	cE = f + cD
	ql = m.G0
	aI = ql - 16
	m.G0 = aI
	it = *(*int32)(unsafe.Add(a, uint32(cE)))
	qm = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	iu = it << 1
	if uint32(cD) < uint32(iu) {
		goto aF
	}
	d0 = cD
aG:
	Fn3691(m, aI+cD, it, qm, d0, 4, 28)
	a = m.M
	qn = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if qn != 1 {
		goto aH
	}
	qo = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	qp = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	Fn257(m, qo, qp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	v = b + 252
	pA = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = pA
	tU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = tU
	tV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = tV
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = int32(*(*int8)(unsafe.Add(a, uint32(r)+22)))
	tW = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+20)))
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(r)+21)))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(r)+20)))
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(r)+18)))
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(r)+23)))
	if pD == 0 {
		goto l
	}
	if cw&255 == 2 {
		goto aI
	}
	if aU < 0 {
		goto r
	}
	if cw&1 != 0 {
		goto l
	}
r:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aV != 0 {
		goto aJ
	}
	ji = 4294967296
aK:
	pF = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = pF
	tX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = tX
	tY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(v))) = tY
	ik = 1
	dV = 0
	jl = ji
aL:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dV
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ik
	*(*int32)(unsafe.Add(a, uint32(l0))) = dV
	pP = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = pP
	ud = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ud
	ue = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ue
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = jl | tW
	goto c
aj:
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(l3+24))))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(u)+17)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(u)+20)))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(u)+21)))
	if dG == 2 {
		goto aM
	}
	switch hV {
	default:
	case 1:
		goto aN
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto v
	case 6, 8:
		goto w
	case 7, 9:
		goto x
	case 10:
		goto y
	case 11:
		goto z
	}
	hY = 1
	hZ = ck & hY
	if hZ != 0 {
		goto aO
	}
	dH = hY
aP:
	if hZ == 0 {
		cs = dH
		goto m
	}
	if dG&1 != 0 {
		cs = dH
		goto m
	}
aQ:
	cs = 4
m:
	h3 = m.Env.Malloc(m, int32(52))
	a = m.M
	if h3 != 0 {
		j = cs
		d = h3
		goto b
	}
	Fn2746(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+20)))
	if hQ == 2 {
		goto A
	}
	if hQ&1 != 0 {
		goto A
	}
	Fn3703(m, b+40, l1, l3)
	a = m.M
	ty = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ty
	tz = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = tz
	hR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if hR == -1 {
		goto aR
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = o7
	tA = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = tA
	tB = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = tB
	tC = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = tC
	tD = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = tD
	*(*int32)(unsafe.Add(a, uint32(l0))) = hR
	goto c
am:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if g9 == 2 {
		goto B
	}
	if g9&1 != 0 {
		goto B
	}
	nO = *(*int32)(unsafe.Add(a, uint32(c)))
	if nO != 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	ha = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ha != 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
aU:
	nZ = m.G1
	n0 = m.G1
	Fn296(m, n0+76155, 43, nZ+593908)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	m0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if m0 != 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	gJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if gJ != 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
aX:
	m6 = m.G1
	m7 = m.G1
	Fn296(m, m7+76155, 43, m6+593940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	lV = *(*int32)(unsafe.Add(a, uint32(e)))
	if lV != 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	gc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if gc != 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
a0:
	l5 = m.G1
	l6 = m.G1
	Fn296(m, l6+76155, 43, l5+593972)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 17179869184
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	kX = *(*int32)(unsafe.Add(a, uint32(g)))
	if kX != 0 {
		goto C
	}
	ax = b + 44
	fD = 0
	aY = fD
	bw = 4
	c2 = fD
a1:
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	fE = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if fE != 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = -1
D:
	fW = int32(uint32(aY) >> 1)
	if fW == 0 {
		goto a4
	}
	c7 = aY*28 + -28
	c8 = 0
	fX = fW
a5:
	aO = bw + c8
	fY = 8
	fZ = aO + fY
	sb = *(*int64)(unsafe.Add(a, uint32(fZ)))
	aP = bw + c7
	f0 = aP + fY
	sc = *(*int64)(unsafe.Add(a, uint32(f0)))
	*(*int64)(unsafe.Add(a, uint32(fZ))) = sc
	*(*int64)(unsafe.Add(a, uint32(f0))) = sb
	f1 = 20
	lC = *(*int32)(unsafe.Add(a, uint32(aP+f1)))
	f2 = 16
	f3 = aP + f2
	lD = *(*int32)(unsafe.Add(a, uint32(f3)))
	f4 = aO + f2
	sd = *(*int64)(unsafe.Add(a, uint32(f4)))
	*(*int64)(unsafe.Add(a, uint32(f3))) = sd
	se = *(*int64)(unsafe.Add(a, uint32(aO)))
	sf = *(*int64)(unsafe.Add(a, uint32(aP)))
	*(*int64)(unsafe.Add(a, uint32(aO))) = sf
	*(*int64)(unsafe.Add(a, uint32(aP))) = se
	*(*int32)(unsafe.Add(a, uint32(f4))) = lD
	*(*int32)(unsafe.Add(a, uint32(aO+f1))) = lC
	f5 = 24
	f6 = aP + f5
	lE = *(*int32)(unsafe.Add(a, uint32(f6)))
	f7 = aO + f5
	lF = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = lF
	*(*int32)(unsafe.Add(a, uint32(f7))) = lE
	f8 = fX + -1
	if f8 != 0 {
		c7 = c7 + -28
		c8 = c8 + 28
		fX = f8
		goto a5
	}
a4:
	Fn3309(m, b+40, b+232)
	a = m.M
	lG = *(*int32)(unsafe.Add(a, uint32(g)))
	if lG != 0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	c9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	lH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if c9 != lH {
		goto E
	}
	bE = 4
	bF = g + bE
	lI = m.G0
	az = lI - 16
	m.G0 = az
	f9 = *(*int32)(unsafe.Add(a, uint32(bF)))
	lJ = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	ga = f9 << 1
	if uint32(bE) < uint32(ga) {
		goto a7
	}
	da = bE
a8:
	Fn3691(m, az+bE, f9, lJ, da, 4, 28)
	a = m.M
	lK = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if lK != 1 {
		goto a9
	}
	lL = *(*int32)(unsafe.Add(a, uint32(az)+8))
	lM = *(*int32)(unsafe.Add(a, uint32(az)+12))
	Fn257(m, lL, lM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = 17179869184
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	j8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if j8 != 0 {
		goto F
	}
	bm = b + 44
	au = 0
	aX = 4
ba:
	*(*int32)(unsafe.Add(a, uint32(n))) = -1
	e6 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if e6 != 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = -1
G:
	fn = int32(uint32(au) >> 1)
	if fn == 0 {
		goto bd
	}
	cY = au*28 + -28
	cZ = 0
	fo = fn
be:
	aM = aX + cZ
	fp = 8
	fq = aM + fp
	rL = *(*int64)(unsafe.Add(a, uint32(fq)))
	aN = aX + cY
	fr = aN + fp
	rM = *(*int64)(unsafe.Add(a, uint32(fr)))
	*(*int64)(unsafe.Add(a, uint32(fq))) = rM
	*(*int64)(unsafe.Add(a, uint32(fr))) = rL
	fs = 20
	kE = *(*int32)(unsafe.Add(a, uint32(aN+fs)))
	ft = 16
	fu = aN + ft
	kF = *(*int32)(unsafe.Add(a, uint32(fu)))
	fv = aM + ft
	rN = *(*int64)(unsafe.Add(a, uint32(fv)))
	*(*int64)(unsafe.Add(a, uint32(fu))) = rN
	rO = *(*int64)(unsafe.Add(a, uint32(aM)))
	rP = *(*int64)(unsafe.Add(a, uint32(aN)))
	*(*int64)(unsafe.Add(a, uint32(aM))) = rP
	*(*int64)(unsafe.Add(a, uint32(aN))) = rO
	*(*int32)(unsafe.Add(a, uint32(fv))) = kF
	*(*int32)(unsafe.Add(a, uint32(aM+fs))) = kE
	fw = 24
	fx = aN + fw
	kG = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = aM + fw
	kH = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = kH
	*(*int32)(unsafe.Add(a, uint32(fy))) = kG
	fz = fo + -1
	if fz != 0 {
		cY = cY + -28
		cZ = cZ + 28
		fo = fz
		goto be
	}
bd:
	Fn3270(m, b+40, b+188)
	a = m.M
	kI = *(*int32)(unsafe.Add(a, uint32(n)))
	if kI != 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = -1
	c0 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	kJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if c0 != kJ {
		goto H
	}
	bs = 4
	bt = n + bs
	kK = m.G0
	aw = kK - 16
	m.G0 = aw
	fA = *(*int32)(unsafe.Add(a, uint32(bt)))
	kL = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	fB = fA << 1
	if uint32(bs) < uint32(fB) {
		goto bg
	}
	c1 = bs
bh:
	Fn3691(m, aw+bs, fA, kL, c1, 4, 28)
	a = m.M
	kM = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if kM != 1 {
		goto bi
	}
	kN = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	kO = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	Fn257(m, kN, kO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn3701(m, b+40, l1, l3)
	a = m.M
	rm = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = rm
	rn = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = rn
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if e2 == -1 {
		goto bj
	}
	jS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = jS
	ro = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ro
	rp = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = rp
	rq = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = rq
	rr = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = rr
	*(*int32)(unsafe.Add(a, uint32(l0))) = e2
	goto c
ar:
	Fn2746(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	jO = m.G1
	jP = m.G0
	bh = jP - 16
	m.G0 = bh
	jQ = m.G2
	*(*int64)(unsafe.Add(a, uint32(bh))) = base.I64_extend_i32_u(jQ+68)<<32 | base.I64_extend_i32_u(bh+15)
	jR = m.G1
	Fn217(m, jR+3861, bh, jO+571524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(i)+21)))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(i)+20)))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(i)+19)))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(i)+18)))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	eH = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if eH == 0 {
		eQ = eB
		eR = eC
		eS = eD
		eT = eE
		eU = eF
		eV = eG
		goto bk
	}
	jy = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	aL = 2
	eI = eH * 28
	cQ = jy + 24
	p = 1
	J = aL
	K = aL
	L = aL
	N = aL
	O = aL
	P = aL
bl:
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	switch jz {
	case 0:
		goto bm
	case 1:
		goto bn
	case 2:
		goto bo
	case 3:
		goto bp
	case 4:
		goto bq
	case 5:
		goto br
	case 6:
		Q = p
		A = J
		B = K
		C = L
		D = N
		E = O
		F = P
		goto d
	default:
	}
	Q = 0
	A = J
	B = K
	C = L
	D = N
	E = O
	F = P
d:
	eJ = eI + -28
	if eJ != 0 {
		eI = eJ
		cQ = cQ + 28
		p = Q
		J = A
		K = B
		L = C
		N = D
		O = E
		P = F
		goto bl
	}
	if A&255 == 2 {
		goto bs
	}
	eK = A
bt:
	if B&255 == 2 {
		goto bu
	}
	eL = B
bv:
	if C&255 == 2 {
		goto bw
	}
	eM = C
bx:
	if D&255 == 2 {
		goto by
	}
	eN = D
bz:
	if E&255 == 2 {
		goto bA
	}
	eO = E
bB:
	if F&255 == 2 {
		goto bC
	}
	eP = F
bD:
	eQ = eK
	eR = eL
	eS = eM
	eT = eN
	eU = eO
	eV = eP
bk:
	*(*uint8)(unsafe.Add(a, uint32(i)+21)) = uint8(eQ)
	*(*uint8)(unsafe.Add(a, uint32(i)+20)) = uint8(eR)
	*(*uint8)(unsafe.Add(a, uint32(i)+19)) = uint8(eS)
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(eT)
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(eU)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(eV)
	y = m.Env.Malloc(m, int32(52))
	a = m.M
	if y == 0 {
		goto bE
	}
	er = 0
	*(*int64)(unsafe.Add(a, uint32(y)+20)) = er
	eW = 1
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = eW
	je = 1
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = je
	*(*int64)(unsafe.Add(a, uint32(y))) = je
	*(*int64)(unsafe.Add(a, uint32(y)+28)) = er
	*(*int64)(unsafe.Add(a, uint32(y)+36)) = er
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(y)+44)) = eX
	*(*uint8)(unsafe.Add(a, uint32(y)+50)) = uint8(eX)
	*(*uint16)(unsafe.Add(a, uint32(y)+48)) = uint16(eW)
	jA = *(*int32)(unsafe.Add(a, uint32(i)))
	if jA != 0 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	cR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	jB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if cR != jB {
		goto I
	}
	be = 4
	bf = i + be
	jC = m.G0
	as = jC - 16
	m.G0 = as
	eY = *(*int32)(unsafe.Add(a, uint32(bf)))
	jD = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	eZ = eY << 1
	if uint32(be) < uint32(eZ) {
		goto bG
	}
	cS = be
bH:
	Fn3691(m, as+be, eY, jD, cS, 4, 28)
	a = m.M
	jE = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if jE != 1 {
		goto bI
	}
	jF = *(*int32)(unsafe.Add(a, uint32(as)+8))
	jG = *(*int32)(unsafe.Add(a, uint32(as)+12))
	Fn257(m, jF, jG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	jw = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ez = jw + cO*28
	*(*int32)(unsafe.Add(a, uint32(ez)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(ez))) = 0
	eA = 1
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = cO + eA
	jx = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = jx + eA
	goto a
at:
	cP = ey
	goto au
av:
	jv = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	*(*int32)(unsafe.Add(a, uint32(bd))) = cP
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = jv
	m.G0 = ar + 16
	goto p
br:
	Q = p
	A = p
	B = K
	C = L
	D = N
	E = O
	F = P
	goto d
bq:
	Q = p
	A = J
	B = p
	C = L
	D = N
	E = O
	F = P
	goto d
bp:
	Q = p
	A = J
	B = K
	C = p
	D = N
	E = O
	F = P
	goto d
bo:
	Q = p
	A = J
	B = K
	C = L
	D = p
	E = O
	F = P
	goto d
bn:
	Q = p
	A = J
	B = K
	C = L
	D = N
	E = p
	F = P
	goto d
bm:
	Q = p
	A = J
	B = K
	C = L
	D = N
	E = O
	F = p
	goto d
bs:
	eK = eB
	goto bt
bu:
	eL = eC
	goto bv
bw:
	eM = eD
	goto bx
by:
	eN = eE
	goto bz
bA:
	eO = eF
	goto bB
bC:
	eP = eG
	goto bD
bF:
	jK = m.G1
	jL = m.G0
	bg = jL - 16
	m.G0 = bg
	jM = m.G2
	*(*int64)(unsafe.Add(a, uint32(bg))) = base.I64_extend_i32_u(jM+68)<<32 | base.I64_extend_i32_u(bg+15)
	jN = m.G1
	Fn217(m, jN+3861, bg, jK+571524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	Fn2746(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	jI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	e0 = jI + cR*28
	*(*int32)(unsafe.Add(a, uint32(e0)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(e0))) = 0
	e1 = 1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cR + e1
	jJ = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = jJ + e1
	goto a
bG:
	cS = eZ
	goto bH
bI:
	jH = *(*int32)(unsafe.Add(a, uint32(as)+8))
	*(*int32)(unsafe.Add(a, uint32(bf))) = cS
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = jH
	m.G0 = as + 16
	goto I
bj:
	rs = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = rs
	rt = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = rt
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	Fn3712(m, b+40, b+104)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	jT = *(*int32)(unsafe.Add(a, uint32(I)))
	if jT != 0 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = -1
	cT = *(*int32)(unsafe.Add(a, uint32(I)+12))
	jU = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if cT != jU {
		goto J
	}
	bi = 4
	bj = I + bi
	jV = m.G0
	at = jV - 16
	m.G0 = at
	e3 = *(*int32)(unsafe.Add(a, uint32(bj)))
	jW = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	e4 = e3 << 1
	if uint32(bi) < uint32(e4) {
		goto bK
	}
	cU = bi
bL:
	Fn3691(m, at+bi, e3, jW, cU, 4, 28)
	a = m.M
	jX = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if jX != 1 {
		goto bM
	}
	jY = *(*int32)(unsafe.Add(a, uint32(at)+8))
	jZ = *(*int32)(unsafe.Add(a, uint32(at)+12))
	Fn257(m, jY, jZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	j4 = m.G1
	j5 = m.G0
	bl = j5 - 16
	m.G0 = bl
	j6 = m.G2
	*(*int64)(unsafe.Add(a, uint32(bl))) = base.I64_extend_i32_u(j6+68)<<32 | base.I64_extend_i32_u(bl+15)
	j7 = m.G1
	Fn217(m, j7+3861, bl, j4+571524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	j1 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bk = j1 + cT*28
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(bk)+24)) = j2
	ru = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(bk)+16)) = ru
	rv = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(bk)+8)) = rv
	rw = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(bk))) = rw
	e5 = 1
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = cT + e5
	j3 = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = j3 + e5
	goto a
bK:
	cU = e4
	goto bL
bM:
	j0 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	*(*int32)(unsafe.Add(a, uint32(bj))) = cU
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = j0
	m.G0 = at + 16
	goto J
F:
	kA = m.G1
	kB = m.G0
	br = kB - 16
	m.G0 = br
	kC = m.G2
	*(*int64)(unsafe.Add(a, uint32(br))) = base.I64_extend_i32_u(kC+68)<<32 | base.I64_extend_i32_u(br+15)
	kD = m.G1
	Fn217(m, kD+3861, br, kA+571508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	goto F
bb:
	e7 = -1
	e8 = e6 + e7
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = e8
	j9 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bn = j9 + e8*28
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	rx = *(*int64)(unsafe.Add(a, uint32(bn)+20))
	ry = *(*int64)(unsafe.Add(a, uint32(bn)+12))
	rz = *(*int64)(unsafe.Add(a, uint32(bn)+4))
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = rz
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ry
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = rx
	if bo == e7 {
		goto bc
	}
	rA = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(bm)+16)) = rA
	rB = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(bm)+8)) = rB
	rC = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(bm))) = rC
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bo
	e9 = bo + -7
	if uint32(bo) < uint32(e9) {
		goto bO
	}
	fa = e9
bP:
	switch fa {
	default:
	case 1:
		goto bQ
	case 2:
		goto bR
	case 3:
		goto bS
	case 4:
		goto bT
	case 5:
		goto bU
	case 6:
		goto bV
	case 7:
		goto bW
	case 8:
		goto bX
	}
	km = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = km
	rD = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = rD
	rE = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = rE
	rF = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = rF
bY:
	kn = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if kn == -1 {
		goto G
	}
	ko = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ko
	rG = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = rG
	rH = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = rH
	jf = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jf
	if base.I32_wrap_i64(jf) == 0 {
		goto bZ
	}
	kp = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if au != kp {
		cX = aX
		goto K
	}
	bp = b + 188
	kq = m.G0
	av = kq - 16
	m.G0 = av
	cV = 4
	fh = *(*int32)(unsafe.Add(a, uint32(bp)))
	kr = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	fi = fh << 1
	if uint32(cV) < uint32(fi) {
		goto b0
	}
	cW = cV
b1:
	Fn3691(m, av+cV, fh, kr, cW, 4, 28)
	a = m.M
	ks = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if ks != 1 {
		goto b2
	}
	kt = *(*int32)(unsafe.Add(a, uint32(av)+8))
	ku = *(*int32)(unsafe.Add(a, uint32(av)+12))
	Fn257(m, kt, ku)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	kz = *(*int32)(unsafe.Add(a, uint32(n)))
	if kz == 0 {
		au = fl
		aX = fm
		goto ba
	}
	goto bN
bZ:
	fk = b + 40
	Fn3227(m, fk)
	a = m.M
	Fn3713(m, fk)
	a = m.M
	ky = *(*int32)(unsafe.Add(a, uint32(b)+64))
	m.Env.Free(m, ky)
	a = m.M
	fl = au
	fm = aX
	goto L
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = -1
	Fn3231(m, b+40)
	a = m.M
	goto G
bX:
	fg = m.G1
	kk = m.G0
	W = kk - 32
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = 177
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = fg + 225171
	kl = 1
	*(*uint16)(unsafe.Add(a, uint32(W)+28)) = uint16(kl)
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = fg + 571460
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = W + 12
	Fn2771(m, W+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	ff = m.G1
	ki = m.G0
	V = ki - 32
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = 163
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = ff + 225090
	kj = 1
	*(*uint16)(unsafe.Add(a, uint32(V)+28)) = uint16(kj)
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = ff + 571444
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = V + 12
	Fn2771(m, V+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	fe = m.G1
	kg = m.G0
	U = kg - 32
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = 153
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = fe + 225014
	kh = 1
	*(*uint16)(unsafe.Add(a, uint32(U)+28)) = uint16(kh)
	*(*int32)(unsafe.Add(a, uint32(U)+24)) = fe + 571428
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = U + 12
	Fn2771(m, U+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	fd = m.G1
	ke = m.G0
	T = ke - 32
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = 163
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = fd + 224933
	kf = 1
	*(*uint16)(unsafe.Add(a, uint32(T)+28)) = uint16(kf)
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = fd + 571412
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = T + 12
	Fn2771(m, T+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	fc = m.G1
	kc = m.G0
	S = kc - 32
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = 163
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = fc + 224852
	kd = 1
	*(*uint16)(unsafe.Add(a, uint32(S)+28)) = uint16(kd)
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = fc + 571396
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = S + 12
	Fn2771(m, S+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	fb = m.G1
	ka = m.G0
	R = ka - 32
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = 169
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = fb + 224768
	kb = 1
	*(*uint16)(unsafe.Add(a, uint32(R)+28)) = uint16(kb)
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = fb + 571380
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = R + 12
	Fn2771(m, R+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	Fn3230(m, b+160, bm)
	a = m.M
	goto bY
bO:
	fa = 0
	goto bP
K:
	rI = *(*int64)(unsafe.Add(a, uint32(b)+168))
	rJ = *(*int64)(unsafe.Add(a, uint32(b)+176))
	kx = *(*int32)(unsafe.Add(a, uint32(b)+184))
	bq = cX + au*28
	rK = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(bq))) = rK
	*(*int32)(unsafe.Add(a, uint32(bq)+24)) = kx
	*(*int64)(unsafe.Add(a, uint32(bq)+16)) = rJ
	*(*int64)(unsafe.Add(a, uint32(bq)+8)) = rI
	fj = au + 1
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fj
	fl = fj
	fm = cX
	goto L
b3:
	kw = *(*int32)(unsafe.Add(a, uint32(b)+192))
	cX = kw
	goto K
b0:
	cW = fi
	goto b1
b2:
	kv = *(*int32)(unsafe.Add(a, uint32(av)+8))
	*(*int32)(unsafe.Add(a, uint32(bp))) = cW
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = kv
	m.G0 = av + 16
	goto b3
bf:
	kT = m.G1
	kU = m.G0
	bv = kU - 16
	m.G0 = bv
	kV = m.G2
	*(*int64)(unsafe.Add(a, uint32(bv))) = base.I64_extend_i32_u(kV+68)<<32 | base.I64_extend_i32_u(bv+15)
	kW = m.G1
	Fn217(m, kW+3861, bv, kT+571524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	kQ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bu = kQ + c0*28
	kR = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(bu)+24)) = kR
	rQ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(bu)+16)) = rQ
	rR = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(bu)+8)) = rR
	rS = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(bu))) = rS
	fC = 1
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c0 + fC
	kS = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = kS + fC
	goto a
bg:
	c1 = fB
	goto bh
bi:
	kP = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	*(*int32)(unsafe.Add(a, uint32(bt))) = c1
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = kP
	m.G0 = aw + 16
	goto H
b4:
	lz = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = base.I64_extend_i32_u(lz+357)<<32 | base.I64_extend_i32_u(b+40)
	fV = m.G1
	lA = m.G0
	ad = lA - 32
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = fV + 2537
	lB = 1
	*(*uint16)(unsafe.Add(a, uint32(ad)+28)) = uint16(lB)
	*(*int32)(unsafe.Add(a, uint32(ad)+24)) = fV + 534716
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = ad + 12
	Fn2771(m, ad+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	lv = m.G1
	lw = m.G0
	bD = lw - 16
	m.G0 = bD
	lx = m.G2
	*(*int64)(unsafe.Add(a, uint32(bD))) = base.I64_extend_i32_u(lx+68)<<32 | base.I64_extend_i32_u(bD+15)
	ly = m.G1
	Fn217(m, ly+3861, bD, lv+571508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	goto C
a2:
	fF = -1
	fG = fE + fF
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = fG
	kY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bx = kY + fG*28
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	rT = *(*int64)(unsafe.Add(a, uint32(bx)+20))
	rU = *(*int64)(unsafe.Add(a, uint32(bx)+12))
	rV = *(*int64)(unsafe.Add(a, uint32(bx)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = rV
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = rU
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = rT
	if by == fF {
		goto a3
	}
	rW = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(ax)+16)) = rW
	rX = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = rX
	rY = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(ax))) = rY
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = by
	fH = by + -7
	if uint32(by) < uint32(fH) {
		goto b6
	}
	fI = fH
b7:
	switch fI {
	default:
	case 1:
		goto b8
	case 2:
		goto b9
	case 3:
		goto ca
	case 4:
		goto cb
	case 5:
		goto cc
	case 6:
		goto cd
	case 7:
		goto ce
	case 8:
		goto cf
	}
	lb = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = lb
	rZ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = rZ
	r0 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = r0
	r1 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r1
cg:
	lc = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if lc == -1 {
		goto D
	}
	ld = *(*int32)(unsafe.Add(a, uint32(g)))
	if ld != 0 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	fP = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if fP != 0 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
cj:
	lj = m.G1
	lk = m.G1
	Fn296(m, lk+76155, 43, lj+594004)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	r5 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(ax))) = r5
	r6 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = r6
	r7 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(ax)+16)) = r7
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c3
	if c3 != 15 {
		goto b4
	}
	Fn3231(m, b+40)
	a = m.M
	ll = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if aY != ll {
		c6 = bw
		goto M
	}
	bB = b + 232
	lm = m.G0
	ay = lm - 16
	m.G0 = ay
	c4 = 4
	fS = *(*int32)(unsafe.Add(a, uint32(bB)))
	ln = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	fT = fS << 1
	if uint32(c4) < uint32(fT) {
		goto cl
	}
	c5 = c4
cm:
	Fn3691(m, ay+c4, fS, ln, c5, 4, 28)
	a = m.M
	lo = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if lo != 1 {
		goto cn
	}
	lp = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	lq = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	Fn257(m, lp, lq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	fQ = -1
	fR = fP + fQ
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = fR
	li = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bA = li + fR*28
	c3 = *(*int32)(unsafe.Add(a, uint32(bA)))
	r2 = *(*int64)(unsafe.Add(a, uint32(bA)+20))
	r3 = *(*int64)(unsafe.Add(a, uint32(bA)+12))
	r4 = *(*int64)(unsafe.Add(a, uint32(bA)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r4
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r3
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r2
	if c3 != fQ {
		goto ck
	}
	goto cj
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = -1
	Fn3231(m, b+40)
	a = m.M
	goto D
cf:
	fO = m.G1
	k9 = m.G0
	ac = k9 - 32
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = 171
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = fO + 212547
	la = 1
	*(*uint16)(unsafe.Add(a, uint32(ac)+28)) = uint16(la)
	*(*int32)(unsafe.Add(a, uint32(ac)+24)) = fO + 536108
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = ac + 12
	Fn2771(m, ac+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	fN = m.G1
	k7 = m.G0
	ab = k7 - 32
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = 163
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = fN + 212466
	k8 = 1
	*(*uint16)(unsafe.Add(a, uint32(ab)+28)) = uint16(k8)
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = fN + 536092
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = ab + 12
	Fn2771(m, ab+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	fM = m.G1
	k5 = m.G0
	aa = k5 - 32
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = 147
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = fM + 212393
	k6 = 1
	*(*uint16)(unsafe.Add(a, uint32(aa)+28)) = uint16(k6)
	*(*int32)(unsafe.Add(a, uint32(aa)+24)) = fM + 536076
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = aa + 12
	Fn2771(m, aa+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	fL = m.G1
	k3 = m.G0
	Z = k3 - 32
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = 157
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = fL + 212315
	k4 = 1
	*(*uint16)(unsafe.Add(a, uint32(Z)+28)) = uint16(k4)
	*(*int32)(unsafe.Add(a, uint32(Z)+24)) = fL + 536060
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = Z + 12
	Fn2771(m, Z+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	fK = m.G1
	k1 = m.G0
	Y = k1 - 32
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = 157
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = fK + 212237
	k2 = 1
	*(*uint16)(unsafe.Add(a, uint32(Y)+28)) = uint16(k2)
	*(*int32)(unsafe.Add(a, uint32(Y)+24)) = fK + 536044
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = Y + 12
	Fn2771(m, Y+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	fJ = m.G1
	kZ = m.G0
	X = kZ - 32
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = 163
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = fJ + 212156
	k0 = 1
	*(*uint16)(unsafe.Add(a, uint32(X)+28)) = uint16(k0)
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = fJ + 536028
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = X + 12
	Fn2771(m, X+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	Fn3230(m, b+200, ax)
	a = m.M
	goto cg
b6:
	fI = 0
	goto b7
ch:
	le = m.G1
	lf = m.G0
	bz = lf - 16
	m.G0 = bz
	lg = m.G2
	*(*int64)(unsafe.Add(a, uint32(bz))) = base.I64_extend_i32_u(lg+68)<<32 | base.I64_extend_i32_u(bz+15)
	lh = m.G1
	Fn217(m, lh+3861, bz, le+571508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	r8 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	r9 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	lt = *(*int32)(unsafe.Add(a, uint32(b)+224))
	bC = c6 + c2
	sa = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(bC))) = sa
	*(*int32)(unsafe.Add(a, uint32(bC)+24)) = lt
	*(*int64)(unsafe.Add(a, uint32(bC)+16)) = r9
	*(*int64)(unsafe.Add(a, uint32(bC)+8)) = r8
	fU = aY + 1
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fU
	lu = *(*int32)(unsafe.Add(a, uint32(g)))
	if lu == 0 {
		aY = fU
		bw = c6
		c2 = c2 + 28
		goto a1
	}
	goto b5
co:
	ls = *(*int32)(unsafe.Add(a, uint32(b)+236))
	c6 = ls
	goto M
cl:
	c5 = fT
	goto cm
cn:
	lr = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	*(*int32)(unsafe.Add(a, uint32(bB))) = c5
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = lr
	m.G0 = ay + 16
	goto co
a6:
	lR = m.G1
	lS = m.G0
	bH = lS - 16
	m.G0 = bH
	lT = m.G2
	*(*int64)(unsafe.Add(a, uint32(bH))) = base.I64_extend_i32_u(lT+68)<<32 | base.I64_extend_i32_u(bH+15)
	lU = m.G1
	Fn217(m, lU+3861, bH, lR+571524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	lO = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bG = lO + c9*28
	lP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(bG)+24)) = lP
	sg = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(bG)+16)) = sg
	sh = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(bG)+8)) = sh
	si = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(bG))) = si
	gb = 1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c9 + gb
	lQ = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = lQ + gb
	goto a
a7:
	da = ga
	goto a8
a9:
	lN = *(*int32)(unsafe.Add(a, uint32(az)+8))
	*(*int32)(unsafe.Add(a, uint32(bF))) = da
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = lN
	m.G0 = az + 16
	goto E
cp:
	sm = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = sm
	sn = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = sn
	so = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = so
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aZ
	gf = aZ + -7
	if uint32(aZ) < uint32(gf) {
		goto cq
	}
	gg = gf
cr:
	switch gg {
	case 0:
		goto cs
	case 1:
		goto ct
	default:
	}
	l7 = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = base.I64_extend_i32_u(l7+357)<<32 | base.I64_extend_i32_u(b+40)
	gh = m.G1
	l8 = m.G0
	ae = l8 - 32
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = gh + 2398
	l9 = 1
	*(*uint16)(unsafe.Add(a, uint32(ae)+28)) = uint16(l9)
	*(*int32)(unsafe.Add(a, uint32(ae)+24)) = gh + 534636
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = ae + 12
	Fn2771(m, ae+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	gd = -1
	ge = gc + gd
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ge
	l4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bJ = l4 + ge*28
	aZ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	sj = *(*int64)(unsafe.Add(a, uint32(bJ)+20))
	sk = *(*int64)(unsafe.Add(a, uint32(bJ)+12))
	sl = *(*int64)(unsafe.Add(a, uint32(bJ)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = sl
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = sk
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = sj
	if aZ != gd {
		goto cp
	}
	goto a0
aY:
	lW = m.G1
	lX = m.G0
	bI = lX - 16
	m.G0 = bI
	lY = m.G2
	*(*int64)(unsafe.Add(a, uint32(bI))) = base.I64_extend_i32_u(lY+68)<<32 | base.I64_extend_i32_u(bI+15)
	lZ = m.G1
	Fn217(m, lZ+3861, bI, lW+571508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	if uint32(aZ) < 9 {
		goto cu
	}
	Fn3231(m, b+40)
	a = m.M
cu:
	mb = *(*int32)(unsafe.Add(a, uint32(e)))
	if mb != 0 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	gi = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if gi != 0 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
cx:
	mh = m.G1
	mi = m.G1
	Fn296(m, mi+76155, 43, mh+593988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	Fn3230(m, b+104, b+44)
	a = m.M
	goto N
cs:
	ma = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ma
	sp = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = sp
	sq = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = sq
	sr = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = sr
	goto N
cq:
	gg = 0
	goto cr
cy:
	sv = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = sv
	sw = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = sw
	sx = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = sx
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = db
	if db != 12 {
		goto cz
	}
	gl = b + 44
	mj = int32(*(*uint16)(unsafe.Add(a, uint32(gl)+4)))
	*(*uint16)(unsafe.Add(a, uint32(b)+140)) = uint16(mj)
	mk = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = mk
	Fn3231(m, b+40)
	a = m.M
	ml = int32(*(*uint16)(unsafe.Add(a, uint32(b)+140)))
	*(*uint16)(unsafe.Add(a, uint32(e)+20)) = uint16(ml)
	mm = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = mm
	gm = 0
	gn = *(*int32)(unsafe.Add(a, uint32(l3)))
	if gn < gm {
		goto cA
	}
	gp = 1
cB:
	switch gp {
	default:
	case 1:
		goto cC
	case 2:
		goto cD
	}
	mv = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bN = gm
	bO = eu
	bP = mv
n:
	aQ = m.Env.Malloc(m, int32(28))
	a = m.M
	if aQ == 0 {
		goto cE
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(aQ)+24)) = q
	sy = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(aQ)+16)) = sy
	sz = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = sz
	sA = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(aQ))) = sA
	gq = 1
	mw = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if mw == gq {
		goto cF
	}
	gt = 0
	gu = eu
cG:
	gv = *(*int32)(unsafe.Add(a, uint32(q)+44))
	my = int32(*(*uint8)(unsafe.Add(a, uint32(q)+48)))
	mz = *(*int32)(unsafe.Add(a, uint32(q)+40))
	mA = *(*int32)(unsafe.Add(a, uint32(q)+36))
	mB = *(*int32)(unsafe.Add(a, uint32(q)+32))
	mC = *(*int32)(unsafe.Add(a, uint32(q)+28))
	mD = *(*int32)(unsafe.Add(a, uint32(q)+24))
	mE = *(*int32)(unsafe.Add(a, uint32(q)+12))
	mF = *(*int32)(unsafe.Add(a, uint32(q)+8))
	mG = *(*int32)(unsafe.Add(a, uint32(q)+4))
	mH = *(*int32)(unsafe.Add(a, uint32(q)))
	o = m.Env.Malloc(m, int32(52))
	a = m.M
	if o == 0 {
		goto cH
	}
	mI = 0
	*(*uint16)(unsafe.Add(a, uint32(o)+49)) = uint16(mI)
	*(*uint8)(unsafe.Add(a, uint32(o)+48)) = uint8(my)
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = mz
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = mA
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = mB
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = mC
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = mD
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = gu
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = gt
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = mE
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = mF
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = mG
	*(*int32)(unsafe.Add(a, uint32(o))) = mH
	gw = gv + 1
	if gw != 0 {
		goto cI
	}
	gx = -1
cJ:
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = gx
	gy = o
	gz = aQ
	gA = bN
	gB = bO
	gC = bP
	gD = gv
	gE = 5
cK:
	mJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if mJ != 0 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	dd = *(*int32)(unsafe.Add(a, uint32(e)+12))
	mK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if dd != mK {
		goto O
	}
	bQ = 4
	bR = e + bQ
	mL = m.G0
	aA = mL - 16
	m.G0 = aA
	gF = *(*int32)(unsafe.Add(a, uint32(bR)))
	mM = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	gG = gF << 1
	if uint32(bQ) < uint32(gG) {
		goto cM
	}
	de = bQ
cN:
	Fn3691(m, aA+bQ, gF, mM, de, 4, 28)
	a = m.M
	mN = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if mN != 1 {
		goto cO
	}
	mO = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	mP = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	Fn257(m, mO, mP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	gj = -1
	gk = gi + gj
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = gk
	mg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bL = mg + gk*28
	db = *(*int32)(unsafe.Add(a, uint32(bL)))
	ss = *(*int64)(unsafe.Add(a, uint32(bL)+20))
	st = *(*int64)(unsafe.Add(a, uint32(bL)+12))
	su = *(*int64)(unsafe.Add(a, uint32(bL)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = su
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = st
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ss
	if db != gj {
		goto cy
	}
	goto cx
cv:
	mc = m.G1
	md = m.G0
	bK = md - 16
	m.G0 = bK
	me = m.G2
	*(*int64)(unsafe.Add(a, uint32(bK))) = base.I64_extend_i32_u(me+68)<<32 | base.I64_extend_i32_u(bK+15)
	mf = m.G1
	Fn217(m, mf+3861, bK, mc+571508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	mW = m.G1
	mX = m.G0
	bS = mX - 16
	m.G0 = bS
	mY = m.G2
	*(*int64)(unsafe.Add(a, uint32(bS))) = base.I64_extend_i32_u(mY+68)<<32 | base.I64_extend_i32_u(bS+15)
	mZ = m.G1
	Fn217(m, mZ+3861, bS, mW+571524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	Fn2746(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cE:
	Fn2746(m, 28, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cP:
	Fn194(m, 1, af)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	mT = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_u(mT+357)<<32 | base.I64_extend_i32_u(b+40)
	gI = m.G1
	mU = m.G0
	ag = mU - 32
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = b + 136
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = gI + 2442
	mV = 1
	*(*uint16)(unsafe.Add(a, uint32(ag)+28)) = uint16(mV)
	*(*int32)(unsafe.Add(a, uint32(ag)+24)) = gI + 534652
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = ag + 12
	Fn2771(m, ag+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cD:
	mo = *(*int32)(unsafe.Add(a, uint32(b)+128))
	mp = *(*int32)(unsafe.Add(a, uint32(b)+124))
	mq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	mr = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ms = *(*int32)(unsafe.Add(a, uint32(b)+112))
	mt = *(*int32)(unsafe.Add(a, uint32(b)+108))
	mu = *(*int32)(unsafe.Add(a, uint32(b)+104))
	gy = mo
	gz = mt
	gA = mr
	gB = mq
	gC = ms
	gD = mp
	gE = mu
	goto cK
cC:
	dc = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	af = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if af != 0 {
		goto cQ
	}
	bN = 1
	bO = af
	bP = dc
	goto n
cA:
	gp = gn ^ -2147483648
	goto cB
cQ:
	mn = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	bM = m.Env.Malloc(m, af)
	a = m.M
	if bM == 0 {
		goto cP
	}
	if af == 0 {
		bN = bM
		bO = af
		bP = dc
		goto n
	}
	base.MemoryCopy(m, bM, mn, af)
	bN = bM
	bO = af
	bP = dc
	goto n
cF:
	mx = *(*int32)(unsafe.Add(a, uint32(q)+20))
	gr = mx + 1
	if gr != 0 {
		goto cR
	}
	gs = -1
cS:
	gt = gq
	gu = gs
	goto cG
cR:
	gs = gr
	goto cS
cI:
	gx = gw
	goto cJ
O:
	mR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aB = mR + dd*28
	*(*int32)(unsafe.Add(a, uint32(aB)+24)) = gy
	*(*int32)(unsafe.Add(a, uint32(aB)+20)) = gD
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = gB
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = gA
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = gC
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = gz
	*(*int32)(unsafe.Add(a, uint32(aB))) = gE
	gH = 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dd + gH
	mS = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = mS + gH
	goto a
cM:
	de = gG
	goto cN
cO:
	mQ = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	*(*int32)(unsafe.Add(a, uint32(bR))) = de
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = mQ
	m.G0 = aA + 16
	goto O
cT:
	sE = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = sE
	sF = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = sF
	sG = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = sG
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a0
	gM = a0 + -7
	if uint32(a0) < uint32(gM) {
		goto cU
	}
	gN = gM
cV:
	switch gN {
	case 0:
		goto cW
	case 1:
		goto cX
	default:
	}
	m8 = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = base.I64_extend_i32_u(m8+357)<<32 | base.I64_extend_i32_u(b+40)
	gO = m.G1
	m9 = m.G0
	ah = m9 - 32
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = gO + 2398
	na = 1
	*(*uint16)(unsafe.Add(a, uint32(ah)+28)) = uint16(na)
	*(*int32)(unsafe.Add(a, uint32(ah)+24)) = gO + 534636
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = ah + 12
	Fn2771(m, ah+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	gK = -1
	gL = gJ + gK
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = gL
	m5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bU = m5 + gL*28
	a0 = *(*int32)(unsafe.Add(a, uint32(bU)))
	sB = *(*int64)(unsafe.Add(a, uint32(bU)+20))
	sC = *(*int64)(unsafe.Add(a, uint32(bU)+12))
	sD = *(*int64)(unsafe.Add(a, uint32(bU)+4))
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = sD
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = sC
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = sB
	if a0 != gK {
		goto cT
	}
	goto aX
aV:
	m1 = m.G1
	m2 = m.G0
	bT = m2 - 16
	m.G0 = bT
	m3 = m.G2
	*(*int64)(unsafe.Add(a, uint32(bT))) = base.I64_extend_i32_u(m3+68)<<32 | base.I64_extend_i32_u(bT+15)
	m4 = m.G1
	Fn217(m, m4+3861, bT, m1+571508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	if uint32(a0) < 9 {
		goto cY
	}
	Fn3231(m, b+40)
	a = m.M
cY:
	nc = *(*int32)(unsafe.Add(a, uint32(h)))
	if nc != 0 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	gP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if gP != 0 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
c1:
	ni = m.G1
	nj = m.G1
	Fn296(m, nj+76155, 43, ni+593956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	Fn3230(m, b+104, b+44)
	a = m.M
	goto P
cW:
	nb = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = nb
	sH = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = sH
	sI = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = sI
	sJ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = sJ
	goto P
cU:
	gN = 0
	goto cV
c2:
	sN = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = sN
	sO = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = sO
	sP = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = sP
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = df
	if df != 11 {
		goto c3
	}
	Fn3231(m, b+40)
	a = m.M
	aR = 1
	gS = 3
	dg = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(dg) < uint32(gS) {
		goto c4
	}
	dh = dg + -3
c5:
	switch dh {
	default:
		aj = dh
		ak = aR
		al = aR
	case 1:
		goto c6
	case 2:
		goto c7
	case 3:
		goto c8
	}
h:
	no = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+64)))
	np = int32(*(*uint8)(unsafe.Add(a, uint32(h)+19)))
	G = m.Env.Malloc(m, int32(28))
	a = m.M
	if G == 0 {
		goto c9
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = di
	sQ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = sQ
	sR = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(G))) = sS
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G
	gX = 1
	nq = no ^ np&gX
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(nq)
	nr = *(*int32)(unsafe.Add(a, uint32(di)+8))
	if nr == gX {
		goto da
	}
	dk = aj
	bX = ak
	bY = al
Q:
	switch dk {
	case 0:
		goto db
	case 1:
		goto dc
	default:
	}
i:
	nu = Fn3508(m, b+40)
	a = m.M
	nv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = nv
	sT = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = sT
	sU = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = sU
	g4 = nu
	g5 = 4
dd:
	nz = *(*int32)(unsafe.Add(a, uint32(h)))
	if nz != 0 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	dm = *(*int32)(unsafe.Add(a, uint32(h)+12))
	nA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if dm != nA {
		goto R
	}
	bZ = 4
	b0 = h + bZ
	nB = m.G0
	aC = nB - 16
	m.G0 = aC
	g6 = *(*int32)(unsafe.Add(a, uint32(b0)))
	nC = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	g7 = g6 << 1
	if uint32(bZ) < uint32(g7) {
		goto df
	}
	dn = bZ
dg:
	Fn3691(m, aC+bZ, g6, nC, dn, 4, 28)
	a = m.M
	nD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if nD != 1 {
		goto dh
	}
	nE = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	nF = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	Fn257(m, nE, nF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c0:
	gQ = -1
	gR = gP + gQ
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = gR
	nh = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bW = nh + gR*28
	df = *(*int32)(unsafe.Add(a, uint32(bW)))
	sK = *(*int64)(unsafe.Add(a, uint32(bW)+20))
	sL = *(*int64)(unsafe.Add(a, uint32(bW)+12))
	sM = *(*int64)(unsafe.Add(a, uint32(bW)+4))
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = sM
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = sL
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = sK
	if df != gQ {
		goto c2
	}
	goto c1
cZ:
	nd = m.G1
	ne = m.G0
	bV = ne - 16
	m.G0 = bV
	nf = m.G2
	*(*int64)(unsafe.Add(a, uint32(bV))) = base.I64_extend_i32_u(nf+68)<<32 | base.I64_extend_i32_u(bV+15)
	ng = m.G1
	Fn217(m, ng+3861, bV, nd+571508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	nl = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_u(nl+357)<<32 | base.I64_extend_i32_u(b+40)
	gW = m.G1
	nm = m.G0
	ai = nm - 32
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = b + 136
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = gW + 2487
	nn = 1
	*(*uint16)(unsafe.Add(a, uint32(ai)+28)) = uint16(nn)
	*(*int32)(unsafe.Add(a, uint32(ai)+24)) = gW + 534668
	*(*int32)(unsafe.Add(a, uint32(ai)+20)) = ai + 12
	Fn2771(m, ai+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
di:
	nk = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aj = a1
	ak = nk
	al = aR
	goto h
S:
	aj = gU
	ak = gV
	al = 0
	goto h
c7:
	gU = 1
	gV = aR
	goto S
c6:
	gT = 0
	aj = gT
	ak = aR
	al = gT
	goto h
c8:
	a1 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	switch dg {
	default:
		aj = a1
		ak = a1
		al = aR
		goto h
	case 1:
		gU = a1
		gV = a1
		goto S
	case 2:
		goto di
	}
c4:
	dh = gS
	goto c5
T:
	m.Env.Free(m, G)
	a = m.M
	g4 = g2
	g5 = g3
	goto dd
dj:
	Fn2746(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c9:
	Fn2746(m, 28, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
da:
	ns = *(*int32)(unsafe.Add(a, uint32(di)+12))
	if ns != 0 {
		dk = aj
		bX = ak
		bY = al
		goto Q
	}
	dj = 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dj
	gY = 0
	gZ = base.B2i32(aj != gY)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gZ
	g0 = base.B2i32(ak != gY) | (al ^ dj)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g0
	dk = gZ
	bX = g0
	bY = dj
	goto Q
dk:
	sV = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = sV
	sW = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = sW
	nw = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = nw
	nx = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ny = *(*int32)(unsafe.Add(a, uint32(b)+104))
	g2 = nx
	g3 = ny
	goto T
dc:
	if bY == 0 {
		goto i
	}
	if bX == 1 {
		goto dk
	}
	goto i
db:
	if bY == 0 {
		goto i
	}
	if bX != 0 {
		goto i
	}
	z = m.Env.Malloc(m, int32(52))
	a = m.M
	if z == 0 {
		goto dj
	}
	es = 0
	*(*int64)(unsafe.Add(a, uint32(z)+20)) = es
	g1 = 1
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = g1
	jg = 1
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = jg
	*(*int64)(unsafe.Add(a, uint32(z))) = jg
	*(*int64)(unsafe.Add(a, uint32(z)+28)) = es
	*(*int64)(unsafe.Add(a, uint32(z)+36)) = es
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(z)+44)) = dl
	*(*uint8)(unsafe.Add(a, uint32(z)+50)) = uint8(dl)
	*(*uint16)(unsafe.Add(a, uint32(z)+48)) = uint16(g1)
	Fn3227(m, G)
	a = m.M
	Fn3713(m, G)
	a = m.M
	nt = *(*int32)(unsafe.Add(a, uint32(G)+24))
	m.Env.Free(m, nt)
	a = m.M
	g2 = z
	g3 = dl
	goto T
de:
	nK = m.G1
	nL = m.G0
	b1 = nL - 16
	m.G0 = b1
	nM = m.G2
	*(*int64)(unsafe.Add(a, uint32(b1))) = base.I64_extend_i32_u(nM+68)<<32 | base.I64_extend_i32_u(b1+15)
	nN = m.G1
	Fn217(m, nN+3861, b1, nK+571524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	nH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a2 = nH + dm*28
	sX = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(a2)+4)) = sX
	*(*int32)(unsafe.Add(a, uint32(a2))) = g5
	sY = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(a2)+12)) = sY
	nI = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(a2)+20)) = nI
	*(*int32)(unsafe.Add(a, uint32(a2)+24)) = g4
	g8 = 1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = dm + g8
	nJ = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = nJ + g8
	goto a
df:
	dn = g7
	goto dg
dh:
	nG = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	*(*int32)(unsafe.Add(a, uint32(b0))) = dn
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = nG
	m.G0 = aC + 16
	goto R
dl:
	tf = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = tf
	tg = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = tg
	th = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = th
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = do
	if do != 10 {
		goto dm
	}
	hq = b + 44
	ti = *(*int64)(unsafe.Add(a, uint32(hq)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ti
	tj = *(*int64)(unsafe.Add(a, uint32(hq)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = tj
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+112)))
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if oy&1 == 0 {
		goto U
	}
	t = b + 136
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(t)+12)))
	if oz != 0 {
		goto U
	}
	dt = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if dt == 0 {
		goto dn
	}
	cb = 0
	du = 1
	aE = dt
do:
	if uint32(aE) <= uint32(cb) {
		goto dp
	}
	dv = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hr = dv + du
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(hr+-1))))
	hs = 97
	if uint32(hs) < uint32(cc) {
		goto dq
	}
	dw = hs
dr:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(hr))))
	ht = 122
	if uint32(cd) < uint32(ht) {
		goto ds
	}
	dx = ht
dt:
	if uint32(dw) <= uint32(dx) {
		goto du
	}
	hy = dv
	a3 = aE
dv:
	hz = 65
	if uint32(hz) < uint32(cc) {
		goto dw
	}
	dz = hz
dx:
	hA = 90
	if uint32(cd) < uint32(hA) {
		goto dy
	}
	dA = hA
dz:
	if uint32(dz) <= uint32(dA) {
		goto dA
	}
	hG = a3
dB:
	hH = cb + 1
	if dt != hH {
		cb = hH
		du = du + 2
		aE = hG
		goto do
	}
dn:
	Fn3212(m, t)
	a = m.M
	oI = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+12)) = uint8(oI)
U:
	if ox&1 != 0 {
		goto dC
	}
dD:
	oN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	if oN == 0 {
		goto j
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if hJ == 0 {
		goto j
	}
	hK = *(*int32)(unsafe.Add(a, uint32(b)+140))
	hL = -1
	oO = int32(*(*int8)(unsafe.Add(a, uint32(hK+hJ<<1+hL))))
	if hL < oO {
		goto j
	}
	aS = l3 + 88
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ap != 0 {
		goto dE
	}
	tk = *(*int64)(unsafe.Add(a, uint32(aS)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = tk
	tl = *(*int64)(unsafe.Add(a, uint32(aS)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = tl
	tm = *(*int64)(unsafe.Add(a, uint32(aS)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = tm
	hP = 1
dF:
	tv = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = tv
	tw = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = tw
	tx = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = tx
	o5 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(o5)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hP
	*(*int32)(unsafe.Add(a, uint32(l0))) = ap
	o6 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if o6 == 0 {
		goto c
	}
	m.Env.Free(m, hK)
	a = m.M
	goto c
dG:
	s5 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = s5
	s6 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = s6
	s7 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = s7
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dp
	if dp != 9 {
		goto dH
	}
	hg = b + 44
	s8 = *(*int64)(unsafe.Add(a, uint32(hg)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s8
	s9 = *(*int64)(unsafe.Add(a, uint32(hg)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s9
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+112)))
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if n5&1 == 0 {
		goto V
	}
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+148)))
	if n6 != 0 {
		goto V
	}
	hh = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if hh == 0 {
		goto dI
	}
	dq = 4
	b6 = 0
dJ:
	hi = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if uint32(hi) <= uint32(b6) {
		goto dK
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	hj = n7 + dq
	n8 = *(*int32)(unsafe.Add(a, uint32(hj+-4)))
	n9 = *(*int32)(unsafe.Add(a, uint32(hj)))
	Fn3215(m, n8, n9, b+136)
	a = m.M
	hk = b6 + 1
	if hh != hk {
		dq = dq + 8
		b6 = hk
		goto dJ
	}
dI:
	Fn3211(m, b+136)
	a = m.M
	oa = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+148)) = uint8(oa)
V:
	if n4&1 == 0 {
		goto dL
	}
	Fn3710(m, b+136)
	a = m.M
dL:
	ta = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = ta
	tb = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = tb
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	Fn3712(m, b+40, b+104)
	a = m.M
	ob = *(*int32)(unsafe.Add(a, uint32(c)))
	if ob != 0 {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	dr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	oc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dr != oc {
		goto W
	}
	b7 = 4
	b8 = c + b7
	od = m.G0
	aD = od - 16
	m.G0 = aD
	hl = *(*int32)(unsafe.Add(a, uint32(b8)))
	oe = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	hm = hl << 1
	if uint32(b7) < uint32(hm) {
		goto dN
	}
	ds = b7
dO:
	Fn3691(m, aD+b7, hl, oe, ds, 4, 28)
	a = m.M
	of = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if of != 1 {
		goto dP
	}
	og = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	oh = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	Fn257(m, og, oh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	n2 = m.G1
	n3 = m.G1
	Fn296(m, n3+76155, 43, n2+593924)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dQ:
	he = -1
	hf = hb + he
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = hf
	n1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b5 = n1 + hf*28
	dp = *(*int32)(unsafe.Add(a, uint32(b5)))
	s2 = *(*int64)(unsafe.Add(a, uint32(b5)+20))
	s3 = *(*int64)(unsafe.Add(a, uint32(b5)+12))
	s4 = *(*int64)(unsafe.Add(a, uint32(b5)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s4
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s3
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s2
	if dp != he {
		goto dG
	}
	goto X
aT:
	hc = -1
	hd = ha + hc
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = hd
	nY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b4 = nY + hd*28
	do = *(*int32)(unsafe.Add(a, uint32(b4)))
	sZ = *(*int64)(unsafe.Add(a, uint32(b4)+20))
	s0 = *(*int64)(unsafe.Add(a, uint32(b4)+12))
	s1 = *(*int64)(unsafe.Add(a, uint32(b4)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s1
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = sZ
	if do != hc {
		goto dl
	}
	goto aU
B:
	nT = *(*int32)(unsafe.Add(a, uint32(c)))
	if nT != 0 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	hb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if hb != 0 {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto X
aS:
	nP = m.G1
	nQ = m.G0
	b2 = nQ - 16
	m.G0 = b2
	nR = m.G2
	*(*int64)(unsafe.Add(a, uint32(b2))) = base.I64_extend_i32_u(nR+68)<<32 | base.I64_extend_i32_u(b2+15)
	nS = m.G1
	Fn217(m, nS+3861, b2, nP+571508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dR:
	nU = m.G1
	nV = m.G0
	b3 = nV - 16
	m.G0 = b3
	nW = m.G2
	*(*int64)(unsafe.Add(a, uint32(b3))) = base.I64_extend_i32_u(nW+68)<<32 | base.I64_extend_i32_u(b3+15)
	nX = m.G1
	Fn217(m, nX+3861, b3, nU+571508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dM:
	ot = m.G1
	ou = m.G0
	ca = ou - 16
	m.G0 = ca
	ov = m.G2
	*(*int64)(unsafe.Add(a, uint32(ca))) = base.I64_extend_i32_u(ov+68)<<32 | base.I64_extend_i32_u(ca+15)
	ow = m.G1
	Fn217(m, ow+3861, ca, ot+571524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dK:
	op = m.G1
	oq = m.G0
	hp = 32
	an = oq - hp
	m.G0 = an
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = hi
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = b6
	or = m.G2
	jh = base.I64_extend_i32_u(or+hp) << 32
	*(*int64)(unsafe.Add(a, uint32(an)+24)) = jh | base.I64_extend_i32_u(an+8)
	*(*int64)(unsafe.Add(a, uint32(an)+16)) = jh | base.I64_extend_i32_u(an+12)
	os = m.G1
	Fn217(m, os+1375, an+16, op+534524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dH:
	om = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = base.I64_extend_i32_u(om+357)<<32 | base.I64_extend_i32_u(b+40)
	ho = m.G1
	on = m.G0
	am = on - 32
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = ho + 2345
	oo = 1
	*(*uint16)(unsafe.Add(a, uint32(am)+28)) = uint16(oo)
	*(*int32)(unsafe.Add(a, uint32(am)+24)) = ho + 534700
	*(*int32)(unsafe.Add(a, uint32(am)+20)) = am + 12
	Fn2771(m, am+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	oj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b9 = oj + dr*28
	ok = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b9)+24)) = ok
	tc = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b9)+16)) = tc
	td = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b9)+8)) = td
	te = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b9))) = te
	hn = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dr + hn
	ol = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ol + hn
	goto a
dN:
	ds = hm
	goto dO
dP:
	oi = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ds
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = oi
	m.G0 = aD + 16
	goto W
dC:
	Fn3709(m, b+136)
	a = m.M
	goto dD
dm:
	oK = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = base.I64_extend_i32_u(oK+357)<<32 | base.I64_extend_i32_u(b+40)
	hI = m.G1
	oL = m.G0
	ao = oL - 32
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = hI + 2295
	oM = 1
	*(*uint16)(unsafe.Add(a, uint32(ao)+28)) = uint16(oM)
	*(*int32)(unsafe.Add(a, uint32(ao)+24)) = hI + 534684
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = ao + 12
	Fn2771(m, ao+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dp:
	oJ = m.G1
	Fn234(m, cb, aE, oJ+534524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
du:
	hu = -32
	oA = dx + hu
	oB = dw + hu
	oC = *(*int32)(unsafe.Add(a, uint32(t)))
	if aE != oC {
		dy = dv
		goto dS
	}
	Fn3550(m, t)
	a = m.M
	oD = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dy = oD
dS:
	hv = 1
	hw = aE + hv
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = hw
	hx = dy + aE<<(uint(hv)%32)
	*(*uint8)(unsafe.Add(a, uint32(hx)+1)) = uint8(oA)
	*(*uint8)(unsafe.Add(a, uint32(hx))) = uint8(oB)
	hy = dy
	a3 = hw
	goto dv
dq:
	dw = cc
	goto dr
ds:
	dx = cd
	goto dt
dA:
	hB = 32
	oE = dA + hB
	oF = dz + hB
	oG = *(*int32)(unsafe.Add(a, uint32(t)))
	if a3 != oG {
		hC = hy
		goto dT
	}
	Fn3550(m, t)
	a = m.M
	oH = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hC = oH
dT:
	hD = 1
	hE = a3 + hD
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = hE
	hF = hC + a3<<(uint(hD)%32)
	*(*uint8)(unsafe.Add(a, uint32(hF)+1)) = uint8(oE)
	*(*uint8)(unsafe.Add(a, uint32(hF))) = uint8(oF)
	hG = hE
	goto dB
dw:
	dz = cc
	goto dx
dy:
	dA = cd
	goto dz
dU:
	o1 = m.G1
	o2 = m.G0
	ch = o2 - 16
	m.G0 = ch
	o3 = m.G2
	*(*int64)(unsafe.Add(a, uint32(ch))) = base.I64_extend_i32_u(o3+68)<<32 | base.I64_extend_i32_u(ch+15)
	o4 = m.G1
	Fn217(m, o4+3861, ch, o1+571524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dV:
	Fn194(m, 1, ap)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	tq = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = tq
	tr = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = tr
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	Fn3712(m, b+40, b+104)
	a = m.M
	oQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if oQ != 0 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	dC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	oR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dC != oR {
		goto Y
	}
	ce = 4
	cf = c + ce
	oS = m.G0
	aF = oS - 16
	m.G0 = aF
	hM = *(*int32)(unsafe.Add(a, uint32(cf)))
	oT = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	hN = hM << 1
	if uint32(ce) < uint32(hN) {
		goto dW
	}
	dD = ce
dX:
	Fn3691(m, aF+ce, hM, oT, dD, 4, 28)
	a = m.M
	oU = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if oU != 1 {
		goto dY
	}
	oV = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	oW = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	Fn257(m, oV, oW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dE:
	oP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dB = Fn252(m, ap, 1)
	a = m.M
	if dB == 0 {
		goto dV
	}
	if ap == 0 {
		goto dZ
	}
	base.MemoryCopy(m, dB, oP, ap)
dZ:
	tn = *(*int64)(unsafe.Add(a, uint32(aS)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = tn
	to = *(*int64)(unsafe.Add(a, uint32(aS)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = to
	tp = *(*int64)(unsafe.Add(a, uint32(aS)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = tp
	if ap != -1 {
		hP = dB
		goto dF
	}
	goto j
Y:
	oY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cg = oY + dC*28
	oZ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(cg)+24)) = oZ
	ts = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(cg)+16)) = ts
	tt = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(cg)+8)) = tt
	tu = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(cg))) = tu
	hO = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dC + hO
	o0 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = o0 + hO
	goto a
dW:
	dD = hN
	goto dX
dY:
	oX = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	*(*int32)(unsafe.Add(a, uint32(cf))) = dD
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = oX
	m.G0 = aF + 16
	goto Y
A:
	Fn3702(m, b+40, l1, l3)
	a = m.M
	tJ = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = tJ
	tK = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = tK
	hT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if hT == -1 {
		goto d0
	}
	pe = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = pe
	tL = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = tL
	tM = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = tM
	tN = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = tN
	tO = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = tO
	*(*int32)(unsafe.Add(a, uint32(l0))) = hT
	goto c
aR:
	tE = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = tE
	tF = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = tF
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	a4 = b + 40
	Fn3712(m, a4, b+104)
	a = m.M
	o8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if o8 != 0 {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = -1
	dE = *(*int32)(unsafe.Add(a, uint32(k)+12))
	o9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if dE != o9 {
		goto d2
	}
	Fn3210(m, k+4)
	a = m.M
d2:
	pa = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ci = pa + dE*28
	pb = *(*int32)(unsafe.Add(a, uint32(a4)+24))
	*(*int32)(unsafe.Add(a, uint32(ci)+24)) = pb
	tG = *(*int64)(unsafe.Add(a, uint32(a4)+16))
	*(*int64)(unsafe.Add(a, uint32(ci)+16)) = tG
	tH = *(*int64)(unsafe.Add(a, uint32(a4)+8))
	*(*int64)(unsafe.Add(a, uint32(ci)+8)) = tH
	tI = *(*int64)(unsafe.Add(a, uint32(a4)))
	*(*int64)(unsafe.Add(a, uint32(ci))) = tI
	hS = 1
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = dE + hS
	pc = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = pc + hS
	goto a
d1:
	pd = m.G1
	Fn765(m, pd+571524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d0:
	tP = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = tP
	tQ = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = tQ
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	a5 = b + 40
	Fn3712(m, a5, b+104)
	a = m.M
	pf = *(*int32)(unsafe.Add(a, uint32(k)))
	if pf != 0 {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = -1
	dF = *(*int32)(unsafe.Add(a, uint32(k)+12))
	pg = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if dF != pg {
		goto d4
	}
	Fn3210(m, k+4)
	a = m.M
d4:
	ph = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cj = ph + dF*28
	pi = *(*int32)(unsafe.Add(a, uint32(a5)+24))
	*(*int32)(unsafe.Add(a, uint32(cj)+24)) = pi
	tR = *(*int64)(unsafe.Add(a, uint32(a5)+16))
	*(*int64)(unsafe.Add(a, uint32(cj)+16)) = tR
	tS = *(*int64)(unsafe.Add(a, uint32(a5)+8))
	*(*int64)(unsafe.Add(a, uint32(cj)+8)) = tS
	tT = *(*int64)(unsafe.Add(a, uint32(a5)))
	*(*int64)(unsafe.Add(a, uint32(cj))) = tT
	hU = 1
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = dF + hU
	pj = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = pj + hU
	goto a
d3:
	pk = m.G1
	Fn765(m, pk+571524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h4 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+50)) = uint8(h4)
	pl = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+48)) = uint16(pl)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = h4
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
	et = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = et
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = et
	*(*int64)(unsafe.Add(a, uint32(d))) = et
	pm = *(*int32)(unsafe.Add(a, uint32(u)))
	if pm != 0 {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = -1
	dJ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	pn = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if dJ != pn {
		goto Z
	}
	ct = 4
	cu = u + ct
	po = m.G0
	aG = po - 16
	m.G0 = aG
	h5 = *(*int32)(unsafe.Add(a, uint32(cu)))
	pp = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	h6 = h5 << 1
	if uint32(ct) < uint32(h6) {
		goto d6
	}
	dK = ct
d7:
	Fn3691(m, aG+ct, h5, pp, dK, 4, 28)
	a = m.M
	pq = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if pq != 1 {
		goto d8
	}
	pr = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	ps = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	Fn257(m, pr, ps)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	h2 = m.Env.Malloc(m, int32(52))
	a = m.M
	if h2 != 0 {
		j = cr
		d = h2
		goto b
	}
	Fn2746(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	cr = 8
	goto k
d9:
	if cl == 0 {
		goto ea
	}
	j = 64
	d = cl
	goto b
eb:
	if cm == 0 {
		goto ec
	}
	j = 128
	d = cm
	goto b
ed:
	if cn == 0 {
		goto ee
	}
	j = 1024
	d = cn
	goto b
ef:
	if co == 0 {
		goto eg
	}
	j = 2048
	d = co
	goto b
eh:
	if cp == 0 {
		goto ei
	}
	j = 16384
	d = cp
	goto b
z:
	cq = m.Env.Malloc(m, int32(52))
	a = m.M
	if aT&255 == 0 {
		goto ej
	}
	if cq == 0 {
		goto ek
	}
	j = 131072
	d = cq
	goto b
y:
	cp = m.Env.Malloc(m, int32(52))
	a = m.M
	if aT&255 == 0 {
		goto eh
	}
	if cp == 0 {
		goto el
	}
	j = 65536
	d = cp
	goto b
x:
	co = m.Env.Malloc(m, int32(52))
	a = m.M
	if aT&255 == 0 {
		goto ef
	}
	if co == 0 {
		goto em
	}
	j = 8192
	d = co
	goto b
w:
	cn = m.Env.Malloc(m, int32(52))
	a = m.M
	if aT&255 == 0 {
		goto ed
	}
	if cn == 0 {
		goto en
	}
	j = 4096
	d = cn
	goto b
v:
	cm = m.Env.Malloc(m, int32(52))
	a = m.M
	if aT&255 == 0 {
		goto eb
	}
	if cm == 0 {
		goto eo
	}
	j = 512
	d = cm
	goto b
u:
	cl = m.Env.Malloc(m, int32(52))
	a = m.M
	if aT&255 == 0 {
		goto d9
	}
	if cl == 0 {
		goto ep
	}
	j = 256
	d = cl
	goto b
eq:
	if ck&1 != 0 {
		goto aa
	}
	cr = 2
	goto k
er:
	h1 = 1
	if ck&h1 != 0 {
		goto aQ
	}
	cs = h1
	goto m
aN:
	h0 = ck & 1
	if h0 != 0 {
		goto es
	}
	dI = 2
et:
	if h0 == 0 {
		cr = dI
		goto k
	}
	if dG&1 != 0 {
		cr = dI
		goto k
	}
	goto aa
t:
	hX = m.Env.Malloc(m, int32(52))
	a = m.M
	if hX == 0 {
		goto eu
	}
	j = 2
	d = hX
	goto b
s:
	hW = m.Env.Malloc(m, int32(52))
	a = m.M
	if hW == 0 {
		goto ev
	}
	j = 1
	d = hW
	goto b
aM:
	switch hV {
	default:
		goto er
	case 1:
		goto eq
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto v
	case 6, 8:
		goto w
	case 7, 9:
		goto x
	case 10:
		goto y
	case 11:
		goto z
	}
ev:
	Fn2746(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eu:
	Fn2746(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	dH = 16
	goto aP
es:
	dI = 32
	goto et
ep:
	Fn2746(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eo:
	Fn2746(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
en:
	Fn2746(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
em:
	Fn2746(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
el:
	Fn2746(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ej:
	if cq == 0 {
		goto ew
	}
	j = 32768
	d = cq
	goto b
ek:
	Fn2746(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ew:
	Fn2746(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ei:
	Fn2746(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eg:
	Fn2746(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ee:
	Fn2746(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ec:
	Fn2746(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ea:
	Fn2746(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d5:
	pw = m.G1
	px = m.G0
	cv = px - 16
	m.G0 = cv
	py = m.G2
	*(*int64)(unsafe.Add(a, uint32(cv))) = base.I64_extend_i32_u(py+68)<<32 | base.I64_extend_i32_u(cv+15)
	pz = m.G1
	Fn217(m, pz+3861, cv, pw+571524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	pu = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dL = pu + dJ*28
	*(*int32)(unsafe.Add(a, uint32(dL)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(dL)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(dL))) = 3
	h7 = 1
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = dJ + h7
	pv = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = pv + h7
	goto a
d6:
	dK = h6
	goto d7
d8:
	pt = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	*(*int32)(unsafe.Add(a, uint32(cu))) = dK
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = pt
	m.G0 = aG + 16
	goto Z
ab:
	pQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if pQ != 0 {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = -1
	dW = *(*int32)(unsafe.Add(a, uint32(r)+12))
	pR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if dW != pR {
		goto ac
	}
	cz = 4
	cA = r + cz
	pS = m.G0
	aH = pS - 16
	m.G0 = aH
	in = *(*int32)(unsafe.Add(a, uint32(cA)))
	pT = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	io = in << 1
	if uint32(cz) < uint32(io) {
		goto ey
	}
	dX = cz
ez:
	Fn3691(m, aH+cz, in, pT, dX, 4, 28)
	a = m.M
	pU = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if pU != 1 {
		goto eA
	}
	pV = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	pW = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	Fn257(m, pV, pW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	pO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = pO
	ub = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = ub
	uc = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(v))) = uc
	ij = -1
	if dU == ij {
		il = dT
		im = ij
		goto ab
	}
	ik = dT
	dV = dU
	jl = jk
	goto aL
eB:
	Fn194(m, 1, 2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	pM = *(*int32)(unsafe.Add(a, uint32(b)+244))
	pN = *(*int32)(unsafe.Add(a, uint32(b)+248))
	il = pM
	im = pN
	goto ab
eC:
	cy = m.Env.Malloc(m, int32(2))
	a = m.M
	if cy == 0 {
		goto eB
	}
	*(*uint8)(unsafe.Add(a, uint32(cy)+1)) = uint8(aU)
	*(*uint8)(unsafe.Add(a, uint32(cy))) = uint8(aU)
	pL = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+348)) = uint8(pL)
	dS = 1
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = dS
	ii = b + 336
	Fn3212(m, ii)
	a = m.M
	Fn3709(m, ii)
	a = m.M
	t9 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = t9
	ua = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = ua
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dS
	Fn3712(m, b+244, b+40)
	a = m.M
	goto e
eD:
	Fn194(m, 1, 6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eE:
	Fn194(m, 4, 24)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eF:
	Fn194(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eG:
	Fn194(m, 1, 2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eH:
	Fn194(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eI:
	Fn194(m, 1, aW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eJ:
	if h8 == 0 {
		goto eC
	}
	cx = m.Env.Malloc(m, int32(6))
	a = m.M
	if cx == 0 {
		goto eD
	}
	pJ = 65294
	*(*uint16)(unsafe.Add(a, uint32(cx)+4)) = uint16(pJ)
	*(*int32)(unsafe.Add(a, uint32(cx))) = 202049792
	pK = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+148)) = uint8(pK)
	ih = 3
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ih
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ih
	Fn3212(m, b+136)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t7 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = t7
	t8 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = t8
	Fn3712(m, b+244, b+40)
	a = m.M
	goto e
eK:
	a6 = m.Env.Malloc(m, int32(24))
	a = m.M
	if a6 == 0 {
		goto eE
	}
	*(*int64)(unsafe.Add(a, uint32(a6)+16)) = 4785070309113870
	*(*int64)(unsafe.Add(a, uint32(a6)+8)) = 51539607563
	*(*int64)(unsafe.Add(a, uint32(a6))) = 38654705664
	ie = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+332)) = uint8(ie)
	ig = 3
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ig
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ig
	Fn3211(m, b+320)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ie
	t5 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = t5
	t6 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = t6
	Fn3712(m, b+244, b+40)
	a = m.M
	goto e
eL:
	dR = m.Env.Malloc(m, int32(8))
	a = m.M
	if dR == 0 {
		goto eF
	}
	jj = base.I64_extend_i32_u(aU) & 255
	*(*int64)(unsafe.Add(a, uint32(dR))) = jj<<32 | jj
	ib = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+316)) = uint8(ib)
	ic = 1
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ic
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ic
	id = b + 304
	Fn3211(m, id)
	a = m.M
	Fn3710(m, id)
	a = m.M
	t3 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = t3
	t4 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = t4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ib
	Fn3712(m, b+244, b+40)
	a = m.M
	goto e
eM:
	if cw&255 == 0 {
		goto eN
	}
	dO = m.Env.Malloc(m, int32(8))
	a = m.M
	if dO == 0 {
		goto eH
	}
	*(*int64)(unsafe.Add(a, uint32(dO))) = 4785070309113856
	h9 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+284)) = uint8(h9)
	ia = 1
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ia
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dO
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ia
	Fn3211(m, b+272)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h9
	tZ = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = tZ
	t0 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = t0
	Fn3712(m, b+244, b+40)
	a = m.M
	goto e
eO:
	pG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dN = Fn252(m, aW, 1)
	a = m.M
	if dN == 0 {
		goto eI
	}
	if aW == 0 {
		goto eP
	}
	base.MemoryCopy(m, dN, pG, aW)
eP:
	dT = dN
	dU = aW
	jk = 8589934592
	goto ad
l:
	if pC&1 != 0 {
		goto eM
	}
	h8 = pB & 1
	if cw&255 == 0 {
		goto eJ
	}
	if h8 != 0 {
		goto eK
	}
	if -1 < aU {
		goto eL
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aW != 0 {
		goto eO
	}
	ji = 8589934592
	goto aK
aI:
	if -1 < aU {
		goto l
	}
	goto r
aJ:
	pE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dM = Fn252(m, aV, 1)
	a = m.M
	if dM == 0 {
		goto eQ
	}
	if aV == 0 {
		goto eR
	}
	base.MemoryCopy(m, dM, pE, aV)
eR:
	dT = dM
	dU = aV
	jk = 4294967296
	goto ad
eQ:
	Fn194(m, 1, aV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eN:
	dP = m.Env.Malloc(m, int32(2))
	a = m.M
	if dP == 0 {
		goto eG
	}
	pH = 65280
	*(*uint16)(unsafe.Add(a, uint32(dP))) = uint16(pH)
	pI = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+300)) = uint8(pI)
	dQ = 1
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dQ
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dP
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dQ
	Fn3212(m, b+288)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dQ
	t1 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = t1
	t2 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = t2
	Fn3712(m, b+244, b+40)
	a = m.M
	goto e
ex:
	p1 = m.G1
	p2 = m.G0
	cB = p2 - 16
	m.G0 = cB
	p3 = m.G2
	*(*int64)(unsafe.Add(a, uint32(cB))) = base.I64_extend_i32_u(p3+68)<<32 | base.I64_extend_i32_u(cB+15)
	p4 = m.G1
	Fn217(m, p4+3861, cB, p1+571524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	pY = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a7 = pY + dW*28
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = im
	*(*int32)(unsafe.Add(a, uint32(a7))) = il
	uf = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(a7)+8)) = uf
	ug = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(a7)+16)) = ug
	pZ = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(a7)+24)) = pZ
	ip = 1
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = dW + ip
	p0 = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = p0 + ip
	goto a
ey:
	dX = io
	goto ez
eA:
	pX = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	*(*int32)(unsafe.Add(a, uint32(cA))) = dX
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = pX
	m.G0 = aH + 16
	goto ac
aB:
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+28)))
	if p8 != 4 {
		goto o
	}
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+29)))
	if p9&255 != 0 {
		goto o
	}
	if 255 < uint32(a8) {
		goto o
	}
	if -1 < base.I32_extend8_s(a8) {
		goto eS
	}
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(f)+23)))
	if qa == 0 {
		*(*uint8)(unsafe.Add(a, uint32(b)+45)) = uint8(a8)
		qb = 1
		*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(qb)
		goto g
	}
	qe = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	qf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn3714(m, b+40, qe, qf, l3+4)
	a = m.M
	iq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if iq == -1 {
		goto g
	}
	uh = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = uh
	ui = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ui
	uj = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = uj
	qg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = qg
	uk = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = uk
	*(*int32)(unsafe.Add(a, uint32(l0))) = iq
	goto c
eS:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a8
	qd = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(qd)
	goto g
o:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a8
	qc = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(qc)
	goto g
aC:
	l = base.I32_wrap_i64(int64(uint64(bb) >> 32))
	qB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if qB&1 != 0 {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
f:
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if i9 == -1 {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i9
	eo = b + 8
	up = *(*int64)(unsafe.Add(a, uint32(eo)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = up
	uq = *(*int64)(unsafe.Add(a, uint32(eo)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = uq
	ur = *(*int64)(unsafe.Add(a, uint32(eo)))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = ur
	cL = b + 40
	q8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if q8 != 0 {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	ep = *(*int32)(unsafe.Add(a, uint32(f)+12))
	q9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ep != q9 {
		goto eW
	}
	Fn3210(m, f+4)
	a = m.M
eW:
	ra = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cM = ra + ep*28
	rb = *(*int32)(unsafe.Add(a, uint32(cL)+24))
	*(*int32)(unsafe.Add(a, uint32(cM)+24)) = rb
	us = *(*int64)(unsafe.Add(a, uint32(cL)+16))
	*(*int64)(unsafe.Add(a, uint32(cM)+16)) = us
	ut = *(*int64)(unsafe.Add(a, uint32(cL)+8))
	*(*int64)(unsafe.Add(a, uint32(cM)+8)) = ut
	uu = *(*int64)(unsafe.Add(a, uint32(cL)))
	*(*int64)(unsafe.Add(a, uint32(cM))) = uu
	ja = 1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ep + ja
	rc = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = rc + ja
	goto a
ae:
	qA = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = qA + 1
	goto a
aE:
	iw = cC + -16
	d2 = *(*int32)(unsafe.Add(a, uint32(iw)))
	a9 = cC + -24
	qs = *(*int32)(unsafe.Add(a, uint32(a9)))
	if d2 != qs {
		goto af
	}
	qt = m.G0
	aJ = qt - 16
	m.G0 = aJ
	ix = *(*int32)(unsafe.Add(a, uint32(a9)))
	qu = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	iy = ix << 1
	iz = 8
	if uint32(iz) < uint32(iy) {
		goto eX
	}
	d3 = iz
eY:
	Fn2748(m, aJ+4, ix, qu, d3)
	a = m.M
	qv = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if qv != 1 {
		goto eZ
	}
	qw = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	qx = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	Fn257(m, qw, qx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	qr = *(*int32)(unsafe.Add(a, uint32(f)+8))
	d1 = qr + dZ*28
	iv = 1
	*(*int32)(unsafe.Add(a, uint32(d1)+12)) = iv
	*(*int32)(unsafe.Add(a, uint32(d1)+8)) = dY
	*(*int64)(unsafe.Add(a, uint32(d1))) = 4294967304
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dZ + iv
	goto ae
aF:
	d0 = iu
	goto aG
aH:
	qq = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	*(*int32)(unsafe.Add(a, uint32(cE))) = d0
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = qq
	m.G0 = aI + 16
	goto q
af:
	qz = *(*int32)(unsafe.Add(a, uint32(cC+-20)))
	*(*uint8)(unsafe.Add(a, uint32(qz+d2))) = uint8(ir)
	*(*int32)(unsafe.Add(a, uint32(iw))) = d2 + 1
	goto ae
eX:
	d3 = iy
	goto eY
eZ:
	qy = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	*(*int32)(unsafe.Add(a, uint32(a9))) = d3
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = qy
	m.G0 = aJ + 16
	goto af
eT:
	qC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	if qC == 0 {
		goto e0
	}
	qD = m.G1
	w = qD + 536124
	if uint64(bb) < 34170759806976 {
		goto e1
	}
	d4 = 1469
e2:
	iA = d4 + 734
	qE = *(*int32)(unsafe.Add(a, uint32(w+iA*12)))
	if uint32(l) < uint32(qE) {
		goto e3
	}
	d5 = iA
e4:
	iB = d5 + 367
	qF = *(*int32)(unsafe.Add(a, uint32(w+iB*12)))
	if uint32(l) < uint32(qF) {
		goto e5
	}
	d6 = iB
e6:
	iC = d6 + 184
	qG = *(*int32)(unsafe.Add(a, uint32(w+iC*12)))
	if uint32(l) < uint32(qG) {
		goto e7
	}
	d7 = iC
e8:
	iD = d7 + 92
	qH = *(*int32)(unsafe.Add(a, uint32(w+iD*12)))
	if uint32(l) < uint32(qH) {
		goto e9
	}
	d8 = iD
fa:
	iE = d8 + 46
	qI = *(*int32)(unsafe.Add(a, uint32(w+iE*12)))
	if uint32(l) < uint32(qI) {
		goto fb
	}
	d9 = iE
fc:
	iF = d9 + 23
	qJ = *(*int32)(unsafe.Add(a, uint32(w+iF*12)))
	if uint32(l) < uint32(qJ) {
		goto fd
	}
	ea = iF
fe:
	iG = ea + 11
	qK = *(*int32)(unsafe.Add(a, uint32(w+iG*12)))
	if uint32(l) < uint32(qK) {
		goto ff
	}
	eb = iG
fg:
	iH = eb + 6
	qL = *(*int32)(unsafe.Add(a, uint32(w+iH*12)))
	if uint32(l) < uint32(qL) {
		goto fh
	}
	ec = iH
fi:
	iI = ec + 3
	qM = *(*int32)(unsafe.Add(a, uint32(w+iI*12)))
	if uint32(l) < uint32(qM) {
		goto fj
	}
	ed = iI
fk:
	iJ = ed + 1
	qN = *(*int32)(unsafe.Add(a, uint32(w+iJ*12)))
	if uint32(l) < uint32(qN) {
		goto fl
	}
	ee = iJ
fm:
	iK = ee + 1
	qO = *(*int32)(unsafe.Add(a, uint32(w+iK*12)))
	if uint32(l) < uint32(qO) {
		goto fn
	}
	iL = iK
fo:
	qP = *(*int32)(unsafe.Add(a, uint32(w+iL*12)))
	if qP != l {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
		goto f
	}
	cJ = m.Env.Malloc(m, int32(8))
	a = m.M
	if cJ == 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(cJ)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(cJ))) = l
	q2 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+116)) = uint8(q2)
	i4 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i4
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i4
	Fn3211(m, b+104)
	a = m.M
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+116)))
	if q3 != 0 {
		goto fp
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if i5 == 0 {
		goto fq
	}
	cK = 0
	en = 4
fr:
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if uint32(i6) <= uint32(cK) {
		goto aw
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	i7 = q4 + en
	q5 = *(*int32)(unsafe.Add(a, uint32(i7+-4)))
	q6 = *(*int32)(unsafe.Add(a, uint32(i7)))
	Fn3215(m, q5, q6, b+104)
	a = m.M
	i8 = cK + 1
	if i5 != i8 {
		cK = i8
		en = en + 8
		goto fr
	}
fq:
	Fn3211(m, b+104)
	a = m.M
	q7 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+116)) = uint8(q7)
fp:
	un = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = un
	uo = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = uo
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	Fn3712(m, b+4, b+40)
	a = m.M
	goto f
e0:
	if uint64(bb) < 549755813888 {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
	goto f
e1:
	d4 = 0
	goto e2
e3:
	d5 = d4
	goto e4
e5:
	d6 = d5
	goto e6
e7:
	d7 = d6
	goto e8
e9:
	d8 = d7
	goto fa
fb:
	d9 = d8
	goto fc
fd:
	ea = d9
	goto fe
ff:
	eb = ea
	goto fg
fh:
	ec = eb
	goto fi
fj:
	ed = ec
	goto fk
fl:
	ee = ed
	goto fm
fn:
	iL = ee
	goto fo
fs:
	if 25 < uint32(l&95+-65) {
		goto ft
	}
	cF = m.Env.Malloc(m, int32(2))
	a = m.M
	if cF == 0 {
		goto ay
	}
	*(*uint8)(unsafe.Add(a, uint32(cF)+1)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(cF))) = uint8(l)
	qQ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+116)) = uint8(qQ)
	iM = 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = iM
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = iM
	s = b + 104
	Fn3212(m, s)
	a = m.M
	qR = int32(*(*uint8)(unsafe.Add(a, uint32(s)+12)))
	if qR != 0 {
		goto fu
	}
	ef = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if ef == 0 {
		goto fv
	}
	cG = 0
	eg = 1
	aK = ef
fw:
	if uint32(aK) <= uint32(cG) {
		goto fx
	}
	eh = *(*int32)(unsafe.Add(a, uint32(s)+4))
	iN = eh + eg
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(iN+-1))))
	iO = 97
	if uint32(iO) < uint32(cH) {
		goto fy
	}
	ei = iO
fz:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(iN))))
	iP = 122
	if uint32(cI) < uint32(iP) {
		goto fA
	}
	ej = iP
fB:
	if uint32(ei) <= uint32(ej) {
		goto fC
	}
	iU = eh
	ba = aK
fD:
	iV = 65
	if uint32(iV) < uint32(cH) {
		goto fE
	}
	el = iV
fF:
	iW = 90
	if uint32(cI) < uint32(iW) {
		goto fG
	}
	em = iW
fH:
	if uint32(el) <= uint32(em) {
		goto fI
	}
	i2 = ba
fJ:
	i3 = cG + 1
	if ef != i3 {
		cG = i3
		eg = eg + 2
		aK = i2
		goto fw
	}
fv:
	Fn3212(m, s)
	a = m.M
	q0 = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+12)) = uint8(q0)
fu:
	ul = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = ul
	um = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = um
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Fn3712(m, b+4, b+40)
	a = m.M
	goto f
ft:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
	goto f
fx:
	q1 = m.G1
	Fn234(m, cG, aK, q1+534524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fC:
	iQ = -32
	qS = ej + iQ
	qT = ei + iQ
	qU = *(*int32)(unsafe.Add(a, uint32(s)))
	if aK != qU {
		ek = eh
		goto fK
	}
	Fn3550(m, s)
	a = m.M
	qV = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ek = qV
fK:
	iR = 1
	iS = aK + iR
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = iS
	iT = ek + aK<<(uint(iR)%32)
	*(*uint8)(unsafe.Add(a, uint32(iT)+1)) = uint8(qS)
	*(*uint8)(unsafe.Add(a, uint32(iT))) = uint8(qT)
	iU = ek
	ba = iS
	goto fD
fy:
	ei = cH
	goto fz
fA:
	ej = cI
	goto fB
fI:
	iX = 32
	qW = em + iX
	qX = el + iX
	qY = *(*int32)(unsafe.Add(a, uint32(s)))
	if ba != qY {
		iY = iU
		goto fL
	}
	Fn3550(m, s)
	a = m.M
	qZ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	iY = qZ
fL:
	iZ = 1
	i0 = ba + iZ
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = i0
	i1 = iY + ba<<(uint(iZ)%32)
	*(*uint8)(unsafe.Add(a, uint32(i1)+1)) = uint8(qW)
	*(*uint8)(unsafe.Add(a, uint32(i1))) = uint8(qX)
	i2 = i0
	goto fJ
fE:
	el = cH
	goto fF
fG:
	em = cI
	goto fH
eU:
	Fn3715(m, f, l)
	a = m.M
	goto a
eV:
	rd = m.G1
	Fn765(m, rd+571524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var fC, n0, b, n1, n2, n3, fD, fE, n4, fF, aP, n5, n6, n7, n8, n9 int32
	var fG, dr, fH, oa, ds, bZ, fI, fJ, bx, fK, dt, fL, ob, oc, fM, od int32
	var fN, fO, oe, fP, fQ, of, og, oh, fR, du, fS, b0, fT, fU, oi, oj int32
	var fV, dv, fW, ok, fX, ol, fY, fZ, dw, f0, om, on, oo, op, dx, dy int32
	var oq, or, os, be, ot, b1, ou, aQ, dz, f1, ov, f2, dA, ow, ox, oy int32
	var oz, oA, f3, f4, f5, oB, oC, f6, oD, dB, oE, dC, dD, f7, f8, f9 int32
	var ga, oF, gb, oG, gc, oH, oI, oJ, oK, b2, oL, oM, oN, oO, b3, oP int32
	var oQ, b4, gd, dE, b5, dF, oR, oS, b6, oT, b7, oU, aR, dG, ge, oV int32
	var gf, dH, oW, oX, oY, oZ, gg, gh, o0, o1, o2, gi, o3, dI, gj, gk int32
	var o4, o5, J, o6, b8, o7, aS, dJ, gl, o8, gm, dK, o9, pa, pb, pc int32
	var gn, aT, pd, gp, gq, pe, gr, pf, pg, gs, ph, b9, pi, aU, dL, gt int32
	var pj, gu, dM, pk, pl, pm, pn, po, gv, gw, pp, pq, gx, pr, ps, gy int32
	var pt, pu, gz, pv, pw, px, py, gA, pz, pA, pB, pC, gB, pD, pE, pF int32
	var pG, gC, pH, pI, aV, dN, gD, gE, pJ, pK, pL, pM, gF, pN, pO, pP int32
	var pQ, gG, pR, pS, gH, pT, pU, ca, pV, pW, pX, pY, cb, pZ, p0, p1 int32
	var p2, cc, p3, p4, bf, p5, p6, gI, p7, gJ, by, dO, bg, dP, p8, gK int32
	var p9, y, qa, qb, gL, dQ, qc, qd, dR, qe, qf, gM, qg, gN, gO, qh int32
	var gP, qi, qj, A, gQ, z, K, gR, qk, gS, ql, gT, qm, gU, qn, gV int32
	var qo, gW, qp, gX, qq, L, qr, qs, gY, l, cd, gZ, qt, aW, dS, g0 int32
	var dT, g1, qu, g2, dU, dV, qv, qw, qx, qy, dW, dX, g3, g4, g5, g6 int32
	var g7, d, f, ce, qz, cf, cg, dY, g8, g9, ha, p, ch, dZ, ci, qA int32
	var hb, hc, hd, qB, r, cj, he, qC, ck, qD, qE, s, cl, d0, d1, d2 int32
	var bh, d3, bz, d4, hf, d5, hg, qF, g, qG, hh, t, B, qH, qI, i int32
	var qJ, cm, bA, qK, cn, bi, co, bB, hi, cp, hj, d6, d7, cq, hk, bj int32
	var cr, qL, j, aX, aY, qM, cs, bC, qN, ct, bk, cu, bD, hl, cv, hm int32
	var d8, d9, cw, hn, bl, cx, ea, ho, cy, hp, hq, qO, qP, qQ, hr, cz int32
	var eb, hs, ht, qR, hu, n, hv, hw, qS, qT, qU, bE, N, hx, ec, bF int32
	var hy, hz, ed, hA, ee, qV, cA, hB, hC, qW, hD, cB, hE, hF, qX, hG int32
	var qY, ef, hH, hI, hJ, eg, qZ, q0, aZ, eh, hK, q1, hL, ei, q2, q3 int32
	var q4, q5, q6, hM, q7, q8, hN, O, q9, ra, rb, rc, hO, P, rd, re int32
	var hP, rf, Q, rg, hQ, ej, rh, ri, a0, ek, hR, rj, hS, el, rk, rl int32
	var rm, rn, ro, hT, hU, hV, em, en, eo, bm, hW, rp, hX, hY, rq, rr int32
	var hZ, R, rs, rt, h0, ru, rv, bG, rw, h1, h2, rx, ry, bH, rz, h3 int32
	var rA, rB, h4, S, rC, rD, h5, h6, ep, bI, h7, h8, cC, eq, er, h9 int32
	var ia, es, et, eu, ib, ev, rE, C, ic, id, rF, ie, bJ, bK, rG, rH int32
	var rI, rJ, ig, rK, T, rL, rM, rN, cD, rO, rP, rQ, rR, cE, rS, rT int32
	var c, cF, bn, rU, ih, ii, ij, rV, cG, ik, il, im, in, rW, cH, io int32
	var ip, iq, ir, U, is, it, cI, iu, iv, k, h, e, v, rX, ew, cJ int32
	var iw, rY, cK, rZ, ix, r0, iy, iz, cL, r1, r2, cM, iA, r3, cN, r4 int32
	var iB, r5, iC, r6, iD, ex, bL, r7, r8, cO, r9, a1, ey, iE, sa, iF int32
	var ez, sb, sc, sd, se, iG, iH, iI, sf, sg, sh, iJ, V, si, sj, sk int32
	var cP, eA, sl, sm, sn, so, sp, iK, W, sq, sr, iL, ss, bo, st, iM int32
	var su, eB, sv, D, iN, iO, sw, sx, sy, iP, X, sz, sA, iQ, sB, bp int32
	var sC, iR, sD, iS, cQ, sE, sF, sG, iT, Y, sH, sI, sJ, sK, sL, cR int32
	var sM, a2, eC, iU, sN, iV, eD, sO, sP, sQ, sR, iW, iX, iY, sS, sT int32
	var sU, sV, sW, iZ, Z, sX, sY, sZ, cS, eE, s0, s1, s2, s3, s4, i0 int32
	var aa, s5, s6, s7, s8, i1, ab, s9, ta, tb, tc, td, i2, ac, te, tf int32
	var tg, th, ti, cT, tj, a3, eF, i3, tk, i4, eG, tl, tm, tn, to, tp int32
	var eH, i5, i6, tq, tr, ts, tt, tu, i7, ad, tv, tw, tx, bM, bq, eI int32
	var i8, i9, eJ, cU, bN, ty, tz, ja, jb, tA, jc, tB, eK, eL, jd, je int32
	var tC, jf, tD, tE, tF, tG, tH, tI, jg, ae, tJ, tK, tL, tM, jh, af int32
	var tN, tO, tP, tQ, tR, ji, ag, tS, tT, tU, tV, tW, jj, ah, tX, tY int32
	var tZ, t0, t1, t2, jk, ai, t3, t4, t5, t6, t7, t8, t9, ua, eM, ub int32
	var E, jl, jm, uc, jn, ud, ue, jo, aj, uf, ug, jp, uh, ui, jq, ak int32
	var uj, uk, eN, ul, um, jr, al, un, uo, q, u, js, bO, jt, cV, br int32
	var ju, up, cW, uq, ur, jv, am, us, ut, bP, bQ, uu, uv, uw, ux, jw int32
	var eO, jx, jy, uy, uz, bs, bR, uA, uB, uC, uD, jz, eP, uE, uF, uG int32
	var uH, jA, an, uI, uJ, uK, uL, jB, ao, uM, uN, uO, uP, jC, ap, uQ int32
	var uR, uS, uT, jD, aq, uU, uV, jE, uW, uX, jF, ar, uY, uZ, jG, eQ int32
	var jH, jI, o, u0, jJ, u1, cX, jK, eR, u2, jL, jM, u3, cY, jN, eS int32
	var u4, jO, jP, u5, cZ, jQ, eT, u6, jR, eU, u7, u8, jS, as, u9, va int32
	var vb, vc, jT, at, vd, ve, vf, vg, jU, au, vh, vi, eV, vj, vk, jV int32
	var av, vl, vm, vn, vo, jW, aw, vp, vq, eW, vr, vs, jX, ax, vt, vu int32
	var vv, eX, vw, vx, jY, ay, vy, vz, eY, vA, vB, jZ, az, vC, vD, vE int32
	var vF, vG, vH, j0, eZ, vI, e0, vJ, j1, vK, j2, c0, e1, vL, j3, j4 int32
	var c1, c2, j5, j6, j7, e2, j8, w, j9, x, vM, c3, bS, bT, vN, ka int32
	var vO, c4, kb, kc, kd, ke, kf, kg, kh, ki, bU, bV, vP, kj, vQ, c5 int32
	var kk, kl, km, kn, ko, kp, kq, kr, vR, e3, bW, e4, c6, ks, vS, e5 int32
	var vT, kt, c7, vU, vV, ku, e6, kv, vW, vX, c8, vY, a4, e7, kw, vZ int32
	var kx, e8, ky, v0, v1, v2, v3, v4, kz, kA, kB, v5, v6, aA, F, G int32
	var aB, a5, H, v7, c9, I, kC, da, v8, kD, kE, v9, aC, wa, bt, aD int32
	var wb, wc, wd, kF, aE, we, wf, wg, bu, db, kG, wh, a6, e9, kH, fa int32
	var kI, wi, kJ, fb, fc, wj, wk, wl, wm, wn, wo, dc, dd, kK, fd, fe int32
	var kL, wp, kM, wq, wr, ws, wt, de, wu, a7, ff, kN, wv, kO, fg, kP int32
	var ww, wx, wy, wz, kQ, kR, wA, wB, wC, kS, aF, wD, wE, wF, wG, kT int32
	var aG, wH, wI, a8, aH, aI, aJ, aK, kU, wJ, wK, wL, wM, kV, aL, wN int32
	var wO, wP, wQ, kW, aM, wR, wS, wT, wU, kX, aN, wV, wW, wX, kY, kZ int32
	var k0, k1, wY, k2, k3, wZ, df, w0, w1, w2, w3, w4, w5, w6, a9, ba int32
	var bb, w7, aO int32
	var w8, w9, xa, xb, xc, xd, xe, xf, xg, xh, xi, xj, xk, xl, xm, xn int64
	var xo, xp, xq, xr, xs, xt, xu, xv, xw, xx, xy, xz, xA, xB, xC, xD int64
	var xE, xF, xG, xH, xI, xJ, xK, xL, xM, xN, xO, xP, xQ, xR, xS, xT int64
	var xU, xV, xW, xX, xY, xZ, x0, x1, x2, x3, x4, x5, x6, x7, x8, x9 int64
	var ya, yb, yc, yd, ye, yf, yg, k4, k5, dg, bv, k6, k7, bX, k8, fh int64
	var fi, fj, k9, yh, fk, yi, fl, yj, la, yk, fm, yl, ym, lb, lc, ld int64
	var yn, le, lf, lg, lh, li, lj, yo, yp, yq, yr, fn, lk, ll, lm, ln int64
	var lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, ys, fo, yt, fp int64
	var yu, lA, yv, fq, yw, fr, yx, lB, yy, fs, yz, yA, lC, lD, lE, yB int64
	var lF, lG, lH, lI, lJ, lK, yC, yD, yE, yF, ft, lL, lM, lN, lO, lP int64
	var lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l4, yG, fu, yH, fv, yI int64
	var l5, yJ, yK, l6, yL, l7, dh, yM, l8, l9, di, ma, yN, mb, bc, mc int64
	var md, dj, me, mf, mg, mh, dk, mi, mj, mk, ml, mm, mn, mo, mp, mq int64
	var mr, ms, mt, mu, mv, mw, mx, my, mz, mA, fw, mB, mC, dl, mD, fx int64
	var fy, mE, yO, mF, yP, yQ, yR, yS, mG, mH, dm, mI, mJ, dn, mK, bd int64
	var mL, mM, do, mN, mO, mP, mQ, dp, mR, mS, mT, mU, mV, mW, mX, mY int64
	var mZ, m0, m1, m2, m3, m4, m5, m6, m7, m8, m9, na, fz, nb, nc, bw int64
	var nd, dq, yT, ne, nf, fA, fB, ng, nh, ni, nj, bY, yU, yV, yW, yX int64
	var yY, yZ, nk, y0, nl, nm, nn, no, np, y1, nq, nr, ns, nt, y2, nu int64
	var nv, nw, nx, ny, y3, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ int64
	var nK, nL, nM, nN, nO, nP, nQ, y4, y5, y6, nR, nS, nT, nU, nV, nW int64
	var nX, nY, nZ, y7, y8, y9, za, zb, zc int64
	_, _, _ = qK, qN, qU
	fC = 0
	n0 = m.G0
	b = n0 - 1248
	m.G0 = b
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+11))))
	if n1&1 == fC {
		goto ak
	}
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+13))))
	if n2 != 2 {
		goto al
	}
ak:
	n3 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if n3 != 0 {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = 4294967295
	fD = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = fE
	if fD == fE {
		goto an
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	fF = fD
	aP = n4
ao:
	n5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	switch n5 + -2 {
	case 0:
		goto ap
	default:
	case 4:
		goto aq
	case 5:
		goto ar
	}
g:
	fG = fF + -1
	if fG != 0 {
		fF = fG
		aP = aP + 16
		goto ao
	}
an:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = dr
	fH = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dr
	if fH == dr {
		fO = fC
		goto as
	}
	oa = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	ds = 0
at:
	bZ = oa + ds*12
	fI = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	if fJ == 0 {
		goto au
	}
	bx = fI
	fK = fJ
av:
	dt = *(*int32)(unsafe.Add(a, uint32(bx)))
	if dt == 0 {
		goto t
	}
	fL = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = fL + -1
	if fL != 1 {
		goto t
	}
	ob = *(*int32)(unsafe.Add(a, uint32(bx)))
	oc = *(*int32)(unsafe.Add(a, uint32(bx+4)))
	Fn1414(m, ob, oc)
	a = m.M
t:
	fM = fK + -1
	if fM != 0 {
		bx = bx + 8
		fK = fM
		goto av
	}
au:
	od = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if od == 0 {
		goto aw
	}
	m.Env.Free(m, fI)
	a = m.M
aw:
	fN = ds + 1
	if fN != fH {
		ds = fN
		goto at
	}
	fO = bZ
as:
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = 0
	oe = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	fP = oe + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = fP
	if fP != 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+11))))
	of = fQ & 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+93)) = uint8(of)
	og = int32(*(*uint8)(unsafe.Add(a, uint32(l1+9))))
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(l1+8))))
	if oh != 0 {
		goto ay
	}
	fR = 10
az:
	*(*uint8)(unsafe.Add(a, uint32(l1)+94)) = uint8(fR)
	du = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = du
	fS = *(*int32)(unsafe.Add(a, uint32(l1)))
	if fS == 2 {
		goto aA
	}
	b0 = fS
aB:
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = b0
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(l1+10))))
	fU = 1
	oi = (base.B2i32(fT == 2) | fT) & fU
	*(*uint8)(unsafe.Add(a, uint32(l1)+92)) = uint8(oi)
	if b0 != fU {
		goto u
	}
	oj = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if uint32(oj<<4) <= uint32(du) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = du
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 0
	aO = b
c:
	m.G0 = aO + 1248
	return
v:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2 + dv
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	Fn3301(m, b+96, b+28)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dE == -3 {
		goto aC
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dE == -2 {
		goto aD
	}
	oR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = oR
	xg = *(*int64)(unsafe.Add(a, uint32(b)+148))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = xg
	xh = *(*int64)(unsafe.Add(a, uint32(b)+140))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = xh
	xi = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = xi
	xj = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = xj
	xk = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = xk
	xl = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = xl
	a9 = dE
	ba = dF
	bb = b5
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(l0))) = a9
	y7 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = y7
	y8 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = y8
	y9 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = y9
	za = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = za
	zb = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = zb
	zc = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = zc
	w7 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = w7
	aO = b
	goto c
aE:
	Fn194(m, 1, 2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	oN = m.G1
	oO = m.G0
	b3 = oO - 16
	m.G0 = b3
	oP = m.G2
	*(*int64)(unsafe.Add(a, uint32(b3))) = base.I64_extend_i32_u(oP+68)<<32 | base.I64_extend_i32_u(b3+15)
	oQ = m.G1
	Fn217(m, oQ+3861, b3, oN+526700)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	oJ = m.G1
	oK = m.G0
	b2 = oK - 16
	m.G0 = b2
	oL = m.G2
	*(*int64)(unsafe.Add(a, uint32(b2))) = base.I64_extend_i32_u(oL+68)<<32 | base.I64_extend_i32_u(b2+15)
	oM = m.G1
	Fn217(m, oM+3861, b2, oJ+526716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 40
	aO = b
	goto c
k:
	n9 = *(*int32)(unsafe.Add(a, uint32(aP+8)))
	m.Env.Free(m, n9)
	a = m.M
	goto g
ar:
	n8 = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	if n8 == 0 {
		goto g
	}
	goto k
aq:
	n7 = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	if n7 != 0 {
		goto k
	}
	goto g
ap:
	n6 = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	if n6 != 0 {
		goto k
	}
	goto g
ay:
	fR = og
	goto az
aA:
	b0 = 0
	goto aB
u:
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = fV
	dv = l3 << 2
	if l3 == fV {
		goto l
	}
	fW = l2 + 4
	ok = *(*int32)(unsafe.Add(a, uint32(l2)))
	fX = *(*int32)(unsafe.Add(a, uint32(ok)+24))
	if fQ != 1 {
		goto aF
	}
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(fX)+32)))
	if ol&2 == 0 {
		goto h
	}
	fY = dv + -4
	if fY == 0 {
		goto l
	}
	fZ = fY
	dw = fW
aG:
	f0 = fZ + -4
	om = *(*int32)(unsafe.Add(a, uint32(dw)))
	on = *(*int32)(unsafe.Add(a, uint32(om)+24))
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(on)+32)))
	if oo&2 == 0 {
		goto h
	}
	if f0 != 0 {
		fZ = f0
		dw = dw + 4
		goto aG
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	be = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	ot = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if be != ot {
		f3 = b0
		goto w
	}
	b1 = l1 + 52
	ou = m.G0
	aQ = ou - 16
	m.G0 = aQ
	dz = 4
	f1 = *(*int32)(unsafe.Add(a, uint32(b1)))
	ov = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	f2 = f1 << 1
	if uint32(dz) < uint32(f2) {
		goto aH
	}
	dA = dz
aI:
	Fn3157(m, aQ+dz, f1, ov, dA, 4, 16)
	a = m.M
	ow = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if ow != 1 {
		goto aJ
	}
	ox = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	oy = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	Fn257(m, ox, oy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	oI = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = oI + 1
	b4 = be
	gd = be
	goto v
h:
	dB = m.Env.Malloc(m, int32(2))
	a = m.M
	if dB == 0 {
		goto aE
	}
	oE = 65280
	*(*uint16)(unsafe.Add(a, uint32(dB))) = uint16(oE)
	dC = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+108)) = uint8(dC)
	dD = 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dD
	Fn3298(m, b+96)
	a = m.M
	w8 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = w8
	w9 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = w9
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dD
	f7 = b + 528
	Fn3299(m, f7, b+160)
	a = m.M
	Fn3300(m, b+880, l1, f7, dC, dC)
	a = m.M
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+888))
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+884))
	ga = *(*int32)(unsafe.Add(a, uint32(b)+880))
	if ga == -2 {
		goto aK
	}
	oF = *(*int32)(unsafe.Add(a, uint32(b)+940))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = oF
	xa = *(*int64)(unsafe.Add(a, uint32(b)+932))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = xa
	xb = *(*int64)(unsafe.Add(a, uint32(b)+924))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = xb
	xc = *(*int64)(unsafe.Add(a, uint32(b)+916))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = xc
	xd = *(*int64)(unsafe.Add(a, uint32(b)+908))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = xd
	xe = *(*int64)(unsafe.Add(a, uint32(b)+900))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = xe
	xf = *(*int64)(unsafe.Add(a, uint32(b)+892))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = xf
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f8
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f9
	*(*int32)(unsafe.Add(a, uint32(l0))) = ga
	gb = b + 528
	Fn3227(m, gb)
	a = m.M
	Fn3228(m, gb)
	a = m.M
	oG = *(*int32)(unsafe.Add(a, uint32(b)+552))
	m.Env.Free(m, oG)
	a = m.M
	aO = b
	goto c
aF:
	op = *(*int32)(unsafe.Add(a, uint32(fX)+28))
	if op&1 == 0 {
		goto h
	}
	dx = dv + -4
	dy = fW
aL:
	if dx == 0 {
		goto l
	}
	oq = *(*int32)(unsafe.Add(a, uint32(dy)))
	or = *(*int32)(unsafe.Add(a, uint32(oq)+24))
	os = *(*int32)(unsafe.Add(a, uint32(or)+28))
	if os&1 == 0 {
		goto h
	}
	dx = dx + -4
	dy = dy + 4
	goto aL
w:
	f4 = 1
	f5 = be + f4
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = f5
	oB = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(oB+be<<4))) = 0
	if f3 != f4 {
		goto x
	}
	oC = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	f6 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(oC+f5<<4) <= uint32(f6) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	oD = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = oD + 1
	aO = b
	goto c
aM:
	oA = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	f3 = oA
	goto w
aH:
	dA = f2
	goto aI
aJ:
	oz = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	*(*int32)(unsafe.Add(a, uint32(b1))) = dA
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = oz
	m.G0 = aQ + 16
	goto aM
aK:
	gc = b + 528
	Fn3227(m, gc)
	a = m.M
	Fn3228(m, gc)
	a = m.M
	oH = *(*int32)(unsafe.Add(a, uint32(b)+552))
	m.Env.Free(m, oH)
	a = m.M
	b4 = f8
	gd = f9
	goto v
y:
	if gJ != 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	dO = b + 880
	bg = l1 + 36
	dP = *(*int32)(unsafe.Add(a, uint32(bg)+24))
	if uint32(dP) <= uint32(b4) {
		goto aO
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(bg)+52))
	gK = 4
	p9 = *(*int32)(unsafe.Add(a, uint32(bg)+20))
	y = p9 + b4<<(uint(gK)%32)
	qa = *(*int32)(unsafe.Add(a, uint32(y)))
	switch qa {
	default:
		gO = gK
	case 2:
		goto aP
	case 4, 5:
		goto aQ
	case 6:
		goto aR
	case 7:
		goto aS
	case 8, 9:
		goto m
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(y+gO))) = by
m:
	*(*int32)(unsafe.Add(a, uint32(dO))) = -2
aU:
	qh = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	gP = qh + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = gP
	qi = *(*int32)(unsafe.Add(a, uint32(b)+880))
	if qi == -2 {
		goto aV
	}
	x9 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = x9
	ya = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = ya
	yb = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = yb
	yc = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = yc
	yd = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = yd
	ye = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ye
	yf = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = yf
	yg = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(l0))) = yg
	aO = b
	goto c
z:
	p7 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	gJ = p7
	by = gI
	goto y
f:
	p5 = *(*int32)(unsafe.Add(a, uint32(b)+888))
	p6 = *(*int32)(unsafe.Add(a, uint32(b)+884))
	a9 = bf
	ba = p6
	bb = p5
	goto e
aW:
	p1 = m.G1
	p2 = m.G0
	cc = p2 - 16
	m.G0 = cc
	p3 = m.G2
	*(*int64)(unsafe.Add(a, uint32(cc))) = base.I64_extend_i32_u(p3+68)<<32 | base.I64_extend_i32_u(cc+15)
	p4 = m.G1
	Fn217(m, p4+3861, cc, p1+529768)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	pX = m.G1
	pY = m.G0
	cb = pY - 16
	m.G0 = cb
	pZ = m.G2
	*(*int64)(unsafe.Add(a, uint32(cb))) = base.I64_extend_i32_u(pZ+68)<<32 | base.I64_extend_i32_u(cb+15)
	p0 = m.G1
	Fn217(m, p0+3861, cb, pX+529816)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	pT = m.G1
	pU = m.G0
	ca = pU - 16
	m.G0 = ca
	pV = m.G2
	*(*int64)(unsafe.Add(a, uint32(ca))) = base.I64_extend_i32_u(pV+68)<<32 | base.I64_extend_i32_u(ca+15)
	pW = m.G1
	Fn217(m, pW+3861, ca, pT+529736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	pS = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	gH = pS + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = gH
	gJ = gH
	by = b6
	goto y
aD:
	Fn3301(m, b+160, b+28)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if dI != -3 {
		goto aZ
	}
	gI = dF
	goto z
aC:
	oS = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if oS != 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	oT = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if b6 != oT {
		goto B
	}
	b7 = l1 + 52
	oU = m.G0
	aR = oU - 16
	m.G0 = aR
	dG = 4
	ge = *(*int32)(unsafe.Add(a, uint32(b7)))
	oV = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	gf = ge << 1
	if uint32(dG) < uint32(gf) {
		goto a0
	}
	dH = dG
a1:
	Fn3157(m, aR+dG, ge, oV, dH, 4, 16)
	a = m.M
	oW = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if oW != 1 {
		goto a2
	}
	oX = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	oY = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	Fn257(m, oX, oY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	gg = 1
	gh = b6 + gg
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = gh
	o0 = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(o0+b6<<4))) = 8
	o1 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if o1 != gg {
		goto A
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	gi = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(o2+gh<<4) <= uint32(gi) {
		goto A
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = o3 + 1
	a9 = 38
	ba = gi
	bb = fO
	goto e
a0:
	dH = gf
	goto a1
a2:
	oZ = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	*(*int32)(unsafe.Add(a, uint32(b7))) = dH
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = oZ
	m.G0 = aR + 16
	goto B
aZ:
	gj = *(*int32)(unsafe.Add(a, uint32(b)+168))
	gk = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if dI != -2 {
		o4 = *(*int32)(unsafe.Add(a, uint32(b)+220))
		*(*int32)(unsafe.Add(a, uint32(b)+88)) = o4
		xm = *(*int64)(unsafe.Add(a, uint32(b)+212))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = xm
		xn = *(*int64)(unsafe.Add(a, uint32(b)+204))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = xn
		xo = *(*int64)(unsafe.Add(a, uint32(b)+196))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = xo
		xp = *(*int64)(unsafe.Add(a, uint32(b)+188))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = xp
		xq = *(*int64)(unsafe.Add(a, uint32(b)+180))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = xq
		xr = *(*int64)(unsafe.Add(a, uint32(b)+172))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = xr
		a9 = dI
		ba = gk
		bb = gj
		goto e
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if o5 != 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	o6 = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if J != o6 {
		goto C
	}
	b8 = l1 + 52
	o7 = m.G0
	aS = o7 - 16
	m.G0 = aS
	dJ = 4
	gl = *(*int32)(unsafe.Add(a, uint32(b8)))
	o8 = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	gm = gl << 1
	if uint32(dJ) < uint32(gm) {
		goto a3
	}
	dK = dJ
a4:
	Fn3157(m, aS+dJ, gl, o8, dK, 4, 16)
	a = m.M
	o9 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if o9 != 1 {
		goto a5
	}
	pa = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	pb = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	Fn257(m, pa, pb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	gn = 1
	aT = J + gn
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = aT
	pd = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	gp = pd + J<<4
	*(*int64)(unsafe.Add(a, uint32(gp)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(gp))) = 6
	gq = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if gq != gn {
		goto D
	}
	pe = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	gr = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(pe+aT<<4) <= uint32(gr) {
		goto D
	}
	pf = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = pf + 1
	a9 = 38
	ba = gr
	bb = b5
	goto e
a3:
	dK = gm
	goto a4
a5:
	pc = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	*(*int32)(unsafe.Add(a, uint32(b8))) = dK
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = pc
	m.G0 = aS + 16
	goto C
D:
	pg = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	gs = pg + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = gs
	if gs != 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	ph = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if aT != ph {
		gv = gq
		goto E
	}
	b9 = l1 + 52
	pi = m.G0
	aU = pi - 16
	m.G0 = aU
	dL = 4
	gt = *(*int32)(unsafe.Add(a, uint32(b9)))
	pj = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	gu = gt << 1
	if uint32(dL) < uint32(gu) {
		goto a6
	}
	dM = dL
a7:
	Fn3157(m, aU+dL, gt, pj, dM, 4, 16)
	a = m.M
	pk = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if pk != 1 {
		goto a8
	}
	pl = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	pm = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	Fn257(m, pl, pm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	gw = J + 2
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = gw
	pp = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(pp+aT<<4))) = 0
	if gv == 0 {
		goto F
	}
	pq = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	gx = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(pq+gw<<4) <= uint32(gx) {
		goto F
	}
	pr = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = pr + 1
	a9 = 38
	ba = gx
	bb = b5
	goto e
a9:
	po = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	gv = po
	goto E
a6:
	dM = gu
	goto a7
a8:
	pn = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	*(*int32)(unsafe.Add(a, uint32(b9))) = dM
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = pn
	m.G0 = aU + 16
	goto a9
F:
	ps = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	gy = ps + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = gy
	if gy != 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	Fn3303(m, b+880, l1+36, J, dF)
	a = m.M
	pt = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = pt + 1
	gz = *(*int32)(unsafe.Add(a, uint32(b)+880))
	if gz == -2 {
		goto bb
	}
	xs = *(*int64)(unsafe.Add(a, uint32(b)+892))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = xs
	xt = *(*int64)(unsafe.Add(a, uint32(b)+900))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = xt
	xu = *(*int64)(unsafe.Add(a, uint32(b)+908))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = xu
	xv = *(*int64)(unsafe.Add(a, uint32(b)+916))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = xv
	xw = *(*int64)(unsafe.Add(a, uint32(b)+924))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = xw
	xx = *(*int64)(unsafe.Add(a, uint32(b)+932))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = xx
	pv = *(*int32)(unsafe.Add(a, uint32(b)+940))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = pv
	bf = gz
	goto f
ba:
	pu = m.G1
	Fn765(m, pu+529720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	pw = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if pw != 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	Fn3303(m, b+880, l1+36, b5, aT)
	a = m.M
	px = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = px + 1
	gA = *(*int32)(unsafe.Add(a, uint32(b)+880))
	if gA == -2 {
		goto bd
	}
	xy = *(*int64)(unsafe.Add(a, uint32(b)+892))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = xy
	xz = *(*int64)(unsafe.Add(a, uint32(b)+900))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = xz
	xA = *(*int64)(unsafe.Add(a, uint32(b)+908))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = xA
	xB = *(*int64)(unsafe.Add(a, uint32(b)+916))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = xB
	xC = *(*int64)(unsafe.Add(a, uint32(b)+924))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = xC
	xD = *(*int64)(unsafe.Add(a, uint32(b)+932))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = xD
	pz = *(*int32)(unsafe.Add(a, uint32(b)+940))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = pz
	bf = gA
	goto f
bc:
	py = m.G1
	Fn765(m, py+529720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	pA = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if pA != 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	Fn3303(m, b+880, l1+36, J, gk)
	a = m.M
	pB = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = pB + 1
	gB = *(*int32)(unsafe.Add(a, uint32(b)+880))
	if gB == -2 {
		goto bf
	}
	xE = *(*int64)(unsafe.Add(a, uint32(b)+892))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = xE
	xF = *(*int64)(unsafe.Add(a, uint32(b)+900))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = xF
	xG = *(*int64)(unsafe.Add(a, uint32(b)+908))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = xG
	xH = *(*int64)(unsafe.Add(a, uint32(b)+916))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = xH
	xI = *(*int64)(unsafe.Add(a, uint32(b)+924))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = xI
	xJ = *(*int64)(unsafe.Add(a, uint32(b)+932))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = xJ
	pD = *(*int32)(unsafe.Add(a, uint32(b)+940))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = pD
	bf = gB
	goto f
be:
	pC = m.G1
	Fn765(m, pC+529720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	pE = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if pE != 0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	Fn3303(m, b+880, l1+36, gj, aT)
	a = m.M
	pF = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = pF + 1
	gC = *(*int32)(unsafe.Add(a, uint32(b)+880))
	if gC == -2 {
		goto bh
	}
	xK = *(*int64)(unsafe.Add(a, uint32(b)+892))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = xK
	xL = *(*int64)(unsafe.Add(a, uint32(b)+900))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = xL
	xM = *(*int64)(unsafe.Add(a, uint32(b)+908))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = xM
	xN = *(*int64)(unsafe.Add(a, uint32(b)+916))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = xN
	xO = *(*int64)(unsafe.Add(a, uint32(b)+924))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = xO
	xP = *(*int64)(unsafe.Add(a, uint32(b)+932))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = xP
	pH = *(*int32)(unsafe.Add(a, uint32(b)+940))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = pH
	bf = gC
	goto f
bg:
	pG = m.G1
	Fn765(m, pG+529720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	pI = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = pI
	xQ = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = xQ
	aV = b + 540
bi:
	Fn3301(m, b+528, b+512)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if dN == -3 {
		gI = J
		goto z
	}
	gD = *(*int32)(unsafe.Add(a, uint32(b)+536))
	gE = *(*int32)(unsafe.Add(a, uint32(b)+532))
	if dN == -2 {
		goto bj
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(aV)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = pJ
	xR = *(*int64)(unsafe.Add(a, uint32(aV)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = xR
	xS = *(*int64)(unsafe.Add(a, uint32(aV)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = xS
	xT = *(*int64)(unsafe.Add(a, uint32(aV)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = xT
	xU = *(*int64)(unsafe.Add(a, uint32(aV)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = xU
	xV = *(*int64)(unsafe.Add(a, uint32(aV)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = xV
	xW = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = xW
	a9 = dN
	ba = gE
	bb = gD
	goto e
bk:
	x3 = *(*int64)(unsafe.Add(a, uint32(b)+892))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x3
	x4 = *(*int64)(unsafe.Add(a, uint32(b)+900))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x4
	x5 = *(*int64)(unsafe.Add(a, uint32(b)+908))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x5
	x6 = *(*int64)(unsafe.Add(a, uint32(b)+916))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x6
	x7 = *(*int64)(unsafe.Add(a, uint32(b)+924))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x7
	x8 = *(*int64)(unsafe.Add(a, uint32(b)+932))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x8
	pR = *(*int32)(unsafe.Add(a, uint32(b)+940))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = pR
	bf = gG
	goto f
bj:
	pK = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if pK != 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	Fn3303(m, b+880, l1+36, J, gE)
	a = m.M
	pL = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = pL + 1
	gF = *(*int32)(unsafe.Add(a, uint32(b)+880))
	if gF == -2 {
		goto bm
	}
	xX = *(*int64)(unsafe.Add(a, uint32(b)+892))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = xX
	xY = *(*int64)(unsafe.Add(a, uint32(b)+900))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = xY
	xZ = *(*int64)(unsafe.Add(a, uint32(b)+908))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = xZ
	x0 = *(*int64)(unsafe.Add(a, uint32(b)+916))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x0
	x1 = *(*int64)(unsafe.Add(a, uint32(b)+924))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x1
	x2 = *(*int64)(unsafe.Add(a, uint32(b)+932))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x2
	pN = *(*int32)(unsafe.Add(a, uint32(b)+940))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = pN
	bf = gF
	goto f
bl:
	pM = m.G1
	Fn765(m, pM+529720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	pO = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if pO != 0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	Fn3303(m, b+880, l1+36, gD, aT)
	a = m.M
	pP = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = pP + 1
	gG = *(*int32)(unsafe.Add(a, uint32(b)+880))
	if gG == -2 {
		goto bi
	}
	goto bk
bn:
	pQ = m.G1
	Fn765(m, pQ+529720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	rU = *(*int32)(unsafe.Add(a, uint32(c)+528))
	if uint32(rU) <= uint32(bn) {
		goto bo
	}
	if bn != 0 {
		goto bp
	}
	m.Env.Free(m, cF)
	a = m.M
	ij = 4
bq:
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = bn
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = ij
bo:
	rV = *(*int32)(unsafe.Add(a, uint32(c)+540))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+548))
	if uint32(rV) <= uint32(cG) {
		goto br
	}
	ik = *(*int32)(unsafe.Add(a, uint32(c)+544))
	if cG != 0 {
		goto bs
	}
	m.Env.Free(m, ik)
	a = m.M
	in = 8
bt:
	*(*int32)(unsafe.Add(a, uint32(c)+540)) = cG
	*(*int32)(unsafe.Add(a, uint32(c)+544)) = in
br:
	rW = *(*int32)(unsafe.Add(a, uint32(c)+552))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+560))
	if uint32(rW) <= uint32(cH) {
		goto bu
	}
	io = *(*int32)(unsafe.Add(a, uint32(c)+556))
	if cH != 0 {
		goto bv
	}
	m.Env.Free(m, io)
	a = m.M
	ir = 4
bw:
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = cH
	*(*int32)(unsafe.Add(a, uint32(c)+556)) = ir
bu:
	U = m.Env.Malloc(m, int32(48))
	a = m.M
	if U != 0 {
		goto bx
	}
	Fn2746(m, 48, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
by:
	rQ = m.G1
	rR = m.G0
	cE = rR - 16
	m.G0 = cE
	rS = m.G2
	*(*int64)(unsafe.Add(a, uint32(cE))) = base.I64_extend_i32_u(rS+68)<<32 | base.I64_extend_i32_u(cE+15)
	rT = m.G1
	Fn217(m, rT+3861, cE, rQ+526684)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	rM = m.G1
	rN = m.G0
	cD = rN - 16
	m.G0 = cD
	rO = m.G2
	*(*int64)(unsafe.Add(a, uint32(cD))) = base.I64_extend_i32_u(rO+68)<<32 | base.I64_extend_i32_u(cD+15)
	rP = m.G1
	Fn217(m, rP+3861, cD, rM+529720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	gO = 12
	goto aT
G:
	gM = p8 + 4
	*(*int32)(unsafe.Add(a, uint32(bg)+52)) = gM
	qg = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	if qg == 0 {
		goto m
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	if uint32(gM+dP<<4) <= uint32(gN) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(dO)+4)) = gN
	*(*int32)(unsafe.Add(a, uint32(dO))) = 38
	goto aU
aS:
	dR = *(*int32)(unsafe.Add(a, uint32(y)+12))
	qe = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if dR != qe {
		goto bz
	}
	Fn3179(m, y+4)
	a = m.M
bz:
	qf = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(qf+dR<<2))) = by
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = dR + 1
	goto G
aR:
	dQ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	qc = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if dQ != qc {
		goto bA
	}
	Fn3179(m, y+4)
	a = m.M
bA:
	qd = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(qd+dQ<<2))) = by
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = dQ + 1
	goto G
aP:
	gL = m.G1
	Fn217(m, gL+208293, 73, gL+531960)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	qb = m.G1
	Fn234(m, b4, dP, qb+531944)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	if gP != 0 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	qj = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if qj != 0 {
		goto bB
	}
	A = m.Env.Malloc(m, int32(48))
	a = m.M
	if A == 0 {
		goto bC
	}
	k4 = 0
	*(*int64)(unsafe.Add(a, uint32(A)+40)) = k4
	k5 = 17179869184
	*(*int64)(unsafe.Add(a, uint32(A)+32)) = k5
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = 8
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = k4
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = k5
	*(*int64)(unsafe.Add(a, uint32(A))) = 4294967297
	gQ = 0
	base.MemoryFill(m, b+880, gQ, int32(256))
	z = gQ
bD:
	K = b + 880 + z
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(z)
	gR = 7
	qk = z + gR
	*(*uint8)(unsafe.Add(a, uint32(K+gR))) = uint8(qk)
	gS = 6
	ql = z + gS
	*(*uint8)(unsafe.Add(a, uint32(K+gS))) = uint8(ql)
	gT = 5
	qm = z + gT
	*(*uint8)(unsafe.Add(a, uint32(K+gT))) = uint8(qm)
	gU = 4
	qn = z + gU
	*(*uint8)(unsafe.Add(a, uint32(K+gU))) = uint8(qn)
	gV = 3
	qo = z + gV
	*(*uint8)(unsafe.Add(a, uint32(K+gV))) = uint8(qo)
	gW = 2
	qp = z + gW
	*(*uint8)(unsafe.Add(a, uint32(K+gW))) = uint8(qp)
	gX = 1
	qq = z + gX
	*(*uint8)(unsafe.Add(a, uint32(K+gX))) = uint8(qq)
	if z != 248 {
		z = z + 8
		goto bD
	}
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = L
	dg = 17179869184
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = dg
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bv
	base.MemoryCopy(m, b+160, b+880, int32(256))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bv
	*(*uint16)(unsafe.Add(a, uint32(b)+497)) = uint16(L)
	qr = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+92)))
	*(*uint16)(unsafe.Add(a, uint32(b)+499)) = uint16(qr)
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+94)))
	*(*uint8)(unsafe.Add(a, uint32(b)+496)) = uint8(qs)
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dg
	gY = 4
	l = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if l == L {
		d = L
		f = gY
		goto H
	}
	cd = b + 40
	gZ = 4
	qt = m.G0
	aW = qt - 16
	m.G0 = aW
	dS = l + 0
	if uint32(l) <= uint32(dS) {
		goto bE
	}
	g0 = 0
	Fn257(m, g0, g0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	ig = m.G1
	rK = m.G0
	T = rK - 32
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = 65
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = ig + 208190
	rL = 1
	*(*uint16)(unsafe.Add(a, uint32(T)+28)) = uint16(rL)
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = ig + 531480
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = T + 12
	Fn2771(m, T+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	Fn2746(m, 48, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = gd
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = by
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if ce == 0 {
		dY = gY
		goto I
	}
	qz = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	cf = ce << 2
	cg = m.Env.Malloc(m, cf)
	a = m.M
	if cg == 0 {
		goto bF
	}
	if cf == 0 {
		dY = cg
		goto I
	}
	base.MemoryCopy(m, cg, qz, cf)
	dY = cg
I:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = dY
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = ce
	g8 = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	g9 = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	k6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = k6
	k7 = 17179869184
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = k7
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = 8
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = k6
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = k7
	if g9 != 0 {
		goto bG
	}
	c = b
	cF = 4
	bn = 0
	goto n
bH:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+48))
	g3 = dW + dX<<2
	if l == 1 {
		g6 = dX
		g7 = g3
		goto bI
	}
	g4 = l<<2 + -4
	if g4 == 0 {
		goto bJ
	}
	base.MemoryFill(m, g3, int32(0), g4)
bJ:
	g5 = dX + l
	g6 = g5 + -1
	g7 = dW + g5<<2 + -4
bI:
	*(*int32)(unsafe.Add(a, uint32(g7))) = 0
	d = g6 + 1
	f = dW
	goto H
bE:
	dT = 4
	g1 = *(*int32)(unsafe.Add(a, uint32(cd)))
	qu = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	g2 = g1 << 1
	if uint32(dS) < uint32(g2) {
		goto bK
	}
	dU = dS
bL:
	if uint32(dU) < uint32(dT) {
		goto bM
	}
	dV = dU
bN:
	Fn3157(m, aW+dT, g1, qu, dV, gZ, gZ)
	a = m.M
	qv = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if qv != 1 {
		goto bO
	}
	qw = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	qx = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	Fn257(m, qw, qx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	dU = g2
	goto bL
bM:
	dV = dT
	goto bN
bO:
	qy = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	*(*int32)(unsafe.Add(a, uint32(cd))) = dV
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = qy
	m.G0 = aW + 16
	goto bH
bF:
	Fn194(m, 4, cf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	ha = b + 928
	p = 0
	ch = g8
	bX = 0
bP:
	dZ = *(*int32)(unsafe.Add(a, uint32(ch+8)))
	if dZ != 0 {
		goto bQ
	}
	bJ = -2147483646
	bK = p
	bY = bX
i:
	Fn3296(m, b+528)
	a = m.M
	rG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if rG == 0 {
		goto bR
	}
	m.Env.Free(m, f)
	a = m.M
bR:
	Fn3304(m, b+160)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bY
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bK
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 34
	rH = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = rH + 1
	aO = b
	goto c
bS:
	rI = m.G1
	rJ = m.G1
	Fn296(m, rJ+76155, 43, rI+528856)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+532))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if bI != 0 {
		goto bU
	}
	c = b
	cF = ep
	bn = 0
	goto n
bQ:
	ci = *(*int32)(unsafe.Add(a, uint32(ch+4)))
	qA = *(*int32)(unsafe.Add(a, uint32(ci)))
	if qA != 0 {
		bJ = -2147483645
		bK = p
		bY = bX
		goto i
	}
	Fn3295(m, b+528, p)
	a = m.M
	hb = *(*int32)(unsafe.Add(a, uint32(b)+564))
	if dZ == 1 {
		h5 = hb
		ni = bX
		goto J
	}
	hc = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if uint32(hc) <= uint32(p) {
		goto bV
	}
	hd = 3
	qB = *(*int32)(unsafe.Add(a, uint32(b)+556))
	r = qB + p*12
	cj = *(*int32)(unsafe.Add(a, uint32(b)+560))
	he = *(*int32)(unsafe.Add(a, uint32(b)+548))
	qC = *(*int32)(unsafe.Add(a, uint32(b)+532))
	ck = qC + p<<(uint(hd)%32)
	qD = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	qE = *(*int32)(unsafe.Add(a, uint32(b)+544))
	s = qE + p<<5
	d0 = ci
	d2 = ci + 8
	d3 = 1
	d4 = hb
	d5 = qD
	fh = bX
	cl = d0
	d1 = d2
	bh = d3
	bz = d4
	hf = d5
	k8 = fh
bW:
	hg = hf + 2
	if 2147483646 < uint32(hg) {
		goto bX
	}
	qF = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = hg
	if qF == 0 {
		goto bY
	}
	g = *(*int32)(unsafe.Add(a, uint32(cl+12)))
	if 2147483637 <= uint32(g) {
		goto bZ
	}
	qG = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	hh = (g + 11) & 2147483644
	t = m.Env.Malloc(m, hh)
	a = m.M
	if t == 0 {
		goto b0
	}
	*(*int64)(unsafe.Add(a, uint32(t))) = 4294967297
	B = t + 8
	qH = base.B2i32(g == 0)
	if g == 0 {
		goto b1
	}
	base.MemoryCopy(m, B, qG+8, g)
b1:
	if uint32(he) <= uint32(p) {
		goto b2
	}
	qI = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if qI == 0 {
		goto K
	}
	fi = *(*int64)(unsafe.Add(a, uint32(s)+16))
	fj = *(*int64)(unsafe.Add(a, uint32(s)+24))
	k9 = 0
	*(*int64)(unsafe.Add(a, uint32(ha))) = k9
	*(*int64)(unsafe.Add(a, uint32(ha)+8)) = k9
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fj ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fj ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fi ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fi ^ 8317987319222330741
	i = b + 880
	qJ = *(*int32)(unsafe.Add(a, uint32(i)+56))
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = qJ + g
	cm = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if cm != 0 {
		goto b3
	}
	bB = 0
b4:
	hi = g - bB
	cp = hi & 7
	hj = hi & -8
	if uint32(hj) <= uint32(bB) {
		cq = bB
		goto b5
	}
	yo = *(*int64)(unsafe.Add(a, uint32(i)+8))
	yp = *(*int64)(unsafe.Add(a, uint32(i)+16))
	yq = *(*int64)(unsafe.Add(a, uint32(i)+24))
	yr = *(*int64)(unsafe.Add(a, uint32(i)))
	d6 = bB
	fn = yp
	lk = yo
	ll = yq
	lm = yr
b6:
	ln = *(*int64)(unsafe.Add(a, uint32(B+d6)))
	lo = ll ^ ln
	lp = lk + lo
	lq = fn + lm
	lr = base.I64_rotl(fn, int64(13)) ^ lq
	ls = lp + lr
	lt = ls ^ base.I64_rotl(lr, int64(17))
	lu = lp ^ base.I64_rotl(lo, int64(16))
	lv = 32
	lw = lu + base.I64_rotl(lq, lv)
	lx = base.I64_rotl(lu, int64(21)) ^ lw
	ly = base.I64_rotl(ls, lv)
	lz = lw ^ ln
	d7 = d6 + 8
	if uint32(d7) < uint32(hj) {
		d6 = d7
		fn = lt
		lk = ly
		ll = lx
		lm = lz
		goto b6
	}
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = lt
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = lx
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ly
	*(*int64)(unsafe.Add(a, uint32(i))) = lz
	cq = d7
b5:
	hk = 4
	if uint32(hk) <= uint32(cp) {
		goto b7
	}
	bj = 0
	fo = 0
b8:
	if uint32(cp) <= uint32(bj|1) {
		cr = bj
		fp = fo
		goto b9
	}
	yt = int64(*(*uint16)(unsafe.Add(a, uint32(B+cq+bj))))
	cr = bj | 2
	fp = yt<<(uint(base.I64_extend_i32_u(bj<<3))%64) | fo
b9:
	if uint32(cp) <= uint32(cr) {
		lA = fp
		goto ca
	}
	yu = int64(*(*uint8)(unsafe.Add(a, uint32(B+(cr+cq)))))
	lA = yu<<(uint(base.I64_extend_i32_u(cr<<3))%64) | fp
ca:
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = lA
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = cp
cb:
	qL = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(qL)
	j = b + 880
	aX = b + 96
	aY = 1
	qM = *(*int32)(unsafe.Add(a, uint32(j)+56))
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = qM + aY
	cs = *(*int32)(unsafe.Add(a, uint32(j)+60))
	if cs != 0 {
		goto cc
	}
	bD = 0
cd:
	hl = aY - bD
	cv = hl & 7
	hm = hl & -8
	if uint32(hm) <= uint32(bD) {
		cw = bD
		goto ce
	}
	yC = *(*int64)(unsafe.Add(a, uint32(j)+8))
	yD = *(*int64)(unsafe.Add(a, uint32(j)+16))
	yE = *(*int64)(unsafe.Add(a, uint32(j)+24))
	yF = *(*int64)(unsafe.Add(a, uint32(j)))
	d8 = bD
	ft = yD
	lL = yC
	lM = yE
	lN = yF
cf:
	lO = *(*int64)(unsafe.Add(a, uint32(aX+d8)))
	lP = lM ^ lO
	lQ = lL + lP
	lR = ft + lN
	lS = base.I64_rotl(ft, int64(13)) ^ lR
	lT = lQ + lS
	lU = lT ^ base.I64_rotl(lS, int64(17))
	lV = lQ ^ base.I64_rotl(lP, int64(16))
	lW = 32
	lX = lV + base.I64_rotl(lR, lW)
	lY = base.I64_rotl(lV, int64(21)) ^ lX
	lZ = base.I64_rotl(lT, lW)
	l4 = lX ^ lO
	d9 = d8 + 8
	if uint32(d9) < uint32(hm) {
		d8 = d9
		ft = lU
		lL = lZ
		lM = lY
		lN = l4
		goto cf
	}
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = lU
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = lY
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = lZ
	*(*int64)(unsafe.Add(a, uint32(j))) = l4
	cw = d9
ce:
	hn = 4
	if uint32(hn) <= uint32(cv) {
		goto cg
	}
	bl = 0
	fu = 0
ch:
	if uint32(cv) <= uint32(bl|1) {
		cx = bl
		fv = fu
		goto ci
	}
	yH = int64(*(*uint16)(unsafe.Add(a, uint32(aX+cw+bl))))
	cx = bl | 2
	fv = yH<<(uint(base.I64_extend_i32_u(bl<<3))%64) | fu
ci:
	if uint32(cv) <= uint32(cx) {
		l5 = fv
		goto cj
	}
	yI = int64(*(*uint8)(unsafe.Add(a, uint32(aX+(cx+cw)))))
	l5 = yI<<(uint(base.I64_extend_i32_u(cx<<3))%64) | fv
cj:
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = l5
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = cv
ck:
	ea = *(*int32)(unsafe.Add(a, uint32(s)+4))
	yJ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+936)))
	yK = *(*int64)(unsafe.Add(a, uint32(b)+928))
	l6 = yJ<<56 | yK
	yL = *(*int64)(unsafe.Add(a, uint32(b)+904))
	l7 = l6 ^ yL
	dh = 16
	yM = *(*int64)(unsafe.Add(a, uint32(b)+888))
	l8 = l7 + yM
	l9 = base.I64_rotl(l7, dh) ^ l8
	di = 21
	ma = *(*int64)(unsafe.Add(a, uint32(b)+896))
	yN = *(*int64)(unsafe.Add(a, uint32(b)+880))
	mb = ma + yN
	bc = 32
	mc = l9 + base.I64_rotl(mb, bc)
	md = base.I64_rotl(l9, di) ^ mc
	dj = 13
	me = base.I64_rotl(ma, dj) ^ mb
	mf = l8 + me
	mg = md + (base.I64_rotl(mf, bc) ^ 255)
	mh = base.I64_rotl(md, dh) ^ mg
	dk = 17
	mi = mf ^ base.I64_rotl(me, dk)
	mj = mc ^ l6 + mi
	mk = mh + base.I64_rotl(mj, bc)
	ml = base.I64_rotl(mh, di) ^ mk
	mm = mj ^ base.I64_rotl(mi, dj)
	mn = mm + mg
	mo = ml + base.I64_rotl(mn, bc)
	mp = base.I64_rotl(ml, dh) ^ mo
	mq = mn ^ base.I64_rotl(mm, dk)
	mr = mq + mk
	ms = mp + base.I64_rotl(mr, bc)
	mt = base.I64_rotl(mp, di) ^ ms
	mu = base.I64_rotl(mq, dj) ^ mr
	mv = mu + mo
	mw = mt + base.I64_rotl(mv, bc)
	mx = base.I64_rotl(mu, dk) ^ mv
	my = base.I64_rotl(mx, dj) ^ (mx + ms)
	mz = my + mw
	mA = base.I64_rotl(base.I64_rotl(mt, dh)^mw, di) ^ base.I64_rotl(my, dk) ^ int64(uint64(mz)>>(uint(bc)%64)) ^ mz
	ho = *(*int32)(unsafe.Add(a, uint32(s)))
	cy = ea & base.I32_wrap_i64(mA)
	hp = 0
cl:
	fw = *(*int64)(unsafe.Add(a, uint32(ho+cy)))
	mB = fw ^ int64(uint64(mA)>>25)&127*72340172838076673
	mC = (mB ^ -1) & (mB + -72340172838076673) & -9187201950435737472
	if mC == 0 {
		goto cm
	}
	dl = mC
cn:
	hq = ho + (0-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(dl)))>>3)+cy)&ea)*12
	qO = *(*int32)(unsafe.Add(a, uint32(hq+-8)))
	if g != qO {
		goto co
	}
	qP = *(*int32)(unsafe.Add(a, uint32(hq+-12)))
	qQ = m.Env.Memcmp(m, B, qP+8, g)
	a = m.M
	if qQ == 0 {
		goto cp
	}
co:
	mD = (dl + -1) & dl
	if base.B2i32(mD == 0) == 0 {
		dl = mD
		goto cn
	}
cm:
	if fw&(fw<<1)&-9187201950435737472 != 0 {
		goto K
	}
	hr = hp + 8
	cy = (cy + hr) & ea
	hp = hr
	goto cl
J:
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = h5
	h6 = ch + 12
	if h6 != g8+g9*12 {
		p = p + 1
		ch = h6
		bX = ni
		goto bP
	}
	goto bT
bV:
	rA = m.G1
	rB = m.G0
	h4 = 32
	S = rB - h4
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = hc
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = p
	rC = m.G2
	nh = base.I64_extend_i32_u(rC+h4) << 32
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = nh | base.I64_extend_i32_u(S+8)
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = nh | base.I64_extend_i32_u(S+12)
	rD = m.G1
	Fn217(m, rD+1375, S+16, rA+527036)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	h2 = 0
	rx = m.G1
	ry = m.G0
	bH = ry - 16
	m.G0 = bH
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = b + 880
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = b + 96
	rz = m.G1
	h3 = rz + 521628
	Fn781(m, h2, bH+8, h3, bH+12, h3, h2, bm, rx+527116)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	h0 = 0
	ru = m.G1
	rv = m.G0
	bG = rv - 16
	m.G0 = bG
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = b + 880
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = b + 28
	rw = m.G1
	h1 = rw + 521628
	Fn781(m, h0, bG+8, h1, bG+12, h1, h0, bm, ru+527100)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	rq = m.G1
	rr = m.G0
	hZ = 32
	R = rr - hZ
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = cj
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = p
	rs = m.G2
	ng = base.I64_extend_i32_u(rs+hZ) << 32
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = ng | base.I64_extend_i32_u(R+8)
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = ng | base.I64_extend_i32_u(R+12)
	rt = m.G1
	Fn217(m, rt+1375, R+16, rq+527068)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	eo = 1
	bm = bh + eo
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bm
	hW = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	rp = *(*int32)(unsafe.Add(a, uint32(ck)))
	hX = int32(uint32(hW-rp) >> (uint(eo) % 32))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = hX + eo
	if bh != hX {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = em
	if bm != em {
		goto cq
	}
	hY = d1 + 8
	if hY == ci+dZ<<(uint(hd)%32) {
		h5 = en
		ni = fB
		goto J
	}
	d0 = d1
	d2 = hY
	d3 = bm
	d4 = en
	d5 = hW
	fh = fB
	cl = d0
	d1 = d2
	bh = d3
	bz = d4
	hf = d5
	k8 = fh
	goto bW
o:
	if uint32(cj) <= uint32(p) {
		goto cs
	}
	ej = *(*int32)(unsafe.Add(a, uint32(r)+8))
	rh = *(*int32)(unsafe.Add(a, uint32(r)))
	if ej != rh {
		goto M
	}
	ri = m.G0
	a0 = ri - 16
	m.G0 = a0
	ek = 4
	hR = *(*int32)(unsafe.Add(a, uint32(r)))
	rj = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hS = hR << 1
	if uint32(ek) < uint32(hS) {
		goto ct
	}
	el = ek
cu:
	Fn3157(m, a0+ek, hR, rj, el, 4, 8)
	a = m.M
	rk = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if rk != 1 {
		goto cv
	}
	rl = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	rm = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	Fn257(m, rl, rm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	*(*int32)(unsafe.Add(a, uint32(ed+-4))) = bh
	hQ = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = hQ + -1
	if hQ != 1 {
		fA = bw
		goto o
	}
	Fn1414(m, t, g)
	a = m.M
	fA = bw
	goto o
bZ:
	hP = m.G1
	rf = m.G0
	Q = rf - 32
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = 35
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = hP + 201954
	rg = 1
	*(*uint16)(unsafe.Add(a, uint32(Q)+28)) = uint16(rg)
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = hP + 521300
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = Q + 12
	Fn2771(m, Q+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	rb = m.G1
	rc = m.G0
	hO = 32
	P = rc - hO
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = cj
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = p
	rd = m.G2
	nf = base.I64_extend_i32_u(rd+hO) << 32
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = nf | base.I64_extend_i32_u(P+8)
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = nf | base.I64_extend_i32_u(P+12)
	re = m.G1
	Fn217(m, re+1375, P+16, rb+527084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	Fn194(m, 1, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	q7 = m.G1
	q8 = m.G0
	hN = 32
	O = q8 - hN
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = he
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = p
	q9 = m.G2
	ne = base.I64_extend_i32_u(q9+hN) << 32
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = ne | base.I64_extend_i32_u(O+8)
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = ne | base.I64_extend_i32_u(O+12)
	ra = m.G1
	Fn217(m, ra+1375, O+16, q7+527052)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	Fn2746(m, hh, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = bz
	bJ = -2147483647
	bK = p
	bY = base.I64_extend_i32_u(bh)
	goto i
bY:
	if uint32(cj) <= uint32(p) {
		goto cw
	}
	eg = *(*int32)(unsafe.Add(a, uint32(r)+8))
	qZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if eg != qZ {
		goto O
	}
	q0 = m.G0
	aZ = q0 - 16
	m.G0 = aZ
	eh = 4
	hK = *(*int32)(unsafe.Add(a, uint32(r)))
	q1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hL = hK << 1
	if uint32(eh) < uint32(hL) {
		goto cz
	}
	ei = eh
cA:
	Fn3157(m, aZ+eh, hK, q1, ei, 4, 8)
	a = m.M
	q2 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if q2 != 1 {
		goto cB
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	q4 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	Fn257(m, q3, q4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	ht = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ht + 1
	if ht < 0 {
		goto cx
	}
	fx = *(*int64)(unsafe.Add(a, uint32(s)+16))
	fy = *(*int64)(unsafe.Add(a, uint32(s)+24))
	mE = 0
	qR = m.G0
	hu = 80
	n = qR - hu
	m.G0 = n
	*(*int64)(unsafe.Add(a, uint32(n)+56)) = mE
	*(*int64)(unsafe.Add(a, uint32(n)+64)) = mE
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = fy
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = fy ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = fy ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = fx
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = fx ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = fx ^ 8317987319222330741
	hv = 8
	hw = n + hv
	Fn1340(m, hw, t+hv, g)
	a = m.M
	qS = 255
	*(*uint8)(unsafe.Add(a, uint32(n)+79)) = uint8(qS)
	Fn1340(m, hw, n+79, 1)
	a = m.M
	yO = *(*int64)(unsafe.Add(a, uint32(n)+8))
	mF = *(*int64)(unsafe.Add(a, uint32(n)+24))
	yP = int64(*(*uint32)(unsafe.Add(a, uint32(n)+64)))
	yQ = *(*int64)(unsafe.Add(a, uint32(n)+56))
	yR = *(*int64)(unsafe.Add(a, uint32(n)+32))
	yS = *(*int64)(unsafe.Add(a, uint32(n)+16))
	m.G0 = n + hu
	mG = yQ | yP<<56
	mH = yR ^ mG
	dm = 16
	mI = mH + yS
	mJ = base.I64_rotl(mH, dm) ^ mI
	dn = 21
	mK = mF + yO
	bd = 32
	mL = mJ + base.I64_rotl(mK, bd)
	mM = base.I64_rotl(mJ, dn) ^ mL
	do = 13
	mN = base.I64_rotl(mF, do) ^ mK
	mO = mI + mN
	mP = mM + (base.I64_rotl(mO, bd) ^ 255)
	mQ = base.I64_rotl(mM, dm) ^ mP
	dp = 17
	mR = mO ^ base.I64_rotl(mN, dp)
	mS = mL ^ mG + mR
	mT = mQ + base.I64_rotl(mS, bd)
	mU = base.I64_rotl(mQ, dn) ^ mT
	mV = mS ^ base.I64_rotl(mR, do)
	mW = mV + mP
	mX = mU + base.I64_rotl(mW, bd)
	mY = base.I64_rotl(mU, dm) ^ mX
	mZ = mW ^ base.I64_rotl(mV, dp)
	m0 = mZ + mT
	m1 = mY + base.I64_rotl(m0, bd)
	m2 = base.I64_rotl(mY, dn) ^ m1
	m3 = base.I64_rotl(mZ, do) ^ m0
	m4 = m3 + mX
	m5 = m2 + base.I64_rotl(m4, bd)
	m6 = base.I64_rotl(m3, dp) ^ m4
	m7 = base.I64_rotl(m6, do) ^ (m6 + m1)
	m8 = m7 + m5
	m9 = base.I64_rotl(base.I64_rotl(m2, dm)^m5, dn) ^ base.I64_rotl(m7, dp) ^ base.I64_rotl(m8, bd) ^ m8
	qT = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if qT != 0 {
		goto cC
	}
	qU = Fn3135(m, s, s+16)
	a = m.M
cC:
	bE = *(*int32)(unsafe.Add(a, uint32(s)+4))
	na = int64(uint64(m9) >> 25)
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	hx = 0
	ec = qH
	bF = bE & base.I32_wrap_i64(m9)
	hy = hx
	hz = hx
cD:
	fz = *(*int64)(unsafe.Add(a, uint32(N+bF)))
	nb = fz ^ na&127*72340172838076673
	nc = (nb ^ -1) & (nb + -72340172838076673) & -9187201950435737472
	if nc == 0 {
		goto P
	}
	bw = nc
cE:
	ed = N + (0-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(bw)))>>3)+bF)&bE)*12
	hA = *(*int32)(unsafe.Add(a, uint32(ed+-8)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed+-12)))
	if t == ee {
		goto Q
	}
	if g != hA {
		goto Q
	}
	qV = m.Env.Memcmp(m, B, ee+8, g)
	a = m.M
	if qV != 0 {
		goto p
	}
	goto N
b3:
	bA = 8 - cm
	qK = base.B2i32(uint32(g) < uint32(bA))
	if uint32(g) < uint32(bA) {
		goto cF
	}
	cn = bA
cG:
	if 4 <= uint32(cn) {
		goto cH
	}
	bi = 0
	fk = 0
cI:
	if uint32(cn) <= uint32(bi|1) {
		co = bi
		fl = fk
		goto cJ
	}
	yi = int64(*(*uint16)(unsafe.Add(a, uint32(B+bi))))
	co = bi | 2
	fl = yi<<(uint(base.I64_extend_i32_u(bi<<3))%64) | fk
cJ:
	if uint32(cn) <= uint32(co) {
		la = fl
		goto cK
	}
	yj = int64(*(*uint8)(unsafe.Add(a, uint32(B+co))))
	la = yj<<(uint(base.I64_extend_i32_u(co<<3))%64) | fl
cK:
	yk = *(*int64)(unsafe.Add(a, uint32(i)+48))
	fm = yk | la<<(uint(base.I64_extend_i32_u(cm<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = fm
	if uint32(g) < uint32(bA) {
		goto cL
	}
	yl = *(*int64)(unsafe.Add(a, uint32(i)+8))
	ym = *(*int64)(unsafe.Add(a, uint32(i)+24))
	lb = ym ^ fm
	lc = yl + lb
	ld = *(*int64)(unsafe.Add(a, uint32(i)+16))
	yn = *(*int64)(unsafe.Add(a, uint32(i)))
	le = ld + yn
	lf = base.I64_rotl(ld, int64(13)) ^ le
	lg = lc + lf
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = lg ^ base.I64_rotl(lf, int64(17))
	lh = 32
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_rotl(lg, lh)
	li = lc ^ base.I64_rotl(lb, int64(16))
	lj = li + base.I64_rotl(le, lh)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_rotl(li, int64(21)) ^ lj
	*(*int64)(unsafe.Add(a, uint32(i))) = lj ^ fm
	bB = bA
	goto b4
cH:
	yh = int64(*(*uint32)(unsafe.Add(a, uint32(B))))
	bi = 4
	fk = yh
	goto cI
cF:
	cn = g
	goto cG
cL:
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = cm + g
	goto cb
b7:
	ys = int64(*(*uint32)(unsafe.Add(a, uint32(B+cq))))
	bj = hk
	fo = ys
	goto b8
cc:
	bC = 8 - cs
	qN = base.B2i32(uint32(aY) < uint32(bC))
	if uint32(aY) < uint32(bC) {
		goto cM
	}
	ct = bC
cN:
	if 4 <= uint32(ct) {
		goto cO
	}
	bk = 0
	fq = 0
cP:
	if uint32(ct) <= uint32(bk|1) {
		cu = bk
		fr = fq
		goto cQ
	}
	yw = int64(*(*uint16)(unsafe.Add(a, uint32(aX+bk))))
	cu = bk | 2
	fr = yw<<(uint(base.I64_extend_i32_u(bk<<3))%64) | fq
cQ:
	if uint32(ct) <= uint32(cu) {
		lB = fr
		goto cR
	}
	yx = int64(*(*uint8)(unsafe.Add(a, uint32(aX+cu))))
	lB = yx<<(uint(base.I64_extend_i32_u(cu<<3))%64) | fr
cR:
	yy = *(*int64)(unsafe.Add(a, uint32(j)+48))
	fs = yy | lB<<(uint(base.I64_extend_i32_u(cs<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = fs
	if uint32(aY) < uint32(bC) {
		goto cS
	}
	yz = *(*int64)(unsafe.Add(a, uint32(j)+8))
	yA = *(*int64)(unsafe.Add(a, uint32(j)+24))
	lC = yA ^ fs
	lD = yz + lC
	lE = *(*int64)(unsafe.Add(a, uint32(j)+16))
	yB = *(*int64)(unsafe.Add(a, uint32(j)))
	lF = lE + yB
	lG = base.I64_rotl(lE, int64(13)) ^ lF
	lH = lD + lG
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = lH ^ base.I64_rotl(lG, int64(17))
	lI = 32
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_rotl(lH, lI)
	lJ = lD ^ base.I64_rotl(lC, int64(16))
	lK = lJ + base.I64_rotl(lF, lI)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_rotl(lJ, int64(21)) ^ lK
	*(*int64)(unsafe.Add(a, uint32(j))) = lK ^ fs
	bD = bC
	goto cd
cO:
	yv = int64(*(*uint32)(unsafe.Add(a, uint32(aX))))
	bk = 4
	fq = yv
	goto cP
cM:
	ct = aY
	goto cN
cS:
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = cs + aY
	goto ck
cg:
	yG = int64(*(*uint32)(unsafe.Add(a, uint32(aX+cw))))
	bl = hn
	fu = yG
	goto ch
cp:
	if g == 0 {
		eb = 1
		goto R
	}
	cz = m.Env.Malloc(m, g)
	a = m.M
	if cz == 0 {
		goto cy
	}
	if g == 0 {
		eb = cz
		goto R
	}
	base.MemoryCopy(m, cz, B, g)
	eb = cz
R:
	hs = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = hs + -1
	if hs != 1 {
		goto cT
	}
	Fn1414(m, t, g)
	a = m.M
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = bz
	bJ = g
	bK = eb
	bY = base.I64_extend_i32_u(p)<<32 | base.I64_extend_i32_u(g)
	goto i
P:
	dq = fz & -9187201950435737472
	if hy == 1 {
		cA = ec
		goto cU
	}
	if dq == 0 {
		goto cV
	}
	cA = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(dq)))>>3) + bF) & bE
cU:
	if base.B2i32(dq&(fz<<1) == 0) == 0 {
		goto cW
	}
	hH = cA
	hI = 1
cX:
	hJ = hz + 8
	ec = hH
	bF = (hJ + bF) & bE
	hy = hI
	hz = hJ
	goto cD
p:
	nd = (bw + -1) & bw
	if base.B2i32(nd == 0) == 0 {
		bw = nd
		goto cE
	}
	goto P
Q:
	if t != ee {
		goto p
	}
	if g == hA {
		goto N
	}
	goto p
cV:
	hH = ec
	hI = 0
	goto cX
cW:
	hB = int32(*(*int8)(unsafe.Add(a, uint32(N+cA))))
	if hB < 0 {
		hD = hB
		cB = cA
		goto cY
	}
	yT = *(*int64)(unsafe.Add(a, uint32(N)))
	hC = int32(uint32(base.I32_wrap_i64(base.I64_ctz(yT&-9187201950435737472))) >> 3)
	qW = int32(*(*uint8)(unsafe.Add(a, uint32(N+hC))))
	hD = qW
	cB = hC
cY:
	hE = base.I32_wrap_i64(na) & 127
	*(*uint8)(unsafe.Add(a, uint32(N+cB))) = uint8(hE)
	hF = -8
	*(*uint8)(unsafe.Add(a, uint32(N+(cB+hF)&bE+8))) = uint8(hE)
	qX = *(*int32)(unsafe.Add(a, uint32(s)+8))
	hG = 1
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = qX - hD&hG
	qY = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = qY + hG
	ef = N + (0-cB)*12
	*(*int32)(unsafe.Add(a, uint32(ef+-12))) = t
	*(*int32)(unsafe.Add(a, uint32(ef+hF))) = g
	*(*int32)(unsafe.Add(a, uint32(ef+-4))) = bh
	fA = dq
	goto o
O:
	q6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(q6+eg<<3))) = 0
	hM = eg + 1
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = hM
	em = hM
	en = bz + 8
	fB = k8
	goto L
cz:
	ei = hL
	goto cA
cB:
	q5 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = ei
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = q5
	m.G0 = aZ + 16
	goto O
M:
	ro = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hT = ro + ej<<3
	*(*int32)(unsafe.Add(a, uint32(hT)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(hT))) = t
	hU = 1
	hV = ej + hU
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = hV
	em = hV
	en = bz + g<<(uint(hU)%32) + 20
	fB = fA
	goto L
ct:
	el = hS
	goto cu
cv:
	rn = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = el
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = rn
	m.G0 = a0 + 16
	goto M
bU:
	h7 = bI << 1
	h8 = 0
	cC = h8
	eq = h8
cZ:
	if bI == cC {
		goto bS
	}
	er = ep + eq
	h9 = *(*int32)(unsafe.Add(a, uint32(er)))
	ia = er + 4
	es = *(*int32)(unsafe.Add(a, uint32(ia)))
	et = es + h7
	if uint32(et) < uint32(es) {
		goto S
	}
	if 2147483646 < uint32(et) {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ia))) = et
	eu = h9 + h7
	if 2147483646 < uint32(eu) {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = eu
	ib = eq + 8
	if bI<<3 == ib {
		c = b
		cF = ep
		bn = bI
		goto n
	}
	cC = cC + 1
	eq = ib
	goto cZ
S:
	ie = 1
	bJ = -2147483647
	bK = cC
	bY = base.I64_extend_i32_u(int32(uint32(es-h9)>>(uint(ie)%32)) + ie)
	goto i
c1:
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = base.I64_extend_i32_u(eu)
	ev = m.G1
	rE = m.G0
	C = rE - 32
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(C))) = ev + 475794
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = ev + 530792
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = b + 880
	ic = m.G2
	nj = 32
	id = 8
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = base.I64_extend_i32_u(ic+28)<<(uint(nj)%64) | base.I64_extend_i32_u(C+id)
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = base.I64_extend_i32_u(ic+id)<<(uint(nj)%64) | base.I64_extend_i32_u(C)
	rF = m.G1
	Fn217(m, rF+3518, C+16, ev+530808)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c0:
	goto c1
bp:
	ih = bn << 3
	ii = m.Env.Realloc(m, cF, ih)
	a = m.M
	if ii != 0 {
		ij = ii
		goto bq
	}
	Fn194(m, 4, ih)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	il = cG << 5
	im = m.Env.Realloc(m, ik, il)
	a = m.M
	if im != 0 {
		in = im
		goto bt
	}
	Fn194(m, 8, il)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	ip = cH * 12
	iq = m.Env.Realloc(m, io, ip)
	a = m.M
	if iq != 0 {
		ir = iq
		goto bw
	}
	Fn194(m, 4, ip)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	*(*int64)(unsafe.Add(a, uint32(U))) = 4294967297
	yU = *(*int64)(unsafe.Add(a, uint32(c)+528))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = yU
	yV = *(*int64)(unsafe.Add(a, uint32(c)+536))
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = yV
	yW = *(*int64)(unsafe.Add(a, uint32(c)+544))
	*(*int64)(unsafe.Add(a, uint32(U)+24)) = yW
	yX = *(*int64)(unsafe.Add(a, uint32(c)+552))
	*(*int64)(unsafe.Add(a, uint32(U)+32)) = yX
	yY = *(*int64)(unsafe.Add(a, uint32(c)+560))
	*(*int64)(unsafe.Add(a, uint32(U)+40)) = yY
	is = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = is + -1
	it = 1
	if is != it {
		goto c2
	}
	Fn1417(m, A)
	a = m.M
c2:
	*(*int32)(unsafe.Add(a, uint32(c)+468)) = U
	if l == 0 {
		eQ = it
		goto q
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	iu = 4
	iv = 0
	k = iv
	h = cI
	e = iv
	v = iu
c3:
	if e == l {
		goto c4
	}
	rX = *(*int32)(unsafe.Add(a, uint32(h)))
	switch rX {
	default:
	case 1:
		goto c5
	case 2:
		goto c6
	case 3:
		goto c7
	case 4:
		goto c8
	case 5:
		goto c9
	case 6:
		goto da
	case 7:
		goto db
	case 8:
		goto dc
	case 9:
		goto dd
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	r8 = *(*int32)(unsafe.Add(a, uint32(c)+512))
	if k != r8 {
		goto T
	}
	cO = c + 512
	r9 = m.G0
	a1 = r9 - 16
	m.G0 = a1
	ey = 4
	iE = *(*int32)(unsafe.Add(a, uint32(cO)))
	sa = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	iF = iE << 1
	if uint32(ey) < uint32(iF) {
		goto de
	}
	ez = ey
df:
	Fn3157(m, a1+ey, iE, sa, ez, 4, 8)
	a = m.M
	sb = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if sb != 1 {
		goto dg
	}
	sc = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	sd = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	Fn257(m, sc, sd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	wX = *(*int32)(unsafe.Add(a, uint32(c)+840))
	if uint32(wX) <= uint32(x) {
		goto dh
	}
	kY = *(*int32)(unsafe.Add(a, uint32(c)+844))
	if x != 0 {
		goto di
	}
	m.Env.Free(m, kY)
	a = m.M
	k1 = 4
dj:
	*(*int32)(unsafe.Add(a, uint32(c)+840)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+844)) = k1
dh:
	wY = *(*int32)(unsafe.Add(a, uint32(c)+852))
	if uint32(wY) <= uint32(bW) {
		goto dk
	}
	if bW != 0 {
		goto dl
	}
	m.Env.Free(m, c6)
	a = m.M
	k3 = 4
dm:
	*(*int32)(unsafe.Add(a, uint32(c)+852)) = bW
	*(*int32)(unsafe.Add(a, uint32(c)+856)) = k3
dk:
	base.MemoryCopy(m, c+888, c+528, int32(352))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	wZ = m.Env.Posix_memalign(m, c+28, int32(16), int32(368))
	a = m.M
	if wZ != 0 {
		goto V
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if df == 0 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(df))) = 4294967297
	base.MemoryCopy(m, df+8, c+880, int32(360))
	if vT == 0 {
		goto dn
	}
	m.Env.Free(m, e5)
	a = m.M
dn:
	if vS == 0 {
		goto do
	}
	m.Env.Free(m, ks)
	a = m.M
do:
	w0 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if w0 == 0 {
		goto dp
	}
	w1 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	m.Env.Free(m, w1)
	a = m.M
dp:
	if l == 0 {
		goto dq
	}
	m.Env.Free(m, eQ)
	a = m.M
dq:
	w2 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if w2 == 0 {
		goto dr
	}
	w3 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.Env.Free(m, w3)
	a = m.M
dr:
	w4 = *(*int32)(unsafe.Add(a, uint32(c)+512))
	if w4 == 0 {
		goto ds
	}
	w5 = *(*int32)(unsafe.Add(a, uint32(c)+516))
	m.Env.Free(m, w5)
	a = m.M
ds:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = df
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	w6 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = w6 + 1
	aO = c
	goto c
dt:
	*(*int32)(unsafe.Add(a, uint32(c)+828)) = kU
	goto U
du:
	Fn194(m, 1, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	jH = *(*int32)(unsafe.Add(a, uint32(c)+480))
	if jH == 0 {
		goto W
	}
	jI = *(*int32)(unsafe.Add(a, uint32(c)+476))
	o = jI
dv:
	u0 = *(*int32)(unsafe.Add(a, uint32(o)))
	switch u0 {
	default:
	case 1:
		goto dw
	case 2:
		goto dx
	case 3:
		goto dy
	case 4:
		goto dz
	case 5:
		goto dA
	case 6:
		goto dB
	case 7, 8:
		goto b
	}
	eU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(eU) < uint32(d) {
		goto dC
	}
	u7 = m.G1
	u8 = m.G0
	jS = 32
	as = u8 - jS
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = eU
	u9 = m.G2
	nJ = base.I64_extend_i32_u(u9+jS) << 32
	*(*int64)(unsafe.Add(a, uint32(as)+24)) = nJ | base.I64_extend_i32_u(as+8)
	*(*int64)(unsafe.Add(a, uint32(as)+16)) = nJ | base.I64_extend_i32_u(as+12)
	va = m.G1
	Fn217(m, va+1375, as+16, u7+529272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dD:
	bO = m.Env.Calloc(m, l, int32(1))
	a = m.M
	if bO == 0 {
		goto du
	}
	if q == 0 {
		eQ = bO
		goto q
	}
	jt = *(*int32)(unsafe.Add(a, uint32(c)+516))
	cV = jt
dE:
	br = *(*int32)(unsafe.Add(a, uint32(cV)))
	if uint32(l) <= uint32(br) {
		goto dF
	}
	ju = bO + br
	up = int32(*(*uint8)(unsafe.Add(a, uint32(ju))))
	if up == 1 {
		goto j
	}
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	if uint32(cW) < uint32(l) {
		goto dG
	}
	jE = cW
dH:
	uW = m.G1
	uX = m.G0
	jF = 32
	ar = uX - jF
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = jE
	uY = m.G2
	nI = base.I64_extend_i32_u(uY+jF) << 32
	*(*int64)(unsafe.Add(a, uint32(ar)+24)) = nI | base.I64_extend_i32_u(ar+8)
	*(*int64)(unsafe.Add(a, uint32(ar)+16)) = nI | base.I64_extend_i32_u(ar+12)
	uZ = m.G1
	Fn217(m, uZ+1375, ar+16, uW+531512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	js = h + 16
	if js != cI+l<<(uint(iu)%32) {
		k = q
		h = js
		e = e + 1
		v = u
		goto c3
	}
	goto dD
dI:
	*(*int32)(unsafe.Add(a, uint32(f+e<<2))) = sf
	q = k
	u = v
	goto a
r:
	if uint32(d) <= uint32(e) {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(f+e<<2))) = eN
	q = k
	u = v
	goto a
dK:
	*(*int32)(unsafe.Add(a, uint32(f+e<<2))) = sn
	q = k
	u = v
	goto a
dL:
	*(*int32)(unsafe.Add(a, uint32(f+e<<2))) = tb
	q = k
	u = v
	goto a
dM:
	*(*int32)(unsafe.Add(a, uint32(f+e<<2))) = tP
	q = k
	u = v
	goto a
dN:
	*(*int32)(unsafe.Add(a, uint32(f+e<<2))) = tU
	q = k
	u = v
	goto a
dO:
	*(*int32)(unsafe.Add(a, uint32(f+e<<2))) = t0
	q = k
	u = v
	goto a
dP:
	Fn194(m, 4, bM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dQ:
	jp = 0
	uh = m.G1
	ui = m.G0
	jq = 32
	ak = ui - jq
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = jp
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = jp
	uj = m.G2
	nB = base.I64_extend_i32_u(uj+jq) << 32
	*(*int64)(unsafe.Add(a, uint32(ak)+24)) = nB | base.I64_extend_i32_u(ak+8)
	*(*int64)(unsafe.Add(a, uint32(ak)+16)) = nB | base.I64_extend_i32_u(ak+12)
	uk = m.G1
	Fn217(m, uk+1375, ak+16, uh+531832)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dR:
	Fn194(m, 4, cS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dS:
	jn = 0
	ud = m.G1
	ue = m.G0
	jo = 32
	aj = ue - jo
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = jn
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = jn
	uf = m.G2
	nA = base.I64_extend_i32_u(uf+jo) << 32
	*(*int64)(unsafe.Add(a, uint32(aj)+24)) = nA | base.I64_extend_i32_u(aj+8)
	*(*int64)(unsafe.Add(a, uint32(aj)+16)) = nA | base.I64_extend_i32_u(aj+12)
	ug = m.G1
	Fn217(m, ug+1375, aj+16, ud+531752)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dT:
	*(*int64)(unsafe.Add(a, uint32(c)+880)) = base.I64_extend_i32_u(cQ)
	eM = m.G1
	ub = m.G0
	E = ub - 32
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 19
	*(*int32)(unsafe.Add(a, uint32(E))) = eM + 208274
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = eM + 530792
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = c + 880
	jl = m.G2
	nz = 32
	jm = 8
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = base.I64_extend_i32_u(jl+28)<<(uint(nz)%64) | base.I64_extend_i32_u(E+jm)
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = base.I64_extend_i32_u(jl+jm)<<(uint(nz)%64) | base.I64_extend_i32_u(E)
	uc = m.G1
	Fn217(m, uc+3518, E+16, eM+531720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dU:
	t9 = m.G1
	ua = m.G1
	Fn296(m, ua+76155, 43, t9+531736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dV:
	*(*int32)(unsafe.Add(a, uint32(c)+880)) = 0
	t7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	y3 = *(*int64)(unsafe.Add(a, uint32(t7)))
	*(*int64)(unsafe.Add(a, uint32(c)+884)) = y3
	t8 = Fn3305(m, c+160, c+880)
	a = m.M
	eN = t8
	goto r
dW:
	Fn194(m, 4, cP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c4:
	t5 = m.G1
	t6 = m.G1
	Fn296(m, t6+76155, 43, t5+528440)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dd:
	tZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+880)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+884)) = tZ
	t0 = Fn3305(m, c+160, c+880)
	a = m.M
	if uint32(e) < uint32(d) {
		goto dO
	}
	t1 = m.G1
	t2 = m.G0
	jk = 32
	ai = t2 - jk
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = e
	t3 = m.G2
	ny = base.I64_extend_i32_u(t3+jk) << 32
	*(*int64)(unsafe.Add(a, uint32(ai)+24)) = ny | base.I64_extend_i32_u(ai+8)
	*(*int64)(unsafe.Add(a, uint32(ai)+16)) = ny | base.I64_extend_i32_u(ai+12)
	t4 = m.G1
	Fn217(m, t4+1375, ai+16, t1+531928)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dc:
	*(*int32)(unsafe.Add(a, uint32(c)+880)) = 7
	tU = Fn3305(m, c+160, c+880)
	a = m.M
	if uint32(e) < uint32(d) {
		goto dN
	}
	tV = m.G1
	tW = m.G0
	jj = 32
	ah = tW - jj
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = e
	tX = m.G2
	nx = base.I64_extend_i32_u(tX+jj) << 32
	*(*int64)(unsafe.Add(a, uint32(ah)+24)) = nx | base.I64_extend_i32_u(ah+8)
	*(*int64)(unsafe.Add(a, uint32(ah)+16)) = nx | base.I64_extend_i32_u(ah+12)
	tY = m.G1
	Fn217(m, tY+1375, ah+16, tV+531912)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dX:
	*(*int32)(unsafe.Add(a, uint32(c)+880)) = 7
	tP = Fn3305(m, c+160, c+880)
	a = m.M
	if uint32(e) < uint32(d) {
		goto dM
	}
	tQ = m.G1
	tR = m.G0
	ji = 32
	ag = tR - ji
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = e
	tS = m.G2
	nw = base.I64_extend_i32_u(tS+ji) << 32
	*(*int64)(unsafe.Add(a, uint32(ag)+24)) = nw | base.I64_extend_i32_u(ag+8)
	*(*int64)(unsafe.Add(a, uint32(ag)+16)) = nw | base.I64_extend_i32_u(ag+12)
	tT = m.G1
	Fn217(m, tT+1375, ag+16, tQ+531896)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dY:
	tL = m.G1
	tM = m.G0
	jh = 32
	af = tM - jh
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = e
	tN = m.G2
	nv = base.I64_extend_i32_u(tN+jh) << 32
	*(*int64)(unsafe.Add(a, uint32(af)+24)) = nv | base.I64_extend_i32_u(af+8)
	*(*int64)(unsafe.Add(a, uint32(af)+16)) = nv | base.I64_extend_i32_u(af+12)
	tO = m.G1
	Fn217(m, tO+1375, af+16, tL+531880)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dZ:
	*(*int32)(unsafe.Add(a, uint32(c)+880)) = 5
	tF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	y2 = *(*int64)(unsafe.Add(a, uint32(tF)))
	*(*int64)(unsafe.Add(a, uint32(c)+884)) = base.I64_rotl(y2, int64(32))
	tG = Fn3305(m, c+160, c+880)
	a = m.M
	if uint32(d) <= uint32(e) {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(f+e<<2))) = tG
	q = k
	u = v
	goto a
d1:
	tx = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bM = bL << 2
	bq = m.Env.Malloc(m, bM)
	a = m.M
	if bq == 0 {
		goto dP
	}
	if bM == 0 {
		goto d2
	}
	base.MemoryCopy(m, bq, tx, bM)
d2:
	eI = bq + bM
	i8 = 1
	i9 = int32(uint32(bL) >> (uint(i8) % 32))
	if i9 == i8 {
		eL = 0
		goto d3
	}
	eJ = 0
	cU = eI + -4
	bN = bq
d4:
	ty = *(*int32)(unsafe.Add(a, uint32(cU)))
	tz = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = tz
	*(*int32)(unsafe.Add(a, uint32(bN))) = ty
	ja = 2
	jb = eI + (eJ^1073741822)<<(uint(ja)%32)
	tA = *(*int32)(unsafe.Add(a, uint32(jb)))
	jc = bN + 4
	tB = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = tB
	*(*int32)(unsafe.Add(a, uint32(jc))) = tA
	eK = eJ + ja
	if i9&268435454 != eK {
		eJ = eK
		cU = cU + -8
		bN = bN + 8
		goto d4
	}
	if bL&2 == 0 {
		goto d5
	}
	eL = eK
d3:
	jd = 2
	je = bq + eL<<(uint(jd)%32)
	tC = *(*int32)(unsafe.Add(a, uint32(je)))
	jf = eI + (eL^-1)<<(uint(jd)%32)
	tD = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = tD
	*(*int32)(unsafe.Add(a, uint32(jf))) = tC
d5:
	*(*int32)(unsafe.Add(a, uint32(c)+888)) = bL
	*(*int32)(unsafe.Add(a, uint32(c)+884)) = bq
	*(*int32)(unsafe.Add(a, uint32(c)+880)) = 4
	tE = Fn3305(m, c+160, c+880)
	a = m.M
	if uint32(d) <= uint32(e) {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(f+e<<2))) = tE
	q = k
	u = v
	goto a
d6:
	tg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	th = *(*int32)(unsafe.Add(a, uint32(tg)))
	ti = *(*int32)(unsafe.Add(a, uint32(c)+512))
	if k != ti {
		eH = v
		goto X
	}
	cT = c + 512
	tj = m.G0
	a3 = tj - 16
	m.G0 = a3
	eF = 4
	i3 = *(*int32)(unsafe.Add(a, uint32(cT)))
	tk = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	i4 = i3 << 1
	if uint32(eF) < uint32(i4) {
		goto d7
	}
	eG = eF
d8:
	Fn3157(m, a3+eF, i3, tk, eG, 4, 8)
	a = m.M
	tl = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if tl != 1 {
		goto d9
	}
	tm = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	tn = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	Fn257(m, tm, tn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ea:
	*(*int32)(unsafe.Add(a, uint32(c)+880)) = 7
	tb = Fn3305(m, c+160, c+880)
	a = m.M
	if uint32(e) < uint32(d) {
		goto dL
	}
	tc = m.G1
	td = m.G0
	i2 = 32
	ac = td - i2
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = e
	te = m.G2
	ns = base.I64_extend_i32_u(te+i2) << 32
	*(*int64)(unsafe.Add(a, uint32(ac)+24)) = ns | base.I64_extend_i32_u(ac+8)
	*(*int64)(unsafe.Add(a, uint32(ac)+16)) = ns | base.I64_extend_i32_u(ac+12)
	tf = m.G1
	Fn217(m, tf+1375, ac+16, tc+531816)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eb:
	s7 = m.G1
	s8 = m.G0
	i1 = 32
	ab = s8 - i1
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = e
	s9 = m.G2
	nr = base.I64_extend_i32_u(s9+i1) << 32
	*(*int64)(unsafe.Add(a, uint32(ab)+24)) = nr | base.I64_extend_i32_u(ab+8)
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = nr | base.I64_extend_i32_u(ab+12)
	ta = m.G1
	Fn217(m, ta+1375, ab+16, s7+531800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ec:
	*(*int32)(unsafe.Add(a, uint32(c)+880)) = 5
	s1 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	y1 = *(*int64)(unsafe.Add(a, uint32(s1)))
	*(*int64)(unsafe.Add(a, uint32(c)+884)) = y1
	s2 = Fn3305(m, c+160, c+880)
	a = m.M
	if uint32(d) <= uint32(e) {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(f+e<<2))) = s2
	q = k
	u = v
	goto a
ee:
	sZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cS = ex << 2
	eE = m.Env.Malloc(m, cS)
	a = m.M
	if eE == 0 {
		goto dR
	}
	if cS == 0 {
		goto ef
	}
	base.MemoryCopy(m, eE, sZ, cS)
ef:
	*(*int32)(unsafe.Add(a, uint32(c)+888)) = ex
	*(*int32)(unsafe.Add(a, uint32(c)+884)) = eE
	*(*int32)(unsafe.Add(a, uint32(c)+880)) = 4
	s0 = Fn3305(m, c+160, c+880)
	a = m.M
	if uint32(d) <= uint32(e) {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(f+e<<2))) = s0
	q = k
	u = v
	goto a
eg:
	sJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)))
	sL = *(*int32)(unsafe.Add(a, uint32(c)+512))
	if k != sL {
		goto Y
	}
	cR = c + 512
	sM = m.G0
	a2 = sM - 16
	m.G0 = a2
	eC = 4
	iU = *(*int32)(unsafe.Add(a, uint32(cR)))
	sN = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	iV = iU << 1
	if uint32(eC) < uint32(iV) {
		goto eh
	}
	eD = eC
ei:
	Fn3157(m, a2+eC, iU, sN, eD, 4, 8)
	a = m.M
	sO = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if sO != 1 {
		goto ej
	}
	sP = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	sQ = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	Fn257(m, sP, sQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	if 2147483646 < uint32(cQ) {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(c)+896)) = cQ
	*(*int32)(unsafe.Add(a, uint32(c)+892)) = cN
	*(*int32)(unsafe.Add(a, uint32(c)+888)) = cM
	*(*int32)(unsafe.Add(a, uint32(c)+884)) = r6
	*(*int32)(unsafe.Add(a, uint32(c)+880)) = 6
	sE = Fn3305(m, c+160, c+880)
	a = m.M
	if uint32(d) <= uint32(e) {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(f+e<<2))) = sE
	q = k
	u = v
	goto a
el:
	iS = cN<<1 + iC + -1
	if iS == 0 {
		goto dU
	}
	cQ = iS
	goto Z
aa:
	iQ = m.G1
	sB = m.G0
	bp = sB - 16
	m.G0 = bp
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = 21
	*(*int32)(unsafe.Add(a, uint32(bp))) = iQ + 208253
	sC = m.G2
	iR = 8
	*(*int64)(unsafe.Add(a, uint32(bp)+8)) = base.I64_extend_i32_u(sC+iR)<<32 | base.I64_extend_i32_u(bp)
	sD = m.G1
	Fn217(m, sD+3861, bp+iR, iQ+531688)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
em:
	sx = m.G1
	sy = m.G0
	iP = 32
	X = sy - iP
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = e
	sz = m.G2
	nn = base.I64_extend_i32_u(sz+iP) << 32
	*(*int64)(unsafe.Add(a, uint32(X)+24)) = nn | base.I64_extend_i32_u(X+8)
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = nn | base.I64_extend_i32_u(X+12)
	sA = m.G1
	Fn217(m, sA+1375, X+16, sx+531656)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
en:
	*(*int64)(unsafe.Add(a, uint32(c)+880)) = base.I64_extend_i32_u(cL)
	eB = m.G1
	sv = m.G0
	D = sv - 32
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 19
	*(*int32)(unsafe.Add(a, uint32(D))) = eB + 208274
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = eB + 530792
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = c + 880
	iN = m.G2
	nm = 32
	iO = 8
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = base.I64_extend_i32_u(iN+28)<<(uint(nm)%64) | base.I64_extend_i32_u(D+iO)
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = base.I64_extend_i32_u(iN+iO)<<(uint(nm)%64) | base.I64_extend_i32_u(D)
	sw = m.G1
	Fn217(m, sw+3518, D+16, eB+531672)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	iL = m.G1
	ss = m.G0
	bo = ss - 16
	m.G0 = bo
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = 21
	*(*int32)(unsafe.Add(a, uint32(bo))) = iL + 208253
	st = m.G2
	iM = 8
	*(*int64)(unsafe.Add(a, uint32(bo)+8)) = base.I64_extend_i32_u(st+iM)<<32 | base.I64_extend_i32_u(bo)
	su = m.G1
	Fn217(m, su+3861, bo+iM, iL+531640)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c7:
	y0 = *(*int64)(unsafe.Add(a, uint32(h)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+884)) = y0
	*(*int32)(unsafe.Add(a, uint32(c)+880)) = 3
	sn = Fn3305(m, c+160, c+880)
	a = m.M
	if uint32(e) < uint32(d) {
		goto dK
	}
	so = m.G1
	sp = m.G0
	iK = 32
	W = sp - iK
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = e
	sq = m.G2
	nl = base.I64_extend_i32_u(sq+iK) << 32
	*(*int64)(unsafe.Add(a, uint32(W)+24)) = nl | base.I64_extend_i32_u(W+8)
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = nl | base.I64_extend_i32_u(W+12)
	sr = m.G1
	Fn217(m, sr+1375, W+16, so+531624)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eo:
	*(*int32)(unsafe.Add(a, uint32(c)+880)) = 7
	sm = Fn3305(m, c+160, c+880)
	a = m.M
	eN = sm
	goto r
ep:
	sk = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cP = ew << 3
	eA = m.Env.Malloc(m, cP)
	a = m.M
	if eA == 0 {
		goto dW
	}
	if cP == 0 {
		goto eq
	}
	base.MemoryCopy(m, eA, sk, cP)
eq:
	*(*int32)(unsafe.Add(a, uint32(c)+888)) = ew
	*(*int32)(unsafe.Add(a, uint32(c)+884)) = eA
	*(*int32)(unsafe.Add(a, uint32(c)+880)) = 1
	sl = Fn3305(m, c+160, c+880)
	a = m.M
	eN = sl
	goto r
c5:
	yZ = *(*int64)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+880)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+884)) = yZ
	sf = Fn3305(m, c+160, c+880)
	a = m.M
	if uint32(e) < uint32(d) {
		goto dI
	}
	sg = m.G1
	sh = m.G0
	iJ = 32
	V = sh - iJ
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = e
	si = m.G2
	nk = base.I64_extend_i32_u(si+iJ) << 32
	*(*int64)(unsafe.Add(a, uint32(V)+24)) = nk | base.I64_extend_i32_u(V+8)
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = nk | base.I64_extend_i32_u(V+12)
	sj = m.G1
	Fn217(m, sj+1375, V+16, sg+531592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
db:
	bL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	switch bL {
	case 0:
		goto dX
	case 1:
		goto d6
	case 2:
		goto dZ
	default:
		goto d1
	}
da:
	ex = *(*int32)(unsafe.Add(a, uint32(h)+12))
	switch ex {
	case 0:
		goto ea
	case 1:
		goto eg
	case 2:
		goto ec
	default:
		goto ee
	}
c9:
	cM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iA = *(*int32)(unsafe.Add(a, uint32(c)+468))
	r3 = *(*int32)(unsafe.Add(a, uint32(iA)+16))
	if uint32(r3) <= uint32(cM) {
		goto aa
	}
	cN = *(*int32)(unsafe.Add(a, uint32(h)+8))
	r4 = *(*int32)(unsafe.Add(a, uint32(iA)+12))
	iB = r4 + cM<<3
	r5 = *(*int32)(unsafe.Add(a, uint32(iB)+4))
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	if uint32(int32(uint32(r5-iC)>>1)) < uint32(cN) {
		goto aa
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if cN != 0 {
		goto el
	}
	iD = 1
	cQ = cM<<(uint(iD)%32) | iD
	goto Z
c8:
	cJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iw = *(*int32)(unsafe.Add(a, uint32(c)+468))
	rY = *(*int32)(unsafe.Add(a, uint32(iw)+16))
	if uint32(rY) <= uint32(cJ) {
		goto ab
	}
	cK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	rZ = *(*int32)(unsafe.Add(a, uint32(iw)+12))
	ix = rZ + cJ<<3
	r0 = *(*int32)(unsafe.Add(a, uint32(ix)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	if uint32(int32(uint32(r0-iy)>>1)) < uint32(cK) {
		goto ab
	}
	iz = 1
	if cK != 0 {
		goto er
	}
	cL = cJ << (uint(iz) % 32)
es:
	if 2147483646 < uint32(cL) {
		goto en
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+896)) = cL
	*(*int32)(unsafe.Add(a, uint32(c)+892)) = cK
	*(*int32)(unsafe.Add(a, uint32(c)+888)) = cJ
	*(*int32)(unsafe.Add(a, uint32(c)+884)) = r1
	*(*int32)(unsafe.Add(a, uint32(c)+880)) = 6
	r2 = Fn3305(m, c+160, c+880)
	a = m.M
	if uint32(d) <= uint32(e) {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(f+e<<2))) = r2
	q = k
	u = v
	goto a
c6:
	ew = *(*int32)(unsafe.Add(a, uint32(h)+12))
	switch ew {
	case 0:
		goto eo
	case 1:
		goto dV
	default:
		goto ep
	}
er:
	cL = cK<<(uint(iz)%32) + iy + -2
	goto es
T:
	iG = *(*int32)(unsafe.Add(a, uint32(c)+516))
	iH = iG + k<<3
	*(*int32)(unsafe.Add(a, uint32(iH)+4)) = r7
	*(*int32)(unsafe.Add(a, uint32(iH))) = e
	iI = k + 1
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = iI
	q = iI
	u = iG
	goto a
de:
	ez = iF
	goto df
dg:
	se = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	*(*int32)(unsafe.Add(a, uint32(cO))) = ez
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = se
	m.G0 = a1 + 16
	goto T
ek:
	sF = m.G1
	sG = m.G0
	iT = 32
	Y = sG - iT
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = e
	sH = m.G2
	no = base.I64_extend_i32_u(sH+iT) << 32
	*(*int64)(unsafe.Add(a, uint32(Y)+24)) = no | base.I64_extend_i32_u(Y+8)
	*(*int64)(unsafe.Add(a, uint32(Y)+16)) = no | base.I64_extend_i32_u(Y+12)
	sI = m.G1
	Fn217(m, sI+1375, Y+16, sF+531704)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	iW = *(*int32)(unsafe.Add(a, uint32(c)+516))
	iX = iW + k<<3
	*(*int32)(unsafe.Add(a, uint32(iX)+4)) = sK
	*(*int32)(unsafe.Add(a, uint32(iX))) = e
	iY = k + 1
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = iY
	sS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if sS == 0 {
		goto dS
	}
	if uint32(d) <= uint32(e) {
		goto et
	}
	sT = *(*int32)(unsafe.Add(a, uint32(h)+8))
	sU = *(*int32)(unsafe.Add(a, uint32(sT)))
	*(*int32)(unsafe.Add(a, uint32(f+e<<2))) = sU
	q = iY
	u = iW
	goto a
eh:
	eD = iV
	goto ei
ej:
	sR = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	*(*int32)(unsafe.Add(a, uint32(cR))) = eD
	*(*int32)(unsafe.Add(a, uint32(cR)+4)) = sR
	m.G0 = a2 + 16
	goto Y
et:
	sV = m.G1
	sW = m.G0
	iZ = 32
	Z = sW - iZ
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = e
	sX = m.G2
	np = base.I64_extend_i32_u(sX+iZ) << 32
	*(*int64)(unsafe.Add(a, uint32(Z)+24)) = np | base.I64_extend_i32_u(Z+8)
	*(*int64)(unsafe.Add(a, uint32(Z)+16)) = np | base.I64_extend_i32_u(Z+12)
	sY = m.G1
	Fn217(m, sY+1375, Z+16, sV+531768)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ed:
	s3 = m.G1
	s4 = m.G0
	i0 = 32
	aa = s4 - i0
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = e
	s5 = m.G2
	nq = base.I64_extend_i32_u(s5+i0) << 32
	*(*int64)(unsafe.Add(a, uint32(aa)+24)) = nq | base.I64_extend_i32_u(aa+8)
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = nq | base.I64_extend_i32_u(aa+12)
	s6 = m.G1
	Fn217(m, s6+1375, aa+16, s3+531784)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	i5 = eH + k<<3
	*(*int32)(unsafe.Add(a, uint32(i5)+4)) = th
	*(*int32)(unsafe.Add(a, uint32(i5))) = e
	i6 = k + 1
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = i6
	tq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if tq == 0 {
		goto dQ
	}
	if uint32(d) <= uint32(e) {
		goto eu
	}
	tr = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ts = *(*int32)(unsafe.Add(a, uint32(tr)))
	*(*int32)(unsafe.Add(a, uint32(f+e<<2))) = ts
	q = i6
	u = eH
	goto a
ev:
	tp = *(*int32)(unsafe.Add(a, uint32(c)+516))
	eH = tp
	goto X
d7:
	eG = i4
	goto d8
d9:
	to = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	*(*int32)(unsafe.Add(a, uint32(cT))) = eG
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = to
	m.G0 = a3 + 16
	goto ev
eu:
	tt = m.G1
	tu = m.G0
	i7 = 32
	ad = tu - i7
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = e
	tv = m.G2
	nt = base.I64_extend_i32_u(tv+i7) << 32
	*(*int64)(unsafe.Add(a, uint32(ad)+24)) = nt | base.I64_extend_i32_u(ad+8)
	*(*int64)(unsafe.Add(a, uint32(ad)+16)) = nt | base.I64_extend_i32_u(ad+12)
	tw = m.G1
	Fn217(m, tw+1375, ad+16, tt+531848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d0:
	tH = m.G1
	tI = m.G0
	jg = 32
	ae = tI - jg
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = e
	tJ = m.G2
	nu = base.I64_extend_i32_u(tJ+jg) << 32
	*(*int64)(unsafe.Add(a, uint32(ae)+24)) = nu | base.I64_extend_i32_u(ae+8)
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = nu | base.I64_extend_i32_u(ae+12)
	tK = m.G1
	Fn217(m, tK+1375, ae+16, tH+531864)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dJ:
	ul = m.G1
	um = m.G0
	jr = 32
	al = um - jr
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = e
	un = m.G2
	nC = base.I64_extend_i32_u(un+jr) << 32
	*(*int64)(unsafe.Add(a, uint32(al)+24)) = nC | base.I64_extend_i32_u(al+8)
	*(*int64)(unsafe.Add(a, uint32(al)+16)) = nC | base.I64_extend_i32_u(al+12)
	uo = m.G1
	Fn217(m, uo+1375, al+16, ul+531608)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ew:
	eQ = bO
	goto q
j:
	jG = cV + 8
	if jG != jt+q<<3 {
		cV = jG
		goto dE
	}
	goto ew
dG:
	bP = cW
ex:
	bQ = cI + bP<<4
	uu = *(*int32)(unsafe.Add(a, uint32(bQ)))
	switch uu {
	case 0:
		goto ey
	default:
	case 6:
		goto ez
	case 7:
		goto eA
	}
ac:
	if uint32(d) <= uint32(bP) {
		goto eB
	}
	if uint32(d) <= uint32(br) {
		goto eC
	}
	jx = 2
	jy = f + bP<<(uint(jx)%32)
	uy = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(f+br<<(uint(jx)%32)))) = uy
	uz = 1
	*(*uint8)(unsafe.Add(a, uint32(ju))) = uint8(uz)
	bs = cW
eD:
	bR = cI + bs<<4
	uA = *(*int32)(unsafe.Add(a, uint32(bR)))
	switch uA {
	case 0:
		goto eE
	default:
		goto j
	case 6:
		goto eF
	case 7:
		goto eG
	}
dF:
	uq = m.G1
	ur = m.G0
	jv = 32
	am = ur - jv
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = br
	us = m.G2
	nD = base.I64_extend_i32_u(us+jv) << 32
	*(*int64)(unsafe.Add(a, uint32(am)+24)) = nD | base.I64_extend_i32_u(am+8)
	*(*int64)(unsafe.Add(a, uint32(am)+16)) = nD | base.I64_extend_i32_u(am+12)
	ut = m.G1
	Fn217(m, ut+1375, am+16, uq+531496)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	eO = *(*int32)(unsafe.Add(a, uint32(jw)))
	if uint32(l) <= uint32(eO) {
		jE = eO
		goto dH
	}
	bP = eO
	goto ex
ae:
	ux = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	jw = ux
	goto ad
ez:
	uw = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	if uw != 1 {
		goto ac
	}
	goto ae
ey:
	jw = bQ + 4
	goto ad
eA:
	uv = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	if uv != 1 {
		goto ac
	}
	goto ae
eH:
	uS = m.G1
	uT = m.G0
	jD = 32
	aq = uT - jD
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = bs
	uU = m.G2
	nH = base.I64_extend_i32_u(uU+jD) << 32
	*(*int64)(unsafe.Add(a, uint32(aq)+24)) = nH | base.I64_extend_i32_u(aq+8)
	*(*int64)(unsafe.Add(a, uint32(aq)+16)) = nH | base.I64_extend_i32_u(aq+12)
	uV = m.G1
	Fn217(m, uV+1375, aq+16, uS+531576)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eC:
	uO = m.G1
	uP = m.G0
	jC = 32
	ap = uP - jC
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = br
	uQ = m.G2
	nG = base.I64_extend_i32_u(uQ+jC) << 32
	*(*int64)(unsafe.Add(a, uint32(ap)+24)) = nG | base.I64_extend_i32_u(ap+8)
	*(*int64)(unsafe.Add(a, uint32(ap)+16)) = nG | base.I64_extend_i32_u(ap+12)
	uR = m.G1
	Fn217(m, uR+1375, ap+16, uO+531544)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eB:
	uK = m.G1
	uL = m.G0
	jB = 32
	ao = uL - jB
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = bP
	uM = m.G2
	nF = base.I64_extend_i32_u(uM+jB) << 32
	*(*int64)(unsafe.Add(a, uint32(ao)+24)) = nF | base.I64_extend_i32_u(ao+8)
	*(*int64)(unsafe.Add(a, uint32(ao)+16)) = nF | base.I64_extend_i32_u(ao+12)
	uN = m.G1
	Fn217(m, uN+1375, ao+16, uK+531528)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eI:
	uG = m.G1
	uH = m.G0
	jA = 32
	an = uH - jA
	m.G0 = an
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = eP
	uI = m.G2
	nE = base.I64_extend_i32_u(uI+jA) << 32
	*(*int64)(unsafe.Add(a, uint32(an)+24)) = nE | base.I64_extend_i32_u(an+8)
	*(*int64)(unsafe.Add(a, uint32(an)+16)) = nE | base.I64_extend_i32_u(an+12)
	uJ = m.G1
	Fn217(m, uJ+1375, an+16, uG+531560)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	if uint32(d) <= uint32(bs) {
		goto eH
	}
	eP = *(*int32)(unsafe.Add(a, uint32(jz)))
	uE = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(f+bs<<2))) = uE
	uF = 1
	*(*uint8)(unsafe.Add(a, uint32(bO+bs))) = uint8(uF)
	if uint32(eP) < uint32(l) {
		bs = eP
		goto eD
	}
	goto eI
eE:
	jz = bR + 4
	goto af
ag:
	uD = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	jz = uD
	goto af
eF:
	uC = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	if uC != 1 {
		goto j
	}
	goto ag
eG:
	uB = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	if uB != 1 {
		goto j
	}
	goto ag
W:
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+448))
	if uint32(d) <= uint32(eZ) {
		goto eJ
	}
	vI = *(*int32)(unsafe.Add(a, uint32(f+eZ<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = vI
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+452))
	if uint32(d) <= uint32(e0) {
		goto eK
	}
	vJ = *(*int32)(unsafe.Add(a, uint32(f+e0<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+452)) = vJ
	j1 = *(*int32)(unsafe.Add(a, uint32(c)+492))
	if j1 == 0 {
		goto eL
	}
	vK = *(*int32)(unsafe.Add(a, uint32(c)+488))
	j2 = j1 << 2
	c0 = vK
eM:
	e1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if uint32(d) <= uint32(e1) {
		goto eN
	}
	vL = *(*int32)(unsafe.Add(a, uint32(f+e1<<2)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = vL
	j3 = j2 + -4
	if j3 != 0 {
		j2 = j3
		c0 = c0 + 4
		goto eM
	}
eL:
	base.MemoryCopy(m, c+528, c+160, int32(352))
	j4 = 0
	base.MemoryFill(m, c+880, j4, int32(256))
	c1 = j4
	c2 = 1
eO:
	j5 = c2 + -1
	j6 = c + 784 + int32(uint32(j5)>>3)&16
	y4 = *(*int64)(unsafe.Add(a, uint32(j6)))
	y5 = *(*int64)(unsafe.Add(a, uint32(j6)+8))
	m.Env.X__lshrti3(m, c, y4, y5, j5&127)
	a = m.M
	y6 = *(*int64)(unsafe.Add(a, uint32(c)))
	if y6&1 == 0 {
		e2 = c1
		goto eP
	}
	j7 = 255
	if c1&j7 == j7 {
		goto eQ
	}
	e2 = c1 + 1
eP:
	*(*uint8)(unsafe.Add(a, uint32(c+880+c2))) = uint8(e2)
	j8 = c2 + 1
	if j8 != 256 {
		c1 = e2
		c2 = j8
		goto eO
	}
	w = c + 880
	base.MemoryCopy(m, c+528, w, int32(256))
	j9 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = j9
	nR = 17179869184
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = nR
	x = *(*int32)(unsafe.Add(a, uint32(c)+848))
	*(*int64)(unsafe.Add(a, uint32(c)+896)) = 4
	*(*int64)(unsafe.Add(a, uint32(c)+888)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+880)) = nR
	*(*int32)(unsafe.Add(a, uint32(c)+904)) = j9
	vM = m.G0
	c3 = vM - 16
	m.G0 = c3
	if x <= -1 {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = 0
	bS = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(x) <= uint32(bS) {
		ki = x
		goto eS
	}
	bT = x - bS
	vN = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(bT) <= uint32(vN-bS) {
		c4 = bS
		goto eT
	}
	ka = 4
	Fn3153(m, w, bS, bT, ka, ka)
	a = m.M
	vO = *(*int32)(unsafe.Add(a, uint32(w)+8))
	c4 = vO
eT:
	kb = *(*int32)(unsafe.Add(a, uint32(w)+4))
	kc = 2
	kd = kb + c4<<(uint(kc)%32)
	if uint32(bT) < uint32(kc) {
		kg = c4
		kh = kd
		goto eU
	}
	ke = bT<<2 + -4
	if ke == 0 {
		goto eV
	}
	base.MemoryFill(m, kd, int32(0), ke)
eV:
	kf = c4 + bT
	kg = kf + -1
	kh = kb + kf<<2 + -4
eU:
	*(*int32)(unsafe.Add(a, uint32(kh))) = 0
	ki = kg + 1
eS:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ki
	bU = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if uint32(x) <= uint32(bU) {
		kr = x
		goto eW
	}
	bV = x - bU
	vP = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if uint32(bV) <= uint32(vP-bU) {
		c5 = bU
		goto eX
	}
	kj = 4
	Fn3153(m, c+892, bU, bV, kj, kj)
	a = m.M
	vQ = *(*int32)(unsafe.Add(a, uint32(w)+20))
	c5 = vQ
eX:
	kk = *(*int32)(unsafe.Add(a, uint32(w)+16))
	kl = 2
	km = kk + c5<<(uint(kl)%32)
	if uint32(bV) < uint32(kl) {
		kp = km
		kq = c5
		goto eY
	}
	kn = bV<<2 + -4
	if kn == 0 {
		goto eZ
	}
	base.MemoryFill(m, km, int32(0), kn)
eZ:
	ko = c5 + bV
	kp = kk + ko<<2 + -4
	kq = ko + -1
eY:
	*(*int32)(unsafe.Add(a, uint32(kp))) = 0
	kr = kq + 1
eW:
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = kr
	m.G0 = c3 + 16
	bW = *(*int32)(unsafe.Add(a, uint32(c)+860))
	e4 = bW << 2
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+856))
	ks = *(*int32)(unsafe.Add(a, uint32(c)+896))
	vS = *(*int32)(unsafe.Add(a, uint32(c)+892))
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+884))
	vT = *(*int32)(unsafe.Add(a, uint32(c)+880))
	if bW == 0 {
		goto U
	}
	kt = *(*int32)(unsafe.Add(a, uint32(c)+900))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+888))
	vU = *(*int32)(unsafe.Add(a, uint32(c)+828))
	vV = *(*int32)(unsafe.Add(a, uint32(c)+844))
	ku = 4
	e6 = c6
	kv = vU
e0:
	vW = *(*int32)(unsafe.Add(a, uint32(e6)))
	vX = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if vX != 0 {
		kz = ku
		goto ah
	}
	c8 = c + 96
	vY = m.G0
	a4 = vY - 16
	m.G0 = a4
	e7 = 4
	kw = *(*int32)(unsafe.Add(a, uint32(c8)))
	vZ = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	kx = kw << 1
	if uint32(e7) < uint32(kx) {
		goto e1
	}
	e8 = e7
e2:
	ky = 4
	Fn3157(m, a4+e7, kw, vZ, e8, ky, ky)
	a = m.M
	v0 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if v0 != 1 {
		goto e3
	}
	v1 = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	v2 = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	Fn257(m, v1, v2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e4:
	goto W
b:
	j0 = o + 20
	if j0 != jI+jH*20 {
		o = j0
		goto dv
	}
	goto e4
e5:
	vH = *(*int32)(unsafe.Add(a, uint32(f+eV<<2)))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = vH
	goto b
e6:
	vG = *(*int32)(unsafe.Add(a, uint32(f+eX<<2)))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = vG
	goto b
e7:
	vF = *(*int32)(unsafe.Add(a, uint32(f+eY<<2)))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = vF
	goto b
dC:
	vE = *(*int32)(unsafe.Add(a, uint32(f+eU<<2)))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = vE
	goto b
dB:
	eY = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(eY) < uint32(d) {
		goto e7
	}
	vA = m.G1
	vB = m.G0
	jZ = 32
	az = vB - jZ
	m.G0 = az
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = eY
	vC = m.G2
	nQ = base.I64_extend_i32_u(vC+jZ) << 32
	*(*int64)(unsafe.Add(a, uint32(az)+24)) = nQ | base.I64_extend_i32_u(az+8)
	*(*int64)(unsafe.Add(a, uint32(az)+16)) = nQ | base.I64_extend_i32_u(az+12)
	vD = m.G1
	Fn217(m, vD+1375, az+16, vA+529384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dA:
	eW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(eW) < uint32(d) {
		goto e8
	}
	vr = m.G1
	vs = m.G0
	jX = 32
	ax = vs - jX
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = eW
	vt = m.G2
	nO = base.I64_extend_i32_u(vt+jX) << 32
	*(*int64)(unsafe.Add(a, uint32(ax)+24)) = nO | base.I64_extend_i32_u(ax+8)
	*(*int64)(unsafe.Add(a, uint32(ax)+16)) = nO | base.I64_extend_i32_u(ax+12)
	vu = m.G1
	Fn217(m, vu+1375, ax+16, vr+529352)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e9:
	vn = m.G1
	vo = m.G0
	jW = 32
	aw = vo - jW
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = eT
	vp = m.G2
	nN = base.I64_extend_i32_u(vp+jW) << 32
	*(*int64)(unsafe.Add(a, uint32(aw)+24)) = nN | base.I64_extend_i32_u(aw+8)
	*(*int64)(unsafe.Add(a, uint32(aw)+16)) = nN | base.I64_extend_i32_u(aw+12)
	vq = m.G1
	Fn217(m, vq+1375, aw+16, vn+529336)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dy:
	eV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(eV) < uint32(d) {
		goto e5
	}
	vj = m.G1
	vk = m.G0
	jV = 32
	av = vk - jV
	m.G0 = av
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = eV
	vl = m.G2
	nM = base.I64_extend_i32_u(vl+jV) << 32
	*(*int64)(unsafe.Add(a, uint32(av)+24)) = nM | base.I64_extend_i32_u(av+8)
	*(*int64)(unsafe.Add(a, uint32(av)+16)) = nM | base.I64_extend_i32_u(av+12)
	vm = m.G1
	Fn217(m, vm+1375, av+16, vj+529320)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fa:
	vf = m.G1
	vg = m.G0
	jU = 32
	au = vg - jU
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = eS
	vh = m.G2
	nL = base.I64_extend_i32_u(vh+jU) << 32
	*(*int64)(unsafe.Add(a, uint32(au)+24)) = nL | base.I64_extend_i32_u(au+8)
	*(*int64)(unsafe.Add(a, uint32(au)+16)) = nL | base.I64_extend_i32_u(au+12)
	vi = m.G1
	Fn217(m, vi+1375, au+16, vf+529304)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fb:
	vb = m.G1
	vc = m.G0
	jT = 32
	at = vc - jT
	m.G0 = at
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = eR
	vd = m.G2
	nK = base.I64_extend_i32_u(vd+jT) << 32
	*(*int64)(unsafe.Add(a, uint32(at)+24)) = nK | base.I64_extend_i32_u(at+8)
	*(*int64)(unsafe.Add(a, uint32(at)+16)) = nK | base.I64_extend_i32_u(at+12)
	ve = m.G1
	Fn217(m, ve+1375, at+16, vb+529288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dz:
	jP = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if jP == 0 {
		goto b
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cZ = u5
	jQ = jP << 2
fc:
	eT = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if uint32(d) <= uint32(eT) {
		goto e9
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(f+eT<<2)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = u6
	jR = jQ + -4
	if jR != 0 {
		cZ = cZ + 4
		jQ = jR
		goto fc
	}
	goto b
dx:
	jM = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if jM == 0 {
		goto b
	}
	u3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cY = u3
	jN = jM << 2
fd:
	eS = *(*int32)(unsafe.Add(a, uint32(cY)))
	if uint32(d) <= uint32(eS) {
		goto fa
	}
	u4 = *(*int32)(unsafe.Add(a, uint32(f+eS<<2)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = u4
	jO = jN + -4
	if jO != 0 {
		cY = cY + 4
		jN = jO
		goto fd
	}
	goto b
dw:
	jJ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if jJ == 0 {
		goto b
	}
	u1 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cX = u1
	jK = jJ << 3
fe:
	eR = *(*int32)(unsafe.Add(a, uint32(cX)))
	if uint32(d) <= uint32(eR) {
		goto fb
	}
	u2 = *(*int32)(unsafe.Add(a, uint32(f+eR<<2)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = u2
	jL = jK + -8
	if jL != 0 {
		cX = cX + 8
		jK = jL
		goto fe
	}
	goto b
e8:
	vv = *(*int32)(unsafe.Add(a, uint32(f+eW<<2)))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = vv
	eX = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(eX) < uint32(d) {
		goto e6
	}
	vw = m.G1
	vx = m.G0
	jY = 32
	ay = vx - jY
	m.G0 = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = eX
	vy = m.G2
	nP = base.I64_extend_i32_u(vy+jY) << 32
	*(*int64)(unsafe.Add(a, uint32(ay)+24)) = nP | base.I64_extend_i32_u(ay+8)
	*(*int64)(unsafe.Add(a, uint32(ay)+16)) = nP | base.I64_extend_i32_u(ay+12)
	vz = m.G1
	Fn217(m, vz+1375, ay+16, vw+529368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eJ:
	wT = m.G1
	wU = m.G0
	kX = 32
	aN = wU - kX
	m.G0 = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = eZ
	wV = m.G2
	nZ = base.I64_extend_i32_u(wV+kX) << 32
	*(*int64)(unsafe.Add(a, uint32(aN)+24)) = nZ | base.I64_extend_i32_u(aN+8)
	*(*int64)(unsafe.Add(a, uint32(aN)+16)) = nZ | base.I64_extend_i32_u(aN+12)
	wW = m.G1
	Fn217(m, wW+1375, aN+16, wT+528712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eK:
	wP = m.G1
	wQ = m.G0
	kW = 32
	aM = wQ - kW
	m.G0 = aM
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = e0
	wR = m.G2
	nY = base.I64_extend_i32_u(wR+kW) << 32
	*(*int64)(unsafe.Add(a, uint32(aM)+24)) = nY | base.I64_extend_i32_u(aM+8)
	*(*int64)(unsafe.Add(a, uint32(aM)+16)) = nY | base.I64_extend_i32_u(aM+12)
	wS = m.G1
	Fn217(m, wS+1375, aM+16, wP+528728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eN:
	wL = m.G1
	wM = m.G0
	kV = 32
	aL = wM - kV
	m.G0 = aL
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = e1
	wN = m.G2
	nX = base.I64_extend_i32_u(wN+kV) << 32
	*(*int64)(unsafe.Add(a, uint32(aL)+24)) = nX | base.I64_extend_i32_u(aL+8)
	*(*int64)(unsafe.Add(a, uint32(aL)+16)) = nX | base.I64_extend_i32_u(aL+12)
	wO = m.G1
	Fn217(m, wO+1375, aL+16, wL+528744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eQ:
	wJ = m.G1
	wK = m.G1
	Fn296(m, wK+76155, 43, wJ+531144)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eR:
	vR = m.G2
	e3 = m.G1
	*(*int64)(unsafe.Add(a, uint32(c3)+8)) = base.I64_extend_i32_u(vR+39)<<32 | base.I64_extend_i32_u(e3+206964)
	Fn217(m, e3+2171, c3+8, e3+531320)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	kA = e6 + 4
	*(*int32)(unsafe.Add(a, uint32(kz))) = vW
	kB = 0
	v5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+866)))
	v6 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	aA = kB
	F = v6
	G = 1
	aB = kB
	a5 = v5
ff:
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = H
	v7 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	c9 = H << 2
	I = *(*int32)(unsafe.Add(a, uint32(F+c9)))
	*(*int32)(unsafe.Add(a, uint32(c)+1240)) = I
	if uint32(kt) <= uint32(I) {
		goto fg
	}
	kC = ks + I<<2
	da = *(*int32)(unsafe.Add(a, uint32(kC)))
	if uint32(aA) <= uint32(da) {
		goto fh
	}
	if uint32(c7) <= uint32(da) {
		goto fi
	}
	v8 = *(*int32)(unsafe.Add(a, uint32(e5+da<<2)))
	if v8 == I {
		a8 = aA
		aH = F
		aI = H
		aJ = aB
		aK = a5
		goto d
	}
fh:
	*(*int32)(unsafe.Add(a, uint32(c)+1244)) = aA
	if uint32(aA) < uint32(c7) {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c7
	kD = m.G2
	nS = 32
	*(*int64)(unsafe.Add(a, uint32(c)+896)) = base.I64_extend_i32_u(kD+359)<<(uint(nS)%64) | base.I64_extend_i32_u(c+1240)
	nT = base.I64_extend_i32_u(kD+39) << (uint(nS) % 64)
	*(*int64)(unsafe.Add(a, uint32(c)+888)) = nT | base.I64_extend_i32_u(c+28)
	*(*int64)(unsafe.Add(a, uint32(c)+880)) = nT | base.I64_extend_i32_u(c+1244)
	kE = m.G1
	v9 = m.G0
	aC = v9 - 32
	m.G0 = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = c + 880
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = kE + 1936
	wa = 1
	*(*uint16)(unsafe.Add(a, uint32(aC)+28)) = uint16(wa)
	*(*int32)(unsafe.Add(a, uint32(aC)+24)) = kE + 531288
	*(*int32)(unsafe.Add(a, uint32(aC)+20)) = aC + 12
	Fn2771(m, aC+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fk:
	v4 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	kz = v4
	goto ah
e1:
	e8 = kx
	goto e2
e3:
	v3 = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	*(*int32)(unsafe.Add(a, uint32(c8))) = e8
	*(*int32)(unsafe.Add(a, uint32(c8)+4)) = v3
	m.G0 = a4 + 16
	goto fk
fl:
	*(*uint8)(unsafe.Add(a, uint32(c)+866)) = uint8(aK)
	kU = aJ | kv
	if kA == c6+e4 {
		goto dt
	}
	ku = aH
	e6 = kA
	kv = kU
	goto e0
d:
	if aI != 0 {
		aA = a8
		F = aH
		G = aI
		aB = aJ
		a5 = aK
		goto ff
	}
	goto fl
fm:
	a8 = bt
	aH = F
	aI = H
	aJ = aB
	aK = 1
	goto d
fi:
	wF = m.G1
	wG = m.G0
	kT = 32
	aG = wG - kT
	m.G0 = aG
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = c7
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = da
	wH = m.G2
	nW = base.I64_extend_i32_u(wH+kT) << 32
	*(*int64)(unsafe.Add(a, uint32(aG)+24)) = nW | base.I64_extend_i32_u(aG+8)
	*(*int64)(unsafe.Add(a, uint32(aG)+16)) = nW | base.I64_extend_i32_u(aG+12)
	wI = m.G1
	Fn217(m, wI+1375, aG+16, wF+531352)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fg:
	wB = m.G1
	wC = m.G0
	kS = 32
	aF = wC - kS
	m.G0 = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = kt
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = I
	wD = m.G2
	nV = base.I64_extend_i32_u(wD+kS) << 32
	*(*int64)(unsafe.Add(a, uint32(aF)+24)) = nV | base.I64_extend_i32_u(aF+8)
	*(*int64)(unsafe.Add(a, uint32(aF)+16)) = nV | base.I64_extend_i32_u(aF+12)
	wE = m.G1
	Fn217(m, wE+1375, aF+16, wB+531336)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fj:
	*(*int32)(unsafe.Add(a, uint32(e5+aA<<2))) = I
	*(*int32)(unsafe.Add(a, uint32(kC))) = aA
	if uint32(x) <= uint32(I) {
		goto fn
	}
	bt = aA + 1
	aD = vV + I*20
	wb = *(*int32)(unsafe.Add(a, uint32(aD)))
	switch wb {
	default:
		a8 = bt
		aH = F
		aI = H
		aJ = aB
		aK = a5
		goto d
	case 3:
		goto fo
	case 4:
		goto fp
	case 5:
		goto fq
	case 6:
	case 8:
		goto fm
	}
	wA = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	*(*int32)(unsafe.Add(a, uint32(F+c9))) = wA
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = G
	a8 = bt
	aH = F
	aI = G
	aJ = aB
	aK = a5
	goto d
fq:
	wr = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	ws = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	*(*int32)(unsafe.Add(a, uint32(F+c9))) = ws
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = G
	wt = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if G != wt {
		goto ai
	}
	de = c + 96
	wu = m.G0
	a7 = wu - 16
	m.G0 = a7
	ff = 4
	kN = *(*int32)(unsafe.Add(a, uint32(de)))
	wv = *(*int32)(unsafe.Add(a, uint32(de)+4))
	kO = kN << 1
	if uint32(ff) < uint32(kO) {
		goto fr
	}
	fg = ff
fs:
	kP = 4
	Fn3157(m, a7+ff, kN, wv, fg, kP, kP)
	a = m.M
	ww = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if ww != 1 {
		goto ft
	}
	wx = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	wy = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	Fn257(m, wx, wy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fo:
	wp = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	kM = *(*int32)(unsafe.Add(a, uint32(c)+100))
	wq = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	*(*int32)(unsafe.Add(a, uint32(kM+c9))) = wq
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = G
	a8 = bt
	aH = kM
	aI = G
	aJ = wp | aB
	aK = a5
	goto d
fp:
	wg = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if uint32(bu) <= uint32(v7-H) {
		goto fu
	}
	db = c + 96
	kG = 4
	wh = m.G0
	a6 = wh - 16
	m.G0 = a6
	e9 = bu + H
	if uint32(bu) <= uint32(e9) {
		goto fv
	}
	kH = 0
	Fn257(m, kH, kH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fn:
	wc = m.G1
	wd = m.G0
	kF = 32
	aE = wd - kF
	m.G0 = aE
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = I
	we = m.G2
	nU = base.I64_extend_i32_u(we+kF) << 32
	*(*int64)(unsafe.Add(a, uint32(aE)+24)) = nU | base.I64_extend_i32_u(aE+8)
	*(*int64)(unsafe.Add(a, uint32(aE)+16)) = nU | base.I64_extend_i32_u(aE+12)
	wf = m.G1
	Fn217(m, wf+1375, aE+16, wc+528760)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	kL = fe + bu
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = kL
	a8 = bt
	aH = fd
	aI = kL
	aJ = aB
	aK = a5
	goto d
aj:
	kK = bu << 2
	if kK == 0 {
		fd = dc
		fe = dd
		goto s
	}
	base.MemoryCopy(m, dc+dd<<2, wg, kK)
	fd = dc
	fe = dd
	goto s
fu:
	if bu == 0 {
		fd = F
		fe = H
		goto s
	}
	dc = F
	dd = H
	goto aj
fw:
	wn = *(*int32)(unsafe.Add(a, uint32(c)+100))
	wo = *(*int32)(unsafe.Add(a, uint32(c)+104))
	dc = wn
	dd = wo
	goto aj
fv:
	fa = 4
	kI = *(*int32)(unsafe.Add(a, uint32(db)))
	wi = *(*int32)(unsafe.Add(a, uint32(db)+4))
	kJ = kI << 1
	if uint32(e9) < uint32(kJ) {
		goto fx
	}
	fb = e9
fy:
	if uint32(fb) < uint32(fa) {
		goto fz
	}
	fc = fb
fA:
	Fn3157(m, a6+fa, kI, wi, fc, kG, kG)
	a = m.M
	wj = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	if wj != 1 {
		goto fB
	}
	wk = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	wl = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	Fn257(m, wk, wl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fx:
	fb = kJ
	goto fy
fz:
	fc = fa
	goto fA
fB:
	wm = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	*(*int32)(unsafe.Add(a, uint32(db))) = fc
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = wm
	m.G0 = a6 + 16
	goto fw
ai:
	kQ = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(kQ+G<<2))) = wr
	kR = G + 1
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = kR
	a8 = bt
	aH = kQ
	aI = kR
	aJ = aB
	aK = a5
	goto d
fr:
	fg = kO
	goto fs
ft:
	wz = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	*(*int32)(unsafe.Add(a, uint32(de))) = fg
	*(*int32)(unsafe.Add(a, uint32(de)+4)) = wz
	m.G0 = a7 + 16
	goto ai
di:
	kZ = x * 20
	k0 = m.Env.Realloc(m, kY, kZ)
	a = m.M
	if k0 != 0 {
		k1 = k0
		goto dj
	}
	Fn194(m, 4, kZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dl:
	k2 = m.Env.Realloc(m, c6, e4)
	a = m.M
	if k2 != 0 {
		k3 = k2
		goto dm
	}
	Fn194(m, 4, e4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn2746(m, 368, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
