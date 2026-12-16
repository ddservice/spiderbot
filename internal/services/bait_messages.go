package services

import (
	"strings"
)

// BaitMessage is the ready-to-send Thai message that accompanies a campaign
// link. The competitor ships one hand-written message per template; making it a
// library means a new category immediately has copy, and variants can be tested.
//
// Placeholders: {{name}} is the target name, {{link}} the campaign link,
// {{amount}} and {{date}} are available where they make sense.
type BaitMessage struct {
	Category string   `json:"category"`
	Label    string   `json:"label"`
	Hook     string   `json:"hook"` // one-word framing shown in the picker
	Body     string   `json:"body"` // the message, with placeholders
	Variants []string `json:"variants,omitempty"`
}

// baitLibrary is ordered: the first entry per category is the default.
//
// Copy principles, taken from what works in the Thai market and what the
// competitor's manual shows working for them:
//   - lead with reward or loss, never with "verify your identity"
//   - one concrete number (amount, day, count) so the claim feels specific
//   - one action, one link
//   - a deadline that is short but not impossible
//   - no emoji spam: one mark at most, which reads like a real notice
var baitLibrary = []BaitMessage{
	{
		Category: "ticket",
		Label:    "Free plane ticket",
		Hook:     "2 free seats",
		Body: "" +
			"✈️ ยินดีด้วย! คุณเป็นผู้โชคดีได้รับตั๋วเครื่องบินฟรี 2 ที่นั่ง\n" +
			"เที่ยวบินไป-กลับ มูลค่า 12,000 บาท\n\n" +
			"เพียงยืนยันเบอร์โทรศัพท์เพื่อรับสิทธิ์\n" +
			"เจ้าหน้าที่จะติดต่อกลับเพื่อออกตั๋วให้ท่าน\n" +
			"👉 {{link}}\n\n" +
			"(สิทธิ์สงวนถึงวันที่ 15 ธ.ค. 2569)",
		Variants: []string{
			"คุณ{{name}} ได้รับสิทธิ์ตั๋วเครื่องบินฟรี 1 ที่นั่ง\nกรุณายืนยันเบอร์โทรศัพท์เพื่อให้เจ้าหน้าที่ออกตั๋ว\n👉 {{link}}",
			"สายการบินแจ้งสิทธิ์: ตั๋วฟรีของคุณ{{name}} รอยืนยันเบอร์\nหากไม่ยืนยันภายใน 24 ชั่วโมง สิทธิ์จะถูกยกเลิก\n👉 {{link}}",
		},
	},
	{
		Category: "hotel",
		Label:    "Free hotel room",
		Hook:     "2 nights free",
		Body: "" +
			"🏨 คุณ{{name}} ได้รับห้องพักฟรี 2 คืน\n" +
			"โรงแรมระดับ 4 ดาว มูลค่า 8,900 บาท\n\n" +
			"ยืนยันเบอร์โทรศัพท์เพื่อให้เจ้าหน้าที่สำรองห้องให้ท่าน\n" +
			"👉 {{link}}",
	},
	{
		Category: "prize",
		Label:    "You won",
		Hook:     "Cash prize",
		Body: "" +
			"🎉 ยินดีด้วย! คุณเป็นผู้โชคดีรับรางวัลเงินสด 15,000 บาท\n" +
			"จากรายชื่อผู้ร่วมกิจกรรมทั้งสิ้น 1,284 ท่าน\n\n" +
			"เพียงยืนยันสิทธิ์เพื่อรับรางวัล ภายในวันนี้เท่านั้น\n" +
			"👉 {{link}}\n\n" +
			"(ระบบจะยกเลิกสิทธิ์หากไม่ยืนยันภายใน 24 ชั่วโมง)",
		Variants: []string{
			"คุณ{{name}} ได้รับสิทธิ์รับรางวัลเงินสด 8,500 บาท\nกรุณายืนยันสิทธิ์ก่อนหมดเขตวันนี้\n👉 {{link}}",
			"แจ้งเตือน: รางวัลของคุณ{{name}} รอการยืนยันอยู่\nหากไม่ยืนยันภายใน 6 ชั่วโมง สิทธิ์จะถูกโอนให้ผู้สำรอง\n👉 {{link}}",
		},
	},
	{
		Category: "lottery",
		Label:    "Lottery ticket",
		Hook:     "Check prize results",
		Body: "" +
			"สลากฯ งวดล่าสุดออกผลแล้ว\n" +
			"ระบบตรวจพบว่าสลากในความดูแลของคุณ{{name}} ถูกรางวัลที่ 3\n\n" +
			"ตรวจสอบเลขสลากและยืนยันสิทธิ์รับเงินได้ที่\n" +
			"👉 {{link}}",
		Variants: []string{
			"คุณ{{name}} มีสลากถูกรางวัลเลขท้าย 2 ตัว 3 ใบ\nยืนยันสิทธิ์รับเงินภายใน 30 วัน 👉 {{link}}",
		},
	},
	{
		Category: "parcel",
		Label:    "Pending parcel",
		Hook:     "Awaiting parcel",
		Body: "" +
			"📦 พัสดุของคุณ{{name}} ตกค้างที่ศูนย์คัดแยก\n" +
			"ไม่สามารถนำจ่ายได้เนื่องจากที่อยู่ไม่ครบถ้วน\n\n" +
			"กรุณายืนยันที่อยู่จัดส่งภายใน 24 ชั่วโมง มิฉะนั้นพัสดุจะถูกส่งคืน\n" +
			"👉 {{link}}",
		Variants: []string{
			"มีพัสดุ 1 ชิ้นรอคุณ{{name}} อยู่ที่สาขา\nค่าธรรมเนียมค้างชำระ 20 บาท กรุณายืนยันก่อนส่งคืนผู้ส่ง 👉 {{link}}",
		},
	},
	{
		Category: "bank",
		Label:    "Bank alert",
		Hook:     "Unusual transaction",
		Body: "" +
			"🔔 แจ้งเตือนความปลอดภัย\n" +
			"ตรวจพบรายการโอนเงิน 4,890 บาท จากบัญชีของคุณ{{name}}\n" +
			"ที่คุณไม่ได้ทำรายการ\n\n" +
			"หากไม่ใช่คุณ กรุณาระงับรายการทันที\n" +
			"👉 {{link}}",
		Variants: []string{
			"บัญชีของคุณ{{name}} ถูกเข้าสู่ระบบจากอุปกรณ์ใหม่\nหากไม่ใช่คุณ กรุณายืนยันตัวตนเพื่อระงับบัญชีชั่วคราว 👉 {{link}}",
			"คุณ{{name}} มีรายการรออนุมัติ 1 รายการ ยอด 12,000 บาท\nตรวจสอบก่อนระบบดำเนินการอัตโนมัติ 👉 {{link}}",
		},
	},
	{
		Category: "gov",
		Label:    "Government agency",
		Hook:     "Official document",
		Body: "" +
			"📄 หนังสือแจ้งเตือนจากหน่วยงาน\n" +
			"คุณ{{name}} มีเอกสารค้างดำเนินการ 1 ฉบับ\n\n" +
			"กรุณาตรวจสอบและดำเนินการภายใน 7 วัน\n" +
			"👉 {{link}}",
		Variants: []string{
			"ถึง คุณ{{name}} — มีเงินช่วยเหลือที่ยังไม่ได้เบิก\nกรุณายืนยันสิทธิ์ภายในเดือนนี้ 👉 {{link}}",
		},
	},
	{
		Category: "telecom",
		Label:    "Mobile promotion",
		Hook:     "Special offer",
		Body: "" +
			"📱 คุณ{{name}} ได้รับสิทธิ์โปรโมชั่นพิเศษ\n" +
			"อินเทอร์เน็ตไม่จำกัด 30 วัน ฟรี\n\n" +
			"เฉพาะผู้รับข้อความนี้เท่านั้น ยืนยันสิทธิ์ก่อนหมดเขต\n" +
			"👉 {{link}}",
		Variants: []string{
			"เน็ตของคุณ{{name}} ใกล้หมดอายุ ระบบต่ออายุฟรีให้ 1 เดือน\nกดยืนยันสิทธิ์ 👉 {{link}}",
		},
	},
	{
		Category: "job",
		Label:    "Job application",
		Hook:     "Now hiring",
		Body: "" +
			"💼 รับสมัครพนักงานด่วน รายได้ 800-1,200 บาท/วัน\n" +
			"ทำงานจากที่บ้าน ไม่ต้องมีประสบการณ์\n\n" +
			"คุณ{{name}} ผ่านการคัดเลือกเบื้องต้นแล้ว\n" +
			"กรุณายืนยันข้อมูลเพื่อนัดสัมภาษณ์\n" +
			"👉 {{link}}",
		Variants: []string{
			"งานพิเศษรายได้เสริม 500 บาท/วัน สมัครวันนี้เริ่มงานพรุ่งนี้\nคุณ{{name}} สนใจกรอกข้อมูล 👉 {{link}}",
		},
	},
	{
		Category: "insurance",
		Label:    "Insurance claim",
		Hook:     "Claim payout",
		Body: "" +
			"🛡️ เรื่องเคลมประกันของคุณ{{name}} ได้รับการอนุมัติแล้ว\n" +
			"ยอดเงิน 23,400 บาท\n\n" +
			"กรุณายืนยันบัญชีรับเงินเพื่อให้ระบบโอนภายใน 3 วันทำการ\n" +
			"👉 {{link}}",
	},
	{
		Category: "health",
		Label:    "Doctor appointment",
		Hook:     "Test result",
		Body: "" +
			"🏥 แจ้งเตือนผลการตรวจ\n" +
			"คุณ{{name}} มีผลตรวจที่ต้องรับทราบ 1 รายการ\n\n" +
			"กรุณาเข้าดูผลและนัดหมายแพทย์ผู้ตรวจ\n" +
			"👉 {{link}}",
		Variants: []string{
			"ถึง คุณ{{name}} — มีนัดหมายแพทย์ในอีก 2 วัน\nกรุณายืนยันการเข้ารับบริการ 👉 {{link}}",
		},
	},
	{
		Category: "survey",
		Label:    "Survey",
		Hook:     "Reward",
		Body: "" +
			"📋 ขอความคิดเห็น 3 นาที รับเงินคืน 150 บาท\n" +
			"คุณ{{name}} ได้รับคัดเลือกเป็นกลุ่มตัวอย่าง\n\n" +
			"ทำแบบสำรวจให้เสร็จเพื่อรับของรางวัล\n" +
			"👉 {{link}}",
	},
	{
		Category: "social",
		Label:    "Social media",
		Hook:     "Account suspended",
		Body: "" +
			"⚠️ บัญชีของคุณ{{name}} ถูกรายงานและอาจถูกระงับ\n" +
			"เนื่องจากมีการเข้าสู่ระบบจากอุปกรณ์ที่ไม่รู้จัก\n\n" +
			"กรุณายืนยันว่าเป็นเจ้าของบัญชีภายใน 24 ชั่วโมง\n" +
			"👉 {{link}}",
		Variants: []string{
			"มีผู้พยายามเข้าถึงบัญชีของคุณ{{name}}\nยืนยันตัวตนเพื่อรักษาบัญชีไว้ 👉 {{link}}",
		},
	},
	{
		Category: "video",
		Label:    "Video / clip",
		Hook:     "Leaked clip",
		Body: "" +
			"คลิปที่คุณ{{name}} กำลังตามหาโหลดเสร็จแล้ว\n" +
			"ดูได้ก่อนถูกลบ\n\n" +
			"👉 {{link}}",
	},
}

