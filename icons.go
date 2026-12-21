package main

import "github.com/egoist/mygo/ui"

// 卡片动作的线性图标（16×16，描边风格），只算形状——Icon 会把它们
// 染成文字色。
var (
	iconCopy = ui.MustParseSVG([]byte(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none"
		     stroke="#000" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round">
		  <rect x="5.5" y="5.5" width="8" height="8" rx="1.6"/>
		  <path d="M10.5 3.5v-0.4A1.6 1.6 0 0 0 8.9 1.5H3.1A1.6 1.6 0 0 0 1.5 3.1v5.8A1.6 1.6 0 0 0 3.1 10.5h0.4"/>
		</svg>`))

	iconTrash = ui.MustParseSVG([]byte(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none"
		     stroke="#000" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round">
		  <path d="M2.5 4.5h11"/>
		  <path d="M6 4.5V3a1 1 0 0 1 1-1h2a1 1 0 0 1 1 1v1.5"/>
		  <path d="M4 4.5l0.6 8.2A1.5 1.5 0 0 0 6.1 14h3.8a1.5 1.5 0 0 0 1.5-1.3L12 4.5"/>
		  <path d="M6.7 7v4M9.3 7v4"/>
		</svg>`))
)
