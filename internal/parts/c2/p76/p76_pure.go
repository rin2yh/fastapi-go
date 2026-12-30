//go:build !arm64 && !amd64

package p76

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p75"
	"unsafe"
)

func Fn1477(m *base.Module) int32 {
	a := m.M
	var aQ, b, V, c, W, S, aR, aS, aT, aU, X, y, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, Y, z, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, Z, K, bf, bg, bh, bi, bj, aa, n, bk, bl, bm, bn, bo int32
	var bp, bq, br, bs, bt, bu, ab, J, bv, bw, bx, by, bz, ac, F, bA int32
	var bB, bC, bD, bE, bF, bG, bH, ad, L, bI, bJ, bK, bL, bM, ae, N int32
	var bN, bO, bP, bQ, bR, af, O, bS, bT, bU, bV, bW, ag, d, bX, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, ah, D, cb, cc int32
	var cd, ce, cf, cg, ch, ci, cj, ai, A, ck, cl, cm, cn, co, cp, cq int32
	var cr, cs, ct, aj, B, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, ak int32
	var o, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, al, p, cP, cQ int32
	var cR, cS, cT, cU, cV, cW, cX, cY, cZ, am, C, c0, c1, c2, c3, c4 int32
	var c5, c6, c7, c8, c9, an, q, da, db, dc, dd, de, df, dg, dh, di int32
	var dj, dk, ao, r, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, ap int32
	var G, dw, dx, dy, dz, dA, dB, dC, dD, aq, H, dE, dF, dG, dH, dI int32
	var dJ, dK, dL, ar, s, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW int32
	var as, t, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, at, e, d8 int32
	var d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, au, f, ek, el, em int32
	var en, eo, ep, eq, er, es, et, eu, ev, av, u, ew, ex, ey, ez, eA int32
	var eB, eC, eD, eE, eF, eG, aw, g, eH, eI, eJ, eK, eL, eM, eN, eO int32
	var eP, eQ, eR, eS, ax, h, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2 int32
	var e3, e4, ay, v, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, az int32
	var w, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, aA, x, fr, fs int32
	var ft, fu, fv, fw, fx, fy, fz, fA, fB, aB, i, fC, fD, fE, fF, fG int32
	var fH, fI, fJ, fK, fL, fM, fN, aC, j, fO, fP, fQ, fR, fS, fT, fU int32
	var fV, fW, fX, fY, fZ, aD, k, f0, f1, f2, f3, f4, f5, f6, f7, f8 int32
	var f9, ga, gb, aE, l, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm int32
	var gn, aF, E, gp, gq, gr, gs, gt, gu, gv, gw, gx, aG, I, gy, gz int32
	var aH, gA, gB, gC, gD, gE, aI, P, gF, gG, gH, gI, gJ, aJ, Q, gK int32
	var gL, gM, gN, gO, aK, aL, aM, T, aN, U, aO, aP, R int32
	var gP int64
	aQ = m.G0
	b = aQ - 208
	m.G0 = b
	V = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		R = V
		goto b
	}
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = W
	S = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[1])))
	aT = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[2])))
	aU = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[3])))
	X = Fn1492(m, b+156, b+160, aS, aT, aU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[4]))) = X
	if X == W {
		goto a
	}
	y = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[1])))
	a3 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[12])))
	a4 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[13])))
	Y = Fn1492(m, b+152, b+160, a2, a3, a4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[14]))) = Y
	if Y == 0 {
		goto a
	}
	z = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[1])))
	bd = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[12])))
	be = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[16])))
	Z = Fn1492(m, b+148, b+160, bc, bd, be, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[17]))) = Z
	if Z == 0 {
		goto a
	}
	K = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[1])))
	bi = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[19])))
	bj = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[20])))
	aa = Fn1492(m, b+144, b+160, bh, bi, bj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[21]))) = aa
	if aa == 0 {
		goto a
	}
	n = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[1])))
	bs = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[12])))
	bt = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[23])))
	bu = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bu
	ab = Fn1492(m, b+140, b+160, br, bs, bt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[25]))) = ab
	if ab == 0 {
		goto a
	}
	J = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bw
	gP = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = base.I64_rotl(gP, int64(32))
	bx = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[1])))
	by = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[27])))
	bz = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[28])))
	ac = Fn1492(m, b+136, b+160, bx, by, bz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[29]))) = ac
	if ac == 0 {
		goto a
	}
	F = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[1])))
	bG = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[19])))
	bH = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[31])))
	ad = Fn1492(m, b+132, b+160, bF, bG, bH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[32]))) = ad
	if ad == 0 {
		goto a
	}
	L = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[1])))
	bL = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[6])))
	bM = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[34])))
	ae = Fn1492(m, b+128, b+160, bK, bL, bM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[35]))) = ae
	if ae == 0 {
		goto a
	}
	N = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[1])))
	bQ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[7])))
	bR = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[37])))
	af = Fn1492(m, b+124, b+160, bP, bQ, bR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[38]))) = af
	if af == 0 {
		goto a
	}
	O = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[1])))
	bV = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[8])))
	bW = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[40])))
	ag = Fn1492(m, b+120, b+160, bU, bV, bW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[41]))) = ag
	if ag == 0 {
		goto a
	}
	d = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[1])))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	ca = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	ah = Fn1492(m, b+116, b+160, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53]))) = ah
	if ah == 0 {
		goto a
	}
	D = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[1])))
	ci = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[57])))
	cj = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[58])))
	ai = Fn1492(m, b+112, b+160, ch, ci, cj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[59]))) = ai
	if ai == 0 {
		goto a
	}
	A = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[1])))
	cs = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[62])))
	ct = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[63])))
	aj = Fn1492(m, b+108, b+160, cr, cs, ct, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[64]))) = aj
	if aj == 0 {
		goto a
	}
	B = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[1])))
	cC = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[66])))
	cD = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[63])))
	ak = Fn1492(m, b+104, b+160, cB, cC, cD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[67]))) = ak
	if ak == 0 {
		goto a
	}
	o = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[1])))
	cM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[69])))
	cN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[70])))
	cO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cO
	al = Fn1492(m, b+100, b+160, cL, cM, cN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[72]))) = al
	if al == 0 {
		goto a
	}
	p = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[1])))
	cX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[74])))
	cY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[75])))
	cZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cZ
	am = Fn1492(m, b+96, b+160, cW, cX, cY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[77]))) = am
	if am == 0 {
		goto a
	}
	C = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[1])))
	c8 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[79])))
	c9 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[80])))
	an = Fn1492(m, b+92, b+160, c7, c8, c9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[81]))) = an
	if an == 0 {
		goto a
	}
	q = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = da
	db = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = de
	df = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[1])))
	di = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[82])))
	dj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[70])))
	dk = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dk
	ao = Fn1492(m, b+88, b+160, dh, di, dj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[84]))) = ao
	if ao == 0 {
		goto a
	}
	r = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[1])))
	dt = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[85])))
	du = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[70])))
	dv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dv
	ap = Fn1492(m, b+84, b+160, ds, dt, du, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[87]))) = ap
	if ap == 0 {
		goto a
	}
	G = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[1])))
	dC = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[19])))
	dD = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[89])))
	aq = Fn1492(m, b+80, b+160, dB, dC, dD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[90]))) = aq
	if aq == 0 {
		goto a
	}
	H = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[1])))
	dK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[27])))
	dL = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[95])))
	ar = Fn1492(m, b+76, b+160, dJ, dK, dL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[96]))) = ar
	if ar == 0 {
		goto a
	}
	s = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[1])))
	dU = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[62])))
	dV = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[98])))
	dW = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dW
	as = Fn1492(m, b+72, b+160, dT, dU, dV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[100]))) = as
	if as == 0 {
		goto a
	}
	t = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[1])))
	d5 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[66])))
	d6 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[101])))
	d7 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d7
	at = Fn1492(m, b+68, b+160, d4, d5, d6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[103]))) = at
	if at == 0 {
		goto a
	}
	e = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[1])))
	eh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[69])))
	ei = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104])))
	ej = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ej
	au = Fn1492(m, b+64, b+160, eg, eh, ei, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[106]))) = au
	if au == 0 {
		goto a
	}
	f = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = el
	em = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = em
	en = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = er
	es = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[1])))
	et = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[74])))
	eu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[107])))
	ev = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ev
	av = Fn1492(m, b+60, b+160, es, et, eu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[109]))) = av
	if av == 0 {
		goto a
	}
	u = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[1])))
	eE = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[79])))
	eF = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[110])))
	eG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eG
	aw = Fn1492(m, b+56, b+160, eD, eE, eF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[112]))) = aw
	if aw == 0 {
		goto a
	}
	g = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[1])))
	eQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[82])))
	eR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[113])))
	eS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eS
	ax = Fn1492(m, b+52, b+160, eP, eQ, eR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[115]))) = ax
	if ax == 0 {
		goto a
	}
	h = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[1])))
	e2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[85])))
	e3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[116])))
	e4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e4
	ay = Fn1492(m, b+48, b+160, e1, e2, e3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[118]))) = ay
	if ay == 0 {
		goto a
	}
	v = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[1])))
	fd = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[62])))
	fe = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[119])))
	ff = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ff
	az = Fn1492(m, b+44, b+160, fc, fd, fe, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[121]))) = az
	if az == 0 {
		goto a
	}
	w = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[1])))
	fo = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[79])))
	fp = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[122])))
	fq = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fq
	aA = Fn1492(m, b+40, b+160, fn, fo, fp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[124]))) = aA
	if aA == 0 {
		goto a
	}
	x = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[1])))
	fz = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[66])))
	fA = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[125])))
	fB = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fB
	aB = Fn1492(m, b+36, b+160, fy, fz, fA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[127]))) = aB
	if aB == 0 {
		goto a
	}
	i = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[1])))
	fL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[69])))
	fM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[128])))
	fN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fN
	aC = Fn1492(m, b+32, b+160, fK, fL, fM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[130]))) = aC
	if aC == 0 {
		goto a
	}
	j = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[1])))
	fX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[74])))
	fY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[131])))
	fZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fZ
	aD = Fn1492(m, b+28, b+160, fW, fX, fY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[133]))) = aD
	if aD == 0 {
		goto a
	}
	k = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[1])))
	f9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[82])))
	ga = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[134])))
	gb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gb
	aE = Fn1492(m, b+24, b+160, f8, f9, ga, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[136]))) = aE
	if aE == 0 {
		goto a
	}
	l = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[1])))
	gl = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[85])))
	gm = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[137])))
	gn = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gn
	aF = Fn1492(m, b+20, b+160, gk, gl, gm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[139]))) = aF
	if aF == 0 {
		goto a
	}
	E = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[1])))
	gw = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[12])))
	gx = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[141])))
	aG = Fn1492(m, b+16, b+160, gv, gw, gx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[142]))) = aG
	if aG == 0 {
		goto a
	}
	I = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gz
	aH = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aH
	gA = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[1])))
	gD = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[146])))
	gE = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[147])))
	aI = Fn1492(m, b+12, b+160, gC, gD, gE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[148]))) = aI
	if aI == 0 {
		goto a
	}
	P = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[1])))
	gI = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[150])))
	gJ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[151])))
	aJ = Fn1492(m, b+8, b+160, gH, gI, gJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[152]))) = aJ
	if aJ == 0 {
		goto a
	}
	Q = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[1])))
	gN = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[154])))
	gO = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[155])))
	aK = Fn1492(m, b+4, b+160, gM, gN, gO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[156]))) = aK
	if aK == 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		R = 0
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	T = 0
	if aM == T {
		aP = T
		goto c
	}
	R = T
b:
	m.G0 = b + 208
	return R
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	R = aP
	goto b
a:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		R = V
		goto b
	}
	U = -1
	aO = aN + U
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		R = U
		goto b
	}
	aP = U
	goto c
}
func Fn2424(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fi, b, bf, fj, b9, bg, bh, ca, bi, cb, bj, cc, bk, cd, fk, fl int32
	var ce, fm, cf, fn, cg, aE, ch, aF, ci, aG, fo, bl, fp, bm, aH, cj int32
	var ck, aI, cl, bn, bo, bp, cm, bq, cn, fq, co, fr, cp, br, aJ, cq int32
	var U, fs, cr, cs, ft, fu, fv, V, e, ct, cu, I, fw, bs, fx, W int32
	var cv, cw, fy, fz, fA, cx, w, fB, cy, fC, cz, fD, fE, x, X, cA int32
	var cB, fF, fG, bt, bu, cC, cD, cE, cF, cG, Y, J, cH, d, cI, cJ int32
	var cK, cL, cM, Z, fH, fI, c, cN, cO, cP, fJ, cQ, fK, cR, fL, fM int32
	var r, fN, fO, fP, fQ, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, fR int32
	var bv, fS, aa, c2, c3, fT, fU, fV, c4, y, fW, c5, fX, c6, fY, fZ int32
	var A, c7, bw, i, c8, c9, da, db, bx, f0, dc, dd, f1, f2, f3, f4 int32
	var f5, f6, f7, f8, f9, ga, gb, aK, de, gc, by, aL, df, g, dg, gd int32
	var bz, ge, ab, dh, di, gf, gg, gh, dj, z, gi, dk, gj, dl, gk, gl int32
	var B, dm, dn, do, dp, dq, dr, bA, j, ds, dt, du, dv, bB, gm, dw int32
	var dx, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, aM, dy, gz, bC int32
	var aN, dz, h, gA, dA, gB, dB, gC, gD, C, bD, bE, bF, gE, gF, s int32
	var dC, dD, bG, dE, gG, dF, gH, gI, gJ, dG, dH, bH, bI, bJ, bK, dI int32
	var dJ, dK, bL, gK, f, aO, dL, dM, gL, dN, dO, dP, K, bM, ac, ad int32
	var bN, dQ, gM, dR, dS, dT, gN, dU, dV, dW, dX, dY, dZ, d0, d1, d2 int32
	var gO, d3, gP, d4, gQ, gR, gS, gT, d5, d6, ae, af, gU, L, bO, gV int32
	var gW, aP, d7, d8, d9, ea, eb, ec, ed, gX, ee, gY, ef, gZ, g0, t int32
	var g1, g2, g3, g4, eg, eh, ei, ej, ek, g5, el, g6, em, g7, g8, u int32
	var en, eo, g9, ha, D, ep, bP, eq, er, es, et, hb, eu, hc, ev, hd int32
	var he, N, ew, hf, hg, aQ, ex, ey, ez, eA, eB, eC, aR, eD, eE, eF int32
	var eG, bQ, bR, bS, bT, bU, bV, bW, aS, bX, eH, eI, ag, O, P, Q int32
	var R, S, T, eJ, eK, aT, aU, aV, aW, aX, bY, bZ, b0, b1, b2, ah int32
	var ai, aj, ak, al, am, an, ao, eL, eM, ap, aq, ar, as, at, au, av int32
	var eN, aY, aZ, a0, a1, a2, a3, a4, eO, eP, a5, k, l, n, o, p int32
	var q, eQ, b3, b4, b5, b6, b7, b8, aw, ax, ay, az, aA, aB, eR, eS int32
	var E, F, v, G, H, eT, eU, eV, eW, eX, eY, a6, eZ, e0, a7, e1 int32
	var e2, a8, e3, e4, a9, e5, e6, e7, ba, hh, hi, hj, bb, e8, e9, bc int32
	var fa, fb, bd, fc, fd, be, fe, ff, fg, aC, aD int32
	var fh, hk, hl int64
	_, _, _ = fs, fv, hj
	fi = m.G0
	b = fi - 128
	m.G0 = b
	fh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fh
	bf = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fj
	hk = *(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hl
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto B
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bg < 0 {
		goto h
	}
	if bg == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 12686
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U + 27635
	fs = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto az
	}
	cr = U + 6745
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cr
	if l2 < 2 {
		goto aB
	}
	cs = 4
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cs
	ft = m.G15
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_Format(m, fu, U+124861, b)
	a = m.M
d:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bc == 0 {
		goto i
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fa {
		goto i
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fb
	if fb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
i:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bd == 0 {
		goto j
	}
	fc = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fc {
		goto j
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fd
	if fd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
j:
	be = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if be == 0 {
		goto k
	}
	fe = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fe {
		goto k
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ff
	if ff != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
k:
	fg = m.G1
	Fn2317(m, fg+12396, 99, fg+1281)
	a = m.M
	aC = 0
	aD = b
e:
	m.G0 = aD + 128
	return aC
h:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bb == 0 {
		goto d
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < e8 {
		goto d
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = e9
	if e9 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	goto d
G:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e7
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ba = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ba + 12686
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ba + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ba + 27635
	hh = m.G15
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = m.Env.PyErr_Format(m, hi, ba+124861, b+32)
	a = m.M
	goto h
b:
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(b)+68))
	I = *(*int32)(unsafe.Add(a, uint32(b)+64))
	fw = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[160])))
	bs = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[161])))
	fx = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, fw, bs, fx)
	a = m.M
	if W == 0 {
		goto aD
	}
	cv = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cv {
		w = W
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cv + 1
	w = W
H:
	fB = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[162])))
	fC = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(fC)+72))
	if cz == 0 {
		goto aE
	}
	fD = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, w, cy)
	a = m.M
	x = fD
aF:
	if x != 0 {
		goto aG
	}
	X = 0
	ah = X
	ai = w
	aj = b
	ak = X
	al = 109
	am = X
	an = X
	ao = X
I:
	eL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eL {
		ap = ah
		aq = aj
		ar = ak
		as = al
		at = am
		au = an
		av = ao
		goto l
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eM
	if eM != 0 {
		ap = ah
		aq = aj
		ar = ak
		as = al
		at = am
		au = an
		av = ao
		goto l
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	ap = ah
	aq = aj
	ar = ak
	as = al
	at = am
	au = an
	av = ao
l:
	if av == 0 {
		k = ap
		l = aq
		n = ar
		o = as
		p = at
		q = au
		goto a
	}
	aY = ap
	aZ = aq
	a0 = ar
	a1 = as
	a2 = at
	a3 = au
	a4 = av
aH:
	eO = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eO {
		k = aY
		l = aZ
		n = a0
		o = a1
		p = a2
		q = a3
		goto a
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eP
	if eP != 0 {
		k = aY
		l = aZ
		n = a0
		o = a1
		p = a2
		q = a3
		goto a
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	k = aY
	l = aZ
	n = a0
	o = a1
	p = a2
	q = a3
a:
	eQ = m.G1
	Fn2317(m, eQ+12396, o, eQ+1281)
	a = m.M
	b3 = k
	b4 = 0
	b5 = l
	b6 = n
	b7 = p
	b8 = q
aI:
	if b7 == 0 {
		E = b3
		F = b4
		v = b5
		G = b6
		H = b8
		goto m
	}
	aw = b3
	ax = b4
	ay = b5
	az = b6
	aA = b7
	aB = b8
J:
	eR = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eR {
		E = aw
		F = ax
		v = ay
		G = az
		H = aB
		goto m
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eS
	if eS != 0 {
		E = aw
		F = ax
		v = ay
		G = az
		H = aB
		goto m
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	E = aw
	F = ax
	v = ay
	G = az
	H = aB
m:
	if H == 0 {
		goto n
	}
	eT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eT {
		goto n
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eU
	if eU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	if G == 0 {
		goto o
	}
	eV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eV {
		goto o
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eW
	if eW != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	if E == 0 {
		goto p
	}
	eX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eX {
		goto p
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eY
	if eY != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
p:
	a6 = *(*int32)(unsafe.Add(a, uint32(v)+64))
	if a6 == 0 {
		goto q
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eZ {
		goto q
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = e0
	if e0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
q:
	a7 = *(*int32)(unsafe.Add(a, uint32(v)+68))
	if a7 == 0 {
		goto r
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < e1 {
		goto r
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = e2
	if e2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
r:
	a8 = *(*int32)(unsafe.Add(a, uint32(v)+72))
	if a8 == 0 {
		goto s
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < e3 {
		goto s
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = e4
	if e4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
s:
	a9 = *(*int32)(unsafe.Add(a, uint32(v)+76))
	if a9 == 0 {
		aC = F
		aD = v
		goto e
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < e5 {
		aC = F
		aD = v
		goto e
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = e6
	if e6 != 0 {
		aC = F
		aD = v
		goto e
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	aC = F
	aD = v
	goto e
B:
	bm = 0
	switch l2 + -2 {
	case 0:
		bn = bm
		bo = bm
		goto K
	case 1:
		ck = bm
		goto L
	case 2:
		goto aJ
	default:
		goto ay
	}
C:
	fk = m.G1
	fl = Fn2401(m, l3, l1+l2<<2, b+96, b+64, l2, bg, fk+12686)
	a = m.M
	if fl < 0 {
		goto h
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ce != 0 {
		aE = ce
		goto aK
	}
	fm = m.G5
	cf = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < cf {
		goto aL
	}
	fn = m.G5
	*(*int32)(unsafe.Add(a, uint32(fn))) = cf + 1
aL:
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cg
	aE = cg
aK:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ch != 0 {
		aG = ch
		goto aM
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ci {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ci + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aF
	aG = aF
aM:
	if 1 < uint32(l2) {
		V = aE
		e = aG
		goto b
	}
	fo = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if fo == 0 {
		e7 = l2
		goto G
	}
	bl = l2 + 1
	if bl == 2 {
		V = aE
		e = aG
		goto b
	}
	fp = *(*int32)(unsafe.Add(a, uint32(b+64+bl<<2)))
	if fp == 0 {
		e7 = bl
		goto G
	}
	V = aE
	e = aG
	goto b
D:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	cd = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cd {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cd + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bk
	goto C
E:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cc {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cc + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	goto D
F:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cb {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cb + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	goto E
ax:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ca {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = ca + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bh
	goto F
K:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cm {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cm + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	cn = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cn {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cn + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bq
	if bn != 0 {
		br = bn
		goto aU
	}
	fq = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < co {
		goto aV
	}
	fr = m.G5
	*(*int32)(unsafe.Add(a, uint32(fr))) = co + 1
aV:
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cp
	br = cp
aU:
	if bo != 0 {
		V = br
		e = bo
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cq {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cq + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aJ
	V = br
	e = aJ
	goto b
L:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cl {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cl + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	bn = aI
	bo = ck
	goto K
aJ:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cj {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cj + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aH
	ck = aH
	goto L
az:
	cr = U + 7219
	goto aA
aB:
	cs = 2
	goto aC
t:
	a5 = 0
	k = a5
	l = b
	n = a5
	o = 109
	p = a5
	q = a5
	goto a
aD:
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw == 0 {
		goto aZ
	}
	fy = m.G22
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = m.Env.PyErr_GivenExceptionMatches(m, cw, fz)
	a = m.M
	if fA == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	cx = Fn2320(m, bs)
	a = m.M
	if cx == 0 {
		goto t
	}
	w = cx
	goto H
aE:
	fE = m.Env.PyObject_GetAttr(m, w, cy)
	a = m.M
	x = fE
	goto aF
M:
	k = Z
	l = b
	n = 0
	o = 113
	p = d
	q = c
	goto a
N:
	eN = 0
	aY = eN
	aZ = b
	a0 = eN
	a1 = 113
	a2 = d
	a3 = c
	a4 = g
	goto aH
aG:
	cA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cA {
		goto O
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cB
	if cB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
O:
	fF = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fG = m.G12
	if fF == fG {
		goto a0
	}
	cG = -2147483647
	Y = x
	J = 0
	cH = b + 100
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	d = Fn2309(m, Y, cH, cG)
	a = m.M
	if J == 0 {
		goto u
	}
	cI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cI {
		goto u
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cJ
	if cJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
u:
	cK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cK {
		goto P
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cL
	if cL != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
P:
	if d == 0 {
		goto t
	}
	cM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cM {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cM + 1
a2:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	fH = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	c = m.Env.PyObject_VectorcallMethod(m, fI, b+96, int32(-2147483647), Z)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cN {
		goto Q
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cO
	if cO != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	if c != 0 {
		goto a3
	}
	cP = 0
	k = Z
	l = b
	n = cP
	o = 110
	p = d
	q = cP
	goto a
a0:
	bt = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cC {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cC + 1
a4:
	cD = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cD {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cD + 1
a5:
	cE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cE {
		goto R
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cF
	if cF != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
R:
	cG = 2
	Y = bt
	J = bu
	cH = b + 96
	goto a1
a3:
	fJ = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[164])))
	fK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(fK)+72))
	if cR == 0 {
		goto a6
	}
	fL = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, c, cQ)
	a = m.M
	r = fL
a7:
	if r != 0 {
		goto a8
	}
	k = Z
	l = b
	n = 0
	o = 111
	p = d
	q = c
	goto a
a6:
	fM = m.Env.PyObject_GetAttr(m, c, cQ)
	a = m.M
	r = fM
	goto a7
a8:
	fN = m.G18
	if r == fN {
		goto S
	}
	fO = m.G17
	if r == fO {
		goto S
	}
	fP = m.G5
	if r != fP {
		goto a9
	}
S:
	fQ = m.G18
	cU = base.B2i32(r == fQ)
ba:
	cV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cV {
		goto T
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cW
	if cW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	if cU != 0 {
		goto bb
	}
	cX = 0
	cY = m.G5
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	if cZ <= 1073741823 {
		goto bc
	}
	aw = 0
	ax = cY
	ay = b
	az = cX
	aA = d
	aB = c
	goto J
U:
	if bZ == 0 {
		ap = bY
		aq = b
		ar = b0
		as = b1
		at = d
		au = c
		av = b2
		goto l
	}
	ah = bY
	ai = bZ
	aj = b
	ak = b0
	al = b1
	am = d
	an = c
	ao = b2
	goto I
f:
	bY = aT
	bZ = aU
	b0 = aX
	b1 = aV
	b2 = aW
	goto U
g:
	eJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eJ {
		aT = O
		aU = P
		aV = Q
		aW = R
		aX = T
		goto f
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eK
	if eK != 0 {
		aT = O
		aU = P
		aV = Q
		aW = R
		aX = T
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	aT = O
	aU = P
	aV = Q
	aW = R
	aX = T
	goto f
V:
	eH = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eH {
		goto W
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eI
	if eI != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
W:
	ag = 0
	if bX == ag {
		bY = ag
		bZ = bU
		b0 = ag
		b1 = bV
		b2 = bW
		goto U
	}
	O = ag
	P = bU
	Q = bV
	R = bW
	S = bX
	T = ag
	goto g
v:
	bU = bQ
	bV = bR
	bW = bS
	aS = bT
	bX = 0
	goto V
X:
	if L != 0 {
		goto bd
	}
	bO = 0
	O = bO
	P = bO
	Q = 114
	R = bO
	S = e
	T = f
	goto g
be:
	gU = m.Env.PyObject_GetAttr(m, I, d3)
	a = m.M
	L = gU
	goto X
c:
	bU = 0
	bV = bA
	bW = g
	aS = ae
	bX = af
	goto V
bf:
	gE = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[165])))
	s = m.Env.PyObject_Format(m, C, gF)
	a = m.M
	if s == 0 {
		bQ = C
		bR = bA
		bS = g
		bT = h
		goto v
	}
	dC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dC {
		goto Y
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dD
	if dD != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Y:
	bG = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dE
	gG = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gG
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dE
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	dF = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	gH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	gI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dG = gH + gI + gJ + 5
	dH = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bH = 25
	bI = 31
	bJ = 2
	bK = 7
	dI = *(*int32)(unsafe.Add(a, uint32(s)+16))
	dJ = dH<<(uint(bH)%32)>>(uint(bI)%32) + int32(uint32(dH)>>(uint(bJ)%32))&bK | (dF<<(uint(bH)%32)>>(uint(bI)%32) + int32(uint32(dF)>>(uint(bJ)%32))&bK) | (dI<<(uint(bH)%32)>>(uint(bI)%32) + int32(uint32(dI)>>(uint(bJ)%32))&bK)
	dK = 4
	if dJ < dK {
		goto bg
	}
	bL = dK
bh:
	gK = *(*int32)(unsafe.Add(a, uint32(bG+250048+bL<<2)))
	f = m.Env.PyUnicode_New(m, dG, gK)
	a = m.M
	if f == 0 {
		ae = h
		af = s
		goto c
	}
	aO = bL >> 1
	dL = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if dL&32 == 0 {
		goto bi
	}
	if dL&64 != 0 {
		goto bj
	}
	dM = 28
bk:
	dN = f + dM
bl:
	dO = int32(base.Ui32(int32(2147483647)) >> (uint(aO) % 32))
	if dO < dG {
		goto Z
	}
	dP = 0
	K = dP
	bM = dP
bm:
	ac = *(*int32)(unsafe.Add(a, uint32(b+96+bM)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if ad == 0 {
		dU = K
		goto bn
	}
	if dO-ad < K {
		goto Z
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if bN&32 == 0 {
		goto bo
	}
	if bN&64 != 0 {
		goto bp
	}
	dQ = 28
bq:
	dR = ac + dQ
br:
	if int32(uint32(bN)>>2)&7 != int32(1)<<(uint(aO)%32) {
		goto bs
	}
	dS = ad << (uint(aO) % 32)
	if dS == 0 {
		goto aa
	}
	base.MemoryCopy(m, int32(int64(dN)+int64(K<<(uint(aO)%32))), dR, dS)
aa:
	dU = ad + K
bn:
	dV = bM + 4
	if dV != 24 {
		K = dU
		bM = dV
		goto bm
	}
	dW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dW {
		goto ab
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dX
	if dX != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ab:
	dY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dY {
		goto ac
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dZ
	if dZ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ac:
	d0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d0 {
		goto ad
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d1
	if d1 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ad:
	d2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d2 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = d2 + 1
bt:
	gO = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[168])))
	gP = *(*int32)(unsafe.Add(a, uint32(I)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(gP)+72))
	if d4 == 0 {
		goto be
	}
	gQ = m.T0[d4].(func(*base.Module, int32, int32) int32)(m, I, d3)
	a = m.M
	L = gQ
	goto X
w:
	bQ = 0
	bR = bD
	bS = bE
	bT = bF
	goto v
a9:
	cS = 0
	cT = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if cS <= cT {
		cU = cT
		goto ba
	}
	bD = 111
	bE = cS
	bF = r
	goto w
bb:
	c1 = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[160])))
	bv = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[169])))
	fS = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, fR, bv, fS)
	a = m.M
	if aa == 0 {
		goto bu
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c2 {
		y = aa
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = c2 + 1
	y = aa
ae:
	fW = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[170])))
	fX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(fX)+72))
	if c6 == 0 {
		goto bv
	}
	fY = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, c, c5)
	a = m.M
	A = fY
bw:
	c7 = 113
	if A != 0 {
		goto bx
	}
	bD = c7
	bE = 0
	bF = y
	goto w
bc:
	c0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c0))) = cZ + 1
	aw = 0
	ax = c0
	ay = b
	az = cX
	aA = d
	aB = c
	goto J
bu:
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 == 0 {
		goto by
	}
	fT = m.G22
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_GivenExceptionMatches(m, c3, fU)
	a = m.M
	if fV == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	c4 = Fn2320(m, bv)
	a = m.M
	if c4 == 0 {
		goto M
	}
	y = c4
	goto ae
bv:
	fZ = m.Env.PyObject_GetAttr(m, c, c5)
	a = m.M
	A = fZ
	goto bw
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bw
	i = Fn2309(m, y, b+100, -2147483647)
	a = m.M
	if i == bw {
		bQ = bw
		bR = c7
		bS = A
		bT = y
		goto v
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c8 {
		goto af
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c9
	if c9 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
af:
	da = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < da {
		goto ag
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = db
	if db != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ag:
	bx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f0 = m.G27
	if bx != f0 {
		goto bz
	}
	dc = *(*int32)(unsafe.Add(a, uint32(i)))
	if dc <= 1073741823 {
		goto bA
	}
	g = i
x:
	dg = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[160])))
	bz = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[171])))
	ge = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, gd, bz, ge)
	a = m.M
	if ab == 0 {
		goto bB
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dh {
		z = ab
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dh + 1
	z = ab
ah:
	gi = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[172])))
	gj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(gj)+72))
	if dl == 0 {
		goto bC
	}
	gk = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, c, dk)
	a = m.M
	B = gk
bD:
	if B != 0 {
		goto bE
	}
	dm = 0
	dn = 113
	do = g
	dp = z
bF:
	dq = 0
	O = dq
	P = dm
	Q = dn
	R = do
	S = dp
	T = dq
	goto g
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dr
	bA = 113
	j = Fn2309(m, z, b+100, -2147483647)
	a = m.M
	if j == dr {
		ae = B
		af = z
		goto c
	}
	ds = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ds {
		goto ai
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dt
	if dt != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ai:
	du = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < du {
		goto aj
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dv
	if dv != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aj:
	bB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gm = m.G27
	if bB != gm {
		goto bG
	}
	dw = *(*int32)(unsafe.Add(a, uint32(j)))
	if dw <= 1073741823 {
		goto bH
	}
	h = j
y:
	gA = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[173])))
	gB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(gB)+72))
	if dB == 0 {
		goto bI
	}
	gC = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, c, dA)
	a = m.M
	C = gC
bJ:
	if C != 0 {
		goto bf
	}
	bD = bA
	bE = g
	bF = h
	goto w
ak:
	if 1073741823 < by {
		g = aL
		goto x
	}
	df = by + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = df
	if df != 0 {
		g = aL
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = aL
	goto x
bz:
	f1 = m.G26
	if bx != f1 {
		goto bK
	}
	f2 = m.G26
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+44))
	f4 = m.T0[f3].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	aK = f4
al:
	if aK != 0 {
		goto bL
	}
	de = 0
	dm = de
	dn = 113
	do = de
	dp = i
	goto bF
bA:
	dd = dc + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = dd
	by = dd
	aL = i
	goto ak
bK:
	f5 = m.G10
	if bx == f5 {
		f6 = m.G10
		f7 = *(*int32)(unsafe.Add(a, uint32(f6)+44))
		f8 = m.T0[f7].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		aK = f8
		goto al
	}
	f9 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[174])))
	gb = m.Env.PyObject_Format(m, i, ga)
	a = m.M
	aK = gb
	goto al
bL:
	gc = *(*int32)(unsafe.Add(a, uint32(i)))
	by = gc
	aL = aK
	goto ak
bB:
	di = m.Env.PyErr_Occurred(m)
	a = m.M
	if di == 0 {
		goto bM
	}
	gf = m.G22
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_GivenExceptionMatches(m, di, gg)
	a = m.M
	if gh == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bM:
	dj = Fn2320(m, bz)
	a = m.M
	if dj == 0 {
		goto N
	}
	z = dj
	goto ah
bC:
	gl = m.Env.PyObject_GetAttr(m, c, dk)
	a = m.M
	B = gl
	goto bD
am:
	if 1073741823 < bC {
		h = aN
		goto y
	}
	dz = bC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dz
	if dz != 0 {
		h = aN
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	h = aN
	goto y
bG:
	gn = m.G26
	if bB != gn {
		goto bN
	}
	gp = m.G26
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+44))
	gr = m.T0[gq].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	aM = gr
an:
	if aM != 0 {
		goto bO
	}
	dy = 0
	ah = dy
	ai = j
	aj = b
	ak = dy
	al = 113
	am = d
	an = c
	ao = g
	goto I
bH:
	dx = dw + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = dx
	bC = dx
	aN = j
	goto am
bN:
	gs = m.G10
	if bB == gs {
		gt = m.G10
		gu = *(*int32)(unsafe.Add(a, uint32(gt)+44))
		gv = m.T0[gu].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		aM = gv
		goto an
	}
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[174])))
	gy = m.Env.PyObject_Format(m, j, gx)
	a = m.M
	aM = gy
	goto an
bO:
	gz = *(*int32)(unsafe.Add(a, uint32(j)))
	bC = gz
	aN = aM
	goto am
bI:
	gD = m.Env.PyObject_GetAttr(m, c, dA)
	a = m.M
	C = gD
	goto bJ
bg:
	bL = dJ
	goto bh
bi:
	gL = *(*int32)(unsafe.Add(a, uint32(f)+28))
	dN = gL
	goto bl
bj:
	dM = 20
	goto bk
ao:
	d5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d5 {
		ae = h
		af = s
		goto c
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d6
	if d6 != 0 {
		ae = h
		af = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ae = h
	af = s
	goto c
Z:
	gR = m.G1
	gS = m.G34
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	m.Env.PyErr_SetString(m, gT, gR+55380)
	a = m.M
	goto ao
bo:
	gM = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	dR = gM
	goto br
bp:
	dQ = 20
	goto bq
bs:
	dT = 0
	gN = m.Env.PyUnicode_CopyCharacters(m, f, K, ac, dT, ad)
	a = m.M
	if gN < dT {
		goto ao
	}
	goto aa
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cu
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	aP = m.Env.PyObject_VectorcallMethod(m, gW, b+80, int32(-2147483644), int32(0))
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d7 {
		goto ap
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d8
	if d8 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ap:
	d9 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d9 {
		goto aq
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ea
	if ea != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aq:
	eb = 0
	if aP == 0 {
		k = eb
		l = b
		n = f
		o = 114
		p = d
		q = c
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ec {
		goto ar
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ed
	if ed != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ar:
	gX = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[176])))
	gY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(gY)+72))
	if ef == 0 {
		goto bP
	}
	gZ = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, c, ee)
	a = m.M
	t = gZ
bQ:
	if t != 0 {
		goto bR
	}
	k = eb
	l = b
	n = f
	o = 115
	p = d
	q = c
	goto a
bP:
	g0 = m.Env.PyObject_GetAttr(m, c, ee)
	a = m.M
	t = g0
	goto bQ
bR:
	g1 = m.G18
	if t == g1 {
		goto as
	}
	g2 = m.G17
	if t == g2 {
		goto as
	}
	g3 = m.G5
	if t != g3 {
		goto bS
	}
as:
	g4 = m.G18
	ei = base.B2i32(t == g4)
bT:
	ej = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ej {
		goto at
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ek
	if ek != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
at:
	if ei != 0 {
		goto bU
	}
	aR = 0
z:
	eD = m.G5
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < eE {
		eG = eD
		goto bV
	}
	eF = m.G5
	*(*int32)(unsafe.Add(a, uint32(eF))) = eE + 1
	eG = eF
bV:
	b3 = aR
	b4 = eG
	b5 = b
	b6 = f
	b7 = d
	b8 = c
	goto aI
bS:
	eg = 0
	eh = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if eg <= eh {
		ei = eh
		goto bT
	}
	aT = 0
	aU = t
	aV = 115
	aW = eg
	aX = f
	goto f
au:
	k = 0
	l = b
	n = f
	o = 116
	p = d
	q = c
	goto a
bU:
	g5 = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[176])))
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	em = *(*int32)(unsafe.Add(a, uint32(g6)+72))
	if em == 0 {
		goto bW
	}
	g7 = m.T0[em].(func(*base.Module, int32, int32) int32)(m, c, el)
	a = m.M
	u = g7
bX:
	if u == 0 {
		goto au
	}
	en = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < en {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = en + 1
bY:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eo
	g9 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	D = m.Env.PyObject_VectorcallMethod(m, ha, b+80, int32(-2147483647), eo)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ep {
		goto A
	}
	bP = ep + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bP
	if bP != 0 {
		er = bP
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eq {
		goto A
	}
	er = eq
bZ:
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = es
	if es != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	if D == 0 {
		goto au
	}
	et = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < et {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = et + 1
b0:
	hb = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[178])))
	hc = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(hc)+72))
	if ev == 0 {
		goto b1
	}
	hd = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, I, eu)
	a = m.M
	N = hd
