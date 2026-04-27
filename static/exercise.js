var exercise;
var i = 0;

const answerInput = document.getElementById('answerInput');
const exerciseCode = document.getElementById('exerciseCode');
const goExerciseButton = document.getElementById('goExerciseButton');
const fireSourceDiv = document.getElementById('fireSource');

function createFire() {
  const fire = document.createElement('div');
  fire.classList.add('fire');
  fire.textContent = '🔥';

  fire.style.left = Math.random() * 100 + 'vw';
  fire.style.fontSize = (10 + Math.random() * 20) + 'px';
  fire.style.animationDuration = (3 + Math.random() * 2) + 's';

  fireSourceDiv.appendChild(fire);

  setTimeout(() => {
    fire.remove();
  }, 1000); // cleanup after animation
}

function renderExercise() {
  let code = exercise[i].code;
  code = '// Progress: ' + (i + 1) + '/' + exercise.length + '\n\n' + code;

  return code;
}

goExerciseButton.addEventListener('click', function() {
  if (answerInput.value != exercise[i].answer) {
    answerInput.classList.add('wrong-answer');
    return;
  }

  answerInput.classList.add('correct-answer');
  goExerciseButton.disabled = true;

  for (j = 0; j < 25; j++) {
    createFire();
  }

  setTimeout(() => {
    goNext();
  }, 1200);
});

function goNext() {
  i++;
  if (i === exercise.length) {
    window.location.href = "index.html";
    return;
  }

  exerciseCode.innerHTML = renderExercise();
  answerInput.value = '';
  answerInput.classList.remove('wrong-answer');
  answerInput.classList.remove('correct-answer');
  goExerciseButton.disabled = false;
}

answerInput.addEventListener('click', function() {
  answerInput.classList.remove('wrong-answer');
  answerInput.classList.remove('correct-answer');
})

function shuffleArray(array) {
  for (let i = array.length - 1; i > 0; i--) {
    const j = Math.floor(Math.random() * (i + 1));
    [array[i], array[j]] = [array[j], array[i]]; 
  }
  return array;
}

const params = new URLSearchParams(window.location.search);
var section = params.get('section');
if (section === null || section === '') {
  section = 'other';
}

fetch('sections/'+section+'.json')
.then(response => {
  if (!response.ok) {
    throw new Error('network response was not ok');
  }
  return response.json();
})
.then(data => {
  exercise = shuffleArray([...data]);
  exerciseCode.innerHTML = renderExercise();
  answerInput.value = '';
  goExerciseButton.disabled = false;
})
.catch(error => {
  console.error('fetch tasks:', error);
});



