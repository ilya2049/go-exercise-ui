
const menu = document.getElementById('menu');

fetch('sections.json')
.then(response => {
  if (!response.ok) {
    throw new Error('network response was not ok');
  }
  return response.json();
})
.then(sections => {
  let links = [];

  sections.forEach(section => {
    links.push(`<p><a href="exercise.html?section=${section}">${section}</a></p>`);
  });

  menu.innerHTML = links.join('\n');
})
.catch(error => {
  console.error('fetch sections:', error);
});