b2:
	if N != 0 {
		goto b3
	}
	ew = 0
	O = D
	P = ew
	Q = 117
	R = ew
	S = e
	T = f
	goto g
bW:
	g8 = m.Env.PyObject_GetAttr(m, c, el)
	a = m.M
	u = g8
	goto bX
b1:
	he = m.Env.PyObject_GetAttr(m, I, eu)
	a = m.M
	N = he
	goto b2
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cu
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	aQ = m.Env.PyObject_VectorcallMethod(m, hg, b+80, int32(-2147483644), int32(0))
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ex {
		goto av
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ey
	if ey != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
av:
	ez = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ez {
		goto aw
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eA
	if eA != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aw:
	if aQ == 0 {
		k = D
		l = b
		n = f
		o = 117
		p = d
		q = c
		goto a
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eB {
		aR = D
		goto z
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eC
	if eC != 0 {
		aR = D
		goto z
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	aR = D
	goto z
}
func Fn4087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b2, fj, b, b3, bl, bm, b4, bn, b5, bo, fk, fl, b6, fm, b7, fn int32
	var b8, aC, fo, bp, fp, bq, b9, br, ca, fq, cb, fr, cc, aD, fs, ft int32
	var fu, B, cd, ce, f, fv, bs, fw, ab, cf, cg, fx, fy, fz, ch, q int32
	var fA, ci, fB, cj, fC, fD, z, ck, cl, fE, cm, fF, cn, fG, fH, N int32
	var ac, co, cp, fI, fJ, bt, bu, cq, cr, cs, ct, O, cu, ad, cv, cw int32
	var e, cx, cy, cz, cA, cB, cC, aE, cD, cE, fK, fL, cF, cG, aF, cH int32
	var fM, cI, bv, cJ, cK, ae, fN, fO, fP, fQ, bw, cL, cM, cN, fR, fS int32
	var fT, aG, cO, bx, cP, cQ, cR, by, af, ag, cS, cT, i, cU, cV, cW int32
	var fU, bz, F, ah, cX, fV, fW, bA, cY, cZ, c0, c1, c2, d, c, fX int32
	var fY, fZ, f0, c3, c4, c5, aH, f1, f2, c6, f3, f4, ai, bB, c7, c8 int32
	var c9, G, f5, f6, f7, f8, da, db, dc, f9, dd, aI, ga, gb, gc, de int32
	var P, gd, ge, aj, df, dg, dh, di, ak, dj, dk, bC, gf, gg, al, dl int32
	var dm, dn, bD, do, dp, dq, H, gh, gi, gj, gk, dr, ds, dt, aJ, gl int32
	var gm, du, gn, gp, am, bE, dv, dw, dx, I, gq, dy, gr, dz, gs, gt int32
	var r, dA, dB, dC, gu, gv, bF, s, dD, bG, dE, dF, dG, an, ao, dH int32
	var gw, ap, gx, gy, gz, bH, gA, gB, gC, gD, gE, gF, gG, gH, dI, dJ int32
	var aK, aL, aM, aN, bI, g, dK, dL, dM, gI, bJ, gJ, aq, dN, dO, gK int32
	var gL, gM, dP, t, gN, dQ, gO, dR, gP, gQ, A, dS, dT, gR, dU, gS int32
	var dV, gT, gU, C, dW, dX, gV, gW, bK, bL, dY, dZ, d0, d1, D, d2 int32
	var d3, J, gX, gY, K, d4, u, d5, d6, d7, d8, d9, ea, eb, ec, ed int32
	var gZ, g0, ee, h, ef, eg, eh, ei, ej, g1, g2, ek, ar, el, em, g3 int32
	var g4, as, at, en, eo, bM, bN, ep, eq, E, aO, L, aP, er, es, et int32
	var eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, bO, aQ, bP, bQ, bR, bS int32
	var bT, eE, eF, Q, aR, aS, aT, aU, aV, aW, aX, R, eG, eH, eI, eJ int32
	var eK, g5, eL, eM, g6, g7, g8, aY, bU, bV, bW, bX, bY, bZ, b0, au int32
	var aZ, S, a0, a1, a2, a3, a4, a5, a6, eN, eO, T, U, V, W, X int32
	var Y, Z, aa, eP, eQ, eR, eS, a7, a8, a9, ba, bb, bc, bd, b1, v int32
	var w, x, y, eT, j, k, l, n, o, p, eU, av, aw, ax, ay, az int32
	var aA, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, be, e5, e6, bf, e7 int32
	var e8, bg, e9, fa, fb, bh, g9, ha, hb, bi, fc, fd, bj, fe, ff, bk int32
	var fg, fh, fi, aB int32
	var hc, hd int64
	_, _, _, _, _ = fu, fQ, fT, g8, hb
	b2 = 0
	fj = m.G0
	b = fj - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	b3 = m.G1
	hc = *(*int64)(unsafe.Add(a, uint32(b3)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b3)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hd
	if l3 == b2 {
		goto D
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bl < 0 {
		goto l
	}
	if bl == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto as
	default:
	}
at:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD + 74105
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD + 27635
	fs = m.G15
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = m.Env.PyErr_Format(m, ft, aD+124861, b+48)
	a = m.M
e:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bj == 0 {
		goto m
	}
	fe = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fe {
		goto m
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = ff
	if ff != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
m:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bk == 0 {
		goto n
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fg {
		goto n
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fh
	if fh != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
n:
	fi = m.G1
	Fn3936(m, fi+74059, 327, fi+2454)
	a = m.M
	aB = 0
f:
	m.G0 = b + 144
	return aB
l:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bi == 0 {
		goto e
	}
	fc = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fc {
		goto e
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fd
	if fd != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	goto e
G:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = fb
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bh + 74105
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bh + 27635
	g9 = m.G15
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_Format(m, ha, bh+124861, b+80)
	a = m.M
	goto l
g:
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(b)+116))
	f = *(*int32)(unsafe.Add(a, uint32(b)+112))
	fv = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[181])))
	bs = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[182])))
	fw = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, fv, bs, fw)
	a = m.M
	if ab == 0 {
		goto au
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cf {
		q = ab
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cf + 1
	q = ab
H:
	fA = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[183])))
	fB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(fB)+72))
	if cj == 0 {
		goto av
	}
	fC = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, f, ci)
	a = m.M
	z = fC
aw:
	ck = 331
	cl = 0
	if z != 0 {
		goto ax
	}
	df = q
	dg = cl
	dh = ck
	di = 0
ay:
	ak = 0
	aZ = ak
	S = df
	a0 = ak
	a1 = dg
	a2 = ak
	a3 = ak
	a4 = dh
	a5 = di
	a6 = ak
