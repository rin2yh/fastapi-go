//go:build !arm64 && !amd64

package p68

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p67"
	"unsafe"
)

func Fn330(m *base.Module) int32 {
	a := m.M
	var a6, b, ab, d, N, a7, a8, a9, ba, ac, O, bb, bc, bd, be, ad int32
	var P, bf, bg, bh, bi, ae, Q, bj, bk, bl, bm, af, R, bn, bo, bp int32
	var bq, ag, S, br, bs, bt, bu, ah, T, bv, bw, bx, by, ai, E, bz int32
	var bA, bB, bC, bD, aj, U, bE, bF, bG, bH, ak, h, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, al, V, bY, bZ int32
	var b0, b1, am, F, b2, an, b3, b4, b5, ao, c, b6, Y, b7, b8, b9 int32
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp int32
	var cq, cr, cs, ap, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE int32
	var cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, aq, ar, as, cP, cQ, cR int32
	var cS, cT, at, G, cU, cV, cW, cX, cY, au, W, cZ, c0, c1, c2, av int32
	var u, c3, c4, c5, c6, c7, c8, c9, da, db, aw, i, dc, dd, de, df int32
	var dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ax, x, ds, dt int32
	var ay, du, dv, dw, dx, dy, az, A, dz, dA, dB, dC, dD, dE, dF, aA int32
	var B, dG, dH, dI, dJ, dK, dL, dM, aB, k, dN, dO, dP, dQ, dR, dS int32
	var dT, dU, dV, dW, dX, aC, j, dY, dZ, d0, d1, d2, d3, d4, d5, d6 int32
	var d7, d8, d9, ea, eb, ec, aD, H, ed, ee, ef, eg, eh, aE, C, ei int32
	var ej, ek, el, em, en, eo, aF, l, ep, eq, er, es, et, eu, ev, ew int32
	var ex, ey, ez, aG, p, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, aH int32
	var v, eK, eL, eM, eN, eO, eP, eQ, eR, eS, aI, q, eT, eU, eV, eW int32
	var eX, eY, eZ, e0, e1, e2, aJ, n, e3, e4, e5, e6, e7, e8, e9, fa int32
	var fb, fc, fd, aK, r, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, aL int32
	var y, fo, fp, fq, fr, fs, ft, fu, fv, aM, z, fw, fx, fy, fz, fA int32
	var fB, fC, fD, aN, w, fE, fF, fG, fH, fI, fJ, fK, fL, fM, aO, I int32
	var fN, fO, fP, fQ, fR, aP, g, fS, fT, fU, fV, fW, fX, fY, fZ, f0 int32
	var f1, f2, f3, f4, aQ, f5, f6, f7, aR, J, f8, f9, ga, gb, gc, aS int32
	var K, gd, ge, gf, gg, gh, aT, o, gi, gj, gk, gl, gm, gn, gp, gq int32
	var gr, gs, gt, aU, L, gu, gv, gw, gx, gy, aV, D, gz, gA, gB, gC int32
	var gD, gE, aW, s, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, aX, t int32
	var gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, aY, f, gZ, g0, g1, g2 int32
	var g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi int32
	var hj, hk, hl, aZ, e, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw int32
	var hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, a0, a1, a2 int32
	var Z, a3, aa, a4, a5, X int32
	var hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ int64
	var h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig int64
	var ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is, it, iu int64
	a6 = m.G0
	b = a6 - 592
	m.G0 = b
	ab = -1
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		X = ab
		goto b
	}
	N = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = a7
	hK = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = hK
	a8 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[2])))
	a9 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[3])))
	ba = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[4])))
	ac = Fn360(m, b+344, b+352, a8, a9, ba, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[5]))) = ac
	if ac == 0 {
		goto a
	}
	O = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bb
	hL = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hL
	bc = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[2])))
	bd = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[8])))
	be = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[9])))
	ad = Fn360(m, b+336, b+352, bc, bd, be, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[10]))) = ad
	if ad == 0 {
		goto a
	}
	P = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bf
	hM = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hM
	bg = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[2])))
	bh = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[13])))
	bi = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[14])))
	ae = Fn360(m, b+328, b+352, bg, bh, bi, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[15]))) = ae
	if ae == 0 {
		goto a
	}
	Q = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bj
	hN = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hN
	bk = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[2])))
	bl = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[17])))
	bm = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[18])))
	af = Fn360(m, b+320, b+352, bk, bl, bm, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[19]))) = af
	if af == 0 {
		goto a
	}
	R = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bn
	hO = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hO
	bo = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[2])))
	bp = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[17])))
	bq = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[22])))
	ag = Fn360(m, b+312, b+352, bo, bp, bq, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[23]))) = ag
	if ag == 0 {
		goto a
	}
	S = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = br
	hP = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hP
	bs = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[2])))
	bt = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[8])))
	bu = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[26])))
	ah = Fn360(m, b+304, b+352, bs, bt, bu, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[27]))) = ah
	if ah == 0 {
		goto a
	}
	T = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bv
	hQ = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hQ
	bw = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[2])))
	bx = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[30])))
	by = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[31])))
	ai = Fn360(m, b+296, b+352, bw, bx, by, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[32]))) = ai
	if ai == 0 {
		goto a
	}
	E = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bA
	hR = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hR
	bB = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[2])))
	bC = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[8])))
	bD = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[36])))
	aj = Fn360(m, b+288, b+352, bB, bC, bD, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[37]))) = aj
	if aj == 0 {
		goto a
	}
	U = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bE
	hS = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = hS
	bF = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[2])))
	bG = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[40])))
	bH = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[41])))
	ak = Fn360(m, b+280, b+352, bF, bG, bH, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[42]))) = ak
	if ak == 0 {
		goto a
	}
	h = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = bQ
	hT = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = hT
	bR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = bU
	hU = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hU
	bV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[2])))
	bW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[56])))
	bX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[57])))
	al = Fn360(m, b+272, b+352, bV, bW, bX, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[58]))) = al
	if al == 0 {
		goto a
	}
	V = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bY
	hV = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hV
	bZ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[2])))
	b0 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[61])))
	b1 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[62])))
	am = Fn360(m, b+264, b+352, bZ, b0, b1, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[63]))) = am
	if am == 0 {
		goto a
	}
	F = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = b2
	an = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = an
	hW = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hW
	b3 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[2])))
	b4 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[66])))
	b5 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[67])))
	ao = Fn360(m, b+256, b+352, b3, b4, b5, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[68]))) = ao
	if ao == 0 {
		goto a
	}
	c = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = b6
	Y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = Y
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = cs
	ap = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = ap
	ct = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = cO
	aq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = as
	cP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[116])))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[117])))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[2])))
	hX = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hX
	at = Fn360(m, b+248, b+352, cT, cS, cR, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[119]))) = at
	if at == 0 {
		goto a
	}
	G = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = cV
	hY = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hY
	cW = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[2])))
	cX = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[122])))
	cY = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[123])))
	au = Fn360(m, b+240, b+352, cW, cX, cY, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[124]))) = au
	if au == 0 {
		goto a
	}
	W = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = cZ
	hZ = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hZ
	c0 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[2])))
	c1 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[17])))
	c2 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[127])))
	av = Fn360(m, b+232, b+352, c0, c1, c2, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[128]))) = av
	if av == 0 {
		goto a
	}
	u = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = c8
	h0 = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h0
	c9 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[2])))
	da = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[136])))
	db = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[137])))
	aw = Fn360(m, b+224, b+352, c9, da, db, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[138]))) = aw
	if aw == 0 {
		goto a
	}
	i = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = de
	df = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = do
	h1 = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h1
	dp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[2])))
	dq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[148])))
	dr = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[149])))
	ax = Fn360(m, b+216, b+352, dp, dq, dr, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[150]))) = ax
	if ax == 0 {
		goto a
	}
	x = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = dt
	ay = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ay
	du = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = dv
	h2 = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h2
	dw = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[2])))
	dx = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[153])))
	dy = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[154])))
	az = Fn360(m, b+208, b+352, dw, dx, dy, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[155]))) = az
	if az == 0 {
		goto a
	}
	A = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = dC
	h3 = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h3
	dD = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[2])))
	dE = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[158])))
	dF = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[159])))
	aA = Fn360(m, b+200, b+352, dD, dE, dF, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[160]))) = aA
	if aA == 0 {
		goto a
	}
	B = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = dJ
	h4 = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h4
	dK = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[2])))
	dL = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[164])))
	dM = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[165])))
	aB = Fn360(m, b+192, b+352, dK, dL, dM, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[166]))) = aB
	if aB == 0 {
		goto a
	}
	k = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[2])))
	dW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[168])))
	dX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[169])))
	h5 = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h5
	aC = Fn360(m, b+184, b+352, dV, dW, dX, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[171]))) = aC
	if aC == 0 {
		goto a
	}
	j = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = d9
	h6 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h6
	ea = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[2])))
	eb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[176])))
	ec = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[177])))
	aD = Fn360(m, b+176, b+352, ea, eb, ec, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[178]))) = aD
	if aD == 0 {
		goto a
	}
	H = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = ee
	h7 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h7
	ef = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[2])))
	eg = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[180])))
	eh = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[181])))
	aE = Fn360(m, b+168, b+352, ef, eg, eh, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[182]))) = aE
	if aE == 0 {
		goto a
	}
	C = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = el
	h8 = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h8
	em = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[2])))
	en = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[184])))
	eo = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[185])))
	aF = Fn360(m, b+160, b+352, em, en, eo, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[186]))) = aF
	if aF == 0 {
		goto a
	}
	l = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = er
	es = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = es
	et = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[2])))
	ey = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[192])))
	ez = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[193])))
	h9 = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h9
	aG = Fn360(m, b+152, b+352, ex, ey, ez, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[195]))) = aG
	if aG == 0 {
		goto a
	}
	p = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[2])))
	eI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[197])))
	eJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[198])))
	ia = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ia
	aH = Fn360(m, b+144, b+352, eH, eI, eJ, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[200]))) = aH
	if aH == 0 {
		goto a
	}
	v = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = eP
	ib = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ib
	eQ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[2])))
	eR = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[203])))
	eS = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[204])))
	aI = Fn360(m, b+136, b+352, eQ, eR, eS, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[205]))) = aI
	if aI == 0 {
		goto a
	}
	q = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[2])))
	e1 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[208])))
	e2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[209])))
	ic = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[210])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ic
	aJ = Fn360(m, b+128, b+352, e0, e1, e2, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[211]))) = aJ
	if aJ == 0 {
		goto a
	}
	n = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[2])))
	fc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[213])))
	fd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[214])))
	id = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = id
	aK = Fn360(m, b+120, b+352, fb, fc, fd, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[216]))) = aK
	if aK == 0 {
		goto a
	}
	r = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[2])))
	fm = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[218])))
	fn = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[219])))
	ie = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ie
	aL = Fn360(m, b+112, b+352, fl, fm, fn, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[221]))) = aL
	if aL == 0 {
		goto a
	}
	y = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = fs
	ig = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ig
	ft = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[2])))
	fu = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[226])))
	fv = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[227])))
	aM = Fn360(m, b+104, b+352, ft, fu, fv, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[228]))) = aM
	if aM == 0 {
		goto a
	}
	z = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = fA
	ih = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ih
	fB = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[2])))
	fC = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[231])))
	fD = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[232])))
	aN = Fn360(m, b+96, b+352, fB, fC, fD, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[233]))) = aN
	if aN == 0 {
		goto a
	}
	w = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = fJ
	ii = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ii
	fK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[2])))
	fL = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[238])))
	fM = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[239])))
	aO = Fn360(m, b+88, b+352, fK, fL, fM, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[240]))) = aO
	if aO == 0 {
		goto a
	}
	I = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = fO
	ij = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[241])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ij
	fP = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[2])))
	fQ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[242])))
	fR = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[243])))
	aP = Fn360(m, b+80, b+352, fP, fQ, fR, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[244]))) = aP
	if aP == 0 {
		goto a
	}
	g = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = f1
	ik = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ik
	f2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = f4
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = aQ
	il = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = il
	f5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[2])))
	f6 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[249])))
	f7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[250])))
	aR = Fn360(m, b+72, b+352, f5, f6, f7, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[251]))) = aR
	if aR == 0 {
		goto a
	}
	J = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = f9
	im = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = im
	ga = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[2])))
	gb = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[254])))
	gc = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[255])))
	aS = Fn360(m, b+64, b+352, ga, gb, gc, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[256]))) = aS
	if aS == 0 {
		goto a
	}
	K = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = ge
	in = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = in
	gf = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[2])))
	gg = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[258])))
	gh = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[259])))
	aT = Fn360(m, b+56, b+352, gf, gg, gh, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[260]))) = aT
	if aT == 0 {
		goto a
	}
	o = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[2])))
	gs = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[262])))
	gt = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[263])))
	io = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = io
	aU = Fn360(m, b+48, b+352, gr, gs, gt, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[265]))) = aU
	if aU == 0 {
		goto a
	}
	L = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = gv
	ip = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ip
	gw = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[2])))
	gx = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[268])))
	gy = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[269])))
	aV = Fn360(m, b+40, b+352, gw, gx, gy, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[270]))) = aV
	if aV == 0 {
		goto a
	}
	D = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = gB
	iq = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iq
	gC = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[2])))
	gD = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[272])))
	gE = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[273])))
	aW = Fn360(m, b+32, b+352, gC, gD, gE, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[274]))) = aW
	if aW == 0 {
		goto a
	}
	s = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[2])))
	gN = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[282])))
	gO = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[283])))
	ir = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[284])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ir
	aX = Fn360(m, b+24, b+352, gM, gN, gO, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[285]))) = aX
	if aX == 0 {
		goto a
	}
	t = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[2])))
	gX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[282])))
	gY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[286])))
	is = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = is
	aY = Fn360(m, b+16, b+352, gW, gX, gY, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[288]))) = aY
	if aY == 0 {
		goto a
	}
	f = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[298])))
	hk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[282])))
	hl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[2])))
	it = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = it
	aZ = Fn360(m, b+8, b+352, hl, hk, hj, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[300]))) = aZ
	if aZ == 0 {
		goto a
	}
	e = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[309])))
	hI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[310])))
	hJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2])))
	iu = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[311])))
	*(*int64)(unsafe.Add(a, uint32(b))) = iu
	a0 = Fn360(m, b, b+352, hJ, hI, hH, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[312]))) = a0
	if a0 == 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		X = 0
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	Z = 0
	if a2 == Z {
		a5 = Z
		goto c
	}
	X = Z
b:
	m.G0 = b + 592
	return X
c:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	X = a5
	goto b
a:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		X = ab
		goto b
	}
	aa = -1
	a4 = a3 + aa
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	if a4 != 0 {
		X = aa
		goto b
	}
	a5 = aa
	goto c
}
func Fn4017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bG, eH, b, bH, as, bI, aZ, bJ, a0, bK, a1, bL, eI, eJ, a2, bM int32
	var a3, bN, a4, bO, at, eK, eL, eM, eN, eO, bP, bQ, a5, a6, eP, a7 int32
	var a8, K, L, eQ, eR, eS, eT, bR, eU, B, t, r, eV, bS, eW, bT int32
	var eX, eY, C, bU, bV, bW, eZ, e0, e1, a9, e2, e3, e4, e5, bX, bY int32
	var bZ, b0, e6, ba, b1, e7, e8, e9, b2, fa, b3, fb, fc, e, b4, bb int32
	var fd, fe, u, ff, fg, bc, fh, b5, bd, v, fi, fj, fk, fl, fm, au int32
	var b6, b7, fn, ad, be, b8, bf, b9, ca, cb, cc, ae, cd, bg, bh, bi int32
	var fo, fp, bj, ce, fq, fr, af, cf, fs, ft, ag, cg, av, ch, aw, fu int32
	var bk, ax, fv, fw, fx, ci, y, cj, fy, fz, fA, ck, N, cl, cm, bl int32
	var fB, fC, O, cn, co, cp, cq, cr, cs, ct, fD, fE, bm, cu, cv, c int32
	var ay, fF, bn, D, fG, cw, bo, cx, bp, cy, fH, P, Q, R, fI, cz int32
	var fJ, cA, fK, fL, z, cB, l, cC, cD, cE, fM, fN, S, bq, cF, cG int32
	var cH, fO, fP, fQ, fR, fS, fT, fU, fV, cI, cJ, fW, E, cK, d, cL int32
	var cM, cN, fX, az, fY, fZ, f0, cO, f1, f2, cP, f3, f4, cQ, cR, f5 int32
	var cS, cT, f6, cU, f7, cV, f8, cW, f9, ga, gb, gc, gd, ge, gf, gg int32
	var gh, gi, aA, gj, cX, gk, cY, cZ, c0, gl, c1, c2, gm, gn, c3, gp int32
	var c4, c5, gq, gr, c6, gs, gt, gu, c7, c8, gv, c9, gw, da, gx, db int32
	var gy, dc, br, dd, gz, gA, de, gB, df, gC, gD, gE, gF, n, aB, ah int32
	var T, gG, aC, dg, dh, di, gH, gI, f, bs, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, g, gJ, bt, dt, gK, gL, du, gM, dv, gN, bu, gO int32
	var gP, aD, dw, gQ, dx, gR, U, dy, dz, dA, gS, gT, dB, dC, dD, dE int32
	var dF, bv, aE, dG, dH, bw, dI, dJ, dK, F, ai, dL, bx, gU, aj, gV int32
	var ak, dM, dN, gW, by, dO, dP, dQ, dR, dS, dT, dU, gX, gY, gZ, g0 int32
	var g1, dV, V, bz, g2, g3, g4, g5, g6, dW, W, dX, G, bA, g7, dY int32
	var g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, al, X, hk, hl int32
	var am, dZ, d0, an, hm, hn, ao, d1, d2, aF, d3, d4, Y, Z, aG, aa int32
	var d5, d6, ho, hp, hq, hr, hs, ht, ab, d7, d8, h, i, j, k, d9 int32
	var aH, aI, aJ, aK, aL, ea, eb, ec, bB, bC, ed, w, p, q, x, A int32
	var aM, ee, ef, eg, eh, aN, ei, ej, ek, bD, aO, aP, aQ, aR, el, em int32
	var H, I, J, en, eo, s, o, aS, ep, eq, aT, er, es, aU, et, eu int32
	var ap, aV, hu, hv, hw, aW, ev, ew, aX, ex, ey, aY, ez, eA, eB, aq int32
	var ar int32
	var hx, hy, hz, hA, eC, eD int64
	var ac, hB, hC, hD, eE, bE, eF, eG, bF, hE float64
	_, _, _, _ = eM, gh, g1, hw
	bG = 0
	eH = m.G0
	b = eH - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	bH = m.G1
	hx = *(*int64)(unsafe.Add(a, uint32(bH)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(bH)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hy
	if l3 == bG {
		goto M
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < 0 {
		goto m
	}
	if as == 0 {
		goto M
	}
	bI = l1 + l2<<2
	switch l2 {
	case 0:
		goto ay
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto az
	default:
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + 40000
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at + 21592
	eK = m.G15
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = m.Env.PyErr_Format(m, eL, at+102398, b+32)
	a = m.M
n:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aX == 0 {
		goto v
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ex {
		goto v
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ey
	if ey != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
v:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aY == 0 {
		goto w
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ez {
		goto w
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eA
	if eA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
w:
	eB = m.G1
	Fn3936(m, eB+39987, 93, eB+2554)
	a = m.M
	aq = 0
	ar = b
o:
	m.G0 = ar + 176
	return aq
m:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aW == 0 {
		goto n
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ev {
		goto n
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ew
	if ew != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	goto n
f:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
	aV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV + 40000
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aV + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aV + 21592
	hu = m.G15
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = m.Env.PyErr_Format(m, hv, aV+102398, b+64)
	a = m.M
	goto m
aB:
	ap = L + 2
	goto f
aC:
	ap = L + 3
	goto f
aD:
	ap = l2 + a6
	goto f
p:
	eU = *(*int32)(unsafe.Add(a, uint32(b)+128))
	B = *(*int32)(unsafe.Add(a, uint32(b)+124))
	t = *(*int32)(unsafe.Add(a, uint32(b)+120))
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = r
	eV = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[315])))
	eW = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(eW)+72))
	if bT == r {
		goto aE
	}
	eX = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, t, bS)
	a = m.M
	C = eX
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = C
	if C != 0 {
		goto aG
	}
	ec = 94
aH:
	bB = 0
	bC = ec
P:
	ed = 0
	w = bB
	p = ed
	q = b
	x = ed
	A = bC
c:
	aM = *(*int32)(unsafe.Add(a, uint32(q)+168))
	if aM == 0 {
		goto x
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ee {
		goto x
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ef
	if ef != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
x:
	if p == 0 {
		goto y
	}
	eg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eg {
		goto y
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eh
	if eh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	aN = *(*int32)(unsafe.Add(a, uint32(q)+164))
	if aN == 0 {
		goto z
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ei {
		goto z
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ej
	if ej != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
z:
	ek = m.G1
	Fn3936(m, ek+39987, A, ek+2554)
	a = m.M
	bD = 0
	if w == bD {
		H = bD
		I = q
		J = x
		goto A
	}
	aO = bD
	aP = w
	aQ = q
	aR = x
aI:
	el = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < el {
		H = aO
		I = aQ
		J = aR
		goto A
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = em
	if em != 0 {
		H = aO
		I = aQ
		J = aR
		goto A
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	H = aO
	I = aQ
	J = aR
A:
	if J == 0 {
		s = H
		o = I
		goto e
	}
	en = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < en {
		s = H
		o = I
		goto e
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eo
	if eo != 0 {
		s = H
		o = I
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	s = H
	o = I
e:
	aS = *(*int32)(unsafe.Add(a, uint32(o)+120))
	if aS == 0 {
		goto B
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ep {
		goto B
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eq
	if eq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
B:
	aT = *(*int32)(unsafe.Add(a, uint32(o)+124))
	if aT == 0 {
		goto C
	}
	er = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < er {
		goto C
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = es
	if es != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
C:
	aU = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if aU == 0 {
		aq = s
		ar = o
		goto o
	}
	et = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < et {
		aq = s
		ar = o
		goto o
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eu
	if eu != 0 {
		aq = s
		ar = o
		goto o
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	aq = s
	ar = o
	goto o
Q:
	bP = 3
	bQ = l2 & bP
	if bQ == bP {
		a8 = l2
		goto aJ
	}
	a5 = b + 120 + l2<<2
	a6 = 0
aK:
	eP = *(*int32)(unsafe.Add(a, uint32(a5)))
	if eP == 0 {
		goto aD
	}
	a7 = a6 + 1
	if bQ^a7 != 3 {
		a5 = a5 + 4
		a6 = a7
		goto aK
	}
	a8 = l2 + a7
aJ:
	if uint32(l2) < 3 {
		goto p
	}
	K = b + 120 + a8<<2
	L = a8
aL:
	eQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if eQ == 0 {
		ap = L
		goto f
	}
	eR = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if eR != 0 {
		goto aM
	}
	ap = L + 1
	goto f
ay:
	eN = m.G1
	eO = Fn3991(m, l3, bI, b+96, b+120, l2, as, eN+40000)
	a = m.M
	if eO < 0 {
		goto m
	}
	goto Q
M:
	if l2 != 3 {
		goto aA
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bM {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bM + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bN {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bN + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bO {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bO + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a4
	goto p
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bL = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bL {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bL + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1
	eI = m.G1
	eJ = Fn3991(m, l3, bI, b+96, b+120, l2, as, eI+40000)
	a = m.M
	if eJ < 0 {
		goto m
	}
	if 2 < uint32(l2) {
		goto p
	}
	goto Q
O:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bK {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bK + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a0
	goto N
az:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bJ {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bJ + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aZ
	goto O
aM:
	eS = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if eS == 0 {
		goto aB
	}
	eT = *(*int32)(unsafe.Add(a, uint32(K+12)))
	if eT == 0 {
		goto aC
	}
	bR = L + 4
	if bR != 3 {
		K = K + 16
		L = bR
		goto aL
	}
	goto p
aE:
	eY = m.Env.PyObject_GetAttr(m, t, bS)
	a = m.M
	C = eY
	goto aF
aG:
	bU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bU {
		goto R
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bV
	if bV != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
R:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bW
	eZ = m.G5
	if C != eZ {
		goto aT
	}
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[316])))
	a9 = m.Env.PyUnicode_Join(m, e1, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a9
	if a9 != 0 {
		s = a9
		o = b
		goto e
	}
	bB = bW
	bC = 95
	goto P
aT:
	e2 = m.G23
	if B == e2 {
		goto S
	}
	e3 = m.G24
	if B == e3 {
		goto S
	}
	e4 = m.G5
	if B != e4 {
		goto aU
	}
S:
	e5 = m.G23
	b0 = base.B2i32(B == e5)
aV:
	if b0 != 0 {
		goto aW
	}
	e6 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[317])))
	b1 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < b1 {
		s = ba
		o = b
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = b1 + 1
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[317])))
	s = e8
	o = b
	goto e
T:
	ea = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ea {
		w = aI
		p = aJ
		q = b
		x = aK
		A = aL
		goto c
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eb
	if eb != 0 {
		w = aI
		p = aJ
		q = b
		x = aK
		A = aL
		goto c
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	w = aI
	p = aJ
	q = b
	x = aK
	A = aL
	goto c
a:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d9 == 0 {
		w = h
		p = i
		q = b
		x = j
		A = k
		goto c
	}
	aH = d9
	aI = h
	aJ = i
	aK = j
	aL = k
	goto T
aU:
	bX = 0
	bY = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if bX <= bY {
		b0 = bY
		goto aV
	}
	bZ = 0
	h = bZ
	i = bX
	j = bZ
	k = 96
	goto a
aW:
	e9 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[315])))
	fa = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(fa)+72))
	if b3 == 0 {
		goto aX
	}
	fb = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, t, b2)
	a = m.M
	e = fb
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e
	if e != 0 {
		goto aZ
	}
	ec = 98
	goto aH
aX:
	fc = m.Env.PyObject_GetAttr(m, t, b2)
	a = m.M
	e = fc
	goto aY
aZ:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b4
	bb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+87)))
	if fd&1 == b4 {
		c = e
		goto U
	}
	fe = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[318])))
	ff = m.G5
	if u == ff {
		goto V
	}
	if e == u {
		goto d
	}
	fg = m.G22
	if bb != fg {
		goto a0
	}
	ac = *(*float64)(unsafe.Add(a, uint32(e)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 15 < uint32(bc) {
		goto a1
	}
	fh = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if base.F64_lt(ac, base.F64_convert_i32_s(fh*(1-bc&3))) != 0 {
		goto g
	}
d:
	fD = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[319])))
	bm = m.Env.PyNumber_InPlaceMultiply(m, e, fE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bm
	if bm != 0 {
		goto a2
	}
	bB = e
	bC = 104
	goto P
U:
	ay = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fF = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	bn = fF
a3:
	D = *(*int32)(unsafe.Add(a, uint32(bn)))
	if D == 0 {
		goto a4
	}
	fG = m.G5
	if D != fG {
		goto a5
	}
a4:
	cw = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if cw != 0 {
		bn = cw
		goto a3
	}
	bo = 0
	P = bo
	Q = bo
	R = bo
a6:
	fI = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[320])))
	fJ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(fJ)+72))
	if cA == 0 {
		goto a7
	}
	fK = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, t, cz)
	a = m.M
	z = fK
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = z
	cB = 0
	if z == cB {
		V = cB
		goto h
	}
	l = Fn4021(m, z, eU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l
	if l != 0 {
		goto a9
	}
	V = z
h:
	Fn3919(m, V)
	a = m.M
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bz
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn3919(m, g2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bz
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn3919(m, g3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bz
	g4 = m.G15
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = Fn4023(m, ay, g5)
	a = m.M
	if g6 != 0 {
		goto ba
	}
	d7 = 106
bb:
	Fn4001(m, ay, R, P, Q)
	a = m.M
	d8 = 0
	h = c
	i = d8
	j = d8
	k = d7
	goto a
W:
	h = e
	i = ct
	j = 0
	k = 100
	goto a
g:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aw
	fu = m.G1
	bk = 102
	ax = m.Env.PyObject_Repr(m, e)
	a = m.M
	if ax != 0 {
		goto bc
	}
	h = e
	i = 0
	j = aw
	k = bk
	goto a
X:
	if ch == 0 {
		goto d
	}
	goto g
q:
	ch = int32(uint32(av) >> 31)
	goto X
D:
	if ag == 0 {
		goto d
	}
	if ad&2 != 0 {
		goto bd
	}
	cg = ag
be:
	av = cg
	goto q
bf:
	fs = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ft = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ag = fs - ft
	goto D
r:
	cf = 0
	if af < cf {
		ct = cf
		goto W
	}
	ch = af
	goto X
V:
	fq = m.Env.PyObject_RichCompare(m, e, u, int32(0))
	a = m.M
	fr = Fn4016(m, fq)
	a = m.M
	af = fr
	goto r
a0:
	fn = m.G25
	if bb != fn {
		goto V
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	be = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if ad != be {
		goto bg
	}
	ae = int32(uint32(ad) >> 3)
bh:
	if ae == 0 {
		goto d
	}
	if ae == 1 {
		goto bf
	}
	cd = ae<<2 + 8
	bg = ae
	bh = e + cd
	bi = u + cd
bi:
	fo = *(*int32)(unsafe.Add(a, uint32(bh)))
	fp = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = fo - fp
	if uint32(bg) < 2 {
		ag = bj
		goto D
	}
	ce = -4
	if bj == 0 {
		bg = bg + -1
		bh = bh + ce
		bi = bi + ce
		goto bi
	}
	ag = bj
	goto D
a1:
	if uint64(base.I64_reinterpret_f64(ac)<<1) < 18437736874454810624 {
		goto bj
	}
	if base.F64_lt(ac, float64(0)) == 0 {
		goto d
	}
	goto g
bj:
	b5 = bc & 3
	if base.F64_ge(ac, float64(0)) == 0 {
		goto bk
	}
	if 1 < uint32(b5) {
		goto d
	}
	if base.F64_lt(ac, float64(1.073741824e+09)) != 0 {
		goto g
	}
bl:
	bd = 0
	v = m.Env.PyObject_RichCompare(m, e, u, bd)
	a = m.M
	if v == bd {
		ct = bd
		goto W
	}
	fi = m.G23
	if v == fi {
		goto Y
	}
	fj = m.G24
	if v == fj {
		goto Y
	}
	fk = m.G5
	if v != fk {
		goto bm
	}
Y:
	fl = m.G23
	au = base.B2i32(v == fl)
bn:
	b6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b6 {
		af = au
		goto r
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b7
	if b7 != 0 {
		af = au
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	af = au
	goto r
bk:
	if b5 == 0 {
		goto g
	}
	if base.F64_gt(ac, float64(-1.073741824e+09)) != 0 {
		goto d
	}
	goto bl
bm:
	fm = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	au = fm
	goto bn
bg:
	b8 = 3
	bf = ad & b8
	b9 = be & b8
	if !(uint32(bf) <= uint32(b9)) {
		av = -1
		goto q
	}
	if !(uint32(b9) <= uint32(bf)) {
		av = 1
		goto q
	}
	ca = 3
	cb = int32(uint32(ad) >> (uint(ca) % 32))
	cc = (cb - int32(uint32(be)>>(uint(ca)%32))) * (1 - bf)
	if cc != 0 {
		av = cc
		goto q
	}
	ae = cb
	goto bh
bd:
	cg = 0 - ag
	goto be
bc:
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[321])))
	fw = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	fx = m.G11
	if fw == fx {
		y = ax
		goto Z
	}
	ci = Fn4018(m, ax, fv)
	a = m.M
	if ci != 0 {
		y = ci
		goto Z
	}
	h = e
	i = 0
	j = aw
	k = bk
	goto a
Z:
	cj = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fz
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	fA = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(y)+16))
	N = Fn4019(m, b+96, 3, fA+41, ck<<25>>31+int32(uint32(ck)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = N
	if N == 0 {
		h = e
		i = y
		j = aw
		k = bk
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cl {
		goto aa
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cm
	if cm != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aa:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = N
	fB = m.G35
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	O = Fn3935(m, fC, b+136, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = O
	cn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cn {
		goto ab
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = co
	if co != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	if O == 0 {
		h = e
		i = bl
		j = 0
		k = 101
		goto a
	}
	cp = 0
	Fn4020(m, O, cp)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cq {
		goto ac
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cr
	if cr != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ac:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cs
	w = e
	p = cs
	q = b
	x = cp
	A = 101
	goto c
a2:
	cu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cu {
		goto ad
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cv
	if cv != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ad:
	c = bm
	goto U
a5:
	cx = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cx {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cx + 1
bo:
	bp = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cy {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cy + 1
bp:
	fH = m.Env.PyException_GetTraceback(m, D)
	a = m.M
	P = D
	Q = fH
	R = bp
	goto a6
a7:
	fL = m.Env.PyObject_GetAttr(m, t, cz)
	a = m.M
	z = fL
	goto a8
a9:
	cC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cC {
		goto ae
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cD
	if cD != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ae:
	cE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fM = m.G25
	fN = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[324])))
	if cE != fM {
		goto bq
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if bq&1 == 0 {
		goto br
	}
	cF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cF {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cF + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = S
	d = S
bt:
	cL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cL {
		goto af
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cM
	if cM != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	cN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fX = m.G22
	if cN != fX {
		goto bu
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fY = m.G22
	if az != fY {
		goto bv
	}
	hC = *(*float64)(unsafe.Add(a, uint32(c)+8))
	hD = *(*float64)(unsafe.Add(a, uint32(d)+8))
	fZ = m.Env.PyFloat_FromDouble(m, base.F64_mul(hC, hD))
	a = m.M
	n = fZ
b:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = n
	if n == 0 {
		V = d
		goto h
	}
	aC = d
	dg = n
bw:
	dh = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dh {
		goto ag
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = di
	if di != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ag:
	gH = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[325])))
	f = m.Env.PyNumber_Add(m, gI, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f
	if f != 0 {
		goto bx
	}
	V = 0
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = E
	cK = 0
	if E == cK {
		V = cK
		goto h
	}
	d = E
	goto bt
by:
	cI = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if cG != 0 {
		goto bz
	}
	cJ = cI
bA:
	fW = m.Env.PyLong_FromLong(m, cJ+1)
	a = m.M
	E = fW
	goto i
bq:
	fT = m.G22
	if cE != fT {
		goto bB
	}
	hB = *(*float64)(unsafe.Add(a, uint32(l)+8))
	fU = m.Env.PyFloat_FromDouble(m, base.F64_add(hB, float64(1)))
	a = m.M
	E = fU
	goto i
br:
	cG = bq & 2
	cH = int32(uint32(bq) >> 3)
	if cH == 1 {
		goto by
	}
	if cH != 2 {
		goto bC
	}
	hz = int64(*(*uint32)(unsafe.Add(a, uint32(l)+16)))
	hA = int64(*(*uint32)(unsafe.Add(a, uint32(l)+12)))
	eC = hz<<30 | hA
	if cG != 0 {
		goto bD
	}
	eD = eC
bE:
	fO = m.Env.PyLong_FromLongLong(m, eD+1)
	a = m.M
	E = fO
	goto i
bC:
	fP = m.G25
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+48))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = m.T0[fR].(func(*base.Module, int32, int32) int32)(m, l, S)
	a = m.M
	E = fS
	goto i
bD:
	eD = 0 - eC
	goto bE
bB:
	fV = m.Env.PyNumber_Add(m, l, S)
	a = m.M
	E = fV
	goto i
bz:
	cJ = 0 - cI
	goto bA
j:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = T
	gG = *(*int32)(unsafe.Add(a, uint32(b)+172))
	aC = gG
	dg = T
	goto bw
s:
	*(*int32)(unsafe.Add(a, uint32(ah))) = aB + 1
	T = ah
	goto j
bF:
	gF = m.Env.PyFloat_FromDouble(m, base.F64_mul(bE, eF))
	a = m.M
	n = gF
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	V = d
	goto h
bu:
	gi = m.G25
	if cN != gi {
		goto bG
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gj = m.G25
	if aA != gj {
		goto bH
	}
	cX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(cX) {
		goto bI
	}
	gk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cY = gk * (1 - cX&3)
	if cY != 0 {
		goto bJ
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if cZ < 1073741824 {
		aB = cZ
		ah = d
		goto s
	}
	T = d
	goto j
bv:
	f0 = m.G25
	if az != f0 {
		goto bK
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(cO) {
		goto bL
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bE = base.F64_convert_i32_s(f1 * (1 - cO&3))
ah:
	eF = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_ne(eF, float64(0)) != 0 {
		goto bF
	}
	cP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= cP {
		T = d
		goto j
	}
	aB = cP
	ah = d
	goto s
bK:
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(az)+87)))
	if f3&1 == 0 {
		goto E
	}
	f4 = m.G22
	cQ = *(*int32)(unsafe.Add(a, uint32(f4)+48))
	if cQ == 0 {
		goto E
	}
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	if cR == 0 {
		goto E
	}
	f5 = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	n = f5
	goto b
bL:
	eE = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(eE, float64(-1)) != 0 {
		bE = eE
		goto ah
	}
	f2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f2 != 0 {
		goto k
	}
	bE = float64(-1)
	goto ah
E:
	cS = *(*int32)(unsafe.Add(a, uint32(az)+48))
	if cS == 0 {
		goto t
	}
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+8))
	if cT == 0 {
		goto t
	}
	f6 = m.G42
	cU = m.T0[cT].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if f6 != cU {
		n = cU
		goto b
	}
	f7 = m.G42
	cV = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < cV {
		goto t
	}
	f8 = m.G42
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = cW
	if cW != 0 {
		goto t
	}
	f9 = m.G42
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 42
	ga = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+12))
	gc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gd
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gb
	ge = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 96
	gf = m.G15
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_Format(m, gg, ge+102789, b+16)
	a = m.M
	goto k
ai:
	gE = m.G1
	Fn4022(m, d, c, gE+102314)
	a = m.M
	goto k
bG:
	gD = m.Env.PyNumber_Multiply(m, d, c)
	a = m.M
	n = gD
	goto b
F:
	c7 = *(*int32)(unsafe.Add(a, uint32(aA)+48))
	if c7 == 0 {
		goto u
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	if c8 == 0 {
		goto u
	}
	gv = m.G42
	c9 = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if gv != c9 {
		n = c9
		goto b
	}
	gw = m.G42
	da = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < da {
		goto u
	}
	gx = m.G42
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(gx))) = db
	if db != 0 {
		goto u
	}
	gy = m.G42
	m.Env.X_Py_Dealloc(m, gy)
	a = m.M
u:
	dc = *(*int32)(unsafe.Add(a, uint32(aA)+52))
	if dc == 0 {
		goto ai
	}
	br = *(*int32)(unsafe.Add(a, uint32(dc)+8))
	if br == 0 {
		goto ai
	}
	dd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(dd) {
		goto bM
	}
	gz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gA = m.T0[br].(func(*base.Module, int32, int32) int32)(m, c, gz*(1-dd&3))
	a = m.M
	n = gA
	goto b
bH:
	gr = m.G22
	if aA != gr {
		goto F
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(c6) {
		goto bN
	}
	gs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bF = base.F64_convert_i32_s(gs * (1 - c6&3))
aj:
	hE = *(*float64)(unsafe.Add(a, uint32(c)+8))
	gu = m.Env.PyFloat_FromDouble(m, base.F64_mul(bF, hE))
	a = m.M
	n = gu
	goto b
ak:
	gp = m.G25
	c4 = *(*int32)(unsafe.Add(a, uint32(gp)+48))
	if c4 == 0 {
		goto F
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	if c5 == 0 {
		goto F
	}
	gq = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	n = gq
	goto b
bI:
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if gn&1 == 0 {
		goto ak
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= c3 {
		T = c
		goto j
	}
	aB = c3
	ah = c
	goto s
bJ:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(c0) {
		goto ak
	}
	gl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c1 = gl * (1 - c0&3)
	if c1 != 0 {
		goto bO
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= c2 {
		T = c
		goto j
	}
	aB = c2
	ah = c
	goto s
bO:
	gm = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(c1)*base.I64_extend_i32_s(cY))
	a = m.M
	n = gm
	goto b
bN:
	eG = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(eG, float64(-1)) != 0 {
		bF = eG
		goto aj
	}
	gt = m.Env.PyErr_Occurred(m)
	a = m.M
	if gt != 0 {
		goto k
	}
	bF = float64(-1)
	goto aj
bM:
	de = m.Env.PyLong_AsSsize_t(m, d)
	a = m.M
	if de != -1 {
		df = de
		goto bP
	}
	gB = m.Env.PyErr_Occurred(m)
	a = m.M
	if gB != 0 {
		goto k
	}
	df = -1
bP:
	gC = m.T0[br].(func(*base.Module, int32, int32) int32)(m, c, df)
	a = m.M
	n = gC
	goto b
bx:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+164))
	dj = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dj {
		goto al
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = dk
	if dk != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
al:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dl
	if R == dl {
		goto G
	}
	dm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dm {
		goto G
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dn
	if dn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
G:
	if P == 0 {
		goto H
	}
	do = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < do {
		goto H
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dp
	if dp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
H:
	if Q == 0 {
		goto I
	}
	dq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dq {
		goto I
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dr
	if dr != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f
	ds = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ds {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ds + 1
bQ:
	g = m.Env.PyList_New(m, int32(1))
	a = m.M
	if g == 0 {
		h = c
		i = 0
		j = f
		k = 111
		goto a
	}
	gJ = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[317])))
	dt = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dt {
		du = bt
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = dt + 1
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[317])))
	du = gL
bR:
	gM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(gM))) = du
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = g
	dv = 0
	gN = m.Env.PyList_Extend(m, g, B)
	a = m.M
	if !(dv <= gN) {
		aH = g
		aI = c
		aJ = dv
		aK = f
		aL = 111
		goto T
	}
	bu = *(*int32)(unsafe.Add(a, uint32(g)+8))
	gO = *(*int32)(unsafe.Add(a, uint32(g)+16))
	gP = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[317])))
	if gO <= bu {
		goto bS
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dw {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dw + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bu + 1
	gQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(gQ+bu<<2))) = aD
bU:
	U = m.Env.PyList_AsTuple(m, g)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dy {
		goto am
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dz
	if dz != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = U
	dA = 111
	if U != 0 {
		goto bV
	}
	w = c
	p = 0
	q = b
	x = f
	A = dA
	goto c
bS:
	dx = 0
	gR = m.Env.PyList_Append(m, g, aD)
	a = m.M
	if dx <= gR {
		goto bU
	}
	h = c
	i = dx
	j = f
	k = 111
	goto a
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	dB = m.Env.PyObject_VectorcallMethod(m, gT, b+96, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dC {
		goto an
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dD
	if dD != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	dE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dE {
		goto ao
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dF
	if dF != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ao:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bv
	if dB == bv {
		w = c
		p = bv
		q = b
		x = f
		A = dA
		goto c
	}
	aE = 111
	dG = 0
	dH = m.Env.PyObject_Size(m, c)
	a = m.M
	switch dH + 1 {
	case 0:
		h = c
		i = dG
		j = f
		k = aE
		goto a
	case 1:
		goto bW
	default:
	}
	bw = m.Env.PyLong_FromSsize_t(m, 0-dH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bw
	if bw != 0 {
		F = bw
		goto J
	}
	h = c
	i = 0
	j = f
	k = aE
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = F
	ai = *(*int32)(unsafe.Add(a, uint32(b)+168))
	dL = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(dL)+56))
	if bx == 0 {
		goto ap
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if gU == 0 {
		goto ap
	}
	aj = m.Env.PyLong_FromSsize_t(m, int32(1))
	a = m.M
	if aj == 0 {
		goto K
	}
	gV = m.G5
	ak = m.Env.PySlice_New(m, aj, F, gV)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dM {
		goto aq
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dN
	if dN != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aq:
	if ak == 0 {
		goto K
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	by = m.T0[gW].(func(*base.Module, int32, int32) int32)(m, ai, ak)
	a = m.M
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
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = by
	if by == 0 {
		h = c
		i = dG
		j = f
		k = aE
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dQ {
		goto as
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dR
	if dR != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	dS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dS {
		goto at
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dT
	if dT != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
at:
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dU
	aO = by
	aP = c
	aQ = b
	aR = f
	goto aI
bW:
	dI = m.G5
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < dJ {
		F = dI
		goto J
	}
	dK = m.G5
	*(*int32)(unsafe.Add(a, uint32(dK))) = dJ + 1
	F = dK
	goto J
K:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dV
	h = c
	i = dV
	j = f
	k = aE
	goto a
ap:
	gX = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = gX
	gY = m.G1
	gZ = m.G15
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_Format(m, g0, gY+60018, b)
	a = m.M
	goto K
ba:
	dW = m.G1
	Fn3936(m, dW+39987, 106, dW+2554)
	a = m.M
	Fn4000(m, ay, b+172, b+164, b+168)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+164))
	dX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dX {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = dX + 1
bX:
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(G)+4))
	g7 = m.G11
	if bA != g7 {
		goto bY
	}
	dY = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dY {
		X = G
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dY + 1
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = g8
L:
	if al != 0 {
		X = al
		goto au
	}
	Y = 0
	Z = 109
l:
	aG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aa
	Fn3919(m, Y)
	a = m.M
	Fn4002(m, aG, b+148, b+144, b+140)
	a = m.M
	Fn4000(m, aG, b+160, b+156, b+152)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d5 {
		goto av
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d6
	if d6 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
av:
	ho = *(*int32)(unsafe.Add(a, uint32(b)+148))
	hp = *(*int32)(unsafe.Add(a, uint32(b)+144))
	hq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn4001(m, aG, ho, hp, hq)
	a = m.M
	hr = *(*int32)(unsafe.Add(a, uint32(b)+160))
	hs = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ht = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn4003(m, aG, hr, hs, ht)
	a = m.M
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ab
	d7 = Z
	goto bb
au:
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[327])))
	am = m.Env.PyUnicode_Concat(m, hl, X)
	a = m.M
	if am != 0 {
		goto bZ
	}
	Y = X
	Z = 109
	goto l
bY:
	g9 = m.G25
	if bA == g9 {
		ha = m.G25
		hb = *(*int32)(unsafe.Add(a, uint32(ha)+44))
		hc = m.T0[hb].(func(*base.Module, int32) int32)(m, G)
		a = m.M
		al = hc
		goto L
	}
	hd = m.G22
	if bA == hd {
		he = m.G22
		hf = *(*int32)(unsafe.Add(a, uint32(he)+44))
		hg = m.T0[hf].(func(*base.Module, int32) int32)(m, G)
		a = m.M
		al = hg
		goto L
	}
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[321])))
	hj = m.Env.PyObject_Format(m, G, hi)
	a = m.M
	al = hj
	goto L
bZ:
	dZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dZ {
		goto aw
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = d0
	if d0 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aw:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = am
	hm = m.G15
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ao = Fn3935(m, hn, b+100, -2147483647)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < d1 {
		goto ax
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = d2
	if d2 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ax:
	aF = 108
	if ao == 0 {
		Y = an
		Z = aF
		goto l
	}
	Fn4020(m, ao, W)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < d3 {
		Y = an
		Z = aF
		goto l
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = d4
	if d4 != 0 {
		Y = an
		Z = aF
		goto l
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	Y = an
	Z = aF
	goto l
}
func Fn4226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hy, b, dh, hz, cc, cd, di, ce, dj, hA, hB, dk, hC, dl, hD, dm int32
	var cf, hE, bx, hF, hG, hH, by, dn, do, bz, dp, cg, ch, dq, hI, dr int32
	var hJ, ds, f, i, ci, dt, cj, hK, du, dv, dw, dx, aH, hL, dy, dz int32
	var dA, hM, hN, hO, bA, dB, dC, dD, ck, aI, dE, dF, dG, dH, cl, dI int32
	var hP, dJ, dK, cm, aJ, dL, aO, hQ, cn, bB, dM, h, dN, c, dO, aa int32
	var hR, co, ab, hS, dP, cp, dQ, cq, dR, hT, ac, u, v, dS, hU, dT int32
	var hV, dU, hW, hX, S, hY, dV, hZ, dW, h0, h1, ad, aP, h2, h3, g int32
	var dX, dY, dZ, d0, d1, d2, d3, d4, d5, h4, h5, d6, d7, bC, d8, h6 int32
	var cr, bD, d9, h7, ea, cs, eb, ec, aQ, h8, h9, ia, ib, ed, ee, ic int32
	var id, ie, bE, ef, bF, eg, ct, eh, ei, ej, cu, ek, aR, aS, aT, el int32
	var em, w, en, eo, ig, ih, bG, T, ep, ii, aK, ij, aU, ik, il, eq int32
	var er, es, et, eu, ev, r, k, s, ew, ex, ey, ez, eA, eB, im, in int32
	var eC, eD, eE, io, cv, eF, eG, p, ip, iq, eH, eI, eJ, ir, cw, bH int32
	var eK, l, eL, x, is, eM, it, eN, iu, iv, Q, iw, eO, ix, eP, iy int32
	var iz, e, bI, eQ, eR, j, aV, eS, cx, aL, cy, n, cz, aW, cA, q int32
	var cB, eT, eU, eV, iA, iB, aX, aY, eW, eX, cC, cD, eY, eZ, bJ, ae int32
	var U, bK, e0, d, e1, e2, e3, e4, e5, e6, e7, iC, iD, iE, iF, e8 int32
	var e9, fa, bL, cE, fb, fc, fd, fe, ff, iG, cF, iH, aZ, fg, fh, fi int32
	var iI, iJ, iK, cG, iL, aM, V, t, bM, fj, fk, fl, fm, fn, iM, cH int32
	var iN, a0, fo, fp, fq, iO, iP, iQ, cI, iR, W, aN, y, a1, fr, fs int32
	var ft, fu, fv, fw, iS, fx, iT, fy, iU, iV, af, fz, cJ, fA, fB, z int32
	var fC, fD, bN, fE, iW, iX, fF, fG, cK, fH, fI, fJ, cL, cM, cN, iY int32
	var fK, fL, fM, bO, bP, bQ, bR, bS, bT, fN, bU, fO, fP, fQ, fR, fS int32
	var fT, fU, bV, bW, bX, bY, bZ, b0, b1, fV, fW, b2, cO, cP, fX, fY int32
	var iZ, i0, i1, i2, i3, cQ, cR, cS, cT, fZ, f0, a2, a3, a4, f1, f2 int32
	var a5, a6, b3, b4, f3, f4, X, f5, f6, f7, f8, f9, a7, i4, ag, Y int32
	var i5, ga, i6, i7, i8, i9, ja, cU, gb, gc, cV, jb, gd, cW, ge, jc int32
	var jd, cX, je, b5, gf, b6, gg, gh, gi, gj, b7, gk, gl, gm, gn, gp int32
	var gq, gr, ah, gs, b8, gt, gu, gv, gw, gx, gy, gz, gA, o, cY, gB int32
	var gC, gD, gE, gF, cZ, c0, c1, c2, c3, c4, gG, gH, gI, gJ, gK, gL int32
	var gM, gN, gO, gP, gQ, R, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, gR, gS, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5 int32
	var g6, g7, g8, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, a8, a9 int32
	var ba, bb, bc, bd, b9, be, bf, bg, bh, bi, g9, dg, bj, bk, bl, bm int32
	var bn, bo, bp, bq, br, bs, bt, bu, ha, hb, av, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, aF, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm int32
	var hn, ho, hp, hq, hr, Z, P, aG, hs, ht, ca, hu, hv, cb, hw, hx int32
	var bv, bw int32
	var jf int64
	_, _, _, _, _, _ = hH, hL, hO, ib, ie, i3
	hy = m.G0
	b = hy - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	dh = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hz
	jf = *(*int64)(unsafe.Add(a, uint32(dh)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jf
	if l3 == 0 {
		goto Y
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cc < 0 {
		goto r
	}
	if cc == 0 {
		goto Y
	}
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto aa
	case 2:
		goto aV
	default:
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aH + 10505
	hL = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aX
	}
	dy = aH + 4913
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dy
	if l2 < 1 {
		goto aZ
	}
	dz = 2
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dz
	if l2 < 1 {
		goto a1
	}
	dA = aH + 21592
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dA
	hM = m.G15
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = m.Env.PyErr_Format(m, hN, aH+102398, b)
	a = m.M
g:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bA == 0 {
		goto s
	}
	dB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dB {
		goto s
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = dC
	if dC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
s:
	dD = m.G1
	Fn4131(m, dD+10352, 310, dD+1148)
	a = m.M
	bv = 0
	bw = b
h:
	m.G0 = bw + 144
	return bv
e:
	hs = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hs {
		goto ab
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ht
	if ht != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ab:
	ca = *(*int32)(unsafe.Add(a, uint32(P)+104))
	if ca == 0 {
		goto t
	}
	hu = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < hu {
		goto t
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = hv
	if hv != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
t:
	cb = *(*int32)(unsafe.Add(a, uint32(P)+108))
	if cb == 0 {
		bv = Z
		bw = P
		goto h
	}
	hw = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < hw {
		bv = Z
		bw = P
		goto h
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = hx
	if hx != 0 {
		bv = Z
		bw = P
		goto h
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	bv = Z
	bw = P
	goto h
i:
	if aD == 0 {
		goto u
	}
	hc = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hc {
		goto u
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hd
	if hd != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
u:
	if ay == 0 {
		goto v
	}
	he = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < he {
		goto v
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hf
	if hf != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
v:
	if az == 0 {
		goto w
	}
	hg = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hg {
		goto w
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hh
	if hh != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
w:
	if aA == 0 {
		goto x
	}
	hi = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hi {
		goto x
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hj
	if hj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
x:
	if aw == 0 {
		goto y
	}
	hk = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hk {
		goto y
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hl
	if hl != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
y:
	if aE == 0 {
		goto z
	}
	hm = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hm {
		goto z
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = hn
	if hn != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
z:
	if aC == 0 {
		goto A
	}
	ho = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ho {
		goto A
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = hp
	if hp != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
A:
	if aF == 0 {
		Z = av
		P = ax
		aG = aB
		goto e
	}
	hq = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < hq {
		Z = av
		P = ax
		aG = aB
		goto e
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = hr
	if hr != 0 {
		Z = av
		P = ax
		aG = aB
		goto e
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	Z = av
	P = ax
	aG = aB
	goto e
B:
	ha = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ha {
		av = bj
		aw = bk
		ax = bl
		ay = bm
		az = bn
		aA = bo
		aB = bp
		aC = br
		aD = bs
		aE = bt
		aF = bu
		goto i
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = hb
	if hb != 0 {
		av = bj
		aw = bk
		ax = bl
		ay = bm
		az = bn
		aA = bo
		aB = bp
		aC = br
		aD = bs
		aE = bt
		aF = bu
		goto i
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	av = bj
	aw = bk
	ax = bl
	ay = bm
	az = bn
	aA = bo
	aB = bp
	aC = br
	aD = bs
	aE = bt
	aF = bu
	goto i
j:
	g9 = m.G1
	Fn4131(m, g9+10352, b9, g9+1148)
	a = m.M
	dg = 0
	if be == dg {
		av = dg
		aw = a8
		ax = a9
		ay = ba
		az = bb
		aA = bc
		aB = bd
		aC = bf
		aD = bg
		aE = bh
		aF = bi
		goto i
	}
	bj = dg
	bk = a8
	bl = a9
	bm = ba
	bn = bb
	bo = bc
	bp = bd
	bq = be
	br = bf
	bs = bg
	bt = bh
	bu = bi
	goto B
C:
	a8 = c5
	a9 = b
	ba = de
	bb = db
	bc = df
	bd = c8
	b9 = c9
	be = da
	bf = c6
	bg = dd
	bh = c7
	bi = dc
	goto j
ac:
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
	c5 = gX
	c6 = gY
	c7 = gZ
	c8 = g0
	c9 = g1
	da = g3
	db = g4
	dc = g5
	dd = g6
	de = g7
	df = g8
	goto C
k:
	if ak == 0 {
		goto D
	}
	gT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gT {
		goto D
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gU
	if gU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
D:
	if ao == 0 {
		c5 = ai
		c6 = aj
		c7 = al
		c8 = am
		c9 = an
		da = ap
		db = aq
		dc = ar
		dd = as
		de = at
		df = au
		goto C
	}
	gV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gV {
		c5 = ai
		c6 = aj
		c7 = al
		c8 = am
		c9 = an
		da = ap
		db = aq
		dc = ar
		dd = as
		de = at
		df = au
		goto C
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gW
	if gW != 0 {
		a8 = ai
		a9 = b
		ba = at
		bb = aq
		bc = au
		bd = am
		b9 = an
		be = ap
		bf = aj
		bg = as
		bh = al
		bi = ar
		goto j
	}
	gX = ai
	gY = aj
	gZ = al
	g0 = am
	g1 = an
	g2 = ao
	g3 = ap
	g4 = aq
	g5 = ar
	g6 = as
	g7 = at
	g8 = au
	goto ac
a:
	gR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gR {
		ai = A
		aj = B
		ak = C
		al = D
		am = F
		an = G
		ao = H
		ap = I
		aq = J
		ar = K
		as = L
		at = N
		au = O
		goto k
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gS
	if gS != 0 {
		ai = A
		aj = B
		ak = C
		al = D
		am = F
		an = G
		ao = H
		ap = I
		aq = J
		ar = K
		as = L
		at = N
		au = O
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	ai = A
	aj = B
	ak = C
	al = D
	am = F
	an = G
	ao = H
	ap = I
	aq = J
	ar = K
	as = L
	at = N
	au = O
	goto k
ad:
	R = 0
	A = R
	B = R
	C = gP
	D = R
	E = f
	F = f
	G = 311
	H = gQ
	I = R
	J = R
	K = R
	L = R
	N = R
	O = R
	goto a
ae:
	gP = 0
	gQ = gO
	goto ad
f:
	dN = 0
	c = m.Env.PyList_New(m, dN)
	a = m.M
	if c != 0 {
		goto a3
	}
	dO = m.G1
	Fn4131(m, dO+10352, 312, dO+1148)
	a = m.M
	Z = dN
	P = b
	aG = h
	goto e
af:
	if 1073741823 < cn {
		h = bB
		goto f
	}
	dM = cn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dM
	if dM != 0 {
		h = bB
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = bB
	goto f
a4:
	if 1073741823 < cj {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cj + 1
a5:
	ck = 0
	aI = m.Env.PyLong_FromLong(m, ck)
	a = m.M
	if aI == ck {
		gO = ck
		goto ae
	}
	dE = 0
	dF = Fn4227(m, aI, f)
	a = m.M
	if dF < dE {
		gP = aI
		gQ = dE
		goto ad
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dG {
		goto ag
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dH
	if dH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ag:
	if dF == 0 {
		goto a6
	}
	cl = 0
	dI = m.Env.PyLong_FromLong(m, cl)
	a = m.M
	if dI == cl {
		gO = cl
		goto ae
	}
	hP = *(*int32)(unsafe.Add(a, uint32(f)))
	cm = hP
	aJ = dI
a7:
	if 1073741823 < cm {
		goto ah
	}
	dL = cm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dL
	if dL != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ah:
	aO = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aO {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aO + 1
	if aO == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aO
	if aO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
E:
	hQ = *(*int32)(unsafe.Add(a, uint32(f)))
	cn = hQ
	bB = aJ
	goto af
l:
	i = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ci = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ci {
		cj = ci
		goto a8
	}
	dt = ci + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = dt
	cj = dt
a8:
	hK = m.G5
	if f != hK {
		goto a4
	}
	du = m.G5
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < dv {
		h = du
		goto f
	}
	dw = m.G5
	dx = dv + 1
	*(*int32)(unsafe.Add(a, uint32(dw))) = dx
	cn = dx
	bB = dw
	goto af
Y:
	switch l2 + -1 {
	case 0:
		cg = 0
		goto ai
	case 1:
		goto a9
	default:
		goto aW
	}
r:
	by = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if by == 0 {
		goto g
	}
	dn = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dn {
		goto g
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = do
	if do != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	goto g
Z:
	hA = m.G1
	hB = Fn4171(m, l3, l1+l2<<2, b+112, b+104, l2, cc, hA+10505)
	a = m.M
	if hB < 0 {
		goto r
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if dk != 0 {
		cf = dk
		goto ba
	}
	hC = m.G5
	dl = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < dl {
		goto bb
	}
	hD = m.G5
	*(*int32)(unsafe.Add(a, uint32(hD))) = dl + 1
bb:
	dm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dm
	cf = dm
ba:
	if l2 != 0 {
		f = cf
		goto l
	}
	hE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if hE != 0 {
		f = cf
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	bx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bx + 10505
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bx + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bx + 102944
	hF = m.G15
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = m.Env.PyErr_Format(m, hG, bx+102398, b+80)
	a = m.M
	goto r
aa:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)))
	dj = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < dj {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = dj + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ce
	goto Z
aV:
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	di = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < di {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = di + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cd
	goto aa
ai:
	ch = *(*int32)(unsafe.Add(a, uint32(l1)))
	dq = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < dq {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = dq + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ch
	if cg != 0 {
		f = cg
		goto l
	}
	hI = m.G5
	dr = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < dr {
		goto bf
	}
	hJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(hJ))) = dr + 1
bf:
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ds
	f = ds
	goto l
a9:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dp {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = dp + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bz
	cg = bz
	goto ai
aX:
	dy = aH + 5666
	goto aY
aZ:
	dz = 1
	goto a0
a1:
	dA = aH + 102944
	goto a2
a6:
	dJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(dJ <= 1073741823) {
		h = f
		goto f
	}
	dK = dJ + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = dK
	cm = dK
	aJ = f
	goto a7
a3:
	aa = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hR = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	co = hR
bh:
	ab = *(*int32)(unsafe.Add(a, uint32(co)))
	if ab == 0 {
		goto bi
	}
	hS = m.G5
	if ab != hS {
		goto bj
	}
bi:
	dP = *(*int32)(unsafe.Add(a, uint32(co)+4))
	if dP != 0 {
		co = dP
		goto bh
	}
	cp = 0
	ac = cp
	u = cp
	v = cp
bk:
	dS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dS {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dS + 1
bl:
	hU = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[330])))
	hV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(hV)+72))
	if dU == 0 {
		goto bm
	}
	hW = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, i, dT)
	a = m.M
	S = hW
bn:
	if S != 0 {
		goto bo
	}
	b3 = i
	b4 = 0
bp:
	f3 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < f3 {
		X = b4
		goto m
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = f4
	if f4 != 0 {
		X = b4
		goto m
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
	X = b4
m:
	if X == 0 {
		goto b
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < f5 {
		goto b
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = f6
	if f6 == 0 {
		f9 = X
		goto aj
	}
b:
	a7 = *(*int32)(unsafe.Add(a, uint32(aa)+88))
	i4 = m.G61
	if a7 == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(i4)))
	if ag != Y {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+88)) = 0
	b6 = a7
br:
	gg = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < gg {
		goto F
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = gh
	if gh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
F:
	gi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gi {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gi + 1
bs:
	gj = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	b7 = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = ac
	if b7 == 0 {
		goto G
	}
	gk = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < gk {
		goto G
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = gl
	if gl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
G:
	if u == 0 {
		goto H
	}
	gm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gm {
		goto H
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gn
	if gn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	gp = 0
	if v == gp {
		goto I
	}
	gq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gq {
		goto I
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gr
	if gr != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	ah = 0
	bj = c
	bk = ah
	bl = b
	bm = ah
	bn = ah
	bo = ah
	bp = h
	bq = c
	br = ah
	bs = gp
	bt = ah
	bu = ah
	goto B
bj:
	dQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dQ {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dQ + 1
bt:
	cq = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < dR {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = dR + 1
bu:
	hT = m.Env.PyException_GetTraceback(m, ab)
	a = m.M
	ac = ab
	u = cq
	v = hT
	goto bk
bm:
	hX = m.Env.PyObject_GetAttr(m, i, dT)
	a = m.M
	S = hX
	goto bn
ak:
	gN = 0
	a8 = gG
	a9 = b
	ba = gH
	bb = gI
	bc = gJ
	bd = h
	b9 = gK
	be = c
	bf = gN
	bg = gL
	bh = gM
	bi = gN
	goto j
J:
	gG = cZ
	gH = c0
	gI = c1
	gJ = c2
	gK = c3
	gL = c4
	gM = 0
	goto ak
al:
	cZ = 0
	c0 = gB
	c1 = gC
	c2 = gD
	c3 = gE
	c4 = gF
	goto J
aj:
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
	goto b
o:
	f7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < f7 {
		goto b
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = f8
	if f8 != 0 {
		goto b
	}
	f9 = g
	goto aj
bo:
	hY = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[331])))
	hZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(hZ)+72))
	if dW == 0 {
		goto bv
	}
	h0 = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, i, dV)
	a = m.M
	ad = h0
bw:
	if ad != 0 {
		goto bx
	}
	a2 = i
	a3 = 0
	a4 = S
am:
	f1 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < f1 {
		a5 = a2
		a6 = a3
		goto K
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = f2
	if f2 != 0 {
		a5 = a2
		a6 = a3
		goto K
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	a5 = a2
	a6 = a3
K:
	if a5 == 0 {
		X = a6
		goto m
	}
	b3 = a5
	b4 = a6
	goto bp
bv:
	h1 = m.Env.PyObject_GetAttr(m, i, dV)
	a = m.M
	ad = h1
	goto bw
bx:
	aP = m.Env.PyList_New(m, int32(0))
	a = m.M
	if aP == 0 {
		a2 = i
		a3 = ad
		a4 = S
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = S
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	g = m.Env.PyObject_VectorcallMethod(m, h3, b+112, int32(-2147483643), int32(0))
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dX {
		goto an
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dY
	if dY != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
an:
	dZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dZ {
		goto ao
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d0
	if d0 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ao:
	d1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < d1 {
		goto ap
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = d2
	if d2 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ap:
	d3 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < d3 {
		goto aq
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = d4
	if d4 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aq:
	if g == 0 {
		goto b
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h4 = m.G29
	if d5 == h4 {
		goto by
	}
	h5 = m.G12
	if d5 != h5 {
		goto bz
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if d6 != 3 {
		aQ = d6
		goto ar
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < d8 {
		cr = d7
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = d8 + 1
	h6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cr = h6
bA:
	bD = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < d9 {
		ea = cr
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = d9 + 1
	h7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ea = h7
bB:
	cs = *(*int32)(unsafe.Add(a, uint32(ea)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(cs)))
	if eb <= 1073741823 {
		ei = bD
		ej = eb
		cu = cs
		ek = bC
		goto as
	}
	aR = bD
	aS = cs
	aT = bC
at:
	el = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < el {
		r = aR
		k = aS
		s = aT
		goto p
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = em
	if em == 0 {
		es = g
		et = aR
		eu = aS
		ev = aT
		goto au
	}
	r = aR
	k = aS
	s = aT
p:
	if u == 0 {
		goto L
	}
	ew = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ew {
		goto L
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ex
	if ex != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	if ac == 0 {
		goto M
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ey {
		goto M
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ez
	if ez != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
M:
	if v == 0 {
		goto N
	}
	eA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eA {
		goto N
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eB
	if eB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	im = *(*int32)(unsafe.Add(a, uint32(s)+4))
	in = m.G13
	if im != in {
		goto bC
	}
	eC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eC {
		p = s
		goto bD
	}
	eD = eC + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = eD
	cv = eD
	eF = s
bE:
	if 1073741823 < cv {
		goto av
	}
	eG = cv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eG
	if eG != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
av:
	p = eF
bD:
	ip = *(*int32)(unsafe.Add(a, uint32(r)+4))
	iq = m.G13
	if ip != iq {
		goto bF
	}
	eH = *(*int32)(unsafe.Add(a, uint32(r)))
	if eH <= 1073741823 {
		goto bG
	}
	l = r
O:
	eL = 0
	x = m.Env.PyNumber_Or(m, p, l)
	a = m.M
	if x != 0 {
		goto bH
	}
	cZ = eL
	c0 = l
	c1 = k
	c2 = 0
	c3 = 319
	c4 = p
	goto J
aw:
	fZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fZ {
		goto ax
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = f0
	if f0 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ax:
	if cT == 0 {
		a5 = cR
		a6 = cS
		goto K
	}
	a2 = cR
	a3 = cS
	a4 = cT
	goto am
P:
	fX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fX {
		goto ay
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fY
	if fY != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ay:
	iZ = Fn4206(m)
	a = m.M
	if iZ != 0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cP
	i0 = m.G1
	i1 = m.G35
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i3 = m.Env.PyErr_Format(m, i2, i0+44210, b+64)
	a = m.M
bI:
	cQ = 0
	if T == cQ {
		X = b2
		goto m
	}
	cR = cQ
	cS = b2
	cT = cQ
	goto aw
au:
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
	r = et
	k = eu
	s = ev
	goto p
bz:
	w = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if w == 0 {
		goto o
	}
	en = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < en {
		goto az
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eo
	if eo != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
az:
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(ih)+112))
	T = m.T0[bG].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if T != 0 {
		goto bJ
	}
	ep = 0
	b2 = ep
	cO = ep
	cP = ig + 21592
	goto P
as:
	*(*int32)(unsafe.Add(a, uint32(cu))) = ej + 1
	aR = ei
	aS = cu
	aT = ek
	goto at
bK:
	bE = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ef = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ef {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = ef + 1
bL:
	bF = *(*int32)(unsafe.Add(a, uint32(g)+20))
	eg = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eg {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = eg + 1
bM:
	ct = *(*int32)(unsafe.Add(a, uint32(g)+24))
	eh = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741824 <= eh {
		aR = bF
		aS = ct
		aT = bE
		goto at
	}
	ei = bF
	ej = eh
	cu = ct
	ek = bE
	goto as
ar:
	if aQ < 4 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 3
	h8 = m.G1
	h9 = m.G35
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = m.Env.PyErr_Format(m, ia, h8+102482, b+32)
	a = m.M
	goto o
by:
	ec = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ec == 3 {
		goto bK
	}
	aQ = ec
	goto ar
bN:
	if aQ < 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aQ
	ed = m.G1
	if aQ == 1 {
		goto bO
	}
	ee = 21592
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ed + ee
	ic = m.G35
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = m.Env.PyErr_Format(m, id, ed+44210, b+48)
	a = m.M
	goto o
bO:
	ee = 102944
	goto bP
bJ:
	ii = m.G1
	aK = m.T0[bG].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if aK == 0 {
		b2 = 0
		cO = 1
		cP = ii + 102944
		goto P
	}
	ij = m.G1
	aU = m.T0[bG].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if aU == 0 {
		b2 = aK
		cO = 2
		cP = ij + 21592
		goto P
	}
	ik = m.T0[bG].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	il = Fn4208(m, ik, 3)
	a = m.M
	if !(0 <= il) {
		cR = w
		cS = aK
		cT = aU
		goto aw
	}
	eq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eq {
		r = aK
		k = aU
		s = T
		goto p
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = er
	if er != 0 {
		r = aK
		k = aU
		s = T
		goto p
	}
	es = w
	et = aK
	eu = aU
	ev = T
	goto au
aA:
	gB = r
	gC = k
	gD = 0
	gE = fV
	gF = fW
	goto al
bC:
	eE = m.Env.PyFrozenSet_New(m, s)
	a = m.M
	if eE == 0 {
		fV = 317
		fW = s
		goto aA
	}
	io = *(*int32)(unsafe.Add(a, uint32(s)))
	cv = io
	eF = eE
	goto bE
aB:
	if 1073741823 < cw {
		l = bH
		goto O
	}
	eK = cw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eK
	if eK != 0 {
		l = bH
		goto O
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = bH
	goto O
bF:
	eJ = m.Env.PyFrozenSet_New(m, r)
	a = m.M
	if eJ != 0 {
		goto bQ
	}
	fV = 318
	fW = p
	goto aA
bG:
	eI = eH + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = eI
	cw = eI
	bH = r
	goto aB
bQ:
	ir = *(*int32)(unsafe.Add(a, uint32(r)))
	cw = ir
	bH = eJ
	goto aB
bH:
	is = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[333])))
	it = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(it)+72))
	if eN == 0 {
		goto bR
	}
	iu = m.T0[eN].(func(*base.Module, int32, int32) int32)(m, i, eM)
	a = m.M
	Q = iu
bS:
	if Q != 0 {
		goto bT
	}
	cZ = eL
	c0 = l
	c1 = k
	c2 = x
	c3 = 320
	c4 = p
	goto J
bR:
	iv = m.Env.PyObject_GetAttr(m, i, eM)
	a = m.M
	Q = iv
	goto bS
bT:
	iw = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[334])))
	ix = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(ix)+72))
	if eP == 0 {
		goto bU
	}
	iy = m.T0[eP].(func(*base.Module, int32, int32) int32)(m, Q, eO)
	a = m.M
	e = iy
bV:
	if e != 0 {
		goto bW
	}
	bI = 0
	bO = bI
	bP = Q
	bQ = bI
	bR = bI
	bS = 320
	bT = bI
Q:
	fN = bO
	bU = bP
	fO = bQ
	fP = bR
	fQ = bS
	fR = 0
	fS = bT
bX:
	fT = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fT {
		goto aC
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = fU
	if fU != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
aC:
	bV = fN
	bW = 0
	bX = fO
	bY = fP
	bZ = fQ
	b0 = fR
	b1 = fS
aD:
	if bY == 0 {
		ai = e
		aj = bV
		ak = bW
		al = bX
		am = h
		an = bZ
		ao = b0
		ap = c
		aq = k
		ar = b1
		as = p
		at = l
		au = x
		goto k
	}
	A = e
	B = bV
	C = bW
	D = bX
	E = bY
	F = h
	G = bZ
	H = b0
	I = c
	J = k
	K = b1
	L = p
	N = l
	O = x
	goto a
bU:
	iz = m.Env.PyObject_GetAttr(m, Q, eO)
	a = m.M
	e = iz
	goto bV
bW:
	eQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eQ {
		goto aE
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eR
	if eR != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aE:
	j = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if j == 0 {
		gG = e
		gH = l
		gI = k
		gJ = x
		gK = 321
		gL = p
		gM = 0
		goto ak
	}
	aV = 0
	eS = m.Env.PyIter_Next(m, j)
	a = m.M
	if eS == aV {
		cL = aV
		cM = aV
		cN = aV
		goto aF
	}
	cx = 0
	cy = cx
	cz = eS
	cA = cx
	cB = cx
	aL = cy
	n = cz
	aW = cA
	q = cB
bY:
	if aW == 0 {
		goto R
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eT {
		goto R
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eU
	if eU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
R:
	eV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eV {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eV + 1
bZ:
	iA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iB = m.G28
	if iA == iB {
		goto b0
	}
	bJ = -2147483647
	ae = e
	U = 0
	bK = b + 116
S:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	e0 = 0
	d = Fn4124(m, ae, bK, bJ, e0)
	a = m.M
	if U == e0 {
		goto T
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e1 {
		goto T
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e2
	if e2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
T:
	e3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < e3 {
		goto aG
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = e4
	if e4 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aG:
	if d != 0 {
		goto b1
	}
	e5 = 0
	A = e
	B = aL
	C = e5
	D = n
	E = j
	F = h
	G = 322
	H = e5
	I = c
	J = k
	K = q
	L = p
	N = l
	O = x
	goto a
aF:
	iY = Fn4206(m)
	a = m.M
	if iY == 0 {
		goto b2
	}
	A = e
	B = cL
	C = 0
	D = cM
	E = j
	F = h
	G = 321
	H = aV
	I = c
	J = k
	K = cN
	L = p
	N = l
	O = x
	goto a
aH:
	bV = d
	bW = fJ
	bX = n
	bY = j
	bZ = fz
	b0 = 0
	b1 = a1
	goto aD
b3:
	fJ = fI
	goto aH
b0:
	aX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eW {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = eW + 1
b4:
	eX = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eX {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = eX + 1
b5:
	cC = 2
	cD = b + 112
	eY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eY {
		bJ = cC
		ae = aX
		U = aY
		bK = cD
		goto S
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eZ
	if eZ != 0 {
		bJ = cC
		ae = aX
		U = aY
		bK = cD
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	bJ = cC
	ae = aX
	U = aY
	bK = cD
	goto S
b1:
	if aL == 0 {
		goto U
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < e6 {
		goto U
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = e7
	if e7 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
U:
	iC = m.G23
	if d == iC {
		goto aI
	}
	iD = m.G24
	if d == iD {
		goto aI
	}
	iE = m.G5
	if d != iE {
		goto b6
	}
aI:
	iF = m.G23
	fa = base.B2i32(d == iF)
b7:
	if fa == 0 {
		cK = q
		goto aJ
	}
	bL = 0
	cE = 324
	fb = m.Env.PySequence_Contains(m, p, n)
	a = m.M
	if bL <= fb {
		goto b8
	}
	A = e
	B = d
	C = bL
	D = n
	E = j
	F = h
	G = cE
	H = 0
	I = c
	J = k
	K = q
	L = p
	N = l
	O = x
	goto a
b6:
	e8 = 0
	e9 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if e8 <= e9 {
		fa = e9
		goto b7
	}
	A = e
	B = d
	C = e8
	D = n
	E = j
	F = h
	G = 323
	H = 0
	I = c
	J = k
	K = q
	L = p
	N = l
	O = x
	goto a
aK:
	goto b3
aJ:
	fH = m.Env.PyIter_Next(m, j)
	a = m.M
	if fH != 0 {
		cy = d
		cz = fH
		cA = n
		cB = cK
		aL = cy
		n = cz
		aW = cA
		q = cB
		goto bY
	}
	cL = d
	cM = n
	cN = cK
	goto aF
b8:
	if fb == 1 {
		goto b9
	}
	fc = m.G24
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < fd {
		t = fc
		goto c
	}
	fe = m.G24
	*(*int32)(unsafe.Add(a, uint32(fe))) = fd + 1
	t = fe
c:
	bM = 325
	fj = m.Env.PySequence_Contains(m, l, n)
	a = m.M
	if fj < 0 {
		bO = d
		bP = t
		bQ = n
		bR = j
		bS = bM
		bT = q
		goto Q
	}
	if fj == 1 {
		goto ca
	}
	fk = m.G24
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < fl {
		y = fk
		goto d
	}
	fm = m.G24
	*(*int32)(unsafe.Add(a, uint32(fm))) = fl + 1
	y = fm
d:
	a1 = Fn4210(m, t, y)
	a = m.M
	if a1 != 0 {
		goto cb
	}
	fN = d
	bU = t
	fO = n
	fP = j
	fQ = bM
	fR = y
	fS = q
	goto bX
b9:
	ff = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[335])))
	cF = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[336])))
	iH = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, iG, cF, iH)
	a = m.M
	if aZ == 0 {
		goto cc
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fg {
		t = aZ
		goto c
	}
	fh = fg + 1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fh
	aM = fh
	V = aZ
cd:
	if 1073741823 < aM {
		t = V
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aM + 1
	if aM == 1073741823 {
		t = V
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aM
	if aM != 0 {
		t = V
		goto c
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	t = V
	goto c
cc:
	fi = m.Env.PyErr_Occurred(m)
	a = m.M
	if fi == 0 {
		goto aL
	}
	iI = m.G17
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = m.Env.PyErr_GivenExceptionMatches(m, fi, iJ)
	a = m.M
	if iK != 0 {
		goto ce
	}
	A = e
	B = d
	C = bL
	D = n
	E = j
	F = h
	G = cE
	H = 0
	I = c
	J = k
	K = q
	L = p
	N = l
	O = x
	goto a
aL:
	cG = Fn4137(m, cF)
	a = m.M
	if cG != 0 {
		goto cf
	}
	A = e
	B = d
	C = bL
	D = n
	E = j
	F = h
	G = cE
	H = 0
	I = c
	J = k
	K = q
	L = p
	N = l
	O = x
	goto a
ce:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aL
cf:
	iL = *(*int32)(unsafe.Add(a, uint32(cG)))
	aM = iL
	V = cG
	goto cd
ca:
	fn = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[335])))
	cH = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[337])))
	iN = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, iM, cH, iN)
	a = m.M
	if a0 == 0 {
		goto cg
	}
	fo = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fo {
		y = a0
		goto d
	}
	fp = fo + 1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fp
	W = a0
	aN = fp
ch:
	if 1073741823 < aN {
		y = W
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aN + 1
	if aN == 1073741823 {
		y = W
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aN
	if aN != 0 {
		y = W
		goto d
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	y = W
	goto d
cg:
	fq = m.Env.PyErr_Occurred(m)
	a = m.M
	if fq == 0 {
		goto ci
	}
	iO = m.G17
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = m.Env.PyErr_GivenExceptionMatches(m, fq, iP)
	a = m.M
	if iQ == 0 {
		bO = d
		bP = t
		bQ = n
		bR = j
		bS = bM
		bT = q
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ci:
	cI = Fn4137(m, cH)
	a = m.M
	if cI == 0 {
		bO = d
		bP = t
		bQ = n
		bR = j
		bS = bM
		bT = q
		goto Q
	}
	iR = *(*int32)(unsafe.Add(a, uint32(cI)))
	W = cI
	aN = iR
	goto ch
cb:
	fr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fr {
		goto aM
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fs
	if fs != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aM:
	ft = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ft {
		goto aN
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fu
	if fu != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aN:
	if q == 0 {
		goto V
	}
	fv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fv {
		goto V
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fw
	if fw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	iS = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[338])))
	iT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(iT)+72))
	if fy == 0 {
		goto cj
	}
	iU = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, d, fx)
	a = m.M
	af = iU
ck:
	fz = 326
	if af != 0 {
		goto cl
	}
	fJ = 0
	goto aH
cj:
	iV = m.Env.PyObject_GetAttr(m, d, fx)
	a = m.M
	af = iV
	goto ck
cl:
	cJ = Fn4211(m, a1, af)
	a = m.M
	if cJ == 0 {
		fI = af
		goto aK
	}
	fA = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fA {
		goto aO
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fB
	if fB != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aO:
	z = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if z == 0 {
		bV = d
		bW = 0
		bX = n
		bY = j
		bZ = fz
		b0 = cJ
		b1 = a1
		goto aD
	}
	fC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fC {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fC + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = cJ
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = d
	fD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fD <= bN {
		goto aP
	}
	if bN <= fD>>1 {
		goto aP
	}
	fE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fE {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = fE + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bN + 1
	iW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(iW+bN<<2))) = z
co:
	fF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fF {
		goto aQ
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fG
	if fG != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aQ:
	cK = a1
	goto aJ
aP:
	iX = m.Env.PyList_Append(m, c, z)
	a = m.M
	if iX == -1 {
		fI = z
		goto aK
	}
	goto co
b2:
	fK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fK {
		goto aR
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fL
	if fL != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aR:
	fM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fM {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fM + 1
cp:
	bj = c
	bk = e
	bl = b
	bm = l
	bn = k
	bo = x
	bp = h
	bq = c
	br = cL
	bs = p
	bt = cM
	bu = cN
	goto B
n:
	gs = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	b8 = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = ac
	if b8 == 0 {
		goto W
	}
	gt = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < gt {
		goto W
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = gu
	if gu != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
W:
	if u == 0 {
		goto X
	}
	gv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gv {
		goto X
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gw
	if gw != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	gx = 0
	if v == gx {
		goto aS
	}
	gy = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gy {
		goto aS
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gz
	gA = 314
	o = 0
	if gz == o {
		gX = o
		gY = o
		gZ = o
		g0 = h
		g1 = gA
		g2 = v
		g3 = c
		g4 = o
		g5 = o
		g6 = o
		g7 = o
		g8 = o
		goto ac
	}
	a8 = o
	a9 = b
	ba = o
	bb = o
	bc = o
	bd = h
	b9 = gA
	be = c
	bf = o
	bg = o
	bh = o
	bi = o
	goto j
bq:
	i5 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(i5)+84))
	if ga&67108864 == 0 {
		goto cq
	}
	i6 = Fn4172(m, ag, Y)
	a = m.M
	cX = i6
aT:
	if cX == 0 {
		goto n
	}
	je = *(*int32)(unsafe.Add(a, uint32(aa)+88))
	b5 = je
aU:
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(aa)+88)) = gf
	if b5 == gf {
		goto F
	}
	b6 = b5
	goto br
cq:
	i7 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+84))
	if -1 < i8 {
		goto q
	}
	if -1 < ga {
		goto q
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(ag)+84))
	if i9&1073741824 == 0 {
		goto q
	}
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+87)))
	if ja&64 == 0 {
		goto q
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ag)+172))
	if cU == 0 {
		goto cr
	}
	gb = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	if gb < 1 {
		goto n
	}
	gc = gb
	cV = cU + 16
cs:
	jb = *(*int32)(unsafe.Add(a, uint32(cV)))
	if jb == Y {
		b5 = a7
		goto aU
	}
	gd = gc + -1
	if gd == 0 {
		goto n
	}
	gc = gd
	cV = cV + 4
	goto cs
q:
	jd = m.Env.PyErr_GivenExceptionMatches(m, ag, Y)
	a = m.M
	cX = jd
	goto aT
cr:
	cW = ag
ct:
	if cW == 0 {
		goto cu
	}
	ge = *(*int32)(unsafe.Add(a, uint32(cW)+128))
	if ge != Y {
		cW = ge
		goto ct
	}
	b5 = a7
	goto aU
cu:
	jc = m.G20
	cX = base.B2i32(Y == jc)
	goto aT
aS:
	cY = 0
	gB = cY
	gC = cY
	gD = cY
	gE = 314
	gF = gx
	goto al
}
func Fn5216(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, fz, b, c, fA, fB, b0, fC, fD, fE, x, a8, b1, fF, fG, fH int32
	var b2, fI, fJ, fK, ai, fL, fM, fN, fO, aG, aj, fP, a9, P, fQ, b3 int32
	var ba, b4, bb, b5, fR, T, U, V, fS, aH, b6, fT, fU, fV, b7, fW int32
	var fX, y, fY, fZ, aI, aJ, b8, b9, ca, cb, ak, W, cc, cd, f0, f1 int32
	var f2, X, ce, cf, cg, ch, ci, cj, ck, cl, bc, cm, cn, aK, co, cp int32
	var cq, cr, cs, d, e, f, aL, ct, cu, cv, aM, cw, cx, bd, cy, f3 int32
	var cz, E, r, f4, cA, f5, f6, f7, f8, f9, cB, be, cC, bf, bg, cD int32
	var cE, bh, cF, ga, al, cG, gb, bi, cH, aN, cI, gc, cJ, gd, ge, F int32
	var cK, gf, gg, Y, gh, cL, cM, cN, gi, G, cO, gj, gk, gl, cP, gm int32
	var cQ, bj, gn, cR, gp, gq, Z, cS, gr, gs, bk, cT, cU, cV, cW, bl int32
	var cX, cY, gt, cZ, gu, bm, gv, gw, z, gx, gy, c0, gz, gA, gB, gC int32
	var gD, bn, bo, c1, c2, c3, c4, am, c5, bp, c6, gE, gF, gG, bq, c7 int32
	var c8, br, c9, da, gH, db, gI, aO, gJ, gK, bs, gL, gM, aP, gN, gO int32
	var an, ao, gP, dc, dd, bt, gQ, gR, H, gS, gT, bu, bv, de, df, dg int32
	var dh, bw, ap, di, dj, gU, s, dk, dl, aQ, gV, gW, gX, gY, dm, dn int32
	var gZ, g0, bx, by, bz, g1, do, g2, g3, bA, bB, bC, g4, dp, g5, g6 int32
	var dq, dr, ds, g7, dt, du, dv, bD, dw, g8, A, g9, ha, dx, hb, hc int32
	var hd, he, hf, bE, bF, dy, dz, dA, dB, bG, dC, aq, dD, hg, hh, hi int32
	var ar, dE, dF, bH, dG, dH, dI, dJ, hj, hk, hl, hm, aR, hn, ho, B int32
	var hp, hq, dK, hr, hs, ht, hu, hv, bI, bJ, dL, dM, dN, dO, as, dP int32
	var bK, dQ, hw, hx, hy, hz, at, dR, dS, bL, dT, dU, dV, hA, hB, hC int32
	var t, u, v, w, hD, dW, hE, I, hF, hG, bM, bN, dX, dY, dZ, d0 int32
	var au, aa, d1, d2, hH, hI, hJ, av, d3, d4, d5, d6, bO, d7, d8, d9 int32
	var ea, bP, eb, ec, aS, Q, R, aw, ed, hK, hL, ee, hM, aT, hN, ef int32
	var eg, hO, hP, hQ, hR, eh, ei, hS, hT, hU, hV, ej, bQ, ek, el, em int32
	var aU, en, eo, ep, aV, eq, er, es, aW, et, eu, ev, aX, ew, ex, ey int32
	var ez, eA, eB, eC, eD, eE, eF, g, h, i, j, k, eG, o, J, K int32
	var L, p, N, q, ab, aY, eH, eI, eJ, eK, eL, eM, eN, C, bR, hW int32
	var eO, eP, bS, eQ, ax, eR, bT, eS, ay, az, eT, bU, eU, eV, eW, eX int32
	var aZ, eY, eZ, e0, e1, e2, e3, ac, a0, a1, hX, hY, a2, e4, e5, e6 int32
	var e7, e8, e9, bV, S, bW, ad, ae, af, fa, a3, fb, fc, fd, fe, ff int32
	var fg, l, n, a4, fh, fi, ag, aA, O, aB, a5, fj, fk, a6, fl, fm int32
	var hZ, fn, aC, aD, aE, fo, fp, fq, fr, fs, ft, fu, fv, fw, h0, aF int32
	var a7, ah, h1, fx, fy int32
	var bX, bY, bZ int64
	_, _, _, _, _, _ = fV, gl, gB, hd, ht, hY
	D = 0
	fz = m.G0
	b = fz - 128
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch fA {
	case 0:
		goto aA
	case 1:
		goto aB
	case 2:
		goto aC
	case 3:
		goto aD
	case 4:
		goto aE
	default:
		fx = b
		fy = D
	}
aF:
	m.G0 = fx + 128
	return fy
f:
	h1 = *(*int32)(unsafe.Add(a, uint32(ah)+124))
	fx = ah
	fy = h1
	goto aF
j:
	*(*int32)(unsafe.Add(a, uint32(aF)+56)) = -1
	Fn5110(m, aF)
	a = m.M
	ah = a7
	goto f
d:
	fv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < fw {
		aF = l0
		a7 = b
		goto j
	}
	h0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h0))) = fw + 1
	aF = l0
	a7 = b
	goto j
R:
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
	goto d
S:
	if aD == 0 {
		goto m
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fo {
		goto m
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fp
	if fp != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
m:
	if aC == 0 {
		goto n
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fq {
		goto n
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fr
	if fr != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
n:
	if aE == 0 {
		goto d
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fs {
		goto d
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ft
	if ft != 0 {
		goto d
	}
	fu = aE
	goto R
g:
	a5 = *(*int32)(unsafe.Add(a, uint32(O)+116))
	if a5 == 0 {
		goto o
	}
	fj = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fj {
		goto o
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fk
	if fk != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
o:
	a6 = *(*int32)(unsafe.Add(a, uint32(O)+112))
	if a6 == 0 {
		goto p
	}
	fl = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fl {
		goto p
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fm
	if fm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
p:
	hZ = *(*int32)(unsafe.Add(a, uint32(aA)+88))
	if hZ == 0 {
		aF = ag
		a7 = O
		goto j
	}
	fn = m.G1
	Fn5219(m)
	a = m.M
	Fn5097(m, fn+34041, aB, fn+1834)
	a = m.M
	aF = ag
	a7 = O
	goto j
b:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a4 == 0 {
		ag = l0
		aA = l
		O = b
		aB = n
		goto g
	}
	fh = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fh {
		ag = l0
		aA = l
		O = b
		aB = n
		goto g
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fi
	if fi != 0 {
		ag = l0
		aA = l
		O = b
		aB = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	ag = l0
	aA = l
	O = b
	aB = n
	goto g
q:
	fa = *(*int32)(unsafe.Add(a, uint32(S)+92))
	a3 = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = bW
	if a3 == 0 {
		goto r
	}
	fb = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fb {
		goto r
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fc
	if fc != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
r:
	if ae == 0 {
		goto s
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fd {
		goto s
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fe
	if fe != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
s:
	if af == 0 {
		l = S
		n = ad
		goto b
	}
	ff = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ff {
		l = S
		n = ad
		goto b
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fg
	if fg != 0 {
		l = S
		n = ad
		goto b
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	l = S
	n = ad
	goto b
c:
	ab = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aY
	if q == aY {
		goto t
	}
	eH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eH {
		goto t
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eI
	if eI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if p == 0 {
		goto u
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eJ {
		goto u
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eK
	if eK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	if o == 0 {
		goto v
	}
	eL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eL {
		goto v
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eM
	if eM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	eN = *(*int32)(unsafe.Add(a, uint32(ab)+92))
	C = *(*int32)(unsafe.Add(a, uint32(eN)))
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(eN))) = bR
	if C == bR {
		goto aG
	}
	hW = m.G5
	if C != hW {
		goto aH
	}
aG:
	if C == 0 {
		goto w
	}
	eO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eO {
		goto w
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eP
	if eP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	eS = 0
	ay = eS
	az = eS
	eT = bR
aI:
	Fn5214(m, ab, b+108, b+104, b+100)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < eU {
		goto T
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = eV
	if eV != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
T:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(ab)+92))
	aZ = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eT
	if aZ == eW {
		goto x
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eY {
		goto x
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eZ
	if eZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
x:
	if az == 0 {
		goto y
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < e0 {
		goto y
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = e1
	if e1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
y:
	if ay == 0 {
		goto z
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < e2 {
		goto z
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = e3
	if e3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
z:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+100))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a1 == 0 {
		goto U
	}
	hX = *(*int32)(unsafe.Add(a, uint32(a1)+20))
	if hX == ac {
		goto U
	}
	hY = m.Env.PyException_SetTraceback(m, a1, ac)
	a = m.M
U:
	a2 = *(*int32)(unsafe.Add(a, uint32(ab)+88))
	*(*int32)(unsafe.Add(a, uint32(ab)+88)) = a1
	if a2 == 0 {
		goto A
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < e4 {
		goto A
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = e5
	if e5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
A:
	if a0 == 0 {
		goto B
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e6 {
		goto B
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = e7
	if e7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
B:
	if ac == 0 {
		goto C
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < e8 {
		goto C
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = e9
	if e9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
C:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bV
	S = ab
	bW = J
	ad = K
	ae = L
	af = N
	goto q
a:
	eG = 0
	o = g
	J = h
	K = i
	L = j
	p = eG
	N = k
	q = eG
	goto c
V:
	g = 0
	h = d
	i = eF
	j = e
	k = f
	goto a
W:
	eE = 0
	o = eE
	J = d
	K = eD
	L = e
	p = eE
	N = f
	q = aQ
	goto c
h:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ek = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ek {
		goto X
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = el
	if el != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
X:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = em
	aU = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aU == em {
		goto D
	}
	en = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < en {
		goto D
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eo
	if eo != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
D:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ep
	aV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aV == ep {
		goto E
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eq {
		goto E
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = er
	if er != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
E:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = es
	aW = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aW == es {
		goto F
	}
	et = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < et {
		goto F
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eu
	if eu != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
F:
	ev = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aX = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = aS
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ew
	if aX == ew {
		goto G
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ex {
		goto G
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ey
	if ey != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
G:
	if Q == 0 {
		goto H
	}
	ez = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ez {
		goto H
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eA
	if eA != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
H:
	if R == 0 {
		goto d
	}
	eB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eB {
		goto d
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eC
	if eC == 0 {
		fu = R
		goto R
	}
	goto d
aJ:
	hR = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[339])))
	ei = *(*int32)(unsafe.Add(a, uint32(ed)+76))
	if ei == 0 {
		goto aK
	}
	hS = m.G5
	hT = m.T0[ei].(func(*base.Module, int32, int32, int32) int32)(m, aw, eh, hS)
	a = m.M
	ej = hT
aL:
	if ej != -1 {
		goto h
	}
	g = 0
	h = aS
	i = 65
	j = Q
	k = R
	goto a
aM:
	hO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = hO
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = v
	hP = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = hQ
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	ah = b
	goto f
I:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	hK = m.G17
	if ed != hK {
		goto aJ
	}
	hL = m.G5
	ee = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < ee {
		goto aN
	}
	hM = m.G5
	*(*int32)(unsafe.Add(a, uint32(hM))) = ee + 1
aN:
	aT = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	hN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw)+20)) = hN
	if aT == 0 {
		goto h
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ef {
		goto h
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eg
	if eg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t
	hD = m.G5
	if t == hD {
		aS = u
		Q = v
		R = w
		goto I
	}
	dW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dW {
		I = t
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = dW + 1
	hE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	I = hE
aO:
	hF = *(*int32)(unsafe.Add(a, uint32(I)+4))
	hG = m.G28
	if hF == hG {
		goto aP
	}
	au = I
	aa = 0
	d1 = b + 80 | 4
	d2 = -2147483645
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aa
	hH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hJ
	av = Fn5126(m, au, d1, d2)
	a = m.M
	if aa == 0 {
		goto J
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d3 {
		goto J
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = d4
	if d4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
J:
	d5 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < d5 {
		goto Y
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = d6
	if d6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
Y:
	bO = 0
	d7 = 63
	if av == bO {
		g = bO
		h = u
		i = d7
		j = v
		k = w
		goto a
	}
	d8 = Fn5218(m, l0, av, b+124)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < d9 {
		goto Z
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ea
	if ea != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
Z:
	if d8 == 1 {
		goto aM
	}
	if d8 != 0 {
		g = bO
		h = u
		i = d7
		j = v
		k = w
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eb = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < eb {
		goto aa
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = ec
	if ec != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	aS = u
	Q = v
	R = w
	goto I
ab:
	du = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < du {
		goto ac
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dv
	if dv != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ac:
	if dt == 0 {
		goto aR
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dw {
		A = bD
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dw + 1
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A = g8
aS:
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+12))
	if ha != 0 {
		goto aT
	}
	dx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dx + 39961
	hb = m.G18
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_Format(m, hc, dx+55644, b+32)
	a = m.M
	o = 0
	J = d
	K = 59
	L = e
	p = A
	N = f
	q = aQ
	goto c
aE:
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bZ
	dq = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dr = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = bZ
	ds = *(*int32)(unsafe.Add(a, uint32(c)+60))
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g6
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g7
	if l2 != 0 {
		aS = dq
		Q = dr
		R = ds
		goto I
	}
	g = 0
	h = dq
	i = 63
	j = dr
	k = ds
	goto a
aD:
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bY = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bY
	bA = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = bY
	bC = *(*int32)(unsafe.Add(a, uint32(c)+60))
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g3
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g2
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g4
	if l2 != 0 {
		goto aU
	}
	g = 0
	h = bA
	i = 61
	j = bB
	k = bC
	goto a
aC:
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bX
	bx = *(*int32)(unsafe.Add(a, uint32(c)+56))
	by = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = bX
	bz = *(*int32)(unsafe.Add(a, uint32(c)+60))
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gZ
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g1
	if l2 != 0 {
		goto aV
	}
	g = 0
	h = bx
	i = 59
	j = by
	k = bz
	goto a
k:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aL == 0 {
		goto K
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ct {
		goto K
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = cu
	if cu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
K:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cv
	aM = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aM == cv {
		goto L
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cw {
		goto L
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = cx
	if cx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
L:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bd
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	f3 = m.G17
	cz = 42
	if cy == bd {
		S = l1
		bW = d
		ad = cz
		ae = e
		af = f
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	r = *(*int32)(unsafe.Add(a, uint32(f3)))
	if E == r {
		goto aW
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(f4)+84))
	if cA&67108864 == 0 {
		goto aX
	}
	f5 = Fn5213(m, E, r)
	a = m.M
	bi = f5
ad:
	if bi == 0 {
		S = l1
		bW = d
		ad = cz
		ae = e
		af = f
		goto q
	}
aW:
	cH = m.G1
	Fn5097(m, cH+33983, 42, cH+1834)
	a = m.M
	Fn5214(m, l1, b+116, b+112, b+120)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cI = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cI {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cI + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aN
	gc = m.G5
	cJ = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < cJ {
		goto aZ
	}
	gd = m.G5
	*(*int32)(unsafe.Add(a, uint32(gd))) = cJ + 1
aZ:
	ge = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ge
	F = 0
	cK = 46
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[340])))
	Y = Fn5094(m, gg)
	a = m.M
	if Y == F {
		g = F
		h = d
		i = cK
		j = e
		k = f
		goto a
	}
	gh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cL = m.Env.PyObject_IsInstance(m, gh, Y)
	a = m.M
	if cL != -1 {
		goto a0
	}
	o = F
	J = d
	K = cK
	L = e
	p = 0
	N = f
	q = Y
	goto c
aB:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = 0
	cs = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	if l2 != 0 {
		aC = cq
		aD = cr
		aE = cs
		goto S
	}
	d = cq
	e = cr
	f = cs
	goto k
aA:
	fB = m.G5
	if l2 == fB {
		goto a1
	}
	b0 = 31
	if l2 == 0 {
		l = l1
		n = b0
		goto b
	}
	fC = m.G1
	fD = m.G15
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	m.Env.PyErr_SetString(m, fE, fC+56199)
	a = m.M
	l = l1
	n = b0
	goto b
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	x = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x
	if x == 0 {
		ag = l0
		aA = l1
		O = b
		aB = 34
		goto g
	}
	a8 = 34
	b1 = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[341])))
	fG = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[342])))
	fH = m.Env.PyDict_SetItem(m, x, fF, fG)
	a = m.M
	if fH < 0 {
		l = l1
		n = a8
		goto b
	}
	b2 = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[343])))
	fJ = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[344])))
	fK = m.Env.PyDict_SetItem(m, x, fI, fJ)
	a = m.M
	if fK < 0 {
		l = l1
		n = a8
		goto b
	}
	ai = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[345])))
	fM = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[346])))
	fN = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[347])))
	fO = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[348])))
	aG = Fn5096(m, ai+747808, 8, fL, c, fM, fN, fO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aG
	if aG == 0 {
		l = l1
		n = a8
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+76)) = x
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aj {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aj + 1
	if aj == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aj
	if aj != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	fP = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	a9 = fP
a2:
	P = *(*int32)(unsafe.Add(a, uint32(a9)))
	if P == 0 {
		goto a3
	}
	fQ = m.G5
	if P != fQ {
		goto a4
	}
a3:
	b3 = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if b3 != 0 {
		a9 = b3
		goto a2
	}
	ba = 0
	T = ba
	U = ba
	V = ba
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	fS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(fS)+8))
	if aH != 0 {
		goto a6
	}
	b6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b6 + 34498
	fT = m.G18
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_Format(m, fU, b6+55644, b+64)
	a = m.M
	d = T
	e = U
	f = V
	goto k
a4:
	b4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b4 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = b4 + 1
a7:
	bb = *(*int32)(unsafe.Add(a, uint32(P)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < b5 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = b5 + 1
a8:
	fR = m.Env.PyException_GetTraceback(m, P)
	a = m.M
	T = P
	U = bb
	V = fR
	goto a5
a6:
	b7 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < b7 {
		y = aH
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = b7 + 1
	fW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+8))
	y = fX
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	fY = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fZ = m.G28
	if fY == fZ {
		goto ba
	}
	ak = y
	W = 0
	cc = b + 80 | 4
	cd = -2147483645
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f2
	X = Fn5126(m, ak, cc, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	if W == 0 {
		goto N
	}
	ce = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ce {
		goto N
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cf
	if cf != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	cg = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cg {
		goto ae
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ch
	if ch != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ae:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ci
	if X == ci {
		d = T
		e = U
		f = V
		goto k
	}
	cj = Fn5218(m, l0, X, b+124)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ck {
		goto af
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cl
	if cl != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if cj == 1 {
		goto bc
	}
	if cj != 0 {
		d = T
		e = U
		f = V
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cm = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cm {
		goto ag
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = cn
	if cn != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	aC = T
	aD = U
	aE = V
	goto S
ba:
	aI = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < b8 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = b8 + 1
bd:
	b9 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < b9 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = b9 + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aJ
	ca = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ca {
		goto ah
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cb
	if cb != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ah:
	ak = aJ
	W = aI
	cc = b + 80
	cd = 4
	goto bb
bc:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = U
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aK == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	co = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < co {
		goto O
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cp
	if cp != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ah = b
	goto f
aX:
	f6 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+84))
	if -1 < f7 {
		goto l
	}
	if -1 < cA {
		goto l
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(E)+84))
	if f8&1073741824 == 0 {
		goto l
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if f9&64 == 0 {
		goto l
	}
	cB = 1
	if E == r {
		al = cB
		goto i
	}
	be = *(*int32)(unsafe.Add(a, uint32(E)+172))
	if be == 0 {
		goto bf
	}
	cC = *(*int32)(unsafe.Add(a, uint32(be)+8))
	if 1 <= cC {
		goto bg
	}
	cG = 0
bh:
	bi = cG
	goto ad
l:
	gb = m.Env.PyErr_GivenExceptionMatches(m, E, r)
	a = m.M
	bi = gb
	goto ad
i:
	cG = al
	goto bh
bf:
	bh = E
bi:
	if bh == 0 {
		goto bj
	}
	cF = *(*int32)(unsafe.Add(a, uint32(bh)+128))
	if cF != r {
		bh = cF
		goto bi
	}
	al = cB
	goto i
bg:
	bf = be + 16
	bg = cC + -1
bk:
	cD = *(*int32)(unsafe.Add(a, uint32(bf)))
	cE = base.B2i32(cD == r)
	if cD == r {
		al = cE
		goto i
	}
	if bg != 0 {
		bf = bf + 4
		bg = bg + -1
		goto bk
	}
	al = cE
	goto i
bj:
	ga = m.G20
	al = base.B2i32(r == ga)
	goto i
a0:
	cM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cM {
		goto ai
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cN
	if cN != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ai:
	if cL == 0 {
		goto P
	}
	gi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(gi)+20))
	if G != 0 {
		goto bl
	}
	cO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cO + 14536
	gj = m.G18
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = m.Env.PyErr_Format(m, gk, cO+55644, b+48)
	a = m.M
	g = F
	h = d
	i = 47
	j = e
	k = f
	goto a
aj:
	gu = m.G5
	if cZ != gu {
		goto Q
	}
	bm = 50
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[349])))
	z = Fn5094(m, gw)
	a = m.M
	if z == 0 {
		g = F
		h = d
		i = bm
		j = e
		k = f
		goto a
	}
	gx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+16))
	if gy != 0 {
		goto bm
	}
	c0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c0 + 14552
	gz = m.G18
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = m.Env.PyErr_Format(m, gA, c0+55644, b)
	a = m.M
	o = F
	J = d
	K = bm
	L = e
	p = z
	N = f
	q = 0
	goto c
P:
	gt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cZ = gt
	goto aj
bl:
	cP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cP {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cP + 1
bn:
	gm = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[350])))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gn = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(gn)+72))
	if cR == 0 {
		goto bo
	}
	gp = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, bj, cQ)
	a = m.M
	Z = gp
bp:
	cS = 47
	if Z != 0 {
		goto bq
	}
	o = F
	J = d
	K = cS
	L = e
	p = G
	N = f
	q = 0
	goto c
bo:
	gq = m.Env.PyObject_GetAttr(m, bj, cQ)
	a = m.M
	Z = gq
	goto bp
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	bk = m.Env.PyObject_VectorcallMethod(m, gs, b+80, int32(-2147483646), int32(0))
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cT {
		goto ak
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cU
	if cU != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ak:
	cV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cV {
		goto al
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cW
	if cW != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
al:
	if bk == 0 {
		eF = cS
		goto V
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bk
	cX = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cX {
		cZ = bk
		goto aj
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = cY
	if cY != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	goto P
am:
	gI = m.G5
	if db != gI {
		goto br
	}
	aO = 0
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn5132(m, gJ, aO, aO, aO)
	a = m.M
	g = aO
	h = d
	i = 53
	j = e
	k = f
	goto a
Q:
	gH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	db = gH
	goto am
bm:
	gC = *(*int32)(unsafe.Add(a, uint32(z)+4))
	gD = m.G28
	if gC == gD {
		goto bs
	}
	am = z
	c5 = b + 84
	bp = 0
	c6 = -2147483646
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bp
	gE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gG
	bq = Fn5126(m, am, c5, c6)
	a = m.M
	Fn5084(m, bp)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c7 {
		goto an
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c8
	if c8 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
an:
	if bq == 0 {
		eF = bm
		goto V
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bq
	c9 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < c9 {
		db = bq
		goto am
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = da
	if da != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	goto Q
bs:
	bn = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(z)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < c1 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = c1 + 1
bu:
	c2 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < c2 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = c2 + 1
bv:
	c3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c3 {
		goto ao
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c4
	if c4 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ao:
	am = bn
	c5 = b + 80
	bp = bo
	c6 = 3
	goto bt
br:
	gK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if gK == 0 {
		goto bw
	}
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bs
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gM
	aP = 56
	gN = m.G6
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	an = Fn5126(m, gO, b+84, -2147483647)
	a = m.M
	if an == bs {
		g = bs
		h = d
		i = aP
		j = e
		k = f
		goto a
	}
	ao = 0
	gP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn5132(m, an, ao, ao, gP)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dc {
		g = ao
		h = d
		i = aP
		j = e
		k = f
		goto a
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dd
	if dd != 0 {
		g = ao
		h = d
		i = aP
		j = e
		k = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	g = ao
	h = d
	i = aP
	j = e
	k = f
	goto a
bw:
	bt = 58
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[353])))
	H = Fn5094(m, gR)
	a = m.M
	if H == 0 {
		g = F
		h = d
		i = bt
		j = e
		k = f
		goto a
	}
	gS = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gT = m.G28
	if gS == gT {
		goto bx
	}
	bw = 0
	ap = H
	di = b + 84
	dj = -2147483647
by:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bw
	gU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gU
	s = Fn5126(m, ap, di, dj)
	a = m.M
	Fn5084(m, bw)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dk {
		goto ap
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dl
	if dl != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ap:
	aQ = 0
	if s == aQ {
		eD = bt
		goto W
	}
	gV = m.G23
	if s == gV {
		goto aq
	}
	gW = m.G24
	if s == gW {
		goto aq
	}
	gX = m.G5
	if s != gX {
		goto bz
	}
aq:
	gY = m.G23
	dt = base.B2i32(s == gY)
	goto ab
bx:
	bu = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(H)+12))
	de = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < de {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = de + 1
bA:
	df = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < df {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = df + 1
bB:
	dg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dg {
		goto ar
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dh
	if dh != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ar:
	bw = bv
	ap = bu
	di = b + 80
	dj = 2
	goto by
bz:
	dm = 0
	dn = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if dm <= dn {
		dt = dn
		goto ab
	}
	o = dm
	J = d
	K = bt
	L = e
	p = 0
	N = f
	q = s
	goto c
aV:
	do = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < do {
		t = l2
		u = bx
		v = by
		w = bz
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = do + 1
	t = l2
	u = bx
	v = by
	w = bz
	goto e
aU:
	dp = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dp {
		t = l2
		u = bA
		v = bB
		w = bC
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = dp + 1
	t = l2
	u = bA
	v = bB
	w = bC
	goto e
aR:
	aR = 61
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[354])))
	B = Fn5094(m, ho)
	a = m.M
	if B == 0 {
		eD = aR
		goto W
	}
	hp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+12))
	if hq != 0 {
		goto bC
	}
	dK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dK + 39961
	hr = m.G18
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = m.Env.PyErr_Format(m, hs, dK+55644, b+16)
	a = m.M
	o = B
	J = d
	K = aR
	L = e
	p = 0
	N = f
	q = aQ
	goto c
aT:
	he = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hf = m.G28
	if he == hf {
		goto bD
	}
	bG = 0
	dC = b + 84
	aq = A
	dD = -2147483646
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bG
	hg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hi
	ar = Fn5126(m, aq, dC, dD)
	a = m.M
	Fn5084(m, bG)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dE {
		goto as
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dF
	if dF != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
as:
	bH = 0
	dG = 59
	if ar == bH {
		g = bH
		h = d
		i = dG
		j = e
		k = f
		goto a
	}
	dH = Fn5218(m, l0, ar, b+124)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dI {
		goto at
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dJ
	if dJ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
at:
	if dH == 1 {
		goto bF
	}
	if dH != 0 {
		g = bH
		h = d
		i = dG
		j = e
		k = f
		goto a
	}
	hj = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	t = hj
	u = d
	v = e
	w = f
	goto e
bD:
	bE = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dy {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = dy + 1
bG:
	dz = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dz {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dz + 1
bH:
	dA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dA {
		goto au
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dB
	if dB != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
au:
	bG = bF
	dC = b + 80
	aq = bE
	dD = 3
	goto bE
bF:
	hk = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = hk
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = e
	hl = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = hm
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	ah = b
	goto f
bC:
	hu = *(*int32)(unsafe.Add(a, uint32(B)+4))
	hv = m.G28
	if hu == hv {
		goto bI
	}
	as = B
	dP = b + 80 | 4
	bK = 0
	dQ = -2147483645
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bK
	hw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+12))
	hz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hz
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hy
	at = Fn5126(m, as, dP, dQ)
	a = m.M
	Fn5084(m, bK)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dR {
		goto av
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dS
	if dS != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
av:
	bL = 0
	if at == bL {
		g = bL
		h = d
		i = aR
		j = e
		k = f
		goto a
	}
	dT = Fn5218(m, l0, at, b+124)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dU {
		goto aw
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dV
	if dV != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aw:
	if dT == 1 {
		goto bK
	}
	if dT != 0 {
		g = bL
		h = d
		i = aR
		j = e
		k = f
		goto a
	}
	hA = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	t = hA
	u = d
	v = e
	w = f
	goto e
bI:
	bI = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < dL {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dL + 1
bL:
	dM = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < dM {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = dM + 1
bM:
	dN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dN {
		goto ax
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dO
	if dO != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ax:
	as = bI
	dP = b + 80
	bK = bJ
	dQ = 4
	goto bJ
bK:
	hB = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = hB
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = e
	hC = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hC
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	ah = b
	goto f
aP:
	bM = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(I)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < dX {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = dX + 1
bN:
	dY = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < dY {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = dY + 1
bO:
	dZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dZ {
		goto ay
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d0
	if d0 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ay:
	au = bM
	aa = bN
	d1 = b + 80
	d2 = 4
	goto aQ
aK:
	hU = m.G5
	hV = m.Env.PyObject_SetAttr(m, aw, eh, hU)
	a = m.M
	ej = hV
	goto aL
aH:
	bS = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < eQ {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = eQ + 1
bP:
	ax = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if ax != 0 {
		goto bQ
	}
	bT = 0
az:
	ay = bT
	az = bS
	eT = C
	goto aI
bQ:
	eR = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eR {
		bT = ax
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = eR + 1
	bT = ax
	goto az
}
func Fn6821(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, et, b, c, eu, ev, bq, ew, ex, ey, aK, br, ez, eA, bs, eB int32
	var eC, eD, i, eE, P, eF, eG, aL, eH, eI, eJ, bt, s, eK, eL, eM int32
	var eN, eO, aM, bu, bv, eP, Q, bw, bx, D, by, eQ, eR, eS, eT, eU int32
	var G, bz, bA, bB, bC, bD, am, bE, bF, aN, bG, bH, bI, bJ, eV, t int32
	var aO, bK, eW, eX, eY, bL, eZ, e0, e1, R, e2, e3, e4, e5, an, S int32
	var T, bM, e6, e7, e8, e9, fa, bN, U, bO, bP, bQ, aP, bR, bS, fb int32
	var fc, fd, fe, bT, ff, fg, ao, fh, fi, fj, bU, H, bV, bW, fk, fl int32
	var A, fm, fn, aQ, aR, bX, bY, bZ, b0, V, aS, b1, b2, fo, b3, b4 int32
	var b5, W, fp, b6, aT, fq, b7, fr, fs, k, b8, ft, fu, fv, fw, b9 int32
	var ca, cb, fx, fy, fz, fA, fB, fC, cc, fD, fE, fF, fG, fH, fI, cd int32
	var fJ, fK, fL, fM, fN, fO, ce, fP, fQ, fR, fS, fT, fU, cf, cg, ch int32
	var ap, fV, fW, u, fX, ci, aU, fY, cj, fZ, f0, I, f1, f2, aV, aW int32
	var ck, cl, cm, cn, co, aX, X, cp, f3, f4, Y, cq, cr, cs, ct, aY int32
	var cu, cv, cw, aZ, f5, f6, f7, f8, f9, ga, gb, cx, a0, gc, cy, gd int32
	var ge, J, cz, cA, gf, aq, cB, gg, gh, cC, gi, gj, cD, ar, gk, gl int32
	var v, gm, cE, a1, gn, cF, gp, gq, K, gr, gs, a2, a3, cG, cH, cI int32
	var cJ, cK, Z, a4, cL, l, cM, cN, cO, cP, as, gt, gu, gv, gw, cQ int32
	var cR, cS, cT, cU, cV, at, cW, gx, gy, au, gz, gA, aa, cX, cY, cZ int32
	var c0, a5, gB, gC, gD, gE, gF, gG, av, gH, gI, w, gJ, c1, a6, gK int32
	var c2, gL, gM, L, gN, gO, a7, a8, c3, c4, c5, c6, c7, a9, c8, ab int32
	var gP, gQ, ac, c9, da, db, dc, ba, dd, de, df, bb, gR, gS, gT, gU int32
	var gV, gW, f, gX, dg, gY, B, gZ, g0, bc, bd, dh, di, dj, dk, N int32
	var ad, dl, dm, g1, g2, g3, ae, dn, do, dp, dq, be, dr, ds, dt, du int32
	var bf, bg, dv, dw, bh, g4, g5, g6, g7, g8, g9, ha, g, h, aw, af int32
	var ag, ah, dx, dy, dz, dA, n, o, p, q, r, x, ax, dB, dC, dD int32
	var dE, dF, dG, dH, dI, dJ, y, bi, hb, dK, dL, bj, dM, ai, dN, bk int32
	var dO, aj, ak, dP, bl, dQ, dR, dS, dT, ay, dU, dV, dW, dX, dY, dZ int32
	var O, az, aA, hc, hd, aB, d0, d1, d2, d3, d4, d5, z, C, d6, aC int32
	var he, aD, aE, d7, d8, d9, ea, eb, ec, d, e, aF, ed, ee, E, F int32
	var aG, ef, eg, aH, eh, ei, hf, ej, al, ek, el, aI, em, en, aJ, eo int32
	var ep, eq, er, hg, hh, es int32
	var bm, bn, bo, bp int64
	_ = hd
	j = 0
	et = m.G0
	b = et - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch eu {
	case 0:
		goto at
	case 1:
		goto au
	case 2:
		goto av
	case 3:
		goto aw
	case 4:
		goto ax
	case 5:
		goto ay
	case 6:
		goto az
	default:
		es = j
	}
aA:
	m.G0 = b + 64
	return es
d:
	hh = *(*int32)(unsafe.Add(a, uint32(b)+60))
	es = hh
	goto aA
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6716(m, l0)
	a = m.M
	goto d
J:
	if al == 0 {
		goto n
	}
	ek = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ek {
		goto n
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = el
	if el != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
n:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aI == 0 {
		goto o
	}
	em = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < em {
		goto o
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = en
	if en != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
o:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aJ == 0 {
		goto p
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eo {
		goto p
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ep
	if ep != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
p:
	eq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < er {
		goto g
	}
	hg = m.G5
	*(*int32)(unsafe.Add(a, uint32(hg))) = er + 1
	goto g
e:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aG == 0 {
		goto q
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ef {
		goto q
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eg
	if eg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
q:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aH == 0 {
		goto r
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eh {
		goto r
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ei
	if ei != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
r:
	hf = *(*int32)(unsafe.Add(a, uint32(E)+88))
	if hf == 0 {
		goto g
	}
	ej = m.G1
	Fn6829(m)
	a = m.M
	Fn6706(m, ej+92072, F, ej+1201)
	a = m.M
	goto g
a:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aF == 0 {
		E = d
		F = e
		goto e
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ed {
		E = d
		F = e
		goto e
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ee
	if ee != 0 {
		E = d
		F = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	E = d
	F = e
	goto e
h:
	d6 = *(*int32)(unsafe.Add(a, uint32(z)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(d6)))
	he = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(d6))) = he
	aD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aC == 0 {
		goto s
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d7 {
		goto s
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = d8
	if d8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
s:
	if aE == 0 {
		goto t
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d9 {
		goto t
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ea
	if ea != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
t:
	if aD == 0 {
		d = z
		e = C
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eb {
		d = z
		e = C
		goto a
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ec
	if ec != 0 {
		d = z
		e = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	d = z
	e = C
	goto a
f:
	x = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ax
	if n == ax {
		goto u
	}
	dB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dB {
		goto u
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dC
	if dC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if q == 0 {
		goto v
	}
	dD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dD {
		goto v
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dE
	if dE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	if r == 0 {
		goto w
	}
	dF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dF {
		goto w
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dG
	if dG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	if o == 0 {
		goto x
	}
	dH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dH {
		goto x
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dI
	if dI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	dJ = *(*int32)(unsafe.Add(a, uint32(x)+92))
	y = *(*int32)(unsafe.Add(a, uint32(dJ)))
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(dJ))) = bi
	if y == bi {
		goto aB
	}
	hb = m.G5
	if y != hb {
		goto aC
	}
aB:
	if y == 0 {
		goto y
	}
	dK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dK {
		goto y
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dL
	if dL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	dO = 0
	aj = dO
	ak = dO
	dP = bi
aD:
	Fn6827(m, x, b+32, b+28, b+24)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dQ {
		goto K
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = dR
	if dR != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
K:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(x)+92))
	ay = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dP
	if ay == dS {
		goto z
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dU {
		goto z
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dV
	if dV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
z:
	if ak == 0 {
		goto A
	}
	dW = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dW {
		goto A
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dX
	if dX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
A:
	if aj == 0 {
		goto B
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dY {
		goto B
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dZ
	if dZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
B:
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	az = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aA == 0 {
		goto L
	}
	hc = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	if hc == O {
		goto L
	}
	hd = m.Env.PyException_SetTraceback(m, aA, O)
	a = m.M
L:
	aB = *(*int32)(unsafe.Add(a, uint32(x)+88))
	*(*int32)(unsafe.Add(a, uint32(x)+88)) = aA
	if aB == 0 {
		goto C
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d0 {
		goto C
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d1
	if d1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
C:
	if az == 0 {
		goto D
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < d2 {
		goto D
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = d3
	if d3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
D:
	if O == 0 {
		z = x
		C = p
		goto h
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d4 {
		z = x
		C = p
		goto h
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = d5
	if d5 != 0 {
		z = x
		C = p
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	z = x
	C = p
	goto h
M:
	n = 0
	o = dx
	p = dy
	q = dz
	r = dA
	goto f
i:
	dx = af
	dy = ag
	dz = 0
	dA = ah
	goto M
j:
	af = 0
	ag = aw
	ah = W
	goto i
b:
	af = g
	ag = h
	ah = 0
	goto i
aE:
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ha
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	goto d
E:
	bh = 0
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn6739(m, g4, bh, bh)
	a = m.M
	g = bh
	h = 186
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	gX = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if gX != 0 {
		goto E
	}
	dg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dg {
		B = f
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dg + 1
	gY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	B = gY
aF:
	gZ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	g0 = m.G28
	if gZ == g0 {
		goto aG
	}
	N = 0
	ad = B
	dl = b | 4
	dm = -2147483645
aH:
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g3
	ae = Fn6733(m, ad, dl, dm)
	a = m.M
	if N == 0 {
		goto F
	}
	dn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dn {
		goto F
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = do
	if do != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
F:
	dp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dp {
		goto N
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dq
	if dq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
N:
	be = 0
	dr = 181
	if ae == be {
		g = be
		h = dr
		goto b
	}
	ds = Fn6824(m, l0, ae, b+60)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dt {
		goto O
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = du
	if du != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
O:
	if ds == 1 {
		goto aE
	}
	bf = 0
	if ds != 0 {
		n = bf
		o = be
		p = dr
		q = bf
		r = bf
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dv = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dv {
		goto P
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = dw
	if dw != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	goto E
Q:
	cg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cg {
		goto R
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ch
	if ch != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	if cf == 0 {
		goto aI
	}
	ap = 169
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[356])))
	u = Fn6828(m, fW)
	a = m.M
	if u == 0 {
		aw = ap
		goto j
	}
	fX = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[357])))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+36))
	fY = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(fY)+72))
	if cj == 0 {
		goto aJ
	}
	fZ = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, aU, ci)
	a = m.M
	I = fZ
aK:
	if I != 0 {
		goto aL
	}
	dx = 0
	dy = ap
	dz = u
	dA = W
	goto M
az:
	fP = *(*int32)(unsafe.Add(a, uint32(c)+48))
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bp
	fR = *(*int32)(unsafe.Add(a, uint32(c)+56))
	fS = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = bp
	fT = *(*int32)(unsafe.Add(a, uint32(c)+64))
	fU = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fQ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fP
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fS
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fR
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fU
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fT
	if l2 != 0 {
		goto E
	}
	g = 0
	h = 181
	goto b
ay:
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	fK = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bo
	fL = *(*int32)(unsafe.Add(a, uint32(c)+56))
	fM = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = bo
	fN = *(*int32)(unsafe.Add(a, uint32(c)+64))
	fO = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fK
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fJ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fM
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fL
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fO
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fN
	if l2 != 0 {
		goto aM
	}
	g = 0
	h = 178
	goto b
ax:
	fD = *(*int32)(unsafe.Add(a, uint32(c)+48))
	fE = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bn
	fF = *(*int32)(unsafe.Add(a, uint32(c)+56))
	fG = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = bn
	fH = *(*int32)(unsafe.Add(a, uint32(c)+64))
	fI = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fE
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fD
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fG
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fF
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fI
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fH
	if l2 != 0 {
		goto aN
	}
	g = 0
	h = 176
	goto b
aw:
	fx = *(*int32)(unsafe.Add(a, uint32(c)+48))
	fy = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bm
	fz = *(*int32)(unsafe.Add(a, uint32(c)+56))
	fA = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = bm
	fB = *(*int32)(unsafe.Add(a, uint32(c)+64))
	fC = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fy
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fx
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fA
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fz
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fC
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fB
	if l2 != 0 {
		goto aO
	}
	g = 0
	h = 169
	goto b
G:
	ao = 0
	Fn6690(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ao
	Fn6690(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	fh = m.G17
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = Fn6826(m, l1, fi)
	a = m.M
	if fj != 0 {
		goto aP
	}
	z = l1
	C = 164
	goto h
av:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	ff = *(*int32)(unsafe.Add(a, uint32(c)+52))
	fg = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fg
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ff
	if l2 != 0 {
		al = bT
		goto J
	}
	goto G
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	t = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	if t != 0 {
		goto aR
	}
	E = l1
	F = 156
	goto e
k:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < bJ {
		goto g
	}
	eV = m.G5
	*(*int32)(unsafe.Add(a, uint32(eV))) = bJ + 1
	goto g
aS:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bG = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bG {
		goto k
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = bH
	if bH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	goto k
au:
	if l2 != 0 {
		goto k
	}
	d = l1
	e = 151
	goto a
at:
	ev = m.G5
	if l2 == ev {
		goto aT
	}
	bq = 149
	if l2 == 0 {
		d = l1
		e = bq
		goto a
	}
	ew = m.G1
	ex = m.G15
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	m.Env.PyErr_SetString(m, ey, ew+56199)
	a = m.M
	d = l1
	e = bq
	goto a
aT:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	br = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	ez = m.G9
	eA = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[355])))
	if br == ez {
		goto aU
	}
	eB = m.G33
	if br != eB {
		goto aV
	}
aU:
	eC = Fn6823(m, aK, bs)
	a = m.M
	i = eC
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	if i != 0 {
		goto aX
	}
	E = l1
	F = 150
	goto e
aV:
	eD = m.Env.PyObject_GetItem(m, aK, bs)
	a = m.M
	i = eD
	goto aW
aX:
	eE = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[358])))
	eF = m.G5
	if P != eF {
		goto aY
	}
	eG = m.G5
	if i != eG {
		goto l
	}
	Q = 0
m:
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bw {
		goto S
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bx
	if bx != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	if Q == 0 {
		goto aQ
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	by = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < by {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = by + 1
aZ:
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eS
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	G = m.Env.PyObject_VectorcallMethod(m, eU, b, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		goto T
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bA
	if bA != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	if G != 0 {
		goto a0
	}
	d = l1
	e = 151
	goto a
a1:
	eP = m.Env.PyUnicode_Equal(m, i, P)
	a = m.M
	Q = base.B2i32(eP == 0)
	goto m
l:
	bt = 150
	s = m.Env.PyObject_RichCompare(m, i, P, int32(3))
	a = m.M
	if s == 0 {
		d = l1
		e = bt
		goto a
	}
	eK = m.G23
	if s == eK {
		goto U
	}
	eL = m.G24
	if s == eL {
		goto U
	}
	eM = m.G5
	if s != eM {
		goto a2
	}
U:
	eN = m.G23
	aM = base.B2i32(s == eN)
a3:
	bu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bu {
		goto V
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bv
	if bv != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
V:
	if 0 <= aM {
		Q = aM
		goto m
	}
	d = l1
	e = bt
	goto a
aY:
	aL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eH = m.G22
	if aL == eH {
		goto l
	}
	eI = m.G25
	if aL != eI {
		goto a4
	}
	if i != P {
		goto l
	}
	Q = 0
	goto m
a4:
	eJ = m.G11
	if aL != eJ {
		goto l
	}
	if i != P {
		goto a1
	}
	Q = 0
	goto m
a2:
	eO = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	aM = eO
	goto a3
a0:
	bB = Fn6824(m, l0, G, b+60)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bC {
		goto W
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bD
	if bD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
W:
	if bB == 1 {
		goto a5
	}
	if bB == 0 {
		goto aS
	}
	E = l1
	F = 151
	goto e
a5:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if am == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bE {
		goto H
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bF
	if bF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto d
aR:
	aO = 156
	bK = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[360])))
	eX = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[361])))
	eY = m.Env.PyDict_SetItem(m, t, eW, eX)
	a = m.M
	if eY < 0 {
		d = l1
		e = aO
		goto a
	}
	bL = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[362])))
	e0 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[363])))
	e1 = m.Env.PyDict_SetItem(m, t, eZ, e0)
	a = m.M
	if e1 < 0 {
		d = l1
		e = aO
		goto a
	}
	R = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[364])))
	e3 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[365])))
	e4 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[366])))
	e5 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[367])))
	an = Fn6704(m, R+772804, 8, e2, c, e3, e4, e5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	if an == 0 {
		d = l1
		e = aO
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(an)+76)) = t
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < S {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = S + 1
	if S == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = S
	if S != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	Fn6825(m, l1, b+48, b+44, b+40)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	bM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bM {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bM + 1
a6:
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e6
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e8
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[359])))
	bN = 0
	U = m.Env.PyObject_VectorcallMethod(m, fa, b, int32(-2147483644), bN)
	a = m.M
	Fn6690(m, T)
	a = m.M
	if U == bN {
		goto G
	}
	bO = Fn6824(m, l0, U, b+60)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bP {
		goto X
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bQ
	if bQ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
X:
	if bO == 1 {
		goto a7
	}
	if bO != 0 {
		goto G
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bR = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bR {
		goto Y
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = bS
	if bS != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	fb = *(*int32)(unsafe.Add(a, uint32(b)+48))
	al = fb
	goto J
a7:
	fc = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = fe
	Fn6726(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto d
aP:
	bU = m.G1
	Fn6706(m, bU+91833, 164, bU+1201)
	a = m.M
	Fn6827(m, l1, b+52, b+56, b+36)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bV {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bV + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	bW = 166
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[368])))
	A = Fn6828(m, fl)
	a = m.M
	if A == 0 {
		g = 0
		h = bW
		goto b
	}
	fm = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fn = m.G28
	if fm == fn {
		goto a9
	}
	V = A
	aS = 0
	b1 = b + 4
	b2 = -2147483647
ba:
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	fo = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fo
	b3 = Fn6733(m, V, b1, b2)
	a = m.M
	Fn6690(m, aS)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b4 {
		goto Z
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b5
	if b5 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Z:
	W = 0
	if b3 == W {
		aw = bW
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b3
	fp = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[369])))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+36))
	fq = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(fq)+72))
	if b7 == 0 {
		goto bb
	}
	fr = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, aT, b6)
	a = m.M
	k = fr
bc:
	b8 = 167
	if k == 0 {
		aw = b8
		goto j
	}
	ft = m.G23
	if k == ft {
		goto aa
	}
	fu = m.G24
	if k == fu {
		goto aa
	}
	fv = m.G5
	if k != fv {
		goto bd
	}
aa:
	fw = m.G23
	cf = base.B2i32(k == fw)
	goto Q
a9:
	aQ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bX {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bX + 1
be:
	bY = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bY {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bY + 1
bf:
	bZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bZ {
		goto ab
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b0
	if b0 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ab:
	V = aQ
	aS = aR
	b1 = b
	b2 = 2
	goto ba
bb:
	fs = m.Env.PyObject_GetAttr(m, aT, b6)
	a = m.M
	k = fs
	goto bc
bd:
	b9 = 0
	ca = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if b9 <= ca {
		cf = ca
		goto Q
	}
	cb = 0
	n = k
	o = b9
	p = b8
	q = cb
	r = cb
	goto f
aO:
	cc = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cc {
		f = l2
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cc + 1
	f = l2
	goto c
aN:
	cd = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cd {
		f = l2
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cd + 1
	f = l2
	goto c
aM:
	ce = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ce {
		f = l2
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ce + 1
	f = l2
	goto c
aI:
	gb = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[370])))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	gc = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if cy == 0 {
		goto bg
	}
	gd = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, a0, cx)
	a = m.M
	J = gd
bh:
	if J != 0 {
		goto bi
	}
	af = 0
	ag = 170
	ah = W
	goto i
aJ:
	f0 = m.Env.PyObject_GetAttr(m, aU, ci)
	a = m.M
	I = f0
	goto aK
aL:
	f1 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	f2 = m.G28
	if f1 == f2 {
		goto bj
	}
	co = b | 4
	aX = 0
	X = u
	cp = -2147483645
bk:
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	Y = Fn6733(m, X, co, cp)
	a = m.M
	Fn6690(m, aX)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cq {
		goto ac
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cr
	if cr != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ac:
	cs = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cs {
		goto ad
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ct
	if ct != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ad:
	aY = 0
	if Y == aY {
		g = aY
		h = ap
		goto b
	}
	cu = Fn6824(m, l0, Y, b+60)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cv {
		goto ae
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cw
	if cw != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ae:
	if cu == 1 {
		goto bl
	}
	aZ = 0
	if cu != 0 {
		n = aZ
		o = aY
		p = ap
		q = aZ
		r = aZ
		goto f
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	f = f5
	goto c
bj:
	aV = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ck {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = ck + 1
bm:
	cl = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cl {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cl + 1
bn:
	cm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cm {
		goto af
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cn
	if cn != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
af:
	co = b
	aX = aW
	X = aV
	cp = 4
	goto bk
bl:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = H
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ga
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto d
bg:
	ge = m.Env.PyObject_GetAttr(m, a0, cx)
	a = m.M
	J = ge
	goto bh
bi:
	cz = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cz {
		goto ag
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cA
	if cA != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ag:
	gf = m.G5
	if J != gf {
		goto bo
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cB {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cB + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	gg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gh
	cC = 0
	gi = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[371])))
	cD = m.Env.PyObject_VectorcallMethod(m, gj, b, int32(-2147483645), cC)
	a = m.M
	Fn6690(m, aq)
	a = m.M
	if cD != 0 {
		f = cD
		goto c
	}
	g = cC
	h = 172
	goto b
bo:
	ar = 175
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[372])))
	v = Fn6828(m, gl)
	a = m.M
	if v == 0 {
		aw = ar
		goto j
	}
	gm = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[370])))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	gn = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(gn)+72))
	if cF == 0 {
		goto bq
	}
	gp = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, a1, cE)
	a = m.M
	K = gp
br:
	if K == 0 {
		af = v
		ag = ar
		ah = W
		goto i
	}
	gr = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gs = m.G28
	if gr == gs {
		goto bs
	}
	cK = b + 4
	Z = v
	a4 = 0
	cL = -2147483647
bt:
	*(*int32)(unsafe.Add(a, uint32(b))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	l = Fn6733(m, Z, cK, cL)
	a = m.M
	Fn6690(m, a4)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cM {
		goto ah
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cN
	if cN != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ah:
	cO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cO {
		goto ai
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cP
	if cP != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ai:
	as = 0
	if l == as {
		g = as
		h = ar
		goto b
	}
	gt = m.G23
	if l == gt {
		goto aj
	}
	gu = m.G24
	if l == gu {
		goto aj
	}
	gv = m.G5
	if l != gv {
		goto bu
	}
aj:
	gw = m.G23
	cT = base.B2i32(l == gw)
bv:
	cU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cU {
		goto ak
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cV
	if cV != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ak:
	if cT == 0 {
		goto bw
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cW = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cW {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cW + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	gx = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gy
	au = 0
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[370])))
	aa = m.Env.PyObject_VectorcallMethod(m, gA, b, int32(-2147483645), au)
	a = m.M
	Fn6690(m, at)
	a = m.M
	cX = 176
	if aa == au {
		g = au
		h = cX
		goto b
	}
	cY = Fn6824(m, l0, aa, b+60)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cZ {
		goto al
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c0
	if c0 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
al:
	if cY == 1 {
		goto by
	}
	a5 = 0
	if cY != 0 {
		n = a5
		o = au
		p = cX
		q = a5
		r = a5
		goto f
	}
	gB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	f = gB
	goto c
bq:
	gq = m.Env.PyObject_GetAttr(m, a1, cE)
	a = m.M
	K = gq
	goto br
bs:
	a2 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cG {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cG + 1
bz:
	cH = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cH {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cH + 1
bA:
	cI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cI {
		goto am
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cJ
	if cJ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
am:
	cK = b
	Z = a2
	a4 = a3
	cL = 2
	goto bt
bu:
	cQ = 0
	cR = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if cQ <= cR {
		cT = cR
		goto bv
	}
	cS = 0
	n = l
	o = cS
	p = ar
	q = cS
	r = cQ
	goto f
bw:
	av = 178
	gH = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[356])))
	w = Fn6828(m, gI)
	a = m.M
	if w == 0 {
		g = as
		h = av
		goto b
	}
	gJ = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[370])))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	gK = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(gK)+72))
	if c2 == 0 {
		goto bB
	}
	gL = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, a6, c1)
	a = m.M
	L = gL
bC:
	if L == 0 {
		af = as
		ag = av
		ah = w
		goto i
	}
	gN = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gO = m.G28
	if gN == gO {
		goto bD
	}
	c7 = b | 4
	a9 = 0
	c8 = -2147483645
	ab = w
bE:
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	gP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gQ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	ac = Fn6733(m, ab, c7, c8)
	a = m.M
	Fn6690(m, a9)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c9 {
		goto an
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = da
	if da != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
an:
	db = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < db {
		goto ao
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dc
	if dc != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ao:
	ba = 0
	if ac == ba {
		g = ba
		h = av
		goto b
	}
	dd = Fn6824(m, l0, ac, b+60)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < de {
		goto ap
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = df
	if df != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ap:
	if dd == 1 {
		goto bF
	}
	bb = 0
	if dd != 0 {
		n = bb
		o = ba
		p = av
		q = bb
		r = bb
		goto f
	}
	gR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	f = gR
	goto c
by:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = H
	gC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = gG
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	goto d
bB:
	gM = m.Env.PyObject_GetAttr(m, a6, c1)
	a = m.M
	L = gM
	goto bC
bD:
	a7 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < c3 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = c3 + 1
bG:
	c4 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < c4 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = c4 + 1
bH:
	c5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c5 {
		goto aq
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c6
	if c6 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aq:
	c7 = b
	a9 = a8
	c8 = 4
	ab = a7
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = H
	gS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = gW
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	goto d
aG:
	bc = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dh {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = dh + 1
bI:
	di = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < di {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = di + 1
bJ:
	dj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dj {
		goto ar
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dk
	if dk != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ar:
	N = bd
	ad = bc
	dl = b
	dm = 4
	goto aH
aC:
	bj = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dM {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dM + 1
bK:
	ai = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if ai != 0 {
		goto bL
	}
	bk = 0
as:
	aj = bk
	ak = bj
	dP = y
	goto aD
bL:
	dN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dN {
		bk = ai
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dN + 1
	bk = ai
	goto as
}
func Fn9643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, eY, b, aR, aq, bs, aS, bt, aT, bu, aU, bv, aV, bw, aW, bx int32
	var aX, eZ, e0, aY, by, aZ, bz, a0, bA, a1, bB, a2, bC, ar, e1, e2 int32
	var e3, a3, e4, e5, bD, a4, bE, a5, e6, bF, bG, a6, L, N, e7, e8 int32
	var e9, fa, bH, fb, r, fc, d, j, h, y, O, bI, fd, a7, fe, bJ int32
	var a8, z, ff, fg, fh, fi, fj, as, bK, bL, fk, ad, a9, bM, ba, bN int32
	var bO, bP, bQ, ae, bR, bb, bc, bd, fl, fm, be, bS, fn, fo, af, bT int32
	var fp, fq, ag, bU, at, bV, fr, fs, J, bW, ft, fu, bX, bY, fv, au int32
	var fw, fx, fy, bZ, fz, b0, b1, fA, fB, fC, fD, b2, b3, fE, b4, b5 int32
	var fF, b6, fG, b7, fH, b8, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR int32
	var bf, fS, b9, ca, fT, cb, cc, fU, fV, fW, cd, fX, ce, cf, fY, fZ int32
	var cg, f0, f1, f2, ch, ci, f3, cj, f4, ck, f5, cl, f6, f7, f8, f9 int32
	var ga, gb, gc, gd, ge, gf, v, c, gg, cm, gh, cn, gi, gj, t, co int32
	var gk, gl, gm, gn, cp, cq, cr, cs, ct, av, gp, gq, cu, cv, cw, e int32
	var gr, cx, gs, cy, gt, gu, u, bg, gv, gw, gx, gy, cz, cA, gz, gA int32
	var gB, gC, cB, cC, cD, gD, gE, cE, gF, cF, gG, gH, gI, gJ, s, gK int32
	var gL, cG, aw, cH, gM, cI, gN, gO, gP, bh, ax, cJ, cK, cL, cM, P int32
	var cN, bi, cO, cP, cQ, cR, cS, Q, cT, cU, cV, cW, cX, bj, gQ, gR int32
	var gS, f, cY, cZ, K, gT, gU, c0, c1, bk, gV, c2, ah, gW, D, c3 int32
	var c4, c5, ay, c6, gX, c7, c8, ai, gY, gZ, c9, da, db, dc, g0, g1 int32
	var g2, g3, g4, A, dd, aj, az, aA, aB, aC, g5, g, g6, de, aD, df int32
	var dg, dh, di, dj, dk, dl, dm, g7, g8, dn, g9, ha, hb, ak, do, dp int32
	var dq, dr, hc, hd, ds, w, dt, du, he, hf, hg, hh, dv, dw, dx, dy int32
	var dz, hi, hj, R, bl, dA, dB, dC, hk, hl, hm, hn, ho, hp, hq, hr int32
	var dD, dE, hs, S, al, dF, dG, dH, dI, B, C, dJ, dK, q, i, dL int32
	var bm, ht, dM, dN, am, hu, x, dO, dP, hv, hw, dQ, aE, dR, hx, hy int32
	var hz, hA, hB, hC, hD, hE, hF, dS, aF, dT, dU, dV, dW, dX, bn, hG int32
	var dY, dZ, an, hH, T, d0, d1, hI, d2, d3, d4, d5, d6, d7, U, V int32
	var W, d8, d9, ea, hJ, hK, hL, hM, hN, eb, ec, ed, ee, E, F, G int32
	var H, I, ef, eg, eh, ei, ej, ek, el, em, bo, k, l, n, o, p int32
	var en, X, Y, Z, aa, ab, eo, ep, eq, er, es, et, eu, ev, aG, ew int32
	var ex, aH, ey, ez, aI, eA, eB, aJ, eC, eD, aK, eE, eF, ao, aL, hO int32
	var hP, hQ, aM, eG, eH, aN, eI, eJ, aO, eK, eL, aP, eM, eN, aQ, eO int32
	var eP, eQ, ap int32
	var eR, hR, hS, hT, eS, eT, hU, hV, eU, eV int64
	var ac, hW, hX, eW, bp, hY, eX, bq, hZ, h0 float64
	_, _, _, _, _, _, _, _, _ = e3, fQ, ge, gY, g4, hd, hC, hN, hQ
	br = 0
	eR = 0
	eY = m.G0
	b = eY - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eR
	aR = m.G1
	hR = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[373])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[374])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[375])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hT
	if l3 == br {
		goto O
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto l
	}
	if aq == 0 {
		goto O
	}
	bs = l1 + l2<<2
	switch l2 {
	case 0:
		goto aP
	case 1:
		goto P
	case 2:
		goto Q
	case 3:
		goto R
	case 4:
		goto S
	case 5:
		goto aQ
	default:
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 5
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar + 62562
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ar + 21592
	e1 = m.G15
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = m.Env.PyErr_Format(m, e2, ar+102398, b+80)
	a = m.M
m:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if aN == 0 {
		goto x
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eI {
		goto x
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eJ
	if eJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
x:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if aO == 0 {
		goto y
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eK {
		goto y
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eL
	if eL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
y:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if aP == 0 {
		goto z
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eM {
		goto z
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eN
	if eN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if aQ == 0 {
		goto A
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eO {
		goto A
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eP
	if eP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
A:
	eQ = m.G1
	Fn9551(m, eQ+62541, 197, eQ+1909)
	a = m.M
	ap = 0
n:
	m.G0 = b + 208
	return ap
l:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if aM == 0 {
		goto m
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eG {
		goto m
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eH
	if eH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	goto m
h:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 5
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aL + 62562
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aL + 21592
	hO = m.G15
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = m.Env.PyErr_Format(m, hP, aL+102398, b+112)
	a = m.M
	goto l
aS:
	ao = N + 2
	goto h
aT:
	ao = N + 3
	goto h
o:
	fb = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[376])))
	fc = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(b)+192))
	j = *(*int32)(unsafe.Add(a, uint32(b)+188))
	h = *(*int32)(unsafe.Add(a, uint32(b)+184))
	y = *(*int32)(unsafe.Add(a, uint32(b)+180))
	O = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if r == fc {
		goto T
	}
	if d == r {
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fd = m.G22
	if bI != fd {
		goto aU
	}
	ac = *(*float64)(unsafe.Add(a, uint32(d)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 15 < uint32(a7) {
		goto aV
	}
	fe = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if base.F64_lt(ac, base.F64_convert_i32_s(fe*(1-a7&3))) != 0 {
		J = r
		goto i
	}
d:
	bY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fv = m.G22
	if bY != fv {
		goto aW
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fw = m.G22
	if au != fw {
		goto aX
	}
	hW = *(*float64)(unsafe.Add(a, uint32(d)+8))
	hX = *(*float64)(unsafe.Add(a, uint32(j)+8))
	fx = m.Env.PyFloat_FromDouble(m, base.F64_sub(hW, hX))
	a = m.M
	v = fx
c:
	if v != 0 {
		c = v
		goto e
	}
p:
	el = 0
	em = 210
aY:
	bo = 0
	k = bo
	l = bo
	n = bo
	o = el
	p = em
a:
	en = m.G1
	Fn9551(m, en+62541, p, en+1909)
	a = m.M
	X = 0
	Y = k
	Z = l
	aa = n
	ab = o
U:
	if aa == 0 {
		goto B
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eo {
		goto B
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ep
	if ep != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
B:
	if ab == 0 {
		goto C
	}
	eq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eq {
		goto C
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = er
	if er != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
C:
	if Z == 0 {
		goto D
	}
	es = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < es {
		goto D
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = et
	if et != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
D:
	if Y == 0 {
		goto E
	}
	eu = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eu {
		goto E
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ev
	if ev != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
E:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if aG == 0 {
		goto F
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ew {
		goto F
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ex
	if ex != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
F:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if aH == 0 {
		goto G
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ey {
		goto G
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ez
	if ez != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
G:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if aI == 0 {
		goto H
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eA {
		goto H
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eB
	if eB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
H:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if aJ == 0 {
		goto I
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eC {
		goto I
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eD
	if eD != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
I:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if aK == 0 {
		ap = X
		goto n
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eE {
		ap = X
		goto n
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eF
	if eF != 0 {
		ap = X
		goto n
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	ap = X
	goto n
V:
	bD = (1 - l2) & 3
	if bD == 0 {
		a6 = l2
		goto aZ
	}
	a4 = b + 176 + l2<<2
	bE = bD
	a5 = l2
a0:
	e6 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if e6 == 0 {
		ao = a5
		goto h
	}
	bF = a5 + 1
	bG = bE + -1
	if bG != 0 {
		a4 = a4 + 4
		bE = bG
		a5 = bF
		goto a0
	}
	a6 = bF
aZ:
	if uint32(l2+-2) < 3 {
		goto o
	}
	L = b + 176 + a6<<2
	N = a6
a1:
	e7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if e7 == 0 {
		ao = N
		goto h
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if e8 != 0 {
		goto a2
	}
	ao = N + 1
	goto h
aP:
	a3 = 0
	e4 = m.G1
	e5 = Fn9625(m, l3, bs, b+144, a3, b+176, l2, aq, e4+62562, a3)
	a = m.M
	if e5 < a3 {
		goto l
	}
	goto V
O:
	if l2 != 5 {
		goto aR
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < by {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = by + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bz {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bz + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bA {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bA + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bB {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bB + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bC {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bC + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = a2
	goto o
P:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bx {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bx + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aW
	aX = 0
	eZ = m.G1
	e0 = Fn9625(m, l3, bs, b+144, aX, b+176, l2, aq, eZ+62562, aX)
	a = m.M
	if e0 < aX {
		goto l
	}
	if 4 < uint32(l2) {
		goto o
	}
	goto V
Q:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bw {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bw + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aV
	goto P
R:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bv {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bv + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aU
	goto Q
S:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bu {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bu + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aT
	goto R
aQ:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bt {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bt + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aS
	goto S
a2:
	e9 = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if e9 == 0 {
		goto aS
	}
	fa = *(*int32)(unsafe.Add(a, uint32(L+12)))
	if fa == 0 {
		goto aT
	}
	bH = N + 4
	if bH != 5 {
		L = L + 16
		N = bH
		goto a1
	}
	goto o
e:
	gg = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[377])))
	gh = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(gh)+72))
	if cn == 0 {
		goto bd
	}
	gi = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, O, cm)
	a = m.M
	t = gi
be:
	co = 214
	if t == 0 {
		eh = co
		goto W
	}
	gk = m.G23
	if t == gk {
		goto X
	}
	gl = m.G24
	if t == gl {
		goto X
	}
	gm = m.G5
	if t != gm {
		goto bf
	}
X:
	gn = m.G23
	cr = base.B2i32(t == gn)
bg:
	cs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cs {
		goto Y
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ct
	if ct != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Y:
	if cr == 0 {
		goto Z
	}
	av = 0
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[378])))
	cu = Fn9644(m, c, gq)
	a = m.M
	if av <= cu {
		goto bh
	}
	cv = 0
	k = av
	l = cv
	n = c
	o = cv
	p = co
	goto a
aa:
	el = bX
	em = 207
	goto aY
i:
	bW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bW {
		c = J
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bW + 1
	ft = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[376])))
	c = fu
	goto e
ab:
	if bV == 0 {
		goto d
	}
	fr = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[376])))
	J = fs
	goto i
q:
	bV = int32(uint32(at) >> 31)
	goto ab
J:
	if ag == 0 {
		goto d
	}
	if ad&2 != 0 {
		goto bi
	}
	bU = ag
bj:
	at = bU
	goto q
bk:
	fp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ag = fp - fq
	goto J
r:
	bT = 0
	if af < bT {
		bX = bT
		goto aa
	}
	bV = af
	goto ab
T:
	fn = m.Env.PyObject_RichCompare(m, d, r, int32(0))
	a = m.M
	fo = Fn9634(m, fn)
	a = m.M
	af = fo
	goto r
aU:
	fk = m.G25
	if bI != fk {
		goto T
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if ad != a9 {
		goto bl
	}
	ae = int32(uint32(ad) >> 3)
bm:
	if ae == 0 {
		goto d
	}
	if ae == 1 {
		goto bk
	}
	bR = ae<<2 + 8
	bb = ae
	bc = d + bR
	bd = r + bR
bn:
	fl = *(*int32)(unsafe.Add(a, uint32(bc)))
	fm = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = fl - fm
	if uint32(bb) < 2 {
		ag = be
		goto J
	}
	bS = -4
	if be == 0 {
		bb = bb + -1
		bc = bc + bS
		bd = bd + bS
		goto bn
	}
	ag = be
	goto J
aV:
	if uint64(base.I64_reinterpret_f64(ac)<<1) < 18437736874454810624 {
		goto bo
	}
	if base.F64_lt(ac, float64(0)) == 0 {
		goto d
	}
	J = r
	goto i
bo:
	bJ = a7 & 3
	if base.F64_ge(ac, float64(0)) == 0 {
		goto bp
	}
	if 1 < uint32(bJ) {
		goto d
	}
	if base.F64_lt(ac, float64(1.073741824e+09)) != 0 {
		J = r
		goto i
	}
bq:
	a8 = 0
	z = m.Env.PyObject_RichCompare(m, d, r, a8)
	a = m.M
	if z == a8 {
		bX = a8
		goto aa
	}
	ff = m.G23
	if z == ff {
		goto ac
	}
	fg = m.G24
	if z == fg {
		goto ac
	}
	fh = m.G5
	if z != fh {
		goto br
	}
ac:
	fi = m.G23
	as = base.B2i32(z == fi)
bs:
	bK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bK {
		af = as
		goto r
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bL
	if bL != 0 {
		af = as
		goto r
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	af = as
	goto r
bp:
	if bJ == 0 {
		J = r
		goto i
	}
	if base.F64_gt(ac, float64(-1.073741824e+09)) != 0 {
		goto d
	}
	goto bq
br:
	fj = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	as = fj
	goto bs
bl:
	bM = 3
	ba = ad & bM
	bN = a9 & bM
	if !(uint32(ba) <= uint32(bN)) {
		at = -1
		goto q
	}
	if !(uint32(bN) <= uint32(ba)) {
		at = 1
		goto q
	}
	bO = 3
	bP = int32(uint32(ad) >> (uint(bO) % 32))
	bQ = (bP - int32(uint32(a9)>>(uint(bO)%32))) * (1 - ba)
	if bQ != 0 {
		at = bQ
		goto q
	}
	ae = bP
	goto bm
bi:
	bU = 0 - ag
	goto bj
s:
	c = d
	goto e
aW:
	fR = m.G25
	if bY != fR {
		goto bt
	}
	bf = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fS = m.G25
	if bf != fS {
		goto bu
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(b9) {
		goto bv
	}
	ca = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 15 < uint32(ca) {
		goto ad
	}
	fT = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cb = fT * (1 - ca&3)
	if cb != 0 {
		goto bw
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cc + 1
	c = d
	goto e
aX:
	fy = m.G25
	if au != fy {
		goto bx
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 15 < uint32(bZ) {
		goto by
	}
	fz = *(*int32)(unsafe.Add(a, uint32(j)+12))
	b0 = fz * (1 - bZ&3)
	if b0 != 0 {
		goto bz
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b1 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b1 + 1
	goto s
bx:
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(au)+87)))
	if fC&1 == 0 {
		goto K
	}
	fD = m.G22
	b2 = *(*int32)(unsafe.Add(a, uint32(fD)+48))
	if b2 == 0 {
		goto K
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	if b3 == 0 {
		goto K
	}
	fE = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, d, j)
	a = m.M
	v = fE
	goto c
L:
	hY = *(*float64)(unsafe.Add(a, uint32(d)+8))
	fB = m.Env.PyFloat_FromDouble(m, base.F64_sub(hY, bp))
	a = m.M
	v = fB
	goto c
bz:
	bp = base.F64_convert_i32_s(b0)
	goto L
by:
	eW = m.Env.PyLong_AsDouble(m, j)
	a = m.M
	if base.F64_ne(eW, float64(-1)) != 0 {
		bp = eW
		goto L
	}
	fA = m.Env.PyErr_Occurred(m)
	a = m.M
	if fA == 0 {
		bp = float64(-1)
		goto L
	}
	goto p
K:
	b4 = *(*int32)(unsafe.Add(a, uint32(au)+48))
	if b4 == 0 {
		goto t
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	if b5 == 0 {
		goto t
	}
	fF = m.G42
	b6 = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, d, j)
	a = m.M
	if fF != b6 {
		v = b6
		goto c
	}
	fG = m.G42
	b7 = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < b7 {
		goto t
	}
	fH = m.G42
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = b8
	if b8 != 0 {
		goto t
	}
	fI = m.G42
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 45
	fJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+12))
	fL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fM
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fK
	fN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 144
	fO = m.G15
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = m.Env.PyErr_Format(m, fP, fN+102789, b+48)
	a = m.M
	goto p
bt:
	gf = m.Env.PyNumber_Subtract(m, d, j)
	a = m.M
	v = gf
	goto c
M:
	ch = *(*int32)(unsafe.Add(a, uint32(bf)+48))
	if ch == 0 {
		goto u
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	if ci == 0 {
		goto u
	}
	f3 = m.G42
	cj = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, d, j)
	a = m.M
	if f3 != cj {
		v = cj
		goto c
	}
	f4 = m.G42
	ck = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < ck {
		goto u
	}
	f5 = m.G42
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(f5))) = cl
	if cl != 0 {
		goto u
	}
	f6 = m.G42
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 45
	f7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ga
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f8
	gb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 144
	gc = m.G15
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_Format(m, gd, gb+102789, b+64)
	a = m.M
	goto p
bu:
	fZ = m.G22
	if bf != fZ {
		goto M
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(cg) {
		goto bA
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bq = base.F64_convert_i32_s(f0 * (1 - cg&3))
ae:
	hZ = *(*float64)(unsafe.Add(a, uint32(j)+8))
	f2 = m.Env.PyFloat_FromDouble(m, base.F64_sub(bq, hZ))
	a = m.M
	v = f2
	goto c
ad:
	fX = m.G25
	ce = *(*int32)(unsafe.Add(a, uint32(fX)+48))
	if ce == 0 {
		goto M
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	if cf == 0 {
		goto M
	}
	fY = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, d, j)
	a = m.M
	v = fY
	goto c
bv:
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if fW&1 == 0 {
		goto ad
	}
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cd {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cd + 1
	c = d
	goto e
bw:
	fU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fV = m.Env.PyLong_FromSsize_t(m, fU*(1-b9&3)-cb)
	a = m.M
	v = fV
	goto c
bA:
	eX = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(eX, float64(-1)) != 0 {
		bq = eX
		goto ae
	}
	f1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f1 != 0 {
		goto p
	}
	bq = float64(-1)
	goto ae
bd:
	gj = m.Env.PyObject_GetAttr(m, O, cm)
	a = m.M
	t = gj
	goto be
af:
	ek = 0
	k = ek
	l = ek
	n = c
	o = ei
	p = ej
	goto a
W:
	ei = 0
	ej = eh
	goto af
f:
	ef = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ef {
		k = F
		l = G
		n = c
		o = H
		p = I
		goto a
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eg
	if eg != 0 {
		k = F
		l = G
		n = c
		o = H
		p = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	k = F
	l = G
	n = c
	o = H
	p = I
	goto a
ag:
	ee = 0
	E = eb
	F = ee
	G = ec
	H = ee
	I = ed
	goto f
bf:
	cp = 0
	cq = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if cp <= cq {
		cr = cq
		goto bg
	}
	eb = t
	ec = cp
	ed = 214
	goto ag
ah:
	E = x
	F = q
	G = e
	H = i
	I = 223
	goto f
ai:
	hJ = *(*int32)(unsafe.Add(a, uint32(dX)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hJ
	hK = m.G1
	hL = m.G15
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = m.Env.PyErr_Format(m, hM, hK+60018, b+16)
	a = m.M
	k = q
	l = e
	n = c
	o = i
	p = 224
	goto a
j:
	d8 = m.G5
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < d9 {
		X = d8
		Y = U
		Z = V
		aa = c
		ab = W
		goto U
	}
	ea = m.G5
	*(*int32)(unsafe.Add(a, uint32(ea))) = d9 + 1
	X = ea
	Y = U
	Z = V
	aa = c
	ab = W
	goto U
aj:
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
	U = d5
	V = d6
	W = d7
	goto j
g:
	dL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dL)+56))
	if bm == 0 {
		goto ak
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if ht == 0 {
		goto ak
	}
	dM = 223
	dN = m.G5
	am = m.Env.PySlice_New(m, dN, i, dN)
	a = m.M
	if am == 0 {
		k = q
		l = e
		n = c
		o = i
		p = dM
		goto a
	}
	hu = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	x = m.T0[hu].(func(*base.Module, int32, int32) int32)(m, e, am)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dO {
		goto al
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dP
	if dP != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
al:
	if x == 0 {
		k = q
		l = e
		n = c
		o = i
		p = dM
		goto a
	}
	hv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hw = m.G12
	if hv != hw {
		goto bB
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dQ <= aE {
		goto am
	}
	if aE <= dQ>>1 {
		goto am
	}
	dR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dR {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = dR + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aE + 1
	hx = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(hx+aE<<2))) = x
v:
	dV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dV {
		goto an
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dW
	if dW != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
an:
	dX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(dX)+56))
	if bn == 0 {
		goto ai
	}
	hG = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if hG == 0 {
		goto ai
	}
	dY = 224
	dZ = m.G5
	an = m.Env.PySlice_New(m, i, dZ, dZ)
	a = m.M
	if an == 0 {
		k = q
		l = e
		n = c
		o = i
		p = dY
		goto a
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	T = m.T0[hH].(func(*base.Module, int32, int32) int32)(m, e, an)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < d0 {
		goto ao
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = d1
	if d1 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ao:
	if T == 0 {
		k = q
		l = e
		n = c
		o = i
		p = dY
		goto a
	}
	hI = Fn9649(m, y, T)
	a = m.M
	if 0 <= hI {
		goto bD
	}
	E = T
	F = q
	G = e
	H = i
	I = 224
	goto f
ap:
	q = 0
	i = c
	goto g
aq:
	E = dJ
	F = dK
	G = e
	H = c
	I = 217
	goto f
b:
	k = B
	l = e
	n = c
	o = c
	p = C
	goto a
ar:
	cP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cP {
		goto as
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cQ
	if cQ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
as:
	if cO == 0 {
		goto ap
	}
	cR = 0
	cS = m.Env.PyObject_Size(m, e)
	a = m.M
	if cS == -1 {
		B = cR
		C = bg
		goto b
	}
	Q = m.Env.PyLong_FromSsize_t(m, cS)
	a = m.M
	if Q == 0 {
		B = cR
		C = bg
		goto b
	}
	cT = 0
	cU = Fn9647(m, Q, c)
	a = m.M
	if cU < cT {
		dJ = Q
		dK = cT
		goto aq
	}
	cV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cV {
		goto at
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cW
	if cW != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
at:
	if cU == 0 {
		goto ap
	}
	cX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cX {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cX + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c
	bj = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e
	f = m.Env.PyObject_VectorcallMethod(m, gS, b+144, int32(-2147483644), int32(0))
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cY {
		goto au
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cZ
	if cZ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
au:
	if f != 0 {
		goto bF
	}
	k = 0
	l = e
	n = c
	o = c
	p = 220
	goto a
Z:
	gz = m.G23
	if h == gz {
		goto av
	}
	gA = m.G24
	if h == gA {
		goto av
	}
	gB = m.G5
	if h != gB {
		goto bG
	}
av:
	gC = m.G23
	cD = base.B2i32(h == gC)
bH:
	if cD != 0 {
		goto aw
	}
	gD = *(*int32)(unsafe.Add(a, uint32(y)+4))
	gE = m.G12
	if gD != gE {
		goto bI
	}
	cE = *(*int32)(unsafe.Add(a, uint32(y)+8))
	gF = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if cE <= gF>>1 {
		goto bJ
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = cF
	gG = *(*int32)(unsafe.Add(a, uint32(y)+12))
	gH = *(*int32)(unsafe.Add(a, uint32(gG+cF<<2)))
	s = gH
ax:
	if s != 0 {
		goto bK
	}
	eh = 230
	goto W
bh:
	if cu == 0 {
		goto Z
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cw {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cw + 1
bL:
	e = Fn9638(m, y, -1, 1)
	a = m.M
	if e == 0 {
		k = av
		l = 0
		n = c
		o = c
		p = 216
		goto a
	}
	gr = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[381])))
	gs = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(gs)+72))
	if cy == 0 {
		goto bM
	}
	gt = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, O, cx)
	a = m.M
	u = gt
bN:
	bg = 217
	if u == 0 {
		B = av
		C = bg
		goto b
	}
	gv = m.G23
	if u == gv {
		goto ay
	}
	gw = m.G24
	if u == gw {
		goto ay
	}
	gx = m.G5
	if u != gx {
		goto bO
	}
ay:
	gy = m.G23
	cO = base.B2i32(u == gy)
	goto ar
bM:
	gu = m.Env.PyObject_GetAttr(m, O, cx)
	a = m.M
	u = gu
	goto bN
bO:
	cz = 0
	cA = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if cz <= cA {
		cO = cA
		goto ar
	}
	dJ = u
	dK = cz
	goto aq
bG:
	cB = 0
	cC = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if cB <= cC {
		cD = cC
		goto bH
	}
	ei = cB
	ej = 229
	goto af
aw:
	bi = 0
	U = bi
	V = bi
	W = bi
	goto j
bI:
	gJ = Fn9646(m, y)
	a = m.M
	s = gJ
	goto ax
bJ:
	gI = Fn9645(m, y)
	a = m.M
	s = gI
	goto ax
bK:
	gK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gL = m.G12
	if gK != gL {
		goto bP
	}
	cG = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cG <= aw {
		goto az
	}
	if aw <= cG>>1 {
		goto az
	}
	cH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cH {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cH + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aw + 1
	gM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(gM+aw<<2))) = s
w:
	cL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cL {
		goto aw
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cM
	P = 0
	if cM != 0 {
		U = P
		V = P
		W = P
		goto j
	}
	d4 = s
	d5 = P
	d6 = P
	d7 = P
	goto aj
aA:
	eb = s
	ec = cN
	ed = 230
	goto ag
bP:
	gO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = h
	bh = 0
	ax = m.Env.PyObject_VectorcallMethod(m, gP, b+144, int32(-2147483646), bh)
	a = m.M
	if ax == bh {
		cN = bh
		goto aA
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cJ {
		goto w
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cK
	if cK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto w
az:
	cI = 0
	gN = m.Env.PyList_Append(m, h, s)
	a = m.M
	if cI <= gN {
		goto w
	}
	cN = cI
	goto aA
bF:
	K = 221
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[378])))
	c0 = Fn9644(m, f, gU)
	a = m.M
	if c0 < 0 {
		B = f
		C = K
		goto b
	}
	if c0 == 0 {
		q = f
		i = c
		goto g
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(c1)+56))
	if bk == 0 {
		goto aB
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if gV == 0 {
		goto aB
	}
	c2 = m.G5
	ah = m.Env.PySlice_New(m, c2, f, c2)
	a = m.M
	if ah == 0 {
		B = f
		C = K
		goto b
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	D = m.T0[gW].(func(*base.Module, int32, int32) int32)(m, e, ah)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c3 {
		goto aC
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c4
	if c4 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aC:
	if D == 0 {
		B = f
		C = K
		goto b
	}
	c5 = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[383])))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[384])))
	if c6 < 1 {
		goto aD
	}
	gX = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	if gX != 16 {
		goto aD
	}
	c7 = m.G1
	c8 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[384]))) = c8
	ai = *(*int32)(unsafe.Add(a, uint32(c7+944548+c8<<2)+900))
	eS = 0
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = eS
	*(*int64)(unsafe.Add(a, uint32(ai))) = eS
	gY = m.Env.PyObject_Init(m, ai, ay)
	a = m.M
	m.Env.PyObject_GC_Track(m, ai)
	a = m.M
	A = ai
bR:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = D
	dd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dd {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = dd + 1
bS:
	aj = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[385])))
	aA = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[386])))
	aB = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[387])))
	aC = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[388])))
	g5 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[389])))
	g = m.Env.X_PyObject_GC_New(m, g5)
	a = m.M
	if g == 0 {
		ak = A
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = A
	g6 = m.G2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g6 + 5313
	de = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < de {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = de + 1
bT:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = aD
	*(*uint8)(unsafe.Add(a, uint32(g)+60)) = uint8(aD)
	eT = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = eT
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = eT
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aD
	if aA == aD {
		goto aE
	}
	df = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < df {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = df + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = aA
	if aB == 0 {
		goto aF
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dg {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dg + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = aB
	if az == 0 {
		goto aG
	}
	dh = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dh {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = dh + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = az
	if aC == 0 {
		goto aH
	}
	di = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < di {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = di + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = aC
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dj {
		goto aI
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dk
	if dk != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aI:
	dl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dl {
		goto aJ
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dm
	if dm != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aJ:
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+60)))
	g8 = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+60)) = uint8(g8)
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dn
	if g7 == dn {
		goto bU
	}
	g9 = m.G1
	ha = m.G35
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	m.Env.PyErr_SetString(m, hb, g9+45484)
	a = m.M
bV:
	dH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dH {
		B = f
		C = K
		goto b
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dI
	if dI != 0 {
		B = f
		C = K
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	B = f
	C = K
	goto b
bU:
	hc = m.G5
	hd = Fn9565(m, g, hc, b+144)
	a = m.M
	ds = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+60)) = uint8(ds)
	w = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if w == ds {
		goto bV
	}
	dt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dt {
		goto aK
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = du
	if du != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aK:
	he = m.G23
	if w == he {
		goto aL
	}
	hf = m.G24
	if w == hf {
		goto aL
	}
	hg = m.G5
	if w != hg {
		goto bW
	}
aL:
	hh = m.G23
	dw = base.B2i32(w == hh)
bX:
	dx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dx {
		goto aM
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dy
	if dy != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aM:
	if dw != 0 {
		goto bY
	}
	q = f
	i = c
	goto g
N:
	do = 221
	dp = m.G1
	Fn9551(m, dp+25653, do, dp+1909)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dq {
		goto aN
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dr
	if dr != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aN:
	E = D
	F = f
	G = e
	H = c
	I = do
	goto f
aB:
	g0 = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g0
	g1 = m.G1
	g2 = m.G15
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_Format(m, g3, g1+60018, b+32)
	a = m.M
	k = f
	l = e
	n = c
	o = c
	p = K
	goto a
aD:
	gZ = *(*int32)(unsafe.Add(a, uint32(ay)+152))
	c9 = m.T0[gZ].(func(*base.Module, int32, int32) int32)(m, ay, 0)
	a = m.M
	if c9 != 0 {
		A = c9
		goto bR
	}
	da = m.G5
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < db {
		ak = da
		goto N
	}
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(dc))) = db + 1
	ak = dc
	goto N
bW:
	dv = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if 0 <= dv {
		dw = dv
		goto bX
	}
	E = w
	F = f
	G = e
	H = c
	I = 221
	goto f
bY:
	dz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hi = m.G25
	hj = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[376])))
	if dz != hi {
		goto bZ
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bl&1 == 0 {
		goto b0
	}
	dA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dA {
		al = R
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = dA + 1
	al = R
aO:
	dF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dF {
		q = f
		i = al
		goto g
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dG
	if dG != 0 {
		q = f
		i = al
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = f
	i = al
	goto g
k:
	if S != 0 {
		al = S
		goto aO
	}
	k = f
	l = e
	n = c
	o = c
	p = 222
	goto a
b1:
	dD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if dB != 0 {
		goto b2
	}
	dE = dD
b3:
	hs = m.Env.PyLong_FromLong(m, dE+1)
	a = m.M
	S = hs
	goto k
bZ:
	hp = m.G22
	if dz != hp {
		goto b4
	}
	h0 = *(*float64)(unsafe.Add(a, uint32(f)+8))
	hq = m.Env.PyFloat_FromDouble(m, base.F64_add(h0, float64(1)))
	a = m.M
	S = hq
	goto k
b0:
	dB = bl & 2
	dC = int32(uint32(bl) >> 3)
	if dC == 1 {
		goto b1
	}
	if dC != 2 {
		goto b5
	}
	hU = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	hV = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	eU = hU<<30 | hV
	if dB != 0 {
		goto b6
	}
	eV = eU
b7:
	hk = m.Env.PyLong_FromLongLong(m, eV+1)
	a = m.M
	S = hk
	goto k
b5:
	hl = m.G25
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+48))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = m.T0[hn].(func(*base.Module, int32, int32) int32)(m, f, R)
	a = m.M
	S = ho
	goto k
b6:
	eV = 0 - eU
	goto b7
b4:
	hr = m.Env.PyNumber_Add(m, f, R)
	a = m.M
	S = hr
	goto k
b2:
	dE = 0 - dD
	goto b3
bB:
	hE = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = h
	dS = 0
	aF = m.Env.PyObject_VectorcallMethod(m, hF, b+144, int32(-2147483646), dS)
	a = m.M
	if aF == dS {
		goto ah
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dT {
		goto v
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dU
	if dU != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	goto v
am:
	hD = m.Env.PyList_Append(m, h, x)
	a = m.M
	if 0 <= hD {
		goto v
	}
	goto ah
ak:
	hy = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = hy
	hz = m.G1
	hA = m.G15
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_Format(m, hB, hz+60018, b)
	a = m.M
	k = q
	l = e
	n = c
	o = i
	p = 223
	goto a
bD:
	d2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d2 {
		U = q
		V = e
		W = i
		goto j
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = d3
	if d3 != 0 {
		U = q
		V = e
		W = i
		goto j
	}
	d4 = T
	d5 = q
	d6 = e
	d7 = i
	goto aj
}
func Fn10541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gJ, b, bE, gK, cO, bF, bG, cP, bH, cQ, bI, cR, bJ, gL, gM, cS int32
	var gN, cT, gO, cU, bK, cV, gP, cW, gQ, cX, bL, cY, aV, cZ, bM, gR int32
	var aW, gS, gT, gU, aX, c0, c1, bN, aY, c2, c3, aZ, c4, bO, bP, bQ int32
	var c5, gV, c6, gW, c7, c8, gX, c9, gY, da, db, a0, dc, g, l, bR int32
	var j, dd, de, df, gZ, bS, g0, aj, dg, O, g1, dh, di, dj, g2, g3 int32
	var g4, a1, dk, dl, a2, dm, dn, a3, do, dp, dq, dr, g5, g6, g7, ds int32
	var n, g8, g9, bT, bU, dt, du, dv, dw, P, dx, ak, dy, d, dz, dA int32
	var dB, dC, dD, ha, hb, dE, dF, a4, dG, hc, bV, a5, dH, hd, dI, bW int32
	var dJ, dK, al, he, hf, hg, hh, bX, dL, dM, dN, hi, hj, hk, a6, dO int32
	var a7, dP, bY, dQ, dR, dS, bZ, dT, am, an, ao, dU, dV, h, dW, dX int32
	var hl, hm, a8, Q, dY, hn, R, ho, ap, dZ, hp, hq, d0, d1, d2, d3 int32
	var d4, d5, d6, S, e, i, d7, d8, d9, ea, hr, hs, b0, eb, ht, hu int32
	var a9, hv, ec, hw, ed, hx, k, ee, hy, b1, hz, aq, ef, eg, hA, hB int32
	var hC, eh, o, hD, hE, b2, b3, ei, ej, ek, el, em, en, T, ar, c int32
	var eo, ep, eq, er, es, b4, et, hF, hG, eu, ev, ba, ew, hH, b5, bb int32
	var ex, hI, b6, bc, ey, hJ, b7, bd, ez, hK, eA, b8, eB, eC, as, hL int32
	var hM, hN, hO, eD, eE, eF, hP, hQ, hR, be, eG, bf, eH, bg, eI, bh int32
	var eJ, b9, eK, eL, eM, eN, ca, eO, eP, at, au, av, aw, ax, eQ, eR int32
	var f, eS, eT, hS, hT, U, V, bi, hU, cb, s, eU, hV, C, hW, W int32
	var hX, ay, hY, hZ, eV, eW, eX, eY, eZ, e0, e1, e2, t, u, v, p int32
	var w, e3, e4, e5, e6, h0, h1, h2, h3, e7, e8, e9, h4, h5, cc, fa int32
	var h6, h7, bj, h8, fb, h9, fc, ia, D, ib, ic, cd, fd, id, ie, bk int32
	var ig, fe, ih, ff, ii, E, ij, ik, ce, fg, il, im, bl, in, fh, io int32
	var fi, ip, F, iq, ir, cf, fj, is, it, bm, iu, fk, iv, fl, iw, x int32
	var y, z, A, fm, ix, cg, iy, az, fn, fo, iz, iA, iB, fp, q, iC int32
	var iD, ch, ci, fq, fr, fs, ft, fu, fv, aA, X, Y, fw, fx, fy, fz int32
	var fA, iE, iF, aB, aC, fB, fC, cj, ck, fD, fE, bn, G, bo, B, r int32
	var fF, fG, fH, fI, fJ, fK, iG, fL, iH, fM, iI, iJ, fN, fO, cl, cm int32
	var aD, aE, aF, aG, aH, fP, fQ, iK, iL, iM, iN, iO, bp, cn, fR, fS int32
	var fT, fU, fV, fW, bq, br, bs, bt, bu, bv, bw, fX, co, cp, cq, fY int32
	var fZ, iP, iQ, iR, iS, iT, f0, cr, cs, ct, cu, cv, cw, cx, cy, aI int32
	var cz, cA, cB, cC, cD, cE, cF, cG, cH, aJ, f1, f2, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, Z int32
	var aa, ab, ac, ad, gd, ge, gf, gg, gh, gi, gj, H, I, ae, J, gk int32
	var K, cI, cJ, af, cK, ag, aT, ah, ai, gl, gm, gn, gp, gq, gr, gs int32
	var gt, gu, gv, cL, cM, cN, bx, by, bz, gw, gx, L, N, gy, gz, bA int32
	var gA, gB, bB, gC, gD, bC, gE, gF, bD, gG, gH, aU int32
	var gI, iU, iV int64
	_, _, _, _, _, _, _, _, _ = gU, g1, g4, hh, hk, hO, hR, iO, iT
	gJ = m.G0
	b = gJ - 208
	m.G0 = b
	gI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gI
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gI
	bE = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gK
	iU = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[391])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = iV
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto Q
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bF < 0 {
		goto l
	}
	if bF == 0 {
		goto Q
	}
	switch l2 {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	case 3:
		goto aK
	default:
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 8781
	g1 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aM
	}
	dh = O + 4913
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dh
	if l2 < 1 {
		goto aO
	}
	di = 3
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = di
	if l2 < 1 {
		goto aQ
	}
	dj = O + 21592
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dj
	g2 = m.G15
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_Format(m, g3, O+102398, b)
	a = m.M
c:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if a1 == 0 {
		goto m
	}
	dk = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dk {
		goto m
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dl
	if dl != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
m:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if a2 == 0 {
		goto n
	}
	dm = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dm {
		goto n
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = dn
	if dn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
n:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if a3 == 0 {
		goto o
	}
	do = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < do {
		goto o
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = dp
	if dp != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
o:
	dq = m.G1
	Fn10340(m, dq+8768, 557, dq+2409)
	a = m.M
	aU = 0
d:
	m.G0 = b + 208
	return aU
e:
	if N == 0 {
		goto p
	}
	gy = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gy {
		goto p
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gz
	if gz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
p:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bA == 0 {
		goto q
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gA {
		goto q
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gB
	if gB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
q:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bB == 0 {
		goto r
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gC {
		goto r
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gD
	if gD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
r:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bC == 0 {
		goto s
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gE {
		goto s
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gF
	if gF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
s:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bD == 0 {
		aU = L
		goto d
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gG {
		aU = L
		goto d
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gH
	if gH != 0 {
		aU = L
		goto d
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	aU = L
	goto d
U:
	gw = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gw {
		L = by
		N = bz
		goto e
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gx
	if gx != 0 {
		L = by
		N = bz
		goto e
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	L = by
	N = bz
	goto e
V:
	if cL == 0 {
		L = cM
		N = cN
		goto e
	}
	bx = cL
	by = cM
	bz = cN
	goto U
t:
	gl = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gl {
		goto W
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gm
	if gm != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
W:
	if af == 0 {
		goto u
	}
	gn = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gn {
		goto u
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gp
	if gp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
u:
	if ah == 0 {
		goto v
	}
	gq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gq {
		goto v
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gr
	if gr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
v:
	if ai == 0 {
		goto w
	}
	gs = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gs {
		goto w
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gt
	if gt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
w:
	if ag == 0 {
		goto x
	}
	gu = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gu {
		goto x
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gv
	if gv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
x:
	cL = cI
	cM = cJ
	cN = cK
	goto V
a:
	gk = m.G1
	Fn10340(m, gk+8768, ae, gk+2409)
	a = m.M
	K = 0
	if J == K {
		cL = H
		cM = K
		cN = I
		goto V
	}
	cI = H
	cJ = K
	af = K
	cK = I
	ag = K
	aT = J
	ah = K
	ai = K
	goto t
X:
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
	H = gf
	I = gh
	ae = gi
	J = gj
	goto a
f:
	gd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gd {
		H = Z
		I = ab
		ae = ac
		J = ad
		goto a
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ge
	if ge != 0 {
		H = Z
		I = ab
		ae = ac
		J = ad
		goto a
	}
	gf = Z
	gg = aa
	gh = ab
	gi = ac
	gj = ad
	goto X
Y:
	if aS == 0 {
		goto y
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < f3 {
		goto y
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = f4
	if f4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
y:
	if aN == 0 {
		goto z
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < f5 {
		goto z
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = f6
	if f6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
z:
	if aR == 0 {
		goto A
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < f7 {
		goto A
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = f8
	if f8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
A:
	if aK == 0 {
		goto B
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < f9 {
		goto B
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ga
	if ga != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
B:
	if aM != 0 {
		goto aS
	}
	H = aL
	I = aO
	ae = aP
	J = aQ
	goto a
C:
	f1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < f1 {
		goto Z
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = f2
	if f2 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
Z:
	aK = cG
	aL = cz
	aM = cA
	aN = cB
	aO = cC
	aP = cD
	aQ = cE
	aR = cF
	aS = cH
	goto Y
aa:
	aI = 0
	if cy == aI {
		aK = aI
		aL = cr
		aM = aI
		aN = cs
		aO = ct
		aP = cu
		aQ = cv
		aR = cw
		aS = cx
		goto Y
	}
	cz = cr
	cA = aI
	cB = cs
	cC = ct
	cD = cu
	cE = cv
	cF = cw
	cG = aI
	cH = cx
	aJ = cy
	goto C
D:
	fY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fY {
		goto ab
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fZ
	if fZ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	iP = Fn10502(m)
	a = m.M
	if iP != 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = co
	iQ = m.G1
	iR = m.G35
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = m.Env.PyErr_Format(m, iS, iQ+44210, b+112)
	a = m.M
aT:
	f0 = 0
	cr = j
	cs = 0
	ct = g
	cu = 579
	cv = f0
	cw = f0
	cx = Q
	cy = cq
	goto aa
g:
	fX = m.G1
	Fn10340(m, fX+8768, bt, fX+2409)
	a = m.M
	cI = bq
	cJ = 0
	af = br
	cK = bs
	ag = bu
	aT = e
	ah = bv
	ai = bw
	goto t
ac:
	bq = fR
	br = fS
	bs = fT
	bt = fU
	bu = 0
	bv = fV
	bw = fW
	goto g
ad:
	cn = 0
	fR = k
	fS = cn
	fT = i
	fU = 582
	fV = cn
	fW = cn
	goto ac
h:
	Z = k
	aa = c
	ab = i
	ac = bp
	ad = e
	goto f
b:
	fP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fP {
		goto ae
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fQ
	if fQ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ae:
	iK = Fn10502(m)
	a = m.M
	if iK != 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aF
	iL = m.G1
	iM = m.G35
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	iO = m.Env.PyErr_Format(m, iN, iL+44210, b+64)
	a = m.M
aU:
	cr = k
	cs = aE
	ct = i
	cu = 582
	cv = e
	cw = aD
	cx = aH
	cy = V
	goto aa
af:
	if e9 != 0 {
		x = t
		y = u
		z = v
		A = w
		goto i
	}
	h4 = m.G5
	if w != h4 {
		D = w
		goto E
	}
	h5 = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[395])))
	fa = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < fa {
		bj = cc
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = fa + 1
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[395])))
	bj = h7
aV:
	h8 = m.G5
	fb = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 1073741823 < fb {
		D = bj
		goto E
	}
	h9 = m.G5
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(h9))) = fc
	if fc != 0 {
		D = bj
		goto E
	}
	ia = m.G5
	m.Env.X_Py_Dealloc(m, ia)
	a = m.M
	D = bj
E:
	ib = m.G5
	if t != ib {
		E = t
		goto F
	}
	ic = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[395])))
	fd = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < fd {
		bk = cd
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = fd + 1
	id = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[395])))
	bk = ie
aW:
	ig = m.G5
	fe = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < fe {
		E = bk
		goto F
	}
	ih = m.G5
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(ih))) = ff
	if ff != 0 {
		E = bk
		goto F
	}
	ii = m.G5
	m.Env.X_Py_Dealloc(m, ii)
	a = m.M
	E = bk
F:
	ij = m.G5
	if u != ij {
		F = u
		goto G
	}
	ik = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[395])))
	fg = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < fg {
		bl = ce
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = fg + 1
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[395])))
	bl = im
aX:
	in = m.G5
	fh = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < fh {
		F = bl
		goto G
	}
	io = m.G5
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(io))) = fi
	if fi != 0 {
		F = bl
		goto G
	}
	ip = m.G5
	m.Env.X_Py_Dealloc(m, ip)
	a = m.M
	F = bl
G:
	iq = m.G5
	if v != iq {
		x = E
		y = F
		z = v
		A = D
		goto i
	}
	ir = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[395])))
	fj = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < fj {
		bm = cf
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = fj + 1
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[395])))
	bm = it
aY:
	iu = m.G5
	fk = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < fk {
		x = E
		y = F
		z = bm
		A = D
		goto i
	}
	iv = m.G5
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(iv))) = fl
	if fl != 0 {
		x = E
		y = F
		z = bm
		A = D
		goto i
	}
	iw = m.G5
	m.Env.X_Py_Dealloc(m, iw)
	a = m.M
	x = E
	y = F
	z = bm
	A = D
i:
	fm = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[393])))
	cg = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[396])))
	iy = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, ix, cg, iy)
	a = m.M
	if az == 0 {
		goto aZ
	}
	fn = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fn {
		q = az
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = fn + 1
	q = az
ag:
	iC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	iD = m.G28
	if iC == iD {
		goto a0
	}
	fu = -2147483643
	fv = b + 176 | 4
	aA = q
	X = 0
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = X
	Y = Fn10330(m, aA, fv, fu)
	a = m.M
	if X == 0 {
		goto H
	}
	fw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fw {
		goto H
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fx
	if fx != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
H:
	fy = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fy {
		goto ah
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fz
	if fz != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ah:
	if Y != 0 {
		goto a2
	}
	cl = 588
	cm = 0
ai:
	bq = p
	br = x
	bs = A
	bt = cl
	bu = cm
	bv = y
	bw = z
	goto g
I:
	e8 = m.G1
	Fn10340(m, e8+8768, 579, e8+2409)
	a = m.M
	bx = j
	by = 0
	bz = g
	goto U
J:
	g8 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g9 = m.G28
	if g8 == g9 {
		goto a3
	}
	P = 0
	dx = b + 180
	ak = n
	dy = -2147483646
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = P
	d = Fn10330(m, ak, dx, dy)
	a = m.M
	if P == 0 {
		goto K
	}
	dz = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dz {
		goto K
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dA
	if dA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
K:
	dB = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dB {
		goto aj
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dC
	if dC != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aj:
	if d == 0 {
		goto I
	}
	dD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ha = m.G29
	if dD == ha {
		goto a5
	}
	hb = m.G12
	if dD != hb {
		goto a6
	}
	dE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dE != 3 {
		al = dE
		goto ak
	}
	dF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dG {
		bV = dF
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dG + 1
	hc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bV = hc
a7:
	a5 = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dH {
		dI = bV
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = dH + 1
	hd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dI = hd
a8:
	bW = *(*int32)(unsafe.Add(a, uint32(dI)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if dJ <= 1073741823 {
		dR = a4
		dS = dJ
		bZ = bW
		dT = a5
		goto al
	}
	am = a4
	an = bW
	ao = a5
am:
	dU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dU {
		S = am
		e = an
		i = ao
		goto j
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dV
	if dV == 0 {
		d3 = am
		d4 = d
		d5 = an
		d6 = ao
		goto an
	}
	S = am
	e = an
	i = ao
j:
	d7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d7 {
		goto ao
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d8
	if d8 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ao:
	d9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d9 {
		goto ap
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ea
	if ea != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ap:
	hr = m.G5
	if S != hr {
		k = S
		goto L
	}
	hs = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[395])))
	eb = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < eb {
		a9 = b0
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = eb + 1
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[395])))
	a9 = hu
a9:
	hv = m.G5
	ec = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < ec {
		k = a9
		goto L
	}
	hw = m.G5
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(hw))) = ed
	if ed != 0 {
		k = a9
		goto L
	}
	hx = m.G5
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
	k = a9
L:
	ee = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[393])))
	b1 = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[397])))
	hz = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, hy, b1, hz)
	a = m.M
	if aq == 0 {
		goto ba
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ef {
		o = aq
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = ef + 1
	o = aq
aq:
	hD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hE = m.G28
	if hD == hE {
		goto bb
	}
	em = -2147483645
	en = b + 176 | 4
	T = 0
	ar = o
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = T
	c = Fn10330(m, ar, en, em)
	a = m.M
	if T == 0 {
		goto M
	}
	eo = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eo {
		goto M
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ep
	if ep != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
M:
	eq = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eq {
		goto ar
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = er
	if er != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ar:
	es = 0
	if c != 0 {
		goto bd
	}
	b4 = 0
	bq = k
	br = b4
	bs = i
	bt = 582
	bu = es
	bv = b4
	bw = b4
	goto g
be:
	dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if dr == 0 {
		goto bf
	}
	g5 = m.G17
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_GivenExceptionMatches(m, dr, g6)
	a = m.M
	if g7 == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	ds = Fn10347(m, bS)
	a = m.M
	if ds == 0 {
		goto I
	}
	n = ds
	goto J
N:
	j = *(*int32)(unsafe.Add(a, uint32(b)+160))
	dd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dd {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dd + 1
bg:
	de = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < de {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = de + 1
bh:
	df = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[393])))
	bS = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[394])))
	g0 = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, gZ, bS, g0)
	a = m.M
	if aj == 0 {
		goto be
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dg {
		n = aj
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dg + 1
	n = aj
	goto J
Q:
	bN = 0
	switch l2 + -1 {
	case 0:
		bO = bN
		bP = bN
		goto as
	case 1:
		c3 = bN
		goto at
	case 2:
		goto bi
	default:
		goto aL
	}
l:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aX == 0 {
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < c0 {
		goto c
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = c1
	if c1 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	goto c
R:
	bJ = 0
	gL = m.G1
	gM = Fn10470(m, l3, l1+l2<<2, b+176, bJ, b+160, l2, bF, gL+8781, bJ)
	a = m.M
	if gM < bJ {
		goto l
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cS != 0 {
		bK = cS
		goto bj
	}
	gN = m.G5
	cT = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < cT {
		goto bk
	}
	gO = m.G5
	*(*int32)(unsafe.Add(a, uint32(gO))) = cT + 1
bk:
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cU
	bK = cU
bj:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cV != 0 {
		bL = cV
		goto bl
	}
	gP = m.G23
	cW = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < cW {
		goto bm
	}
	gQ = m.G23
	*(*int32)(unsafe.Add(a, uint32(gQ))) = cW + 1
bm:
	cX = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cX
	bL = cX
bl:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if cY != 0 {
		bM = cY
		goto bn
	}
	aV = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cZ {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cZ + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aV
	bM = aV
bn:
	if l2 != 0 {
		g = bK
		l = bM
		bR = bL
		goto N
	}
	gR = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if gR != 0 {
		g = bK
		l = bM
		bR = bL
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aW + 8781
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aW + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aW + 102944
	gS = m.G15
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, aW+102398, b+128)
	a = m.M
	goto l
S:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	cR = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cR {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cR + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bI
	goto R
T:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cQ {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cQ + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bH
	goto S
aK:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cP {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cP + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bG
	goto T
as:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	c5 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < c5 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = c5 + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bQ
	if bO != 0 {
		c8 = bO
		goto bt
	}
	gV = m.G5
	c6 = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < c6 {
		goto bu
	}
	gW = m.G5
	*(*int32)(unsafe.Add(a, uint32(gW))) = c6 + 1
bu:
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c7
	c8 = c7
bt:
	if bP != 0 {
		db = bP
		goto bv
	}
	gX = m.G23
	c9 = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < c9 {
		goto bw
	}
	gY = m.G23
	*(*int32)(unsafe.Add(a, uint32(gY))) = c9 + 1
bw:
	da = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = da
	db = da
bv:
	a0 = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dc {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dc + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a0
	g = c8
	l = a0
	bR = db
	goto N
at:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < c4 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = c4 + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aZ
	bO = aZ
	bP = c3
	goto as
bi:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < c2 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = c2 + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aY
	c3 = aY
	goto at
aM:
	dh = O + 5666
	goto aN
aO:
	di = 1
	goto aP
aQ:
	dj = O + 102944
	goto aR
a3:
	bT = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < dt {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = dt + 1
bA:
	du = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < du {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = du + 1
bB:
	dv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dv {
		goto au
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dw
	if dw != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
au:
	P = bU
	dx = b + 176
	ak = bT
	dy = 3
	goto a4
an:
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
	S = d3
	e = d5
	i = d6
	goto j
bC:
	dW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dW {
		goto av
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dX
	if dX != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
av:
	hl = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(hm)+112))
	Q = m.T0[a8].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if Q != 0 {
		goto bD
	}
	dY = 0
	co = hl + 21592
	cp = dY
	cq = dY
	goto D
aw:
	Z = j
	aa = d
	ab = g
	ac = 579
	ad = 0
	goto f
a6:
	h = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if h != 0 {
		goto bC
	}
	goto aw
al:
	*(*int32)(unsafe.Add(a, uint32(bZ))) = dS + 1
	am = dR
	an = bZ
	ao = dT
	goto am
bE:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dO = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dO {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = dO + 1
bF:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dP = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dP {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = dP + 1
bG:
	bY = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dQ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741824 <= dQ {
		am = a6
		an = bY
		ao = a7
		goto am
	}
	dR = a6
	dS = dQ
	bZ = bY
	dT = a7
	goto al
ak:
	if al < 4 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 3
	he = m.G1
	hf = m.G35
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = m.Env.PyErr_Format(m, hg, he+102482, b+80)
	a = m.M
	goto aw
a5:
	dK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dK == 3 {
		goto bE
	}
	al = dK
	goto ak
bH:
	bX = 0
	dL = 579
	if al < bX {
		Z = j
		aa = d
		ab = g
		ac = dL
		ad = bX
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	dM = m.G1
	if al == 1 {
		goto bI
	}
	dN = 21592
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dM + dN
	hi = m.G35
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = m.Env.PyErr_Format(m, hj, dM+44210, b+96)
	a = m.M
	Z = j
	aa = d
	ab = g
	ac = dL
	ad = bX
	goto f
bI:
	dN = 102944
	goto bJ
bD:
	hn = m.G1
	R = m.T0[a8].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if R == 0 {
		co = hn + 102944
		cp = 1
		cq = 0
		goto D
	}
	ho = m.G1
	ap = m.T0[a8].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if ap == 0 {
		co = ho + 21592
		cp = 2
		cq = R
		goto D
	}
	dZ = 0
	hp = m.T0[a8].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	hq = Fn10500(m, hp, 3)
	a = m.M
	if !(dZ <= hq) {
		d0 = 0
		cz = j
		cA = dZ
		cB = ap
		cC = g
		cD = 579
		cE = d0
		cF = h
		cG = d0
		cH = Q
		aJ = R
		goto C
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d1 {
		S = Q
		e = ap
		i = R
		goto j
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d2
	if d2 != 0 {
		S = Q
		e = ap
		i = R
		goto j
	}
	d3 = Q
	d4 = h
	d5 = ap
	d6 = R
	goto an
ba:
	eg = m.Env.PyErr_Occurred(m)
	a = m.M
	if eg == 0 {
		goto bK
	}
	hA = m.G17
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_GivenExceptionMatches(m, eg, hB)
	a = m.M
	if hC == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bK:
	eh = Fn10347(m, b1)
	a = m.M
	if eh == 0 {
		goto ad
	}
	o = eh
	goto aq
bb:
	b2 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ei {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = ei + 1
bL:
	ej = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ej {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = ej + 1
bM:
	ek = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ek {
		goto ax
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = el
	if el != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ax:
	em = 4
	en = b + 176
	T = b3
	ar = b2
	goto bc
bd:
	et = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hF = m.G29
	if et == hF {
		goto bN
	}
	hG = m.G12
	if et != hG {
		goto bO
	}
	eu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eu != 5 {
		as = eu
		goto ay
	}
	ev = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ew {
		b5 = ev
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ew + 1
	hH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b5 = hH
bP:
	bb = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ex {
		b6 = b5
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = ex + 1
	hI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b6 = hI
bQ:
	bc = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ey {
		b7 = b6
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = ey + 1
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b7 = hJ
bR:
	bd = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ez {
		eA = b7
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = ez + 1
	hK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eA = hK
bS:
	b8 = *(*int32)(unsafe.Add(a, uint32(eA)+16))
	eB = *(*int32)(unsafe.Add(a, uint32(b8)))
	if eB <= 1073741823 {
		eL = bb
		eM = eB
		eN = bd
		ca = b8
		eO = bc
		eP = ba
		goto az
	}
	at = bb
	au = bd
	av = b8
	aw = bc
	ax = ba
aA:
	eQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eQ {
		t = at
		u = au
		v = av
		p = aw
		w = ax
		goto k
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eR
	if eR == 0 {
		eX = c
		eY = at
		eZ = au
		e0 = av
		e1 = aw
		e2 = ax
		goto aB
	}
	t = at
	u = au
	v = av
	p = aw
	w = ax
k:
	e3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e3 {
		goto aC
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e4
	if e4 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aC:
	e5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e5 {
		goto aD
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e6
	if e6 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aD:
	h0 = m.G23
	if l == h0 {
		goto aE
	}
	h1 = m.G24
	if l == h1 {
		goto aE
	}
	h2 = m.G5
	if l != h2 {
		goto bT
	}
aE:
	h3 = m.G23
	e9 = base.B2i32(l == h3)
	goto af
aB:
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
	t = eY
	u = eZ
	v = e0
	p = e1
	w = e2
	goto k
bO:
	f = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if f != 0 {
		goto bU
	}
	bp = 582
	goto h
az:
	*(*int32)(unsafe.Add(a, uint32(ca))) = eM + 1
	at = eL
	au = eN
	av = ca
	aw = eO
	ax = eP
	goto aA
bV:
	be = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eG = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < eG {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = eG + 1
bW:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eH = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eH {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = eH + 1
bX:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eI = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eI {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = eI + 1
bY:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eJ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < eJ {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = eJ + 1
bZ:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eK = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741824 <= eK {
		at = bf
		au = bh
		av = b9
		aw = bg
		ax = be
		goto aA
	}
	eL = bf
	eM = eK
	eN = bh
	ca = b9
	eO = bg
	eP = be
	goto az
ay:
	if as < 6 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 5
	hL = m.G1
	hM = m.G35
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = m.Env.PyErr_Format(m, hN, hL+102482, b+32)
	a = m.M
	bp = 582
	goto h
bN:
	eC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eC == 5 {
		goto bV
	}
	as = eC
	goto ay
b0:
	eD = 582
	if as < 0 {
		bp = eD
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	eE = m.G1
	if as == 1 {
		goto b1
	}
	eF = 21592
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eE + eF
	hP = m.G35
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = m.Env.PyErr_Format(m, hQ, eE+44210, b+48)
	a = m.M
	bp = eD
	goto h
b1:
	eF = 102944
	goto b2
bU:
	eS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eS {
		goto aF
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eT
	if eT != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aF:
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = *(*int32)(unsafe.Add(a, uint32(hT)+112))
	V = m.T0[U].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if V == 0 {
		bi = 0
		aD = bi
		aE = bi
		aF = hS + 21592
		aG = bi
		aH = bi
		goto b
	}
	hU = m.G1
	cb = 0
	s = m.T0[U].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if s == 0 {
		eU = 0
		aD = cb
		aE = eU
		aF = hU + 102944
		aG = 1
		aH = eU
		goto b
	}
	hV = m.G1
	C = m.T0[U].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if C == 0 {
		aD = cb
		aE = s
		aF = hV + 21592
		aG = 2
		aH = 0
		goto b
	}
	hW = m.G1
	W = m.T0[U].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if W == 0 {
		aD = cb
		aE = s
		aF = hW + 21592
		aG = 3
		aH = C
		goto b
	}
	hX = m.G1
	ay = m.T0[U].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if ay == 0 {
		aD = W
		aE = s
		aF = hX + 21592
		aG = 4
		aH = C
		goto b
	}
	hY = m.T0[U].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	hZ = Fn10500(m, hY, 5)
	a = m.M
	if !(0 <= hZ) {
		cz = k
		cA = f
		cB = s
		cC = i
		cD = 582
		cE = e
		cF = W
		cG = ay
		cH = C
		aJ = V
		goto C
	}
	eV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eV {
		t = s
		u = W
		v = ay
		p = C
		w = V
		goto k
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eW
	if eW != 0 {
		t = s
		u = W
		v = ay
		p = C
		w = V
		goto k
	}
	eX = f
	eY = s
	eZ = W
	e0 = ay
	e1 = C
	e2 = V
	goto aB
bT:
	e7 = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= e7 {
		e9 = e7
		goto af
	}
	fR = p
	fS = t
	fT = w
	fU = 583
	fV = u
	fW = v
	goto ac
aG:
	cl = 588
	cm = es
	goto ai
aZ:
	fo = m.Env.PyErr_Occurred(m)
	a = m.M
	if fo == 0 {
		goto b3
	}
	iz = m.G17
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = m.Env.PyErr_GivenExceptionMatches(m, fo, iA)
	a = m.M
	if iB == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b3:
	fp = Fn10347(m, cg)
	a = m.M
	if fp == 0 {
		goto aG
	}
	q = fp
	goto ag
a0:
	ch = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(q)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < fq {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = fq + 1
b4:
	fr = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < fr {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = fr + 1
b5:
	fs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fs {
		goto aH
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ft
	if ft != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aH:
	fu = 6
	fv = b + 176
	aA = ch
	X = ci
	goto a1
a2:
	fA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fA {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fA + 1
b6:
	iE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iF = m.G28
	if iE == iF {
		goto b7
	}
	bn = -2147483647
	G = e
	bo = b + 180
	B = 0
O:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = B
	r = Fn10330(m, G, bo, bn)
	a = m.M
	if B == 0 {
		goto P
	}
	fF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fF {
		goto P
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fG
	if fG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
P:
	fH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fH {
		goto aI
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fI
	if fI != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aI:
	if r != 0 {
		goto b8
	}
	cl = 589
	cm = Y
	goto ai
b7:
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fB = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fB {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = fB + 1
b9:
	fC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fC {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = fC + 1
ca:
	cj = 2
	ck = b + 176
	fD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fD {
		bn = cj
		G = aB
		bo = ck
		B = aC
		goto O
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fE
	if fE != 0 {
		bn = cj
		G = aB
		bo = ck
		B = aC
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	bn = cj
	G = aB
	bo = ck
	B = aC
	goto O
b8:
	fJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fJ {
		goto aJ
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fK
	if fK != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aJ:
	iG = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[398])))
	iH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(iH)+76))
	if fM == 0 {
		goto cb
	}
	iI = m.T0[fM].(func(*base.Module, int32, int32, int32) int32)(m, r, fL, l)
	a = m.M
	fN = iI
cc:
	if 0 <= fN {
		goto cd
	}
	bq = p
	br = x
	bs = A
	bt = 590
	bu = r
	bv = y
	bw = z
	goto g
cb:
	iJ = m.Env.PyObject_SetAttr(m, r, fL, l)
	a = m.M
	fN = iJ
	goto cc
cd:
	fO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fO {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = fO + 1
ce:
	cI = p
	cJ = r
	af = x
	cK = A
	ag = r
	aT = e
	ah = y
	ai = z
	goto t
aS:
	gb = *(*int32)(unsafe.Add(a, uint32(aM)))
	if !(gb <= 1073741823) {
		H = aL
		I = aO
		ae = aP
		J = aQ
		goto a
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gc
	if gc != 0 {
		H = aL
		I = aO
		ae = aP
		J = aQ
		goto a
	}
	gf = aL
	gg = aM
	gh = aO
	gi = aP
	gj = aQ
	goto X
}
func Fn10625(m *base.Module) int32 {
	a := m.M
	var bA, b, as, c, G, bB, bC, bD, bE, bF, at, H, bG, bH, bI, bJ int32
	var bK, au, I, bL, bM, bN, bO, bP, av, J, bQ, bR, bS, bT, bU, aw int32
	var K, bV, bW, bX, bY, bZ, ax, L, b0, b1, b2, b3, b4, ay, N, b5 int32
	var b6, b7, b8, b9, az, O, ca, cb, cc, cd, ce, aA, P, cf, cg, ch int32
	var ci, cj, aB, d, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, cy, cz, cA, aC, r, cB, cC, cD, cE, cF, cG, cH, aD, w int32
	var cI, cJ, cK, cL, cM, cN, aE, x, cO, cP, cQ, cR, cS, cT, aF, y int32
	var cU, cV, cW, cX, cY, cZ, aG, z, c0, c1, c2, c3, c4, c5, aH, A int32
	var c6, c7, c8, c9, da, db, aI, B, dc, dd, de, df, dg, dh, aJ, C int32
	var di, dj, dk, dl, dm, dn, aK, Q, do, dp, dq, dr, ds, aL, R, dt int32
	var du, dv, dw, dx, aM, S, dy, dz, dA, dB, dC, aN, s, dD, dE, dF int32
	var dG, dH, dI, dJ, aO, D, dK, dL, dM, dN, dO, dP, aP, T, dQ, dR int32
	var dS, dT, dU, aQ, E, dV, dW, dX, dY, dZ, d0, aR, U, d1, d2, d3 int32
	var d4, d5, aS, V, d6, d7, d8, d9, ea, aT, W, eb, ec, ed, ee, ef int32
	var aU, X, eg, eh, ei, ej, ek, aV, Y, el, em, en, eo, ep, aW, Z int32
	var eq, er, es, et, eu, aX, t, ev, ew, ex, ey, ez, eA, eB, aY, aa int32
	var eC, eD, eE, eF, eG, aZ, ab, eH, eI, eJ, eK, eL, a0, ac, eM, eN int32
	var eO, eP, eQ, a1, ad, eR, eS, eT, eU, eV, a2, ae, eW, eX, eY, eZ int32
	var e0, a3, af, e1, e2, e3, e4, e5, a4, f, e6, e7, e8, e9, fa, fb int32
	var fc, fd, fe, ff, fg, fh, fi, fj, a5, ag, fk, fl, fm, fn, fo, a6 int32
	var g, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD int32
	var a7, p, fE, fF, fG, ap, fH, fI, fJ, fK, a8, h, fL, fM, fN, fO int32
	var fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, a9, u, f0, f1, f2 int32
	var f3, f4, f5, f6, ba, ah, f7, f8, f9, ga, gb, bb, q, gc, gd, ge int32
	var gf, gg, gh, gi, gj, bc, bd, am, gk, gl, gm, gn, be, bf, an, gp int32
	var gq, gr, gs, bg, F, gt, gu, gv, gw, gx, gy, bh, ai, gz, gA, gB int32
	var gC, gD, bi, bj, ao, gE, gF, gG, gH, bk, aj, gI, gJ, gK, gL, gM int32
	var bl, e, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0 int32
	var g1, bm, l, g2, g3, g4, g5, g6, g7, g8, g9, ha, bn, ak, hb, hc int32
	var hd, he, hf, bo, n, hg, hh, hi, hj, hk, hl, hm, hn, ho, bp, i int32
	var hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, bq, v int32
	var hD, hE, hF, hG, hH, hI, hJ, br, j, hK, hL, hM, hN, hO, hP, hQ int32
	var hR, hS, hT, hU, hV, bs, o, hW, hX, hY, hZ, h0, h1, h2, h3, h4 int32
	var bt, k, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, bu, bv, bw int32
	var aq, bx, ar, by, bz, al int32
	var ih, ii, ij, ik, il, im int64
	bA = m.G0
	b = bA - 320
	m.G0 = b
	as = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		al = as
		goto b
	}
	G = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[401])))
	bE = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[402])))
	bF = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[403])))
	at = Fn10649(m, b+252, b+256, bD, bE, bF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[404]))) = at
	if at == 0 {
		goto a
	}
	H = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[401])))
	bJ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[402])))
	bK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[406])))
	au = Fn10649(m, b+248, b+256, bI, bJ, bK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[407]))) = au
	if au == 0 {
		goto a
	}
	I = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[401])))
	bO = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[402])))
	bP = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[409])))
	av = Fn10649(m, b+244, b+256, bN, bO, bP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[410]))) = av
	if av == 0 {
		goto a
	}
	J = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[401])))
	bT = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[413])))
	bU = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[414])))
	aw = Fn10649(m, b+240, b+256, bS, bT, bU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[415]))) = aw
	if aw == 0 {
		goto a
	}
	K = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[401])))
	bY = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[413])))
	bZ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[417])))
	ax = Fn10649(m, b+236, b+256, bX, bY, bZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[418]))) = ax
	if ax == 0 {
		goto a
	}
	L = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[401])))
	b3 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[413])))
	b4 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[420])))
	ay = Fn10649(m, b+232, b+256, b2, b3, b4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[421]))) = ay
	if ay == 0 {
		goto a
	}
	N = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[401])))
	b8 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[413])))
	b9 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[423])))
	az = Fn10649(m, b+228, b+256, b7, b8, b9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[424]))) = az
	if az == 0 {
		goto a
	}
	O = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[425])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[401])))
	cd = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[413])))
	ce = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[426])))
	aA = Fn10649(m, b+224, b+256, cc, cd, ce, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[427]))) = aA
	if aA == 0 {
		goto a
	}
	P = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[401])))
	ci = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[413])))
	cj = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[429])))
	aB = Fn10649(m, b+220, b+256, ch, ci, cj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[430]))) = aB
	if aB == 0 {
		goto a
	}
	d = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cu
	ih = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[442])))
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = ih
	cv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[401])))
	cz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[446])))
	cA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[447])))
	aC = Fn10649(m, b+216, b+256, cy, cz, cA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[448]))) = aC
	if aC == 0 {
		goto a
	}
	r = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[401])))
	cG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[452])))
	cH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[453])))
	aD = Fn10649(m, b+212, b+256, cF, cG, cH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[454]))) = aD
	if aD == 0 {
		goto a
	}
	w = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[455])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[456])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[401])))
	cM = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[457])))
	cN = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[458])))
	aE = Fn10649(m, b+208, b+256, cL, cM, cN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[459]))) = aE
	if aE == 0 {
		goto a
	}
	x = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[460])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[461])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[401])))
	cS = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[462])))
	cT = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[463])))
	aF = Fn10649(m, b+204, b+256, cR, cS, cT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[464]))) = aF
	if aF == 0 {
		goto a
	}
	y = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[465])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[466])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[401])))
	cY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[467])))
	cZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[468])))
	aG = Fn10649(m, b+200, b+256, cX, cY, cZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[469]))) = aG
	if aG == 0 {
		goto a
	}
	z = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[465])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[401])))
	c4 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[471])))
	c5 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[472])))
	aH = Fn10649(m, b+196, b+256, c3, c4, c5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[473]))) = aH
	if aH == 0 {
		goto a
	}
	A = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[465])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[474])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[401])))
	da = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[475])))
	db = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[472])))
	aI = Fn10649(m, b+192, b+256, c9, da, db, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[476]))) = aI
	if aI == 0 {
		goto a
	}
	B = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[465])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[477])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = de
	df = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[401])))
	dg = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[478])))
	dh = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[468])))
	aJ = Fn10649(m, b+188, b+256, df, dg, dh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[479]))) = aJ
	if aJ == 0 {
		goto a
	}
	C = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[465])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[480])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[401])))
	dm = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[481])))
	dn = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[468])))
	aK = Fn10649(m, b+184, b+256, dl, dm, dn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[482]))) = aK
	if aK == 0 {
		goto a
	}
	Q = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[483])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[401])))
	dr = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[484])))
	ds = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[485])))
	aL = Fn10649(m, b+180, b+256, dq, dr, ds, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[486]))) = aL
	if aL == 0 {
		goto a
	}
	R = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[487])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[401])))
	dw = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[488])))
	dx = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[489])))
	aM = Fn10649(m, b+176, b+256, dv, dw, dx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[490]))) = aM
	if aM == 0 {
		goto a
	}
	S = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[491])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[401])))
	dB = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[492])))
	dC = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[493])))
	aN = Fn10649(m, b+172, b+256, dA, dB, dC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[494]))) = aN
	if aN == 0 {
		goto a
	}
	s = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[495])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[496])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[401])))
	dI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[497])))
	dJ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[498])))
	aO = Fn10649(m, b+168, b+256, dH, dI, dJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[499]))) = aO
	if aO == 0 {
		goto a
	}
	D = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[500])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[501])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[401])))
	dO = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[502])))
	dP = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[503])))
	aP = Fn10649(m, b+164, b+256, dN, dO, dP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[504]))) = aP
	if aP == 0 {
		goto a
	}
	T = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[505])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[401])))
	dT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[433])))
	dU = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[506])))
	aQ = Fn10649(m, b+160, b+256, dS, dT, dU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[507]))) = aQ
	if aQ == 0 {
		goto a
	}
	E = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[508])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[401])))
	dZ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[434])))
	d0 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[509])))
	aR = Fn10649(m, b+156, b+256, dY, dZ, d0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[510]))) = aR
	if aR == 0 {
		goto a
	}
	U = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[511])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[401])))
	d4 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[435])))
	d5 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[512])))
	aS = Fn10649(m, b+152, b+256, d3, d4, d5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[513]))) = aS
	if aS == 0 {
		goto a
	}
	V = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[514])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[401])))
	d9 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[439])))
	ea = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[515])))
	aT = Fn10649(m, b+148, b+256, d8, d9, ea, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[516]))) = aT
	if aT == 0 {
		goto a
	}
	W = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[517])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[401])))
	ee = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[440])))
	ef = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[518])))
	aU = Fn10649(m, b+144, b+256, ed, ee, ef, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[519]))) = aU
	if aU == 0 {
		goto a
	}
	X = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[520])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[401])))
	ej = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[441])))
	ek = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[518])))
	aV = Fn10649(m, b+140, b+256, ei, ej, ek, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[521]))) = aV
	if aV == 0 {
		goto a
	}
	Y = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = el
	em = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[522])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = em
	en = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[401])))
	eo = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[442])))
	ep = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[518])))
	aW = Fn10649(m, b+136, b+256, en, eo, ep, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[523]))) = aW
	if aW == 0 {
		goto a
	}
	Z = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[524])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = er
	es = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[401])))
	et = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[525])))
	eu = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[518])))
	aX = Fn10649(m, b+132, b+256, es, et, eu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[526]))) = aX
	if aX == 0 {
		goto a
	}
	t = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[527])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[528])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[529])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[401])))
	eA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[530])))
	eB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[531])))
	aY = Fn10649(m, b+128, b+256, ez, eA, eB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[532]))) = aY
	if aY == 0 {
		goto a
	}
	aa = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[533])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[401])))
	eF = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[444])))
	eG = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[534])))
	aZ = Fn10649(m, b+124, b+256, eE, eF, eG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[535]))) = aZ
	if aZ == 0 {
		goto a
	}
	ab = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[536])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[401])))
	eK = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[443])))
	eL = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[537])))
	a0 = Fn10649(m, b+120, b+256, eJ, eK, eL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[538]))) = a0
	if a0 == 0 {
		goto a
	}
	ac = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[539])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[401])))
	eP = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[432])))
	eQ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[540])))
	a1 = Fn10649(m, b+116, b+256, eO, eP, eQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[541]))) = a1
	if a1 == 0 {
		goto a
	}
	ad = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[542])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[401])))
	eU = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[543])))
	eV = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[544])))
	a2 = Fn10649(m, b+112, b+256, eT, eU, eV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[545]))) = a2
	if a2 == 0 {
		goto a
	}
	ae = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[546])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[401])))
	eZ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[547])))
	e0 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[548])))
	a3 = Fn10649(m, b+108, b+256, eY, eZ, e0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[549]))) = a3
	if a3 == 0 {
		goto a
	}
	af = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[550])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[401])))
	e4 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[437])))
	e5 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[551])))
	a4 = Fn10649(m, b+104, b+256, e3, e4, e5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[552]))) = a4
	if a4 == 0 {
		goto a
	}
	f = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[553])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[554])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[555])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[556])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[557])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[558])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[559])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[560])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[561])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[562])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[563])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fg
	ii = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[564])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_rotl(ii, int64(32))
	fh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[401])))
	fi = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[565])))
	fj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[566])))
	a5 = Fn10649(m, b+100, b+256, fh, fi, fj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[567]))) = a5
	if a5 == 0 {
		goto a
	}
	ag = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[568])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[569])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[401])))
	fn = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[570])))
	fo = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[571])))
	a6 = Fn10649(m, b+96, b+256, fm, fn, fo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[572]))) = a6
	if a6 == 0 {
		goto a
	}
	g = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[553])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[554])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[573])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[575])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[576])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[577])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[578])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[579])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[568])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[580])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[401])))
	fC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[581])))
	fD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[582])))
	a7 = Fn10649(m, b+92, b+256, fB, fC, fD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[583]))) = a7
	if a7 == 0 {
		goto a
	}
	p = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[579])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[584])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[585])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fG
	ap = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ap
	fH = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[586])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[401])))
	fJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[587])))
	fK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[588])))
	a8 = Fn10649(m, b+88, b+256, fI, fJ, fK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[589]))) = a8
	if a8 == 0 {
		goto a
	}
	h = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[553])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[554])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[590])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[575])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[573])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[591])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[576])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[577])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[578])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[579])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[568])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[592])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[401])))
	fY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[593])))
	fZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[594])))
	a9 = Fn10649(m, b+84, b+256, fX, fY, fZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[595]))) = a9
	if a9 == 0 {
		goto a
	}
	u = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[573])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[554])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[568])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[596])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[401])))
	f5 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[597])))
	f6 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[598])))
	ba = Fn10649(m, b+80, b+256, f4, f5, f6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[599]))) = ba
	if ba == 0 {
		goto a
	}
	ah = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[568])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[600])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[401])))
	ga = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[601])))
	gb = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[602])))
	bb = Fn10649(m, b+76, b+256, f9, ga, gb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[603]))) = bb
	if bb == 0 {
		goto a
	}
	q = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[556])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[604])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[605])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[568])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[606])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[401])))
	gi = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[607])))
	gj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[608])))
	bc = Fn10649(m, b+72, b+256, gh, gi, gj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[609]))) = bc
	if bc == 0 {
		goto a
	}
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bd
	am = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[610])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[401])))
	gm = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[611])))
	gn = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[612])))
	be = Fn10649(m, b+68, b+256, gl, gm, gn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[613]))) = be
	if be == bd {
		goto a
	}
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bf
	an = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[614])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[401])))
	gr = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[615])))
	gs = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[616])))
	bg = Fn10649(m, b+64, b+256, gq, gr, gs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[617]))) = bg
	if bg == bf {
		goto a
	}
	F = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[618])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[619])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[620])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[401])))
	gx = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[621])))
	gy = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[622])))
	bh = Fn10649(m, b+60, b+256, gw, gx, gy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[623]))) = bh
	if bh == 0 {
		goto a
	}
	ai = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[624])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[625])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[401])))
	gC = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[626])))
	gD = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[627])))
	bi = Fn10649(m, b+56, b+256, gB, gC, gD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[628]))) = bi
	if bi == 0 {
		goto a
	}
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bj
	ao = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[629])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[401])))
	gG = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[630])))
	gH = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[631])))
	bk = Fn10649(m, b+52, b+256, gF, gG, gH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[632]))) = bk
	if bk == bj {
		goto a
	}
	aj = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[633])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[634])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[401])))
	gL = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[635])))
	gM = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[636])))
	bl = Fn10649(m, b+48, b+256, gK, gL, gM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[637]))) = bl
	if bl == 0 {
		goto a
	}
	e = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[618])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[638])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[639])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[640])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[641])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[642])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gY
	ij = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[442])))
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = base.I64_rotl(ij, int64(32))
	gZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[401])))
	g0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[643])))
	g1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[644])))
	bm = Fn10649(m, b+44, b+256, gZ, g0, g1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[645]))) = bm
	if bm == 0 {
		goto a
	}
	l = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[646])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[495])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[647])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[648])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[649])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[650])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[401])))
	g9 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[651])))
	ha = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[652])))
	bn = Fn10649(m, b+40, b+256, g8, g9, ha, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[653]))) = bn
	if bn == 0 {
		goto a
	}
	ak = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[654])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[655])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[401])))
	he = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[656])))
	hf = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[657])))
	bo = Fn10649(m, b+36, b+256, hd, he, hf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[658]))) = bo
	if bo == 0 {
		goto a
	}
	n = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[646])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[495])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[647])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[648])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[659])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[660])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[401])))
	hn = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[661])))
	ho = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[662])))
	bp = Fn10649(m, b+32, b+256, hm, hn, ho, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[663]))) = bp
	if bp == 0 {
		goto a
	}
	i = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[530])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[639])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[640])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[641])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[664])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[528])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[665])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[666])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[667])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[401])))
	hB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[668])))
	hC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[669])))
	bq = Fn10649(m, b+28, b+256, hA, hB, hC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[670]))) = bq
	if bq == 0 {
		goto a
	}
	v = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[671])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[672])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[673])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[674])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[401])))
	hI = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[675])))
	hJ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[676])))
	br = Fn10649(m, b+24, b+256, hH, hI, hJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[677]))) = br
	if br == 0 {
		goto a
	}
	j = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[639])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[678])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[672])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[673])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[679])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[680])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hP
	ik = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[681])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ik
	hQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[682])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[683])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[684])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[401])))
	hU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[685])))
	hV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[686])))
	bs = Fn10649(m, b+20, b+256, hT, hU, hV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[687]))) = bs
	if bs == 0 {
		goto a
	}
	o = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[688])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[689])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[690])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[641])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[691])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[692])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[401])))
	h3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[693])))
	h4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[694])))
	bt = Fn10649(m, b+16, b+256, h2, h3, h4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[695]))) = bt
	if bt == 0 {
		goto a
	}
	k = m.G1
	il = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[696])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = il
	h5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[697])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[698])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[699])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[554])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[700])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[701])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ia
	im = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = base.I64_rotl(im, int64(32))
	ib = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[619])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[702])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[401])))
	ie = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[703])))
	ig = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[704])))
	bu = Fn10649(m, b+12, b+256, id, ie, ig, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[705]))) = bu
	if bu == 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bv {
		al = 0
		goto b
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bw
	aq = 0
	if bw == aq {
		bz = aq
		goto c
	}
	al = aq
b:
	m.G0 = b + 320
	return al
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	al = bz
	goto b
a:
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		al = as
		goto b
	}
	ar = -1
	by = bx + ar
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by != 0 {
		al = ar
		goto b
	}
	bz = ar
	goto c
}
func Fn12169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bE, eb, b, ec, a3, a4, bF, ed, ee, F, aH, ef, eg, eh, aI, bG int32
	var f, aJ, bH, ei, ej, Y, aK, ek, el, em, bI, bJ, en, aL, eo, bK int32
	var ep, eq, a5, er, es, et, a6, bL, aj, eu, ev, aM, a7, ew, bM, bN int32
	var a8, aN, a9, ba, ak, bO, Z, bP, bQ, e, bb, bR, bS, bT, bU, ex int32
	var ey, al, c, bV, bW, am, G, ez, bc, bX, eA, eB, bY, eC, bZ, b0 int32
	var b1, eD, eE, eF, eG, eH, b2, eI, eJ, aa, ab, b3, b4, b5, b6, b7 int32
	var eK, eL, p, b8, b9, z, eM, ca, eN, bd, cb, eO, cc, be, cd, ce int32
	var bf, eP, eQ, eR, eS, eT, an, bg, cf, cg, eU, eV, eW, eX, ao, bh int32
	var ch, ci, eY, cj, ck, cl, eZ, aO, e0, e1, e2, e3, e4, cm, cn, e5 int32
	var e6, co, e7, g, cp, cq, bi, e8, e9, fa, fb, cr, q, A, fc, bj int32
	var H, fd, cs, bk, ct, bl, cu, fe, bm, s, t, cv, ff, fg, i, cw int32
	var cx, cy, fh, fi, d, cz, bn, cA, cB, cC, cD, cE, fj, fk, r, cF int32
	var cG, cH, fl, fm, fn, fo, cI, cJ, cK, cL, fp, fq, bo, cM, cN, fr int32
	var fs, ac, cO, cP, cQ, aP, cR, cS, cT, cU, cV, cW, cX, ap, aQ, aR int32
	var cY, cZ, j, k, c0, aS, c1, c2, ad, ae, c3, aT, c4, c5, c6, aU int32
	var ft, I, B, fu, c7, fv, fw, fx, fy, fz, bp, c8, bq, c9, fA, da int32
	var br, db, fB, fC, bs, fD, bt, dc, fE, J, C, fF, dd, fG, fH, fI int32
	var fJ, fK, bu, de, bv, df, fL, dg, bw, dh, fM, fN, bx, fO, fP, fQ int32
	var fR, fS, fT, aV, fU, by, fV, aq, di, dj, fW, fX, fY, dk, l, bz int32
	var fZ, dl, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, aW, K, ar int32
	var gb, gc, as, dm, dn, gd, ge, bA, bB, do, dp, dq, dr, af, at, ds int32
	var dt, au, du, dv, dw, dx, dy, dz, av, dA, dB, dC, ag, ah, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, dD, aX, dE, dF, dG, dH, dI, dJ, aY int32
	var dK, dL, bC, dM, dN, ai, n, o, h, u, v, w, D, x, y, aZ int32
	var dO, dP, a0, dQ, dR, a1, dS, dT, dU, dV, dW, dX, dY, bD, L, N int32
	var O, P, Q, R, S, dZ, d0, T, E, U, V, W, X, d1, d2, d3 int32
	var d4, d5, d6, d7, d8, a2, d9, ea, aF, aG int32
	var gf int64
	_, _, _, _ = eh, em, eH, fb
	bE = 0
	eb = m.G0
	b = eb - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bE
	ec = m.G1
	gf = *(*int64)(unsafe.Add(a, uint32(ec)+uint32(_consts[706])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gf
	if l3 == bE {
		goto I
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a3 < 0 {
		goto e
	}
	if a3 == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aK + 67582
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aK + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aK + 102944
	ek = m.G15
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, aK+102398, b+32)
	a = m.M
e:
	dM = m.G1
	Fn12080(m, dM+67565, 4, dM+1955)
	a = m.M
	aF = 0
	aG = b
h:
	m.G0 = aG + 112
	return aF
i:
	if U == 0 {
		goto p
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d1 {
		goto p
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d2
	if d2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
p:
	if X == 0 {
		goto q
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < d3 {
		goto q
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = d4
	if d4 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
q:
	if W == 0 {
		goto r
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d5 {
		goto r
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d6
	if d6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
r:
	if V == 0 {
		goto s
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < d7 {
		goto s
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = d8
	if d8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
s:
	a2 = *(*int32)(unsafe.Add(a, uint32(E)+84))
	if a2 == 0 {
		aF = T
		aG = E
		goto h
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < d9 {
		aF = T
		aG = E
		goto h
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ea
	if ea != 0 {
		aF = T
		aG = E
		goto h
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	aF = T
	aG = E
	goto h
f:
	dZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dZ {
		T = L
		E = N
		U = P
		V = Q
		W = R
		X = S
		goto i
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = d0
	if d0 != 0 {
		T = L
		E = N
		U = P
		V = Q
		W = R
		X = S
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	T = L
	E = N
	U = P
	V = Q
	W = R
	X = S
	goto i
c:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+108))
	if aZ == 0 {
		goto t
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dO {
		goto t
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dP
	if dP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
t:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+104))
	if a0 == 0 {
		goto u
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dQ {
		goto u
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = dR
	if dR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
u:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+100))
	if a1 == 0 {
		goto v
	}
	dS = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dS {
		goto v
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dT
	if dT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
v:
	if o == 0 {
		goto w
	}
	dU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dU {
		goto w
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dV
	if dV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	if n == 0 {
		goto x
	}
	dW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dW {
		goto x
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dX
	if dX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	dY = m.G1
	Fn12080(m, dY+67565, D, dY+1955)
	a = m.M
	bD = 0
	if u == bD {
		T = bD
		E = h
		U = v
		V = w
		W = x
		X = y
		goto i
	}
	L = bD
	N = h
	O = u
	P = v
	Q = w
	R = x
	S = y
	goto f
K:
	ai = 0
	n = ai
	o = ai
	h = b
	u = ai
	v = ai
	w = dN
	D = 5
	x = ai
	y = ai
	goto c
as:
	en = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[707])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	eo = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(eo)+72))
	if bK == 0 {
		goto at
	}
	ep = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, Y, aL)
	a = m.M
	a5 = ep
au:
	if a5 != 0 {
		ak = a5
		goto av
	}
	er = m.G4
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = m.Env.PyErr_ExceptionMatches(m, es)
	a = m.M
	if et == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	a6 = 0
	bL = m.Env.PyModule_GetName(m, Y)
	a = m.M
	if bL == a6 {
		goto M
	}
	aj = m.Env.PyUnicode_FromString(m, bL)
	a = m.M
	if aj == 0 {
		goto M
	}
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[708])))
	aM = m.Env.PyUnicode_Concat(m, aj, ev)
	a = m.M
	if aM == 0 {
		bM = aj
		goto N
	}
	a7 = m.Env.PyUnicode_Concat(m, aM, aL)
	a = m.M
	if a7 != 0 {
		goto aw
	}
	a8 = aj
	aN = a6
	a9 = aM
	ba = 0
O:
	Fn12062(m, ba)
	a = m.M
	Fn12062(m, a9)
	a = m.M
	Fn12062(m, a8)
	a = m.M
	if aN == 0 {
		goto L
	}
	ak = aN
av:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ak
	bO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bO {
		e = ak
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bO + 1
	Z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bP {
		e = Z
		goto y
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bQ
	if bQ != 0 {
		e = Z
		goto y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	e = Z
y:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bR = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bR {
		goto P
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = bS
	if bS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	bT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bT {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bT + 1
ax:
	bU = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[709])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[710])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	al = 0
	c = m.Env.PyObject_VectorcallMethod(m, ey, b+88, int32(-2147483646), al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bV {
		goto Q
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bW
	if bW != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if c != 0 {
		goto ay
	}
	am = 0
	n = am
	o = am
	h = b
	u = e
	v = am
	w = al
	D = 7
	x = am
	y = am
	goto c
az:
	if F == 0 {
		goto e
	}
	bI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bI {
		goto e
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bJ
	if bJ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto e
z:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aJ
	bH = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[707])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[711])))
	Y = Fn12072(m, ej, b+88, 1)
	a = m.M
	if Y != 0 {
		goto as
	}
	dN = aJ
	goto K
I:
	if l2 != 1 {
		goto ar
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bG {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bG + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aI
	f = aI
	goto z
J:
	ed = m.G1
	ee = Fn12170(m, l3, l1+l2<<2, b+88, b+84, l2, a3, ed+67582)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ee < 0 {
		goto az
	}
	if l2 != 0 {
		f = F
		goto z
	}
	if F != 0 {
		f = F
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH + 67582
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aH + 102944
	ef = m.G15
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_Format(m, eg, aH+102398, b+64)
	a = m.M
	goto e
aq:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bF = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bF {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bF + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4
	goto J
at:
	eq = m.Env.PyObject_GetAttr(m, Y, aL)
	a = m.M
	a5 = eq
	goto au
R:
	bC = 0
	n = bC
	o = dK
	h = b
	u = e
	v = c
	w = dL
	D = 8
	x = bC
	y = bC
	goto c
j:
	dK = 0
	dL = aY
	goto R
k:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	A = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(A)+92))
	bj = fc
aC:
	H = *(*int32)(unsafe.Add(a, uint32(bj)))
	if H == 0 {
		goto aD
	}
	fd = m.G5
	if H != fd {
		goto aE
	}
aD:
	cs = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if cs != 0 {
		bj = cs
		goto aC
	}
	bk = 0
	bm = bk
	s = bk
	t = bk
aF:
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cv {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cv + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[712])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	i = m.Env.PyObject_VectorcallMethod(m, fg, b+88, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
	cw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cw {
		goto S
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cx
	if cx != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
S:
	if i == 0 {
		goto aH
	}
	cy = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cy {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cy + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	fh = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[713])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	d = m.Env.PyObject_VectorcallMethod(m, fi, b+88, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	cz = *(*int32)(unsafe.Add(a, uint32(i)))
	if cz < 1073741824 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
A:
	if d != 0 {
		goto aK
	}
	j = 0
	k = 12
d:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c0
	aS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aS == c0 {
		ad = j
		ae = k
		goto l
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < c1 {
		ad = j
		ae = k
		goto l
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = c2
	if c2 != 0 {
		ad = j
		ae = k
		goto l
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	ad = j
	ae = k
l:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c3
	aT = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aT == c3 {
		goto B
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < c4 {
		goto B
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = c5
	if c5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
B:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c6
	aU = *(*int32)(unsafe.Add(a, uint32(A)+88))
	ft = m.G3
	if aU == c6 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	B = *(*int32)(unsafe.Add(a, uint32(ft)))
	if I == B {
		goto b
	}
	fu = *(*int32)(unsafe.Add(a, uint32(B)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(fu)+84))
	if c7&67108864 == 0 {
		goto aL
	}
	fv = Fn12174(m, I, B)
	a = m.M
	bs = fv
T:
	if bs != 0 {
		goto b
	}
	fD = *(*int32)(unsafe.Add(a, uint32(A)+88))
	bt = fD
aM:
	if bt == 0 {
		goto m
	}
	dc = bt
aN:
	fE = m.G63
	J = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	C = *(*int32)(unsafe.Add(a, uint32(fE)))
	if J == C {
		goto b
	}
	fF = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(fF)+84))
	if dd&67108864 == 0 {
		goto aO
	}
	fG = Fn12174(m, J, C)
	a = m.M
	bx = fG
U:
	if bx != 0 {
		goto b
	}
m:
	fO = m.G84
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = Fn12175(m, A, fP)
	a = m.M
	if fQ != 0 {
		goto b
	}
	fR = m.G62
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = Fn12175(m, A, fS)
	a = m.M
	if fT == 0 {
		dC = ae
		goto V
	}
b:
	aV = m.G1
	Fn12080(m, aV+67565, ae, aV+1955)
	a = m.M
	Fn12176(m, A, b+104, b+108, b+100)
	a = m.M
	fU = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[714])))
	by = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[715])))
	fV = *(*int32)(unsafe.Add(a, uint32(by)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, fU, by, fV)
	a = m.M
	if aq == 0 {
		goto aP
	}
	di = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < di {
		l = aq
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = di + 1
	l = aq
W:
	bz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fZ = m.G11
	if bz != fZ {
		goto aQ
	}
	dl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dl {
		K = f
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dl + 1
	K = f
X:
	ar = 29
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[716])))
	as = m.Env.PyUnicode_Concat(m, gc, K)
	a = m.M
	if as == 0 {
		aw = K
		ax = l
		ay = b
		az = e
		aA = c
		aB = ad
		aC = ar
		aD = q
		aE = p
		goto aR
	}
	dm = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dm {
		goto Y
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dn
	if dn != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Y:
	gd = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ge = m.G28
	if gd == ge {
		goto aS
	}
	af = 0
	at = l
	ds = b + 92
	dt = -2147483647
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	au = Fn12087(m, at, ds, dt)
	a = m.M
	if af == 0 {
		goto C
	}
	du = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < du {
		goto C
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dv
	if dv != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
C:
	dw = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dw {
		goto Z
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dx
	if dx != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
Z:
	dy = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dy {
		goto aa
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dz
	if dz != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aa:
	if au == 0 {
		dC = ar
		goto V
	}
	av = 0
	Fn12114(m, au, av, av)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dA {
		ag = av
		ah = ar
		goto g
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dB
	if dB != 0 {
		ag = av
		ah = ar
		goto g
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	ag = av
	ah = ar
g:
	aw = 0
	ax = ag
	ay = b
	az = e
	aA = c
	aB = ad
	aC = ah
	aD = q
	aE = p
aR:
	dD = *(*int32)(unsafe.Add(a, uint32(A)+92))
	aX = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = bm
	if aX == 0 {
		goto D
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dE {
		goto D
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = dF
	if dF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
D:
	if s == 0 {
		goto E
	}
	dG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dG {
		goto E
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dH
	if dH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	if t == 0 {
		n = aw
		o = ax
		h = ay
		u = az
		v = aA
		w = aB
		D = aC
		x = aD
		y = aE
		goto c
	}
	dI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dI {
		n = aw
		o = ax
		h = ay
		u = az
		v = aA
		w = aB
		D = aC
		x = aD
		y = aE
		goto c
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dJ
	if dJ != 0 {
		n = aw
		o = ax
		h = ay
		u = az
		v = aA
		w = aB
		D = aC
		x = aD
		y = aE
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	n = aw
	o = ax
	h = ay
	u = az
	v = aA
	w = aB
	D = aC
	x = aD
	y = aE
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	e8 = m.G1
	e9 = m.G3
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_Format(m, fa, e8+94289, b)
	a = m.M
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cr
	dN = cr
	goto K
N:
	bN = 0
	a8 = bM
	aN = a6
	a9 = bN
	ba = bN
	goto O
M:
	bM = 0
	goto N
aw:
	ew = m.Env.PyImport_GetModule(m, a7)
	a = m.M
	a8 = aj
	aN = ew
	a9 = aM
	ba = a7
	goto O
ay:
	G = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	if G == 0 {
		aY = al
		goto j
	}
	ez = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[717])))
	bX = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bX {
		bY = bc
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bX + 1
	eA = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[717])))
	bY = eB
aU:
	eC = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(eC))) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+56))
	if b0 == 0 {
		goto aV
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	if b1 != 0 {
		goto aW
	}
aV:
	eD = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eD
	eE = m.G1
	eF = m.G15
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_Format(m, eG, eE+60018, b+16)
	a = m.M
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b2
	aY = b2
	goto j
aW:
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[718])))
	aa = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, c, eJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
	if aa == 0 {
		aY = al
		goto j
	}
	ab = m.Env.PyNumber_Add(m, G, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
	if ab == 0 {
		aY = al
		goto j
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b3 {
		goto ab
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b4
	if b4 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ab:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b6 {
		goto ac
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b7
	if b7 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ac:
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[708])))
	p = m.Env.PyUnicode_Join(m, eL, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	if p == 0 {
		dK = b5
		dL = 0
		goto R
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b8 {
		goto ad
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b9
	if b9 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = -1
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eM = m.G12
	if z != eM {
		goto aX
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ca == 0 {
		goto aY
	}
	eN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(eN+ca<<2+-4)))
	cb = *(*int32)(unsafe.Add(a, uint32(bd)))
	if cb < 1073741824 {
		ce = cb
		bf = bd
		goto ae
	}
	q = bd
	goto k
af:
	bi = 0
	n = bi
	o = bi
	h = b
	u = e
	v = c
	w = cp
	D = cq
	x = bi
	y = p
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	if g != 0 {
		q = g
		goto k
	}
	cp = 0
	cq = 9
	goto af
aY:
	e7 = Fn12171(m, c, -1)
	a = m.M
	g = e7
	goto a
aZ:
	eQ = m.G9
	if z != eQ {
		goto a0
	}
	eR = m.G9
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+56))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	an = m.Env.PyLong_FromSsize_t(m, int32(-1))
	a = m.M
	if an == 0 {
		goto F
	}
	bg = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, c, an)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cf {
		g = bg
		goto a
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cg
	if cg != 0 {
		g = bg
		goto a
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	g = bg
	goto a
a1:
	eP = Fn12171(m, c, -1)
	a = m.M
	g = eP
	goto a
ae:
	*(*int32)(unsafe.Add(a, uint32(bf))) = ce + 1
	q = bf
	goto k
aX:
	eO = m.G29
	if z != eO {
		goto aZ
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cc == 0 {
		goto a1
	}
	be = *(*int32)(unsafe.Add(a, uint32(c+cc<<2+12)))
	cd = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741824 <= cd {
		q = be
		goto k
	}
	ce = cd
	bf = be
	goto ae
F:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = co
	cp = co
	cq = 9
	goto af
a0:
	eU = m.G33
	if z != eU {
		goto a2
	}
	eV = m.G33
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+56))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+4))
	ao = m.Env.PyLong_FromSsize_t(m, int32(-1))
	a = m.M
	if ao == 0 {
		goto F
	}
	bh = m.T0[eX].(func(*base.Module, int32, int32) int32)(m, c, ao)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ch {
		g = bh
		goto a
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ci
	if ci != 0 {
		g = bh
		goto a
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	g = bh
	goto a
a2:
	eY = *(*int32)(unsafe.Add(a, uint32(z)+84))
	cj = eY & 96
	if cj == 32 {
		goto ag
	}
	ck = *(*int32)(unsafe.Add(a, uint32(z)+56))
	if ck == 0 {
		goto ag
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	if cl != 0 {
		eZ = Fn12172(m, c, cl, -1)
		a = m.M
		g = eZ
		goto a
	}
ag:
	aO = *(*int32)(unsafe.Add(a, uint32(z)+52))
	if aO == 0 {
		goto ah
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	if e0 == 0 {
		goto ah
	}
	e1 = Fn12173(m, c, aO, b+88)
	a = m.M
	if e1 == -1 {
		goto F
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	e3 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	e4 = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, c, e2)
	a = m.M
	g = e4
	goto a
ah:
	if cj != 32 {
		goto ai
	}
	cm = *(*int32)(unsafe.Add(a, uint32(z)+56))
	if cm == 0 {
		goto ai
	}
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	if cn != 0 {
		e5 = Fn12172(m, c, cn, -1)
		a = m.M
		g = e5
		goto a
	}
ai:
	e6 = Fn12171(m, c, -1)
	a = m.M
	g = e6
	goto a
aE:
	ct = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ct {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ct + 1
a3:
	bl = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cu {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cu + 1
a4:
	fe = m.Env.PyException_GetTraceback(m, H)
	a = m.M
	bm = H
	s = bl
	t = fe
	goto aF
aH:
	ap = 0
	aQ = 12
	aR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aR == ap {
		j = ap
		k = aQ
		goto d
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cY {
		j = ap
		k = aQ
		goto d
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = cZ
	if cZ != 0 {
		j = ap
		k = aQ
		goto d
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	j = ap
	k = aQ
	goto d
aJ:
	bn = cz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bn
	if bn == 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	cB = bn
a6:
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cC
	if cC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto A
a5:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	cA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cA {
		goto A
	}
	cB = cA
	goto a6
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	cD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cD {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cD + 1
a7:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cE
	fj = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[719])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	r = m.Env.PyObject_VectorcallMethod(m, fk, b+88, int32(-2147483647), cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r
	cF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cF {
		goto aj
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cG
	if cG != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aj:
	cH = 14
	if r == 0 {
		j = d
		k = cH
		goto d
	}
	fl = m.G23
	if r == fl {
		goto ak
	}
	fm = m.G24
	if r == fm {
		goto ak
	}
	fn = m.G5
	if r != fn {
		goto a8
	}
ak:
	fo = m.G23
	cJ = base.B2i32(r == fo)
a9:
	cK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cK {
		goto al
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cL
	if cL != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
al:
	if cJ == 0 {
		goto ba
	}
	fp = m.G62
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	bo = 0
	Fn12114(m, fq, bo, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bo
	ad = d
	ae = 15
	goto l
a8:
	cI = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if cI < 0 {
		j = d
		k = cH
		goto d
	}
	cJ = cI
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	cM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cM {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cM + 1
bb:
	cN = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[720])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[721])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	ac = m.Env.PyObject_VectorcallMethod(m, fs, b+88, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ac
	cO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cO {
		goto am
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cP
	if cP != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if ac == 0 {
		j = d
		k = 16
		goto d
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(A)+92))
	aP = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = bm
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cR
	if aP == cR {
		goto G
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cS {
		goto G
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = cT
	if cT != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
G:
	if s == 0 {
		goto H
	}
	cU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cU {
		goto H
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cV
	if cV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	if t == 0 {
		L = ac
		N = b
		O = e
		P = c
		Q = d
		R = q
		S = p
		goto f
	}
	cW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cW {
		L = ac
		N = b
		O = e
		P = c
		Q = d
		R = q
		S = p
		goto f
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cX
	if cX != 0 {
		L = ac
		N = b
		O = e
		P = c
		Q = d
		R = q
		S = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	L = ac
	N = b
	O = e
	P = c
	Q = d
	R = q
	S = p
	goto f
V:
	ag = 0
	ah = dC
	goto g
aL:
	fw = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+84))
	if -1 < fx {
		goto n
	}
	if -1 < c7 {
		goto n
	}
	fy = *(*int32)(unsafe.Add(a, uint32(I)+84))
	if fy&1073741824 == 0 {
		goto n
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(B)+87)))
	if fz&64 == 0 {
		goto n
	}
	bp = *(*int32)(unsafe.Add(a, uint32(I)+172))
	if bp == 0 {
		goto bc
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	if c8 < 1 {
		dc = aU
		goto aN
	}
	bq = bp + 16
	c9 = c8
bd:
	fA = *(*int32)(unsafe.Add(a, uint32(bq)))
	if fA == B {
		goto b
	}
	da = c9 + -1
	if da == 0 {
		bt = aU
		goto aM
	}
	bq = bq + 4
	c9 = da
	goto bd
n:
	fC = m.Env.PyErr_GivenExceptionMatches(m, I, B)
	a = m.M
	bs = fC
	goto T
bc:
	br = I
be:
	if br == 0 {
		goto bf
	}
	db = *(*int32)(unsafe.Add(a, uint32(br)+128))
	if db == B {
		goto b
	}
	br = db
	goto be
bf:
	fB = m.G20
	bs = base.B2i32(B == fB)
	goto T
aO:
	fH = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+84))
	if -1 < fI {
		goto o
	}
	if -1 < dd {
		goto o
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if fJ&1073741824 == 0 {
		goto o
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(C)+87)))
	if fK&64 == 0 {
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(J)+172))
	if bu == 0 {
		goto bg
	}
	de = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	if de < 1 {
		goto m
	}
	bv = bu + 16
	df = de
bh:
	fL = *(*int32)(unsafe.Add(a, uint32(bv)))
	if fL == C {
		goto b
	}
	dg = df + -1
	if dg == 0 {
		goto m
	}
	bv = bv + 4
	df = dg
	goto bh
o:
	fN = m.Env.PyErr_GivenExceptionMatches(m, J, C)
	a = m.M
	bx = fN
	goto U
bg:
	bw = J
bi:
	if bw == 0 {
		goto bj
	}
	dh = *(*int32)(unsafe.Add(a, uint32(bw)+128))
	if dh == C {
		goto b
	}
	bw = dh
	goto bi
bj:
	fM = m.G20
	bx = base.B2i32(C == fM)
	goto U
an:
	ag = 0
	ah = 29
	goto g
aP:
	dj = m.Env.PyErr_Occurred(m)
	a = m.M
	if dj == 0 {
		goto bk
	}
	fW = m.G17
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = m.Env.PyErr_GivenExceptionMatches(m, dj, fX)
	a = m.M
	if fY == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	dk = Fn12105(m, by)
	a = m.M
	if dk == 0 {
		goto an
	}
	l = dk
	goto W
aQ:
	f0 = m.G25
	if bz != f0 {
		goto bl
	}
	f1 = m.G25
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+44))
	f3 = m.T0[f2].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	aW = f3
ao:
	if aW != 0 {
		K = aW
		goto X
	}
	ag = l
	ah = 29
	goto g
bl:
	f4 = m.G22
	if bz == f4 {
		f5 = m.G22
		f6 = *(*int32)(unsafe.Add(a, uint32(f5)+44))
		f7 = m.T0[f6].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		aW = f7
		goto ao
	}
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[722])))
	ga = m.Env.PyObject_Format(m, f, f9)
	a = m.M
	aW = ga
	goto ao
aS:
	bA = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(l)+12))
	do = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < do {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = do + 1
bm:
	dp = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dp {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dp + 1
bn:
	dq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dq {
		goto ap
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dr
	if dr != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ap:
	af = bB
	at = bA
	ds = b + 88
	dt = 2
	goto aT
}
