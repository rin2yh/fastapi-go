//go:build !arm64 && !amd64

package p68

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p67"
	"unsafe"
)

func Fn240(m *base.Module) int32 {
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
	ac = Fn270(m, b+344, b+352, a8, a9, ba, d)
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
	ad = Fn270(m, b+336, b+352, bc, bd, be, d)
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
	ae = Fn270(m, b+328, b+352, bg, bh, bi, d)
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
	af = Fn270(m, b+320, b+352, bk, bl, bm, d)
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
	ag = Fn270(m, b+312, b+352, bo, bp, bq, d)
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
	ah = Fn270(m, b+304, b+352, bs, bt, bu, d)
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
	ai = Fn270(m, b+296, b+352, bw, bx, by, d)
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
	aj = Fn270(m, b+288, b+352, bB, bC, bD, d)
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
	ak = Fn270(m, b+280, b+352, bF, bG, bH, d)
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
	al = Fn270(m, b+272, b+352, bV, bW, bX, d)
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
	am = Fn270(m, b+264, b+352, bZ, b0, b1, d)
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
	ao = Fn270(m, b+256, b+352, b3, b4, b5, d)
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
	at = Fn270(m, b+248, b+352, cT, cS, cR, d)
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
	au = Fn270(m, b+240, b+352, cW, cX, cY, d)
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
	av = Fn270(m, b+232, b+352, c0, c1, c2, d)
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
	aw = Fn270(m, b+224, b+352, c9, da, db, d)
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
	ax = Fn270(m, b+216, b+352, dp, dq, dr, d)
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
	az = Fn270(m, b+208, b+352, dw, dx, dy, d)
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
	aA = Fn270(m, b+200, b+352, dD, dE, dF, d)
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
	aB = Fn270(m, b+192, b+352, dK, dL, dM, d)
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
	aC = Fn270(m, b+184, b+352, dV, dW, dX, d)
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
	aD = Fn270(m, b+176, b+352, ea, eb, ec, d)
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
	aE = Fn270(m, b+168, b+352, ef, eg, eh, d)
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
	aF = Fn270(m, b+160, b+352, em, en, eo, d)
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
	aG = Fn270(m, b+152, b+352, ex, ey, ez, d)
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
	aH = Fn270(m, b+144, b+352, eH, eI, eJ, d)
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
	aI = Fn270(m, b+136, b+352, eQ, eR, eS, d)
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
	aJ = Fn270(m, b+128, b+352, e0, e1, e2, d)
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
	aK = Fn270(m, b+120, b+352, fb, fc, fd, d)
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
	aL = Fn270(m, b+112, b+352, fl, fm, fn, d)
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
	aM = Fn270(m, b+104, b+352, ft, fu, fv, d)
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
	aN = Fn270(m, b+96, b+352, fB, fC, fD, d)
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
	aO = Fn270(m, b+88, b+352, fK, fL, fM, d)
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
	aP = Fn270(m, b+80, b+352, fP, fQ, fR, d)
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
	aR = Fn270(m, b+72, b+352, f5, f6, f7, d)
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
	aS = Fn270(m, b+64, b+352, ga, gb, gc, d)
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
	aT = Fn270(m, b+56, b+352, gf, gg, gh, d)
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
	aU = Fn270(m, b+48, b+352, gr, gs, gt, d)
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
	aV = Fn270(m, b+40, b+352, gw, gx, gy, d)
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
	aW = Fn270(m, b+32, b+352, gC, gD, gE, d)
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
	aX = Fn270(m, b+24, b+352, gM, gN, gO, d)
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
	aY = Fn270(m, b+16, b+352, gW, gX, gY, d)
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
	aZ = Fn270(m, b+8, b+352, hl, hk, hj, d)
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
	a0 = Fn270(m, b, b+352, hJ, hI, hH, d)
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
func Fn377(m *base.Module, l0 int32) int32 {
	Fn371(m, l0)
	return 0
}
func Fn2284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bm, dU, b, dV, aG, aH, bn, dW, dX, D, ai, dY, dZ, d0, aj, bo int32
	var c, bp, bq, br, d1, aI, d2, R, bs, ak, d3, d4, d5, bt, bu, bv int32
	var d6, d7, d8, bw, aJ, bx, S, by, bz, bA, bB, bC, aK, d9, ea, eb int32
	var ec, bD, aL, ed, ee, aM, bE, bF, bG, bH, g, ef, eg, bI, aN, T int32
	var bJ, eh, I, aO, ei, ej, n, bK, bL, aP, bM, bN, al, bO, bP, ek int32
	var el, bQ, em, en, eo, ep, aQ, aR, bR, bS, aS, E, eq, aT, F, er int32
	var bT, aU, bU, aV, bV, es, J, o, p, bW, bX, et, aW, eu, U, bY int32
	var bZ, ev, ew, ex, aX, x, ey, ez, am, an, b0, b1, b2, b3, V, b4 int32
	var K, b5, d, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int32
	var cj, aY, eA, eB, l, ck, cl, cm, cn, eC, eD, eE, eF, ao, co, cp int32
	var ap, cq, cr, y, aZ, cs, L, ct, N, cu, q, e, cv, eG, a0, eH int32
	var W, cw, cx, eI, eJ, eK, cy, f, eL, eM, eN, eO, cz, eP, cA, a1 int32
	var cB, a2, a3, cC, cD, a4, cE, eQ, X, cF, a5, a6, cG, eR, cH, a7 int32
	var O, eS, eT, eU, aq, a8, cI, a9, cJ, eV, cK, ba, cL, eW, cM, Y int32
	var bb, eX, ar, cN, cO, eY, eZ, as, cP, cQ, cR, cS, cT, cU, P, at int32
	var e0, bc, e1, Z, cV, cW, e2, e3, e4, cX, cY, cZ, c0, c1, c2, bd int32
	var c3, e5, e6, z, c4, e7, c5, e8, c6, e9, fa, r, c7, c8, fb, fc int32
	var Q, aa, c9, da, be, bf, db, dc, au, G, av, aw, dd, fd, fe, de int32
	var df, dg, bg, ab, dh, di, dj, dk, s, ff, dl, fg, dm, fh, fi, t int32
	var ac, dn, do, fj, fk, ad, ae, dp, dq, bh, bi, dr, ds, A, H, ax int32
	var ay, dt, af, du, dv, dw, dx, ag, dy, dz, dA, u, v, dB, az, dC int32
	var dD, dE, dF, dG, dH, h, i, j, aA, dI, dJ, bj, aB, k, w, B int32
	var aC, dK, dL, aD, dM, dN, dO, dP, dQ, fl, bk, aE, bl, dR, C, aF int32
	var dS, dT, ah int32
	var fm int64
	_, _, _, _ = d0, d5, ep, eZ
	bm = 0
	dU = m.G0
	b = dU - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bm
	dV = m.G1
	fm = *(*int64)(unsafe.Add(a, uint32(dV)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fm
	if l3 == bm {
		goto I
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aG < 0 {
		goto d
	}
	if aG == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto an
	default:
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak + 28844
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ak + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak + 104833
	d3 = m.G12
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_Format(m, d4, ak+104287, b+16)
	a = m.M
d:
	bx = m.G1
	Fn2089(m, bx+28821, 340, bx+1200)
	a = m.M
	ah = 0
j:
	m.G0 = b + 96
	return ah
f:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aF == 0 {
		ah = C
		goto j
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dS {
		ah = C
		goto j
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dT
	if dT != 0 {
		ah = C
		goto j
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	ah = C
	goto j
K:
	if 1073741823 < bk {
		C = aE
		goto f
	}
	dR = bk + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = dR
	if dR != 0 {
		C = aE
		goto f
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	C = aE
	goto f
b:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aC == 0 {
		goto k
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dK {
		goto k
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dL
	if dL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
k:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aD == 0 {
		goto l
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dM {
		goto l
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dN
	if dN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
l:
	if k == 0 {
		goto m
	}
	dO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dO {
		goto m
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dP
	if dP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	dQ = m.G1
	Fn2089(m, dQ+28821, B, dQ+1200)
	a = m.M
	fl = *(*int32)(unsafe.Add(a, uint32(w)))
	bk = fl
	aE = 0
	bl = w
	goto K
L:
	by = m.Env.PyObject_IsInstance(m, c, S)
	a = m.M
	if by != -1 {
		goto ap
	}
	h = 0
	i = c
	j = 341
c:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aA == 0 {
		k = h
		w = i
		B = j
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dI {
		k = h
		w = i
		B = j
		goto b
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dJ
	if dJ != 0 {
		k = h
		w = i
		B = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	k = h
	w = i
	B = j
	goto b
aq:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto M
	}
	d6 = m.G16
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_GivenExceptionMatches(m, bv, d7)
	a = m.M
	if d8 != 0 {
		goto ar
	}
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bw
	k = bw
	w = c
	B = 341
	goto b
as:
	if D == 0 {
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bt {
		goto d
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bu
	if bu != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto d
n:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bq + 1
at:
	br = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[314])))
	aI = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[315])))
	d2 = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, d1, aI, d2)
	a = m.M
	if R == 0 {
		goto aq
	}
	bs = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bs {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bs + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = R
	S = R
	goto L
I:
	if l2 != 1 {
		goto ao
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bo {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bo + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	c = aj
	goto n
J:
	dW = m.G1
	dX = Fn2217(m, l3, l1+l2<<2, b+72, b+68, l2, aG, dW+28844)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dX < 0 {
		goto as
	}
	if l2 != 0 {
		c = D
		goto n
	}
	if D != 0 {
		c = D
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai + 28844
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai + 104833
	dY = m.G12
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, ai+104287, b+48)
	a = m.M
	goto d
an:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bn {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bn + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	goto J
M:
	aJ = Fn2092(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aJ
	if aJ != 0 {
		S = aJ
		goto L
	}
	k = 0
	w = c
	B = 341
	goto b
ar:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(aB))) = bj
	bk = bj
	aE = aB
	bl = aB
	goto K
ap:
	bz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bz {
		goto O
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bA
	if bA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
O:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bB
	if by == bB {
		goto ax
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if bC <= 1073741823 {
		goto ay
	}
	C = c
	goto f
ax:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(aK)+84))
	ea = m.G36
	if aK == ea {
		goto o
	}
	if d9&134217728 != 0 {
		goto o
	}
	eb = m.G36
	ec = m.Env.PyType_IsSubtype(m, aK, eb)
	a = m.M
	if ec != 0 {
		goto o
	}
	g = c
az:
	ef = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eg = m.G27
	if ef != eg {
		goto aA
	}
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bI {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bI + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	T = g
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	bJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bJ {
		I = T
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bJ + 1
	eh = *(*int32)(unsafe.Add(a, uint32(b)+88))
	I = eh
aD:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[316])))
	n = m.Env.PyObject_VectorcallMethod(m, ej, b+72, int32(-2147483647), aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	if I == aO {
		goto p
	}
	bK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bK {
		goto p
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bL
	if bL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bM = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bM {
		goto P
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = bN
	if bN != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
P:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al
	bO = 346
	if n == al {
		aQ = al
		aR = bO
		goto Q
	}
	bP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ek = m.G27
	if bP == ek {
		goto R
	}
	el = m.G5
	if n == el {
		goto R
	}
	bQ = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bQ + 22063
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = em
	en = m.G12
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_Format(m, eo, bQ+21685, b)
	a = m.M
	aQ = al
	aR = bO
Q:
	h = aQ
	i = g
	j = aR
	goto c
ay:
	bj = bC + 1
	aB = c
	goto N
o:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bD {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bD + 1
aE:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aL
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	aM = m.Env.PyObject_VectorcallMethod(m, ee, b+72, int32(-2147483647), aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aM
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto S
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	if bF != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if aM == 0 {
		h = aL
		i = c
		j = 344
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto T
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	if bH != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	g = aM
	goto az
R:
	bR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bR {
		goto U
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bS
	if bS != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
U:
	aS = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	E = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(E)+92))
	aT = eq
aF:
	F = *(*int32)(unsafe.Add(a, uint32(aT)))
	if F == 0 {
		goto aG
	}
	er = m.G5
	if F != er {
		goto aH
	}
aG:
	bT = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if bT != 0 {
		aT = bT
		goto aF
	}
	aU = 0
	J = aU
	o = aU
	p = aU
aI:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bW
	bX = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[314])))
	aW = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[315])))
	eu = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, et, aW, eu)
	a = m.M
	if U == bW {
		goto aJ
	}
	bY = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bY {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bY + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	x = U
aL:
	ey = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ez = m.G21
	if ey == ez {
		goto aM
	}
	V = x
	b4 = -2147483647
	K = 0
	b5 = aS
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	d = Fn2085(m, V, b5, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	if K == 0 {
		goto q
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b6 {
		goto q
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b7
	if b7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b8 {
		goto V
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b9
	if b9 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
V:
	if d == 0 {
		goto aO
	}
	ca = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ca {
		goto W
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cb
	if cb != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cc
	if o == cc {
		goto r
	}
	cd = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cd {
		goto r
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ce
	if ce != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	if J == 0 {
		goto s
	}
	cf = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cf {
		goto s
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cg
	if cg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
s:
	if p == 0 {
		goto t
	}
	ch = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ch {
		goto t
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ci
	if ci != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cj {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cj + 1
aP:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aY
	eA = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	l = m.Env.PyObject_VectorcallMethod(m, eB, b+72, int32(-2147483647), aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ck {
		goto X
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cl
	if cl != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
X:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cm
	cn = 353
	if l == cm {
		h = aY
		i = d
		j = cn
		goto c
	}
	eC = m.G9
	if l == eC {
		goto Y
	}
	eD = m.G10
	if l == eD {
		goto Y
	}
	eE = m.G5
	if l != eE {
		goto aQ
	}
Y:
	eF = m.G9
	c0 = base.B2i32(l == eF)
aR:
	c1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c1 {
		goto Z
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c2
	if c2 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bd
	if c0 != 0 {
		goto aS
	}
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c3
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[319])))
	z = Fn2082(m, e6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	c4 = 354
	if z == c3 {
		h = bd
		i = d
		j = c4
		goto c
	}
	e7 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[320])))
	e8 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(e8)+72))
	if c6 == 0 {
		goto aT
	}
	e9 = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, z, c5)
	a = m.M
	r = e9
aU:
	if r == 0 {
		h = bd
		i = d
		j = c4
		goto c
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c7 {
		goto aa
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c8
	if c8 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	fb = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fc = m.G21
	if fb == fc {
		goto aV
	}
	au = 0
	G = r
	av = -2147483648
	aw = aS
u:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	fd = Fn2085(m, G, aw, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn2065(m, fe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < de {
		goto ab
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = df
	if df != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ab:
	dg = 354
	bg = 0
	ab = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ab == bg {
		k = bg
		w = d
		B = dg
		goto b
	}
	dh = 0
	Fn2126(m, ab, dh, dh)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < di {
		goto ac
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dj
	if dj != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	k = bg
	w = d
	B = dg
	goto b
aA:
	aN = m.Env.PyObject_Str(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
	if aN != 0 {
		T = aN
		goto aC
	}
	aQ = 0
	aR = 346
	goto Q
aH:
	bU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bU {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bU + 1
aW:
	aV = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bV {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bV + 1
aX:
	es = m.Env.PyException_GetTraceback(m, F)
	a = m.M
	J = F
	o = aV
	p = es
	goto aI
a:
	dB = *(*int32)(unsafe.Add(a, uint32(E)+92))
	az = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = J
	if az == 0 {
		goto v
	}
	dC = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dC {
		goto v
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dD
	if dD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
v:
	if o == 0 {
		goto w
	}
	dE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dE {
		goto w
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dF
	if dF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	if p == 0 {
		goto x
	}
	dG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dG {
		goto x
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dH
	if dH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	h = u
	i = n
	j = v
	goto c
ad:
	u = 0
	v = 350
	goto a
y:
	ff = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[321])))
	fg = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(fg)+72))
	if dm == 0 {
		goto aY
	}
	fh = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, s, dl)
	a = m.M
	t = fh
aZ:
	ac = 351
	if t != 0 {
		goto a0
	}
	u = s
	v = ac
	goto a
aQ:
	cY = 0
	cZ = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if cZ < cY {
		h = cY
		i = d
		j = cn
		goto c
	}
	c0 = cZ
	goto aR
e:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ap == 0 {
		goto z
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cq {
		goto z
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cr
	if cr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
z:
	y = *(*int32)(unsafe.Add(a, uint32(E)+88))
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(E)+88)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	if y != 0 {
		goto a1
	}
	cs = 0
	q = cs
	e = cs
A:
	cv = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[314])))
	a0 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[322])))
	eH = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eG, a0, eH)
	a = m.M
	if W == 0 {
		goto a2
	}
	cw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cw {
		f = W
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cw + 1
	f = W
ae:
	if e == f {
		ar = 1
		goto B
	}
	eL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+84))
	if -1 < eM {
		goto C
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if eN&64 == 0 {
		goto C
	}
	eO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(eO)+84))
	if -1 < cz {
		goto af
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if eP&64 == 0 {
		goto af
	}
	cA = 1
	if e == f {
		X = cA
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if a1 == 0 {
		goto a3
	}
	cB = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	if 1 <= cB {
		goto a4
	}
	cF = 0
a5:
	ar = cF
B:
	cN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cN {
		goto ag
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cO
	if cO != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ag:
	if y == 0 {
		goto ah
	}
	eY = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if eY == q {
		goto ah
	}
	eZ = m.Env.PyException_SetTraceback(m, y, q)
	a = m.M
ah:
	as = *(*int32)(unsafe.Add(a, uint32(E)+88))
	*(*int32)(unsafe.Add(a, uint32(E)+88)) = y
	if as == 0 {
		goto D
	}
	cP = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cP {
		goto D
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cQ
	if cQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
D:
	if e == 0 {
		goto E
	}
	cR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cR {
		goto E
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cS
	if cS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	if q == 0 {
		goto F
	}
	cT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cT {
		goto F
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cU
	if cU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	if ar != 0 {
		goto a6
	}
	u = P
	v = 349
	goto a
aJ:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto a7
	}
	ev = m.G16
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_GivenExceptionMatches(m, bZ, ew)
	a = m.M
	if ex == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a7:
	aX = Fn2092(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aX
	if aX == 0 {
		goto e
	}
	x = aX
	goto aL
aM:
	am = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am
	an = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < b0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = b0 + 1
a8:
	b1 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < b1 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = b1 + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	b2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b2 {
		goto ai
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b3
	if b3 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ai:
	V = an
	b4 = 2
	K = am
	b5 = b + 72
	goto aN
aO:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ao == 0 {
		goto e
	}
	co = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < co {
		goto e
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cp
	if cp != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto e
a1:
	L = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	ct = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ct {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ct + 1
ba:
	N = *(*int32)(unsafe.Add(a, uint32(y)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	if N == 0 {
		q = 0
		e = L
		goto A
	}
	cu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cu {
		q = N
		e = L
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cu + 1
	q = N
	e = L
	goto A
a2:
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto bb
	}
	eI = m.G16
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_GivenExceptionMatches(m, cx, eJ)
	a = m.M
	if eK == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bb:
	cy = Fn2092(m, a0)
	a = m.M
	if cy == 0 {
		goto ad
	}
	f = cy
	goto ae
C:
	eX = m.Env.PyErr_GivenExceptionMatches(m, e, f)
	a = m.M
	ar = eX
	goto B
af:
	if cz&67108864 == 0 {
		goto C
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= a5 {
		goto bc
	}
	bb = 0
aj:
	ar = bb
	goto B
g:
	cF = X
	goto a5
a3:
	a4 = e
bd:
	if a4 == 0 {
		goto be
	}
	cE = *(*int32)(unsafe.Add(a, uint32(a4)+128))
	if cE != f {
		a4 = cE
		goto bd
	}
	X = cA
	goto g
a4:
	a2 = a1 + 16
	a3 = cB + -1
bf:
	cC = *(*int32)(unsafe.Add(a, uint32(a2)))
	cD = base.B2i32(cC == f)
	if cC == f {
		X = cD
		goto g
	}
	if a3 != 0 {
		a2 = a2 + 4
		a3 = a3 + -1
		goto bf
	}
	X = cD
	goto g
be:
	eQ = m.G18
	X = base.B2i32(f == eQ)
	goto g
bc:
	a6 = f + 16
	cG = a5
bg:
	eR = *(*int32)(unsafe.Add(a, uint32(a6)))
	if e == eR {
		goto bh
	}
	cH = cG + -1
	if cH != 0 {
		a6 = a6 + 4
		cG = cH
		goto bg
	}
	a7 = 0
bi:
	O = *(*int32)(unsafe.Add(a, uint32(f+16+a7<<2)))
	eS = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+84))
	if -1 < eT {
		goto h
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(O)+87)))
	if eU&64 == 0 {
		goto h
	}
	aq = 1
	if e == O {
		Y = aq
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if a8 == 0 {
		goto bj
	}
	cI = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	if cI < 1 {
		goto h
	}
	a9 = a8 + 16
	cJ = cI
bk:
	eV = *(*int32)(unsafe.Add(a, uint32(a9)))
	if eV == O {
		Y = aq
		goto i
	}
	cK = cJ + -1
	if cK == 0 {
		goto h
	}
	a9 = a9 + 4
	cJ = cK
	goto bk
bh:
	bb = 1
	goto aj
i:
	bb = Y
	goto aj
bl:
	Y = 0
	goto i
h:
	cM = a7 + 1
	if cM != a5 {
		a7 = cM
		goto bi
	}
	goto bl
bj:
	ba = e
bm:
	if ba == 0 {
		goto bn
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ba)+128))
	if cL != O {
		ba = cL
		goto bm
	}
	Y = aq
	goto i
bn:
	eW = m.G18
	if O == eW {
		Y = aq
		goto i
	}
	goto h
a6:
	at = m.G1
	Fn2089(m, at+28821, 349, at+1200)
	a = m.M
	Fn2227(m, E, b+84, b+88, b+92)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[314])))
	bc = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[319])))
	e1 = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, e0, bc, e1)
	a = m.M
	if Z == 0 {
		goto bo
	}
	cV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cV {
		s = Z
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cV + 1
	s = Z
	goto y
bo:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto ak
	}
	e2 = m.G16
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_GivenExceptionMatches(m, cW, e3)
	a = m.M
	if e4 != 0 {
		goto bp
	}
	u = P
	v = 351
	goto a
ak:
	cX = Fn2092(m, bc)
	a = m.M
	if cX != 0 {
		s = cX
		goto y
	}
	u = P
	v = 351
	goto a
bp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
aS:
	dk = *(*int32)(unsafe.Add(a, uint32(d)))
	if dk <= 1073741823 {
		goto bq
	}
	C = d
	goto f
aT:
	fa = m.Env.PyObject_GetAttr(m, z, c5)
	a = m.M
	r = fa
	goto aU
aV:
	Q = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	aa = *(*int32)(unsafe.Add(a, uint32(r)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c9 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = c9 + 1
br:
	da = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < da {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = da + 1
bs:
	be = 1
	bf = b + 72
	db = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < db {
		au = Q
		G = aa
		av = be
		aw = bf
		goto u
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dc
	if dc != 0 {
		au = Q
		G = aa
		av = be
		aw = bf
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	au = Q
	G = aa
	av = be
	aw = bf
	goto u
bq:
	bj = dk + 1
	aB = d
	goto N
aY:
	fi = m.Env.PyObject_GetAttr(m, s, dl)
	a = m.M
	t = fi
	goto aZ
a0:
	dn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dn {
		goto al
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = do
	if do != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
al:
	fj = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fk = m.G21
	if fj == fk {
		goto bt
	}
	A = 0
	H = t
	ax = aS
	ay = -2147483648
G:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dt
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	af = Fn2085(m, H, ax, ay)
	a = m.M
	if A == dt {
		goto H
	}
	du = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < du {
		goto H
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dv
	if dv != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
H:
	dw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dw {
		goto am
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dx
	if dx != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
am:
	ag = 0
	if af == ag {
		u = ag
		v = ac
		goto a
	}
	dy = 0
	Fn2126(m, af, dy, dy)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dz {
		u = ag
		v = ac
		goto a
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dA
	if dA != 0 {
		u = ag
		v = ac
		goto a
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	u = ag
	v = ac
	goto a
bt:
	ad = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dp {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dp + 1
bu:
	dq = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dq {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dq + 1
bv:
	bh = 1
	bi = b + 72
	dr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dr {
		A = ae
		H = ad
		ax = bi
		ay = bh
		goto G
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ds
	if ds != 0 {
		A = ae
		H = ad
		ax = bi
		ay = bh
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	A = ae
	H = ad
	ax = bi
	ay = bh
	goto G
}
func Fn2520(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, hD, c, hE, hF, r, dG, aL, hG, hH, j, dH, hI, cn, hJ, as int32
	var co, cp, cq, dI, hK, hL, f, aM, dJ, dK, al, hM, hN, aN, hO, hP int32
	var e, dL, dM, cr, hQ, hR, dN, hS, at, hT, hU, b, dO, dP, dQ, bC int32
	var aO, dR, dS, dT, d, dU, hV, hW, hX, dV, hY, hZ, h0, dW, h1, h2 int32
	var h3, dX, h4, h5, h6, dY, h7, h8, h9, dZ, ia, ib, ic, d0, id, ie int32
	var ig, cs, g, ih, d1, ii, d2, ij, ik, w, d3, ct, il, im, v, d4 int32
	var cu, d5, d6, d7, d8, in, io, d9, ea, eb, ec, ed, bD, ee, ef, eg int32
	var eh, ei, ej, ek, aP, ip, el, em, iq, cv, bE, bF, bG, en, bH, aQ int32
	var p, eo, ep, i, y, h, ir, is, eq, it, cw, er, cx, es, et, cy int32
	var cz, eu, ev, iu, iv, iw, ew, ex, ey, ix, iy, aR, iz, iA, aS, aT int32
	var ez, eA, cA, cB, eB, eC, am, bI, bJ, aU, aj, eD, eE, eF, eG, iB int32
	var eH, iC, eI, iD, iE, an, cC, eJ, eK, z, bK, eL, eM, aV, eN, eO int32
	var eP, eQ, cD, iF, iG, n, eR, cE, eS, eT, eU, eV, iH, iI, cF, A int32
	var eW, eX, cG, iJ, iK, iL, iM, eY, eZ, e0, e1, e2, e3, cH, iN, iO int32
	var B, e4, e5, iP, iQ, iR, iS, e6, e7, e8, e9, fa, fb, iT, iU, fc int32
	var fd, fe, iV, cI, ff, iW, iX, u, l, bL, iY, iZ, au, fg, i0, i1 int32
	var i2, fh, fi, i3, i4, av, fj, i5, i6, i7, fk, fl, fm, i8, i9, ja int32
	var q, jb, jc, jd, je, fn, fo, fp, ao, fq, jf, fr, jg, fs, jh, ji int32
	var E, aW, cJ, x, ft, jj, jk, jl, fu, fv, fw, fx, jm, jn, ak, jo int32
	var fy, jp, fz, jq, jr, ap, fA, fB, fC, cK, js, jt, ju, fD, fE, fF int32
	var cL, jv, jw, aw, fG, fH, fI, jx, jy, jz, fJ, fK, jA, jB, ax, fL int32
	var jC, jD, jE, fM, fN, cM, jF, jG, jH, ay, az, fO, fP, jI, jJ, fQ int32
	var fR, fS, fT, bM, bN, bO, cN, cO, cP, aX, aY, fU, fV, fW, fX, cQ int32
	var cR, aZ, o, fY, fZ, jK, f0, jL, f1, jM, jN, F, f2, jO, jP, a0 int32
	var jQ, jR, jS, jT, a1, jU, jV, f3, f4, jW, jX, jY, jZ, j0, k, f5 int32
	var f6, f7, f8, f9, ga, gb, gc, cS, j1, gd, j2, j3, j4, j5, j6, j7 int32
	var j8, j9, ka, kb, kc, bP, C, kd, ge, ke, gf, kf, kg, s, cT, kh int32
	var gg, gh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, bQ, gi, kt int32
	var cU, bR, gj, D, ku, kv, gk, kw, kx, gl, gm, gn, gp, gq, G, gr int32
	var gs, gt, gu, gv, gw, gx, bS, gy, ky, kz, gz, gA, gB, gC, cV, cW int32
	var cX, cY, cZ, c0, c1, c2, c3, c4, c5, gD, gE, aq, ar, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, c6, bT, c7, c8, c9, da, db int32
	var dc, dd, de, df, dg, dh, gF, gG, di, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, gH, gI, be, bf, bg, bh, bi, bj, bk, bl int32
	var bm, bn, bo, bp, H, I, J, K, L, N, O, P, Q, R, S, T int32
	var gJ, gK, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, b7, b8, b9 int32
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, gL, gM, gN int32
	var gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, dj int32
	var dk, dl, dm, dn, g3, g4, g5, g6, g7, g8, g9, do, dp, dq, dr, ds int32
	var dt, du, dv, ha, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, hb, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, hc, hd int32
	var he, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, hf, hg, hh int32
	var hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx int32
	var hy, hz, hA, hB, hC int32
	t = 0
	hD = m.G0
	c = hD - 32
	m.G0 = c
	hE = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[323])))
	r = Fn2439(m, hF, t, t, t, t)
	a = m.M
	if r != 0 {
		goto aN
	}
	dG = 0
	co = 35
	cp = dG
	cq = dG
L:
	dI = 0
	dj = co
	dk = cp
	dl = cq
	dm = dI
	dn = dI
M:
	g3 = dj
	g4 = dk
	g5 = dl
	g6 = dm
	g7 = dn
	g8 = 0
aO:
	g9 = 0
	do = g3
	dp = g4
	dq = g5
	dr = g6
	ds = g7
	dt = g9
	du = g8
	dv = g9
N:
	ha = 0
	dw = do
	dx = dp
	dy = dq
	dz = dr
	dA = ds
	dB = dt
	dC = du
	dD = dv
	dE = ha
	dF = ha
O:
	hb = 0
	U = c
	V = t
	W = r
	X = dw
	Y = dx
	Z = dy
	aa = dz
	ab = dA
	ac = dB
	ad = dC
	ae = dD
	af = dE
	ag = dF
	ah = hb
	ai = hb
a:
	hc = m.G1
	Fn2442(m, hc+36583, X, hc+2094)
	a = m.M
	hd = U
	he = V
	bq = W
	br = Y
	bs = Z
	bt = aa
	bu = ab
	bv = ac
	bw = ad
	bx = ae
	by = af
	bz = ag
	bA = ah
	bB = ai
aP:
	if bq == 0 {
		goto m
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hf {
		goto m
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = hg
	if hg != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
m:
	if br == 0 {
		goto n
	}
	hh = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hh {
		goto n
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hi
	if hi != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
n:
	if bs == 0 {
		goto o
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hj {
		goto o
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hk
	if hk != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
o:
	if bt == 0 {
		goto p
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hl {
		goto p
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hm
	if hm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
p:
	if bu == 0 {
		goto q
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hn {
		goto q
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = ho
	if ho != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
q:
	if bw == 0 {
		goto r
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hp {
		goto r
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = hq
	if hq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
r:
	if bx == 0 {
		goto s
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hr {
		goto s
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hs
	if hs != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
s:
	if bv == 0 {
		goto t
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ht {
		goto t
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = hu
	if hu != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
t:
	if by == 0 {
		goto u
	}
	hv = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hv {
		goto u
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hw
	if hw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
u:
	if bz == 0 {
		goto v
	}
	hx = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hx {
		goto v
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hy
	if hy != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
v:
	if bA == 0 {
		goto w
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hz {
		goto w
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hA
	if hA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
w:
	if bB == 0 {
		goto x
	}
	hB = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hB {
		goto x
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hC
	if hC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
x:
	m.G0 = hd + 32
	return he
aQ:
	hK = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[324])))
	f = Fn2440(m, as, hL)
	a = m.M
	if f != 0 {
		goto aR
	}
	dO = 37
	dP = as
	dQ = 0
aS:
	bC = 0
	ee = dO
	ef = dP
	eg = dQ
	eh = bC
	ei = bC
	ej = bC
	ek = bC
aT:
	aP = 0
	a2 = ee
	a3 = ef
	a4 = eg
	a5 = eh
	a6 = ei
	a7 = ej
	a8 = ek
	a9 = aP
	ba = aP
	bb = aP
	bc = aP
	bd = aP
f:
	c6 = a2
	bT = a3
	c7 = a4
	c8 = a5
	c9 = a6
	da = a7
	db = a8
	dc = a9
	dd = ba
	de = bb
	df = bc
	dg = bd
	dh = 0
aU:
	gF = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < gF {
		goto P
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = gG
	if gG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
P:
	di = 0
	if dg == di {
		be = c6
		bf = c7
		bg = c8
		bh = c9
		bi = da
		bj = db
		bk = dc
		bl = dd
		bm = de
		bn = df
		bo = dh
		bp = di
		goto y
	}
	bU = c6
	bV = c7
	bW = c8
	bX = c9
	bY = da
	bZ = db
	b0 = dc
	b1 = dd
	b2 = de
	b3 = df
	b4 = dg
	b5 = dh
	b6 = di
aV:
	gH = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < gH {
		be = bU
		bf = bV
		bg = bW
		bh = bX
		bi = bY
		bj = bZ
		bk = b0
		bl = b1
		bm = b2
		bn = b3
		bo = b5
		bp = b6
		goto y
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = gI
	if gI != 0 {
		be = bU
		bf = bV
		bg = bW
		bh = bX
		bi = bY
		bj = bZ
		bk = b0
		bl = b1
		bm = b2
		bn = b3
		bo = b5
		bp = b6
		goto y
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	be = bU
	bf = bV
	bg = bW
	bh = bX
	bi = bY
	bj = bZ
	bk = b0
	bl = b1
	bm = b2
	bn = b3
	bo = b5
	bp = b6
y:
	if bl == 0 {
		aA = be
		aB = bf
		aC = bg
		aD = bh
		aE = bi
		aF = bj
		aG = bk
		aH = bm
		aI = bn
		aJ = bo
		aK = bp
		goto g
	}
	H = be
	I = bf
	J = bg
	K = bh
	L = bi
	N = bj
	O = bk
	P = bl
	Q = bm
	R = bn
	S = bo
	T = bp
c:
	gJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gJ {
		aA = H
		aB = I
		aC = J
		aD = K
		aE = L
		aF = N
		aG = O
		aH = Q
		aI = R
		aJ = S
		aK = T
		goto g
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gK
	if gK != 0 {
		aA = H
		aB = I
		aC = J
		aD = K
		aE = L
		aF = N
		aG = O
		aH = Q
		aI = R
		aJ = S
		aK = T
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	aA = H
	aB = I
	aC = J
	aD = K
	aE = L
	aF = N
	aG = O
	aH = Q
	aI = R
	aJ = S
	aK = T
g:
	if aK == 0 {
		U = c
		V = t
		W = r
		X = aA
		Y = j
		Z = f
		aa = aB
		ab = aC
		ac = aD
		ad = aE
		ae = aF
		af = aG
		ag = aH
		ah = aI
		ai = aJ
		goto a
	}
	b7 = c
	b8 = t
	b9 = r
	ca = aA
	cb = j
	cc = f
	cd = aB
	ce = aC
	cf = aD
	cg = aE
	ch = aF
	ci = aG
	cj = aH
	ck = aI
	cl = aJ
	cm = aK
aW:
	gL = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < gL {
		U = b7
		V = b8
		W = b9
		X = ca
		Y = cb
		Z = cc
		aa = cd
		ab = ce
		ac = cf
		ad = cg
		ae = ch
		af = ci
		ag = cj
		ah = ck
		ai = cl
		goto a
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = gM
	if gM != 0 {
		U = b7
		V = b8
		W = b9
		X = ca
		Y = cb
		Z = cc
		aa = cd
		ab = ce
		ac = cf
		ad = cg
		ae = ch
		af = ci
		ag = cj
		ah = ck
		ai = cl
		goto a
	}
	gN = b7
	gO = b8
	gP = b9
	gQ = ca
	gR = cb
	gS = cc
	gT = cd
	gU = ce
	gV = cf
	gW = cg
	gX = ch
	gY = ci
	gZ = cj
	g0 = ck
	g1 = cl
	g2 = cm
aX:
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
	U = gN
	V = gO
	W = gP
	X = gQ
	Y = gR
	Z = gS
	aa = gT
	ab = gU
	ac = gV
	ad = gW
	ae = gX
	af = gY
	ag = gZ
	ah = g0
	ai = g1
	goto a
aN:
	aL = 0
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[325])))
	j = Fn2439(m, hH, aL, aL, aL, aL)
	a = m.M
	if j == 0 {
		co = 36
		cp = 0
		cq = aL
		goto L
	}
	dH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = hI
	cn = 0
	hJ = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[326])))
	as = Fn2439(m, hJ, c+20, 1, cn, cn)
	a = m.M
	if as != 0 {
		goto aQ
	}
	co = 37
	cp = j
	cq = cn
	goto L
Q:
	dj = 39
	dk = j
	dl = f
	dm = 0
	dn = al
	goto M
b:
	ar = 0
	a2 = 45
	a3 = d
	a4 = e
	a5 = b
	a6 = ar
	a7 = aq
	a8 = ar
	a9 = ar
	ba = ar
	bb = ar
	bc = ar
	bd = ar
	goto f
R:
	do = 55
	dp = j
	dq = f
	dr = e
	ds = b
	dt = gE
	du = d
	dv = g
	goto N
z:
	gD = 0
	a2 = c0
	a3 = c1
	a4 = e
	a5 = b
	a6 = c2
	a7 = d
	a8 = g
	a9 = c3
	ba = c4
	bb = c5
	bc = gD
	bd = gD
	goto f
h:
	eo = 16
	ep = 0
	i = ep
	y = bH
	h = ep
i:
	if aQ != 0 {
		goto aY
	}
	ir = *(*int32)(unsafe.Add(a, uint32(p)+4))
	is = m.G32
	eq = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ir != is {
		goto aZ
	}
	if eq <= y {
		goto j
	}
	it = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(it+y<<2)))
	er = *(*int32)(unsafe.Add(a, uint32(cw)))
	if er < 1073741824 {
		et = er
		cy = cw
		goto S
	}
	cz = cw
T:
	aZ = y + 1
	o = cz
a0:
	if i == 0 {
		goto A
	}
	fY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fY {
		goto A
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fZ
	if fZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	jK = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[327])))
	jL = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(jL)+72))
	if f1 == 0 {
		goto a1
	}
	jM = m.T0[f1].(func(*base.Module, int32, int32) int32)(m, o, f0)
	a = m.M
	F = jM
a2:
	if F != 0 {
		goto a3
	}
	cV = 56
	cW = o
	cX = h
	cY = 0
U:
	cZ = 0
	H = cV
	I = e
	J = b
	K = cW
	L = d
	N = g
	O = cX
	P = p
	Q = cY
	R = cZ
	S = cZ
	T = cZ
	goto c
V:
	if 1073741823 < cv {
		bH = bE
		aQ = bF
		p = bG
		goto h
	}
	en = cv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = en
	if en != 0 {
		bH = bE
		aQ = bF
		p = bG
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	bH = bE
	aQ = bF
	p = bG
	goto h
a4:
	ip = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	el = *(*int32)(unsafe.Add(a, uint32(ip)+112))
	if el != 0 {
		goto a5
	}
	em = 0
	c0 = ec
	c1 = v
	c2 = ed
	c3 = em
	c4 = bD
	c5 = em
	goto z
a6:
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aO {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aO + 1
	if aO == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
B:
	dR = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dR {
		goto W
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dS
	if dS != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
W:
	dT = 0
	d = m.Env.PySet_New(m, dT)
	a = m.M
	if d != 0 {
		goto a7
	}
	g3 = 45
	g4 = j
	g5 = f
	g6 = e
	g7 = b
	g8 = dT
	goto aO
aR:
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aM + 1
	if aM == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	dJ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dJ {
		goto X
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dK
	if dK != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
X:
	al = 0
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[328])))
	aN = Fn2439(m, hN, al, al, al, al)
	a = m.M
	if aN == al {
		goto Q
	}
	hO = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[329])))
	e = Fn2440(m, aN, hP)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dL {
		goto Y
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dM
	if dM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
Y:
	if e == 0 {
		goto Q
	}
	cr = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[331])))
	dN = 1
	hS = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[332])))
	at = Fn2439(m, hR, c+20, dN, hS, dN)
	a = m.M
	if at == 0 {
		dj = 41
		dk = j
		dl = f
		dm = e
		dn = al
		goto M
	}
	hT = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[330])))
	b = Fn2440(m, at, hU)
	a = m.M
	if b != 0 {
		goto a6
	}
	dO = 41
	dP = at
	dQ = e
	goto aS
a7:
	dU = 0
	hV = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[333])))
	hX = m.Env.PySet_Add(m, d, hW)
	a = m.M
	if hX < dU {
		aq = dU
		goto b
	}
	dV = 0
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[334])))
	h0 = m.Env.PySet_Add(m, d, hZ)
	a = m.M
	if h0 < dV {
		aq = dV
		goto b
	}
	dW = 0
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[335])))
	h3 = m.Env.PySet_Add(m, d, h2)
	a = m.M
	if h3 < dW {
		aq = dW
		goto b
	}
	dX = 0
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[336])))
	h6 = m.Env.PySet_Add(m, d, h5)
	a = m.M
	if h6 < dX {
		aq = dX
		goto b
	}
	dY = 0
	h7 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[337])))
	h9 = m.Env.PySet_Add(m, d, h8)
	a = m.M
	if h9 < dY {
		aq = dY
		goto b
	}
	dZ = 0
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[338])))
	ic = m.Env.PySet_Add(m, d, ib)
	a = m.M
	if ic < dZ {
		aq = dZ
		goto b
	}
	d0 = 0
	id = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[339])))
	ig = m.Env.PySet_Add(m, d, ie)
	a = m.M
	if ig < d0 {
		aq = d0
		goto b
	}
	cs = 0
	g = m.Env.PyList_New(m, cs)
	a = m.M
	if g == 0 {
		do = 53
		dp = j
		dq = f
		dr = e
		ds = b
		dt = cs
		du = d
		dv = 0
		goto N
	}
	ih = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[327])))
	ii = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(ii)+72))
	if d2 == 0 {
		goto a8
	}
	ij = m.T0[d2].(func(*base.Module, int32, int32) int32)(m, r, d1)
	a = m.M
	w = ij