o:
	eN = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eN {
		goto I
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eO
	if eO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
I:
	T = aZ
	U = a2
	V = a0
	W = a1
	X = a3
	Y = a4
	Z = a5
	aa = a6
J:
	if T == 0 {
		goto p
	}
	eP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eP {
		goto p
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eQ
	if eQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
p:
	if X == 0 {
		j = U
		k = V
		l = W
		n = Y
		o = Z
		p = aa
		goto a
	}
	eR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eR {
		j = U
		k = V
		l = W
		n = Y
		o = Z
		p = aa
		goto a
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eS
	if eS != 0 {
		j = U
		k = V
		l = W
		n = Y
		o = Z
		p = aa
		goto a
	}
	a7 = U
	a8 = V
	a9 = W
	ba = X
	bb = Y
	bc = Z
	bd = aa
q:
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	j = a7
	k = a8
	l = a9
	n = bb
	o = bc
	p = bd
a:
	eU = m.G1
	Fn3936(m, eU+74059, n, eU+2454)
	a = m.M
	av = j
	aw = 0
	ax = k
	ay = l
	az = o
	aA = p
az:
	if ay == 0 {
		goto r
	}
	eV = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eV {
		goto r
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eW
	if eW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
r:
	if az == 0 {
		goto s
	}
	eX = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eX {
		goto s
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eY
	if eY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
s:
	if aA == 0 {
		goto t
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eZ {
		goto t
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = e0
	if e0 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
t:
	if ax == 0 {
		goto u
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < e1 {
		goto u
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = e2
	if e2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
u:
	if av == 0 {
		goto v
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < e3 {
		goto v
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = e4
	if e4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
v:
	be = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if be == 0 {
		goto w
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < e5 {
		goto w
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = e6
	if e6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
w:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bf == 0 {
		goto x
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < e7 {
		goto x
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = e8
	if e8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
x:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bg == 0 {
		aB = aw
		goto f
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < e9 {
		aB = aw
		goto f
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fa
	if fa != 0 {
		aB = aw
		goto f
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	aB = aw
	goto f
D:
	if l2 != 2 {
		goto at
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	b9 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < b9 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = b9 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ca {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ca + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = br
	fq = m.G18
	cb = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < cb {
		goto aC
	}
	fr = m.G18
	*(*int32)(unsafe.Add(a, uint32(fr))) = cb + 1
aC:
	cc = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cc
	B = cc
	goto g
E:
	bo = 0
	fk = m.G1
	fl = Fn4020(m, l3, l1+l2<<2, b+128, bo, b+112, l2, bl, fk+74105, bo)
	a = m.M
	if fl < bo {
		goto l
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if b6 != 0 {
		aC = b6
		goto aD
	}
	fm = m.G18
	b7 = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < b7 {
		goto aE
	}
	fn = m.G18
	*(*int32)(unsafe.Add(a, uint32(fn))) = b7 + 1
aE:
	b8 = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b8
	aC = b8
aD:
	if 1 < uint32(l2) {
		B = aC
		goto g
	}
	fo = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if fo == 0 {
		fb = l2
		goto G
	}
	bp = l2 + 1
	if bp == 2 {
		B = aC
		goto g
	}
	fp = *(*int32)(unsafe.Add(a, uint32(b+112+bp<<2)))
	if fp == 0 {
		fb = bp
		goto G
	}
	B = aC
	goto g
F:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	b5 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < b5 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = b5 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bn
	goto E
as:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < b4 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = b4 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bm
	goto F
b:
	eT = 0
	j = eT
	k = eT
	l = v
	n = w
	o = x
	p = y
	goto a
K:
	b1 = 0
	v = b1
	w = 331
	x = b1
	y = b1
	goto b
au:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto aH
	}
	fx = m.G22
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = m.Env.PyErr_GivenExceptionMatches(m, cg, fy)
	a = m.M
	if fz == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	ch = Fn3943(m, bs)
	a = m.M
	if ch == 0 {
		goto K
	}
	q = ch
	goto H
av:
	fD = m.Env.PyObject_GetAttr(m, f, ci)
	a = m.M
	z = fD
	goto aw
L:
	au = 0
	if bV == au {
		T = bU
		U = au
		V = au
		W = bW
		X = bX
		Y = bY
		Z = bZ
		aa = b0
		goto J
	}
	aZ = bU
	S = bV
	a0 = au
	a1 = bW
	a2 = au
	a3 = bX
	a4 = bY
	a5 = bZ
	a6 = b0
	goto o
M:
	eJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eJ {
		goto N
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eK
	if eK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	g5 = Fn4023(m)
	a = m.M
	if g5 != 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eI
	eL = m.G1
	if F != 0 {
		goto aJ
	}
	eM = 27635
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eL + eM
	g6 = m.G9
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = m.Env.PyErr_Format(m, g7, eL+53039, b+32)
	a = m.M
aI:
	aY = 0
	bU = 0
	bV = F
	bW = aY
	bX = aY
	bY = 331
	bZ = aY
	b0 = aY
	goto L
h:
	eG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eG {
		goto O
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eH
	if eH != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
O:
	bU = aR
	bV = aS
	bW = aU
	bX = aT
	bY = aV
	bZ = aW
	b0 = aX
	goto L
P:
	eE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eE {
		goto Q
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eF
	if eF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
Q:
	Q = 0
	if bT == Q {
		T = bO
		U = Q
		V = Q
		W = bP
		X = Q
		Y = bQ
		Z = bR
		aa = bS
		goto J
	}
	aR = bO
	aS = Q
	aT = Q
	aU = bP
	aV = bQ
	aW = bR
	aX = bS
	R = bT
	goto h
c:
	dK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dK {
		goto R
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dL
	if dL != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
R:
	dM = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[181])))
	bJ = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[185])))
	gJ = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, gI, bJ, gJ)
	a = m.M
	if aq == 0 {
		goto aL
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dN {
		t = aq
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dN + 1
	t = aq
S:
	gN = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[183])))
	gO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(gO)+72))
	if dR == 0 {
		goto aM
	}
	gP = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, f, dQ)
	a = m.M
	A = gP
aN:
	dS = 339
	dT = 0
	if A != 0 {
		goto aO
	}
	eA = 0
	eB = dT
	eC = dS
	eD = t
aP:
	aR = eA
	aS = 0
	aT = eB
	aU = d
	aV = eC
	aW = c
	aX = g
	R = eD
	goto h
i:
	bI = 0
	bO = bI
	aQ = aK
	bP = aL
	bQ = aM
	bR = aN
	bS = bI
	bT = bI
	goto P
aQ:
	gw = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[186])))
	gx = m.G5
	if ap != gx {
		goto aR
	}
	gy = m.G5
	gz = m.G18
	if s != gy {
		goto j
	}
	g = gz
	goto c
d:
	dH = 0
	j = dH
	k = an
	l = d
	n = ao
	o = c
	p = dH
	goto a
aS:
	gh = m.G18
	if B == gh {
		goto T
	}
	gi = m.G17
	if B == gi {
		goto T
	}
	gj = m.G5
	if B != gj {
		goto aT
	}
T:
	gk = m.G18
	dt = base.B2i32(B == gk)
aU:
	if dt != 0 {
		goto aV
	}
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aJ
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gm
	du = 337
	gn = m.G44
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	am = Fn3935(m, gp, b+132, -2147483647, aJ)
	a = m.M
	if am == aJ {
		v = d
		w = du
		x = c
		y = aJ
		goto b
	}
	bE = 0
	Fn3969(m, am, bE, bE)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dv {
		v = d
		w = du
		x = c
		y = bE
		goto b
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dw
	dx = 337
	I = 0
	if dw == I {
		a7 = I
		a8 = I
		a9 = d
		ba = am
		bb = dx
		bc = c
		bd = I
		goto q
	}
	j = I
	k = I
	l = d
	n = dx
	o = c
	p = I
	goto a
aW:
	dj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dj {
		goto U
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dk
	if dk != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
U:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aj
	gf = m.G9
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	al = Fn3935(m, gg, b+132, -2147483647, bC)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dl {
		goto V
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dm
	if dm != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
V:
	dn = 335
	if al == 0 {
		v = d
		w = dn
		x = c
		y = bC
		goto b
	}
	bD = 0
	Fn3969(m, al, bD, bD)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < do {
		an = bD
		ao = dn
		goto d
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dp
	dq = 335
	H = 0
	if dp == H {
		a7 = H
		a8 = H
		a9 = d
		ba = al
		bb = dq
		bc = c
		bd = H
		goto q
	}
	j = H
	k = H
	l = d
	n = dq
	o = c
	p = H
	goto a
ax:
	fE = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[184])))
	fF = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(fF)+72))
	if cn == 0 {
		goto aX
	}
	fG = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, z, cm)
	a = m.M
	N = fG
aY:
	if N != 0 {
		goto aZ
	}
	ac = 0
	aZ = z
	S = q
	a0 = ac
	a1 = cl
	a2 = ac
	a3 = ac
	a4 = ck
	a5 = ac
	a6 = ac
	goto o
aX:
	fH = m.Env.PyObject_GetAttr(m, z, cm)
	a = m.M
	N = fH
	goto aY
aZ:
	co = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < co {
		goto W
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cp
	if cp != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
W:
	fI = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fJ = m.G12
	if fI == fJ {
		goto a0
	}
	O = 0
	cu = b + 132
	ad = q
	cv = -2147483646
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
	cw = 0
	e = Fn3935(m, ad, cu, cv, cw)
	a = m.M
	if O == cw {
		goto y
	}
	cx = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cx {
		goto y
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cy
	if cy != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
y:
	cz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cz {
		goto X
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cA
	if cA != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
X:
	cB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cB {
		goto Y
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cC
	if cC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
Y:
	aE = 0
	if e != 0 {
		goto a2
	}
	cD = 0
	v = cD
	w = 331
	x = cD
	y = aE
	goto b
a0:
	bt = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cq {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cq + 1
a3:
	cr = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cr {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cr + 1
a4:
	cs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cs {
		goto Z
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ct
	if ct != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Z:
	O = bu
	cu = b + 128
	ad = bt
	cv = 3
	goto a1
a2:
	cE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fK = m.G13
	if cE == fK {
		goto a5
	}
	fL = m.G14
	if cE != fL {
		goto a6
	}
	cF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cF != 2 {
		ae = cF
		goto aa
	}
	cG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cH {
		cI = cG
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cH + 1
	fM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cI = fM
a7:
	bv = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(bv)))
	if cJ <= 1073741823 {
		cQ = cJ
		cR = aF
		by = bv
		goto ab
	}
	af = aF
	ag = bv
ac:
	cS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cS {
		d = af
		c = ag
		goto k
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cT
	if cT == 0 {
		c0 = e
		c1 = af
		c2 = ag
		goto ad
	}
	d = af
	c = ag
k:
	fX = m.G18
	if d == fX {
		goto ae
	}
	fY = m.G17
	if d == fY {
		goto ae
	}
	fZ = m.G5
	if d != fZ {
		goto a8
	}
ae:
	f0 = m.G18
	c5 = base.B2i32(d == f0)
a9:
	if c5 == 0 {
		goto ba
	}
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aH
	f1 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f2
	c6 = 333
	f3 = m.G44
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	ai = Fn3935(m, f4, b+132, -2147483647, aH)
	a = m.M
	if ai == aH {
		v = d
		w = c6
		x = c
		y = aH
		goto b
	}
	bB = 0
	Fn3969(m, ai, bB, bB)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c7 {
		v = d
		w = c6
		x = c
		y = bB
		goto b
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c8
	c9 = 333
	G = 0
	if c8 == G {
		a7 = G
		a8 = G
		a9 = d
		ba = ai
		bb = c9
		bc = c
		bd = G
		goto q
	}
	j = G
	k = G
	l = d
	n = c9
	o = c
	p = G
	goto a
ad:
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
	d = c1
	c = c2
	goto k
bb:
	cV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cV {
		goto af
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cW
	if cW != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
af:
	fU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(fU)+112))
	F = m.T0[bz].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if F != 0 {
		goto bc
	}
	eI = 0
	goto M
ag:
	cU = 0
	aK = e
	aL = cU
	aM = 331
	aN = cU
	goto i
a6:
	i = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if i != 0 {
		goto bb
	}
	goto ag
ab:
	*(*int32)(unsafe.Add(a, uint32(by))) = cQ + 1
	af = cR
	ag = by
	goto ac
bd:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cO {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cO + 1
be:
	bx = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cP = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741824 <= cP {
		af = aG
		ag = bx
		goto ac
	}
	cQ = cP
	cR = aG
	by = bx
	goto ab
aa:
	if ae < 3 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fN = m.G1
	fO = m.G9
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = m.Env.PyErr_Format(m, fP, fN+124945, b)
	a = m.M
	goto ag
a5:
	cK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cK == 2 {
		goto bd
	}
	ae = cK
	goto aa
bf:
	bw = 0
	cL = 331
	if !(bw <= ae) {
		aK = e
		aL = bw
		aM = cL
		aN = 0
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae
	cM = m.G1
	if ae != 0 {
		goto bg
	}
	cN = 27635
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cM + cN
	fR = m.G9
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_Format(m, fS, cM+53039, b+16)
	a = m.M
	aK = e
	aL = bw
	aM = cL
	aN = 0
	goto i
bg:
	cN = 125320
	goto bh
bc:
	ah = m.T0[bz].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if ah == 0 {
		eI = 1
		goto M
	}
	cX = 0
	fV = m.T0[bz].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	fW = Fn4021(m, fV)
	a = m.M
	if !(cX <= fW) {
		bA = 0
		aR = cX
		aS = F
		aT = ah
		aU = bA
		aV = 331
		aW = bA
		aX = bA
		R = i
		goto h
	}
	cY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cY {
		d = F
		c = ah
		goto k
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cZ
	if cZ != 0 {
		d = F
		c = ah
		goto k
	}
	c0 = i
	c1 = F
	c2 = ah
	goto ad
a8:
	c3 = 0
	c4 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if c3 <= c4 {
		c5 = c4
		goto a9
	}
	an = c3
	ao = 332
	goto d
ba:
	f5 = m.G18
	if c == f5 {
		goto ah
	}
	f6 = m.G17
	if c == f6 {
		goto ah
	}
	f7 = m.G5
	if c != f7 {
		goto bi
	}
ah:
	f8 = m.G18
	dc = base.B2i32(c == f8)
bj:
	if dc != 0 {
		goto aS
	}
	f9 = m.G1
	dd = 335
	aI = m.Env.PyObject_Repr(m, ce)
	a = m.M
	if aI == 0 {
		v = d
		w = dd
		x = c
		y = aE
		goto b
	}
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[189])))
	gb = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	gc = m.G27
	if gb == gc {
		P = aI
		goto bk
	}
	de = Fn4064(m, aI, ga)
	a = m.M
	if de == 0 {
		v = d
		w = dd
		x = c
		y = aE
		goto b
	}
	P = de
bk:
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[190])))
	aj = m.Env.PyUnicode_Concat(m, ge, P)
	a = m.M
	if aj != 0 {
		goto aW
	}
	df = P
	dg = d
	dh = 335
	di = c
	goto ay
bi:
	da = 0
	db = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if da <= db {
		dc = db
		goto bj
	}
	an = da
	ao = 334
	goto d
aT:
	dr = 0
	ds = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if dr <= ds {
		dt = ds
		goto aU
	}
	an = dr
	ao = 336
	goto d
aV:
	gq = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[183])))
	gr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(gr)+72))
	if dz == 0 {
		goto bl
	}
	gs = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, f, dy)
	a = m.M
	r = gs
bm:
	dA = 338
	if r == 0 {
		v = d
		w = dA
		x = c
		y = aE
		goto b
	}
	dB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dB {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dB + 1
bn:
	dC = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = r
	bF = 0
	s = m.Env.PyObject_VectorcallMethod(m, gv, b+128, int32(-2147483646), bF)
	a = m.M
	dD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dD {
		goto z
	}
	bG = dD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bG
	if bG != 0 {
		dF = bG
		goto bo
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dE {
		goto z
	}
	dF = dE
bo:
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dG
	if dG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	if s != 0 {
		goto aQ
	}
	an = bF
	ao = dA
	goto d
bl:
	gt = m.Env.PyObject_GetAttr(m, f, dy)
	a = m.M
	r = gt
	goto bm
j:
	dJ = m.Env.PyObject_RichCompare(m, s, ap, int32(2))
	a = m.M
	if dJ != 0 {
		g = dJ
		goto c
	}
	aK = s
	aL = d
	aM = 338
	aN = c
	goto i
aR:
	bH = *(*int32)(unsafe.Add(a, uint32(s)+4))
	gA = m.G10
	if bH == gA {
		goto j
	}
	gB = m.G26
	if bH != gB {
		goto bp
	}
	gC = m.G18
	if s == ap {
		g = gC
		goto c
	}
	goto j
bp:
	gD = m.G27
	if bH != gD {
		goto j
	}
	gE = m.G18
	if s == ap {
		g = gE
		goto c
	}
	gF = m.G17
	gG = m.G18
	gH = m.Env.PyUnicode_Equal(m, s, ap)
	a = m.M
	if gH != 0 {
		goto bq
	}
	dI = gF
br:
	g = dI
	goto c
bq:
	dI = gG
	goto br
ai:
	j = 0
	k = bF
	l = d
	n = 339
	o = c
	p = g
	goto a
aL:
	dO = m.Env.PyErr_Occurred(m)
	a = m.M
	if dO == 0 {
		goto bs
	}
	gK = m.G22
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_GivenExceptionMatches(m, dO, gL)
	a = m.M
	if gM == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	dP = Fn3943(m, bJ)
	a = m.M
	if dP == 0 {
		goto ai
	}
	t = dP
	goto S
aM:
	gQ = m.Env.PyObject_GetAttr(m, f, dQ)
	a = m.M
	A = gQ
	goto aN
aO:
	gR = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[192])))
	gS = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(gS)+72))
	if dV == 0 {
		goto bt
	}
	gT = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, A, dU)
	a = m.M
	C = gT
bu:
	if C != 0 {
		goto bv
	}
	aR = 0
	aS = A
	aT = dT
	aU = d
	aV = dS
	aW = c
	aX = g
	R = t
	goto h
bt:
	gU = m.Env.PyObject_GetAttr(m, A, dU)
	a = m.M
	C = gU
	goto bu
bv:
	dW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dW {
		goto aj
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dX
	if dX != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aj:
	gV = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gW = m.G12
	if gV == gW {
		goto bw
	}
	D = 0
	d2 = b + 128 | 4
	d3 = -2147483646
	J = t
bx:
	gX = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gX
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = D
	gY = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[193])))
	if K == 0 {
		goto by
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d4 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = d4 + 1
bz:
	u = m.Env.PyObject_Vectorcall(m, J, d2, d3, K)
	a = m.M
	if D == 0 {
		goto A
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d5 {
		goto A
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d6
	if d6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
A:
	d7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d7 {
		goto ak
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d8
	if d8 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ak:
	d9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d9 {
		goto al
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ea
	if ea != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
al:
	eb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eb {
		goto am
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ec
	if ec != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
am:
	if u != 0 {
		goto bA
	}
	v = d
	w = 339
	x = c
	y = g
	goto b
bw:
	bK = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < dY {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = dY + 1
bB:
	dZ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < dZ {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = dZ + 1
bC:
	d0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d0 {
		goto an
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d1
	if d1 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
an:
	D = bL
	d2 = b + 128
	d3 = 3
	J = bK
	goto bx
by:
	ez = 339
	if D != 0 {
		bO = C
		aQ = D
		bP = d
		bQ = ez
		bR = c
		bS = g
		bT = J
		goto P
	}
	eA = C
	eB = 0
	eC = ez
	eD = J
	goto aP
bA:
	ed = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ed {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ed + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	gZ = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = u
	ee = 0
	h = m.Env.PyObject_VectorcallMethod(m, g0, b+128, int32(-2147483646), ee)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ef {
		goto ao
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eg
	if eg != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ao:
	if h == 0 {
		j = ee
		k = u
		l = d
		n = 340
		o = c
		p = g
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eh {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eh + 1
bE:
	ei = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ei {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ei + 1
bF:
	ej = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = f
	ek = 0
	ar = m.Env.PyObject_VectorcallMethod(m, g2, b+128, int32(-2147483646), ek)
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < el {
		goto ap
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = em
	if em != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ap:
	if ar == 0 {
		aZ = 0
		S = h
		a0 = u
		a1 = d
		a2 = h
		a3 = ek
		a4 = 341
		a5 = c
		a6 = g
		goto o
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g4 = m.G12
	if g3 == g4 {
		goto bG
	}
	E = 0
	aO = b + 132
	L = h
	aP = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = E
	er = 0
	es = Fn3935(m, L, aO, aP, er)
	a = m.M
	if E == er {
		goto C
	}
	et = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < et {
		goto C
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eu
	if eu != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
C:
	ev = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ev {
		goto aq
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ew
	if ew != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aq:
	ex = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ex {
		goto ar
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ey
	if ey != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ar:
	if es == 0 {
		goto bH
	}
	av = h
	aw = es
	ax = u
	ay = d
	az = c
	aA = g
	goto az
bG:
	as = *(*int32)(unsafe.Add(a, uint32(h)+8))
	at = *(*int32)(unsafe.Add(a, uint32(h)+12))
	en = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < en {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = en + 1
bI:
	eo = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eo {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = eo + 1
bJ:
	bM = 2
	bN = b + 128
	ep = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ep {
		E = at
		aO = bN
		L = as
		aP = bM
		goto B
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eq
	if eq != 0 {
		E = at
		aO = bN
		L = as
		aP = bM
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	E = at
	aO = bN
	L = as
	aP = bM
	goto B
bH:
	j = h
	k = u
	l = d
	n = 341
	o = c
	p = g
	goto a
aJ:
	eM = 125320
	goto aK
}
func Fn4425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bY, eI, b, eJ, bl, bm, bZ, eK, eL, E, aI, eM, eN, eO, aJ, b0 int32
	var an, bn, eP, b1, eQ, b2, eR, aK, eS, eT, eU, b3, b4, eV, j, aL int32
	var eW, eX, b5, eY, b6, eZ, e0, e1, e2, c, g, F, b7, e3, bo, e4 int32
	var ao, b8, b9, e5, e6, e7, ca, bp, G, e8, e9, fa, cb, cc, f, cd int32
	var ce, cf, cg, fb, bq, fc, ap, ch, ci, cj, fd, fe, ff, br, fg, aq int32
	var bs, ck, cl, fh, fi, bt, bu, cm, cn, bv, bw, co, cp, aM, aN, ar int32
	var aO, aP, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, aQ, cB, cC int32
	var as, fj, cD, fk, fl, fm, fn, cE, H, cF, cG, fo, fp, cH, cI, aR int32
	var cJ, fq, cK, aS, cL, cM, at, fr, fs, ft, fu, fv, bx, fw, cN, cO int32
	var cP, fx, fy, fz, fA, aT, cQ, aU, cR, u, fB, aV, cS, cT, cU, fC int32
	var by, af, bz, cV, fD, fE, fF, bA, cW, cX, au, av, cY, cZ, fG, c0 int32
	var fH, c1, fI, e, d, fJ, fK, fL, fM, c2, c3, c4, aW, fN, c5, fO int32
	var c6, fP, fQ, v, bB, c7, fR, bC, fS, aw, c8, c9, fT, fU, fV, da int32
	var bD, I, fW, db, fX, dc, fY, fZ, h, dd, de, bE, f0, df, f1, f2 int32
	var f3, f4, dg, f5, f6, dh, f7, f8, di, dj, bF, J, dk, dl, f9, ga int32
	var bG, bH, dm, dn, gb, y, ag, bI, bJ, do, K, dp, bK, z, A, gc int32
	var gd, ah, dq, dr, ds, ax, dt, du, ge, gf, dv, gg, gh, ai, aj, dw int32
	var dx, bL, bM, dy, dz, L, aX, B, aY, ak, dA, dB, dC, dD, dE, dF int32
	var gi, dG, dH, gj, dI, dJ, ay, az, N, O, gk, gl, gm, gn, dK, dL int32
	var dM, dN, gp, dO, gq, gr, gs, gt, dP, gu, gv, dQ, gw, gx, dR, dS int32
	var bN, P, dT, dU, gy, gz, bO, bP, dV, dW, gA, C, al, Q, dX, w int32
	var x, gB, gC, bQ, dY, dZ, d0, bR, d1, d2, gD, aA, aB, aC, aD, aE int32
	var d3, d4, aF, aG, d5, d6, d7, bS, bT, bU, d8, d9, ea, bV, gE, gF int32
	var eb, ec, gG, gH, gI, gJ, R, S, T, U, V, bW, bX, am, ed, D int32
	var k, l, n, i, o, p, q, r, s, t, aZ, ee, ef, eg, eh, a0 int32
	var ei, ej, a1, ek, el, em, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, en, eo, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB int32
	var eC, eD, eE, bk, eF, eG, eH, aH int32
	var gK int64
	_, _, _, _, _, _, _ = eO, eU, fu, fz, f3, gs, gI
	bY = 0
	eI = m.G0
	b = eI - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bY
	eJ = m.G1
	gK = *(*int64)(unsafe.Add(a, uint32(eJ)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gK
	if l3 == bY {
		goto J
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bl < 0 {
		goto c
	}
	if bl == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto K
	case 1:
		goto as
	default:
	}
at:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aK + 69720
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK + 125320
	eS = m.G15
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = m.Env.PyErr_Format(m, eT, aK+124861, b+80)
	a = m.M
c:
	eH = m.G1
	Fn4121(m, eH+69702, 1854, eH+3506)
	a = m.M
	aH = 0
g:
	m.G0 = b + 176
	return aH
L:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = j
	aL = 0
	if j != 0 {
		goto au
	}
	ed = 1855
av:
	D = 0
	k = D
	l = D
	n = D
	i = aL
	o = D
	p = ed
	q = D
	r = D
	s = D
	t = D
a:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aZ == 0 {
		goto i
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ee {
		goto i
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ef
	if ef != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
i:
	if i == 0 {
		goto j
	}
	eg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eg {
		goto j
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eh
	if eh != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if a0 == 0 {
		goto k
	}
	ei = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ei {
		goto k
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ej
	if ej != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
k:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if a1 == 0 {
		goto l
	}
	ek = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ek {
		goto l
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = el
	if el != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
l:
	em = m.G1
	Fn4121(m, em+69702, p, em+3506)
	a = m.M
	a2 = k
	a3 = l
	a4 = n
	a5 = 0
	a6 = o
	a7 = q
	a8 = r
	a9 = s
	ba = t
M:
	if j == 0 {
		W = a2
		X = a3
		Y = a4
		Z = a5
		aa = a6
		ab = a7
		ac = a8
		ad = a9
		ae = ba
		goto m
	}
	bb = a2
	bc = a3
	bd = a4
	be = a5
	bf = a6
	bg = a7
	bh = a8
	bi = a9
	bj = ba
aw:
	en = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < en {
		W = bb
		X = bc
		Y = bd
		Z = be
		aa = bf
		ab = bg
		ac = bh
		ad = bi
		ae = bj
		goto m
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eo
	if eo != 0 {
		W = bb
		X = bc
		Y = bd
		Z = be
		aa = bf
		ab = bg
		ac = bh
		ad = bi
		ae = bj
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	W = bb
	X = bc
	Y = bd
	Z = be
	aa = bf
	ab = bg
	ac = bh
	ad = bi
	ae = bj
m:
	if X == 0 {
		goto n
	}
	ep = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ep {
		goto n
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eq
	if eq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
n:
	if aa == 0 {
		goto o
	}
	er = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < er {
		goto o
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = es
	if es != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
o:
	if W == 0 {
		goto p
	}
	et = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < et {
		goto p
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eu
	if eu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
p:
	if Y == 0 {
		goto q
	}
	ev = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ev {
		goto q
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ew
	if ew != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
q:
	if ae == 0 {
		goto r
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ex {
		goto r
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ey
	if ey != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
r:
	if ad == 0 {
		goto s
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ez {
		goto s
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eA
	if eA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
s:
	if ac == 0 {
		goto t
	}
	eB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eB {
		goto t
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eC
	if eC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
t:
	if ab == 0 {
		goto u
	}
	eD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eD {
		goto u
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eE
	if eE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
u:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bk == 0 {
		aH = Z
		goto g
	}
	eF = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eF {
		aH = Z
		goto g
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = eG
	if eG != 0 {
		aH = Z
		goto g
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	aH = Z
	goto g
ax:
	eV = m.Env.PyObject_GetAttr(m, an, b1)
	a = m.M
	j = eV
	goto L
ay:
	if E == 0 {
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b3 {
		goto c
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b4
	if b4 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto c
v:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bn
	eP = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[198])))
	eQ = *(*int32)(unsafe.Add(a, uint32(an)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(eQ)+72))
	if b2 == bn {
		goto ax
	}
	eR = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, an, b1)
	a = m.M
	j = eR
	goto L
J:
	if l2 != 1 {
		goto at
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < b0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = b0 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aJ
	an = aJ
	goto v
K:
	eK = m.G1
	eL = Fn4214(m, l3, l1+l2<<2, b+144, b+140, l2, bl, eK+69720)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if eL < 0 {
		goto ay
	}
	if l2 != 0 {
		an = E
		goto v
	}
	if E != 0 {
		an = E
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aI + 69720
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aI + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aI + 125320
	eM = m.G15
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_Format(m, eN, aI+124861, b+112)
	a = m.M
	goto c
as:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < bZ {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = bZ + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bm
	goto K
au:
	eW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eX = m.G14
	if eW != eX {
		goto aB
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	eY = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if b5 <= eY>>1 {
		goto aC
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b6
	eZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ+b6<<2)))
	c = e0
N:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	if c != 0 {
		goto aD
	}
	ed = 1856
	goto av
aB:
	e2 = Fn4335(m, j)
	a = m.M
	c = e2
	goto N
aC:
	e1 = Fn4334(m, j)
	a = m.M
	c = e1
	goto N
aD:
	g = Fn4131(m, j, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = g
	if g == 0 {
		F = 0
		k = F
		l = c
		n = F
		i = aL
		o = F
		p = 1857
		q = F
		r = F
		s = F
		t = F
		goto a
	}
	b7 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[199])))
	bo = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[200])))
	e4 = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, e3, bo, e4)
	a = m.M
	if ao == 0 {
		goto aE
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < b8 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = b8 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ao
	G = ao
aG:
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[201])))
	fa = m.Env.PyObject_GetOptionalAttr(m, g, e9, b+144)
	a = m.M
	if fa != 0 {
		goto aH
	}
	cb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cb {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cb + 1
aI:
	f = G
aJ:
	cd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cd {
		goto O
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ce
	if ce != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
O:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cf
	cg = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[199])))
	bq = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[200])))
	fc = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, fb, bq, fc)
	a = m.M
	if ap == cf {
		goto aK
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ap)))
	if ch < 1073741824 {
		goto aL
	}
	if f != ap {
		goto w
	}
P:
	fj = m.G5
	cD = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < cD {
		goto aM
	}
	fk = m.G5
	*(*int32)(unsafe.Add(a, uint32(fk))) = cD + 1
aM:
	fl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(fl)+87)))
	fn = m.G5
	if fm&4 == 0 {
		e = c
		d = fn
		goto Q
	}
	cE = m.Env.PyObject_Size(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cE
	H = 0
	cF = m.G5
	switch cE + 1 {
	case 0:
		k = f
		l = c
		n = cF
		i = H
		o = g
		p = 1863
		q = H
		r = H
		s = H
		t = H
		goto a
	default:
		e = c
		d = cF
	case 3:
		goto aN
	}
Q:
	fJ = m.G18
	if e == fJ {
		goto R
	}
	fK = m.G17
	if e == fK {
		goto R
	}
	fL = m.G5
	if e != fL {
		goto aO
	}
R:
	fM = m.G18
	c4 = base.B2i32(e == fM)
aP:
	if c4 != 0 {
		goto aQ
	}
	aW = 0
	ay = aW
	az = aW
	N = aW
	O = aW
aR:
	gk = m.G18
	if d == gk {
		goto S
	}
	gl = m.G17
	if d == gl {
		goto S
	}
	gm = m.G5
	if d != gm {
		goto aS
	}
S:
	gn = m.G18
	dM = base.B2i32(d == gn)
aT:
	if dM != 0 {
		goto aU
	}
	aF = N
	aG = O
x:
	d5 = m.G5
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < d6 {
		a2 = f
		a3 = e
		a4 = d
		a5 = d5
		a6 = g
		a7 = aF
		a8 = aG
		a9 = ay
		ba = az
		goto M
	}
	d7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d7))) = d6 + 1
	a2 = f
	a3 = e
	a4 = d
	a5 = d7
	a6 = g
	a7 = aF
	a8 = aG
	a9 = ay
	ba = az
	goto M
y:
	am = 0
	k = am
	l = c
	n = am
	i = bX
	o = g
	p = 1858
	q = am
	r = am
	s = am
	t = am
	goto a
aE:
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 == 0 {
		goto T
	}
	e5 = m.G22
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_GivenExceptionMatches(m, b9, e6)
	a = m.M
	if e7 != 0 {
		goto aV
	}
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ca
	bX = ca
	goto y
T:
	bp = Fn4134(m, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bp
	if bp == 0 {
		bX = aL
		goto y
	}
	G = bp
	goto aG
aV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aH:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cc == 0 {
		bX = aL
		goto y
	}
	f = cc
	goto aJ
U:
	as = 0
	k = f
	l = c
	n = as
	i = cB
	o = g
	p = cC
	q = as
	r = as
	s = as
	t = as
	goto a
V:
	cB = 0
	cC = 1859
	goto U
w:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	cl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cl {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cl + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = f
	fh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fi = m.G12
	if fh == fi {
		goto aX
	}
	aM = b + 148
	aN = -2147483647
z:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	ar = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ar
	aO = *(*int32)(unsafe.Add(a, uint32(b)+168))
	aP = Fn4130(m, aO, aM, aN)
	a = m.M
	if ar == 0 {
		goto A
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cq {
		goto A
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cr
	if cr != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
A:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ct {
		goto W
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = cu
	if cu != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	if aP != 0 {
		goto aY
	}
	cB = cs
	cC = 1860
	goto U
X:
	if 1073741823 < bs {
		goto Y
	}
	ck = bs + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ck
	if ck != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	if f == aq {
		goto P
	}
	goto w
aK:
	cj = m.Env.PyErr_Occurred(m)
	a = m.M
	if cj == 0 {
		goto aZ
	}
	fd = m.G22
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_GivenExceptionMatches(m, cj, fe)
	a = m.M
	if ff == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	br = Fn4134(m, bq)
	a = m.M
	if br == 0 {
		goto V
	}
	fg = *(*int32)(unsafe.Add(a, uint32(br)))
	aq = br
	bs = fg
	goto X
aL:
	ci = ch + 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ci
	aq = ap
	bs = ci
	goto X
Y:
	if f == aq {
		goto P
	}
	goto w
aX:
	bt = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cm {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cm + 1
a0:
	cn = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cn {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cn + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bu
	bv = 2
	bw = b + 144
	co = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < co {
		aM = bw
		aN = bv
		goto z
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cp
	if cp != 0 {
		aM = bw
		aN = bv
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aM = bw
	aN = bv
	goto z
aY:
	cv = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cv {
		goto Z
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = cw
	if cw != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
Z:
	cx = m.G5
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < cy {
		cA = cx
		goto a2
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = cy + 1
	cA = cz
a2:
	aQ = 0
	bb = f
	bc = c
	bd = 0
	be = cA
	bf = g
	bg = aQ
	bh = aQ
	bi = aQ
	bj = aQ
	goto aw
b:
	bW = 0
	k = f
	l = R
	n = S
	i = T
	o = g
	p = U
	q = V
	r = bW
	s = bW
	t = bW
	goto a
aa:
	d9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d9 {
		goto ab
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ea
	if ea != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ab:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bV
	gE = m.G5
	gF = Fn4263(m)
	a = m.M
	if gF != 0 {
		R = c
		S = gE
		T = af
		U = aV
		V = bV
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d8
	eb = m.G1
	if af != 0 {
		goto a3
	}
	ec = 27635
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eb + ec
	gG = m.G9
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = m.Env.PyErr_Format(m, gH, eb+53039, b+64)
	a = m.M
	gJ = m.G5
	R = c
	S = gJ
	T = af
	U = aV
	V = bV
	goto b
aN:
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fo = m.G13
	if cG == fo {
		goto a5
	}
	fp = m.G14
	if cG != fp {
		goto a6
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cH != 2 {
		at = cH
		goto ac
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cJ {
		cK = cI
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cJ + 1
	fq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cK = fq
a7:
	aS = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cL {
		au = aS
		av = aR
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cL + 1
	au = aS
	av = aR
h:
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cY {
		goto ad
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cZ
	if cZ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	fG = m.G5
	c0 = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < c0 {
		goto ae
	}
	fH = m.G5
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = c1
	if c1 != 0 {
		goto ae
	}
	fI = m.G5
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	e = av
	d = au
	goto Q
a8:
	fC = *(*int32)(unsafe.Add(a, uint32(u)+4))
	by = *(*int32)(unsafe.Add(a, uint32(fC)+112))
	af = m.T0[by].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if af != 0 {
		goto a9
	}
	d8 = 0
	goto aa
af:
	R = c
	S = cS
	T = cT
	U = cU
	V = 0
	goto b
a6:
	u = m.Env.PyObject_GetIter(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = u
	fB = m.G5
	aV = 1864
	if u != 0 {
		goto a8
	}
	cS = fB
	cT = H
	cU = aV
	goto af
ba:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cQ {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cQ + 1
bb:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cR = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cR {
		au = aU
		av = aT
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cR + 1
	au = aU
	av = aT
	goto h
ac:
	if at < 3 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	fr = m.G1
	fs = m.G9
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = m.Env.PyErr_Format(m, ft, fr+124945, b+32)
	a = m.M
	fv = m.G5
	R = c
	S = fv
	T = H
	U = 1864
	V = 0
	goto b
a5:
	cM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cM == 2 {
		goto ba
	}
	at = cM
	goto ac
bc:
	bx = 0
	fw = m.G5
	cN = 1864
	if at < bx {
		cS = fw
		cT = bx
		cU = cN
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at
	cO = m.G1
	if at == 1 {
		goto bd
	}
	cP = 27635
be:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cO + cP
	fx = m.G9
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = m.Env.PyErr_Format(m, fy, cO+53039, b+48)
	a = m.M
	fA = m.G5
	R = c
	S = fA
	T = bx
	U = cN
	V = 0
	goto b
bd:
	cP = 125320
	goto be
a9:
	bz = m.T0[by].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bz
	if bz == 0 {
		d8 = 1
		goto aa
	}
	cV = 0
	fD = m.T0[by].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	fE = Fn4268(m, fD, 2)
	a = m.M
	fF = m.G5
	if !(cV <= fE) {
		bA = 0
		k = f
		l = c
		n = fF
		i = af
		o = g
		p = aV
		q = cV
		r = bA
		s = bA
		t = bA
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cW {
		goto ag
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cX
	if cX != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	au = bz
	av = af
	goto h
aO:
	c2 = 0
	c3 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if c2 <= c3 {
		c4 = c3
		goto aP
	}
	R = e
	S = d
	T = c2
	U = 1865
	V = 0
	goto b
B:
	bU = 0
	k = f
	l = e
	n = d
	i = bT
	o = g
	p = 1867
	q = bU
	r = bU
	s = bU
	t = v
	goto a
C:
	k = f
	l = e
	n = d
	i = K
	o = g
	p = bS
	q = ax
	r = ah
	s = h
	t = v
	goto a
aQ:
	fN = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[202])))
	fO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(fO)+72))
	if c6 == 0 {
		goto bf
	}
	fP = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, g, c5)
	a = m.M
	v = fP
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = v
	bB = 0
	if v != 0 {
		goto bh
	}
	R = e
	S = d
	T = bB
	U = 1866
	V = 0
	goto b
bf:
	fQ = m.Env.PyObject_GetAttr(m, g, c5)
	a = m.M
	v = fQ
	goto bg
bh:
	c7 = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[199])))
	bC = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[203])))
	fS = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, fR, bC, fS)
	a = m.M
	if aw == 0 {
		goto bi
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c8 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = c8 + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aw
	I = aw
bk:
	fW = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[204])))
	fX = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(fX)+72))
	if dc == 0 {
		goto bl
	}
	fY = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, I, db)
	a = m.M
	h = fY
bm:
	if h == 0 {
		bT = bB
		goto B
	}
	dd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dd {
		goto ah
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = de
	if de != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ah:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bE
	f0 = m.G5
	if e != f0 {
		goto bn
	}
	df = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = df + 20102
	f1 = m.G4
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = m.Env.PyErr_Format(m, f2, df+125025, b+16)
	a = m.M
	f4 = m.G5
	bI = f4
	bJ = bE
ai:
	do = 0
	k = f
	l = bI
	n = d
	i = bJ
	o = g
	p = 1868
	q = do
	r = do
	s = h
	t = v
	goto a
bi:
	c9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c9 == 0 {
		goto aj
	}
	fT = m.G22
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_GivenExceptionMatches(m, c9, fU)
	a = m.M
	if fV != 0 {
		goto bo
	}
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = da
	bT = da
	goto B
aj:
	bD = Fn4134(m, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bD
	if bD == 0 {
		bT = bB
		goto B
	}
	I = bD
	goto bk
bo:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
bl:
	fZ = m.Env.PyObject_GetAttr(m, I, db)
	a = m.M
	h = fZ
	goto bm
ak:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bK
	z = bK
	A = bK
al:
	gc = *(*int32)(unsafe.Add(a, uint32(b)+160))
	gd = Fn4258(m, K, gc, b+164, b+168, b+172, dp)
	a = m.M
	switch gd + 1 {
	case 0:
		k = f
		l = e
		n = d
		i = K
		o = g
		p = 1868
		q = z
		r = A
		s = h
		t = v
		goto a
	case 1:
		goto bp
	default:
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if A == 0 {
		goto D
	}
	dq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dq {
		goto D
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dr
	if dr != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ds
	ax = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if z == ds {
		goto E
	}
	dt = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dt {
		goto E
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = du
	if du != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ge = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	gf = m.G27
	if ge != gf {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	dv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dv {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dv + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = h
	gg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gh = m.G12
	if gg == gh {
		goto bs
	}
	L = h
	aX = -2147483647
	B = 0
	aY = b + 148
F:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = B
	ak = Fn4130(m, L, aY, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ak
	if B == 0 {
		goto G
	}
	dA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dA {
		goto G
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dB
	if dB != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	dC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dC {
		goto am
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dD
	if dD != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
am:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dE
	dF = 1870
	if ak == dE {
		bS = dF
		goto C
	}
	gi = m.Env.PyObject_SetItem(m, v, ak, ax)
	a = m.M
	if gi < 0 {
		bS = dF
		goto C
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dG {
		goto an
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dH
	if dH != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	z = ax
	A = ah
	goto al
ao:
	K = J
	dp = 0
	goto ak
bn:
	dg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f5 = m.G16
	f6 = m.G1
	if dg == f5 {
		goto bt
	}
	dh = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[205])))
	f7 = m.G35
	if dg != f7 {
		goto bu
	}
bt:
	f8 = m.Env.PyDict_Size(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = f8
	di = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < di {
		y = e
		ag = 1
		goto d
	}
	dj = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = di + dj
	y = e
	ag = dj
d:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = y
	if y != 0 {
		K = y
		dp = ag
		goto ak
	}
	bI = e
	bJ = 0
	goto ai
bu:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bF
	if dh == bF {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e
	J = m.Env.PyObject_VectorcallMethod(m, dh, b+144, int32(-2147483647), int32(0))
	a = m.M
	if J != 0 {
		goto bw
	}
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dk
	bI = e
	bJ = dk
	goto ai
bv:
	gb = m.Env.PyObject_GetIter(m, e)
	a = m.M
	y = gb
	ag = bF
	goto d
bw:
	dl = *(*int32)(unsafe.Add(a, uint32(J)+4))
	f9 = m.G13
	if dl == f9 {
		goto ao
	}
	ga = m.G14
	if dl == ga {
		goto ao
	}
	bG = m.Env.PyObject_GetIter(m, J)
	a = m.M
	bH = 0
	dm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dm {
		y = bG
		ag = bH
		goto d
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dn
	if dn != 0 {
		y = bG
		ag = bH
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	y = bG
	ag = bH
	goto d
bp:
	dI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dI {
		goto ap
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dJ
	if dJ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ap:
	ay = h
	az = v
	N = z
	O = A
	goto aR
bq:
	gj = m.Env.PyObject_SetItem(m, v, ah, ax)
	a = m.M
	if 0 <= gj {
		z = ax
		A = ah
		goto al
	}
	bS = 1872
	goto C
bs:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dw {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dw + 1
bx:
	dx = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dx {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dx + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aj
	bL = 2
	bM = b + 144
	dy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dy {
		L = aj
		aX = bL
		B = ai
		aY = bM
		goto F
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dz
	if dz != 0 {
		L = aj
		aX = bL
		B = ai
		aY = bM
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	L = aj
	aX = bL
	B = ai
	aY = bM
	goto F
bz:
	d3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d3 {
		aF = w
		aG = x
		goto x
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d4
	if d4 != 0 {
		aF = w
		aG = x
		goto x
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	aF = w
	aG = x
	goto x
e:
	k = f
	l = e
	n = aA
	i = aB
	o = g
	p = aC
	q = aD
	r = aE
	s = ay
	t = az
	goto a
aS:
	dK = 0
	dL = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if dK <= dL {
		dM = dL
		goto aT
	}
	aA = d
	aB = dK
	aC = 1873
	aD = N
	aE = O
	goto e
aU:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dN
	gp = m.G5
	if d == gp {
		dO = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = dO + 20102
		gq = m.G4
		gr = *(*int32)(unsafe.Add(a, uint32(gq)))
		gs = m.Env.PyErr_Format(m, gr, dO+125025, b)
		a = m.M
		gt = m.G5
		aA = gt
		aB = dN
		aC = 1874
		aD = N
		aE = O
		goto e
	}
	dP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gu = m.G16
	gv = m.G1
	if dP == gu {
		goto bA
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[205])))
	gw = m.G35
	if dP != gw {
		goto bB
	}
bA:
	gx = m.Env.PyDict_Size(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gx
	dR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dR {
		C = d
		al = 1
		goto f
	}
	dS = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = dR + dS
	C = d
	al = dS
f:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = C
	if C != 0 {
		Q = C
		dX = al
		goto aq
	}
	aA = d
	aB = 0
	aC = 1874
	aD = N
	aE = O
	goto e
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	w = N
	x = O
bC:
	gB = *(*int32)(unsafe.Add(a, uint32(b)+164))
	gC = Fn4258(m, Q, gB, b+160, b+172, b+156, dX)
	a = m.M
	switch gC + 1 {
	case 0:
		k = f
		l = e
		n = d
		i = Q
		o = g
		p = 1874
		q = w
		r = x
		s = ay
		t = az
		goto a
	case 1:
		goto bz
	default:
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if x == 0 {
		goto H
	}
	dY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dY {
		goto H
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dZ
	if dZ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d0
	bR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if w == d0 {
		goto I
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d1 {
		goto I
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d2
	if d2 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	gD = m.Env.PyObject_SetAttr(m, g, bQ, bR)
	a = m.M
	if gD != -1 {
		w = bR
		x = bQ
		goto bC
	}
	aA = d
	aB = Q
	aC = 1875
	aD = bR
	aE = bQ
	goto e
ar:
	Q = P
	dX = 0
	goto aq
bB:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bN
	if dQ == bN {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	P = m.Env.PyObject_VectorcallMethod(m, dQ, b+144, int32(-2147483647), int32(0))
	a = m.M
	if P != 0 {
		goto bE
	}
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dT
	aA = d
	aB = dT
	aC = 1874
	aD = N
	aE = O
	goto e
bD:
	gA = m.Env.PyObject_GetIter(m, d)
	a = m.M
	C = gA
	al = bN
	goto f
bE:
	dU = *(*int32)(unsafe.Add(a, uint32(P)+4))
	gy = m.G13
	if dU == gy {
		goto ar
	}
	gz = m.G14
	if dU == gz {
		goto ar
	}
	bO = m.Env.PyObject_GetIter(m, P)
	a = m.M
	bP = 0
	dV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dV {
		C = bO
		al = bP
		goto f
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dW
	if dW != 0 {
		C = bO
		al = bP
		goto f
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	C = bO
	al = bP
	goto f
a3:
	ec = 125320
	goto a4
}
func Fn6089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bA, fs, b, ft, ax, bB, aG, bC, fu, fv, fw, fx, fy, ay, fz, fA int32
	var fB, aH, bD, bE, fC, aI, fD, Y, bF, az, fE, fF, fG, bG, fH, fI int32
	var fJ, bH, i, fK, bI, fL, bJ, fM, fN, c, bK, bL, bM, fO, aJ, fP int32
	var Z, bN, bO, fQ, fR, fS, bP, j, fT, bQ, fU, bR, fV, fW, d, aK int32
	var bS, bT, bU, fX, aL, fY, aa, bV, bW, fZ, f0, f1, bX, k, f2, bY int32
	var f3, bZ, f4, f5, e, aM, b0, b1, b2, f6, aN, f7, ab, b3, b4, f8 int32
	var f9, ga, b5, l, gb, b6, gc, b7, gd, ge, n, aA, b8, b9, gf, gg int32
	var aO, aP, ca, cb, cc, cd, ac, ce, D, cf, cg, y, ch, ci, cj, ck int32
	var E, aQ, cl, gh, aR, gi, ad, cm, cn, gj, gk, gl, co, o, gm, cp int32
	var gn, cq, gp, gq, f, cr, cs, ct, cu, gr, aS, gs, ae, cv, cw, gt int32
	var gu, gv, cx, p, gw, cy, gx, cz, gy, gz, q, cA, cB, cC, gA, cD int32
	var gB, cE, gC, gD, F, aT, cF, cG, gE, gF, aU, aV, cH, cI, cJ, cK int32
	var G, af, cL, cM, aW, cN, cO, cP, cQ, cR, cS, aX, H, aY, cT, gG int32
	var gH, aZ, a0, cU, cV, cW, cX, cY, I, ag, cZ, r, c0, c1, c2, c3 int32
	var c4, c5, aB, a1, c6, gI, a2, gJ, ah, c7, c8, gK, gL, gM, c9, s int32
	var gN, da, gO, db, gP, gQ, g, dc, dd, de, gR, a3, gS, ai, df, dg int32
	var gT, gU, gV, dh, t, gW, di, gX, dj, gY, gZ, u, dk, dl, g0, dm int32
	var g1, dn, g2, g3, J, do, dp, g4, g5, a4, a5, dq, dr, ds, dt, K int32
	var du, dv, aj, L, dw, dx, dy, dz, dA, dB, dC, g6, g7, a6, a7, dD int32
	var dE, dF, dG, dH, dI, N, z, g8, A, dJ, v, dK, dL, dM, dN, dO int32
	var dP, dQ, dR, dS, dT, aC, g9, ha, a8, a9, dU, dV, dW, dX, h, dY int32
	var dZ, w, ba, hb, hc, B, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9 int32
	var ea, eb, C, O, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en int32
	var eo, ep, eq, er, es, et, bb, bc, eu, ev, ew, bd, ex, ey, ez, eA int32
	var eB, eC, be, bf, bg, bh, bi, eD, eE, eF, eG, eH, eI, eJ, eK, eL int32
	var eM, eN, eO, eP, eQ, bj, bk, bl, bm, bn, bo, eR, eS, eT, eU, eV int32
	var eW, eX, eY, P, Q, R, S, T, U, V, W, X, eZ, bp, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, ak, al, am, an, ao, ap, aq, aD int32
	var ar, as, at, au, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb int32
	var fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, x, fm, av, aE, fn, fo int32
	var aF, fp, fq, fr, aw int32
	var hd int64
	_, _ = fB, fG
	bA = 0
	fs = m.G0
	b = fs - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bA
	ft = m.G1
	hd = *(*int64)(unsafe.Add(a, uint32(ft)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hd
	if l3 == bA {
		goto y
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ax < 0 {
		goto b
	}
	if ax == 0 {
		goto y
	}
	bB = l1 + l2<<2
	switch l2 {
	case 0:
		goto aE
	case 1:
		goto aF
	default:
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = az + 84078
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = az + 125320
	fE = m.G15
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_Format(m, fF, az+124861, b)
	a = m.M
b:
	fr = m.G1
	Fn5700(m, fr+84027, 1955, fr+3818)
	a = m.M
	aw = 0
d:
	m.G0 = b + 80
	return aw
z:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aF == 0 {
		goto b
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fp {
		goto b
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fq
	if fq != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	goto b
A:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aE == 0 {
		aw = av
		goto d
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fn {
		aw = av
		goto d
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fo
	if fo != 0 {
		aw = av
		goto d
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	aw = av
	goto d
a:
	fm = m.G1
	Fn5700(m, fm+84027, x, fm+3818)
	a = m.M
	av = 0
	goto A
f:
	fK = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[209])))
	fL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(fL)+72))
	if bJ == 0 {
		goto aH
	}
	fM = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, i, bI)
	a = m.M
	c = fM
aI:
	if c != 0 {
		goto aJ
	}
	C = i
	O = 0
e:
	ec = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ec {
		goto B
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ed
	if ed != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	ee = 1956
	if O == 0 {
		x = ee
		goto a
	}
	eK = ee
	eL = O
aK:
	eM = 0
	eN = eM
	eO = eK
	eP = eL
	eQ = eM
aL:
	bj = eN
	bk = eO
	bl = eP
	bm = 0
	bn = eQ
C:
	bo = 0
	eR = bj
	eS = bo
	eT = bo
	eU = bk
	eV = bl
	eW = bm
	eX = bn
	eY = bo
aM:
	P = eR
	Q = eS
	R = 0
	S = eT
	T = eU
	U = eV
	V = eW
	W = eX
	X = eY
c:
	eZ = 0
	bp = P
	bq = Q
	br = R
	bs = S
	bt = eZ
	bu = eZ
	bv = T
	bw = U
	bx = V
	by = W
	bz = X
D:
	ak = bp
	al = bq
	am = br
	an = bs
	ao = bt
	ap = bu
	aq = bv
	aD = bw
	ar = bx
	as = by
	at = bz
	au = 0
aN:
	e0 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < e0 {
		goto E
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = e1
	if e1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
E:
	if as == 0 {
		goto g
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < e2 {
		goto g
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = e3
	if e3 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
g:
	if ak == 0 {
		goto h
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < e4 {
		goto h
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = e5
	if e5 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
h:
	if ar == 0 {
		goto i
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < e6 {
		goto i
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = e7
	if e7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
i:
	if at == 0 {
		goto j
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < e8 {
		goto j
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = e9
	if e9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
j:
	if al == 0 {
		goto k
	}
	fa = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fa {
		goto k
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fb
	if fb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
k:
	if an == 0 {
		goto l
	}
	fc = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fc {
		goto l
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fd
	if fd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
l:
	if am == 0 {
		goto m
	}
	fe = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fe {
		goto m
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ff
	if ff != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
m:
	if au == 0 {
		goto n
	}
	fg = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fg {
		goto n
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fh
	if fh != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
n:
	if ao == 0 {
		goto o
	}
	fi = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fi {
		goto o
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fj
	if fj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
o:
	if ap == 0 {
		x = aq
		goto a
	}
	fk = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fk {
		x = aq
		goto a
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fl
	if fl != 0 {
		x = aq
		goto a
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	x = aq
	goto a
aO:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto F
	}
	fH = m.G22
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_GivenExceptionMatches(m, bG, fI)
	a = m.M
	if fJ != 0 {
		goto aP
	}
	x = 1956
	goto a
p:
	bE = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[207])))
	aI = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[208])))
	fD = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, fC, aI, fD)
	a = m.M
	if Y == 0 {
		goto aO
	}
	bF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bF {
		i = Y
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bF + 1
	i = Y
	goto f
y:
	if l2 != 1 {
		goto aG
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bD {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bD + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	goto p
aE:
	fw = m.G1
	fx = Fn5903(m, l3, bB, b+64, b+60, l2, ax, fw+84078)
	a = m.M
	if fx < 0 {
		goto z
	}
	fy = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if fy != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay + 84078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ay + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ay + 125320
	fz = m.G15
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = m.Env.PyErr_Format(m, fA, ay+124861, b+32)
	a = m.M
	goto b
aF:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	bC = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bC {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bC + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG
	fu = m.G1
	fv = Fn5903(m, l3, bB, b+64, b+60, l2, ax, fu+84078)
	a = m.M
	if 0 <= fv {
		goto p
	}
	goto z
F:
	bH = Fn5703(m, aI)
	a = m.M
	if bH != 0 {
		i = bH
		goto f
	}
	x = 1956
	goto a
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
aH:
	fN = m.Env.PyObject_GetAttr(m, i, bI)
	a = m.M
	c = fN
	goto aI
G:
	eK = 1957
	eL = c
	goto aK
H:
	eJ = 0
	bj = eJ
	bk = 1958
	bl = c
	bm = d
	bn = eJ
	goto C
I:
	eI = 0
	P = eE
	Q = eF
	R = eI
	S = eI
	T = 1958
	U = c
	V = d
	W = eG
	X = eH
	goto c
q:
	eD = 0
	eR = be
	eS = eD
	eT = bf
	eU = bg
	eV = c
	eW = bh
	eX = bi
	eY = eD
	goto aM
J:
	eC = 0
	be = eC
	bf = e
	bg = 1959
	bh = d
	bi = eC
	goto q
K:
	P = ey
	Q = ez
	R = 0
	S = e
	T = 1959
	U = c
	V = d
	W = eA
	X = eB
	goto c
r:
	ex = 0
	ey = ex
	ez = y
	eA = bd
	eB = ex
	goto K
L:
	bp = eu
	bq = y
	br = ev
	bs = e
	bt = f
	bu = 0
	bv = 1959
	bw = c
	bx = d
	by = E
	bz = ew
	goto D
M:
	bc = 0
	eu = bc
	ev = bc
	ew = bc
	goto L
N:
	bj = r
	bk = 1961
	bl = c
	bm = d
	bn = aB
	goto C
O:
	bb = 0
	P = r
	Q = bb
	R = bb
	S = bb
	T = 1961
	U = c
	V = d
	W = es
	X = et
	goto c
P:
	er = 0
	ak = ej
	al = ek
	am = el
	an = em
	ao = er
	ap = er
	aq = en
	aD = c
	ar = d
	as = eo
	at = ep
	au = eq
	goto aN
Q:
	ei = 0
	ej = r
	ek = eg
	el = ei
	em = ei
	en = 1961
	eo = aB
	ep = eh
	eq = g
	goto P
R:
	eg = 0
	eh = ef
	goto Q
S:
	ef = 0
	goto R
aJ:
	bK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bK {
		goto T
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bL
	if bL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
T:
	bM = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[207])))
	aJ = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[208])))
	fP = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, fO, aJ, fP)
	a = m.M
	if Z == 0 {
		goto aS
	}
	bN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bN {
		j = Z
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bN + 1
	j = Z
U:
	fT = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[210])))
	fU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(fU)+72))
	if bR == 0 {
		goto aT
	}
	fV = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, j, bQ)
	a = m.M
	d = fV
aU:
	aK = 1957
	if d != 0 {
		goto aV
	}
	eN = j
	eO = aK
	eP = c
	eQ = 0
	goto aL
aS:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto aW
	}
	fQ = m.G22
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = m.Env.PyErr_GivenExceptionMatches(m, bO, fR)
	a = m.M
	if fS == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	bP = Fn5703(m, aJ)
	a = m.M
	if bP == 0 {
		goto G
	}
	j = bP
	goto U
aT:
	fW = m.Env.PyObject_GetAttr(m, j, bQ)
	a = m.M
	d = fW
	goto aU
aV:
	bS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bS {
		goto V
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bT
	if bT != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	bU = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[207])))
	aL = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[208])))
	fY = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, fX, aL, fY)
	a = m.M
	if aa == 0 {
		goto aX
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bV {
		k = aa
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bV + 1
	k = aa
W:
	f2 = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[211])))
	f3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(f3)+72))
	if bZ == 0 {
		goto aY
	}
	f4 = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, k, bY)
	a = m.M
	e = f4
aZ:
	if e != 0 {
		goto a0
	}
	aM = 0
	eE = aM
	eF = k
	eG = aM
	eH = aM
	goto I
aX:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto a1
	}
	fZ = m.G22
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = m.Env.PyErr_GivenExceptionMatches(m, bW, f0)
	a = m.M
	if f1 == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a1:
	bX = Fn5703(m, aL)
	a = m.M
	if bX == 0 {
		goto H
	}
	k = bX
	goto W
aY:
	f5 = m.Env.PyObject_GetAttr(m, k, bY)
	a = m.M
	e = f5
	goto aZ
a0:
	b0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b0 {
		goto X
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b1
	if b1 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
X:
	b2 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[207])))
	aN = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[208])))
	f7 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, f6, aN, f7)
	a = m.M
	if ab == 0 {
		goto a2
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b3 {
		l = ab
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = b3 + 1
	l = ab
Y:
	gb = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[212])))
	gc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if b7 == 0 {
		goto a3
	}
	gd = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, l, b6)
	a = m.M
	n = gd
a4:
	if n != 0 {
		goto a5
	}
	aA = 0
	P = aA
	Q = aA
	R = l
	S = e
	T = 1959
	U = c
	V = d
	W = aA
	X = aA
	goto c
a2:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto a6
	}
	f8 = m.G22
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = m.Env.PyErr_GivenExceptionMatches(m, b4, f9)
	a = m.M
	if ga == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	b5 = Fn5703(m, aN)
	a = m.M
	if b5 == 0 {
		goto J
	}
	l = b5
	goto Y
a3:
	ge = m.Env.PyObject_GetAttr(m, l, b6)
	a = m.M
	n = ge
	goto a4
a5:
	b8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b8 {
		goto Z
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b9
	if b9 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	gf = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gg = m.G12
	if gf == gg {
		goto a7
	}
	ac = n
	ce = b + 68
	D = 0
	cf = -2147483648
a8:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	y = Fn5687(m, ac, ce, cf)
	a = m.M
	if D == cg {
		goto s
	}
	ch = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ch {
		goto s
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ci
	if ci != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	cj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cj {
		goto aa
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ck
	if ck != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aa:
	E = 0
	if y != 0 {
		goto a9
	}
	aQ = 0
	ey = aQ
	ez = aQ
	eA = E
	eB = aQ
	goto K
a7:
	aO = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ca {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ca + 1
ba:
	cb = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cb {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cb + 1
bb:
	cc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cc {
		goto ab
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cd
	if cd != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ab:
	ac = aO
	ce = b + 64
	D = aP
	cf = 1
	goto a8
a9:
	cl = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[207])))
	aR = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[208])))
	gi = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, gh, aR, gi)
	a = m.M
	if ad == 0 {
		goto bc
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cm {
		o = ad
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cm + 1
	o = ad
ac:
	gm = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[213])))
	gn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(gn)+72))
	if cq == 0 {
		goto bd
	}
	gp = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, o, cp)
	a = m.M
	f = gp
be:
	if f != 0 {
		goto bf
	}
	cr = 0
	P = cr
	Q = y
	R = o
	S = e
	T = 1959
	U = c
	V = d
	W = E
	X = cr
	goto c
bc:
	cn = m.Env.PyErr_Occurred(m)
	a = m.M
	if cn == 0 {
		goto bg
	}
	gj = m.G22
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = m.Env.PyErr_GivenExceptionMatches(m, cn, gk)
	a = m.M
	if gl == 0 {
		bd = E
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	co = Fn5703(m, aR)
	a = m.M
	if co == 0 {
		bd = E
		goto r
	}
	o = co
	goto ac
bd:
	gq = m.Env.PyObject_GetAttr(m, o, cp)
	a = m.M
	f = gq
	goto be
bf:
	cs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cs {
		goto ad
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ct
	if ct != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ad:
	cu = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[207])))
	aS = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[214])))
	gs = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, gr, aS, gs)
	a = m.M
	if ae == 0 {
		goto bh
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cv {
		p = ae
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cv + 1
	p = ae
ae:
	gw = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[215])))
	gx = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(gx)+72))
	if cz == 0 {
		goto bi
	}
	gy = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, p, cy)
	a = m.M
	q = gy
bj:
	if q != 0 {
		goto bk
	}
	cA = 0
	eu = cA
	ev = p
	ew = cA
	goto L
bh:
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw == 0 {
		goto bl
	}
	gt = m.G22
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = m.Env.PyErr_GivenExceptionMatches(m, cw, gu)
	a = m.M
	if gv == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	cx = Fn5703(m, aS)
	a = m.M
	if cx == 0 {
		goto M
	}
	p = cx
	goto ae
bi:
	gz = m.Env.PyObject_GetAttr(m, p, cy)
	a = m.M
	q = gz
	goto bj
bk:
	cB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cB {
		goto af
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cC
	if cC != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
af:
	gA = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[216])))
	gB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(gB)+72))
	if cE == 0 {
		goto bm
	}
	gC = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, q, cD)
	a = m.M
	F = gC
bn:
	if F != 0 {
		goto bo
	}
	aT = 0
	bp = aT
	bq = y
	br = aT
	bs = e
	bt = f
	bu = q
	bv = 1959
	bw = c
	bx = d
	by = E
	bz = aT
	goto D
bm:
	gD = m.Env.PyObject_GetAttr(m, q, cD)
	a = m.M
	F = gD
	goto bn
bo:
	cF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cF {
		goto ag
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cG
	if cG != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ag:
	gE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gF = m.G12
	if gE == gF {
		goto bp
	}
	G = 0
	af = f
	cL = b + 68
	cM = -2147483647
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	aW = Fn5687(m, af, cL, cM)
	a = m.M
	if G == 0 {
		goto t
	}
	cN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cN {
		goto t
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cO
	if cO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
t:
	cP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cP {
		goto ah
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cQ
	if cQ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ah:
	cR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cR {
		goto ai
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cS
	if cS != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ai:
	aX = 0
	if aW == aX {
		bd = aX
		goto r
	}
	H = m.Env.PyList_New(m, int32(2))
	a = m.M
	if H != 0 {
		goto br
	}
	aY = 0
	ej = aY
	ek = y
	el = aY
	em = e
	en = 1959
	eo = aX
	ep = aY
	eq = aW
	goto P
bp:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cH {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cH + 1
bs:
	cI = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cI {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cI + 1
bt:
	cJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cJ {
		goto aj
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cK
	if cK != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aj:
	G = aV
	af = aU
	cL = b + 64
	cM = 2
	goto bq
br:
	cT = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(cT))) = y
	gG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gH = m.G12
	if gG == gH {
		goto bu
	}
	cY = b + 68
	I = 0
	ag = e
	cZ = -2147483647
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	r = Fn5687(m, ag, cY, cZ)
	a = m.M
	if I == 0 {
		goto u
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c0 {
		goto u
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c1
	if c1 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
u:
	c2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c2 {
		goto ak
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c3
	if c3 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ak:
	c4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c4 {
		goto al
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c5
	if c5 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
al:
	aB = 0
	if r != 0 {
		goto bw
	}
	a1 = 0
	eE = a1
	eF = a1
	eG = aB
	eH = a1
	goto I
bu:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cU {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cU + 1
bx:
	cV = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cV {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cV + 1
by:
	cW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cW {
		goto am
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cX
	if cX != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
am:
	cY = b + 64
	I = a0
	ag = aZ
	cZ = 2
	goto bv
bw:
	c6 = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[207])))
	a2 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[208])))
	gJ = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gI, a2, gJ)
	a = m.M
	if ah == 0 {
		goto bz
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c7 {
		s = ah
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = c7 + 1
	s = ah
an:
	gN = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[213])))
	gO = *(*int32)(unsafe.Add(a, uint32(s)+4))
	db = *(*int32)(unsafe.Add(a, uint32(gO)+72))
	if db == 0 {
		goto bA
	}
	gP = m.T0[db].(func(*base.Module, int32, int32) int32)(m, s, da)
	a = m.M
	g = gP
bB:
	if g == 0 {
		es = aB
		et = s
		goto O
	}
	dc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dc {
		goto ao
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dd
	if dd != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ao:
	de = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[207])))
	a3 = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[214])))
	gS = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, gR, a3, gS)
	a = m.M
	if ai == 0 {
		goto bC
	}
	df = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < df {
		t = ai
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = df + 1
	t = ai
ap:
	gW = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[215])))
	gX = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(gX)+72))
	if dj == 0 {
		goto bD
	}
	gY = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, t, di)
	a = m.M
	u = gY
bE:
	if u == 0 {
		ef = t
		goto R
	}
	dk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dk {
		goto aq
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dl
	if dl != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aq:
	g0 = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[216])))
	g1 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(g1)+72))
	if dn == 0 {
		goto bF
	}
	g2 = m.T0[dn].(func(*base.Module, int32, int32) int32)(m, u, dm)
	a = m.M
	J = g2
bG:
	if J != 0 {
		goto bH
	}
	eg = u
	eh = 0
	goto Q
bz:
	c8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c8 == 0 {
		goto bI
	}
	gK = m.G22
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_GivenExceptionMatches(m, c8, gL)
	a = m.M
	if gM == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	c9 = Fn5703(m, a2)
	a = m.M
	if c9 == 0 {
		goto N
	}
	s = c9
	goto an
bA:
	gQ = m.Env.PyObject_GetAttr(m, s, da)
	a = m.M
	g = gQ
	goto bB
bC:
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg == 0 {
		goto bJ
	}
	gT = m.G22
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = m.Env.PyErr_GivenExceptionMatches(m, dg, gU)
	a = m.M
	if gV == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bJ:
	dh = Fn5703(m, a3)
	a = m.M
	if dh == 0 {
		goto S
	}
	t = dh
	goto ap
bD:
	gZ = m.Env.PyObject_GetAttr(m, t, di)
	a = m.M
	u = gZ
	goto bE
bF:
	g3 = m.Env.PyObject_GetAttr(m, u, dm)
	a = m.M
	J = g3
	goto bG
bH:
	do = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < do {
		goto ar
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dp
	if dp != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ar:
	g4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	g5 = m.G12
	if g4 == g5 {
		goto bK
	}
	K = 0
	du = b + 68
	dv = -2147483647
	aj = g
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	L = Fn5687(m, aj, du, dv)
	a = m.M
	if K == 0 {
		goto v
	}
	dw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dw {
		goto v
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dx
	if dx != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
v:
	dy = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dy {
		goto as
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dz
	if dz != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
as:
	dA = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dA {
		goto at
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dB
	if dB != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
at:
	if L != 0 {
		goto bM
	}
	dC = 0
	es = dC
	et = dC
	goto O
bK:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dq {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = dq + 1
bN:
	dr = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dr {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dr + 1
bO:
	ds = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ds {
		goto au
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dt
	if dt != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
au:
	K = a5
	du = b + 64
	dv = 2
	aj = a4
	goto bL
bM:
	g6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g7 = m.G12
	if g6 == g7 {
		goto bP
	}
	dH = b + 68
	dI = -2147483648
	N = d
	z = 0
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	g8 = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[217])))
	if A == 0 {
		be = r
		bf = L
		bg = aK
		bh = N
		bi = z
		goto q
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dJ {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = dJ + 1
bR:
	v = m.Env.PyObject_Vectorcall(m, N, dH, dI, A)
	a = m.M
	if z == 0 {
		goto w
	}
	dK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dK {
		goto w
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dL
	if dL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	dM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dM {
		goto av
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dN
	if dN != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
av:
	dO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dO {
		goto aw
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dP
	if dP != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aw:
	dQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dQ {
		goto ax
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dR
	if dR != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ax:
	dS = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dS {
		goto ay
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dT
	if dT != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ay:
	if v != 0 {
		goto bS
	}
	aC = 0
	be = aC
	bf = aC
	bg = aK
	bh = aC
	bi = aC
	goto q
bP:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dD {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = dD + 1
bT:
	dE = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dE {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = dE + 1
bU:
	dF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dF {
		goto az
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dG
	if dG != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
az:
	dH = b + 64
	dI = 1
	N = a6
	z = a7
	goto bQ
bS:
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ha = m.G12
	if g9 == ha {
		goto bV
	}
	h = 0
	dY = b + 64 | 4
	dZ = -2147483648
	w = c
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	ba = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hc
	B = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[220])))
	if B == 0 {
		goto bX
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d0 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = d0 + 1
bY:
	d1 = m.Env.PyObject_Vectorcall(m, w, dY, dZ, B)
	a = m.M
	if h == 0 {
		goto x
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d2 {
		goto x
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d3
	if d3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	d4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d4 {
		goto aA
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d5
	if d5 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aA:
	d6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d6 {
		goto aB
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d7
	if d7 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aB:
	d8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d8 {
		goto aC
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d9
	if d9 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aC:
	if d1 != 0 {
		av = d1
		goto A
	}
	x = 1956
	goto a
bV:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dU {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = dU + 1
bZ:
	dV = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dV {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = dV + 1
b0:
	dW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dW {
		goto aD
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dX
	if dX != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aD:
	h = a9
	dY = b + 64
	dZ = 1
	w = a8
	goto bW
bX:
	if h == 0 {
		C = v
		O = w
		goto e
	}
	ea = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ea {
		C = v
		O = w
		goto e
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eb
	if eb != 0 {
		C = v
		O = w
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	C = v
	O = w
	goto e
}
func Fn6095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eS, b, bI, eT, aI, bJ, bi, bK, bj, bL, eU, eV, bk, bM, bl, bN int32
	var aJ, eW, eX, eY, eZ, e0, bO, bm, bn, bP, e1, bQ, bR, bo, aa, ab int32
	var e2, e3, e4, e5, bS, aK, f, bT, e6, e7, ar, bU, bV, e8, bW, e9 int32
	var fa, bX, fb, bY, fc, fd, l, fe, ff, bZ, fg, b0, fh, fi, j, fj int32
	var fk, fl, fm, fn, b1, b2, b3, b4, b5, b6, fo, as, b7, fp, bp, fq int32
	var at, b8, b9, fr, fs, ft, fu, fv, ca, n, fw, cb, fx, cc, fy, fz int32
	var o, fA, ac, cd, ce, fB, fC, bq, br, cf, cg, ch, ci, ad, cj, au int32
	var ck, c, cl, cm, cn, co, cp, fD, fE, cq, fF, cr, fG, fH, d, fI int32
	var cs, ct, cu, fJ, cv, fK, cw, fL, fM, ae, fN, cx, cy, fO, bs, fP int32
	var cz, fQ, cA, fR, fS, e, cB, fT, cC, cD, fU, fV, cE, cF, aL, cG int32
	var fW, cH, bt, cI, cJ, av, fX, fY, fZ, f0, cK, cL, cM, f1, f2, f3 int32
	var aM, cN, bu, cO, cP, bv, cQ, aw, ax, cR, cS, i, cT, cU, f4, bw int32
	var x, ay, cV, f5, f6, cW, cX, cY, cZ, c0, g, h, c1, f7, bx, f8 int32
	var az, c2, c3, f9, ga, gb, gc, gd, c4, p, ge, c5, gf, c6, gg, gh int32
	var k, gi, c7, c8, c9, gj, da, db, q, dc, gk, gl, gm, gn, gp, gq int32
	var by, bz, dd, de, df, dg, y, dh, u, di, gr, z, dj, A, dk, dl int32
	var dm, dn, do, dp, dq, dr, gs, ds, dt, gt, gu, du, gv, gw, gx, af int32
	var gy, gz, gA, dv, dw, dx, dy, dz, gB, gC, dA, gD, dB, gE, v, B int32
	var C, D, E, F, dC, gF, bA, gG, aA, dD, dE, gH, gI, gJ, dF, gK int32
	var dG, dH, dI, aN, dJ, dK, dL, dM, gL, dN, gM, gN, bB, r, gO, dO int32
	var gP, dP, gQ, gR, s, dQ, dR, gS, gT, bC, bD, dS, dT, dU, dV, dW int32
	var ag, dX, G, gU, H, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8 int32
	var I, t, J, K, L, N, O, P, Q, d9, ea, eb, ec, ed, ee, gV int32
	var gW, ef, eg, gX, gY, gZ, g0, eh, bE, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, ei, ej, a6, a7, a8 int32
	var a9, ba, bb, bc, R, ek, el, em, ah, S, ai, aj, en, g1, eo, g2 int32
	var g3, ep, eq, bF, bG, bH, aB, aC, aD, aE, aF, er, T, U, V, W int32
	var X, Y, Z, es, ak, al, am, an, ao, ap, aq, et, eu, ev, ew, ex int32
	var ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, w, bd, eJ, eK, be int32
	var eL, eM, aG, bf, g4, g5, g6, bg, eN, eO, bh, eP, eQ, eR, aH int32
	var g7 int64
	_, _, _, _, _ = eY, f0, f3, gZ, g6
	eS = m.G0
	b = eS - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	bI = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eT
	g7 = *(*int64)(unsafe.Add(a, uint32(bI)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g7
	if l3 == 0 {
		goto y
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aI < 0 {
		goto e
	}
	if aI == 0 {
		goto y
	}
	bJ = l1 + l2<<2
	switch l2 {
	case 0:
		goto ar
	case 1:
		goto z
	case 2:
		goto as
	default:
	}
at:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ + 80839
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJ + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aJ + 27635
	eW = m.G15
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_Format(m, eX, aJ+124861, b+48)
	a = m.M
f:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bh == 0 {
		goto l
	}
	eP = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < eP {
		goto l
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = eQ
	if eQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
l:
	eR = m.G1
	Fn5700(m, eR+80788, 2087, eR+3818)
	a = m.M
	aH = 0
g:
	m.G0 = b + 144
	return aH
e:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bg == 0 {
		goto f
	}
	eN = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eN {
		goto f
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = eO
	if eO != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	bf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bf + 80839
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bf + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bf + 27635
	g4 = m.G15
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = m.Env.PyErr_Format(m, g5, bf+124861, b+80)
	a = m.M
	goto e
au:
	aG = aa + 2
	goto c
av:
	aG = aa + 3
	goto c
h:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	f = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bT {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bT + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aK
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	ar = m.Env.PyObject_VectorcallMethod(m, e7, b+112, int32(-2147483646), int32(0))
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bU {
		goto A
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bV
	if bV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	if ar == 0 {
		goto ax
	}
	e8 = m.G5
	bW = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < bW {
		goto ay
	}
	e9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e9))) = bW + 1
ay:
	fa = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[224])))
	fb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(fb)+72))
	if bY == 0 {
		goto az
	}
	fc = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, f, bX)
	a = m.M
	l = fc
aA:
	fe = m.G5
	if l != 0 {
		goto aB
	}
	bF = fe
	bG = 2095
B:
	bH = 0
	aB = bF
	aC = bG
	aD = bH
	aE = bH
	aF = bH
i:
	er = 0
	T = aB
	U = aC
	V = aD
	W = aE
	X = er
	Y = er
	Z = aF
a:
	es = m.G1
	Fn5700(m, es+80788, U, es+3818)
	a = m.M
	ak = T
	al = V
	am = 0
	an = W
	ao = X
	ap = Y
	aq = Z
C:
	et = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < et {
		goto D
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eu
	if eu != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
D:
	if ak == 0 {
		goto m
	}
	ev = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ev {
		goto m
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ew
	if ew != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
m:
	if l == 0 {
		goto n
	}
	ex = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ex {
		goto n
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ey
	if ey != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if al == 0 {
		goto o
	}
	ez = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ez {
		goto o
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eA
	if eA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
o:
	if an == 0 {
		goto p
	}
	eB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eB {
		goto p
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eC
	if eC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
p:
	if aq == 0 {
		goto q
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eD {
		goto q
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eE
	if eE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
q:
	if ap == 0 {
		goto r
	}
	eF = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eF {
		goto r
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eG
	if eG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
r:
	if ao == 0 {
		w = am
		goto j
	}
	eH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eH {
		w = am
		goto j
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eI
	if eI != 0 {
		w = am
		goto j
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	w = am
j:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bd == 0 {
		goto s
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eJ {
		goto s
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = eK
	if eK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
s:
	be = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if be == 0 {
		aH = w
		goto g
	}
	eL = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < eL {
		aH = w
		goto g
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = eM
	if eM != 0 {
		aH = w
		goto g
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	aH = w
	goto g
E:
	bO = (2 - l2) & 3
	if bO == 0 {
		bo = l2
		goto aC
	}
	bm = l2
	bn = b + 104 + l2<<2
	bP = bO
aD:
	e1 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if e1 == 0 {
		aG = bm
		goto c
	}
	bQ = bm + 1
	bR = bP + -1
	if bR != 0 {
		bm = bQ
		bn = bn + 4
		bP = bR
		goto aD
	}
	bo = bQ
aC:
	if uint32(l2+1) < 3 {
		goto h
	}
	aa = bo
	ab = b + 104 + bo<<2
aE:
	e2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if e2 == 0 {
		aG = aa
		goto c
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if e3 != 0 {
		goto aF
	}
	aG = aa + 1
	goto c
ar:
	eZ = m.G1
	e0 = Fn5903(m, l3, bJ, b+112, b+104, l2, aI, eZ+80839)
	a = m.M
	if e0 < 0 {
		goto e
	}
	goto E
y:
	if l2 != 2 {
		goto at
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bM {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = bM + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bN {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = bN + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bl
	goto h
z:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	bL = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bL {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = bL + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bj
	eU = m.G1
	eV = Fn5903(m, l3, bJ, b+112, b+104, l2, aI, eU+80839)
	a = m.M
	if eV < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto E
as:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < bK {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = bK + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bi
	goto z
aF:
	e4 = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if e4 == 0 {
		goto au
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	if e5 == 0 {
		goto av
	}
	bS = aa + 4
	if bS != 2 {
		aa = bS
		ab = ab + 16
		goto aE
	}
	goto h
F:
	bF = eq
	bG = 2097
	goto B
d:
	en = *(*int32)(unsafe.Add(a, uint32(S)))
	g1 = m.G5
	if 1073741823 < en {
		ep = g1
		goto G
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eo
	g2 = m.G5
	if eo != 0 {
		ep = g2
		goto G
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	g3 = m.G5
	aB = g3
	aC = ah
	aD = ai
	aE = aj
	aF = 0
	goto i
H:
	b5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b5 {
		goto I
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b6
	if b6 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	fo = m.G5
	if b4 != 0 {
		goto aK
	}
	as = 0
	v = fo
	B = as
	C = as
	D = as
	E = as
	F = as
J:
	dC = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[207])))
	bA = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[208])))
	gG = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, gF, bA, gG)
	a = m.M
	if aA == 0 {
		goto aL
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dD {
		r = aA
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dD + 1
	r = aA
K:
	gO = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[225])))
	gP = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(gP)+72))
	if dP == 0 {
		goto aM
	}
	gQ = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, r, dO)
	a = m.M
	s = gQ
aN:
	if s != 0 {
		goto aO
	}
	I = v
	t = r
	J = 0
	K = B
	L = C
	N = D
	O = E
	P = 2106
	Q = F
b:
	d9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d9 {
		goto L
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ea
	if ea != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	aO = I
	aP = J
	aQ = K
	aR = L
	aS = N
	aT = O
	aU = Q
	aV = P
	aW = 0
M:
	if aP == 0 {
		a6 = aO
		a7 = aQ
		a8 = aR
		a9 = aS
		ba = aT
		bb = aU
		bc = aV
		R = aW
		goto t
	}
	aX = aO
	aY = aP
	aZ = aQ
	a0 = aR
	a1 = aS
	a2 = aT
	a3 = aU
	a4 = aV
	a5 = aW
aP:
	ei = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ei {
		a6 = aX
		a7 = aZ
		a8 = a0
		a9 = a1
		ba = a2
		bb = a3
		bc = a4
		R = a5
		goto t
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ej
	if ej != 0 {
		a6 = aX
		a7 = aZ
		a8 = a0
		a9 = a1
		ba = a2
		bb = a3
		bc = a4
		R = a5
		goto t
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	a6 = aX
	a7 = aZ
	a8 = a0
	a9 = a1
	ba = a2
	bb = a3
	bc = a4
	R = a5
t:
	if R == 0 {
		goto u
	}
	ek = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ek {
		goto u
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = el
	if el != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
u:
	em = m.G1
	Fn5700(m, em+80788, bc, em+3818)
	a = m.M
	ak = a6
	al = a7
	am = 0
	an = a8
	ao = a9
	ap = ba
	aq = bb
	goto C
ax:
	b3 = m.G1
	Fn5700(m, b3+80788, 2092, b3+3818)
	a = m.M
	w = 0
	goto j
az:
	fd = m.Env.PyObject_GetAttr(m, f, bX)
	a = m.M
	l = fd
	goto aA
aB:
	ff = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[226])))
	fg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(fg)+72))
	if b0 == 0 {
		goto aQ
	}
	fh = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, l, bZ)
	a = m.M
	j = fh
aR:
	fj = m.G5
	if j != 0 {
		goto aS
	}
	bF = fj
	bG = 2096
	goto B
aQ:
	fi = m.Env.PyObject_GetAttr(m, l, bZ)
	a = m.M
	j = fi
	goto aR
aS:
	fk = m.G18
	if j == fk {
		goto N
	}
	fl = m.G17
	if j == fl {
		goto N
	}
	fm = m.G5
	if j != fm {
		goto aT
	}
N:
	fn = m.G18
	b4 = base.B2i32(j == fn)
	goto H
aT:
	b1 = 0
	b2 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if b1 <= b2 {
		b4 = b2
		goto H
	}
	ah = 2096
	S = j
	ai = b1
	aj = 0
	goto d
O:
	ed = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ed {
		goto P
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ee
	if ee != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	gV = m.G5
	gW = Fn5919(m)
	a = m.M
	if gW != 0 {
		eh = gV
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ec
	ef = m.G1
	if x != 0 {
		goto aV
	}
	eg = 27635
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ef + eg
	gX = m.G9
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_Format(m, gY, ef+53039, b+32)
	a = m.M
	g0 = m.G5
	eh = g0
aU:
	bE = 0
	aO = eh
	aP = x
	aQ = c
	aR = d
	aS = bE
	aT = bE
	aU = 0
	aV = 2100
	aW = bE
	goto M
Q:
	T = eb
	U = 2101
	V = c
	W = d
	X = cB
	Y = g
	Z = h
	goto a
aX:
	I = gK
	t = y
	J = q
	K = c
	L = d
	N = 0
	O = g
	P = dG
	Q = h
	goto b
R:
	dM = *(*int32)(unsafe.Add(a, uint32(aN)))
	gL = m.G5
	if 1073741823 < dM {
		bB = gL
		goto S
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dN
	gM = m.G5
	if dN != 0 {
		bB = gM
		goto S
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	gN = m.G5
	bB = gN
S:
	I = bB
	t = dH
	J = dI
	K = c
	L = d
	N = 0
	O = dL
	P = dJ
	Q = dK
	goto b
aY:
	gK = m.G5
	dG = 2101
	if u == 0 {
		goto aX
	}
	dH = y
	dI = q
	aN = u
	dJ = dG
	dK = h
	dL = g
	goto R
aK:
	b7 = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[207])))
	bp = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[227])))
	fq = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, fp, bp, fq)
	a = m.M
	if at == 0 {
		goto aZ
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < b8 {
		n = at
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = b8 + 1
	n = at
T:
	fw = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[228])))
	fx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(fx)+72))
	if cc == 0 {
		goto a0
	}
	fy = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, n, cb)
	a = m.M
	o = fy
a1:
	fA = m.G5
	if o != 0 {
		goto a2
	}
	ac = 0
	I = fA
	t = n
	J = ac
	K = ac
	L = ac
	N = ac
	O = ac
	P = 2097
	Q = ac
	goto b
aZ:
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 == 0 {
		goto a3
	}
	fr = m.G22
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = m.G5
	fu = m.Env.PyErr_GivenExceptionMatches(m, b9, fs)
	a = m.M
	if fu == 0 {
		eq = ft
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	fv = m.G5
	ca = Fn5703(m, bp)
	a = m.M
	if ca == 0 {
		eq = fv
		goto F
	}
	n = ca
	goto T
a0:
	fz = m.Env.PyObject_GetAttr(m, n, cb)
	a = m.M
	o = fz
	goto a1
a2:
	cd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cd {
		goto U
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ce
	if ce != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
U:
	fB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fC = m.G12
	if fB == fC {
		goto a4
	}
	ad = 0
	cj = b + 116
	au = o
	ck = -2147483647
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ad
	c = Fn5687(m, au, cj, ck)
	a = m.M
	if ad == 0 {
		goto v
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cl {
		goto v
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cm
	if cm != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
v:
	cn = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cn {
		goto V
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = co
	if co != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
V:
	cp = 0
	fD = m.G5
	if c != 0 {
		goto a6
	}
	cs = fD
	ct = 2097
	cu = 0
a7:
	aB = cs
	aC = ct
	aD = cu
	aE = 0
	aF = cp
	goto i
a4:
	bq = *(*int32)(unsafe.Add(a, uint32(o)+8))
	br = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cf {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cf + 1
a8:
	cg = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cg {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cg + 1
a9:
	ch = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ch {
		goto W
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ci
	if ci != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	ad = br
	cj = b + 112
	au = bq
	ck = 2
	goto a5
ba:
	fJ = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[229])))
	fK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(fK)+72))
	if cw == 0 {
		goto bb
	}
	fL = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, c, cv)
	a = m.M
	ae = fL
bc:
	fN = m.G5
	if ae != 0 {
		goto bd
	}
	aB = fN
	aC = 2099
	aD = c
	aE = d
	aF = cp
	goto i
a6:
	fE = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[230])))
	fF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(fF)+72))
	if cr == 0 {
		goto be
	}
	fG = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, c, cq)
	a = m.M
	d = fG
bf:
	fI = m.G5
	if d != 0 {
		goto ba
	}
	cs = fI
	ct = 2098
	cu = c
	goto a7
be:
	fH = m.Env.PyObject_GetAttr(m, c, cq)
	a = m.M
	d = fH
	goto bf
bb:
	fM = m.Env.PyObject_GetAttr(m, c, cv)
	a = m.M
	ae = fM
	goto bc
bd:
	cx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cx {
		goto X
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cy
	if cy != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
X:
	fO = m.G5
	if d == ae {
		bs = 0
		v = fO
		B = c
		C = d
		D = bs
		E = bs
		F = bs
		goto J
	}
	fP = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[231])))
	fQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(fQ)+72))
	if cA == 0 {
		goto bg
	}
	fR = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, f, cz)
	a = m.M
	e = fR
bh:
	cB = 0
	fT = m.G5
	if e != 0 {
		goto bi
	}
	cC = 0
	T = fT
	U = 2100
	V = c
	W = d
	X = cB
	Y = cC
	Z = cC
	goto a
bg:
	fS = m.Env.PyObject_GetAttr(m, f, cz)
	a = m.M
	e = fS
	goto bh
bi:
	cD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fU = m.G13
	if cD == fU {
		goto bj
	}
	fV = m.G14
	if cD != fV {
		goto bk
	}
	cE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cE != 2 {
		av = cE
		goto Y
	}
	cF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cG {
		cH = cF
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cG + 1
	fW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cH = fW
bl:
	bt = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(bt)))
	if cI <= 1073741823 {
		cP = cI
		bv = bt
		cQ = aL
		goto Z
	}
	aw = bt
	ax = aL
aa:
	cR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cR {
		g = aw
		h = ax
		goto k
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cS
	if cS == 0 {
		cY = e
		cZ = aw
		c0 = ax
		goto ab
	}
	g = aw
	h = ax
k:
	c1 = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[207])))
	bx = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[227])))
	f8 = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, f7, bx, f8)
	a = m.M
	if az == 0 {
		goto bm
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c2 {
		p = az
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = c2 + 1
	p = az
ac:
	ge = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[232])))
	gf = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(gf)+72))
	if c6 == 0 {
		goto bn
	}
	gg = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, p, c5)
	a = m.M
	k = gg
bo:
	gi = m.G5
	if k != 0 {
		goto bp
	}
	c7 = 0
	aX = gi
	aY = p
	aZ = c
	a0 = d
	a1 = c7
	a2 = g
	a3 = h
	a4 = 2101
	a5 = c7
	goto aP
ab:
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
	g = cZ
	h = c0
	goto k
bk:
	i = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if i != 0 {
		goto bq
	}
	ah = 2100
	S = e
	ai = c
	aj = d
	goto d
Z:
	*(*int32)(unsafe.Add(a, uint32(bv))) = cP + 1
	aw = bv
	ax = cQ
	goto aa
br:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cN {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cN + 1
bs:
	bu = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cO = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741824 <= cO {
		aw = bu
		ax = aM
		goto aa
	}
	cP = cO
	bv = bu
	cQ = aM
	goto Z
Y:
	if av < 3 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fX = m.G1
	fY = m.G9
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = m.Env.PyErr_Format(m, fZ, fX+124945, b)
	a = m.M
	ah = 2100
	S = e
	ai = c
	aj = d
	goto d
bj:
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cJ == 2 {
		goto br
	}
	av = cJ
	goto Y
bt:
	cK = 2100
	if av < 0 {
		ah = cK
		S = e
		ai = c
		aj = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = av
	cL = m.G1
	if av == 1 {
		goto bu
	}
	cM = 27635
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cL + cM
	f1 = m.G9
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = m.Env.PyErr_Format(m, f2, cL+53039, b+16)
	a = m.M
	ah = cK
	S = e
	ai = c
	aj = d
	goto d
bu:
	cM = 125320
	goto bv
bq:
	cT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cT {
		goto ad
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cU
	if cU != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ad:
	f4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(f4)+112))
	x = m.T0[bw].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if x == 0 {
		ec = 0
		goto O
	}
	ay = m.T0[bw].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if ay == 0 {
		ec = 1
		goto O
	}
	cV = 0
	f5 = m.T0[bw].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	f6 = Fn5922(m, f5, 2)
	a = m.M
	if !(cV <= f6) {
		dH = i
		dI = x
		aN = ay
		dJ = 2100
		dK = 0
		dL = cV
		goto R
	}
	cW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cW {
		g = ay
		h = x
		goto k
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cX
	if cX != 0 {
		g = ay
		h = x
		goto k
	}
	cY = i
	cZ = ay
	c0 = x
	goto ab
bm:
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 == 0 {
		goto bw
	}
	f9 = m.G22
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.G5
	gc = m.Env.PyErr_GivenExceptionMatches(m, c3, ga)
	a = m.M
	if gc == 0 {
		eb = gb
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	gd = m.G5
	c4 = Fn5703(m, bx)
	a = m.M
	if c4 == 0 {
		eb = gd
		goto Q
	}
	p = c4
	goto ac
bn:
	gh = m.Env.PyObject_GetAttr(m, p, c5)
	a = m.M
	k = gh
	goto bo
bp:
	c8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c8 {
		goto ae
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c9
	if c9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ae:
	gj = m.G5
	da = 2102
	db = 0
	q = m.Env.PySet_New(m, db)
	a = m.M
	if q == 0 {
		I = gj
		t = k
		J = 0
		K = c
		L = d
		N = db
		O = g
		P = da
		Q = h
		goto b
	}
	dc = 0
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[233])))
	gm = m.Env.PySet_Add(m, q, gl)
	a = m.M
	gn = m.G5
	if gm < dc {
		I = gn
		t = k
		J = q
		K = c
		L = d
		N = dc
		O = g
		P = da
		Q = h
		goto b
	}
	gp = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gq = m.G12
	if gp == gq {
		goto bx
	}
	y = k
	dh = b + 112 | 4
	u = 0
	di = -2147483647
by:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	gr = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[234])))
	if z == 0 {
		goto aY
	}
	dj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dj {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = dj + 1
bz:
	A = m.Env.PyObject_Vectorcall(m, y, dh, di, z)
	a = m.M
	if u == 0 {
		goto w
	}
	dk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dk {
		goto w
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dl
	if dl != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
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
	do = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < do {
		goto ag
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dp
	if dp != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ag:
	dq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dq {
		goto ah
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dr
	if dr != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ah:
	gs = m.G5
	if A != 0 {
		goto bA
	}
	T = gs
	U = 2101
	V = c
	W = d
	X = 0
	Y = g
	Z = h
	goto a
bx:
	by = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dd {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = dd + 1
bB:
	de = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < de {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = de + 1
bC:
	df = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < df {
		goto ai
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dg
	if dg != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ai:
	y = by
	dh = b + 112
	u = bz
	di = 2
	goto by
bA:
	ds = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ds {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ds + 1
bD:
	dt = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gt = m.G16
	gu = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[233])))
	if dt == gt {
		goto bE
	}
	gv = m.G35
	if dt != gv {
		goto bF
	}
bE:
	gw = Fn5686(m, A, du)
	a = m.M
	af = gw
bG:
	gy = m.G5
	if af != 0 {
		goto bH
	}
	I = gy
	t = f
	J = 0
	K = c
	L = d
	N = A
	O = g
	P = 2104
	Q = h
	goto b
bF:
	gx = m.Env.PyObject_GetItem(m, A, du)
	a = m.M
	af = gx
	goto bG
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	dv = m.Env.PyObject_VectorcallMethod(m, gA, b+112, int32(-2147483646), int32(0))
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dw {
		goto aj
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dx
	if dx != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aj:
	dy = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dy {
		goto ak
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dz
	if dz != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ak:
	gB = m.G5
	if dv == 0 {
		T = gB
		U = 2104
		V = c
		W = d
		X = A
		Y = g
		Z = h
		goto a
	}
	gC = m.G5
	dA = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < dA {
		goto al
	}
	gD = m.G5
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = dB
	if dB != 0 {
		goto al
	}
	gE = m.G5
	m.Env.X_Py_Dealloc(m, gE)
	a = m.M
al:
	v = dv
	B = c
	C = d
	D = A
	E = g
	F = h
	goto J
aL:
	dE = m.Env.PyErr_Occurred(m)
	a = m.M
	if dE == 0 {
		goto am
	}
	gH = m.G22
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = m.Env.PyErr_GivenExceptionMatches(m, dE, gI)
	a = m.M
	if gJ != 0 {
		goto bI
	}
	T = v
	U = 2106
	V = B
	W = C
	X = D
	Y = E
	Z = F
	goto a
am:
	dF = Fn5703(m, bA)
	a = m.M
	if dF != 0 {
		r = dF
		goto K
	}
	T = v
	U = 2106
	V = B
	W = C
	X = D
	Y = E
	Z = F
	goto a
bI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
aM:
	gR = m.Env.PyObject_GetAttr(m, r, dO)
	a = m.M
	s = gR
	goto aN
aO:
	dQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dQ {
		goto an
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dR
	if dR != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
an:
	gS = *(*int32)(unsafe.Add(a, uint32(s)+4))
	gT = m.G12
	if gS == gT {
		goto bJ
	}
	dW = b + 112 | 4
	ag = s
	dX = -2147483646
	G = 0
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	gU = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[236])))
	if H == 0 {
		d7 = ag
		d8 = G
		goto bL
	}
	dY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dY {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dY + 1
bM:
	dZ = m.Env.PyObject_Vectorcall(m, ag, dW, dX, H)
	a = m.M
	if G == 0 {
		goto x
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d0 {
		goto x
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d1
	if d1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
x:
	d2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d2 {
		goto ao
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = d3
	if d3 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ao:
	d4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < d4 {
		goto ap
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = d5
	if d5 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ap:
	if dZ != 0 {
		ak = v
		al = B
		am = dZ
		an = C
		ao = D
		ap = E
		aq = F
		goto C
	}
	d6 = 0
	d7 = d6
	d8 = d6
bL:
	aO = v
	aP = d7
	aQ = B
	aR = C
	aS = D
	aT = E
	aU = F
	aV = 2106
	aW = d8
	goto M
bJ:
	bC = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dS {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dS + 1
bN:
	dT = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < dT {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = dT + 1
bO:
	dU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dU {
		goto aq
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dV
	if dV != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aq:
	dW = b + 112
	ag = bC
	dX = 3
	G = bD
	goto bK
aV:
	eg = 125320
	goto aW
G:
	aB = ep
	aC = ah
	aD = ai
	aE = aj
	aF = 0
	goto i
}
func Fn6506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fq, b, cl, fr, bt, bu, cm, bv, cn, fs, ft, co, fu, cp, fv, cq int32
	var bw, fw, a2, fx, fy, fz, a3, cr, cs, a4, ct, bx, by, cu, fA, cv int32
	var fB, cw, g, cx, a5, bz, cy, fC, cz, cA, ar, fD, D, fE, cB, cC int32
	var cD, fF, fG, fH, a6, cE, cF, cG, fI, cH, cI, cJ, cK, cL, o, cM int32
	var bA, cN, bB, fJ, cO, fK, bC, cP, fL, fM, cQ, fN, fO, bD, a7, cR int32
	var h, fP, cS, bE, fQ, cT, fR, fS, e, bF, fT, cU, cV, fU, fV, fW int32
	var fX, fY, fZ, f0, f1, f2, f3, f4, a8, bG, f5, bH, a9, cW, i, bI int32
	var f6, cX, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, ba, as, j int32
	var gi, cY, bJ, gj, cZ, gk, gl, f, c0, bK, c1, c2, c3, c4, c5, bL int32
	var bM, gm, c6, c7, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, bb int32
	var gz, bc, bN, c8, p, bd, gA, gB, gC, gD, c9, be, gE, gF, gG, da int32
	var bO, bP, bQ, db, d, bR, dc, dd, de, df, dg, dh, q, di, dj, dk int32
	var gH, gI, gJ, dl, dm, dn, gK, gL, gM, at, gN, gO, gP, gQ, c, au int32
	var do, gR, bS, gS, av, dp, dq, gT, gU, gV, dr, k, ds, bT, aw, gW int32
	var gX, gY, gZ, E, F, bU, bV, bW, bX, bY, bZ, dt, du, dv, g0, g1 int32
	var b0, b1, dw, dx, dy, dz, r, G, dA, dB, dC, g2, s, dD, t, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, b2, dM, dN, dO, g3, dP, b3, g4, dQ int32
	var g5, g6, dR, dS, dT, dU, dV, g7, b4, g8, ax, dW, dX, g9, ha, hb int32
	var dY, l, dZ, b5, ay, hc, hd, he, hf, H, d0, I, d1, d2, hg, hh int32
	var b6, b7, d3, d4, d5, d6, u, J, d7, d8, b8, hi, hj, v, d9, w int32
	var ea, eb, ec, ed, ee, ef, eg, eh, b9, ei, ej, ek, hk, el, ca, hl int32
	var em, hm, hn, en, eo, ep, eq, er, ho, cb, hp, az, es, et, hq, hr int32
	var hs, eu, n, ev, aA, ht, hu, hv, hw, K, L, ew, ex, hx, hy, cc int32
	var cd, ey, ez, eA, eB, eC, x, N, eD, ce, hz, hA, y, eE, z, eF int32
	var eG, eH, eI, eJ, eK, eL, eM, cf, eN, eO, eP, bf, bg, bh, bi, bj int32
	var cg, O, P, Q, R, S, T, U, V, eQ, eR, aB, aC, aD, aE, aF int32
	var aG, aH, W, X, Y, Z, aa, ab, ac, eS, eT, aI, aJ, aK, aL, aM int32
	var aN, hB, eU, ch, hC, eV, hD, hE, eW, eX, eY, eZ, e0, e1, e2, e3 int32
	var ad, ae, af, ag, ah, ai, e4, e5, aO, aP, aQ, aR, aS, aj, ak, al int32
	var am, an, e6, e7, aT, aU, aV, aW, bk, bl, bm, bn, e8, e9, bo, aX int32
	var aY, fa, fb, A, B, fc, ao, ap, aq, fd, fe, bp, C, ff, fg, ci int32
	var cj, ck, fh, aZ, bq, a0, fi, fj, fk, fl, br, fm, fn, bs, fo, fp int32
	var a1 int32
	var hF int64
	_, _, _, _ = fz, fD, fE, fH
	fq = m.G0
	b = fq - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	cl = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fr
	hF = *(*int64)(unsafe.Add(a, uint32(cl)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hF
	if l3 == 0 {
		goto D
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bt < 0 {
		goto f
	}
	if bt == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 21447
	fE = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ax
	}
	cB = D + 6745
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cB
	if l2 < 1 {
		goto az
	}
	cC = 2
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cC
	if l2 < 1 {
		goto aB
	}
	cD = D + 27635
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cD
	fF = m.G15
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_Format(m, fG, D+124861, b)
	a = m.M
b:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a6 == 0 {
		goto g
	}
	cE = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cE {
		goto g
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = cF
	if cF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
g:
	cG = m.G1
	Fn6399(m, cG+21414, 160, cG+2793)
	a = m.M
	a1 = 0
c:
	m.G0 = b + 128
	return a1
G:
	if aZ == 0 {
		goto h
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fi {
		goto h
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fj
	if fj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
h:
	fk = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fk {
		goto H
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fl
	if fl != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
H:
	br = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if br == 0 {
		goto i
	}
	fm = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fm {
		goto i
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fn
	if fn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
i:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bs == 0 {
		a1 = a0
		goto c
	}
	fo = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fo {
		a1 = a0
		goto c
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fp
	if fp != 0 {
		a1 = a0
		goto c
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	a1 = a0
	goto c
j:
	fh = m.G1
	Fn6399(m, fh+21414, ci, fh+2793)
	a = m.M
	aZ = cj
	bq = ck
	a0 = 0
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bz
	cM = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cM {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cM + 1
aD:
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bA {
		bB = bA
		goto aE
	}
	cN = bA + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cN
	bB = cN
aE:
	fJ = m.G5
	if g == fJ {
		goto aF
	}
	if bB <= 1073741823 {
		goto aG
	}
	h = g
k:
	fP = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[242])))
	bE = *(*int32)(unsafe.Add(a, uint32(o)+8))
	fQ = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(fQ)+72))
	if cT == 0 {
		goto aH
	}
	fR = m.T0[cT].(func(*base.Module, int32, int32) int32)(m, bE, cS)
	a = m.M
	e = fR
aI:
	if e != 0 {
		goto aJ
	}
	ci = 170
	cj = h
	ck = o
	goto j
J:
	fI = *(*int32)(unsafe.Add(a, uint32(a5)+152))
	cH = m.T0[fI].(func(*base.Module, int32, int32) int32)(m, a5, 0)
	a = m.M
	if cH != 0 {
		o = cH
		goto I
	}
	cI = 160
	cJ = m.G5
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < cK {
		ci = cI
		cj = g
		ck = cJ
		goto j
	}
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(cL))) = cK + 1
	ci = cI
	cj = g
	ck = cL
	goto j
d:
	cx = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[239])))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[240])))
	if cy < 1 {
		goto J
	}
	fC = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	if fC != 12 {
		goto J
	}
	cz = m.G1
	cA = cy + -1
	*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[240]))) = cA
	ar = *(*int32)(unsafe.Add(a, uint32(cz+1009796+cA<<2)+1124))
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ar))) = 0
	fD = m.Env.PyObject_Init(m, ar, a5)
	a = m.M
	m.Env.PyObject_GC_Track(m, ar)
	a = m.M
	o = ar
	goto I
D:
	switch l2 + -1 {
	case 0:
		bx = 0
		goto K
	case 1:
		goto aK
	default:
		goto aw
	}
f:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a3 == 0 {
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cr {
		goto b
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = cs
	if cs != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	goto b
E:
	fs = m.G1
	ft = Fn6483(m, l3, l1+l2<<2, b+96, b+56, l2, bt, fs+21447)
	a = m.M
	if ft < 0 {
		goto f
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if co != 0 {
		bw = co
		goto aL
	}
	fu = m.G5
	cp = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < cp {
		goto aM
	}
	fv = m.G5
	*(*int32)(unsafe.Add(a, uint32(fv))) = cp + 1
aM:
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cq
	bw = cq
aL:
	if l2 != 0 {
		g = bw
		goto d
	}
	fw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if fw != 0 {
		g = bw
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	a2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a2 + 21447
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a2 + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a2 + 125320
	fx = m.G15
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = m.Env.PyErr_Format(m, fy, a2+124861, b+32)
	a = m.M
	goto f
F:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	cn = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cn {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cn + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bv
	goto E
av:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cm {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cm + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bu
	goto F
K:
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	cu = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cu {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cu + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = by
	if bx != 0 {
		g = bx
		goto d
	}
	fA = m.G5
	cv = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < cv {
		goto aQ
	}
	fB = m.G5
	*(*int32)(unsafe.Add(a, uint32(fB))) = cv + 1
aQ:
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cw
	g = cw
	goto d
aK:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ct {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = ct + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a4
	bx = a4
	goto K
ax:
	cB = D + 7219
	goto ay
az:
	cC = 1
	goto aA
aB:
	cD = D + 125320
	goto aC
L:
	if 1073741823 < bD {
		h = a7
		goto k
	}
	cR = bD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cR
	if cR != 0 {
		h = a7
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = a7
	goto k
aF:
	fK = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[241])))
	cP = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cP {
		cQ = bC
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cP + 1
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[241])))
	cQ = fM
aS:
	fN = m.G5
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	bD = fO
	a7 = cQ
	goto L
aG:
	cO = bB + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cO
	bD = cO
	a7 = g
	goto L
aH:
	fS = m.Env.PyObject_GetAttr(m, bE, cS)
	a = m.M
	e = fS
	goto aI
aJ:
	bF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fT = m.G27
	if bF != fT {
		goto aT
	}
	cU = *(*int32)(unsafe.Add(a, uint32(e)))
	if cU <= 1073741823 {
		goto aU
	}
	i = e
l:
	bI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f6 = m.G27
	if bI != f6 {
		goto aV
	}
	cX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cX {
		j = h
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cX + 1
	j = h
M:
	gi = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[242])))
	bJ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	gj = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(gj)+72))
	if cZ == 0 {
		goto aW
	}
	gk = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, bJ, cY)
	a = m.M
	f = gk
aX:
	c0 = 171
	bK = 0
	if f != 0 {
		goto aY
	}
	c1 = j
	c2 = i
	c3 = c0
	c4 = 0
	c5 = bK
aZ:
	bL = 0
	O = bL
	P = bL
	Q = c1
	R = c2
	S = bL
	T = c3
	U = c4
	V = c5
m:
	eQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eQ {
		aB = O
		aC = P
		aD = R
		aE = S
		aF = T
		aG = U
		aH = V
		goto n
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eR
	if eR != 0 {
		aB = O
		aC = P
		aD = R
		aE = S
		aF = T
		aG = U
		aH = V
		goto n
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	aB = O
	aC = P
	aD = R
	aE = S
	aF = T
	aG = U
	aH = V
n:
	if aD == 0 {
		aI = aB
		aJ = aC
		aK = aE
		aL = aF
		aM = aG
		aN = aH
		goto o
	}
	W = aB
	X = aC
	Y = aD
	Z = aE
	aa = aF
	ab = aG
	ac = aH
p:
	eS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eS {
		aI = W
		aJ = X
		aK = Z
		aL = aa
		aM = ab
		aN = ac
		goto o
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eT
	if eT != 0 {
		aI = W
		aJ = X
		aK = Z
		aL = aa
		aM = ab
		aN = ac
		goto o
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	aI = W
	aJ = X
	aK = Z
	aL = aa
	aM = ab
	aN = ac
o:
	if aJ == 0 {
		aO = aI
		aP = aK
		aQ = aL
		aR = aM
		aS = aN
		goto q
	}
	ad = aI
	ae = aJ
	af = aK
	ag = aL
	ah = aM
	ai = aN
r:
	e4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < e4 {
		aO = ad
		aP = af
		aQ = ag
		aR = ah
		aS = ai
		goto q
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = e5
	if e5 != 0 {
		aO = ad
		aP = af
		aQ = ag
		aR = ah
		aS = ai
		goto q
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	aO = ad
	aP = af
	aQ = ag
	aR = ah
	aS = ai
q:
	if aO == 0 {
		aT = aP
		aU = aQ
		aV = aR
		aW = aS
		goto s
	}
	aj = aO
	ak = aP
	al = aQ
	am = aR
	an = aS
t:
	e6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < e6 {
		aT = ak
		aU = al
		aV = am
		aW = an
		goto s
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = e7
	if e7 != 0 {
		aT = ak
		aU = al
		aV = am
		aW = an
		goto s
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	aT = ak
	aU = al
	aV = am
	aW = an
s:
	if aT == 0 {
		bo = aU
		aX = aV
		aY = aW
		goto u
	}
	bk = aT
	bl = aU
	bm = aV
	bn = aW
a0:
	e8 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < e8 {
		bo = bl
		aX = bm
		aY = bn
		goto u
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = e9
	if e9 != 0 {
		bo = bl
		aX = bm
		aY = bn
		goto u
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	bo = bl
	aX = bm
	aY = bn
u:
	fa = m.G1
	Fn6399(m, fa+21414, bo, fa+2793)
	a = m.M
	fb = 0
	if aX != 0 {
		ao = fb
		ap = aX
		aq = aY
		goto e
	}
	bp = fb
	C = aY
v:
	if C == 0 {
		goto w
	}
	ff = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ff {
		goto w
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fg
	if fg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	aZ = h
	bq = o
	a0 = bp
	goto G
e:
	fd = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fd {
		bp = ao
		C = aq
		goto v
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fe
	if fe != 0 {
		bp = ao
		C = aq
		goto v
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	bp = ao
	C = aq
	goto v
a:
	fc = m.G1
	Fn6399(m, fc+21414, A, fc+2793)
	a = m.M
	ao = 0
	ap = d
	aq = B
	goto e
N:
	e3 = 0
	ad = e3
	ae = q
	af = dm
	ag = dj
	ah = d
	ai = e3
	goto r
a1:
	hB = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[243])))
	ch = *(*int32)(unsafe.Add(a, uint32(o)+8))
	hC = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(hC)+76))
	if eV == 0 {
		goto a2
	}
	hD = m.T0[eV].(func(*base.Module, int32, int32, int32) int32)(m, ch, eU, z)
	a = m.M
	eW = hD
a3:
	eX = 0
	if eX <= eW {
		goto a4
	}
	aj = z
	ak = eX
	al = 193
	am = d
	an = c
	goto t
aY:
	bM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gm = m.G27
	if bM != gm {
		goto a5
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if c6 <= 1073741823 {
		goto a6
	}
	p = f
x:
	bd = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gD
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	be = 7
	gE = *(*int32)(unsafe.Add(a, uint32(i)+8))
	gF = *(*int32)(unsafe.Add(a, uint32(j)+8))
	gG = *(*int32)(unsafe.Add(a, uint32(p)+8))
	da = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bO = 25
	bP = 31
	bQ = 2
	db = *(*int32)(unsafe.Add(a, uint32(p)+16))
	d = Fn6499(m, b+96, be, gE+gF+gG+74, da<<(uint(bO)%32)>>(uint(bP)%32)+int32(uint32(da)>>(uint(bQ)%32))&be|(c9<<(uint(bO)%32)>>(uint(bP)%32)+int32(uint32(c9)>>(uint(bQ)%32))&be)|(db<<(uint(bO)%32)>>(uint(bP)%32)+int32(uint32(db)>>(uint(bQ)%32))&be))
	a = m.M
	if d != 0 {
		goto a7
	}
	bR = 0
	O = p
	P = bR
	Q = j
	R = i
	S = bR
	T = 170
	U = bR
	V = bK
	goto m
O:
	if 1073741823 < bH {
		i = a9
		goto l
	}
	cW = bH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cW
	if cW != 0 {
		i = a9
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = a9
	goto l
aT:
	fU = m.G26
	if bF != fU {
		goto a8
	}
	fV = m.G26
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+44))
	fX = m.T0[fW].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	a8 = fX
P:
	if a8 != 0 {
		goto a9
	}
	bG = 0
	c1 = e
	c2 = bG
	c3 = 170
	c4 = bG
	c5 = bG
	goto aZ
aU:
	cV = cU + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cV
	bH = cV
	a9 = e
	goto O
a8:
	fY = m.G10
	if bF == fY {
		fZ = m.G10
		f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+44))
		f1 = m.T0[f0].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		a8 = f1
		goto P
	}
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[248])))
	f4 = m.Env.PyObject_Format(m, e, f3)
	a = m.M
	a8 = f4
	goto P
a9:
	f5 = *(*int32)(unsafe.Add(a, uint32(e)))
	bH = f5
	a9 = a8
	goto O
aV:
	f7 = m.G26
	if bI != f7 {
		goto ba
	}
	f8 = m.G26
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+44))
	ga = m.T0[f9].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	ba = ga
Q:
	if ba != 0 {
		j = ba
		goto M
	}
	as = 0
	W = as
	X = as
	Y = i
	Z = as
	aa = 170
	ab = as
	ac = as
	goto p
ba:
	gb = m.G10
	if bI == gb {
		gc = m.G10
		gd = *(*int32)(unsafe.Add(a, uint32(gc)+44))
		ge = m.T0[gd].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		ba = ge
		goto Q
	}
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[248])))
	gh = m.Env.PyObject_Format(m, h, gg)
	a = m.M
	ba = gh
	goto Q
aW:
	gl = m.Env.PyObject_GetAttr(m, bJ, cY)
	a = m.M
	f = gl
	goto aX
bb:
	du = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < du {
		goto R
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dv
	if dv != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
R:
	g0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g1 = m.G12
	if g0 == g1 {
		goto bc
	}
	r = 0
	G = k
	dA = b + 64 | 4
	dB = -2147483647
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	dC = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g2
	s = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[250])))
	if s == 0 {
		dM = r
		dN = G
		dO = F
		goto be
	}
	dD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dD {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = dD + 1
bf:
	t = m.Env.PyObject_Vectorcall(m, G, dA, dB, s)
	a = m.M
	if r == 0 {
		goto y
	}
	dE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dE {
		goto y
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dF
	if dF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	dG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dG {
		goto S
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dH
	if dH != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
S:
	dI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dI {
		goto T
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dJ
	if dJ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
T:
	dK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dK {
		goto U
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dL
	if dL != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
U:
	if t != 0 {
		goto bg
	}
	b2 = 0
	dM = b2
	dN = b2
	dO = b2
be:
	bf = dM
	bg = dN
	bh = 0
	bi = dO
	bj = 182
V:
	cg = 0
	if bg == cg {
		aB = cg
		aC = bf
		aD = bh
		aE = bi
		aF = bj
		aG = d
		aH = c
		goto n
	}
	O = cg
	P = bf
	Q = bg
	R = bh
	S = bi
	T = bj
	U = d
	V = c
	goto m
z:
	dt = 0
	O = dt
	P = bU
	Q = bV
	R = bW
	S = dt
	T = bX
	U = bY
	V = bZ
	goto m
W:
	if 1073741823 < bN {
		p = bc
		goto x
	}
	c8 = bN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c8
	if c8 != 0 {
		p = bc
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = bc
	goto x
a5:
	gn = m.G26
	if bM != gn {
		goto bh
	}
	gp = m.G26
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+44))
	gr = m.T0[gq].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	bb = gr
X:
	if bb != 0 {
		goto bi
	}
	bU = f
	bV = j
	bW = i
	bX = c0
	bY = 0
	bZ = bK
	goto z
a6:
	c7 = c6 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = c7
	bc = f
	bN = c7
	goto W
bh:
	gs = m.G10
	if bM == gs {
		gt = m.G10
		gu = *(*int32)(unsafe.Add(a, uint32(gt)+44))
		gv = m.T0[gu].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		bb = gv
		goto X
	}
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[248])))
	gy = m.Env.PyObject_Format(m, f, gx)
	a = m.M
	bb = gy
	goto X
bi:
	gz = *(*int32)(unsafe.Add(a, uint32(f)))
	bc = bb
	bN = gz
	goto W
a7:
	dc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dc {
		goto Y
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dd
	if dd != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	de = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < de {
		goto Z
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = df
	if df != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Z:
	dg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dg {
		goto aa
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dh
	if dh != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aa:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		A = 174
		B = 0
		goto a
	}
	di = 0
	dj = 174
	dk = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[251])))
	gI = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[252])))
	gJ = m.Env.PyDict_SetItem(m, q, gH, gI)
	a = m.M
	if !(di <= gJ) {
		dl = 0
		ad = dl
		ae = q
		af = dl
		ag = dj
		ah = d
		ai = di
		goto r
	}
	dm = 0
	dn = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[253])))
	gL = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[254])))
	gM = m.Env.PyDict_SetItem(m, q, gK, gL)
	a = m.M
	if gM < dm {
		goto N
	}
	at = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[255])))
	gO = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[256])))
	gP = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[257])))
	gQ = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[258])))
	c = Fn6397(m, at+864096, gN, o, gO, gP, gQ)
	a = m.M
	if c == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = q
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < au {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = au + 1
	if au == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	if au != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	do = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[257])))
	bS = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[259])))
	gS = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, gR, bS, gS)
	a = m.M
	if av == 0 {
		goto bj
	}
	dp = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dp {
		k = av
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dp + 1
	k = av
ab:
	ds = 185
	bT = 0
	aw = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[260])))
	gX = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[256])))
	gY = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[257])))
	gZ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[261])))
	E = Fn6397(m, aw+864112, gW, bT, gX, gY, gZ)
	a = m.M
	if E != 0 {
		goto bk
	}
	bU = bT
	bV = k
	bW = 0
	bX = ds
	bY = d
	bZ = c
	goto z
