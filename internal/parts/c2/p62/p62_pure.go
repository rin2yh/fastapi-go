//go:build !arm64 && !amd64

package p62

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p61"
	"unsafe"
)

func Fn1472(m *base.Module) int32 {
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
	X = Fn1487(m, b+156, b+160, aS, aT, aU, c)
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
	Y = Fn1487(m, b+152, b+160, a2, a3, a4, c)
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
	Z = Fn1487(m, b+148, b+160, bc, bd, be, c)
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
	aa = Fn1487(m, b+144, b+160, bh, bi, bj, c)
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
	ab = Fn1487(m, b+140, b+160, br, bs, bt, c)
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
	ac = Fn1487(m, b+136, b+160, bx, by, bz, c)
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
	ad = Fn1487(m, b+132, b+160, bF, bG, bH, c)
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
	ae = Fn1487(m, b+128, b+160, bK, bL, bM, c)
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
	af = Fn1487(m, b+124, b+160, bP, bQ, bR, c)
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
	ag = Fn1487(m, b+120, b+160, bU, bV, bW, c)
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
	ah = Fn1487(m, b+116, b+160, b8, b9, ca, c)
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
	ai = Fn1487(m, b+112, b+160, ch, ci, cj, c)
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
	aj = Fn1487(m, b+108, b+160, cr, cs, ct, c)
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
	ak = Fn1487(m, b+104, b+160, cB, cC, cD, c)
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
	al = Fn1487(m, b+100, b+160, cL, cM, cN, c)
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
	am = Fn1487(m, b+96, b+160, cW, cX, cY, c)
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
	an = Fn1487(m, b+92, b+160, c7, c8, c9, c)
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
	ao = Fn1487(m, b+88, b+160, dh, di, dj, c)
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
	ap = Fn1487(m, b+84, b+160, ds, dt, du, c)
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
	aq = Fn1487(m, b+80, b+160, dB, dC, dD, c)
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
	ar = Fn1487(m, b+76, b+160, dJ, dK, dL, c)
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
	as = Fn1487(m, b+72, b+160, dT, dU, dV, c)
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
	at = Fn1487(m, b+68, b+160, d4, d5, d6, c)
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
	au = Fn1487(m, b+64, b+160, eg, eh, ei, c)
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
	av = Fn1487(m, b+60, b+160, es, et, eu, c)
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
	aw = Fn1487(m, b+56, b+160, eD, eE, eF, c)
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
	ax = Fn1487(m, b+52, b+160, eP, eQ, eR, c)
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
	ay = Fn1487(m, b+48, b+160, e1, e2, e3, c)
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
	az = Fn1487(m, b+44, b+160, fc, fd, fe, c)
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
	aA = Fn1487(m, b+40, b+160, fn, fo, fp, c)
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
	aB = Fn1487(m, b+36, b+160, fy, fz, fA, c)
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
	aC = Fn1487(m, b+32, b+160, fK, fL, fM, c)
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
	aD = Fn1487(m, b+28, b+160, fW, fX, fY, c)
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
	aE = Fn1487(m, b+24, b+160, f8, f9, ga, c)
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
	aF = Fn1487(m, b+20, b+160, gk, gl, gm, c)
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
	aG = Fn1487(m, b+16, b+160, gv, gw, gx, c)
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
	aI = Fn1487(m, b+12, b+160, gC, gD, gE, c)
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
	aJ = Fn1487(m, b+8, b+160, gH, gI, gJ, c)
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
	aK = Fn1487(m, b+4, b+160, gM, gN, gO, c)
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
func Fn1570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gg, b, aq, gh, ar, a7, bT, a8, bU, a9, bV, ba, bW, gi, gj, bb int32
	var bX, bc, bd, be, bY, bZ, bf, bg, b0, gk, b1, b2, gl, gm, bh, b3 int32
	var bi, b4, gn, b5, gp, gq, b6, gr, as, b7, at, b8, gs, au, b9, av int32
	var ca, gt, cb, gu, cc, aw, cd, gv, ce, gw, cf, ax, cg, bj, ch, bk int32
	var gx, ci, cj, bl, D, E, gy, gz, gA, gB, ck, bm, ay, cl, cm, az int32
	var cn, bn, bo, bp, co, bq, cp, gC, aA, cq, cr, gD, aB, cs, ct, gE int32
	var aC, gF, cu, gG, br, O, P, Q, R, cv, j, bs, gH, cw, gI, cx int32
	var gJ, S, gK, cy, cz, gL, gM, gN, gO, n, gP, cA, cB, v, gQ, cC int32
	var cD, cE, c, gR, cF, cG, w, cH, cI, cJ, aD, gS, x, cK, gT, aE int32
	var bt, cL, cM, cN, cO, T, cP, cQ, F, bu, U, cR, cS, cT, cU, cV int32
	var cW, cX, cY, cZ, c0, V, gU, bv, y, gV, c1, bw, c2, bx, c3, gW int32
	var aF, e, f, gX, c4, gY, c5, gZ, g0, k, g1, g2, g3, g4, c6, c7 int32
	var g5, g6, by, c8, c9, g7, g8, da, db, dc, dd, de, g9, df, ha, dg int32
	var hb, hc, o, bz, bA, hd, dh, he, di, hf, hg, g, dj, dk, dl, dm int32
	var hh, bB, hi, W, dn, do, hj, hk, hl, dp, p, hm, hn, bC, bD, dq int32
	var dr, ds, dt, du, G, z, dv, ho, A, dw, d, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, hp, hq, hr, hs, ht, hu, hv, hw, X, dG, dH, dI int32
	var dJ, bE, hx, bF, dK, dL, Y, hy, hz, hA, aG, bG, dM, dN, dO, dP int32
	var Z, dQ, dR, dS, hB, aH, dT, dU, bH, dV, dW, dX, dY, dZ, d0, hC int32
	var bI, hD, aa, d1, d2, hE, hF, hG, d3, bJ, d4, t, hH, hI, aI, bK int32
	var d5, d6, d7, d8, B, ab, d9, ea, hJ, u, eb, ec, ed, ee, ef, eg int32
	var eh, ei, ej, ek, hK, el, h, hL, em, hM, hN, i, hO, hP, en, aJ int32
	var eo, hQ, ep, hR, hS, hT, bL, aK, eq, er, es, et, eu, H, ac, ev int32
	var aL, ew, ex, ey, ez, eA, eB, hU, eC, hV, eD, hW, hX, hY, eE, hZ int32
	var h0, h1, h2, I, eF, eG, eH, eI, eJ, bM, eK, eL, eM, eN, ad, ae int32
	var bN, af, ag, ah, ai, aj, eO, ak, al, eP, am, eQ, aM, eR, eS, eT int32
	var eU, eV, eW, eX, eY, eZ, bO, bP, C, an, e0, aN, e1, e2, e3, e4 int32
	var e5, aO, e6, e7, e8, J, K, L, N, h3, e9, h4, h5, h6, fa, h7 int32
	var h8, h9, ia, l, fb, fc, fd, fe, ib, ic, id, ie, ig, bQ, ff, fg int32
	var ih, bR, fh, fi, fj, fk, fl, fm, fn, fo, fp, aP, fq, fr, fs, ft int32
	var fu, fv, fw, fx, fy, fz, fA, aQ, fB, fC, fD, fE, fF, fG, q, aR int32
	var fH, fI, fJ, aS, fK, fL, aT, fM, fN, fO, r, s, fP, fQ, aU, fR int32
	var fS, aV, fT, fU, aW, fV, fW, aX, fX, fY, aY, fZ, f0, aZ, f1, f2 int32
	var ao, a0, ii, ij, ik, a1, f3, f4, a2, f5, f6, a3, f7, f8, a4, f9 int32
	var ga, a5, gb, gc, a6, gd, ge, gf, ap int32
	var bS, il, im, in int64
	_, _, _ = gK, gN, ik
	gg = m.G0
	b = gg - 144
	m.G0 = b
	bS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bS
	aq = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gh
	il = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = il
	im = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = im
	in = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = in
	if l3 == 0 {
		goto Y
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ar < 0 {
		goto g
	}
	if ar == 0 {
		goto Y
	}
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto aa
	case 2:
		goto ab
	case 3:
		goto ac
	case 4:
		goto aV
	default:
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 50802
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S + 27538
	gK = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aX
	}
	cy = S + 6718
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cy
	if l2 < 2 {
		goto aZ
	}
	cz = 4
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cz
	gL = m.G15
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = m.Env.PyErr_Format(m, gM, S+124398, b)
	a = m.M
h:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a2 == 0 {
		goto l
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < f5 {
		goto l
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = f6
	if f6 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
l:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a3 == 0 {
		goto m
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < f7 {
		goto m
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = f8
	if f8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a4 == 0 {
		goto n
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < f9 {
		goto n
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ga
	if ga != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
n:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a5 == 0 {
		goto o
	}
	gb = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gb {
		goto o
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gc
	if gc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
o:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a6 == 0 {
		goto p
	}
	gd = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gd {
		goto p
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ge
	if ge != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
p:
	gf = m.G1
	Fn1486(m, gf+50644, 658, gf+4243)
	a = m.M
	ap = 0
i:
	m.G0 = b + 144
	return ap
g:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a1 == 0 {
		goto h
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < f3 {
		goto h
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = f4
	if f4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	a0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a0 + 50802
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a0 + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a0 + 27538
	ii = m.G15
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = m.Env.PyErr_Format(m, ij, a0+124398, b+32)
	a = m.M
	goto g
a1:
	ao = D + 2
	goto b
a2:
	ao = D + 3
	goto b
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = n
	if n != 0 {
		goto a3
	}
	fJ = 0
a4:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aS == 0 {
		goto q
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fK {
		goto q
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fL
	if fL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
q:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aT == 0 {
		goto r
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fM {
		goto r
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fN
	if fN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
r:
	fO = m.G1
	Fn1486(m, fO+50644, 668, fO+4243)
	a = m.M
	r = 0
	s = fJ
c:
	if s == 0 {
		goto s
	}
	fP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fP {
		goto s
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fQ
	if fQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aU == 0 {
		goto t
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fR {
		goto t
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fS
	if fS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
t:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aV == 0 {
		goto u
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fT {
		goto u
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fU
	if fU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
u:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aW == 0 {
		goto v
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fV {
		goto v
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fW
	if fW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
v:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aX == 0 {
		goto w
	}
	fX = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fX {
		goto w
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fY
	if fY != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
w:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aY == 0 {
		goto x
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fZ {
		goto x
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = f0
	if f0 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
x:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aZ == 0 {
		ap = r
		goto i
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < f1 {
		ap = r
		goto i
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = f2
	if f2 != 0 {
		ap = r
		goto i
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	ap = r
	goto i
a5:
	gO = m.Env.PyObject_GetAttr(m, j, cw)
	a = m.M
	n = gO
	goto ad
j:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+100))
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bs
	gH = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[161])))
	gI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(gI)+72))
	if cx == bs {
		goto a5
	}
	gJ = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, j, cw)
	a = m.M
	n = gJ
	goto ad
Y:
	bm = 0
	switch l2 + -2 {
	case 0:
		bn = bm
		bo = bm
		goto ae
	case 1:
		cm = bm
		goto af
	case 2:
		goto a6
	default:
		goto aW
	}
Z:
	gi = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(gi)+87)))
	if gj&4 == 0 {
		goto a7
	}
	bb = l2 << 2
	bX = l1 + bb
	bc = b + 64 + bb
	bd = 0
a8:
	be = bd << 2
	bY = *(*int32)(unsafe.Add(a, uint32(l3+16+be)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if bZ == 0 {
		goto a9
	}
	bf = bc + 4
	bg = b + 96 + bb
	b0 = bZ
ba:
	gk = *(*int32)(unsafe.Add(a, uint32(b0)))
	if gk == bY {
		goto bb
	}
	b1 = 4
	b2 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if b2 != 0 {
		bf = bf + b1
		bg = bg + b1
		b0 = b2
		goto ba
	}
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	gl = m.G1
	gm = Fn1533(m, bY, b+64, bc, b+140, gl+50802)
	a = m.M
	switch gm + 1 {
	case 0:
		goto g
	default:
	case 2:
		goto bc
	}
ag:
	b5 = bd + 1
	if b5 != ar {
		bd = b5
		goto a8
	}
bd:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if b6 != 0 {
		at = b6
		goto be
	}
	gr = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[162])))
	b7 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < b7 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = b7 + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = as
	at = as
be:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if b8 != 0 {
		av = b8
		goto bg
	}
	gs = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[162])))
	b9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < b9 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = b9 + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = au
	av = au
bg:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ca != 0 {
		aw = ca
		goto bi
	}
	gt = m.G5
	cb = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < cb {
		goto bj
	}
	gu = m.G5
	*(*int32)(unsafe.Add(a, uint32(gu))) = cb + 1
bj:
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cc
	aw = cc
bi:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cd != 0 {
		ax = cd
		goto bk
	}
	gv = m.G5
	ce = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < ce {
		goto bl
	}
	gw = m.G5
	*(*int32)(unsafe.Add(a, uint32(gw))) = ce + 1
bl:
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cf
	ax = cf
bk:
	if 1 < l2 {
		O = av
		P = ax
		Q = at
		R = aw
		goto j
	}
	cg = (2 - l2) & 3
	if cg == 0 {
		bl = l2
		goto bm
	}
	bj = l2
	ch = cg
	bk = b + 96 + l2<<2
bn:
	gx = *(*int32)(unsafe.Add(a, uint32(bk)))
	if gx == 0 {
		ao = bj
		goto b
	}
	ci = bj + 1
	cj = ch + -1
	if cj != 0 {
		bj = ci
		ch = cj
		bk = bk + 4
		goto bn
	}
	bl = ci
bm:
	if uint32(l2+1) < 3 {
		O = av
		P = ax
		Q = at
		R = aw
		goto j
	}
	D = bl
	E = b + 96 + bl<<2
bo:
	gy = *(*int32)(unsafe.Add(a, uint32(E)))
	if gy == 0 {
		ao = D
		goto b
	}
	gz = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if gz != 0 {
		goto bp
	}
	ao = D + 1
	goto b
aa:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	bW = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bW {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bW + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ba
	goto Z
ab:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bV {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bV + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a9
	goto aa
ac:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bU {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bU + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a8
	goto ab
aV:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bT {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bT + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a7
	goto ac
a7:
	gp = m.G1
	gq = Fn1534(m, l3, b+64, b+96, l2, ar, gp+50802, 1)
	a = m.M
	if gq < 0 {
		goto g
	}
	goto bd
bc:
	bi = *(*int32)(unsafe.Add(a, uint32(bX+be)))
	b4 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < b4 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = b4 + 1
bu:
	gn = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b+96+gn<<2))) = bi
	goto ag
bb:
	bh = *(*int32)(unsafe.Add(a, uint32(bX+be)))
	b3 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < b3 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = b3 + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh
	goto ag
bp:
	gA = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if gA == 0 {
		goto a1
	}
	gB = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if gB == 0 {
		goto a2
	}
	ck = D + 4
	if ck != 2 {
		D = ck
		E = E + 16
		goto bo
	}
	O = av
	P = ax
	Q = at
	R = aw
	goto j
ae:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	co = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < co {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = co + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cp {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cp + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bq
	if bo != 0 {
		cr = bo
		goto by
	}
	gC = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[162])))
	cq = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cq {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cq + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aA
	cr = aA
by:
	if bn != 0 {
		ct = bn
		goto bA
	}
	gD = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[162])))
	cs = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cs {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cs + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB
	ct = aB
bA:
	gE = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(gE)))
	if aC < 1073741824 {
		goto bC
	}
	gF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gF
ah:
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = br
	O = ct
	P = br
	Q = cr
	R = br
	goto j
af:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cn {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cn + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	bn = cm
	bo = az
	goto ae
a6:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cl {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cl + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ay
	cm = ay
	goto af
bC:
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = aC + 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cu
	if aC == 1073741823 {
		goto ah
	}
	gG = m.G5
	*(*int32)(unsafe.Add(a, uint32(gG))) = aC + 2
	goto ah
aX:
	cy = S + 7192
	goto aY
aZ:
	cz = 2
	goto a0
a3:
	gP = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[163])))
	v = m.Env.X_PyType_Lookup(m, cA, cB)
	a = m.M
	if v == 0 {
		goto bF
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(gQ)+136))
	if cC != 0 {
		goto bG
	}
	cD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cD {
		c = v
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cD + 1
	c = v
ai:
	gR = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[164])))
	w = m.Env.X_PyType_Lookup(m, cF, cG)
	a = m.M
	if w == 0 {
		goto bH
	}
	cH = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+136))
	if cI != 0 {
		goto bI
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cJ {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cJ + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = w
	x = w
	cK = cH
bK:
	gT = m.G12
	if cK == gT {
		goto bL
	}
	T = x
	cP = b + 68
	cQ = -2147483648
	F = 0
bM:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	U = Fn1478(m, T, cP, cQ, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U
	if F == bu {
		goto y
	}
	cR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cR {
		goto y
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cS
	if cS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
y:
	cT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cT {
		goto aj
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cU
	if cU != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aj:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cV
	if U == cV {
		goto z
	}
	cW = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cW {
		goto ak
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cX
	if cX != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	cY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cY {
		goto al
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cZ
	if cZ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
al:
	c0 = b + 64 | 4
	V = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gU = *(*int32)(unsafe.Add(a, uint32(V)+92))
	bv = gU
bN:
	y = *(*int32)(unsafe.Add(a, uint32(bv)))
	if y == 0 {
		goto bO
	}
	gV = m.G5
	if y != gV {
		goto bP
	}
bO:
	c1 = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if c1 != 0 {
		bv = c1
		goto bN
	}
	bw = 0
	aF = bw
	e = bw
	f = bw
bQ:
	gX = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[165])))
	gY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(gY)+72))
	if c5 == 0 {
		goto bR
	}
	gZ = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, j, c4)
	a = m.M
	k = gZ
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = k
	if k != 0 {
		goto bT
	}
	bO = 0
	bP = 669
am:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	C = bO
	an = 0
	e0 = bP
bU:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aN == 0 {
		goto A
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < e1 {
		goto A
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = e2
	if e2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
A:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e3
	if an == e3 {
		goto B
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < e4 {
		goto B
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = e5
	if e5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
B:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aO == 0 {
		goto C
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < e6 {
		goto C
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = e7
	if e7 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
C:
	e8 = m.G1
	Fn1486(m, e8+50644, e0, e8+4243)
	a = m.M
	Fn1541(m, V, b+140, b+132, b+136)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	K = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	L = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	N = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if N == 0 {
		goto D
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(h3)+64))
	if e9 != 0 {
		goto bV
	}
	h4 = m.Env.PyObject_Call(m, c, N, int32(0))
	a = m.M
	l = h4
an:
	fb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fb {
		goto ao
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fc
	if fc != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	fd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fd {
		goto ap
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fe
	if fe != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ap:
	if l == 0 {
		goto D
	}
	ib = m.G18
	if l == ib {
		goto aq
	}
	ic = m.G17
	if l == ic {
		goto aq
	}
	id = m.G5
	if l != id {
		goto bW
	}
aq:
	ie = m.G18
	bQ = base.B2i32(l == ie)
bX:
	ff = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ff {
		goto ar
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fg
	if fg != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ar:
	if bQ < 0 {
		goto D
	}
	if bQ != 0 {
		goto bY
	}
	ih = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn1542(m, ih, J, K, L)
	a = m.M
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bR
D:
	fA = *(*int32)(unsafe.Add(a, uint32(V)+92))
	aQ = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = aF
	if aQ == 0 {
		goto E
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fB {
		goto E
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fC
	if fC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
E:
	if e == 0 {
		goto F
	}
	fD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fD {
		goto F
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fE
	if fE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	if f == 0 {
		q = C
		goto a
	}
	fF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fF {
		q = C
		goto a
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fG
	if fG != 0 {
		q = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = C
a:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aR == 0 {
		goto G
	}
	fH = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fH {
		goto G
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fI
	if fI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
G:
	fJ = q
	goto a4
as:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aM == 0 {
		goto H
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eR {
		goto H
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eS
	if eS != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
H:
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eT
	if ak == eT {
		goto I
	}
	eU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eU {
		goto I
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eV
	if eV != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
I:
	if am == 0 {
		goto J
	}
	eW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eW {
		goto J
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eX
	if eX != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
J:
	if al == 0 {
		goto K
	}
	eY = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eY {
		goto K
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eZ
	if eZ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
K:
	C = eP
	an = eO
	e0 = eQ
	goto bU
d:
	eO = af
	ak = ag
	al = ah
	eP = 0
	am = ai
	eQ = aj
	goto as
e:
	bN = 0
	af = bN
	ag = bN
	ah = ad
	ai = bN
	aj = ae
	goto d
at:
	db = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < db {
		goto au
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dc
	if dc != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
au:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dd
	if da == dd {
		goto bZ
	}
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = de
	g9 = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[165])))
	ha = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(ha)+72))
	if dg == de {
		goto b0
	}
	hb = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, j, df)
	a = m.M
	o = hb
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = o
	bz = 0
	bA = 670
	if o == bz {
		ad = bz
		ae = bA
		goto e
	}
	hd = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[74])))
	he = *(*int32)(unsafe.Add(a, uint32(o)+4))
	di = *(*int32)(unsafe.Add(a, uint32(he)+72))
	if di == 0 {
		goto b2
	}
	hf = m.T0[di].(func(*base.Module, int32, int32) int32)(m, o, dh)
	a = m.M
	g = hf
b3:
	if g == 0 {
		ad = bz
		ae = bA
		goto e
	}
	dj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dj {
		goto av
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dk
	if dk != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
av:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dl
	dm = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[166])))
	bB = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[167])))
	hi = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, hh, bB, hi)
	a = m.M
	if W == dl {
		goto b4
	}
	dn = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dn {
		p = W
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = dn + 1
	p = W
aw:
	hm = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hn = m.G12
	if hm == hn {
		goto b5
	}
	du = -2147483648
	G = p
	z = 0
	dv = b + 68
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	ho = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[168])))
	if A == 0 {
		dE = G
		dF = z
		goto b7
	}
	dw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dw {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = dw + 1
b8:
	d = m.Env.PyObject_Vectorcall(m, G, dv, du, A)
	a = m.M
	if z == 0 {
		goto L
	}
	dx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dx {
		goto L
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dy
	if dy != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
L:
	dz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dz {
		goto ax
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dA
	if dA != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ax:
	dB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dB {
		goto ay
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dC
	if dC != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ay:
	if d != 0 {
		goto b9
	}
	dD = 0
	dE = dD
	dF = dD
b7:
	af = g
	ag = 0
	ah = dE
	ai = dF
	aj = 674
	goto d
az:
	q = 0
	goto a
bF:
	g7 = m.G4
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	m.Env.PyErr_SetObject(m, g8, cB)
	a = m.M
	goto az
bG:
	cE = m.T0[cC].(func(*base.Module, int32, int32, int32) int32)(m, v, n, cA)
	a = m.M
	if cE == 0 {
		goto az
	}
	c = cE
	goto ai
z:
	by = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c8 {
		q = by
		goto a
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c9
	if c9 != 0 {
		q = by
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = by
	goto a
bH:
	g5 = m.G4
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	m.Env.PyErr_SetObject(m, g6, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	goto z
bI:
	aD = m.T0[cI].(func(*base.Module, int32, int32, int32) int32)(m, w, n, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aD
	if aD == 0 {
		goto z
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	x = aD
	cK = gS
	goto bK
bL:
	aE = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cL {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cL + 1
ca:
	cM = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cM {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cM + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aE
	cN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cN {
		goto aA
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cO
	if cO != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aA:
	T = aE
	cP = b + 64
	cQ = 1
	F = bt
	goto bM
bP:
	c2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c2 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = c2 + 1
cc:
	bx = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < c3 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = c3 + 1
cd:
	gW = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	aF = y
	e = bx
	f = gW
	goto bQ
bR:
	g0 = m.Env.PyObject_GetAttr(m, j, c4)
	a = m.M
	k = g0
	goto bS
bT:
	g1 = m.G18
	if k == g1 {
		goto aB
	}
	g2 = m.G17
	if k == g2 {
		goto aB
	}
	g3 = m.G5
	if k != g3 {
		goto ce
	}
aB:
	g4 = m.G18
	da = base.B2i32(k == g4)
	goto at
ce:
	c6 = 0
	c7 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if c6 <= c7 {
		da = c7
		goto at
	}
	ad = c6
	ae = 669
	goto e
aC:
	eN = 0
	af = eK
	ag = eN
	ah = eL
	ai = eN
	aj = eM
	goto d
aD:
	eK = g
	eL = 0
	eM = 674
	goto aC
aE:
	bM = 0
	eO = bM
	ak = bM
	al = eJ
	eP = h
	am = bM
	eQ = 682
	goto as
M:
	ev = *(*int32)(unsafe.Add(a, uint32(V)+92))
	aL = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = aF
	if aL == 0 {
		goto N
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ew {
		goto N
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ex
	if ex != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
N:
	if e == 0 {
		goto O
	}
	ey = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ey {
		goto O
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ez
	if ez != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	if f == 0 {
		goto P
	}
	eA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eA {
		goto P
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eB
	if eB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	hU = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[169])))
	hV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(hV)+64))
	if eD != 0 {
		goto cf
	}
	hW = m.Env.PyObject_Call(m, c, eC, int32(0))
	a = m.M
	I = hW
aF:
	eF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eF {
		goto aG
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eG
	if eG != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aG:
	if I != 0 {
		goto cg
	}
	q = H
	goto a
aH:
	hH = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hI = m.G12
	if hH == hI {
		goto ch
	}
	B = 0
	ab = t
	d9 = c0
	ea = -2147483644
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	hJ = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = u
	if u == 0 {
		ek = B
		goto cj
	}
	eb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eb {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = eb + 1
ck:
	ec = m.Env.PyObject_Vectorcall(m, ab, d9, ea, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ec
	if B == 0 {
		goto Q
	}
	ed = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ed {
		goto Q
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ee
	if ee != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Q:
	ef = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ef {
		goto aI
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eg
	if eg != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aI:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ei {
		goto aJ
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ej
	if ej != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if ec != 0 {
		goto cl
	}
	ek = eh
cj:
	eK = ek
	eL = 0
	eM = 679
	goto aC
cm:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d4
	H = d4
	ac = dZ
	goto M
bZ:
	d0 = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[166])))
	bI = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[171])))
	hD = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, hC, bI, hD)
	a = m.M
	if aa == 0 {
		goto cn
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d1 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = d1 + 1
co:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aa
	t = aa
	goto aH
b0:
	hc = m.Env.PyObject_GetAttr(m, j, df)
	a = m.M
	o = hc
	goto b1
b2:
	hg = m.Env.PyObject_GetAttr(m, o, dh)
	a = m.M
	g = hg
	goto b3
b4:
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do == 0 {
		goto cp
	}
	hj = m.G22
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = m.Env.PyErr_GivenExceptionMatches(m, do, hk)
	a = m.M
	if hl == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cp:
	dp = Fn1488(m, bB)
	a = m.M
	if dp == 0 {
		goto aD
	}
	p = dp
	goto aw
b5:
	bC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dq {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dq + 1
cq:
	dr = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < dr {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = dr + 1
cr:
	ds = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ds {
		goto aK
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dt
	if dt != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aK:
	du = 1
	G = bC
	z = bD
	dv = b + 64
	goto b6
b9:
	hp = m.G5
	if d != hp {
		goto cs
	}
	hq = m.G1
	hr = m.G15
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	m.Env.PyErr_SetString(m, hs, hq+62359)
	a = m.M
	ht = m.G5
	dG = ht
ct:
	dH = 0
	af = g
	ag = dG
	ah = dH
	ai = dH
	aj = 674
	goto d
f:
	hy = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hz = m.G12
	if hy == hz {
		goto cu
	}
	hA = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Z = g
	dQ = -2147483645
	dR = hA
	dS = c0
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dR
	hB = m.Env.PyObject_VectorcallDict(m, Z, dS, dQ, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hB
	aH = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aH == 0 {
		goto R
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dT {
		goto R
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dU
	if dU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(b)+132))
	dV = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dV {
		goto aL
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = dW
	if dW != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	dX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dX {
		goto aM
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dY
	if dY != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aM:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if dZ != 0 {
		goto cm
	}
	bO = 0
	bP = 670
	goto am
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bE
	hx = m.G16
	bF = Fn1478(m, hx, b+68, -2147483647, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bF
	if bF != 0 {
		goto cx
	}
	af = g
	ag = d
	ah = bE
	ai = 0
	aj = bA
	goto d
cy:
	dI = *(*int32)(unsafe.Add(a, uint32(d)))
	if dI <= 1073741823 {
		goto cz
	}
	Y = X
	goto f
cs:
	hu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hv = m.G16
	if hu != hv {
		goto cw
	}
	hw = *(*int32)(unsafe.Add(a, uint32(d)))
	if hw == 1 {
		*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
		Y = d
		goto f
	}
	X = m.Env.PyDict_Copy(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = X
	if X != 0 {
		goto cy
	}
	dG = d
	goto ct
cz:
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dJ
	if dJ != 0 {
		Y = X
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Y = X
	goto f
cx:
	dK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dK {
		goto aN
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dL
	if dL != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aN:
	Y = bF
	goto f
cu:
	aG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aG
	bG = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dM {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = dM + 1
cA:
	dN = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dN {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dN + 1
cB:
	dO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dO {
		goto aO
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dP
	if dP != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aO:
	Z = bG
	dQ = 4
	dR = aG
	dS = b + 64
	goto cv
cn:
	d2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d2 == 0 {
		goto aP
	}
	hE = m.G22
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_GivenExceptionMatches(m, d2, hF)
	a = m.M
	if hG != 0 {
		goto cC
	}
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d3
	ad = d3
	ae = 679
	goto e
aP:
	bJ = Fn1488(m, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bJ
	if bJ != 0 {
		t = bJ
		goto aH
	}
	ad = 0
	ae = 679
	goto e
cC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aP
ch:
	aI = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(t)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < d5 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = d5 + 1
cD:
	d6 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d6 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = d6 + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aI
	d7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d7 {
		goto aQ
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d8
	if d8 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aQ:
	B = bK
	ab = aI
	d9 = b + 64
	ea = 5
	goto ci
cl:
	hK = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[172])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+140))
	hL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	em = *(*int32)(unsafe.Add(a, uint32(hL)+72))
	if em == 0 {
		goto cF
	}
	hM = m.T0[em].(func(*base.Module, int32, int32) int32)(m, j, el)
	a = m.M
	i = hM
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i
	if i != 0 {
		goto cH
	}
	bO = h
	bP = 682
	goto am
cF:
	hN = m.Env.PyObject_GetAttr(m, j, el)
	a = m.M
	i = hN
	goto cG
cH:
	hO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hP = m.G14
	if hO != hP {
		goto cI
	}
	en = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if en <= aJ {
		goto aR
	}
	if aJ <= en>>1 {
		goto aR
	}
	eo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eo {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eo + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aJ + 1
	hQ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(hQ+aJ<<2))) = h
k:
	es = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < es {
		goto aS
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = et
	if et != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	eu = *(*int32)(unsafe.Add(a, uint32(h)))
	if eu <= 1073741823 {
		goto cK
	}
	H = h
	ac = h
	goto M
cI:
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	bL = 0
	aK = m.Env.PyObject_VectorcallMethod(m, hT, b+64, int32(-2147483646), bL)
	a = m.M
	if aK == bL {
		eJ = bL
		goto aE
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eq {
		goto k
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = er
	if er != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	goto k
aR:
	ep = 0
	hR = m.Env.PyList_Append(m, i, h)
	a = m.M
	if ep <= hR {
		goto k
	}
	eJ = ep
	goto aE
cK:
	*(*int32)(unsafe.Add(a, uint32(h))) = eu + 1
	H = h
	ac = h
	goto M
cf:
	hX = m.G1
	hY = m.Env.Py_EnterRecursiveCall(m, hX+12755)
	a = m.M
	if hY != 0 {
		goto aT
	}
	eE = m.T0[eD].(func(*base.Module, int32, int32, int32) int32)(m, c, eC, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eE != 0 {
		I = eE
		goto aF
	}
	hZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hZ != 0 {
		goto aT
	}
	h0 = m.G1
	h1 = m.G20
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	m.Env.PyErr_SetString(m, h2, h0+51292)
	a = m.M
aT:
	I = 0
	goto aF
cg:
	eH = *(*int32)(unsafe.Add(a, uint32(I)))
	if !(eH <= 1073741823) {
		r = ac
		s = H
		goto c
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eI
	if eI != 0 {
		r = ac
		s = H
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	r = ac
	s = H
	goto c
bV:
	h5 = m.G1
	h6 = m.Env.Py_EnterRecursiveCall(m, h5+12755)
	a = m.M
	if h6 != 0 {
		goto aU
	}
	fa = m.T0[e9].(func(*base.Module, int32, int32, int32) int32)(m, c, N, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fa != 0 {
		l = fa
		goto an
	}
	h7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h7 != 0 {
		goto aU
	}
	h8 = m.G1
	h9 = m.G20
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	m.Env.PyErr_SetString(m, ia, h8+51292)
	a = m.M
aU:
	l = 0
	goto an
bW:
	ig = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	bQ = ig
	goto bX
bY:
	if J == 0 {
		goto S
	}
	fh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fh {
		goto S
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fi
	if fi != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
S:
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fj
	if K == fj {
		goto T
	}
	fk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fk {
		goto T
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fl
	if fl != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
T:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fm
	if L == fm {
		goto U
	}
	fn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fn {
		goto U
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fo
	if fo != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
U:
	fp = *(*int32)(unsafe.Add(a, uint32(V)+92))
	aP = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = aF
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fq
	if aP == fq {
		goto V
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fr {
		goto V
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fs
	if fs != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
V:
	if e == 0 {
		goto W
	}
	ft = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ft {
		goto W
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fu
	if fu != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	if f == 0 {
		goto X
	}
	fv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fv {
		goto X
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fw
	if fw != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
X:
	fx = m.G5
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	if !(fy <= 1073741823) {
		r = fx
		s = C
		goto c
	}
	fz = m.G5
	*(*int32)(unsafe.Add(a, uint32(fz))) = fy + 1
	r = fz
	s = C
	goto c
}
func Fn5282(m *base.Module, l0 int32) int32 {
	a := m.M
	var fH, p, fI, cc, fJ, fK, fL, cd, ce, a8, a9, cf, cg, ch, ci, cj int32
	var ck, bz, fM, fN, fO, fP, bA, cl, bB, cm, fQ, cn, bC, fR, bD, fS int32
	var co, bE, cp, cq, bF, cr, cs, bG, r, ax, ct, cu, bH, fT, fU, ah int32
	var ba, aa, fV, fW, cv, cw, fX, cx, cy, bI, ay, fY, fZ, bJ, bb, bK int32
	var bL, bc, bd, bM, be, bN, bO, f0, f1, cz, cA, bf, f2, bg, cB, cC int32
	var f3, cD, cE, f4, F, cF, f5, cG, f6, cH, f7, cI, f8, cJ, f9, cK int32
	var ga, cL, gb, cM, gc, cN, gd, cO, cP, cQ, bP, bh, ge, gf, gg, cR int32
	var bi, gh, cS, gi, cT, gj, cU, gk, gl, cV, az, cW, cX, cY, cZ, gm int32
	var gn, c0, gp, gq, gr, gs, bQ, gt, gu, gv, gw, bR, gx, gy, c1, gz int32
	var gA, gB, gC, gD, K, gE, bS, gF, gG, ai, c2, gH, gI, gJ, c3, c4 int32
	var bT, gK, gL, aj, c5, gM, gN, gO, c6, c7, bU, gP, gQ, ak, c8, gR int32
	var gS, gT, c9, da, bj, gU, gV, al, db, gW, gX, gY, dc, dd, de, gZ int32
	var g0, ab, df, g1, dg, am, dh, g2, g3, g4, di, dj, dk, dl, g5, g6 int32
	var T, g7, dm, g8, dn, g9, ha, ac, do, dp, q, dq, dr, ds, bk, c int32
	var dt, du, dv, dw, d, dx, dy, dz, hb, b, dA, hc, hd, dB, dC, dD int32
	var e, bl, L, bV, dE, he, hf, hg, aA, hh, hi, hj, hk, G, hl, hm int32
	var aB, hn, ho, hp, dF, hq, hr, dG, dH, dI, dJ, aC, t, dK, dL, hs int32
	var ht, hu, bW, dM, hv, hw, hx, aD, hy, hz, hA, hB, H, hC, hD, aE int32
	var hE, hF, hG, dN, hH, hI, dO, dP, dQ, dR, aF, u, dS, dT, hJ, hK int32
	var hL, bX, dU, hM, hN, hO, aG, hP, hQ, hR, hS, N, hT, aH, hU, hV int32
	var hW, dV, hX, hY, dW, dX, dY, dZ, aI, v, d0, d1, hZ, h0, h1, bY int32
	var d2, h2, h3, h4, aJ, h5, h6, h7, h8, O, h9, aK, ia, ib, ic, d3 int32
	var id, ie, d4, d5, d6, d7, aL, w, d8, d9, ig, ih, ii, bZ, ea, ij int32
	var ik, il, aM, im, in, io, ip, P, iq, aN, ir, is, it, eb, iu, iv int32
	var ec, ed, ee, ef, aO, x, eg, eh, iw, ix, iy, b0, ei, iz, iA, iB int32
	var aP, iC, iD, iE, iF, Q, iG, aQ, iH, iI, iJ, ej, iK, iL, ek, el int32
	var em, en, aR, y, eo, ep, iM, iN, iO, b1, eq, iP, iQ, iR, aS, iS int32
	var iT, iU, iV, R, iW, aT, iX, iY, iZ, er, i0, i1, es, et, eu, ev int32
	var i2, i3, U, i4, ew, ex, ey, ez, i5, i6, i7, eA, eB, eC, eD, eE int32
	var eF, eG, eH, z, eI, b2, eJ, i8, i9, ja, b3, eK, jb, jc, jd, aU int32
	var je, jf, jg, jh, V, ji, aV, eL, eM, jj, jk, jl, eN, eO, I, eP int32
	var eQ, eR, jm, jn, jo, eS, eT, jp, jq, jr, aW, js, jt, ju, jv, W int32
	var jw, aX, eU, eV, jx, jy, jz, eW, eX, s, eY, bm, eZ, jA, jB, jC int32
	var e0, e1, jD, jE, jF, b4, e2, jG, jH, jI, aY, jJ, jK, jL, jM, S int32
	var jN, jO, b5, e3, aZ, e4, e5, jP, jQ, jR, e6, e7, an, e8, e9, jS int32
	var jT, jU, fa, fb, a0, a1, a2, fc, fd, fe, ff, fg, X, Y, Z, fh int32
	var ao, ap, aq, fi, A, B, C, D, E, bn, bo, bp, bq, br, bs, g int32
	var f, h, i, j, k, l, fj, fk, ar, as, at, au, av, aw, fl, fm int32
	var a3, a4, a5, a6, a7, bt, bu, bv, bw, bx, fn, fo, ad, ae, af, ag int32
	var fp, fq, fr, fs, ft, fu, fv, b6, b7, fw, fx, jV, jW, jX, b8, b9 int32
	var fy, fz, fA, fB, J, n, o, jY, fC, jZ, j0, ca, fD, by, j1, fE int32
	var fF, j2, j3, j4, j5, j6, j7, fG, cb int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = fQ, hl, hm, hC, hD, hT, h9, iq, iG, iW, i4, ji, jw, jN
	fH = m.G0
	p = fH - 256
	m.G0 = p
	fI = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[174])))
	if cc == 0 {
		goto ai
	}
	if cc != l0 {
		goto aj
	}
	cb = 0
A:
	m.G0 = p + 256
	return cb
ai:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cd {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cd + 1
ak:
	ce = m.G1
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[174]))) = l0
	a8 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[175]))) = a8
	a9 = 0
	if a8 == a9 {
		J = a9
		goto c
	}
	cf = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cf {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cf + 1
al:
	cg = m.G1
	ch = m.Env.PyImport_AddModuleRef(m, cg+19590)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[176]))) = ch
	if ch == 0 {
		J = a9
		goto c
	}
	ci = m.G1
	cj = m.Env.PyImport_AddModuleRef(m, ci+63221)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[177]))) = cj
	if cj == 0 {
		J = a9
		goto c
	}
	ck = 0
	bz = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[174])))
	fN = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[176])))
	fO = m.Env.PyObject_SetAttrString(m, fM, bz+95542, fN)
	a = m.M
	if fO < ck {
		J = ck
		goto c
	}
	fP = m.G7
	bA = *(*int32)(unsafe.Add(a, uint32(fP)))
	if bA&-65536 == 51314688 {
		goto am
	}
	cl = 16
	*(*int32)(unsafe.Add(a, uint32(p+32))) = int32(uint32(bA) >> 24)
	*(*int32)(unsafe.Add(a, uint32(p+36))) = int32(uint32(bA)>>(uint(cl)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = 64424509443
	bB = m.G1
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = bB + 48073
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = bB + 54148
	cm = p + 48
	fQ = m.Env.PyOS_snprintf(m, cm, int32(200), bB+72410, p+cl)
	a = m.M
	cn = 1
	bC = 0
	fR = m.Env.PyErr_WarnEx(m, bC, cm, cn)
	a = m.M
	if fR < bC {
		n = cn
		o = bC
		goto b
	}
am:
	bD = 0
	fS = m.G1
	co = m.Env.PyTuple_New(m, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[178]))) = co
	if co == bD {
		J = bD
		goto c
	}
	bE = 0
	cp = m.G1
	cq = m.Env.PyBytes_FromStringAndSize(m, cp+124857, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[179]))) = cq
	if cq == bE {
		J = bE
		goto c
	}
	bF = 0
	cr = m.G1
	cs = m.Env.PyUnicode_FromStringAndSize(m, cr+124857, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[180]))) = cs
	if cs == bF {
		J = bF
		goto c
	}
	bG = 0
	r = m.Env.PyBytes_FromStringAndSize(m, bG, int32(1869))
	a = m.M
	if r == bG {
		n = 1
		o = bG
		goto b
	}
	ax = r + 16
	ct = 0
	cu = ct
	bH = ct
an:
	fT = m.G1
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(fT+382800+bH))))
	ah = cu
	ba = fU | 65280
	aa = bH + 1
ao:
	if ba&1 == 0 {
		goto ap
	}
	fV = m.G1
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(fV+382800+aa))))
	*(*uint8)(unsafe.Add(a, uint32(ax+ah))) = uint8(fW)
	cv = 1
	bc = ah + cv
	bd = aa + cv
aq:
	if 1869 <= uint32(bc) {
		goto ar
	}
	if ba&512 == 0 {
		cu = bc
		bH = bd
		goto an
	}
	ah = bc
	ba = int32(uint32(ba) >> 1)
	aa = bd
	goto ao
aj:
	fJ = m.G1
	fK = m.G6
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	m.Env.PyErr_SetString(m, fL, fJ+121851)
	a = m.M
	cb = -1
	goto A
f:
	j6 = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[174])))
	if j7 != 0 {
		goto as
	}
	fG = -1
at:
	cb = fG
	goto A
b:
	jY = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[174])))
	if fC == 0 {
		goto au
	}
	jZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[175])))
	if o^1|base.B2i32(j0 == 0) != 0 {
		by = fC
		goto av
	}
	ca = m.G1
	Fn5297(m, ca+48068, n, ca+3007)
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[174])))
	if fD == 0 {
		goto f
	}
	by = fD
av:
	j1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[174]))) = 0
	fE = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fE {
		goto f
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fF
	if fF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	goto f
c:
	n = 1
	o = J
	goto b
ar:
	if bd != 1391 {
		goto aw
	}
	bM = 0
	be = bM
	bN = bM
	bO = bM
ax:
	f0 = m.G1
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(f0+382352+be))))
	cz = f1 & 63
	cA = 0
	bf = m.Env.PyUnicode_DecodeUTF8(m, ax+bN, cz, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = bf
	if bf == cA {
		bg = bf
		goto B
	}
	if uint32(bO) < 17 {
		bg = bf
		goto B
	}
	m.Env.PyUnicode_InternInPlace(m, p+48)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(p)+48))
	bg = f2