a9:
	if w == 0 {
		gE = cs
		goto R
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d3 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = d3 + 1
ba:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ct
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = w
	v = m.Env.PyObject_VectorcallMethod(m, im, c+20, int32(-2147483647), ct)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d4 {
		goto D
	}
	cu = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cu
	if cu != 0 {
		d6 = cu
		goto bb
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d5 {
		goto D
	}
	d6 = d5
bb:
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d7
	if d7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	if v == 0 {
		gE = ct
		goto R
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	in = m.G32
	if d8 == in {
		goto bc
	}
	io = m.G31
	if d8 != io {
		goto bd
	}
bc:
	d9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if d9 <= 1073741823 {
		goto be
	}
	bH = 0
	aQ = 0
	p = v
	goto h
a8:
	ik = m.Env.PyObject_GetAttr(m, r, d1)
	a = m.M
	w = ik
	goto a9
bd:
	ec = 55
	ed = 0
	bD = m.Env.PyObject_GetIter(m, v)
	a = m.M
	if bD != 0 {
		goto a4
	}
	ee = ec
	ef = v
	eg = e
	eh = b
	ei = ed
	ej = d
	ek = g
	goto aT
be:
	ea = d9 + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = ea
	eb = 0
	cv = ea
	bE = eb
	bF = eb
	bG = v
	goto V
a5:
	iq = *(*int32)(unsafe.Add(a, uint32(v)))
	cv = iq
	bE = -1
	bF = el
	bG = bD
	goto V
bf:
	cV = gB
	cW = o
	cX = k
	cY = gC
	goto U
j:
	ew = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ew {
		goto Z
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ex
	if ex != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Z:
	ey = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ey {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ey + 1
bg:
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[341])))
	aR = Fn2519(m, iy)
	a = m.M
	if aR == 0 {
		bK = f
		goto aa
	}
	iz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iA = m.G21
	if iz == iA {
		goto bh
	}
	am = f
	bI = -2147483647
	bJ = c + eo
	aU = 0
E:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aR
	aj = Fn2465(m, am, bJ, bI)
	a = m.M
	Fn2431(m, aU)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eD {
		goto ab
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eE
	if eE != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ab:
	eF = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eF {
		goto ac
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eG
	if eG != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ac:
	if aj == 0 {
		goto ad
	}
	iB = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[342])))
	iC = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(iC)+72))
	if eI == 0 {
		goto bi
	}
	iD = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, aj, eH)
	a = m.M
	an = iD
bj:
	if an != 0 {
		goto bk
	}
	cC = 0
	b7 = c
	b8 = t
	b9 = r
	ca = 60
	cb = j
	cc = f
	cd = e
	ce = b
	cf = i
	cg = d
	ch = g
	ci = h
	cj = cC
	ck = cC
	cl = cC
	cm = aj
	goto aW
aY:
	eu = m.T0[aQ].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if eu != 0 {
		aZ = y
		o = eu
		goto a0
	}
	ev = m.Env.PyErr_Occurred(m)
	a = m.M
	if ev == 0 {
		goto j
	}
	iu = m.G23
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = Fn2462(m, ev, iv)
	a = m.M
	if iw != 0 {
		goto bl
	}
	cV = 55
	cW = i
	cX = h
	cY = 0
	goto U
S:
	*(*int32)(unsafe.Add(a, uint32(cy))) = et + 1
	cz = cy
	goto T
aZ:
	if eq <= y {
		goto j
	}
	cx = *(*int32)(unsafe.Add(a, uint32(p+eo+y<<2)))
	es = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < es {
		cz = cx
		goto T
	}
	et = es
	cy = cx
	goto S
bl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
F:
	dw = cQ
	dx = j
	dy = f
	dz = e
	dA = b
	dB = i
	dC = d
	dD = g
	dE = h
	dF = cR
	goto O
ad:
	cQ = 60
	cR = 0
	goto F
bm:
	eO = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eO {
		goto ae
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eP
	if eP != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ae:
	eQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eQ {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = eQ + 1
bn:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cD
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	n = m.Env.PyObject_VectorcallMethod(m, iG, c+12, int32(-2147483647), cD)
	a = m.M
	eR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eR {
		goto G
	}
	cE = eR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cE
	if cE != 0 {
		eT = cE
		goto bo
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eS {
		goto G
	}
	eT = eS
bo:
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eU
	if eU != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
G:
	if n != 0 {
		goto bp
	}
	cQ = 60
	cR = cD
	goto F
aa:
	eL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < eL {
		goto ad
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = eM
	aV = 0
	eN = 60
	if eM == aV {
		gN = c
		gO = t
		gP = r
		gQ = eN
		gR = j
		gS = f
		gT = e
		gU = b
		gV = i
		gW = d
		gX = g
		gY = h
		gZ = aV
		g0 = aV
		g1 = aV
		g2 = bK
		goto aX
	}
	cQ = eN
	cR = aV
	goto F
bh:
	aS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ez {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = ez + 1
bq:
	eA = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eA {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = eA + 1
br:
	cA = 2
	cB = c + 12
	eB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eB {
		am = aS
		bI = cA
		bJ = cB
		aU = aT
		goto E
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eC
	if eC != 0 {
		am = aS
		bI = cA
		bJ = cB
		aU = aT
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	am = aS
	bI = cA
	bJ = cB
	aU = aT
	goto E
bi:
	iE = m.Env.PyObject_GetAttr(m, aj, eH)
	a = m.M
	an = iE
	goto bj
bk:
	eJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eJ {
		goto af
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eK
	if eK != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
af:
	z = Fn2521(m, an, 1)
	a = m.M
	if z != 0 {
		goto bm
	}
	bK = an
	goto aa
bp:
	eV = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < eV {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = eV + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	cF = 0
	A = m.Env.PyObject_VectorcallMethod(m, iI, c+12, int32(-2147483646), cF)
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < eW {
		goto ag
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = eX
	if eX != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ag:
	cG = 62
	if A == 0 {
		U = c
		V = t
		W = r
		X = cG
		Y = j
		Z = f
		aa = e
		ab = b
		ac = i
		ad = d
		ae = g
		af = h
		ag = n
		ah = 0
		ai = cF
		goto a
	}
	iJ = m.G9
	if A == iJ {
		goto ah
	}
	iK = m.G10
	if A == iK {
		goto ah
	}
	iL = m.G5
	if A != iL {
		goto bt
	}
ah:
	iM = m.G9
	e0 = base.B2i32(A == iM)
bu:
	e1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < e1 {
		goto ai
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = e2
	if e2 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ai:
	if e0 == 0 {
		goto aj
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e3 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e3 + 1
bv:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cH
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	B = m.Env.PyObject_VectorcallMethod(m, iO, c+12, int32(-2147483647), cH)
	a = m.M
	e4 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e4 {
		goto ak
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e5
	if e5 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ak:
	if B != 0 {
		goto bw
	}
	U = c
	V = t
	W = r
	X = cG
	Y = j
	Z = f
	aa = e
	ab = b
	ac = i
	ad = d
	ae = g
	af = h
	ag = n
	ah = cH
	ai = 0
	goto a
al:
	aA = 62
	aB = e
	aC = b
	aD = i
	aE = d
	aF = g
	aG = h
	aH = n
	aI = fW
	aJ = 0
	aK = fX
	goto g
bt:
	eY = 0
	eZ = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if eZ < eY {
		fW = eY
		fX = A
		goto al
	}
	e0 = eZ
	goto bu
H:
	l = m.Env.PyDict_New(m)
	a = m.M
	if l != 0 {
		goto bx
	}
	U = c
	V = t
	W = r
	X = 66
	Y = j
	Z = f
	aa = e
	ab = b
	ac = i
	ad = d
	ae = g
	af = h
	ag = n
	ah = u
	ai = cF
	goto a
aj:
	iV = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[346])))
	ff = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < ff {
		u = cI
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = ff + 1
	iW = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[346])))
	u = iX
	goto H
bw:
	iP = m.G9
	if B == iP {
		goto am
	}
	iQ = m.G10
	if B == iQ {
		goto am
	}
	iR = m.G5
	if B != iR {
		goto by
	}
am:
	iS = m.G9
	e8 = base.B2i32(B == iS)
bz:
	e9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < e9 {
		goto an
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fa
	if fa != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
an:
	if e8 == 0 {
		goto aj
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fb {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = fb + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	iT = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	fc = m.Env.PyObject_VectorcallMethod(m, iU, c+12, int32(-2147483646), int32(0))
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fd {
		goto ao
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fe
	if fe != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ao:
	if fc != 0 {
		u = fc
		goto H
	}
	dw = cG
	dx = j
	dy = f
	dz = e
	dA = b
	dB = i
	dC = d
	dD = g
	dE = h
	dF = n
	goto O
by:
	e6 = 0
	e7 = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if e7 < e6 {
		fW = e6
		fX = B
		goto al
	}
	e8 = e7
	goto bz
bx:
	bL = 66
	iY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[348])))
	au = Fn2519(m, iZ)
	a = m.M
	if au != 0 {
		goto bB
	}
	aX = bL
	aY = 0
k:
	fU = aX
	fV = aY
bC:
	H = fU
	I = e
	J = b
	K = i
	L = d
	N = g
	O = h
	P = l
	Q = n
	R = u
	S = 0
	T = fV
	goto c
bB:
	fg = 0
	i0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[349])))
	i2 = m.Env.PyDict_SetItem(m, l, i1, au)
	a = m.M
	if i2 < fg {
		cN = bL
		cO = fg
		cP = au
		goto I
	}
	fh = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fh {
		goto ap
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fi
	if fi != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ap:
	i3 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[350])))
	av = Fn2519(m, i4)
	a = m.M
	if av != 0 {
		goto bD
	}
	aX = 67
	aY = 0
	goto k
I:
	H = cN
	I = e
	J = b
	K = i
	L = d
	N = g
	O = h
	P = l
	Q = n
	R = u
	S = cO
	T = cP
	goto c
bD:
	fj = 0
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[351])))
	i7 = m.Env.PyDict_SetItem(m, l, i6, av)
	a = m.M
	if i7 < fj {
		cN = bL
		cO = fj
		cP = av
		goto I
	}
	fk = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fk {
		goto aq
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fl
	if fl != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aq:
	fm = 0
	i8 = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[352])))
	ja = m.G5
	q = Fn2522(m, e, i9, ja)
	a = m.M
	if q == fm {
		goto ar
	}
	jb = m.G9
	if q == jb {
		goto as
	}
	jc = m.G10
	if q == jc {
		goto as
	}
	jd = m.G5
	if q != jd {
		goto bE
	}
as:
	je = m.G9
	fp = base.B2i32(q == je)
bF:
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if fp != 0 {
		goto bG
	}
	if 1073741823 < ao {
		goto at
	}
	fq = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fq
	if fq != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
at:
	jf = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[353])))
	jg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(jg)+72))
	if fs == 0 {
		goto bH
	}
	jh = m.T0[fs].(func(*base.Module, int32, int32) int32)(m, e, fr)
	a = m.M
	E = jh