bj:
	dq = m.Env.PyErr_Occurred(m)
	a = m.M
	if dq == 0 {
		goto ac
	}
	gT = m.G22
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = m.Env.PyErr_GivenExceptionMatches(m, dq, gU)
	a = m.M
	if gV != 0 {
		goto bl
	}
	A = 182
	B = c
	goto a
ac:
	dr = Fn6402(m, bS)
	a = m.M
	if dr != 0 {
		k = dr
		goto ab
	}
	A = 182
	B = c
	goto a
bl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
bk:
	F = Fn6507(m, c, E)
	a = m.M
	if F != 0 {
		goto bb
	}
	bU = bT
	bV = k
	bW = E
	bX = ds
	bY = d
	bZ = c
	goto z
bc:
	b0 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < dw {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = dw + 1
bm:
	dx = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < dx {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = dx + 1
bn:
	dy = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dy {
		goto ad
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dz
	if dz != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ad:
	r = b1
	G = b0
	dA = b + 64
	dB = 2
	goto bd
bg:
	g3 = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[262])))
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	g4 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(g4)+76))
	if dQ == 0 {
		goto bo
	}
	g5 = m.T0[dQ].(func(*base.Module, int32, int32, int32) int32)(m, b3, dP, t)
	a = m.M
	dR = g5