B:
	if bg != 0 {
		goto ay
	}
	cB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cB {
		goto C
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cC
	if cC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	J = 0
	goto c
ap:
	cw = aa + 2
	fX = m.G1
	cx = fX + 382800 + aa
	cy = int32(*(*int8)(unsafe.Add(a, uint32(cx))))
	bI = cy & 255
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(cx+1))))
	if cy <= -1 {
		goto az
	}
	bJ = cw
	bb = ay
	bK = bI
D:
	bL = bb + 3
	if bL == 0 {
		goto aA
	}
	base.MemoryCopy(m, ax+ah, ax+(ah-(bK+bb))+-3, bL)
aA:
	bc = bL + ah
	bd = bJ
	goto aq
az:
	if !(base.I32_extend8_s(ay) < 0) {
		bJ = cw
		bb = ay & 31
		bK = ay<<2&384 + bI
		goto D
	}
	fY = m.G1
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(fY+382800+aa+2))))
	bJ = aa + 3
	bb = fZ
	bK = ay<<7&16256 + bI
	goto D
E:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	n = fA
	o = fB
	goto b
aw:
	jV = m.G1
	jW = m.G6
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	m.Env.PyErr_SetString(m, jX, jV+71391)
	a = m.M
	b8 = 0
	b9 = 1
	fy = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fy {
		n = b9
		o = b8
		goto b
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fz
	if fz != 0 {
		n = b9
		o = b8
		goto b
	}
	fA = b9
	fB = b8
	goto E
aB:
	f4 = m.G1
	F = ax + cD
	cF = m.Env.PyBytes_FromStringAndSize(m, F, int32(54))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[181]))) = cF
	if cF == 0 {
		goto d
	}
	f5 = m.G1
	cG = m.Env.PyBytes_FromStringAndSize(m, F+54, int32(200))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[182]))) = cG
	if cG == 0 {
		goto d
	}
	f6 = m.G1
	cH = m.Env.PyBytes_FromStringAndSize(m, F+254, int32(168))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[183]))) = cH
	if cH == 0 {
		goto d
	}
	f7 = m.G1
	cI = m.Env.PyBytes_FromStringAndSize(m, F+422, int32(38))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[184]))) = cI
	if cI == 0 {
		goto d
	}
	f8 = m.G1
	cJ = m.Env.PyBytes_FromStringAndSize(m, F+460, int32(37))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[185]))) = cJ
	if cJ == 0 {
		goto d
	}
	f9 = m.G1
	cK = m.Env.PyBytes_FromStringAndSize(m, F+497, int32(94))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[186]))) = cK
	if cK == 0 {
		goto d
	}
	ga = m.G1
	cL = m.Env.PyBytes_FromStringAndSize(m, F+591, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[187]))) = cL
	if cL == 0 {
		goto d
	}
	gb = m.G1
	cM = m.Env.PyBytes_FromStringAndSize(m, F+599, int32(34))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[188]))) = cM
	if cM == 0 {
		goto d
	}
	gc = m.G1
	cN = m.Env.PyBytes_FromStringAndSize(m, F+633, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[189]))) = cN
	if cN == 0 {
		goto d
	}
	gd = m.G1
	cO = m.Env.PyBytes_FromStringAndSize(m, F+641, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[190]))) = cO
	if cO == 0 {
		goto d
	}
	cP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cP {
		goto F
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cQ
	if cQ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	bP = 136
aC:
	bh = 0
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge+992212+bP)))
	gg = m.Env.PyObject_Hash(m, gf)
	a = m.M
	if gg == -1 {
		J = bh
		goto c
	}
	cR = bP + 4
	if cR != 612 {
		bP = cR
		goto aC
	}
	bi = 1
	gh = m.G1
	cS = m.Env.PyLong_FromLong(m, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[191]))) = cS
	if cS == 0 {
		n = bi
		o = bh
		goto b
	}
	gi = m.G1
	cT = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[192]))) = cT
	if cT == 0 {
		n = bi
		o = bh
		goto b
	}
	gj = m.G1
	cU = m.Env.PyLong_FromLong(m, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[193]))) = cU
	if cU == 0 {
		n = bi
		o = bh
		goto b
	}
	gk = m.Env.PyErr_Occurred(m)
	a = m.M
	if gk != 0 {
		goto g
	}
	gl = m.G8
	*(*int32)(unsafe.Add(a, uint32(p))) = gl
	cV = 1
	az = m.Env.PyTuple_Pack(m, cV, p)
	a = m.M
	if az == 0 {
		goto aD
	}
	cW = m.G1
	cX = Fn5283(m, 0, cW+840848, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[194]))) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cY {
		c0 = cX
		goto aE
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cZ
	if cZ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aF:
	gm = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[194])))
	c0 = gn
aE:
	if c0 != 0 {
		goto G
	}
aD:
	gp = m.Env.PyErr_Occurred(m)
	a = m.M
	if gp == 0 {
		goto G
	}
	n = cV
	o = 1
	goto b
ay:
	f3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(f3+992212+be+136))) = bg
	cD = bN + cz
	cE = bO + 1
	if cE != 109 {
		be = be + 4
		bN = cD
		bO = cE
		goto ax
	}
	goto aB
d:
	b6 = 0
	b7 = 1
	fw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fw {
		n = b7
		o = b6
		goto b
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fx
	if fx == 0 {
		fA = b7
		fB = b6
		goto E
	}
	n = b7
	o = b6
	goto b
g:
	fv = 1
	n = fv
	o = fv
	goto b
G:
	gq = m.Env.PyErr_Occurred(m)
	a = m.M
	if gq != 0 {
		goto g
	}
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[195])))
	if gs == 0 {
		goto aG
	}
	bQ = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[174])))
	gu = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[196])))
	gv = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[197])))
	gw = m.Env.PyObject_SetAttr(m, gt, gu, gv)
	a = m.M
	if gw < 0 {
		goto g
	}
aG:
	bR = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bR == 0 {
		goto g
	}
	gx = m.G1
	gy = m.Env.PyDict_GetItemString(m, bR, gx+48073)
	a = m.M
	if gy != 0 {
		goto aH
	}
	c1 = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[174])))
	gA = m.Env.PyDict_SetItemString(m, bR, c1+48073, gz)
	a = m.M
	if gA < 0 {
		goto g
	}
aH:
	gB = Fn5284(m)
	a = m.M
	if gB < 0 {
		goto g
	}
	gC = Fn5285(m)
	a = m.M
	if gC < 0 {
		goto g
	}
	gD = Fn5286(m)
	a = m.M
	if gD < 0 {
		goto g
	}
	K = 1
	gE = Fn5287(m)
	a = m.M
	if gE < 0 {
		J = K
		goto c
	}
	bS = 0
	gF = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[198])))
	ai = Fn5288(m, gG, bS, bS)
	a = m.M
	if ai == 0 {
		n = 5
		o = K
		goto b
	}
	c2 = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[175])))
	gI = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[198])))
	gJ = m.Env.PyDict_SetItem(m, gH, gI, ai)
	a = m.M
	if 0 <= gJ {
		goto aI
	}
	ao = 5
	ap = ai
	aq = bS
i:
	fi = 0
	A = ao
	B = ap
	C = aq
	D = fi
	E = fi
e:
	bn = A
	bo = B
	bp = 0
	bq = C
	br = D
	bs = E
k:
	g = bn
	f = bo
	h = bp
	i = 0
	j = bq
	k = br
	l = bs
a:
	fj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fj {
		goto H
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fk
	if fk != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	if j == 0 {
		a3 = g
		a4 = h
		a5 = i
		a6 = k
		a7 = l
		goto l
	}
	ar = g
	as = h
	at = i
	au = j
	av = k
	aw = l
m:
	fl = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fl {
		a3 = ar
		a4 = as
		a5 = at
		a6 = av
		a7 = aw
		goto l
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fm
	if fm != 0 {
		a3 = ar
		a4 = as
		a5 = at
		a6 = av
		a7 = aw
		goto l
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	a3 = ar
	a4 = as
	a5 = at
	a6 = av
	a7 = aw
l:
	if a6 == 0 {
		ad = a3
		ae = a4
		af = a5
		ag = a7
		goto n
	}
	bt = a3
	bu = a4
	bv = a5
	bw = a6
	bx = a7
aJ:
	fn = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fn {
		ad = bt
		ae = bu
		af = bv
		ag = bx
		goto n
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fo
	if fo != 0 {
		ad = bt
		ae = bu
		af = bv
		ag = bx
		goto n
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	ad = bt
	ae = bu
	af = bv
	ag = bx
n:
	if ag == 0 {
		goto o
	}
	fp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fp {
		goto o
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fq
	if fq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
o:
	if ae == 0 {
		goto p
	}
	fr = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fr {
		goto p
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fs
	if fs != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
p:
	if af == 0 {
		n = ad
		o = K
		goto b
	}
	ft = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ft {
		n = ad
		o = K
		goto b
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fu
	if fu != 0 {
		n = ad
		o = K
		goto b
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	n = ad
	o = K
	goto b
aI:
	c3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c3 {
		goto I
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c4
	if c4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
I:
	bT = 0
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[199])))
	aj = Fn5288(m, gL, bT, bT)
	a = m.M
	if aj == 0 {
		n = 6
		o = K
		goto b
	}
	c5 = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[175])))
	gN = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[199])))
	gO = m.Env.PyDict_SetItem(m, gM, gN, aj)
	a = m.M
	if !(0 <= gO) {
		ao = 6
		ap = aj
		aq = bT
		goto i
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c6 {
		goto J
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c7
	if c7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
J:
	bU = 0
	gP = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[200])))
	ak = Fn5288(m, gQ, bU, bU)
	a = m.M
	if ak == 0 {
		n = 7
		o = K
		goto b
	}
	c8 = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[175])))
	gS = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[200])))
	gT = m.Env.PyDict_SetItem(m, gR, gS, ak)
	a = m.M
	if !(0 <= gT) {
		ao = 7
		ap = ak
		aq = bU
		goto i
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c9 {
		goto K
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = da
	if da != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
K:
	bj = 0
	gU = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[201])))
	al = Fn5288(m, gV, bj, bj)
	a = m.M
	if al == 0 {
		n = 8
		o = K
		goto b
	}
	db = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[175])))
	gX = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[201])))
	gY = m.Env.PyDict_SetItem(m, gW, gX, al)
	a = m.M
	if !(0 <= gY) {
		ao = 8
		ap = al
		aq = bj
		goto i
	}
	dc = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dc {
		goto L
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dd
	if dd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
L:
	de = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[203])))
	ab = Fn5288(m, g0, p+48, 1)
	a = m.M
	if ab == 0 {
		n = 9
		o = 1
		goto b
	}
	df = 9
	g1 = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[202])))
	am = Fn5289(m, ab, dg)
	a = m.M
	if am == 0 {
		ao = df
		ap = ab
		aq = bj
		goto i
	}
	dh = 0
	g2 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[175])))
	g4 = m.Env.PyDict_SetItem(m, g3, dg, am)
	a = m.M
	if !(dh <= g4) {
		A = df
		B = ab
		C = am
		D = dh
		E = 0
		goto e
	}
	di = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < di {
		goto M
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dj
	if dj != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
M:
	dk = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dk {
		goto N
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dl
	if dl != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
N:
	g5 = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[198])))
	T = Fn5290(m, g6)
	a = m.M
	if T == 0 {
		n = 12
		o = 1
		goto b
	}
	g7 = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[204])))
	g8 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(g8)+72))
	if dn == 0 {
		goto aK
	}
	g9 = m.T0[dn].(func(*base.Module, int32, int32) int32)(m, T, dm)
	a = m.M
	ac = g9
aL:
	if ac != 0 {
		goto aM
	}
	ao = 12
	ap = T
	aq = 0
	goto i
aK:
	ha = m.Env.PyObject_GetAttr(m, T, dm)
	a = m.M
	ac = ha
	goto aL
aM:
	do = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < do {
		goto O
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dp
	if dp != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = ac
	q = m.Env.PyTuple_FromArray(m, p+48, int32(1))
	a = m.M
	if q != 0 {
		goto aN
	}
	a0 = 12
	a1 = ac
	a2 = 0
j:
	fc = a0
	fd = a1
	fe = a2
	ff = 0
aO:
	fg = 0
	ar = fc
	as = fg
	at = fg
	au = fd
	av = fe
	aw = ff
	goto m
h:
	fh = 0
	bt = X
	bu = fh
	bv = Y
	bw = Z
	bx = fh
	goto aJ
aN:
	dq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dq {
		goto P
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dr
	if dr != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
P:
	ds = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ds {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ds + 1
aP:
	bk = 12
	c = Fn5291(m, q)
	a = m.M
	if c == 0 {
		dt = 0
		A = bk
		B = q
		C = q
		D = dt
		E = dt
		goto e
	}
	du = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < du {
		goto Q
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dv
	if dv != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	dw = 0
	d = Fn5292(m, c)
	a = m.M
	if d == 0 {
		dx = 0
		bn = bk
		bo = q
		bp = dw
		bq = dx
		br = c
		bs = dx
		goto k
	}
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[205])))
	hb = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[206])))
	b = Fn5293(m, d, c, dz, dz, hb)
	a = m.M
	if b == 0 {
		bn = bk
		bo = q
		bp = dw
		bq = d
		br = c
		bs = 0
		goto k
	}
	if c == q {
		goto aQ
	}
	dA = 0
	hc = m.G1
	hd = m.Env.PyDict_SetItemString(m, b, hc+96495, q)
	a = m.M
	if hd < dA {
		bn = bk
		bo = q
		bp = dA
		bq = d
		br = c
		bs = b
		goto k
	}
aQ:
	dB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dB {
		goto R
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dC
	if dC != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
R:
	dD = 0
	e = m.Env.PyList_New(m, dD)
	a = m.M
	if e == 0 {
		ar = 12
		as = dD
		at = 0
		au = d
		av = c
		aw = b
		goto m
	}
	bl = 13
	L = m.Env.PyDict_New(m)
	a = m.M
	if L == 0 {
		A = bl
		B = e
		C = d
		D = c
		E = b
		goto e
	}
	bV = 0
	dE = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[207])))
	hf = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[208])))
	hg = m.Env.PyDict_SetItem(m, L, he, hf)
	a = m.M
	if hg < bV {
		g = bl
		f = e
		h = L
		i = bV
		j = d
		k = c
		l = b
		goto a
	}
	aA = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[209])))
	hi = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[206])))
	hj = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[175])))
	hk = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[210])))
	G = Fn5294(m, aA+840688, hh, hi, hj, hk)
	a = m.M
	if G == 0 {
		g = bl
		f = e
		h = L
		i = bV
		j = d
		k = c
		l = b
		goto a
	}
	hl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	hm = m.Env.PyList_Append(m, e, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+76)) = L
	aB = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aB {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aB + 1
	if aB == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aB
	if aB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
q:
	hn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ho = m.G16
	hp = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[211])))
	if hn != ho {
		goto aR
	}
	hq = m.Env.PyDict_SetItem(m, b, dF, G)
	a = m.M
	dG = hq
aS:
	dH = 0
	if dH <= dG {
		goto aT
	}
	g = bl
	f = e
	h = dH
	i = G
	j = d
	k = c
	l = b
	goto a
aR:
	hr = m.Env.PyObject_SetItem(m, b, dF, G)
	a = m.M
	dG = hr
	goto aS
aT:
	dI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dI {
		goto S
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dJ
	if dJ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
S:
	aC = 20
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		A = aC
		B = e
		C = d
		D = c
		E = b
		goto e
	}
	dK = 0
	dL = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[212])))
	ht = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[213])))
	hu = m.Env.PyDict_SetItem(m, t, hs, ht)
	a = m.M
	if hu < dK {
		g = aC
		f = e
		h = dK
		i = t
		j = d
		k = c
		l = b
		goto a
	}
	bW = 0
	dM = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[207])))
	hw = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[202])))
	hx = m.Env.PyDict_SetItem(m, t, hv, hw)
	a = m.M
	if hx < bW {
		g = aC
		f = e
		h = bW
		i = t
		j = d
		k = c
		l = b
		goto a
	}
	aD = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[214])))
	hz = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[206])))
	hA = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[175])))
	hB = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[215])))
	H = Fn5294(m, aD+840704, hy, hz, hA, hB)
	a = m.M
	if H == 0 {
		g = aC
		f = e
		h = bW
		i = t
		j = d
		k = c
		l = b
		goto a
	}
	hC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	hD = m.Env.PyList_Append(m, e, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+76)) = t
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aE + 1
	if aE == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	if aE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	hE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hF = m.G16
	hG = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[216])))
	if hE != hF {
		goto aU
	}
	hH = m.Env.PyDict_SetItem(m, b, dN, H)
	a = m.M
	dO = hH
aV:
	dP = 0
	if dP <= dO {
		goto aW
	}
	g = aC
	f = e
	h = H
	i = dP
	j = d
	k = c
	l = b
	goto a
aU:
	hI = m.Env.PyObject_SetItem(m, b, dN, H)
	a = m.M
	dO = hI
	goto aV
aW:
	dQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dQ {
		goto T
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dR
	if dR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
T:
	aF = 25
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		A = aF
		B = e
		C = d
		D = c
		E = b
		goto e
	}
	dS = 0
	dT = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[212])))
	hK = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[217])))
	hL = m.Env.PyDict_SetItem(m, u, hJ, hK)
	a = m.M
	if hL < dS {
		g = aF
		f = e
		h = u
		i = dS
		j = d
		k = c
		l = b
		goto a
	}
	bX = 0
	dU = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[207])))
	hN = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[202])))
	hO = m.Env.PyDict_SetItem(m, u, hM, hN)
	a = m.M
	if hO < bX {
		g = aF
		f = e
		h = u
		i = bX
		j = d
		k = c
		l = b
		goto a
	}
	aG = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[218])))
	hQ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[206])))
	hR = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[175])))
	hS = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[219])))
	N = Fn5294(m, aG+840720, hP, hQ, hR, hS)
	a = m.M
	if N == 0 {
		g = aF
		f = e
		h = u
		i = bX
		j = d
		k = c
		l = b
		goto a
	}
	hT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+76)) = u
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aH {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aH + 1
	if aH == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aH
	if aH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	hU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hV = m.G16
	hW = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[220])))
	if hU != hV {
		goto aX
	}
	hX = m.Env.PyDict_SetItem(m, b, dV, N)
	a = m.M
	dW = hX
aY:
	dX = 0
	if dX <= dW {
		goto aZ
	}
	g = aF
	f = e
	h = dX
	i = N
	j = d
	k = c
	l = b
	goto a
aX:
	hY = m.Env.PyObject_SetItem(m, b, dV, N)
	a = m.M
	dW = hY
	goto aY
aZ:
	dY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dY {
		goto U
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dZ
	if dZ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
U:
	aI = 29
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		A = aI
		B = e
		C = d
		D = c
		E = b
		goto e
	}
	d0 = 0
	d1 = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[212])))
	h0 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[221])))
	h1 = m.Env.PyDict_SetItem(m, v, hZ, h0)
	a = m.M
	if h1 < d0 {
		g = aI
		f = e
		h = d0
		i = v
		j = d
		k = c
		l = b
		goto a
	}
	bY = 0
	d2 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[207])))
	h3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[202])))
	h4 = m.Env.PyDict_SetItem(m, v, h2, h3)
	a = m.M
	if h4 < bY {
		g = aI
		f = e
		h = bY
		i = v
		j = d
		k = c
		l = b
		goto a
	}
	aJ = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[222])))
	h6 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[206])))
	h7 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[175])))
	h8 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[223])))
	O = Fn5294(m, aJ+840736, h5, h6, h7, h8)
	a = m.M
	if O == 0 {
		g = aI
		f = e
		h = bY
		i = v
		j = d
		k = c
		l = b
		goto a
	}
	h9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+76)) = v
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aK + 1
	if aK == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	ia = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ib = m.G16
	ic = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[224])))
	if ia != ib {
		goto a0
	}
	id = m.Env.PyDict_SetItem(m, b, d3, O)
	a = m.M
	d4 = id
a1:
	d5 = 0
	if d5 <= d4 {
		goto a2
	}
	g = aI
	f = e
	h = O
	i = d5
	j = d
	k = c
	l = b
	goto a
a0:
	ie = m.Env.PyObject_SetItem(m, b, d3, O)
	a = m.M
	d4 = ie
	goto a1
a2:
	d6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d6 {
		goto V
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = d7
	if d7 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
V:
	aL = 41
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		A = aL
		B = e
		C = d
		D = c
		E = b
		goto e
	}
	d8 = 0
	d9 = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[212])))
	ih = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[225])))
	ii = m.Env.PyDict_SetItem(m, w, ig, ih)
	a = m.M
	if ii < d8 {
		g = aL
		f = e
		h = w
		i = d8
		j = d
		k = c
		l = b
		goto a
	}
	bZ = 0
	ea = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[207])))
	ik = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[202])))
	il = m.Env.PyDict_SetItem(m, w, ij, ik)
	a = m.M
	if il < bZ {
		g = aL
		f = e
		h = w
		i = bZ
		j = d
		k = c
		l = b
		goto a
	}
	aM = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[226])))
	in = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[206])))
	io = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[175])))
	ip = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[227])))
	P = Fn5294(m, aM+840752, im, in, io, ip)
	a = m.M
	if P == 0 {
		g = aL
		f = e
		h = w
		i = bZ
		j = d
		k = c
		l = b
		goto a
	}
	iq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+76)) = w
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aN + 1
	if aN == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aN
	if aN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	ir = *(*int32)(unsafe.Add(a, uint32(b)+4))
	is = m.G16
	it = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[228])))
	if ir != is {
		goto a3
	}
	iu = m.Env.PyDict_SetItem(m, b, eb, P)
	a = m.M
	ec = iu
a4:
	ed = 0
	if ed <= ec {
		goto a5
	}
	g = aL
	f = e
	h = ed
	i = P
	j = d
	k = c
	l = b
	goto a
a3:
	iv = m.Env.PyObject_SetItem(m, b, eb, P)
	a = m.M
	ec = iv
	goto a4