bI:
	if E == 0 {
		goto ar
	}
	aW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aW {
		x = E
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aW + 1
	if aW == 1073741823 {
		x = E
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aW
	if aW == 0 {
		cJ = E
		goto au
	}
	x = E
d:
	ft = 0
	jj = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[354])))
	jl = m.Env.PyDict_SetItem(m, l, jk, x)
	a = m.M
	if ft <= jl {
		goto bJ
	}
	H = bL
	I = e
	J = b
	K = i
	L = d
	N = g
	O = h
	P = l
	Q = n
	R = u
	S = ft
	T = x
	goto c
ar:
	fU = 68
	fV = fm
	goto bC
l:
	a2 = bM
	a3 = bN
	a4 = e
	a5 = b
	a6 = i
	a7 = d
	a8 = g
	a9 = h
	ba = l
	bb = n
	bc = u
	bd = bO
	goto f
bE:
	fn = 0
	fo = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if fn <= fo {
		fp = fo
		goto bF
	}
	bM = 68
	bN = q
	bO = fn
	goto l
au:
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	x = cJ
	goto d
bG:
	if 1073741823 < ao {
		x = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ao + 1
	if ao == 1073741823 {
		x = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		x = q
		goto d
	}
	cJ = q
	goto au
bH:
	ji = m.Env.PyObject_GetAttr(m, e, fr)
	a = m.M
	E = ji
	goto bI
bJ:
	fu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fu {
		goto av
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fv
	if fv != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
av:
	fw = 0
	fx = 69
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[355])))
	ak = Fn2519(m, jn)
	a = m.M
	if ak == 0 {
		H = fx
		I = e
		J = b
		K = i
		L = d
		N = g
		O = h
		P = l
		Q = n
		R = u
		S = fw
		T = 0
		goto c
	}
	jo = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[356])))
	jp = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(jp)+72))
	if fz == 0 {
		goto bK
	}
	jq = m.T0[fz].(func(*base.Module, int32, int32) int32)(m, ak, fy)
	a = m.M
	ap = jq
bL:
	if ap == 0 {
		cN = fx
		cO = fw
		cP = ak
		goto I
	}
	fA = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fA {
		goto aw
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fB
	if fB != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aw:
	fC = 0
	cK = 66
	js = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[357])))
	ju = m.Env.PyDict_SetItem(m, l, jt, ap)
	a = m.M
	if ju < fC {
		bM = cK
		bN = ap
		bO = fC
		goto l
	}
	fD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fD {
		goto ax
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fE
	if fE != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ax:
	fF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fF {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = fF + 1
bM:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cL
	jv = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	aw = m.Env.PyObject_VectorcallMethod(m, jw, c+12, int32(-2147483647), cL)
	a = m.M
	fG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fG {
		goto ay
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fH
	if fH != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ay:
	if aw != 0 {
		goto bN
	}
	aX = 70
	aY = cL
	goto k
bK:
	jr = m.Env.PyObject_GetAttr(m, ak, fy)
	a = m.M
	ap = jr
	goto bL
bN:
	fI = 0
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[325])))
	jz = m.Env.PyDict_SetItem(m, l, jy, aw)
	a = m.M
	if jz < fI {
		bM = cK
		bN = aw
		bO = fI
		goto l
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fJ {
		goto az
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fK
	if fK != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
az:
	jA = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[358])))
	ax = m.Env.PyUnicode_Join(m, jB, g)
	a = m.M
	if ax == 0 {
		aX = 71
		aY = 0
		goto k
	}
	fL = 0
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[359])))
	jE = m.Env.PyDict_SetItem(m, l, jD, ax)
	a = m.M
	if jE < fL {
		bM = cK
		bN = ax
		bO = fL
		goto l
	}
	fM = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fM {
		goto aA
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fN
	if fN != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aA:
	cM = 0
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[360])))
	jH = m.Env.PyDict_SetItem(m, l, jG, u)
	a = m.M
	if !(cM <= jH) {
		aX = 66
		aY = cM
		goto k
	}
	ay = Fn2523(m, l)
	a = m.M
	if ay == 0 {
		U = c
		V = t
		W = r
		X = 74
		Y = j
		Z = f
		aa = e
		ab = b
		ac = i
		ad = d
		ae = g
		af = h
		ag = n
		ah = u
		ai = l
		goto a
	}
	az = Fn2524(m, ay)
	a = m.M
	if az == 0 {
		H = 74
		I = e
		J = b
		K = i
		L = d
		N = g
		O = h
		P = ay
		Q = n
		R = u
		S = l
		T = cM
		goto c
	}
	fO = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fO {
		goto aB
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fP
	if fP != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aB:
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[361])))
	fQ = m.Env.PyUnicode_Join(m, jJ, az)
	a = m.M
	if fQ == 0 {
		fR = 0
		c6 = 74
		bT = az
		c7 = e
		c8 = b
		c9 = i
		da = d
		db = g
		dc = h
		dd = fR
		de = n
		df = u
		dg = fR
		dh = l
		goto aU
	}
	fS = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fS {
		goto aC
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fT
	if fT != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aC:
	hd = c
	he = fQ
	bq = r
	br = j
	bs = f
	bt = e
	bu = b
	bv = i
	bw = d
	bx = g
	by = h
	bz = n
	bA = u
	bB = l
	goto aP
a1:
	jN = m.Env.PyObject_GetAttr(m, o, f0)
	a = m.M
	F = jN
	goto a2
a3:
	f2 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	jO = m.G11
	jP = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[362])))
	if f2 == jO {
		goto bO
	}
	jQ = m.G33
	if f2 != jQ {
		goto bP
	}
bO:
	jR = m.Env.PyDict_GetItemRef(m, F, a0, c+12)
	a = m.M
	if jR != 0 {
		goto e
	}
	jS = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(jS)+87)))
	if jT&4 == 0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	a1 = m.Env.PyTuple_Pack(m, int32(1), c)
	a = m.M
	if a1 == 0 {
		goto e
	}
	jU = m.G34
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	m.Env.PyErr_SetObject(m, jV, a1)
	a = m.M
	f3 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < f3 {
		goto e
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = f4
	if f4 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	jW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = jW
aD:
	if k != 0 {
		goto bR
	}
	c0 = 56
	c1 = F
	c2 = o
	c3 = h
	c4 = p
	c5 = 0
	goto z
bP:
	j0 = m.Env.PyObject_GetItem(m, F, a0)
	a = m.M
	k = j0
	goto aD
e:
	jZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = jZ
	goto aD
bQ:
	jX = m.G34
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	m.Env.PyErr_SetObject(m, jY, a0)
	a = m.M
	goto e
bR:
	f5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < f5 {
		goto aE
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = f6
	if f6 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aE:
	if h == 0 {
		goto J
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f7 {
		goto J
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f8
	if f8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	f9 = m.Env.PySet_Contains(m, d, k)
	a = m.M
	if -1 < f9 {
		gc = f9
		goto aF
	}
	ga = 0
	gb = Fn2525(m, d, k)
	a = m.M
	if ga <= gb {
		gc = gb
		goto aF
	}
	gB = 57
	gC = ga
bS:
	goto bf
aF:
	if gc != 1 {
		i = o
		y = aZ
		h = k
		goto i
	}
	cS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	j1 = m.G27
	if cS != j1 {
		goto bT
	}
	gd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gd {
		C = k
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = gd + 1
	C = k
aG:
	kd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[356])))
	ke = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gf = *(*int32)(unsafe.Add(a, uint32(ke)+72))
	if gf == 0 {
		goto bU
	}
	kf = m.T0[gf].(func(*base.Module, int32, int32) int32)(m, o, ge)
	a = m.M
	s = kf
bV:
	if s != 0 {
		goto bW
	}
	gr = 0
bX:
	gs = 0
	bU = 58
	bV = e
	bW = b
	bX = o
	bY = d
	bZ = g
	b0 = k
	b1 = p
	b2 = gs
	b3 = gs
	b4 = C
	b5 = 0
	b6 = gr
	goto aV
bT:
	j2 = m.G28
	if cS != j2 {
		goto bY
	}
	j3 = m.G28
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+44))
	j5 = m.T0[j4].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	bP = j5
aH:
	if bP != 0 {
		C = bP
		goto aG
	}
	gB = 58
	gC = 0
	goto bS
bY:
	j6 = m.G29
	if cS == j6 {
		j7 = m.G29
		j8 = *(*int32)(unsafe.Add(a, uint32(j7)+44))
		j9 = m.T0[j8].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		bP = j9
		goto aH
	}
	ka = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[363])))
	kc = m.Env.PyObject_Format(m, k, kb)
	a = m.M
	bP = kc
	goto aH
bU:
	kg = m.Env.PyObject_GetAttr(m, o, ge)
	a = m.M
	s = kg
	goto bV
bZ:
	gt = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gt {
		goto aI
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gu
	if gu != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aI:
	gv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gv {
		goto aJ
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gw
	if gw != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aJ:
	gx = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if gx <= bS {
		goto aK
	}
	if bS <= gx>>1 {
		goto aK
	}
	gy = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gy {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = gy + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bS + 1
	ky = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(ky+bS<<2))) = G
b1:
	gz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gz {
		i = o
		y = aZ
		h = k
		goto i
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gA
	if gA != 0 {
		i = o
		y = aZ
		h = k
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	i = o
	y = aZ
	h = k
	goto i
bW:
	cT = *(*int32)(unsafe.Add(a, uint32(s)+4))
	kh = m.G27
	if cT != kh {
		goto b2
	}
	gg = *(*int32)(unsafe.Add(a, uint32(s)))
	if gg <= 1073741823 {
		goto b3
	}
	D = s
K:
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = kv
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = C
	gk = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = D
	kw = *(*int32)(unsafe.Add(a, uint32(C)+8))
	kx = *(*int32)(unsafe.Add(a, uint32(D)+8))
	gl = *(*int32)(unsafe.Add(a, uint32(D)+16))
	gm = 25
	gn = 31
	gp = 2
	gq = 7
	G = Fn2526(m, c+20, 3, kw+kx+1, gl<<(uint(gm)%32)>>(uint(gn)%32)+int32(uint32(gl)>>(uint(gp)%32))&gq|(gk<<(uint(gm)%32)>>(uint(gn)%32)+int32(uint32(gk)>>(uint(gp)%32))&gq))
	a = m.M
	if G != 0 {
		goto bZ
	}
	gr = D
	goto bX
aL:
	if 1073741823 < cU {
		D = bR
		goto K
	}
	gj = cU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gj
	if gj != 0 {
		D = bR
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	D = bR
	goto K
b2:
	ki = m.G28
	if cT != ki {
		goto b4
	}
	kj = m.G28
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+44))
	kl = m.T0[kk].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	bQ = kl
aM:
	if bQ != 0 {
		goto b5
	}
	gi = 0
	a2 = 58
	a3 = s
	a4 = e
	a5 = b
	a6 = o
	a7 = d
	a8 = g
	a9 = k
	ba = p
	bb = gi
	bc = gi
	bd = C
	goto f
b3:
	gh = gg + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = gh
	cU = gh
	bR = s
	goto aL
b4:
	km = m.G29
	if cT == km {
		kn = m.G29
		ko = *(*int32)(unsafe.Add(a, uint32(kn)+44))
		kp = m.T0[ko].(func(*base.Module, int32) int32)(m, s)
		a = m.M
		bQ = kp
		goto aM
	}
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[363])))
	ks = m.Env.PyObject_Format(m, s, kr)
	a = m.M
	bQ = ks
	goto aM
b5:
	kt = *(*int32)(unsafe.Add(a, uint32(s)))
	cU = kt
	bR = bQ
	goto aL
