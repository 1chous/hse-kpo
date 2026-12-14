package cli

import "fmt"

func (c *Console) Demo(path string) error {
	commands := []string{
		"student s1 Анна Иванова",
		"student s2 Борис Петров",
		"criterion hw 10 40 Домашняя работа",
		"criterion exam 20 60 Экзамен",
		"students",
		"criteria",
		"grade s1 hw 8",
		"grade s1 exam 16",
		"grade s2 hw 5",
		"grades s1",
		"results current",
	}
	for _, command := range commands {
		if err := c.demoStep(command); err != nil {
			return err
		}
	}
	fmt.Fprintln(c.out, "\nПроверка отказов:")
	for _, command := range []string{
		"grade s1 hw 11",
		"grade s1 hw -1",
		"grade s1 hw NaN",
		"grade s1 unknown 5",
		"grade unknown hw 5",
		"total s2 final",
	} {
		fmt.Fprintln(c.out, ">", command)
		if err := c.Execute(command); err != nil {
			fmt.Fprintln(c.out, "Отклонено:", err)
		} else {
			return fmt.Errorf("ожидался отказ команды %q", command)
		}
	}
	fmt.Fprintln(c.out, "\nИсправление, отмена и повторное выставление:")
	for _, command := range []string{
		"grade s2 exam 18",
		"grade s1 hw 9",
		"cancel s1 exam",
		"total s1 current",
		"grade s1 exam 16",
		"grades s1",
		"results final",
	} {
		if err := c.demoStep(command); err != nil {
			return err
		}
	}
	if err := c.service.Export("final", path); err != nil {
		return err
	}
	fmt.Fprintln(c.out, "CSV сохранён:", path)
	return nil
}

func (c *Console) demoStep(command string) error {
	fmt.Fprintln(c.out, ">", command)
	return c.Execute(command)
}