a5:
	ee = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ee {
		goto W
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ef
	if ef != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
W:
	aO = 44
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		A = aO
		B = e
		C = d
		D = c
		E = b
		goto e
	}
	eg = 0
	eh = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[212])))
	ix = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[229])))
	iy = m.Env.PyDict_SetItem(m, x, iw, ix)
	a = m.M
	if iy < eg {
		g = aO
		f = e
		h = eg
		i = x
		j = d
		k = c
		l = b
		goto a
	}
	b0 = 0
	ei = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[207])))
	iA = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[202])))
	iB = m.Env.PyDict_SetItem(m, x, iz, iA)
	a = m.M
	if iB < b0 {
		g = aO
		f = e
		h = b0
		i = x
		j = d
		k = c
		l = b
		goto a
	}
	aP = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[230])))
	iD = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[206])))
	iE = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[175])))
	iF = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[231])))
	Q = Fn5294(m, aP+840768, iC, iD, iE, iF)
	a = m.M
	if Q == 0 {
		g = aO
		f = e
		h = b0
		i = x
		j = d
		k = c
		l = b
		goto a
	}
	iG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+76)) = x
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ + 1
	if aQ == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ
	if aQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	iH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iI = m.G16
	iJ = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[232])))
	if iH != iI {
		goto a6
	}
	iK = m.Env.PyDict_SetItem(m, b, ej, Q)
	a = m.M
	ek = iK
a7:
	el = 0
	if el <= ek {
		goto a8
	}
	g = aO
	f = e
	h = Q
	i = el
	j = d
	k = c
	l = b
	goto a
a6:
	iL = m.Env.PyObject_SetItem(m, b, ej, Q)
	a = m.M
	ek = iL
	goto a7
a8:
	em = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < em {
		goto X
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = en
	if en != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
X:
	aR = 47
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		A = aR
		B = e
		C = d
		D = c
		E = b
		goto e
	}
	eo = 0
	ep = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[212])))
	iN = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[233])))
	iO = m.Env.PyDict_SetItem(m, y, iM, iN)
	a = m.M
	if iO < eo {
		g = aR
		f = e
		h = y
		i = eo
		j = d
		k = c
		l = b
		goto a
	}
	b1 = 0
	eq = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[207])))
	iQ = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[202])))
	iR = m.Env.PyDict_SetItem(m, y, iP, iQ)
	a = m.M
	if iR < b1 {
		g = aR
		f = e
		h = y
		i = b1
		j = d
		k = c
		l = b
		goto a
	}
	aS = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[234])))
	iT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[206])))
	iU = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[175])))
	iV = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[235])))
	R = Fn5294(m, aS+840784, iS, iT, iU, iV)
	a = m.M
	if R == 0 {
		g = aR
		f = e
		h = y
		i = b1
		j = d
		k = c
		l = b
		goto a
	}
	iW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+76)) = y
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aT {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aT + 1
	if aT == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aT
	if aT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	iX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iY = m.G16
	iZ = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[236])))
	if iX != iY {
		goto a9
	}
	i0 = m.Env.PyDict_SetItem(m, b, er, R)
	a = m.M
	es = i0
ba:
	et = 0
	if et <= es {
		goto bb
	}
	g = aR
	f = e
	h = et
	i = R
	j = d
	k = c
	l = b
	goto a
a9:
	i1 = m.Env.PyObject_SetItem(m, b, er, R)
	a = m.M
	es = i1
	goto ba
bb:
	eu = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eu {
		goto Y
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ev
	if ev != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Y:
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[205])))
	U = Fn5295(m, d, i3, c, b)
	a = m.M
	if U == 0 {
		A = 12
		B = e
		C = d
		D = c
		E = b
		goto e
	}
	i4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	Fn5296(m, e, U)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ew {
		goto Z
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ex
	if ex != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Z:
	ey = 0
	ez = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[175])))
	i6 = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[205])))
	i7 = m.Env.PyDict_SetItem(m, i5, i6, U)
	a = m.M
	if !(ey <= i7) {
		ar = 12
		as = ey
		at = U
		au = d
		av = c
		aw = b
		goto m
	}
	eA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eA {
		goto aa
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eB
	if eB != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aa:
	eC = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < eC {
		goto ab
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = eD
	if eD != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ab:
	eE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eE {
		goto ac
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eF
	if eF != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ac:
	eG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eG {
		goto ad
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eH
	if eH != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		n = 51
		o = 1
		goto b
	}
	eI = 0
	b2 = 51
	eJ = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[237])))
	i9 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[238])))
	ja = m.Env.PyDict_SetItem(m, z, i8, i9)
	a = m.M
	if ja < eI {
		X = b2
		Y = eI
		Z = z
		goto h
	}
	b3 = 0
	eK = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[207])))
	jc = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[239])))
	jd = m.Env.PyDict_SetItem(m, z, jb, jc)
	a = m.M
	if jd < b3 {
		X = b2
		Y = b3
		Z = z
		goto h
	}
	aU = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[240])))
	jf = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[206])))
	jg = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[175])))
	jh = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[241])))
	V = Fn5294(m, aU+840800, je, jf, jg, jh)
	a = m.M
	if V == 0 {
		X = b2
		Y = b3
		Z = z
		goto h
	}
	ji = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+76)) = z
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aV + 1
	if aV == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aV
	if aV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
x:
	eL = 0
	eM = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[175])))
	jk = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[240])))
	jl = m.Env.PyDict_SetItem(m, jj, jk, V)
	a = m.M
	if !(eL <= jl) {
		a0 = 51
		a1 = V
		a2 = eL
		goto j
	}
	eN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eN {
		goto ae
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eO
	if eO != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ae:
	I = m.Env.PyDict_New(m)
	a = m.M
	if I == 0 {
		n = 62
		o = 1
		goto b
	}
	eP = 0
	eQ = 62
	eR = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[242])))
	jn = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[243])))
	jo = m.Env.PyDict_SetItem(m, I, jm, jn)
	a = m.M
	if jo < eP {
		a0 = eQ
		a1 = I
		a2 = eP
		goto j
	}
	eS = 0
	eT = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[207])))
	jq = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[244])))
	jr = m.Env.PyDict_SetItem(m, I, jp, jq)
	a = m.M
	if jr < eS {
		goto af
	}
	aW = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[245])))
	jt = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[206])))
	ju = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[175])))
	jv = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[246])))
	W = Fn5294(m, aW+840816, js, jt, ju, jv)
	a = m.M
	if W == 0 {
		goto af
	}
	jw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+76)) = I
	aX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aX {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aX + 1
	if aX == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aX
	if aX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
y:
	eU = 0
	eV = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[175])))
	jy = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[245])))
	jz = m.Env.PyDict_SetItem(m, jx, jy, W)
	a = m.M
	if eU <= jz {
		goto bc
	}
	X = 62
	Y = eU
	Z = W
	goto h
af:
	fc = eQ
	fd = I
	fe = 0
	ff = eS
	goto aO