aK:
	kz = m.Env.PyList_Append(m, g, G)
	a = m.M
	if kz != -1 {
		goto b1
	}
	c0 = 58
	c1 = G
	c2 = o
	c3 = k
	c4 = p
	c5 = 0
	goto z
}
func Fn3968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b0, fH, b, b1, aA, b2, bc, b3, bd, b4, be, b5, fI, fJ, bf, b6 int32
	var bg, b7, bh, b8, aB, fK, fL, fM, fN, fO, b9, ca, bi, bj, fP, bk int32
	var bl, O, P, fQ, fR, fS, fT, cb, ad, n, cc, ae, fU, bm, I, fV int32
	var cd, bn, ce, bo, cf, fW, i, J, j, cg, ch, fX, bp, fY, af, ci int32
	var cj, fZ, f0, f1, ck, y, f2, cl, f3, cm, f4, f5, p, cn, co, f6 int32
	var f7, aC, aD, cp, cq, cr, cs, Q, ag, ct, cu, e, cv, cw, cx, cy int32
	var cz, cA, cB, cC, cD, cE, cF, cG, aE, bq, cH, ah, aF, cI, cJ, q int32
	var cK, aG, cL, cM, cN, cO, cP, aH, cQ, cR, B, cS, f8, aI, K, C int32
	var f9, cT, ga, gb, gc, gd, ge, br, cU, bs, cV, gf, cW, bt, cX, gg int32
	var gh, bu, bv, cY, gi, cZ, gj, gk, z, ai, gl, c0, gm, c1, gn, gp int32
	var aj, c2, c3, c4, gq, gr, bw, D, gs, gt, ak, R, S, c5, al, am int32
	var an, ao, c6, aJ, c7, c8, c9, da, db, dc, dd, bx, de, df, by, dg int32
	var dh, bz, di, dj, dk, aK, dl, dm, dn, do, dp, dq, dr, ds, T, gu int32
	var dt, gv, du, gw, gx, L, dv, dw, dx, dy, dz, dA, dB, gy, dC, gz int32
	var dD, gA, gB, f, U, aL, dE, gC, gD, dF, bA, gE, dG, dH, gF, gG int32
	var gH, gI, gJ, gK, gL, gM, dI, dJ, gN, c, dK, dL, gO, gP, gQ, dM int32
	var bB, bC, dN, dO, dP, dQ, gR, gS, gT, gU, gV, gW, dR, bD, dS, gX int32
	var V, gY, bE, dT, dU, aM, bF, dV, dW, bG, dX, dY, bH, ap, bI, dZ int32
	var d0, d1, aN, d2, gZ, bJ, bK, r, d3, aq, d4, g0, d5, g1, d6, g2 int32
	var g3, g, aO, d7, g4, g5, d8, bL, g6, d9, ea, g7, g8, g9, ha, hb int32
	var hc, hd, he, eb, ec, hf, o, ed, ee, s, ef, eg, aP, W, eh, ei int32
	var ej, ek, bM, bN, el, em, en, aQ, hg, bO, h, eo, ar, ep, eq, bP int32
	var hh, er, as, hi, X, es, et, A, aR, hj, eu, hk, ev, hl, hm, hn int32
	var ho, hp, hq, ew, hr, N, Y, ex, ey, Z, ez, eA, eB, d, hs, ht int32
	var hu, eC, eD, hv, eE, eF, hw, hx, hy, eG, hz, eH, eI, hA, hB, hC int32
	var hD, k, eJ, eK, eL, bQ, hE, eM, at, hF, aa, eN, eO, eP, eQ, bR int32
	var eR, eS, eT, eU, eV, eW, bS, bT, ab, eX, hG, hH, hI, hJ, hK, eY int32
	var eZ, t, u, e0, ac, e1, v, w, bU, aS, aT, aU, aV, aW, aX, au int32
	var bV, bW, av, aY, aw, e2, aZ, e3, e4, a0, e5, e6, e7, e8, a1, e9 int32
	var fa, fb, fc, fd, fe, ff, hL, a2, a3, a4, bX, bY, fg, E, F, G int32
	var H, fh, fi, fj, fk, fl, fm, fn, x, l, a5, fo, fp, a6, fq, fr int32
	var a7, fs, ft, ax, a8, hM, hN, hO, a9, fu, fv, ba, fw, fx, bb, fy int32
	var fz, fA, ay, az int32
	var hP, hQ, hR, hS, fB, fC, hT, hU, fD, bZ, fE, hV, hW, fF, fG int64
	var hX, hY float64
	_, _, _, _ = fM, hq, hK, hO
	b0 = 0
	fH = m.G0
	b = fH - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	b1 = m.G1
	hP = *(*int64)(unsafe.Add(a, uint32(b1)+uint32(_consts[365])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b1)+uint32(_consts[366])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hQ
	if l3 == b0 {
		goto U
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aA < 0 {
		goto k
	}
	if aA == 0 {
		goto U
	}
	b2 = l1 + l2<<2
	switch l2 {
	case 0:
		goto aI
	case 1:
		goto V
	case 2:
		goto W
	case 3:
		goto aJ
	default:
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aB + 63406
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aB + 21920
	fK = m.G12
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_Format(m, fL, aB+104287, b+32)
	a = m.M
l:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ba == 0 {
		goto r
	}
	fw = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fw {
		goto r
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fx
	if fx != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
r:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bb == 0 {
		goto s
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fy {
		goto s
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fz
	if fz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
s:
	fA = m.G1
	Fn3858(m, fA+63393, 206, fA+2595)
	a = m.M
	ay = 0
	az = b
m:
	m.G0 = az + 144
	return ay
k:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a9 == 0 {
		goto l
	}
	fu = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fu {
		goto l
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fv
	if fv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	goto l
h:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
	a8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a8 + 63406
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8 + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a8 + 21920
	hM = m.G12
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = m.Env.PyErr_Format(m, hN, a8+104287, b+64)
	a = m.M
	goto k
aL:
	ax = P + 2
	goto h
aM:
	ax = P + 3
	goto h
aN:
	ax = l2 + bj
	goto h
n:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+124))
	n = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cc
	ae = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fU = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	bm = fU
aO:
	I = *(*int32)(unsafe.Add(a, uint32(bm)))
	if I == 0 {
		goto aP
	}
	fV = m.G5
	if I != fV {
		goto aQ
	}
aP:
	cd = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if cd != 0 {
		bm = cd
		goto aO
	}
	bn = 0
	i = bn
	J = bn
	j = bn
aR:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cg
	ch = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[367])))
	bp = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[368])))
	fY = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, fX, bp, fY)
	a = m.M
	if af == cg {
		goto aS
	}
	ci = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ci {
		y = af
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ci + 1
	y = af
X:
	f2 = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[369])))
	f3 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(f3)+72))
	if cm == 0 {
		goto aT
	}
	f4 = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, y, cl)
	a = m.M
	p = f4
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = p
	if p == 0 {
		q = y
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cn {
		goto Y
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = co
	if co != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Y:
	f6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f7 = m.G21
	if f6 == f7 {
		goto aV
	}
	Q = 0
	ag = p
	ct = b + 100
	cu = -2147483647
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	e = Fn3857(m, ag, ct, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e
	if Q == 0 {
		goto t
	}
	cv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cv {
		goto t
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cw
	if cw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	cx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cx {
		goto Z
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cy
	if cy != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
Z:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cz
	if e == cz {
		goto aX
	}
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cA
	if j == cA {
		goto u
	}
	cB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cB {
		goto u
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cC
	if cC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	if J == 0 {
		goto v
	}
	cD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cD {
		goto v
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cE
	if cE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
v:
	if i == 0 {
		goto w
	}
	cF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cF {
		goto w
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cG
	if cG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	aE = 213
	bq = 0
	cH = m.Env.PyObject_Size(m, e)
	a = m.M
	if cH != -1 {
		goto aY
	}
	v = bq
	w = aE
b:
	bU = 0
	aS = v
	aT = bU
	aU = bU
	aV = e
	aW = bU
	aX = w
x:
	au = aS
	bV = 0
	bW = aT
	av = aU
	aY = aV
	aw = aW
	e2 = aX
aZ:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aZ == 0 {
		goto y
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e3 {
		goto y
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e4
	if e4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
y:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a0 == 0 {
		goto z
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e5 {
		goto z
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = e6
	if e6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
z:
	if au == 0 {
		goto A
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < e7 {
		goto A
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = e8
	if e8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
A:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if a1 == 0 {
		goto B
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < e9 {
		goto B
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fa
	if fa != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
B:
	if av == 0 {
		goto C
	}
	fb = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fb {
		goto C
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fc
	if fc != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
C:
	if aw == 0 {
		goto D
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fd {
		goto D
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fe
	if fe != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
D:
	ff = m.G1
	Fn3858(m, ff+63393, e2, ff+2595)
	a = m.M
	if aY != 0 {
		goto a0
	}
	E = 0
	F = bV
	G = bW
	H = b
o:
	if G == 0 {
		goto E
	}
	fh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fh {
		goto E
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fi
	if fi != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
E:
	if F == 0 {
		x = E
		l = H
		goto e
	}
	fj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fj {
		x = E
		l = H
		goto e
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fk
	if fk != 0 {
		x = E
		l = H
		goto e
	}
	fl = E
	fm = F
	fn = H
a1:
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
	x = fl
	l = fn
e:
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+120))
	if a5 == 0 {
		goto F
	}
	fo = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fo {
		goto F
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fp
	if fp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
F:
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+124))
	if a6 == 0 {
		goto G
	}
	fq = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fq {
		goto G
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fr
	if fr != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
G:
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+128))
	if a7 == 0 {
		ay = x
		az = l
		goto m
	}
	fs = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fs {
		ay = x
		az = l
		goto m
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ft
	if ft != 0 {
		ay = x
		az = l
		goto m
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	ay = x
	az = l
	goto m
aa:
	b9 = 3
	ca = l2 & b9
	if ca == b9 {
		bl = l2
		goto a2
	}
	bi = b + 120 + l2<<2
	bj = 0
a3:
	fP = *(*int32)(unsafe.Add(a, uint32(bi)))
	if fP == 0 {
		goto aN
	}
	bk = bj + 1
	if ca^bk != 3 {
		bi = bi + 4
		bj = bk
		goto a3
	}
	bl = l2 + bk
a2:
	if uint32(l2) < 3 {
		goto n
	}
	O = b + 120 + bl<<2
	P = bl
a4:
	fQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if fQ == 0 {
		ax = P
		goto h
	}
	fR = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if fR != 0 {
		goto a5
	}
	ax = P + 1
	goto h
aI:
	fN = m.G1
	fO = Fn3913(m, l3, b2, b+96, b+120, l2, aA, fN+63406)
	a = m.M
	if fO < 0 {
		goto k
	}
	goto aa
U:
	if l2 != 3 {
		goto aK
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	b6 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < b6 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = b6 + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < b7 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = b7 + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < b8 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = b8 + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bh
	goto n
V:
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	b5 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < b5 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = b5 + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = be
	fI = m.G1
	fJ = Fn3913(m, l3, b2, b+96, b+120, l2, aA, fI+63406)
	a = m.M
	if fJ < 0 {
		goto k
	}
	if 2 < uint32(l2) {
		goto n
	}
	goto aa
W:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < b4 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = b4 + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bd
	goto V
aJ:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < b3 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = b3 + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bc
	goto W
a5:
	fS = *(*int32)(unsafe.Add(a, uint32(O+8)))
	if fS == 0 {
		goto aL
	}
	fT = *(*int32)(unsafe.Add(a, uint32(O+12)))
	if fT == 0 {
		goto aM
	}
	cb = P + 4
	if cb != 3 {
		O = O + 16
		P = cb
		goto a4
	}
	goto n
aQ:
	ce = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ce {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ce + 1
bc:
	bo = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cf {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cf + 1
bd:
	fW = m.Env.PyException_GetTraceback(m, I)
	a = m.M
	i = fW
	J = I
	j = bo
	goto aR
ab:
	if 1073741823 < bY {
		E = a2
		F = a3
		G = a4
		H = b
		goto o
	}
	fg = bY + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = fg
	if fg != 0 {
		E = a2
		F = a3
		G = a4
		H = b
		goto o
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	E = a2
	F = a3
	G = a4
	H = b
	goto o
H:
	aS = al
	aT = 0
	aU = am
	aV = db
	aW = an
	aX = ao
	goto x
aY:
	T = m.Env.PyLong_FromSsize_t(m, cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = T
	if T == 0 {
		v = bq
		w = aE
		goto b
	}
	gu = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[370])))
	gv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	du = *(*int32)(unsafe.Add(a, uint32(gv)+72))
	if du == 0 {
		goto be
	}
	gw = m.T0[du].(func(*base.Module, int32, int32) int32)(m, n, dt)
	a = m.M
	L = gw
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = L
	if L == 0 {
		v = bq
		w = aE
		goto b
	}
	dv = 0
	dw = Fn3953(m, T, L)
	a = m.M
	if dw < dv {
		v = dv
		w = aE
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dx {
		goto ac
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dy
	if dy != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ac:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dA {
		goto ad
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dB
	if dB != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if dw != 0 {
		goto bg
	}
	bS = 0
	bT = dz
	ab = e
bh:
	eX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if eX <= 1073741823 {
		goto bi
	}
	E = ab
	F = bS
	G = bT
	H = b
	goto o
c:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cK
	aG = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aG == cK {
		goto I
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cL {
		goto I
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cM
	if cM != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
I:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cN
	if q == cN {
		goto J
	}
	cO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cO {
		goto J
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cP
	if cP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aH == 0 {
		goto K
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cQ {
		goto K
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = cR
	if cR != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
K:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = B
	cS = *(*int32)(unsafe.Add(a, uint32(ae)+88))
	f8 = m.G16
	aI = 208
	if cS == B {
		R = B
		S = aI
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	C = *(*int32)(unsafe.Add(a, uint32(f8)))
	if K == C {
		goto L
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(f9)+84))
	if cT&67108864 == 0 {
		goto bj
	}
	ga = Fn3947(m, K, C)
	a = m.M
	bu = ga
ae:
	if bu == 0 {
		R = B
		S = aI
		goto f
	}
L:
	bv = m.G1
	Fn3858(m, bv+63393, 208, bv+2595)
	a = m.M
	Fn3922(m, ae, b+140, b+132, b+136)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[371])))
	gi = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(gi)+72))
	if cZ == 0 {
		goto bk
	}
	gj = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, ad, cY)
	a = m.M
	z = gj
bl:
	ai = 212
	if z == 0 {
		R = B
		S = ai
		goto f
	}
	gl = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[372])))
	gm = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(gm)+72))
	if c1 == 0 {
		goto bm
	}
	gn = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, z, c0)
	a = m.M
	aj = gn
bn:
	if aj != 0 {
		goto bo
	}
	al = z
	am = 0
	an = B
	ao = ai
M:
	c6 = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	aJ = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = J
	if aJ == 0 {
		goto N
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < c7 {
		goto N
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = c8
	if c8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
N:
	if j == 0 {
		goto O
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c9 {
		goto O
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = da
	if da != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	db = 0
	if i != 0 {
		goto bp
	}
	goto H
aS:
	cj = m.Env.PyErr_Occurred(m)
	a = m.M
	if cj == 0 {
		goto af
	}
	fZ = m.G16
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = m.Env.PyErr_GivenExceptionMatches(m, cj, f0)
	a = m.M
	if f1 != 0 {
		goto bq
	}
	q = 0
	goto c
af:
	ck = Fn3865(m, bp)
	a = m.M
	if ck != 0 {
		y = ck
		goto X
	}
	q = 0
	goto c
bq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
aT:
	f5 = m.Env.PyObject_GetAttr(m, y, cl)
	a = m.M
	p = f5
	goto aU
aV:
	aC = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cp {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cp + 1
br:
	cq = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cq {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cq + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aD
	cr = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cr {
		goto ag
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cs
	if cs != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ag:
	Q = aC
	ag = aD
	ct = b + 96
	cu = 2
	goto aW
aX:
	ah = 0
	aF = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aF == ah {
		q = ah
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cI {
		q = ah
		goto c
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cJ
	if cJ != 0 {
		q = ah
		goto c
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	q = ah
	goto c
bp:
	dr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dr {
		goto H
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ds
	if ds != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aS = al
	aT = 0
	aU = am
	aV = db
	aW = an
	aX = ao
	goto x
bt:
	dc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dc {
		goto ah
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dd
	if dd != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ah:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+140))
	de = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < de {
		goto ai
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = df
	if df != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
ai:
	by = *(*int32)(unsafe.Add(a, uint32(b)+136))
	dg = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dg {
		goto aj
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = dh
	if dh != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aj:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+132))
	di = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < di {
		goto ak
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = dj
	if dj != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
ak:
	dk = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = J
	if aK == 0 {
		goto P
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dl {
		goto P
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dm
	if dm != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
P:
	if j == 0 {
		goto Q
	}
	dn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dn {
		goto Q
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = do
	if do != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Q:
	if i == 0 {
		x = ak
		l = b
		goto e
	}
	dp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dp {
		x = ak
		l = b
		goto e
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dq
	if dq == 0 {
		fl = ak
		fm = i
		fn = b
		goto a1
	}
	x = ak
	l = b
	goto e
f:
	c5 = 0
	al = c5
	am = c5
	an = R
	ao = S
	goto M
bj:
	gb = *(*int32)(unsafe.Add(a, uint32(K)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+84))
	if -1 < gc {
		goto p
	}
	if -1 < cT {
		goto p
	}
	gd = *(*int32)(unsafe.Add(a, uint32(K)+84))
	if gd&1073741824 == 0 {
		goto p
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(C)+87)))
	if ge&64 == 0 {
		goto p
	}
	br = *(*int32)(unsafe.Add(a, uint32(K)+172))
	if br == 0 {
		goto bu
	}
	cU = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if cU < 1 {
		R = B
		S = aI
		goto f
	}
	bs = br + 16
	cV = cU
bv:
	gf = *(*int32)(unsafe.Add(a, uint32(bs)))
	if gf == C {
		goto L
	}
	cW = cV + -1
	if cW == 0 {
		R = B
		S = aI
		goto f
	}
	bs = bs + 4
	cV = cW
	goto bv
p:
	gh = m.Env.PyErr_GivenExceptionMatches(m, K, C)
	a = m.M
	bu = gh
	goto ae
bu:
	bt = K
bw:
	if bt == 0 {
		goto bx
	}
	cX = *(*int32)(unsafe.Add(a, uint32(bt)+128))
	if cX != C {
		bt = cX
		goto bw
	}
	goto L
bx:
	gg = m.G18
	bu = base.B2i32(C == gg)
	goto ae
bk:
	gk = m.Env.PyObject_GetAttr(m, ad, cY)
	a = m.M
	z = gk
	goto bl
bm:
	gp = m.Env.PyObject_GetAttr(m, z, c0)
	a = m.M
	aj = gp
	goto bn
bo:
	c2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c2 {
		goto al
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c3
	if c3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c4
	gq = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[373])))
	bw = Fn3857(m, gr, b+100, -2147483647)
	a = m.M
	if bw == 0 {
		al = c4
		am = aj
		an = 0
		ao = ai
		goto M
	}
	D = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if D == 0 {
		al = bw
		am = aj
		an = 0
		ao = ai
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = bw
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = aj
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[374])))
	ak = m.Env.PyUnicode_Format(m, gt, D)
	a = m.M
	if ak != 0 {
		goto bt
	}
	R = D
	S = ai
	goto f
be:
	gx = m.Env.PyObject_GetAttr(m, n, dt)
	a = m.M
	L = gx
	goto bf
g:
	e1 = 0
	aS = ac
	aT = r
	aU = e1
	aV = e
	aW = e1
	aX = 215
	goto x
a:
	e0 = 0
	au = t
	bV = h
	bW = r
	av = e0
	aY = e
	aw = e0
	e2 = u
	goto aZ
bi:
	eZ = eX + 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eZ
	a2 = ab
	a3 = bS
	a4 = bT
	bX = ab
	bY = eZ
	goto ab
am:
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eY
	t = eY
	u = A
	goto a
an:
	hG = *(*int32)(unsafe.Add(a, uint32(eL)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hG
	hH = m.G1
	hI = m.G12
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = m.Env.PyErr_Format(m, hJ, hH+61493, b+16)
	a = m.M
	goto am
bg:
	gy = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[370])))
	gz = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(gz)+72))
	if dD == 0 {
		goto by
	}
	gA = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, n, dC)
	a = m.M
	f = gA
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	U = 214
	aL = 0
	if f == aL {
		v = aL
		w = U
		goto b
	}
	dE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gC = m.G28
	gD = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[375])))
	if dE != gC {
		goto bA
	}
	bA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bA&1 == 0 {
		goto bB
	}
	gE = m.Env.PyLong_FromLong(m, int32(-3))
	a = m.M
	c = gE
i:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	if c == 0 {
		v = aL
		w = U
		goto b
	}
	dK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dK {
		goto ao
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dL
	if dL != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ao:
	gO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gP = m.G28
	gQ = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[376])))
	if gO != gP {
		goto bC
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bB&1 == 0 {
		goto bD
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		dO = bC
		goto bE
	}
	dN = bC + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = dN
	dO = dN
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	bE = dO
	dT = c
bF:
	if 1073741823 < bE {
		goto ap
	}
	dU = bE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dU
	if dU != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ap:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aM
	bF = m.Env.PyLong_FromLong(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bF
	if bF == aM {
		v = aM
		w = U
		goto b
	}
	dV = 0
	dW = Fn3965(m, dT, bF)
	a = m.M
	if dW < dV {
		v = dV
		w = U
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+140))
	dX = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dX {
		goto aq
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = dY
	if dY != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aq:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bH
	if dW == bH {
		goto bG
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bI {
		d0 = bI
		goto bH
	}
	dZ = bI + 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dZ
	d0 = dZ
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ap
	bJ = d0
	bK = ap
	r = ap
bI:
	if 1073741823 < bJ {
		goto ar
	}
	d3 = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = d3
	if d3 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ar:
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aq + 1
	if aq == 1073741823 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
R:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d4
	g0 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[370])))
	g1 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(g1)+72))
	if d6 == d4 {
		goto bJ
	}
	g2 = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, n, d5)
	a = m.M
	g = g2
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g
	aO = 0
	if g == aO {
		ac = aO
		goto g
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	g4 = m.G28
	g5 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[375])))
	if d7 != g4 {
		goto bL
	}
	bL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bL&1 == 0 {
		goto bM
	}
	g6 = m.Env.PyLong_FromLong(m, int32(-3))
	a = m.M
	o = g6
j:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = o
	if o == 0 {
		ac = aO
		goto g
	}
	ed = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ed {
		goto as
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ee
	if ee != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
as:
	s = Fn3943(m, o, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = s
	if s == 0 {
		ac = aO
		goto g
	}
	ef = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ef {
		goto at
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eg
	if eg != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
at:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aP
	W = m.Env.PyLong_FromLong(m, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = W
	if W == aP {
		ac = aP
		goto g
	}
	eh = 0
	ei = Fn3965(m, s, W)
	a = m.M
	if ei < eh {
		ac = eh
		goto g
	}
	ej = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ej {
		goto au
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ek
	if ek != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
au:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bM
	if ei == bM {
		goto bN
	}
	bN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bN {
		em = bN
		goto bO
	}
	el = bN + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = el
	em = el
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = s
	bO = em
	h = s
bP:
	if 1073741823 < bO {
		goto av
	}
	eo = bO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eo
	if eo != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
av:
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ar + 1
	if ar == 1073741823 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(eq)+56))
	if bP == ep {
		goto aw
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	if hh == 0 {
		goto aw
	}
	er = m.G5
	as = m.Env.PySlice_New(m, er, r, er)
	a = m.M
	if as == 0 {
		goto ax
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	X = m.T0[hi].(func(*base.Module, int32, int32) int32)(m, e, as)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < es {
		goto ay
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = et
	if et != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = X
	A = 216
	aR = 0
	if X == aR {
		t = aR
		u = A
		goto a
	}
	hj = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[377])))
	hk = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(hk)+72))
	if ev == 0 {
		goto bQ
	}
	hl = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, n, eu)
	a = m.M
	N = hl
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = N
	if N == 0 {
		t = aR
		u = A
		goto a
	}
	Y = Fn3954(m, X, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Y
	if Y == 0 {
		t = aR
		u = A
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ex {
		goto az
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ey
	if ey != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
az:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Z
	ez = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ez {
		goto aA
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eA
	if eA != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	eB = m.Env.PyObject_Size(m, e)
	a = m.M
	if eB == -1 {
		t = Z
		u = A
		goto a
	}
	d = m.Env.PyLong_FromSsize_t(m, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d
	if d == 0 {
		t = Z
		u = A
		goto a
	}
	hs = m.G5
	if d == hs {
		goto bS
	}
	ht = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hu = m.G28
	if ht != hu {
		goto T
	}
	eC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(eC) {
		goto bT
	}
	eD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 15 < uint32(eD) {
		goto aB
	}
	hv = *(*int32)(unsafe.Add(a, uint32(h)+12))
	eE = hv * (1 - eD&3)
	if eE != 0 {
		goto bU
	}
	eF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eF {
		k = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eF + 1
	k = d
d:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = k
	if k == 0 {
		t = Z
		u = A
		goto a
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eJ {
		goto aC
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eK
	if eK != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aC:
	eL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(eL)+56))
	if bQ == 0 {
		goto an
	}
	hE = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	if hE == 0 {
		goto an
	}
	eM = m.G5
	at = m.Env.PySlice_New(m, k, eM, eM)
	a = m.M
	if at == 0 {
		goto am
	}
	hF = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	aa = m.T0[hF].(func(*base.Module, int32, int32) int32)(m, e, at)
	a = m.M
	eN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eN {
		goto aD
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eO
	if eO != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aa
	if aa == 0 {
		t = Z
		u = A
		goto a
	}
	eP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eP {
		goto aE
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eQ
	if eQ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aE:
	bR = Fn3954(m, Y, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bR
	if bR == 0 {
		t = Z
		u = A
		goto a
	}
	eR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eR {
		goto aF
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eS
	if eS != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	eT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eT {
		goto aG
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eU
	if eU != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	eV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eV {
		goto aH
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eW
	if eW != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	bS = h
	bT = r
	ab = bR
	goto bh
by:
	gB = m.Env.PyObject_GetAttr(m, n, dC)
	a = m.M
	f = gB
	goto bz
bV:
	dI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if dG != 0 {
		goto bW
	}
	dJ = dI
bX:
	gN = m.Env.PyLong_FromLong(m, dJ+-3)
	a = m.M
	c = gN
	goto i
bA:
	gK = m.G29
	if dE != gK {
		goto bY
	}
	hX = *(*float64)(unsafe.Add(a, uint32(f)+8))
	gL = m.Env.PyFloat_FromDouble(m, base.F64_add(hX, float64(-3)))
	a = m.M
	c = gL
	goto i
bB:
	dG = bA & 2
	dH = int32(uint32(bA) >> 3)
	if dH == 1 {
		goto bV
	}
	if dH != 2 {
		goto bZ
	}
	hR = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	hS = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	fB = hR<<30 | hS
	if dG != 0 {
		goto b0
	}
	fC = fB
b1:
	gF = m.Env.PyLong_FromLongLong(m, fC+-3)
	a = m.M
	c = gF
	goto i
bZ:
	gG = m.G28
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+48))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+4))
	gJ = m.T0[gI].(func(*base.Module, int32, int32) int32)(m, f, dF)
	a = m.M
	c = gJ
	goto i
b0:
	fC = 0 - fB
	goto b1
bY:
	gM = m.Env.PyNumber_Subtract(m, f, dF)
	a = m.M
	c = gM
	goto i
bW:
	dJ = 0 - dI
	goto bX
q:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = V
	if V == 0 {
		v = aL
		w = U
		goto b
	}
	gY = *(*int32)(unsafe.Add(a, uint32(c)))
	bE = gY
	dT = V
	goto bF
b2:
	dR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dP != 0 {
		goto b3
	}
	bD = dR
b4:
	dS = base.I32_div_s(bD, int32(2))
	gX = m.Env.PyLong_FromLong(m, dS-base.B2i32(bD < dS<<1))
	a = m.M
	V = gX
	goto q
bC:
	gW = m.Env.PyNumber_FloorDivide(m, c, dM)
	a = m.M
	V = gW
	goto q
bD:
	dP = bB & 2
	dQ = int32(uint32(bB) >> 3)
	if dQ == 1 {
		goto b2
	}
	if dQ != 2 {
		goto b5
	}
	hT = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	hU = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	fD = hT<<30 | hU
	if dP != 0 {
		goto b6
	}
	bZ = fD
b7:
	fE = base.I64_div_s(bZ, int64(2))
	gR = m.Env.PyLong_FromLongLong(m, fE-base.I64_extend_i32_u(base.B2i32(bZ < fE<<1)))
	a = m.M
	V = gR
	goto q
b5:
	gS = m.G28
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+48))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+116))
	gV = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, c, dM)
	a = m.M
	V = gV
	goto q
b6:
	bZ = 0 - fD
	goto b7
b3:
	bD = 0 - dR
	goto b4
bG:
	d1 = 0
	aN = m.Env.PyLong_FromLong(m, d1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aN
	if aN == d1 {
		v = bH
		w = U
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aN
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	gZ = *(*int32)(unsafe.Add(a, uint32(d2)))
	bJ = gZ
	bK = d2
	r = aN
	goto bI
bJ:
	g3 = m.Env.PyObject_GetAttr(m, n, d5)
	a = m.M
	g = g3
	goto bK
b8:
	eb = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if d9 != 0 {
		goto b9
	}
	ec = eb
ca:
	hf = m.Env.PyLong_FromLong(m, ec+-3)
	a = m.M
	o = hf
	goto j
bL:
	hc = m.G29
	if d7 != hc {
		goto cb
	}
	hY = *(*float64)(unsafe.Add(a, uint32(g)+8))
	hd = m.Env.PyFloat_FromDouble(m, base.F64_add(hY, float64(-3)))
	a = m.M
	o = hd
	goto j
bM:
	d9 = bL & 2
	ea = int32(uint32(bL) >> 3)
	if ea == 1 {
		goto b8
	}
	if ea != 2 {
		goto cc
	}
	hV = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	hW = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	fF = hV<<30 | hW
	if d9 != 0 {
		goto cd
	}
	fG = fF
ce:
	g7 = m.Env.PyLong_FromLongLong(m, fG+-3)
	a = m.M
	o = g7
	goto j
cc:
	g8 = m.G28
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+48))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+4))
	hb = m.T0[ha].(func(*base.Module, int32, int32) int32)(m, g, d8)
	a = m.M
	o = hb
	goto j
cd:
	fG = 0 - fF
	goto ce
cb:
	he = m.Env.PyNumber_Subtract(m, g, d8)
	a = m.M
	o = he
	goto j
b9:
	ec = 0 - eb
	goto ca
bN:
	en = 0
	aQ = m.Env.PyLong_FromLong(m, en)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aQ
	if aQ == en {
		ac = bM
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aQ
	hg = *(*int32)(unsafe.Add(a, uint32(s)))
	bO = hg
	h = aQ
	goto bP
bQ:
	hr = m.Env.PyObject_GetAttr(m, n, eu)
	a = m.M
	N = hr
	goto bR
ax:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ew
	t = ew
	u = 216
	goto a
aw:
	hm = *(*int32)(unsafe.Add(a, uint32(eq)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = hm
	hn = m.G1
	ho = m.G12
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_Format(m, hp, hn+61493, b)
	a = m.M
	goto ax
bS:
	hC = m.G5
	hD = m.Env.PyNumber_Subtract(m, hC, h)
	a = m.M
	k = hD
	goto d
T:
	hB = Fn3946(m, d, h)
	a = m.M
	k = hB
	goto d
aB:
	hz = m.G28
	eH = *(*int32)(unsafe.Add(a, uint32(hz)+48))
	if eH == 0 {
		goto T
	}
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	if eI == 0 {
		goto T
	}
	hA = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, d, h)
	a = m.M
	k = hA
	goto d
bT:
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if hy&1 == 0 {
		goto aB
	}
	eG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eG {
		k = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eG + 1
	k = d
	goto d
bU:
	hw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	hx = m.Env.PyLong_FromSsize_t(m, hw*(1-eC&3)-eE)
	a = m.M
	k = hx
	goto d
a0:
	hL = *(*int32)(unsafe.Add(a, uint32(aY)))
	a2 = 0
	a3 = bV
	a4 = bW
	bX = aY
	bY = hL
	goto ab
}
func Fn4943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g6, b, bh, g7, cj, ck, dt, cl, du, cm, dv, cn, dw, co, dx, cp int32
	var dy, g8, g9, dz, ha, bi, dA, bj, dB, hb, bk, dC, bl, dD, hc, bm int32
	var dE, bn, dF, hd, bo, dG, bp, he, cq, hf, v, bq, dH, dI, br, dJ int32
	var dK, dL, bs, dM, dN, dO, dP, bt, dQ, cr, cs, ct, cu, cv, dR, cw int32
	var dS, hg, bu, dT, cx, hh, bv, dU, cy, hi, bw, dV, cz, hj, bx, dW int32
	var aN, hk, dX, dY, hl, hm, hn, aO, aP, aQ, t, ho, hp, dZ, d0, r int32
	var d1, d2, hq, cA, hr, aR, d3, d4, hs, ht, hu, d5, z, hv, d6, hw int32
	var d7, hx, hy, A, B, d8, d9, hz, hA, cB, cC, ea, eb, ec, ed, aS int32
	var U, ee, ef, u, eg, eh, ei, ej, ek, hB, hC, el, em, en, by, aT int32
	var hD, eo, bz, ep, eq, er, es, et, aU, hE, cD, bA, bB, bC, eu, bD int32
	var d, aV, ev, aW, w, s, C, i, j, k, l, hF, hG, ew, hH, cE int32
	var ex, cF, ey, ez, cG, cH, eA, eB, hI, hJ, hK, cI, eC, eD, eE, eF int32
	var c, bE, eG, eH, eI, hL, hM, eJ, eK, bF, eL, hN, cJ, bG, eM, hO int32
	var cK, bH, eN, hP, cL, bI, eO, hQ, eP, bJ, eQ, eR, aX, hR, hS, hT int32
	var hU, cM, eS, eT, eU, hV, hW, hX, bK, eV, bL, eW, bM, eX, bN, eY int32
	var bO, eZ, h, hY, hZ, V, F, bP, h0, cN, D, e0, h1, G, h2, W int32
	var h3, aY, h4, h5, e1, e2, e, f, g, n, o, e3, e4, e5, e6, e7 int32
	var e8, e9, fa, fb, fc, fd, h6, cO, h7, aZ, fe, ff, h8, h9, ia, fg int32
	var x, fh, ib, cP, ic, a0, fi, fj, id, ie, ig, fk, X, ih, ii, cQ int32
	var cR, fl, fm, fn, fo, a1, Y, fp, fq, Z, fr, fs, ft, fu, fv, fw int32
	var cS, fx, fy, ij, cT, ik, a2, fz, fA, il, im, in, fB, y, fC, io int32
	var cU, ip, a3, fD, fE, iq, ir, is, fF, aa, it, iu, cV, cW, fG, fH int32
	var fI, fJ, a4, ab, fK, fL, cX, fM, fN, fO, fP, fQ, fR, fS, p, fT int32
	var fU, fV, fW, fX, bQ, fY, iv, iw, fZ, f0, f1, cY, cZ, a5, a6, a7 int32
	var a8, ac, ad, a9, ba, ae, f2, f3, ix, iy, iz, iA, iB, f4, bb, c0 int32
	var c1, c2, c3, c4, bc, c5, c6, c7, c8, c9, da, db, dc, f5, f6, dd int32
	var de, df, dg, dh, di, dj, dk, dl, dm, dn, do, bd, f7, f8, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, f9, ga, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, dp, dq, gb, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, gc, gd, H, bR, bS, bT, bU, bV, bW, bX, I int32
	var J, ge, gf, gg, gh, gi, gj, be, gk, gl, gm, gn, gp, gq, gr, gs int32
	var iC, bY, bZ, b0, dr, b1, b2, b3, b4, b5, gt, K, L, N, O, P int32
	var Q, R, S, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, E, q, T int32
	var gE, gF, b6, gG, gH, b7, gI, gJ, b8, gK, gL, b9, gM, gN, ca, gO int32
	var gP, cb, gQ, gR, gS, cc, iD, iE, iF, cd, gT, gU, ce, gV, gW, cf int32
	var gX, gY, cg, gZ, g0, ch, g1, g2, ci, g3, g4, g5, bf, bg int32
	var ds, iG, iH, iI int64
	_, _, _, _, _, _ = hk, hn, hU, hX, iB, iF
	g6 = m.G0
	b = g6 - 176
	m.G0 = b
	ds = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ds
	bh = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = g7
	iG = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[379])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[380])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[381])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iI
	if l3 == 0 {
		goto T
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cj < 0 {
		goto j
	}
	if cj == 0 {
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
		goto Z
	case 6:
		goto aJ
	default:
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aN + 36557
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aN + 21920
	hk = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aL
	}
	dX = aN + 5130
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dX
	if l2 < 2 {
		goto aN
	}
	dY = 6
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dY
	hl = m.G12
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = m.Env.PyErr_Format(m, hm, aN+104287, b)
	a = m.M
d:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ce == 0 {
		goto k
	}
	gV = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < gV {
		goto k
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = gW
	if gW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
k:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cf == 0 {
		goto l
	}
	gX = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < gX {
		goto l
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = gY
	if gY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
l:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cg == 0 {
		goto m
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < gZ {
		goto m
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = g0
	if g0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
m:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ch == 0 {
		goto n
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < g1 {
		goto n
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = g2
	if g2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
n:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ci == 0 {
		goto o
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < g3 {
		goto o
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = g4
	if g4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
o:
	g5 = m.G1
	Fn4766(m, g5+36550, 981, g5+922)
	a = m.M
	bf = 0
	bg = b
e:
	m.G0 = bg + 176
	return bf
j:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cd == 0 {
		goto d
	}
	gT = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < gT {
		goto d
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = gU
	if gU != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
	goto d
aa:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = gS
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	cc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cc + 36557
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cc + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cc + 21920
	iD = m.G12
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = m.Env.PyErr_Format(m, iE, cc+104287, b+80)
	a = m.M
	goto j
b:
	ho = *(*int32)(unsafe.Add(a, uint32(b)+116))
	hp = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dZ {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = dZ + 1
aP:
	d0 = 0
	r = m.Env.PyList_New(m, d0)
	a = m.M
	if r != 0 {
		goto aQ
	}
	d1 = m.G1
	Fn4766(m, d1+36550, 997, d1+922)
	a = m.M
	E = d0
	q = b
	T = t
f:
	gE = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gE {
		goto ab
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gF
	if gF != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ab:
	b6 = *(*int32)(unsafe.Add(a, uint32(q)+112))
	if b6 == 0 {
		goto p
	}
	gG = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < gG {
		goto p
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = gH
	if gH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
p:
	b7 = *(*int32)(unsafe.Add(a, uint32(q)+116))
	if b7 == 0 {
		goto q
	}
	gI = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < gI {
		goto q
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = gJ
	if gJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
q:
	b8 = *(*int32)(unsafe.Add(a, uint32(q)+120))
	if b8 == 0 {
		goto r
	}
	gK = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < gK {
		goto r
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = gL
	if gL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
r:
	b9 = *(*int32)(unsafe.Add(a, uint32(q)+124))
	if b9 == 0 {
		goto s
	}
	gM = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < gM {
		goto s
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = gN
	if gN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
s:
	ca = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if ca == 0 {
		goto t
	}
	gO = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < gO {
		goto t
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = gP
	if gP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
t:
	cb = *(*int32)(unsafe.Add(a, uint32(q)+132))
	if cb == 0 {
		bf = E
		bg = q
		goto e
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < gQ {
		bf = E
		bg = q
		goto e
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = gR
	if gR != 0 {
		bf = E
		bg = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	bf = E
	bg = q
	goto e
T:
	v = 0
	switch l2 + -2 {
	case 0:
		cr = v
		cs = v
		ct = v
		cu = v
		goto ac
	case 1:
		dN = v
		dO = v
		dP = v
		goto ad
	case 2:
		dK = v
		dL = v
		goto ae
	case 3:
		dI = v
		goto af
	case 4:
		goto aR
	default:
		goto aK
	}
U:
	g8 = m.G1
	g9 = Fn4845(m, l3, l1+l2<<2, b+144, b+112, l2, cj, g8+36557)
	a = m.M
	if g9 < 0 {
		goto j
	}
	dz = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dz != 0 {
		bj = dz
		goto aS
	}
	ha = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[382])))
	dA = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < dA {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = dA + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bi
	bj = bi
aS:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dB != 0 {
		bl = dB
		goto aU
	}
	hb = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[382])))
	dC = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dC {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dC + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bk
	bl = bk
aU:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if dD != 0 {
		bn = dD
		goto aW
	}
	hc = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[382])))
	dE = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dE {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dE + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bm
	bn = bm
aW:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if dF != 0 {
		bp = dF
		goto aY
	}
	hd = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[382])))
	dG = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dG {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = dG + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bo
	bp = bo
aY:
	if 1 < uint32(l2) {
		aO = bl
		aP = bj
		aQ = bp
		t = bn
		goto b
	}
	he = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if he == 0 {
		gS = l2
		goto aa
	}
	cq = l2 + 1
	if cq == 2 {
		aO = bl
		aP = bj
		aQ = bp
		t = bn
		goto b
	}
	hf = *(*int32)(unsafe.Add(a, uint32(b+112+cq<<2)))
	if hf == 0 {
		gS = cq
		goto aa
	}
	aO = bl
	aP = bj
	aQ = bp
	t = bn
	goto b
V:
	cp = *(*int32)(unsafe.Add(a, uint32(l1)))
	dy = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < dy {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = dy + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cp
	goto U
W:
	co = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < dx {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = dx + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = co
	goto V
X:
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < dw {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = dw + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cn
	goto W
Y:
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < dv {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = dv + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cm
	goto X
Z:
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	du = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < du {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = du + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cl
	goto Y
aJ:
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dt = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < dt {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = dt + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ck
	goto Z
ac:
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < dR {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = dR + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(l1)))
	dS = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < dS {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = dS + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cw
	if cs != 0 {
		cx = cs
		goto a8
	}
	hg = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[382])))
	dT = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dT {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dT + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bu
	cx = bu
a8:
	if cr != 0 {
		cy = cr
		goto ba
	}
	hh = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[382])))
	dU = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dU {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = dU + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bv
	cy = bv
ba:
	if cu != 0 {
		cz = cu
		goto bc
	}
	hi = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[382])))
	dV = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < dV {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = dV + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bw
	cz = bw
bc:
	if ct != 0 {
		aO = cy
		aP = cx
		aQ = ct
		t = cz
		goto b
	}
	hj = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[382])))
	dW = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dW {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dW + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bx
	aO = cy
	aP = cx
	aQ = bx
	t = cz
	goto b
ad:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dQ {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = dQ + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bt
	cr = dO
	cs = bt
	ct = dN
	cu = dP
	goto ac
ae:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dM {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = dM + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bs
	dN = dK
	dO = bs
	dP = dL
	goto ad
af:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dJ = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dJ {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dJ + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = br
	dK = dI
	dL = br
	goto ae
aR:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dH = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dH {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = dH + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bq
	dI = bq
	goto af
aL:
	dX = aN + 5883
	goto aM
aN:
	dY = 2
	goto aO
aQ:
	d2 = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[383])))
	cA = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[384])))
	hr = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, hq, cA, hr)
	a = m.M
	if aR == 0 {
		goto bj
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < d3 {
		z = aR
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = d3 + 1
	z = aR
ag:
	hv = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[385])))
	hw = *(*int32)(unsafe.Add(a, uint32(z)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(hw)+72))
	if d7 == 0 {
		goto bk
	}
	hx = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, z, d6)
	a = m.M
	A = hx
bl:
	if A != 0 {
		goto bm
	}
	B = 0
	af = B
	ag = z
	ah = B
	ai = t
	aj = 998
	ak = B
	al = B
	am = B
	an = B
	ao = B
	ap = B
	aq = B
u:
	f9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < f9 {
		ar = af
		as = ah
		at = ai
		au = aj
		av = ak
		aw = al
		ax = am
		ay = an
		az = ao
		aA = ap
		aB = aq
		goto g
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ga
	if ga != 0 {
		ar = af
		as = ah
		at = ai
		au = aj
		av = ak
		aw = al
		ax = am
		ay = an
		az = ao
		aA = ap
		aB = aq
		goto g
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	ar = af
	as = ah
	at = ai
	au = aj
	av = ak
	aw = al
	ax = am
	ay = an
	az = ao
	aA = ap
	aB = aq
g:
	if az == 0 {
		H = ar
		bR = as
		bS = at
		bT = au
		bU = av
		bV = aw
		bW = ax
		bX = ay
		I = aA
		J = aB
		goto v
	}
	aC = ar
	aD = as
	aE = at
	aF = au
	aG = av
	aH = aw
	aI = ax
	aJ = ay
	aK = az
	aL = aA
	aM = aB
w:
	gc = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gc {
		H = aC
		bR = aD
		bS = aE
		bT = aF
		bU = aG
		bV = aH
		bW = aI
		bX = aJ
		I = aL
		J = aM
		goto v
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gd
	if gd != 0 {
		H = aC
		bR = aD
		bS = aE
		bT = aF
		bU = aG
		bV = aH
		bW = aI
		bX = aJ
		I = aL
		J = aM
		goto v
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	H = aC
	bR = aD
	bS = aE
	bT = aF
	bU = aG
	bV = aH
	bW = aI
	bX = aJ
	I = aL
	J = aM
v:
	if H == 0 {
		goto x
	}
	ge = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ge {
		goto x
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gf
	if gf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	if J == 0 {
		goto y
	}
	gg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gg {
		goto y
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gh
	if gh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
y:
	if I == 0 {
		goto z
	}
	gi = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gi {
		goto z
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gj
	if gj != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
z:
	gk = bR
	gl = bS
	gm = bT
	gn = bU
	gp = bV
	gq = bW
	gr = bX
bn:
	gs = m.G1
	Fn4766(m, gs+36550, gm, gs+922)
	a = m.M
	iC = *(*int32)(unsafe.Add(a, uint32(r)))
	bY = 0
	bZ = gk
	b0 = b
	dr = iC
	b1 = gl
	b2 = gn
	b3 = gp
	b4 = gq
	b5 = gr
bo:
	if 1073741823 < dr {
		K = bY
		L = bZ
		N = b0
		O = b1
		P = b2
		Q = b3
		R = b4
		S = b5
		goto A
	}
	gt = dr + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gt
	if gt != 0 {
		K = bY
		L = bZ
		N = b0
		O = b1
		P = b2
		Q = b3
		R = b4
		S = b5
		goto A
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	K = bY
	L = bZ
	N = b0
	O = b1
	P = b2
	Q = b3
	R = b4
	S = b5
A:
	if L == 0 {
		goto B
	}
	gu = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gu {
		goto B
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gv
	if gv != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
B:
	if P == 0 {
		goto C
	}
	gw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gw {
		goto C
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gx
	if gx != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
C:
	if Q == 0 {
		goto D
	}
	gy = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gy {
		goto D
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gz
	if gz != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
D:
	if R == 0 {
		goto E
	}
	gA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gA {
		goto E
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gB
	if gB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
E:
	if S == 0 {
		E = K
		q = N
		T = O
		goto f
	}
	gC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gC {
		E = K
		q = N
		T = O
		goto f
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gD
	if gD != 0 {
		E = K
		q = N
		T = O
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	E = K
	q = N
	T = O
	goto f
F:
	be = 0
	gk = be
	gl = t
	gm = 998
	gn = be
	gp = be
	gq = be
	gr = be
	goto bn
bj:
	d4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d4 == 0 {
		goto bp
	}
	hs = m.G16
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = m.Env.PyErr_GivenExceptionMatches(m, d4, ht)
	a = m.M
	if hu == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	d5 = Fn4790(m, cA)
	a = m.M
	if d5 == 0 {
		goto F
	}
	z = d5
	goto ag
bk:
	hy = m.Env.PyObject_GetAttr(m, z, d6)
	a = m.M
	A = hy
	goto bl
G:
	gb = 0
	aC = dp
	aD = c
	aE = s
	aF = dq
	aG = i
	aH = j
	aI = k
	aJ = l
	aK = d
	aL = gb
	aM = gb
	goto w
bm:
	d8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d8 {
		goto ah
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d9
	if d9 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ah:
	hz = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hA = m.G21
	if hz == hA {
		goto bq
	}
	aS = A
	U = 0
	ee = b + 144 | 4
	ef = -2147483642
br:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ho
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hp
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = U
	u = Fn4772(m, aS, ee, ef)
	a = m.M
	if U == 0 {
		goto H
	}
	eg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eg {
		goto H
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eh
	if eh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
H:
	ei = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ei {
		goto ai
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ej
	if ej != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ai:
	if u == 0 {
		goto F
	}
	ek = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hB = m.G32
	if ek == hB {
		goto bs
	}
	hC = m.G31
	if ek != hC {
		goto bt
	}
bs:
	el = *(*int32)(unsafe.Add(a, uint32(u)))
	if el <= 1073741823 {
		goto bu
	}
	bD = 0
	d = u
	aV = 0
I:
	ev = b + 148
	aW = 0
	w = aW
	s = t
	C = bD
	i = aW
	j = aW
	k = aW
	l = aW
J:
	if aV != 0 {
		goto bv
	}
	hF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hG = m.G32
	ew = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if hF != hG {
		goto bw
	}
	if ew <= C {
		goto h
	}
	hH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(hH+C<<2)))
	ex = *(*int32)(unsafe.Add(a, uint32(cE)))
	if ex < 1073741824 {
		ez = ex
		cG = cE
		goto aj
	}
	cH = cE
ak:
	c = cH
	bE = C + 1
bx:
	if w == 0 {
		goto K
	}
	eG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eG {
		goto K
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eH
	if eH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
K:
	eI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hL = m.G31
	if eI == hL {
		goto by
	}
	hM = m.G32
	if eI != hM {
		goto bz
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eJ != 5 {
		aX = eJ
		goto al
	}
	eK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eL {
		cJ = eK
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = eL + 1
	hN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cJ = hN
bA:
	bG = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < eM {
		cK = cJ
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = eM + 1
	hO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cK = hO
bB:
	bH = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	eN = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < eN {
		cL = cK
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = eN + 1
	hP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cL = hP
bC:
	bI = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < eO {
		eP = cL
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = eO + 1
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eP = hQ
bD:
	bJ = *(*int32)(unsafe.Add(a, uint32(eP)+16))
	eQ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < eQ {
		e = bH
		f = bJ
		g = bI
		n = bF
		o = bG
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = eQ + 1
	e = bH
	f = bJ
	g = bI
	n = bF
	o = bG
a:
	if i == 0 {
		goto L
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e3 {
		goto L
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e4
	if e4 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	if j == 0 {
		goto M
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < e5 {
		goto M
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = e6
	if e6 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	e7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e7 {
		goto am
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e8
	if e8 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
am:
	if k == 0 {
		goto N
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e9 {
		goto N
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fa
	if fa != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	if l == 0 {
		goto O
	}
	fb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fb {
		goto O
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fc
	if fc != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	fd = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[383])))
	cO = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[386])))
	h7 = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, h6, cO, h7)
	a = m.M
	if aZ == 0 {
		goto bE
	}
	fe = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fe {
		x = aZ
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fe + 1
	x = aZ
an:
	fh = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[383])))
	cP = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[387])))
	ic = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, ib, cP, ic)
	a = m.M
	if a0 == 0 {
		goto bF
	}
	fi = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fi {
		X = a0
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = fi + 1
	X = a0
ao:
	ih = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ii = m.G21
	if ih == ii {
		goto bG
	}
	a1 = x
	Y = 0
	fp = ev
	fq = -2147483646
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Y
	Z = Fn4772(m, a1, fp, fq)
	a = m.M
	if Y == 0 {
		goto P
	}
	fr = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fr {
		goto P
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fs
	if fs != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
P:
	ft = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ft {
		goto ap
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fu
	if fu != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ap:
	fv = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fv {
		goto aq
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fw
	if fw != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aq:
	cS = 0
	if Z != 0 {
		goto bI
	}
	fx = 0
	a5 = fx
	a6 = 1000
	a7 = cS
	a8 = fx
i:
	aC = a5
	aD = c
	aE = e
	aF = a6
	aG = n
	aH = o
	aI = g
	aJ = f
	aK = d
	aL = a7
	aM = a8
	goto w
bq:
	cB = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < ea {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = ea + 1
bJ:
	eb = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < eb {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = eb + 1
bK:
	ec = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ec {
		goto ar
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ed
	if ed != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ar:
	aS = cB
	U = cC
	ee = b + 144
	ef = 7
	goto br
as:
	if bd == 0 {
		goto Q
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < f7 {
		goto Q
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = f8
	if f8 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
Q:
	if de == 0 {
		ar = dd
		as = df
		at = dg
		au = dh
		av = di
		aw = dj
		ax = dk
		ay = dl
		az = dm
		aA = dn
		aB = do
		goto g
	}
	af = dd
	ag = de
	ah = df
	ai = dg
	aj = dh
	ak = di
	al = dj
	am = dk
	an = dl
	ao = dm
	ap = dn
	aq = do
	goto u
R:
	f5 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < f5 {
		goto at
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = f6
	if f6 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
at:
	dd = c0
	de = c1
	df = c2
	dg = c4
	dh = c5
	di = c6
	dj = c7
	dk = c8
	dl = c9
	dm = da
	dn = db
	do = c3
	bd = dc
	goto as
au:
	if 1073741823 < cD {
		bD = bA
		d = bB
		aV = bC
		goto I
	}
	eu = cD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eu
	if eu != 0 {
		bD = bA
		d = bB
		aV = bC
		goto I
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	bD = bA
	d = bB
	aV = bC
	goto I
bt:
	by = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if by != 0 {
		goto bL
	}
	aT = 0
	ep = aT
	eq = aT
	er = aT
	es = aT
	et = aT
bM:
	aU = 0
	c0 = aU
	c1 = aU
	c2 = 0
	c3 = aU
	c4 = t
	bc = u
	c5 = 998
	c6 = ep
	c7 = eq
	c8 = er
	c9 = es
	da = et
	db = aU
	dc = aU
	goto R
bu:
	em = el + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = em
	en = 0
	cD = em
	bA = en
	bB = u
	bC = en
	goto au
bN:
	hE = *(*int32)(unsafe.Add(a, uint32(u)))
	cD = hE
	bA = -1
	bB = by
	bC = eo
	goto au
bL:
	hD = *(*int32)(unsafe.Add(a, uint32(by)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(hD)+112))
	if eo != 0 {
		goto bN
	}
	bz = 0
	ep = bz
	eq = bz
	er = bz
	es = bz
	et = by
	goto bM
c:
	f2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f2 {
		goto av
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f3
	if f3 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
av:
	ix = Fn4869(m)
	a = m.M
	if ix != 0 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a9
	iy = m.G1
	iz = m.G22
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = m.Env.PyErr_Format(m, iA, iy+45284, b+64)
	a = m.M
bO:
	f4 = 999
	bb = 0
	if F == bb {
		dd = ac
		de = ad
		df = c
		dg = s
		dh = f4
		di = i
		dj = j
		dk = k
		dl = l
		dm = d
		dn = bb
		do = bb
		bd = ae
		goto as
	}
	c0 = ac
	c1 = ad
	c2 = c
	c3 = bb
	c4 = s
	bc = F
	c5 = f4
	c6 = i
	c7 = j
	c8 = k
	c9 = l
	da = d
	db = bb
	dc = ae
	goto R
aw:
	cZ = 0
	a5 = cZ
	a6 = 1000
	a7 = cZ
	a8 = cZ
	goto i
ax:
	cY = 0
	af = cY
	ag = x
	ah = c
	ai = e
	aj = 1000
	ak = n
	al = o
	am = g
	an = f
	ao = d
	ap = cY
	aq = cY
	goto u
ay:
	a5 = 0
	a6 = 1001
	a7 = cS
	a8 = Z
	goto i
bP:
	a5 = y
	a6 = 1001
	a7 = cS
	a8 = Z
	goto i
h:
	eC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eC {
		goto az
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eD
	if eD != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
az:
	eE = *(*int32)(unsafe.Add(a, uint32(r)))
	if eE <= 1073741823 {
		goto bQ
	}
	K = r
	L = w
	N = b
	O = s
	P = i
	Q = j
	R = k
	S = l
	goto A
bv:
	eA = m.T0[aV].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if eA != 0 {
		c = eA
		bE = C
		goto bx
	}
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB == 0 {
		goto h
	}
	hI = m.G23
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = Fn4842(m, eB, hJ)
	a = m.M
	if hK != 0 {
		goto bR
	}
	cI = 0
	aC = cI
	aD = w
	aE = s
	aF = 998
	aG = i
	aH = j
	aI = k
	aJ = l
	aK = d
	aL = cI
	aM = cI
	goto w
aj:
	*(*int32)(unsafe.Add(a, uint32(cG))) = ez + 1
	cH = cG
	goto ak
bw:
	if ew <= C {
		goto h
	}
	cF = *(*int32)(unsafe.Add(a, uint32(d+16+C<<2)))
	ey = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ey {
		cH = cF
		goto ak
	}
	ez = ey
	cG = cF
	goto aj
bR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
bQ:
	eF = eE + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = eF
	bY = r
	bZ = w
	b0 = b
	dr = eF
	b1 = s
	b2 = i
	b3 = j
	b4 = k
	b5 = l
	goto bo
bS:
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	V = *(*int32)(unsafe.Add(a, uint32(hZ)+112))
	F = m.T0[V].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if F != 0 {
		goto bT
	}
	bP = 0
	ac = bP
	ad = bP
	a9 = hY + 21920
	ba = bP
	ae = bP
	goto c
aA:
	dp = 0
	dq = 999
	goto G
bz:
	h = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if h != 0 {
		goto bS
	}
	goto aA
bU:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eV = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < eV {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = eV + 1
bV:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eW = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < eW {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = eW + 1
bW:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eX = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eX {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = eX + 1
bX:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eY = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < eY {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = eY + 1
bY:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eZ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eZ {
		e = bM
		f = bO
		g = bN
		n = bK
		o = bL
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = eZ + 1
	e = bM
	f = bO
	g = bN
	n = bK
	o = bL
	goto a
al:
	if aX < 6 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 5
	hR = m.G1
	hS = m.G22
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	hU = m.Env.PyErr_Format(m, hT, hR+104371, b+32)
	a = m.M
	goto aA
by:
	eR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eR == 5 {
		goto bU
	}
	aX = eR
	goto al
bZ:
	cM = 0
	eS = 999
	if aX < cM {
		dp = cM
		dq = eS
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aX
	eT = m.G1
	if aX == 1 {
		goto b0
	}
	eU = 21920
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eT + eU
	hV = m.G22
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = m.Env.PyErr_Format(m, hW, eT+45284, b+48)
	a = m.M
	dp = cM
	dq = eS
	goto G
b0:
	eU = 104833
	goto b1
bT:
	h0 = m.G1
	cN = 0
	D = m.T0[V].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if D == 0 {
		e0 = 0
		ac = cN
		ad = e0
		a9 = h0 + 104833
		ba = 1
		ae = e0
		goto c
	}
	h1 = m.G1
	G = m.T0[V].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if G == 0 {
		ac = cN
		ad = 0
		a9 = h1 + 21920
		ba = 2
		ae = D
		goto c
	}
	h2 = m.G1
	W = m.T0[V].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if W == 0 {
		ac = cN
		ad = G
		a9 = h2 + 21920
		ba = 3
		ae = D
		goto c
	}
	h3 = m.G1
	aY = m.T0[V].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if aY == 0 {
		ac = W
		ad = G
		a9 = h3 + 21920
		ba = 4
		ae = D
		goto c
	}
	h4 = m.T0[V].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	h5 = Fn4868(m, h4, 5)
	a = m.M
	if !(0 <= h5) {
		c0 = W
		c1 = G
		c2 = c
		c3 = aY
		c4 = s
		bc = F
		c5 = 999
		c6 = i
		c7 = j
		c8 = k
		c9 = l
		da = d
		db = h
		dc = D
		goto R
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < e1 {
		e = G
		f = aY
		g = W
		n = F
		o = D
		goto a
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = e2
	if e2 != 0 {
		e = G
		f = aY
		g = W
		n = F
		o = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = G
	f = aY
	g = W
	n = F
	o = D
	goto a
bE:
	ff = m.Env.PyErr_Occurred(m)
	a = m.M
	if ff == 0 {
		goto b2
	}
	h8 = m.G16
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = m.Env.PyErr_GivenExceptionMatches(m, ff, h9)
	a = m.M
	if ia == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b2:
	fg = Fn4790(m, cO)
	a = m.M
	if fg == 0 {
		goto aw
	}
	x = fg
	goto an
bF:
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if fj == 0 {
		goto b3
	}
	id = m.G16
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ig = m.Env.PyErr_GivenExceptionMatches(m, fj, ie)
	a = m.M
	if ig == 0 {
		goto ax
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b3:
	fk = Fn4790(m, cP)
	a = m.M
	if fk == 0 {
		goto ax
	}
	X = fk
	goto ao
bG:
	cQ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(x)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < fl {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = fl + 1
b4:
	fm = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < fm {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = fm + 1
b5:
	fn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fn {
		goto aB
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fo
	if fo != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aB:
	a1 = cQ
	Y = cR
	fp = b + 144
	fq = 3
	goto bH
bI:
	fy = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[383])))
	cT = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[386])))
	ik = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, ij, cT, ik)
	a = m.M
	if a2 == 0 {
		goto b6
	}
	fz = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fz {
		y = a2
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = fz + 1
	y = a2
aC:
	fC = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[383])))
	cU = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[388])))
	ip = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, io, cU, ip)
	a = m.M
	if a3 == 0 {
		goto b7
	}
	fD = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fD {
		aa = a3
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = fD + 1
	aa = a3
aD:
	it = *(*int32)(unsafe.Add(a, uint32(y)+4))
	iu = m.G21
	if it == iu {
		goto b8
	}
	a4 = y
	ab = 0
	fK = ev
	fL = -2147483646
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ab
	cX = Fn4772(m, a4, fK, fL)
	a = m.M
	if ab == 0 {
		goto S
	}
	fM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fM {
		goto S
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fN
	if fN != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
S:
	fO = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fO {
		goto aE
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fP
	if fP != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aE:
	fQ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fQ {
		goto aF
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fR
	if fR != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aF:
	if cX != 0 {
		goto ca
	}
	fS = 0
	a5 = fS
	a6 = 1001
	a7 = fS
	a8 = Z
	goto i
b6:
	fA = m.Env.PyErr_Occurred(m)
	a = m.M
	if fA == 0 {
		goto cb
	}
	il = m.G16
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = m.Env.PyErr_GivenExceptionMatches(m, fA, im)
	a = m.M
	if in == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cb:
	fB = Fn4790(m, cT)
	a = m.M
	if fB == 0 {
		goto ay
	}
	y = fB
	goto aC
aG:
	goto bP
b7:
	fE = m.Env.PyErr_Occurred(m)
	a = m.M
	if fE == 0 {
		goto cc
	}
	iq = m.G16
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	is = m.Env.PyErr_GivenExceptionMatches(m, fE, ir)
	a = m.M
	if is == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cc:
	fF = Fn4790(m, cU)
	a = m.M
	if fF == 0 {
		goto aG
	}
	aa = fF
	goto aD
b8:
	cV = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fG = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < fG {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = fG + 1
cd:
	fH = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < fH {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = fH + 1
ce:
	fI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fI {
		goto aH
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fJ
	if fJ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aH:
	a4 = cV
	ab = cW
	fK = b + 144
	fL = 3
	goto b9
ca:
	p = m.Env.PyTuple_New(m, int32(5))
	a = m.M
	if p == 0 {
		fT = 0
		af = fT
		ag = cX
		ah = c
		ai = e
		aj = 1000
		ak = n
		al = o
		am = g
		an = f
		ao = d
		ap = fT
		aq = Z
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = cX
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = Z
	fU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fU {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fU + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = e
	fV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fV {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fV + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = g
	fW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fW {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fW + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = f
	fX = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if fX <= bQ {
		goto aI
	}
	if bQ <= fX>>1 {
		goto aI
	}
	fY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fY {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = fY + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bQ + 1
	iv = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(iv+bQ<<2))) = p
cj:
	f0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f0 {
		w = c
		s = e
		C = bE
		i = n
		j = o
		k = g
		l = f
		goto J
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f1
	if f1 != 0 {
		w = c
		s = e
		C = bE
		i = n
		j = o
		k = g
		l = f
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	w = c
	s = e
	C = bE
	i = n
	j = o
	k = g
	l = f
	goto J
aI:
	iw = m.Env.PyList_Append(m, r, p)
	a = m.M
	if iw != -1 {
		goto cj
	}
	fZ = 0
	ar = p
	as = c
	at = e
	au = 1000
	av = n
	aw = o
	ax = g
	ay = f
	az = d
	aA = fZ
	aB = fZ
	goto g
}
func Fn9554(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var gb, e, cd, gc, bs, gd, aC, ce, cf, ge, gf, gg, cg, w, gh, ch int32
	var gi, ci, gj, gk, x, cj, ck, gl, cl, gm, cm, gn, gp, k, a5, cn int32
	var co, gq, cp, gr, cq, bt, gs, gt, bu, cr, gu, gv, gw, gx, cs, ct int32
	var c, cu, cv, gy, gz, gA, gB, cw, cx, cy, cz, cA, cB, bv, cC, gC int32
	var bw, gD, aD, cD, cE, gE, gF, gG, cF, y, gH, cG, gI, cH, gJ, gK int32
	var g, cI, cJ, cK, cL, gL, bx, gM, aE, cM, cN, gN, gO, gP, cO, z int32
	var gQ, cP, gR, cQ, gS, gT, am, cR, cS, cT, gU, gV, p, cU, cV, cW int32
	var cX, cY, cZ, c0, c1, c2, gW, gX, c3, an, c4, by, c5, c6, c7, bz int32
	var bA, b, c8, c9, da, db, gY, aF, gZ, g0, bB, g1, g2, g3, g4, dc int32
	var A, g5, g6, g7, g8, g9, bC, dd, de, df, dg, ha, aG, hb, hc, bD int32
	var hd, he, hf, hg, dh, B, hh, hi, hj, hk, hl, bE, di, dj, dk, dl int32
	var hm, aH, hn, ho, bF, hp, hq, hr, hs, dm, C, ht, hu, hv, hw, hx int32
	var bG, dn, do, dp, dq, dr, bH, hy, hz, ds, dt, hA, hB, du, dv, hC int32
	var hD, dw, dx, dy, dz, aI, hE, hF, hG, hH, d, hI, hJ, E, hK, dA int32
	var hL, dB, hM, hN, S, dC, dD, dE, dF, hO, hP, dG, dH, dI, hQ, hR int32
	var F, hS, dJ, hT, dK, hU, hV, n, dL, dM, dN, dO, hW, hX, dP, f int32
	var dQ, bI, dR, dS, dT, hY, hZ, h0, h1, dU, dV, h2, h3, G, h4, dW int32
	var h5, dX, h6, h7, T, dY, dZ, d0, h8, h9, d1, d2, d3, ia, ib, H int32
	var ic, d4, id, d5, ie, ig, o, d6, d7, ih, ii, ij, ik, d8, d9, ea int32
	var eb, ec, il, im, I, in, ed, io, ee, ip, iq, D, ef, eg, eh, ir int32
	var is, J, it, ei, iu, ej, iv, iw, U, ek, el, a6, h, em, en, bJ int32
	var ix, eo, ep, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, a7, iJ int32
	var bK, a8, eq, i, iK, iL, K, iM, er, iN, es, iO, iP, V, et, eu int32
	var j, ev, ew, bL, iQ, ex, ey, iR, iS, iT, iU, iV, iW, iX, iY, iZ int32
	var i0, i1, a9, i2, ba, bM, ez, q, i3, i4, eA, i5, i6, eB, eC, eD int32
	var eE, eF, bN, eG, eH, eI, eJ, r, i7, bO, eK, i8, i9, eL, ja, bP int32
	var eM, jb, jc, eN, eO, bb, bQ, bR, bS, bT, bU, eP, eQ, bV, jd, je int32
	var eR, bc, bd, eS, eT, eU, eV, eW, eX, eY, eZ, W, e0, jf, bW, e1 int32
	var jg, jh, l, ji, jj, L, jk, jl, bX, bY, e2, e3, e4, e5, e6, e7 int32
	var aJ, bZ, b0, e8, e9, N, fa, fb, fc, fd, fe, ff, fg, fh, jm, be int32
	var bf, bg, b1, b2, b3, b4, b5, b6, fi, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, fj, fk, b7, X, Y, fl, fm, fn, fo, fp, fq, fr, jn, b8, fs int32
	var ft, bh, fu, fv, fw, fx, fy, fz, bi, fA, fB, fC, fD, fE, fF, fG int32
	var fH, jo, b9, ca, fI, s, t, u, v, fJ, jp, aS, aT, aU, bj, bk int32
	var bl, bm, bn, bo, bp, bq, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT int32
	var fU, Z, aa, ab, ac, ad, ae, af, ao, ap, aq, ar, as, at, au, fV int32
	var fW, aV, aW, aX, aY, aZ, a0, av, aw, ax, ay, az, aA, fX, fY, a1 int32
	var br, a2, a3, a4, fZ, cb, f0, cc, f1, f2, f3, jq, O, ag, ah, P int32
	var Q, R, f4, ai, aj, ak, al, f5, f6, f7, f8, f9, ga, aB int32
	gb = m.G0
	e = gb - 16
	m.G0 = e
	cd = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[389])))
	bs = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[390])))
	gd = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, gc, bs, gd)
	a = m.M
	if aC == 0 {
		goto aU
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ce {
		w = aC
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = ce + 1
	w = aC
D:
	gh = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[391])))
	gi = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(gi)+72))
	if ci == 0 {
		goto aV
	}
	gj = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, w, ch)
	a = m.M
	x = gj
aW:
	if x != 0 {
		goto aX
	}
	aS = w
	aT = 115
	aU = 0
h:
	bj = 0
	bk = aS
	bl = bj
	bm = aT
	bn = aU
	bo = bj
	bp = bj
	bq = bj
aY:
	fK = *(*int32)(unsafe.Add(a, uint32(bk)))
	if fK <= 1073741823 {
		goto aZ
	}
	Z = bl
	aa = bm
	ab = bn
	ac = bo
	ad = bp
	ae = 0
	af = bq
d:
	if af == 0 {
		aV = Z
		aW = aa
		aX = ab
		aY = ac
		aZ = ad
		a0 = ae
		goto l
	}
	ao = Z
	ap = aa
	aq = ab
	ar = ac
	as = ad
	at = ae
	au = af
m:
	fV = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fV {
		aV = ao
		aW = ap
		aX = aq
		aY = ar
		aZ = as
		a0 = at
		goto l
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fW
	if fW != 0 {
		aV = ao
		aW = ap
		aX = aq
		aY = ar
		aZ = as
		a0 = at
		goto l
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	aV = ao
	aW = ap
	aX = aq
	aY = ar
	aZ = as
	a0 = at
l:
	if aX == 0 {
		a1 = aV
		br = aW
		a2 = aY
		a3 = aZ
		a4 = a0
		goto n
	}
	av = aV
	aw = aW
	ax = aX
	ay = aY
	az = aZ
	aA = a0
o:
	fX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fX {
		a1 = av
		br = aw
		a2 = ay
		a3 = az
		a4 = aA
		goto n
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fY
	if fY != 0 {
		a1 = av
		br = aw
		a2 = ay
		a3 = az
		a4 = aA
		goto n
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	a1 = av
	br = aw
	a2 = ay
	a3 = az
	a4 = aA
n:
	fZ = m.G1
	Fn9503(m, fZ+55643, br, fZ+2801)
	a = m.M
	cb = 0
	if a1 == cb {
		ai = cb
		aj = a2
		ak = a3
		al = a4
		goto p
	}
	f0 = cb
	cc = a1
	f1 = a2
	f2 = a3
	f3 = a4
a0:
	jq = *(*int32)(unsafe.Add(a, uint32(cc)))
	O = f0
	ag = cc
	ah = jq
	P = f1
	Q = f2
	R = f3
e:
	if 1073741823 < ah {
		ai = O
		aj = P
		ak = Q
		al = R
		goto p
	}
	f4 = ah + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = f4
	if f4 != 0 {
		ai = O
		aj = P
		ak = Q
		al = R
		goto p
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	ai = O
	aj = P
	ak = Q
	al = R
p:
	if aj == 0 {
		goto q
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < f5 {
		goto q
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = f6
	if f6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
q:
	if ak == 0 {
		goto r
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < f7 {
		goto r
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = f8
	if f8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
r:
	if al == 0 {
		aB = ai
		goto f
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < f9 {
		aB = ai
		goto f
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ga
	if ga != 0 {
		aB = ai
		goto f
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	aB = ai
f:
	m.G0 = e + 16
	return aB
E:
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
	Z = fO
	aa = fP
	ab = fQ
	ac = fR
	ad = fS
	ae = fT
	af = fU
	goto d
b:
	fJ = m.G1
	Fn9503(m, fJ+55643, s, fJ+2801)
	a = m.M
	jp = *(*int32)(unsafe.Add(a, uint32(c)))
	O = 0
	ag = c
	ah = jp
	P = t
	Q = u
	R = v
	goto e
s:
	fI = 0
	s = b9
	t = ca
	u = fI
	v = fI
	goto b
F:
	b9 = 121
	ca = 0
	goto s
G:
	fH = 0
	jo = *(*int32)(unsafe.Add(a, uint32(c)))
	O = fH
	ag = c
	ah = jo
	P = fF
	Q = fG
	R = fH
	goto e
H:
	fC = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fC {
		goto I
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fD
	if fD != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
I:
	fE = m.G1
	Fn9503(m, fE+55643, fz, fE+2801)
	a = m.M
	fF = fA
	fG = fB
	goto G
J:
	fy = 0
	fz = 121
	bi = g
	fA = fy
	fB = fy
	goto H
K:
	fu = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fu {
		goto L
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fv
	if fv != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
L:
	if g != 0 {
		goto J
	}
	fw = m.G1
	Fn9503(m, fw+55643, 121, fw+2801)
	a = m.M
	fx = 0
	fF = fx
	fG = fx
	goto G
M:
	fs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fs {
		goto N
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ft
	if ft != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	if b8 == 0 {
		goto J
	}
	bh = b8
	goto K
O:
	b8 = 0
	goto M
i:
	fo = m.G5
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < fp {
		fr = fo
		goto a1
	}
	fq = m.G5
	*(*int32)(unsafe.Add(a, uint32(fq))) = fp + 1
	fr = fq
a1:
	jn = *(*int32)(unsafe.Add(a, uint32(c)))
	O = fr
	ag = c
	ah = jn
	P = b
	Q = 0
	R = 0
	goto e
a:
	fm = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fm {
		goto i
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fn
	if fn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto i
c:
	fl = 0
	ao = c
	ap = X
	aq = fl
	ar = b
	as = Y
	at = fl
	au = b
	goto m
t:
	X = b7
	Y = 0
	goto c
u:
	fj = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fj {
		Z = aL
		aa = aM
		ab = aN
		ac = aO
		ad = aP
		ae = aQ
		af = aR
		goto d
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fk
	if fk == 0 {
		fN = aK
		fO = aL
		fP = aM
		fQ = aN
		fR = aO
		fS = aP
		fT = aQ
		fU = aR
		goto E
	}
	Z = aL
	aa = aM
	ab = aN
	ac = aO
	ad = aP
	ae = aQ
	af = aR
	goto d
v:
	fi = 0
	aK = b1
	aL = b2
	aM = b3
	aN = fi
	aO = b4
	aP = b5
	aQ = b6
	aR = fi
	goto u
P:
	if cz == 0 {
		goto a2
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	if cA <= 1073741823 {
		goto a3
	}
	aB = c
	goto f
Q:
	cy = m.G1
	Fn9503(m, cy+55643, 115, cy+2801)
	a = m.M
	aB = 0
	goto f
aU:
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto a4
	}
	ge = m.G16
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = m.Env.PyErr_GivenExceptionMatches(m, cf, gf)
	a = m.M
	if gg == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a4:
	cg = Fn9505(m, bs)
	a = m.M
	if cg == 0 {
		goto Q
	}
	w = cg
	goto D
aV:
	gk = m.Env.PyObject_GetAttr(m, w, ch)
	a = m.M
	x = gk
	goto aW
aX:
	cj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cj {
		goto R
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ck
	if ck != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
R:
	gl = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[392])))
	gm = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(gm)+72))
	if cm == 0 {
		goto a5
	}
	gn = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, x, cl)
	a = m.M
	k = gn
a6:
	if k != 0 {
		goto a7
	}
	a5 = 0
	b1 = x
	b2 = a5
	b3 = 115
	b4 = a5
	b5 = a5
	b6 = a5
	goto v
a5:
	gp = m.Env.PyObject_GetAttr(m, x, cl)
	a = m.M
	k = gp
	goto a6
a7:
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
	gq = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[393])))
	gr = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(gr)+64))
	if cq == 0 {
		goto a8
	}
	bt = 115
	gs = m.G1
	gt = m.Env.Py_EnterRecursiveCall(m, gs+11065)
	a = m.M
	if gt == 0 {
		goto a9
	}
	aS = k
	aT = bt
	aU = 0
	goto h
T:
	cu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cu {
		goto U
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cv
	if cv != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	gy = m.G9
	if c == gy {
		goto V
	}
	gz = m.G10
	if c == gz {
		goto V
	}
	gA = m.G5
	if c != gA {
		goto ba
	}
V:
	gB = m.G9
	cz = base.B2i32(c == gB)
	goto P
a8:
	cs = 0
	ct = m.Env.PyObject_Call(m, k, cp, cs)
	a = m.M
	if ct != 0 {
		c = ct
		goto T
	}
	aS = k
	aT = 115
	aU = cs
	goto h
a9:
	bu = 0
	cr = m.T0[cq].(func(*base.Module, int32, int32, int32) int32)(m, k, cp, bu)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cr != 0 {
		c = cr
		goto T
	}
	gu = m.Env.PyErr_Occurred(m)
	a = m.M
	if gu != 0 {
		aS = k
		aT = bt
		aU = bu
		goto h
	}
	gv = m.G1
	gw = m.G19
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	m.Env.PyErr_SetString(m, gx, gv+43629)
	a = m.M
	aS = k
	aT = bt
	aU = bu
	goto h
ba:
	cw = 0
	cx = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if cw <= cx {
		cz = cx
		goto P
	}
	b9 = 116
	ca = cw
	goto s
a2:
	cC = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[389])))
	bw = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[390])))
	gD = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, gC, bw, gD)
	a = m.M
	if aD == 0 {
		goto bb
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cD {
		y = aD
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cD + 1
	y = aD
W:
	gH = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[391])))
	gI = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(gI)+72))
	if cH == 0 {
		goto bc
	}
	gJ = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, y, cG)
	a = m.M
	g = gJ
bd:
	if g == 0 {
		bh = y
		goto K
	}
	cI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cI {
		goto X
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cJ
	if cJ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
X:
	cK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cK {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cK + 1
be:
	cL = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[389])))
	bx = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[394])))
	gM = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, gL, bx, gM)
	a = m.M
	if aE == 0 {
		goto bf
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cM {
		z = aE
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cM + 1
	z = aE
Y:
	gQ = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[395])))
	gR = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(gR)+72))
	if cQ == 0 {
		goto bg
	}
	gS = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, z, cP)
	a = m.M
	am = gS
bh:
	if am == 0 {
		b8 = z
		goto M
	}
	cR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cR {
		goto Z
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cS
	if cS != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = am
	cT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	p = m.Env.PyObject_VectorcallMethod(m, gV, e+4, int32(-2147483645), int32(0))
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cU {
		goto aa
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cV
	if cV != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aa:
	cW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cW {
		goto ab
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cX
	if cX != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ab:
	cY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cY {
		goto ac
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cZ
	if cZ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ac:
	c0 = 121
	if p != 0 {
		goto bi
	}
	b9 = c0
	ca = 0
	goto s
a3:
	cB = cA + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cB
	bv = 0
	O = c
	ag = c
	ah = cB
	P = bv
	Q = bv
	R = bv
	goto e
bb:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto bj
	}
	gE = m.G16
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = m.Env.PyErr_GivenExceptionMatches(m, cE, gF)
	a = m.M
	if gG == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bj:
	cF = Fn9505(m, bw)
	a = m.M
	if cF == 0 {
		goto F
	}
	y = cF
	goto W
bc:
	gK = m.Env.PyObject_GetAttr(m, y, cG)
	a = m.M
	g = gK
	goto bd
bf:
	cN = m.Env.PyErr_Occurred(m)
	a = m.M
	if cN == 0 {
		goto bk
	}
	gN = m.G16
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = m.Env.PyErr_GivenExceptionMatches(m, cN, gO)
	a = m.M
	if gP == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	cO = Fn9505(m, bx)
	a = m.M
	if cO == 0 {
		goto O
	}
	z = cO
	goto Y
bg:
	gT = m.Env.PyObject_GetAttr(m, z, cP)
	a = m.M
	am = gT
	goto bh
bi:
	c1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c1 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = c1 + 1
bl:
	c2 = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	c3 = 0
	an = m.Env.PyObject_VectorcallMethod(m, gX, e+4, int32(-2147483646), c3)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c4 {
		goto w
	}
	by = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = by
	if by != 0 {
		c6 = by
		goto bm
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c5 {
		goto w
	}
	c6 = c5
bm:
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c7
	if c7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	bz = 0
	if an == bz {
		s = c0
		t = c3
		u = bz
		v = bz
		goto b
	}
	bA = 0
	b = Fn9496(m, an, bA, bA)
	a = m.M
	if b == 0 {
		c8 = 0
		b1 = an
		b2 = c
		b3 = 121
		b4 = bA
		b5 = c8
		b6 = c8
		goto v
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c9 {
		goto ad
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = da
	if da != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ad:
	db = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < db {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = db + 1
bn:
	gY = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[399])))
	gZ = m.G5
	if aF != gZ {
		goto bo
	}
	g0 = m.G5
	if b != g0 {
		goto j
	}
	goto a
ae:
	if dg != 0 {
		goto a
	}
	ha = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[400])))
	hb = m.G5
	if aG != hb {
		goto bp
	}
	hc = m.G5
	if b == hc {
		goto a
	}
x:
	dh = 122
	B = m.Env.PyObject_RichCompare(m, b, aG, int32(2))
	a = m.M
	if B == 0 {
		b7 = dh
		goto t
	}
	hh = m.G9
	if B == hh {
		goto af
	}
	hi = m.G10
	if B == hi {
		goto af
	}
	hj = m.G5
	if B != hj {
		goto bq
	}
af:
	hk = m.G9
	bE = base.B2i32(B == hk)
br:
	di = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < di {
		goto ag
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dj
	if dj != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ag:
	dk = 0
	if bE < dk {
		X = dh
		Y = dk
		goto c
	}
	dl = bE
bs:
	if dl != 0 {
		goto a
	}
	hm = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[401])))
	hn = m.G5
	if aH != hn {
		goto bt
	}
	ho = m.G5
	if b == ho {
		goto a
	}
y:
	dm = 122
	C = m.Env.PyObject_RichCompare(m, b, aH, int32(2))
	a = m.M
	if C == 0 {
		b7 = dm
		goto t
	}
	ht = m.G9
	if C == ht {
		goto ah
	}
	hu = m.G10
	if C == hu {
		goto ah
	}
	hv = m.G5
	if C != hv {
		goto bu
	}
ah:
	hw = m.G9
	bG = base.B2i32(C == hw)
bv:
	dn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dn {
		goto ai
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = do
	if do != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ai:
	dp = 0
	if bG < dp {
		X = dm
		Y = dp
		goto c
	}
	dq = bG
bw:
	if dq != 0 {
		goto a
	}
	dr = 0
	bH = 122
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[402])))
	ds = Fn9492(m, b, hz)
	a = m.M
	if ds < dr {
		X = bH
		Y = dr
		goto c
	}
	if ds != 0 {
		goto a
	}
	dt = 0
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[403])))
	du = Fn9492(m, b, hB)
	a = m.M
	if du < dt {
		X = bH
		Y = dt
		goto c
	}
	if du != 0 {
		goto a
	}
	dv = 0
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[404])))
	dw = Fn9492(m, b, hD)
	a = m.M
	if dw < dv {
		X = bH
		Y = dv
		goto c
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dx {
		goto aj
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dy
	if dy != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aj:
	if dw != 0 {
		goto i
	}
	dz = 0
	aI = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[405])))
	hF = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[406])))
	hG = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[389])))
	hH = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[407])))
	d = Fn9494(m, aI+826844, hE, hF, hG, hH)
	a = m.M
	if d != 0 {
		goto bx
	}
	s = 125
	t = b
	u = 0
	v = dz
	goto b
j:
	dc = 122
	A = m.Env.PyObject_RichCompare(m, b, aF, int32(2))
	a = m.M
	if A == 0 {
		b7 = dc
		goto t
	}
	g5 = m.G9
	if A == g5 {
		goto ak
	}
	g6 = m.G10
	if A == g6 {
		goto ak
	}
	g7 = m.G5
	if A != g7 {
		goto by
	}
ak:
	g8 = m.G9
	bC = base.B2i32(A == g8)
bz:
	dd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dd {
		goto al
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = de
	if de != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
al:
	df = 0
	if bC < df {
		X = dc
		Y = df
		goto c
	}
	dg = bC
	goto ae
bo:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g1 = m.G29
	if bB == g1 {
		goto j
	}
	g2 = m.G28
	if bB != g2 {
		goto bA
	}
	if b == aF {
		goto a
	}
	goto j
bA:
	g3 = m.G27
	if bB != g3 {
		goto j
	}
	if b == aF {
		goto a
	}
	g4 = m.Env.PyUnicode_Equal(m, b, aF)
	a = m.M
	dg = base.B2i32(g4 != 0)
	goto ae
by:
	g9 = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	bC = g9
	goto bz
bp:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hd = m.G29
	if bD == hd {
		goto x
	}
	he = m.G28
	if bD != he {
		goto bB
	}
	if b == aG {
		goto a
	}
	goto x
bB:
	hf = m.G27
	if bD != hf {
		goto x
	}
	if b == aG {
		goto a
	}
	hg = m.Env.PyUnicode_Equal(m, b, aG)
	a = m.M
	dl = base.B2i32(hg != 0)
	goto bs
bq:
	hl = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	bE = hl
	goto br
bt:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hp = m.G29
	if bF == hp {
		goto y
	}
	hq = m.G28
	if bF != hq {
		goto bC
	}
	if b == aH {
		goto a
	}
	goto y
bC:
	hr = m.G27
	if bF != hr {
		goto y
	}
	if b == aH {
		goto a
	}
	hs = m.Env.PyUnicode_Equal(m, b, aH)
	a = m.M
	dq = base.B2i32(hs != 0)
	goto bw
bu:
	hx = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	bG = hx
	goto bv
bx:
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[390])))
	E = Fn9491(m, hJ)
	a = m.M
	if E == 0 {
		s = 128
		t = b
		u = d
		v = dz
		goto b
	}
	hK = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[408])))
	hL = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(hL)+72))
	if dB == 0 {
		goto bD
	}
	hM = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, E, dA)
	a = m.M
	S = hM
bE:
	if S != 0 {
		goto bF
	}
	dC = 0
	ao = c
	ap = 128
	aq = dC
	ar = b
	as = d
	at = dC
	au = E
	goto m
bD:
	hN = m.Env.PyObject_GetAttr(m, E, dA)
	a = m.M
	S = hN
	goto bE
bF:
	dD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dD {
		goto am
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dE
	if dE != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
am:
	dF = 0
	hO = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[409])))
	dG = Fn9492(m, S, hP)
	a = m.M
	if dF <= dG {
		goto bG
	}
	be = S
	bf = 128
	bg = dF
z:
	b1 = be
	b2 = c
	b3 = bf
	b4 = b
	b5 = d
	b6 = bg
	goto v
bG:
	dH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dH {
		goto an
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dI
	if dI != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
an:
	if dG == 0 {
		goto bH
	}
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[390])))
	F = Fn9491(m, hR)
	a = m.M
	if F != 0 {
		goto bI
	}
	s = 129
	t = b
	u = d
	v = 0
	goto b
ao:
	s = 130
	t = b
	u = d
	v = l
	goto b
bJ:
	fe = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fe {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fe + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = b0
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = l
	ff = Fn9555(m, d, N, 0)
	a = m.M
	if ff != 0 {
		goto bL
	}
	av = c
	aw = 130
	ax = N
	ay = b
	az = d
	aA = l
	goto o
ap:
	aK = fa
	aL = c
	aM = fb
	aN = fc
	aO = b
	aP = d
	aQ = fd
	aR = 0
	goto u
aq:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if eZ != 0 {
		goto bM
	}
	if 1073741823 < W {
		goto ar
	}
	e0 = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = e0
	if e0 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ar:
	jf = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[410])))
	e1 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < e1 {
		l = bW
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = e1 + 1
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[410])))
	l = jh
g:
	ji = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[411])))
	L = Fn9491(m, jj)
	a = m.M
	if L == 0 {
		goto ao
	}
	jk = *(*int32)(unsafe.Add(a, uint32(L)+4))
	jl = m.G21
	if jk == jl {
		goto bN
	}
	e6 = e + 8
	e7 = -2147483648
	aJ = L
	bZ = 0