bp:
	dS = 0
	if dS <= dR {
		goto bq
	}
	aj = t
	ak = dS
	al = 182
	am = d
	an = c
	goto t
bo:
	g6 = m.Env.PyObject_SetAttr(m, b3, dP, t)
	a = m.M
	dR = g6
	goto bp
bq:
	dT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dT {
		goto ae
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dU
	if dU != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ae:
	dV = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[257])))
	b4 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[263])))
	g8 = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, g7, b4, g8)
	a = m.M
	if ax == 0 {
		goto br
	}
	dW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dW {
		l = ax
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dW + 1
	l = ax
af:
	dZ = 191
	b5 = 0
	ay = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[260])))
	hd = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[256])))
	he = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[257])))
	hf = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[264])))
	H = Fn6397(m, ay+864128, hc, b5, hd, he, hf)
	a = m.M
	if H != 0 {
		goto bs
	}
	d0 = 0
	W = b5
	X = d0
	Y = l
	Z = d0
	aa = dZ
	ab = d
	ac = c
	goto p
br:
	dX = m.Env.PyErr_Occurred(m)
	a = m.M
	if dX == 0 {
		goto ag
	}
	g9 = m.G22
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_GivenExceptionMatches(m, dX, ha)
	a = m.M
	if hb != 0 {
		goto bt
	}
	A = 187
	B = c
	goto a