bc:
	eW = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eW {
		goto ag
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eX
	if eX != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ag:
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == 0 {
		n = 92
		o = 1
		goto b
	}
	eY = 0
	bm = 92
	eZ = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[242])))
	jB = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[243])))
	jC = m.Env.PyDict_SetItem(m, s, jA, jB)
	a = m.M
	if jC < eY {
		X = bm
		Y = eY
		Z = s
		goto h
	}
	e0 = 0
	e1 = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[247])))
	jE = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[248])))
	jF = m.Env.PyDict_SetItem(m, s, jD, jE)
	a = m.M
	if jF < e0 {
		X = bm
		Y = e0
		Z = s
		goto h
	}
	b4 = 0
	e2 = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[207])))
	jH = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[249])))
	jI = m.Env.PyDict_SetItem(m, s, jG, jH)
	a = m.M
	if jI < b4 {
		X = bm
		Y = b4
		Z = s
		goto h
	}
	aY = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[250])))
	jK = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[206])))
	jL = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[175])))
	jM = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[251])))
	S = Fn5294(m, aY+840832, jJ, jK, jL, jM)
	a = m.M
	if S == 0 {
		X = bm
		Y = b4
		Z = s
		goto h
	}
	jN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	jO = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(S)+64)) = b5
	e3 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < e3 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = e3 + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(S)+76)) = s
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ + 1
	if aZ == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ
	if aZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	e4 = 0
	e5 = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[175])))
	jQ = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[250])))
	jR = m.Env.PyDict_SetItem(m, jP, jQ, S)
	a = m.M
	if !(e4 <= jR) {
		a0 = 92
		a1 = S
		a2 = e4
		goto j
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < e6 {
		goto ah
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = e7
	if e7 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ah:
	an = m.Env.PyDict_New(m)
	a = m.M
	if an == 0 {
		goto g
	}
	e8 = 0
	e9 = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[175])))
	jT = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[253])))
	jU = m.Env.PyDict_SetItem(m, jS, jT, an)
	a = m.M
	if !(e8 <= jU) {
		a0 = 1
		a1 = an
		a2 = e8
		goto j
	}
	fa = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fa {
		goto f
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fb
	if fb != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto f
au:
	j2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j2 != 0 {
		goto f
	}
	j3 = m.G1
	j4 = m.G3
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	m.Env.PyErr_SetString(m, j5, j3+48068)
	a = m.M
	goto f
as:
	fG = 0
	goto at
}
func Fn5365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ht, b, cJ, hu, bE, bF, cK, bG, cL, hv, hw, cM, hx, cN, hy, cO int32
	var bH, hz, bg, hA, hB, hC, bh, cP, cQ, bi, cR, bI, bJ, cS, hD, cT int32
	var hE, hF, hG, aC, an, hH, cU, cV, cW, hI, hJ, hK, bj, cX, cY, cZ int32
	var Z, c0, bk, d, bK, hL, hM, c1, c2, aD, ao, aE, aF, aG, aH, aI int32
	var c3, hN, bL, hO, aJ, c4, c5, hP, hQ, hR, c6, E, hS, c7, hT, c8 int32
	var hU, hV, aa, c9, da, db, hW, hX, F, hY, hZ, h0, h1, h2, bM, dc int32
	var dd, de, df, bN, dg, dh, T, h3, bO, ab, h4, di, bP, dj, bQ, dk int32
	var h5, j, ac, k, dl, h6, bR, h7, aK, dm, dn, h8, h9, ia, do, G int32
	var ib, dp, ic, dq, id, ie, H, dr, ds, ig, ih, bS, bT, dt, du, dv int32
	var dw, ap, aL, dx, dy, f, dz, dA, dB, dC, dD, ii, ij, dE, dF, bl int32
	var dG, ik, dH, bU, dI, dJ, aM, il, im, in, io, dK, dL, ip, iq, ir int32
	var bm, dM, bV, dN, dO, dP, bW, aN, aO, dQ, dR, i, dS, dT, is, bX int32
	var B, ad, it, iu, dU, dV, dW, dX, dY, U, V, dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, aq, ar, d7, d8, d9, iv, bY, iw, aP, ea, eb, ix, iy int32
	var iz, ec, I, iA, iB, bZ, b0, ed, ee, ef, eg, eh, aQ, as, ei, ej int32
	var ek, el, em, en, eo, c, g, iC, iD, iE, iF, ep, eq, er, b1, es int32
	var et, eu, iG, b2, iH, aR, ev, ew, iI, iJ, iK, ex, J, iL, iM, b3 int32
	var b4, ey, ez, eA, eB, eC, aS, at, eD, l, eE, eF, eG, eH, b5, eI int32
	var iN, b6, iO, aT, eJ, eK, iP, iQ, iR, eL, K, iS, eM, iT, eN, iU int32
	var iV, L, eO, eP, iW, iX, b7, b8, eQ, eR, eS, eT, eU, aU, au, eV int32
	var W, eW, eX, eY, eZ, iY, e0, iZ, e1, i0, i1, ae, e2, e3, e, e4 int32
	var e5, e6, i2, b9, i3, aV, e7, e8, i4, i5, i6, e9, N, i7, fa, i8 int32
	var fb, i9, ja, af, fc, fd, fe, ff, fg, jb, fh, jc, fi, jd, je, n int32
	var ca, jf, aW, jg, jh, cb, ji, jj, jk, fj, O, jl, jm, jn, jo, jp int32
	var cc, fk, fl, jq, aX, fm, fn, jr, fo, js, fp, jt, ju, ag, bn, fq int32
	var fr, fs, ft, ah, fu, jv, cd, jw, aY, fv, fw, jx, jy, jz, fx, P int32
	var jA, jB, aZ, a0, fy, fz, ce, cf, fA, fB, ai, X, bo, bp, fC, o int32
	var fD, fE, fF, fG, fH, jC, jD, bq, fI, fJ, fK, fL, jE, fM, jF, fN int32
	var jG, jH, cg, ch, ci, fO, aj, ak, fP, fQ, fR, cj, br, bs, fS, fT int32
	var fU, fV, fW, jI, fX, fY, jJ, jK, jL, Y, fZ, f0, f1, f2, f3, f4 int32
	var jM, h, jN, al, jO, s, jP, jQ, jR, a1, ck, cl, f5, f6, cm, cn int32
	var f7, co, jS, cp, f8, jT, f9, cq, ga, cr, cs, gb, gc, ct, gd, jU int32
	var p, bt, jV, jW, ge, cu, gf, C, gg, gh, jX, gi, q, gj, t, gk int32
	var gl, gm, gn, a2, gp, gq, gr, gs, Q, R, S, gt, gu, a3, gv, gw int32
	var gx, gy, gz, gA, gB, bu, gC, gD, gE, gF, gG, gH, cv, cw, cx, cy int32
	var gI, bv, gJ, gK, gL, gM, gN, gO, bw, bx, by, bz, gP, gQ, a4, a5 int32
	var a6, am, a7, cz, cA, cB, cC, cD, gR, gS, cE, cF, cG, cH, cI, bA int32
	var a8, a9, ba, bb, bc, bd, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2 int32
	var g3, g4, g5, g6, g7, g8, g9, ha, bB, u, v, w, x, y, z, A int32
	var hb, av, aw, ax, ay, az, aA, aB, hc, hd, he, hf, hg, hh, hi, hj int32
	var hk, hl, hm, hn, ho, r, D, bC, hp, hq, bD, hr, hs, be, bf int32
	var jY int64
	_, _, _, _, _, _ = hC, hH, hK, io, ir, jL
	ht = m.G0
	b = ht - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	cJ = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hu
	jY = *(*int64)(unsafe.Add(a, uint32(cJ)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jY
	if l3 == 0 {
		goto U
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bE < 0 {
		goto s
	}
	if bE == 0 {
		goto U
	}
	switch l2 {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto a7
	default:
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 20807
	hH = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto a9
	}
	cU = an + 6718
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cU
	if l2 < 1 {
		goto bb
	}
	cV = 2
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cV
	if l2 < 1 {
		goto bd
	}
	cW = an + 27538
be:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cW
	hI = m.G15
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = m.Env.PyErr_Format(m, hJ, an+124398, b)
	a = m.M
i:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bj == 0 {
		goto t
	}
	cX = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cX {
		goto t
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = cY
	if cY != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
t:
	cZ = m.G1
	Fn5297(m, cZ+20771, 92, cZ+3007)
	a = m.M
	be = b
	bf = 0
j:
	m.G0 = be + 128
	return bf
d:
	bC = *(*int32)(unsafe.Add(a, uint32(r)+120))
	if bC == 0 {
		goto u
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hp {
		goto u
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hq
	if hq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
u:
	bD = *(*int32)(unsafe.Add(a, uint32(r)+124))
	if bD == 0 {
		be = r
		bf = D
		goto j
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hr {
		be = r
		bf = D
		goto j
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = hs
	if hs != 0 {
		be = r
		bf = D
		goto j
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	be = r
	bf = D
	goto j
X:
	m.Env.X_Py_Dealloc(m, hm)
	a = m.M
	r = hn
	D = ho
	goto d
v:
	if aA == 0 {
		goto w
	}
	hc = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hc {
		goto w
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hd
	if hd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
w:
	if aB == 0 {
		goto x
	}
	he = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < he {
		goto x
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hf
	if hf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
x:
	if ay == 0 {
		goto y
	}
	hg = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hg {
		goto y
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hh
	if hh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
y:
	if aw == 0 {
		goto z
	}
	hi = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hi {
		goto z
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hj
	if hj != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
z:
	if av == 0 {
		r = ax
		D = az
		goto d
	}
	hk = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hk {
		r = ax
		D = az
		goto d
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hl
	if hl != 0 {
		r = ax
		D = az
		goto d
	}
	hm = av
	hn = ax
	ho = az
	goto X
a:
	hb = m.G1
	Fn5297(m, hb+20771, z, hb+3007)
	a = m.M
	av = u
	aw = v
	ax = w
	ay = x
	az = 0
	aA = y
	aB = A
	goto v
Y:
	bB = 0
	u = g9
	v = bB
	w = b
	x = bB
	y = bB
	z = ha
	A = bB
	goto a
Z:
	g9 = g8
	ha = 103
	goto Y
e:
	if aD != 0 {
		goto aa
	}
	c3 = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[175])))
	bL = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[200])))
	hO = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, hN, bL, hO)
	a = m.M
	if aJ == 0 {
		goto bf
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < c4 {
		E = aJ
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = c4 + 1
	E = aJ
ab:
	hS = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[256])))
	hT = *(*int32)(unsafe.Add(a, uint32(E)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(hT)+72))
	if c8 == 0 {
		goto bg
	}
	hU = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, E, c7)
	a = m.M
	aa = hU
bh:
	if aa != 0 {
		goto bi
	}
	c9 = 0
	bw = c9
	bx = c9
	by = E
	bz = 103
bj:
	gP = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gP {
		a4 = bw
		a5 = bx
		a6 = bz
		goto A
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gQ
	if gQ != 0 {
		a4 = bw
		a5 = bx
		a6 = bz
		goto A
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	a4 = bw
	a5 = bx
	a6 = bz
A:
	am = 0
	if a4 == am {
		cE = a5
		cF = am
		cG = am
		cH = a6
		cI = am
		goto bk
	}
	a7 = a4
	cz = am
	cA = a5
	cB = am
	cC = am
	cD = a6
ac:
	gR = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gR {
		goto ad
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gS
	if gS != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
ad:
	cE = cA
	cF = cC
	cG = cB
	cH = cD
	cI = cz
bk:
	bA = 0
	if cE == bA {
		u = bA
		v = bA
		w = b
		x = cF
		y = cG
		z = cH
		A = cI
		goto a
	}
	a8 = bA
	a9 = cE
	ba = cF
	bb = cG
	bc = cH
	bd = cI
ae:
	gT = 0
	gU = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gU {
		u = gT
		v = a8
		w = b
		x = ba
		y = bb
		z = bc
		A = bd
		goto a
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gV
	if gV != 0 {
		u = gT
		v = a8
		w = b
		x = ba
		y = bb
		z = bc
		A = bd
		goto a
	}
	gW = a8
	gX = a9
	gY = ba
	gZ = bb
	g0 = bc
	g1 = bd
bl:
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
	g2 = 0
	g3 = gW
	g4 = gY
	g5 = gZ
	g6 = g0
	g7 = g1
bm:
	u = g2
	v = g3
	w = b
	x = g4
	y = g5
	z = g6
	A = g7
	goto a
B:
	c0 = m.G18
	bk = *(*int32)(unsafe.Add(a, uint32(b)+120))
	d = b + 108
	bK = base.B2i32(Z == c0)
	if Z == c0 {
		aD = bK
		ao = bk
		aE = d
		aF = d
		aG = d
		aH = d
		aI = d
		goto e
	}
	hL = m.G17
	if Z == hL {
		aD = bK
		ao = bk
		aE = d
		aF = d
		aG = d
		aH = d
		aI = d
		goto e
	}
	hM = m.G5
	if Z == hM {
		aD = bK
		ao = bk
		aE = d
		aF = d
		aG = d
		aH = d
		aI = d
		goto e
	}
	c1 = 0
	c2 = m.Env.PyObject_IsTrue(m, Z)
	a = m.M
	if c2 < c1 {
		g8 = c1
		goto Z
	}
	aD = c2
	ao = bk
	aE = d
	aF = d
	aG = d
	aH = d
	aI = d
	goto e
U:
	switch l2 + -1 {
	case 0:
		bI = 0
		goto af
	case 1:
		goto bn
	default:
		goto a8
	}
s:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bh == 0 {
		goto i
	}
	cP = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cP {
		goto i
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = cQ
	if cQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	goto i
V:
	hv = m.G1
	hw = Fn5338(m, l3, l1+l2<<2, b+104, b+120, l2, bE, hv+20807)
	a = m.M
	if hw < 0 {
		goto s
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cM != 0 {
		bH = cM
		goto bo
	}
	hx = m.G17
	cN = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < cN {
		goto bp
	}
	hy = m.G17
	*(*int32)(unsafe.Add(a, uint32(hy))) = cN + 1
bp:
	cO = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cO
	bH = cO
bo:
	if l2 != 0 {
		Z = bH
		goto B
	}
	hz = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if hz != 0 {
		Z = bH
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	bg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bg + 20807
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bg + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bg + 124857
	hA = m.G15
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_Format(m, hB, bg+124398, b+80)
	a = m.M
	goto s
W:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)))
	cL = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cL {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cL + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bG
	goto V
a7:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cK {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cK + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bF
	goto W
af:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	cS = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cS {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cS + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bJ
	if bI != 0 {
		Z = bI
		goto B
	}
	hD = m.G17
	cT = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < cT {
		goto bt
	}
	hE = m.G17
	*(*int32)(unsafe.Add(a, uint32(hE))) = cT + 1
bt:
	hF = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aC = b + 108
	aD = 0
	ao = hG
	aE = aC
	aF = aC
	aG = aC
	aH = aC
	aI = aC
	goto e
bn:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cR {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cR + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bi
	bI = bi
	goto af
a9:
	cU = an + 7192
	goto ba
bb:
	cV = 1
	goto bc
bd:
	cW = an + 124857
	goto be
ag:
	g8 = 0
	goto Z
c:
	f4 = *(*int32)(unsafe.Add(a, uint32(T)+88))
	if f4 != 0 {
		goto bv
	}
	h = 0
bw:
	jN = m.G42
	al = *(*int32)(unsafe.Add(a, uint32(jN)))
	jO = m.G15
	if h == al {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(jO)))
	if h == s {
		goto k
	}
	jP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+84))
	if -1 < jQ {
		goto ah
	}
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if jR&64 == 0 {
		goto ah
	}
	if al == 0 {
		goto bx
	}
	a1 = 1
	if h == al {
		p = a1
		goto b
	}
	if h == s {
		p = a1
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if ck != 0 {
		goto by
	}
	cl = h
bz:
	if cl == 0 {
		goto bA
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(cl)+128))
	if f5 != al {
		cl = f5
		goto bz
	}
	p = a1
b:
	bt = p
C:
	ge = bt
bB:
	if ge != 0 {
		goto k
	}
	cu = 0
	cv = cu
	cw = cu
	cx = cu
	cy = 109
bC:
	gI = *(*int32)(unsafe.Add(a, uint32(T)+92))
	bv = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = ac
	if bv == 0 {
		goto D
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gJ {
		goto D
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gK
	if gK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
D:
	if k == 0 {
		goto E
	}
	gL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gL {
		goto E
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gM
	if gM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	if j == 0 {
		goto F
	}
	gN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gN {
		goto F
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gO
	if gO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	if cx == 0 {
		a4 = cv
		a5 = cw
		a6 = cy
		goto A
	}
	bw = cv
	bx = cw
	by = cx
	bz = cy
	goto bj
ai:
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
	goto c
l:
	f1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f1 {
		goto c
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = f2
	if f2 != 0 {
		goto c
	}
	f3 = f
	goto ai
f:
	if Y == 0 {
		goto c
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fZ {
		goto c
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = f0
	if f0 != 0 {
		goto c
	}
	f3 = Y
	goto ai
aj:
	fV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fV {
		goto ak
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fW
	if fW != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ak:
	jI = Fn5359(m)
	a = m.M
	if jI != 0 {
		Y = B
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fU
	fX = m.G1
	if B != 0 {
		goto bD
	}
	fY = 27538
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fX + fY
	jJ = m.G9
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jL = m.Env.PyErr_Format(m, jK, fX+52812, b+64)
	a = m.M
	Y = B
	goto f
al:
	g9 = fT
	ha = 114
	goto Y
am:
	fT = 0
	goto al
g:
	iC = m.G18
	if c == iC {
		goto an
	}
	iD = m.G17
	if c == iD {
		goto an
	}
	iE = m.G5
	if c != iE {
		goto bF
	}
an:
	iF = m.G18
	er = base.B2i32(c == iF)
bG:
	if er != 0 {
		goto bH
	}
	b1 = 0
	es = m.Env.PyDict_New(m)
	a = m.M
	if es == b1 {
		goto bI
	}
	et = 0
	av = b1
	aw = et
	ax = b
	ay = et
	az = es
	aA = c
	aB = g
	goto v
bJ:
	d9 = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[175])))
	bY = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[245])))
	iw = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, iv, bY, iw)
	a = m.M
	if aP == 0 {
		goto bK
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ea {
		I = aP
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ea + 1
	I = aP
ao:
	iA = *(*int32)(unsafe.Add(a, uint32(I)+4))
	iB = m.G12
	if iA == iB {
		goto bL
	}
	eh = -2147483647
	aQ = I
	as = 0
	ei = aF
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = as
	ej = Fn5300(m, aQ, ei, eh)
	a = m.M
	if as == 0 {
		goto G
	}
	ek = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ek {
		goto G
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = el
	if el != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
G:
	em = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < em {
		goto ap
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = en
	if en != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ap:
	eo = 0
	if ej == eo {
		fT = eo
		goto al
	}
	c = ej
	g = 0
	goto g
aa:
	T = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h3 = *(*int32)(unsafe.Add(a, uint32(T)+92))
	bO = h3
bN:
	ab = *(*int32)(unsafe.Add(a, uint32(bO)))
	if ab == 0 {
		goto bO
	}
	h4 = m.G5
	if ab != h4 {
		goto bP
	}
bO:
	di = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	if di != 0 {
		bO = di
		goto bN
	}
	bP = 0
	j = bP
	ac = bP
	k = bP
bQ:
	dl = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[175])))
	bR = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[199])))
	h7 = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, h6, bR, h7)
	a = m.M
	if aK == 0 {
		goto bR
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dm {
		G = aK
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = dm + 1
	G = aK
aq:
	ib = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[257])))
	ic = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(ic)+72))
	if dq == 0 {
		goto bS
	}
	id = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, G, dp)
	a = m.M
	H = id
bT:
	if H != 0 {
		goto bU
	}
	aq = G
	ar = 0
H:
	d7 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < d7 {
		Y = ar
		goto f
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = d8
	if d8 != 0 {
		Y = ar
		goto f
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	Y = ar
	goto f
bf:
	c5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c5 == 0 {
		goto bV
	}
	hP = m.G22
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = m.Env.PyErr_GivenExceptionMatches(m, c5, hQ)
	a = m.M
	if hR == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bV:
	c6 = Fn5299(m, bL)
	a = m.M
	if c6 == 0 {
		goto ag
	}
	E = c6
	goto ab
bg:
	hV = m.Env.PyObject_GetAttr(m, E, c7)
	a = m.M
	aa = hV
	goto bh
bi:
	da = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < da {
		goto ar
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = db
	if db != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ar:
	hW = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[258])))
	F = m.Env.PyObject_RichCompare(m, aa, hX, int32(5))
	a = m.M
	if F != 0 {
		goto bW
	}
	df = 0
bX:
	bN = 0
	a7 = aa
	cz = bN
	cA = df
	cB = bN
	cC = bN
	cD = 103
	goto ac
bY:
	dg = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dg {
		goto as
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dh
	if dh != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
as:
	if bM == 0 {
		goto bJ
	}
	goto aa
bW:
	hY = m.G18
	if F == hY {
		goto at
	}
	hZ = m.G17
	if F == hZ {
		goto at
	}
	h0 = m.G5
	if F != h0 {
		goto bZ
	}
at:
	h1 = m.G18
	bM = base.B2i32(F == h1)
b0:
	dc = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dc {
		goto au
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dd
	if dd != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
au:
	de = 0
	if de <= bM {
		goto bY
	}
	df = de
	goto bX
bZ:
	h2 = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	bM = h2
	goto b0
bP:
	dj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dj {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dj + 1
b1:
	bQ = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < dk {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dk + 1
b2:
	h5 = m.Env.PyException_GetTraceback(m, ab)
	a = m.M
	j = h5
	ac = ab
	k = bQ
	goto bQ
bR:
	dn = m.Env.PyErr_Occurred(m)
	a = m.M
	if dn == 0 {
		goto b3
	}
	h8 = m.G22
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = m.Env.PyErr_GivenExceptionMatches(m, dn, h9)
	a = m.M
	if ia == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b3:
	do = Fn5299(m, bR)
	a = m.M
	if do == 0 {
		goto c
	}
	G = do
	goto aq
bS:
	ie = m.Env.PyObject_GetAttr(m, G, dp)
	a = m.M
	H = ie
	goto bT
bU:
	dr = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dr {
		goto av
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ds
	if ds != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
av:
	ig = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ih = m.G12
	if ig == ih {
		goto b4
	}
	ap = 0
	aL = H
	dx = -2147483647
	dy = aE
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	f = Fn5300(m, aL, dy, dx)
	a = m.M
	if ap == 0 {
		goto I
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dz {
		goto I
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dA
	if dA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
I:
	dB = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dB {
		goto aw
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dC
	if dC != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aw:
	if f == 0 {
		goto c
	}
	dD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ii = m.G13
	if dD == ii {
		goto b6
	}
	ij = m.G14
	if dD != ij {
		goto b7
	}
	dE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dE != 2 {
		aM = dE
		goto ax
	}
	dF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dG {
		dH = dF
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dG + 1
	ik = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dH = ik
b8:
	bU = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(bU)))
	if dI <= 1073741823 {
		dO = dI
		dP = bl
		bW = bU
		goto ay
	}
	aN = bl
	aO = bU
az:
	dQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dQ {
		U = aN
		V = aO
		goto m
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dR
	if dR == 0 {
		dW = f
		dX = aN
		dY = aO
		goto aA
	}
	U = aN
	V = aO
m:
	if k == 0 {
		goto J
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dZ {
		goto J
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d0
	if d0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	if ac == 0 {
		goto K
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < d1 {
		goto K
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = d2
	if d2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
K:
	if j == 0 {
		c = U
		g = V
		goto g
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d3 {
		c = U
		g = V
		goto g
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d4
	if d4 != 0 {
		c = U
		g = V
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = U
	g = V
	goto g
b4:
	bS = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < dt {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = dt + 1
b9:
	du = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < du {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = du + 1
ca:
	dv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dv {
		goto aB
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dw
	if dw != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aB:
	ap = bT
	aL = bS
	dx = 2
	dy = b + 104
	goto b5
cb:
	d5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < d5 {
		aq = i
		ar = B
		goto H
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = d6
	if d6 != 0 {
		aq = i
		ar = B
		goto H
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	aq = i
	ar = B
	goto H
aA:
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
	U = dX
	V = dY
	goto m
b7:
	i = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if i == 0 {
		goto l
	}
	dS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dS {
		goto aC
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dT
	if dT != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aC:
	is = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(is)+112))
	B = m.T0[bX].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if B != 0 {
		goto cc
	}
	fU = 0
	goto aj
ay:
	*(*int32)(unsafe.Add(a, uint32(bW))) = dO + 1
	aN = dP
	aO = bW
	goto az
cd:
	bm = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dM {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dM + 1
ce:
	bV = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dN = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741824 <= dN {
		aN = bm
		aO = bV
		goto az
	}
	dO = dN
	dP = bm
	bW = bV
	goto ay
ax:
	if aM < 3 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	il = m.G1
	im = m.G9
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = m.Env.PyErr_Format(m, in, il+124482, b+32)
	a = m.M
	goto l
b6:
	dJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dJ == 2 {
		goto cd
	}
	aM = dJ
	goto ax
cf:
	if aM < 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aM
	dK = m.G1
	if aM != 0 {
		goto cg
	}
	dL = 27538
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dK + dL
	ip = m.G9
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = m.Env.PyErr_Format(m, iq, dK+52812, b+48)
	a = m.M
	goto l
cg:
	dL = 124857
	goto ch
cc:
	ad = m.T0[bX].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if ad == 0 {
		fU = 1
		goto aj
	}
	it = m.T0[bX].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	iu = Fn5352(m, it)
	a = m.M
	if iu < 0 {
		goto cb
	}
	dU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dU {
		U = B
		V = ad
		goto m
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dV
	if dV != 0 {
		U = B
		V = ad
		goto m
	}
	dW = i
	dX = B
	dY = ad
	goto aA
bK:
	eb = m.Env.PyErr_Occurred(m)
	a = m.M
	if eb == 0 {
		goto ci
	}
	ix = m.G22
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	iz = m.Env.PyErr_GivenExceptionMatches(m, eb, iy)
	a = m.M
	if iz == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ci:
	ec = Fn5299(m, bY)
	a = m.M
	if ec == 0 {
		goto am
	}
	I = ec
	goto ao
bL:
	bZ = *(*int32)(unsafe.Add(a, uint32(I)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < ed {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = ed + 1
cj:
	ee = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ee {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ee + 1
ck:
	ef = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ef {
		goto aD
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eg
	if eg != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aD:
	eh = 2
	aQ = bZ
	as = b0
	ei = b + 104
	goto bM
n:
	fS = 0
	u = br
	v = fS
	w = b
	x = fS
	y = c
	z = bs
	A = g
	goto a
bF:
	ep = 0
	eq = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ep <= eq {
		er = eq
		goto bG
	}
	br = ep
	bs = 116
	goto n
bH:
	eu = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[175])))
	b2 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[240])))
	iH = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, iG, b2, iH)
	a = m.M
	if aR == 0 {
		goto cl
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ev {
		J = aR
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ev + 1
	J = aR
aE:
	iL = *(*int32)(unsafe.Add(a, uint32(J)+4))
	iM = m.G12
	if iL == iM {
		goto cm
	}
	eC = -2147483647
	aS = J
	at = 0
	eD = aG
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	l = Fn5300(m, aS, eD, eC)
	a = m.M
	if at == 0 {
		goto L
	}
	eE = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eE {
		goto L
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eF
	if eF != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
L:
	eG = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eG {
		goto aF
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eH
	if eH != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aF:
	b5 = 0
	if l != 0 {
		goto co
	}
	br = b5
	bs = 119
	goto n
bI:
	br = b1
	bs = 117
	goto n
aG:
	br = 0
	bs = 119
	goto n
cl:
	ew = m.Env.PyErr_Occurred(m)
	a = m.M
	if ew == 0 {
		goto cp
	}
	iI = m.G22
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = m.Env.PyErr_GivenExceptionMatches(m, ew, iJ)
	a = m.M
	if iK == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cp:
	ex = Fn5299(m, b2)
	a = m.M
	if ex == 0 {
		goto aG
	}
	J = ex
	goto aE
cm:
	b3 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ey {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = ey + 1
cq:
	ez = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ez {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = ez + 1
cr:
	eA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eA {
		goto aH
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eB
	if eB != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aH:
	eC = 2
	aS = b3
	at = b4
	eD = b + 104
	goto cn
co:
	eI = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[175])))
	b6 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[198])))
	iO = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, iN, b6, iO)
	a = m.M
	if aT == 0 {
		goto cs
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eJ {
		K = aT
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = eJ + 1
	K = aT
aI:
	iS = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[259])))
	iT = *(*int32)(unsafe.Add(a, uint32(K)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(iT)+72))
	if eN == 0 {
		goto ct
	}
	iU = m.T0[eN].(func(*base.Module, int32, int32) int32)(m, K, eM)
	a = m.M
	L = iU
cu:
	if L != 0 {
		goto cv
	}
	a7 = K
	cz = g
	cA = 0
	cB = c
	cC = l
	cD = 121
	goto ac
M:
	u = cj
	v = 0
	w = b
	x = l
	y = c
	z = 121
	A = g
	goto a
cs:
	eK = m.Env.PyErr_Occurred(m)
	a = m.M
	if eK == 0 {
		goto cw
	}
	iP = m.G22
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iR = m.Env.PyErr_GivenExceptionMatches(m, eK, iQ)
	a = m.M
	if iR == 0 {
		cj = b5
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cw:
	eL = Fn5299(m, b6)
	a = m.M
	if eL == 0 {
		cj = b5
		goto M
	}
	K = eL
	goto aI
ct:
	iV = m.Env.PyObject_GetAttr(m, K, eM)
	a = m.M
	L = iV
	goto cu
cv:
	eO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eO {
		goto aJ
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eP
	if eP != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aJ:
	iW = *(*int32)(unsafe.Add(a, uint32(L)+4))
	iX = m.G12
	if iW == iX {
		goto cx
	}
	eU = -2147483647
	aU = L
	au = 0
	eV = aH
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = au
	W = Fn5300(m, aU, eV, eU)
	a = m.M
	if au == 0 {
		goto N
	}
	eW = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eW {
		goto N
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eX
	if eX != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
N:
	eY = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eY {
		goto aK
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eZ
	if eZ != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aK:
	if W != 0 {
		goto cz
	}
	cj = 0
	goto M
cx:
	b7 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < eQ {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = eQ + 1
cA:
	eR = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < eR {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = eR + 1
cB:
	eS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eS {
		goto aL
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eT
	if eT != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aL:
	eU = 2
	aU = b7
	au = b8
	eV = b + 104
	goto cy
cz:
	iY = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[260])))
	iZ = *(*int32)(unsafe.Add(a, uint32(W)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(iZ)+72))
	if e1 == 0 {
		goto cC
	}
	i0 = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, W, e0)
	a = m.M
	ae = i0
cD:
	if ae != 0 {
		goto cE
	}
	a8 = 0
	a9 = W
	ba = l
	bb = c
	bc = 121
	bd = g
	goto ae
cC:
	i1 = m.Env.PyObject_GetAttr(m, W, e0)
	a = m.M
	ae = i1
	goto cD
cE:
	e2 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < e2 {
		goto aM
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = e3
	if e3 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aM:
	e = Fn5353(m, ae)
	a = m.M
	if e != 0 {
		goto cF
	}
	aj = ae
	ak = 121
o:
	fP = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fQ {
		g2 = fP
		g3 = e
		g4 = l
		g5 = c
		g6 = ak
		g7 = g
		goto bm
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fR
	if fR != 0 {
		u = fP
		v = e
		w = b
		x = l
		y = c
		z = ak
		A = g
		goto a
	}
	gW = e
	gX = aj
	gY = l
	gZ = c
	g0 = ak
	g1 = g
	goto bl
cF:
	e4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < e4 {
		goto aN
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = e5
	if e5 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aN:
	e6 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[175])))
	b9 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[198])))
	i3 = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, i2, b9, i3)
	a = m.M
	if aV == 0 {
		goto cG
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < e7 {
		N = aV
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = e7 + 1
	N = aV
aO:
	i7 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[261])))
	i8 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(i8)+72))
	if fb == 0 {
		goto cH
	}
	i9 = m.T0[fb].(func(*base.Module, int32, int32) int32)(m, N, fa)
	a = m.M
	af = i9
cI:
	if af != 0 {
		goto cJ
	}
	a8 = e
	a9 = N
	ba = l
	bb = c
	bc = 122
	bd = g
	goto ae
aP:
	u = fO
	v = e
	w = b
	x = l
	y = c
	z = 122
	A = g
	goto a
aQ:
	fO = 0
	goto aP
cG:
	e8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e8 == 0 {
		goto cK
	}
	i4 = m.G22
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = m.Env.PyErr_GivenExceptionMatches(m, e8, i5)
	a = m.M
	if i6 == 0 {
		goto aQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cK:
	e9 = Fn5299(m, b9)
	a = m.M
	if e9 == 0 {
		goto aQ
	}
	N = e9
	goto aO
cH:
	ja = m.Env.PyObject_GetAttr(m, N, fa)
	a = m.M
	af = ja
	goto cI
cJ:
	fc = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fc {
		goto aR
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fd
	if fd != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aR:
	fe = m.Env.PyObject_IsInstance(m, e, af)
	a = m.M
	if fe == -1 {
		aj = af
		ak = 122
		goto o
	}
	ff = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ff {
		goto aS
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fg
	if fg != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aS:
	if fe != 0 {
		goto cL
	}
	ah = e
p:
	fu = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[175])))
	cd = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[205])))
	jw = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, jv, cd, jw)
	a = m.M
	if aY == 0 {
		goto cM
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fv {
		P = aY
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = fv + 1
	P = aY
aT:
	jA = *(*int32)(unsafe.Add(a, uint32(P)+4))
	jB = m.G12
	if jA == jB {
		goto cN
	}
	ai = P
	X = 0
	bo = -2147483648
	bp = aI
O:
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fC
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = X
	o = Fn5300(m, ai, bp, bo)
	a = m.M
	if X == fC {
		goto P
	}
	fD = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fD {
		goto P
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fE
	if fE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
P:
	fF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fF {
		goto aU
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fG
	if fG != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aU:
	if o == 0 {
		goto Q
	}
	fH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fH {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = fH + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	bq = m.Env.PyObject_VectorcallMethod(m, jD, b+104, int32(-2147483646), int32(0))
	a = m.M
	fI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fI {
		goto aV
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fJ
	if fJ != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aV:
	if bq != 0 {
		goto cP
	}
	ch = o
	ci = 127
aW:
	u = ch
	v = ah
	w = b
	x = l
	y = c
	z = ci
	A = g
	goto a
cL:
	jb = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[263])))
	jc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(jc)+72))
	if fi == 0 {
		goto cQ
	}
	jd = m.T0[fi].(func(*base.Module, int32, int32) int32)(m, e, fh)
	a = m.M
	n = jd
cR:
	ca = 0
	if n == ca {
		fO = ca
		goto aP
	}
	jf = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[264])))
	jg = m.G5
	if aW != jg {
		goto cS
	}
	jh = m.G5
	if n != jh {
		goto q
	}
	aX = 1
r:
	fm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fm {
		goto aX
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fn
	if fn != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aX:
	if aX != 0 {
		goto cT
	}
	ah = e
	goto p
cQ:
	je = m.Env.PyObject_GetAttr(m, e, fh)
	a = m.M
	n = je
	goto cR
cU:
	jq = m.Env.PyUnicode_Equal(m, n, aW)
	a = m.M
	aX = base.B2i32(jq != 0)
	goto r
q:
	fj = 122
	O = m.Env.PyObject_RichCompare(m, n, aW, int32(2))
	a = m.M
	if O == 0 {
		aj = n
		ak = fj
		goto o
	}
	jl = m.G18
	if O == jl {
		goto aY
	}
	jm = m.G17
	if O == jm {
		goto aY
	}
	jn = m.G5
	if O != jn {
		goto cV
	}
aY:
	jo = m.G18
	cc = base.B2i32(O == jo)
cW:
	fk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fk {
		goto aZ
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fl
	if fl != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aZ:
	if cc < 0 {
		aj = n
		ak = fj
		goto o
	}
	aX = cc
	goto r
cS:
	cb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ji = m.G10
	if cb == ji {
		goto q
	}
	jj = m.G26
	if cb != jj {
		goto cX
	}
	if n != aW {
		goto q
	}
	aX = 1
	goto r
cX:
	jk = m.G27
	if cb != jk {
		goto q
	}
	if n != aW {
		goto cU
	}
	aX = 1
	goto r
cV:
	jp = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	cc = jp
	goto cW
cT:
	jr = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[260])))
	js = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(js)+72))
	if fp == 0 {
		goto cY
	}
	jt = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, e, fo)
	a = m.M
	ag = jt
cZ:
	if ag != 0 {
		goto c0
	}
	u = ca
	v = e
	w = b
	x = l
	y = c
	z = 124
	A = g
	goto a
cY:
	ju = m.Env.PyObject_GetAttr(m, e, fo)
	a = m.M
	ag = ju
	goto cZ
c0:
	bn = Fn5353(m, ag)
	a = m.M
	if bn == 0 {
		aj = ag
		ak = 124
		goto o
	}
	fq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fq {
		goto a0
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fr
	if fr != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a0:
	fs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fs {
		ah = bn
		goto p
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ft
	if ft != 0 {
		ah = bn
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ah = bn
	goto p
Q:
	ch = 0
	ci = 126
	goto aW
cM:
	fw = m.Env.PyErr_Occurred(m)
	a = m.M
	if fw == 0 {
		goto c1
	}
	jx = m.G22
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = m.Env.PyErr_GivenExceptionMatches(m, fw, jy)
	a = m.M
	if jz == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c1:
	fx = Fn5299(m, cd)
	a = m.M
	if fx == 0 {
		goto Q
	}
	P = fx
	goto aT
cN:
	aZ = *(*int32)(unsafe.Add(a, uint32(P)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	fy = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fy {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = fy + 1
c2:
	fz = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fz {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fz + 1
c3:
	ce = 1
	cf = b + 104
	fA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fA {
		ai = aZ
		X = a0
		bo = ce
		bp = cf
		goto O
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fB
	if fB != 0 {
		ai = aZ
		X = a0
		bo = ce
		bp = cf
		goto O
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	ai = aZ
	X = a0
	bo = ce
	bp = cf
	goto O
cP:
	fK = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fK {
		goto a1
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fL
	if fL != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
a1:
	jE = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[265])))
	jF = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(jF)+72))
	if fN == 0 {
		goto c4
	}
	jG = m.T0[fN].(func(*base.Module, int32, int32) int32)(m, o, fM)
	a = m.M
	cg = jG
c5:
	if cg == 0 {
		goto c6
	}
	av = o
	aw = ah
	ax = b
	ay = l
	az = cg
	aA = c
	aB = g
	goto v
c4:
	jH = m.Env.PyObject_GetAttr(m, o, fM)
	a = m.M
	cg = jH
	goto c5
c6:
	ch = o
	ci = 128
	goto aW
bD:
	fY = 124857
	goto bE
bv:
	jM = *(*int32)(unsafe.Add(a, uint32(f4)+4))
	h = jM
	goto bw
k:
	gf = m.G1
	Fn5297(m, gf+20771, 109, gf+3007)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(T)+88))
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(T)+88)) = gg
	if C != 0 {
		goto c7
	}
	gh = *(*int32)(unsafe.Add(a, uint32(T)+92))
	jX = *(*int32)(unsafe.Add(a, uint32(gh)))
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(gh))) = gi
	Q = gg
	R = gi
	S = jX
h:
	if S == 0 {
		goto R
	}
	gt = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gt {
		goto R
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gu
	if gu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
R:
	a3 = m.Env.PyDict_New(m)
	a = m.M
	if a3 != 0 {
		goto c8
	}
	cv = Q
	cw = R
	cx = C
	cy = 111
	goto bC
ah:
	jV = m.Env.PyErr_GivenExceptionMatches(m, h, al)
	a = m.M
	if jV != 0 {
		goto k
	}
	jW = m.Env.PyErr_GivenExceptionMatches(m, h, s)
	a = m.M
	ge = jW
	goto bB
bx:
	f9 = 1
	if h == s {
		p = f9
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if cq == 0 {
		goto c9
	}
	ga = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	if 1 <= ga {
		goto da
	}
	bt = 0
	goto C
bA:
	jS = m.G24
	if al == jS {
		p = a1
		goto b
	}
	cp = h
db:
	if cp == 0 {
		goto dc
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(cp)+128))
	if f8 != s {
		cp = f8
		goto db
	}
	p = a1
	goto b
by:
	f6 = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	if !(1 <= f6) {
		bt = 0
		goto C
	}
	cm = ck + 16
	cn = f6 + -1
dd:
	f7 = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = base.B2i32(f7 == al) | base.B2i32(f7 == s)
	if co != 0 {
		p = co
		goto b
	}
	if cn != 0 {
		cm = cm + 4
		cn = cn + -1
		goto dd
	}
	p = co
	goto b
dc:
	jT = m.G24
	bt = base.B2i32(s == jT)
	goto C
c9:
	ct = h
de:
	if ct == 0 {
		goto df
	}
	gd = *(*int32)(unsafe.Add(a, uint32(ct)+128))
	if gd != s {
		ct = gd
		goto de
	}
	p = f9
	goto b
da:
	cr = cq + 16
	cs = ga + -1
dg:
	gb = *(*int32)(unsafe.Add(a, uint32(cr)))
	gc = base.B2i32(gb == s)
	if gb == s {
		p = gc
		goto b
	}
	if cs != 0 {
		cr = cr + 4
		cs = cs + -1
		goto dg
	}
	p = gc
	goto b
df:
	jU = m.G24
	p = base.B2i32(s == jU)
	goto b
c7:
	q = *(*int32)(unsafe.Add(a, uint32(C)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gj {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = gj + 1
dh:
	t = m.Env.PyException_GetTraceback(m, C)
	a = m.M
	if t == 0 {
		goto a2
	}
	gk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gk {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = gk + 1
a2:
	gl = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gl {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = gl + 1
di:
	gm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gm {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = gm + 1
dj:
	gn = *(*int32)(unsafe.Add(a, uint32(T)+92))
	a2 = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = C
	gp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gp {
		goto a3
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gq
	if gq != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	if t == 0 {
		Q = q
		R = 0
		S = a2
		goto h
	}
dk:
	gr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gr {
		Q = q
		R = t
		S = a2
		goto h
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gs
	if gs != 0 {
		Q = q
		R = t
		S = a2
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	Q = q
	R = t
	S = a2
	goto h
a3:
	if t != 0 {
		goto dk
	}
	Q = q
	R = 0
	S = a2
	goto h
c8:
	gv = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gv {
		goto a4
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gw
	if gw != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a4:
	gx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gx {
		goto a5
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gy
	if gy != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a5:
	gz = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gz {
		goto a6
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gA
	if gA != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a6:
	gB = *(*int32)(unsafe.Add(a, uint32(T)+92))
	bu = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = ac
	if bu == 0 {
		goto S
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gC {
		goto S
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gD
	if gD != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
S:
	if k == 0 {
		goto T
	}
	gE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gE {
		goto T
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gF
	if gF != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	if j == 0 {
		r = b
		D = a3
		goto d
	}
	gG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gG {
		r = b
		D = a3
		goto d
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gH
	if gH != 0 {
		r = b
		D = a3
		goto d
	}
	hm = j
	hn = b
	ho = a3
	goto X
}
func Fn6098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bz, iu, b, cp, d6, cq, cr, d7, cs, d8, ct, d9, cu, ea, cv, eb int32
	var iv, iw, ec, bA, ed, aG, ee, ix, ef, iy, eg, aH, iz, cw, iA, cx int32
	var iB, bB, eh, ei, bC, ej, cy, cz, cA, ek, cB, el, cC, em, bD, en int32
	var cD, iC, eo, iD, ep, aI, iE, eq, er, iF, iG, iH, al, F, es, bE int32
	var f, cE, cF, et, iI, eu, ev, am, iJ, cG, iK, ew, ex, ey, ez, eA int32
	var eB, eC, c, eD, eE, eF, eG, p, cH, cI, eH, iL, iM, iN, eI, eJ int32
	var iO, iP, iQ, eK, aJ, iR, iS, iT, iU, d, aK, iV, iW, iX, iY, eL int32
	var eM, eN, J, eO, j, G, eP, eQ, eR, eS, iZ, i0, aL, aM, eT, eU int32
	var eV, eW, i1, i2, eX, cJ, i3, eY, i4, i5, q, eZ, e0, i6, i7, e1 int32
	var bF, e2, cK, e3, e4, e5, e6, e7, K, e8, i8, cL, i9, aN, e9, fa int32
	var ja, jb, jc, fb, r, jd, fc, cM, je, fd, jf, jg, z, jh, fe, ji int32
	var ff, jj, jk, an, fg, aO, fh, fi, jl, jm, cN, cO, fj, fk, fl, fm int32
	var ao, fn, fo, aP, jn, fp, fq, fr, fs, ft, fu, fv, cP, cQ, fw, jo int32
	var cR, jp, aQ, fx, fy, jq, jr, js, fz, A, jt, fA, ju, fB, jv, jw int32
	var B, aR, fC, fD, jx, jy, cS, cT, fE, fF, fG, fH, ap, fI, aS, fJ int32
	var n, fK, fL, fM, fN, jz, jA, jB, fO, fP, fQ, jC, cU, bG, fR, g int32
	var fS, fT, bH, h, fU, jD, cV, jE, aT, fV, fW, jF, jG, jH, fX, C int32
	var jI, jJ, cW, cX, fY, fZ, f0, f1, aq, f2, f3, aU, jK, bI, f4, f5 int32
	var f6, f7, cY, f8, jL, jM, f9, ga, gb, bJ, jN, gc, gd, cZ, l, bK int32
	var ge, bL, bM, e, L, k, jO, jP, gf, jQ, c0, gg, c1, gh, c2, gi int32
	var c3, gj, gk, jR, jS, jT, gl, gm, gn, jU, jV, aV, aW, gp, gq, c4 int32
	var c5, gr, gs, H, N, bN, bO, jW, i, gt, gu, gv, gw, gx, jX, gy int32
	var aX, gz, jY, jZ, O, gA, gB, gC, gD, j0, j1, I, j2, j3, c6, c7 int32
	var gE, gF, gG, gH, gI, ar, bP, gJ, j4, P, gK, bQ, gL, gM, gN, gO int32
	var gP, gQ, gR, gS, gT, Q, j5, j6, s, j7, gU, c8, j8, gV, j9, ka int32
	var D, gW, gX, kb, gY, kc, gZ, kd, ke, as, g0, g1, kf, kg, c9, da int32
	var g2, g3, g4, g5, g6, db, aY, g7, kh, g8, g9, ha, hb, hc, aZ, E int32
	var hd, he, ki, R, hf, kj, S, hg, kk, kl, bR, hh, hi, hj, hk, bS int32
	var hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, dc, dd int32
	var hz, de, t, u, v, w, x, y, df, dg, dh, di, dj, dk, dl, hA int32
	var dm, dn, do, hB, hC, hD, hE, at, dp, dq, dr, ds, a0, dt, du, dv int32
	var dw, dx, dy, hF, hG, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ int32
	var dK, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, hH, hI, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, bT, bU, bV, bW, bX, bY int32
	var bZ, b0, b1, b2, b3, hJ, hK, bd, be, bf, bg, bh, bi, bj, T, bk int32
	var bl, hL, hM, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, hN, hO int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, dL, dM, dN, dO, dP, dQ int32
	var dR, dS, dT, dU, hP, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, b4 int32
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, hQ, hR, aF, ae, af, o, ag int32
	var ah, ai, aj, ak, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3 int32
	var h4, h5, ce, h6, h7, cf, h8, h9, cg, ia, ib, ch, ic, id, ci, ie int32
	var ig, d5, cj, km, kn, ko, ck, ih, ii, cl, ij, ik, cm, il, im, cn int32
	var in, io, co, ip, iq, ir, bx, by int32
	var is, kp, kq, kr, it int64
	_, _, _, _ = iE, iH, iJ, ko
	bz = 0
	iu = m.G0
	b = iu - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bz
	is = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = is
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = is
	cp = m.G1
	kp = *(*int64)(unsafe.Add(a, uint32(cp)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(cp)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(cp)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kr
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == bz {
		goto T
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cq < 0 {
		goto i
	}
	if cq == 0 {
		goto T
	}
	switch l2 {
	case 0:
		goto U
	case 1:
		goto V
	case 2:
		goto W
	case 3:
		goto X
	case 4:
		goto Y
	case 5:
		goto aV
	default:
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aI + 19375
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aI + 27538
	iE = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto aX
	}
	eq = aI + 6718
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eq
	if l2 < 3 {
		goto aZ
	}
	er = 5
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = er
	iF = m.G15
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = m.Env.PyErr_Format(m, iG, aI+124398, b)
	a = m.M
e:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cl == 0 {
		goto j
	}
	ij = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < ij {
		goto j
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = ik
	if ik != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
j:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cm == 0 {
		goto k
	}
	il = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < il {
		goto k
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = im
	if im != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
k:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cn == 0 {
		goto l
	}
	in = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < in {
		goto l
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = io
	if io != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
l:
	co = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if co == 0 {
		goto m
	}
	ip = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ip {
		goto m
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = iq
	if iq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
m:
	ir = m.G1
	Fn5680(m, ir+19324, 2343, ir+3791)
	a = m.M
	bx = 0
	by = b
f:
	m.G0 = by + 128
	return bx
i:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ck == 0 {
		goto e
	}
	ih = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ih {
		goto e
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = ii
	if ii != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = d5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	cj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cj + 19375
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cj + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cj + 27538
	km = m.G15
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	ko = m.Env.PyErr_Format(m, kn, cj+124398, b+32)
	a = m.M
	goto i
c:
	es = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[269])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+96))
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[270])))
	if et < 1 {
		goto Z
	}
	iI = *(*int32)(unsafe.Add(a, uint32(bE)+16))
	if iI != 20 {
		goto Z
	}
	eu = m.G1
	ev = et + -1
	*(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[270]))) = ev
	am = *(*int32)(unsafe.Add(a, uint32(eu+995412+ev<<2)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = 0
	it = 0
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = it
	*(*int64)(unsafe.Add(a, uint32(am))) = it
	iJ = m.Env.PyObject_Init(m, am, bE)
	a = m.M
	m.Env.PyObject_GC_Track(m, am)
	a = m.M
	c = am
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cF
	eD = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < eD {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = eD + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cE
	eE = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < eE {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = eE + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	eF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eF {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = eF + 1
a4:
	eG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eG {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eG + 1
a5:
	p = m.Env.PyDict_New(m)
	a = m.M
	if p != 0 {
		goto a6
	}
	cH = 0
	t = c
	u = f
	v = cH
	w = cH
	x = 2357
	y = cH
a:
	df = t
	dg = u
	dh = v
	di = w
	dj = x
	dk = y
	dl = 0
aa:
	hA = 0
	dL = df
	dM = dg
	dN = b
	dO = hA
	dP = hA
	dQ = dh
	dR = di
	dS = dj
	dT = dk
	dU = dl
ab:
	hP = m.G1
	Fn5680(m, hP+19324, dS, hP+3791)
	a = m.M
	dV = dL
	dW = dM
	dX = 0
	dY = dN
	dZ = dO
	d0 = dP
	d1 = dQ
	d2 = dR
	d3 = dT
	d4 = dU
a7:
	if d2 == 0 {
		aF = dV
		ae = dW
		af = dX
		o = dY
		ag = dZ
		ah = d0
		ai = d1
		aj = d3
		ak = d4
		goto o
	}
	b4 = dV
	b5 = dW
	b6 = dX
	b7 = dY
	b8 = dZ
	b9 = d0
	ca = d1
	cb = d2
	cc = d3
	cd = d4
a8:
	hQ = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < hQ {
		aF = b4
		ae = b5
		af = b6
		o = b7
		ag = b8
		ah = b9
		ai = ca
		aj = cc
		ak = cd
		goto o
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = hR
	if hR != 0 {
		aF = b4
		ae = b5
		af = b6
		o = b7
		ag = b8
		ah = b9
		ai = ca
		aj = cc
		ak = cd
		goto o
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	aF = b4
	ae = b5
	af = b6
	o = b7
	ag = b8
	ah = b9
	ai = ca
	aj = cc
	ak = cd
o:
	if ai == 0 {
		goto p
	}
	hS = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hS {
		goto p
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hT
	if hT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
p:
	if aj == 0 {
		goto q
	}
	hU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hU {
		goto q
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hV
	if hV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
q:
	if ak == 0 {
		goto r
	}
	hW = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hW {
		goto r
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hX
	if hX != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
r:
	if ah == 0 {
		goto s
	}
	hY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hY {
		goto s
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hZ
	if hZ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
s:
	if ag == 0 {
		goto t
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < h0 {
		goto t
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = h1
	if h1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
t:
	if ae == 0 {
		goto u
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < h2 {
		goto u
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = h3
	if h3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
u:
	h4 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < h4 {
		goto ac
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = h5
	if h5 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ac:
	ce = *(*int32)(unsafe.Add(a, uint32(o)+96))
	if ce == 0 {
		goto v
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < h6 {
		goto v
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = h7
	if h7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
v:
	cf = *(*int32)(unsafe.Add(a, uint32(o)+100))
	if cf == 0 {
		goto w
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < h8 {
		goto w
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = h9
	if h9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
w:
	cg = *(*int32)(unsafe.Add(a, uint32(o)+104))
	if cg == 0 {
		goto x
	}
	ia = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ia {
		goto x
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = ib
	if ib != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
x:
	ch = *(*int32)(unsafe.Add(a, uint32(o)+108))
	if ch == 0 {
		goto y
	}
	ic = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ic {
		goto y
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = id
	if id != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
y:
	ci = *(*int32)(unsafe.Add(a, uint32(o)+112))
	if ci == 0 {
		bx = af
		by = o
		goto f
	}
	ie = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ie {
		bx = af
		by = o
		goto f
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = ig
	if ig != 0 {
		bx = af
		by = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
	bx = af
	by = o
	goto f
T:
	switch l2 + -3 {
	case 0:
		cy = bz
		cz = 0
		goto ad
	case 1:
		ei = bz
		goto ae
	case 2:
		goto a9
	default:
		goto aW
	}
U:
	iv = m.G1
	iw = Fn5882(m, l3, l1+l2<<2, b+64, b+96, l2, cq, iv+19375)
	a = m.M
	if iw < 0 {
		goto i
	}
	ec = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ec != 0 {
		aG = ec
		goto ba
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d6)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ed {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = ed + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bA
	aG = bA
ba:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ee != 0 {
		aH = ee
		goto bc
	}
	ix = m.G18
	ef = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < ef {
		goto bd
	}
	iy = m.G18
	*(*int32)(unsafe.Add(a, uint32(iy))) = ef + 1
bd:
	eg = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eg
	aH = eg
bc:
	if 2 < uint32(l2) {
		al = aH
		F = aG
		goto c
	}
	iz = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if iz != 0 {
		goto be
	}
	d5 = l2
	goto n
V:
	cv = *(*int32)(unsafe.Add(a, uint32(l1)))
	eb = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < eb {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = eb + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cv
	goto U
W:
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < ea {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = ea + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cu
	goto V
X:
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < d9 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = d9 + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ct
	goto W
Y:
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d8 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < d8 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = d8 + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cs
	goto X
aV:
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d7 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < d7 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = d7 + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cr
	goto Y
be:
	cw = l2 + 1
	if cw == 3 {
		al = aH
		F = aG
		goto c
	}
	iA = *(*int32)(unsafe.Add(a, uint32(b+96+cw<<2)))
	if iA == 0 {
		d5 = cw
		goto n
	}
	cx = l2 + 2
	if cx == 3 {
		al = aH
		F = aG
		goto c
	}
	iB = *(*int32)(unsafe.Add(a, uint32(b+96+cx<<2)))
	if iB == 0 {
		d5 = cx
		goto n
	}
	al = aH
	F = aG
	goto c
ad:
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ek {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = ek + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	el = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < el {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = el + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(l1)))
	em = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < em {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = em + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cC
	if cz != 0 {
		cD = cz
		goto bn
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d6)+8))
	en = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < en {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = en + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bD
	cD = bD
bn:
	if cy != 0 {
		al = cy
		F = cD
		goto c
	}
	iC = m.G18
	eo = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < eo {
		goto bp
	}
	iD = m.G18
	*(*int32)(unsafe.Add(a, uint32(iD))) = eo + 1
bp:
	ep = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ep
	al = ep
	F = cD
	goto c
ae:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ej = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ej {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = ej + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bC
	cy = ei
	cz = bC
	goto ad
a9:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	eh = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < eh {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = eh + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bB
	ei = bB
	goto ae
aX:
	eq = aI + 7192
	goto aY
aZ:
	er = 3
	goto a0
b:
	dL = U
	dM = ad
	dN = V
	dO = W
	dP = X
	dQ = Y
	dR = Z
	dS = aa
	dT = ab
	dU = ac
	goto ab
z:
	hN = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hN {
		U = bm
		V = bn
		W = bo
		X = bp
		Y = br
		Z = bs
		aa = bt
		ab = bu
		ac = bv
		ad = bw
		goto b
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = hO
	if hO != 0 {
		U = bm
		V = bn
		W = bo
		X = bp
		Y = br
		Z = bs
		aa = bt
		ab = bu
		ac = bv
		ad = bw
		goto b
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	U = bm
	V = bn
	W = bo
	X = bp
	Y = br
	Z = bs
	aa = bt
	ab = bu
	ac = bv
	ad = bw
	goto b
g:
	if T == 0 {
		goto A
	}
	hL = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hL {
		goto A
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hM
	if hM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
A:
	if bf == 0 {
		U = c
		V = b
		W = bd
		X = be
		Y = bg
		Z = bh
		aa = bi
		ab = bj
		ac = bk
		ad = bl
		goto b
	}
	bm = c
	bn = b
	bo = bd
	bp = be
	bq = bf
	br = bg
	bs = bh
	bt = bi
	bu = bj
	bv = bk
	bw = bl
	goto z
af:
	hJ = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hJ {
		bd = bU
		be = bV
		bf = bW
		bg = bX
		bh = bY
		bi = bZ
		bj = b0
		T = b1
		bk = b2
		bl = b3
		goto g
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hK
	if hK != 0 {
		bd = bU
		be = bV
		bf = bW
		bg = bX
		bh = bY
		bi = bZ
		bj = b0
		T = b1
		bk = b2
		bl = b3
		goto g
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	bd = bU
	be = bV
	bf = bW
	bg = bX
	bh = bY
	bi = bZ
	bj = b0
	T = b1
	bk = b2
	bl = b3
	goto g
d:
	if au == 0 {
		bd = av
		be = aw
		bf = ax
		bg = ay
		bh = az
		bi = aA
		bj = aB
		T = aC
		bk = aD
		bl = aE
		goto g
	}
	bT = au
	bU = av
	bV = aw
	bW = ax
	bX = ay
	bY = az
	bZ = aA
	b0 = aB
	b1 = aC
	b2 = aD
	b3 = aE
	goto af
B:
	hH = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hH {
		au = a1
		av = a2
		aw = a3
		ax = a4
		ay = a5
		az = a6
		aA = a7
		aB = a8
		aC = ba
		aD = bb
		aE = bc
		goto d
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = hI
	if hI != 0 {
		au = a1
		av = a2
		aw = a3
		ax = a4
		ay = a5
		az = a6
		aA = a7
		aB = a8
		aC = ba
		aD = bb
		aE = bc
		goto d
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	au = a1
	av = a2
	aw = a3
	ax = a4
	ay = a5
	az = a6
	aA = a7
	aB = a8
	aC = ba
	aD = bb
	aE = bc
	goto d
ag:
	dK = 0
	if dH == dK {
		au = dz
		av = dA
		aw = dB
		ax = dC
		ay = dD
		az = dE
		aA = dF
		aB = dG
		aC = dK
		aD = dI
		aE = dJ
		goto d
	}
	a1 = dz
	a2 = dA
	a3 = dB
	a4 = dC
	a5 = dD
	a6 = dE
	a7 = dF
	a8 = dG
	a9 = dH
	ba = dK
	bb = dI
	bc = dJ
	goto B
C:
	hF = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < hF {
		goto ah
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = hG
	if hG != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ah:
	dz = dr
	dA = ds
	dB = dq
	dC = 0
	dD = dt
	dE = du
	dF = dv
	dG = dw
	dH = dx
	dI = dy
	dJ = dp
	goto ag
ai:
	at = 0
	dp = f
	dq = at
	dr = at
	ds = at
	a0 = hB
	dt = hC
	du = hD
	dv = hE
	dw = at
	dx = at
	dy = at
	goto C
D:
	hB = dm
	hC = 0
	hD = dn
	hE = do
	goto ai
Z:
	cG = 0
	iK = *(*int32)(unsafe.Add(a, uint32(bE)+152))
	ew = m.T0[iK].(func(*base.Module, int32, int32) int32)(m, bE, cG)
	a = m.M
	if ew != 0 {
		c = ew
		goto a1
	}
	ex = 2343
	ey = m.G5
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	if !(ez <= 1073741823) {
		eA = 0
		t = ey
		u = f
		v = eA
		w = cG
		x = ex
		y = eA
		goto a
	}
	eB = m.G5
	*(*int32)(unsafe.Add(a, uint32(eB))) = ez + 1
	eC = 0
	t = eB
	u = f
	v = eC
	w = cG
	x = ex
	y = eC
	goto a
a6:
	cI = 2357
	eH = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[272])))
	iM = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[273])))
	iN = m.Env.PyDict_SetItem(m, p, iL, iM)
	a = m.M
	if !(0 <= iN) {
		dm = p
		dn = 0
		do = cI
		goto D
	}
	eI = 0
	eJ = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[274])))
	iP = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[275])))
	iQ = m.Env.PyDict_SetItem(m, p, iO, iP)
	a = m.M
	if iQ < eI {
		dm = p
		dn = eI
		do = cI
		goto D
	}
	eK = 0
	aJ = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[276])))
	iS = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[277])))
	iT = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[278])))
	iU = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[279])))
	d = Fn5668(m, aJ+855224, eK, iR, c, iS, iT, iU)
	a = m.M
	if d == 0 {
		hB = p
		hC = eK
		hD = 0
		hE = cI
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = p
	aK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aK {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aK + 1
	if aK == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	iV = m.G18
	if f == iV {
		goto aj
	}
	iW = m.G17
	if f == iW {
		goto aj
	}
	iX = m.G5
	if f != iX {
		goto bs
	}
aj:
	iY = m.G18
	eN = base.B2i32(f == iY)
bt:
	if eN != 0 {
		goto bu
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eO {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = eO + 1
bv:
	j = Fn6099(m, d, J)
	a = m.M
	if j != 0 {
		goto bw
	}
	G = 0
	a1 = G
	a2 = G
	a3 = G
	a4 = G
	a5 = G
	a6 = d
	a7 = 2380
	a8 = G
	a9 = J
	ba = G
	bb = G
	bc = f
	goto B
bs:
	eL = 0
	eM = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if eL <= eM {
		eN = eM
		goto bt
	}
	t = c
	u = f
	v = eL
	w = d
	x = 2379
	y = 0
	goto a
F:
	t = c
	u = f
	v = K
	w = d
	x = 2384
	y = de
	goto a
bu:
	fw = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[278])))
	cR = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[280])))
	jp = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, jo, cR, jp)
	a = m.M
	if aQ == 0 {
		goto bx
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fx {
		A = aQ
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fx + 1
	A = aQ
ak:
	jt = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[281])))
	ju = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(ju)+72))
	if fB == 0 {
		goto by
	}
	jv = m.T0[fB].(func(*base.Module, int32, int32) int32)(m, A, fA)
	a = m.M
	B = jv
bz:
	if B != 0 {
		goto bA
	}
	aR = 0
	bm = c
	bn = b
	bo = aR
	bp = aR
	bq = A
	br = aR
	bs = d
	bt = 2386
	bu = aR
	bv = aR
	bw = f
	goto z
bw:
	eP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eP {
		goto al
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eQ
	if eQ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
al:
	eR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eR {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = eR + 1
bB:
	eS = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iZ
	i0 = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	aL = 0
	aM = m.Env.PyObject_VectorcallMethod(m, i0, b+64, int32(-2147483646), aL)
	a = m.M
	eT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eT {
		goto am
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eU
	if eU != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
am:
	if aM == 0 {
		t = c
		u = f
		v = j
		w = d
		x = 2382
		y = aL
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eV {
		goto an
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eW
	if eW != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
an:
	i1 = m.G5
	if aM != i1 {
		goto bC
	}
	K = j
G:
	e8 = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[278])))
	cL = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[284])))
	i9 = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, i8, cL, i9)
	a = m.M
	if aN == 0 {
		goto bD
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < e9 {
		r = aN
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = e9 + 1
	r = aN
ao:
	jd = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[285])))
	cM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	je = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(je)+72))
	if fd == 0 {
		goto bE
	}
	jf = m.T0[fd].(func(*base.Module, int32, int32) int32)(m, cM, fc)
	a = m.M
	z = jf
bF:
	if z != 0 {
		goto bG
	}
	fg = 0
bH:
	aO = 0
	a1 = aO
	a2 = aO
	a3 = aO
	a4 = 0
	a5 = K
	a6 = d
	a7 = 2384
	a8 = aO
	a9 = r
	ba = fg
	bb = aO
	bc = f
	goto B
bC:
	i2 = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[286])))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i3 = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(i3)+72))
	if eY == 0 {
		goto bI
	}
	i4 = m.T0[eY].(func(*base.Module, int32, int32) int32)(m, cJ, eX)
	a = m.M
	q = i4
bJ:
	eZ = 2383
	if q == 0 {
		t = c
		u = f
		v = j
		w = d
		x = eZ
		y = aL
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e0 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = e0 + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	e1 = 0
	bF = m.Env.PyObject_VectorcallMethod(m, i7, b+64, int32(-2147483646), e1)
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e2 {
		goto H
	}
	cK = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cK
	if cK != 0 {
		e4 = cK
		goto bL
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e3 {
		goto H
	}
	e4 = e3
bL:
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e5
	if e5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
H:
	if bF != 0 {
		goto bM
	}
	df = c
	dg = f
	dh = j
	di = d
	dj = eZ
	dk = 0
	dl = e1
	goto aa
bI:
	i5 = m.Env.PyObject_GetAttr(m, cJ, eX)
	a = m.M
	q = i5
	goto bJ
bM:
	e6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < e6 {
		K = bF
		goto G
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = e7
	if e7 != 0 {
		K = bF
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	K = bF
	goto G
bD:
	fa = m.Env.PyErr_Occurred(m)
	a = m.M
	if fa == 0 {
		goto bN
	}
	ja = m.G22
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	jc = m.Env.PyErr_GivenExceptionMatches(m, fa, jb)
	a = m.M
	if jc == 0 {
		de = aL
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bN:
	fb = Fn5683(m, cL)
	a = m.M
	if fb == 0 {
		de = aL
		goto F
	}
	r = fb
	goto ao
bE:
	jg = m.Env.PyObject_GetAttr(m, cM, fc)
	a = m.M
	z = jg
	goto bF
bO:
	fh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fh {
		goto ap
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fi
	if fi != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ap:
	jl = *(*int32)(unsafe.Add(a, uint32(r)+4))
	jm = m.G12
	if jl == jm {
		goto bP
	}
	ao = 0
	fn = b + 64 | 4
	fo = -2147483645
	aP = r
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	jn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jn
	fp = Fn5667(m, aP, fn, fo)
	a = m.M
	if ao == 0 {
		goto I
	}
	fq = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fq {
		goto I
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fr
	if fr != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
I:
	fs = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fs {
		goto aq
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ft
	if ft != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aq:
	fu = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fu {
		goto ar
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fv
	if fv != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ar:
	cP = 0
	if fp == cP {
		de = cP
		goto F
	}
	cQ = 0
	b4 = c
	b5 = f
	b6 = fp
	b7 = b
	b8 = cQ
	b9 = cQ
	ca = K
	cb = d
	cc = cP
	cd = cQ
	goto a8
bG:
	jh = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[288])))
	ji = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(ji)+72))
	if ff == 0 {
		goto bR
	}
	jj = m.T0[ff].(func(*base.Module, int32, int32) int32)(m, z, fe)
	a = m.M
	an = jj
bS:
	if an != 0 {
		goto bO
	}
	fg = z
	goto bH
bR:
	jk = m.Env.PyObject_GetAttr(m, z, fe)
	a = m.M
	an = jk
	goto bS
bP:
	cN = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(r)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < fj {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = fj + 1
bT:
	fk = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < fk {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = fk + 1
bU:
	fl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fl {
		goto as
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fm
	if fm != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
as:
	ao = cO
	fn = b + 64
	fo = 4
	aP = cN
	goto bQ
J:
	hz = 0
	t = c
	u = f
	v = hz
	w = d
	x = 2386
	y = hz
	goto a
bx:
	fy = m.Env.PyErr_Occurred(m)
	a = m.M
	if fy == 0 {
		goto bV
	}
	jq = m.G22
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = m.Env.PyErr_GivenExceptionMatches(m, fy, jr)
	a = m.M
	if js == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bV:
	fz = Fn5683(m, cR)
	a = m.M
	if fz == 0 {
		goto J
	}
	A = fz
	goto ak
by:
	jw = m.Env.PyObject_GetAttr(m, A, fA)
	a = m.M
	B = jw
	goto bz
bA:
	fC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fC {
		goto at
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fD
	if fD != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
at:
	jx = *(*int32)(unsafe.Add(a, uint32(B)+4))
	jy = m.G12
	if jx == jy {
		goto bW
	}
	ap = 0
	fI = b + 68
	aS = B
	fJ = -2147483647
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	n = Fn5667(m, aS, fI, fJ)
	a = m.M
	if ap == 0 {
		goto K
	}
	fK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fK {
		goto K
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fL
	if fL != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
K:
	fM = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fM {
		goto au
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fN
	if fN != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
au:
	if n == 0 {
		goto J
	}
	jz = *(*int32)(unsafe.Add(a, uint32(n)+4))
	jA = m.G14
	if jz != jA {
		goto av
	}
	jB = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, n)
	a = m.M
	if jB == 0 {
		goto av
	}
	fO = *(*int32)(unsafe.Add(a, uint32(n)))
	if fO <= 1073741823 {
		goto bY
	}
	g = n
L:
	fS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fS {
		goto aw
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fT
	if fT != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aw:
	bH = 0
	h = m.Env.PyList_New(m, bH)
	a = m.M
	if h != 0 {
		goto bZ
	}
	t = c
	u = g
	v = bH
	w = d
	x = 2387
	y = 0
	goto a
bW:
	cS = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(B)+12))
	fE = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < fE {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = fE + 1
b0:
	fF = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < fF {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = fF + 1
b1:
	fG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fG {
		goto ax
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fH
	if fH != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ax:
	ap = cT
	fI = b + 64
	aS = cS
	fJ = 2
	goto bX
ay:
	if 1073741823 < cU {
		g = bG
		goto L
	}
	fR = cU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fR
	if fR != 0 {
		g = bG
		goto L
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = bG
	goto L
av:
	fQ = m.Env.PySequence_List(m, n)
	a = m.M
	if fQ != 0 {
		goto b2
	}
	dm = n
	dn = d
	do = 2386
	goto D
bY:
	fP = fO + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = fP
	cU = fP
	bG = n
	goto ay
b2:
	jC = *(*int32)(unsafe.Add(a, uint32(n)))
	cU = jC
	bG = fQ
	goto ay
bZ:
	fU = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[278])))
	cV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[289])))
	jE = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, jD, cV, jE)
	a = m.M
	if aT == 0 {
		goto b3
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fV {
		C = aT
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = fV + 1
	C = aT
az:
	jI = *(*int32)(unsafe.Add(a, uint32(C)+4))
	jJ = m.G12
	if jI == jJ {
		goto b4
	}
	aq = 0
	f2 = b + 68
	f3 = -2147483646
	aU = C
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	jK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jK
	bI = Fn5667(m, aU, f2, f3)
	a = m.M
	if aq == 0 {
		goto M
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < f4 {
		goto M
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = f5
	if f5 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
M:
	f6 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < f6 {
		goto aA
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = f7
	if f7 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aA:
	cY = 0
	if bI == cY {
		dd = cY
		goto N
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jL = m.G14
	if f8 == jL {
		goto b6
	}
	jM = m.G13
	if f8 != jM {
		goto b7
	}
b6:
	f9 = 0
	ga = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ga {
		cZ = f9
		l = g
		bK = f9
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ga + 1
	gb = 0
	cZ = gb
	l = g
	bK = gb
aB:
	ge = b + 68
	bL = cZ
	bM = 0
	e = bI
O:
	L = bL
	k = bM
b8:
	if bK != 0 {
		goto b9
	}
	jO = *(*int32)(unsafe.Add(a, uint32(l)+4))
	jP = m.G14
	gf = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if jO != jP {
		goto ca
	}
	if gf <= L {
		goto h
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(jQ+L<<2)))
	gg = *(*int32)(unsafe.Add(a, uint32(c0)))
	if gg < 1073741824 {
		c2 = c0
		gi = gg
		goto aC
	}
	c3 = c0
aD:
	aZ = L + 1
	E = c3
cb:
	if k == 0 {
		goto P
	}
	hd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hd {
		goto P
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = he
	if he != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
P:
	ki = m.G5
	if E == ki {
		L = aZ
		k = E
		goto b8
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hf = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hf {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = hf + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	kj = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[290])))
	if S == 0 {
		goto cd
	}
	hg = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hg {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = hg + 1
ce:
	kk = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[291])))
	bR = m.Env.PyObject_VectorcallMethod(m, kl, b+64, int32(-2147483644), S)
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hh {
		goto aE
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hi
	if hi != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aE:
	hj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hj {
		goto aF
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hk
	if hk != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aF:
	if bR != 0 {
		goto cf
	}
	bS = 0
	au = l
	av = bS
	aw = E
	ax = bS
	ay = bS
	az = d
	aA = 2393
	aB = h
	aC = bS
	aD = e
	aE = g
	goto d
N:
	t = c
	u = g
	v = dd
	w = d
	x = 2388
	y = h
	goto a
b3:
	fW = m.Env.PyErr_Occurred(m)
	a = m.M
	if fW == 0 {
		goto cg
	}
	jF = m.G22
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = m.Env.PyErr_GivenExceptionMatches(m, fW, jG)
	a = m.M
	if jH == 0 {
		dd = bH
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cg:
	fX = Fn5683(m, cV)
	a = m.M
	if fX == 0 {
		dd = bH
		goto N
	}
	C = fX
	goto az
b4:
	cW = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < fY {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = fY + 1
ch:
	fZ = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < fZ {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = fZ + 1
ci:
	f0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < f0 {
		goto aG
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = f1
	if f1 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aG:
	aq = cX
	f2 = b + 64
	f3 = 3
	aU = cW
	goto b5
aH:
	dc = 0
	bT = hu
	bU = dc
	bV = hv
	bW = dc
	bX = hw
	bY = d
	bZ = hx
	b0 = h
	b1 = dc
	b2 = hy
	b3 = g
	goto af
b7:
	bJ = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if bJ == 0 {
		df = c
		dg = g
		dh = cY
		di = d
		dj = 2390
		dk = h
		dl = bI
		goto aa
	}
	jN = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(jN)+112))
	if gc != 0 {
		cZ = -1
		l = bJ
		bK = gc
		goto aB
	}
	gd = 0
	hu = bJ
	hv = gd
	hw = gd
	hx = 2390
	hy = bI
	goto aH
aI:
	dp = g
	dq = ho
	dr = hp
	ds = hq
	a0 = hr
	dt = hs
	du = d
	dv = ht
	dw = h
	dx = 0
	dy = e
	goto C
cd:
	hn = 0
	ho = E
	hp = l
	hq = hn
	hr = R
	hs = hn
	ht = 2393
	goto aI
h:
	gl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gl {
		goto aJ
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gm
	if gm != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aJ:
	gn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gn {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = gn + 1
cj:
	jU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jV = m.G12
	if jU == jV {
		goto ck
	}
	H = 0
	N = e
	bN = -2147483647
	bO = ge
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	jW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jW
	i = Fn5667(m, N, bO, bN)
	a = m.M
	if H == 0 {
		goto R
	}
	gt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gt {
		goto R
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gu
	if gu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
R:
	gv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gv {
		goto aK
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gw
	if gw != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aK:
	if i != 0 {
		goto cl
	}
	gx = 0
	dL = c
	dM = g
	dN = b
	dO = gx
	dP = k
	dQ = gx
	dR = d
	dS = 2400
	dT = h
	dU = e
	goto ab
b9:
	gj = m.T0[bK].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if gj != 0 {
		aZ = L
		E = gj
		goto cb
	}
	gk = m.Env.PyErr_Occurred(m)
	a = m.M
	if gk == 0 {
		goto h
	}
	jR = m.G25
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	jT = Fn5704(m, gk, jS)
	a = m.M
	if jT != 0 {
		goto cm
	}
	hu = l
	hv = k
	hw = 0
	hx = 2390
	hy = e
	goto aH
aC:
	*(*int32)(unsafe.Add(a, uint32(c2))) = gi + 1
	c3 = c2
	goto aD
ca:
	if gf <= L {
		goto h
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l+16+L<<2)))
	gh = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < gh {
		c3 = c1
		goto aD
	}
	c2 = c1
	gi = gh
	goto aC
cm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
ck:
	aV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	gp = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gp {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = gp + 1
cn:
	gq = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gq {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = gq + 1
co:
	c4 = 2
	c5 = b + 64
	gr = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gr {
		H = aW
		N = aV
		bN = c4
		bO = c5
		goto Q
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gs
	if gs != 0 {
		H = aW
		N = aV
		bN = c4
		bO = c5
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	H = aW
	N = aV
	bN = c4
	bO = c5
	goto Q
cl:
	jX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if jX != 0 {
		goto cp
	}
	Q = 0
S:
	j5 = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[284])))
	s = Fn5661(m, j6)
	a = m.M
	if s == 0 {
		goto aL
	}
	j7 = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[285])))
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j8 = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(j8)+72))
	if gV == 0 {
		goto cq
	}
	j9 = m.T0[gV].(func(*base.Module, int32, int32) int32)(m, c8, gU)
	a = m.M
	D = j9
cr:
	gW = 2404
	gX = 0
	if D != 0 {
		goto cs
	}
	ho = k
	hp = gX
	hq = Q
	hr = s
	hs = i
	ht = gW
	goto aI
cp:
	gy = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gy {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gy + 1
ct:
	aX = m.Env.PyDict_New(m)
	a = m.M
	if aX == 0 {
		bm = c
		bn = b
		bo = 0
		bp = k
		bq = i
		br = i
		bs = d
		bt = 2402
		bu = h
		bv = e
		bw = g
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	gz = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	O = m.Env.PyObject_VectorcallMethod(m, jZ, b+64, int32(-2147483645), int32(0))
	a = m.M
	gA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gA {
		goto aM
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gB
	if gB != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aM:
	gC = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gC {
		goto aN
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = gD
	if gD != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aN:
	if O == 0 {
		U = c
		V = b
		W = 0
		X = k
		Y = i
		Z = d
		aa = 2402
		ab = h
		ac = e
		ad = g
		goto b
	}
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[294])))
	I = Fn5661(m, j1)
	a = m.M
	if I == 0 {
		U = c
		V = b
		W = O
		X = k
		Y = i
		Z = d
		aa = 2403
		ab = h
		ac = e
		ad = g
		goto b
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	j3 = m.G12
	if j2 == j3 {
		goto cu
	}
	gI = -2147483647
	ar = I
	bP = 0
	gJ = ge
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bP
	j4 = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[295])))
	if P == 0 {
		gQ = ar
		gR = bP
		goto cw
	}
	gK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gK {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = gK + 1
cx:
	bQ = m.Env.PyObject_Vectorcall(m, ar, gJ, gI, P)
	a = m.M
	Fn5630(m, bP)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gL {
		goto aO
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gM
	if gM != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aO:
	gN = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gN {
		goto aP
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gO
	if gO != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aP:
	if bQ != 0 {
		goto cy
	}
	gP = 0
	gQ = gP
	gR = gP
cw:
	dz = 0
	dA = O
	dB = k
	dC = gQ
	dD = i
	dE = d
	dF = 2403
	dG = h
	dH = gR
	dI = e
	dJ = g
	goto ag
cu:
	c6 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	gE = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < gE {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = gE + 1
cz:
	gF = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < gF {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = gF + 1
cA:
	gG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gG {
		goto aQ
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gH
	if gH != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aQ:
	gI = 2
	ar = c6
	bP = c7
	gJ = b + 64
	goto cv
cy:
	gS = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < gS {
		Q = O
		goto S
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gT
	if gT != 0 {
		Q = O
		goto S
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	Q = O
	goto S
aL:
	U = c
	V = b
	W = Q
	X = k
	Y = i
	Z = d
	aa = 2404
	ab = h
	ac = e
	ad = g
	goto b
cq:
	ka = m.Env.PyObject_GetAttr(m, c8, gU)
	a = m.M
	D = ka
	goto cr
cs:
	kb = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[288])))
	kc = *(*int32)(unsafe.Add(a, uint32(D)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(kc)+72))
	if gZ == 0 {
		goto cB
	}
	kd = m.T0[gZ].(func(*base.Module, int32, int32) int32)(m, D, gY)
	a = m.M
	as = kd
cC:
	if as != 0 {
		goto cD
	}
	dp = g
	dq = k
	dr = gX
	ds = Q
	a0 = s
	dt = i
	du = d
	dv = gW
	dw = h
	dx = D
	dy = e
	goto C
cB:
	ke = m.Env.PyObject_GetAttr(m, D, gY)
	a = m.M
	as = ke
	goto cC
cD:
	g0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < g0 {
		goto aR
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = g1
	if g1 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aR:
	kf = *(*int32)(unsafe.Add(a, uint32(s)+4))
	kg = m.G12
	if kf == kg {
		goto cE
	}
	g6 = -2147483645
	db = 0
	aY = s
	g7 = b + 64 | 4
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = db
	kh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kh
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	g8 = Fn5667(m, aY, g7, g6)
	a = m.M
	Fn5630(m, db)
	a = m.M
	g9 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < g9 {
		goto aS
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ha
	if ha != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aS:
	hb = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hb {
		goto aT
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = hc
	if hc != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aT:
	if g8 == 0 {
		goto aL
	}
	dV = c
	dW = g
	dX = g8
	dY = b
	dZ = Q
	d0 = k
	d1 = i
	d2 = d
	d3 = h
	d4 = e
	goto a7
cE:
	c9 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	da = *(*int32)(unsafe.Add(a, uint32(s)+12))
	g2 = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < g2 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = g2 + 1
cG:
	g3 = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < g3 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = g3 + 1
cH:
	g4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < g4 {
		goto aU
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = g5
	if g5 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aU:
	g6 = 4
	db = da
	aY = c9
	g7 = b + 64
	goto cF
cf:
	hl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hl {
		bL = aZ
		bM = E
		e = bR
		goto O
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hm
	if hm != 0 {
		bL = aZ
		bM = E
		e = bR
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	bL = aZ
	bM = E
	e = bR
	goto O
}
func Fn8913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var iw, b, dF, ix, bF, dG, cc, dH, cd, dI, iy, iz, ce, dJ, cf, dK int32
	var bG, iA, iB, iC, iD, iE, dL, cg, ch, dM, iF, dN, dO, ci, aG, aH int32
	var iG, iH, iI, iJ, dP, iK, dQ, I, c, iL, dR, iM, iN, J, o, iO int32
	var iP, iQ, iR, dS, dT, dU, dV, dW, dX, iS, iT, K, iU, dY, cj, iV int32
	var dZ, iW, iX, s, d0, ab, ck, iY, d1, d2, iZ, i0, i1, i2, i3, i4 int32
	var i5, i6, i7, i8, i9, bH, aI, d3, d4, d5, d6, d7, d8, d9, ea, ja int32
	var cl, bI, eb, L, ec, jb, jc, jd, ed, aJ, W, ee, ef, je, jf, cm int32
	var cn, eg, eh, ei, ej, ek, aK, bJ, el, em, jg, ac, en, bh, eo, ep int32
	var eq, er, es, et, co, eu, ev, ew, Q, N, ex, ey, t, ez, eA, jh int32
	var ji, eB, eC, eD, bK, jj, eE, r, bL, cp, cq, p, q, e, R, jk int32
	var jl, eF, jm, cr, eG, cs, eH, ct, eI, cu, eJ, eK, jn, jo, jp, eL int32
	var eM, eN, bi, jq, jr, d, eO, eP, cv, f, eQ, eR, js, jt, eS, eT int32
	var bM, ju, eU, l, eV, cw, eW, g, h, S, j, i, jv, jw, eX, jx int32
	var cx, eY, cy, eZ, cz, e0, cA, e1, e2, jy, jz, jA, e3, e4, e5, T int32
	var jB, e6, jC, e7, jD, jE, ad, e8, e9, jF, jG, jH, fa, fb, fc, fd int32
	var fe, jI, jJ, U, ff, fg, fh, fi, jK, fj, jL, fk, jM, jN, jO, jP int32
	var fl, fm, fn, jQ, jR, fo, jS, jT, jU, aL, cB, jV, jW, cC, fp, fq int32
	var fr, fs, bN, ft, k, bO, fu, jX, jY, fv, fw, bP, fx, jZ, cD, bQ int32
	var fy, j0, fz, cE, fA, fB, bj, j1, j2, j3, j4, cF, fC, fD, fE, j5 int32
	var j6, j7, bR, fF, bS, fG, cG, fH, fI, fJ, fK, cH, bk, bl, bm, fL int32
	var fM, bT, v, fN, fO, fP, j8, j9, bU, ae, fQ, ka, aM, kb, bn, fR int32
	var kc, kd, fS, fT, fU, fV, fW, fX, x, u, O, fY, fZ, f0, f1, f2 int32
	var f3, ke, f4, kf, f5, kg, kh, f6, f7, f8, ki, kj, X, f9, ga, gb int32
	var gc, gd, kk, kl, af, ge, gf, cI, Y, gg, gh, gi, km, gj, gk, gl int32
	var gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, cJ, cK, bV, gy, gz int32
	var cL, kn, ko, kp, kq, kr, n, bW, gA, ks, kt, gB, gC, bX, gD, ku int32
	var cM, bY, gE, kv, gF, cN, gG, gH, bo, kw, kx, ky, kz, cO, gI, gJ int32
	var gK, kA, kB, kC, bZ, gL, b0, gM, cP, gN, cQ, gO, gP, gQ, bp, bq int32
	var br, gR, gS, cR, w, gT, gU, kD, gV, kE, b1, aN, kF, aO, kG, bs int32
	var gW, kH, kI, b2, gX, gY, gZ, g0, g1, g2, V, P, Z, g3, g4, g5 int32
	var g6, g7, g8, kJ, g9, kK, ha, kL, kM, hb, hc, hd, kN, kO, b3, he int32
	var hf, hg, hh, hi, cS, cT, cU, hj, hk, kP, kQ, kR, kS, kT, aP, b4 int32
	var b5, b6, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy int32
	var hz, hA, hB, hC, hD, hE, hF, hG, hH, cV, cW, cX, cY, cZ, c0, c1 int32
	var c2, c3, hI, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, c4, c5 int32
	var c6, c7, c8, c9, da, db, dc, dd, de, df, hJ, aQ, aR, aS, aT, aU int32
	var aa, aV, aW, aX, aY, aZ, a0, a1, a2, hK, hL, dg, dh, bt, di, dj int32
	var dk, dl, dm, dn, do, dp, dq, dr, ds, dt, hM, hN, a3, a4, a5, a6 int32
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, hO, hP, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, hQ, hR, hS, hT, hU, hV, hW int32
	var hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, du, dv, dw, dx, dy, dz int32
	var dA, dB, dC, dD, dE, aE, y, z, A, B, C, D, E, F, G, H int32
	var h7, bu, aF, bv, bw, bx, by, bz, bA, bB, h8, h9, ia, ib, ic, id int32
	var ie, ig, ih, ii, ij, ik, il, im, b7, in, io, b8, ip, iq, bC, b9 int32
	var kU, kV, kW, ca, ir, is, cb, it, iu, iv, bD, bE int32
	var kX int64
	_, _, _, _, _, _, _, _ = iC, j4, j7, kr, kz, kC, kT, kW
	iw = m.G0
	b = iw - 192
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	dF = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ix
	kX = *(*int64)(unsafe.Add(a, uint32(dF)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = kX
	if l3 == 0 {
		goto Q
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bF < 0 {
		goto e
	}
	if bF == 0 {
		goto Q
	}
	dG = l1 + l2<<2
	switch l2 {
	case 0:
		goto aO
	case 1:
		goto R
	case 2:
		goto aP
	default:
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	bG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bG + 19180
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bG + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bG + 27538
	iA = m.G15
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.Env.PyErr_Format(m, iB, bG+124398, b+96)
	a = m.M
f:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cb == 0 {
		goto o
	}
	it = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < it {
		goto o
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = iu
	if iu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
o:
	iv = m.G1
	Fn8736(m, iv+19140, 354, iv+3760)
	a = m.M
	bD = b
	bE = 0
g:
	m.G0 = bD + 192
	return bE
e:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ca == 0 {
		goto f
	}
	ir = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ir {
		goto f
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = is
	if is != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+144))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 2
	b9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b9 + 19180
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b9 + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b9 + 27538
	kU = m.G15
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = m.Env.PyErr_Format(m, kV, b9+124398, b+128)
	a = m.M
	goto e
aR:
	bC = aG + 2
	goto d
aS:
	bC = aG + 3
	goto d
h:
	iK = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[298])))
	I = *(*int32)(unsafe.Add(a, uint32(b)+156))
	c = *(*int32)(unsafe.Add(a, uint32(b)+152))
	iL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(iL)+72))
	if dR == 0 {
		goto aT
	}
	iM = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, c, dQ)
	a = m.M
	J = iM
aU:
	o = 0
	if J != 0 {
		goto aV
	}
	dE = 379
S:
	aE = 0
	y = aE
	z = b
	A = aE
	B = aE
	C = o
	D = dE
	E = aE
	F = aE
	G = aE
	H = aE
a:
	h7 = m.G1
	Fn8736(m, h7+19140, D, h7+3760)
	a = m.M
	bu = y
	aF = z
	bv = A
	bw = B
	bx = C
	by = E
	bz = F
	bA = G
	bB = H
aW:
	if bw == 0 {
		goto p
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < h8 {
		goto p
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = h9
	if h9 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
p:
	if bv == 0 {
		goto q
	}
	ia = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ia {
		goto q
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = ib
	if ib != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
q:
	if bu == 0 {
		goto r
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ic {
		goto r
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = id
	if id != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
r:
	if bB == 0 {
		goto s
	}
	ie = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ie {
		goto s
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = ig
	if ig != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
s:
	if bA == 0 {
		goto t
	}
	ih = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ih {
		goto t
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = ii
	if ii != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
t:
	if bz == 0 {
		goto u
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ij {
		goto u
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = ik
	if ik != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
u:
	if by == 0 {
		goto v
	}
	il = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < il {
		goto v
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = im
	if im != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
v:
	b7 = *(*int32)(unsafe.Add(a, uint32(aF)+152))
	if b7 == 0 {
		goto w
	}
	in = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < in {
		goto w
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = io
	if io != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
w:
	b8 = *(*int32)(unsafe.Add(a, uint32(aF)+156))
	if b8 == 0 {
		bD = aF
		bE = bx
		goto g
	}
	ip = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ip {
		bD = aF
		bE = bx
		goto g
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = iq
	if iq != 0 {
		bD = aF
		bE = bx
		goto g
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
	bD = aF
	bE = bx
	goto g
T:
	dL = (2 - l2) & 3
	if dL == 0 {
		ci = l2
		goto aX
	}
	cg = l2
	ch = b + 152 + l2<<2
	dM = dL
aY:
	iF = *(*int32)(unsafe.Add(a, uint32(ch)))
	if iF == 0 {
		bC = cg
		goto d
	}
	dN = cg + 1
	dO = dM + -1
	if dO != 0 {
		cg = dN
		ch = ch + 4
		dM = dO
		goto aY
	}
	ci = dN
aX:
	if uint32(l2+1) < 3 {
		goto h
	}
	aG = ci
	aH = b + 152 + ci<<2
aZ:
	iG = *(*int32)(unsafe.Add(a, uint32(aH)))
	if iG == 0 {
		bC = aG
		goto d
	}
	iH = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	if iH != 0 {
		goto a0
	}
	bC = aG + 1
	goto d
aO:
	iD = m.G1
	iE = Fn8873(m, l3, dG, b+176, b+152, l2, bF, iD+19180)
	a = m.M
	if iE < 0 {
		goto e
	}
	goto T
Q:
	if l2 != 2 {
		goto aQ
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l1)))
	dJ = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < dJ {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = dJ + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < dK {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = dK + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cf
	goto h
R:
	cd = *(*int32)(unsafe.Add(a, uint32(l1)))
	dI = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dI {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dI + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cd
	iy = m.G1
	iz = Fn8873(m, l3, dG, b+176, b+152, l2, bF, iy+19180)
	a = m.M
	if iz < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto T
aP:
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dH {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = dH + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cc
	goto R
a0:
	iI = *(*int32)(unsafe.Add(a, uint32(aH+8)))
	if iI == 0 {
		goto aR
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	if iJ == 0 {
		goto aS
	}
	dP = aG + 4
	if dP != 2 {
		aG = dP
		aH = aH + 16
		goto aZ
	}
	goto h
aT:
	iN = m.Env.PyObject_GetAttr(m, c, dQ)
	a = m.M
	J = iN
	goto aU
aV:
	iO = m.G18
	if J == iO {
		goto U
	}
	iP = m.G17
	if J == iP {
		goto U
	}
	iQ = m.G5
	if J != iQ {
		goto a5
	}
U:
	iR = m.G18
	dU = base.B2i32(J == iR)
a6:
	dV = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dV {
		goto V
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dW
	if dW != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
V:
	if dU == 0 {
		goto a7
	}
	dX = 380
	iS = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[299])))
	K = Fn8723(m, iT)
	a = m.M
	if K == 0 {
		dE = dX
		goto S
	}
	iU = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[300])))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iV = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(iV)+72))
	if dZ == 0 {
		goto a8
	}
	iW = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, cj, dY)
	a = m.M
	s = iW
a9:
	d0 = 0
	if s != 0 {
		goto ba
	}
	ab = 0
	d3 = ab
	d4 = ab
	d5 = ab
	d6 = ab
	d7 = ab
	d8 = ab
	d9 = ab
bb:
	ea = 0
	a3 = K
	a4 = b
	a5 = d0
	a6 = d3
	a7 = o
	a8 = 382
	a9 = d4
	ba = d5
	bb = d6
	bc = d7
	bd = d8
	be = d9
	bf = ea
	bg = ea
x:
	hO = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < hO {
		ar = a4
		as = a5
		at = a6
		au = a7
		av = a8
		aw = a9
		ax = ba
		ay = bb
		az = bc
		aA = bd
		aB = be
		aC = bf
		aD = bg
		goto y
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = hP
	if hP != 0 {
		ar = a4
		as = a5
		at = a6
		au = a7
		av = a8
		aw = a9
		ax = ba
		ay = bb
		az = bc
		aA = bd
		aB = be
		aC = bf
		aD = bg
		goto y
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	ar = a4
	as = a5
	at = a6
	au = a7
	av = a8
	aw = a9
	ax = ba
	ay = bb
	az = bc
	aA = bd
	aB = be
	aC = bf
	aD = bg
y:
	if aw == 0 {
		goto z
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hQ {
		goto z
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hR
	if hR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
z:
	if aC == 0 {
		goto A
	}
	hS = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hS {
		goto A
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = hT
	if hT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
A:
	if aD == 0 {
		du = ar
		dv = as
		dw = at
		dx = au
		dy = av
		dz = ax
		dA = ay
		dB = az
		dC = aA
		dD = aB
		goto W
	}
	hU = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hU {
		du = ar
		dv = as
		dw = at
		dx = au
		dy = av
		dz = ax
		dA = ay
		dB = az
		dC = aA
		dD = aB
		goto W
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hV
	if hV != 0 {
		y = at
		z = ar
		A = ax
		B = as
		C = au
		D = av
		E = aB
		F = aA
		G = az
		H = ay
		goto a
	}
	hW = ar
	hX = as
	hY = at
	hZ = au
	h0 = av
	h1 = ax
	h2 = ay
	h3 = az
	h4 = aA
	h5 = aB
	h6 = aD
bc:
	m.Env.X_Py_Dealloc(m, h6)
	a = m.M
	du = hW
	dv = hX
	dw = hY
	dx = hZ
	dy = h0
	dz = h1
	dA = h2
	dB = h3
	dC = h4
	dD = h5
W:
	y = dw
	z = du
	A = dz
	B = dv
	C = dx
	D = dy
	E = dD
	F = dC
	G = dB
	H = dA
	goto a
X:
	if bt == 0 {
		goto B
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hM {
		goto B
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hN
	if hN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
B:
	if dg == 0 {
		ar = dh
		as = di
		at = dj
		au = dk
		av = dl
		aw = dm
		ax = dn
		ay = do
		az = dp
		aA = dq
		aB = dr
		aC = ds
		aD = dt
		goto y
	}
	a3 = dg
	a4 = dh
	a5 = di
	a6 = dj
	a7 = dk
	a8 = dl
	a9 = dm
	ba = dn
	bb = do
	bc = dp
	bd = dq
	be = dr
	bf = ds
	bg = dt
	goto x
c:
	hK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hK {
		goto Y
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hL
	if hL != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
Y:
	dg = aR
	dh = b
	bt = aS
	di = aU
	dj = aQ
	dk = o
	dl = aV
	dm = aW
	dn = aT
	do = a2
	dp = a1
	dq = a0
	dr = aX
	ds = aY
	dt = aZ
	goto X
C:
	hJ = 0
	aQ = c4
	aR = c5
	aS = c6
	aT = c7
	aU = c8
	aa = c9
	aV = da
	aW = db
	aX = dc
	aY = hJ
	aZ = hJ
	a0 = dd
	a1 = de
	a2 = df
	goto c
b:
	c4 = ag
	c5 = ah
	c6 = ai
	c7 = aj
	c8 = ak
	c9 = al
	da = am
	db = 0
	dc = an
	dd = ao
	de = ap
	df = aq
	goto C
D:
	hI = 0
	ag = cV
	ah = hI
	ai = hI
	aj = cW
	ak = cX
	al = cY
	am = cZ
	an = c0
	ao = c1
	ap = c2
	aq = c3
	goto b
Z:
	hH = 0
	cV = hA
	cW = hB
	cX = hC
	cY = hD
	cZ = hE
	c0 = hH
	c1 = hH
	c2 = hF
	c3 = hG
	goto D
aa:
	hA = hu
	hB = hv
	hC = hw
	hD = hx
	hE = hy
	hF = 0
	hG = hz
	goto Z
ab:
	hu = hp
	hv = hq
	hw = hr
	hx = hs
	hy = ht
	hz = 0
	goto aa
ac:
	ho = 0
	hp = ho
	hq = ho
	hr = hl
	hs = hm
	ht = hn
	goto ab
a5:
	dS = 0
	dT = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	if dS <= dT {
		dU = dT
		goto a6
	}
	hl = dS
	hm = J
	hn = 379
	goto ac
a7:
	eA = *(*int32)(unsafe.Add(a, uint32(I)+4))
	jh = m.G14
	if eA == jh {
		goto bd
	}
	ji = m.G13
	if eA != ji {
		goto be
	}
bd:
	eB = 0
	eC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eC {
		r = I
		bL = eB
		cp = eB
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = eC + 1
	eD = 0
	r = I
	bL = eD
	cp = eD
ad:
	cq = 0
	p = cq
	q = cq
	e = cq
	R = cp
E:
	if bL != 0 {
		goto bf
	}
	jk = *(*int32)(unsafe.Add(a, uint32(r)+4))
	jl = m.G14
	eF = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if jk != jl {
		goto bg
	}
	if eF <= R {
		goto i
	}
	jm = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(jm+R<<2)))
	eG = *(*int32)(unsafe.Add(a, uint32(cr)))
	if eG < 1073741824 {
		ct = cr
		eI = eG
		goto ae
	}
	cu = cr
af:
	n = cu
	bW = R + 1
bh:
	gA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ks = m.G13
	if gA == ks {
		goto bi
	}
	kt = m.G14
	if gA != kt {
		goto bj
	}
	gB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if gB != 3 {
		bo = gB
		goto ag
	}
	gC = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(gC)))
	gD = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < gD {
		cM = gC
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = gD + 1
	ku = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cM = ku
bk:
	bY = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < gE {
		gF = cM
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = gE + 1
	kv = *(*int32)(unsafe.Add(a, uint32(n)+12))
	gF = kv
bl:
	cN = *(*int32)(unsafe.Add(a, uint32(gF)+8))
	gG = *(*int32)(unsafe.Add(a, uint32(cN)))
	if gG <= 1073741823 {
		cQ = cN
		gO = bY
		gP = bX
		gQ = gG
		goto ah
	}
	bp = cN
	bq = bY
	br = bX
ai:
	gR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gR {
		V = bp
		P = bq
		Z = br
		goto j
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gS
	if gS == 0 {
		gZ = n
		g0 = bp
		g1 = bq
		g2 = br
		goto aj
	}
	V = bp
	P = bq
	Z = br
j:
	if e == 0 {
		goto F
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g3 {
		goto F
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = g4
	if g4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	if q == 0 {
		goto G
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < g5 {
		goto G
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = g6
	if g6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
G:
	if p == 0 {
		goto H
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < g7 {
		goto H
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = g8
	if g8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	kJ = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[301])))
	kK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(kK)+76))
	if ha == 0 {
		goto bm
	}
	kL = m.T0[ha].(func(*base.Module, int32, int32, int32) int32)(m, c, g9, P)
	a = m.M
	hb = kL
bn:
	hc = 0
	if hc <= hb {
		goto bo
	}
	hi = 387
bp:
	hu = V
	hv = P
	hw = Z
	hx = r
	hy = hi
	hz = hc
	goto aa
a8:
	iX = m.Env.PyObject_GetAttr(m, cj, dY)
	a = m.M
	s = iX
	goto a9
k:
	ec = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = jc
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = L
	jd = *(*int32)(unsafe.Add(a, uint32(L)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(L)+16))
	aJ = Fn8908(m, b+176, 3, jd+141, ed<<25>>31+int32(uint32(ed)>>2)&7)
	a = m.M
	if aJ != 0 {
		goto bq
	}
	W = 0
	a3 = K
	a4 = b
	a5 = d0
	a6 = W
	a7 = o
	a8 = 381
	a9 = W
	ba = W
	bb = W
	bc = W
	bd = W
	be = W
	bf = L
	bg = W
	goto x
ak:
	if 1073741823 < cl {
		L = bI
		goto k
	}
	eb = cl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eb
	if eb != 0 {
		L = bI
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	L = bI
	goto k
br:
	ja = *(*int32)(unsafe.Add(a, uint32(s)))
	cl = ja
	bI = bH
	goto ak
ba:
	ck = *(*int32)(unsafe.Add(a, uint32(s)+4))
	iY = m.G27
	if ck != iY {
		goto bs
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if d1 <= 1073741823 {
		goto bt
	}
	L = s
	goto k
bs:
	iZ = m.G26
	if ck != iZ {
		goto bu
	}
	i0 = m.G26
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+44))
	i2 = m.T0[i1].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	bH = i2
al:
	if bH != 0 {
		goto br
	}
	aI = 0
	d3 = aI
	d4 = s
	d5 = aI
	d6 = aI
	d7 = aI
	d8 = aI
	d9 = aI
	goto bb
bt:
	d2 = d1 + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = d2
	cl = d2
	bI = s
	goto ak
bu:
	i3 = m.G10
	if ck == i3 {
		i4 = m.G10
		i5 = *(*int32)(unsafe.Add(a, uint32(i4)+44))
		i6 = m.T0[i5].(func(*base.Module, int32) int32)(m, s)
		a = m.M
		bH = i6
		goto al
	}
	i7 = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[304])))
	i9 = m.Env.PyObject_Format(m, s, i8)
	a = m.M
	bH = i9
	goto al
bq:
	ee = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ee {
		goto am
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ef
	if ef != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
am:
	je = *(*int32)(unsafe.Add(a, uint32(K)+4))
	jf = m.G12
	if je == jf {
		goto bv
	}
	ek = b + 168
	aK = K
	bJ = 0
	el = -2147483647
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bJ
	em = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = jg
	ac = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[306])))
	if ac == 0 {
		eu = aK
		ev = bJ
		ew = aJ
		goto bx
	}
	en = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < en {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = en + 1
by:
	bh = m.Env.PyObject_Vectorcall(m, aK, ek, el, ac)
	a = m.M
	Fn8704(m, bJ)
	a = m.M
	eo = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eo {
		goto an
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ep
	if ep != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
an:
	eq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eq {
		goto ao
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = er
	if er != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ao:
	es = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < es {
		goto ap
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = et
	if et != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ap:
	if bh != 0 {
		goto bz
	}
	co = 0
	eu = co
	ev = co
	ew = co
bx:
	Q = 0
	dg = eu
	dh = b
	bt = ev
	di = Q
	dj = Q
	dk = o
	dl = 380
	dm = ew
	dn = Q
	do = Q
	dp = Q
	dq = Q
	dr = Q
	ds = Q
	dt = Q
	goto X
bv:
	cm = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(K)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < eg {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = eg + 1
bA:
	eh = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < eh {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = eh + 1
bB:
	ei = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ei {
		goto aq
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ej
	if ej != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aq:
	ek = b + 164
	aK = cm
	bJ = cn
	el = 2
	goto bw
bz:
	N = 0
	Fn8771(m, bh, N, N, N)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ex {
		y = N
		z = b
		A = N
		B = N
		C = o
		D = dX
		E = N
		F = N
		G = N
		H = N
		goto a
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ey
	t = 0
	ez = 380
	if ey != 0 {
		y = t
		z = b
		A = t
		B = t
		C = o
		D = ez
		E = t
		F = t
		G = t
		H = t
		goto a
	}
	hW = b
	hX = t
	hY = t
	hZ = o
	h0 = ez
	h1 = t
	h2 = t
	h3 = t
	h4 = t
	h5 = t
	h6 = bh
	goto bc
be:
	bK = m.Env.PyObject_GetIter(m, I)
	a = m.M
	if bK == 0 {
		dE = 386
		goto S
	}
	jj = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(jj)+112))
	if eE != 0 {
		r = bK
		bL = eE
		cp = -1
		goto ad
	}
	hl = 0
	hm = bK
	hn = 386
	goto ac
l:
	b6 = 0
	ag = p
	ah = n
	ai = b6
	aj = q
	ak = e
	al = r
	am = b4
	an = b6
	ao = b6
	ap = b6
	aq = b5
	goto b
I:
	hj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hj {
		goto ar
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hk
	if hk != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ar:
	kP = Fn8896(m)
	a = m.M
	if kP != 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cS
	kQ = m.G1
	kR = m.G9
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	kT = m.Env.PyErr_Format(m, kS, kQ+52812, b+32)
	a = m.M
bC:
	aP = 0
	aQ = p
	aR = aP
	aS = aP
	aT = q
	aU = e
	aa = r
	aV = cR
	aW = cU
	aX = aP
	aY = aN
	aZ = aP
	a0 = aP
	a1 = aP
	a2 = 0
	goto c
i:
	eL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eL {
		goto as
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eM
	if eM != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
as:
	eN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eN {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eN + 1
bD:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bi
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	d = m.Env.PyObject_VectorcallMethod(m, jr, b+176, int32(-2147483647), bi)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eO {
		goto at
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eP
	if eP != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
at:
	if d != 0 {
		goto bE
	}
	cv = 0
	y = p
	z = b
	A = q
	B = e
	C = o
	D = 390
	E = bi
	F = cv
	G = cv
	H = cv
	goto a
bf:
	eJ = m.T0[bL].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if eJ != 0 {
		n = eJ
		bW = R
		goto bh
	}
	eK = m.Env.PyErr_Occurred(m)
	a = m.M
	if eK == 0 {
		goto i
	}
	jn = m.G25
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = Fn8760(m, eK, jo)
	a = m.M
	if jp != 0 {
		goto bF
	}
	hp = p
	hq = q
	hr = e
	hs = r
	ht = 386
	goto ab
ae:
	*(*int32)(unsafe.Add(a, uint32(ct))) = eI + 1
	cu = ct
	goto af
bg:
	if eF <= R {
		goto i
	}
	cs = *(*int32)(unsafe.Add(a, uint32(r+16+R<<2)))
	eH = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < eH {
		cu = cs
		goto af
	}
	ct = cs
	eI = eH
	goto ae
bF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
bE:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		eQ = 0
		y = p
		z = b
		A = q
		B = e
		C = o
		D = 392
		E = bi
		F = eQ
		G = eQ
		H = d
		goto a
	}
	eR = *(*int32)(unsafe.Add(a, uint32(I)+4))
	js = m.G14
	if eR == js {
		goto bG
	}
	jt = m.G13
	if eR != jt {
		goto bH
	}
bG:
	eS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eS {
		eT = 0
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = eS + 1
	eT = 0
bI:
	l = I
	eV = 0
	cw = eT
bJ:
	eW = 0
	g = p
	h = q
	S = eV
	j = eW
	i = eW
J:
	if cw != 0 {
		goto bK
	}
	jv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	jw = m.G14
	eX = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if jv != jw {
		goto bL
	}
	if eX <= S {
		goto m
	}
	jx = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(jx+S<<2)))
	eY = *(*int32)(unsafe.Add(a, uint32(cx)))
	if eY < 1073741824 {
		cz = cx
		e0 = eY
		goto au
	}
	cA = cx
av:
	k = cA
	bO = S + 1
bM:
	fu = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jX = m.G13
	if fu == jX {
		goto bN
	}
	jY = m.G14
	if fu != jY {
		goto bO
	}
	fv = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fv != 3 {
		bj = fv
		goto aw
	}
	fw = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(fw)))
	fx = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < fx {
		cD = fw
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = fx + 1
	jZ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cD = jZ
bP:
	bQ = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < fy {
		fz = cD
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fy + 1
	j0 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fz = j0
bQ:
	cE = *(*int32)(unsafe.Add(a, uint32(fz)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(cE)))
	if fA <= 1073741823 {
		fI = bP
		fJ = fA
		fK = bQ
		cH = cE
		goto ax
	}
	bk = bP
	bl = bQ
	bm = cE
ay:
	fL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fL {
		x = bk
		u = bl
		O = bm
		goto n
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fM
	if fM == 0 {
		fU = k
		fV = bk
		fW = bl
		fX = bm
		goto az
	}
	x = bk
	u = bl
	O = bm
n:
	if i == 0 {
		goto K
	}
	fY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fY {
		goto K
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fZ
	if fZ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	if h == 0 {
		goto L
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f0 {
		goto L
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f1
	if f1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	if g == 0 {
		goto M
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < f2 {
		goto M
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = f3
	if f3 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
M:
	ke = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[301])))
	kf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(kf)+76))
	if f5 == 0 {
		goto bR
	}
	kg = m.T0[f5].(func(*base.Module, int32, int32, int32) int32)(m, c, f4, u)
	a = m.M
	f6 = kg
bS:
	f7 = 0
	if f7 <= f6 {
		goto bT
	}
	gp = 394
bU:
	gq = gp
	gr = j
bV:
	gs = 0
	gt = gs
	gu = gs
	gv = gq
	gw = gr
bW:
	gx = 0
	aQ = O
	aR = gt
	aS = gu
	aT = u
	aU = e
	aa = l
	aV = gv
	aW = gx
	aX = gw
	aY = f7
	aZ = gx
	a0 = x
	a1 = f
	a2 = d
	goto c
bX:
	hA = p
	hB = q
	hC = e
	hD = bM
	hE = 393
	hF = f
	hG = d
	goto Z
bH:
	bM = m.Env.PyObject_GetIter(m, I)
	a = m.M
	if bM == 0 {
		y = p
		z = b
		A = q
		B = e
		C = o
		D = 393
		E = bi
		F = 0
		G = f
		H = d
		goto a
	}
	ju = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(ju)+112))
	if eU == 0 {
		goto bX
	}
	l = bM
	eV = -1
	cw = eU
	goto bJ
N:
	gy = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gy {
		goto aA
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gz
	if gz != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aA:
	cL = 0
	kn = Fn8896(m)
	a = m.M
	if kn == cL {
		goto bY
	}
	c4 = g
	c5 = cL
	c6 = ae
	c7 = h
	c8 = e
	c9 = l
	da = bT
	db = bV
	dc = j
	dd = i
	de = f
	df = d
	goto C
m:
	e4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < e4 {
		goto aB
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = e5
	if e5 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aB:
	T = m.Env.PyDict_New(m)
	a = m.M
	if T != 0 {
		goto bZ
	}
	y = g
	z = b
	A = h
	B = e
	C = o
	D = 398
	E = j
	F = i
	G = f
	H = d
	goto a
bK:
	e1 = m.T0[cw].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if e1 != 0 {
		k = e1
		bO = S
		goto bM
	}
	e2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e2 == 0 {
		goto m
	}
	jy = m.G25
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = Fn8760(m, e2, jz)
	a = m.M
	if jA != 0 {
		goto b0
	}
	e3 = 0
	ag = g
	ah = e3
	ai = e3
	aj = h
	ak = e
	al = l
	am = 393
	an = j
	ao = i
	ap = f
	aq = d
	goto b
au:
	*(*int32)(unsafe.Add(a, uint32(cz))) = e0 + 1
	cA = cz
	goto av
bL:
	if eX <= S {
		goto m
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l+16+S<<2)))
	eZ = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < eZ {
		cA = cy
		goto av
	}
	cz = cy
	e0 = eZ
	goto au
b0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
bZ:
	jB = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[308])))
	jC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(jC)+72))
	if e7 == 0 {
		goto b1
	}
	jD = m.T0[e7].(func(*base.Module, int32, int32) int32)(m, c, e6)
	a = m.M
	ad = jD
b2:
	e8 = 398
	if ad == 0 {
		cV = g
		cW = h
		cX = e
		cY = T
		cZ = e8
		c0 = j
		c1 = i
		c2 = f
		c3 = d
		goto D
	}
	e9 = 0
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[309])))
	jH = m.Env.PyDict_SetItem(m, T, jG, ad)
	a = m.M
	if jH < e9 {
		ag = g
		ah = ad
		ai = e9
		aj = h
		ak = e
		al = T
		am = e8
		an = j
		ao = i
		ap = f
		aq = d
		goto b
	}
	fa = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fa {
		goto aC
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fb
	if fb != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aC:
	if j == 0 {
		goto O
	}
	fc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fc {
		goto O
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fd
	if fd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	fe = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fe {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fe + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = T
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d
	U = m.Env.PyObject_VectorcallMethod(m, jJ, b+176, int32(-2147483646), int32(0))
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ff {
		goto aD
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fg
	if fg != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aD:
	if U != 0 {
		goto b4
	}
	y = g
	z = b
	A = h
	B = e
	C = o
	D = 399
	E = T
	F = i
	G = f
	H = d
	goto a
b1:
	jE = m.Env.PyObject_GetAttr(m, c, e6)
	a = m.M
	ad = jE
	goto b2
b4:
	fh = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fh {
		goto aE
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fi
	if fi != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aE:
	jK = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[298])))
	jL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(jL)+76))
	if fk == 0 {
		goto b5
	}
	jM = m.G18
	jN = m.T0[fk].(func(*base.Module, int32, int32, int32) int32)(m, c, fj, jM)
	a = m.M
	fl = jN
b6:
	if 0 <= fl {
		goto b7
	}
	y = g
	z = b
	A = h
	B = e
	C = o
	D = 400
	E = U
	F = i
	G = f
	H = d
	goto a
b5:
	jO = m.G18
	jP = m.Env.PyObject_SetAttr(m, c, fj, jO)
	a = m.M
	fl = jP
	goto b6
b7:
	fm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fm {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fm + 1
b8:
	fn = *(*int32)(unsafe.Add(a, uint32(U)+4))
	jQ = m.G16
	jR = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[309])))
	if fn == jQ {
		goto b9
	}
	jS = m.G35
	if fn != jS {
		goto ca
	}
b9:
	jT = Fn8894(m, U, fo)
	a = m.M
	aL = jT
cb:
	if aL != 0 {
		goto cc
	}
	cB = 0
	a3 = c
	a4 = b
	a5 = e
	a6 = g
	a7 = o
	a8 = 401
	a9 = cB
	ba = h
	bb = d
	bc = f
	bd = i
	be = U
	bf = cB
	bg = cB
	goto x
ca:
	jU = m.Env.PyObject_GetItem(m, U, fo)
	a = m.M
	aL = jU
	goto cb
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aL
	jV = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	cC = m.Env.PyObject_VectorcallMethod(m, jW, b+176, int32(-2147483646), int32(0))
	a = m.M
	fp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fp {
		goto aF
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fq
	if fq != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aF:
	fr = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fr {
		goto aG
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fs
	if fs != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aG:
	if cC == 0 {
		y = g
		z = b
		A = h
		B = e
		C = o
		D = 401
		E = U
		F = i
		G = f
		H = d
		goto a
	}
	bN = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bN == 0 {
		cV = g
		cW = h
		cX = e
		cY = cC
		cZ = 401
		c0 = U
		c1 = i
		c2 = f
		c3 = d
		goto D
	}
	ft = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ft {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ft + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(bN)+20)) = cC
	*(*int32)(unsafe.Add(a, uint32(bN)+16)) = f
	bu = g
	aF = b
	bv = h
	bw = e
	bx = bN
	by = U
	bz = i
	bA = f
	bB = d
	goto aW
az:
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
	x = fV
	u = fW
	O = fX
	goto n
ce:
	fO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fO {
		goto aH
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fP
	if fP != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aH:
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(j9)+112))
	ae = m.T0[bU].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if ae != 0 {
		goto cf
	}
	fQ = 0
	cJ = j8 + 27538
	cK = fQ
	bV = fQ
	goto N
aI:
	ag = g
	ah = k
	ai = 0
	aj = h
	ak = e
	al = l
	am = fN
	an = j
	ao = i
	ap = f
	aq = d
	goto b
bO:
	bT = 393
	v = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if v != 0 {
		goto ce
	}
	fN = bT
	goto aI
ax:
	*(*int32)(unsafe.Add(a, uint32(cH))) = fJ + 1
	bk = fI
	bl = fK
	bm = cH
	goto ay
cg:
	bR = *(*int32)(unsafe.Add(a, uint32(k)+16))
	fF = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < fF {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = fF + 1
ch:
	bS = *(*int32)(unsafe.Add(a, uint32(k)+20))
	fG = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < fG {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = fG + 1
ci:
	cG = *(*int32)(unsafe.Add(a, uint32(k)+24))
	fH = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741824 <= fH {
		bk = bR
		bl = bS
		bm = cG
		goto ay
	}
	fI = bR
	fJ = fH
	fK = bS
	cH = cG
	goto ax
aw:
	if bj < 4 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 3
	j1 = m.G1
	j2 = m.G9
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = m.Env.PyErr_Format(m, j3, j1+124482, b+48)
	a = m.M
	fN = 393
	goto aI
bN:
	fB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fB == 3 {
		goto cg
	}
	bj = fB
	goto aw
cj:
	cF = 0
	fC = 393
	if !(cF <= bj) {
		ag = g
		ah = k
		ai = cF
		aj = h
		ak = e
		al = l
		am = fC
		an = j
		ao = i
		ap = f
		aq = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bj
	fD = m.G1
	if bj == 1 {
		goto ck
	}
	fE = 27538
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fD + fE
	j5 = m.G9
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = m.Env.PyErr_Format(m, j6, fD+52812, b+64)
	a = m.M
	ag = g
	ah = k
	ai = cF
	aj = h
	ak = e
	al = l
	am = fC
	an = j
	ao = i
	ap = f
	aq = d
	goto b
ck:
	fE = 124857
	goto cl
cf:
	ka = m.G1
	aM = m.T0[bU].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if aM == 0 {
		cJ = ka + 124857
		cK = 1
		bV = 0
		goto N
	}
	kb = m.G1
	bn = m.T0[bU].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if bn == 0 {
		cJ = kb + 27538
		cK = 2
		bV = aM
		goto N
	}
	fR = 0
	kc = m.T0[bU].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	kd = Fn8900(m, kc, 3)
	a = m.M
	if !(fR <= kd) {
		aQ = g
		aR = fR
		aS = ae
		aT = h
		aU = e
		aa = l
		aV = bT
		aW = aM
		aX = j
		aY = bn
		aZ = v
		a0 = i
		a1 = f
		a2 = d
		goto c
	}
	fS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fS {
		x = ae
		u = aM
		O = bn
		goto n
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fT
	if fT != 0 {
		x = ae
		u = aM
		O = bn
		goto n
	}
	fU = v
	fV = ae
	fW = aM
	fX = bn
	goto az
bR:
	kh = m.Env.PyObject_SetAttr(m, c, f4, u)
	a = m.M
	f6 = kh
	goto bS
bT:
	f8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f8 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f8 + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = O
	ki = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	X = m.Env.PyObject_VectorcallMethod(m, kj, b+176, int32(-2147483646), int32(0))
	a = m.M
	f9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f9 {
		goto aJ
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ga
	if ga != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aJ:
	if X == 0 {
		gp = 395
		goto bU
	}
	if j == 0 {
		goto P
	}
	gb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gb {
		goto P
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gc
	if gc != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	gd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gd {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gd + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = X
	kk = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d
	af = m.Env.PyObject_VectorcallMethod(m, kl, b+176, int32(-2147483646), int32(0))
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ge {
		goto aK
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gf
	if gf != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aK:
	cI = 396
	if af == 0 {
		gq = cI
		gr = X
		goto bV
	}
	Y = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if Y == 0 {
		gt = af
		gu = 0
		gv = cI
		gw = X
		goto bW
	}
	gg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gg {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = gg + 1
co:
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = x
	gh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gh {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = gh + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = u
	gi = 0
	km = m.Env.PyDict_SetItem(m, f, Y, af)
	a = m.M
	if !(gi <= km) {
		gj = 0
		aQ = O
		aR = af
		aS = gj
		aT = u
		aU = e
		aa = l
		aV = cI
		aW = gj
		aX = X
		aY = Y
		aZ = gi
		a0 = x
		a1 = f
		a2 = d
		goto c
	}
	gk = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gk {
		goto aL
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gl
	if gl != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aL:
	gm = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gm {
		g = O
		h = u
		S = bO
		j = X
		i = x
		goto J
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gn
	if gn != 0 {
		g = O
		h = u
		S = bO
		j = X
		i = x
		goto J
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	g = O
	h = u
	S = bO
	j = X
	i = x
	goto J
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cJ
	ko = m.G1
	kp = m.G9
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = m.Env.PyErr_Format(m, kq, ko+52812, b+80)
	a = m.M
	c4 = g
	c5 = cL
	c6 = ae
	c7 = h
	c8 = e
	c9 = l
	da = bT
	db = bV
	dc = j
	dd = i
	de = f
	df = d
	goto C
aj:
	m.Env.X_Py_Dealloc(m, gZ)
	a = m.M
	V = g0
	P = g1
	Z = g2
	goto j
bj:
	cR = 386
	w = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if w != 0 {
		goto cq
	}
	b4 = cR
	b5 = 0
	goto l
ah:
	*(*int32)(unsafe.Add(a, uint32(cQ))) = gQ + 1
	bp = cQ
	bq = gO
	br = gP
	goto ai
cr:
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	gL = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < gL {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = gL + 1
cs:
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	gM = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gM {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = gM + 1
ct:
	cP = *(*int32)(unsafe.Add(a, uint32(n)+24))
	gN = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741824 <= gN {
		bp = cP
		bq = b0
		br = bZ
		goto ai
	}
	cQ = cP
	gO = b0
	gP = bZ
	gQ = gN
	goto ah
ag:
	if bo < 4 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	kw = m.G1
	kx = m.G9
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	kz = m.Env.PyErr_Format(m, ky, kw+124482, b)
	a = m.M
	b4 = 386
	b5 = 0
	goto l
bi:
	gH = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if gH == 3 {
		goto cr
	}
	bo = gH
	goto ag
cu:
	cO = 0
	gI = 386
	if bo < cO {
		b4 = gI
		b5 = cO
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bo
	gJ = m.G1
	if bo == 1 {
		goto cv
	}
	gK = 27538
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gJ + gK
	kA = m.G9
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = m.Env.PyErr_Format(m, kB, gJ+52812, b+16)
	a = m.M
	b4 = gI
	b5 = cO
	goto l
cv:
	gK = 124857
	goto cw
cq:
	gT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gT {
		goto aM
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gU
	if gU != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aM:
	kD = m.G1
	gV = 0
	kE = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(kE)+112))
	aN = m.T0[b1].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if aN == 0 {
		cS = kD + 27538
		cT = 0
		cU = gV
		goto I
	}
	kF = m.G1
	aO = m.T0[b1].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if aO == 0 {
		cS = kF + 124857
		cT = 1
		cU = gV
		goto I
	}
	kG = m.G1
	bs = m.T0[b1].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if bs == 0 {
		cS = kG + 27538
		cT = 2
		cU = aO
		goto I
	}
	gW = 0
	kH = m.T0[b1].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	kI = Fn8900(m, kH, 3)
	a = m.M
	if !(gW <= kI) {
		b2 = 0
		aQ = p
		aR = b2
		aS = bs
		aT = q
		aU = e
		aa = r
		aV = cR
		aW = aO
		aX = b2
		aY = aN
		aZ = w
		a0 = b2
		a1 = b2
		a2 = gW
		goto c
	}
	gX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gX {
		V = bs
		P = aO
		Z = aN
		goto j
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gY
	if gY != 0 {
		V = bs
		P = aO
		Z = aN
		goto j
	}
	gZ = w
	g0 = bs
	g1 = aO
	g2 = aN
	goto aj
bm:
	kM = m.Env.PyObject_SetAttr(m, c, g9, P)
	a = m.M
	hb = kM
	goto bn
bo:
	hd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hd {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hd + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = V
	kN = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	b3 = m.Env.PyObject_VectorcallMethod(m, kO, b+176, int32(-2147483646), int32(0))
	a = m.M
	he = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < he {
		goto aN
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hf
	if hf != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aN:
	if b3 == 0 {
		hi = 388
		goto bp
	}
	hg = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < hg {
		p = V
		q = P
		e = Z
		R = bW
		goto E
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = hh
	if hh != 0 {
		p = V
		q = P
		e = Z
		R = bW
		goto E
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
	p = V
	q = P
	e = Z
	R = bW
	goto E
}
func Fn9888(m *base.Module, l0 int32) int32 {
	a := m.M
	var eU, b, eV, bz, eW, eX, eY, bA, bB, au, aR, bC, bD, bE, bF, bG int32
	var bH, aS, eZ, e0, e1, e2, aT, bI, aU, bJ, e3, bK, aV, e4, bL, e5 int32
	var bM, bN, bO, bP, bQ, bR, bS, aW, p, av, bT, bU, aX, e6, e7, J int32
	var aw, y, e8, e9, bV, bW, fa, bX, bY, aY, ao, fb, fc, aZ, ax, a0 int32
	var a1, ay, az, a2, aA, a3, a4, fd, fe, bZ, b0, aB, ff, aC, b1, b2 int32
	var fg, b3, b4, b5, a5, fh, fi, fj, b6, fk, fl, a6, fm, fn, fo, fp int32
	var a7, fq, fr, b7, fs, ft, b8, fu, u, fv, z, b9, fw, ca, K, fx int32
	var fy, fz, cb, cc, cd, ce, cf, fA, r, cg, ch, aD, ci, L, fB, fC int32
	var fD, cj, ck, N, fE, fF, fG, cl, cm, cn, co, a8, fH, fI, fJ, s int32
	var cp, cq, aE, cr, O, fK, fL, fM, cs, ct, P, fN, fO, fP, cu, cv int32
	var cw, cx, aF, fQ, fR, fS, fT, n, a9, cy, cz, Q, cA, R, fU, fV int32
	var fW, cB, cC, S, fX, fY, fZ, cD, cE, T, f0, f1, f2, cF, cG, cH int32
	var cI, cJ, f3, f4, A, cK, f5, cL, U, f6, f7, f8, cM, cN, cO, cP int32
	var cQ, f9, ga, B, cR, gb, cS, V, gc, gd, ge, cT, cU, cV, cW, cX int32
	var gf, gg, C, cY, gh, cZ, W, gi, gj, gk, c0, c1, c2, c3, c4, gl int32
	var gm, X, ba, gn, c5, c6, aG, gp, gq, gr, gs, o, bb, c7, c8, Y int32
	var c9, Z, gt, gu, gv, da, db, aa, gw, gx, gy, dc, dd, ab, gz, gA int32
	var gB, de, df, dg, dh, di, gC, gD, ac, dj, gE, dk, dl, dm, gF, gG int32
	var ad, bc, gH, dn, do, dp, gI, gJ, D, dq, gK, dr, ae, gL, gM, gN int32
	var ds, dt, du, dv, dw, gO, gP, af, dx, gQ, dy, dz, dA, gR, gS, ag int32
	var bd, gT, dB, dC, be, gU, gV, gW, t, dD, dE, aH, dF, ah, gX, gY int32
	var gZ, dG, dH, ai, g0, g1, g2, dI, dJ, dK, dL, g3, g4, aj, dM, dN int32
	var g5, g6, g7, dO, dP, c, g8, g9, ha, hb, hc, hd, he, hf, hg, hh int32
	var hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx int32
	var hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN int32
	var hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3 int32
	var h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik int32
	var il, im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA int32
	var ak, dQ, dR, iB, iC, iD, dS, dT, al, dU, dV, iE, iF, iG, dW, dX int32
	var j, k, f, g, h, dY, dZ, d0, d1, d2, iH, iI, iJ, bf, bg, d3 int32
	var d4, e, d, iK, iL, iM, iN, iO, ap, aq, iP, aI, d5, iQ, aJ, bh int32
	var ar, bi, bj, bk, iR, iS, iT, iU, iV, d6, d7, bl, d8, iW, aK, d9 int32
	var v, bm, E, ea, q, eb, ec, bn, ed, ee, ef, eg, eh, ei, iX, iY int32
	var ej, ek, el, am, an, i, aL, em, en, eo, ep, eq, er, iZ, F, aM int32
	var es, et, i0, w, eu, i1, aN, bo, as, bp, bq, br, i2, ev, ew, at int32
	var bs, i3, bt, ex, ey, ez, G, i4, i5, eA, bu, bv, i6, x, aO, bw int32
	var aP, eB, eC, bx, H, eD, eE, eF, eG, eH, i7, i8, eI, i9, eJ, eK int32
	var l, ja, jb, eL, I, jc, eM, eN, eO, eP, eQ, jd, aQ, je, eR, eS int32
	var jf, jg, eT, by int32
	var jh, ji, jj, jk, jl, jm, jn, jo int64
	_, _, _ = e3, iY, jc
	eU = m.G0
	b = eU - 416
	m.G0 = b
	eV = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[313])))
	if bz == 0 {
		goto ah
	}
	if bz != l0 {
		goto ai
	}
	by = 0
o:
	m.G0 = b + 416
	return by
ah:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bA {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bA + 1
aj:
	bB = m.G1
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[313]))) = l0
	au = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[314]))) = au
	aR = 0
	if au != 0 {
		goto ak
	}
	e = aR
	d = 1
a:
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[313])))
	if iL == 0 {
		goto al
	}
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[314])))
	if e^1|base.B2i32(iN == 0) != 0 {
		goto e
	}
	iO = m.G1
	ap = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[315])))
	if aq == 0 {
		goto g
	}
	iP = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[316])))
	if aI < 1 {
		goto p
	}
	d5 = aI + -1
	iQ = *(*int32)(unsafe.Add(a, uint32(aq+d5<<3)+4))
	if iQ < d {
		goto g
	}
	if aI == 1 {
		goto p
	}
	aJ = 0
	bh = d5
am:
	ar = int32(uint32(bh-aJ)>>1) + aJ
	bi = *(*int32)(unsafe.Add(a, uint32(aq+ar<<3)+4))
	if d < bi {
		bj = aJ
		bk = ar
		goto an
	}
	if d <= bi {
		bl = ar
		goto ao
	}
	bj = ar + 1
	bk = bh
an:
	if bj < bk {
		aJ = bj
		bh = bk
		goto am
	}
	d6 = ar
	d7 = bi
ap:
	bl = d6 + base.B2i32(d7 < d)
ao:
	if aI <= bl {
		goto g
	}
	d8 = aq + bl<<3
	iW = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	if iW != d {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d9 {
		l = aK
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = d9 + 1
	l = aK
d:
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[314])))
	eL = 0
	I = m.Env.PyFrame_New(m, ap, l, jb, eL)
	a = m.M
	if I == eL {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = d
	jc = m.Env.PyTraceBack_Here(m, I)
	a = m.M
aq:
	eM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eM {
		goto q
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eN
	if eN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if I == 0 {
		goto e
	}
	eO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eO {
		goto e
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eP
	if eP != 0 {
		goto e
	}
	eQ = I
ar:
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
e:
	jd = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[313])))
	if aQ == 0 {
		goto f
	}
	je = m.G1
	*(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[313]))) = 0
	eR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eR {
		goto f
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eS
	if eS != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
f:
	jf = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[313])))
	if jg != 0 {
		goto as
	}
	eT = -1
at:
	by = eT
	goto o
ai:
	eW = m.G1
	eX = m.G6
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	m.Env.PyErr_SetString(m, eY, eW+124274)
	a = m.M
	by = -1
	goto o
ak:
	bC = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bC {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bC + 1
au:
	bD = m.G1
	bE = m.Env.PyImport_AddModuleRef(m, bD+19590)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[317]))) = bE
	if bE == 0 {
		e = aR
		d = 1
		goto a
	}
	bF = m.G1
	bG = m.Env.PyImport_AddModuleRef(m, bF+63221)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[318]))) = bG
	if bG == 0 {
		e = aR
		d = 1
		goto a
	}
	bH = 0
	aS = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[313])))
	e0 = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[317])))
	e1 = m.Env.PyObject_SetAttrString(m, eZ, aS+95542, e0)
	a = m.M
	if !(bH <= e1) {
		e = bH
		d = 1
		goto a
	}
	e2 = m.G7
	aT = *(*int32)(unsafe.Add(a, uint32(e2)))
	if aT&-65536 == 51314688 {
		goto av
	}
	bI = 16
	*(*int32)(unsafe.Add(a, uint32(b+bI))) = int32(uint32(aT) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+20))) = int32(uint32(aT)>>(uint(bI)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b))) = 64424509443
	aU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU + 115741
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aU + 54148
	bJ = b + 32
	e3 = m.Env.PyOS_snprintf(m, bJ, int32(200), aU+72410, b)
	a = m.M
	bK = 1
	aV = 0
	e4 = m.Env.PyErr_WarnEx(m, aV, bJ, bK)
	a = m.M
	if e4 < aV {
		e = aV
		d = bK
		goto a
	}
av:
	bL = 0
	e5 = m.G1
	bM = m.Env.PyTuple_New(m, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[319]))) = bM
	if bM == 0 {
		e = bL
		d = 1
		goto a
	}
	bN = 0
	bO = m.G1
	bP = m.Env.PyBytes_FromStringAndSize(m, bO+124857, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[320]))) = bP
	if bP == 0 {
		e = bN
		d = 1
		goto a
	}
	bQ = 0
	bR = m.G1
	bS = m.Env.PyUnicode_FromStringAndSize(m, bR+124857, bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[321]))) = bS
	if bS == 0 {
		e = bQ
		d = 1
		goto a
	}
	aW = 0
	p = m.Env.PyBytes_FromStringAndSize(m, aW, int32(1413))
	a = m.M
	if p == aW {
		e = aW
		d = 1
		goto a
	}
	av = p + 16
	bT = 0
	bU = bT
	aX = bT
aw:
	e6 = m.G1
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(e6+700848+aX))))
	J = bU
	aw = e7 | 65280
	y = aX + 1
ax:
	if aw&1 == 0 {
		goto ay
	}
	e8 = m.G1
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(e8+700848+y))))
	*(*uint8)(unsafe.Add(a, uint32(av+J))) = uint8(e9)
	bV = 1
	ay = J + bV
	az = y + bV
az:
	if 1413 <= uint32(ay) {
		goto aA
	}
	if aw&512 == 0 {
		bU = ay
		aX = az
		goto aw
	}
	J = ay
	aw = int32(uint32(aw) >> 1)
	y = az
	goto ax
aA:
	if az != 890 {
		goto aB
	}
	a2 = 0
	aA = a2
	a3 = a2
	a4 = a2
aC:
	fd = m.G1
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(fd+700352+aA))))
	bZ = fe & 31
	b0 = 0
	aB = m.Env.PyUnicode_DecodeUTF8(m, av+a3, bZ, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aB
	if aB == b0 {
		aC = aB
		goto r
	}
	if uint32(a4) < 2 {
		aC = aB
		goto r
	}
	m.Env.PyUnicode_InternInPlace(m, b+32)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aC = ff
r:
	if aC != 0 {
		goto aD
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b1 {
		goto i
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b2
	if b2 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	e = 0
	d = 1
	goto a
ay:
	bW = y + 2
	fa = m.G1
	bX = fa + 700848 + y
	bY = int32(*(*int8)(unsafe.Add(a, uint32(bX))))
	aY = bY & 255
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(bX+1))))
	if bY <= -1 {
		goto aE
	}
	aZ = bW
	ax = ao
	a0 = aY
s:
	a1 = ax + 3
	if a1 == 0 {
		goto aF
	}
	base.MemoryCopy(m, av+J, av+(J-(a0+ax))+-3, a1)
aF:
	ay = a1 + J
	az = aZ
	goto az
aE:
	if !(base.I32_extend8_s(ao) < 0) {
		aZ = bW
		ax = ao & 31
		a0 = ao<<2&384 + aY
		goto s
	}
	fb = m.G1
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(fb+700848+y+2))))
	aZ = y + 3
	ax = fc
	a0 = ao<<7&16256 + aY
	goto s
aB:
	iH = m.G1
	iI = m.G6
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	m.Env.PyErr_SetString(m, iJ, iH+71391)
	a = m.M
	bf = 0
	bg = 1
	d3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d3 {
		e = bf
		d = bg
		goto a
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d4
	if d4 != 0 {
		e = bf
		d = bg
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	e = bf
	d = bg
	goto a
aG:
	b4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b4 {
		goto t
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b5
	if b5 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	a5 = 24
aH:
	fh = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(fh+1043668+a5)))
	fj = m.Env.PyObject_Hash(m, fi)
	a = m.M
	if fj == -1 {
		goto i
	}
	b6 = a5 + 4
	if b6 != 508 {
		a5 = b6
		goto aH
	}
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[322])))
	if fl == 0 {
		goto aI
	}
	a6 = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[313])))
	fn = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[323])))
	fo = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[324])))
	fp = m.Env.PyObject_SetAttr(m, fm, fn, fo)
	a = m.M
	if fp < 0 {
		goto h
	}
aI:
	a7 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if a7 == 0 {
		goto h
	}
	fq = m.G1
	fr = m.Env.PyDict_GetItemString(m, a7, fq+115741)
	a = m.M
	if fr != 0 {
		goto aJ
	}
	b7 = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[313])))
	ft = m.Env.PyDict_SetItemString(m, a7, b7+115741, fs)
	a = m.M
	if ft < 0 {
		goto h
	}