bO:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bZ
	b0 = Fn9495(m, aJ, e6, e7)
	a = m.M
	Fn9480(m, bZ)
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e8 {
		goto as
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e9
	if e9 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
as:
	if b0 == 0 {
		goto ao
	}
	N = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if N != 0 {
		goto bJ
	}
	fa = b0
	fb = 130
	fc = 0
	fd = l
	goto ap
bH:
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[394])))
	G = Fn9491(m, h3)
	a = m.M
	if G == 0 {
		goto at
	}
	h4 = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[395])))
	h5 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(h5)+72))
	if dX == 0 {
		goto bP
	}
	h6 = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, G, dW)
	a = m.M
	T = h6
bQ:
	if T != 0 {
		goto bR
	}
	be = G
	bf = 132
	bg = 0
	goto z
bI:
	hS = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[391])))
	hT = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(hT)+72))
	if dK == 0 {
		goto bS
	}
	hU = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, F, dJ)
	a = m.M
	n = hU
bT:
	if n != 0 {
		goto bU
	}
	fz = 129
	bi = F
	fA = b
	fB = d
	goto H
bS:
	hV = m.Env.PyObject_GetAttr(m, F, dJ)
	a = m.M
	n = hV
	goto bT
bU:
	dL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dL {
		goto au
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dM
	if dM != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
au:
	dN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dN {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dN + 1
bV:
	dO = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	dP = 0
	f = m.Env.PyObject_VectorcallMethod(m, hX, e+4, int32(-2147483646), dP)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dQ {
		goto A
	}
	bI = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bI
	if bI != 0 {
		dS = bI
		goto bW
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dR {
		goto A
	}
	dS = dR
bW:
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dT
	if dT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	if f == 0 {
		s = 129
		t = b
		u = d
		v = dP
		goto b
	}
	hY = m.G9
	if f == hY {
		goto av
	}
	hZ = m.G10
	if f == hZ {
		goto av
	}
	h0 = m.G5
	if f != h0 {
		goto bX
	}
av:
	h1 = m.G9
	eZ = base.B2i32(f == h1)
	goto aq
bX:
	dU = 0
	dV = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if dU <= dV {
		eZ = dV
		goto aq
	}
	Z = c
	aa = 129
	ab = dU
	ac = b
	ad = d
	ae = 0
	af = f
	goto d
at:
	s = 132
	t = b
	u = d
	v = 0
	goto b
bP:
	h7 = m.Env.PyObject_GetAttr(m, G, dW)
	a = m.M
	T = h7
	goto bQ
bR:
	dY = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dY {
		goto aw
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dZ
	if dZ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aw:
	d0 = 0
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[413])))
	d1 = Fn9492(m, T, h9)
	a = m.M
	if !(d0 <= d1) {
		av = c
		aw = 132
		ax = T
		ay = b
		az = d
		aA = d0
		goto o
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d2 {
		goto ax
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = d3
	if d3 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ax:
	if d1 == 0 {
		goto ay
	}
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[394])))
	H = Fn9491(m, ib)
	a = m.M
	if H == 0 {
		goto at
	}
	ic = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[414])))
	id = *(*int32)(unsafe.Add(a, uint32(H)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(id)+72))
	if d5 == 0 {
		goto bY
	}
	ie = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, H, d4)
	a = m.M
	o = ie