ag:
	dY = Fn6402(m, b4)
	a = m.M
	if dY != 0 {
		l = dY
		goto af
	}
	A = 187
	B = c
	goto a
bt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
bs:
	I = Fn6507(m, c, H)
	a = m.M
	if I == 0 {
		W = b5
		X = 0
		Y = l
		Z = H
		aa = dZ
		ab = d
		ac = c
		goto p
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d1 {
		goto ah
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = d2
	if d2 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ah:
	hg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hh = m.G12
	if hg == hh {
		goto bu
	}
	u = 0
	J = l
	d7 = b + 64 | 4
	d8 = -2147483647
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	b8 = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hj
	v = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[266])))
	if v == 0 {
		ei = I
		ej = u
		ek = J
		goto bw
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d9 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = d9 + 1
bx:
	w = m.Env.PyObject_Vectorcall(m, J, d7, d8, v)
	a = m.M
	if u == 0 {
		goto B
	}
	ea = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ea {
		goto B
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eb
	if eb != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	ec = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ec {
		goto ai
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ed
	if ed != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ai:
	ee = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ee {
		goto aj
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ef
	if ef != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aj:
	eg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eg {
		goto ak
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eh
	if eh != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ak:
	if w != 0 {
		goto by
	}
	b9 = 0
	ei = b9
	ej = b9
	ek = b9
bw:
	bf = ei
	bg = ej
	bh = ek
	bi = 0
	bj = 187
	goto V
bu:
	b6 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < d3 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = d3 + 1
bz:
	d4 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < d4 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = d4 + 1
bA:
	d5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d5 {
		goto al
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d6
	if d6 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
al:
	u = b7
	J = b6
	d7 = b + 64
	d8 = 2
	goto bv
by:
	hk = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[267])))
	ca = *(*int32)(unsafe.Add(a, uint32(o)+8))
	hl = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	em = *(*int32)(unsafe.Add(a, uint32(hl)+76))
	if em == 0 {
		goto bB
	}
	hm = m.T0[em].(func(*base.Module, int32, int32, int32) int32)(m, ca, el, w)
	a = m.M
	en = hm
bC:
	eo = 0
	if eo <= en {
		goto bD
	}
	aj = w
	ak = eo
	al = 187
	am = d
	an = c
	goto t
bB:
	hn = m.Env.PyObject_SetAttr(m, ca, el, w)
	a = m.M
	en = hn
	goto bC
bD:
	ep = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ep {
		goto am
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eq
	if eq != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
am:
	er = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[257])))
	cb = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[263])))
	hp = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, ho, cb, hp)
	a = m.M
	if az == 0 {
		goto bE
	}
	es = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < es {
		n = az
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = es + 1
	n = az
an:
	ev = 0
	aA = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[260])))
	hu = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[256])))
	hv = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[257])))
	hw = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[268])))
	K = Fn6397(m, aA+864144, ht, ev, hu, hv, hw)
	a = m.M
	if K != 0 {
		goto bF
	}
	bk = n
	bl = 197
	bm = d
	bn = c
	goto a0
bE:
	et = m.Env.PyErr_Occurred(m)
	a = m.M
	if et == 0 {
		goto ao
	}
	hq = m.G22
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.Env.PyErr_GivenExceptionMatches(m, et, hr)
	a = m.M
	if hs != 0 {
		goto bG
	}
	A = 193
	B = c
	goto a
ao:
	eu = Fn6402(m, cb)
	a = m.M
	if eu != 0 {
		n = eu
		goto an
	}
	A = 193
	B = c
	goto a
bG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ao
bF:
	L = Fn6507(m, c, K)
	a = m.M
	if L == 0 {
		ad = ev
		ae = K
		af = n
		ag = 197
		ah = d
		ai = c
		goto r
	}
	ew = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ew {
		goto ap
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ex
	if ex != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ap:
	hx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hy = m.G12
	if hx == hy {
		goto bH
	}
	eC = b + 64 | 4
	x = 0
	N = n
	eD = -2147483647
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	ce = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hA
	y = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[266])))
	if y == 0 {
		eN = L
		eO = x
		eP = N
		goto bJ
	}
	eE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eE {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = eE + 1
bK:
	z = m.Env.PyObject_Vectorcall(m, N, eC, eD, y)
	a = m.M
	if x == 0 {
		goto C
	}
	eF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eF {
		goto C
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eG
	if eG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
C:
	eH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eH {
		goto aq
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eI
	if eI != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aq:
	eJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eJ {
		goto ar
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eK
	if eK != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ar:
	eL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eL {
		goto as
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eM
	if eM != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
as:
	if z != 0 {
		goto a1
	}
	cf = 0
	eN = cf
	eO = cf
	eP = cf
bJ:
	bf = 0
	bg = eN
	bh = eO
	bi = eP
	bj = 193
	goto V
bH:
	cc = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ey {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = ey + 1
bL:
	ez = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ez {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = ez + 1
bM:
	eA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eA {
		goto at
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eB
	if eB != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
at:
	eC = b + 64
	x = cd
	N = cc
	eD = 2
	goto bI
a2:
	hE = m.Env.PyObject_SetAttr(m, ch, eU, z)
	a = m.M
	eW = hE
	goto a3
a4:
	eY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eY {
		goto au
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eZ
	if eZ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
au:
	e0 = m.G5
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < e1 {
		ao = e0
		ap = d
		aq = c
		goto e
	}
	e2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e2))) = e1 + 1
	ao = e2
	ap = d
	aq = c
	goto e
}
func Fn6853(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, bw, b, q, bx, by, af, L, bz, bA, bB, bC, ag, N, bD, ah int32
	var bE, bF, g, O, bG, bH, y, ai, D, aj, bI, ak, bJ, bK, bL, P int32
	var E, al, am, an, ao, bM, ap, Q, bN, aq, bO, bP, l, u, bQ, ar int32
	var bR, as, bS, bT, j, at, au, bU, av, bV, aw, bW, bX, R, ax, bY int32
	var bZ, b0, b1, S, ay, F, az, aA, aB, aC, b2, aD, b3, G, aE, aF int32
	var b4, r, aG, b5, aH, T, b6, aI, b7, b8, h, aJ, b9, aK, U, ca int32
	var aL, cb, cc, i, aM, H, cd, ce, aN, cf, aO, cg, ch, ci, cj, v int32
	var aP, aQ, aR, aS, ck, aT, V, cl, aU, cm, cn, n, w, co, aV, cp int32
	var aW, cq, cr, k, aX, aY, cs, aZ, ct, a0, cu, cv, W, a1, cw, cx int32
	var cy, cz, X, a2, I, a3, a4, a5, a6, a7, a8, a9, cA, cB, ba, cC int32
	var bb, cD, cE, cF, bc, cG, z, bd, be, bf, bg, cH, bh, Y, cI, bi int32
	var cJ, cK, o, Z, cL, bj, cM, bk, cN, cO, s, bl, bm, cP, cQ, J int32
	var bn, bo, bp, bq, cR, cS, cT, cU, cV, cW, t, br, bs, bt, aa, ab int32
	var ac, cX, cY, cZ, c0, x, c1, c2, bu, A, B, C, c, d, e, f int32
	var ad, c3, bv, K, ae int32
	p = 0
	bw = m.G0
	b = bw - 32
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bx {
	case 0:
		goto A
	case 1:
		goto B
	default:
		ae = p
	}
f:
	m.G0 = b + 32
	return ae
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6762(m, l0)
	a = m.M
	ae = K
	goto f
a:
	Fn6732(m, e)
	a = m.M
	Fn6732(m, d)
	a = m.M
	ad = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if c3 == ad {
		K = ad
		goto c
	}
	bv = m.G1
	Fn6858(m)
	a = m.M
	Fn6750(m, bv+54161, f, bv+2011)
	a = m.M
	K = ad
	goto c
b:
	c = A
	d = 0
	e = B
	f = C
	goto a
g:
	A = l1
	B = 0
	C = bu
	goto b
B:
	if l2 != 0 {
		goto C
	}
	r = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	Fn6854(m, r, b+8, b+4, b)
	a = m.M
	Fn6836(m, r, b+20, b+16, b+12)
	a = m.M
	b5 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[270])))
	T = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aI == aG {
		goto D
	}
	b7 = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, T, aH)
	a = m.M
	h = b7
E:
	aJ = 299
	if h != 0 {
		goto F
	}
	br = aJ
G:
	bs = 0
	bt = br
H:
	aa = 0
	ab = bs
	ac = bt
h:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn6835(m, r, cX, cY, cZ)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn6732(m, c0)
	a = m.M
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn6732(m, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn6732(m, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	c = r
	d = aa
	e = ab
	f = ac
	goto a
A:
	by = m.G5
	if l2 == by {
		goto I
	}
	af = 290
	L = 0
	if l2 == L {
		A = l1
		B = L
		C = af
		goto b
	}
	bz = m.G1
	bA = m.G15
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	m.Env.PyErr_SetString(m, bB, bz+36591)
	a = m.M
	A = l1
	B = L
	C = af
	goto b
I:
	bC = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[270])))
	N = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if ah == 0 {
		goto J
	}
	bE = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, N, ag)
	a = m.M
	g = bE
K:
	O = 293
	if g == 0 {
		bu = O
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bH = m.G14
	y = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if bG != bH {
		goto L
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)+16))
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ai <= D {
		goto i
	}
	if D <= ai>>1 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aj {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aj + 1
M:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = D + 1
	bI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(bI+D<<2))) = y
d:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	bM = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[272])))
	Q = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aq == 0 {
		goto N
	}
	bO = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, Q, ap)
	a = m.M
	l = bO
O:
	u = 295
	if l == 0 {
		bu = u
		goto g
	}
	bQ = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[273])))
	bR = *(*int32)(unsafe.Add(a, uint32(l)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if as == 0 {
		goto P
	}
	bS = m.T0[as].(func(*base.Module, int32, int32) int32)(m, l, ar)
	a = m.M
	j = bS
Q:
	if j == 0 {
		A = l1
		B = l
		C = u
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = au
	if au != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	bU = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[274])))
	bV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bV)+64))
	if aw == 0 {
		goto R
	}
	bW = m.G1
	bX = m.Env.Py_EnterRecursiveCall(m, bW+12782)
	a = m.M
	if bX == 0 {
		goto S
	}
	c = l1
	d = j
	e = 0
	f = u
	goto a
J:
	bF = m.Env.PyObject_GetAttr(m, N, ag)
	a = m.M
	g = bF
	goto K
L:
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	P = 0
	E = m.Env.PyObject_VectorcallMethod(m, bL, b+24, int32(-2147483646), P)
	a = m.M
	if E == P {
		c = l1
		d = P
		e = g
		f = O
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < al {
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = am
	if am != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto d
i:
	ak = 0
	bJ = m.Env.PyList_Append(m, g, y)
	a = m.M
	if ak <= bJ {
		goto d
	}
	c = l1
	d = ak
	e = g
	f = O
	goto a
N:
	bP = m.Env.PyObject_GetAttr(m, Q, ap)
	a = m.M
	l = bP
	goto O
P:
	bT = m.Env.PyObject_GetAttr(m, l, ar)
	a = m.M
	j = bT
	goto Q
l:
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto m
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	aB = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aB {
		goto n
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aC
	if aC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	b2 = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < aD {
		goto T
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = aD + 1
T:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if G == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aE {
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aF
	if aF != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	b4 = m.G5
	ae = b4
	goto f
R:
	S = 0
	ay = m.Env.PyObject_Call(m, j, av, S)
	a = m.M
	if ay == S {
		c = l1
		d = j
		e = S
		f = u
		goto a
	}
	F = ay
	goto l
S:
	R = 0
	ax = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, j, av, R)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ax != 0 {
		F = ax
		goto l
	}
	bY = m.Env.PyErr_Occurred(m)
	a = m.M
	if bY != 0 {
		c = l1
		d = j
		e = R
		f = u
		goto a
	}
	bZ = m.G1
	b0 = m.G20
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	m.Env.PyErr_SetString(m, b1, bZ+51519)
	a = m.M
	c = l1
	d = j
	e = R
	f = u
	goto a
F:
	cA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cB = m.G14
	if cA != cB {
		goto U
	}
	ba = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ba <= cC>>1 {
		goto V
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bb
	cD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(cD+bb<<2)))
	bc = cE
W:
	z = bc
X:
	if z != 0 {
		goto Y
	}
	aa = h
	ab = 0
	ac = aJ
	goto h
C:
	b9 = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[270])))
	U = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aL == 0 {
		goto Z
	}
	cb = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, U, aK)
	a = m.M
	i = cb
aa:
	aM = 299
	H = 0
	if i != 0 {
		goto ab
	}
	c = l1
	d = H
	e = 0
	f = aM
	goto a
D:
	b8 = m.Env.PyObject_GetAttr(m, T, aH)
	a = m.M
	h = b8
	goto E
Z:
	cc = m.Env.PyObject_GetAttr(m, U, aK)
	a = m.M
	i = cc
	goto aa
ab:
	cd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ce = m.G14
	if cd != ce {
		goto ac
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aN <= cf>>1 {
		goto ad
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aO
	cg = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(cg+aO<<2)))
	v = ch
o:
	if v == 0 {
		c = l1
		d = H
		e = i
		f = aM
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto p
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	if aQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		goto q
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	if aS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	ck = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[272])))
	V = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cl)+72))
	if aU == 0 {
		goto ae
	}
	cm = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, V, aT)
	a = m.M
	n = cm
af:
	w = 300
	if n != 0 {
		goto ag
	}
	c = l1
	d = H
	e = 0
	f = w
	goto a
ac:
	cj = Fn6856(m, i)
	a = m.M
	v = cj
	goto o
ad:
	ci = Fn6855(m, i)
	a = m.M
	v = ci
	goto o
ae:
	cn = m.Env.PyObject_GetAttr(m, V, aT)
	a = m.M
	n = cn
	goto af
ag:
	co = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[273])))
	cp = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if aW == 0 {
		goto ah
	}
	cq = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, n, aV)
	a = m.M
	k = cq
ai:
	if k != 0 {
		goto aj
	}
	c = l1
	d = n
	e = 0
	f = w
	goto a
ah:
	cr = m.Env.PyObject_GetAttr(m, n, aV)
	a = m.M
	k = cr
	goto ai
aj:
	aX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aX {
		goto r
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aY
	if aY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	cs = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[274])))
	ct = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(ct)+64))
	if a0 == 0 {
		goto ak
	}
	cu = m.G1
	cv = m.Env.Py_EnterRecursiveCall(m, cu+12782)
	a = m.M
	if cv != 0 {
		c = l1
		d = H
		e = k
		f = w
		goto a
	}
	W = 0
	a1 = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, k, aZ, W)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a1 != 0 {
		I = a1
		goto s
	}
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw != 0 {
		c = l1
		d = W
		e = k
		f = w
		goto a
	}
	cx = m.G1
	cy = m.G20
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	m.Env.PyErr_SetString(m, cz, cx+51519)
	a = m.M
	c = l1
	d = W
	e = k
	f = w
	goto a
s:
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a3 {
		goto t
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	if a4 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	a5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a5 {
		goto u
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a6
	if a6 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
u:
	a7 = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < a8 {
		K = a7
		goto c
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8 + 1
	K = a9
	goto c
ak:
	X = 0
	a2 = m.Env.PyObject_Call(m, k, aZ, X)
	a = m.M
	if a2 == X {
		c = l1
		d = X
		e = k
		f = w
		goto a
	}
	I = a2
	goto s
U:
	cG = Fn6856(m, h)
	a = m.M
	z = cG
	goto X
V:
	cF = Fn6855(m, h)
	a = m.M
	bc = cF
	goto W
Y:
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bd {
		goto v
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = be
	if be != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bf {
		goto w
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bg
	if bg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	cH = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[272])))
	Y = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if bi == 0 {
		goto al
	}
	cJ = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, Y, bh)
	a = m.M
	o = cJ
am:
	Z = 300
	if o == 0 {
		br = Z
		goto G
	}
	cL = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[273])))
	cM = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cM)+72))
	if bk == 0 {
		goto an
	}
	cN = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, o, bj)
	a = m.M
	s = cN
ao:
	if s == 0 {
		bs = o
		bt = Z
		goto H
	}
	bl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bl {
		goto x
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bm
	if bm != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[274])))
	J = Fn6784(m, s, cQ)
	a = m.M
	if J != 0 {
		goto ap
	}
	aa = s
	ab = 0
	ac = Z
	goto h
al:
	cK = m.Env.PyObject_GetAttr(m, Y, bh)
	a = m.M
	o = cK
	goto am
an:
	cO = m.Env.PyObject_GetAttr(m, o, bj)
	a = m.M
	s = cO
	goto ao
ap:
	bn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bn {
		goto y
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bo
	if bo != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	bp = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bp {
		goto z
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bq
	if bq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
z:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn6835(m, r, cR, cS, cT)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn6774(m, r, cU, cV, cW)
	a = m.M
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	A = r
	B = t
	C = 297
	goto b
}
func Fn7646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bo, eE, b, eF, a0, a1, bp, eG, eH, F, aL, eI, eJ, eK, aM, bq int32
	var ah, br, aN, bs, eL, bt, bu, X, eM, aO, eN, eO, eP, bv, bw, eQ int32
	var bx, by, bz, bA, bB, bC, d, bD, bE, eR, a2, eS, ai, bF, bG, eT int32
	var eU, eV, bH, r, eW, eX, a3, a4, bI, bJ, bK, bL, aj, Y, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, eY, a5, eZ, ak, bV, bW, e0, e1, e2 int32
	var bX, s, e3, e4, a6, a7, bY, bZ, b0, b1, al, Z, b2, b3, e5, b4 int32
	var b5, b6, b7, b8, t, b9, ca, e6, e7, e8, am, e9, fa, fb, fc, A int32
	var an, cb, fd, a8, fe, ao, cc, cd, ff, fg, fh, ce, u, fi, cf, fj int32
	var cg, fk, fl, v, ap, ch, ci, fm, fn, a9, ba, cj, ck, cl, cm, aa int32
	var cn, aq, co, fo, k, cp, cq, cr, cs, bb, fp, fq, fr, fs, ct, cu int32
	var cv, cw, cx, ft, bc, fu, ar, cy, cz, fv, fw, fx, cA, cB, cC, cD int32
	var cE, w, fy, fz, bd, be, cF, cG, cH, cI, as, cJ, ab, cK, fA, l int32
	var cL, cM, cN, cO, cP, aP, cQ, fB, cR, cS, G, fC, fD, cT, cU, cV int32
	var cW, n, cX, cY, at, aQ, aR, aS, aT, fE, e, fF, cZ, aU, c0, c1 int32
	var c2, c3, c4, c5, c6, c7, c8, c9, da, db, h, dc, dd, de, bf, fG int32
	var fH, df, au, aV, dg, bg, dh, di, ac, c, fI, dj, fJ, dk, fK, fL int32
	var i, fM, fN, fO, fP, dl, fQ, fR, fS, fT, fU, av, bh, aW, dm, dn int32
	var do, dp, dq, dr, ds, dt, du, fV, bi, fW, aw, dv, dw, fX, fY, fZ int32
	var dx, f, dy, f0, bj, f1, ax, dz, dA, f2, f3, f4, dB, g, ay, az int32
	var aA, dC, dD, f5, bk, f6, aB, dE, dF, f7, f8, f9, dG, aX, o, dH int32
	var dI, dJ, dK, ga, gb, gc, gd, B, dL, dM, dN, dO, dP, ge, dQ, gf int32
	var dR, gg, gh, ad, dS, gi, gj, bl, bm, dT, dU, dV, dW, dX, aC, dY int32
	var ae, dZ, d0, d1, d2, d3, d4, d5, d6, d7, aD, d8, bn, H, I, J int32
	var d9, ea, C, K, L, N, O, P, Q, eb, ec, aE, aF, aG, aH, aI int32
	var aJ, ed, ee, R, S, T, U, V, ef, eg, eh, ei, ej, ek, el, em int32
	var en, af, ag, eo, ep, p, q, eq, j, D, W, er, es, et, eu, ev int32
	var ew, x, y, ex, z, E, ey, ez, aY, eA, eB, aK int32
	var gk, eC, aZ, eD int64
	_, _, _, _, _ = eK, eM, eP, fC, fU
	bo = 0
	eE = m.G0
	b = eE - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bo
	eF = m.G1
	gk = *(*int64)(unsafe.Add(a, uint32(eF)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gk
	if l3 == bo {
		goto x
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a0 < 0 {
		goto c
	}
	if a0 == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto aD
	default:
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aO + 555
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aO + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aO + 125320
	eN = m.G15
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_Format(m, eO, aO+124861, b+16)
	a = m.M
c:
	bC = m.G1
	Fn7487(m, bC+524, 460, bC+1676)
	a = m.M
	aK = 0
j:
	m.G0 = b + 96
	return aK
d:
	ey = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ey {
		goto z
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ez
	if ez != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aY == 0 {
		aK = z
		goto j
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eA {
		aK = z
		goto j
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eB
	if eB != 0 {
		aK = z
		goto j
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	aK = z
	goto j
b:
	ex = m.G1
	Fn7487(m, ex+524, x, ex+1676)
	a = m.M
	z = 0
	E = y
	goto d
A:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ah
	bD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bD {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bD + 1
aF:
	bE = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[278])))
	a2 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[279])))
	eS = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, eR, a2, eS)
	a = m.M
	if ai == 0 {
		goto aG
	}
	bF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bF {
		r = ai
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bF + 1
	r = ai
B:
	eW = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eX = m.G12
	if eW == eX {
		goto aH
	}
	aj = r
	Y = 0
	bM = b + 84
	bN = -2147483648
aI:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y
	bP = Fn7484(m, aj, bM, bN)
	a = m.M
	if Y == bO {
		goto l
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bQ {
		goto l
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bR
	if bR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
l:
	bS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bS {
		goto C
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bT
	if bT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
C:
	if bP != 0 {
		goto aJ
	}
	x = 461
	y = d
	goto b
D:
	eQ = *(*int32)(unsafe.Add(a, uint32(aN)+152))
	bx = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, aN, 0)
	a = m.M
	if bx != 0 {
		d = bx
		goto A
	}
	by = 460
	bz = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < bA {
		x = by
		y = bz
		goto b
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = bA + 1
	x = by
	y = bB
	goto b
aK:
	if F == 0 {
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bv {
		goto c
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bw
	if bw != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
m:
	br = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[276])))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[277])))
	if bs < 1 {
		goto D
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	if eL != 20 {
		goto D
	}
	bt = m.G1
	bu = bs + -1
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[277]))) = bu
	X = *(*int32)(unsafe.Add(a, uint32(bt+1019092+bu<<2)+1468))
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = 0
	eC = 0
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = eC
	*(*int64)(unsafe.Add(a, uint32(X))) = eC
	eM = m.Env.PyObject_Init(m, X, aN)
	a = m.M
	m.Env.PyObject_GC_Track(m, X)
	a = m.M
	d = X
	goto A
x:
	if l2 != 1 {
		goto aE
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bq {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bq + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aM
	ah = aM
	goto m
y:
	eG = m.G1
	eH = Fn7579(m, l3, l1+l2<<2, b+80, b+76, l2, a0, eG+555)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if eH < 0 {
		goto aK
	}
	if l2 != 0 {
		ah = F
		goto m
	}
	if F != 0 {
		ah = F
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aL + 555
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aL + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aL + 125320
	eI = m.G15
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_Format(m, eJ, aL+124861, b+48)
	a = m.M
	goto c
aD:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bp = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bp {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bp + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a1
	goto y
aG:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto E
	}
	eT = m.G22
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_GivenExceptionMatches(m, bG, eU)
	a = m.M
	if eV != 0 {
		goto aN
	}
	x = 461
	y = d
	goto b
E:
	bH = Fn7494(m, a2)
	a = m.M
	if bH != 0 {
		r = bH
		goto B
	}
	x = 461
	y = d
	goto b
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
aH:
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bI {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bI + 1
aO:
	bJ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bJ {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bJ + 1
aP:
	bK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bK {
		goto F
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bL
	if bL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	aj = a3
	Y = a4
	bM = b + 80
	bN = 1
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bP
	bU = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[278])))
	a5 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[280])))
	eZ = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, eY, a5, eZ)
	a = m.M
	if ak == 0 {
		goto aQ
	}
	bV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bV {
		s = ak
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bV + 1
	s = ak
G:
	e3 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e4 = m.G12
	if e3 == e4 {
		goto aR
	}
	al = s
	Z = 0
	b2 = b + 84
	b3 = -2147483647
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e5
	b4 = Fn7484(m, al, b2, b3)
	a = m.M
	if Z == 0 {
		goto n
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b5 {
		goto n
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b6
	if b6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
n:
	b7 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b7 {
		goto H
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = b8
	if b8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
H:
	if b4 != 0 {
		goto aT
	}
	x = 463
	y = d
	goto b
aQ:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto I
	}
	e0 = m.G22
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_GivenExceptionMatches(m, bW, e1)
	a = m.M
	if e2 != 0 {
		goto aU
	}
	x = 463
	y = d
	goto b
I:
	bX = Fn7494(m, a5)
	a = m.M
	if bX != 0 {
		s = bX
		goto G
	}
	x = 463
	y = d
	goto b
aU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
aR:
	a6 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bY {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bY + 1
aV:
	bZ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bZ {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bZ + 1
aW:
	b0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b0 {
		goto J
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b1
	if b1 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
J:
	al = a6
	Z = a7
	b2 = b + 80
	b3 = 2
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b4
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		x = 465
		y = d
		goto b
	}
	b9 = 465
	ca = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[281])))
	e7 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[282])))
	e8 = m.Env.PyDict_SetItem(m, t, e6, e7)
	a = m.M
	if 0 <= e8 {
		goto aX
	}
	av = t
	bh = b9
	aW = 0