aJ:
	b8 = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fu
	u = 1
	fv = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[326])))
	z = Fn9889(m, fv, b+32, u)
	a = m.M
	if z != 0 {
		goto aK
	}
	e = u
	d = 2
	goto a
aD:
	fg = m.G1
	*(*int32)(unsafe.Add(a, uint32(fg+1043668+aA+24))) = aC
	b3 = a4 + 1
	if b3 != 121 {
		aA = aA + 4
		a3 = a3 + bZ
		a4 = b3
		goto aC
	}
	goto aG
h:
	d2 = 1
	e = d2
	d = d2
	goto a
aK:
	b9 = 2
	fw = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[325])))
	K = Fn9890(m, z, ca)
	a = m.M
	if K == 0 {
		j = b9
		k = z
		goto c
	}
	fx = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[314])))
	fz = m.Env.PyDict_SetItem(m, fy, ca, K)
	a = m.M
	if fz < 0 {
		f = b9
		g = K
		h = z
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cb {
		goto u
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cc
	if cc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
u:
	cd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cd {
		goto v
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ce
	if ce != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	cf = m.G1
	jh = *(*int64)(unsafe.Add(a, uint32(cf)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = jh
	fA = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[328])))
	r = Fn9889(m, fA, b+32, 2)
	a = m.M
	if r != 0 {
		goto aL
	}
	e = u
	d = 3
	goto a
b:
	dY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dY {
		goto w
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dZ
	if dZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if g == 0 {
		e = u
		d = f
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d0 {
		e = u
		d = f
		goto a
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d1
	if d1 != 0 {
		e = u
		d = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = u
	d = f
	goto a
c:
	f = j
	g = 0
	h = k
	goto b
aL:
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[329])))
	aD = 3
	ci = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[327])))
	L = Fn9890(m, r, ci)
	a = m.M
	if L == 0 {
		j = aD
		k = r
		goto c
	}
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[314])))
	fD = m.Env.PyDict_SetItem(m, fC, ci, L)
	a = m.M
	if fD < 0 {
		f = aD
		g = L
		h = r
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cj {
		goto x
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ck
	if ck != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
x:
	N = Fn9890(m, r, ch)
	a = m.M
	if N == 0 {
		j = aD
		k = r
		goto c
	}
	fE = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[314])))
	fG = m.Env.PyDict_SetItem(m, fF, ch, N)
	a = m.M
	if fG < 0 {
		f = aD
		g = N
		h = r
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cl {
		goto y
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cm
	if cm != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
y:
	cn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cn {
		goto z
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = co
	if co != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	a8 = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[332])))
	s = Fn9889(m, fJ, b+32, 2)
	a = m.M
	if s == 0 {
		e = u
		d = 4
		goto a
	}
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[331])))
	aE = 4
	cr = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[330])))
	O = Fn9890(m, s, cr)
	a = m.M
	if O == 0 {
		j = aE
		k = s
		goto c
	}
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[314])))
	fM = m.Env.PyDict_SetItem(m, fL, cr, O)
	a = m.M
	if fM < 0 {
		f = aE
		g = O
		h = s
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cs {
		goto A
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ct
	if ct != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
A:
	P = Fn9890(m, s, cq)
	a = m.M
	if P == 0 {
		j = aE
		k = s
		goto c
	}
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[314])))
	fP = m.Env.PyDict_SetItem(m, fO, cq, P)
	a = m.M
	if fP < 0 {
		f = aE
		g = P
		h = s
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cu {
		goto B
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cv
	if cv != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
B:
	cw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cw {
		goto C
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cx
	if cx != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	aF = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[336])))
	n = Fn9889(m, fT, b+32, 3)
	a = m.M
	if n == 0 {
		e = u
		d = 5
		goto a
	}
	a9 = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[335])))
	cz = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[334])))
	Q = 5
	cA = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[333])))
	R = Fn9890(m, n, cA)
	a = m.M
	if R == 0 {
		j = Q
		k = n
		goto c
	}
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[314])))
	fW = m.Env.PyDict_SetItem(m, fV, cA, R)
	a = m.M
	if fW < 0 {
		f = Q
		g = R
		h = n
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cB {
		goto D
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cC
	if cC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
D:
	S = Fn9890(m, n, cz)
	a = m.M
	if S == 0 {
		j = Q
		k = n
		goto c
	}
	fX = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[314])))
	fZ = m.Env.PyDict_SetItem(m, fY, cz, S)
	a = m.M
	if fZ < 0 {
		f = Q
		g = S
		h = n
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cD {
		goto E
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cE
	if cE != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
E:
	T = Fn9890(m, n, cy)
	a = m.M
	if T == 0 {
		j = Q
		k = n
		goto c
	}
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[314])))
	f2 = m.Env.PyDict_SetItem(m, f1, cy, T)
	a = m.M
	if f2 < 0 {
		f = Q
		g = T
		h = n
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cF {
		goto F
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cG
	if cG != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
F:
	cH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cH {
		goto G
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cI
	if cI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	cJ = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[338])))
	A = Fn9889(m, f4, b+32, 1)
	a = m.M
	if A == 0 {
		e = 1
		d = 6
		goto a
	}
	cK = 6
	f5 = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[337])))
	U = Fn9890(m, A, cL)
	a = m.M
	if U == 0 {
		j = cK
		k = A
		goto c
	}
	f6 = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[314])))
	f8 = m.Env.PyDict_SetItem(m, f7, cL, U)
	a = m.M
	if f8 < 0 {
		f = cK
		g = U
		h = A
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cM {
		goto H
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cN
	if cN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
H:
	cO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cO {
		goto I
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cP
	if cP != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
I:
	cQ = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[340])))
	B = Fn9889(m, ga, b+32, 1)
	a = m.M
	if B == 0 {
		e = 1
		d = 7
		goto a
	}
	cR = 7
	gb = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[339])))
	V = Fn9890(m, B, cS)
	a = m.M
	if V == 0 {
		j = cR
		k = B
		goto c
	}
	gc = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[314])))
	ge = m.Env.PyDict_SetItem(m, gd, cS, V)
	a = m.M
	if ge < 0 {
		f = cR
		g = V
		h = B
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cT {
		goto J
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cU
	if cU != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
J:
	cV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cV {
		goto K
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cW
	if cW != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
K:
	cX = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[342])))
	C = Fn9889(m, gg, b+32, 1)
	a = m.M
	if C == 0 {
		e = 1
		d = 8
		goto a
	}
	cY = 8
	gh = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[341])))
	W = Fn9890(m, C, cZ)
	a = m.M
	if W == 0 {
		j = cY
		k = C
		goto c
	}
	gi = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[314])))
	gk = m.Env.PyDict_SetItem(m, gj, cZ, W)
	a = m.M
	if gk < 0 {
		f = cY
		g = W
		h = C
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < c0 {
		goto L
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = c1
	if c1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
L:
	c2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c2 {
		goto M
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c3
	if c3 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
M:
	c4 = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[344])))
	X = Fn9889(m, gm, b+32, 1)
	a = m.M
	if X == 0 {
		e = 1
		d = 9
		goto a
	}
	ba = 0
	gn = Fn9891(m, X)
	a = m.M
	if !(ba <= gn) {
		f = 9
		g = ba
		h = X
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c5 {
		goto N
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = c6
	if c6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
N:
	aG = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[348])))
	o = Fn9889(m, gs, b+32, 3)
	a = m.M
	if o == 0 {
		e = 1
		d = 10
		goto a
	}
	bb = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[347])))
	c8 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[346])))
	Y = 10
	c9 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[345])))
	Z = Fn9890(m, o, c9)
	a = m.M
	if Z == 0 {
		f = Y
		g = ba
		h = o
		goto b
	}
	gt = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[314])))
	gv = m.Env.PyDict_SetItem(m, gu, c9, Z)
	a = m.M
	if !(0 <= gv) {
		f = Y
		g = Z
		h = o
		goto b
	}
	da = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < da {
		goto O
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = db
	if db != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
O:
	aa = Fn9890(m, o, c8)
	a = m.M
	if aa == 0 {
		j = Y
		k = o
		goto c
	}
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[314])))
	gy = m.Env.PyDict_SetItem(m, gx, c8, aa)
	a = m.M
	if gy < 0 {
		f = Y
		g = aa
		h = o
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dc {
		goto P
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dd
	if dd != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
P:
	ab = Fn9890(m, o, c7)
	a = m.M
	if ab == 0 {
		j = Y
		k = o
		goto c
	}
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[314])))
	gB = m.Env.PyDict_SetItem(m, gA, c7, ab)
	a = m.M
	if gB < 0 {
		f = Y
		g = ab
		h = o
		goto b
	}
	de = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < de {
		goto Q
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = df
	if df != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Q:
	dg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dg {
		goto R
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dh
	if dh != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	di = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[349])))
	ac = Fn9889(m, gD, b+32, 1)
	a = m.M
	if ac == 0 {
		e = 1
		d = 11
		goto a
	}
	dj = 0
	gE = Fn9891(m, ac)
	a = m.M
	if !(dj <= gE) {
		f = 11
		g = dj
		h = ac
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dk {
		goto S
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dl
	if dl != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
S:
	dm = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[350])))
	ad = Fn9889(m, gG, b+32, 1)
	a = m.M
	if ad == 0 {
		e = 1
		d = 12
		goto a
	}
	bc = 0
	gH = Fn9891(m, ad)
	a = m.M
	if !(bc <= gH) {
		f = 12
		g = bc
		h = ad
		goto b
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dn {
		goto T
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = do
	if do != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
T:
	dp = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[352])))
	D = Fn9889(m, gJ, b+32, 1)
	a = m.M
	if D == 0 {
		e = 1
		d = 13
		goto a
	}
	dq = 13
	gK = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[351])))
	ae = Fn9890(m, D, dr)
	a = m.M
	if ae == 0 {
		f = dq
		g = bc
		h = D
		goto b
	}
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[314])))
	gN = m.Env.PyDict_SetItem(m, gM, dr, ae)
	a = m.M
	if !(0 <= gN) {
		f = dq
		g = ae
		h = D
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ds {
		goto U
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dt
	if dt != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
U:
	du = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < du {
		goto V
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dv
	if dv != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
V:
	dw = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[353])))
	af = Fn9889(m, gP, b+32, 1)
	a = m.M
	if af == 0 {
		e = 1
		d = 14
		goto a
	}
	dx = 0
	gQ = Fn9891(m, af)
	a = m.M
	if !(dx <= gQ) {
		f = 14
		g = dx
		h = af
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dy {
		goto W
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dz
	if dz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
W:
	dA = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[354])))
	ag = Fn9889(m, gS, b+32, 1)
	a = m.M
	if ag == 0 {
		e = 1
		d = 15
		goto a
	}
	bd = 0
	gT = Fn9891(m, ag)
	a = m.M
	if !(bd <= gT) {
		f = 15
		g = bd
		h = ag
		goto b
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dB {
		goto X
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dC
	if dC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
X:
	be = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[357])))
	t = Fn9889(m, gW, b+32, 2)
	a = m.M
	if t == 0 {
		e = 1
		d = 16
		goto a
	}
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[356])))
	aH = 16
	dF = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[355])))
	ah = Fn9890(m, t, dF)
	a = m.M
	if ah == 0 {
		f = aH
		g = bd
		h = t
		goto b
	}
	gX = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[314])))
	gZ = m.Env.PyDict_SetItem(m, gY, dF, ah)
	a = m.M
	if !(0 <= gZ) {
		f = aH
		g = ah
		h = t
		goto b
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dG {
		goto Y
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dH
	if dH != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
Y:
	ai = Fn9890(m, t, dE)
	a = m.M
	if ai == 0 {
		j = aH
		k = t
		goto c
	}
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[314])))
	g2 = m.Env.PyDict_SetItem(m, g1, dE, ai)
	a = m.M
	if g2 < 0 {
		f = aH
		g = ai
		h = t
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dI {
		goto Z
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dJ
	if dJ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
Z:
	dK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dK {
		goto aa
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dL
	if dL != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aa:
	g3 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[355])))
	aj = Fn9892(m, g4)
	a = m.M
	if aj == 0 {
		e = 1
		d = 18
		goto a
	}
	dM = 0
	dN = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[314])))
	g6 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[358])))
	g7 = m.Env.PyDict_SetItem(m, g5, g6, aj)
	a = m.M
	if !(dM <= g7) {
		f = 18
		g = dM
		h = aj
		goto b
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dO {
		goto ab
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dP
	if dP != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ab:
	c = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g8
	ji = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = ji
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ht
	jj = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[370])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jj
	hu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[421])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = il
	im = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[423])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = im
	in = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = in
	io = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[425])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = is
	it = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[430])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = iy
	iz = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = iA
	ak = Fn9893(m, b+32, 94)
	a = m.M
	if ak == 0 {
		e = 1
		d = 22
		goto a
	}
	dQ = 0
	dR = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[314])))
	iC = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[435])))
	iD = m.Env.PyDict_SetItem(m, iB, iC, ak)
	a = m.M
	if !(dQ <= iD) {
		f = 22
		g = dQ
		h = ak
		goto b
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dS {
		goto ac
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dT
	if dT != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ac:
	al = m.Env.PyDict_New(m)
	a = m.M
	if al == 0 {
		goto h
	}
	dU = 0
	dV = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[314])))
	iF = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[436])))
	iG = m.Env.PyDict_SetItem(m, iE, iF, al)
	a = m.M
	if !(dU <= iG) {
		f = 1
		g = dU
		h = al
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dW {
		goto f
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dX
	if dX != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto f
g:
	v = *(*int32)(unsafe.Add(a, uint32(ap)+88))
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(ap)+88)) = bm
	if v == bm {
		goto aM
	}
	E = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ea {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ea + 1
aN:
	q = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if q == 0 {
		goto ad
	}
	eb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eb {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = eb + 1
ad:
	ec = m.G1
	bn = m.Env.PyCode_NewEmpty(m, ec+4472, ec+115736, d)
	a = m.M
	if bn != 0 {
		goto aO
	}
	ed = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ed {
		goto ae
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ee
	if ee != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ae:
	ef = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ef {
		goto af
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eg
	if eg != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
af:
	if q == 0 {
		goto e
	}
	eh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eh {
		goto e
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ei
	if ei == 0 {
		eQ = q
		goto ar
	}
	goto e
p:
	iV = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	d6 = 0
	d7 = iV
	goto ap
al:
	iR = m.Env.PyErr_Occurred(m)
	a = m.M
	if iR != 0 {
		goto f
	}
	iS = m.G1
	iT = m.G3
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	m.Env.PyErr_SetString(m, iU, iS+115736)
	a = m.M
	goto f
j:
	aL = *(*int32)(unsafe.Add(a, uint32(ap)+88))
	*(*int32)(unsafe.Add(a, uint32(ap)+88)) = v
	if aL == 0 {
		goto k
	}
	em = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < em {
		goto k
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = en
	if en != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
k:
	if an == 0 {
		goto l
	}
	eo = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eo {
		goto l
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ep
	if ep != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
l:
	if am == 0 {
		goto m
	}
	eq = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eq {
		goto m
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = er
	if er != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
m:
	iZ = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[315])))
	if F != 0 {
		goto aP
	}
	aM = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if aM == 0 {
		l = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(aM))) = i
	es = m.G1
	*(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[315]))) = aM
	*(*int64)(unsafe.Add(a, uint32(es)+uint32(_consts[316]))) = 274877906945
	et = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < et {
		l = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = et + 1
	l = i
	goto d
aM:
	ej = 0
	ek = m.G1
	el = m.Env.PyCode_NewEmpty(m, ek+4472, ek+115736, d)
	a = m.M
	if el == ej {
		goto e
	}
	am = ej
	an = bm
	i = el
	goto j
aO:
	iX = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if iX == q {
		am = q
		an = E
		i = bn
		goto j
	}
	iY = m.Env.PyException_SetTraceback(m, v, q)
	a = m.M
	am = q
	an = E
	i = bn
	goto j
aP:
	i0 = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[316])))
	if w < 1 {
		goto ag
	}
	eu = w + -1
	i1 = *(*int32)(unsafe.Add(a, uint32(F+eu<<3)+4))
	if i1 < d {
		G = w
		goto n
	}
	if w == 1 {
		goto ag
	}
	aN = 0
	bo = eu
