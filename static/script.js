document.addEventListener('DOMContentLoaded', () => {
    const form = document.getElementById('registrationForm');
    const submitBtn = document.getElementById('submitBtn');
    const btnText = submitBtn.querySelector('.btn-text');
    const spinner = submitBtn.querySelector('.spinner');
    const notification = document.getElementById('notification');
    const notificationMessage = document.getElementById('notificationMessage');
    const courseList = document.getElementById('courseList');

    const semesterSelect = document.getElementById('semester');

    // Fetch and render courses dynamically
    async function loadCourses(semester) {
        if (!semester) {
            courseList.innerHTML = '';
            return;
        }

        try {
            courseList.innerHTML = `<p style="color:var(--text-muted);">Loading courses for ${semester}...</p>`;
            const response = await fetch(`/api/courses?semester=${encodeURIComponent(semester)}`);
            if (!response.ok) throw new Error('Failed to fetch courses');
            const courses = await response.json();

            if (courses.length === 0) {
                courseList.innerHTML = `<p style="color:var(--text-muted);">No courses available for ${semester}.</p>`;
                return;
            }

            courseList.innerHTML = courses.map(course => `
                <label class="checkbox-label">
                    <input type="checkbox" name="courses" value="${course.id}">
                    <span class="checkbox-custom"></span>
                    <div class="course-info">
                        <span class="course-code">${course.id}</span>
                        <span class="course-name">${course.name}</span>
                    </div>
                </label>
            `).join('');
        } catch (error) {
            console.error('Error loading courses:', error);
            courseList.innerHTML = `<p style="color:var(--error);">Error loading courses. Please try again.</p>`;
        }
    }

    // Listen for semester dropdown changes
    semesterSelect.addEventListener('change', (e) => {
        loadCourses(e.target.value);
    });

    // We don't load courses on initial page load anymore because no semester is selected yet.

    form.addEventListener('submit', async (e) => {
        e.preventDefault();
        
        // Form Validation for inputs (basic HTML5 already covers most, but we can double check courses)
        const formData = new FormData(form);
        const data = Object.fromEntries(formData.entries());
        data.courses = formData.getAll('courses');

        if (data.courses.length === 0) {
            showNotification('Please select at least one course.', 'error');
            return;
        }
        
        // Enter Loading state
        submitBtn.disabled = true;
        btnText.classList.add('hidden');
        spinner.classList.remove('hidden');
        notification.classList.add('hidden');

        try {
            await new Promise(resolve => setTimeout(resolve, 600)); // artificial delay for animation

            const response = await fetch('/api/register', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify(data),
            });

            const result = await response.json();

            if (response.ok) {
                // Show success notification matching the prompt requirements
                showNotification(result.message, 'success');
                form.reset();
            } else {
                showNotification(result.message || 'Registration failed.', 'error');
            }
        } catch (error) {
            showNotification('Network error. Ensure the server is online.', 'error');
        } finally {
            // Restore button UI
            submitBtn.disabled = false;
            btnText.classList.remove('hidden');
            spinner.classList.add('hidden');
        }
    });

    function showNotification(message, type) {
        notificationMessage.textContent = message;
        notification.className = `notification ${type}`;
        notification.classList.remove('hidden');
        
        setTimeout(() => {
            notification.classList.add('hidden');
        }, 7000);
    }
});