K:
	dm = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dm {
		goto L
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dn
	if dn != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
L:
	do = m.G1
	Fn7487(m, do+524, bh, do+1676)
	a = m.M
	dp = 0
	if aW != 0 {
		j = dp
		D = dp
		W = aW
		goto h
	}
	z = 0
	E = d
	goto d
h:
	er = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < er {
		goto M
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = es
	if es != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
M:
	if D == 0 {
		goto o
	}
	et = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < et {
		goto o
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eu
	if eu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	if j != 0 {
		goto aY
	}
	z = 0
	E = d
	goto d
a:
	eq = m.G1
	Fn7487(m, eq+524, p, eq+1676)
	a = m.M
	j = 0
	D = q
	W = A
	goto h
N:
	p = ep
	q = 0
	goto a
O:
	ep = 488
	goto N
e:
	eo = m.G1
	Fn7487(m, eo+524, ag, eo+1676)
	a = m.M
	j = 0
	D = af
	W = A
	goto h
P:
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
	af = em
	ag = en
	goto e
k:
	if V == 0 {
		goto p
	}
	ef = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ef {
		goto p
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eg
	if eg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
p:
	if T == 0 {
		goto q
	}
	eh = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eh {
		goto q
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ei
	if ei != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
q:
	if R == 0 {
		af = S
		ag = U
		goto e
	}
	ej = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ej {
		af = S
		ag = U
		goto e
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ek
	if ek != 0 {
		af = S
		ag = U
		goto e
	}
	el = R
	em = S
	en = U
	goto P
r:
	ed = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ed {
		R = aE
		S = aF
		T = aG
		U = aI
		V = aJ
		goto k
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ee
	if ee != 0 {
		R = aE
		S = aF
		T = aG
		U = aI
		V = aJ
		goto k
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	R = aE
	S = aF
	T = aG
	U = aI
	V = aJ
	goto k
f:
	eb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eb {
		goto Q
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ec
	if ec != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Q:
	if O == 0 {
		R = K
		S = L
		T = N
		U = P
		V = Q
		goto k
	}
	aE = K
	aF = L
	aG = N
	aH = O
	aI = P
	aJ = Q
	goto r
i:
	d9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d9 {
		af = I
		ag = J
		goto e
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ea
	if ea != 0 {
		af = I
		ag = J
		goto e
	}
	el = H
	em = I
	en = J
	goto P
R:
	bn = 0
	aE = bn
	aF = c
	aG = bn
	aH = f
	aI = 494
	aJ = bn
	goto r
S:
	d8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < d8 {
		j = aD
		D = c
		W = A
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = d8 + 1
	j = aD
	D = c
	W = A
	goto h
aZ:
	du = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[278])))
	bi = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[288])))
	fW = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, fV, bi, fW)
	a = m.M
	if aw == 0 {
		goto a0
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dv {
		f = aw
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dv + 1
	f = aw
T:
	dy = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[278])))
	bj = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[289])))
	f1 = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, f0, bj, f1)
	a = m.M
	if ax == 0 {
		goto a1
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dz {
		g = ax
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dz + 1
	g = ax
U:
	ay = 494
	az = 0
	aA = m.Env.PyList_New(m, az)
	a = m.M
	if aA != 0 {
		goto a2
	}
	dC = 0
	C = g
	K = az
	L = c
	N = dC
	O = f
	P = ay
	Q = dC
	goto f
V:
	dt = Fn7649(m, A)
	a = m.M
	if dt != 0 {
		aD = dt
		goto S
	}
	p = 496
	q = c
	goto a
W:
	dr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dr {
		goto X
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ds
	if ds != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
X:
	if dq != 0 {
		goto aZ
	}
	goto V
aX:
	am = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[283])))
	fa = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[284])))
	fb = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[278])))
	fc = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[285])))
	A = Fn7482(m, am+879928, e9, d, fa, fb, fc)
	a = m.M
	if A == 0 {
		av = t
		bh = b9
		aW = 0
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A)+76)) = t
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = an + 1
	if an == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	cb = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[278])))
	a8 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[286])))
	fe = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, fd, a8, fe)
	a = m.M
	if ao == 0 {
		goto a3
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cc {
		u = ao
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cc + 1
	u = ao
Y:
	fi = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[287])))
	fj = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(fj)+72))
	if cg == 0 {
		goto a4
	}
	fk = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, u, cf)
	a = m.M
	v = fk
a5:
	if v != 0 {
		goto a6
	}
	ap = 0
	C = u
	K = ap
	L = ap
	N = ap
	O = ap
	P = 488
	Q = ap
	goto f
a3:
	cd = m.Env.PyErr_Occurred(m)
	a = m.M
	if cd == 0 {
		goto a7
	}
	ff = m.G22
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_GivenExceptionMatches(m, cd, fg)
	a = m.M
	if fh == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a7:
	ce = Fn7494(m, a8)
	a = m.M
	if ce == 0 {
		goto O
	}
	u = ce
	goto Y
a4:
	fl = m.Env.PyObject_GetAttr(m, u, cf)
	a = m.M
	v = fl
	goto a5
a6:
	ch = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ch {
		goto Z
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ci
	if ci != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Z:
	fm = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fn = m.G12
	if fm == fn {
		goto a8
	}
	aa = 0
	cn = b + 84
	aq = v
	co = -2147483647
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aa
	fo = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fo
	k = Fn7484(m, aq, cn, co)
	a = m.M
	if aa == 0 {
		goto t
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cp {
		goto t
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cq
	if cq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
t:
	cr = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cr {
		goto aa
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cs
	if cs != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aa:
	bb = 0
	if k != 0 {
		goto ba
	}
	p = 488
	q = bb
	goto a
a8:
	a9 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cj {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cj + 1
bb:
	ck = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ck {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = ck + 1
bc:
	cl = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cl {
		goto ab
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cm
	if cm != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ab:
	aa = ba
	cn = b + 80
	aq = a9
	co = 2
	goto a9
ba:
	fp = m.G18
	if k == fp {
		goto ac
	}
	fq = m.G17
	if k == fq {
		goto ac
	}
	fr = m.G5
	if k != fr {
		goto bd
	}
ac:
	fs = m.G18
	cu = base.B2i32(k == fs)
be:
	cv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cv {
		goto ad
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cw
	if cw != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ad:
	if cu == 0 {
		goto bf
	}
	cx = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[278])))
	bc = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[290])))
	fu = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, ft, bc, fu)
	a = m.M
	if ar == 0 {
		goto bg
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cy {
		w = ar
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cy + 1
	w = ar
ae:
	fy = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fz = m.G12
	if fy == fz {
		goto bh
	}
	as = w
	cJ = b + 84
	ab = 0
	cK = -2147483647
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	fA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fA
	l = Fn7484(m, as, cJ, cK)
	a = m.M
	if ab == 0 {
		goto u
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cL {
		goto u
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cM
	if cM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
u:
	cN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cN {
		goto af
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cO
	if cO != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
af:
	if l != 0 {
		goto bj
	}
	ep = 489
	goto N
bd:
	ct = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= ct {
		cu = ct
		goto be
	}
	H = k
	I = 0
	J = 488
	goto i
ag:
	av = e
	bh = 489
	aW = A
	goto K
bk:
	fQ = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = fQ
	fR = m.G1
	fS = m.G15
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_Format(m, fT, fR+36386, b)
	a = m.M
	goto ag
g:
	if ac == 0 {
		goto V
	}
	fI = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[291])))
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(fJ)+72))
	if dk == 0 {
		goto bl
	}
	fK = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, c, dj)
	a = m.M
	i = fK
bm:
	if i != 0 {
		goto bn
	}
	p = 492
	q = c
	goto a
bf:
	cB = 0
	cC = m.G5
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < cD {
		ac = cB
		c = cC
		goto g
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = cD + 1
	ac = cB
	c = cE
	goto g
bg:
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz == 0 {
		goto ah
	}
	fv = m.G22
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_GivenExceptionMatches(m, cz, fw)
	a = m.M
	if fx != 0 {
		goto bo
	}
	p = 489
	q = bb
	goto a
ah:
	cA = Fn7494(m, bc)
	a = m.M
	if cA != 0 {
		w = cA
		goto ae
	}
	p = 489
	q = bb
	goto a
bo:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
bh:
	bd = *(*int32)(unsafe.Add(a, uint32(w)+8))
	be = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cF {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cF + 1
bp:
	cG = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cG {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cG + 1
bq:
	cH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cH {
		goto ai
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cI
	if cI != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ai:
	as = bd
	cJ = b + 80
	ab = be
	cK = 2
	goto bi
bj:
	cP = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[292])))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[293])))
	if cQ < 1 {
		goto aj
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	if fB != 32 {
		goto aj
	}
	cR = m.G1
	cS = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[293]))) = cS
	G = *(*int32)(unsafe.Add(a, uint32(cR+1019092+cS<<2)+1540))
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = aZ
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = aZ
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = aZ
	*(*int64)(unsafe.Add(a, uint32(G))) = aZ
	fC = m.Env.PyObject_Init(m, G, aP)
	a = m.M
	m.Env.PyObject_GC_Track(m, G)
	a = m.M
	n = G
br:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = d
	cX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cX {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cX + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	cY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cY {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cY + 1
bt:
	at = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[284])))
	aR = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[294])))
	aS = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[295])))
	aT = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[296])))
	fE = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[297])))
	e = m.Env.X_PyObject_GC_New(m, fE)
	a = m.M
	if e == 0 {
		au = n
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	fF = m.G2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = fF + 4061
	cZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cZ {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cZ + 1
bu:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = aU
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(aU)
	eD = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = eD
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = eD
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aU
	if aR == aU {
		goto ak
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < c0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = c0 + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = aR
	if aS == 0 {
		goto al
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < c1 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = c1 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aS
	if aQ == 0 {
		goto am
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < c2 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = c2 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aQ
	if aT == 0 {
		goto an
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < c3 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = c3 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aT
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c4 {
		goto ao
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c5
	if c5 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ao:
	c6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c6 {
		goto ap
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c7
	if c7 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ap:
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+112))
	if c9 == 0 {
		goto bk
	}
	da = m.T0[c9].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if da != 0 {
		h = da
		goto bv
	}
	db = Fn7648(m)
	a = m.M
	if db == 0 {
		goto ag
	}
	h = db
bv:
	dc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dc {
		goto aq
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dd
	if dd != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aq:
	de = m.G18
	bf = base.B2i32(h == de)
	if h == de {
		ac = bf
		c = h
		goto g
	}
	fG = m.G17
	if h == fG {
		ac = bf
		c = h
		goto g
	}
	fH = m.G5
	if h == fH {
		ac = bf
		c = h
		goto g
	}
	df = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= df {
		ac = df
		c = h
		goto g
	}
	p = 492
	q = h
	goto a
v:
	aV = 489
	dg = m.G1
	Fn7487(m, dg+32349, aV, dg+1676)
	a = m.M
	bg = 0
	dh = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dh {
		H = l
		I = bg
		J = aV
		goto i
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = di
	if di != 0 {
		H = l
		I = bg
		J = aV
		goto i
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	H = l
	I = bg
	J = aV
	goto i
aj:
	fD = *(*int32)(unsafe.Add(a, uint32(aP)+152))
	cT = m.T0[fD].(func(*base.Module, int32, int32) int32)(m, aP, 0)
	a = m.M
	if cT != 0 {
		n = cT
		goto br
	}
	cU = m.G5
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < cV {
		au = cU
		goto v
	}
	cW = m.G5
	*(*int32)(unsafe.Add(a, uint32(cW))) = cV + 1
	au = cW
	goto v
bl:
	fL = m.Env.PyObject_GetAttr(m, c, dj)
	a = m.M
	i = fL
	goto bm
bn:
	fM = m.G18
	if i == fM {
		goto ar
	}
	fN = m.G17
	if i == fN {
		goto ar
	}
	fO = m.G5
	if i != fO {
		goto bw
	}
ar:
	fP = m.G18
	dq = base.B2i32(i == fP)
	goto W
bw:
	dl = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= dl {
		dq = dl
		goto W
	}
	H = i
	I = c
	J = 492
	goto i
a0:
	dw = m.Env.PyErr_Occurred(m)
	a = m.M
	if dw == 0 {
		goto as
	}
	fX = m.G22
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = m.Env.PyErr_GivenExceptionMatches(m, dw, fY)
	a = m.M
	if fZ != 0 {
		goto bx
	}
	p = 494
	q = c
	goto a
as:
	dx = Fn7494(m, bi)
	a = m.M
	if dx != 0 {
		f = dx
		goto T
	}
	p = 494
	q = c
	goto a
bx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
a1:
	dA = m.Env.PyErr_Occurred(m)
	a = m.M
	if dA == 0 {
		goto by
	}
	f2 = m.G22
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_GivenExceptionMatches(m, dA, f3)
	a = m.M
	if f4 == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	dB = Fn7494(m, bj)
	a = m.M
	if dB == 0 {
		goto R
	}
	g = dB
	goto U
a2:
	dD = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[278])))
	bk = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[298])))
	f6 = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, f5, bk, f6)
	a = m.M
	if aB == 0 {
		goto bz
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dE {
		aX = aB
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dE + 1
	aX = aB
at:
	o = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if o == 0 {
		C = g
		K = az
		L = c
		N = aX
		O = f
		P = ay
		Q = aA
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aX
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aA
	dH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+52))
	dJ = *(*int32)(unsafe.Add(a, uint32(dH)+56))
	if dJ == 0 {
		goto au
	}
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	if dK == 0 {
		goto au
	}
	ga = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, g, o)
	a = m.M
	B = ga
av:
	if B != 0 {
		goto bA
	}
	dL = 0
	C = g
	K = o
	L = c
	N = dL
	O = f
	P = ay
	Q = dL
	goto f
bz:
	dF = m.Env.PyErr_Occurred(m)
	a = m.M
	if dF == 0 {
		goto aw
	}
	f7 = m.G22
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = m.Env.PyErr_GivenExceptionMatches(m, dF, f8)
	a = m.M
	if f9 != 0 {
		goto bB
	}
	C = g
	K = az
	L = c
	N = 0
	O = f
	P = ay
	Q = aA
	goto f
aw:
	dG = Fn7494(m, bk)
	a = m.M
	if dG != 0 {
		aX = dG
		goto at
	}
	C = g
	K = az
	L = c
	N = 0
	O = f
	P = ay
	Q = aA
	goto f
bB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aw
au:
	if dI == 0 {
		goto bC
	}
	gb = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	if gb != 0 {
		gc = Fn7650(m, g, o)
		a = m.M
		B = gc
		goto av
	}
bC:
	gd = Fn7651(m, g, o)
	a = m.M
	B = gd
	goto av
bA:
	dM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dM {
		goto ax
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dN
	if dN != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ax:
	dO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dO {
		goto ay
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dP
	if dP != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ay:
	ge = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[291])))
	gf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(gf)+72))
	if dR == 0 {
		goto bD
	}
	gg = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, c, dQ)
	a = m.M
	ad = gg
bE:
	if ad != 0 {
		goto bF
	}
	dS = 0
	aE = dS
	aF = c
	aG = B
	aH = f
	aI = 494
	aJ = dS
	goto r
bD:
	gh = m.Env.PyObject_GetAttr(m, c, dQ)
	a = m.M
	ad = gh
	goto bE
bF:
	gi = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gj = m.G12
	if gi == gj {
		goto bG
	}
	dX = b + 84
	aC = f
	dY = -2147483646
	ae = 0
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ae
	dZ = Fn7484(m, aC, dX, dY)
	a = m.M
	if ae == 0 {
		goto w
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < d0 {
		goto w
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = d1
	if d1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
w:
	d2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d2 {
		goto az
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d3
	if d3 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
az:
	d4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < d4 {
		goto aA
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = d5
	if d5 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aA:
	d6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d6 {
		goto aB
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = d7
	if d7 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aB:
	if dZ != 0 {
		aD = dZ
		goto S
	}
	p = 494
	q = c
	goto a
bG:
	bl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dT {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dT + 1
bI:
	dU = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dU {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dU + 1
bJ:
	dV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dV {
		goto aC
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dW
	if dW != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aC:
	dX = b + 80
	aC = bl
	dY = 3
	ae = bm
	goto bH
aY:
	ev = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ev {
		z = j
		E = d
		goto d
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ew
	if ew != 0 {
		z = j
		E = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	z = j
	E = d
	goto d
}
func Fn9894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eg, b, bf, eh, am, bg, aL, bh, aM, bi, ei, ej, aN, bj, aO, bk int32
	var an, ek, el, em, en, eo, bl, aP, aQ, bm, ep, bn, bo, aR, C, D int32
	var eq, er, es, et, bp, c, E, bq, br, O, eu, aS, t, ev, bs, aT int32
	var bt, aU, bu, ew, aV, h, i, bv, ex, aW, ey, P, bw, bx, ez, eA int32
	var eB, by, j, eC, bz, eD, bA, eE, eF, u, bB, bC, bD, eG, eH, k int32
	var eI, eJ, eK, eL, eM, aX, bE, bF, bG, bH, bI, bJ, bK, eN, aY, eO int32
	var Q, bL, bM, eP, eQ, eR, aZ, bN, bO, eS, a0, eT, R, bP, bQ, eU int32
	var eV, eW, bR, l, eX, bS, eY, bT, eZ, e0, f, bU, bV, e1, e2, ao int32
	var ap, bW, bX, bY, bZ, S, b0, F, b1, a1, b2, b3, b4, b5, b6, T int32
	var e3, e4, G, b7, b8, b9, ca, cb, cc, a2, cd, e5, a3, e6, U, ce int32
	var cf, e7, e8, e9, cg, n, fa, ch, fb, ci, fc, fd, g, cj, ck, fe int32
	var ff, aq, ar, cl, cm, cn, co, V, H, cp, cq, fg, fh, v, cr, cs int32
	var ct, cu, cv, cw, cx, cy, fi, W, X, cz, as, cA, cB, cC, cD, cE int32
	var cF, cG, I, J, K, cH, cI, Y, Z, aa, o, at, cJ, cK, cL, au int32
	var cM, cN, cO, av, cP, cQ, cR, cS, fj, w, q, fk, cT, fl, fm, fn int32
	var fo, fp, a4, cU, a5, cV, fq, cW, a6, cX, fr, fs, a7, cY, e, cZ int32
	var c0, ft, a8, fu, ab, c1, c2, fv, fw, fx, c3, d, c4, r, fy, fz int32
	var c5, c6, x, fA, fB, fC, c7, c8, fD, fE, a9, ba, c9, da, db, dc int32
	var ac, dd, L, de, df, fF, fG, ad, dg, dh, di, dj, dk, dl, ae, dm int32
	var dn, aw, do, y, z, A, af, ax, dp, dq, dr, ds, dt, du, dv, p int32
	var bb, fH, dw, dx, bc, dy, ag, dz, bd, dA, ah, dB, ai, dC, dD, dE int32
	var ay, dF, dG, dH, dI, dJ, dK, N, az, aA, fI, fJ, aB, dL, dM, dN int32
	var dO, dP, dQ, be, aj, dR, aC, dS, dT, dU, dV, dW, dX, aD, dY, dZ int32
	var aE, d0, d1, aF, d2, d3, d4, B, s, d5, d6, aG, d7, d8, aH, d9 int32
	var ea, ak, aI, fK, fL, fM, aJ, eb, ec, aK, ed, ee, ef, al int32
	var fN int64
	_, _, _ = em, fJ, fM
	eg = m.G0
	b = eg - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bf = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eh
	fN = *(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fN
	if l3 == 0 {
		goto R
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto b
	}
	if am == 0 {
		goto R
	}
	bg = l1 + l2<<2
	switch l2 {
	case 0:
		goto az
	case 1:
		goto S
	case 2:
		goto aA
	default:
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 67410
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an + 27635
	ek = m.G15
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, an+124861, b)
	a = m.M
c:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aK == 0 {
		goto m
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ed {
		goto m
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ee
	if ee != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
m:
	ef = m.G1
	Fn9657(m, ef+67304, 2485, ef+2429)
	a = m.M
	al = 0
d:
	m.G0 = b + 112
	return al
b:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aJ == 0 {
		goto c
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eb {
		goto c
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ec
	if ec != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI + 67410
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aI + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aI + 27635
	fK = m.G15
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_Format(m, fL, aI+124861, b+32)
	a = m.M
	goto b
aC:
	ak = C + 2
	goto a
aD:
	ak = C + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bq + 1
aE:
	br = b + 68
	O = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(O)+92))
	aS = eu
aF:
	t = *(*int32)(unsafe.Add(a, uint32(aS)))
	if t == 0 {
		goto aG
	}
	ev = m.G5
	if t != ev {
		goto aH
	}
aG:
	bs = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if bs != 0 {
		aS = bs
		goto aF
	}
	aT = 0
	aV = aT
	h = aT
	i = aT
aI:
	bv = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[301])))
	aW = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[302])))
	ey = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, ex, aW, ey)
	a = m.M
	if P == 0 {
		goto aJ
	}
	bw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bw {
		j = P
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bw + 1
	j = P
T:
	eC = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[303])))
	eD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(eD)+72))
	if bA == 0 {
		goto aK
	}
	eE = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, j, bz)
	a = m.M
	u = eE
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	if u != 0 {
		goto aM
	}
	I = j
	J = c
	K = 2496