aQ:
	as = int32(uint32(bo-aN)>>1) + aN
	bp = *(*int32)(unsafe.Add(a, uint32(F+as<<3)+4))
	if d < bp {
		bq = aN
		br = as
		goto aR
	}
	if d <= bp {
		at = as
		goto aS
	}
	bq = as + 1
	br = bo
aR:
	if bq < br {
		aN = bq
		bo = br
		goto aQ
	}
	ev = as
	ew = bp
aT:
	at = ev + base.B2i32(ew < d)
aS:
	if w <= at {
		G = at
		goto n
	}
	bs = F + at<<3
	i3 = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if i3 != d {
		G = at
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = i
	ex = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ex {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ex + 1
aU:
	ey = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ey {
		l = i
		goto d
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ez
	if ez != 0 {
		l = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	l = i
	goto d
n:
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[437])))
	if w != i5 {
		x = w
		aO = F
		goto aV
	}
	eA = w + 64
	bu = m.Env.PyMem_Realloc(m, F, eA<<3)
	a = m.M
	if bu == 0 {
		l = i
		goto d
	}
	bv = m.G1
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[437]))) = eA
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[315]))) = bu
	i6 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[316])))
	x = i6
	aO = bu
aV:
	if x <= G {
		eI = x
		goto aW
	}
	bw = (x - G) & 3
	if bw == 0 {
		bx = x
		goto aX
	}
	aP = x<<3 + aO + -8
	eB = bw