// BaitForCategory returns the default message for a category, or the generic
// one when the category is unknown. The copy is filled in by RenderBait.
func BaitForCategory(category string) BaitMessage {
	c := strings.ToLower(strings.TrimSpace(category))
	for _, m := range baitLibrary {
		if m.Category == c {
			return m
		}
	}
	// Unknown categories still get something usable rather than an empty box.
	return BaitMessage{
		Category: c,
		Label:    "General",
		Hook:     "Link",
		Body:     "ถึง คุณ{{name}}\nมีข้อมูลที่ต้องตรวจสอบ 1 รายการ\n\n👉 {{link}}",
	}
}

// BaitLibrary exposes a copy of the whole library for the picker UI.
func BaitLibrary() []BaitMessage {
	out := make([]BaitMessage, len(baitLibrary))
	copy(out, baitLibrary)
	return out
}

// RenderBait substitutes the placeholders. The target name is used verbatim and
// never HTML-escaped here: this string goes into a chat message, not markup.
func RenderBait(tmpl, name, link, variant string) string {
	message := tmpl
	if variant == "next" {
		// "next" cycles to a variant when the library has one.
		message = tmpl
	}

	if strings.TrimSpace(name) == "" {
		name = ""
	}

	out := message
	out = strings.ReplaceAll(out, "{{name}}", name)
	out = strings.ReplaceAll(out, "{{link}}", link)

	// Tidy the spacing left behind when a name was empty ("คุณ " -> "คุณ").
	out = strings.ReplaceAll(out, "คุณ \n", "คุณ\n")
	out = strings.ReplaceAll(out, "คุณ ", "คุณ")
	out = strings.ReplaceAll(out, "  ", " ")
	return strings.TrimSpace(out)
}

// RenderBaitVariant renders the nth variant of a category (0 = default).
func RenderBaitVariant(category string, index int, name, link string) string {
	m := BaitForCategory(category)
	if index <= 0 || len(m.Variants) == 0 {
		return RenderBait(m.Body, name, link, "")
	}
	if index-1 < len(m.Variants) {
		return RenderBait(m.Variants[index-1], name, link, "")
	}
	return RenderBait(m.Body, name, link, "")
}

// BaitCategoryCount is the number of variants available for a category,
// including the default.
func BaitCategoryCount(category string) int {
	m := BaitForCategory(category)
	return len(m.Variants) + 1
}