n:
	cH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cH {
		Y = J
		Z = K
		goto f
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cI
	if cI != 0 {
		Y = J
		Z = K
		goto f
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	Y = J
	Z = K
f:
	aa = Y
	o = Z
g:
	at = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if at == 0 {
		goto o
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cJ {
		goto o
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cK
	if cK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
o:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cL
	au = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if au == cL {
		goto p
	}
	cM = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cM {
		goto p
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cN
	if cN != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
p:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cO
	av = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if av == cO {
		goto q
	}
	cP = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cP {
		goto q
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cQ
	if cQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
q:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(O)+88))
	fj = m.G9
	if cS == cR {
		aj = o
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	q = *(*int32)(unsafe.Add(a, uint32(fj)))
	if w == q {
		goto r
	}
	fk = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(fk)+84))
	if cT&67108864 == 0 {
		goto aN
	}
	fl = Fn9856(m, w, q)
	a = m.M
	a7 = fl
U:
	if a7 == 0 {
		aj = o
		goto h
	}
r:
	cY = m.G1
	Fn9657(m, cY+67304, o, cY+2429)
	a = m.M
	Fn9774(m, O, b+108, b+104, b+100)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cZ {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cZ + 1
aO:
	c0 = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[301])))
	a8 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[304])))
	fu = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, ft, a8, fu)
	a = m.M
	if ab == 0 {
		goto aP
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c1 {
		d = ab
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = c1 + 1
	d = ab
V:
	c4 = 0
	r = m.Env.PyDict_New(m)
	a = m.M
	if r != 0 {
		goto aQ
	}
	y = d
	z = 0
	A = c4
s:
	af = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ax
	if y == ax {
		goto t
	}
	dp = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dp {
		goto t
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dq
	if dq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
t:
	if z == 0 {
		goto u
	}
	dr = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dr {
		goto u
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ds
	if ds != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	if A == 0 {
		goto v
	}
	dt = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dt {
		goto v
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = du
	if du != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	dv = *(*int32)(unsafe.Add(a, uint32(af)+92))
	p = *(*int32)(unsafe.Add(a, uint32(dv)))
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(dv))) = bb
	if p == bb {
		goto aR
	}
	fH = m.G5
	if p != fH {
		goto aS
	}
aR:
	if p == 0 {
		goto w
	}
	dw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dw {
		goto w
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dx
	if dx != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	dA = 0
	ah = dA
	dB = bb
	ai = dA
aT:
	Fn9774(m, af, b+96, b+92, b+88)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dC {
		goto W
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dD
	if dD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	dE = *(*int32)(unsafe.Add(a, uint32(af)+92))
	ay = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dB
	if ay == 0 {
		goto x
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dF {
		goto x
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dG
	if dG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
x:
	if ai == 0 {
		goto y
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dH {
		goto y
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dI
	if dI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
y:
	if ah == 0 {
		goto z
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dJ {
		goto z
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dK
	if dK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
z:
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	az = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aA == 0 {
		goto X
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	if fI == N {
		goto X
	}
	fJ = m.Env.PyException_SetTraceback(m, aA, N)
	a = m.M
X:
	aB = *(*int32)(unsafe.Add(a, uint32(af)+88))
	*(*int32)(unsafe.Add(a, uint32(af)+88)) = aA
	if aB == 0 {
		goto A
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dL {
		goto A
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dM
	if dM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
A:
	if az == 0 {
		goto B
	}
	dN = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dN {
		goto B
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dO
	if dO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
B:
	if N == 0 {
		goto C
	}
	dP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dP {
		goto C
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dQ
	if dQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
C:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = be
	aj = 2506
h:
	dR = *(*int32)(unsafe.Add(a, uint32(O)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = aV
	if aC == 0 {
		goto D
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dS {
		goto D
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dT
	if dT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
D:
	if h == 0 {
		goto E
	}
	dU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dU {
		goto E
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dV
	if dV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	if i == 0 {
		goto F
	}
	dW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dW {
		goto F
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dX
	if dX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aD == 0 {
		goto G
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dY {
		goto G
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dZ
	if dZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
G:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aE == 0 {
		goto H
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d0 {
		goto H
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d1
	if d1 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
H:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aF == 0 {
		goto I
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d2 {
		goto I
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = d3
	if d3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
I:
	d4 = m.G1
	Fn9657(m, d4+67304, aj, d4+2429)
	a = m.M
	B = aa
	s = 0
i:
	d5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d5 {
		goto Y
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d6
	if d6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Y:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aG == 0 {
		goto J
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d7 {
		goto J
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d8
	if d8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
J:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aH == 0 {
		al = s
		goto d
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d9 {
		al = s
		goto d
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ea
	if ea != 0 {
		al = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	al = s
	goto d
Z:
	bl = (2 - l2) & 3
	if bl == 0 {
		aR = l2
		goto aU
	}
	aP = l2
	aQ = b + 56 + l2<<2
	bm = bl
aV:
	ep = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if ep == 0 {
		ak = aP
		goto a
	}
	bn = aP + 1
	bo = bm + -1
	if bo != 0 {
		aP = bn
		aQ = aQ + 4
		bm = bo
		goto aV
	}
	aR = bn
aU:
	if uint32(l2+1) < 3 {
		goto e
	}
	C = aR
	D = b + 56 + aR<<2
aW:
	eq = *(*int32)(unsafe.Add(a, uint32(D)))
	if eq == 0 {
		ak = C
		goto a
	}
	er = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if er != 0 {
		goto aX
	}
	ak = C + 1
	goto a
az:
	en = m.G1
	eo = Fn9762(m, l3, bg, b+64, b+56, l2, am, en+67410)
	a = m.M
	if eo < 0 {
		goto b
	}
	goto Z
R:
	if l2 != 2 {
		goto aB
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bj {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bj + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bk {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bk + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aO
	goto e
S:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bi {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bi + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aM
	ei = m.G1
	ej = Fn9762(m, l3, bg, b+64, b+56, l2, am, ei+67410)
	a = m.M
	if ej < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto Z
aA:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bh {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bh + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aL
	goto S
aX:
	es = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if es == 0 {
		goto aC
	}
	et = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if et == 0 {
		goto aD
	}
	bp = C + 4
	if bp != 2 {
		C = bp
		D = D + 16
		goto aW
	}
	goto e
aH:
	bt = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bt {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bt + 1
a2:
	aU = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bu {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bu + 1
a3:
	ew = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	aV = t
	h = aU
	i = ew
	goto aI
aa:
	aa = c
	o = 2496
	goto g
aJ:
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto a4
	}
	ez = m.G22
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_GivenExceptionMatches(m, bx, eA)
	a = m.M
	if eB == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a4:
	by = Fn9660(m, aW)
	a = m.M
	if by == 0 {
		goto aa
	}
	j = by
	goto T
aK:
	eF = m.Env.PyObject_GetAttr(m, j, bz)
	a = m.M
	u = eF
	goto aL
aM:
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bB {
		goto ab
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bC
	if bC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ab:
	bD = 2496
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[305])))
	k = m.Env.PyObject_RichCompare(m, u, eH, int32(5))
	a = m.M
	if k == 0 {
		Y = c
		Z = bD
		goto f
	}
	eI = m.G18
	if k == eI {
		goto ac
	}
	eJ = m.G17
	if k == eJ {
		goto ac
	}
	eK = m.G5
	if k != eK {
		goto a5
	}
ac:
	eL = m.G18
	aX = base.B2i32(k == eL)
a6:
	bE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bE {
		goto ad
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bF
	if bF != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ad:
	if aX < 0 {
		Y = c
		Z = bD
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bG {
		goto ae
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bH
	if bH != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ae:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bI
	if aX == bI {
		goto a7
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bJ {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ + 1
a8:
	bK = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[301])))
	aY = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[306])))
	eO = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, eN, aY, eO)
	a = m.M
	if Q == 0 {
		goto a9
	}
	bL = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bL {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bL + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	T = Q
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	G = m.Env.PyObject_VectorcallMethod(m, e4, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b7 {
		goto af
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b8
	if b8 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	b9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b9 {
		goto ag
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ca
	if ca != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if G != 0 {
		goto bc
	}
	aa = c
	o = 2501
	goto g
a5:
	eM = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	aX = eM
	goto a6
ah:
	cz = *(*int32)(unsafe.Add(a, uint32(O)+92))
	as = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = aV
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cA
	if as == cA {
		goto K
	}
	cB = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cB {
		goto K
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cC
	if cC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
K:
	if h == 0 {
		goto L
	}
	cD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cD {
		goto L
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cE
	if cE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	if i == 0 {
		B = W
		s = X
		goto i
	}
	cF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cF {
		B = W
		s = X
		goto i
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cG
	if cG != 0 {
		B = W
		s = X
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	B = W
	s = X
	goto i
a7:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bN
	bO = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[301])))
	a0 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[308])))
	eT = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, eS, a0, eT)
	a = m.M
	if R == bN {
		goto bd
	}
	bP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bP {
		l = R
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bP + 1
	l = R
ai:
	eX = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[309])))
	eY = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(eY)+72))
	if bT == 0 {
		goto be
	}
	eZ = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, l, bS)
	a = m.M
	f = eZ
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	if f != 0 {
		goto bg
	}
	I = l
	J = c
	K = 2504
	goto n
a9:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM == 0 {
		goto aj
	}
	eP = m.G22
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = m.Env.PyErr_GivenExceptionMatches(m, bM, eQ)
	a = m.M
	if eR != 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
bi:
	I = c
	J = c
	K = 2501
	goto n
aj:
	aZ = Fn9660(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aZ
	if aZ != 0 {
		T = aZ
		goto bb
	}
	goto bi
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
M:
	aa = c
	o = 2504
	goto g
bd:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto bj
	}
	eU = m.G22
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_GivenExceptionMatches(m, bQ, eV)
	a = m.M
	if eW == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bj:
	bR = Fn9660(m, a0)
	a = m.M
	if bR == 0 {
		goto M
	}
	l = bR
	goto ai
be:
	e0 = m.Env.PyObject_GetAttr(m, l, bS)
	a = m.M
	f = e0
	goto bf
bg:
	bU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bU {
		goto ak
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bV
	if bV != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ak:
	e1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e2 = m.G12
	if e1 == e2 {
		goto bk
	}
	S = f
	b0 = -2147483647
	F = 0
	b1 = br
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	a1 = Fn9643(m, S, b1, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a1
	if F == 0 {
		goto N
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b2 {
		goto N
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b3
	if b3 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b4 {
		goto al
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b5
	if b5 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
al:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b6
	if a1 == b6 {
		goto M
	}
	W = c
	X = a1
	goto ah
bk:
	ao = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bW {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bW + 1
bm:
	bX = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bX {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bX + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		goto am
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	if bZ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
am:
	S = ap
	b0 = 2
	F = ao
	b1 = b + 64
	goto bl
bc:
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cb {
		goto an
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cc
	if cc != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
an:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a2
	cd = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[301])))
	a3 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[308])))
	e6 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, e5, a3, e6)
	a = m.M
	if U == a2 {
		goto bo
	}
	ce = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ce {
		n = U
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ce + 1
	n = U
ao:
	fa = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[309])))
	fb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(fb)+72))
	if ci == 0 {
		goto bp
	}
	fc = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, n, ch)
	a = m.M
	g = fc
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	if g != 0 {
		goto br
	}
	I = n
	J = G
	K = 2502
	goto n
bs:
	fi = *(*int32)(unsafe.Add(a, uint32(b)+108))
	W = G
	X = fi
	goto ah
j:
	aa = G
	o = 2502
	goto g
bo:
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto bt
	}
	e7 = m.G22
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_GivenExceptionMatches(m, cf, e8)
	a = m.M
	if e9 == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bt:
	cg = Fn9660(m, a3)
	a = m.M
	if cg == 0 {
		goto j
	}
	n = cg
	goto ao
bp:
	fd = m.Env.PyObject_GetAttr(m, n, ch)
	a = m.M
	g = fd
	goto bq
br:
	cj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cj {
		goto ap
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ck
	if ck != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ap:
	fe = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ff = m.G12
	if fe == ff {
		goto bu
	}
	V = g
	H = 0
	cp = br
	cq = -2147483647
bv:
	fg = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fg
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	fh = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[310])))
	if v == 0 {
		goto j
	}
	cr = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cr {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cr + 1
bw:
	cs = m.Env.PyObject_Vectorcall(m, V, cp, cq, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cs
	if H == 0 {
		goto O
	}
	ct = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ct {
		goto O
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cu
	if cu != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cv {
		goto aq
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cw
	if cw != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aq:
	cx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cx {
		goto ar
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cy
	if cy != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if cs != 0 {
		goto bs
	}
	goto j
bu:
	aq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cl {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cl + 1
bx:
	cm = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cm {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cm + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	cn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cn {
		goto as
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = co
	if co != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
as:
	V = ar
	H = aq
	cp = b + 64
	cq = 2
	goto bv
aN:
	fm = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+84))
	if -1 < fn {
		goto k
	}
	if -1 < cT {
		goto k
	}
	fo = *(*int32)(unsafe.Add(a, uint32(w)+84))
	if fo&1073741824 == 0 {
		goto k
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(q)+87)))
	if fp&64 == 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(w)+172))
	if a4 == 0 {
		goto bz
	}
	cU = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if cU < 1 {
		aj = o
		goto h
	}
	a5 = a4 + 16
	cV = cU
bA:
	fq = *(*int32)(unsafe.Add(a, uint32(a5)))
	if fq == q {
		goto r
	}
	cW = cV + -1
	if cW == 0 {
		aj = o
		goto h
	}
	a5 = a5 + 4
	cV = cW
	goto bA
k:
	fs = m.Env.PyErr_GivenExceptionMatches(m, w, q)
	a = m.M
	a7 = fs
	goto U
bz:
	a6 = w
bB:
	if a6 == 0 {
		goto bC
	}
	cX = *(*int32)(unsafe.Add(a, uint32(a6)+128))
	if cX != q {
		a6 = cX
		goto bB
	}
	goto r
bC:
	fr = m.G24
	a7 = base.B2i32(q == fr)
	goto U
l:
	do = 0
	y = do
	z = do
	A = aw
	goto s
P:
	aw = 0
	goto l
aP:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto bD
	}
	fv = m.G22
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_GivenExceptionMatches(m, c2, fw)
	a = m.M
	if fx == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bD:
	c3 = Fn9660(m, a8)
	a = m.M
	if c3 == 0 {
		goto P
	}
	d = c3
	goto V
aQ:
	fy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fz = m.G27
	if fy != fz {
		goto bE
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c5 {
		x = e
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c5 + 1
	x = e
at:
	fA = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[311])))
	fC = m.Env.PyDict_SetItem(m, r, fB, x)
	a = m.M
	if 0 <= fC {
		goto bF
	}
	y = d
	z = r
	A = x
	goto s
bE:
	c6 = m.Env.PyObject_Str(m, e)
	a = m.M
	if c6 == 0 {
		y = d
		z = r
		A = c4
		goto s
	}
	x = c6
	goto at
bF:
	c7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c7 {
		goto au
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c8
	if c8 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
au:
	fD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fE = m.G12
	if fD == fE {
		goto bG
	}
	ac = d
	dd = b + 64 | 4
	L = 0
	de = -2147483645
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	df = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fG
	ad = Fn9643(m, ac, dd, de)
	a = m.M
	if L == 0 {
		goto Q
	}
	dg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dg {
		goto Q
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dh
	if dh != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Q:
	di = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < di {
		goto av
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dj
	if dj != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
av:
	dk = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dk {
		goto aw
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dl
	if dl != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aw:
	if ad == 0 {
		goto P
	}
	ae = 0
	Fn9698(m, ad, ae, ae)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dm {
		aw = ae
		goto l
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dn
	if dn != 0 {
		aw = ae
		goto l
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	aw = ae
	goto l
bG:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < c9 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = c9 + 1
bI:
	da = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < da {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = da + 1
bJ:
	db = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < db {
		goto ax
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dc
	if dc != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ax:
	ac = a9
	dd = b + 64
	L = ba
	de = 4
	goto bH
aS:
	bc = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dy {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = dy + 1
bK:
	ag = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if ag != 0 {
		goto bL
	}
	bd = 0
ay:
	ah = bd
	dB = p
	ai = bc
	goto aT
bL:
	dz = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dz {
		bd = ag
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dz + 1
	bd = ag
	goto ay
}
func Fn10454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b3, ff, b, fg, a8, a9, b4, fh, fi, t, aE, fj, fk, fl, aF, b5 int32
	var i, fm, aG, fn, fo, fp, b6, b7, b8, aH, b9, fq, ca, cb, u, fr int32
	var fs, cc, cd, ce, cf, cg, ch, ci, cj, ft, fu, fv, fw, fx, fy, fz int32
	var j, ck, aI, cl, fA, cm, cn, v, fB, fC, co, cp, cq, cr, aJ, fD int32
	var fE, r, fF, fG, ba, bb, cs, ct, cu, cv, cw, F, aK, cx, cy, fH int32
	var w, cz, Y, cA, cB, cC, cD, cE, cF, cG, bc, cH, cI, x, cJ, fI int32
	var Z, fJ, fK, fL, fM, fN, d, cK, cL, cM, cN, cO, fO, fP, cP, cQ int32
	var aL, cR, fQ, bd, aM, cS, fR, cT, be, cU, aa, aN, cV, bf, cW, cX int32
	var cY, ab, fS, fT, fU, fV, bg, cZ, c0, c1, fW, fX, fY, aO, c2, aP int32
	var c3, bh, c4, c5, c6, bi, c7, ac, ad, ae, c8, c9, e, da, db, fZ int32
	var f0, aQ, G, dc, f1, H, f2, af, f3, f4, dd, de, df, dg, dh, di int32
	var l, n, o, dj, f5, bj, f6, ag, dk, dl, f7, f8, f9, dm, g, dn int32
	var ga, bk, gb, ah, do, dp, gc, gd, ge, dq, k, dr, ds, ai, gf, gg int32
	var bl, bm, dt, du, dv, dw, I, aj, dx, dy, ak, dz, dA, dB, dC, dD int32
	var dE, gh, gi, bn, bo, dF, dG, dH, dI, J, dJ, al, dK, dL, dM, dN int32
	var dO, dP, dQ, dR, dS, dT, bp, bq, br, dU, dV, gj, gk, gl, gm, gn int32
	var bs, bt, bu, aR, bv, bw, y, dW, gp, am, gq, gr, gs, gt, gu, c int32
	var dX, dY, dZ, gv, gw, d0, d1, aS, d2, gx, bx, aT, d3, gy, d4, by int32
	var d5, an, aU, d6, d7, d8, h, d9, ea, ao, gz, gA, gB, gC, bz, eb int32
	var ec, ed, gD, gE, gF, aV, ee, aW, ef, bA, eg, eh, ei, bB, ej, ap int32
	var aq, ar, ek, el, f, em, en, gG, eo, gH, aX, K, gI, L, gJ, as int32
	var gK, gL, ep, eq, er, es, et, eu, z, A, B, ev, gM, bC, gN, at int32
	var ew, ex, gO, gP, gQ, ey, p, gR, gS, bD, bE, ez, eA, eB, eC, au int32
	var eD, N, eE, gT, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, bF, bG int32
	var bH, eP, eQ, gU, gV, gW, gX, gY, O, P, Q, eR, av, bI, bJ, bK int32
	var bL, eS, eT, bM, bN, bO, bP, bQ, aY, aZ, a0, a1, a2, eU, eV, aw int32
	var ax, ay, az, a3, a4, a5, a6, eW, eX, R, S, T, q, bR, aA, bS int32
	var bT, bU, bV, bW, eY, eZ, bX, bY, aB, bZ, aC, e0, e1, e2, e3, e4 int32
	var e5, b0, U, V, W, X, e6, e7, C, D, E, e8, e9, fa, fb, s int32
	var a7, fc, fd, fe, aD int32
	var gZ, b1, b2 int64
	_, _, _, _, _, _, _, _, _, _, _ = fl, fp, fr, fx, fB, fV, fY, gn, gC, gF, gY
	b3 = 0
	ff = m.G0
	b = ff - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b3
	fg = m.G1
	gZ = *(*int64)(unsafe.Add(a, uint32(fg)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gZ
	if l3 == b3 {
		goto D
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a8 < 0 {
		goto b
	}
	if a8 == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aG + 65130
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aG + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aG + 125320
	fn = m.G15
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_Format(m, fo, aG+124861, b+112)
	a = m.M
b:
	fe = m.G1
	Fn10282(m, fe+65112, 208, fe+2765)
	a = m.M
	aD = 0
h:
	m.G0 = b + 208
	return aD
d:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if a7 == 0 {
		aD = s
		goto h
	}
	fc = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fc {
		aD = s
		goto h
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fd
	if fd != 0 {
		aD = s
		goto h
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	aD = s
	goto h
i:
	if C == 0 {
		goto l
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < e8 {
		goto l
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = e9
	if e9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	if E == 0 {
		s = D
		goto d
	}
	fa = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fa {
		s = D
		goto d
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fb
	if fb != 0 {
		s = D
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	s = D
	goto d
j:
	e6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e6 {
		C = V
		D = W
		E = X
		goto i
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e7
	if e7 != 0 {
		C = V
		D = W
		E = X
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	C = V
	D = W
	E = X
	goto i
F:
	if aC == 0 {
		goto m
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < e1 {
		goto m
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = e2
	if e2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
m:
	if aB == 0 {
		goto n
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < e3 {
		goto n
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = e4
	if e4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
n:
	e5 = m.G1
	Fn10282(m, e5+65112, e0, e5+2765)
	a = m.M
	b0 = 0
	if bX == b0 {
		C = bY
		D = b0
		E = bZ
		goto i
	}
	U = bX
	V = bY
	W = b0
	X = bZ
	goto j
o:
	eY = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eY {
		goto G
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eZ
	if eZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
G:
	bX = bR
	bY = bV
	aB = bS
	bZ = bW
	aC = bT
	e0 = bU
	goto F
e:
	q = 0
	if R == q {
		bX = q
		bY = q
		aB = q
		bZ = q
		aC = S
		e0 = T
		goto F
	}
	bR = q
	aA = R
	bS = q
	bT = S
	bU = T
	bV = q
	bW = q
	goto o
H:
	eW = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eW {
		R = a4
		S = a5
		T = a6
		goto e
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eX
	if eX != 0 {
		R = a4
		S = a5
		T = a6
		goto e
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	R = a4
	S = a5
	T = a6
	goto e
k:
	if aw == 0 {
		R = ax
		S = ay
		T = az
		goto e
	}
	a3 = aw
	a4 = ax
	a5 = ay
	a6 = az
	goto H
I:
	eU = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eU {
		aw = aZ
		ax = a0
		ay = a1
		az = a2
		goto k
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eV
	if eV != 0 {
		aw = aZ
		ax = a0
		ay = a1
		az = a2
		goto k
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	aw = aZ
	ax = a0
	ay = a1
	az = a2
	goto k
J:
	if bM == 0 {
		aw = bN
		ax = bO
		ay = bP
		az = bQ
		goto k
	}
	aY = bM
	aZ = bN
	a0 = bO
	a1 = bP
	a2 = bQ
	goto I
p:
	eS = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eS {
		goto K
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eT
	if eT != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
K:
	bM = bK
	bN = 0
	bO = bI
	bP = bJ
	bQ = bL
	goto J
c:
	eR = 0
	av = O
	bI = eR
	bJ = eR
	bK = P
	bL = Q
	goto p
q:
	eP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eP {
		goto L
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eQ
	if eQ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	gU = Fn10292(m)
	a = m.M
	if gU != 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bG
	gV = m.G1
	gW = m.G9
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_Format(m, gX, gV+53039, b+96)
	a = m.M
ax:
	bM = K
	bN = bF
	bO = 0
	bP = 0
	bQ = 213
	goto J
M:
	eO = m.G1
	Fn10282(m, eO+65112, eM, eO+2765)
	a = m.M
	U = eK
	V = eL
	W = 0
	X = eN
	goto j
f:
	ev = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[315])))
	bC = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[316])))
	gN = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, gM, bC, gN)
	a = m.M
	if at == 0 {
		goto ay
	}
	ew = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ew {
		p = at
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = ew + 1
	p = at
N:
	gR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gS = m.G12
	if gR == gS {
		goto az
	}
	au = p
	eD = b + 176 | 4
	N = 0
	eE = -2147483644
aA:
	gT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gT
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = N
	eF = Fn10275(m, au, eD, eE)
	a = m.M
	if N == 0 {
		goto r
	}
	eG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eG {
		goto r
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eH
	if eH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
r:
	eI = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eI {
		goto O
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eJ
	if eJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
O:
	if eF == 0 {
		goto s
	}
	U = z
	V = A
	W = eF
	X = B
	goto j
P:
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
	z = er
	A = es
	B = eu
	goto f
aB:
	em = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < em {
		goto Q
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = en
	if en != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	gG = m.G1
	eo = 0
	gH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(gH)+112))
	K = m.T0[aX].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if K != 0 {
		goto aC
	}
	bF = eo
	bG = gG + 27635
	bH = 0
	goto q
R:
	O = c
	P = 0
	Q = 213
	goto c
aD:
	f = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if f != 0 {
		goto aB
	}
	goto R
t:
	ek = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ek {
		z = ap
		A = aq
		B = ar
		goto f
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = el
	if el == 0 {
		er = ap
		es = aq
		et = c
		eu = ar
		goto P
	}
	z = ap
	A = aq
	B = ar
	goto f
S:
	*(*int32)(unsafe.Add(a, uint32(bB))) = ej + 1
	ap = eh
	aq = ei
	ar = bB
	goto t
aE:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ee = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ee {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = ee + 1
aF:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ef = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ef {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = ef + 1
aG:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eg = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741824 <= eg {
		ap = aV
		aq = aW
		ar = bA
		goto t
	}
	eh = aV
	ei = aW
	bB = bA
	ej = eg
	goto S
T:
	if ao < 4 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 3
	gz = m.G1
	gA = m.G9
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = m.Env.PyErr_Format(m, gB, gz+124945, b+64)
	a = m.M
	goto R
aI:
	ea = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ea == 3 {
		goto aE
	}
	ao = ea
	goto T
a:
	d9 = m.G1
	Fn10282(m, d9+65112, h, d9+2765)
	a = m.M
	s = 0
	goto d
u:
	aU = 213
	d6 = m.G1
	Fn10282(m, d6+34321, aU, d6+2765)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < d7 {
		h = aU
		goto a
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = d8
	if d8 != 0 {
		h = aU
		goto a
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	h = aU
	goto a
U:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = i
	dW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dW {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dW + 1
aJ:
	gp = m.G2
	am = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[317])))
	gr = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[318])))
	gs = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[319])))
	gt = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[320])))
	gu = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[321])))
	c = Fn10433(m, gq, gp+5703, gr, y, gs, gt, gu)
	a = m.M
	if c == 0 {
		an = y
		goto u
	}
	dX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dX {
		goto V
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dY
	if dY != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
V:
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gv = m.G13
	if dZ == gv {
		goto aI
	}
	gw = m.G14
	if dZ != gw {
		goto aD
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d0 != 3 {
		ao = d0
		goto T
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < d2 {
		bx = d1
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = d2 + 1
	gx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bx = gx
aK:
	aT = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < d3 {
		d4 = bx
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = d3 + 1
	gy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d4 = gy
aL:
	by = *(*int32)(unsafe.Add(a, uint32(d4)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(by)))
	if d5 <= 1073741823 {
		eh = aS
		ei = aT
		bB = by
		ej = d5
		goto S
	}
	ap = aS
	aq = aT
	ar = by
	goto t
aM:
	cg = m.Env.PyObject_Size(m, i)
	a = m.M
	if cg == 4 {
		goto aN
	}
	if cg != -1 {
		goto aO
	}
	h = 215
	goto a
aP:
	b8 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[322])))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[323])))
	if b9 < 1 {
		goto W
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	if fq != 28 {
		goto W
	}
	ca = m.G1
	cb = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[323]))) = cb
	u = *(*int32)(unsafe.Add(a, uint32(ca+1051076+cb<<2)+3208))
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 0
	b1 = 0
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = b1
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = b1
	*(*int64)(unsafe.Add(a, uint32(u))) = b1
	fr = m.Env.PyObject_Init(m, u, aH)
	a = m.M
	m.Env.PyObject_GC_Track(m, u)
	a = m.M
	y = u
	goto U
aQ:
	if t == 0 {
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b6 {
		goto b
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b7
	if b7 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
v:
	fm = m.Env.PyObject_Size(m, i)
	a = m.M
	switch fm + 1 {
	case 0:
		h = 212
		goto a
	default:
		goto aM
	case 4:
		goto aP
	}
D:
	if l2 != 1 {
		goto aw
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < b5 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = b5 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aF
	i = aF
	goto v
E:
	fh = m.G1
	fi = Fn10416(m, l3, l1+l2<<2, b+176, b+172, l2, a8, fh+65130)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if fi < 0 {
		goto aQ
	}
	if l2 != 0 {
		i = t
		goto v
	}
	if t != 0 {
		i = t
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aE + 65130
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aE + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aE + 125320
	fj = m.G15
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_Format(m, fk, aE+124861, b+144)
	a = m.M
	goto b
av:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b4 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < b4 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = b4 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a9
	goto E
W:
	fs = *(*int32)(unsafe.Add(a, uint32(aH)+152))
	cc = m.T0[fs].(func(*base.Module, int32, int32) int32)(m, aH, 0)
	a = m.M
	if cc != 0 {
		y = cc
		goto U
	}
	cd = m.G5
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ce {
		an = cd
		goto u
	}
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(cf))) = ce + 1
	an = cf
	goto u
w:
	a3 = d
	a4 = bv
	a5 = 0
	a6 = bw
	goto H
X:
	aR = 0
	if bs == aR {
		R = bt
		S = aR
		T = bu
		goto e
	}
	av = bs
	bI = bt
	bJ = aR
	bK = aR
	bL = bu
	goto p
x:
	dU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dU {
		goto Y
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dV
	if dV != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Y:
	gj = Fn10292(m)
	a = m.M
	if gj != 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bp
	gk = m.G1
	gl = m.G9
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = m.Env.PyErr_Format(m, gm, gk+53039, b+48)
	a = m.M
aT:
	bs = G
	bt = br
	bu = 216
	goto X
g:
	dj = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[315])))
	bj = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[316])))
	f6 = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, f5, bj, f6)
	a = m.M
	if ag == 0 {
		goto aU
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dk {
		g = ag
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dk + 1
	g = ag
Z:
	dn = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[315])))
	bk = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[324])))
	gb = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, ga, bk, gb)
	a = m.M
	if ah == 0 {
		goto aV
	}
	do = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < do {
		k = ah
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = do + 1
	k = ah
aa:
	dr = 0
	ds = 217
	ai = Fn10411(m, i, 3, dr)
	a = m.M
	if ai != 0 {
		goto aW
	}
	bR = l
	aA = g
	bS = k
	bT = dr
	bU = ds
	bV = o
	bW = n
	goto o
ab:
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
	l = dg
	n = dh
	o = di
	goto g
aX:
	da = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < da {
		goto ac
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = db
	if db != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ac:
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(f0)+112))
	G = m.T0[aQ].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if G != 0 {
		goto aY
	}
	dc = 0
	bp = fZ + 27635
	bq = dc
	br = dc
	goto x
ad:
	bv = 0
	bw = 216
	goto w
aZ:
	e = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if e != 0 {
		goto aX
	}
	goto ad
y:
	c8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c8 {
		l = ac
		n = ad
		o = ae
		goto g
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c9
	if c9 == 0 {
		df = d
		dg = ac
		dh = ad
		di = ae
		goto ab
	}
	l = ac
	n = ad
	o = ae
	goto g
ae:
	*(*int32)(unsafe.Add(a, uint32(bi))) = c6 + 1
	ac = c5
	ad = bi
	ae = c7
	goto y
a0:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < c2 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = c2 + 1
a1:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c3 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < c3 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = c3 + 1
a2:
	bh = *(*int32)(unsafe.Add(a, uint32(d)+24))
	c4 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741824 <= c4 {
		ac = aO
		ad = bh
		ae = aP
		goto y
	}
	c5 = aO
	c6 = c4
	bi = bh
	c7 = aP
	goto ae
af:
	if ab < 4 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3
	fS = m.G1
	fT = m.G9
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_Format(m, fU, fS+124945, b+16)
	a = m.M
	goto ad
a4:
	cY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cY == 3 {
		goto a0
	}
	ab = cY
	goto af
z:
	aN = 216
	cV = m.G1
	Fn10282(m, cV+34321, aN, cV+2765)
	a = m.M
	bf = 0
	cW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cW {
		O = j
		P = bf
		Q = aN
		goto c
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cX
	if cX != 0 {
		O = j
		P = bf
		Q = aN
		goto c
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	O = j
	P = bf
	Q = aN
	goto c
ag:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = j
	cJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cJ {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cJ + 1
a5:
	fI = m.G2
	Z = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[317])))
	fK = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[325])))
	fL = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[319])))
	fM = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[320])))
	fN = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[321])))
	d = Fn10433(m, fJ, fI+5702, fK, x, fL, fM, fN)
	a = m.M
	if d == 0 {
		aa = x
		goto z
	}
	cK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cK {
		goto ah
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cL
	if cL != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ah:
	cM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cM {
		goto ai
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cN
	if cN != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ai:
	cO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fO = m.G13
	if cO == fO {
		goto a4
	}
	fP = m.G14
	if cO != fP {
		goto aZ
	}
	cP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cP != 3 {
		ab = cP
		goto af
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cR {
		bd = cQ
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cR + 1
	fQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bd = fQ
a6:
	aM = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cS {
		cT = bd
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cS + 1
	fR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cT = fR
a7:
	be = *(*int32)(unsafe.Add(a, uint32(cT)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(be)))
	if cU <= 1073741823 {
		c5 = aL
		c6 = cU
		bi = be
		c7 = aM
		goto ae
	}
	ac = aL
	ad = be
	ae = aM
	goto y
aO:
	aJ = 219
	fD = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[326])))
	r = Fn10268(m, fE)
	a = m.M
	if r == 0 {
		h = aJ
		goto a
	}
	fF = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fG = m.G12
	if fF == fG {
		goto a8
	}
	cw = b + 180
	F = r
	aK = 0
	cx = -2147483648
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aK
	cy = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fH
	w = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[328])))
	if w == 0 {
		cF = F
		cG = aK
		goto ba
	}
	cz = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cz {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cz + 1
bb:
	Y = m.Env.PyObject_Vectorcall(m, F, cw, cx, w)
	a = m.M
	Fn10248(m, aK)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cA {
		goto aj
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cB
	if cB != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aj:
	cC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cC {
		goto ak
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cD
	if cD != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ak:
	if Y != 0 {
		goto bc
	}
	cE = 0
	cF = cE
	cG = cE
ba:
	bs = cF
	bt = cG
	bu = 219
	goto X
aN:
	ch = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+56))
	if ci == 0 {
		goto bd
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	if cj != 0 {
		goto be
	}
bd:
	ft = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = ft
	fu = m.G1
	fv = m.G15
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_Format(m, fw, fu+65850, b)
	a = m.M
	h = 216
	goto a
be:
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[329])))
	j = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, i, fz)
	a = m.M
	if j == 0 {
		h = 216
		goto a
	}
	ck = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[330])))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[331])))
	if cl < 1 {
		goto bf
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	if fA == 28 {
		cm = m.G1
		cn = cl + -1
		*(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[331]))) = cn
		v = *(*int32)(unsafe.Add(a, uint32(cm+1051076+cn<<2)+3244))
		*(*int32)(unsafe.Add(a, uint32(v)+24)) = 0
		b2 = 0
		*(*int64)(unsafe.Add(a, uint32(v)+16)) = b2
		*(*int64)(unsafe.Add(a, uint32(v)+8)) = b2
		*(*int64)(unsafe.Add(a, uint32(v))) = b2
		fB = m.Env.PyObject_Init(m, v, aI)
		a = m.M
		m.Env.PyObject_GC_Track(m, v)
		a = m.M
		x = v
		goto ag
	}
bf:
	fC = *(*int32)(unsafe.Add(a, uint32(aI)+152))
	co = m.T0[fC].(func(*base.Module, int32, int32) int32)(m, aI, 0)
	a = m.M
	if co != 0 {
		x = co
		goto ag
	}
	cp = m.G5
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < cq {
		aa = cp
		goto z
	}
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(cr))) = cq + 1
	aa = cr
	goto z
a8:
	ba = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cs {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cs + 1
bg:
	ct = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ct {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ct + 1
bh:
	cu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cu {
		goto al
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cv
	if cv != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
al:
	cw = b + 176
	F = ba
	aK = bb
	cx = 1
	goto a9
bc:
	bc = 0
	Fn10320(m, Y, bc, bc, bc)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cH {
		h = aJ
		goto a
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cI
	if cI != 0 {
		h = aJ
		goto a
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	h = aJ
	goto a
a3:
	bg = 0
	cZ = 216
	if ab < bg {
		bv = bg
		bw = cZ
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab
	c0 = m.G1
	if ab == 1 {
		goto bi
	}
	c1 = 27635
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c0 + c1
	fW = m.G9
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = m.Env.PyErr_Format(m, fX, c0+53039, b+32)
	a = m.M
	bv = bg
	bw = cZ
	goto w
bi:
	c1 = 125320
	goto bj
aY:
	f1 = m.G1
	H = m.T0[aQ].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if H == 0 {
		bp = f1 + 125320
		bq = 1
		br = 0
		goto x
	}
	f2 = m.G1
	af = m.T0[aQ].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if af == 0 {
		bp = f2 + 27635
		bq = 2
		br = H
		goto x
	}
	f3 = m.T0[aQ].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	f4 = Fn10440(m, f3, 3)
	a = m.M
	if !(0 <= f4) {
		av = G
		bI = H
		bJ = e
		bK = af
		bL = 216
		goto p
	}
	dd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dd {
		l = G
		n = af
		o = H
		goto g
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = de
	if de != 0 {
		l = G
		n = af
		o = H
		goto g
	}
	df = e
	dg = G
	dh = af
	di = H
	goto ab
A:
	eK = l
	eL = o
	eM = 217
	eN = n
	goto M
aU:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto bk
	}
	f7 = m.G22
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = m.Env.PyErr_GivenExceptionMatches(m, dl, f8)
	a = m.M
	if f9 == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	dm = Fn10285(m, bj)
	a = m.M
	if dm == 0 {
		goto A
	}
	g = dm
	goto Z
am:
	bR = l
	aA = g
	bS = dS
	bT = 0
	bU = dT
	bV = o
	bW = n
	goto o
an:
	dS = 0
	dT = 217
	goto am
aV:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto bl
	}
	gc = m.G22
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_GivenExceptionMatches(m, dp, gd)
	a = m.M
	if ge == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	dq = Fn10285(m, bk)
	a = m.M
	if dq == 0 {
		goto an
	}
	k = dq
	goto aa
aW:
	gf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gg = m.G12
	if gf == gg {
		goto bm
	}
	I = 0
	aj = k
	dx = b + 180
	dy = -2147483647
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = I
	ak = Fn10275(m, aj, dx, dy)
	a = m.M
	if I == 0 {
		goto B
	}
	dz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dz {
		goto B
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dA
	if dA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
B:
	dB = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dB {
		goto ao
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dC
	if dC != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ao:
	dD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dD {
		goto ap
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dE
	if dE != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ap:
	if ak != 0 {
		goto bo
	}
	dS = 0
	dT = ds
	goto am
bm:
	bl = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dt {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dt + 1
bp:
	du = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < du {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = du + 1
bq:
	dv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dv {
		goto aq
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dw
	if dw != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aq:
	I = bm
	aj = bl
	dx = b + 176
	dy = 2
	goto bn
bo:
	gh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gi = m.G12
	if gh == gi {
		goto br
	}
	J = 0
	dJ = b + 176 | 4
	al = g
	dK = -2147483644
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = J
	dL = Fn10275(m, al, dJ, dK)
	a = m.M
	if J == 0 {
		goto C
	}
	dM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dM {
		goto C
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dN
	if dN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
C:
	dO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dO {
		goto ar
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dP
	if dP != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ar:
	dQ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dQ {
		goto as
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dR
	if dR != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
as:
	if dL == 0 {
		goto A
	}
	U = l
	V = o
	W = dL
	X = n
	goto j
br:
	bn = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dF {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = dF + 1
bt:
	dG = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dG {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = dG + 1
bu:
	dH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dH {
		goto at
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dI
	if dI != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
at:
	J = bo
	dJ = b + 176
	al = bn
	dK = 5
	goto bs
aH:
	bz = 0
	eb = 213
	if ao < bz {
		O = c
		P = bz
		Q = eb
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	ec = m.G1
	if ao == 1 {
		goto bv
	}
	ed = 27635
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ec + ed
	gD = m.G9
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = m.Env.PyErr_Format(m, gE, ec+53039, b+80)
	a = m.M
	O = c
	P = bz
	Q = eb
	goto c
bv:
	ed = 125320
	goto bw
aC:
	gI = m.G1
	L = m.T0[aX].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if L == 0 {
		bF = eo
		bG = gI + 125320
		bH = 1
		goto q
	}
	gJ = m.G1
	as = m.T0[aX].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if as == 0 {
		bF = L
		bG = gJ + 27635
		bH = 2
		goto q
	}
	gK = m.T0[aX].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	gL = Fn10440(m, gK, 3)
	a = m.M
	if !(0 <= gL) {
		aY = K
		aZ = L
		a0 = as
		a1 = f
		a2 = 213
		goto I
	}
	ep = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ep {
		z = K
		A = L
		B = as
		goto f
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eq
	if eq != 0 {
		z = K
		A = L
		B = as
		goto f
	}
	er = K
	es = L
	et = f
	eu = as
	goto P
s:
	eK = z
	eL = A
	eM = 214
	eN = B
	goto M
ay:
	ex = m.Env.PyErr_Occurred(m)
	a = m.M
	if ex == 0 {
		goto bx
	}
	gO = m.G22
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_GivenExceptionMatches(m, ex, gP)
	a = m.M
	if gQ == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bx:
	ey = Fn10285(m, bC)
	a = m.M
	if ey == 0 {
		goto s
	}
	p = ey
	goto N
az:
	bD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ez {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = ez + 1
by:
	eA = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < eA {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = eA + 1
bz:
	eB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eB {
		goto au
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eC
	if eC != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
au:
	au = bD
	eD = b + 176
	N = bE
	eE = 5
	goto aA
}