bZ:
	if o != 0 {
		goto b0
	}
	eX = 132
	eY = H
b1:
	av = c
	aw = eX
	ax = eY
	ay = b
	az = d
	aA = 0
	goto o
az:
	fa = eV
	fb = eW
	fc = D
	fd = 0
	goto ap
aA:
	eV = eU
	eW = 134
	goto az
aB:
	ao = c
	ap = 134
	aq = D
	ar = b
	as = d
	at = a6
	au = eT
	goto m
aC:
	aK = eS
	aL = c
	aM = 134
	aN = D
	aO = b
	aP = d
	aQ = 0
	aR = i
	goto u
k:
	f0 = bc
	cc = c
	f1 = b
	f2 = d
	f3 = bd
	goto a0
ay:
	bV = 0
	jd = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[415])))
	eR = Fn9555(m, d, je, bV)
	a = m.M
	if eR != 0 {
		bc = eR
		bd = bV
		goto k
	}
	s = 136
	t = b
	u = d
	v = bV
	goto b
bY:
	ig = m.Env.PyObject_GetAttr(m, H, d4)
	a = m.M
	o = ig
	goto bZ
b0:
	d6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d6 {
		goto aD
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = d7
	if d7 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aD:
	ih = m.G9
	if o == ih {
		goto aE
	}
	ii = m.G10
	if o == ii {
		goto aE
	}
	ij = m.G5
	if o != ij {
		goto b2
	}
aE:
	ik = m.G9
	ea = base.B2i32(o == ik)
b3:
	eb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eb {
		goto aF
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ec
	if ec != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aF:
	if ea == 0 {
		goto ay
	}
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[394])))
	I = Fn9491(m, im)
	a = m.M
	if I != 0 {
		goto b4
	}
	s = 133
	t = b
	u = d
	v = 0
	goto b