aY:
	jk = *(*int64)(unsafe.Add(a, uint32(aP)))
	*(*int64)(unsafe.Add(a, uint32(aP+8))) = jk
	eC = eB + -1
	if eC != 0 {
		aP = aP + -8
		eB = eC
		goto aY
	}
	bx = x - bw
aX:
	if 4294967292 < uint32(G-x) {
		goto aZ
	}
	H = bx<<3 + aO + -32
	eD = bx
a0:
	eE = H + 24
	jl = *(*int64)(unsafe.Add(a, uint32(eE)))
	*(*int64)(unsafe.Add(a, uint32(H+32))) = jl
	eF = H + 16
	jm = *(*int64)(unsafe.Add(a, uint32(eF)))
	eG = H + 8
	jn = *(*int64)(unsafe.Add(a, uint32(eG)))
	*(*int64)(unsafe.Add(a, uint32(eF))) = jn
	*(*int64)(unsafe.Add(a, uint32(eE))) = jm
	jo = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(eG))) = jo
	eH = eD + -4
	if G < eH {
		H = H + -32
		eD = eH
		goto a0
	}
aZ:
	i7 = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[316])))
	eI = i8
aW:
	i9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[316]))) = eI + 1
	eJ = aO + G<<3
	*(*int32)(unsafe.Add(a, uint32(eJ))) = i
	*(*int32)(unsafe.Add(a, uint32(eJ)+4)) = d
	eK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eK {
		l = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = eK + 1
	l = i
	goto d
ag:
	i2 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ev = 0
	ew = i2
	goto aT
as:
	eT = 0
	goto at
}
func Fn11162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ch, ge, b, ci, aM, cj, bx, ck, by, cl, bz, cm, bA, gf, gg, bB int32
	var cn, bC, co, bD, cp, aN, gh, gi, gj, bE, gk, gl, cq, cr, bF, bG int32
	var gm, bH, bI, U, V, gn, gp, gq, gr, cs, p, bJ, q, bK, ct, aO int32
	var cu, gs, cv, cw, aq, gt, gu, cx, cy, cz, cA, cB, cC, g, cD, c int32
	var gv, cE, gw, cF, gx, gy, r, W, gz, cG, gA, cH, gB, gC, s, cI int32
	var cJ, cK, gD, gE, cL, gF, gG, gH, bL, cM, cN, J, cO, gI, gJ, cP int32
	var gK, cQ, cR, bM, gL, cS, aP, bN, cT, cU, cV, j, B, gM, gN, cW int32
	var X, gO, bO, cX, bP, cY, bQ, cZ, gP, aQ, bR, bS, c0, gQ, gR, gS int32
	var c1, c2, bT, c3, c4, d, bU, c5, gT, c6, gU, gV, gW, c7, gX, gY int32
	var c8, gZ, c9, da, db, dc, K, dd, de, g0, g1, bV, bW, df, dg, g2 int32
	var aR, aS, ar, bX, bY, l, dh, di, C, L, t, dj, u, v, w, D int32
	var N, g3, aT, g4, dk, dl, dm, O, dn, do, dp, aU, dq, g5, dr, ds int32
	var Y, g6, g7, dt, du, dv, dw, dx, dy, dz, E, dA, dB, g8, as, g9 int32
	var ha, hb, hc, hd, x, dC, dD, he, hf, dE, hg, hh, hi, dF, at, aV int32
	var dG, dH, dI, hj, hk, F, n, dJ, dK, dL, hl, hm, hn, ho, dM, dN int32
	var dO, dP, dQ, hp, dR, hq, dS, hr, hs, P, aW, dT, dU, bZ, ht, dV int32
	var au, hu, i, dW, dX, dY, dZ, d0, d1, d2, d3, hv, d4, hw, d5, hx int32
	var hy, Z, hz, hA, aa, d6, d7, d8, d9, k, ea, eb, ec, hB, hC, ab int32
	var ed, ee, ef, b0, b1, eg, eh, hD, hE, hF, aX, ei, ej, ek, el, hG int32
	var hH, hI, em, en, eo, b2, av, ep, eq, hJ, hK, hL, hM, hN, er, es int32
	var y, et, eu, ev, aY, ew, ex, ey, ez, eA, b3, eB, eC, hO, eD, eE int32
	var b4, aw, G, eF, hP, Q, eG, eH, eI, eJ, eK, ax, hQ, hR, hS, eL int32
	var aZ, a0, eM, eN, eO, eP, eQ, eR, eS, a1, hT, hU, b5, b6, b7, a2 int32
	var eT, b8, hV, hW, hX, hY, hZ, h0, R, ay, eU, ac, ad, f, eV, eW int32
	var b9, h1, eX, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, a3, eY int32
	var id, eZ, ie, e0, ig, ih, h, ca, ii, e1, e2, ij, ik, il, im, in int32
	var io, ip, iq, ir, is, it, a4, iu, a5, cb, e3, e, o, a6, e4, a7 int32
	var e5, a8, e6, iv, iw, ix, iy, iz, iA, iB, cc, iC, iD, e7, e8, e9 int32
	var iE, iF, fa, iG, cd, fb, iH, iI, a9, ba, S, ce, fc, fd, fe, ff int32
	var iJ, cf, iK, iL, fg, fh, z, A, cg, fi, fj, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, T, ae, bk, bl, H, af, ag, ah, ai, aj, ak, I int32
	var al, am, an, ao, ap, fk, fl, fm, az, fn, fo, fp, fq, fr, fs, ft int32
	var fu, fv, fw, bm, fx, fy, bn, fz, fA, bo, fB, fC, fD, fE, fF, aA int32
	var aB, aC, aD, aE, aF, bp, aG, aH, aI, aJ, fG, fH, fI, fJ, fK, fL int32
	var fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, bq, f0 int32
	var f1, br, f2, f3, bs, f4, f5, aK, bt, iM, iN, iO, bu, f6, f7, bv int32
	var f8, f9, bw, ga, gb, gc, aL int32
	var iP, iQ, gd int64
	_, _, _, _, _, _, _, _, _ = gj, gt, gW, g6, hk, hI, hL, h0, iO
	ch = 0
	ge = m.G0
	b = ge - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	ci = m.G1
	iP = *(*int64)(unsafe.Add(a, uint32(ci)+uint32(_consts[438])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(ci)+uint32(_consts[439])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iQ
	if l3 == ch {
		goto W
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aM < 0 {
		goto j
	}
	if aM == 0 {
		goto W
	}
	cj = l1 + l2<<2
	switch l2 {
	case 0:
		goto aP
	case 1:
		goto X
	case 2:
		goto Y
	case 3:
		goto aQ
	default:
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN + 18698
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aN + 27538
	gh = m.G15
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_Format(m, gi, aN+124398, b+64)
	a = m.M
k:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bv == 0 {
		goto q
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < f8 {
		goto q
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = f9
	if f9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
q:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bw == 0 {
		goto r
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ga {
		goto r
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gb
	if gb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
r:
	gc = m.G1
	Fn11015(m, gc+18655, 247, gc+2158)
	a = m.M
	aL = 0
l:
	m.G0 = b + 176
	return aL
j:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bu == 0 {
		goto k
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < f6 {
		goto k
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = f7
	if f7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	goto k
g:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 3
	bt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bt + 18698
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bt + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bt + 27538
	iM = m.G15
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	iO = m.Env.PyErr_Format(m, iN, bt+124398, b+96)
	a = m.M
	goto j
aS:
	aK = V + 2
	goto g
aT:
	aK = V + 3
	goto g
aU:
	aK = l2 + bG
	goto g
m:
	p = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	q = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bK
	ct = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[440])))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[441])))
	if cu < 1 {
		goto Z
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	if gs != 12 {
		goto Z
	}
	cv = m.G1
	cw = cu + -1
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[441]))) = cw
	aq = *(*int32)(unsafe.Add(a, uint32(cv+1054420+cw<<2)+1432))
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aq))) = 0
	gt = m.Env.PyObject_Init(m, aq, aO)
	a = m.M
	m.Env.PyObject_GC_Track(m, aq)
	a = m.M
	g = aq
