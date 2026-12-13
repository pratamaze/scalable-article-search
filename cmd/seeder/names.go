package main

import "math/rand"

var firstNames = []string{
	"adi", "agung", "ahmad", "andika", "angga", "anwar", "ari", "arif", "aryo", "bagas",
	"bambang", "bayu", "bima", "bintang", "budi", "cahyo", "dani", "darma", "dedi", "deni",
	"dewi", "dian", "dimas", "dwi", "eko", "eka", "erwin", "fajar", "farah", "farid",
	"fauzan", "fitri", "gani", "gilang", "hadi", "hana", "hendra", "heru", "indra", "intan",
	"irfan", "iska", "joko", "juna", "kurnia", "laila", "lina", "lukman", "made", "maya",
	"mila", "mira", "muhammad", "nanda", "nina", "novi", "nur", "putra", "putri", "raden",
	"rahma", "ramdan", "rani", "ratna", "reza", "rian", "rina", "rio", "rizky", "sari",
	"satria", "setyo", "siti", "sri", "sulistyo", "surya", "taufik", "tia", "tono", "tri",
	"umar", "vera", "wahyu", "wawan", "widya", "wira", "yani", "yoga", "yuni", "zainal",
	"adam", "alex", "alice", "amelia", "andrew", "anna", "benjamin", "carla", "charles", "clara",
	"daniel", "david", "edward", "elena", "emily", "eric", "ethan", "felix", "frank", "gabriel",
	"george", "grace", "hannah", "henry", "isabel", "jack", "james", "jason", "jennifer", "john",
	"julia", "kevin", "laura", "leo", "linda", "lucas", "maria", "mark", "martin", "matthew",
	"michael", "natalie", "noah", "olivia", "oscar", "paul", "peter", "rachel", "robert", "rose",
	"ryan", "samuel", "sarah", "scott", "sophia", "steven", "thomas", "victor", "william", "zoe",
}

var lastNames = []string{
	"abdullah", "aditya", "agustina", "akbar", "anggoro", "anugrah", "ardiansyah", "astuti", "atmadja", "basuki",
	"budiman", "cahyadi", "damayanti", "darsono", "dewi", "fauzi", "firmansyah", "gunawan", "hakim", "hamzah",
	"haryanto", "hidayat", "isnaini", "jaya", "kurniawan", "kusuma", "lestari", "maharani", "maulana", "mulyani",
	"nugroho", "permana", "prabowo", "prasetyo", "pratiwi", "putra", "puspita", "rahardjo", "rahman", "ramadhan",
	"santoso", "saputra", "setiawan", "siregar", "subagyo", "sudrajat", "suharto", "sukma", "sulistian", "suryadi",
	"susanto", "syafitri", "tanjung", "utami", "wibowo", "wijaya", "yudhistira", "yusuf", "zakaria", "zulkarnain",
	"abram", "adler", "anderson", "armstrong", "baker", "bennett", "brooks", "brown", "campbell", "carter",
	"clark", "collins", "cooper", "davis", "edwards", "evans", "fisher", "foster", "garcia", "gibson",
	"graham", "green", "hall", "harris", "hayes", "henderson", "hill", "howard", "hughes", "jackson",
	"james", "jenkins", "johnson", "jones", "kelly", "king", "lee", "lewis", "marshall", "martin",
	"miller", "mitchell", "moore", "morgan", "morris", "murphy", "nelson", "parker", "patel", "perry",
	"peterson", "phillips", "powell", "reed", "richardson", "roberts", "robinson", "rogers", "russell", "sanders",
	"scott", "shaw", "smith", "spencer", "stewart", "taylor", "thompson", "turner", "walker", "ward",
	"watson", "white", "williams", "wilson", "wood", "wright", "young", "zhang", "chen", "kim",
	"park", "singh", "sharma", "khan", "ali", "hassan", "nguyen", "tran", "sato", "tanaka",
	"watanabe", "suzuki", "yamamoto", "kobayashi", "ito", "nakamura", "mori", "yamada", "hayashi", "inoue",
}

func buildNamePool(r *rand.Rand, size int) []string {
	maxSize := len(firstNames) * len(lastNames)
	if maxSize > 20000 {
		maxSize = 20000
	}
	if size < maxSize {
		maxSize = size
	}
	if maxSize <= 0 {
		return nil
	}

	names := make([]string, 0, len(firstNames)*len(lastNames))
	for _, first := range firstNames {
		for _, last := range lastNames {
			names = append(names, first+" "+last)
		}
	}
	r.Shuffle(len(names), func(i, j int) {
		names[i], names[j] = names[j], names[i]
	})

	return names[:maxSize]
}
