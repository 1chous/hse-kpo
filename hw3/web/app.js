const form = document.querySelector('#lookup');
const summary = document.querySelector('#summary');
const entries = document.querySelector('#entries');

function node(tag, text, className = '') {
  const element = document.createElement(tag);
  element.textContent = text;
  element.className = className;
  return element;
}

form.addEventListener('submit', async event => {
  event.preventDefault();
  const button = form.querySelector('button');
  button.disabled = true;
  summary.textContent = 'Загрузка…';
  entries.replaceChildren();
  try {
    const assignment = document.querySelector('#assignment').value;
    const response = await fetch(`/assignments/${encodeURIComponent(assignment)}/reports`);
    const data = await response.json();
    if (!response.ok) throw new Error(data.message);
    summary.textContent = `Всего: ${data.total} · Прошли: ${data.passed} · Не прошли: ${data.failed} · Без отчёта: ${data.pending}`;
    for (const { submission: s, report: r } of data.entries) {
      const row = document.createElement('tr');
      const file = node('td', s.filename);
      file.append(node('small', s.id));
      const result = node('td', r ? (r.success ? 'Пройдена' : 'Не пройдена') : 'Нет отчёта', r ? r.status : 'pending');
      row.append(node('td', s.student_id), file, result, node('td', r ? r.details.join(' ') : 'Файл сохранён, анализ не завершён.'));
      entries.append(row);
    }
  } catch (error) {
    summary.textContent = error.message;
  } finally {
    button.disabled = false;
  }
});