aV:
	cD = 0
	c = m.Env.PyList_New(m, cD)
	a = m.M
	if c != 0 {
		goto aW
	}
	bb = cD
	bc = 0
	bd = g
	be = 253
s:
	bf = bb
	bg = bc
	bh = 0
	bi = bd
	bj = be
t:
	T = 0
	fm = T
	az = bf
	fn = bg
	fo = bh
	fp = T
	fq = T
	fr = bi
	fs = bj
	ft = T
	fu = T
	fv = T
	fw = T
aX:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bm == 0 {
		goto u
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fx {
		goto u
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fy
	if fy != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
u:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bn == 0 {
		goto v
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fz {
		goto v
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fA
	if fA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
v:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bo == 0 {
		goto w
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fB {
		goto w
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fC
	if fC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
w:
	if az == 0 {
		goto x
	}
	fD = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fD {
		goto x
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fE
	if fE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
x:
	fF = m.G1
	Fn11015(m, fF+18655, fs, fF+2158)
	a = m.M
	aA = fm
	aB = 0
	aC = fn
	aD = fo
	aE = fp
	aF = fq
	bp = fr
	aG = ft
	aH = fu
	aI = fv
	aJ = fw
aY:
	if aC == 0 {
		goto y
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fG {
		goto y
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fH
	if fH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
y:
	if aD == 0 {
		goto z
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fI {
		goto z
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fJ
	if fJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
z:
	if aA == 0 {
		goto A
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fK {
		goto A
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fL
	if fL != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
A:
	if aG == 0 {
		goto B
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fM {
		goto B
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fN
	if fN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
B:
	if aH == 0 {
		goto C
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fO {
		goto C
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fP
	if fP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
C:
	if aI == 0 {
		goto D
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fQ {
		goto D
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fR
	if fR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
D:
	if aJ == 0 {
		goto E
	}
	fS = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fS {
		goto E
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fT
	if fT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
E:
	if aF == 0 {
		goto F
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fU {
		goto F
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fV
	if fV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
F:
	if aE == 0 {
		goto G
	}
	fW = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fW {
		goto G
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fX
	if fX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
G:
	fY = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fY {
		goto aa
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fZ
	if fZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aa:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bq == 0 {
		goto H
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < f0 {
		goto H
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = f1
	if f1 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
H:
	br = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if br == 0 {
		goto I
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < f2 {
		goto I
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = f3
	if f3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
I:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bs == 0 {
		aL = aB
		goto l
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < f4 {
		aL = aB
		goto l
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = f5
	if f5 != 0 {
		aL = aB
		goto l
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	aL = aB
	goto l
ab:
	cq = 3
	cr = l2 & cq
	if cr == cq {
		bI = l2
		goto aZ
	}
	bF = b + 144 + l2<<2
	bG = 0
a0:
	gm = *(*int32)(unsafe.Add(a, uint32(bF)))
	if gm == 0 {
		goto aU
	}
	bH = bG + 1
	if cr^bH != 3 {
		bF = bF + 4
		bG = bH
		goto a0
	}
	bI = l2 + bH
aZ:
	if uint32(l2) < 3 {
		goto m
	}
	U = b + 144 + bI<<2
	V = bI
a1:
	gn = *(*int32)(unsafe.Add(a, uint32(U)))
	if gn == 0 {
		aK = V
		goto g
	}
	gp = *(*int32)(unsafe.Add(a, uint32(U+4)))
	if gp != 0 {
		goto a2
	}
	aK = V + 1
	goto g
aP:
	bE = 0
	gk = m.G1
	gl = Fn11120(m, l3, cj, b+128, bE, b+144, l2, aM, gk+18698, bE)
	a = m.M
	if gl < bE {
		goto j
	}
	goto ab
W:
	if l2 != 3 {
		goto aR
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	cn = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cn {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cn + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	co = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < co {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = co + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cp {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cp + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bD
	goto m
X:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	cm = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cm {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cm + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bz
	bA = 0
	gf = m.G1
	gg = Fn11120(m, l3, cj, b+128, bA, b+144, l2, aM, gf+18698, bA)
	a = m.M
	if gg < bA {
		goto j
	}
	if 2 < uint32(l2) {
		goto m
	}
	goto ab
Y:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cl {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cl + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = by
	goto X
aQ:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ck {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = ck + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bx
	goto Y
a2:
	gq = *(*int32)(unsafe.Add(a, uint32(U+8)))
	if gq == 0 {
		goto aS
	}
	gr = *(*int32)(unsafe.Add(a, uint32(U+12)))
	if gr == 0 {
		goto aT
	}
	cs = V + 4
	if cs != 3 {
		U = U + 16
		V = cs
		goto a1
	}
	goto m
c:
	fk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fk {
		goto ac
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fl
	if fl != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ac:
	fm = af
	az = ag
	fn = ah
	fo = ai
	fp = aj
	fq = ak
	fr = g
	fs = al
	ft = am
	fu = an
	fv = ao
	fw = ap
	goto aX
n:
	H = 0
	af = H
	ag = bk
	ah = bl
	ai = H
	aj = H
	ak = H
	I = c
	al = 253
	am = H
	an = H
	ao = H
	ap = H
	goto c
d:
	bk = ae
	bl = 0
	goto n
Z:
	gu = *(*int32)(unsafe.Add(a, uint32(aO)+152))
	cx = m.T0[gu].(func(*base.Module, int32, int32) int32)(m, aO, 0)
	a = m.M
	if cx != 0 {
		g = cx
		goto aV
	}
	cy = 247
	cz = 0
	cA = m.G5
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	if !(cB <= 1073741823) {
		bb = cz
		bc = 0
		bd = cA
		be = cy
		goto s
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = cB + 1
	bb = cz
	bc = 0
	bd = cC
	be = cy
	goto s
aW:
	gv = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[442])))
	gw = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(gw)+72))
	if cF == 0 {
		goto a9
	}
	gx = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, bJ, cE)
	a = m.M
	r = gx
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = r
	W = 0
	if r == W {
		ae = W
		goto d
	}
	gz = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[443])))
	gA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(gA)+72))
	if cH == 0 {
		goto bb
	}
	gB = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, r, cG)
	a = m.M
	s = gB
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = s
	if s == 0 {
		ae = W
		goto d
	}
	cI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cI {
		goto ad
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cJ
	if cJ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ad:
	cK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	gD = m.G16
	gE = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[444])))
	if cK == gD {
		goto bd
	}
	gF = m.G35
	if cK != gF {
		goto be
	}
bd:
	gG = Fn11147(m, s, cL)
	a = m.M
	bL = gG
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bL
	if bL == 0 {
		ae = W
		goto d
	}
	cM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cM {
		goto ae
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cN
	if cN != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ae:
	J = *(*int32)(unsafe.Add(a, uint32(b)+172))
	cO = *(*int32)(unsafe.Add(a, uint32(J)+4))
	gI = m.G14
	if cO == gI {
		goto bg
	}
	gJ = m.G13
	if cO != gJ {
		goto bh
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = J
	cP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cP {
		cQ = J
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cP + 1
	gK = *(*int32)(unsafe.Add(a, uint32(b)+172))
	cQ = gK
bi:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cR
	aP = cQ
	bN = cR
bj:
	cT = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cT {
		goto af
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = cU
	if cU != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
af:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cV
	j = cV
bk:
	B = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bN != 0 {
		goto bl
	}
	gM = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gN = m.G14
	cW = *(*int32)(unsafe.Add(a, uint32(B)+8))
	X = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if gM != gN {
		goto bm
	}
	if cW <= X {
		goto o
	}
	gO = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(gO+X<<2)))
	cX = *(*int32)(unsafe.Add(a, uint32(bO)))
	if cX < 1073741824 {
		bQ = bO
		cZ = cX
		goto ag
	}
	aQ = bO
	bR = X
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bR + 1
	f = aQ
bn:
	if j == 0 {
		goto J
	}
	eV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eV {
		goto J
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eW
	if eW != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h1 = m.G27
	if b9 != h1 {
		goto bo
	}
	eX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eX {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eX + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f
bq:
	id = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[445])))
	ie = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(ie)+72))
	if e0 == 0 {
		goto br
	}
	ig = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, q, eZ)
	a = m.M
	h = ig
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = h
	if h != 0 {
		goto bt
	}
	z = f
	A = 0
e:
	cg = 0
	fi = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fi {
		bk = A
		bl = cg
		goto n
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fj
	if fj != 0 {
		bk = A
		bl = cg
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	bk = A
	bl = cg
	goto n
a9:
	gy = m.Env.PyObject_GetAttr(m, bJ, cE)
	a = m.M
	r = gy
	goto ba
bb:
	gC = m.Env.PyObject_GetAttr(m, r, cG)
	a = m.M
	s = gC
	goto bc
be:
	gH = m.Env.PyObject_GetItem(m, s, cL)
	a = m.M
	bL = gH
	goto bf
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = -1
	bM = m.Env.PyObject_GetIter(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bM
	if bM == 0 {
		ae = W
		goto d
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(gL)+112))
	if cS == 0 {
		ae = W
		goto d
	}
	aP = J
	bN = cS
	goto bj
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	j = f
	goto bk
bu:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c5
	gT = m.G5
	if p != gT {
		goto bv
	}
	c6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c6 + 20011
	gU = m.G4
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = m.Env.PyErr_Format(m, gV, c6+124562, b)
	a = m.M
	bf = c5
	bg = c
	bh = d
	bi = g
	bj = 255
	goto t
bw:
	bU = 0
	if j == bU {
		ae = bU
		goto d
	}
	z = j
	A = bU
	goto e
o:
	c1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c1 {
		goto aj
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c2
	if c2 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aj:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bT
	if j == bT {
		goto K
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c3 {
		goto K
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c4
	if c4 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto bu
	}
	bb = bT
	bc = c
	bd = g
	be = 254
	goto s
bl:
	bS = m.T0[bN].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bS
	if bS != 0 {
		f = bS
		goto bn
	}
	c0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c0 == 0 {
		goto o
	}
	gQ = m.G25
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = Fn11039(m, c0, gR)
	a = m.M
	if gS == 0 {
		goto bw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
ag:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cZ + 1
	gP = *(*int32)(unsafe.Add(a, uint32(b)+164))
	aQ = bQ
	bR = gP
	goto ah
bm:
	if cW <= X {
		goto o
	}
	bP = *(*int32)(unsafe.Add(a, uint32(B+X<<2+16)))
	cY = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < cY {
		aQ = bP
		bR = X
		goto ah
	}
	bQ = bP
	cZ = cY
	goto ag
bv:
	c7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gX = m.G16
	gY = m.G1
	if c7 == gX {
		goto bx
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[446])))
	gZ = m.G35
	if c7 != gZ {
		goto by
	}
bx:
	c9 = m.Env.PyDict_Size(m, p)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < da {
		ar = p
		bX = c9
		bY = 1
		goto ak
	}
	db = 1
	*(*int32)(unsafe.Add(a, uint32(p))) = da + db
	ar = p
	bX = c9
	bY = db
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ar
	if ar != 0 {
		l = ar
		dh = bX
		di = bY
		goto al
	}
	bf = 0
	bg = c
	bh = d
	bi = g
	bj = 255
	goto t
al:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = C
	L = C
	t = C
	dj = C
	u = C
	v = C
	w = C
	D = C
bz:
	N = dj
bA:
	g3 = Fn11146(m, l, dh, b+164, b+168, b+160, di)
	a = m.M
	switch g3 + 1 {
	case 0:
		af = N
		ag = 0
		ah = c
		ai = d
		aj = L
		ak = t
		I = l
		al = 255
		am = D
		an = w
		ao = v
		ap = u
		goto c
	case 1:
		goto bB
	default:
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g4
	if aT == 0 {
		goto L
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dk {
		goto L
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dl
	if dl != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
L:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dm
	O = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if N == dm {
		goto M
	}
	dn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dn {
		goto M
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = do
	if do != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	dp = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[447])))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[448])))
	if dq < 1 {
		goto am
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	if g5 != 20 {
		goto am
	}
	dr = m.G1
	ds = dq + -1
	*(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[448]))) = ds
	Y = *(*int32)(unsafe.Add(a, uint32(dr+1054420+ds<<2)+1468))
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = 0
	gd = 0
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = gd
	*(*int64)(unsafe.Add(a, uint32(Y))) = gd
	g6 = m.Env.PyObject_Init(m, Y, aU)
	a = m.M
	m.Env.PyObject_GC_Track(m, Y)
	a = m.M
	E = Y
bC:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = g
	dA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dA {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dA + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = c
	dB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dB {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dB + 1
bE:
	g8 = m.G2
	as = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[449])))
	ha = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[450])))
	hb = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[451])))
	hc = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[452])))
	hd = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[453])))
	x = Fn11135(m, g9, g8+6043, ha, E, hb, hc, hd)
	a = m.M
	if x == 0 {
		at = E
		goto N
	}
	dC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dC {
		goto an
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dD
	if dD != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = x
	he = int32(*(*uint8)(unsafe.Add(a, uint32(x)+60)))
	hf = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+60)) = uint8(hf)
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dE
	if he == dE {
		goto bF
	}
	hg = m.G1
	hh = m.G9
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	m.Env.PyErr_SetString(m, hi, hg+54673)
	a = m.M
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dF
	ac = dF
	ad = 256
h:
	af = O
	ag = ac
	ah = c
	ai = d
	aj = L
	ak = t
	I = l
	al = ad
	am = D
	an = w
	ao = v
	ap = u
	goto c
ao:
	l = K
	dh = 0
	di = dc
	goto al
by:
	if c8 == 0 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = p
	dc = 0
	K = m.Env.PyObject_VectorcallMethod(m, c8, b+128, int32(-2147483647), dc)
	a = m.M
	if K != 0 {
		goto bH
	}
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dd
	bf = dd
	bg = c
	bh = d
	bi = g
	bj = 255
	goto t
p:
	ar = aR
	bX = aS
	bY = 0
	goto ak
bG:
	g2 = m.Env.PyObject_GetIter(m, p)
	a = m.M
	aR = g2
	aS = 0
	goto p
bH:
	de = *(*int32)(unsafe.Add(a, uint32(K)+4))
	g0 = m.G13
	if de == g0 {
		goto ao
	}
	g1 = m.G14
	if de == g1 {
		goto ao
	}
	bV = m.Env.PyObject_GetIter(m, K)
	a = m.M
	bW = 0
	df = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < df {
		aR = bV
		aS = bW
		goto p
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dg
	if dg != 0 {
		aR = bV
		aS = bW
		goto p
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	aR = bV
	aS = bW
	goto p
i:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eU
	ac = eU
	ad = ay
	goto h
b:
	af = O
	ag = R
	ah = c
	ai = d
	aj = L
	ak = t
	I = l
	al = 260
	am = i
	an = w
	ao = v
	ap = u
	goto c
ap:
	af = O
	ag = eK
	ah = c
	ai = d
	aj = Q
	ak = G
	I = l
	al = 263
	am = i
	an = ab
	ao = y
	ap = aY
	goto c
aq:
	hW = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hW
	hX = m.G1
	hY = m.G15
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = m.Env.PyErr_Format(m, hZ, hX+65605, b+16)
	a = m.M
	ay = aW
	goto i
bI:
	af = O
	ag = b8
	ah = c
	ai = d
	aj = b7
	ak = a2
	I = l
	al = 264
	am = i
	an = ab
	ao = y
	ap = aY
	goto c
bJ:
	hp = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[454])))
	hq = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(hq)+72))
	if dS == 0 {
		goto bK
	}
	hr = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, q, dR)
	a = m.M
	P = hr
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = P
	aW = 259
	if P == 0 {
		ac = F
		ad = aW
		goto h
	}
	dT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(dU)+56))
	if bZ == 0 {
		goto aq
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	if ht == 0 {
		goto aq
	}
	dV = m.G5
	au = m.Env.PySlice_New(m, P, dV, dV)
	a = m.M
	if au == 0 {
		ay = aW
		goto i
	}
	hu = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	i = m.T0[hu].(func(*base.Module, int32, int32) int32)(m, dT, au)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dW {
		goto ar
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dX
	if dX != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = i
	if i == 0 {
		ac = F
		ad = aW
		goto h
	}
	dY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dY {
		goto as
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dZ
	if dZ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
as:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d0
	if D == d0 {
		goto O
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d1 {
		goto O
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d2
	if d2 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = i
	d3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d3 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = d3 + 1
bM:
	hv = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[445])))
	hw = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(hw)+72))
	if d5 == 0 {
		goto bN
	}
	hx = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, q, d4)
	a = m.M
	Z = hx
bO:
	if Z == 0 {
		R = F
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Z
	hz = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[455])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	aa = m.Env.PyObject_VectorcallMethod(m, hA, b+128, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aa
	d6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d6 {
		goto at
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d7
	if d7 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	d8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < d8 {
		goto au
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = d9
	if d9 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
au:
	if aa == 0 {
		R = F
		goto b
	}
	k = m.Env.PyObject_GetIter(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = k
	if k == 0 {
		R = F
		goto b
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ea {
		goto av
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eb
	if eb != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
av:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ec
	hB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+112))
	ab = m.T0[hC].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if ab == ec {
		goto bP
	}
	ed = m.Env.PySequence_List(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ed
	if ed != 0 {
		goto bQ
	}
	R = ab
	goto b
bF:
	hj = m.G5
	hk = Fn11033(m, x, hj, b+128)
	a = m.M
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+60)) = uint8(F)
	n = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = n
	dJ = 256
	if n == F {
		ac = F
		ad = dJ
		goto h
	}
	dK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dK {
		goto aw
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dL
	if dL != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	hl = m.G18
	if n == hl {
		goto ax
	}
	hm = m.G17
	if n == hm {
		goto ax
	}
	hn = m.G5
	if n != hn {
		goto bR
	}
ax:
	ho = m.G18
	dN = base.B2i32(n == ho)
bS:
	dO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dO {
		goto ay
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dP
	if dP != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ay:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dQ
	if dN == dQ {
		N = O
		goto bA
	}
	goto bJ
N:
	aV = 256
	dG = m.G1
	Fn11015(m, dG+33030, aV, dG+2158)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dH {
		ay = aV
		goto i
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dI
	if dI != 0 {
		ay = aV
		goto i
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	ay = aV
	goto i
bB:
	dx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dx {
		goto az
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dy
	if dy != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
az:
	dz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dz {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dz + 1
bT:
	aA = N
	aB = d
	aC = c
	aD = d
	aE = L
	aF = t
	bp = g
	aG = D
	aH = w
	aI = v
	aJ = u
	goto aY
am:
	g7 = *(*int32)(unsafe.Add(a, uint32(aU)+152))
	dt = m.T0[g7].(func(*base.Module, int32, int32) int32)(m, aU, 0)
	a = m.M
	if dt != 0 {
		E = dt
		goto bC
	}
	du = m.G5
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < dv {
		at = du
		goto N
	}
	dw = m.G5
	*(*int32)(unsafe.Add(a, uint32(dw))) = dv + 1
	at = dw
	goto N
bR:
	dM = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= dM {
		dN = dM
		goto bS
	}
	ac = 0
	ad = dJ
	goto h
bK:
	hs = m.Env.PyObject_GetAttr(m, q, dR)
	a = m.M
	P = hs
	goto bL
bN:
	hy = m.Env.PyObject_GetAttr(m, q, d4)
	a = m.M
	Z = hy
	goto bO
bQ:
	em = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < em {
		goto aA
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = en
	if en != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aA:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eo
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	av = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	if eo < av {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av + 1
	ep = m.G1
	if av != 0 {
		goto bV
	}
	eq = 124857
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ep + eq
	hJ = m.G9
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hL = m.Env.PyErr_Format(m, hK, ep+52812, b+48)
	a = m.M
	R = ab
	goto b
bP:
	ee = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ee {
		goto aB
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ef
	if ef != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aB:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b0
	b1 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eg = *(*int32)(unsafe.Add(a, uint32(b1)+88))
	if eg == b0 {
		goto f
	}
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	if eh == 0 {
		goto f
	}
	hD = m.G25
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = Fn11039(m, eh, hE)
	a = m.M
	if hF != 0 {
		goto bX
	}
	R = 0
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	el = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = el + 27538
	hG = m.G9
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = m.Env.PyErr_Format(m, hH, el+52812, b+32)
	a = m.M
	R = b0
	goto b
bX:
	aX = *(*int32)(unsafe.Add(a, uint32(b1)+88))
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b1)+88)) = ei
	if aX == ei {
		goto f
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ej {
		goto f
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ek
	if ek != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	goto f
bU:
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = av + -1
	hM = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	hN = *(*int32)(unsafe.Add(a, uint32(hM+av<<2+-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hN
	if w == 0 {
		goto P
	}
	er = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < er {
		goto P
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = es
	if es != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
P:
	y = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto Q
	}
	et = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < et {
		goto Q
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eu
	if eu != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ev
	aY = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if u == ev {
		goto R
	}
	ew = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ew {
		goto R
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ex
	if ex != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	ey = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ey {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ey + 1
bY:
	if t == 0 {
		goto S
	}
	ez = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ez {
		goto S
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eA
	if eA != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = y
	b3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b3 {
		eC = b3
		goto bZ
	}
	eB = b3 + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = eB
	eC = eB
bZ:
	hO = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 1 <= hO {
		goto b0
	}
	b5 = eC
	b6 = y
	b7 = L
	a2 = d
b1:
	if 1073741823 < b5 {
		goto aC
	}
	eT = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = eT
	if eT != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aC:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b8
	hV = m.Env.PyObject_SetItem(m, a2, aY, O)
	a = m.M
	if b8 <= hV {
		L = b7
		t = a2
		dj = O
		u = aY
		v = y
		w = ab
		D = i
		goto bz
	}
	goto bI
bV:
	eq = 27538
	goto bW
b0:
	eD = 0
	eE = y
	b4 = eD
	aw = L
	G = d
	eF = eD
b2:
	hP = *(*int32)(unsafe.Add(a, uint32(eE)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(hP+b4)))
	eG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eG {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = eG + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Q
	if aw == 0 {
		goto T
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eH {
		goto T
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eI
	if eI != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = G
	eJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eJ {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = eJ + 1
b4:
	eK = 0
	ax = m.Env.PyDict_New(m)
	a = m.M
	if ax == eK {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Q
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = hQ
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[456])))
	eL = 0
	aZ = m.Env.PyObject_VectorcallMethod(m, hS, b+128, int32(-2147483645), eL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if a0 == eL {
		goto U
	}
	eM = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eM {
		goto U
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eN
	if eN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	eO = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eO {
		goto aD
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eP
	if eP != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aD:
	if aZ == 0 {
		goto ap
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eQ {
		goto aE
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eR
	if eR != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	eS = eF + 1
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	hT = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	if eS < hT {
		eE = a1
		b4 = b4 + 4
		aw = Q
		G = aZ
		eF = eS
		goto b2
	}
	hU = *(*int32)(unsafe.Add(a, uint32(a1)))
	b5 = hU
	b6 = a1
	b7 = Q
	a2 = aZ
	goto b1
bo:
	h2 = m.G26
	if b9 != h2 {
		goto b5
	}
	h3 = m.G26
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+44))
	h5 = m.T0[h4].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	a3 = h5
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a3
	eY = 0
	if a3 == eY {
		z = f
		A = eY
		goto e
	}
	goto bq
b5:
	h6 = m.G10
	if b9 == h6 {
		h7 = m.G10
		h8 = *(*int32)(unsafe.Add(a, uint32(h7)+44))
		h9 = m.T0[h8].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		a3 = h9
		goto aF
	}
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[457])))
	ic = m.Env.PyObject_Format(m, f, ib)
	a = m.M
	a3 = ic
	goto aF
br:
	ih = m.Env.PyObject_GetAttr(m, q, eZ)
	a = m.M
	h = ih
	goto bs
bt:
	ca = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ii = m.G27
	if ca != ii {
		goto b6
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if e1 <= 1073741823 {
		goto b7
	}
	e = h
V:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(b)+172))
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if a6 != 0 {
		goto b8
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if e4 < 1073741824 {
		a8 = e
		e6 = e4
		goto aG
	}
	ba = e
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ba
	S = ba
aI:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+172))
	fc = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < fc {
		goto aJ
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = fd
	if fd != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	fe = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fe {
		goto aK
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ff
	if ff != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aK:
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if iJ <= cf {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cf + 1
	iK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(iK+cf<<2))) = S
	goto ai
aL:
	if 1073741823 < cb {
		e = a5
		goto V
	}
	e3 = cb + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = e3
	if e3 != 0 {
		e = a5
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = a5
	goto V
b6:
	ij = m.G26
	if ca != ij {
		goto ca
	}
	ik = m.G26
	il = *(*int32)(unsafe.Add(a, uint32(ik)+44))
	im = m.T0[il].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	a4 = im
aM:
	if a4 != 0 {
		goto cb
	}
	z = f
	A = 0
	goto e
b7:
	e2 = e1 + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = e2
	a5 = h
	cb = e2
	goto aL
ca:
	in = m.G10
	if ca == in {
		io = m.G10
		ip = *(*int32)(unsafe.Add(a, uint32(io)+44))
		iq = m.T0[ip].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		a4 = iq
		goto aM
	}
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[457])))
	it = m.Env.PyObject_Format(m, h, is)
	a = m.M
	a4 = it
	goto aM
cb:
	iu = *(*int32)(unsafe.Add(a, uint32(h)))
	a5 = a4
	cb = iu
	goto aL
cc:
	if a6 <= a7^2147483647 {
		goto cd
	}
	iv = m.G1
	iw = m.G34
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	m.Env.PyErr_SetString(m, ix, iv+13808)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	z = f
	A = e
	goto e
aG:
	*(*int32)(unsafe.Add(a, uint32(a8))) = e6 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a8
	S = a8
	goto aI
b8:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a7 != 0 {
		goto cc
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741824 <= e5 {
		ba = o
		goto aH
	}
	a8 = o
	e6 = e5
	goto aG
cd:
	if o == e {
		goto a
	}
	iy = *(*int32)(unsafe.Add(a, uint32(o)))
	if iy != 1 {
		goto a
	}
	iz = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if iz != -1 {
		goto a
	}
	iA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	iB = m.G27
	if iA != iB {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if cc&3 != 0 {
		goto a
	}
	iC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iD = m.G27
	if iC != iD {
		goto a
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	e8 = 2
	e9 = 7
	if uint32(int32(uint32(cc)>>(uint(e8)%32))&e9) < uint32(int32(uint32(e7)>>(uint(e8)%32))&e9) {
		goto a
	}
	if cc&64 == 0 {
		goto ce
	}
	if e7&64 == 0 {
		goto a
	}
ce:
	iE = m.Env.PyUnicode_Resize(m, b+172, a7+a6)
	a = m.M
	if iE != 0 {
		goto aN
	}
	iF = *(*int32)(unsafe.Add(a, uint32(b)+172))
	fa = 0
	iG = m.Env.PyUnicode_CopyCharacters(m, iF, a6, e, fa, a7)
	a = m.M
	if iG < fa {
		goto aN
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+172))
	fb = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < fb {
		ba = cd
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = fb + 1
	iH = *(*int32)(unsafe.Add(a, uint32(b)+172))
	a9 = iH
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a9
	if a9 == 0 {
		z = f
		A = e
		goto e
	}
	S = a9
	goto aI
a:
	iI = m.Env.PyUnicode_Concat(m, o, e)
	a = m.M
	a9 = iI
	goto cf
b9:
	iL = m.Env.PyList_Append(m, c, S)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fg {
		goto aO
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fh
	if fh != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aO:
	if iL == 0 {
		goto ai
	}
	z = f
	A = 0
	goto e
}
