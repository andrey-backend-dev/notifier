package report

import (
	"testing"

	"github.com/andrey-backend-dev/notifier/internal/notify"
)

func TestGroupByChannel(t *testing.T) {
	notifications := []notify.Notification{
		{Channel: "email", Status: notify.StatusCreated},
		{Channel: "email", Status: notify.StatusDelivered},
		{Channel: "sms", Status: notify.StatusDelivered},
	}

	res := GroupBy(notifications, func(n notify.Notification) notify.Channel {
		v, _ := notify.ParseChannels(n.Channel)
		return v
	})

	if len(res) != 2 {
		t.Fatal("length of the map should be 2")
	}

	if len(res[notify.ChannelEmail]) != 2 {
		t.Fatal("length of the email group should be 2")
	}

	if len(res[notify.ChannelSms]) != 1 {
		t.Fatal("length of the sms group should be 1")
	}
}

func TestGroupByStatus(t *testing.T) {
	notifications := []notify.Notification{
		{Channel: "email", Status: notify.StatusCreated},
		{Channel: "email", Status: notify.StatusDelivered},
		{Channel: "sms", Status: notify.StatusDelivered},
	}

	res := GroupBy(notifications, func(n notify.Notification) notify.Status {
		return n.Status
	})

	if len(res) != 2 {
		t.Fatal("length of the map should be 2")
	}

	if len(res[notify.StatusDelivered]) != 2 {
		t.Fatal("length of the email group should be 2")
	}

	if len(res[notify.StatusCreated]) != 1 {
		t.Fatal("length of the sms group should be 1")
	}
}

func TestCountByChannel(t *testing.T) {
	notifications := []notify.Notification{
		{Channel: "email", Status: notify.StatusCreated},
		{Channel: "email", Status: notify.StatusDelivered},
		{Channel: "sms", Status: notify.StatusDelivered},
	}

	res := CountBy(notifications, func(n notify.Notification) notify.Channel {
		v, _ := notify.ParseChannels(n.Channel)
		return v
	})

	if len(res) != 2 {
		t.Fatal("length of the map should be 2")
	}

	if res[notify.ChannelEmail] != 2 {
		t.Fatal("count of the email group should be 2")
	}

	if res[notify.ChannelSms] != 1 {
		t.Fatal("count of the sms group should be 1")
	}
}

func TestCountByStatus(t *testing.T) {
	notifications := []notify.Notification{
		{Channel: "email", Status: notify.StatusCreated},
		{Channel: "email", Status: notify.StatusDelivered},
		{Channel: "sms", Status: notify.StatusDelivered},
	}

	res := CountBy(notifications, func(n notify.Notification) notify.Status {
		return n.Status
	})

	if len(res) != 2 {
		t.Fatal("length of the map should be 2")
	}

	if res[notify.StatusDelivered] != 2 {
		t.Fatal("count of the email group should be 2")
	}

	if res[notify.StatusCreated] != 1 {
		t.Fatal("count of the sms group should be 1")
	}
}