b2:
	d8 = 0
	d9 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if d8 <= d9 {
		ea = d9
		goto b3
	}
	be = o
	bf = 132
	bg = d8
	goto z
b4:
	in = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[414])))
	io = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(io)+72))
	if ee == 0 {
		goto b5
	}
	ip = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, I, ed)
	a = m.M
	D = ip
b6:
	ef = 133
	if D != 0 {
		goto b7
	}
	be = I
	bf = ef
	bg = 0
	goto z
b5:
	iq = m.Env.PyObject_GetAttr(m, I, ed)
	a = m.M
	D = iq
	goto b6
b7:
	eg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eg {
		goto aG
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eh
	if eh != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aG:
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[394])))
	J = Fn9491(m, is)
	a = m.M
	if J == 0 {
		eX = 134
		eY = D
		goto b1
	}
	it = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[416])))
	iu = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(iu)+72))
	if ej == 0 {
		goto b8
	}
	iv = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, J, ei)
	a = m.M
	U = iv
b9:
	if U == 0 {
		eU = J
		goto aA
	}
	ek = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ek {
		goto aH
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = el
	if el != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aH:
	a6 = 0
	h = Fn9496(m, U, a6, a6)
	a = m.M
	if h == a6 {
		eT = U
		goto aB
	}
	em = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < em {
		goto aI
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = en
	if en != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aI:
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ix = m.G27
	if bJ != ix {
		goto ca
	}
	eo = *(*int32)(unsafe.Add(a, uint32(h)))
	if eo <= 1073741823 {
		goto cb
	}
	i = h
B:
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[394])))
	K = Fn9491(m, iL)
	a = m.M
	if K == 0 {
		eT = i
		goto aB
	}
	iM = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[416])))
	iN = *(*int32)(unsafe.Add(a, uint32(K)+4))
	es = *(*int32)(unsafe.Add(a, uint32(iN)+72))
	if es == 0 {
		goto cc
	}
	iO = m.T0[es].(func(*base.Module, int32, int32) int32)(m, K, er)
	a = m.M
	V = iO
cd:
	if V == 0 {
		eS = K
		goto aC
	}
	et = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < et {
		goto aJ
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eu
	if eu != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aJ:
	j = Fn9496(m, V, 1, 0)
	a = m.M
	if j != 0 {
		goto ce
	}
	bQ = V
	bR = 134
	bS = D
	bT = i
aK:
	bk = bQ
	bl = c
	bm = bR
	bn = bS
	bo = b
	bp = d
	bq = bT
	goto aY
b8:
	iw = m.Env.PyObject_GetAttr(m, J, ei)
	a = m.M
	U = iw
	goto b9
aL:
	if 1073741823 < bK {
		i = a8
		goto B
	}
	eq = bK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eq
	if eq != 0 {
		i = a8
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = a8
	goto B
ca:
	iy = m.G28
	if bJ != iy {
		goto cf
	}
	iz = m.G28
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+44))
	iB = m.T0[iA].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	a7 = iB
aM:
	if a7 == 0 {
		eU = h
		goto aA
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(h)))
	bK = iJ
	a8 = a7
	goto aL
cb:
	ep = eo + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ep
	bK = ep
	a8 = h
	goto aL
cf:
	iC = m.G29
	if bJ == iC {
		iD = m.G29
		iE = *(*int32)(unsafe.Add(a, uint32(iD)+44))
		iF = m.T0[iE].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		a7 = iF
		goto aM
	}
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[417])))
	iI = m.Env.PyObject_Format(m, h, iH)
	a = m.M
	a7 = iI
	goto aM
cc:
	iP = m.Env.PyObject_GetAttr(m, K, er)
	a = m.M
	V = iP
	goto cd
cg:
	bU = 0
	eP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eP {
		bc = bb
		bd = bU
		goto k
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eQ
	if eQ != 0 {
		bc = bb
		bd = bU
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	bc = bb
	bd = bU
	goto k
ce:
	ev = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ev {
		goto aN
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ew
	if ew != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aN:
	bL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iQ = m.G27
	if bL != iQ {
		goto ch
	}
	ex = *(*int32)(unsafe.Add(a, uint32(j)))
	if ex <= 1073741823 {
		goto ci
	}
	q = j
C:
	i3 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i4
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	eA = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	i5 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	i6 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(q)+16))
	eC = 25
	eD = 31
	eE = 2
	eF = 7
	bN = Fn9497(m, e+4, 3, i5+i6+1, eB<<(uint(eC)%32)>>(uint(eD)%32)+int32(uint32(eB)>>(uint(eE)%32))&eF|(eA<<(uint(eC)%32)>>(uint(eD)%32)+int32(uint32(eA)>>(uint(eE)%32))&eF))
	a = m.M
	if bN != 0 {
		goto cj
	}
	bQ = q
	bR = 134
	bS = D
	bT = i
	goto aK
aO:
	if 1073741823 < bM {
		q = ba
		goto C
	}
	ez = bM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ez
	if ez != 0 {
		q = ba
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	q = ba
	goto C
ch:
	iR = m.G28
	if bL != iR {
		goto ck
	}
	iS = m.G28
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+44))
	iU = m.T0[iT].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	a9 = iU
aP:
	if a9 == 0 {
		eS = j
		goto aC
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(j)))
	ba = a9
	bM = i2
	goto aO
ci:
	ey = ex + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ey
	ba = j
	bM = ey
	goto aO
ck:
	iV = m.G29
	if bL == iV {
		iW = m.G29
		iX = *(*int32)(unsafe.Add(a, uint32(iW)+44))
		iY = m.T0[iX].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		a9 = iY
		goto aP
	}
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[417])))
	i1 = m.Env.PyObject_Format(m, j, i0)
	a = m.M
	a9 = i1
	goto aP
cj:
	eG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eG {
		goto aQ
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eH
	if eH != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aQ:
	eI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eI {
		goto aR
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eJ
	if eJ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aR:
	r = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if r == 0 {
		eV = bN
		eW = ef
		goto az
	}
	i7 = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[410])))
	eK = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eK {
		eL = bO
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = eK + 1
	i8 = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[410])))
	eL = i9
cl:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = eL
	ja = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[419])))
	eM = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < eM {
		eN = bP
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = eM + 1
	jb = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[419])))
	eN = jc
cm:
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = bN
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = eN
	eO = 0
	bb = Fn9555(m, d, r, eO)
	a = m.M
	if bb != 0 {
		goto cg
	}
	bQ = r
	bR = 133
	bS = eO
	bT = 0
	goto aK
bM:
	if 1073741823 < W {
		l = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = W + 1
	if W == 1073741823 {
		l = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		l = f
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = f
	goto g
bN:
	bX = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(L)+12))
	e2 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < e2 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = e2 + 1
cn:
	e3 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < e3 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = e3 + 1
co:
	e4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < e4 {
		goto aS
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = e5
	if e5 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aS:
	e6 = e + 4
	e7 = 1
	aJ = bX
	bZ = bY
	goto bO
bL:
	fg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fg {
		goto aT
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fh
	if fh != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aT:
	jm = *(*int32)(unsafe.Add(a, uint32(c)))
	O = ff
	ag = c
	ah = jm
	P = b
	Q = d
	R = l
	goto e
aZ:
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fL
	fM = 0
	if fL != 0 {
		Z = bl
		aa = bm
		ab = bn
		ac = bo
		ad = bp
		ae = fM
		af = bq
		goto d
	}
	fN = bk
	fO = bl
	fP = bm
	fQ = bn
	fR = bo
	fS = bp
	fT = fM
	fU = bq
	goto E
}
func Fn10013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	hR = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[420])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[421])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[422])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar + 64037
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ar + 21920
	e1 = m.G12
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = m.Env.PyErr_Format(m, e2, ar+104287, b+80)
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
	Fn9920(m, eQ+64016, 197, eQ+1941)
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
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aL + 64037
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aL + 21920
	hO = m.G12
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = m.Env.PyErr_Format(m, hP, aL+104287, b+112)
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
	r = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[423])))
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
	fd = m.G29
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
	fv = m.G29
	if bY != fv {
		goto aW
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fw = m.G29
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
	Fn9920(m, en+64016, p, en+1941)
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
	e5 = Fn9995(m, l3, bs, b+144, a3, b+176, l2, aq, e4+64037, a3)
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
	e0 = Fn9995(m, l3, bs, b+144, aX, b+176, l2, aq, eZ+64037, aX)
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
	cm = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[424])))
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
	gk = m.G9
	if t == gk {
		goto X
	}
	gl = m.G10
	if t == gl {
		goto X
	}
	gm = m.G5
	if t != gm {
		goto bf
	}
X:
	gn = m.G9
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
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[425])))
	cu = Fn10014(m, c, gq)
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
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[423])))
	c = fu
	goto e
ab:
	if bV == 0 {
		goto d
	}
	fr = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[423])))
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
	fo = Fn10004(m, fn)
	a = m.M
	af = fo
	goto r
aU:
	fk = m.G28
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
	ff = m.G9
	if z == ff {
		goto ac
	}
	fg = m.G10
	if z == fg {
		goto ac
	}
	fh = m.G5
	if z != fh {
		goto br
	}
ac:
	fi = m.G9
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
	fR = m.G28
	if bY != fR {
		goto bt
	}
	bf = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fS = m.G28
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
	fy = m.G28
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
	fD = m.G29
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
	fF = m.G37
	b6 = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, d, j)
	a = m.M
	if fF != b6 {
		v = b6
		goto c
	}
	fG = m.G37
	b7 = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < b7 {
		goto t
	}
	fH = m.G37
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = b8
	if b8 != 0 {
		goto t
	}
	fI = m.G37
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
	fO = m.G12
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = m.Env.PyErr_Format(m, fP, fN+104678, b+48)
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
	f3 = m.G37
	cj = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, d, j)
	a = m.M
	if f3 != cj {
		v = cj
		goto c
	}
	f4 = m.G37
	ck = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < ck {
		goto u
	}
	f5 = m.G37
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(f5))) = cl
	if cl != 0 {
		goto u
	}
	f6 = m.G37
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
	gc = m.G12
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_Format(m, gd, gb+104678, b+64)
	a = m.M
	goto p
bu:
	fZ = m.G29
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
	fX = m.G28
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
	hL = m.G12
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = m.Env.PyErr_Format(m, hM, hK+61493, b+16)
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
	hw = m.G32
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
	hI = Fn10019(m, y, T)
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
	cU = Fn10017(m, Q, c)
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
	gQ = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[425])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[427])))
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
	gz = m.G9
	if h == gz {
		goto av
	}
	gA = m.G10
	if h == gA {
		goto av
	}
	gB = m.G5
	if h != gB {
		goto bG
	}
av:
	gC = m.G9
	cD = base.B2i32(h == gC)
bH:
	if cD != 0 {
		goto aw
	}
	gD = *(*int32)(unsafe.Add(a, uint32(y)+4))
	gE = m.G32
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
	e = Fn10008(m, y, -1, 1)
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
	cx = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[428])))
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
	gv = m.G9
	if u == gv {
		goto ay
	}
	gw = m.G10
	if u == gw {
		goto ay
	}
	gx = m.G5
	if u != gx {
		goto bO
	}
ay:
	gy = m.G9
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
	gJ = Fn10016(m, y)
	a = m.M
	s = gJ
	goto ax
bJ:
	gI = Fn10015(m, y)
	a = m.M
	s = gI
	goto ax
bK:
	gK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gL = m.G32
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
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[429])))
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
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[425])))
	c0 = Fn10014(m, f, gU)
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
	ay = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[430])))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[431])))
	if c6 < 1 {
		goto aD
	}
	gX = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	if gX != 16 {
		goto aD
	}
	c7 = m.G1
	c8 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[431]))) = c8
	ai = *(*int32)(unsafe.Add(a, uint32(c7+959428+c8<<2)+900))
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
	az = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[432])))
	aA = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[433])))
	aB = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[434])))
	aC = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[435])))
	g5 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[436])))
	g = m.Env.X_PyObject_GC_New(m, g5)
	a = m.M
	if g == 0 {
		ak = A
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = A
	g6 = m.G2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g6 + 5568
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
	ha = m.G22
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	m.Env.PyErr_SetString(m, hb, g9+46668)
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
	hd = Fn9934(m, g, hc, b+144)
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
	he = m.G9
	if w == he {
		goto aL
	}
	hf = m.G10
	if w == hf {
		goto aL
	}
	hg = m.G5
	if w != hg {
		goto bW
	}
aL:
	hh = m.G9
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
	Fn9920(m, dp+25981, do, dp+1941)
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
	g2 = m.G12
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_Format(m, g3, g1+61493, b+32)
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
	hi = m.G28
	hj = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[423])))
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
	hp = m.G29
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
	hl = m.G28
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
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[429])))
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
	hA = m.G12
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_Format(m, hB, hz+61493, b)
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
func Fn10913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	gK = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gK
	iU = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[438])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[439])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 9012
	g1 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aM
	}
	dh = O + 5130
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
	dj = O + 21920
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dj
	g2 = m.G12
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_Format(m, g3, O+104287, b)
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
	Fn10711(m, dq+8999, 557, dq+2414)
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
	Fn10711(m, gk+8999, ae, gk+2414)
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
	iP = Fn10874(m)
	a = m.M
	if iP != 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = co
	iQ = m.G1
	iR = m.G22
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = m.Env.PyErr_Format(m, iS, iQ+45284, b+112)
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
	Fn10711(m, fX+8999, bt, fX+2414)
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
	iK = Fn10874(m)
	a = m.M
	if iK != 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aF
	iL = m.G1
	iM = m.G22
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	iO = m.Env.PyErr_Format(m, iN, iL+45284, b+64)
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
	cc = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[442])))
	fa = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < fa {
		bj = cc
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = fa + 1
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[442])))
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
	cd = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[442])))
	fd = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < fd {
		bk = cd
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = fd + 1
	id = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[442])))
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
	ce = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[442])))
	fg = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < fg {
		bl = ce
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = fg + 1
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[442])))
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
	cf = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[442])))
	fj = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < fj {
		bm = cf
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = fj + 1
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[442])))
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
	ix = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[440])))
	cg = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[443])))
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
	iD = m.G21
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
	Y = Fn10701(m, aA, fv, fu)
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
	Fn10711(m, e8+8999, 579, e8+2414)
	a = m.M
	bx = j
	by = 0
	bz = g
	goto U
J:
	g8 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g9 = m.G21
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
	d = Fn10701(m, ak, dx, dy)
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
	ha = m.G31
	if dD == ha {
		goto a5
	}
	hb = m.G32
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
	b0 = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[442])))
	eb = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < eb {
		a9 = b0
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = eb + 1
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[442])))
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
	hy = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[440])))
	b1 = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[444])))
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
	hE = m.G21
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
	c = Fn10701(m, ar, en, em)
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
	g5 = m.G16
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_GivenExceptionMatches(m, dr, g6)
	a = m.M
	if g7 == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	ds = Fn10718(m, bS)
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
	gZ = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[440])))
	bS = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[441])))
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
	gM = Fn10842(m, l3, l1+l2<<2, b+176, bJ, b+160, l2, bF, gL+9012, bJ)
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
	gP = m.G9
	cW = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < cW {
		goto bm
	}
	gQ = m.G9
	*(*int32)(unsafe.Add(a, uint32(gQ))) = cW + 1
bm:
	cX = m.G9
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
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aW + 9012
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aW + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aW + 104833
	gS = m.G12
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, aW+104287, b+128)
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
	gX = m.G9
	c9 = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < c9 {
		goto bw
	}
	gY = m.G9
	*(*int32)(unsafe.Add(a, uint32(gY))) = c9 + 1
bw:
	da = m.G9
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
	dh = O + 5883
	goto aN
aO:
	di = 1
	goto aP
aQ:
	dj = O + 104833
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
	co = hl + 21920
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
	hf = m.G22
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = m.Env.PyErr_Format(m, hg, he+104371, b+80)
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
	dN = 21920
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dM + dN
	hi = m.G22
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = m.Env.PyErr_Format(m, hj, dM+45284, b+96)
	a = m.M
	Z = j
	aa = d
	ab = g
	ac = dL
	ad = bX
	goto f
bI:
	dN = 104833
	goto bJ
bD:
	hn = m.G1
	R = m.T0[a8].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if R == 0 {
		co = hn + 104833
		cp = 1
		cq = 0
		goto D
	}
	ho = m.G1
	ap = m.T0[a8].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if ap == 0 {
		co = ho + 21920
		cp = 2
		cq = R
		goto D
	}
	dZ = 0
	hp = m.T0[a8].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	hq = Fn10872(m, hp, 3)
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
	hA = m.G16
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_GivenExceptionMatches(m, eg, hB)
	a = m.M
	if hC == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bK:
	eh = Fn10718(m, b1)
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
	hF = m.G31
	if et == hF {
		goto bN
	}
	hG = m.G32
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
	h0 = m.G9
	if l == h0 {
		goto aE
	}
	h1 = m.G10
	if l == h1 {
		goto aE
	}
	h2 = m.G5
	if l != h2 {
		goto bT
	}
aE:
	h3 = m.G9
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
	hM = m.G22
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = m.Env.PyErr_Format(m, hN, hL+104371, b+32)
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
	eF = 21920
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eE + eF
	hP = m.G22
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = m.Env.PyErr_Format(m, hQ, eE+45284, b+48)
	a = m.M
	bp = eD
	goto h
