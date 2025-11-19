const planForm = document.getElementById('planForm');
const planBtn = document.getElementById('planBtn');
const routePlan = document.getElementById('routePlan');
const routeSummary = document.getElementById('routeSummary');
const routeDays = document.getElementById('routeDays');
const errorDiv = document.getElementById('error');

planForm.addEventListener('submit', async (e) => {
    e.preventDefault();
    
    const formData = new FormData(planForm);
    const accommodations = Array.from(document.querySelectorAll('input[name="accommodation"]:checked'))
        .map(cb => cb.value);
    
    const budgetValue = formData.get('budget');
    const request = {
        start_location: formData.get('startLocation'),
        end_location: formData.get('endLocation'),
        daily_miles: parseFloat(formData.get('dailyMiles')),
        duration: parseInt(formData.get('duration')),
        terrain: formData.get('terrain'),
        accommodation_types: accommodations,
        budget: budgetValue ? parseFloat(budgetValue) : 0,
        preferences: {
            avoid_highways: document.getElementById('avoidHighways').checked,
            prefer_scenic: document.getElementById('preferScenic').checked,
            max_elevation: 10000
        },
        start_date: new Date().toISOString().split('T')[0]
    };
    
    routePlan.style.display = 'none';
    errorDiv.style.display = 'none';
    
    planBtn.disabled = true;
    planBtn.querySelector('.btn-text').style.display = 'none';
    planBtn.querySelector('.btn-spinner').style.display = 'inline';
    
    try {
        const response = await fetch('/api/proxy/plan', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(request)
        });
        
        if (!response.ok) {
            const error = await response.text();
            throw new Error(error);
        }
        
        const plan = await response.json();
        displayRoutePlan(plan);
        
    } catch (error) {
        showError(`Failed to generate route: ${error.message}`);
    } finally {
        planBtn.disabled = false;
        planBtn.querySelector('.btn-text').style.display = 'inline';
        planBtn.querySelector('.btn-spinner').style.display = 'none';
    }
});

function displayRoutePlan(plan) {
    // Display summary
    // Calculate total accommodation costs
    let totalCost = 0;
    let costDays = 0;
    if (plan.days) {
        plan.days.forEach(day => {
            if (day.accommodation?.price && day.accommodation.price > 0) {
                totalCost += day.accommodation.price;
                costDays++;
            }
        });
    }

    routeSummary.innerHTML = `
        <div class="summary-card">
            <h3>Route Summary</h3>
            <div class="summary-stats">
                <div><strong>Total Distance:</strong> ${plan.total_miles?.toFixed(1) || 'N/A'} miles</div>
                <div><strong>Total Days:</strong> ${plan.total_days || plan.days?.length || 0} days</div>
                <div><strong>Average Daily:</strong> ${plan.summary?.average_daily_miles?.toFixed(1) || 'N/A'} miles/day</div>
                <div><strong>Elevation Gain:</strong> ${plan.summary?.total_elevation_gain || 0} feet</div>
                ${plan.request?.budget > 0 ? `<div><strong>Budget:</strong> $${plan.request.budget.toFixed(2)}</div>` : ''}
                ${totalCost > 0 ? `<div><strong>Est. Accommodation Cost:</strong> $${totalCost.toFixed(2)} (${costDays} nights)</div>` : ''}
            </div>
        </div>
    `;
    
    // Display days
    if (plan.days && plan.days.length > 0) {
        routeDays.innerHTML = plan.days.map(day => `
            <div class="day-card">
                <h4>Day ${day.day} - ${day.date || ''}</h4>
                <div class="day-info">
                    <div><strong>From:</strong> ${day.start_location?.name || 'N/A'}</div>
                    <div><strong>To:</strong> ${day.end_location?.name || 'N/A'}</div>
                    <div><strong>Distance:</strong> ${day.distance?.toFixed(1) || 'N/A'} miles</div>
                    <div><strong>Elevation Gain:</strong> ${day.elevation_gain || 0} feet</div>
                    <div><strong>Terrain:</strong> ${day.terrain || 'N/A'}</div>
                </div>
                ${day.accommodation?.name ? `
                    <div class="accommodation">
                        <strong>Accommodation:</strong> ${day.accommodation.name} (${day.accommodation.type})
                        ${day.accommodation.cost ? `<span class="price">${day.accommodation.cost}</span>` : ''}
                        ${day.accommodation.website ? `
                            <a href="${escapeHtml(day.accommodation.website)}" target="_blank" rel="noopener">Website</a>
                        ` : ''}
                        ${day.accommodation.location ? `
                            <a href="https://www.openstreetmap.org/?mlat=${day.accommodation.location.latitude}&mlon=${day.accommodation.location.longitude}&zoom=15" 
                               target="_blank">View on Map</a>
                        ` : ''}
                    </div>
                ` : ''}
                ${day.notes ? `<div class="notes">${escapeHtml(day.notes)}</div>` : ''}
            </div>
        `).join('');
    } else {
        routeDays.innerHTML = '<p>Route details are being generated...</p>';
    }
    
    routePlan.style.display = 'block';
    routePlan.scrollIntoView({ behavior: 'smooth' });
}

function showError(message) {
    errorDiv.textContent = message;
    errorDiv.style.display = 'block';
    errorDiv.scrollIntoView({ behavior: 'smooth' });
}

function escapeHtml(text) {
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}

