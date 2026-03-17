package internal // หรือจะตั้งชื่อ package logic ก็ได้ แต่อยู่ในโฟลเดอร์ internal

func SecretFunction(data int) bool {
	return data%2 == 0
}