b1:
	eF = 104833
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
		aF = hS + 21920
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
		aF = hU + 104833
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
		aF = hV + 21920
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
		aF = hW + 21920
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
		aF = hX + 21920
		aG = 4
		aH = C
		goto b
	}
	hY = m.T0[U].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	hZ = Fn10872(m, hY, 5)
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
	iz = m.G16
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = m.Env.PyErr_GivenExceptionMatches(m, fo, iA)
	a = m.M
	if iB == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b3:
	fp = Fn10718(m, cg)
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
	iF = m.G21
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
	r = Fn10701(m, G, bo, bn)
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
	fL = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[445])))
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
func Fn10941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cg, fx, b, fy, bs, bt, ch, bu, fz, fA, X, aO, fB, fC, fD, aP int32
	var ci, d, bv, cj, fE, fF, fG, fH, aQ, fI, fJ, fK, ck, cl, cm, cn int32
	var co, cp, fL, cq, fM, cr, fN, fO, am, cs, ct, fP, bw, cu, fQ, fR int32
	var fS, fT, cv, cw, fU, fV, cx, bx, cy, cz, cA, cB, e, cC, cD, fW int32
	var fX, cE, f, cF, cG, Y, fY, cH, aR, ar, D, fZ, c, cI, cJ, f0 int32
	var cK, f1, cL, f2, f3, o, aS, cM, f4, by, f5, as, cN, f6, cO, cP int32
	var f7, f8, f9, bz, aT, ga, bA, at, cQ, gb, gc, cR, cS, gd, bB, ge int32
	var au, cT, cU, gf, gg, gh, cV, p, cW, gi, gj, cX, cY, cZ, c0, aU int32
	var gk, c1, gl, bC, aV, aW, aX, c2, j, aY, av, c3, Z, H, K, gm int32
	var gn, c4, gp, bD, c5, bE, c6, c7, bF, bG, c8, c9, gq, gr, gs, da int32
	var db, dc, dd, gt, gu, aZ, gv, de, aw, df, dg, dh, y, di, dj, dk int32
	var gw, bH, gx, ax, dl, dm, gy, gz, gA, dn, n, do, gB, gC, dp, dq int32
	var dr, a0, ds, dt, gD, du, gE, a1, bI, a2, a3, dv, a4, a5, ay, I int32
	var aa, ab, gF, gG, dw, gH, bJ, dx, bK, dy, dz, bL, bM, dA, dB, gI int32
	var gJ, gK, dC, dD, L, dE, dF, dG, z, a6, dH, dI, dJ, gL, gM, ac int32
	var dK, bN, dL, dM, dN, bO, gN, dO, gO, gP, az, gQ, gR, dP, an, dQ int32
	var gS, dR, gT, dS, dT, gU, gV, dU, dV, dW, dX, gW, dY, dZ, d0, gX int32
	var gY, gZ, g0, g1, bP, g2, g3, A, bQ, d1, g4, g5, d2, d3, d4, a7 int32
	var g6, d5, d6, g7, bR, a8, a9, ba, d7, q, aA, bb, d8, B, C, g8 int32
	var g9, d9, ha, bS, ea, bT, eb, ec, bU, bc, bV, ed, hb, hc, hd, ee int32
	var ef, eg, eh, k, ao, ei, ej, aB, he, bW, ad, hf, ek, bX, el, bY int32
	var em, hg, ae, af, ag, en, hh, bZ, hi, aC, eo, ep, hj, hk, hl, b0 int32
	var N, eq, er, es, hm, hn, ho, hp, hq, hr, hs, O, ap, et, eu, ev int32
	var ew, ht, hu, hv, hw, x, ex, ey, ez, eA, hx, hy, hz, hA, hB, hC int32
	var hD, aD, b1, hE, b2, hF, eB, hG, hH, hI, eC, bd, eD, eE, eF, eG int32
	var eH, eI, eJ, eK, hJ, hK, hL, hM, hN, hO, hP, E, aE, hQ, hR, hS int32
	var hT, hU, hV, hW, aF, b3, hX, b4, hY, eL, hZ, h0, h1, eM, be, eN int32
	var eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, l, h2, b5, h3, h4, h5 int32
	var h6, h7, b6, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, eY, b7, eZ int32
	var ij, b8, ik, il, b9, e0, P, Q, R, F, S, e1, e2, aG, aH, aI int32
	var aJ, aK, e3, e4, T, U, V, e5, e6, aL, e7, bf, bg, bh, aq, r int32
	var g, s, h, t, u, v, i, w, bi, e8, e9, fa, fb, fc, fd, bj int32
	var fe, ff, fg, fh, bk, fi, fj, fk, ca, cb, cc, cd, ce, cf, bl, bm int32
	var bn, bo, bp, bq, fl, fm, ah, ai, aj, ak, al, fn, fo, fp, fq, fr int32
	var fs, W, J, G, ft, fu, br, fv, fw, aM, aN int32
	var im int64
	_, _, _, _, _ = fD, fK, g1, hq, hN
	cg = 0
	fx = m.G0
	b = fx - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cg
	fy = m.G1
	im = *(*int64)(unsafe.Add(a, uint32(fy)+uint32(_consts[446])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = im
	if l3 == cg {
		goto K
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bs < 0 {
		goto e
	}
	if bs == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto aH
	default:
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aQ + 42835
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ + 104833
	fI = m.G12
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = m.Env.PyErr_Format(m, fJ, aQ+104287, b+48)
	a = m.M
e:
	co = m.G1
	Fn10711(m, co+42822, 795, co+2414)
	a = m.M
	aM = 0
	aN = b
k:
	m.G0 = aN + 128
	return aM
f:
	ft = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ft {
		goto M
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fu
	if fu != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
M:
	br = *(*int32)(unsafe.Add(a, uint32(G)+100))
	if br == 0 {
		aM = J
		aN = G
		goto k
	}
	fv = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fv {
		aM = J
		aN = G
		goto k
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fw
	if fw != 0 {
		aM = J
		aN = G
		goto k
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	aM = J
	aN = G
	goto k
l:
	if ak == 0 {
		goto q
	}
	fn = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fn {
		goto q
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fo
	if fo != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
q:
	if al == 0 {
		goto r
	}
	fp = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fp {
		goto r
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fq
	if fq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
r:
	if aj == 0 {
		W = ah
		J = ai
		G = b
		goto f
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fr {
		W = ah
		J = ai
		G = b
		goto f
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fs
	if fs != 0 {
		W = ah
		J = ai
		G = b
		goto f
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	W = ah
	J = ai
	G = b
	goto f
N:
	fl = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fl {
		ah = bl
		ai = bm
		aj = bn
		ak = bo
		al = bq
		goto l
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fm
	if fm != 0 {
		ah = bl
		ai = bm
		aj = bn
		ak = bo
		al = bq
		goto l
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	ah = bl
	ai = bm
	aj = bn
	ak = bo
	al = bq
	goto l
O:
	if ce == 0 {
		ah = ca
		ai = cb
		aj = cc
		ak = cd
		al = cf
		goto l
	}
	bl = ca
	bm = cb
	bn = cc
	bo = cd
	bp = ce
	bq = cf
	goto N
a:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bi == 0 {
		goto s
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < e8 {
		goto s
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = e9
	if e9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
s:
	if i == 0 {
		goto t
	}
	fa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fa {
		goto t
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fb
	if fb != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	if g == 0 {
		goto u
	}
	fc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fc {
		goto u
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fd
	if fd != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bj == 0 {
		goto v
	}
	fe = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fe {
		goto v
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = ff
	if ff != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
v:
	if h == 0 {
		goto w
	}
	fg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fg {
		goto w
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fh
	if fh != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bk == 0 {
		goto x
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fi {
		goto x
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fj
	if fj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
x:
	fk = m.G1
	Fn10711(m, fk+42822, u, fk+2414)
	a = m.M
	ca = r
	cb = 0
	cc = s
	cd = t
	ce = v
	cf = w
	goto O
m:
	aq = 0
	r = bf
	g = aq
	s = aq
	h = bg
	t = aq
	u = bh
	v = aq
	i = aq
	w = aq
	goto a
P:
	if cp != 0 {
		goto aJ
	}
	fL = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[447])))
	fM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(fM)+72))
	if cr == 0 {
		goto aK
	}
	fN = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, d, cq)
	a = m.M
	am = fN
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = am
	if am != 0 {
		goto aM
	}
	bf = d
	bg = 0
	bh = 800
	goto m
aN:
	cm = 0
	cn = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if cm <= cn {
		cp = cn
		goto P
	}
	bf = d
	bg = cm
	bh = 798
	goto m
aO:
	if X == 0 {
		goto e
	}
	ck = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ck {
		goto e
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cl
	if cl != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto e
y:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bv
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cj {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cj + 1
aP:
	fE = m.G9
	if d == fE {
		goto Q
	}
	fF = m.G10
	if d == fF {
		goto Q
	}
	fG = m.G5
	if d != fG {
		goto aN
	}
Q:
	fH = m.G9
	cp = base.B2i32(d == fH)
	goto P
K:
	if l2 != 1 {
		goto aI
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	ci = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ci {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ci + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aP
	d = aP
	goto y
L:
	bu = 0
	fz = m.G1
	fA = Fn10842(m, l3, l1+l2<<2, b+120, bu, b+100, l2, bs, fz+42835, bu)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if fA < bu {
		goto aO
	}
	if l2 != 0 {
		d = X
		goto y
	}
	if X != 0 {
		d = X
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aO + 42835
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aO + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aO + 104833
	fB = m.G12
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.Env.PyErr_Format(m, fC, aO+104287, b+80)
	a = m.M
	goto e
aH:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	ch = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ch {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = ch + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bt
	goto L
aJ:
	fS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(fS)+87)))
	if fT&16 == 0 {
		e = d
		goto R
	}
	cv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cv {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cv + 1
aS:
	cw = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	cx = 0
	bx = m.Env.PyObject_VectorcallMethod(m, fV, b+120, int32(-2147483646), cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bx
	cy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cy {
		goto S
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cz
	if cz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	if bx != 0 {
		goto aT
	}
	bf = d
	bg = cx
	bh = 803
	goto m
aK:
	fO = m.Env.PyObject_GetAttr(m, d, cq)
	a = m.M
	am = fO
	goto aL
aM:
	cs = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cs {
		goto T
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ct
	if ct != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	fP = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[450])))
	cu = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cu {
		W = d
		J = bw
		G = b
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cu + 1
	fQ = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[450])))
	W = d
	J = fR
	G = b
	goto f
R:
	cC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cC {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cC + 1
aU:
	cD = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[447])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	cE = 0
	f = m.Env.PyObject_VectorcallMethod(m, fX, b+120, int32(-2147483646), cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	cF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cF {
		goto U
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cG
	if cG != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	if f != 0 {
		goto aV
	}
	bf = e
	bg = cE
	bh = 804
	goto m
aT:
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cA {
		goto V
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cB
	if cB != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
V:
	e = bx
	goto R
aV:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	fY = m.Env.PyObject_Size(m, f)
	a = m.M
	switch fY + 1 {
	case 0:
		r = e
		g = Y
		s = Y
		h = Y
		t = Y
		u = 805
		v = f
		i = Y
		w = Y
		goto a
	default:
	case 2:
		goto aW
	}
	aR = 0
	ar = Fn10866(m, f, aR, aR)
	a = m.M
	if ar == aR {
		e6 = aR
		goto W
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ar
	fZ = m.G36
	c = Fn10701(m, fZ, b+124, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	cI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cI {
		goto X
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cJ
	if cJ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
X:
	if c == 0 {
		e6 = D
		goto W
	}
	f0 = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[452])))
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(f1)+72))
	if cL == 0 {
		goto aX
	}
	f2 = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, c, cK)
	a = m.M
	o = f2
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	if o != 0 {
		goto aZ
	}
	aS = 0
	r = e
	g = aS
	s = aS
	h = D
	t = c
	u = 808
	v = f
	i = aS
	w = aS
	goto a
Y:
	e7 = 0
	bl = e
	bm = e
	bn = e7
	bo = 0
	bp = f
	bq = e7
	goto N
aW:
	cH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cH {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cH + 1
	goto Y
W:
	aL = 0
	r = e
	g = aL
	s = aL
	h = e6
	t = aL
	u = 807
	v = f
	i = aL
	w = aL
	goto a
aX:
	f3 = m.Env.PyObject_GetAttr(m, c, cK)
	a = m.M
	o = f3
	goto aY
aZ:
	cM = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[440])))
	by = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[453])))
	f5 = *(*int32)(unsafe.Add(a, uint32(by)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, f4, by, f5)
	a = m.M
	if as == 0 {
		goto a0
	}
	cN = *(*int32)(unsafe.Add(a, uint32(as)))
	if cN < 1073741824 {
		goto a1
	}
	f6 = m.G5
	if as == f6 {
		goto z
	}
i:
	dY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+56))
	if dZ == 0 {
		goto a2
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	if d0 != 0 {
		goto a3
	}
a2:
	gX = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = gX
	gY = m.G1
	gZ = m.G12
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_Format(m, g0, gY+61493, b)
	a = m.M
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bP
	T = bP
	U = bP
	V = 815
d:
	e5 = 0
	r = e
	g = T
	s = e5
	h = U
	t = c
	u = V
	v = f
	i = e5
	w = o
	goto a
Z:
	T = 0
	U = D
	V = 814
	goto d
aa:
	aK = 0
	if aJ == aK {
		r = e
		g = aG
		s = aK
		h = aH
		t = c
		u = aI
		v = f
		i = j
		w = o
		goto a
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e3 {
		r = e
		g = aG
		s = aK
		h = aH
		t = c
		u = aI
		v = f
		i = j
		w = o
		goto a
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e4
	if e4 != 0 {
		r = e
		g = aG
		s = aK
		h = aH
		t = c
		u = aI
		v = f
		i = j
		w = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	r = e
	g = aG
	s = aK
	h = aH
	t = c
	u = aI
	v = f
	i = j
	w = o
	goto a
c:
	e1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e1 {
		goto ab
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e2
	if e2 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ab:
	aG = P
	aH = S
	aI = Q
	aJ = R
	goto aa
A:
	e0 = 0
	P = e0
	Q = 814
	R = b9
	F = y
	S = e0
	goto c
ac:
	P = ac
	Q = a6
	R = L
	F = y
	S = bO
	goto c
z:
	cR = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cR
	if cR != 0 {
		goto a4
	}
	T = 0
	U = D
	V = 813
	goto d
ad:
	if 1073741823 < bA {
		goto ae
	}
	cQ = bA + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cQ
	if cQ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	gb = m.G5
	if at == gb {
		goto z
	}
	goto i
a0:
	cP = m.Env.PyErr_Occurred(m)
	a = m.M
	if cP == 0 {
		goto af
	}
	f7 = m.G16
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = m.Env.PyErr_GivenExceptionMatches(m, cP, f8)
	a = m.M
	if f9 != 0 {
		goto a5
	}
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bz
	T = bz
	U = bz
	V = 812
	goto d
a1:
	cO = cN + 1
	*(*int32)(unsafe.Add(a, uint32(as))) = cO
	bA = cO
	at = as
	goto ad
af:
	aT = Fn10718(m, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aT
	if aT != 0 {
		goto a6
	}
	T = 0
	U = D
	V = 812
	goto d
a5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
a6:
	ga = *(*int32)(unsafe.Add(a, uint32(aT)))
	bA = ga
	at = aT
	goto ad
ae:
	gc = m.G5
	if at != gc {
		goto i
	}
	goto z
a4:
	cS = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[440])))
	bB = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[454])))
	ge = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, gd, bB, ge)
	a = m.M
	if au == 0 {
		goto a7
	}
	cT = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cT {
		p = au
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cT + 1
	p = au
ag:
	cW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gi = m.G32
	if cW == gi {
		goto a8
	}
	gj = m.G31
	if cW != gj {
		goto a9
	}
a8:
	cX = *(*int32)(unsafe.Add(a, uint32(p)))
	if cX <= 1073741823 {
		goto ba
	}
	j = p
	aY = 0
	av = 0
B:
	c3 = 0
	Z = aY
	H = c3
	K = c3
bb:
	if av != 0 {
		goto bc
	}
	gm = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gn = m.G32
	c4 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if gm != gn {
		goto bd
	}
	if c4 <= Z {
		goto n
	}
	gp = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(gp+Z<<2)))
	c5 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if c5 < 1073741824 {
		c7 = c5
		bF = bD
		goto ah
	}
	bG = bD
ai:
	dh = Z + 1
	y = bG
be:
	if K == 0 {
		goto C
	}
	di = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < di {
		goto C
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dj
	if dj != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
C:
	dk = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[440])))
	bH = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[454])))
	gx = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, gw, bH, gx)
	a = m.M
	if ax == 0 {
		goto bf
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dl {
		n = ax
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dl + 1
	n = ax
aj:
	do = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gB = m.G32
	if do == gB {
		goto bg
	}
	gC = m.G31
	if do != gC {
		goto bh
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
	dp = *(*int32)(unsafe.Add(a, uint32(n)))
	if dp <= 1073741823 {
		goto bi
	}
	a4 = n
	a5 = 0
	ay = 0
D:
	I = a4
	aa = H
	ab = a5
bj:
	if ay != 0 {
		goto bk
	}
	gF = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gG = m.G32
	dw = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if gF != gG {
		goto bl
	}
	if dw <= ab {
		goto o
	}
	gH = *(*int32)(unsafe.Add(a, uint32(I)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(gH+ab<<2)))
	dx = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if dx < 1073741824 {
		dz = dx
		bL = bJ
		goto ak
	}
	bM = bJ
al:
	L = bM
	dE = ab + 1
bm:
	if aa == 0 {
		goto E
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dF {
		goto E
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dG
	if dG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
E:
	z = Fn10873(m, y, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	a6 = 813
	if z != 0 {
		goto bn
	}
	dH = 0
	P = dH
	Q = a6
	R = L
	F = y
	S = dH
	goto c
a7:
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU == 0 {
		goto bo
	}
	gf = m.G16
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_GivenExceptionMatches(m, cU, gg)
	a = m.M
	if gh == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	cV = Fn10718(m, bB)
	a = m.M
	if cV == 0 {
		goto Z
	}
	p = cV
	goto ag
am:
	if 1073741823 < bC {
		j = aV
		aY = aW
		av = aX
		goto B
	}
	c2 = bC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c2
	if c2 != 0 {
		j = aV
		aY = aW
		av = aX
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = aV
	aY = aW
	av = aX
	goto B
a9:
	c0 = 814
	aU = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if aU == 0 {
		T = p
		U = D
		V = c0
		goto d
	}
	gk = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(gk)+112))
	if c1 != 0 {
		goto bp
	}
	r = e
	g = p
	s = 0
	h = D
	t = c
	u = c0
	v = f
	i = aU
	w = o
	goto a
ba:
	cY = cX + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = cY
	cZ = 0
	bC = cY
	aV = p
	aW = cZ
	aX = cZ
	goto am
bp:
	gl = *(*int32)(unsafe.Add(a, uint32(p)))
	bC = gl
	aV = aU
	aW = -1
	aX = c1
	goto am
bq:
	df = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < df {
		goto i
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dg
	if dg != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	goto i
br:
	de = 814
	aw = 0
	if K == aw {
		aG = aw
		aH = aw
		aI = de
		aJ = H
		goto aa
	}
	P = aw
	Q = de
	R = H
	F = K
	S = aw
	goto c
n:
	da = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < da {
		goto an
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = db
	if db != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
an:
	Fn10673(m, K)
	a = m.M
	Fn10673(m, H)
	a = m.M
	dc = 0
	dd = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[440])))
	gu = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[453])))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gv = m.Env.PyDict_SetItem(m, gt, gu, aZ)
	a = m.M
	if dc <= gv {
		goto bq
	}
	T = dc
	U = 0
	V = 813
	goto d
bc:
	c8 = m.T0[av].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if c8 != 0 {
		dh = Z
		y = c8
		goto be
	}
	c9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c9 == 0 {
		goto n
	}
	gq = m.G23
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = Fn10733(m, c9, gr)
	a = m.M
	if gs == 0 {
		goto br
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
ah:
	*(*int32)(unsafe.Add(a, uint32(bF))) = c7 + 1
	bG = bF
	goto ai
bd:
	if c4 <= Z {
		goto n
	}
	bE = *(*int32)(unsafe.Add(a, uint32(j+16+Z<<2)))
	c6 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < c6 {
		bG = bE
		goto ai
	}
	c7 = c6
	bF = bE
	goto ah
bf:
	dm = m.Env.PyErr_Occurred(m)
	a = m.M
	if dm == 0 {
		goto bs
	}
	gy = m.G16
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = m.Env.PyErr_GivenExceptionMatches(m, dm, gz)
	a = m.M
	if gA == 0 {
		b9 = H
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	dn = Fn10718(m, bH)
	a = m.M
	if dn == 0 {
		b9 = H
		goto A
	}
	n = dn
	goto aj
ao:
	if 1073741823 < bI {
		a4 = a1
		a5 = a2
		ay = a3
		goto D
	}
	dv = bI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dv
	if dv != 0 {
		a4 = a1
		a5 = a2
		ay = a3
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	a4 = a1
	a5 = a2
	ay = a3
	goto D
bh:
	a0 = m.Env.PyObject_GetIter(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a0
	ds = 814
	dt = 0
	if a0 != 0 {
		goto bt
	}
	P = n
	Q = ds
	R = H
	F = y
	S = dt
	goto c
bi:
	dq = dp + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = dq
	dr = 0
	a1 = n
	bI = dq
	a2 = dr
	a3 = dr
	goto ao
bt:
	gD = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	du = *(*int32)(unsafe.Add(a, uint32(gD)+112))
	if du == 0 {
		P = n
		Q = ds
		R = H
		F = y
		S = dt
		goto c
	}
	gE = *(*int32)(unsafe.Add(a, uint32(n)))
	a1 = a0
	bI = gE
	a2 = -1
	a3 = du
	goto ao
o:
	dC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dC {
		goto ap
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dD
	if dD != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	Z = dh
	H = aa
	K = y
	goto bb
bk:
	dA = m.T0[ay].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	if dA != 0 {
		L = dA
		dE = ab
		goto bm
	}
	dB = m.Env.PyErr_Occurred(m)
	a = m.M
	if dB == 0 {
		goto o
	}
	gI = m.G23
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = Fn10733(m, dB, gJ)
	a = m.M
	if gK == 0 {
		b9 = aa
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
ak:
	*(*int32)(unsafe.Add(a, uint32(bL))) = dz + 1
	bM = bL
	goto al
bl:
	if dw <= ab {
		goto o
	}
	bK = *(*int32)(unsafe.Add(a, uint32(I+ab<<2+16)))
	dy = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < dy {
		bM = bK
		goto al
	}
	dz = dy
	bL = bK
	goto ak
bn:
	dI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dI {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = dI + 1
bu:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dJ
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = z
	ac = m.Env.PyObject_VectorcallMethod(m, gM, b+120, int32(-2147483647), dJ)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dK {
		goto F
	}
	bN = dK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bN
	if bN != 0 {
		dM = bN
		goto bv
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dL {
		goto F
	}
	dM = dL
bv:
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dN
	if dN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
F:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bO
	if ac == 0 {
		P = 0
		Q = a6
		R = L
		F = y
		S = bO
		goto c
	}
	gN = m.G35
	dO = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < dO {
		goto bw
	}
	gO = m.G35
	*(*int32)(unsafe.Add(a, uint32(gO))) = dO + 1
bw:
	gP = m.G35
	az = Fn10873(m, y, L)
	a = m.M
	if az == 0 {
		P = ac
		Q = a6
		R = L
		F = y
		S = gP
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = az
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[455])))
	dP = m.G35
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dP
	an = m.Env.PyObject_VectorcallMethod(m, gR, b+120, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < dQ {
		goto aq
	}
	gS = m.G35
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(gS))) = dR
	if dR != 0 {
		goto aq
	}
	gT = m.G35
	m.Env.X_Py_Dealloc(m, gT)
	a = m.M
aq:
	dS = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dS {
		goto ar
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dT
	if dT != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ar:
	if an == 0 {
		goto ac
	}
	gU = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gV = m.Env.PyDict_SetItem(m, gU, ac, an)
	a = m.M
	if gV != 0 {
		goto ac
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dU {
		goto as
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dV
	if dV != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
as:
	dW = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dW {
		goto at
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dX
	if dX != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	gW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	I = gW
	aa = L
	ab = dE
	goto bj
a3:
	g2 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[456])))
	A = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, f, g3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	bQ = 815
	if A == 0 {
		goto au
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	g4 = m.G32
	if d1 == g4 {
		goto bx
	}
	g5 = m.G31
	if d1 != g5 {
		goto by
	}
bx:
	d2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if d2 <= 1073741823 {
		goto bz
	}
	q = A
	aA = 0
	bb = 0
G:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d8
	B = d8
	C = bb
j:
	if aA != 0 {
		goto bA
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	g9 = m.G32
	d9 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if g8 != g9 {
		goto bB
	}
	if d9 <= C {
		goto p
	}
	ha = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(ha+C<<2)))
	ea = *(*int32)(unsafe.Add(a, uint32(bS)))
	if ea < 1073741824 {
		ec = ea
		bU = bS
		goto av
	}
	bc = bS
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bc
	k = bc
	ao = C + 1
bC:
	if B == 0 {
		goto H
	}
	ei = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ei {
		goto H
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ej
	if ej != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
H:
	aB = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	he = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	bW = he
bD:
	ad = *(*int32)(unsafe.Add(a, uint32(bW)))
	if ad == 0 {
		goto bE
	}
	hf = m.G5
	if ad != hf {
		goto bF
	}
bE:
	ek = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	if ek != 0 {
		bW = ek
		goto bD
	}
	bX = 0
	ae = bX
	af = bX
	ag = bX
bG:
	en = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[440])))
	bZ = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[453])))
	hi = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, hh, bZ, hi)
	a = m.M
	if aC == 0 {
		goto bH
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eo {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = eo + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aC
	N = aC
bJ:
	eq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	er = *(*int32)(unsafe.Add(a, uint32(eq)+56))
	if er == 0 {
		goto bK
	}
	es = *(*int32)(unsafe.Add(a, uint32(er)+4))
	if es != 0 {
		goto bL
	}
bK:
	hm = *(*int32)(unsafe.Add(a, uint32(eq)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hm
	hn = m.G1
	ho = m.G12
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_Format(m, hp, hn+61493, b+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
bM:
	l = 817
b:
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn10673(m, h2)
	a = m.M
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b5
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn10673(m, h3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b5
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn10673(m, h4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b5
	h5 = m.G34
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = Fn10861(m, aB, h6)
	a = m.M
	if h7 != 0 {
		goto bN
	}
	b7 = l
ax:
	Fn10862(m, aB, af, ae, ag)
	a = m.M
	eZ = 0
	r = e
	g = eZ
	s = k
	h = eZ
	t = c
	u = b7
	v = f
	i = q
	w = o
	goto a
au:
	T = 0
	U = D
	V = bQ
	goto d
ay:
	if 1073741823 < bR {
		q = a8
		aA = a9
		bb = ba
		goto G
	}
	d7 = bR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d7
	if d7 != 0 {
		q = a8
		aA = a9
		bb = ba
		goto G
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	q = a8
	aA = a9
	bb = ba
	goto G
by:
	a7 = m.Env.PyObject_GetIter(m, A)
	a = m.M
	if a7 == 0 {
		goto au
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(g6)+112))
	if d5 != 0 {
		goto bO
	}
	d6 = 0
	r = e
	g = d6
	s = d6
	h = D
	t = c
	u = bQ
	v = f
	i = a7
	w = o
	goto a
bz:
	d3 = d2 + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = d3
	d4 = 0
	bR = d3
	a8 = A
	a9 = d4
	ba = d4
	goto ay
bO:
	g7 = *(*int32)(unsafe.Add(a, uint32(A)))
	bR = g7
	a8 = a7
	a9 = d5
	ba = -1
	goto ay
p:
	ef = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ef {
		goto az
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eg
	if eg != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
az:
	eh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eh {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eh + 1
bP:
	ca = e
	cb = c
	cc = B
	cd = c
	ce = f
	cf = o
	goto O
bA:
	bV = m.T0[aA].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bV
	if bV != 0 {
		k = bV
		ao = C
		goto bC
	}
	ed = m.Env.PyErr_Occurred(m)
	a = m.M
	if ed == 0 {
		goto p
	}
	hb = m.G23
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = Fn10733(m, ed, hc)
	a = m.M
	if hd != 0 {
		goto bQ
	}
	ee = 0
	r = e
	g = ee
	s = B
	h = ee
	t = c
	u = bQ
	v = f
	i = q
	w = o
	goto a
av:
	*(*int32)(unsafe.Add(a, uint32(bU))) = ec + 1
	bc = bU
	goto aw
bB:
	if d9 <= C {
		goto p
	}
	bT = *(*int32)(unsafe.Add(a, uint32(q+16+C<<2)))
	eb = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < eb {
		bc = bT
		goto aw
	}
	ec = eb
	bU = bT
	goto av
bQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
bF:
	el = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < el {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = el + 1
bR:
	bY = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	em = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < em {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = em + 1
bS:
	hg = m.Env.PyException_GetTraceback(m, ad)
	a = m.M
	ae = ad
	af = bY
	ag = hg
	goto bG
bH:
	ep = m.Env.PyErr_Occurred(m)
	a = m.M
	if ep == 0 {
		goto aA
	}
	hj = m.G16
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = m.Env.PyErr_GivenExceptionMatches(m, ep, hk)
	a = m.M
	if hl != 0 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	goto bM
aA:
	b0 = Fn10718(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b0
	if b0 == 0 {
		l = 817
		goto b
	}
	N = b0
	goto bJ
bT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aA
bL:
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[457])))
	O = m.T0[es].(func(*base.Module, int32, int32) int32)(m, k, hs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	ap = 817
	if O == 0 {
		l = ap
		goto b
	}
	et = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(et)+52))
	ev = *(*int32)(unsafe.Add(a, uint32(et)+56))
	if ev == 0 {
		goto aB
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	if ew == 0 {
		goto aB
	}
	ht = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, N, O)
	a = m.M
	x = ht
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	if x == 0 {
		l = ap
		goto b
	}
	ex = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ex {
		goto aD
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ey
	if ey != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	ez = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ez {
		goto aE
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eA
	if eA != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	hx = m.G5
	if x != hx {
		goto bU
	}
	hy = m.G1
	hz = m.G12
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	m.Env.PyErr_SetString(m, hA, hy+57004)
	a = m.M
	l = ap
	goto b
aB:
	if eu == 0 {
		goto bV
	}
	hu = *(*int32)(unsafe.Add(a, uint32(eu)+12))
	if hu != 0 {
		hv = Fn10942(m, N, O)
		a = m.M
		x = hv
		goto aC
	}
bV:
	hw = Fn10943(m, N, O)
	a = m.M
	x = hw
	goto aC
bU:
	hB = *(*int32)(unsafe.Add(a, uint32(x)+4))
	hC = m.G35
	if hB != hC {
		goto bW
	}
	hD = m.Env.PyBytes_AsStringAndSize(m, x, b+120, b+116)
	a = m.M
	if hD == -1 {
		l = ap
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aD == 0 {
		goto g
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aD^2147483647 <= b1 {
		goto bX
	}
	hE = *(*int32)(unsafe.Add(a, uint32(b)+120))
	b2 = m.Env.PyByteArray_Resize(m, c, b1+aD)
	a = m.M
	if b2 == 0 {
		goto bY
	}
	if b2 != 1 {
		eB = b2
		goto bZ
	}
bX:
	hF = Fn10944(m, c, x)
	a = m.M
	eB = hF
bZ:
	if eB == -1 {
		l = ap
		goto b
	}
g:
	eF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eF {
		goto aF
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eG
	if eG != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aF:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+56))
	if eJ == eH {
		goto b0
	}
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	if eK != 0 {
		goto b1
	}
b0:
	hJ = *(*int32)(unsafe.Add(a, uint32(eI)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hJ
	hK = m.G1
	hL = m.G12
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = m.Env.PyErr_Format(m, hM, hK+61493, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	l = 818
	goto b
bW:
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[452])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	eC = 0
	bd = m.Env.PyObject_VectorcallMethod(m, hI, b+120, int32(-2147483646), eC)
	a = m.M
	if bd == eC {
		l = ap
		goto b
	}
	eD = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eD {
		goto g
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = eE
	if eE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	goto g
bY:
	if aD == 0 {
		goto g
	}
	hG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	base.MemoryCopy(m, hG+b1, hE, aD)
	goto g
b1:
	hO = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[458])))
	E = m.T0[eK].(func(*base.Module, int32, int32) int32)(m, k, hP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	aE = 818
	if E == 0 {
		l = aE
		goto b
	}
	hQ = m.G5
	if E == hQ {
		hR = m.G1
		hS = m.G12
		hT = *(*int32)(unsafe.Add(a, uint32(hS)))
		m.Env.PyErr_SetString(m, hT, hR+57004)
		a = m.M
		l = aE
		goto b
	}
	hU = *(*int32)(unsafe.Add(a, uint32(E)+4))
	hV = m.G35
	if hU != hV {
		goto b2
	}
	hW = m.Env.PyBytes_AsStringAndSize(m, E, b+120, b+116)
	a = m.M
	if hW == -1 {
		l = aE
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aF == 0 {
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aF^2147483647 <= b3 {
		goto b3
	}
	hX = *(*int32)(unsafe.Add(a, uint32(b)+120))
	b4 = m.Env.PyByteArray_Resize(m, c, b3+aF)
	a = m.M
	if b4 == 0 {
		goto b4
	}
	if b4 != 1 {
		eL = b4
		goto b5
	}
b3:
	hY = Fn10944(m, c, E)
	a = m.M
	eL = hY
b5:
	if eL == -1 {
		l = aE
		goto b
	}
h:
	eP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eP {
		goto aG
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eQ
	if eQ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aG:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eR
	if af == eR {
		goto I
	}
	eS = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eS {
		goto I
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eT
	if eT != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
I:
	if ae == 0 {
		goto J
	}
	eU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eU {
		goto J
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eV
	if eV != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
J:
	if ag == 0 {
		B = k
		C = ao
		goto j
	}
	eW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eW {
		B = k
		C = ao
		goto j
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eX
	if eX != 0 {
		B = k
		C = ao
		goto j
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	B = k
	C = ao
	goto j
b2:
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[452])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	eM = 0
	be = m.Env.PyObject_VectorcallMethod(m, h1, b+120, int32(-2147483646), eM)
	a = m.M
	if be == eM {
		l = aE
		goto b
	}
	eN = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < eN {
		goto h
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = eO
	if eO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	goto h
b4:
	if aF == 0 {
		goto h
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	base.MemoryCopy(m, hZ+b3, hX, aF)
	goto h
b6:
	ij = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn10673(m, ij)
	a = m.M
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b8
	ik = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn10673(m, ik)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b8
	il = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn10673(m, il)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b8
	Fn10862(m, aB, af, ae, ag)
	a = m.M
	B = k
	C = ao
	goto j
bN:
	b6 = m.G1
	Fn10711(m, b6+42822, l, b6+2414)
	a = m.M
	Fn10853(m, aB, b+104, b+108, b+112)
	a = m.M
	h8 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[451])))
	h9 = Fn10945(m, c, h8)
	a = m.M
	if h9 == -1 {
		b7 = 820
		goto ax
	}
	ia = m.G5
	if k != ia {
		goto b7
	}
	ib = m.G1
	ic = m.G12
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	m.Env.PyErr_SetString(m, id, ib+57004)
	a = m.M
b8:
	b7 = 821
	goto ax
b7:
	ie = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ig = m.G35
	if ie != ig {
		goto b9
	}
	ih = Fn10945(m, c, k)
	a = m.M
	eY = ih
ca:
	if eY != -1 {
		goto b6
	}
	goto b8
b9:
	ii = Fn10944(m, c, k)
	a = m.M
	eY = ii
	goto ca
}
