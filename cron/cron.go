package cron

import (
	cron "github.com/robfig/cron/v3"
)

// todo: type 파일 분리
type CronObject struct {
	EntryId  cron.EntryID
	Exp      string
	Function func()
}

var cronManager *cron.Cron = nil
var cronSlice map[string]CronObject = nil

func InitCronManager() {
	cronManager = cron.New()

	cronManager.Start()
}

func ReleaseCronManager() {
	cronManager.Stop()

}

func AddCronSchedule(cronExp string, cronName string, function func()) {
	_, isExist := cronSlice[cronName]
	if isExist {
		editCronSchedule(cronExp, cronName, function)
	} else {
		addCronSchedule(cronExp, cronName, function)
	}
}

func DeleteCronSchedule(cronName string) {
	deleteCronSchedule(cronName)
}

func addCronSchedule(cronExp string, cronName string, function func()) {
	entryId, _ := cronManager.AddFunc(cronExp, function)

	cronObject := CronObject{
		EntryId:  entryId,
		Exp:      cronExp,
		Function: function,
	}

	if cronSlice == nil {
		cronSlice = make(map[string]CronObject)
	}
	cronSlice[cronName] = cronObject
}

func editCronSchedule(cronExp string, cronName string, function func()) {
	deleteCronSchedule(cronName)
	addCronSchedule(cronExp, cronName, function)
}

func deleteCronSchedule(cronName string) {
	entryId := cronSlice[cronName].EntryId

	cronManager.Remove(entryId)

	delete(cronSlice, cronName)
}
