package captcha

var (
	defaultNumericChars      = splitUniqueRunes("0123456789")
	defaultAlphaNumericChars = splitUniqueRunes("23456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz")
	defaultChineseChars      = splitUniqueRunes(
		"的一是在不了有人我他这中大来上国个到说们为子和你地出道也时年得就那要下以生会自着去之过家学对可她里后小么心多天而能好都然没日于起还发成事只作当想看用无开手十方又如前所本见经头面公同三已老从动两长知民样现分将进定回什边系统应新表最信明问其因平机力正外实重气间使点文呢种尔件等利水化高二理着行法所些然前体政四合全关线内数反你明看原又么利比或但质第向命此变条只没结解月公军情者最立代想已通并提直题程展五果料象员位入常文总次品活设及管特件长求基资边流路少图山接知较将组别她手角期根论运农指几九区放决西被干做必战先回则任取据处理世车百由死安写性马光白或住难望教命花结乐色更拉东神记处让母父应直字场平报友关放至张认接告入笑内英军候服雨南离德话转收改清今切院让识备顶整带争济传连海口连治北造式规热领七" +
			"常海接何必系林京非影青石王极办级走义各口任金快原吃妈变通师立象完设式色路记南品住告类求据程北边死张该交规万取拉格望觉术领共确传师观清今切院让识候带导争运笑飞风步改收根干造言联持组每济车亲极林服快办议往元英士证近失转夫令准布始怎呢存未远叫台单影具罗字爱击流备兵连调深商算质团集百需价花党华城石级整府离况亚请技际约示复病息究线似官火断精满支视消越器容照须九增研写称企八功吗包片史委乎查轻易早曾除农找装广显吧阿李标谈吃图念六引历首医局突专费号尽另周较注语仅考落青随选列武红响虽推势参希古众构房半节土投某案黑维革划敌致陈律足态护七兴派孩验责营星够章音跟志底站严巴例防族供效续施留讲型料终答紧黄绝奇察母京段依批群项故按河米围江织害斗双境客纪采举杀攻父苏密低朝友诉止细愿千值仍男钱破网热助倒育属坐帝限船脸职速刻乐否刚威毛状率甚独球般普怕弹校苦创假久错承印晚兰试股拿脑预谁益阳若哪微尼继送急血惊伤素药适波夜省初喜卫源食险待述陆习置居劳财环排福纳欢雷警获模充负云停木游龙树疑层冷洲冲射略范竟句室异激汉村哈策演简卡罪判担州静退既衣您宗积余痛检差富灵协角占配征修皮挥胜降阶审沉坚善妈刘读啊超免压银买皇养伊怀执副乱抗犯追帮宣佛岁航优怪香著田铁控税左右份穿艺背阵草脚概恶块顿敢守酒岛托央户洋湖顾敌滚顾突镜黄篇夏床慢零跳洗餐盛攻刀绍罪丧")
)

// NumericChars 返回数字字符集副本。
func NumericChars() []string {
	return append([]string(nil), defaultNumericChars...)
}

// AlphaNumericChars 返回去掉易混淆字符后的字母数字字符集副本。
func AlphaNumericChars() []string {
	return append([]string(nil), defaultAlphaNumericChars...)
}

// ChineseChars 返回扩展常用中文字符集副本。
func ChineseChars() []string {
	return append([]string(nil), defaultChineseChars...)
}

func splitUniqueRunes(input string) []string {
	seen := make(map[rune]struct{}, len(input))
	chars := make([]string, 0, len(input))
	for _, item := range input {
		if item == ' ' || item == '\n' || item == '\t' || item == '\r' {
			continue
		}
		if _, ok := seen[item]; ok {
			continue
		}
		seen[item] = struct{}{}
		chars = append(chars, string(item))
	}
	return chars
}
