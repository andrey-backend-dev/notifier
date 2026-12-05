package notify

import "testing"

func TestGroupByChannel(t *testing.T) {
	notifications := []Notification{
		{Channel: "email", Status: StatusCreated},
		{Channel: "email", Status: StatusDelivered},
		{Channel: "sms", Status: StatusDelivered},
	}

	res := GroupBy(notifications, func(n Notification) Channel {
		v, _ := ParseChannels(n.Channel)
		return v
	})

	if len(res) != 2 {
		t.Fatal("length of the map should be 2")
	}

	if len(res[ChannelEmail]) != 2 {
		t.Fatal("length of the email group should be 2")
	}

	if len(res[ChannelSms]) != 1 {
		t.Fatal("length of the sms group should be 1")
	}
}

func TestGroupByStatus(t *testing.T) {
	notifications := []Notification{
		{Channel: "email", Status: StatusCreated},
		{Channel: "email", Status: StatusDelivered},
		{Channel: "sms", Status: StatusDelivered},
	}

	res := GroupBy(notifications, func(n Notification) Status {
		return n.Status
	})

	if len(res) != 2 {
		t.Fatal("length of the map should be 2")
	}

	if len(res[StatusDelivered]) != 2 {
		t.Fatal("length of the email group should be 2")
	}

	if len(res[StatusCreated]) != 1 {
		t.Fatal("length of the sms group should be 1")
	}
}

func TestCountByChannel(t *testing.T) {
	notifications := []Notification{
		{Channel: "email", Status: StatusCreated},
		{Channel: "email", Status: StatusDelivered},
		{Channel: "sms", Status: StatusDelivered},
	}

	res := CountBy(notifications, func(n Notification) Channel {
		v, _ := ParseChannels(n.Channel)
		return v
	})

	if len(res) != 2 {
		t.Fatal("length of the map should be 2")
	}

	if res[ChannelEmail] != 2 {
		t.Fatal("count of the email group should be 2")
	}

	if res[ChannelSms] != 1 {
		t.Fatal("count of the sms group should be 1")
	}
}

func TestCountByStatus(t *testing.T) {
	notifications := []Notification{
		{Channel: "email", Status: StatusCreated},
		{Channel: "email", Status: StatusDelivered},
		{Channel: "sms", Status: StatusDelivered},
	}

	res := CountBy(notifications, func(n Notification) Status {
		return n.Status
	})

	if len(res) != 2 {
		t.Fatal("length of the map should be 2")
	}

	if res[StatusDelivered] != 2 {
		t.Fatal("count of the email group should be 2")
	}

	if res[StatusCreated] != 1 {
		t.Fatal("count of the sms group should be 1")
	}
}
